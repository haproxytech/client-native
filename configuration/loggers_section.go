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
	"fmt"

	strfmt "github.com/go-openapi/strfmt"
	parser "github.com/haproxytech/client-native/v35/config-parser"
	"github.com/haproxytech/client-native/v35/config-parser/types"
	"github.com/haproxytech/client-native/v35/misc"
	"github.com/haproxytech/client-native/v35/models"
)

type LoggersSection interface {
	GetLoggersSections(transactionID string) (int64, models.LoggersSections, error)
	GetLoggersSection(name, transactionID string) (int64, *models.LoggersSection, error)
	CreateLoggersSection(data *models.LoggersSection, transactionID string, version int64) error
	EditLoggersSection(name string, data *models.LoggersSection, transactionID string, version int64) error
	DeleteLoggersSection(name, transactionID string, version int64) error
}

// GetLoggersSections returns configuration version and an array of configured
// loggers sections, without their log targets.
func (c *client) GetLoggersSections(transactionID string) (int64, models.LoggersSections, error) {
	return c.getLoggersSections(transactionID, ParseLoggersSection)
}

// GetLoggersSection returns configuration version and the requested loggers
// section, without its log targets.
func (c *client) GetLoggersSection(name, transactionID string) (int64, *models.LoggersSection, error) {
	return c.getLoggersSection(name, transactionID, ParseLoggersSection)
}

// CreateLoggersSection creates a loggers section in configuration, without
// log targets. One of version or transactionID is mandatory.
func (c *client) CreateLoggersSection(data *models.LoggersSection, transactionID string, version int64) error {
	return c.createLoggersSection(data, transactionID, version, func(p parser.Parser) error {
		if err := p.SectionsCreate(parser.Loggers, data.Name); err != nil {
			return err
		}
		return SerializeLoggersSection(p, data)
	})
}

// EditLoggersSection edits a loggers section in configuration, keeping its
// log targets. One of version or transactionID is mandatory.
func (c *client) EditLoggersSection(name string, data *models.LoggersSection, transactionID string, version int64) error {
	return c.editLoggersSection(name, data, transactionID, version, func(p parser.Parser) error {
		return SerializeLoggersSection(p, data)
	})
}

// DeleteLoggersSection deletes a loggers section in configuration. One of
// version or transactionID is mandatory.
func (c *client) DeleteLoggersSection(name, transactionID string, version int64) error {
	return c.deleteSection(parser.Loggers, name, transactionID, version)
}

func (c *client) getLoggersSections(transactionID string, parse func(parser.Parser, string) (*models.LoggersSection, error)) (int64, models.LoggersSections, error) {
	p, err := c.GetParser(transactionID)
	if err != nil {
		return 0, nil, err
	}

	v, err := c.GetVersion(transactionID)
	if err != nil {
		return 0, nil, err
	}

	names, err := p.SectionsGet(parser.Loggers)
	if err != nil {
		return v, nil, err
	}

	sections := make(models.LoggersSections, len(names))
	for i, name := range names {
		if sections[i], err = parse(p, name); err != nil {
			return v, nil, err
		}
	}
	return v, sections, nil
}

func (c *client) getLoggersSection(name, transactionID string, parse func(parser.Parser, string) (*models.LoggersSection, error)) (int64, *models.LoggersSection, error) {
	p, err := c.GetParser(transactionID)
	if err != nil {
		return 0, nil, err
	}

	v, err := c.GetVersion(transactionID)
	if err != nil {
		return 0, nil, err
	}

	if !p.SectionExists(parser.Loggers, name) {
		return v, nil, NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("%s section '%s' does not exist", LoggersParentName, name))
	}

	section, err := parse(p, name)
	if err != nil {
		return v, nil, err
	}
	return v, section, nil
}

// createLoggersSection runs write, which creates and fills the section, once
// data is validated and known not to exist yet.
func (c *client) createLoggersSection(data *models.LoggersSection, transactionID string, version int64, write func(parser.Parser) error) error {
	if err := c.validateLoggersSection(data); err != nil {
		return err
	}

	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	if p.SectionExists(parser.Loggers, data.Name) {
		e := NewConfError(ErrObjectAlreadyExists, fmt.Sprintf("%s %s already exists", parser.Loggers, data.Name))
		return c.HandleError(data.Name, "", "", t, transactionID == "", e)
	}

	if err = write(p); err != nil {
		return c.HandleError(data.Name, "", "", t, transactionID == "", err)
	}
	return c.SaveData(p, t, transactionID == "")
}

// editLoggersSection runs write, which updates the section, once data is
// validated and the section is known to exist.
func (c *client) editLoggersSection(name string, data *models.LoggersSection, transactionID string, version int64, write func(parser.Parser) error) error {
	if err := c.validateLoggersSection(data); err != nil {
		return err
	}
	if name != data.Name {
		return NewConfError(ErrValidationError, fmt.Sprintf("path name %q does not match body name %q", name, data.Name))
	}

	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	if !p.SectionExists(parser.Loggers, name) {
		e := NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("%s %s does not exist", parser.Loggers, name))
		return c.HandleError(name, "", "", t, transactionID == "", e)
	}

	if err = write(p); err != nil {
		return c.HandleError(name, "", "", t, transactionID == "", err)
	}
	return c.SaveData(p, t, transactionID == "")
}

func (c *client) validateLoggersSection(data *models.LoggersSection) error {
	if data == nil {
		return NewConfError(ErrValidationError, fmt.Sprintf("empty %s section", LoggersParentName))
	}
	if c.UseModelsValidation {
		if err := data.Validate(strfmt.Default); err != nil {
			return NewConfError(ErrValidationError, err.Error())
		}
	}
	return nil
}

// ParseLoggersSection returns the loggers section name without its log targets.
func ParseLoggersSection(p parser.Parser, name string) (*models.LoggersSection, error) {
	data, err := p.SectionGet(parser.Loggers, name)
	if err != nil {
		return nil, err
	}
	d, ok := data.(types.Section)
	if !ok {
		return nil, misc.CreateTypeAssertError(LoggersParentName)
	}

	ls := &models.LoggersSection{}
	ls.Name = name
	ls.Metadata = misc.ParseMetadata(d.Comment)
	return ls, nil
}

// SerializeLoggersSection writes the loggers section data other than its log
// targets. The section has to exist.
func SerializeLoggersSection(p parser.Parser, data *models.LoggersSection) error {
	if data == nil {
		return fmt.Errorf("empty %s section", LoggersParentName)
	}
	comment, err := misc.SerializeMetadata(data.Metadata)
	if err != nil {
		return err
	}
	return p.SectionCommentSet(parser.Loggers, data.Name, comment)
}
