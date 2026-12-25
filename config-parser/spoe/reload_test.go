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

package spoe_test

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/config-parser/spoe"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

// Whoever reads a parser while it is loaded again gets the old or the new
// content, never a part of it.
func TestParseDataWhileInUse(t *testing.T) {
	p := &spoe.Parser{}
	require.NoError(t, p.ParseData("# _version=7\n[one]\nspoe-group g\n  messages m\n"))
	config := p.String()

	done := make(chan struct{})
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
				}
				data, err := p.Get("", parser.Comments, parser.CommentsSectionName, "# _version")
				if !assert.NoError(t, err) || !assert.Equal(t, &types.ConfigVersion{Value: 7}, data) {
					return
				}
				if !assert.Equal(t, config, p.String()) {
					return
				}
			}
		})
	}
	for range 500 {
		if !assert.NoError(t, p.ParseData(config)) {
			break
		}
	}
	close(done)
	wg.Wait()
}
