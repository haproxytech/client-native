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
	"fmt"
	"strconv"
	"strings"
	"time"

	stderrors "errors"

	"github.com/haproxytech/client-native/v35/errors"
	"github.com/haproxytech/client-native/v35/misc"
	"github.com/haproxytech/client-native/v35/models"
)

// AddServer adds a new server to a backend
func (s *SingleRuntime) AddServer(backend, name, attributes string) error {
	cmd := fmt.Sprintf("add server %s/%s %s", backend, name, attributes)
	return s.Execute(cmd)
}

// DeleteServer removes a server from a backend
func (s *SingleRuntime) DeleteServer(backend, name string) error {
	cmd := fmt.Sprintf("del server %s/%s", backend, name)
	return s.Execute(cmd)
}

// SetServerAddr set ip [port] for server
func (s *SingleRuntime) SetServerAddr(backend, server string, ip string, port int) error {
	var cmd string
	if port > 0 {
		cmd = fmt.Sprintf("set server %s/%s addr %s port %d", backend, server, ip, port)
	} else {
		cmd = fmt.Sprintf("set server %s/%s addr %s", backend, server, ip)
	}
	return s.executeStrict(cmd, "changed from", "nothing changed", "no need to change")
}

// SetServerState set state for server
func (s *SingleRuntime) SetServerState(backend, server string, state string) error {
	if !ServerStateValid(state) {
		return stderrors.New("bad request")
	}
	cmd := fmt.Sprintf("set server %s/%s state %s", backend, server, state)
	return s.Execute(cmd)
}

// SetServerWeight set weight for server
func (s *SingleRuntime) SetServerWeight(backend, server string, weight string) error {
	if !ServerWeightValid(weight) {
		return stderrors.New("bad request")
	}
	cmd := fmt.Sprintf("set server %s/%s weight %s", backend, server, weight)
	return s.Execute(cmd)
}

// SetServerHealth set health for server
func (s *SingleRuntime) SetServerHealth(backend, server string, health string) error {
	if !ServerHealthValid(health) {
		return stderrors.New("bad request")
	}
	cmd := fmt.Sprintf("set server %s/%s health %s", backend, server, health)
	return s.Execute(cmd)
}

// EnableServerHealth enable health check for server
func (s *SingleRuntime) EnableServerHealth(backend, server string) error {
	cmd := fmt.Sprintf("enable health %s/%s", backend, server)
	return s.Execute(cmd)
}

// SetServerCheckPort set health heck port for server
func (s *SingleRuntime) SetServerCheckPort(backend, server string, port int) error {
	if port < 1 || port > 65535 {
		return stderrors.New("bad request")
	}
	return s.executeStrict(fmt.Sprintf("set server %s/%s check-port %d", backend, server, port))
}

// ShutdownSessionsServer terminates all the sessions attached to the server
func (s *SingleRuntime) ShutdownSessionsServer(backend, server string) error {
	return s.Execute(fmt.Sprintf("shutdown sessions server %s/%s", backend, server))
}

// WaitServerRemovable waits up to timeout for the server to become removable by DeleteServer
func (s *SingleRuntime) WaitServerRemovable(backend, server string, timeout time.Duration) error {
	if timeout < time.Millisecond {
		return stderrors.New("bad request")
	}
	return s.Execute(fmt.Sprintf("wait %dms srv-removable %s/%s", timeout.Milliseconds(), backend, server))
}

// SetServerMaxconn sets maxconn for server
func (s *SingleRuntime) SetServerMaxconn(backend, server string, maxconn int) error {
	if maxconn < 0 {
		return stderrors.New("bad request")
	}
	return s.Execute(fmt.Sprintf("set maxconn server %s/%s %d", backend, server, maxconn))
}

// SetServerAgentPort sets agent-port for server
func (s *SingleRuntime) SetServerAgentPort(backend, server string, port int) error {
	if port < 1 || port > 65535 {
		return stderrors.New("bad request")
	}
	return s.executeStrict(fmt.Sprintf("set server %s/%s agent-port %d", backend, server, port))
}

// SetServerCheckAddr sets check-addr [port] for server
func (s *SingleRuntime) SetServerCheckAddr(backend, server, addr string, port int) error {
	cmd := fmt.Sprintf("set server %s/%s check-addr %s", backend, server, addr)
	if port > 0 {
		cmd += fmt.Sprintf(" port %d", port)
	}
	return s.executeStrict(cmd)
}

// SetServerFqdn sets fqdn for server
func (s *SingleRuntime) SetServerFqdn(backend, server, fqdn string) error {
	cmd := fmt.Sprintf("set server %s/%s fqdn %s", backend, server, fqdn)
	rawdata, err := s.ExecuteWithResponse(cmd)
	if err != nil || len(rawdata) <= 4 || rawdata[0:4] != "[4]:" {
		return err
	}
	// HAProxy reports both success and failure of this command at warning severity
	if (strings.Contains(rawdata, "changed its FQDN") || strings.Contains(rawdata, "no need to change")) &&
		!strings.Contains(rawdata, "could not update") {
		return nil
	}
	return fmt.Errorf("[%c] %s [%s]", rawdata[1], rawdata[4:], cmd)
}

// EnableAgentCheck enable agent check for server
func (s *SingleRuntime) EnableAgentCheck(backend, server string) error {
	cmd := fmt.Sprintf("enable agent %s/%s", backend, server)
	return s.Execute(cmd)
}

