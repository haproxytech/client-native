// Copyright 2026 HAProxy Technologies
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

package configuration

import (
	"testing"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
	"github.com/haproxytech/client-native/v35/config-parser/types"
	cfg_options "github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func TestUnnamedSelfOriginKeepsAccumulatedSettings(t *testing.T) {
	p, err := parser.New(parser_options.String("backend b\n  default-server check\n  default-server from be: weight 5\n"))
	require.NoError(t, err)
	s := &SectionParser{Section: parser.Backends, Name: "b", Parser: p}
	d, ok := s.defaultServer().(*models.DefaultServer)
	require.True(t, ok)
	require.NotNil(t, d)
	require.Equal(t, "enabled", d.Check)
	require.Equal(t, int64(5), *d.Weight)
	require.Empty(t, d.From)

	ser, err := SerializeDefaultServer(models.DefaultServer{ServerParams: d.ServerParams}, &cfg_options.ConfigurationOptions{})
	require.NoError(t, err)
	so := &SectionObject{Section: parser.Backends, Name: "b", Parser: p}
	require.NoError(t, so.setUnnamedDefaultServer(&ser, d.From))
	out := p.String()
	require.Contains(t, out, "check")
	require.Contains(t, out, "weight 5")
}

func TestSetUnnamedDefaultServer(t *testing.T) {
	const named = "  default-server name pool check # keep me\n"
	const old = "  default-server weight 7\n"
	const updated = "  default-server weight 5\n"
	const inherited = "  default-server from srv:pool weight 5\n"
	tests := []struct {
		name   string
		lines  string
		from   string
		remove bool
		want   string
	}{
		{name: "empty delete", remove: true},
		{name: "insert", want: updated},
		{name: "replace in place", lines: old + named, want: updated + named},
		{name: "collapse in place", lines: old + named + old, want: updated + named},
		{name: "move after origin", lines: old + named, from: "srv:pool", want: named + inherited},
		{name: "move to start", lines: named + old, want: updated + named},
		{name: "collapse around origin", lines: old + named + old, from: "srv:pool", want: named + inherited},
		{name: "collapse after origin", lines: named + old + old, from: "srv:pool", want: named + inherited},
		{name: "last origin line", lines: named + old + named + old, from: "srv:pool", want: named + named + inherited},
		{name: "remove every line", lines: old + named + old, remove: true, want: named},
	}
	for _, section := range []parser.Section{parser.Backends, parser.Defaults} {
		t.Run(string(section), func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					header := string(section) + " b\n"
					p, err := parser.New(parser_options.String(header + tt.lines))
					require.NoError(t, err)
					s := &SectionObject{Section: section, Name: "b", Parser: p}
					var unnamed *types.DefaultServer
					if !tt.remove {
						data, err := SerializeDefaultServer(models.DefaultServer{
							ServerParams: models.ServerParams{From: tt.from, Weight: new(int64(5))},
						}, &cfg_options.ConfigurationOptions{})
						require.NoError(t, err)
						unnamed = &data
					}
					require.NoError(t, s.setUnnamedDefaultServer(unnamed, tt.from))
					require.Equal(t, "\n"+header+tt.want, p.String())
				})
			}
		})
	}
}
