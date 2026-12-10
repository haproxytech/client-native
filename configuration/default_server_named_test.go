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
	cfg_options "github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func serializeTestBackend(t *testing.T, b *models.Backend) (string, error) {
	t.Helper()

	p, err := parser.New(parser_options.String(""))
	require.NoError(t, err)
	err = serializeBackendSection(StructuredToParserArgs{
		Parser:  &p,
		Options: &cfg_options.ConfigurationOptions{},
		HandleError: func(id, parentType, parentName, transactionID string, implicit bool, err error) error {
			return err
		},
	}, b)
	return p.String(), err
}

func TestNamedDefaultServerIdentity(t *testing.T) {
	t.Run("named instance round trips through the structured model", func(t *testing.T) {
		pool := "pool"
		b := &models.Backend{
			Name: "b",
			DefaultServers: map[string]models.DefaultServer{
				"pool": {Name: &pool, ServerParams: models.ServerParams{Check: "enabled"}},
			},
		}
		config, err := serializeTestBackend(t, b)
		require.NoError(t, err)
		require.Contains(t, config, "default-server name pool check")

		p, err := parser.New(parser_options.String(config))
		require.NoError(t, err)
		parsed, err := parseBackendsSection("b", p)
		require.NoError(t, err)
		require.Len(t, parsed.DefaultServers, 1)
		require.Equal(t, "pool", *parsed.DefaultServers["pool"].Name)
		require.Equal(t, "enabled", parsed.DefaultServers["pool"].Check)
	})
}

func TestNamedDefaultServerAggregation(t *testing.T) {
	t.Run("repeated lines complete one instance", func(t *testing.T) {
		p, err := parser.New(parser_options.String(`backend b
  default-server name a inter 2s check
  default-server name a from none port 9999
  default-server name b check
`))
		require.NoError(t, err)

		instances, err := ParseDefaultServers(BackendParentName, "b", p)
		require.NoError(t, err)
		require.Len(t, instances, 2, "three lines, two instance names")

		a := instances[0]
		require.Equal(t, "a", *a.Name)
		require.Equal(t, "none", a.From)
		require.Equal(t, int64(9999), *a.HealthCheckPort)
		require.Nil(t, a.Inter, "inter must be dropped by the from reset of instance a")
		require.Empty(t, a.Check, "check must be dropped by the from reset of instance a")

		b := instances[1]
		require.Equal(t, "b", *b.Name)
		require.Equal(t, "enabled", b.Check)
	})

	t.Run("named lines do not pollute the unnamed set", func(t *testing.T) {
		p, err := parser.New(parser_options.String(`backend b
  default-server check inter 3s
  default-server name a weight 7
`))
		require.NoError(t, err)

		backend := &models.BackendBase{}
		require.NoError(t, ParseSection(backend, parser.Backends, "b", p))
		require.NotNil(t, backend.DefaultServer)
		require.Equal(t, "enabled", backend.DefaultServer.Check)
		require.NotNil(t, backend.DefaultServer.Inter)
		require.Equal(t, int64(3000), *backend.DefaultServer.Inter)
		require.Nil(t, backend.DefaultServer.Weight)

		instances, err := ParseDefaultServers(BackendParentName, "b", p)
		require.NoError(t, err)
		require.Len(t, instances, 1)
		require.Equal(t, "a", *instances[0].Name)
		require.NotNil(t, instances[0].Weight)
		require.Equal(t, int64(7), *instances[0].Weight)
	})

	t.Run("interleaved lines accumulate per instance", func(t *testing.T) {
		p, err := parser.New(parser_options.String(`backend b
  default-server name a check
  default-server name b weight 7
  default-server name a inter 2s
`))
		require.NoError(t, err)

		instances, err := ParseDefaultServers(BackendParentName, "b", p)
		require.NoError(t, err)
		require.Len(t, instances, 2)

		a := instances[0]
		require.Equal(t, "a", *a.Name)
		require.Equal(t, "enabled", a.Check, "first line of instance a must be kept")
		require.NotNil(t, a.Inter)
		require.Equal(t, int64(2000), *a.Inter, "last line of instance a must complete it")

		b := instances[1]
		require.Equal(t, "b", *b.Name)
		require.Equal(t, int64(7), *b.Weight)
		require.Empty(t, b.Check, "instance b must stay separate from instance a")
	})
}

