/*
Copyright 2026 HAProxy Technologies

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
package configs //nolint:testpackage

import (
	"slices"
	"strings"
	"testing"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

// The loggers sections are declared last on purpose: "log to" only finds the
// ones declared above it, so they have to be written first.
const loggersConfig = `
global
  log to app
  log stdout format raw local0

defaults base
  log to app

frontend fe from base
  log to app,audit # both
  http-request do-log profile prof to audit if TRUE

loggers audit # audit trail
  log 127.0.0.1:515 len 2048 format rfc5424 sample 1-3:10 profile prof local1 notice err
  no log

loggers app
  log 127.0.0.1:514 local0
`

func TestLoggersSections(t *testing.T) {
	p, err := parser.New()
	if err != nil {
		t.Fatal(err)
	}
	if err = p.Process(strings.NewReader(loggersConfig)); err != nil {
		t.Fatal(err)
	}

	names, err := p.SectionsGet(parser.Loggers)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"app", "audit"}; !slices.Equal(names, want) {
		t.Fatalf("loggers sections = %v, want %v", names, want)
	}

	data, err := p.Get(parser.Loggers, "audit", "log")
	if err != nil {
		t.Fatal(err)
	}
	logs, ok := data.([]types.Log)
	if !ok || len(logs) != 2 {
		t.Fatalf("audit log lines = %#v, want 2 of them", data)
	}
	if logs[0].Address != "127.0.0.1:515" || logs[0].Profile != "prof" || !logs[1].NoLog {
		t.Fatalf("unexpected audit log lines %#v", logs)
	}

	data, err = p.Get(parser.Frontends, "fe", "log")
	if err != nil {
		t.Fatal(err)
	}
	logs, ok = data.([]types.Log)
	if !ok || len(logs) != 1 || !slices.Equal(logs[0].Loggers, []string{"app", "audit"}) || logs[0].Comment != "both" {
		t.Fatalf("unexpected frontend log lines %#v", data)
	}

	out := p.String()
	for _, line := range strings.Split(strings.TrimSpace(loggersConfig), "\n") {
		if !strings.Contains(out, "\n"+line+"\n") {
			t.Errorf("line %q is missing from\n%s", line, out)
		}
	}
	// the first use is the one in global
	if strings.Index(out, "log to ") < strings.Index(out, "\nloggers audit ") {
		t.Errorf("loggers sections are written after their first use:\n%s", out)
	}
}

// A loggers section is written after the ones its "log to" lines name, and by
// name otherwise.
func TestLoggersSectionsOrder(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   []string
	}{
		{"by name", "loggers b\n  log stdout local0\nloggers a\n  log stdout local0\n", []string{"a", "b"}},
		{"named sections first", `
loggers a
  log to z
loggers b
  log stdout local0
loggers c
  log stdout local0
  log to b,a
loggers z
  log stdout local0
`, []string{"b", "z", "a", "c"}},
		{"cycle and unknown name", `
loggers a
  log to b,missing
loggers b
  log to a
loggers c
  log to c
`, []string{"b", "c", "a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p, err := parser.New()
			if err != nil {
				t.Fatal(err)
			}
			if err = p.Process(strings.NewReader(tt.config)); err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, line := range strings.Split(p.String(), "\n") {
				if name, found := strings.CutPrefix(line, "loggers "); found {
					got = append(got, name)
				}
			}
			if !slices.Equal(got, tt.want) {
				t.Errorf("loggers sections written as %v, want %v", got, tt.want)
			}
		})
	}
}
