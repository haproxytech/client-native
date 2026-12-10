// Copyright 2019 HAProxy Technologies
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
	"errors"
	"fmt"
	"maps"
	"strconv"

	"github.com/go-openapi/strfmt"
	parser "github.com/haproxytech/client-native/v35/config-parser"
	parserErrors "github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/types"
	"github.com/haproxytech/client-native/v35/misc"
	"github.com/haproxytech/client-native/v35/models"
)

type StructuredDefaults interface {
	GetStructuredDefaultsConfiguration(transactionID string) (int64, *models.Defaults, error)
	PushStructuredDefaultsConfiguration(data *models.Defaults, transactionID string, version int64) error
	GetStructuredDefaultsSections(transactionID string) (int64, models.DefaultsSections, error)
	GetStructuredDefaultsSection(name string, transactionID string) (int64, *models.Defaults, error)
	EditStructuredDefaultsSection(name string, data *models.Defaults, transactionID string, version int64) error
	CreateStructuredDefaultsSection(data *models.Defaults, transactionID string, version int64) error
}

// GetStructuredDefaultsConfiguration returns configuration version and a
// struct representing Defaults configuration with all child resources
func (c *client) GetStructuredDefaultsConfiguration(transactionID string) (int64, *models.Defaults, error) {
	p, err := c.GetParser(transactionID)
	if err != nil {
		return 0, nil, err
	}

	v, err := c.GetVersion(transactionID)
	if err != nil {
		return 0, nil, err
	}

	d, err := parseDefaultsSection(parser.DefaultsSectionName(p), p)
	if err != nil {
		return 0, nil, err
	}

	return v, d, nil
}

// GetStructuredDefaults returns configuration version and a requested defaults section with all its child resources.
// Returns error on fail or if default does not exist.
func (c *client) GetStructuredDefaultsSection(name string, transactionID string) (int64, *models.Defaults, error) {
	p, err := c.GetParser(transactionID)
	if err != nil {
		return 0, nil, err
	}

	v, err := c.GetVersion(transactionID)
	if err != nil {
		return 0, nil, err
	}

	if !p.SectionExists(parser.Defaults, name) {
		return v, nil, NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("Defaults %s does not exist", name))
	}

	f, err := parseDefaultsSection(name, p)

	return v, f, err
}

func (c *client) GetStructuredDefaultsSections(transactionID string) (int64, models.DefaultsSections, error) {
	p, err := c.GetParser(transactionID)
	if err != nil {
		return 0, nil, err
	}

	v, err := c.GetVersion(transactionID)
	if err != nil {
		return 0, nil, err
	}

	defaults, err := parseDefaultsSections(p)
	if err != nil {
		return 0, nil, err
	}

	return v, defaults, nil
}

// PushStructuredDefaultsConfiguration replaces a defaults section and all it's child resources in configuration. One of version or transactionID is
// mandatory. Returns error on fail, nil on success.
func (c *client) PushStructuredDefaultsConfiguration(data *models.Defaults, transactionID string, version int64) error {
	if c.UseModelsValidation {
		validationErr := data.Validate(strfmt.Default)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
	}

	if err := ValidateDefaultServers(data.DefaultServer, data.DefaultServers); err != nil {
		return NewConfError(ErrValidationError, err.Error())
	}
	if err := ValidateFilterSequenceList(data.FilterSequenceList); err != nil {
		return NewConfError(ErrValidationError, err.Error())
	}

	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	name := parser.DefaultsSectionName(p)
	if !p.SectionExists(parser.Defaults, name) {
		e := NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("%s %s does not exist", parser.Defaults, name))
		return c.HandleError(name, "", "", t, transactionID == "", e)
	}

	if err = p.SectionsDelete(parser.Defaults, name); err != nil {
		return c.HandleError(name, "", "", t, transactionID == "", err)
	}

	data.Name = name
	if err = serializeDefaultsSection(StructuredToParserArgs{
		TID:         transactionID,
		Parser:      &p,
		Options:     &c.ConfigurationOptions,
		HandleError: c.HandleError,
	}, data); err != nil {
		return err
	}
	return c.SaveData(p, t, transactionID == "")
}

