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
	cfg_options "github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func parseDefaultsDefaultServer(t *testing.T, config string) *models.DefaultServer {
	t.Helper()

	p, err := parser.New(parser_options.String(config))
	require.NoError(t, err)
	deflt := &models.DefaultsBase{}
	require.NoError(t, ParseSection(deflt, parser.Defaults, parser.DefaultsSectionName(p), p))
	return deflt.DefaultServer
}

func TestDefaultServerFromResetsPreviousLines(t *testing.T) {
	t.Run("from discards values of previous lines", func(t *testing.T) {
		ds := parseDefaultsDefaultServer(t, `defaults
  default-server check inter 3s
  default-server from none inter 2s
`)
		require.NotNil(t, ds)
		require.Equal(t, "none", ds.From)
		require.Empty(t, ds.Check, "check from the first line must not survive the reset")
		require.NotNil(t, ds.Inter)
		require.Equal(t, int64(2000), *ds.Inter)
	})

	t.Run("lines without from keep accumulating", func(t *testing.T) {
		ds := parseDefaultsDefaultServer(t, `defaults
  default-server check inter 3s
  default-server inter 2s
`)
		require.NotNil(t, ds)
		require.Empty(t, ds.From)
		require.Equal(t, "enabled", ds.Check)
		require.NotNil(t, ds.Inter)
		require.Equal(t, int64(2000), *ds.Inter)
	})

	t.Run("round trip collapses the set into one line", func(t *testing.T) {
		p, err := parser.New(parser_options.String(`defaults
  default-server check inter 3s
  default-server from none inter 2s
`))
		require.NoError(t, err)

		deflt := &models.DefaultsBase{}
		require.NoError(t, ParseSection(deflt, parser.Defaults, parser.DefaultsSectionName(p), p))
		require.NotNil(t, deflt.DefaultServer)

		require.NoError(t, CreateEditSection(deflt, parser.Defaults, parser.DefaultsSectionName(p), p, &cfg_options.ConfigurationOptions{}))
		assertConfigLineCount(t, p.String(), "default-server from none inter 2000", 1)
		assertConfigLineCount(t, p.String(), "default-server check", 0)
	})
}
