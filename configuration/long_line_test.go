// Copyright 2026 HAProxy Technologies
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//	http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package configuration

import (
	"os"
	"strings"
	"testing"

	"github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

// longLineConfig has a line longer than the default limit of bufio.Scanner
// between backends a and b.
func longLineConfig() (config, longLine string) { //nolint:nonamedreturns
	longLine = `  http-request return status 200 content-type text/plain string "` + strings.Repeat("x", 70000) + `"`
	return "# _version=1\nglobal\n\ndefaults base\n  mode http\n\nbackend a from base\n" + longLine + "\n\nbackend b from base\n  server s1 127.0.0.1:80\n", longLine
}

func requireComplete(t *testing.T, config, longLine string) {
	t.Helper()
	// Do not print the whole configuration on a failure.
	require.True(t, strings.Contains(config, "\n"+longLine+"\n"), "long line lost, %d bytes left", len(config))
	require.True(t, strings.Contains(config, "\nbackend b from base\n  server s1 127.0.0.1:80\n"), "backend after the long line lost, %d bytes left", len(config))
}

func TestRawConfigurationLongLine(t *testing.T) {
	config, longLine := longLineConfig()
	for name, skipVersionCheck := range map[string]bool{
		"version check":    false,
		"no version check": true,
	} {
		t.Run(name, func(t *testing.T) {
			e := newCleanupEnv(t, options.UsePersistentTransactions)
			require.NoError(t, e.c.PostRawConfiguration(&config, 1, skipVersionCheck))
			data, err := os.ReadFile(e.c.ConfigurationFile)
			require.NoError(t, err)
			requireComplete(t, string(data), longLine)

			_, raw, err := e.c.GetRawConfiguration("", 0)
			require.NoError(t, err)
			requireComplete(t, raw, longLine)
		})
	}
	t.Run("validate only", func(t *testing.T) {
		e := newCleanupEnv(t)
		validated, err := e.c.ValidateRawConfiguration(config)
		require.NoError(t, err)
		requireComplete(t, validated, longLine)
	})
}

func TestChangeKeepsLongLine(t *testing.T) {
	config, longLine := longLineConfig()
	e := newCleanupEnv(t, options.UsePersistentTransactions)
	require.NoError(t, os.WriteFile(e.c.ConfigurationFile, []byte(config), 0o600))
	require.NoError(t, e.c.LoadData(e.c.ConfigurationFile))
	require.NoError(t, e.c.CreateBackend(&models.Backend{BackendBase: models.BackendBase{Name: "c", From: "base"}}, "", 1))
	data, err := os.ReadFile(e.c.ConfigurationFile)
	require.NoError(t, err)
	requireComplete(t, string(data), longLine)
}