func TestNamedDefaultServerSelfOrigin(t *testing.T) {
	_, p := newFromOrderClient(t, parser.Backends, "  default-server name a check\n  default-server name a from srv:a weight 7\n")
	instances, err := getNamedDefaultServers(BackendParentName, "section", p)
	require.NoError(t, err)
	require.Equal(t, "enabled", instances["a"].Check)
	require.Equal(t, int64(7), *instances["a"].Weight)
	require.Empty(t, instances["a"].From)
}

func TestNamedDefaultServerPreflight(t *testing.T) {
	editBackend := func(t *testing.T, b *models.Backend) (string, error) {
		t.Helper()
		p, err := parser.New(parser_options.String("backend b\n  default-server inter 2s\n  server original 127.0.0.1:80\n"))
		require.NoError(t, err)
		c := &client{parser: p, parsers: map[string]parser.Parser{"tx": p}}
		c.UseModelsValidation = true
		c.TransactionClient = c
		err = c.EditStructuredBackend("b", b, "tx", 0)
		return p.String(), err
	}

	t.Run("missing name is rejected before the section is rewritten", func(t *testing.T) {
		b := &models.Backend{Name: "b", DefaultServers: map[string]models.DefaultServer{
			"pool": {ServerParams: models.ServerParams{Check: "enabled"}},
		}}
		config, err := editBackend(t, b)
		require.Error(t, err)
		require.Contains(t, config, "server original", "failed edit must keep the existing section intact")
		require.Contains(t, config, "default-server inter 2s")
	})

	t.Run("name on the unnamed set is rejected", func(t *testing.T) {
		name := "pool"
		b := &models.Backend{Name: "b", DefaultServer: &models.DefaultServer{
			Name:         &name,
			ServerParams: models.ServerParams{Check: "enabled"},
		}}
		config, err := editBackend(t, b)
		require.Error(t, err)
		require.Contains(t, config, "server original", "failed edit must keep the existing section intact")
		require.Contains(t, config, "default-server inter 2s")
	})

	t.Run("base entrypoint rejects a name on the unnamed set without mutating", func(t *testing.T) {
		name := "pool"
		p, err := parser.New(parser_options.String("backend b\n  balance roundrobin\n  default-server inter 2s\n  server original 127.0.0.1:80\n"))
		require.NoError(t, err)
		before := p.String()
		c := &client{parser: p, parsers: map[string]parser.Parser{"tx": p}}
		c.UseModelsValidation = true
		c.TransactionClient = c
		b := &models.Backend{Name: "b", DefaultServer: &models.DefaultServer{
			Name:         &name,
			ServerParams: models.ServerParams{Check: "enabled"},
		}}
		err = c.EditBackend("b", b, "tx", 0)
		require.Error(t, err)
		require.Equal(t, before, p.String(), "rejected edit must not change the open transaction")
	})

	t.Run("rename through the name field is rejected", func(t *testing.T) {
		name := "renamed"
		b := &models.Backend{Name: "b", DefaultServers: map[string]models.DefaultServer{
			"pool": {Name: &name, ServerParams: models.ServerParams{Check: "enabled"}},
		}}
		config, err := editBackend(t, b)
		require.ErrorContains(t, err, "cannot be renamed")
		require.Contains(t, config, "server original", "failed edit must keep the existing section intact")
		require.Contains(t, config, "default-server inter 2s")
	})
}

