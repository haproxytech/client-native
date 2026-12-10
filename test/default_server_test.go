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
	"github.com/haproxytech/client-native/v35/misc"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func TestGetDefaultServers(t *testing.T) {
	v, dServers, err := clientTest.GetDefaultServers(configuration.BackendParentName, "test", "")
	require.NoError(t, err)
	require.Equal(t, version, v)

	dset := false
	for _, ds := range dServers {
		if *ds.Name == "dset" {
			dset = true
			require.Equal(t, "enabled", ds.Check)
			require.Equal(t, int64(3000), *ds.Inter)
		}
	}
	require.True(t, dset, "default-server dset from the fixture not returned")

	_, dServers, err = clientTest.GetDefaultServers(configuration.BackendParentName, "test_2", "")
	require.NoError(t, err)
	require.Empty(t, dServers, "backend test_2 has no default servers")
}

func TestGetDefaultServer(t *testing.T) {
	v, ds, err := clientTest.GetDefaultServer("dset", configuration.DefaultsParentName, "test_defaults", "")
	require.NoError(t, err)
	require.Equal(t, version, v)
	require.Equal(t, "dset", *ds.Name)
	require.Equal(t, "enabled", ds.Check)

	_, err = ds.MarshalBinary()
	require.NoError(t, err)

	_, _, err = clientTest.GetDefaultServer("dset", configuration.BackendParentName, "test_2", "")
	require.Error(t, err, "should throw error, non existent default server")
}

func TestCreateEditDeleteDefaultServer(t *testing.T) {
	name := "pool"
	check := "enabled"

	// TestCreateDefaultServer
	data := &models.DefaultServer{
		Name:         &name,
		ServerParams: models.ServerParams{Check: check},
	}
	err := clientTest.CreateDefaultServer(configuration.BackendParentName, "test", data, "", version)
	require.NoError(t, err)
	version++

	v, ds, err := clientTest.GetDefaultServer("pool", configuration.BackendParentName, "test", "")
	require.NoError(t, err)
	require.Equal(t, version, v)
	require.Equal(t, "pool", *ds.Name)
	require.Equal(t, "enabled", ds.Check)

	err = clientTest.CreateDefaultServer(configuration.BackendParentName, "test", data, "", version)
	require.Error(t, err, "should throw error, default server already exists")

	err = clientTest.CreateDefaultServer(configuration.BackendParentName, "test", &models.DefaultServer{
		ServerParams: models.ServerParams{Check: check},
	}, "", version)
	require.Error(t, err, "should throw error, name is required")

	// TestEditDefaultServer
	data = &models.DefaultServer{
		Name:         &name,
		ServerParams: models.ServerParams{Check: check, Weight: misc.Int64P(9)},
	}
	err = clientTest.EditDefaultServer("pool", configuration.BackendParentName, "test", data, "", version)
	require.NoError(t, err)
	version++

	v, ds, err = clientTest.GetDefaultServer("pool", configuration.BackendParentName, "test", "")
	require.NoError(t, err)
	require.Equal(t, version, v)
	require.Equal(t, int64(9), *ds.Weight)

	err = clientTest.EditDefaultServer("pool", configuration.BackendParentName, "test", &models.DefaultServer{
		ServerParams: models.ServerParams{Check: check},
	}, "", version)
	require.Error(t, err, "should throw error, name is required")

	// renaming is refused: the path name and the body name must match
	err = clientTest.EditDefaultServer("pool", configuration.BackendParentName, "test", &models.DefaultServer{
		Name:         misc.StringP("nope"),
		ServerParams: models.ServerParams{Check: check},
	}, "", version)
	require.ErrorContains(t, err, "cannot be renamed")
	_, ds, err = clientTest.GetDefaultServer("pool", configuration.BackendParentName, "test", "")
	require.NoError(t, err)
	require.Equal(t, int64(9), *ds.Weight, "rejected rename must leave the set untouched")

	// TestCreateOrEditDefaultServer creates when absent
	other := "other"
	err = clientTest.CreateOrEditDefaultServer(configuration.DefaultsParentName, "test_defaults", &models.DefaultServer{
		Name:         &other,
		ServerParams: models.ServerParams{Check: check},
	}, "", version)
	require.NoError(t, err)
	version++

	// and edits when present
	err = clientTest.CreateOrEditDefaultServer(configuration.DefaultsParentName, "test_defaults", &models.DefaultServer{
		Name:         &other,
		ServerParams: models.ServerParams{Weight: misc.Int64P(3)},
	}, "", version)
	require.NoError(t, err)
	version++

	_, ds, err = clientTest.GetDefaultServer("other", configuration.DefaultsParentName, "test_defaults", "")
	require.NoError(t, err)
	require.Equal(t, int64(3), *ds.Weight)

	// TestDeleteDefaultServer
	err = clientTest.DeleteDefaultServer("other", configuration.DefaultsParentName, "test_defaults", "", version)
	require.NoError(t, err)
	version++

	err = clientTest.DeleteDefaultServer("pool", configuration.BackendParentName, "test", "", version)
	require.NoError(t, err)
	version++

	_, _, err = clientTest.GetDefaultServer("pool", configuration.BackendParentName, "test", "")
	require.Error(t, err, "DeleteDefaultServer failed, default server still exists")

	err = clientTest.DeleteDefaultServer("pool", configuration.BackendParentName, "test", "", version)
	require.Error(t, err, "should throw error, non existent default server")
}
