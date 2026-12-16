package config

import (
	"fmt"
	"path"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// This file makes the config package describe itself. Schema reads the doc,
// env, flag, defaults and sensitive struct tags on the types in config.go, so
// the generated config reference is derived from the code rather than typed by
// hand, and DefaultPathsFor exposes the per-OS defaults as pure data. It must
// not import os, runtime or path/filepath: a test enforces that, so the
// reference can be generated for any operating system from any host.

// FieldDoc describes one configuration key.
type FieldDoc struct {
	// Key is the dotted YAML path, for example daemon.listen_addr or
	// audit.backends[].options.headers (the [] marks a list element).
	Key string
	// GoType is the Go type of the field, for example time.Duration.
	GoType string
	// Type is a reader-facing name: string, integer, boolean, duration,
	// list of strings, list of objects or object.
	Type string
	// Default is the default value as it would appear in a config file. It is
	// empty for per-OS and sensitive fields, for sections, and for fields
	// inside list elements.
	Default string
	// Doc says what the key controls.
	Doc string
	// Env is the GAIA_* environment variable that overrides the key, if any.
	Env string
	// Flags lists the CLI flags that write the key, as "<command path> --<flag>".
	Flags []string
	// PerOS is true when the default depends on the operating system; see
	// DefaultPathsFor.
	PerOS bool
	// Sensitive is true when the value must never be rendered in documentation.
	Sensitive bool
}

// schemaEntry is a FieldDoc plus the reflect index path used to read the
// field's default from NewDefaultConfig. index is nil beneath a list element,
// where no default instance exists.
type schemaEntry struct {
	FieldDoc
	index []int
}

var durationType = reflect.TypeOf(time.Duration(0))

// Schema returns every YAML key Config accepts, sorted by key, read from the
// struct tags on the config types. It returns an error naming the Go field
// when a YAML-tagged field has no doc tag, so an undocumented key cannot
// reach the generated reference. Fields tagged yaml:"-" never appear.
func Schema() ([]FieldDoc, error) {
	entries, err := schemaFor(reflect.TypeOf(Config{}), "")
	if err != nil {
		return nil, err
	}
	defaults := reflect.ValueOf(NewDefaultConfig()).Elem()
	docs := make([]FieldDoc, 0, len(entries))
	for _, e := range entries {
		d := e.FieldDoc
		isLeaf := d.Type != "object" && d.Type != "list of objects"
		if e.index != nil && isLeaf && !d.PerOS && !d.Sensitive {
			d.Default = renderDefault(defaults.FieldByIndex(e.index))
		}
		docs = append(docs, d)
	}
	return docs, nil
}

// schemaFor walks the struct type t (and the element structs of its slice
// fields) and returns one entry per YAML-tagged field, sorted by key. prefix is
// prepended to every key.
func schemaFor(t reflect.Type, prefix string) ([]schemaEntry, error) {
	entries, err := walkStruct(t, prefix, []int{})
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Key < entries[j].Key })
	return entries, nil
}

func walkStruct(t reflect.Type, prefix string, index []int) ([]schemaEntry, error) {
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("config: schema root %s is not a struct", t)
	}
	var out []schemaEntry
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		name := strings.Split(f.Tag.Get("yaml"), ",")[0]
		if name == "-" {
			continue
		}
		if name == "" {
			return nil, fmt.Errorf("config: field %s.%s has no yaml name", t.Name(), f.Name)
		}
		key := prefix + name

		doc := strings.TrimSpace(f.Tag.Get("doc"))
		if doc == "" {
			return nil, fmt.Errorf("config: field %s.%s (yaml key %q) has no doc tag", t.Name(), f.Name, key)
		}
		typeName, elem, err := classify(f.Type)
		if err != nil {
			return nil, fmt.Errorf("config: field %s.%s (yaml key %q): %w", t.Name(), f.Name, key, err)
		}

		entry := schemaEntry{FieldDoc: FieldDoc{
			Key:    key,
			GoType: f.Type.String(),
			Type:   typeName,
			Doc:    doc,
			Env:    f.Tag.Get("env"),
		}}
		if env := entry.Env; env != "" && !strings.HasPrefix(env, "GAIA_") {
			return nil, fmt.Errorf("config: field %s.%s: env tag %q must start with GAIA_", t.Name(), f.Name, env)
		}
		for _, fl := range strings.Split(f.Tag.Get("flag"), ",") {
			if fl = strings.TrimSpace(fl); fl != "" {
				entry.Flags = append(entry.Flags, fl)
			}
		}
		switch f.Tag.Get("defaults") {
		case "":
		case "per-os":
			entry.PerOS = true
		default:
			return nil, fmt.Errorf("config: field %s.%s: defaults tag %q is not recognised (only \"per-os\")", t.Name(), f.Name, f.Tag.Get("defaults"))
		}
		switch f.Tag.Get("sensitive") {
		case "":
		case "true":
			entry.Sensitive = true
		default:
			return nil, fmt.Errorf("config: field %s.%s: sensitive tag %q is not recognised (only \"true\")", t.Name(), f.Name, f.Tag.Get("sensitive"))
		}
		if index != nil {
			entry.index = append(append([]int{}, index...), i)
		}
		out = append(out, entry)

		switch typeName {
		case "object":
			children, err := walkStruct(f.Type, key+".", entry.index)
			if err != nil {
				return nil, err
			}
			out = append(out, children...)
		case "list of objects":
			// No default instance exists for list elements, hence the nil index.
			children, err := walkStruct(elem, key+"[].", nil)
			if err != nil {
				return nil, err
			}
			out = append(out, children...)
		}
	}
	return out, nil
}

