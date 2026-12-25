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

package spoe

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newConcurrentClient(t *testing.T) Spoe {
	t.Helper()
	root := t.TempDir()
	persistent := false
	c, err := NewSpoe(Params{
		SpoeDir:                filepath.Join(root, "spoe"),
		TransactionDir:         filepath.Join(root, "tr"),
		PersistentTransactions: &persistent,
	})
	require.NoError(t, err)
	_, err = c.Create("one.cfg", io.NopCloser(strings.NewReader("[one]\n")))
	require.NoError(t, err)
	return c
}

// whileReading calls change n times while other goroutines keep calling read.
func whileReading(t *testing.T, read func() bool, n int, change func() bool) {
	t.Helper()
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
				if !read() {
					return
				}
			}
		})
	}
	for range n {
		if !change() {
			break
		}
	}
	close(done)
	wg.Wait()
}

// The Go runtime ends the whole process when it sees a map in use change.
func TestListTransactionsWhileOthersEnd(t *testing.T) {
	ends := map[string]func(ss *SingleSpoe, id string) error{
		"commit": func(ss *SingleSpoe, id string) error { return ss.CommitParser(id) },
		"delete": func(ss *SingleSpoe, id string) error { return ss.Transaction.DeleteTransaction(id) },
	}
	for name, end := range ends {
		t.Run(name, func(t *testing.T) {
			ss, err := newConcurrentClient(t).GetSingleSpoe("one.cfg")
			require.NoError(t, err)
			open, err := ss.Transaction.StartTransaction(1)
			require.NoError(t, err)

			whileReading(t, func() bool {
				ts, err := ss.Transaction.GetTransactions(models.TransactionStatusInProgress)
				return assert.NoError(t, err) && assert.Contains(t, *ts, open)
			}, 1000, func() bool {
				tr, err := ss.Transaction.StartTransaction(1)
				return assert.NoError(t, err) && assert.NoError(t, end(ss, tr.ID))
			})
		})
	}
}

func TestGetScopesWhileOthersAreCreated(t *testing.T) {
	ss, err := newConcurrentClient(t).GetSingleSpoe("one.cfg")
	require.NoError(t, err)
	tr, err := ss.Transaction.StartTransaction(1)
	require.NoError(t, err)

	n := 0
	whileReading(t, func() bool {
		_, scopes, err := ss.GetScopes(tr.ID)
		return assert.NoError(t, err) && assert.Contains(t, scopes, models.SpoeScope("[one]"))
	}, 500, func() bool {
		n++
		scope := models.SpoeScope(fmt.Sprintf("[scope%d]", n))
		return assert.NoError(t, ss.CreateScope(&scope, tr.ID, 0))
	})
}

func TestGetSingleSpoeWhileOthersAreDeleted(t *testing.T) {
	c := newConcurrentClient(t)
	whileReading(t, func() bool {
		_, err := c.GetSingleSpoe("one.cfg")
		return assert.NoError(t, err)
	}, 200, func() bool {
		_, err := c.Create("two.cfg", io.NopCloser(strings.NewReader("[two]\n")))
		return assert.NoError(t, err) && assert.NoError(t, c.Delete("two.cfg"))
	})
}
