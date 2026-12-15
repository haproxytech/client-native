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

package parsers //nolint:testpackage

import (
	"strings"
	"testing"
)

func TestSourceRoundTrip(t *testing.T) {
	tests := []struct {
		line string
		want string
	}{
		{
			line: "source 10.0.0.1",
			want: "source 10.0.0.1",
		},
		{
			line: "source 10.0.0.1:8000",
			want: "source 10.0.0.1:8000",
		},
		{
			line: "source [2001:db8::1]",
			want: "source [2001:db8::1]",
		},
		{
			line: "source [2001:db8::1]:80",
			want: "source [2001:db8::1]:80",
		},
		{
			// HAProxy reads the last group as the port, so this is an address
			// with a port and the port must not be lost.
			line: "source 2001:db8::1:80",
			want: "source [2001:db8::1]:80",
		},
		{
			line: "source ipv6@[2001:db8::1]",
			want: "source ipv6@[2001:db8::1]",
		},
		{
			line: "source ipv6@[2001:db8::1]:80",
			want: "source ipv6@[2001:db8::1]:80",
		},
		{
			line: "source quic6@[::1]:443",
			want: "source quic6@[::1]:443",
		},
		{
			line: "source tcp6@[::1]:80",
			want: "source tcp6@[::1]:80",
		},
		{
			line: "source stream+ipv6@[::1]",
			want: "source stream+ipv6@[::1]",
		},
		{
			line: `source "[${ip6-::1}]:8000"`,
			want: `source "[${ip6-::1}]:8000"`,
		},
		{
			// HAProxy expands the variable to a bare IPv6 address, which is
			// only valid inside the brackets.
			line: `source ["$ip6"]`,
			want: `source ["$ip6"]`,
		},
		{
			line: `source ["$ip6"]:8000`,
			want: `source ["$ip6"]:8000`,
		},
		{
			line: `source "[$ip6]:8000"`,
			want: `source "[$ip6]:8000"`,
		},
		{
			line: `source "$ip4"`,
			want: `source "$ip4"`,
		},
		{
			line: `source 10.0.0.1 usesrc ["$ip6"]`,
			want: `source 10.0.0.1 usesrc ["$ip6"]`,
		},
		{
			line: "source 10.0.0.1 usesrc [2001:db8::1]:8000",
			want: "source 10.0.0.1 usesrc [2001:db8::1]:8000",
		},
		{
			line: "source 10.0.0.1 usesrc 10.0.0.2:8000",
			want: "source 10.0.0.1 usesrc 10.0.0.2:8000",
		},
	}

	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			s := &Source{}
			if _, err := s.Parse(tt.line, strings.Fields(tt.line), ""); err != nil {
				t.Fatalf("Parse(%q) error: %v", tt.line, err)
			}
			lines, err := s.Result()
			if err != nil {
				t.Fatalf("Result() error: %v", err)
			}
			if got := lines[0].Data; got != tt.want {
				t.Fatalf("Parse(%q) writes %q, want %q", tt.line, got, tt.want)
			}
		})
	}
}

func TestSourcePortRemoved(t *testing.T) {
	s := &Source{}
	if _, err := s.Parse("source [2001:db8::1]:8000", strings.Fields("source [2001:db8::1]:8000"), ""); err != nil {
		t.Fatalf("Parse error: %v", err)
	}
	s.data.Port = 0
	lines, err := s.Result()
	if err != nil {
		t.Fatalf("Result() error: %v", err)
	}
	if want := "source [2001:db8::1]"; lines[0].Data != want {
		t.Fatalf("writes %q, want %q", lines[0].Data, want)
	}
}
