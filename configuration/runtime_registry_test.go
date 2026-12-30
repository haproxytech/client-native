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
//

package configuration

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
	"github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/haproxytech/client-native/v35/runtime"
)

var errRecorded = errors.New("recorded runtime failure")

// recordingRuntime records one line per runtime call; a call whose line
// starts with failOn returns an error. GetServersState answers for the
// servers AddServer created, the way HAProxy does for the keywords sent.
type recordingRuntime struct {
	runtime.Runtime
	calls  []string
	failOn string
	added  map[string][][2]string // backend -> name and attributes of each added server
	// origin is what the from origin of an added server configures:
	// "backend/server" -> srv_check_state and srv_agent_state bits.
	origin  map[string][2]int64
	noState bool // GetServersState returns no server
}

func (r *recordingRuntime) record(format string, args ...any) error {
	line := fmt.Sprintf(format, args...)
	r.calls = append(r.calls, line)
	if r.failOn != "" && strings.HasPrefix(line, r.failOn) {
		return fmt.Errorf("%w: %s", errRecorded, line)
	}
	return nil
}

func (r *recordingRuntime) SetFrontendMaxConn(frontend string, maxconn int) error {
	return r.record("SetFrontendMaxConn %s %d", frontend, maxconn)
}

func (r *recordingRuntime) PublishBackend(name string) error {
	return r.record("PublishBackend %s", name)
}

func (r *recordingRuntime) UnpublishBackend(name string) error {
	return r.record("UnpublishBackend %s", name)
}

func (r *recordingRuntime) AddServer(backend, name, attributes string) error {
	if r.added == nil {
		r.added = map[string][][2]string{}
	}
	r.added[backend] = append(r.added[backend], [2]string{name, attributes})
	return r.record("AddServer %s %s %s", backend, name, attributes)
}

func (r *recordingRuntime) GetServersState(backend string) (models.RuntimeServers, error) {
	if err := r.record("GetServersState %s", backend); err != nil {
		return nil, err
	}
	states := models.RuntimeServers{}
	if r.noState {
		return states, nil
	}
	for _, srv := range r.added[backend] {
		bits := r.origin[backend+"/"+srv[0]]
		check, agent := bits[0], bits[1]
		words := strings.Fields(srv[1])
		if slices.Contains(words, "check") {
			check |= checkConfigured
		}
		if slices.Contains(words, "agent-check") {
			agent |= checkConfigured
		}
		if slices.Contains(words, "disabled") {
			check |= checkPaused
		}
		states = append(states, &models.RuntimeServer{Name: srv[0], CheckState: &check, AgentState: &agent})
	}
	return states, nil
}

func (r *recordingRuntime) DeleteServer(backend, name string) error {
	return r.record("DeleteServer %s %s", backend, name)
}

func (r *recordingRuntime) SetServerAddr(backend, server, ip string, port int) error {
	return r.record("SetServerAddr %s %s %s %d", backend, server, ip, port)
}

func (r *recordingRuntime) SetServerState(backend, server, state string) error {
	return r.record("SetServerState %s %s %s", backend, server, state)
}

func (r *recordingRuntime) SetServerWeight(backend, server, weight string) error {
	return r.record("SetServerWeight %s %s %s", backend, server, weight)
}

func (r *recordingRuntime) SetServerCheckPort(backend, server string, port int) error {
	return r.record("SetServerCheckPort %s %s %d", backend, server, port)
}

func (r *recordingRuntime) SetServerAgentAddr(backend, server, addr string) error {
	return r.record("SetServerAgentAddr %s %s %s", backend, server, addr)
}

func (r *recordingRuntime) SetServerAgentSend(backend, server, send string) error {
	return r.record("SetServerAgentSend %s %s %s", backend, server, send)
}

func (r *recordingRuntime) SetServerMaxconn(backend, server string, maxconn int) error {
	return r.record("SetServerMaxconn %s %s %d", backend, server, maxconn)
}

func (r *recordingRuntime) SetServerAgentPort(backend, server string, port int) error {
	return r.record("SetServerAgentPort %s %s %d", backend, server, port)
}

func (r *recordingRuntime) SetServerCheckAddr(backend, server, addr string, port int) error {
	return r.record("SetServerCheckAddr %s %s %s %d", backend, server, addr, port)
}

func (r *recordingRuntime) SetGlobalMaxConn(maxconn int) error {
	return r.record("SetGlobalMaxConn %d", maxconn)
}

