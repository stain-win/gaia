package config

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

func mustSchema(t *testing.T) []FieldDoc {
	t.Helper()
	docs, err := Schema()
	if err != nil {
		t.Fatalf("Schema() returned an error: %v", err)
	}
	if len(docs) == 0 {
		t.Fatal("Schema() returned no fields")
	}
	return docs
}

func schemaIndex(t *testing.T, docs []FieldDoc) map[string]FieldDoc {
	t.Helper()
	byKey := make(map[string]FieldDoc, len(docs))
	for _, d := range docs {
		if _, dup := byKey[d.Key]; dup {
			t.Fatalf("duplicate schema key %q", d.Key)
		}
		byKey[d.Key] = d
	}
	return byKey
}

// countYAMLFields counts the YAML-visible fields reachable from typ without
// going through Schema, so the schema walker is checked against an
// independent count.
func countYAMLFields(typ reflect.Type) int {
	n := 0
	for i := 0; i < typ.NumField(); i++ {
		f := typ.Field(i)
		if !f.IsExported() || strings.Split(f.Tag.Get("yaml"), ",")[0] == "-" {
			continue
		}
		n++
		ft := f.Type
		if ft.Kind() == reflect.Slice {
			ft = ft.Elem()
		}
		if ft.Kind() == reflect.Struct {
			n += countYAMLFields(ft)
		}
	}
	return n
}

func TestSchemaDocumentsEveryField(t *testing.T) {
	docs := mustSchema(t)

	for _, d := range docs {
		if strings.TrimSpace(d.Doc) == "" {
			t.Errorf("schema key %q has an empty Doc", d.Key)
		}
		if strings.TrimSpace(d.Type) == "" || strings.TrimSpace(d.GoType) == "" {
			t.Errorf("schema key %q has an empty Type (%q) or GoType (%q)", d.Key, d.Type, d.GoType)
		}
	}

	if want := countYAMLFields(reflect.TypeOf(Config{})); len(docs) != want {
		t.Errorf("Schema() has %d entries, want %d (one per YAML-tagged field reachable from Config)", len(docs), want)
	}

	t.Run("undocumented field is an error naming the Go field", func(t *testing.T) {
		type undocumented struct {
			Documented string `yaml:"documented" doc:"ok"`
			Missing    string `yaml:"missing"`
		}
		_, err := schemaFor(reflect.TypeOf(undocumented{}), "")
		if err == nil {
			t.Fatal("schemaFor accepted a YAML-tagged field with no doc tag")
		}
		if !strings.Contains(err.Error(), "undocumented.Missing") {
			t.Errorf("error %q does not name the Go field undocumented.Missing", err)
		}
	})

	t.Run("undocumented field inside a slice element struct is an error", func(t *testing.T) {
		type element struct {
			Bare string `yaml:"bare"`
		}
		type holder struct {
			Items []element `yaml:"items" doc:"list"`
		}
		_, err := schemaFor(reflect.TypeOf(holder{}), "")
		if err == nil {
			t.Fatal("schemaFor accepted an undocumented field inside a slice element struct")
		}
		if !strings.Contains(err.Error(), "element.Bare") {
			t.Errorf("error %q does not name the Go field element.Bare", err)
		}
	})

	t.Run("yaml dash fields never appear and need no doc", func(t *testing.T) {
		type withHidden struct {
			Shown  string `yaml:"shown,omitempty" doc:"visible"`
			Hidden string `yaml:"-"`
		}
		entries, err := schemaFor(reflect.TypeOf(withHidden{}), "")
		if err != nil {
			t.Fatalf("schemaFor: %v", err)
		}
		if len(entries) != 1 || entries[0].Key != "shown" {
			t.Fatalf("schemaFor = %+v, want exactly the key \"shown\" (omitempty stripped, hidden field skipped)", entries)
		}
	})
}