// classify maps a Go field type to the reader-facing type name. elem is the
// element type for slices. An unsupported type is an error so that adding a
// field of a new kind forces a decision about how to document it.
func classify(t reflect.Type) (name string, elem reflect.Type, err error) {
	if t == durationType {
		return "duration", nil, nil
	}
	switch t.Kind() {
	case reflect.String:
		return "string", nil, nil
	case reflect.Bool:
		return "boolean", nil, nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return "integer", nil, nil
	case reflect.Struct:
		return "object", nil, nil
	case reflect.Slice:
		switch t.Elem().Kind() {
		case reflect.String:
			return "list of strings", t.Elem(), nil
		case reflect.Struct:
			return "list of objects", t.Elem(), nil
		}
	}
	return "", nil, fmt.Errorf("unsupported type %s", t)
}

// renderDefault formats a default value the way it would be written in a
// config file: durations through String, lists as a YAML flow list, the empty
// string as an empty value.
func renderDefault(v reflect.Value) string {
	if v.Type() == durationType {
		return time.Duration(v.Int()).String()
	}
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Slice:
		items := make([]string, v.Len())
		for i := range items {
			items[i] = v.Index(i).String()
		}
		return flowList(items)
	}
	return fmt.Sprint(v.Interface())
}

func flowList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	var n yaml.Node
	if err := n.Encode(items); err == nil {
		n.Style = yaml.FlowStyle
		if out, err := yaml.Marshal(&n); err == nil {
			return strings.TrimSpace(string(out))
		}
	}
	return "[" + strings.Join(items, ", ") + "]"
}

// LegacyKey maps a key of the old flat configuration format to where the same
// setting lives now.
type LegacyKey struct {
	// Legacy is the flat-format key.
	Legacy string
	// Current is the dotted key that replaces it, or empty when the setting no
	// longer exists.
	Current string
	// Note says how the legacy value is applied.
	Note string
}

// legacyCondition is appended to every note: applyLegacyConfig only runs when
// the file left daemon.listen_addr unset or at its default.
const legacyCondition = " Legacy keys are read only while daemon.listen_addr is unset or at its default."

// LegacyKeys lists every key the legacy flat format accepts (the legacyConfig
// type in config.go) and the current key that replaces it, following the
// conversion in applyLegacyConfig. A test fails if legacyConfig gains a key
// that is not listed here.
func LegacyKeys() []LegacyKey {
	return []LegacyKey{
		{"grpc_server_name", "", "Accepted but ignored: nothing reads it." + legacyCondition},
		{"grpc_port", "daemon.listen_addr", "Becomes 0.0.0.0:<port>, which listens on all interfaces." + legacyCondition},
		{"db_file", "daemon.db_file", "Moved under daemon." + legacyCondition},
		{"certs_directory", "tls.certs_directory", "Moved under tls." + legacyCondition},
		{"ca_cert_file", "tls.ca_cert", "Renamed and moved under tls." + legacyCondition},
		{"server_cert_file", "tls.server_cert", "Renamed and moved under tls." + legacyCondition},
		{"server_key_file", "tls.server_key", "Renamed and moved under tls." + legacyCondition},
		{"gaia_client_cert_file", "gaia_client_cert_file", "Same key in both formats." + legacyCondition},
		{"gaia_client_key_file", "gaia_client_key_file", "Same key in both formats." + legacyCondition},
		{"grpc_client_timeout", "grpc_client_timeout", "Same key in both formats; an unparsable duration is ignored." + legacyCondition},
		{"gaia_tui_tick_interval", "gaia_tui_tick_interval", "Same key in both formats; an unparsable duration is ignored." + legacyCondition},
		{"cert_expiry_days", "tls.cert_expiry_days", "Moved under tls; applied only when greater than zero." + legacyCondition},
	}
}

