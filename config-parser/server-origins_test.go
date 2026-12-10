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

package parser_test

import (
	"slices"
	"testing"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/config-parser/options"
)

func TestServerOrigins(t *testing.T) {
	p, err := parser.New(options.String(`backend b
  server s1 127.0.0.1:80 from srv:other/x
  default-server name pool from be:other
  server-template tp 1-2 example.com from srv:be/tp_1 check
`))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		attribute string
		want      []string
	}{
		{"server", []string{"srv:other/x"}},
		{"default-server", []string{"be:other"}},
		{"server-template", []string{"srv:be/tp_1"}},
	} {
		data, err := p.Get(parser.Backends, "b", tc.attribute, false)
		if err != nil {
			t.Fatalf("%s: %v", tc.attribute, err)
		}
		if got := parser.ServerOrigins(data); !slices.Equal(got, tc.want) {
			t.Errorf("%s: got %v, want %v", tc.attribute, got, tc.want)
		}
	}
}