func TestSchemaKeys(t *testing.T) {
	docs := mustSchema(t)
	keys := make([]string, len(docs))
	for i, d := range docs {
		keys[i] = d.Key
	}
	if !sort.StringsAreSorted(keys) {
		t.Errorf("schema keys are not sorted: %v", keys)
	}
	byKey := schemaIndex(t, docs)

	for _, want := range []string{
		"daemon", "daemon.listen_addr", "daemon.db_file", "daemon.timeout",
		"log.file_path", "log.level",
		"tls.certs_directory", "tls.admin_common_names",
		"audit.enabled", "audit.hmac_key", "audit.backends",
		"audit.backends[].type", "audit.backends[].path", "audit.backends[].options",
		"audit.backends[].options.headers", "audit.backends[].options.retention_days",
		"grpc_client_timeout", "gaia_tui_tick_interval",
		"gaia_client_cert_file", "gaia_client_key_file",
	} {
		if _, ok := byKey[want]; !ok {
			t.Errorf("schema is missing key %q", want)
		}
	}

	for _, k := range keys {
		if strings.Contains(k, ",") {
			t.Errorf("key %q still carries a yaml option such as omitempty", k)
		}
		lower := strings.ReplaceAll(strings.ToLower(k), "_", "")
		for _, runtimeOnly := range []string{"unsafe", "ephemeral", "passphrase"} {
			if strings.Contains(lower, runtimeOnly) {
				t.Errorf("key %q looks like a runtime-only (yaml:\"-\") field and must not be in the schema", k)
			}
		}
	}
}

func TestSchemaTypesDefaultsEnvFlags(t *testing.T) {
	byKey := schemaIndex(t, mustSchema(t))

	cases := []struct {
		key, typ, def, env string
		flags              []string
	}{
		{"daemon", "object", "", "", nil},
		{"daemon.listen_addr", "string", "127.0.0.1:50051", "GAIA_LISTEN_ADDR", []string{"start --port"}},
		{"daemon.timeout", "duration", "10s", "GAIA_DAEMON_TIMEOUT", nil},
		{"log.max_size_mb", "integer", "10", "", nil},
		{"log.level", "string", "info", "GAIA_LOG_LEVEL", nil},
		{"tls.key_algorithm", "string", "ECDSA", "", nil},
		{"tls.cert_expiry_days", "integer", "365", "", nil},
		{"tls.ca_expiry_days", "integer", "3650", "", nil},
		{"tls.admin_common_names", "list of strings", "[gaia_client]", "", nil},
		{"audit.enabled", "boolean", "false", "", nil},
		{"audit.log_request", "boolean", "true", "", nil},
		{"audit.backends", "list of objects", "", "", nil},
		{"audit.backends[].options", "object", "", "", nil},
		{"audit.backends[].options.max_size_mb", "integer", "", "", nil},
		{"grpc_client_timeout", "duration", "5s", "GAIA_CLIENT_TIMEOUT", nil},
		{"gaia_tui_tick_interval", "duration", "2s", "", nil},
		{"gaia_client_cert_file", "string", "gaia_client.crt", "", nil},
	}
	for _, c := range cases {
		t.Run(c.key, func(t *testing.T) {
			d, ok := byKey[c.key]
			if !ok {
				t.Fatalf("key %q not in schema", c.key)
			}
			if d.Type != c.typ {
				t.Errorf("Type = %q, want %q", d.Type, c.typ)
			}
			if d.Default != c.def {
				t.Errorf("Default = %q, want %q", d.Default, c.def)
			}
			if d.Env != c.env {
				t.Errorf("Env = %q, want %q", d.Env, c.env)
			}
			if !reflect.DeepEqual(d.Flags, c.flags) {
				t.Errorf("Flags = %v, want %v", d.Flags, c.flags)
			}
		})
	}

	// Flag tags that several commands share are listed together.
	for key, want := range map[string][]string{
		"daemon.db_file":      {"start --db-file", "init --db-file"},
		"tls.certs_directory": {"start --certs-dir"},
	} {
		got := byKey[key].Flags
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s Flags = %v, want %v", key, got, want)
		}
	}

	// Only the seven variables loadConfigFromEnv reads carry an env entry.
	var withEnv []string
	for k, d := range byKey {
		if d.Env != "" {
			withEnv = append(withEnv, k)
		}
	}
	if len(withEnv) != 7 {
		sort.Strings(withEnv)
		t.Errorf("%d schema keys carry an env name, want 7: %v", len(withEnv), withEnv)
	}
}

