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

package runtime

import (
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Masterminds/semver/v3"
	native_errors "github.com/haproxytech/client-native/v35/errors"
	"github.com/haproxytech/client-native/v35/misc"
	"github.com/haproxytech/client-native/v35/models"
	"github.com/haproxytech/client-native/v35/runtime/options"
	"golang.org/x/sync/singleflight"
)

// Client handles multiple HAProxy clients
type client struct {
	options options.RuntimeOptions
	runtime *SingleRuntime
}

const (
	// Event though tune.buffsize default value is 16384,
	// it can be changed at build time. Because of that, it is more sensible
	// to have a smaller value, since it is not possible
	// to check this value at runtime.
	maxBufSize = 8192
)

func (c *client) initWithSockets(opt options.RuntimeOptions) error {
	socketPath := opt.Socket

	runtime := &SingleRuntime{}
	masterWorkerMode := false
	if socketPath != "" {
		err := runtime.Init(socketPath, masterWorkerMode, opt)
		if err != nil {
			return err
		}
		c.runtime = runtime
	}
	_, _ = c.GetVersion()
	return nil
}

func (c *client) initWithMasterSocket(opt options.RuntimeOptions) error {
	masterSocketPath := opt.MasterSocketData.MasterSocketPath

	if masterSocketPath == "" {
		return errors.New("master socket not configured")
	}
	runtime := &SingleRuntime{}
	masterWorkerMode := true
	err := runtime.Init(masterSocketPath, masterWorkerMode, opt)
	if err != nil {
		return err
	}
	c.runtime = runtime

	_, _ = c.GetVersion()
	return nil
}

// ClearCounters resets max counts from socket
func (c *client) ClearCounters() error {
	return c.runtime.ClearCounters()
}

// ClearAllCounters resets all counters from socket
func (c *client) ClearAllCounters() error {
	return c.runtime.ClearAllCounters()
}

// GetStats returns stats from the socket
func (c *client) GetStats() models.NativeStats {
	if !c.runtime.IsValid() {
		return models.NativeStats{}
	}
	result := c.runtime.GetStats()
	return result
}

// GetInfo returns info from the socket
func (c *client) GetInfo() (models.ProcessInfo, error) {
	if !c.runtime.IsValid() {
		return models.ProcessInfo{}, errors.New("no valid runtime found")
	}
	result := c.runtime.GetInfo()
	return result, nil
}

var (
	haproxyVersion *HAProxyVersion        //nolint:gochecknoglobals
	versionKey     = "version"            //nolint:gochecknoglobals
	versionSfg     = singleflight.Group{} //nolint:gochecknoglobals
)

// GetVersion returns info from the socket
func (c *client) GetVersion() (HAProxyVersion, error) {
	var err error
	if haproxyVersion != nil {
		return *haproxyVersion, nil
	}
	_, err, _ = versionSfg.Do(versionKey, func() (any, error) {
		version := &HAProxyVersion{}
		var response string
		if !c.runtime.IsValid() {
			return HAProxyVersion{}, errors.New("no valid runtime found")
		}
		response, err = c.runtime.ExecuteRaw("show info")
		if err != nil {
			return HAProxyVersion{}, err
		}
		for line := range strings.SplitSeq(response, "\n") {
			versionStr, found := strings.CutPrefix(line, "Version: ")
			if found {
				err = version.ParseHAProxyVersion(versionStr)
				if err != nil {
					return HAProxyVersion{}, err
				}
				haproxyVersion = version
				return HAProxyVersion{}, err
			}
			// Starting with HAProxy 3.0, there is no more "Version:" prefix.
			if len(line) > 0 && line[0] >= '3' && line[0] <= '9' {
				err = version.ParseHAProxyVersion(line)
				if err == nil {
					haproxyVersion = version
				}
				return HAProxyVersion{}, err
			}
		}
		err = errors.New("version data not found")
		return HAProxyVersion{}, err // it's dereferenced in IsVersionBiggerOrEqual
	})
	if err != nil {
		return HAProxyVersion{}, err
	}

	if haproxyVersion == nil {
		return HAProxyVersion{}, errors.New("version data not found")
	}

	return *haproxyVersion, err
}

func (c *client) IsVersionBiggerOrEqual(minimumVersion *HAProxyVersion) bool {
	return IsBiggerOrEqual(minimumVersion, haproxyVersion)
}

