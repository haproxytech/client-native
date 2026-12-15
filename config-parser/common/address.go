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
package common

import (
	"strconv"
	"strings"
)

// ParseAddress splits an HAProxy address into its host part and its optional
// port. The brackets are dropped from an IPv6 host: callers that write the
// address back must re-add them, see misc.SanitizeIPv6Address. A bracketed host
// without colons, such as ["$var"], keeps its brackets.
//
// HAProxy does not follow the IPv6 standard here. Without brackets the text
// after the last colon is always the port, so "2001:db8::1:80" is the address
// "2001:db8::1" with port 80, and only a bracketed "[2001:db8::1]" carries no
// port. That is why this cannot be decided with net/netip.
func ParseAddress(address string) (string, *int64) {
	family, rest := splitFamily(address)

	// [2001:db8::1] and [2001:db8::1]:80: brackets make the port explicit and
	// are the only way to write an IPv6 address without a port.
	if host, port, ok := parseBracketed(rest); ok {
		if !strings.Contains(host, ":") {
			// ["$var"]: the writer cannot tell this is an IPv6 address, so
			// the brackets must stay.
			host = "[" + host + "]"
		}
		return family + host, port
	}

	// host:port, and the unbracketed IPv6 form HAProxy tolerates where the part
	// after the last colon is the port: "::1:8080",
	// "fd00:6:48:c85:deb:f:62:4:443". A prefix length is not a port.
	if host, port, ok := splitPort(rest); ok {
		return family + host, port
	}

	return address, nil
}

// parseBracketed handles "[2001:db8::1]" and "[2001:db8::1]:80". Brackets are
// dropped from the returned host, so the caller gets the same host form as for
// an unbracketed address.
func parseBracketed(s string) (string, *int64, bool) {
	if !strings.HasPrefix(s, "[") {
		return "", nil, false
	}
	end := strings.IndexByte(s, ']')
	if end < 0 {
		return "", nil, false
	}
	host, rest := s[1:end], s[end+1:]
	if rest == "" {
		return host, nil, true
	}
	if !strings.HasPrefix(rest, ":") {
		return "", nil, false
	}
	if p, ok := parsePort(rest[1:]); ok {
		return host, &p, true
	}

	// "[::1]:99999" or "[::1]:http": not a port, so hand the token back
	// untouched instead of dropping everything after the bracket.
	return "", nil, false
}

// splitPort splits "host:port", using the last colon so that unbracketed IPv6
// addresses keep their own colons.
func splitPort(s string) (string, *int64, bool) {
	before, after, found := strings.CutLast(s, ":")
	if !found {
		return "", nil, false
	}
	p, ok := parsePort(after)
	if !ok {
		return "", nil, false
	}
	return before, &p, true
}

// splitFamily splits off the optional address family prefix HAProxy allows on
// some directives, e.g. "ipv6@2001:db8::1", "ipv4@127.0.0.1", "abns@foo",
// "unix@/var/run/haproxy.sock".
func splitFamily(s string) (string, string) {
	at := strings.IndexByte(s, '@')
	if at <= 0 || strings.ContainsAny(s[:at], ":/[]") {
		return "", s
	}
	return s[:at+1], s[at+1:]
}

func parsePort(s string) (int64, bool) {
	p, err := strconv.ParseUint(s, 10, 16)
	if err != nil {
		return 0, false
	}
	return int64(p), true
}
