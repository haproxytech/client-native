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
	"encoding/json"
	"strings"
	"testing"

	"github.com/go-openapi/strfmt"
	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
	config_options "github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func parseGlobalJSON(t *testing.T, config string) string {
	t.Helper()
	p, err := parser.New(parser_options.String(config))
	require.NoError(t, err)
	global, err := ParseGlobalSection(p)
	require.NoError(t, err)
	data, err := json.Marshal(global)
	require.NoError(t, err)
	return string(data)
}

func serializeGlobalJSON(t *testing.T, config, payload string) string {
	t.Helper()
	p, err := parser.New(parser_options.String(config))
	require.NoError(t, err)
	var global models.Global
	require.NoError(t, json.Unmarshal([]byte(payload), &global))
	require.NoError(t, global.Validate(strfmt.Default))
	require.NoError(t, SerializeGlobalSection(p, &global, &config_options.ConfigurationOptions{}))
	return p.String()
}

func TestGlobalHAProxy35Keywords(t *testing.T) {
	for _, tc := range []struct {
		name  string
		lines []string
		want  string
	}{
		{"comp res ring", []string{"tune.comp.res.ring off"}, `{"tune_options":{"comp_res_ring":"disabled"}}`},
		{
			"debug file directories",
			[]string{"tune.debug-file-directory /opt/debug", "tune.debug-file-directory /srv/debug"},
			`{"tune_options":{"debug_file_directories":["/opt/debug","/srv/debug"]}}`,
		},
		{"disable elf symbols", []string{"tune.disable-elf-symbols"}, `{"tune_options":{"disable_elf_symbols":true}}`},
		{
			"fd tables",
			[]string{"expose-experimental-directives", "tune.fd.tables per-thread-group"},
			`{"expose_experimental_directives":true,"tune_options":{"fd_tables":"per-thread-group"}}`,
		},
		{
			"ssl workaround bogus keylogfile",
			[]string{"expose-experimental-directives", "ssl-workaround-bogus-keylogfile on"},
			`{"expose_experimental_directives":true,"ssl_options":{"workaround_bogus_keylogfile":"enabled"}}`,
		},
		{
			"ssl workaround bogus keylogfile off",
			[]string{"expose-experimental-directives", "ssl-workaround-bogus-keylogfile off"},
			`{"expose_experimental_directives":true,"ssl_options":{"workaround_bogus_keylogfile":"disabled"}}`,
		},
		{"h2 fe enabled", []string{"tune.h2.fe.enabled off"}, `{"tune_options":{"h2_fe_enabled":"disabled"}}`},
		{"sched remote work budget", []string{"tune.sched.remote-work-budget 32"}, `{"tune_options":{"sched_remote_work_budget":32}}`},
		{"keyupdate rate limit", []string{"tune.ssl.keyupdate-rate-limit 0"}, `{"tune_ssl_options":{"keyupdate_rate_limit":0}}`},
		{"ktls unsafe", []string{"tune.ssl.ktls-unsafe"}, `{"tune_ssl_options":{"ktls_unsafe":true}}`},
		{"vars from map max", []string{"tune.vars.from-map.max 0"}, `{"tune_vars_options":{"from_map_max":0}}`},
		{"worker id", []string{`worker-id "node1-${HAPROXY_WORKER_ID}"`}, `{"worker_id":"\"node1-${HAPROXY_WORKER_ID}\""}`},
		{"on unreliable rules", []string{"on-unreliable-rules warn"}, `{"on_unreliable_rules":"warn"}`},
		{"unresolvable server fqdn", []string{"unresolvable-server-fqdn warn"}, `{"unresolvable_server_fqdn":"warn"}`},
		{
			"request violations",
			[]string{"acceptable-http-request-violations none", "acceptable-http-request-violations +non-ascii-in-url,fragment-in-url"},
			`{"acceptable_http_request_violations":["none","+non-ascii-in-url,fragment-in-url"]}`,
		},
		{
			"response violations",
			[]string{"acceptable-http-response-violations all", "acceptable-http-response-violations -http-1.0-status-1xx"},
			`{"acceptable_http_response_violations":["all","-http-1.0-status-1xx"]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := "global\n  " + strings.Join(tc.lines, "\n  ") + "\n"
			require.JSONEq(t, tc.want, parseGlobalJSON(t, config))

			rendered := serializeGlobalJSON(t, "global\n", tc.want)
			require.Contains(t, rendered, config)
			require.JSONEq(t, tc.want, parseGlobalJSON(t, rendered))

			require.NotContains(t, serializeGlobalJSON(t, config, `{}`), strings.Fields(tc.lines[len(tc.lines)-1])[0])
		})
	}
}

func TestGlobalTuneDefaultsPurge(t *testing.T) {
	const both = `{"defaults_purge":true,"defaults_purge_servers":true}`
	for _, tc := range []struct {
		line    string
		want    string
		written string
	}{
		{"tune.defaults.purge", `{"defaults_purge":true}`, "tune.defaults.purge proxies"},
		{"tune.defaults.purge proxies", `{"defaults_purge":true}`, "tune.defaults.purge proxies"},
		{"tune.defaults.purge servers", `{"defaults_purge_servers":true}`, "tune.defaults.purge servers"},
		{"tune.defaults.purge all", both, "tune.defaults.purge all"},
		{"tune.defaults.purge proxies,servers", both, "tune.defaults.purge all"},
		{"tune.defaults.purge none", "", ""},
	} {
		t.Run(tc.line, func(t *testing.T) {
			config := "global\n  " + tc.line + "\n"
			// the parser alone keeps the line as written
			p, err := parser.New(parser_options.String(config))
			require.NoError(t, err)
			require.Contains(t, p.String(), config)

			parsed := parseGlobalJSON(t, config)
			if tc.want == "" {
				require.JSONEq(t, `{}`, parsed)
				require.NotContains(t, serializeGlobalJSON(t, config, parsed), "tune.defaults.purge")
				return
			}
			require.JSONEq(t, `{"tune_options":`+tc.want+`}`, parsed)

			rendered := serializeGlobalJSON(t, config, parsed)
			require.Contains(t, rendered, "\n  "+tc.written+"\n")
			require.JSONEq(t, parsed, parseGlobalJSON(t, rendered))
		})
	}
}

func TestGlobalOcspUpdateTimeout(t *testing.T) {
	const config = "global\n  ocsp-update.timeout 5s\n"
	require.JSONEq(t, `{"ocsp_update_options":{"timeout":5000}}`, parseGlobalJSON(t, config))

	rendered := serializeGlobalJSON(t, "global\n", `{"ocsp_update_options":{"timeout":5000}}`)
	require.Contains(t, rendered, "\n  ocsp-update.timeout 5000\n")
	// disable has a default in the model, so it is written with the object
	require.JSONEq(t, `{"ocsp_update_options":{"disable":false,"timeout":5000}}`, parseGlobalJSON(t, rendered))

	require.NotContains(t, serializeGlobalJSON(t, config, `{}`), "ocsp-update.timeout")
}

func TestGlobalHAProxy35KeywordsRejectInvalid(t *testing.T) {
	for _, payload := range []string{
		`{"tune_options":{"comp_res_ring":"on"}}`,
		`{"tune_options":{"debug_file_directories":["/opt/debug dir"]}}`,
		`{"tune_options":{"fd_tables":"per-thread"}}`,
		`{"ssl_options":{"workaround_bogus_keylogfile":"on"}}`,
		`{"tune_options":{"sched_remote_work_budget":-1}}`,
		`{"tune_ssl_options":{"keyupdate_rate_limit":-1}}`,
		`{"worker_id":"node 1"}`,
		`{"on_unreliable_rules":"alert"}`,
		`{"ocsp_update_options":{"timeout":-1}}`,
		`{"unresolvable_server_fqdn":"ignore"}`,
		`{"acceptable_http_request_violations":["none\n  maxconn 1"]}`,
		`{"acceptable_http_response_violations":["all, -http-1.0-status-1xx"]}`,
	} {
		t.Run(payload, func(t *testing.T) {
			var global models.Global
			require.NoError(t, json.Unmarshal([]byte(payload), &global))
			require.Error(t, global.Validate(strfmt.Default))
		})
	}
}
