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
	"errors"
	"fmt"
	"slices"

	"github.com/go-openapi/strfmt"
	parser "github.com/haproxytech/client-native/v35/config-parser"
	parser_errors "github.com/haproxytech/client-native/v35/config-parser/errors"
	"github.com/haproxytech/client-native/v35/config-parser/types"

	"github.com/haproxytech/client-native/v35/configuration/options"
	"github.com/haproxytech/client-native/v35/misc"
	"github.com/haproxytech/client-native/v35/models"
)

type DefaultServer interface {
	GetDefaultServers(parentType string, parentName string, transactionID string) (int64, models.DefaultServers, error)
	GetDefaultServer(name string, parentType string, parentName string, transactionID string) (int64, *models.DefaultServer, error)
	DeleteDefaultServer(name string, parentType string, parentName string, transactionID string, version int64) error
	CreateDefaultServer(parentType string, parentName string, data *models.DefaultServer, transactionID string, version int64) error
	EditDefaultServer(name string, parentType string, parentName string, data *models.DefaultServer, transactionID string, version int64) error
	CreateOrEditDefaultServer(parentType string, parentName string, data *models.DefaultServer, transactionID string, version int64) error
}

// GetDefaultServers returns configuration version and an array of
// configured default servers in the specified section. Returns error on fail.
func (c *client) GetDefaultServers(parentType string, parentName string, transactionID string) (int64, models.DefaultServers, error) {
	p, err := c.GetParser(transactionID)
	if err != nil {
		return 0, nil, err
	}

	v, err := c.GetVersion(transactionID)
	if err != nil {
		return 0, nil, err
	}

	defaultServers, err := ParseDefaultServers(parentType, parentName, p)
	if err != nil {
		return v, nil, c.HandleError("", parentType, parentName, "", false, err)
	}

	return v, defaultServers, nil
}

// GetDefaultServer returns configuration version and a requested default server
// in the specified section. Returns error on fail or if default server does not exist.
func (c *client) GetDefaultServer(name string, parentType string, parentName string, transactionID string) (int64, *models.DefaultServer, error) {
	p, err := c.GetParser(transactionID)
	if err != nil {
		return 0, nil, err
	}

	v, err := c.GetVersion(transactionID)
	if err != nil {
		return 0, nil, err
	}

	defaultServer, _ := GetDefaultServerByName(name, parentType, parentName, p)
	if defaultServer == nil {
		return v, nil, NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("default-server %s does not exist in %s %s", name, parentName, parentType))
	}

	return v, defaultServer, nil
}

// DeleteDefaultServer deletes a default server in configuration.
// One of version or transactionID is mandatory.
// Returns error on fail, nil on success.
func (c *client) DeleteDefaultServer(name string, parentType string, parentName string, transactionID string, version int64) error {
	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	_, indices, err := FindDefaultServers(parentType, parentName, name, p)
	if err != nil {
		return c.HandleError(name, parentType, parentName, t, transactionID == "", err)
	}
	if len(indices) == 0 {
		e := NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("default-server %s does not exist in %s %s", name, parentName, parentType))
		return c.HandleError(name, parentType, parentName, t, transactionID == "", e)
	}

	// remove all lines for the specific default server
	for _, i := range slices.Backward(indices) {
		if err := p.Delete(defaultServerSectionType(parentType), parentName, "default-server", i); err != nil {
			return c.HandleError(name, parentType, parentName, t, transactionID == "", err)
		}
	}

	return c.SaveData(p, t, transactionID == "")
}

// CreateDefaultServer creates a default server in configuration.
// One of version or transactionID is mandatory.
// Returns error on fail, nil on success.
func (c *client) CreateDefaultServer(parentType string, parentName string, data *models.DefaultServer, transactionID string, version int64) error {
	if data.Name == nil {
		// Unnamed default servers not handled here
		return NewConfError(ErrValidationError, "named default-server instance requires a name")
	}
	if parentType == PeersParentName {
		return NewConfError(ErrValidationError, "named default-server instances are not supported in a peers section")
	}

	if c.UseModelsValidation {
		validationErr := data.Validate(strfmt.Default)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
	}
	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	defaultServer, _ := GetDefaultServerByName(*data.Name, parentType, parentName, p)
	if defaultServer != nil {
		e := NewConfError(ErrObjectAlreadyExists, fmt.Sprintf("default-server %s already exists in %s %s", *data.Name, parentName, parentType))
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", e)
	}

	serDefaultServer, err := SerializeDefaultServer(*data, &c.ConfigurationOptions)
	if err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}
	if err := p.Insert(defaultServerSectionType(parentType), parentName, "default-server", serDefaultServer, -1); err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}
	if err := orderDefaultServerLines(parentType, parentName, *data.Name, p); err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}

	return c.SaveData(p, t, transactionID == "")
}

