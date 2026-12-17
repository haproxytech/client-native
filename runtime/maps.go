package runtime

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/renameio"

	native_errors "github.com/haproxytech/client-native/v5/errors"
	"github.com/haproxytech/client-native/v5/misc"
	"github.com/haproxytech/client-native/v5/models"
)

// ShowMaps returns map files description from runtime
func (s *SingleRuntime) ShowMaps() (models.Maps, error) {
	response, err := s.ExecuteWithResponse("show map")
	if err != nil {
		return nil, fmt.Errorf("%s %w", err.Error(), native_errors.ErrNotFound)
	}
	return s.parseMaps(response), nil
}

// CreateMap creates a new map file with its entries. Returns an error if file already exists
func CreateMap(name string, file io.Reader) (*models.Map, error) {
	ext := filepath.Ext(name) //nolint:ifshort
	if ext != ".map" {
		return nil, fmt.Errorf("provided file with %s extension, but supported .map %w", ext, native_errors.ErrGeneral)
	}

	if _, err := os.Stat(name); err == nil {
		return nil, fmt.Errorf("file %s %w. You should delete an existing file first", name, native_errors.ErrAlreadyExists)
	}

	var buf bytes.Buffer
	_, err := io.Copy(&buf, file)
	if err != nil {
		return nil, err
	}
	err = renameio.WriteFile(name, buf.Bytes(), 0o644)
	if err != nil {
		return nil, err
	}

	return &models.Map{File: name}, nil
}

// parseMaps parses output from `show map` command and return array of map files
// First line in output represents format and is ignored
// Sample output format:
// # id (file) description
// -1 (/etc/haproxy/maps/hosts.map) pattern loaded from file '/etc/haproxy/maps/hosts.map' used by map at file '/etc/haproxy/haproxy.cfg' line 26
func (s *SingleRuntime) parseMaps(output string) models.Maps {
	if output == "" {
		return nil
	}
	maps := models.Maps{}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		m := s.parseMap(line)
		if m != nil {
			maps = append(maps, m)
		}
	}
	return maps
}

// parseMap parses one line from map files array and return it structured
func (s *SingleRuntime) parseMap(line string) *models.Map {
	if line == "" || strings.HasPrefix(strings.TrimSpace(line), "# id") {
		return nil
	}

	parts := strings.Fields(line)
	if len(parts) < 3 {
		return nil
	}

	m := &models.Map{
		ID:          parts[0],
		File:        strings.TrimSuffix(strings.TrimPrefix(parts[1], "("), ")"),
		Description: strings.Join(parts[2:], " "),
	}

	return m
}

// GetMap returns one structured runtime map file
func (s *SingleRuntime) GetMap(name string) (*models.Map, error) {
	maps, err := s.ShowMaps()
	if err != nil {
		return nil, err
	}

	for _, m := range maps {
		if m.File == name {
			return m, nil
		}
	}
	return nil, fmt.Errorf("%s %w", name, native_errors.ErrNotFound)
}

// ClearMap removes all map entries from the map file.
func (s *SingleRuntime) ClearMap(name string) error {
	cmd := fmt.Sprintf("clear map %s", name)
	if err := s.Execute(cmd); err != nil {
		return fmt.Errorf("%s %w", err.Error(), native_errors.ErrNotFound)
	}
	return nil
}

// ClearMapVersioned removes all map entries from the map file.
func (s *SingleRuntime) ClearMapVersioned(name, version string) error {
	cmd := fmt.Sprintf("clear map @%s %s", version, name)
	if err := s.Execute(cmd); err != nil {
		return fmt.Errorf("%s %w", err.Error(), native_errors.ErrNotFound)
	}
	return nil
}

// ShowMapEntries returns one map runtime entries
func (s *SingleRuntime) ShowMapEntries(name string) (models.MapEntries, error) {
	cmd := fmt.Sprintf("show map %s", name)
	response, err := s.ExecuteWithResponse(cmd)
	if err != nil {
		return nil, fmt.Errorf("%s %w", err.Error(), native_errors.ErrNotFound)
	}
	return ParseMapEntries(response, true), nil
}

// ShowMapEntriesVersioned returns one map runtime entries
func (s *SingleRuntime) ShowMapEntriesVersioned(name, version string) (models.MapEntries, error) {
	cmd := fmt.Sprintf("show map @%s %s", version, name)
	response, err := s.ExecuteWithResponse(cmd)
	if err != nil {
		return nil, fmt.Errorf("%s %w", err.Error(), native_errors.ErrNotFound)
	}
	return ParseMapEntries(response, true), nil
}

// ParseMapEntries parses array of entries in one map file
// One line sample entry:
// ID			  Key                Value
// 0x55d155c6fbf0 static.example.com be_static
func ParseMapEntries(output string, hasID bool) models.MapEntries {
	if output == "" {
		return nil
	}
	me := models.MapEntries{}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		e := parseMapEntry(line, hasID)
		if e != nil {
			me = append(me, e)
		}
	}
	return me
}