// DisableAgentCheck disable agent check for server
func (s *SingleRuntime) DisableAgentCheck(backend, server string) error {
	cmd := fmt.Sprintf("disable agent %s/%s", backend, server)
	return s.Execute(cmd)
}

// EnableServer marks server as UP
func (s *SingleRuntime) EnableServer(backend, server string) error {
	cmd := fmt.Sprintf("enable server %s/%s", backend, server)
	return s.Execute(cmd)
}

// DisableServer marks server as DOWN for maintenance
func (s *SingleRuntime) DisableServer(backend, server string) error {
	cmd := fmt.Sprintf("disable server %s/%s", backend, server)
	return s.Execute(cmd)
}

// SetServerAgentAddr set agent-addr for server
func (s *SingleRuntime) SetServerAgentAddr(backend, server string, addr string) error {
	cmd := fmt.Sprintf("set server %s/%s agent-addr %s", backend, server, addr)
	return s.executeStrict(cmd)
}

// SetServerAgentSend set agent-send for server
func (s *SingleRuntime) SetServerAgentSend(backend, server string, send string) error {
	cmd := fmt.Sprintf("set server %s/%s agent-send %s", backend, server, send)
	return s.Execute(cmd)
}

// SetServerSSL set ssl for server
func (s *SingleRuntime) SetServerSSL(backend, server string, ssl string) error {
	cmd := fmt.Sprintf("set server %s/%s ssl %s", backend, server, ssl)
	return s.Execute(cmd)
}

// GetServersState returns servers runtime state
func (s *SingleRuntime) GetServersState(backend string) (models.RuntimeServers, error) {
	cmd := "show servers state " + backend
	result, err := s.ExecuteWithResponse(cmd)
	if err != nil {
		return nil, err
	}
	return parseRuntimeServers(result)
}

// GetServersState returns server runtime state
func (s *SingleRuntime) GetServerState(backend, server string) (*models.RuntimeServer, error) {
	cmd := "show servers state " + backend
	result, err := s.ExecuteWithResponse(cmd)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(result, "\n")
	if strings.TrimSpace(lines[0]) != "1" {
		return nil, stderrors.New("unsupported output format version, supporting format version 1")
	}

	for _, line := range lines {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "1" {
			continue
		}
		fields := strings.Split(line, " ")
		if fields[3] != server {
			continue
		}
		return parseRuntimeServer(line), nil
	}
	return nil, fmt.Errorf("server state for %s/%s: %w", backend, server, errors.ErrNotFound)
}

func parseRuntimeServers(output string) (models.RuntimeServers, error) {
	lines := strings.Split(output, "\n")
	result := models.RuntimeServers{}

	if strings.TrimSpace(lines[0]) != "1" {
		return nil, stderrors.New("unsupported output format version, supporting format version 1")
	}
	for _, line := range lines[1:] {
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") || strings.TrimSpace(line) == "1" {
			continue
		}
		result = append(result, parseRuntimeServer(line))
	}
	return result, nil
}

func parseInt64P(s string) *int64 {
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return nil
	}
	return &v
}

func parseRuntimeServer(line string) *models.RuntimeServer {
	fields := strings.Split(line, " ")

	if len(fields) < 25 {
		return nil
	}

	backendID := parseInt64P(fields[0])

	p, err := strconv.ParseInt(fields[18], 10, 64)
	var port *int64
	if err == nil {
		port = &p
	}

	w, err := strconv.ParseInt(fields[7], 10, 64)
	var weight *int64
	if err == nil {
		weight = &w
	}

	uweight := parseInt64P(fields[7])
	iweight := parseInt64P(fields[8])
	lastTimeChange := parseInt64P(fields[9])
	checkStatus := parseInt64P(fields[10])
	checkResult := parseInt64P(fields[11])
	checkHealth := parseInt64P(fields[12])
	checkState := parseInt64P(fields[13])
	agentState := parseInt64P(fields[14])
	backendForcedID := parseInt64P(fields[15])
	forcedID := parseInt64P(fields[16])
	checkPort := parseInt64P(fields[21])
	agentPort := parseInt64P(fields[24])

	useSslVal := fields[20] == "1"
	useSsl := &useSslVal

	admState, _ := misc.GetServerAdminState(fields[6])

	var opState string
	switch fields[5] {
	case "0":
		opState = "down"
	case "3":
		opState = "stopping"
	case "1", "2":
		opState = "up"
	}

	return &models.RuntimeServer{
		BackendID:        backendID,
		BackendName:      fields[1],
		Name:             fields[3],
		Address:          fields[4],
		Port:             port,
		ID:               fields[2],
		AdminState:       admState,
		OperationalState: opState,
		Weight:           weight,
		Uweight:          uweight,
		Iweight:          iweight,
		LastTimeChange:   lastTimeChange,
		CheckStatus:      checkStatus,
		CheckResult:      checkResult,
		CheckHealth:      checkHealth,
		CheckState:       checkState,
		AgentState:       agentState,
		BackendForcedID:  backendForcedID,
		ForcedID:         forcedID,
		Fqdn:             fields[17],
		Srvrecord:        fields[19],
		UseSsl:           useSsl,
		CheckPort:        checkPort,
		CheckAddr:        fields[22],
		AgentAddr:        fields[23],
		AgentPort:        agentPort,
	}
}
