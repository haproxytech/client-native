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
	"strings"
	"testing"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/config-parser/options"
)

func assertSectionOrder(t *testing.T, cfg string, sections ...string) {
	t.Helper()
	p, err := parser.New(options.String(cfg))
	if err != nil {
		t.Fatal(err)
	}
	out := p.String()
	previous := -1
	for _, section := range sections {
		index := strings.Index(out, section)
		if index < 0 {
			t.Fatalf("section %q not found in:\n%s", section, out)
		}
		if index < previous {
			t.Fatalf("section %q out of order, want %v:\n%s", section, sections, out)
		}
		previous = index
	}
}

func TestProxySectionOrder(t *testing.T) {
	t.Run("defaults through a backend to another defaults", func(t *testing.T) {
		assertSectionOrder(t, `defaults base
  mode http

backend src from base
  server s1 127.0.0.1:80

defaults derived
  default-server name pool from srv:src/s1

backend user from derived
  server s2 127.0.0.1:80
`, "defaults base", "backend src", "defaults derived", "backend user")
	})

	t.Run("backend origin", func(t *testing.T) {
		assertSectionOrder(t, `defaults
  mode http

backend consumer
  server s1 127.0.0.1:80 from be:source

backend source
  server s1 127.0.0.1:80
`, "backend source", "backend consumer")
	})

	t.Run("server origin in another backend", func(t *testing.T) {
		assertSectionOrder(t, `defaults
  mode http

backend aaa
  server s1 127.0.0.1:80 from srv:zzz/s1

backend zzz
  server s1 127.0.0.1:80
`, "backend zzz", "backend aaa")
	})

	t.Run("listen origin", func(t *testing.T) {
		assertSectionOrder(t, `defaults
  mode http

backend consumer
  server s1 127.0.0.1:80 from be:lis

listen lis
  bind :1080
  server s1 127.0.0.1:80
`, "listen lis", "backend consumer")
	})

	t.Run("ring server origin", func(t *testing.T) {
		assertSectionOrder(t, `defaults origin
  mode tcp
  default-server name pool inter 2s

ring logs
  server log1 127.0.0.1:1514 from srv:origin/pool

frontend fe from origin
  bind :1081
`, "defaults origin", "ring logs")
	})

	t.Run("peers server origin", func(t *testing.T) {
		assertSectionOrder(t, `defaults origin
  mode tcp
  default-server name pool inter 2s

peers cluster
  server s1 127.0.0.1:1024 from srv:origin/pool
`, "defaults origin", "peers cluster")
	})

	t.Run("no dependency keeps the default order", func(t *testing.T) {
		assertSectionOrder(t, `defaults a
  mode http

frontend fe
  bind :1080

backend be
  server s1 127.0.0.1:80

listen lis
  bind :1081
`, "defaults a", "frontend fe", "backend be", "listen lis")
	})
}

func TestProxySectionOrderNoNamedDefaultsFrom(t *testing.T) {
	p, err := parser.New(options.String(`defaults
  mode http

frontend fe
  bind :1080

backend a
  server s1 127.0.0.1:80 from srv:z/s1

backend z
  server s1 127.0.0.1:80
`), options.NoNamedDefaultsFrom)
	if err != nil {
		t.Fatal(err)
	}
	out := p.String()
	if strings.Index(out, "backend z") > strings.Index(out, "backend a") {
		t.Fatalf("origin ordered after its consumer:\n%s", out)
	}
}

func TestProxyOrderCacheInvalidation(t *testing.T) {
	p, err := parser.New(options.String(`defaults base
  mode http

backend src
  server s1 127.0.0.1:80

defaults d
  default-server name pool from srv:src/s1

backend user
  server s2 127.0.0.1:80
`))
	if err != nil {
		t.Fatal(err)
	}
	// The structured writer recreates sections without their implicit from.
	if err := p.SectionsDefaultsFromSet(parser.Backends, "src", ""); err != nil {
		t.Fatal(err)
	}
	if got := parser.EffectiveDefaults(p, parser.Backends, "src"); got != "base" {
		t.Fatalf("EffectiveDefaults = %q, want base", got)
	}
	// Without the origin line, defaults d no longer follows backend src.
	if err := p.Delete(parser.Defaults, "d", "default-server", 0); err != nil {
		t.Fatal(err)
	}
	if got := parser.EffectiveDefaults(p, parser.Backends, "src"); got != "d" {
		t.Fatalf("after Delete: EffectiveDefaults = %q, want d", got)
	}
	if err := p.SectionsCreate(parser.Defaults, "z"); err != nil {
		t.Fatal(err)
	}
	if got := parser.EffectiveDefaults(p, parser.Backends, "src"); got != "z" {
		t.Fatalf("after SectionsCreate: EffectiveDefaults = %q, want z", got)
	}
	if err := p.SectionsDelete(parser.Defaults, "z"); err != nil {
		t.Fatal(err)
	}
	out := p.String()
	if strings.Index(out, "defaults d") > strings.Index(out, "backend src") {
		t.Fatalf("String kept a stale order:\n%s", out)
	}
}