// EditDefaultServer edits a default server in configuration.
// One of version or transactionID is mandatory.
// Returns error on fail, nil on success.
func (c *client) EditDefaultServer(name string, parentType string, parentName string, data *models.DefaultServer, transactionID string, version int64) error {
	if data.Name == nil {
		// Unnamed default servers not handled here
		return NewConfError(ErrValidationError, "named default-server instance requires a name")
	}
	if parentType == PeersParentName {
		return NewConfError(ErrValidationError, "named default-server instances are not supported in peers section")
	}
	if *data.Name != name {
		return NewConfError(ErrValidationError, "default-server cannot be renamed, delete and create it again")
	}

	if c.UseModelsValidation {
		validationErr := data.Validate(strfmt.Default)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
	}
	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	defaultServer, indices, err := FindDefaultServers(parentType, parentName, name, p)
	if err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}
	if defaultServer == nil {
		e := NewConfError(ErrObjectDoesNotExist, fmt.Sprintf("default server %v does not exist in %s %s", name, parentName, parentType))
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", e)
	}

	serDefaultServer, err := SerializeDefaultServer(*data, &c.ConfigurationOptions)
	if err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}
	// replace the first line of the set
	if err := p.Set(defaultServerSectionType(parentType), parentName, "default-server", serDefaultServer, indices[0]); err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}

	// drop the lines after the replaced first
	for i := len(indices) - 1; i >= 1; i-- {
		if err := p.Delete(defaultServerSectionType(parentType), parentName, "default-server", indices[i]); err != nil {
			return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
		}
	}
	if err := orderDefaultServerLines(parentType, parentName, *data.Name, p); err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}

	return c.SaveData(p, t, transactionID == "")
}

func (c *client) CreateOrEditDefaultServer(parentType string, parentName string, data *models.DefaultServer, transactionID string, version int64) error {
	if data.Name == nil {
		// Unnamed default servers not handled here
		return NewConfError(ErrValidationError, "named default-server instance requires a name")
	}
	if parentType == PeersParentName {
		return NewConfError(ErrValidationError, "named default-server instances are not supported in peers section")
	}

	if c.UseModelsValidation {
		validationErr := data.Validate(strfmt.Default)
		if validationErr != nil {
			return NewConfError(ErrValidationError, validationErr.Error())
		}
	}
	p, t, err := c.loadDataForChange(transactionID, version)
	if err != nil {
		return err
	}

	defaultServer, indices, err := FindDefaultServers(parentType, parentName, *data.Name, p)
	if err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}
	serDefaultServer, err := SerializeDefaultServer(*data, &c.ConfigurationOptions)
	if err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}

	// Create func by default
	f := p.Insert
	i := -1
	if defaultServer != nil {
		i = indices[0]
		f = p.Set
	}
	if err := f(defaultServerSectionType(parentType), parentName, "default-server", serDefaultServer, i); err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}

	// drop the lines after the replaced first
	for idx := len(indices) - 1; idx >= 1; idx-- {
		if err := p.Delete(defaultServerSectionType(parentType), parentName, "default-server", indices[idx]); err != nil {
			return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
		}
	}
	if err := orderDefaultServerLines(parentType, parentName, *data.Name, p); err != nil {
		return c.HandleError(*data.Name, parentType, parentName, t, transactionID == "", err)
	}

	return c.SaveData(p, t, transactionID == "")
}

// getNamedDefaultServers returns the named default-server sets of a section,
// aggregated by name. Unnamed lines are not returned.
func getNamedDefaultServers(parentType string, parentName string, p parser.Parser) (map[string]*models.DefaultServer, error) {
	ondiskDServers, err := getDefaultServerLines(parentType, parentName, p)
	if err != nil || len(ondiskDServers) == 0 {
		return nil, err
	}

	instances := map[string]*models.DefaultServer{}
	for _, ondiskDServer := range ondiskDServers {
		if ondiskDServer.Name == nil {
			continue
		}
		instance, ok := instances[*ondiskDServer.Name]
		if !ok {
			instance = &models.DefaultServer{Name: new(*ondiskDServer.Name)}
			instances[*ondiskDServer.Name] = instance
		}
		if metadata := misc.ParseMetadata(ondiskDServer.Comment); metadata != nil {
			instance.Metadata = metadata
		}
		parseServerParams(parentName, *ondiskDServer.Name, ondiskDServer.Params, &instance.ServerParams)
	}

	return instances, nil
}

// ParseDefaultServers parses all named default servers; makes model.DefaultServers from []type.DefaultServer
func ParseDefaultServers(parentType string, parentName string, p parser.Parser) (models.DefaultServers, error) {
	instances, err := getNamedDefaultServers(parentType, parentName, p)
	if err != nil {
		return nil, err
	}
	dServers := make(models.DefaultServers, 0, len(instances))
	for _, instance := range misc.SortedByKey(instances) {
		dServers = append(dServers, instance)
	}
	return dServers, nil
}

