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
	"strings"
	"testing"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func newFromOrderClient(t *testing.T, section parser.Section, lines string) (*client, parser.Parser) {
	t.Helper()
	p, err := parser.New(parser_options.String(string(section) + " section\n" + lines))
	require.NoError(t, err)
	c := &client{parser: p, parsers: map[string]parser.Parser{"tx": p}}
	c.UseModelsValidation = true
	c.TransactionClient = c
	return c, p
}

func assertFromLineOrder(t *testing.T, config string, lines ...string) {
	t.Helper()
	previous := -1
	for _, line := range lines {
		index := strings.Index(config, "\n  "+line)
		require.GreaterOrEqual(t, index, 0, "missing %q:\n%s", line, config)
		require.Greater(t, index, previous, "want order %v:\n%s", lines, config)
		previous = index
	}
}

func TestFromDeps(t *testing.T) {
	for _, tt := range []struct {
		from string
		want []string
	}{
		{from: ""},
		{from: "none"},
		{from: "be:", want: []string{""}},
		{from: "be:section", want: []string{""}},
		{from: "be:other"},
		{from: "srv:b", want: []string{"b"}},
		{from: "srv:section/b", want: []string{"b"}},
		{from: "srv:other/b"},
	} {
		t.Run(tt.from, func(t *testing.T) {
			require.Equal(t, tt.want, getServerFromDeps("section", tt.from))
		})
	}
}

