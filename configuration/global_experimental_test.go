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
	config_options "github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/stretchr/testify/require"
)

func TestGlobalExperimentalDirectivesOrder(t *testing.T) {
	const (
		expose = "  expose-experimental-directives\n"
		other  = "  setenv TEST_ORDER value\n  tune.disable-fast-forward\n"
	)

	for _, tc := range []struct {
		name   string
		config string
		want   string
	}{
		{"already first", "global\n" + expose + other, "\nglobal\n" + expose + other},
		{"after experimental keyword", "global\n" + other + expose, "\nglobal\n" + expose + other},
		{"not enabled implicitly", "global\n" + other, "\nglobal\n" + other},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := parser.New(parser_options.String(tc.config))
			require.NoError(t, err)
			require.Equal(t, tc.want, p.String())

			global, err := ParseGlobalSection(p)
			require.NoError(t, err)
			rendered, err := parser.New()
			require.NoError(t, err)
			require.NoError(t, SerializeGlobalSection(rendered, global, &config_options.ConfigurationOptions{}))
			require.Equal(t, tc.want, rendered.String())

			reparsed, err := parser.New(parser_options.String(rendered.String()))
			require.NoError(t, err)
			require.Equal(t, tc.want, reparsed.String())
		})
	}
}
