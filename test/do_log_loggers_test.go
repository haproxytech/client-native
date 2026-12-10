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

package test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/haproxytech/client-native/v35/configuration"
	"github.com/stretchr/testify/require"
)

const doLogLoggersConf = `# _version=1
global
  log stdout format raw local0

loggers mylog
  log 127.0.0.1:514 local0

loggers otherlog
  log 127.0.0.1:515 local1

log-profile prof
  on any format "%ci"

defaults
  mode http
  log to mylog
  timeout connect 5s
  timeout client 5s
  timeout server 5s

frontend fe
  bind :8080
  log to mylog,otherlog
  quic-initial do-log to mylog
  tcp-request connection do-log to mylog
  tcp-request session do-log profile prof to mylog,otherlog if TRUE
  tcp-request content do-log to otherlog unless FALSE
  http-request do-log to mylog,otherlog
  http-response do-log profile prof to mylog if TRUE
  http-after-response do-log to otherlog
  default_backend be

backend be
  tcp-response content do-log to mylog,otherlog if TRUE
  server s1 127.0.0.1:8081
`

func TestDoLogLoggers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "haproxy.cfg")
	require.NoError(t, os.WriteFile(path, []byte(doLogLoggersConf), 0o600))
	c, err := prepareClient(path)
	require.NoError(t, err)

	const fe, be = configuration.FrontendParentName, configuration.BackendParentName
	one, other, both := []string{"mylog"}, []string{"otherlog"}, []string{"mylog", "otherlog"}

	_, quic, err := c.GetQUICInitialRules(fe, "fe", "")
	require.NoError(t, err)
	require.Len(t, quic, 1)
	require.Equal(t, one, quic[0].Loggers)

	_, tcpReq, err := c.GetTCPRequestRules(fe, "fe", "")
	require.NoError(t, err)
	require.Len(t, tcpReq, 3)
	require.Equal(t, one, tcpReq[0].Loggers)
	require.Equal(t, both, tcpReq[1].Loggers)
	require.Equal(t, "prof", tcpReq[1].LogProfile)
	require.Equal(t, "TRUE", tcpReq[1].CondTest)
	require.Equal(t, other, tcpReq[2].Loggers)
	require.Equal(t, "unless", tcpReq[2].Cond)

	_, httpReq, err := c.GetHTTPRequestRules(fe, "fe", "")
	require.NoError(t, err)
	require.Len(t, httpReq, 1)
	require.Equal(t, both, httpReq[0].Loggers)

	_, httpRes, err := c.GetHTTPResponseRules(fe, "fe", "")
	require.NoError(t, err)
	require.Len(t, httpRes, 1)
	require.Equal(t, one, httpRes[0].Loggers)
	require.Equal(t, "prof", httpRes[0].LogProfile)

	_, httpAfter, err := c.GetHTTPAfterResponseRules(fe, "fe", "")
	require.NoError(t, err)
	require.Len(t, httpAfter, 1)
	require.Equal(t, other, httpAfter[0].Loggers)

	_, tcpRes, err := c.GetTCPResponseRules(be, "be", "")
	require.NoError(t, err)
	require.Len(t, tcpRes, 1)
	require.Equal(t, both, tcpRes[0].Loggers)

	// writing the models back keeps every rule, the edited ones aside
	httpReq[0].Loggers = one
	httpReq[0].LogProfile = "prof"
	httpAfter[0].Loggers = nil
	version := int64(1)
	require.NoError(t, c.ReplaceQUICInitialRules(fe, "fe", quic, "", version))
	version++
	require.NoError(t, c.ReplaceTCPRequestRules(fe, "fe", tcpReq, "", version))
	version++
	require.NoError(t, c.ReplaceHTTPRequestRules(fe, "fe", httpReq, "", version))
	version++
	require.NoError(t, c.ReplaceHTTPResponseRules(fe, "fe", httpRes, "", version))
	version++
	require.NoError(t, c.ReplaceHTTPAfterResponseRules(fe, "fe", httpAfter, "", version))
	version++
	require.NoError(t, c.ReplaceTCPResponseRules(be, "be", tcpRes, "", version))

	raw, err := os.ReadFile(path)
	require.NoError(t, err)
	for _, line := range []string{
		"log to mylog",
		"log to mylog,otherlog",
		"quic-initial do-log to mylog",
		"tcp-request connection do-log to mylog",
		"tcp-request session do-log profile prof to mylog,otherlog if TRUE",
		"tcp-request content do-log to otherlog unless FALSE",
		"http-request do-log profile prof to mylog",
		"http-response do-log profile prof to mylog if TRUE",
		"http-after-response do-log",
		"tcp-response content do-log to mylog,otherlog if TRUE",
	} {
		require.Contains(t, string(raw), "\n  "+line+"\n")
	}

	httpReq[0].Loggers = []string{"my log"}
	err = c.ReplaceHTTPRequestRules(fe, "fe", httpReq, "", version+1)
	require.ErrorIs(t, err, configuration.ErrValidationError)
}