// EnvVar describes a GAIA_* environment variable that is read outside the
// config loader, so it is not an env tag on a Config field.
type EnvVar struct {
	// Name is the variable name.
	Name string
	// Doc says what the variable does.
	Doc string
	// DevOnly is true when the variable is honoured only in unsafe local
	// development.
	DevOnly bool
}

// RuntimeEnv lists the GAIA_* variables the CLI reads directly. A test fails
// if non-test code reads a GAIA_* name that is neither an env tag nor listed
// here, or if a listed name is no longer read.
var RuntimeEnv = []EnvVar{
	{
		Name: "GAIA_PASSPHRASE_FILE",
		Doc: "Path to a file that holds the master passphrase, for non-interactive unlock. " +
			"gaia start, init, unlock and rotate-password read it when --passphrase-file is not given; the flag wins when both are set. " +
			"On systems other than Windows the file must be readable only by its owner (mode 0600 or 0400). " +
			"Only the path is placed in the environment, never the passphrase.",
	},
	{
		Name: "GAIA_PASSPHRASE",
		Doc: "The master passphrase given inline. It is honoured only in unsafe local development: with --unsafe, or by gaia dev, which always runs in unsafe mode. " +
			"Outside unsafe mode, init, unlock and rotate-password refuse it with an error and point to GAIA_PASSPHRASE_FILE, " +
			"because an inline value is visible in docker inspect, /proc/<pid>/environ and systemd Environment= settings. " +
			"It is removed from the process environment right after it is read.",
		DevOnly: true,
	},
}

// Precedence is the order in which configuration layers are applied, lowest
// first: a later layer overrides an earlier one. LoadWithProvenance applies
// default, config file and environment; the CLI applies flags afterwards and
// records them with Provenance.SetFlag.
var Precedence = []PathSource{SourceDefault, SourceConfigFile, SourceEnv, SourceFlag}

// DefaultPaths holds the per-OS default locations.
type DefaultPaths struct {
	// DBFile is the default database file.
	DBFile string
	// LogFile is the default daemon log file.
	LogFile string
	// CertsDirectory is the default certificates directory.
	CertsDirectory string
	// ConfigFile is the default config file, or empty when it cannot be
	// resolved (no home directory on macOS, no APPDATA on Windows, or an
	// operating system without a default location).
	ConfigFile string
}

// DefaultPathsFor returns the default locations for the named operating system
// (a runtime.GOOS value). home is the user's home directory and appData the
// value of %APPDATA%; either may be a placeholder such as "~" or "%APPDATA%"
// when generating documentation for a platform other than the host. It is pure:
// it reads neither the environment nor the host operating system, and joins
// with / for linux and darwin and \ for windows.
//
// When home (darwin) or appData (windows) is empty, or goos is not one of
// linux, darwin and windows, the database, log and certificate defaults are the
// relative paths gaia.db, gaia.log and ./certs, and ConfigFile is empty.
func DefaultPathsFor(goos, home, appData string) DefaultPaths {
	relative := DefaultPaths{DBFile: "gaia.db", LogFile: "gaia.log", CertsDirectory: "./certs"}
	switch goos {
	case "linux":
		return DefaultPaths{
			DBFile:         "/var/lib/gaia/gaia.db",
			LogFile:        "/var/log/gaia/gaia.log",
			CertsDirectory: "/etc/gaia/certs",
			ConfigFile:     "/etc/gaia/gaia-config.yaml",
		}
	case "darwin":
		if home == "" {
			return relative
		}
		support := path.Join(home, "Library", "Application Support", "Gaia")
		return DefaultPaths{
			DBFile:         path.Join(support, "gaia.db"),
			LogFile:        path.Join(home, "Library", "Logs", "Gaia", "gaia.log"),
			CertsDirectory: path.Join(support, "certs"),
			ConfigFile:     path.Join(support, "gaia-config.yaml"),
		}
	case "windows":
		if appData == "" {
			return relative
		}
		return DefaultPaths{
			DBFile:         windowsJoin(appData, "Gaia", "gaia.db"),
			LogFile:        windowsJoin(appData, "Gaia", "gaia.log"),
			CertsDirectory: windowsJoin(appData, "Gaia", "certs"),
			ConfigFile:     windowsJoin(appData, "Gaia", "gaia-config.yaml"),
		}
	}
	return relative
}

// windowsJoin joins Windows path elements with a backslash without consulting
// the host, so DefaultPathsFor("windows", ...) gives the same answer on every
// platform. Forward slashes in base are normalised and a trailing separator is
// dropped, as filepath.Join does on Windows.
func windowsJoin(base string, elems ...string) string {
	base = strings.TrimRight(strings.ReplaceAll(base, "/", `\`), `\`)
	return base + `\` + strings.Join(elems, `\`)
}