func (r *recordingRuntime) SetRateLimitConnectionsGlobal(value uint64) error {
	return r.record("SetRateLimitConnectionsGlobal %d", value)
}

func (r *recordingRuntime) SetRateLimitSessionsGlobal(value uint64) error {
	return r.record("SetRateLimitSessionsGlobal %d", value)
}

func (r *recordingRuntime) SetRateLimitSSLSessionGlobal(value uint64) error {
	return r.record("SetRateLimitSSLSessionGlobal %d", value)
}

func (r *recordingRuntime) SetRateLimitHTTPCompressionGlobal(value uint64) error {
	return r.record("SetRateLimitHTTPCompressionGlobal %d", value)
}

func (r *recordingRuntime) EnableAgentCheck(backend, server string) error {
	return r.record("EnableAgentCheck %s %s", backend, server)
}

func (r *recordingRuntime) DisableAgentCheck(backend, server string) error {
	return r.record("DisableAgentCheck %s %s", backend, server)
}

func (r *recordingRuntime) EnableServerHealth(backend, server string) error {
	return r.record("EnableServerHealth %s %s", backend, server)
}

func (r *recordingRuntime) ShutdownSessionsServer(backend, server string) error {
	return r.record("ShutdownSessionsServer %s %s", backend, server)
}

func (r *recordingRuntime) WaitServerRemovable(backend, server string, timeout time.Duration) error {
	return r.record("WaitServerRemovable %s %s %v", backend, server, timeout)
}

// registryCalls returns the runtime calls the package registry makes to go
// from oldCfg to newCfg; nil means reload.
func registryCalls(t *testing.T, oldCfg, newCfg string) []string {
	t.Helper()
	return parserCalls(t, newRuntimeApplyParser(t, oldCfg), newRuntimeApplyParser(t, newCfg))
}

// parserCalls is registryCalls on parsers.
func parserCalls(t *testing.T, oldP, newP parser.Parser) []string {
	t.Helper()
	return runtimeCalls(t, oldP, newP, &recordingRuntime{})
}

// runtimeCalls is parserCalls on rt.
func runtimeCalls(t *testing.T, oldP, newP parser.Parser, rt *recordingRuntime) []string {
	t.Helper()
	steps, blocker := runtimeSteps(registry, oldP, newP, nil)
	if blocker != nil {
		return nil
	}
	for _, s := range steps {
		require.NoError(t, s(rt))
	}
	if rt.calls == nil {
		return []string{}
	}
	return rt.calls
}

const registryBase = `defaults d
  mode http

frontend fe from d
  maxconn 50
  bind :80
  default_backend be

backend be from d
  server s1 10.0.0.1:80 weight 10
  server s2 10.0.0.2:80
`

var reloads []string // nil: the change needs a reload

