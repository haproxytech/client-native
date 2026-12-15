/*
Copyright 2019 HAProxy Technologies

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package common //nolint:testpackage

import "testing"

func TestParseAddress(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		want     string
		wantPort *int64
	}{
		{
			name:     "ipv4 with port",
			input:    "10.1.1.2:8080",
			want:     "10.1.1.2",
			wantPort: int64Ptr(8080),
		},
		{
			name:     "ipv4 without port",
			input:    "10.1.1.2",
			want:     "10.1.1.2",
			wantPort: nil,
		},
		{
			name:     "ipv6 with brackets",
			input:    "[fd00:6:48:c85:deb:f:62:4]:80",
			want:     "fd00:6:48:c85:deb:f:62:4",
			wantPort: int64Ptr(80),
		},
		{
			name:     "ipv6 without brackets with port",
			input:    "fd00:6:48:c85:deb:f:62:4:443",
			want:     "fd00:6:48:c85:deb:f:62:4",
			wantPort: int64Ptr(443),
		},
		{
			// HAProxy takes the text after the last colon as the port, so the
			// compressed form is an address plus port and not a full address.
			name:     "ipv6 compressed with port",
			input:    "2001:db8::1:80",
			want:     "2001:db8::1",
			wantPort: int64Ptr(80),
		},
		{
			name:     "ipv6 loopback with port",
			input:    "::1:8080",
			want:     "::1",
			wantPort: int64Ptr(8080),
		},
		{
			// Ports above 32767 used to be dropped.
			name:     "ipv6 with port above 32767",
			input:    "fd00:6:48:c85:deb:f:62:4:44300",
			want:     "fd00:6:48:c85:deb:f:62:4",
			wantPort: int64Ptr(44300),
		},
		{
			name:     "ipv6 with zone and port",
			input:    "fe80::1%eth0:8080",
			want:     "fe80::1%eth0",
			wantPort: int64Ptr(8080),
		},
		{
			name:     "ipv6 prefix is not a port",
			input:    "2001:db8::/32",
			want:     "2001:db8::/32",
			wantPort: nil,
		},
		{
			name:     "ipv4 prefix is not a port",
			input:    "10.0.0.0/8",
			want:     "10.0.0.0/8",
			wantPort: nil,
		},
		{
			name:     "ipv6 with brackets without port",
			input:    "[fd00:6:48:c85:deb:f:62:4]",
			want:     "fd00:6:48:c85:deb:f:62:4",
			wantPort: nil,
		},
		{
			name:     "ipv6 with brackets and out of range port",
			input:    "[::1]:99999",
			want:     "[::1]:99999",
			wantPort: nil,
		},
		{
			name:     "family prefix with brackets and port",
			input:    "ipv6@[2001:db8::1]:8000",
			want:     "ipv6@2001:db8::1",
			wantPort: int64Ptr(8000),
		},
		{
			name:     "family prefix with brackets without port",
			input:    "ipv6@[::1]",
			want:     "ipv6@::1",
			wantPort: nil,
		},
		{
			name:     "quic family prefix with brackets without port",
			input:    "quic6@[::1]",
			want:     "quic6@::1",
			wantPort: nil,
		},
		{
			// The colons are hidden in the variable, so the writer would
			// not add the brackets back.
			name:     "variable with brackets and port",
			input:    `["$ip6"]:8000`,
			want:     `["$ip6"]`,
			wantPort: int64Ptr(8000),
		},
		{
			name:     "variable with brackets without port",
			input:    `["$ip6"]`,
			want:     `["$ip6"]`,
			wantPort: nil,
		},
		{
			name:     "family prefix and variable with brackets",
			input:    `ipv6@["$ip6"]`,
			want:     `ipv6@["$ip6"]`,
			wantPort: nil,
		},
		{
			name:     "ipv6 without port",
			input:    "fd00:6:48:c85:deb:f:62:a123",
			want:     "fd00:6:48:c85:deb:f:62:a123",
			wantPort: nil,
		},
		{
			name:     "socket path",
			input:    "/var/run/test_socket",
			want:     "/var/run/test_socket",
			wantPort: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotAddress, gotPort := ParseAddress(tt.input)
			if gotAddress != tt.want {
				t.Fatalf("ParseAddress(%q) address = %q, want %q", tt.input, gotAddress, tt.want)
			}
			if gotPort == nil && tt.wantPort == nil {
				return
			}
			if gotPort == nil || tt.wantPort == nil {
				t.Fatalf("ParseAddress(%q) port = %v, want %v", tt.input, gotPort, tt.wantPort)
			}
			if *gotPort != *tt.wantPort {
				t.Fatalf("ParseAddress(%q) port = %d, want %d", tt.input, *gotPort, *tt.wantPort)
			}
		})
	}
}

func int64Ptr(v int64) *int64 {
	return &v
}
