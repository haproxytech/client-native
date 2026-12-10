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
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/haproxytech/client-native/v35/configuration"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/stretchr/testify/require"
)

func loggersSectionExpectation() map[string]*models.LoggersSection {
	initStructuredExpected()
	res := make(map[string]*models.LoggersSection)
	for _, sections := range StructuredToLoggersSectionMap() {
		for _, section := range sections {
			res[section.Name] = section
		}
	}
	return res
}

// checkLoggersSections compares sections to the expected ones, with their log
// targets only when full is set.
func checkLoggersSections(t *testing.T, full bool, got ...*models.LoggersSection) {
	t.Helper()
	exp := loggersSectionExpectation()
	for _, g := range got {
		want, ok := exp[g.Name]
		require.True(t, ok, "unexpected loggers section %s", g.Name)
		if full {
			require.True(t, g.Equal(*want), "loggers %s - diff %v", g.Name, cmp.Diff(*g, *want))
			continue
		}
		require.Empty(t, g.LogTargetList, "loggers %s", g.Name)
		require.True(t, g.LoggersSectionBase.Equal(want.LoggersSectionBase), "loggers %s - diff %v", g.Name, cmp.Diff(*g, *want))
	}
}

func TestGetLoggersSections(t *testing.T) {
	c, filename, err := getTestClient()
	require.NoError(t, err)
	defer os.Remove(filename)

	v, sections, err := c.GetLoggersSections("")
	require.NoError(t, err)
	require.Equal(t, int64(1), v)
	require.Len(t, sections, 2)
	checkLoggersSections(t, false, sections...)

	_, section, err := c.GetLoggersSection("mylog", "")
	require.NoError(t, err)
	checkLoggersSections(t, false, section)

	_, err = section.MarshalBinary()
	require.NoError(t, err)

	_, _, err = c.GetLoggersSection("doesnotexist", "")
	require.ErrorIs(t, err, configuration.ErrObjectDoesNotExist)
}

func TestCreateEditDeleteLoggersSection(t *testing.T) {
	c, filename, err := getTestClient()
	require.NoError(t, err)
	defer os.Remove(filename)
	version := int64(1)

	section := &models.LoggersSection{
		LoggersSectionBase: models.LoggersSectionBase{
			Name:     "created",
			Metadata: map[string]any{"comment": "created loggers"},
		},
	}
	require.NoError(t, c.CreateLoggersSection(section, "", version))
	version++

	v, got, err := c.GetLoggersSection("created", "")
	require.NoError(t, err)
	require.Equal(t, version, v)
	require.True(t, got.Equal(*section), "diff %v", cmp.Diff(*got, *section))

	err = c.CreateLoggersSection(section, "", version)
	require.ErrorIs(t, err, configuration.ErrObjectAlreadyExists)

	// log targets are managed as children of the section
	target := &models.LogTarget{Address: "127.0.0.1:514", Facility: "local0"}
	require.NoError(t, c.CreateLogTarget(0, configuration.LoggersParentName, "created", target, "", version))
	version++

	// editing the section keeps its log targets and drops omitted metadata
	section.Metadata = nil
	require.NoError(t, c.EditLoggersSection("created", section, "", version))
	version++

	_, got, err = c.GetLoggersSection("created", "")
	require.NoError(t, err)
	require.Nil(t, got.Metadata)
	_, targets, err := c.GetLogTargets(configuration.LoggersParentName, "created", "")
	require.NoError(t, err)
	require.Len(t, targets, 1)
	require.True(t, targets[0].Equal(*target), "diff %v", cmp.Diff(*targets[0], *target))

	err = c.EditLoggersSection("mylog", section, "", version)
	require.ErrorIs(t, err, configuration.ErrValidationError, "path and body names differ")

	section.Name = "doesnotexist"
	err = c.EditLoggersSection("doesnotexist", section, "", version)
	require.ErrorIs(t, err, configuration.ErrObjectDoesNotExist)

	require.NoError(t, c.DeleteLoggersSection("created", "", version))
	version++

	v, err = c.GetVersion("")
	require.NoError(t, err)
	require.Equal(t, version, v)

	_, _, err = c.GetLoggersSection("created", "")
	require.ErrorIs(t, err, configuration.ErrObjectDoesNotExist)

	err = c.DeleteLoggersSection("created", "", version)
	require.ErrorIs(t, err, configuration.ErrObjectDoesNotExist)
}

func TestLoggersLogTargets(t *testing.T) {
	c, filename, err := getTestClient()
	require.NoError(t, err)
	defer os.Remove(filename)
	version := int64(1)

	// log targets declared in a loggers section
	got := make(map[string]models.LogTargets)
	_, got["loggers/mylog"], err = c.GetLogTargets(configuration.LoggersParentName, "mylog", "")
	require.NoError(t, err)
	_, got["loggers/otherlog"], err = c.GetLogTargets(configuration.LoggersParentName, "otherlog", "")
	require.NoError(t, err)
	// a log target inheriting from loggers sections
	_, got["frontend/test_2"], err = c.GetLogTargets(configuration.FrontendParentName, "test_2", "")
	require.NoError(t, err)
	require.Len(t, got["loggers/mylog"], 2)
	require.Len(t, got["loggers/otherlog"], 1)
	require.Len(t, got["frontend/test_2"], 1)
	checkLogTargets(t, got)

	target := &models.LogTarget{Loggers: []string{"otherlog"}}
	require.NoError(t, c.CreateLogTarget(1, configuration.FrontendParentName, "test_2", target, "", version))
	version++

	_, created, err := c.GetLogTarget(1, configuration.FrontendParentName, "test_2", "")
	require.NoError(t, err)
	require.True(t, created.Equal(*target), "diff %v", cmp.Diff(*created, *target))

	target.Loggers = []string{"otherlog", "mylog"}
	require.NoError(t, c.EditLogTarget(1, configuration.FrontendParentName, "test_2", target, "", version))

	raw, err := os.ReadFile(filename)
	require.NoError(t, err)
	config := string(raw)
	require.Contains(t, config, "\n  log to mylog,otherlog\n  log to otherlog,mylog\n")

	// "log to" only finds the loggers sections declared above it
	firstUse := strings.Index(config, "\n  log to ")
	require.Greater(t, firstUse, strings.Index(config, "\nloggers mylog "))
	require.Greater(t, firstUse, strings.Index(config, "\nloggers otherlog\n"))
}
