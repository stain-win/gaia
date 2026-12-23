package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"gopkg.in/yaml.v3"
)

// This file is the reading and the single-key writing of the config file
// behind the TUI's Settings screen. Save writes a whole Config, which is right
// for creating a file but wrong for changing one: it would bake environment
// overrides and defaults into it and drop the operator's comments.
// SetFileValue changes one value and leaves every other byte alone.

// ErrNoConfigFile means there is no config file to change. SetFileValue never
// creates one: the daemon may run as another user, and a new file owned by the
// person editing would stop it from starting.
var ErrNoConfigFile = errors.New("there is no config file yet")

// Snapshot is one reading of the configuration: the resolved values, the file
// they came from and which layer set each key.
type Snapshot struct {
	Config *Config
	// Path is the absolute path of the config file, whether or not it exists.
	Path string
	// FileExists reports whether the config file was there to read.
	FileExists bool

	sources map[string]PathSource
}

// Source returns the layer that set the dotted key: SourceDefault,
// SourceConfigFile or SourceEnv. Lists of objects and unknown keys report
// SourceDefault unless the file holds them.
func (s *Snapshot) Source(key string) PathSource {
	if src, ok := s.sources[key]; ok {
		return src
	}
	return SourceDefault
}

// LoadSnapshot resolves the configuration as Load does and records where each
// value came from. An empty path means the platform default location.
func LoadSnapshot(path string) (*Snapshot, error) {
	cfg, prov, err := LoadWithProvenance(path)
	if err != nil {
		return nil, err
	}
	snap := &Snapshot{Config: cfg, Path: prov.ConfigFilePath, sources: map[string]PathSource{}}
	if abs, err := filepath.Abs(snap.Path); err == nil {
		snap.Path = abs
	}

	entries, err := schemaFor(reflect.TypeOf(Config{}), "")
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(snap.Path)
	switch {
	case err == nil:
		snap.FileExists = true
		if err := snap.markFileKeys(data, entries); err != nil {
			return nil, fmt.Errorf("failed to read config file '%s': %w", snap.Path, err)
		}
	case !errors.Is(err, os.ErrNotExist):
		return nil, fmt.Errorf("failed to read config file '%s': %w", snap.Path, err)
	}

	// The loader itself says which keys the environment sets: applied to an
	// empty Config, it leaves a value only where a variable was read.
	var env Config
	loadConfigFromEnv(&env, nil)
	for _, e := range entries {
		if e.Env != "" && !reflect.ValueOf(env).FieldByIndex(e.index).IsZero() {
			snap.sources[e.Key] = SourceEnv
		}
	}
	return snap, nil
}

// markFileKeys records the keys that data, the content of the config file,
// sets, in the current format or in the legacy flat one.
func (s *Snapshot) markFileKeys(data []byte, entries []schemaEntry) error {
	root, err := rootMapping(data)
	if err != nil || root == nil {
		return err
	}
	has := func(key string) bool {
		node := root
		for _, seg := range strings.Split(key, ".") {
			if _, node = child(node, seg); node == nil {
				return false
			}
		}
		return node.Tag != "!!null"
	}
	for _, e := range entries {
		if e.index != nil && has(e.Key) {
			s.sources[e.Key] = SourceConfigFile
		}
	}

	// Legacy keys count only under the condition applyConfigData puts on them.
	nested := NewDefaultConfig()
	if err := yaml.Unmarshal(data, nested); err != nil {
		return err
	}
	if addr := nested.Daemon.ListenAddr; addr == "" || addr == NewDefaultConfig().Daemon.ListenAddr {
		for _, l := range LegacyKeys() {
			if l.Current != "" && has(l.Legacy) {
				s.sources[l.Current] = SourceConfigFile
			}
		}
	}
	return nil
}

