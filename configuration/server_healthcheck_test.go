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
	"testing"

	strfmt "github.com/go-openapi/strfmt"
	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_options "github.com/haproxytech/client-native/v35/config-parser/options"
	"github.com/haproxytech/client-native/v35/config-parser/params"
	config_options "github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

// TestServerHealthcheckRoundTrip attaches a healthcheck section to server,
// default-server and server-template lines.
func TestServerHealthcheckRoundTrip(t *testing.T) {
	config := `healthcheck my-check
  type httpchk GET /health

backend b
  default-server healthcheck my-check
  server s1 127.0.0.1:80 check healthcheck my-check
  server s2 127.0.0.1:81 check
  server-template srv 1-3 app.example.com:80 check healthcheck my-check
`
	p, err := parser.New(parser_options.String(config))
	require.NoError(t, err)
	// the parser keeps every line as written
	require.Contains(t, p.String(), config)

	servers, err := ParseServers(BackendParentName, "b", p)
	require.NoError(t, err)
	require.Len(t, servers, 2)
	require.Equal(t, "my-check", servers[0].Healthcheck)
	require.Empty(t, servers[1].Healthcheck)
	require.NoError(t, servers[0].Validate(strfmt.Default))

	opt := &config_options.ConfigurationOptions{}
	require.Equal(t, "check healthcheck my-check", params.ServerOptionsString(SerializeServerParams(servers[0].ServerParams, opt)))
	require.Equal(t, "check", params.ServerOptionsString(SerializeServerParams(servers[1].ServerParams, opt)))

	backend := &models.BackendBase{}
	require.NoError(t, ParseSection(backend, parser.Backends, "b", p))
	require.NotNil(t, backend.DefaultServer)
	require.Equal(t, "my-check", backend.DefaultServer.Healthcheck)

	templates, err := ParseServerTemplates("b", p)
	require.NoError(t, err)
	require.Len(t, templates, 1)
	require.Equal(t, "my-check", templates[0].Healthcheck)

	// a changed reference is written, a removed one drops the keyword
	servers[0].Healthcheck = "other-check"
	require.NoError(t, p.Set(parser.Backends, "b", "server", SerializeServer(*servers[0], opt), 0))
	require.Contains(t, p.String(), "server s1 127.0.0.1:80 check healthcheck other-check\n")
	servers[0].Healthcheck = ""
	require.NoError(t, p.Set(parser.Backends, "b", "server", SerializeServer(*servers[0], opt), 0))
	require.Contains(t, p.String(), "server s1 127.0.0.1:80 check\n")

	invalid := models.ServerParams{Healthcheck: "my check"}
	require.Error(t, invalid.Validate(strfmt.Default))
}
