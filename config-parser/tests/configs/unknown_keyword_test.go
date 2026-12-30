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

package configs

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/config-parser/options"
)

func TestManyWordsAfterUnknownKeyword(t *testing.T) {
	for _, keyword := range []string{"unknown", "no unknown"} {
		t.Run(keyword, func(t *testing.T) {
			config := "backend a\n  " + keyword + strings.Repeat(" x", 32000) + "\n"
			start := time.Now()
			p, err := parser.New(options.String(config))
			require.NoError(t, err)
			// This takes milliseconds, or several seconds when every start
			// of the line is tried as a keyword.
			require.Less(t, time.Since(start), 2*time.Second)
			require.True(t, config == strings.TrimLeft(p.String(), "\n"), "line changed")
		})
	}
}