// SetFileValue changes one scalar key of the config file at path and nothing
// else: comments, order, other values, the file's mode and its owner stay as
// they are. value must have the Go type of the field.
//
// The edited text is read back before it is written. Unless it means exactly
// the old configuration with that one key changed, nothing is written and an
// error says so, which is what happens with layouts this cannot edit (a value
// spread over lines, an alias, a legacy key that would win over the new one).
func SetFileValue(path, key string, value any) error {
	entries, err := schemaFor(reflect.TypeOf(Config{}), "")
	if err != nil {
		return err
	}
	var field *schemaEntry
	for i := range entries {
		if entries[i].Key == key && entries[i].index != nil {
			field = &entries[i]
		}
	}
	if field == nil {
		return fmt.Errorf("unknown configuration key %q", key)
	}
	if got := reflect.TypeOf(value); got == nil || got.String() != field.GoType {
		return fmt.Errorf("%s takes a %s, not %v", key, field.GoType, got)
	}
	text, err := scalarText(value)
	if err != nil {
		return fmt.Errorf("%s: %w", key, err)
	}

	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w at %s", ErrNoConfigFile, path)
	}
	if err != nil {
		return fmt.Errorf("failed to read config file: %w", err)
	}

	want := NewDefaultConfig()
	if err := applyConfigData(data, want, nil); err != nil {
		return fmt.Errorf("failed to read config file '%s': %w", path, err)
	}
	reflect.ValueOf(want).Elem().FieldByIndex(field.index).Set(reflect.ValueOf(value))

	edited, err := spliceScalar(data, strings.Split(key, "."), text)
	if err == nil {
		got := NewDefaultConfig()
		if err = applyConfigData(edited, got, nil); err == nil && !reflect.DeepEqual(got, want) {
			err = errors.New("the change would not take effect or would touch another setting")
		}
	}
	if err != nil {
		return fmt.Errorf("cannot change %s in %s, edit the file by hand: %w", key, path, err)
	}
	return overwrite(path, data, edited)
}

// scalarText renders value as a one-line YAML scalar.
func scalarText(value any) (string, error) {
	out, err := yaml.Marshal(value)
	if err != nil {
		return "", err
	}
	text := strings.TrimRight(string(out), "\n")
	if text == "" || strings.Contains(text, "\n") {
		return "", errors.New("the value does not fit on one line")
	}
	return text, nil
}

// rootMapping parses data and returns its top-level mapping, or nil when the
// document is empty.
func rootMapping(data []byte) (*yaml.Node, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if len(doc.Content) == 0 || doc.Content[0].Tag == "!!null" {
		return nil, nil
	}
	if doc.Content[0].Kind != yaml.MappingNode {
		return nil, errors.New("the top level of the file is not a mapping")
	}
	return doc.Content[0], nil
}

// child returns the key and value nodes of name in mapping m, or nil.
func child(m *yaml.Node, name string) (key, value *yaml.Node) {
	if m == nil || m.Kind != yaml.MappingNode {
		return nil, nil
	}
	for i := 0; i+1 < len(m.Content); i += 2 {
		if m.Content[i].Value == name {
			return m.Content[i], m.Content[i+1]
		}
	}
	return nil, nil
}

// spliceScalar returns data with the value at path replaced by text, or with
// the key added when the file does not have it: under its section, or in a new
// section at the end. It only understands the plain block layout config files
// are written in; the caller checks the result.
func spliceScalar(data []byte, path []string, text string) ([]byte, error) {
	root, err := rootMapping(data)
	if err != nil {
		return nil, err
	}
	eol := "\n"
	if strings.Contains(string(data), "\r\n") {
		eol = "\r\n"
	}
	lines := strings.SplitAfter(string(data), "\n")

	node, indent := root, 0
	var section *yaml.Node // key node of the section being searched
	for i, seg := range path {
		if node != nil && node.Kind == yaml.MappingNode && len(node.Content) > 0 {
			if node.Style&yaml.FlowStyle != 0 {
				return nil, errors.New("the section is written on one line")
			}
			indent = node.Content[0].Column - 1
		}
		key, value := child(node, seg)
		if key == nil {
			// Add the rest of the path here.
			added := newKeyLines(path[i:], text, indent, eol)
			if section == nil {
				return appendLines(lines, added, eol), nil
			}
			return insertAfter(lines, section.Line, added, eol)
		}
		if i == len(path)-1 {
			return replaceValue(lines, value, text)
		}
		if value.Tag == "!!null" {
			value = nil
		} else if value.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("%s is not a section", seg)
		}
		section, node, indent = key, value, indent+2
	}
	return nil, errors.New("no key given")
}

