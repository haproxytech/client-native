// Copyright 2026 HAProxy Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//    http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//

package configuration

import (
	"encoding/json"
	"strings"
	"testing"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
	config_options "github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

// keywords HAProxy 3.5 accepts for the deprecated tune.quic fields
const tuneQuicRerouted = `global
  tune.quic.fe.cc.max-frame-loss 5
  tune.quic.fe.cc.reorder-ratio 75
  tune.quic.fe.max-idle-timeout 10000
  tune.quic.fe.sec.retry-threshold 6
  tune.quic.fe.sock-per-conn force-off
  tune.quic.fe.stream.max-concurrent 100
  tune.quic.mem.tx-max 1k
`

// both spellings of each value, as returned to clients of either generation
const tuneQuicMirrored = `{
	"fe_cc_max_frame_loss": 5, "max_frame_loss": 5,
	"fe_cc_reorder_ratio": 75, "reorder_ratio": 75,
	"fe_max_idle_timeout": 10000, "frontend_max_idle_timeout": 10000,
	"fe_sec_retry_threshold": 6, "retry_threshold": 6,
	"fe_sock_per_conn": "force-off", "socket_owner": "listener",
	"fe_stream_max_concurrent": 100, "frontend_max_streams_bidi": 100,
	"mem_tx_max": 1024, "frontend_max_tx_memory": 1024
}`

func tuneQuicJSON(t *testing.T, config string) string {
	t.Helper()
	p, err := parser.New(parser_options.String(config))
	require.NoError(t, err)
	global, err := ParseGlobalSection(p)
	require.NoError(t, err)
	data, err := json.Marshal(global.TuneQuicOptions)
	require.NoError(t, err)
	return string(data)
}

func tuneQuicConfig(t *testing.T, config, payload string) string {
	t.Helper()
	p, err := parser.New(parser_options.String(config))
	require.NoError(t, err)
	global := models.Global{GlobalBase: models.GlobalBase{TuneQuicOptions: &models.TuneQuicOptions{}}}
	require.NoError(t, json.Unmarshal([]byte(payload), global.TuneQuicOptions))
	require.NoError(t, SerializeGlobalSection(p, &global, &config_options.ConfigurationOptions{}))
	return strings.TrimPrefix(p.String(), "\n")
}

func TestGlobalTuneQuicDeprecatedFields(t *testing.T) {
	const deprecated = `{
		"max_frame_loss": 5,
		"reorder_ratio": 75,
		"frontend_max_idle_timeout": 10000,
		"retry_threshold": 6,
		"socket_owner": "listener",
		"frontend_max_streams_bidi": 100,
		"frontend_max_tx_memory": 1024
	}`
	rendered := tuneQuicConfig(t, "global\n", deprecated)
	require.Equal(t, tuneQuicRerouted, rendered)
	require.JSONEq(t, tuneQuicMirrored, tuneQuicJSON(t, rendered))

	// the new field wins over its deprecated counterpart
	rendered = tuneQuicConfig(t, "global\n", `{
		"fe_max_idle_timeout": 20000, "frontend_max_idle_timeout": 10000,
		"fe_sock_per_conn": "default-on", "socket_owner": "listener"
	}`)
	require.Equal(t, "global\n  tune.quic.fe.max-idle-timeout 20000\n  tune.quic.fe.sock-per-conn default-on\n", rendered)
}

func TestGlobalTuneQuicRemovedSpellings(t *testing.T) {
	const removed = `global
  tune.quic.frontend.max-idle-timeout 10000
  tune.quic.frontend.max-streams-bidi 100
  tune.quic.frontend.max-tx-mem 1k
  tune.quic.max-frame-loss 5
  tune.quic.reorder-ratio 75
  tune.quic.retry-threshold 6
  tune.quic.socket-owner listener
`
	parsed := tuneQuicJSON(t, removed)
	require.JSONEq(t, tuneQuicMirrored, parsed)
	require.Equal(t, tuneQuicRerouted, tuneQuicConfig(t, removed, parsed))
	require.NotContains(t, tuneQuicConfig(t, removed, `{}`), "tune.quic")
}