func TestDefaultServerCRUDFromOrder(t *testing.T) {
	tests := []struct {
		name      string
		lines     string
		from      string
		unchanged bool
		want      []string
	}{
		{
			name:  "later origin",
			lines: "  default-server name a check\n  default-server name b weight 7 # keep me\n",
			from:  "srv:b",
			want:  []string{"default-server name b weight 7 # keep me", "default-server name a from srv:b"},
		},
		{
			name: "existing consumer follows the moved set",
			lines: `  default-server name first check
  default-server name a check
  default-server name c from srv:a # keep consumer
  default-server name b weight 7
  default-server name last check
`,
			from: "srv:section/b",
			want: []string{"default-server name first", "default-server name b", "default-server name a", "default-server name c from srv:a # keep consumer", "default-server name last"},
		},
		{
			name: "all origin lines precede the edited set",
			lines: `  default-server name a check
  default-server name b weight 7 # keep weight
  default-server name b maxconn 5 # keep maxconn
`,
			from: "srv:b",
			want: []string{"default-server name b weight 7 # keep weight", "default-server name b maxconn 5 # keep maxconn", "default-server name a from srv:b"},
		},
		{
			name: "earlier from survives a later reset",
			lines: `  default-server name a check
  default-server name z weight 7
  default-server name b from srv:z check
  default-server name b from none maxconn 5
`,
			from: "srv:b",
			want: []string{"default-server name z", "default-server name b from srv:z", "default-server name b from none", "default-server name a from srv:b"},
		},
		{
			name: "unnamed origin follows its own origin",
			lines: `  default-server name a check
  default-server name c from srv:a
  default-server name b weight 7
  default-server from srv:b
`,
			from: "be:",
			want: []string{"default-server name b", "default-server from srv:b", "default-server name a from be:", "default-server name c"},
		},
		{
			name: "unchanged edit collapses after the origin",
			lines: `  default-server name a check
  default-server name b weight 7
  default-server name a from srv:b maxconn 5
  default-server name c from srv:a
`,
			unchanged: true,
			want:      []string{"default-server name b", "default-server name a from srv:b maxconn 5", "default-server name c"},
		},
		{
			name: "untouched copy retains the initial unnamed settings",
			lines: `  default-server name a check
  default-server name copy from be: # keep initial copy
  default-server weight 7 # keep later version
`,
			from: "be:",
			want: []string{"default-server name copy from be: # keep initial copy", "default-server weight 7 # keep later version", "default-server name a from be:"},
		},
		{
			name: "untouched copies retain an earlier unnamed snapshot",
			lines: `  default-server name a check
  default-server weight 3 # keep earlier version
  default-server name copy from be: # keep earlier copy
  default-server weight 7 # keep later version
`,
			from: "be:",
			want: []string{"default-server weight 3 # keep earlier version", "default-server name copy from be: # keep earlier copy", "default-server weight 7 # keep later version", "default-server name a from be:"},
		},
		{
			name: "untouched copies retain an earlier named snapshot",
			lines: `  default-server name a check
  default-server name b weight 3 # keep earlier version
  default-server name copy from srv:b # keep earlier copy
  default-server name b weight 7 # keep later version
`,
			from: "srv:b",
			want: []string{"default-server name b weight 3 # keep earlier version", "default-server name copy from srv:b # keep earlier copy", "default-server name b weight 7 # keep later version", "default-server name a from srv:b"},
		},
		{
			name: "unchanged edit retains the complete origin",
			lines: `  default-server name b weight 3
  default-server name a check
  default-server name b weight 7
  default-server name a from srv:b maxconn 5
`,
			unchanged: true,
			want:      []string{"default-server name b weight 3", "default-server name b weight 7", "default-server name a from srv:b maxconn 5"},
		},
		{
			name:  "independent sets keep their order",
			lines: "  default-server name z check\n  default-server name a check\n",
			from:  "none",
			want:  []string{"default-server name z", "default-server name a from none"},
		},
	}
	for _, section := range []parser.Section{parser.Backends, parser.Defaults} {
		t.Run(string(section), func(t *testing.T) {
			for _, method := range []string{"edit", "upsert"} {
				t.Run(method, func(t *testing.T) {
					for _, tt := range tests {
						t.Run(tt.name, func(t *testing.T) {
							c, p := newFromOrderClient(t, section, tt.lines)
							data := &models.DefaultServer{Name: new("a"), ServerParams: models.ServerParams{From: tt.from}}
							if tt.unchanged {
								_, parsed, err := c.GetDefaultServer("a", string(section), "section", "tx")
								require.NoError(t, err)
								data = parsed
							}
							var err error
							if method == "edit" {
								err = c.EditDefaultServer("a", string(section), "section", data, "tx", 0)
							} else {
								err = c.CreateOrEditDefaultServer(string(section), "section", data, "tx", 0)
							}
							require.NoError(t, err)
							assertFromLineOrder(t, p.String(), tt.want...)
							require.Equal(t, 1, strings.Count(p.String(), "\n  default-server name a "))
						})
					}
				})
			}
			t.Run("create", func(t *testing.T) {
				for _, upsert := range []bool{false, true} {
					c, p := newFromOrderClient(t, section, "  default-server name z weight 7 # keep me\n  default-server name other check\n")
					data := &models.DefaultServer{Name: new("a"), ServerParams: models.ServerParams{From: "srv:z"}}
					var err error
					if upsert {
						err = c.CreateOrEditDefaultServer(string(section), "section", data, "tx", 0)
					} else {
						err = c.CreateDefaultServer(string(section), "section", data, "tx", 0)
					}
					require.NoError(t, err)
					assertFromLineOrder(t, p.String(), "default-server name z weight 7 # keep me", "default-server name other", "default-server name a")
				}
			})
		})
	}
}

func TestUnrelatedCreateKeepsSelfOriginSets(t *testing.T) {
	c, p := newFromOrderClient(t, parser.Backends, "  default-server name a from srv:a weight 3 # first\n  default-server name a weight 7 # second\n")
	require.NoError(t, c.CreateDefaultServer(BackendParentName, "section", &models.DefaultServer{Name: new("z")}, "tx", 0))
	assertFromLineOrder(t, p.String(), "default-server name a from srv:a weight 3 # first", "default-server name a weight 7 # second")
	require.Contains(t, p.String(), "default-server name z")
}

