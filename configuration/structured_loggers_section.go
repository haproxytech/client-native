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

package configuration

import (
	"strconv"

	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/models"
)

type StructuredLoggersSection interface {
	GetStructuredLoggersSections(transactionID string) (int64, models.LoggersSections, error)
	GetStructuredLoggersSection(name, transactionID string) (int64, *models.LoggersSection, error)
	CreateStructuredLoggersSection(data *models.LoggersSection, transactionID string, version int64) error
	EditStructuredLoggersSection(name string, data *models.LoggersSection, transactionID string, version int64) error
}

// GetStructuredLoggersSections returns configuration version and an array of
// configured loggers sections with their log targets.
func (c *client) GetStructuredLoggersSections(transactionID string) (int64, models.LoggersSections, error) {
	return c.getLoggersSections(transactionID, parseLoggersSection)
}

// GetStructuredLoggersSection returns configuration version and the requested
// loggers section with its log targets.
func (c *client) GetStructuredLoggersSection(name, transactionID string) (int64, *models.LoggersSection, error) {
	return c.getLoggersSection(name, transactionID, parseLoggersSection)
}

// CreateStructuredLoggersSection creates a loggers section and its log targets
// in configuration. One of version or transactionID is mandatory.
func (c *client) CreateStructuredLoggersSection(data *models.LoggersSection, transactionID string, version int64) error {
	return c.createLoggersSection(data, transactionID, version, func(p parser.Parser) error {
		return c.serializeLoggersSection(p, transactionID, data)
	})
}

// EditStructuredLoggersSection replaces a loggers section and its log targets
// in configuration. One of version or transactionID is mandatory.
func (c *client) EditStructuredLoggersSection(name string, data *models.LoggersSection, transactionID string, version int64) error {
	return c.editLoggersSection(name, data, transactionID, version, func(p parser.Parser) error {
		if err := p.SectionsDelete(parser.Loggers, name); err != nil {
			return err
		}
		return c.serializeLoggersSection(p, transactionID, data)
	})
}

func (c *client) serializeLoggersSection(p parser.Parser, transactionID string, data *models.LoggersSection) error {
	return serializeLoggersSection(StructuredToParserArgs{
		TID:         transactionID,
		Parser:      &p,
		Options:     &c.ConfigurationOptions,
		HandleError: c.HandleError,
	}, data)
}

func parseLoggersSection(p parser.Parser, name string) (*models.LoggersSection, error) {
	ls, err := ParseLoggersSection(p, name)
	if err != nil {
		return nil, err
	}
	ls.LogTargetList, err = ParseLogTargets(LoggersParentName, name, p)
	if err != nil {
		return nil, err
	}
	return ls, nil
}

func serializeLoggersSection(a StructuredToParserArgs, ls *models.LoggersSection) error {
	p := *a.Parser

	if err := p.SectionsCreate(parser.Loggers, ls.Name); err != nil {
		return err
	}
	if err := SerializeLoggersSection(p, ls); err != nil {
		return err
	}
	for i, logTarget := range ls.LogTargetList {
		if err := p.Insert(parser.Loggers, ls.Name, "log", SerializeLogTarget(*logTarget), i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), LoggersParentName, ls.Name, a.TID, a.TID == "", err)
		}
	}
	return nil
}
