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
	"github.com/haproxytech/client-native/v35/misc"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

// HAProxy reads these options in seconds when they carry no unit, so reading back
// what was written must give the same value with every preferred suffix.
func TestSecondsDefaultRoundTrip(t *testing.T) {
	for _, suffix := range []string{"", string(misc.None), string(misc.Nearest), string(misc.Milli), string(misc.Sec)} {
		for _, ms := range []int64{0, 500, 1500, 30000, 600000} {
			opt := &config_options.ConfigurationOptions{PreferredTimeSuffix: suffix}
			p, err := parser.New(parser_options.String("global\ndefaults\nacme le\n  directory https://example.com\n"))
			require.NoError(t, err)

			defaults := &models.DefaultsBase{
				Name:          "defaults",
				ClitcpkaIdle:  &ms,
				ClitcpkaIntvl: &ms,
				SrvtcpkaIdle:  &ms,
				SrvtcpkaIntvl: &ms,
				StatsOptions:  &models.StatsOptions{StatsRefreshDelay: &ms},
			}
			acme := &models.AcmeProvider{Name: "le", Directory: "https://example.com", DNSDelay: &ms, DNSTimeout: &ms}
			require.NoError(t, SerializeGlobalSection(p, &models.Global{GlobalBase: models.GlobalBase{TuneSslOptions: &models.TuneSslOptions{Lifetime: &ms}}}, opt))
			require.NoError(t, CreateEditSection(defaults, parser.Defaults, parser.DefaultsSectionName(p), p, opt))
			require.NoError(t, SerializeAcmeProvider(p, acme, opt))

			config := p.String()
			p, err = parser.New(parser_options.String(config))
			require.NoError(t, err)
			global, err := ParseGlobalSection(p)
			require.NoError(t, err)
			require.Equal(t, &ms, global.TuneSslOptions.Lifetime, config)
			got := &models.DefaultsBase{}
			require.NoError(t, ParseSection(got, parser.Defaults, parser.DefaultsSectionName(p), p))
			require.Equal(t, &ms, got.ClitcpkaIdle, config)
			require.Equal(t, &ms, got.ClitcpkaIntvl, config)
			require.Equal(t, &ms, got.SrvtcpkaIdle, config)
			require.Equal(t, &ms, got.SrvtcpkaIntvl, config)
			require.Equal(t, &ms, got.StatsOptions.StatsRefreshDelay, config)
			gotAcme, err := ParseAcmeProvider(p, "le")
			require.NoError(t, err)
			require.Equal(t, &ms, gotAcme.DNSDelay, config)
			require.Equal(t, &ms, gotAcme.DNSTimeout, config)
		}
	}
}