func TestRuntimeRegistry(t *testing.T) {
	s1 := "server s1 10.0.0.1:80 weight 10"
	s2 := "server s2 10.0.0.2:80"
	rep := func(cfg, old, cur string) string { return strings.Replace(cfg, old, cur, 1) }
	r := func(old, cur string) string { return rep(registryBase, old, cur) }
	both := func(s1New, s2New string) string { return rep(r(s1, s1New), s2, s2New) }
	withS2 := func(s2Line string) string { return r(s2, s2Line) }
	g := func(lines string) string { return "global\n" + lines + "\n" + registryBase }
	dsMaxconn := r("backend be from d\n", "backend be from d\n  default-server maxconn 20\n")
	unpublished := r("backend be from d\n", "backend be from d\n  be-unpublished\n")
	del := []string{
		"DisableAgentCheck be s2", "SetServerState be s2 maint", "ShutdownSessionsServer be s2",
		"WaitServerRemovable be s2 500ms", "DeleteServer be s2",
	}
	ready := "SetServerState be s3 ready"
	// add is what adding s3 with attrs calls: the add, the read-back, then after.
	add := func(attrs string, after ...string) []string {
		return append([]string{"AddServer be s3 " + attrs, "GetServersState be"}, after...)
	}
	tests := []struct {
		name, old, cur string
		want           []string
	}{
		{"no change", registryBase, registryBase, []string{}},
		{"weight changed", registryBase, r(s1, "server s1 10.0.0.1:80 weight 20"), []string{"SetServerWeight be s1 20"}},
		{
			"weight removed with default-server",
			r("backend be from d\n", "backend be from d\n  default-server weight 5\n"),
			rep(r("backend be from d\n", "backend be from d\n  default-server weight 5\n"), s1, "server s1 10.0.0.1:80"),
			reloads,
		},
		{"weight removed", registryBase, r(s1, "server s1 10.0.0.1:80"), reloads},
		{"address changed", registryBase, r(s1, "server s1 10.0.0.9:80 weight 10"), []string{"SetServerAddr be s1 10.0.0.9 80"}},
		{"port changed", registryBase, r(s1, "server s1 10.0.0.1:81 weight 10"), []string{"SetServerAddr be s1 10.0.0.1 81"}},
		{"host name", registryBase, r(s1, "server s1 example.com:80 weight 10"), reloads},
		{"host name to address", r(s1, "server s1 example.com:80 weight 10"), registryBase, reloads},
		{"port removed", registryBase, r(s1, "server s1 10.0.0.1 weight 10"), reloads},
		{"ipv6", withS2("server s2 [::1]:80"), withS2("server s2 [::2]:8080"), []string{"SetServerAddr be s2 ::2 8080"}},
		{"disabled added", registryBase, withS2(s2 + " disabled"), []string{"SetServerState be s2 maint"}},
		{"disabled removed", withS2(s2 + " disabled"), registryBase, []string{"SetServerState be s2 ready"}},
		{"disabled to enabled", withS2(s2 + " disabled"), withS2(s2 + " enabled"), []string{"SetServerState be s2 ready"}},
		{"enabled added", registryBase, withS2(s2 + " enabled"), []string{"SetServerState be s2 ready"}},
		{"check port", withS2(s2 + " check port 9000"), withS2(s2 + " check port 9001"), []string{"SetServerCheckPort be s2 9001"}},
		{"agent-check added", withS2(s2 + " agent-port 5000"), withS2(s2 + " agent-check agent-port 5000"), []string{"EnableAgentCheck be s2"}},
		{"agent-check removed", withS2(s2 + " agent-check agent-port 5000"), withS2(s2 + " agent-port 5000"), []string{"DisableAgentCheck be s2"}},
		{"agent-addr", withS2(s2 + " agent-addr 10.0.0.5"), withS2(s2 + " agent-addr 10.0.0.6"), []string{"SetServerAgentAddr be s2 10.0.0.6"}},
		{"agent-send plain", withS2(s2 + " agent-send hello"), withS2(s2 + " agent-send bye"), []string{"SetServerAgentSend be s2 bye"}},
		{"agent-send quoted", withS2(s2 + " agent-send hello"), withS2(s2 + ` agent-send "a b"`), reloads},
		{"server inter", registryBase, withS2(s2 + " inter 3s"), reloads},
		{"server maxconn changed", withS2(s2 + " maxconn 10"), withS2(s2 + " maxconn 50"), []string{"SetServerMaxconn be s2 50"}},
		{"server maxconn added", registryBase, withS2(s2 + " maxconn 10"), []string{"SetServerMaxconn be s2 10"}},
		{"server maxconn removed", withS2(s2 + " maxconn 10"), registryBase, reloads},
		{"server maxconn removed with default-server", rep(dsMaxconn, s2, s2+" maxconn 10"), dsMaxconn, reloads},
		{"server agent-port", withS2(s2 + " agent-port 5000"), withS2(s2 + " agent-port 5001"), []string{"SetServerAgentPort be s2 5001"}},
		{"server check addr", withS2(s2 + " check addr 10.0.0.5"), withS2(s2 + " check addr 10.0.0.6"), []string{"SetServerCheckAddr be s2 10.0.0.6 0"}},
		{"server check addr host name", withS2(s2 + " check addr 10.0.0.5"), withS2(s2 + " check addr example.com"), reloads},
		{"server ssl", registryBase, withS2(s2 + " ssl"), reloads},
		{"server from added", registryBase, withS2(s2 + " from srv:s1"), reloads},
		{"server from removed", withS2(s2 + " from srv:s1"), registryBase, reloads},
		{
			"server from kept, weight changed",
			withS2(s2 + " from srv:s1"),
			withS2("server s2 10.0.0.2:80 from srv:s1 weight 3"),
			[]string{"SetServerWeight be s2 3"},
		},
		{"add server with from", registryBase, registryBase + "  server s3 10.0.0.3:80 from srv:s1\n", add("10.0.0.3:80 from srv:s1", ready)},
		{
			"weight changed, another section copies the server",
			registryBase + "\nbackend b2 from d\n  server y 10.0.0.2:80 from srv:be/s1\n",
			r(s1, "server s1 10.0.0.1:80 weight 20") + "\nbackend b2 from d\n  server y 10.0.0.2:80 from srv:be/s1\n",
			[]string{"SetServerWeight be s1 20"},
		},
		{
			"weight changed, another section copies the default-server",
			registryBase + "\nbackend b2 from d\n  server y 10.0.0.2:80 from be:be\n",
			r(s1, "server s1 10.0.0.1:80 weight 20") + "\nbackend b2 from d\n  server y 10.0.0.2:80 from be:be\n",
			[]string{"SetServerWeight be s1 20"},
		},
		{"delete server with from", withS2(s2 + " from srv:s1"), r(s2+"\n", ""), del},
		{
			"add server, default-servers are not merged",
			r("backend be from d\n", "backend be from d\n  default-server weight 5\n  default-server name pool weight 7\n"),
			r("backend be from d\n", "backend be from d\n  default-server weight 5\n  default-server name pool weight 7\n") + "  server s3 10.0.0.3:80\n",
			add("10.0.0.3:80 from be:", ready),
		},
		{"add plain", registryBase, registryBase + "  server s3 10.0.0.3:80\n", add("10.0.0.3:80 from be:", ready)},
		{
			"add with check", registryBase, registryBase + "  server s3 10.0.0.3:80 check\n",
			add("10.0.0.3:80 from be: check", "EnableServerHealth be s3", ready),
		},
		{
			"add with agent-check", registryBase, registryBase + "  server s3 10.0.0.3:80 agent-check agent-port 5000\n",
			add("10.0.0.3:80 from be: agent-check agent-port 5000", "EnableAgentCheck be s3", ready),
		},
		{"add disabled", registryBase, registryBase + "  server s3 10.0.0.3:80 disabled\n", add("10.0.0.3:80 from be: disabled")},
		{
			"add resolve options without resolvers", registryBase,
			registryBase + "  server s3 10.0.0.3:80 check resolve-net 10.0.0.0/8 resolve-opts allow-dup-ip,ignore-weight weight 80\n",
			add("10.0.0.3:80 from be: check weight 80", "EnableServerHealth be s3", ready),
		},
		{
			"add resolve options with resolvers", registryBase,
			registryBase + "  server s3 10.0.0.3:80 resolvers mydns resolve-opts allow-dup-ip resolve-prefer ipv4\n",
			add("10.0.0.3:80 from be: resolvers mydns resolve-opts allow-dup-ip resolve-prefer ipv4", ready),
		},
		{
			"add two, one read-back", registryBase, registryBase + "  server s3 10.0.0.3:80\n  server s4 10.0.0.4:80 check\n",
			[]string{
				"AddServer be s3 10.0.0.3:80 from be:", "AddServer be s4 10.0.0.4:80 from be: check", "GetServersState be",
				ready, "EnableServerHealth be s4", "SetServerState be s4 ready",
			},
		},
		{"add host name", registryBase, registryBase + "  server s3 example.com:80\n", reloads},
		{"add quoted", registryBase, registryBase + "  server s3 10.0.0.3:80 agent-send \"a b\"\n", reloads},
		{"add before existing", registryBase, r(s2, "server s3 10.0.0.3:80\n  "+s2), reloads},
		{"delete", registryBase, r(s2+"\n", ""), del},
		{
			"replace server", registryBase, r(s2, "server s3 10.0.0.3:80"),
			slices.Concat(del, add("10.0.0.3:80 from be:", ready)),
		},
		{
			"mixed", registryBase, rep(r(s2+"\n", ""), s1, "server s1 10.0.0.1:80 weight 20\n  server s3 10.0.0.3:80"),
			slices.Concat(del, []string{"SetServerWeight be s1 20"}, add("10.0.0.3:80 from be:", ready)),
		},
		{"both servers", registryBase, both("server s1 10.0.0.1:80 weight 20", s2+" disabled"), []string{"SetServerWeight be s1 20", "SetServerState be s2 maint"}},
		{"be-unpublished added", registryBase, unpublished, []string{"UnpublishBackend be"}},
		{"be-unpublished removed", unpublished, registryBase, []string{"PublishBackend be"}},
		{"be-unpublished kept", unpublished, unpublished, []string{}},
		{"be-unpublished comment changed", unpublished, r("backend be from d\n", "backend be from d\n  be-unpublished # note\n"), []string{}},
		{
			"be-unpublished added and server weight", registryBase,
			rep(unpublished, s1, "server s1 10.0.0.1:80 weight 20"),
			[]string{"UnpublishBackend be", "SetServerWeight be s1 20"},
		},
		{
			"be-unpublished and disabled added", registryBase,
			r("backend be from d\n", "backend be from d\n  disabled\n  be-unpublished\n"), reloads,
		},
		{"frontend maxconn", registryBase, r("maxconn 50", "maxconn 100"), []string{"SetFrontendMaxConn fe 100"}},
		{"frontend maxconn zero", registryBase, r("maxconn 50", "maxconn 0"), reloads},
		{"frontend maxconn removed", registryBase, r("  maxconn 50\n", ""), reloads},
		{"global maxconn", g("  maxconn 100\n"), g("  maxconn 200\n"), []string{"SetGlobalMaxConn 200"}},
		{"global maxconn zero", g("  maxconn 100\n"), g("  maxconn 0\n"), reloads},
		{"global maxconnrate", g("  maxconnrate 10\n"), g("  maxconnrate 20\n"), []string{"SetRateLimitConnectionsGlobal 20"}},
		{"global maxconnrate zero", g("  maxconnrate 10\n"), g("  maxconnrate 0\n"), []string{"SetRateLimitConnectionsGlobal 0"}},
		{"global maxsessrate", g("  maxsessrate 10\n"), g("  maxsessrate 30\n"), []string{"SetRateLimitSessionsGlobal 30"}},
		{"global maxsslrate", g("  maxsslrate 10\n"), g("  maxsslrate 40\n"), []string{"SetRateLimitSSLSessionGlobal 40"}},
		{"global maxcomprate", g("  maxcomprate 10\n"), g("  maxcomprate 50\n"), []string{"SetRateLimitHTTPCompressionGlobal 50"}},
		{"global maxconn removed", g("  daemon\n  maxconn 100\n"), g("  daemon\n"), reloads},
		{"global nbthread", g("  nbthread 2\n"), g("  nbthread 4\n"), reloads},
		{
			"global maxconn and server weight", g("  maxconn 100\n"),
			"global\n  maxconn 200\n\n" + r(s1, "server s1 10.0.0.1:80 weight 20"),
			[]string{"SetGlobalMaxConn 200", "SetServerWeight be s1 20"},
		},
		{
			"default-server changed",
			r("backend be from d\n", "backend be from d\n  default-server weight 5\n"),
			r("backend be from d\n", "backend be from d\n  default-server weight 6\n"),
			reloads,
		},
		{
			"server-template changed",
			registryBase + "  server-template srv 1-3 10.0.1.1:80\n",
			registryBase + "  server-template srv 1-4 10.0.1.1:80\n",
			reloads,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, registryCalls(t, tc.old, tc.cur))
		})
	}
}

