// Copyright 2025 HAProxy Technologies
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

package configuration

import (
	"testing"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
)

func TestServerAddressRoundTrip(t *testing.T) {
	config := `backend b
  server s1 2001:db8::1:80
  server s2 ::1:8080
  server s3 quic6@[::1]
  server s4 [2001:db8::1]
  server s5 10.0.0.1:80
  server s6 fd00:6:48:c85:deb:f:62:4:44300
  server s7 tcp6@[::1]:80
`
	tests := []struct {
		name        string
		wantAddress string
		wantPort    int64 // 0 when there is no port
		wantWritten string
	}{
		{
			// HAProxy reads the last group as the port, it must not be lost.
			name:        "ipv6 compressed with port",
			wantAddress: "2001:db8::1",
			wantPort:    80,
			wantWritten: "[2001:db8::1]:80",
		},
		{
			name:        "ipv6 loopback with port",
			wantAddress: "::1",
			wantPort:    8080,
			wantWritten: "[::1]:8080",
		},
		{
			// The family prefix must survive, otherwise the QUIC server
			// silently becomes a TCP one.
			name:        "quic family without port",
			wantAddress: "quic6@::1",
			wantPort:    0,
			wantWritten: "quic6@[::1]",
		},
		{
			name:        "ipv6 with brackets without port",
			wantAddress: "2001:db8::1",
			wantPort:    0,
			wantWritten: "[2001:db8::1]",
		},
		{
			name:        "ipv4 with port",
			wantAddress: "10.0.0.1",
			wantPort:    80,
			wantWritten: "10.0.0.1:80",
		},
		{
			name:        "port above 32767",
			wantAddress: "fd00:6:48:c85:deb:f:62:4",
			wantPort:    44300,
			wantWritten: "[fd00:6:48:c85:deb:f:62:4]:44300",
		},
		{
			name:        "tcp6 family with port",
			wantAddress: "tcp6@::1",
			wantPort:    80,
			wantWritten: "tcp6@[::1]:80",
		},
	}

	p, err := parser.New(parser_options.String(config))
	if err != nil {
		t.Fatal(err)
	}
	servers, err := ParseServers("backend", "b", p)
	if err != nil {
		t.Fatal(err)
	}
	if len(servers) != len(tests) {
		t.Fatalf("got %d servers, want %d", len(servers), len(tests))
	}

	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := servers[i]
			if server.Address != tt.wantAddress {
				t.Fatalf("address = %q, want %q", server.Address, tt.wantAddress)
			}
			gotPort := int64(0)
			if server.Port != nil {
				gotPort = *server.Port
			}
			if gotPort != tt.wantPort {
				t.Fatalf("port = %d, want %d", gotPort, tt.wantPort)
			}
			if written := SerializeServer(*server, nil).Address; written != tt.wantWritten {
				t.Fatalf("written address = %q, want %q", written, tt.wantWritten)
			}
		})
	}
}
