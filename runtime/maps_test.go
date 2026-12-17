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

package runtime

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/haproxytech/client-native/v5/models"
	"github.com/stretchr/testify/require"

	native_errors "github.com/haproxytech/client-native/v5/errors"
)

func TestParseMapEntriesFromFileLongLine(t *testing.T) {
	long := strings.Repeat("x", 70000)
	entries := parseMapEntriesFromFile(strings.NewReader("a 1\nb "+long+"\nc 3\n"), false)
	require.Len(t, entries, 3)
	require.True(t, entries[1].Value == long, "long value changed")
	require.Equal(t, &models.MapEntry{Key: "c", Value: "3"}, entries[2])
}

// Regression test for values containing spaces.
// Runtime `show map <file>` output lines are: "<id> <key> <value...>".
// The value is everything after the key and must keep its internal spaces,
// and a key-only entry must be kept with an empty value.
func TestParseMapEntriesKeepsSpacesInValue(t *testing.T) {
	output := strings.Join([]string{
		"# id (file) description",
		"0x56310b5da3a0 /mykey value with spaces",
		"0x56310b5da3b0 example.com web-farm",
		"0x56310b5da3c0 /padded a  b",
		"0x56310b5da3d0 keyonly ",
		"",
	}, "\n")

	entries := ParseMapEntries(output, true)
	if len(entries) != 4 {
		t.Fatalf("expected 4 entries, got %d: %#v", len(entries), entries)
	}

	if entries[0].ID != "0x56310b5da3a0" {
		t.Errorf("ID = %q, want %q", entries[0].ID, "0x56310b5da3a0")
	}
	if entries[0].Key != "/mykey" {
		t.Errorf("Key = %q, want %q", entries[0].Key, "/mykey")
	}
	if entries[0].Value != "value with spaces" {
		t.Errorf("Value = %q, want %q", entries[0].Value, "value with spaces")
	}
	if entries[1].Value != "web-farm" {
		t.Errorf("Value = %q, want %q", entries[1].Value, "web-farm")
	}
	// HAProxy keeps the value verbatim, including runs of spaces.
	if entries[2].Key != "/padded" || entries[2].Value != "a  b" {
		t.Errorf("entry = %#v, want /padded -> %q", entries[2], "a  b")
	}
	// A key-only line is a valid entry with an empty value; dropping it would
	// delete it from the file on the next sync.
	if entries[3].Key != "keyonly" || entries[3].Value != "" {
		t.Errorf("entry = %#v, want keyonly -> %q", entries[3], "")
	}
}

// Same for on-disk map files, whose lines are "<key> <value...>".
func TestParseMapEntriesFromFileKeepsSpacesInValue(t *testing.T) {
	entries := parseMapEntriesFromFile(strings.NewReader("# comment\n/mykey value with spaces\n\n/padded a  b\nkeyonly\nexample.com web-farm\n"), false)
	if len(entries) != 4 {
		t.Fatalf("expected 4 entries, got %d: %#v", len(entries), entries)
	}
	if entries[0].Key != "/mykey" || entries[0].Value != "value with spaces" {
		t.Errorf("first entry = %#v, want /mykey -> %q", entries[0], "value with spaces")
	}
	if entries[1].Key != "/padded" || entries[1].Value != "a  b" {
		t.Errorf("second entry = %#v, want /padded -> %q", entries[1], "a  b")
	}
	if entries[2].Key != "keyonly" || entries[2].Value != "" {
		t.Errorf("third entry = %#v, want keyonly -> %q", entries[2], "")
	}
	if entries[3].Key != "example.com" || entries[3].Value != "web-farm" {
		t.Errorf("fourth entry = %#v, want example.com -> web-farm", entries[3])
	}
}

// mapCommands filters the mock's recorded commands down to the map runtime
// commands, ignoring startup probes such as the initial "help" sent by Init.
func mapCommands(cmds []string) []string {
	var out []string
	for _, c := range cmds {
		for _, p := range []string{"add map ", "set map ", "del map ", "get map "} {
			if strings.HasPrefix(c, p) {
				out = append(out, c)
				break
			}
		}
	}
	return out
}