// TestRuntimeRegistryAddServerOrigin: the from of the line is sent as written,
// be: without one, and what the origin configures decides the calls after
// the read-back.
func TestRuntimeRegistryAddServerOrigin(t *testing.T) {
	const paused, check, agent = checkPaused, checkConfigured, checkConfigured
	health, agentOn, ready := "EnableServerHealth be s3", "EnableAgentCheck be s3", "SetServerState be s3 ready"
	tests := []struct {
		name, server, want string
		origin             [2]int64 // srv_check_state, srv_agent_state from the origin
		after              []string
	}{
		{name: "no from", server: "weight 7", want: "from be: weight 7", after: []string{ready}},
		{name: "from none", server: "from none", want: "from none", after: []string{ready}},
		{name: "from other backend", server: "from be:other", want: "from be:other", after: []string{ready}},
		{name: "from named default-server", server: "from srv:pool weight 7", want: "from srv:pool weight 7", after: []string{ready}},
		{name: "from server", server: "from srv:s1", want: "from srv:s1", after: []string{ready}},
		{name: "from server of other backend", server: "from srv:other/s1", want: "from srv:other/s1", after: []string{ready}},
		{name: "origin check", want: "from be:", origin: [2]int64{check}, after: []string{health, ready}},
		{name: "origin check, no-check on line", server: "no-check", want: "from be:", origin: [2]int64{check}, after: []string{ready}},
		{name: "origin agent", want: "from be:", origin: [2]int64{0, agent}, after: []string{agentOn, ready}},
		{name: "origin agent, no-agent-check on line", server: "no-agent-check", want: "from be:", origin: [2]int64{0, agent}, after: []string{ready}},
		{name: "origin disabled", want: "from be:", origin: [2]int64{paused}},
		{name: "origin disabled, enabled on line", server: "enabled", want: "from be:", origin: [2]int64{paused}, after: []string{ready}},
		{name: "origin check and agent and disabled", want: "from be:", origin: [2]int64{check | paused, agent}, after: []string{health, agentOn}},
		{name: "enabled on line", server: "weight 5 enabled", want: "from be: weight 5", after: []string{ready}},
		{name: "disabled then enabled on line", server: "disabled enabled", want: "from be:", after: []string{ready}},
		{name: "check then no-check on line", server: "check no-check", want: "from be:", after: []string{ready}},
		{name: "other no- keyword passed through", server: "no-ssl", want: "from be: no-ssl", after: []string{ready}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rt := &recordingRuntime{origin: map[string][2]int64{"be/s3": tc.origin}}
			cur := registryBase + strings.TrimRight("  server s3 10.0.0.3:80 "+tc.server, " ") + "\n"
			want := append([]string{"AddServer be s3 10.0.0.3:80 " + tc.want, "GetServersState be"}, tc.after...)
			require.Equal(t, want, runtimeCalls(t, newRuntimeApplyParser(t, registryBase), newRuntimeApplyParser(t, cur), rt))
		})
	}
}

