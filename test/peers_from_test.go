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

package test

import (
	"testing"

	"github.com/haproxytech/client-native/v35/configuration"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

// from is rejected in peers sections: HAProxy inherits such origins
// from an arbitrary backend instead of erroring.
func TestPeersFromRejected(t *testing.T) {
	t.Run("base server create", func(t *testing.T) {
		s := &models.Server{Name: "s1", Address: "127.0.0.1", ServerParams: models.ServerParams{From: "srv:s2"}}
		err := clientTest.CreateServer(configuration.PeersParentName, "mycluster", s, "", version)
		require.ErrorContains(t, err, "from is not supported")
	})

	t.Run("structured server edit", func(t *testing.T) {
		_, ps, err := clientTest.GetStructuredPeerSection("mycluster", "")
		require.NoError(t, err)
		ps.Servers = map[string]models.Server{
			"s1": {Name: "s1", Address: "127.0.0.1", ServerParams: models.ServerParams{From: "srv:s2"}},
		}
		err = clientTest.EditStructuredPeerSection(ps, "", version)
		require.ErrorContains(t, err, "from is not supported")

		// nothing was rewritten
		_, ps, err = clientTest.GetStructuredPeerSection("mycluster", "")
		require.NoError(t, err)
		require.Empty(t, ps.Servers)
	})

	t.Run("structured default_server edit", func(t *testing.T) {
		_, ps, err := clientTest.GetStructuredPeerSection("mycluster", "")
		require.NoError(t, err)
		require.NotNil(t, ps.DefaultServer)
		ds := *ps.DefaultServer
		ds.From = "be:backend_1"
		ps.DefaultServer = &ds
		err = clientTest.EditStructuredPeerSection(ps, "", version)
		require.ErrorContains(t, err, "from is not supported")

		// nothing was rewritten
		_, ps, err = clientTest.GetStructuredPeerSection("mycluster", "")
		require.NoError(t, err)
		require.Empty(t, ps.DefaultServer.From)
	})

	t.Run("base peer section create", func(t *testing.T) {
		ps := &models.PeerSection{PeerSectionBase: models.PeerSectionBase{
			DefaultServer: &models.DefaultServer{ServerParams: models.ServerParams{From: "be:backend_1"}},
		}}
		ps.Name = "nope"
		err := clientTest.CreatePeerSection(ps, "", version)
		require.ErrorContains(t, err, "from is not supported")
	})

	t.Run("base peer section edit", func(t *testing.T) {
		_, ps, err := clientTest.GetStructuredPeerSection("mycluster", "")
		require.NoError(t, err)
		ds := *ps.DefaultServer
		ds.From = "be:backend_1"
		ps.DefaultServer = &ds
		err = clientTest.EditPeerSection(ps, "", version)
		require.ErrorContains(t, err, "from is not supported")

		// nothing was rewritten
		_, ps, err = clientTest.GetStructuredPeerSection("mycluster", "")
		require.NoError(t, err)
		require.Empty(t, ps.DefaultServer.From)
	})
}

// name on a peers default-server is rejected before the section is touched,
// so a rejected edit cannot wipe the transaction it ran in.
func TestPeersDefaultServerNameRejected(t *testing.T) {
	t.Run("structured edit", func(t *testing.T) {
		_, ps, err := clientTest.GetStructuredPeerSection("mycluster", "")
		require.NoError(t, err)
		ds := *ps.DefaultServer
		pool := "pool"
		ds.Name = &pool
		ps.DefaultServer = &ds
		err = clientTest.EditStructuredPeerSection(ps, "", version)
		require.ErrorContains(t, err, "name is not supported")

		// the section kept its content
		_, ps, err = clientTest.GetStructuredPeerSection("mycluster", "")
		require.NoError(t, err)
		require.NotNil(t, ps.DefaultServer)
		require.Nil(t, ps.DefaultServer.Name)
		require.NotEmpty(t, ps.PeerEntries)
	})

	t.Run("base create", func(t *testing.T) {
		pool := "pool"
		ps := &models.PeerSection{PeerSectionBase: models.PeerSectionBase{
			DefaultServer: &models.DefaultServer{Name: &pool},
		}}
		ps.Name = "nope"
		err := clientTest.CreatePeerSection(ps, "", version)
		require.ErrorContains(t, err, "name is not supported")
	})
}

// peers sections carry no named default-server instances: their CRUD parents
// refuse them, like the section writes do.
func TestDefaultServerPeersParentRejected(t *testing.T) {
	pool := "pool"
	data := &models.DefaultServer{Name: &pool, ServerParams: models.ServerParams{From: "srv:backend_1/s1"}}
	err := clientTest.CreateDefaultServer(configuration.PeersParentName, "mycluster", data, "", version)
	require.ErrorContains(t, err, "named default-server instances are not supported")

	err = clientTest.EditDefaultServer("pool", configuration.PeersParentName, "mycluster", data, "", version)
	require.ErrorContains(t, err, "named default-server instances are not supported")

	err = clientTest.CreateOrEditDefaultServer(configuration.PeersParentName, "mycluster", data, "", version)
	require.ErrorContains(t, err, "named default-server instances are not supported")
}