// Reloads HAProxy's configuration file. Similar to SIGUSR2. Returns the startup logs.
func (c *client) Reload() (string, error) {
	var status, logs string

	if c.options.MasterSocketData == nil {
		return "", errors.New("cannot reload: not connected to a master socket")
	}
	// Init-time version probe is fire-and-forget; retry here so a transient
	// startup failure doesn't permanently disable the gate.
	if haproxyVersion == nil {
		_, _ = c.GetVersion()
	}
	if !c.IsVersionBiggerOrEqual(&HAProxyVersion{Version: semver.MustParse("2.7")}) {
		return "", fmt.Errorf("cannot reload: requires HAProxy 2.7 or later but current version is %v", haproxyVersion)
	}

	if !c.runtime.IsValid() {
		return "", errors.New("cannot reload: no valid runtime found")
	}
	output, err := c.runtime.ExecuteMaster("reload")
	if err != nil {
		return "", fmt.Errorf("cannot reload: %w", err)
	}
	parts := strings.SplitN(output, "\n--\n", 2)
	if len(parts) == 1 {
		// No startup logs. This happens when HAProxy is compiled without USE_SHM_OPEN.
		if len(output) > 0 {
			status = output[:len(output)-1]
		}
	} else {
		status, logs = parts[0], parts[1]
	}
	switch status {
	case "Success=1":
		// Do nothing.
	case "Success=0":
		return logs, errors.New("failed to reload configuration")
	default:
		return logs, fmt.Errorf("reload: unknown status: %s", status)
	}

	return logs, nil
}

// GetMapsPath returns runtime map file path or map id
func (c *client) GetMapsPath(name string) (string, error) {
	// we can refer to runtime map with either id or path
	if strings.HasPrefix(name, "#") { // id
		return name, nil
	}
	// if not id then sanitize filename
	name = misc.SanitizeFilename(name)

	// CLI
	if c.options.MapsDir != nil && *c.options.MapsDir != "" {
		ext := filepath.Ext(name)
		if ext != ".map" {
			name = fmt.Sprintf("%s%s", name, ".map")
		}
		p := filepath.Join(*c.options.MapsDir, name) // path
		return p, nil
	}
	// config
	maps, _ := c.ShowMaps()
	for _, m := range maps {
		basename := filepath.Base(m.File)
		if strings.TrimSuffix(basename, filepath.Ext(basename)) == name {
			return m.File, nil // path from config
		}
	}
	return "", errors.New("maps dir doesn't exist or not specified. Either use `maps-dir` CLI option or reload HAProxy if map section exists in config file")
}

// SetFrontendMaxConn set maxconn for frontend
func (c *client) SetFrontendMaxConn(frontend string, maxconn int) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetFrontendMaxConn(frontend, maxconn)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

