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

package misc

import "testing"

func TestParseBindAddress(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		wantHost string
		wantPort string
		wantErr  bool
	}{
		// environment variables
		{"env variable without port", "$HAPROXY_ADDR", "$HAPROXY_ADDR", "", false},
		{"quoted env variable without port", `"$HAPROXY_ADDR"`, `"$HAPROXY_ADDR"`, "", false},
		{"env variable with port", "$HAPROXY_ADDR:8080", "$HAPROXY_ADDR", "8080", false},
		{"quoted env variable with port", `"$HAPROXY_ADDR":8080`, `"$HAPROXY_ADDR"`, "8080", false},

		// paths and special prefixes without a port
		{"unix socket path", "/var/run/haproxy.sock", "/var/run/haproxy.sock", "", false},
		{"unix abstract socket", "unix@/var/run/haproxy.sock", "unix@/var/run/haproxy.sock", "", false},
		{"abstract namespace socket", "abns@haproxy", "abns@haproxy", "", false},
		{"file descriptor", "fd@1", "fd@1", "", false},
		{"socket pair", "sockpair@2", "sockpair@2", "", false},

		// IPv6
		{"ipv6 with brackets", "ipv6@[::1]:8080", "ipv6@::1", "8080", false},
		{"udp6 with brackets", "udp6@[2001:db8::1]:53", "udp6@2001:db8::1", "53", false},
		{"quic6 wildcard", "quic6@[::]:443", "quic6@::", "443", false},
		{"bracketed ipv6 without prefix", "[::1]:8080", "::1", "8080", false},
		{"ipv6 without brackets", "ipv6@::1:8080", "ipv6@::1", "8080", false},
		{"ipv6 without prefix and brackets", "::1:8080", "::1", "8080", false},
		{"ipv6 missing port", "ipv6@[::1]", "", "", true},

		// IPv4
		{"ipv4", "ipv4@127.0.0.1:8080", "ipv4@127.0.0.1", "8080", false},
		{"udp4", "udp4@127.0.0.1:53", "udp4@127.0.0.1", "53", false},
		{"quicv4", "quicv4@10.0.0.1:443", "quicv4@10.0.0.1", "443", false},
		{"ipv4 missing port", "ipv4@127.0.0.1", "", "", true},

		// hostnames
		{"hostname and port", "example.com:8080", "example.com", "8080", false},
		{"localhost and port", "localhost:80", "localhost", "80", false},
		{"hostname missing port", "example.com", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotHost, gotPort, err := ParseBindAddress(tt.path)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("ParseBindAddress(%q) expected an error, got host=%q port=%q", tt.path, gotHost, gotPort)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseBindAddress(%q) unexpected error: %v", tt.path, err)
			}
			if gotHost != tt.wantHost {
				t.Errorf("ParseBindAddress(%q) host = %q, want %q", tt.path, gotHost, tt.wantHost)
			}
			if gotPort != tt.wantPort {
				t.Errorf("ParseBindAddress(%q) port = %q, want %q", tt.path, gotPort, tt.wantPort)
			}
		})
	}
}

func TestSanitizeIPv6Address(t *testing.T) {
	tests := map[string]string{
		"10.0.0.1":           "10.0.0.1",
		"example.com":        "example.com",
		"::1":                "[::1]",
		"[::1]":              "[::1]",
		"ipv4@10.0.0.1":      "ipv4@10.0.0.1",
		"ipv6@::1":           "ipv6@[::1]",
		"ipv6@[::1]":         "ipv6@[::1]",
		"ipv6@example.com":   "ipv6@[example.com]",
		"tcp6@::1":           "tcp6@[::1]",
		"tcp6@[::1]":         "tcp6@[::1]",
		"mptcp6@::1":         "mptcp6@[::1]",
		"stream+ipv6@::1":    "stream+ipv6@[::1]",
		"unix@/run/h.sock":   "unix@/run/h.sock",
		`"$ip"`:              `"$ip"`,
		`"[${ip-::1}]:8000"`: `"[${ip-::1}]:8000"`,
	}
	for addr, want := range tests {
		if got := SanitizeIPv6Address(addr); got != want {
			t.Errorf("SanitizeIPv6Address(%q) = %q, want %q", addr, got, want)
		}
	}
}