// TestRuntimeRegistryAddServerNoState: an added server HAProxy does not
// report cannot be started, so the commit reloads.
func TestRuntimeRegistryAddServerNoState(t *testing.T) {
	tests := map[string]struct {
		rt      *recordingRuntime
		wantErr string
	}{
		"read-back fails":  {&recordingRuntime{failOn: "GetServersState"}, errRecorded.Error()},
		"server not found": {&recordingRuntime{noState: true}, "no state for added server be/s3"},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var rec commitRecorder
			c := newApplyClient(t, registryBase, tc.rt, &rec)
			postRaw(t, c, registryBase+"  server s3 10.0.0.3:80\n")
			res := rec.one(t)
			require.True(t, res.Reload)
			require.ErrorContains(t, res.Err, tc.wantErr)
			require.Equal(t, []string{"AddServer be s3 10.0.0.3:80 from be:", "GetServersState be"}, tc.rt.calls)
		})
	}
}

// implicitDefaultsCfg has a frontend and a backend without from: the startup
// parser names the defaults section they inherit, transaction parsers do not.
const implicitDefaultsCfg = `defaults d
  mode http
  default-server check weight 5

frontend fe
  bind :80
  default_backend be

backend be
  server s1 10.0.0.1:80 weight 10
`

var implicitWeightChanged = strings.Replace(implicitDefaultsCfg, "weight 10", "weight 20", 1) //nolint:gochecknoglobals