// EditStructuredDefaultsSection replaces a defaults section and all it's child resources in configuration. One of version or transactionID is
// mandatory. Returns error on fail, nil on success.
func (c *client) EditStructuredDefaultsSection(name string, data *models.Defaults, transactionID string, version int64) error {
	if c.UseModelsValidation {
		validationErr := data.Validate(strfmt.Default)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
	}
	// reject invalid named instances before any section is rewritten
	if err := ValidateDefaultServers(data.DefaultServer, data.DefaultServers); err != nil {
		return NewConfError(ErrValidationError, err.Error())
	}
	if err := ValidateFilterSequenceList(data.FilterSequenceList); err != nil {
		return NewConfError(ErrValidationError, err.Error())
	}

	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	if !p.SectionExists(parser.Defaults, name) {
		e := NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("%s %s does not exist", parser.Defaults, name))
		return c.HandleError(name, "", "", t, transactionID == "", e)
	}

	if err = p.SectionsDelete(parser.Defaults, name); err != nil {
		return c.HandleError(name, "", "", t, transactionID == "", err)
	}

	if err = serializeDefaultsSection(StructuredToParserArgs{
		TID:         transactionID,
		Parser:      &p,
		Options:     &c.ConfigurationOptions,
		HandleError: c.HandleError,
	}, data); err != nil {
		return err
	}
	return c.SaveData(p, t, transactionID == "")
}

// CreateStructuredDefaultsSection creates a default and all it's child resources in configuration. One of version or transactionID is
// mandatory. Returns error on fail, nil on success.
func (c *client) CreateStructuredDefaultsSection(data *models.Defaults, transactionID string, version int64) error {
	if c.UseModelsValidation {
		validationErr := data.Validate(strfmt.Default)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
	}
	// reject invalid named instances before any section is rewritten
	if err := ValidateDefaultServers(data.DefaultServer, data.DefaultServers); err != nil {
		return NewConfError(ErrValidationError, err.Error())
	}
	if err := ValidateFilterSequenceList(data.FilterSequenceList); err != nil {
		return NewConfError(ErrValidationError, err.Error())
	}

	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	if p.SectionExists(parser.Defaults, data.Name) {
		e := NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("%s %s already exist", parser.Defaults, data.Name))
		return c.HandleError(data.Name, "", "", t, transactionID == "", e)
	}

	if err = serializeDefaultsSection(StructuredToParserArgs{
		TID:         transactionID,
		Parser:      &p,
		Options:     &c.ConfigurationOptions,
		HandleError: c.HandleError,
	}, data); err != nil {
		return err
	}
	return c.SaveData(p, t, transactionID == "")
}

func parseDefaultsSections(p parser.Parser) (models.DefaultsSections, error) {
	names, err := p.SectionsGet(parser.Defaults)
	if err != nil {
		return nil, err
	}
	defaults := []*models.Defaults{}
	for _, name := range names {
		f, err := parseDefaultsSection(name, p)
		if err != nil {
			return nil, err
		}
		defaults = append(defaults, f)
	}
	return defaults, nil
}