func TestServerCRUDFromOrder(t *testing.T) {
	const lines = `  server first 127.0.0.1:80 check
  server a 127.0.0.1:81 weight 1
  server c 127.0.0.1:83 from srv:a # keep consumer
  server z 127.0.0.1:84 weight 7 # keep origin
  server b 127.0.0.1:82 from srv:z
  server last 127.0.0.1:85 check
`
	for _, section := range []parser.Section{parser.Backends, parser.Ring} {
		t.Run(string(section), func(t *testing.T) {
			for _, method := range []string{"edit", "upsert"} {
				t.Run(method, func(t *testing.T) {
					c, p := newFromOrderClient(t, section, lines)
					data := &models.Server{Name: "a", Address: "127.0.0.1", Port: new(int64(81)), ServerParams: models.ServerParams{From: "srv:section/b"}}
					var err error
					if method == "edit" {
						err = c.EditServer("a", string(section), "section", data, "tx", 0)
					} else {
						err = c.CreateOrEditServer(string(section), "section", data, "tx", 0)
					}
					require.NoError(t, err)
					assertFromLineOrder(t, p.String(), "server first ", "server z 127.0.0.1:84 weight 7 # keep origin", "server b ", "server a ", "server c 127.0.0.1:83 from srv:a # keep consumer", "server last ")
				})
			}
			t.Run("create", func(t *testing.T) {
				for _, upsert := range []bool{false, true} {
					c, p := newFromOrderClient(t, section, lines)
					data := &models.Server{Name: "new", Address: "127.0.0.1", Port: new(int64(86)), ServerParams: models.ServerParams{From: "srv:b"}}
					var err error
					if upsert {
						err = c.CreateOrEditServer(string(section), "section", data, "tx", 0)
					} else {
						err = c.CreateServer(string(section), "section", data, "tx", 0)
					}
					require.NoError(t, err)
					assertFromLineOrder(t, p.String(), "server first ", "server a ", "server c 127.0.0.1:83 from srv:a # keep consumer", "server z 127.0.0.1:84 weight 7 # keep origin", "server b ", "server last ", "server new ")
				}
			})
		})
	}
}

func TestOrderServerLinesKeepsValidOrder(t *testing.T) {
	_, p := newFromOrderClient(t, parser.Backends, "  server s1 127.0.0.1:81\n  server s2 127.0.0.1:82\n  server s10 127.0.0.1:83\n")
	before := p.String()
	require.NoError(t, orderServerLines(BackendParentName, "section", p))
	require.Equal(t, before, p.String())
}

func TestServerCreatedBeforeItsOriginIsReordered(t *testing.T) {
	c, p := newFromOrderClient(t, parser.Backends, "")
	consumer := &models.Server{Name: "b", Address: "127.0.0.1", Port: new(int64(82)), ServerParams: models.ServerParams{From: "srv:a"}}
	require.NoError(t, c.CreateServer(BackendParentName, "section", consumer, "tx", 0))
	origin := &models.Server{Name: "a", Address: "127.0.0.1", Port: new(int64(81))}
	require.NoError(t, c.CreateServer(BackendParentName, "section", origin, "tx", 0))
	assertFromLineOrder(t, p.String(), "server a ", "server b ")
}

func TestDefaultServerCreatedBeforeItsOriginIsReordered(t *testing.T) {
	c, p := newFromOrderClient(t, parser.Backends, "")
	consumerName, originName := "copy", "a"
	consumer := &models.DefaultServer{Name: &consumerName, ServerParams: models.ServerParams{From: "srv:a"}}
	require.NoError(t, c.CreateDefaultServer(BackendParentName, "section", consumer, "tx", 0))
	origin := &models.DefaultServer{Name: &originName}
	require.NoError(t, c.CreateDefaultServer(BackendParentName, "section", origin, "tx", 0))
	assertFromLineOrder(t, p.String(), "default-server name a", "default-server name copy")
}