func TestEscapeRuntimeArg(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "plain", in: "plain", want: "plain"},
		{name: "spaces", in: "value with spaces", want: `value\ with\ spaces`},
		{name: "tab", in: "a\tb", want: "a\\\tb"},
		{name: "backslash", in: `back\slash`, want: `back\\slash`},
		{name: "heredoc marker", in: "a <<", want: `a\ \<\<`},
		{name: "angle brackets", in: "<<x>>", want: `\<\<x>>`},
		{name: "newline rejected", in: "a\nb", wantErr: true},
		{name: "carriage return rejected", in: "a\rb", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := escapeRuntimeArg(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("escapeRuntimeArg(%q) error = %v, wantErr %v", tt.in, err, tt.wantErr)
			}
			if tt.wantErr {
				// The API answers 400 for a client error, which it can only do if the
				// error also carries native_errors.ErrGeneral.
				if !errors.Is(err, ErrRuntimeInvalidChar) || !errors.Is(err, native_errors.ErrGeneral) {
					t.Errorf("escapeRuntimeArg(%q) error = %v, want ErrRuntimeInvalidChar and ErrGeneral", tt.in, err)
				}
				return
			}
			if got != tt.want {
				t.Errorf("escapeRuntimeArg(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

// Runtime add map/set map get key and value as single CLI tokens. Spaces must be
// backslash-escaped or HAProxy truncates the value at the first space.
func TestAddMapEntryEscapesKeyAndValue(t *testing.T) {
	haProxy := NewHAProxyMock(t)
	haProxy.Start()
	defer haProxy.Stop()

	const name = "/etc/haproxy/maps/hosts.map"
	haProxy.SetResponses(&map[string]string{
		// not found -> no existing entry, AddMapEntry proceeds
		"get map " + name + " my\\ key\n": "type=str, case=sensitive, found=no\n",
	})

	s := &SingleRuntime{}
	if err := s.Init(haProxy.Addr().String(), -1, -1); err != nil {
		t.Fatal(err)
	}

	if err := s.AddMapEntry(name, "my key", "value with spaces"); err != nil {
		t.Fatalf("AddMapEntry() error = %v", err)
	}

	want := []string{
		"get map " + name + " my\\ key\n",
		"add map " + name + " my\\ key value\\ with\\ spaces\n",
	}
	if got := mapCommands(haProxy.Commands()); !reflect.DeepEqual(got, want) {
		t.Errorf("commands = %q, want %q", got, want)
	}
}

func TestSetDeleteGetMapEntryEscapeKeyAndValue(t *testing.T) {
	haProxy := NewHAProxyMock(t)
	haProxy.Start()
	defer haProxy.Stop()

	const name = "/etc/haproxy/maps/hosts.map"
	haProxy.SetResponses(&map[string]string{
		"get map " + name + " my\\ key\n": `type=str, case=sensitive, found=yes, idx=list, key="my key", value="old", type="str"` + "\n",
	})

	s := &SingleRuntime{}
	if err := s.Init(haProxy.Addr().String(), -1, -1); err != nil {
		t.Fatal(err)
	}

	if err := s.SetMapEntry(name, "my key", "value with spaces"); err != nil {
		t.Fatalf("SetMapEntry() error = %v", err)
	}
	if err := s.DeleteMapEntry(name, "my key"); err != nil {
		t.Fatalf("DeleteMapEntry() error = %v", err)
	}
	e, err := s.GetMapEntry(name, "my key")
	if err != nil {
		t.Fatalf("GetMapEntry() error = %v", err)
	}
	if e.Key != "my key" || e.Value != "old" {
		t.Errorf("GetMapEntry() = %#v, want my key -> old", e)
	}

	want := []string{
		"set map " + name + " my\\ key value\\ with\\ spaces\n",
		"del map " + name + " my\\ key\n",
		"get map " + name + " my\\ key\n",
	}
	if got := mapCommands(haProxy.Commands()); !reflect.DeepEqual(got, want) {
		t.Errorf("commands = %q, want %q", got, want)
	}
}

// A plain single-token key/value must produce exactly the legacy command, i.e.
// escaping is a no-op when there is nothing to escape.
func TestSingleWordMapEntryCommandsUnchanged(t *testing.T) {
	haProxy := NewHAProxyMock(t)
	haProxy.Start()
	defer haProxy.Stop()

	const name = "/etc/haproxy/maps/hosts.map"
	haProxy.SetResponses(&map[string]string{
		"get map " + name + " key1\n": "type=str, case=sensitive, found=no\n",
	})

	s := &SingleRuntime{}
	if err := s.Init(haProxy.Addr().String(), -1, -1); err != nil {
		t.Fatal(err)
	}

	if err := s.AddMapEntry(name, "key1", "value1"); err != nil {
		t.Fatalf("AddMapEntry() error = %v", err)
	}
	if err := s.SetMapEntry(name, "key1", "value2"); err != nil {
		t.Fatalf("SetMapEntry() error = %v", err)
	}
	if err := s.DeleteMapEntry(name, "key1"); err != nil {
		t.Fatalf("DeleteMapEntry() error = %v", err)
	}

	want := []string{
		"get map " + name + " key1\n",
		"add map " + name + " key1 value1\n",
		"set map " + name + " key1 value2\n",
		"del map " + name + " key1\n",
	}
	if got := mapCommands(haProxy.Commands()); !reflect.DeepEqual(got, want) {
		t.Errorf("commands = %q, want %q", got, want)
	}
}

// A last word starting with "<<" switches HAProxy's runtime CLI into payload
// (heredoc) mode: it waits for a payload that never comes and drops the command
// at timeout, which Execute then reports as success because the answer is empty.
// '<' must therefore be escaped so such values reach the map as plain tokens.
func TestAddMapEntryEscapesHeredocMarker(t *testing.T) {
	haProxy := NewHAProxyMock(t)
	haProxy.Start()
	defer haProxy.Stop()

	const name = "/etc/haproxy/maps/hosts.map"
	haProxy.SetResponses(&map[string]string{
		// not found -> no existing entry, AddMapEntry proceeds
		"get map " + name + " k\\<\\<\n": "type=str, case=sensitive, found=no\n",
	})

	s := &SingleRuntime{}
	if err := s.Init(haProxy.Addr().String(), -1, -1); err != nil {
		t.Fatal(err)
	}

	if err := s.AddMapEntry(name, "k<<", "a <<"); err != nil {
		t.Fatalf("AddMapEntry() error = %v", err)
	}

	want := []string{
		"get map " + name + " k\\<\\<\n",
		"add map " + name + " k\\<\\< a\\ \\<\\<\n",
	}
	if got := mapCommands(haProxy.Commands()); !reflect.DeepEqual(got, want) {
		t.Errorf("commands = %q, want %q", got, want)
	}
}

// HAProxy's `get map` reply is a single line such as:
//
//	type=str, case=sensitive, found=yes, idx=list, key="k2", value="hello, world", type="str"
//
// Key and value are quoted but not escaped, so splitting on ',' and '=' cuts
// ordinary sentences short and makes keys containing '=' impossible to find.
func TestGetMapEntryParsesQuotedResponse(t *testing.T) {
	haProxy := NewHAProxyMock(t)
	haProxy.Start()
	defer haProxy.Stop()

	const name = "/etc/haproxy/maps/hosts.map"
	prefix := "type=str, case=sensitive, found=yes, idx=list, "
	haProxy.SetResponses(&map[string]string{
		"get map " + name + " dGVzdA==\n": prefix + `key="dGVzdA==", value="hello, world", type="str"` + "\n",
		"get map " + name + " k1\n":       prefix + `key="k1", value="a=b, c", type="str"` + "\n",
		"get map " + name + " k2\n":       prefix + `key="k2", value="say "hi"", type="str"` + "\n",
		"get map " + name + " keyonly\n":  prefix + `key="keyonly", value="", type="str"` + "\n",
		"get map " + name + " missing\n":  "type=str, case=sensitive, found=no\n",
	})

	s := &SingleRuntime{}
	if err := s.Init(haProxy.Addr().String(), -1, -1); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		id    string
		key   string
		value string
		found bool
	}{
		{id: "dGVzdA==", key: "dGVzdA==", value: "hello, world", found: true},
		{id: "k1", key: "k1", value: "a=b, c", found: true},
		{id: "k2", key: "k2", value: `say "hi"`, found: true},
		{id: "keyonly", key: "keyonly", value: "", found: true},
		{id: "missing", found: false},
	}
	for _, tt := range tests {
		t.Run(tt.id, func(t *testing.T) {
			e, err := s.GetMapEntry(name, tt.id)
			if !tt.found {
				if !errors.Is(err, native_errors.ErrNotFound) {
					t.Fatalf("GetMapEntry(%q) error = %v, want ErrNotFound", tt.id, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("GetMapEntry(%q) error = %v", tt.id, err)
			}
			if e.Key != tt.key || e.Value != tt.value {
				t.Errorf("GetMapEntry(%q) = %#v, want %q -> %q", tt.id, e, tt.key, tt.value)
			}
		})
	}
}