// parseMapEntry parses one entry in one map file/runtime and returns it
// structured. HAProxy splits the line into a key and the rest of the line, so
// everything after the first word is the value: it may be empty (a key-only
// line is a valid entry with an empty value) and it may contain any number of
// spaces or tabs, which must be preserved verbatim.
func parseMapEntry(line string, hasID bool) *models.MapEntry {
	line = strings.TrimSpace(line)
	if line == "" || strings.HasPrefix(line, "#") {
		return nil
	}

	m := &models.MapEntry{}
	if hasID {
		i := strings.IndexAny(line, " \t")
		if i < 0 {
			return nil
		}
		m.ID, line = line[:i], strings.TrimLeft(line[i:], " \t")
	}
	if line == "" {
		return nil
	}

	m.Key = line
	if i := strings.IndexAny(line, " \t"); i >= 0 {
		m.Key, m.Value = line[:i], strings.TrimLeft(line[i:], " \t")
	}

	return m
}

func parseMapEntriesFromFile(inputFile io.Reader, hasID bool) models.MapEntries {
	me := models.MapEntries{}

	scanner := misc.NewLineScanner(inputFile)
	for scanner.Scan() {
		e := parseMapEntry(scanner.Text(), hasID)
		if e != nil {
			me = append(me, e)
		}
	}
	return me
}