func TestNamedDefaultServerBaseEditPreserves(t *testing.T) {
	parse := func(t *testing.T) parser.Parser {
		t.Helper()
		p, err := parser.New(parser_options.String(`backend b
  default-server check inter 3s
  default-server name pool check
`))
		require.NoError(t, err)
		return p
	}

	t.Run("unnamed lines collapse into one on edit", func(t *testing.T) {
		const cfg = `backend b
  default-server check inter 3s
  default-server weight 7
  default-server name pool check
`
		parse := func(t *testing.T) parser.Parser {
			t.Helper()
			p, err := parser.New(parser_options.String(cfg))
			require.NoError(t, err)
			return p
		}
		unnamedLines := func(config string) int {
			t.Helper()
			count := 0
			for line := range strings.Lines(config) {
				trimmed := strings.TrimSpace(line)
				if strings.HasPrefix(trimmed, "default-server ") && !strings.HasPrefix(trimmed, "default-server name ") {
					count++
				}
			}
			return count
		}

		p := parse(t)
		backend := &models.BackendBase{}
		require.NoError(t, ParseSection(backend, parser.Backends, "b", p))

		weight := int64(5)
		backend.DefaultServer = &models.DefaultServer{ServerParams: models.ServerParams{Weight: &weight}}
		require.NoError(t, CreateEditSection(backend, parser.Backends, "b", p, &cfg_options.ConfigurationOptions{}))
		require.Equal(t, 1, unnamedLines(p.String()), "accumulated unnamed lines must collapse:\n%s", p.String())
		require.Contains(t, p.String(), "default-server weight 5")
		require.NotContains(t, p.String(), "check inter 3s")
		require.Contains(t, p.String(), "default-server name pool check")

		p = parse(t)
		backend = &models.BackendBase{}
		require.NoError(t, ParseSection(backend, parser.Backends, "b", p))
		backend.DefaultServer = nil
		require.NoError(t, CreateEditSection(backend, parser.Backends, "b", p, &cfg_options.ConfigurationOptions{}))
		require.Zero(t, unnamedLines(p.String()), "every unnamed line must be removed:\n%s", p.String())
		require.Contains(t, p.String(), "default-server name pool check")
	})

	t.Run("base edit keeps named set comments", func(t *testing.T) {
		p, err := parser.New(parser_options.String("backend b\n  default-server name pool check # keep me\n"))
		require.NoError(t, err)
		backend := &models.BackendBase{}
		require.NoError(t, ParseSection(backend, parser.Backends, "b", p))

		backend.DefaultServer = &models.DefaultServer{ServerParams: models.ServerParams{Check: "enabled"}}
		require.NoError(t, CreateEditSection(backend, parser.Backends, "b", p, &cfg_options.ConfigurationOptions{}))

		require.Contains(t, p.String(), "default-server name pool check # keep me")
		require.Contains(t, p.String(), "default-server check")
	})

	t.Run("editing the unnamed set preserves named instances", func(t *testing.T) {
		p := parse(t)
		backend := &models.BackendBase{}
		require.NoError(t, ParseSection(backend, parser.Backends, "b", p))

		inter := int64(5000)
		backend.DefaultServer = &models.DefaultServer{ServerParams: models.ServerParams{Inter: &inter}}
		require.NoError(t, CreateEditSection(backend, parser.Backends, "b", p, &cfg_options.ConfigurationOptions{}))

		assertConfigLineCount(t, p.String(), "default-server inter 5000", 1)
		assertConfigLineCount(t, p.String(), "default-server name pool check", 1)
		assertConfigLineCount(t, p.String(), "default-server check inter 3s", 0)
	})

	t.Run("removing the unnamed set preserves named instances", func(t *testing.T) {
		p := parse(t)
		backend := &models.BackendBase{}
		require.NoError(t, ParseSection(backend, parser.Backends, "b", p))
		backend.DefaultServer = nil

		require.NoError(t, CreateEditSection(backend, parser.Backends, "b", p, &cfg_options.ConfigurationOptions{}))
		assertConfigLineCount(t, p.String(), "default-server name pool check", 1)
		assertConfigLineCount(t, p.String(), "default-server check inter 3s", 0)
	})

	t.Run("unnamed set follows the named set it derives from", func(t *testing.T) {
		p, err := parser.New(parser_options.String(`backend b
  default-server name other check
  default-server name pool inter 2s
  default-server name pool weight 7
`))
		require.NoError(t, err)
		backend := &models.BackendBase{}
		require.NoError(t, ParseSection(backend, parser.Backends, "b", p))

		backend.DefaultServer = &models.DefaultServer{ServerParams: models.ServerParams{From: "srv:pool"}}
		require.NoError(t, CreateEditSection(backend, parser.Backends, "b", p, &cfg_options.ConfigurationOptions{}))

		config := p.String()
		poolPos := strings.Index(config, "default-server name pool weight 7")
		unnamedPos := strings.Index(config, "default-server from srv:pool")
		require.Greater(t, unnamedPos, poolPos, "unnamed set must follow the set it derives from:\n%s", config)

		// no reference: back to first
		backend.DefaultServer = &models.DefaultServer{ServerParams: models.ServerParams{Check: "enabled"}}
		require.NoError(t, CreateEditSection(backend, parser.Backends, "b", p, &cfg_options.ConfigurationOptions{}))
		config = p.String()
		otherPos := strings.Index(config, "default-server name other check")
		unnamedPos = strings.Index(config, "default-server check")
		require.Less(t, unnamedPos, otherPos, "unnamed set without a reference comes first:\n%s", config)
	})

	t.Run("structured edit places the unnamed set after its origin", func(t *testing.T) {
		pool, other := "pool", "other"
		b := &models.Backend{
			BackendBase: models.BackendBase{
				DefaultServer: &models.DefaultServer{ServerParams: models.ServerParams{From: "srv:pool"}},
			},
			DefaultServers: map[string]models.DefaultServer{
				"pool":  {Name: &pool},
				"other": {Name: &other},
			},
		}
		b.Name = "b"
		config, err := serializeTestBackend(t, b)
		require.NoError(t, err)
		otherPos := strings.Index(config, "default-server name other")
		poolPos := strings.Index(config, "default-server name pool")
		unnamedPos := strings.Index(config, "default-server from srv:pool")
		require.Positive(t, otherPos, "every named set is written:\n%s", config)
		require.Greater(t, unnamedPos, poolPos, "unnamed set must follow the set it derives from:\n%s", config)
	})

	t.Run("named sets are ordered without an unnamed set", func(t *testing.T) {
		consumer, origin := "consumer", "origin"
		weight := int64(7)
		b := &models.Backend{
			DefaultServers: map[string]models.DefaultServer{
				"consumer": {Name: &consumer, ServerParams: models.ServerParams{From: "srv:origin"}},
				"origin":   {Name: &origin, ServerParams: models.ServerParams{Weight: &weight}},
			},
		}
		b.Name = "b"
		// map iteration order is random: every run must still order the origin first
		for range 10 {
			config, err := serializeTestBackend(t, b)
			require.NoError(t, err)
			require.Less(t,
				strings.Index(config, "default-server name origin"),
				strings.Index(config, "default-server name consumer"),
				"origin must precede the set copying it:\n%s", config)
		}
	})

	t.Run("a set copying the unnamed set follows it", func(t *testing.T) {
		const cfg = `backend b
  maxconn 5
  default-server name zbase weight 7
  default-server from srv:zbase
  default-server name fast from be:
  server s1 127.0.0.1:81 from srv:fast
`
		originFirst := func(config string) {
			t.Helper()
			zbasePos := strings.Index(config, "default-server name zbase")
			unnamedPos := strings.Index(config, "default-server from srv:zbase")
			fastPos := strings.Index(config, "default-server name fast")
			require.Positive(t, zbasePos, "zbase set is missing:\n%s", config)
			require.Greater(t, unnamedPos, zbasePos, "unnamed set must follow its origin:\n%s", config)
			require.Greater(t, fastPos, unnamedPos, "a set copying the unnamed set must follow it:\n%s", config)
		}

		p, err := parser.New(parser_options.String(cfg))
		require.NoError(t, err)
		backend := &models.BackendBase{}
		require.NoError(t, ParseSection(backend, parser.Backends, "b", p))
		require.NoError(t, CreateEditSection(backend, parser.Backends, "b", p, &cfg_options.ConfigurationOptions{}))
		originFirst(p.String())

		zbase, fast := "zbase", "fast"
		weight := int64(7)
		b := &models.Backend{
			BackendBase: models.BackendBase{
				DefaultServer: &models.DefaultServer{ServerParams: models.ServerParams{From: "srv:zbase"}},
			},
			DefaultServers: map[string]models.DefaultServer{
				"zbase": {Name: &zbase, ServerParams: models.ServerParams{Weight: &weight}},
				"fast":  {Name: &fast, ServerParams: models.ServerParams{From: "be:"}},
			},
		}
		b.Name = "b"
		config, err := serializeTestBackend(t, b)
		require.NoError(t, err)
		originFirst(config)
	})

	t.Run("defaults section round trip collapses each set", func(t *testing.T) {
		p, err := parser.New(parser_options.String(`defaults d
  default-server check inter 3s
  default-server name pool check
  default-server name pool from none inter 2s
`))
		require.NoError(t, err)

		d, err := parseDefaultsSection("d", p)
		require.NoError(t, err)
		require.Len(t, d.DefaultServers, 1)

		out, err := parser.New(parser_options.String(""))
		require.NoError(t, err)
		require.NoError(t, serializeDefaultsSection(StructuredToParserArgs{
			Parser:  &out,
			Options: &cfg_options.ConfigurationOptions{},
			HandleError: func(id, parentType, parentName, transactionID string, implicit bool, err error) error {
				return err
			},
		}, d))

		assertConfigLineCount(t, out.String(), "default-server name pool from none inter 2000", 1)
		assertConfigLineCount(t, out.String(), "default-server name pool check", 0)
		assertConfigLineCount(t, out.String(), "default-server check inter 3000", 1)
	})
}

