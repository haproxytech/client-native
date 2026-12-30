// Copyright 2026 HAProxy Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package configs

import (
	"errors"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/require"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/config-parser/options"
)

func TestLongLineKeepsRestOfConfiguration(t *testing.T) {
	const limit = 64 * 1024 // default limit of bufio.Scanner
	for name, length := range map[string]int{
		"below the limit":     limit - 1,
		"at the limit":        limit,
		"far above the limit": 20 * limit,
	} {
		t.Run(name, func(t *testing.T) {
			comment := "  # "
			config := "backend a\n" + comment + strings.Repeat("x", length-len(comment)) + "\n  server s1 127.0.0.1:80\n\nbackend b\n  server s2 127.0.0.1:81\n"
			p, err := parser.New(options.String(config))
			require.NoError(t, err)
			// Do not print the whole configuration on a failure.
			result := strings.TrimLeft(p.String(), "\n")
			require.True(t, config == result, "%d of %d bytes left", len(result), len(config))
		})
	}
}

func TestReadErrorIsReturned(t *testing.T) {
	readErr := errors.New("read failed")
	reader := iotest.TimeoutReader(strings.NewReader("backend a\n"))
	_, err := parser.New(options.Reader(reader))
	require.ErrorIs(t, err, iotest.ErrTimeout)
	_, err = parser.New(options.Reader(iotest.ErrReader(readErr)))
	require.ErrorIs(t, err, readErr)
}