// runtimeArgEscaper escapes the characters the HAProxy runtime CLI treats
// specially. The CLI splits arguments on unescaped spaces and tabs and only
// understands backslash escapes (there is no quoting), and it strips the
// backslash again before handing the argument to the command, so any character
// may be escaped. '<' is escaped as well: a last word starting with "<<"
// switches the CLI into payload (heredoc) mode, so a value such as "a <<" would
// otherwise make HAProxy wait for a payload that never comes and the command
// would be dropped at timeout while looking successful.
var runtimeArgEscaper = strings.NewReplacer( //nolint:gochecknoglobals // immutable, allocation-free replacer
	`\`, `\\`,
	" ", `\ `,
	"\t", "\\\t",
	"<", `\<`,
)

// escapeRuntimeArg escapes an argument so that HAProxy's runtime CLI consumes it
// as a single token. Newlines terminate the command and cannot be represented
// inside one argument, so they are rejected as a client error: without
// native_errors.ErrGeneral the caller cannot tell bad input from a broken
// runtime socket and the API answers 500 instead of 400.
func escapeRuntimeArg(arg string) (string, error) {
	if strings.ContainsAny(arg, "\r\n") {
		return "", fmt.Errorf("%w: %w", ErrRuntimeInvalidChar, native_errors.ErrGeneral)
	}
	return runtimeArgEscaper.Replace(arg), nil
}

// AddMapEntry adds an entry into the map file
func (s *SingleRuntime) AddMapEntry(name, key, value string) error {
	m, _ := s.GetMapEntry(name, key)
	if m != nil {
		return fmt.Errorf("%w", native_errors.ErrAlreadyExists)
	}
	eKey, err := escapeRuntimeArg(key)
	if err != nil {
		return err
	}
	eValue, err := escapeRuntimeArg(value)
	if err != nil {
		return err
	}
	cmd := fmt.Sprintf("add map %s %s %s", name, eKey, eValue)
	if err := s.Execute(cmd); err != nil {
		return fmt.Errorf("%s %w", err.Error(), native_errors.ErrGeneral)
	}
	return nil
}

// AddMapEntryVersioned adds an entry into the map file
func (s *SingleRuntime) AddMapEntryVersioned(version, name, key, value string) error {
	m, _ := s.GetMapEntry(name, key)
	if m != nil {
		return fmt.Errorf("%w", native_errors.ErrAlreadyExists)
	}
	eKey, err := escapeRuntimeArg(key)
	if err != nil {
		return err
	}
	eValue, err := escapeRuntimeArg(value)
	if err != nil {
		return err
	}
	cmd := fmt.Sprintf("add map @%s %s %s %s", version, name, eKey, eValue)
	if err := s.Execute(cmd); err != nil {
		return fmt.Errorf("%s %w", err.Error(), native_errors.ErrGeneral)
	}
	return nil
}

// AddMapPayload adds multiple entries to the map file
// payload param is a multi-line string where each line is a key/value pair
func (s *SingleRuntime) AddMapPayload(name, payload string) error {
	prefix := "<<\n"
	if len(payload) < len(prefix) || payload[0:len(prefix)] != prefix {
		payload = "<<\n" + terminateHeredocPayload(payload) + "\n"
	}
	cmd := fmt.Sprintf("add map %s %s", name, payload)
	if err := s.Execute(cmd); err != nil {
		return fmt.Errorf("%s %w", err.Error(), native_errors.ErrGeneral)
	}
	return nil
}

func (s *SingleRuntime) PrepareMap(name string) (version string, err error) {
	cmd := fmt.Sprintf("prepare map %s", name)
	response, err := s.ExecuteWithResponse(cmd)
	if err != nil {
		return "", fmt.Errorf("%s %w", err.Error(), native_errors.ErrGeneral)
	}
	parts := strings.Split(response, ":")
	if len(parts) < 3 {
		return "", fmt.Errorf("%s %w", err.Error(), native_errors.ErrGeneral)
	}
	version = strings.TrimSpace(parts[2])
	if _, err = strconv.ParseInt(version, 10, 64); err == nil {
		return version, nil
	}
	return "", fmt.Errorf("%s %w", err.Error(), native_errors.ErrGeneral)
}

func (s *SingleRuntime) AddMapPayloadVersioned(version, name, payload string) error {
	prefix := "<<\n"
	if len(payload) < len(prefix) || payload[0:len(prefix)] != prefix {
		payload = "<<\n" + terminateHeredocPayload(payload) + "\n"
	}
	cmd := fmt.Sprintf("add map @%s %s %s", version, name, payload)
	if err := s.Execute(cmd); err != nil {
		return fmt.Errorf("%s %w", err.Error(), native_errors.ErrGeneral)
	}
	return nil
}

func (s *SingleRuntime) CommitMap(version, name string) error {
	cmd := fmt.Sprintf("commit map @%s %s", version, name)
	if err := s.Execute(cmd); err != nil {
		return fmt.Errorf("%s %w", err.Error(), native_errors.ErrGeneral)
	}
	return nil
}

// GetMapEntry returns one map runtime setting
func (s *SingleRuntime) GetMapEntry(name, id string) (*models.MapEntry, error) {
	eKey, err := escapeRuntimeArg(id)
	if err != nil {
		return nil, err
	}
	cmd := fmt.Sprintf("get map %s %s", name, eKey)
	response, err := s.ExecuteWithResponse(cmd)
	if err != nil {
		return nil, fmt.Errorf("%s %w", err.Error(), native_errors.ErrNotFound)
	}

	m, ok := parseMapEntryResponse(response)
	// safe guard m.Key != id:
	// when id doesn't exist in runtime maps,
	// but any existing key is substring of id
	// get map command returns wrong result(BUG in HAProxy)
	// so we need to check it
	if !ok || m.Key != id {
		return nil, fmt.Errorf("%s %w", id, native_errors.ErrNotFound)
	}
	return m, nil
}

// parseMapEntryResponse extracts the key and value from HAProxy's `get map`
// reply, which looks like:
//
//	type=str, case=sensitive, found=yes, idx=list, key="k2", value="hello, world", type="str"
//
// Both fields are quoted but not escaped, and they may contain ',' and '=', so
// they are delimited by the surrounding labels rather than split on those
// characters. The value runs up to the last `", type="` label so that quotes
// inside it survive. A key added without a value reports `value=none`, and an
// entry without a matched value reports nothing after `found=no`.
func parseMapEntryResponse(response string) (*models.MapEntry, bool) {
	_, rest, ok := strings.Cut(response, `key="`)
	if !ok {
		return nil, false
	}

	key, rest, ok := strings.Cut(rest, `", value="`)
	if !ok {
		// `add map <file> <key>` without a value: `key="k", value=none`
		key, _, ok = strings.Cut(rest, `"`)
		if !ok {
			return nil, false
		}
		return &models.MapEntry{Key: key}, true
	}

	value := rest
	if i := strings.LastIndex(rest, `", type="`); i >= 0 {
		value = rest[:i]
	} else if i := strings.LastIndex(rest, `"`); i >= 0 {
		value = rest[:i]
	}
	return &models.MapEntry{Key: key, Value: value}, true
}

// SetMapEntry replaces the value corresponding to each id in a map
func (s *SingleRuntime) SetMapEntry(name, id, value string) error {
	eKey, err := escapeRuntimeArg(id)
	if err != nil {
		return err
	}
	eValue, err := escapeRuntimeArg(value)
	if err != nil {
		return err
	}
	cmd := fmt.Sprintf("set map %s %s %s", name, eKey, eValue)
	if err := s.Execute(cmd); err != nil {
		return fmt.Errorf("%s %w", err.Error(), native_errors.ErrNotFound)
	}
	return nil
}

// DeleteMapEntry deletes all the map entries from the map by its id
func (s *SingleRuntime) DeleteMapEntry(name, id string) error {
	eKey, err := escapeRuntimeArg(id)
	if err != nil {
		return err
	}
	cmd := fmt.Sprintf("del map %s %s", name, eKey)
	if err := s.Execute(cmd); err != nil {
		return fmt.Errorf("%s %w", err.Error(), native_errors.ErrNotFound)
	}
	return nil
}