func TestPerOSTagged(t *testing.T) {
	byKey := schemaIndex(t, mustSchema(t))

	// Each per-OS schema key and the DefaultPaths field that resolves it.
	perOS := map[string]func(DefaultPaths) string{
		"daemon.db_file":      func(p DefaultPaths) string { return p.DBFile },
		"log.file_path":       func(p DefaultPaths) string { return p.LogFile },
		"tls.certs_directory": func(p DefaultPaths) string { return p.CertsDirectory },
	}

	for key, pick := range perOS {
		distinct := map[string]bool{}
		for _, goos := range []string{"linux", "darwin", "windows"} {
			distinct[pick(DefaultPathsFor(goos, "~", "%APPDATA%"))] = true
		}
		if len(distinct) < 2 {
			t.Errorf("%s resolves to the same path on linux, darwin and windows, so it is not a per-OS default", key)
		}
		d := byKey[key]
		if !d.PerOS {
			t.Errorf("%s differs across operating systems but is not tagged defaults:\"per-os\"", key)
		}
	}

	for _, d := range byKey {
		if _, expected := perOS[d.Key]; d.PerOS && !expected {
			t.Errorf("%s is tagged per-os but DefaultPathsFor does not vary it; add it to this test or drop the tag", d.Key)
		}
		if (d.PerOS || d.Sensitive) && d.Default != "" {
			t.Errorf("%s is per-os or sensitive but has Default %q; the generated page would leak a host path or secret", d.Key, d.Default)
		}
	}

	for _, key := range []string{"audit.hmac_key", "audit.backends[].options.headers"} {
		d, ok := byKey[key]
		if !ok {
			t.Fatalf("key %q not in schema", key)
		}
		if !d.Sensitive || d.Default != "" {
			t.Errorf("%s: Sensitive = %v, Default = %q; want Sensitive true and an empty Default", key, d.Sensitive, d.Default)
		}
	}
	for key, d := range byKey {
		if d.Sensitive && key != "audit.hmac_key" && key != "audit.backends[].options.headers" {
			t.Errorf("%s is tagged sensitive but is not one of the two known sensitive keys", key)
		}
	}
}

// templateKeyPaths flattens the key paths of gaia-config.template.yaml into
// the dotted form Schema uses. Sequence elements that are mappings contribute
// "key[]." prefixes.
func templateKeyPaths(t *testing.T, data []byte) []string {
	t.Helper()
	var root yaml.Node
	if err := yaml.Unmarshal(data, &root); err != nil {
		t.Fatalf("parse template: %v", err)
	}
	if len(root.Content) == 0 {
		t.Fatal("template is empty")
	}
	var out []string
	var walk func(n *yaml.Node, prefix string)
	walk = func(n *yaml.Node, prefix string) {
		switch n.Kind {
		case yaml.MappingNode:
			for i := 0; i+1 < len(n.Content); i += 2 {
				key := n.Content[i].Value
				if prefix != "" {
					key = prefix + "." + key
				}
				out = append(out, key)
				walk(n.Content[i+1], key)
			}
		case yaml.SequenceNode:
			for _, item := range n.Content {
				if item.Kind == yaml.MappingNode {
					walk(item, prefix+"[]")
				}
			}
		}
	}
	walk(root.Content[0], "")
	return out
}