var addImplicitS3 = []string{"AddServer be s3 10.0.0.3:80 from be:", "GetServersState be", "SetServerState be s3 ready"} //nolint:gochecknoglobals

// newNoNamedParser builds a parser the way transaction parsers are built: a
// section without from gets no defaults section name.
func newNoNamedParser(t *testing.T, cfg string) parser.Parser {
	t.Helper()
	p, err := parser.New(parser_options.String(cfg), parser_options.NoNamedDefaultsFrom)
	require.NoError(t, err)
	return p
}

func TestRuntimeRegistryImplicitDefaults(t *testing.T) {
	t.Run("add server", func(t *testing.T) {
		got := parserCalls(t, newNoNamedParser(t, implicitDefaultsCfg), newNoNamedParser(t, implicitDefaultsCfg+"  server s3 10.0.0.3:80\n"))
		require.Equal(t, addImplicitS3, got)
	})
	t.Run("named old, unnamed new", func(t *testing.T) {
		got := parserCalls(t, newRuntimeApplyParser(t, implicitDefaultsCfg), newNoNamedParser(t, implicitWeightChanged))
		require.Equal(t, []string{"SetServerWeight be s1 20"}, got)
	})
}

// haproxyBin returns a stand-in HAProxy 3.2 binary: with it the client reads
// its configuration file without NoNamedDefaultsFrom, as with a real HAProxy
// 2.4 or later, while its transaction parsers use it.
func haproxyBin(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "haproxy")
	require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\necho 'HAProxy version 3.2.0-1 2025/05/28 - https://haproxy.org/'\n"), 0o700))
	return path
}