// SerializeDefaultServer serializes one default server; makes type.DefaultServer from model.DefaultServer
func SerializeDefaultServer(ds models.DefaultServer, opt *options.ConfigurationOptions) (types.DefaultServer, error) {
	var name *string
	if ds.Name != nil {
		name = new(*ds.Name)
	}
	comment, _ := misc.SerializeMetadata(ds.Metadata)
	return types.DefaultServer{
		Name:    name,
		Params:  SerializeServerParams(ds.ServerParams, opt),
		Comment: comment,
	}, nil
}

// ValidateDefaultServers rejects a name on the unnamed set and named entries
// without one or not matching their key, so a rewrite cannot silently
// retarget another set.
func ValidateDefaultServers(unnamed *models.DefaultServer, named map[string]models.DefaultServer) error {
	if unnamed != nil && unnamed.Name != nil {
		return errors.New("default_server cannot have a name, use default_servers")
	}
	for key, ds := range named {
		if ds.Name == nil || *ds.Name == "" {
			return fmt.Errorf("default_servers.%s: name is required", key)
		}
		if *ds.Name != key {
			return fmt.Errorf("default_servers.%s: cannot be renamed to %s, delete and create it again", key, *ds.Name)
		}
	}
	return nil
}

func GetDefaultServerByName(name string, parentType string, parentName string, p parser.Parser) (*models.DefaultServer, int) {
	defaultServer, indices, err := FindDefaultServers(parentType, parentName, name, p)
	if err != nil || len(indices) == 0 {
		return nil, 0
	}
	return defaultServer, indices[0]
}

func defaultServerSectionType(parentType string) parser.Section {
	var sectionType parser.Section
	switch parentType {
	case BackendParentName:
		sectionType = parser.Backends
	case DefaultsParentName:
		sectionType = parser.Defaults
	case PeersParentName:
		sectionType = parser.Peers
	}
	return sectionType
}

// FindDefaultServers returns the named default-server set of a section,
// aggregating every line of that name, and the indices of its lines.
func FindDefaultServers(parentType string, parentName string, defaultServerName string, p parser.Parser) (*models.DefaultServer, []int, error) {
	ondiskDServers, err := getDefaultServerLines(parentType, parentName, p)
	if err != nil {
		return nil, nil, err
	}

	var defaultServer *models.DefaultServer
	var indices []int
	for i, ondiskDServer := range ondiskDServers {
		if ondiskDServer.Name == nil || *ondiskDServer.Name != defaultServerName {
			continue
		}
		if defaultServer == nil {
			defaultServer = &models.DefaultServer{Name: new(*ondiskDServer.Name)}
		}
		if metadata := misc.ParseMetadata(ondiskDServer.Comment); metadata != nil {
			defaultServer.Metadata = metadata
		}
		indices = append(indices, i)
		parseServerParams(parentName, *ondiskDServer.Name, ondiskDServer.Params, &defaultServer.ServerParams)
	}

	return defaultServer, indices, nil
}

func defaultServerLineName(line types.DefaultServer) string {
	if line.Name == nil {
		return ""
	}
	return *line.Name
}

// Preserve raw settings and comments while ordering each set after its origins.
func orderDefaultServerLines(parentType, parentName, editedName string, p parser.Parser) error {
	lines, err := getDefaultServerLines(parentType, parentName, p)
	if err != nil {
		return err
	}
	ordered, changed := orderFromLines(lines, parentName, editedName,
		defaultServerLineName,
		func(line types.DefaultServer) []string { return parser.ServerOrigins([]types.DefaultServer{line}) })
	if !changed {
		return nil
	}
	return p.Set(defaultServerSectionType(parentType), parentName, "default-server", ordered)
}

// ------------------------------ //
// Unnamed default-server helpers //
// ------------------------------ //

// getDefaultServerLines returns the default-server lines of a section.
func getDefaultServerLines(parentType string, parentName string, p parser.Parser) ([]types.DefaultServer, error) {
	data, err := p.Get(defaultServerSectionType(parentType), parentName, "default-server", false)
	if err != nil {
		if errors.Is(err, parser_errors.ErrFetch) {
			return nil, nil
		}
		return nil, err
	}
	lines, ok := data.([]types.DefaultServer)
	if !ok {
		return nil, misc.CreateTypeAssertError("default-server")
	}
	return lines, nil
}

// findUnnamedDefaultServer returns the indices of the unnamed default-server
// lines: a section accumulates them into one set, and rewriting collapses them.
func findUnnamedDefaultServer(lines []types.DefaultServer) []int {
	var indices []int
	for i, line := range lines {
		if line.Name == nil {
			indices = append(indices, i)
		}
	}
	return indices
}

// getInsertLineIndex returns the index after the last line named target, or 0
// when there is none: where a rewrite of the unnamed set goes.
func getInsertLineIndex(lines []types.DefaultServer, target string) int {
	if target == "" {
		return 0
	}
	for i, line := range slices.Backward(lines) {
		if line.Name != nil && *line.Name == target {
			return i + 1
		}
	}
	return 0
}