// AddServer adds a new server to a backend
func (c *client) AddServer(backend, name, attributes string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if !c.IsVersionBiggerOrEqual(&HAProxyVersion{Version: semver.MustParse("2.6")}) {
		return fmt.Errorf("this operation requires HAProxy 2.6 or later but current version is %v", haproxyVersion)
	}
	err := c.runtime.AddServer(backend, name, attributes)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// DeleteServer removes a server from a backend
func (c *client) DeleteServer(backend, name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if !c.IsVersionBiggerOrEqual(&HAProxyVersion{Version: semver.MustParse("2.6")}) {
		return errors.New("this operation requires HAProxy 2.6 or later")
	}
	err := c.runtime.DeleteServer(backend, name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetServerAddr set ip [port] for server
func (c *client) SetServerAddr(backend, server string, ip string, port int) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetServerAddr(backend, server, ip, port)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

// SetServerState set state for server
func (c *client) SetServerState(backend, server string, state string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetServerState(backend, server, state)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetServerWeight set weight for server
func (c *client) SetServerWeight(backend, server string, weight string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetServerWeight(backend, server, weight)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetServerHealth set health for server
func (c *client) SetServerHealth(backend, server string, health string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetServerHealth(backend, server, health)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// EnableServerHealth enable health check for server
func (c *client) EnableServerHealth(backend, server string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.EnableServerHealth(backend, server)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

// EnableAgentCheck enable agent check for server
func (c *client) EnableAgentCheck(backend, server string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.EnableAgentCheck(backend, server)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// DisableAgentCheck disable agent check for server
func (c *client) DisableAgentCheck(backend, server string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.DisableAgentCheck(backend, server)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// EnableServer marks server as UP
func (c *client) EnableServer(backend, server string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.EnableServer(backend, server)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// DisableServer marks server as DOWN for maintenance
func (c *client) DisableServer(backend, server string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.DisableServer(backend, server)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetServerAgentAddr set agent-addr for server
func (c *client) SetServerAgentAddr(backend, server string, addr string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetServerAgentAddr(backend, server, addr)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetServerAgentSend set agent-send for server
func (c *client) SetServerAgentSend(backend, server string, send string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetServerAgentSend(backend, server, send)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

// SetServerSSL set ssl for server
func (c *client) SetServerSSL(backend, server string, ssl string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetServerSSL(backend, server, ssl)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

// GetServerState returns server runtime state
func (c *client) GetServersState(backend string) (models.RuntimeServers, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	rs, _ := c.runtime.GetServersState(backend)
	if rs == nil {
		return nil, fmt.Errorf("no data for %s: %w", backend, native_errors.ErrNotFound)
	}
	return rs, nil
}

// GetServerState returns server runtime state
func (c *client) GetServerState(backend, server string) (*models.RuntimeServer, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	result, _ := c.runtime.GetServerState(backend, server)
	if result == nil {
		return nil, fmt.Errorf("no data for %s/%s: %w", backend, server, native_errors.ErrNotFound)
	}
	return result, nil
}

// SetServerCheckPort set health check port for server
func (c *client) SetServerCheckPort(backend, server string, port int) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetServerCheckPort(backend, server, port)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// ShutdownSessionsServer terminates all the sessions attached to the server
func (c *client) ShutdownSessionsServer(backend, server string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.ShutdownSessionsServer(backend, server)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// WaitServerRemovable waits up to timeout for the server to become removable by DeleteServer
func (c *client) WaitServerRemovable(backend, server string, timeout time.Duration) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if !c.IsVersionBiggerOrEqual(&HAProxyVersion{Version: semver.MustParse("3.0")}) {
		return errors.New("this operation requires HAProxy 3.0 or later")
	}
	err := c.runtime.WaitServerRemovable(backend, server, timeout)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetServerMaxconn sets maxconn for server
func (c *client) SetServerMaxconn(backend, server string, maxconn int) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetServerMaxconn(backend, server, maxconn); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetServerAgentPort sets agent-port for server
func (c *client) SetServerAgentPort(backend, server string, port int) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetServerAgentPort(backend, server, port); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetServerCheckAddr sets check-addr [port] for server
func (c *client) SetServerCheckAddr(backend, server, addr string, port int) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetServerCheckAddr(backend, server, addr, port); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetServerFqdn sets fqdn for server
func (c *client) SetServerFqdn(backend, server, fqdn string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetServerFqdn(backend, server, fqdn); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetGlobalMaxConn sets the process-wide maxconn
func (c *client) SetGlobalMaxConn(maxconn int) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetGlobalMaxConn(maxconn); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetRateLimitConnectionsGlobal sets the process-wide connections per second limit
func (c *client) SetRateLimitConnectionsGlobal(value uint64) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetRateLimitConnectionsGlobal(value); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetRateLimitSessionsGlobal sets the process-wide sessions per second limit
func (c *client) SetRateLimitSessionsGlobal(value uint64) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetRateLimitSessionsGlobal(value); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetRateLimitHTTPCompressionGlobal sets the process-wide HTTP compression rate limit in kB/s
func (c *client) SetRateLimitHTTPCompressionGlobal(value uint64) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetRateLimitHTTPCompressionGlobal(value); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// AddBackend creates an unpublished backend that takes all its settings from the named defaults section
func (c *client) AddBackend(name, defaults, mode, guid string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if !c.IsVersionBiggerOrEqual(&HAProxyVersion{Version: semver.MustParse("3.4")}) {
		return errors.New("this operation requires HAProxy 3.4 or later")
	}
	if err := c.runtime.AddBackend(name, defaults, mode, guid); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// DeleteBackend removes a backend; it must be unpublished, without servers and not referenced by the configuration
func (c *client) DeleteBackend(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if !c.IsVersionBiggerOrEqual(&HAProxyVersion{Version: semver.MustParse("3.4")}) {
		return errors.New("this operation requires HAProxy 3.4 or later")
	}
	if err := c.runtime.DeleteBackend(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// PublishBackend makes the backend available to content switching rules
func (c *client) PublishBackend(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if !c.IsVersionBiggerOrEqual(&HAProxyVersion{Version: semver.MustParse("3.4")}) {
		return errors.New("this operation requires HAProxy 3.4 or later")
	}
	if err := c.runtime.PublishBackend(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// UnpublishBackend makes the backend unavailable to content switching rules
func (c *client) UnpublishBackend(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if !c.IsVersionBiggerOrEqual(&HAProxyVersion{Version: semver.MustParse("3.4")}) {
		return errors.New("this operation requires HAProxy 3.4 or later")
	}
	if err := c.runtime.UnpublishBackend(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// WaitBackendRemovable waits up to timeout for the backend to become removable by DeleteBackend
func (c *client) WaitBackendRemovable(name string, timeout time.Duration) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if !c.IsVersionBiggerOrEqual(&HAProxyVersion{Version: semver.MustParse("3.4")}) {
		return errors.New("this operation requires HAProxy 3.4 or later")
	}
	if err := c.runtime.WaitBackendRemovable(name, timeout); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetTableEntry create or update a stick-table entry in the table.
func (c *client) SetTableEntry(table, key string, dataType models.StickTableEntry) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.SetTableEntry(table, key, dataType)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// Show tables show tables from runtime API and return it structured
func (c *client) ShowTables() (models.StickTables, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	tables, err := c.runtime.ShowTables()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if tables == nil {
		tables = models.StickTables{}
	}

	return tables, nil
}

// GetTableEntries returns all entries for specified table with filters and a key
func (c *client) GetTableEntries(name string, filter []string, key string) (models.StickTableEntries, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	entries, err := c.runtime.GetTableEntries(name, filter, key)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if entries == nil { // return empty list, not nil, backward compatibility
		entries = models.StickTableEntries{}
	}
	return entries, nil
}

// Show table show tables {name} from runtime API and return it structured
func (c *client) ShowTable(name string) (*models.StickTable, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	table, err := c.runtime.ShowTable(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if table == nil {
		return nil, fmt.Errorf("no data for table %s: %w", name, native_errors.ErrNotFound)
	}
	return table, nil
}

// ExecuteRaw does not process response, just returns its values
func (c *client) ExecuteRaw(command string) (string, error) {
	if !c.runtime.IsValid() {
		return "", errors.New("no valid runtime found")
	}
	result, err := c.runtime.ExecuteRaw(command)
	if err != nil {
		return "", fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return result, nil
}

// ShowMaps returns structured unique map files
func (c *client) ShowMaps() (models.Maps, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	maps, err := c.runtime.ShowMaps()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if len(maps) > 0 {
		return maps, nil
	}
	return nil, nil
}

// CreateMap creates a new map file with its entries
func (c *client) CreateMap(file io.Reader, header multipart.FileHeader) (*models.Map, error) {
	name, err := c.GetMapsPath(header.Filename)
	if err != nil {
		return nil, err
	}
	m, err := CreateMap(name, file)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return m, nil
}

func (c *client) GetMapsDir() (string, error) {
	if c.options.MapsDir == nil {
		return "", errors.New("maps dir not set")
	}
	return *c.options.MapsDir, nil
}

// GetMap returns one structured runtime map file
func (c *client) GetMap(name string) (*models.Map, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	m, err := c.runtime.GetMap(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return m, nil
}

// ClearMap removes all map entries from the map file. If forceDelete is true, deletes file from disk
func (c *client) ClearMap(name string, forceDelete bool) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if forceDelete {
		if err = os.Remove(name); err != nil {
			if os.IsNotExist(err) {
				return native_errors.ErrNotFound
			}
			return fmt.Errorf("%s %s", err.Error(), native_errors.ErrNotFound.Error())
		}
	}

	if err = c.runtime.ClearMap(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// ClearMapVersioned removes all map entries from the map file. If forceDelete is true, deletes file from disk
func (c *client) ClearMapVersioned(name, version string, forceDelete bool) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return err
	}
	if forceDelete {
		if err = os.Remove(name); err != nil {
			if os.IsNotExist(err) {
				return native_errors.ErrNotFound
			}
			return fmt.Errorf("%s %s", err.Error(), native_errors.ErrNotFound.Error())
		}
	}

	if err = c.runtime.ClearMapVersioned(name, version); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// ShowMapEntries list all map entries by map file name
func (c *client) ShowMapEntries(name string) (models.MapEntries, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	entries, err := c.runtime.ShowMapEntries(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if entries == nil { // https://github.com/haproxytech/dataplaneapi/issues/234, return an empty list, not nil
		entries = models.MapEntries{}
	}
	return entries, nil
}

// ShowMapEntriesVersioned list all map entries by map file name
func (c *client) ShowMapEntriesVersioned(name, version string) (models.MapEntries, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	entries, err := c.runtime.ShowMapEntriesVersioned(name, version)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if entries == nil {
		entries = models.MapEntries{}
	}
	return entries, nil
}

// AddMapPayload adds multiple entries to the map file
func (c *client) AddMapPayload(name, payload string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if len(payload) > maxBufSize {
		return fmt.Errorf("payload exceeds max buffer size of %dB", maxBufSize)
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if err = c.runtime.AddMapPayload(name, payload); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

func parseMapPayload(entries models.MapEntries, maxBufSize int) (bool, []string) {
	data := ""
	var payload []string
	var exceededSize bool
	for _, d := range entries {
		kv := d.Key + " " + d.Value + "\n"
		if data != "" && len(data)+len(kv) > maxBufSize {
			exceededSize = true
			payload = append(payload, data)
			data = ""
		}
		data += kv
		if len(data) >= maxBufSize {
			if len(data) > maxBufSize {
				exceededSize = true
			}
			payload = append(payload, data)
			data = ""
		}
	}
	if data != "" {
		payload = append(payload, data)
	}
	return exceededSize, payload
}

// AddMapPayloadVersioned adds multiple entries to the map file atomically (using `prepare`, `add` and `commit` commands)
// if HAProxy version is 2.4 or higher. Otherwise performs `add map payload` command
func (c *client) AddMapPayloadVersioned(name string, entries models.MapEntries) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	canAtomicUpdate := false
	v := HAProxyVersion{Version: semver.MustParse("2.4")}
	if c.IsVersionBiggerOrEqual(&v) {
		canAtomicUpdate = true
	}
	exceededSize, payload := parseMapPayload(entries, maxBufSize)
	// No entries produces an empty payload; indexing it would panic, and
	// there is nothing to send to HAProxy anyway.
	if len(payload) == 0 {
		return nil
	}
	if canAtomicUpdate && exceededSize {
		var version string
		version, err = c.runtime.PrepareMap(name)
		if err != nil {
			return fmt.Errorf("%s %w", c.runtime.socketPath, err)
		}
		for i := range payload {
			err = c.runtime.AddMapPayloadVersioned(version, name, payload[i])
			if err != nil {
				return fmt.Errorf("%s %w", c.runtime.socketPath, err)
			}
		}
		err = c.runtime.CommitMap(version, name)
		if err != nil {
			return fmt.Errorf("%s %w", c.runtime.socketPath, err)
		}
	} else {
		err = c.runtime.AddMapPayload(name, payload[0])
		if err != nil {
			return fmt.Errorf("%s %w", c.runtime.socketPath, err)
		}
	}
	return nil
}

// ReplaceMapPayload atomically replaces all entries in a map using a prepared map version.
func (c *client) ReplaceMapPayload(name string, entries models.MapEntries) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	v := HAProxyVersion{Version: semver.MustParse("2.4")}
	if !c.IsVersionBiggerOrEqual(&v) {
		return fmt.Errorf("not supported for HAProxy versions lower than 2.4 %w", native_errors.ErrGeneral)
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	_, payload := parseMapPayload(entries, maxBufSize)
	version, err := c.runtime.PrepareMap(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if err = c.runtime.ClearMapVersioned(name, version); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	for i := range payload {
		if err = c.runtime.AddMapPayloadVersioned(version, name, payload[i]); err != nil {
			return fmt.Errorf("%s %w", c.runtime.socketPath, err)
		}
	}
	if err = c.runtime.CommitMap(version, name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// AddMapEntry adds an entry into the map file
func (c *client) AddMapEntry(name, key, value string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if err = c.runtime.AddMapEntry(name, key, value); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// AddMapEntry adds an entry into the map file
func (c *client) AddMapEntryVersioned(version, name, key, value string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if err = c.runtime.AddMapEntryVersioned(version, name, key, value); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

func (c *client) PrepareMap(name string) (string, error) {
	if !c.runtime.IsValid() {
		return "", errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return "", fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	version, err := c.runtime.PrepareMap(name)
	if err != nil {
		return "", fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return version, nil
}

func (c *client) CommitMap(version, name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if err = c.runtime.CommitMap(version, name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// GetMapEntry returns one map runtime setting
func (c *client) GetMapEntry(name, id string) (*models.MapEntry, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	m, err := c.runtime.GetMapEntry(name, id)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return m, nil
}

// SetMapEntry replace the value corresponding to each id in a map
func (c *client) SetMapEntry(name, id, value string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if err = c.runtime.SetMapEntry(name, id, value); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// DeleteMapEntry deletes all the map entries from the map by its id
func (c *client) DeleteMapEntry(name, id string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	name, err := c.GetMapsPath(name)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	if err = c.runtime.DeleteMapEntry(name, id); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

func (c *client) ParseMapEntries(output string) models.MapEntries {
	e := ParseMapEntries(output, false)
	return e
}

// ParseMapEntriesFromFile reads entries from file
func (c *client) ParseMapEntriesFromFile(inputFile io.Reader, hasID bool) models.MapEntries {
	return parseMapEntriesFromFile(inputFile, hasID)
}

// GetACLFile returns a the ACL file by its ID
func (c *client) GetACLFile(id string) (*models.ACLFile, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}

	files, err := c.runtime.GetACL("#" + id)
	if err != nil {
		err = fmt.Errorf("cannot retrieve ACL file for %s: %w", id, err)
	}

	return files, err
}

// GetACLFiles returns all the ACL files
func (c *client) GetACLFiles() (models.ACLFiles, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}

	files, err := c.runtime.ShowACLS()
	if err != nil {
		err = fmt.Errorf("cannot retrieve ACL files: %w", err)
	}

	return files, err
}

// GetACLFilesEntries returns all the files entries for the ACL file ID
func (c *client) GetACLFilesEntries(id string) (models.ACLFilesEntries, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}

	files, err := c.runtime.ShowACLFileEntries("#" + id)
	if err != nil {
		err = fmt.Errorf("cannot retrieve ACL files entries for %s: %w", id, err)
	}

	return files, err
}

// AddACLFileEntry adds the value for the specified ACL file entry based on its ID
func (c *client) AddACLFileEntry(id, value string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.AddACLFileEntry(id, value); err != nil {
		return fmt.Errorf("cannot add ACL files entry for %s: %w", id, err)
	}

	return nil
}

// GetACLFileEntry returns the specified file entry based on value and ACL file ID
func (c *client) GetACLFileEntry(id, value string) (*models.ACLFileEntry, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	fe, err := c.runtime.ShowACLFileEntries("#" + id)
	if err != nil {
		return nil, fmt.Errorf("cannot retrieve ACL file entries, cannot list available ACL files: %w", err)
	}

	for _, e := range fe {
		if e.ID == value {
			value = e.Value
			break
		}
	}

	fileEntry, err := c.runtime.GetACLFileEntry(id, value)
	if err != nil {
		err = fmt.Errorf("cannot retrieve ACL file entry for %s: %w", id, err)
	}

	return fileEntry, err
}

// DeleteACLFileEntry deletes the value for the specified ACL file entry based on its ID
func (c *client) DeleteACLFileEntry(id, value string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.DeleteACLFileEntry(id, value); err != nil {
		return fmt.Errorf("cannot delete ACL files entry for %s: %w", id, err)
	}

	return nil
}

// AddACLAtomic adds multiple entries to the ACL file atomically (using `prepare`, `add` and `commit` commands)
// if HAProxy version is 2.4 or higher.
func (c *client) AddACLAtomic(aclID string, entries models.ACLFilesEntries) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	v := HAProxyVersion{Version: semver.MustParse("2.4")}
	if !c.IsVersionBiggerOrEqual(&v) {
		return fmt.Errorf("not supported for HAProxy versions lower than 2.4 %w", native_errors.ErrGeneral)
	}
	version, err := c.runtime.PrepareACL(aclID)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	for _, e := range entries {
		err = c.runtime.AddACLVersioned(version, aclID, e.Value)
		if err != nil {
			return fmt.Errorf("%s %w", c.runtime.socketPath, err)
		}
	}
	err = c.runtime.CommitACL(version, aclID)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

func (c *client) PrepareACL(name string) (string, error) {
	if !c.runtime.IsValid() {
		return "", errors.New("no valid runtime found")
	}
	version, err := c.runtime.PrepareACL(name)
	if err != nil {
		return "", fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return version, nil
}

func (c *client) AddACLVersioned(version, aclID, value string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	err := c.runtime.AddACLVersioned(version, aclID, value)
	if err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

func (c *client) CommitACL(version, name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.CommitACL(version, name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

func (c *client) SocketPath() string {
	return c.runtime.socketPath
}

func (c *client) IsStatsSocket() bool {
	return !c.runtime.masterWorkerMode
}

func (c *client) NewCertEntry(filename string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.NewCertificate(filename); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

func (c *client) SetCertEntry(filename string, payload string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetCertificate(filename, payload); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

func (c *client) CommitCertEntry(filename string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.CommitCertificate(filename); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

func (c *client) AbortCertEntry(filename string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.AbortCertificate(filename); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

func (c *client) AddCrtListEntry(crtList string, entry models.SslCrtListEntry) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}

	if err := c.runtime.AddCrtListEntry(crtList, entry); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

func (c *client) DeleteCrtListEntry(crtList, filename string, lineNumber *int64) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}

	if err := c.runtime.DeleteCrtListEntry(crtList, filename, lineNumber); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

func (c *client) DeleteCertEntry(filename string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}

	if err := c.runtime.DeleteCertificate(filename); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}

	return nil
}

// ShowCAFiles returns CA files description from runtime
func (c *client) ShowCAFiles() (models.SslCaFiles, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCaFile, err := c.runtime.ShowCAFiles()
	if err != nil {
		return nil, fmt.Errorf("cannot retrieve SSL CA files: %w", err)
	}
	return sslCaFile, nil
}

// GetCAFile returns one structured runtime CA file
func (c *client) GetCAFile(name string) (*models.SslCaFile, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCaFile, err := c.runtime.GetCAFile(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslCaFile, nil
}

// ShowCAFile returns one CA runtime file
func (c *client) ShowCAFile(name string, index *int64) (*models.SslCertificate, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCertEntry, err := c.runtime.ShowCAFile(name, index)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslCertEntry, nil
}

// NewCAFile creates a new empty CA file
func (c *client) NewCAFile(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.NewCAFile(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetCAFile sets a certificate payload to a CA file
func (c *client) SetCAFile(name, payload string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetCAFile(name, payload); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// CommitCAFile commits a CA file
func (c *client) CommitCAFile(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.CommitCAFile(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// AbortCAFile aborts and destroys a CA file update transaction
func (c *client) AbortCAFile(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.AbortCAFile(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// AddCAFileEntry adds an entry into the CA file
func (c *client) AddCAFileEntry(name, payload string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.AddCAFileEntry(name, payload); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// DeleteCAFile deletes a CA file
func (c *client) DeleteCAFile(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.DeleteCAFile(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// ShowCerts returns cert files description from runtime
func (c *client) ShowCerts() (models.SslCertificates, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCertificates, err := c.runtime.ShowCerts()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslCertificates, nil
}

// GetCert returns one certificate file
func (c *client) GetCert(name string) (*models.SslCertificate, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCertificate, err := c.runtime.GetCert(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslCertificate, nil
}

// ShowCertEntry returns a structured certificate
func (c *client) ShowCertificate(name string) (*models.SslCertificate, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	cert, err := c.runtime.ShowCertificate(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return cert, nil
}

// DumpCertificate returns the contents of a certificate as a PEM file
func (c *client) DumpCertificate(name string) (string, error) {
	if !c.runtime.IsValid() {
		return "", errors.New("no valid runtime found")
	}
	pem, err := c.runtime.DumpCertificate(name)
	if err != nil {
		return "", fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return pem, nil
}

// ShowCrlFiles returns Crl files description from runtime
func (c *client) ShowCrlFiles() (models.SslCrls, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCrlFiles, err := c.runtime.ShowCrlFiles()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslCrlFiles, nil
}

// GetCrlFile returns one structured runtime Crl file
func (c *client) GetCrlFile(name string) (*models.SslCrl, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCrlFile, err := c.runtime.GetCrlFile(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslCrlFile, nil
}

// ShowCrlFile returns one Crl runtime file
func (c *client) ShowCrlFile(name string, index *int64) (*models.SslCrlEntries, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	entries, err := c.runtime.ShowCrlFile(name, index)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return entries, nil
}

// NewCrlFile creates a Crl file into the Crt-list file
func (c *client) NewCrlFile(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.NewCrlFile(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetCrlFile sets a payload to a Crl file
func (c *client) SetCrlFile(name string, payload string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetCrlFile(name, payload); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// CommitCrlFile commits a Crl file
func (c *client) CommitCrlFile(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.CommitCrlFile(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// AbortCrlFile aborts and destroys a Crl file update transaction
func (c *client) AbortCrlFile(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.AbortCrlFile(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// DeleteCrlFile deletes a cert entry
func (c *client) DeleteCrlFile(name string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.DeleteCrlFile(name); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// ShowCrtLists returns CrtList files description from runtime
func (c *client) ShowCrtLists() (models.SslCrtLists, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCrtLists, err := c.runtime.ShowCrtLists()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslCrtLists, nil
}

// GetCrtList returns one structured runtime CrtList file
func (c *client) GetCrtList(name string) (*models.SslCrtList, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCrtList, err := c.runtime.GetCrtList(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslCrtList, nil
}

// ShowCrtListEntries returns one CrtList runtime entries
func (c *client) ShowCrtListEntries(name string) (models.SslCrtListEntries, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslCrtListEntries, err := c.runtime.ShowCrtListEntries(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslCrtListEntries, nil
}

// ShowOcspResponses returns the IDs of the ocsp responses as well as the corresponding frontend
// certificate's path, the issuer's name and key hash and the serial number of
// the certificate for which the OCSP response was built
func (c *client) ShowOcspResponses() ([]*models.SslCertificateID, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslOcspResponses, err := c.runtime.ShowOcspResponses()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslOcspResponses, nil
}

// ShowOcspResponse returns the contents of the corresponding OCSP response
func (c *client) ShowOcspResponse(idOrPath string, ofmt ...OcspResponseFmt) (*models.SslOcspResponse, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslOcspResponse, err := c.runtime.ShowOcspResponse(idOrPath, ofmt...)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslOcspResponse, nil
}

// ShowOcspUpdates displays the entries concerned by the OCSP update
func (c *client) ShowOcspUpdates() ([]*models.SslOcspUpdate, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslOcspUpdates, err := c.runtime.ShowOcspUpdates()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslOcspUpdates, nil
}

// SetOcspResponse update an OCSP Response for a certificate using a payload
func (c *client) SetOcspResponse(payload string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetOcspResponse(payload); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// UpdateOcspResponse creates an OCSP request for the specified certFile and send it to the OCSP Responder
// whose URI is specified in the AIA field of the certificate
func (c *client) UpdateOcspResponse(name string) (*models.SslOcspResponse, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslOcspResponse, err := c.runtime.UpdateOcspResponse(name)
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslOcspResponse, nil
}

// ShowSSLProviders shows the names of the providers loaded by OpenSSL during init
func (c *client) ShowSSLProviders() (*models.SslProviders, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	sslProviders, err := c.runtime.ShowSSLProviders()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return sslProviders, nil
}

// SetRateLimitSSLSessionGlobal sets the SSL session global rate limit
func (c *client) SetRateLimitSSLSessionGlobal(value uint64) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetRateLimitSSLSessionGlobal(value); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// AcmeRenew forces the immediate renewal of a certificate.
func (c *client) AcmeRenew(certificate string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.AcmeRenew(certificate); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// AcmeStatus returns the status of each certificate managed with ACME.
func (c *client) AcmeStatus() (models.AcmeStatus, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	status, err := c.runtime.AcmeStatus()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return status, nil
}

// ShowProfilingStatus returns the HAProxy profiling status.
func (c *client) ShowProfilingStatus() (*models.Profiling, error) {
	if !c.runtime.IsValid() {
		return nil, errors.New("no valid runtime found")
	}
	profiling, err := c.runtime.ShowProfilingStatus()
	if err != nil {
		return nil, fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return profiling, nil
}

// ShowProfilingTasks returns the raw output of "show profiling tasks".
func (c *client) ShowProfilingTasks(opts ProfilingDumpOptions) (string, error) {
	if !c.runtime.IsValid() {
		return "", errors.New("no valid runtime found")
	}
	dump, err := c.runtime.ShowProfilingTasks(opts)
	if err != nil {
		return "", fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return dump, nil
}

// ShowProfilingMemory returns the raw output of "show profiling memory".
func (c *client) ShowProfilingMemory(opts ProfilingDumpOptions) (string, error) {
	if !c.runtime.IsValid() {
		return "", errors.New("no valid runtime found")
	}
	dump, err := c.runtime.ShowProfilingMemory(opts)
	if err != nil {
		return "", fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return dump, nil
}

// SetProfilingTasks sets the per-task CPU profiling mode.
func (c *client) SetProfilingTasks(mode string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetProfilingTasks(mode); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetProfilingMemory sets the memory usage profiling mode.
func (c *client) SetProfilingMemory(mode string) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetProfilingMemory(mode); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}

// SetProfiling applies the profiling settings present in p.
func (c *client) SetProfiling(p *models.Profiling) error {
	if !c.runtime.IsValid() {
		return errors.New("no valid runtime found")
	}
	if err := c.runtime.SetProfiling(p); err != nil {
		return fmt.Errorf("%s %w", c.runtime.socketPath, err)
	}
	return nil
}