func parseDefaultsSection(name string, p parser.Parser) (*models.Defaults, error) {
	d := &models.Defaults{Name: name}
	if err := ParseSection(&d.DefaultsBase, parser.Defaults, name, p); err != nil {
		return nil, err
	}

	acls, err := ParseACLs(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.ACLList = acls
	filterConfigs, err := ParseFilterConfigs(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.FilterConfigList = filterConfigs
	filterRules, err := ParseFilterRules(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.FilterRuleList = filterRules
	filterSequences, err := ParseFilterSequences(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.FilterSequenceList = filterSequences
	lt, err := ParseLogTargets(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.LogTargetList = lt
	hchecks, err := ParseHTTPChecks(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.HTTPCheckList = hchecks
	errorRules, err := ParseHTTPErrorRules(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.HTTPErrorRuleList = errorRules
	tchecks, err := ParseTCPChecks(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.TCPCheckRuleList = tchecks
	qi, err := ParseQUICInitialRules(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.QUICInitialRuleList = qi
	httpAfterResponseRules, err := ParseHTTPAfterRules(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.HTTPAfterResponseRuleList = httpAfterResponseRules
	httpRequestRules, err := ParseHTTPRequestRules(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.HTTPRequestRuleList = httpRequestRules
	httpResponseRules, err := ParseHTTPResponseRules(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.HTTPResponseRuleList = httpResponseRules
	tcpRequestRules, err := ParseTCPRequestRules(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.TCPRequestRuleList = tcpRequestRules
	tcpResponseRules, err := ParseTCPResponseRules(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	d.TCPResponseRuleList = tcpResponseRules

	ds, err := ParseDefaultServers(DefaultsParentName, name, p)
	if err != nil {
		return nil, err
	}
	dsa, errC := namedResourceArrayToMap(ds)
	if errC != nil {
		return nil, errC
	}
	d.DefaultServers = dsa

	return d, nil
}

func serializeDefaultsSection(a StructuredToParserArgs, d *models.Defaults) error { //nolint: gocognit,gocyclo,cyclop,maintidx
	p := *a.Parser
	var err error

	err = p.SectionsCreate(parser.Defaults, d.Name)
	if err != nil {
		if !errors.Is(err, parserErrors.ErrSectionAlreadyExists) || parser.DefaultsSectionName(p) != d.Name {
			return err
		}
	}

	allDefaultServers := make(map[string]models.DefaultServer, len(d.DefaultServers)+1)
	maps.Copy(allDefaultServers, d.DefaultServers)
	if d.DefaultServer != nil {
		allDefaultServers[""] = *d.DefaultServer
	}
	for name, localDS := range misc.SortByDependency(allDefaultServers, func(ds models.DefaultServer) []string {
		return getServerFromDeps(d.Name, ds.From)
	}) {
		serDS, errDS := SerializeDefaultServer(localDS, a.Options)
		if errDS != nil {
			return a.HandleError(name, DefaultsParentName, d.Name, a.TID, a.TID == "", errDS)
		}
		if err = p.Insert(parser.Defaults, d.Name, "default-server", serDS, -1); err != nil {
			return a.HandleError(*localDS.Name, DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}

	if err = CreateEditSection(&d.DefaultsBase, parser.Defaults, d.Name, p, a.Options); err != nil {
		return a.HandleError(d.Name, "", "", a.TID, a.TID == "", err)
	}

	for i, log := range d.LogTargetList {
		if err = p.Insert(parser.Defaults, d.Name, "log", SerializeLogTarget(*log), i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, "", a.TID, a.TID == "", err)
		}
	}
	for i, httpCheck := range d.HTTPCheckList {
		var s types.Action
		s, err = SerializeHTTPCheck(*httpCheck)
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "http-check", s, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, "", a.TID, a.TID == "", err)
		}
	}
	for i, httpErrorRule := range d.HTTPErrorRuleList {
		var s types.Action
		s, err = SerializeHTTPErrorRule(*httpErrorRule)
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "http-error", s, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, "", a.TID, a.TID == "", err)
		}
	}
	for i, tcpCheck := range d.TCPCheckRuleList {
		var s types.Action
		s, err = SerializeTCPCheck(*tcpCheck)
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "tcp-check", s, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, "", a.TID, a.TID == "", err)
		}
	}
	for i, rule := range d.HTTPRequestRuleList {
		var s types.Action
		s, err = SerializeHTTPRequestRule(*rule, a.Options)
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "http-request", s, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}
	for i, rule := range d.HTTPResponseRuleList {
		var s types.Action
		s, err = SerializeHTTPResponseRule(*rule, a.Options)
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "http-response", s, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}
	for i, rule := range d.TCPRequestRuleList {
		var s types.TCPType
		s, err = SerializeTCPRequestRule(*rule, a.Options)
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "tcp-request", s, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}
	for i, rule := range d.TCPResponseRuleList {
		var s types.TCPType
		s, err = SerializeTCPResponseRule(*rule, a.Options)
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "tcp-response", s, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}
	for i, httpAfterResponse := range d.HTTPAfterResponseRuleList {
		var s types.Action
		s, err = SerializeHTTPAfterRule(*httpAfterResponse)
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "http-after-response", s, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}
	for i, acl := range d.ACLList {
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "acl", *acl, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}
	for i, config := range d.FilterConfigList {
		if err = p.Insert(parser.Defaults, d.Name, "filter-config", *config, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}
	for i, rule := range d.FilterRuleList {
		if err = p.Insert(parser.Defaults, d.Name, "filter-rule", *rule, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}
	for i, sequence := range d.FilterSequenceList {
		if err = p.Insert(parser.Defaults, d.Name, "filter-sequence", *sequence, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}
	for i, quicInitial := range d.QUICInitialRuleList {
		var s types.Action
		s, err = SerializeQUICInitialRule(*quicInitial)
		if err != nil {
			return err
		}
		if err = p.Insert(parser.Defaults, d.Name, "quic-initial", s, i); err != nil {
			return a.HandleError(strconv.FormatInt(int64(i), 10), DefaultsParentName, d.Name, a.TID, a.TID == "", err)
		}
	}

	return nil
}
