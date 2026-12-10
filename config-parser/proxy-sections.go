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

package parser

import (
	"iter"
	"strings"

	"github.com/haproxytech/client-native/v35/misc"
)

// proxyRank keeps output stable when no dependency moves a section:
// defaults, then peers and ring (their servers inherit from defaults),
// then frontends, backends and listen, as the writer emitted them before.
var proxyRank = map[Section]string{ //nolint:gochecknoglobals
	Defaults:  "0",
	Peers:     "1",
	Ring:      "2",
	Frontends: "3",
	Backends:  "4",
	Listen:    "5",
}

type proxySection struct {
	section Section
	name    string
	parsers *Parsers
}

// proxyKey is the sort key of a proxy section, see proxyRank.
func proxyKey(section Section, name string) string {
	return proxyRank[section] + " " + name
}

// getSortedProxySections yields defaults, peers, ring, frontends, backends and
// listen sections so that each comes after everything its from references,
// The sequence is cached until a mutation invalidates it:
// runtime planning reads it per section.
func (p *configParser) getSortedProxySections() iter.Seq2[string, proxySection] {
	p.ensureProxiesSorted()
	return func(yield func(string, proxySection) bool) {
		for _, s := range p.proxyOrder {
			if !yield(proxyKey(s.section, s.name), s) {
				return
			}
		}
	}
}

// ensureProxiesSorted builds the cached section order and, per section, the
// defaults section written last before it. Callers hold p.lock, except the
// parse path, which runs before the parser is shared. See invalidateProxySort.
func (p *configParser) ensureProxiesSorted() {
	if p.proxyOrder != nil {
		return
	}

	nodes := map[string]proxySection{}
	for section := range proxyRank {
		for name, parsers := range p.Parsers[section] {
			nodes[proxyKey(section, name)] = proxySection{section, name, parsers}
		}
	}

	order := make([]proxySection, 0, len(nodes))
	defaultsBefore := make(map[string]string, len(nodes))
	lastDefaults := ""
	for key, s := range misc.SortByDependency(nodes, p.proxyDeps) {
		order = append(order, s)
		defaultsBefore[key] = lastDefaults
		if s.section == Defaults && p.shouldSerialize(Defaults, s.name) {
			lastDefaults = s.name
		}
	}

	p.proxyOrder = order
	p.defaultsBefore = defaultsBefore
}

// invalidateProxySort drops the cached section order. Mutations that change
// section names, headers or server origins call it.
func (p *configParser) invalidateProxySort() {
	p.proxyOrder = nil
	p.defaultsBefore = nil
}

// proxyDeps returns the keys of the sections s must follow: its defaults
// from, then every backend or defaults named by a server's from.
func (p *configParser) proxyDeps(s proxySection) []string {
	deps := p.appendOrigin(nil, s.parsers.SectionName)
	for _, attribute := range []string{"server", "default-server", "server-template"} {
		data, err := s.parsers.Get(attribute)
		if err != nil {
			continue
		}
		for _, from := range ServerOrigins(data) {
			deps = p.appendOrigin(deps, fromProxy(from))
		}
	}
	return deps
}

// appendOrigin appends the key of the section called name, if there is one.
// HAProxy resolves an origin as a backend first, then a defaults.
func (p *configParser) appendOrigin(deps []string, name string) []string {
	for _, section := range []Section{Backends, Listen, Defaults} {
		if _, ok := p.Parsers[section][name]; ok {
			return append(deps, proxyKey(section, name))
		}
	}
	return deps
}

// fromProxy returns the proxy a from origin names, "" for none. A srv: origin
// without a proxy part refers to its own section and is ordered inside it.
func fromProxy(from string) string {
	kind, rest, _ := strings.Cut(from, ":")
	switch kind {
	case "be":
		return rest
	case "srv":
		if proxy, _, ok := strings.Cut(rest, "/"); ok {
			return proxy
		}
	}
	return ""
}

// lastDefaultsBefore returns the defaults section written last before
// section (t, name): the one it inherits from without a header from.
func (p *configParser) lastDefaultsBefore(t Section, name string) string {
	// Nothing to inherit without defaults.
	if len(p.Parsers[Defaults]) == 0 {
		return ""
	}
	p.ensureProxiesSorted()
	return p.defaultsBefore[proxyKey(t, name)]
}