// newKeyLines renders the lines that add path with the value text, indented by
// indent cells.
func newKeyLines(path []string, text string, indent int, eol string) string {
	var b strings.Builder
	for i, seg := range path {
		b.WriteString(strings.Repeat(" ", indent+2*i) + seg + ":")
		if i == len(path)-1 {
			b.WriteString(" " + text)
		}
		b.WriteString(eol)
	}
	return b.String()
}

// appendLines adds block at the end of the file.
func appendLines(lines []string, block, eol string) []byte {
	out := strings.Join(lines, "")
	if out != "" && !strings.HasSuffix(out, "\n") {
		out += eol
	}
	return []byte(out + block)
}

// insertAfter adds block below the 1-based line.
func insertAfter(lines []string, line int, block, eol string) ([]byte, error) {
	if line < 1 || line > len(lines) {
		return nil, errors.New("the section could not be located")
	}
	head := strings.Join(lines[:line], "")
	if !strings.HasSuffix(head, "\n") {
		head += eol
	}
	return []byte(head + block + strings.Join(lines[line:], "")), nil
}

// replaceValue swaps the scalar at node for text. The scalar must be written
// on one line as YAML reads it, bare or in simple quotes.
func replaceValue(lines []string, node *yaml.Node, text string) ([]byte, error) {
	if node.Kind != yaml.ScalarNode || node.Line < 1 || node.Line > len(lines) {
		return nil, errors.New("the value is not a plain one")
	}
	raw := node.Value
	switch node.Style {
	case 0:
	case yaml.DoubleQuotedStyle:
		raw = `"` + raw + `"`
	case yaml.SingleQuotedStyle:
		raw = `'` + raw + `'`
	default:
		return nil, errors.New("the value is not a plain one")
	}

	// The parser counts columns in characters, not bytes.
	line := []rune(lines[node.Line-1])
	start := node.Column - 1
	if raw == "" || start < 0 || start > len(line) || !strings.HasPrefix(string(line[start:]), raw) {
		return nil, errors.New("the value is not a plain one")
	}
	rest := strings.TrimPrefix(string(line[start:]), raw)
	lines[node.Line-1] = string(line[:start]) + text + rest
	return []byte(strings.Join(lines, "")), nil
}

// overwrite replaces the content of an existing file in place, so its owner,
// mode and any link or bind mount to it survive; a daemon that runs as another
// user must still be able to read it. The file is not truncated first, and a
// write that fails puts the old content back.
func overwrite(path string, old, data []byte) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}
	defer func() {
		if cerr := f.Close(); err == nil && cerr != nil {
			err = fmt.Errorf("failed to write config file: %w", cerr)
		}
	}()

	put := func(content []byte) error {
		if _, err := f.WriteAt(content, 0); err != nil {
			return err
		}
		if err := f.Truncate(int64(len(content))); err != nil {
			return err
		}
		return f.Sync()
	}
	if err := put(data); err != nil {
		if rerr := put(old); rerr != nil {
			return fmt.Errorf("failed to write config file '%s' (%w), and the old content could not be put back: %w", path, err, rerr)
		}
		return fmt.Errorf("failed to write config file, the old content was kept: %w", err)
	}
	return nil
}
