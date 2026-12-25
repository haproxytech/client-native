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

package parser_test

import (
	"strings"
	"sync"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/config-parser/options"
	"github.com/haproxytech/client-native/v35/config-parser/types"
)

// Whoever reads a parser while it is loaded again gets the old or the new
// content, never a part of it.
func TestProcessWhileInUse(t *testing.T) {
	const config = "# _version=7\n\nglobal\n  daemon\n\nbackend be\n  server s1 127.0.0.1:80\n"
	p, err := parser.New(options.String(config))
	require.NoError(t, err)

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
				data, err := p.Get(parser.Comments, parser.CommentsSectionName, "# _version")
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
		if !assert.NoError(t, p.Process(strings.NewReader(config))) {
			break
		}
	}
	close(done)
	wg.Wait()
}

// A section created after a load inherits from the last defaults section of
// the loaded content.
func TestProcessSetsLastDefaults(t *testing.T) {
	p, err := parser.New(options.String("defaults d1\n"))
	require.NoError(t, err)
	require.NoError(t, p.Process(strings.NewReader("defaults d2\n\ndefaults d3\n")))
	require.NoError(t, p.SectionsCreate(parser.Backends, "be"))
	from, err := p.SectionsDefaultsFromGet(parser.Backends, "be")
	require.NoError(t, err)
	require.Equal(t, "d3", from)
}

// Writing a parser caches the order of its sections. A load must drop that.
func TestProcessAfterWrite(t *testing.T) {
	const config = "defaults d2\n\nbackend two from d2\n"
	p, err := parser.New(options.String("defaults d1\n\nbackend one from d1\n"))
	require.NoError(t, err)
	require.Contains(t, p.String(), "backend one from d1")
	require.NoError(t, p.Process(strings.NewReader(config)))

	fresh, err := parser.New(options.String(config))
	require.NoError(t, err)
	require.Equal(t, fresh.String(), p.String())
	require.Contains(t, p.String(), "backend two from d2")
}

func TestProcessKeepsConfigurationOnReadError(t *testing.T) {
	p, err := parser.New(options.String("backend original\n"))
	require.NoError(t, err)
	before := p.String()

	err = p.Process(iotest.TimeoutReader(strings.NewReader("backend partial\n")))
	require.ErrorIs(t, err, iotest.ErrTimeout)
	require.Equal(t, before, p.String())
}