func TestNamedDefaultServerCRUD(t *testing.T) {
	// two lines of one set plus an unrelated set, in a defaults section
	newClient := func(t *testing.T) (*client, parser.Parser) {
		t.Helper()
		p, err := parser.New(parser_options.String(`defaults d
  default-server inter 3s
  default-server name pool check
  default-server name pool weight 7
  default-server name other check
`))
		require.NoError(t, err)
		c := &client{parser: p, parsers: map[string]parser.Parser{"tx": p}}
		c.UseModelsValidation = true
		c.TransactionClient = c
		return c, p
	}

	pool := "pool"

	t.Run("get aggregates every line of a set", func(t *testing.T) {
		c, _ := newClient(t)
		_, ds, err := c.GetDefaultServer("pool", DefaultsParentName, "d", "")
		require.NoError(t, err)
		require.Equal(t, "pool", *ds.Name)
		require.Equal(t, "enabled", ds.Check)
		require.Equal(t, int64(7), *ds.Weight)

		_, _, err = c.GetDefaultServer("missing", DefaultsParentName, "d", "")
		require.Error(t, err)
	})

	t.Run("delete removes every line of a set", func(t *testing.T) {
		c, p := newClient(t)
		require.NoError(t, c.DeleteDefaultServer("pool", DefaultsParentName, "d", "tx", 0))
		assertConfigLineCount(t, p.String(), "default-server name pool", 0)
		assertConfigLineCount(t, p.String(), "default-server name other check", 1)
		assertConfigLineCount(t, p.String(), "default-server inter 3s", 1)

		err := c.DeleteDefaultServer("pool", DefaultsParentName, "d", "tx", 0)
		require.Error(t, err)
	})

	t.Run("edit collapses a set into one line", func(t *testing.T) {
		c, p := newClient(t)
		require.NoError(t, c.EditDefaultServer("pool", DefaultsParentName, "d", &models.DefaultServer{
			Name:         &pool,
			ServerParams: models.ServerParams{Check: "enabled", Weight: new(int64(9))},
		}, "tx", 0))
		assertConfigLineCount(t, p.String(), "default-server name pool check weight 9", 1)
		assertConfigLineCount(t, p.String(), "default-server name pool weight 7", 0)
		assertConfigLineCount(t, p.String(), "default-server name other check", 1)
	})

	t.Run("create rejects an existing name", func(t *testing.T) {
		c, p := newClient(t)
		err := c.CreateDefaultServer(DefaultsParentName, "d", &models.DefaultServer{
			Name:         &pool,
			ServerParams: models.ServerParams{Check: "enabled"},
		}, "tx", 0)
		require.Error(t, err)
		assertConfigLineCount(t, p.String(), "default-server name pool check", 1)
	})

	t.Run("create or edit replaces an existing set", func(t *testing.T) {
		c, p := newClient(t)
		require.NoError(t, c.CreateOrEditDefaultServer(DefaultsParentName, "d", &models.DefaultServer{
			Name:         &pool,
			ServerParams: models.ServerParams{Weight: new(int64(4))},
		}, "tx", 0))
		assertConfigLineCount(t, p.String(), "default-server name pool weight 4", 1)
		assertConfigLineCount(t, p.String(), "default-server name pool check", 0)
	})
}