func TestRuntimeRegistryClientImplicitDefaults(t *testing.T) {
	newClient := func(t *testing.T, rt *recordingRuntime, rec *commitRecorder) *client {
		t.Helper()
		c := newApplyClient(t, implicitDefaultsCfg, rt, rec, options.HAProxyBin(haproxyBin(t)))
		from, err := c.parser.SectionsDefaultsFromGet(parser.Backends, "be")
		require.NoError(t, err)
		require.Equal(t, "d", from, "the startup parser must name the implicit defaults section")
		return c
	}
	t.Run("unchanged", func(t *testing.T) {
		var rec commitRecorder
		rt := &recordingRuntime{}
		c := newClient(t, rt, &rec)
		postRaw(t, c, implicitDefaultsCfg)
		res := rec.one(t)
		require.False(t, res.Reload)
		require.NoError(t, res.Err)
		require.Empty(t, rt.calls)
	})
	t.Run("weight then create", func(t *testing.T) {
		var rec commitRecorder
		rt := &recordingRuntime{}
		c := newClient(t, rt, &rec)
		postRaw(t, c, implicitWeightChanged)
		res := rec.one(t)
		require.False(t, res.Reload)
		require.NoError(t, res.Err)
		require.Equal(t, []string{"SetServerWeight be s1 20"}, rt.calls)

		rec, rt.calls = nil, nil
		port := int64(80)
		require.NoError(t, c.CreateServer(BackendParentName, "be", &models.Server{Name: "s3", Address: "10.0.0.3", Port: &port}, "", currentVersion(t, c)))
		res = rec.one(t)
		require.False(t, res.Reload)
		require.NoError(t, res.Err)
		require.Equal(t, addImplicitS3, rt.calls)
	})
}

// TestServerItems: only the line counts, default-server lines are not merged.
func TestServerItems(t *testing.T) {
	cfg := `defaults a
  default-server check weight 1

backend be from a
  default-server inter 3s
  server s1 10.0.0.1:80 check weight 1 weight 2
  server s2 10.0.0.2:80 from srv:s1 weight 4

backend empty from a
  mode http
`
	p := newRuntimeApplyParser(t, cfg)
	items, err := serverItems(p, parser.Backends, "be")
	require.NoError(t, err)
	require.Equal(t, []item{
		{name: "s1", options: []option{{"address", "10.0.0.1:80"}, {"check", ""}, {"weight", "2"}}},
		{name: "s2", options: []option{{"address", "10.0.0.2:80"}, {"from", "srv:s1"}, {"weight", "4"}}},
	}, items)

	items, err = serverItems(p, parser.Backends, "empty")
	require.NoError(t, err)
	require.Empty(t, items)
}

func TestHostPort(t *testing.T) {
	tests := []struct {
		addr string
		ip   string
		port int
		ok   bool
	}{
		{"10.0.0.1", "10.0.0.1", 0, true},
		{"10.0.0.1:80", "10.0.0.1", 80, true},
		{"10.0.0.1:0", "10.0.0.1", 0, true},
		{"[::1]:80", "::1", 80, true},
		{"[::1]", "", 0, false},
		{"::1", "", 0, false},
		{"example.com", "", 0, false},
		{"example.com:80", "", 0, false},
		{"unix@/run/s.sock", "", 0, false},
		{"/run/s.sock", "", 0, false},
		{"ipv4@10.0.0.1:80", "", 0, false},
		{"10.0.0.1:+80", "", 0, false},
		{"10.0.0.1:-80", "", 0, false},
		{"10.0.0.1:80-90", "", 0, false},
		{"10.0.0.1:", "", 0, false},
		{"10.0.0.1:70000", "", 0, false},
		{"", "", 0, false},
	}
	for _, tc := range tests {
		t.Run(tc.addr, func(t *testing.T) {
			ip, port, ok := hostPort(tc.addr)
			require.Equal(t, tc.ok, ok)
			require.Equal(t, tc.ip, ip)
			require.Equal(t, tc.port, port)
		})
	}
}

func TestRuntimeRegistryCommitError(t *testing.T) {
	var rec commitRecorder
	rt := &recordingRuntime{failOn: "SetServerState"}
	c := newApplyClient(t, registryBase, rt, &rec)
	postRaw(t, c, strings.Replace(registryBase, "  server s2 10.0.0.2:80\n", "", 1))
	res := rec.one(t)
	require.True(t, res.Reload)
	require.ErrorIs(t, res.Err, errRecorded)
	require.Equal(t, []string{"DisableAgentCheck be s2", "SetServerState be s2 maint"}, rt.calls)
}

func TestRuntimeRegistryGlobalCommitError(t *testing.T) {
	var rec commitRecorder
	rt := &recordingRuntime{failOn: "SetGlobalMaxConn"}
	cfg := "global\n  maxconn 100\n\n" + registryBase
	c := newApplyClient(t, cfg, rt, &rec)
	postRaw(t, c, strings.Replace(cfg, "maxconn 100", "maxconn 200", 1))
	res := rec.one(t)
	require.True(t, res.Reload)
	require.ErrorIs(t, res.Err, errRecorded)
	require.Equal(t, []string{"SetGlobalMaxConn 200"}, rt.calls)
}