func TestTemplateKeysInSchema(t *testing.T) {
	byKey := schemaIndex(t, mustSchema(t))
	path := filepath.Join(moduleRoot(t), "..", "..", "gaia-config.template.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read template %s: %v", path, err)
	}
	keys := templateKeyPaths(t, data)
	if len(keys) < 20 {
		t.Fatalf("template flattened to only %d keys: %v", len(keys), keys)
	}
	for _, k := range keys {
		if _, ok := byKey[k]; !ok {
			t.Errorf("gaia-config.template.yaml key %q is not in Schema()", k)
		}
	}

	t.Run("flattening handles a sequence of mappings", func(t *testing.T) {
		got := templateKeyPaths(t, []byte("audit:\n  backends:\n    - type: file\n      options:\n        max_size_mb: 1\n"))
		want := []string{"audit", "audit.backends", "audit.backends[].type", "audit.backends[].options", "audit.backends[].options.max_size_mb"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("templateKeyPaths = %v, want %v", got, want)
		}
	})
}

func TestLegacyKeys(t *testing.T) {
	byKey := schemaIndex(t, mustSchema(t))
	legacy := LegacyKeys()
	if len(legacy) == 0 {
		t.Fatal("LegacyKeys() is empty")
	}

	// Every key legacyConfig accepts is described, and nothing else is.
	want := map[string]bool{}
	lt := reflect.TypeOf(legacyConfig{})
	for i := 0; i < lt.NumField(); i++ {
		want[strings.Split(lt.Field(i).Tag.Get("yaml"), ",")[0]] = true
	}
	got := map[string]bool{}
	for _, l := range legacy {
		if got[l.Legacy] {
			t.Errorf("legacy key %q listed twice", l.Legacy)
		}
		got[l.Legacy] = true
		if strings.TrimSpace(l.Note) == "" {
			t.Errorf("legacy key %q has no Note", l.Legacy)
		}
		if l.Current != "" {
			if _, ok := byKey[l.Current]; !ok {
				t.Errorf("legacy key %q maps to %q which is not in Schema()", l.Legacy, l.Current)
			}
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LegacyKeys() covers %v, legacyConfig accepts %v", sortedKeys(got), sortedKeys(want))
	}

	// Spot-check the renames the conversion code performs.
	for legacyKey, current := range map[string]string{
		"grpc_port":        "daemon.listen_addr",
		"db_file":          "daemon.db_file",
		"certs_directory":  "tls.certs_directory",
		"ca_cert_file":     "tls.ca_cert",
		"server_cert_file": "tls.server_cert",
		"server_key_file":  "tls.server_key",
		"cert_expiry_days": "tls.cert_expiry_days",
	} {
		var found *LegacyKey
		for i := range legacy {
			if legacy[i].Legacy == legacyKey {
				found = &legacy[i]
			}
		}
		if found == nil {
			t.Errorf("legacy key %q missing", legacyKey)
		} else if found.Current != current {
			t.Errorf("legacy key %q maps to %q, want %q", legacyKey, found.Current, current)
		}
	}
}

func sortedKeys(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func TestPrecedenceOrder(t *testing.T) {
	want := []PathSource{SourceDefault, SourceConfigFile, SourceEnv, SourceFlag}
	if !reflect.DeepEqual(Precedence, want) {
		t.Fatalf("Precedence = %v, want %v", Precedence, want)
	}

	// Behaviour: env beats file, file beats default, flag beats env.
	for _, name := range []string{
		"GAIA_LISTEN_ADDR", "GAIA_DB_FILE", "GAIA_DAEMON_TIMEOUT", "GAIA_LOG_FILE",
		"GAIA_LOG_LEVEL", "GAIA_CERTS_DIR", "GAIA_CLIENT_TIMEOUT",
	} {
		t.Setenv(name, "")
	}
	cfgPath := filepath.Join(t.TempDir(), "gaia-config.yaml")
	if err := os.WriteFile(cfgPath, []byte("log:\n  level: debug\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	defaultLevel := NewDefaultConfig().Log.Level

	cfg, _, err := LoadWithProvenance(filepath.Join(t.TempDir(), "absent.yaml"))
	if err != nil {
		t.Fatalf("LoadWithProvenance(no file): %v", err)
	}
	if cfg.Log.Level != defaultLevel {
		t.Fatalf("with neither file nor env, level = %q, want the default %q", cfg.Log.Level, defaultLevel)
	}

	cfg, _, err = LoadWithProvenance(cfgPath)
	if err != nil {
		t.Fatalf("LoadWithProvenance(file): %v", err)
	}
	if cfg.Log.Level != "debug" || cfg.Log.Level == defaultLevel {
		t.Fatalf("file did not beat the default: level = %q (default %q)", cfg.Log.Level, defaultLevel)
	}

	t.Setenv("GAIA_LOG_LEVEL", "error")
	cfg, _, err = LoadWithProvenance(cfgPath)
	if err != nil {
		t.Fatalf("LoadWithProvenance(file+env): %v", err)
	}
	if cfg.Log.Level != "error" {
		t.Fatalf("env did not beat the file: level = %q, want \"error\"", cfg.Log.Level)
	}

	t.Setenv("GAIA_DB_FILE", filepath.Join(t.TempDir(), "env.db"))
	_, prov, err := LoadWithProvenance(cfgPath)
	if err != nil {
		t.Fatalf("LoadWithProvenance: %v", err)
	}
	if prov.DBFile != SourceEnv {
		t.Fatalf("db file provenance = %q, want %q", prov.DBFile, SourceEnv)
	}
	prov.SetFlag(FieldDBFile)
	if prov.DBFile != SourceFlag {
		t.Fatalf("after SetFlag db file provenance = %q, want %q (flag beats env)", prov.DBFile, SourceFlag)
	}
}

// referencePaths is a verbatim copy of the per-OS resolution the
// getDefault* helpers performed before they delegated to DefaultPathsFor. It
// is the independent oracle the delegation is checked against.
func referencePaths(home string, homeErr error, appData string) (db, log, certs string) {
	switch runtime.GOOS {
	case "windows":
		if appData != "" {
			return filepath.Join(appData, "Gaia", "gaia.db"), filepath.Join(appData, "Gaia", "gaia.log"), filepath.Join(appData, "Gaia", "certs")
		}
		return "gaia.db", "gaia.log", "./certs"
	case "darwin":
		if homeErr == nil {
			return filepath.Join(home, "Library", "Application Support", "Gaia", "gaia.db"),
				filepath.Join(home, "Library", "Logs", "Gaia", "gaia.log"),
				filepath.Join(home, "Library", "Application Support", "Gaia", "certs")
		}
		return "gaia.db", "gaia.log", "./certs"
	case "linux":
		return "/var/lib/gaia/gaia.db", "/var/log/gaia/gaia.log", "/etc/gaia/certs"
	default:
		return "gaia.db", "gaia.log", "./certs"
	}
}

func TestDefaultPathsFor(t *testing.T) {
	cases := []struct {
		name                    string
		goos, home, appData     string
		db, log, certs, cfgFile string
	}{
		{"linux", "linux", "/home/u", "", "/var/lib/gaia/gaia.db", "/var/log/gaia/gaia.log", "/etc/gaia/certs", "/etc/gaia/gaia-config.yaml"},
		{"darwin with home", "darwin", "/Users/u", "",
			"/Users/u/Library/Application Support/Gaia/gaia.db", "/Users/u/Library/Logs/Gaia/gaia.log",
			"/Users/u/Library/Application Support/Gaia/certs", "/Users/u/Library/Application Support/Gaia/gaia-config.yaml"},
		{"darwin placeholder home", "darwin", "~", "",
			"~/Library/Application Support/Gaia/gaia.db", "~/Library/Logs/Gaia/gaia.log",
			"~/Library/Application Support/Gaia/certs", "~/Library/Application Support/Gaia/gaia-config.yaml"},
		{"darwin without home", "darwin", "", "", "gaia.db", "gaia.log", "./certs", ""},
		{"windows with APPDATA", "windows", "", `C:\Users\u\AppData\Roaming`,
			`C:\Users\u\AppData\Roaming\Gaia\gaia.db`, `C:\Users\u\AppData\Roaming\Gaia\gaia.log`,
			`C:\Users\u\AppData\Roaming\Gaia\certs`, `C:\Users\u\AppData\Roaming\Gaia\gaia-config.yaml`},
		{"windows placeholder APPDATA", "windows", "~", "%APPDATA%",
			`%APPDATA%\Gaia\gaia.db`, `%APPDATA%\Gaia\gaia.log`, `%APPDATA%\Gaia\certs`, `%APPDATA%\Gaia\gaia-config.yaml`},
		{"windows without APPDATA", "windows", "C:\\Users\\u", "", "gaia.db", "gaia.log", "./certs", ""},
		{"unknown GOOS", "plan9", "/home/u", "x", "gaia.db", "gaia.log", "./certs", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := DefaultPathsFor(c.goos, c.home, c.appData)
			want := DefaultPaths{DBFile: c.db, LogFile: c.log, CertsDirectory: c.certs, ConfigFile: c.cfgFile}
			if got != want {
				t.Errorf("DefaultPathsFor(%q, %q, %q)\n got  %+v\n want %+v", c.goos, c.home, c.appData, got, want)
			}
		})
	}

	t.Run("matches the original host resolvers", func(t *testing.T) {
		home, homeErr := os.UserHomeDir()
		appData := os.Getenv("APPDATA")
		db, logPath, certs := referencePaths(home, homeErr, appData)
		got := DefaultPathsFor(runtime.GOOS, home, appData)
		if homeErr != nil {
			got = DefaultPathsFor(runtime.GOOS, "", appData)
		}
		if got.DBFile != db || got.LogFile != logPath || got.CertsDirectory != certs {
			t.Errorf("DefaultPathsFor(host) = %+v, original resolvers gave db=%q log=%q certs=%q", got, db, logPath, certs)
		}
		if got.DBFile != getDefaultDBPath() || got.LogFile != getDefaultLogPath() || got.CertsDirectory != getDefaultCertsDirectory() {
			t.Errorf("getDefault* helpers disagree with DefaultPathsFor: %q %q %q vs %+v",
				getDefaultDBPath(), getDefaultLogPath(), getDefaultCertsDirectory(), got)
		}
		if cfgPath, err := getDefaultConfigPath(); err == nil && cfgPath != got.ConfigFile {
			t.Errorf("getDefaultConfigPath() = %q, DefaultPathsFor ConfigFile = %q", cfgPath, got.ConfigFile)
		}
	})

	t.Run("helpers keep their results when the home directory has a trailing separator", func(t *testing.T) {
		sep := string(filepath.Separator)
		fakeHome := filepath.Join(t.TempDir(), "home") + sep
		t.Setenv("HOME", fakeHome)
		t.Setenv("USERPROFILE", fakeHome)
		t.Setenv("APPDATA", fakeHome+"roaming"+sep)
		home, homeErr := os.UserHomeDir()
		db, logPath, certs := referencePaths(home, homeErr, os.Getenv("APPDATA"))
		if got := getDefaultDBPath(); got != db {
			t.Errorf("getDefaultDBPath() = %q, original gave %q", got, db)
		}
		if got := getDefaultLogPath(); got != logPath {
			t.Errorf("getDefaultLogPath() = %q, original gave %q", got, logPath)
		}
		if got := getDefaultCertsDirectory(); got != certs {
			t.Errorf("getDefaultCertsDirectory() = %q, original gave %q", got, certs)
		}
	})

	t.Run("schema.go stays pure", func(t *testing.T) {
		f, err := parser.ParseFile(token.NewFileSet(), "schema.go", nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse schema.go: %v", err)
		}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			switch path {
			case "os", "runtime", "path/filepath":
				t.Errorf("schema.go imports %q; DefaultPathsFor must not depend on the host", path)
			}
		}
	})
}
