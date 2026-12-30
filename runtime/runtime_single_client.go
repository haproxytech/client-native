// Copyright 2019 HAProxy Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package runtime

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/haproxytech/client-native/v35/runtime/options"
)

const (
	taskTimeout = 30 * time.Second

	statsSocket  socketType = "stats"
	masterSocket socketType = "master"
)

var ErrRuntimeInvalidChar = errors.New("invalid character found in runtime command")

type socketType string

// SingleRuntime handles one runtime API
type SingleRuntime struct {
	socketPath       string
	masterWorkerMode bool
	mtx              sync.Mutex
}

func (s *SingleRuntime) IsValid() bool {
	return s != nil && s.socketPath != ""
}

// Init must be given path to runtime socket and a flag to indicate if it's in master-worker mode.
func (s *SingleRuntime) Init(socketPath string, masterWorkerMode bool, opt ...options.RuntimeOptions) error {
	var runtimeOptions options.RuntimeOptions
	if len(opt) > 0 {
		runtimeOptions = opt[0]
	}

	s.socketPath = socketPath
	s.masterWorkerMode = masterWorkerMode
	if !runtimeOptions.DoNotCheckRuntimeOnInit {
		if runtimeOptions.AllowDelayedStartMax != nil {
			now := time.Now()
			var err error
			for {
				if _, err = s.ExecuteRaw("help"); err == nil {
					break
				}
				time.Sleep(*runtimeOptions.AllowDelayedStartTick)
				if time.Since(now) > *runtimeOptions.AllowDelayedStartMax {
					return fmt.Errorf("cannot connect to runtime API %s within %s: %w", socketPath, *runtimeOptions.AllowDelayedStartMax, err)
				}
			}
		} else {
			// check if we have a valid socket
			if _, err := s.ExecuteRaw("help"); err != nil {
				return err
			}
		}
	}
	return nil
}

//nolint:noctx
func (s *SingleRuntime) readFromSocket(command string, socket socketType) (string, bool, error) {
	// While HAProxy's stat socket supports concurrent connections,
	// we use a mutex here for the following reasons:
	// - some commands must not be run in parallel, e.g., "set ssl cert" which creates a transaction
	// - the Master socket is limited to 10 connections
	// - at least we are sure of never reaching somaxconn
	s.mtx.Lock()
	defer s.mtx.Unlock()

	var api net.Conn
	var err error

	if api, err = net.DialTimeout("unix", s.socketPath, taskTimeout); err != nil {
		return "", true, err
	}
	defer func() {
		_ = api.Close()
	}()
	if err = api.SetDeadline(time.Now().Add(taskTimeout)); err != nil {
		return "", true, err
	}

	var fullCommand string

	switch socket {
	case statsSocket:
		fullCommand = fmt.Sprintf("set severity-output number;%s\n", command)
		if s.masterWorkerMode {
			fullCommand = fmt.Sprintf("set severity-output number;@%v %s;quit\n", 1, command)
		}
	case masterSocket:
		fullCommand = command + ";quit\n"
	}

	_, err = api.Write([]byte(fullCommand))
	if err != nil {
		return "", true, err
	}

	// HAProxy may have applied the command even if we cannot read the reply.
	reply, err := readRuntimeResponse(api)
	if err != nil {
		return "", false, fmt.Errorf("reading from runtime socket %s: %w", s.socketPath, err)
	}
	return reply, false, nil
}

func readRuntimeResponse(api io.Reader) (string, error) {
	var data strings.Builder
	if _, err := io.CopyBuffer(&data, api, make([]byte, 1024)); err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}

	result := strings.TrimSuffix(data.String(), "\n> ")
	result = strings.TrimSuffix(result, "\n")
	result = strings.TrimSpace(result)
	return result, nil
}

// ExecuteRaw executes command on runtime API and returns raw result
func (s *SingleRuntime) ExecuteRaw(command string) (string, error) {
	// allow one retry if connection breaks temporarily
	return s.executeRaw(command, 1, statsSocket)
}

// Execute executes command on runtime API
func (s *SingleRuntime) Execute(command string) error {
	// Make sure to only execute a single command.
	if strings.ContainsAny(command, ";") {
		return ErrRuntimeInvalidChar
	}
	rawdata, err := s.ExecuteRaw(command)
	if err != nil {
		return fmt.Errorf("%w [%s]", err, command)
	}
	if len(rawdata) > 4 {
		switch rawdata[0:4] {
		case "[3]:", "[2]:", "[1]:", "[0]:":
			return fmt.Errorf("[%c] %s [%s]", rawdata[1], rawdata[4:], command)
		}
	}
	return nil
}

// executeStrict is Execute for commands that report failures at warning
// severity: a "[4]:" response is an error unless it contains one of
// okWarnings.
func (s *SingleRuntime) executeStrict(command string, okWarnings ...string) error {
	rawdata, err := s.ExecuteWithResponse(command)
	if err != nil || len(rawdata) <= 4 || rawdata[0:4] != "[4]:" {
		return err
	}
	for _, ok := range okWarnings {
		if strings.Contains(rawdata, ok) {
			return nil
		}
	}
	return fmt.Errorf("[%c] %s [%s]", rawdata[1], rawdata[4:], command)
}

func (s *SingleRuntime) ExecuteWithResponse(command string) (string, error) {
	// Make sure to only execute a single command.
	if strings.ContainsAny(command, ";") {
		return "", ErrRuntimeInvalidChar
	}
	rawdata, err := s.ExecuteRaw(command)
	if err != nil {
		return "", fmt.Errorf("%w [%s]", err, command)
	}
	if len(rawdata) > 4 {
		switch rawdata[0:4] {
		case "[3]:", "[2]:", "[1]:", "[0]:":
			return "", fmt.Errorf("[%c] %s [%s]", rawdata[1], rawdata[4:], command)
		}
	}
	return rawdata, nil
}

func (s *SingleRuntime) ExecuteMaster(command string) (string, error) {
	// Make sure to only execute a single command.
	if strings.ContainsAny(command, ";") {
		return "", ErrRuntimeInvalidChar
	}
	// allow one retry if connection breaks temporarily
	return s.executeRaw(command, 1, masterSocket)
}

func (s *SingleRuntime) executeRaw(command string, retry int, socket socketType) (string, error) {
	result, retryable, err := s.readFromSocket(command, socket)
	if retryable && retry > 0 && !errors.Is(err, os.ErrDeadlineExceeded) {
		retry--
		return s.executeRaw(command, retry, socket)
	}
	return result, err
}
