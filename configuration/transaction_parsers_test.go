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
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/haproxytech/client-native/v5/configuration/options"
	"github.com/haproxytech/client-native/v5/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type cleanupEnv struct {
	c *client
}

// newCleanupEnv uses a fake haproxy binary that accepts every configuration.
func newCleanupEnv(t *testing.T) cleanupEnv {
	t.Helper()
	root := t.TempDir()
	bin := filepath.Join(root, "haproxy")
	script := "#!/bin/sh\n" +
		"case \"$*\" in *-v*) echo 'HAProxy version 3.2.0 2025/01/01'; exit 0;; esac\n" +
		"exit 0\n"
	require.NoError(t, os.WriteFile(bin, []byte(script), 0o700))
	cfg := filepath.Join(root, "haproxy.cfg")
	require.NoError(t, os.WriteFile(cfg, []byte("# _version=1\nglobal\n\ndefaults unnamed_defaults_1\n"), 0o600))
	c, err := New(context.Background(),
		options.ConfigurationFile(cfg),
		options.HAProxyBin(bin),
		options.TransactionsDir(filepath.Join(root, "transactions")),
	)
	require.NoError(t, err)
	cl, ok := c.(*client)
	require.True(t, ok)
	return cleanupEnv{c: cl}
}

func (e cleanupEnv) start(t *testing.T) string {
	t.Helper()
	v, err := e.c.GetVersion("")
	require.NoError(t, err)
	tr, err := e.c.StartTransaction(v)
	require.NoError(t, err)
	return tr.ID
}

// Listing transactions while others end must not touch the parsers map
// unguarded: the Go runtime ends the whole process when it sees that.
func TestListTransactionsWhileOthersEnd(t *testing.T) {
	ends := map[string]func(c *client, id string) error{
		"commit": func(c *client, id string) error { return c.CommitParser(id) },
		"delete": func(c *client, id string) error { return c.DeleteTransaction(id) },
	}
	for name, end := range ends {
		t.Run(name, func(t *testing.T) {
			e := newCleanupEnv(t)
			var open []string
			for range 8 {
				open = append(open, e.start(t))
			}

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
						ts, err := e.c.GetTransactions(models.TransactionStatusInProgress)
						if !assert.NoError(t, err) {
							return
						}
						listed := make([]string, 0, len(*ts))
						for _, tr := range *ts {
							listed = append(listed, tr.ID)
						}
						if !assert.Subset(t, listed, open) {
							return
						}
					}
				})
			}
			for range 500 {
				tr, err := e.c.StartTransaction(1)
				if !assert.NoError(t, err) || !assert.NoError(t, end(e.c, tr.ID)) {
					break
				}
			}
			close(done)
			wg.Wait()
			require.Len(t, e.c.GetParserTransactions(), len(open))
		})
	}
}