func TestRuntimeRegistryClient(t *testing.T) {
	tests := map[string]struct {
		do   func(t *testing.T, c *client)
		want []string
	}{
		"edit weight": {
			do: func(t *testing.T, c *client) {
				t.Helper()
				_, srv, err := c.GetServer("s1", BackendParentName, "be", "")
				require.NoError(t, err)
				weight := int64(20)
				srv.Weight = &weight
				require.NoError(t, c.EditServer("s1", BackendParentName, "be", srv, "", currentVersion(t, c)))
			},
			want: []string{"SetServerWeight be s1 20"},
		},
		"create": {
			do: func(t *testing.T, c *client) {
				t.Helper()
				port := int64(80)
				srv := &models.Server{Name: "s3", Address: "10.0.0.3", Port: &port, ServerParams: models.ServerParams{Check: "enabled"}}
				require.NoError(t, c.CreateServer(BackendParentName, "be", srv, "", currentVersion(t, c)))
			},
			want: []string{"AddServer be s3 10.0.0.3:80 from be: check", "GetServersState be", "EnableServerHealth be s3", "SetServerState be s3 ready"},
		},
		"create with from": {
			do: func(t *testing.T, c *client) {
				t.Helper()
				port := int64(80)
				srv := &models.Server{Name: "s3", Address: "10.0.0.3", Port: &port, ServerParams: models.ServerParams{From: "srv:s1", Check: "enabled"}}
				require.NoError(t, c.CreateServer(BackendParentName, "be", srv, "", currentVersion(t, c)))
			},
			want: []string{"AddServer be s3 10.0.0.3:80 from srv:s1 check", "GetServersState be", "EnableServerHealth be s3", "SetServerState be s3 ready"},
		},
		"create maintenance disabled": {
			do: func(t *testing.T, c *client) {
				t.Helper()
				port := int64(80)
				srv := &models.Server{Name: "s3", Address: "10.0.0.3", Port: &port, ServerParams: models.ServerParams{Maintenance: "disabled"}}
				require.NoError(t, c.CreateServer(BackendParentName, "be", srv, "", currentVersion(t, c)))
				data, err := os.ReadFile(c.ConfigurationFile)
				require.NoError(t, err)
				require.Contains(t, string(data), "server s3 10.0.0.3:80 enabled")
			},
			want: []string{"AddServer be s3 10.0.0.3:80 from be:", "GetServersState be", "SetServerState be s3 ready"},
		},
		"create resolve options without resolvers": {
			do: func(t *testing.T, c *client) {
				t.Helper()
				port, weight := int64(8080), int64(80)
				srv := &models.Server{Name: "s3", Address: "10.1.0.1", Port: &port, ServerParams: models.ServerParams{
					Check: "enabled", Weight: &weight, ResolveNet: "10.0.0.0/8,10.200.200.0/12", ResolveOpts: "allow-dup-ip,ignore-weight",
				}}
				require.NoError(t, c.CreateServer(BackendParentName, "be", srv, "", currentVersion(t, c)))
				data, err := os.ReadFile(c.ConfigurationFile)
				require.NoError(t, err)
				require.Contains(t, string(data), "resolve-opts allow-dup-ip,ignore-weight")
			},
			want: []string{"AddServer be s3 10.1.0.1:8080 from be: check weight 80", "GetServersState be", "EnableServerHealth be s3", "SetServerState be s3 ready"},
		},
		"delete": {
			do: func(t *testing.T, c *client) {
				t.Helper()
				require.NoError(t, c.DeleteServer("s2", BackendParentName, "be", "", currentVersion(t, c)))
			},
			want: []string{
				"DisableAgentCheck be s2", "SetServerState be s2 maint", "ShutdownSessionsServer be s2",
				"WaitServerRemovable be s2 500ms", "DeleteServer be s2",
			},
		},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			var rec commitRecorder
			rt := &recordingRuntime{}
			c := newCommitClient(t, registryBase, options.RuntimeApply(func() runtime.Runtime { return rt }, rec.onCommit))
			tc.do(t, c)
			res := rec.one(t)
			require.False(t, res.Reload)
			require.NoError(t, res.Err)
			require.Equal(t, tc.want, rt.calls)
		})
	}
}
