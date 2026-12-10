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
//

package test

import (
	"os"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/haproxytech/client-native/v35/configuration"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func TestGetStructuredLoggersSections(t *testing.T) {
	c, filename, err := getTestClient()
	require.NoError(t, err)
	defer os.Remove(filename)

	v, sections, err := c.GetStructuredLoggersSections("")
	require.NoError(t, err)
	require.Equal(t, int64(1), v)
	require.Len(t, sections, 2)
	checkLoggersSections(t, true, sections...)

	_, section, err := c.GetStructuredLoggersSection("otherlog", "")
	require.NoError(t, err)
	checkLoggersSections(t, true, section)

	_, err = section.MarshalBinary()
	require.NoError(t, err)

	_, _, err = c.GetStructuredLoggersSection("doesnotexist", "")
	require.ErrorIs(t, err, configuration.ErrObjectDoesNotExist)
}

func TestCreateEditDeleteStructuredLoggersSection(t *testing.T) {
	c, filename, err := getTestClient()
	require.NoError(t, err)
	defer os.Remove(filename)
	version := int64(1)

	section := &models.LoggersSection{
		LoggersSectionBase: models.LoggersSectionBase{
			Name:     "created",
			Metadata: map[string]any{"comment": "created loggers"},
		},
		LogTargetList: models.LogTargets{
			{Address: "127.0.0.1:514", Facility: "local0"},
			{Address: "stdout", Format: "raw", Facility: "daemon", Level: "notice", Profile: "logp1"},
		},
	}
	require.NoError(t, c.CreateStructuredLoggersSection(section, "", version))
	version++

	v, got, err := c.GetStructuredLoggersSection("created", "")
	require.NoError(t, err)
	require.Equal(t, version, v)
	require.True(t, got.Equal(*section), "diff %v", cmp.Diff(*got, *section))

	err = c.CreateStructuredLoggersSection(section, "", version)
	require.ErrorIs(t, err, configuration.ErrObjectAlreadyExists)

	// editing replaces the section together with its log targets
	section.Metadata = nil
	section.LogTargetList = models.LogTargets{
		{Address: "ring@myring", Facility: "local1"},
	}
	require.NoError(t, c.EditStructuredLoggersSection("created", section, "", version))
	version++

	v, got, err = c.GetStructuredLoggersSection("created", "")
	require.NoError(t, err)
	require.Equal(t, version, v)
	require.True(t, got.Equal(*section), "diff %v", cmp.Diff(*got, *section))

	err = c.EditStructuredLoggersSection("mylog", section, "", version)
	require.ErrorIs(t, err, configuration.ErrValidationError, "path and body names differ")

	section.Name = "doesnotexist"
	err = c.EditStructuredLoggersSection("doesnotexist", section, "", version)
	require.ErrorIs(t, err, configuration.ErrObjectDoesNotExist)

	require.NoError(t, c.DeleteLoggersSection("created", "", version))
	_, _, err = c.GetStructuredLoggersSection("created", "")
	require.ErrorIs(t, err, configuration.ErrObjectDoesNotExist)
}
