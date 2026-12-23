package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"
)

// clearConfigEnv keeps the developer's own GAIA_* variables out of a test.
func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, name := range []string{
		"GAIA_LISTEN_ADDR", "GAIA_DB_FILE", "GAIA_DAEMON_TIMEOUT", "GAIA_LOG_FILE",
		"GAIA_LOG_LEVEL", "GAIA_CERTS_DIR", "GAIA_CLIENT_TIMEOUT",
	} {
		t.Setenv(name, "")
	}
}

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "gaia-config.yaml")
	if err := os.WriteFile(path, []byte(content), 0o640); err != nil {
		t.Fatal(err)
	}
	return path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestSetFileValue_ChangesOnlyTheKey(t *testing.T) {
	cases := []struct {
		name, in, key string
		value         any
		want          string
	}{
		{
			name: "bare value keeps comments and spacing",
			in:   "# mine\nlog:\n  # how chatty\n  level:   info   # was debug\n\n  file_path: /x.log\n",
			key:  "log.level", value: "debug",
			want: "# mine\nlog:\n  # how chatty\n  level:   debug   # was debug\n\n  file_path: /x.log\n",
		},
		{
			name: "double quoted value",
			in:   "log:\n  level: \"info\" # c\n", key: "log.level", value: "warn",
			want: "log:\n  level: warn # c\n",
		},
		{
			name: "single quoted value",
			in:   "log:\n  level: 'info'\n", key: "log.level", value: "warn",
			want: "log:\n  level: warn\n",
		},
		{
			name: "characters before the value on its line are counted as characters",
			in:   "\"gaia_tui_tick_interval\": 2s # š\nlog: {level: info}\n", key: "gaia_tui_tick_interval", value: 5 * time.Second,
			want: "\"gaia_tui_tick_interval\": 5s # š\nlog: {level: info}\n",
		},
		{
			name: "key missing from its section",
			in:   "log:\n    file_path: /x.log\ntls:\n    ca_cert: a\n", key: "log.level", value: "debug",
			want: "log:\n    level: debug\n    file_path: /x.log\ntls:\n    ca_cert: a\n",
		},
		{
			name: "section present but empty",
			in:   "log:\ntls:\n  ca_cert: a\n", key: "log.level", value: "debug",
			want: "log:\n  level: debug\ntls:\n  ca_cert: a\n",
		},
		{
			name: "section missing, no newline at the end",
			in:   "tls:\n  ca_cert: a", key: "log.level", value: "debug",
			want: "tls:\n  ca_cert: a\nlog:\n  level: debug\n",
		},
		{
			name: "top-level key missing",
			in:   "tls:\n  ca_cert: a\n", key: "grpc_client_timeout", value: 9 * time.Second,
			want: "tls:\n  ca_cert: a\ngrpc_client_timeout: 9s\n",
		},
		{
			name: "file of comments only",
			in:   "# nothing here yet\n", key: "tls.cert_expiry_days", value: 90,
			want: "# nothing here yet\ntls:\n  cert_expiry_days: 90\n",
		},
		{
			name: "windows line endings",
			in:   "log:\r\n  level: info\r\ntls:\r\n  ca_cert: a\r\n", key: "tls.cert_expiry_days", value: 90,
			want: "log:\r\n  level: info\r\ntls:\r\n  cert_expiry_days: 90\r\n  ca_cert: a\r\n",
		},
		{
			name: "a shorter value leaves no tail",
			in:   "tls:\n  cert_expiry_days: 365\n", key: "tls.cert_expiry_days", value: 7,
			want: "tls:\n  cert_expiry_days: 7\n",
		},
		{
			name: "legacy file gains the current key",
			in:   "grpc_port: \"50052\"\ndb_file: /x.db\n", key: "log.level", value: "debug",
			want: "grpc_port: \"50052\"\ndb_file: /x.db\nlog:\n  level: debug\n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, tc.in)
			if err := SetFileValue(path, tc.key, tc.value); err != nil {
				t.Fatalf("SetFileValue: %v", err)
			}
			if got := readFile(t, path); got != tc.want {
				t.Errorf("file =\n%q\nwant\n%q", got, tc.want)
			}
		})
	}
}

// TestSetFileValue_RefusesWithoutTouchingTheFile: a layout the editor does not
// understand, or a change that would not take effect, leaves the file as it is.
func TestSetFileValue_RefusesWithoutTouchingTheFile(t *testing.T) {
	cases := []struct {
		name, in, key string
		value         any
	}{
		{"legacy key would win", "cert_expiry_days: 30\n", "tls.cert_expiry_days", 90},
		{"value on several lines", "log:\n  level: >-\n    info\n", "log.level", "debug"},
		{"alias", "gaia_client_key_file: &a info\nlog:\n  level: *a\n", "log.level", "debug"},
		{"key added to a one-line section", "log: {file_path: /x}\n", "log.level", "debug"},
		{"text after the end marker", "log:\n  file_path: /x\n...\n", "grpc_client_timeout", time.Second},
		{"broken YAML", "log: [\n", "log.level", "debug"},
		{"top level is a list", "- a\n", "log.level", "debug"},
		{"unknown key", "log:\n  level: info\n", "log.colour", "blue"},
		{"key of a list element", "log:\n  level: info\n", "audit.backends[].type", "file"},
		{"wrong type", "tls:\n  cert_expiry_days: 3\n", "tls.cert_expiry_days", "90"},
		{"nil value", "tls:\n  cert_expiry_days: 3\n", "tls.cert_expiry_days", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			path := writeConfig(t, tc.in)
			if err := SetFileValue(path, tc.key, tc.value); err == nil {
				t.Errorf("no error; file is now\n%s", readFile(t, path))
			}
			if got := readFile(t, path); got != tc.in {
				t.Errorf("file changed to\n%q", got)
			}
		})
	}
}

func TestSetFileValue_NeverCreatesTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gaia-config.yaml")
	if err := SetFileValue(path, "log.level", "debug"); !errors.Is(err, ErrNoConfigFile) {
		t.Errorf("err = %v, want ErrNoConfigFile", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the file was created (stat: %v)", err)
	}
}

func TestSetFileValue_KeepsModeAndLink(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes and symlinks need a POSIX system")
	}
	path := writeConfig(t, "log:\n  level: info\n")
	link := filepath.Join(t.TempDir(), "link.yaml")
	if err := os.Symlink(path, link); err != nil {
		t.Fatal(err)
	}
	if err := SetFileValue(link, "log.level", "debug"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := info.Mode().Perm(); got != 0o640 {
		t.Errorf("mode = %o, want 640", got)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced (err %v)", err)
	}
	if !strings.Contains(readFile(t, path), "level: debug") {
		t.Error("the linked file did not change")
	}
}

// TestSetFileValue_OnTheTemplate edits the config file Gaia ships, which is
// what most real ones start from, and checks that one line changes.
func TestSetFileValue_OnTheTemplate(t *testing.T) {
	template := readFile(t, filepath.Join(moduleRoot(t), "..", "..", "gaia-config.template.yaml"))
	for key, value := range map[string]any{
		"log.level": "debug", "tls.cert_expiry_days": 91, "tls.ca_expiry_days": 911,
		"grpc_client_timeout": 11 * time.Second, "gaia_tui_tick_interval": 12 * time.Second,
	} {
		t.Run(key, func(t *testing.T) {
			path := writeConfig(t, template)
			if err := SetFileValue(path, key, value); err != nil {
				t.Fatalf("SetFileValue: %v", err)
			}
			before, after := strings.Split(template, "\n"), strings.Split(readFile(t, path), "\n")
			changed := 0
			for i := range min(len(before), len(after)) {
				if before[i] != after[i] {
					changed++
				}
			}
			if len(before) != len(after) || changed != 1 {
				t.Errorf("%d lines became %d and %d differ, want one changed line", len(before), len(after), changed)
			}
		})
	}
}

func TestLoadSnapshot_Sources(t *testing.T) {
	clearConfigEnv(t)
	path := writeConfig(t, "log:\n  level: warn\naudit:\n  log_request: false\n  backends:\n    - type: internal\ntls:\n  cert_expiry_days:\n")
	t.Setenv("GAIA_CLIENT_TIMEOUT", "7s")

	snap, err := LoadSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]PathSource{
		"log.level":              SourceConfigFile,
		"audit.log_request":      SourceConfigFile, // set to the zero value
		"audit.backends":         SourceConfigFile,
		"tls.cert_expiry_days":   SourceDefault, // named, but given no value
		"daemon.db_file":         SourceDefault,
		"grpc_client_timeout":    SourceEnv,
		"gaia_tui_tick_interval": SourceDefault,
	} {
		if got := snap.Source(key); got != want {
			t.Errorf("Source(%s) = %s, want %s", key, got, want)
		}
	}
	if !snap.FileExists || snap.Path != path || snap.Config.GRPCClientTimeout != 7*time.Second {
		t.Errorf("snapshot = %+v", snap)
	}

	t.Run("environment wins over the file", func(t *testing.T) {
		t.Setenv("GAIA_LOG_LEVEL", "warn") // the same value as the file
		snap, err := LoadSnapshot(path)
		if err != nil {
			t.Fatal(err)
		}
		if got := snap.Source("log.level"); got != SourceEnv {
			t.Errorf("Source = %s, want env", got)
		}
	})

	t.Run("legacy file", func(t *testing.T) {
		snap, err := LoadSnapshot(writeConfig(t, "cert_expiry_days: 30\n"))
		if err != nil {
			t.Fatal(err)
		}
		if got := snap.Source("tls.cert_expiry_days"); got != SourceConfigFile || snap.Config.TLS.CertExpiryDays != 30 {
			t.Errorf("Source = %s, value %d", got, snap.Config.TLS.CertExpiryDays)
		}
	})

	t.Run("no file", func(t *testing.T) {
		snap, err := LoadSnapshot(filepath.Join(t.TempDir(), "none.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		if snap.FileExists || snap.Source("log.level") != SourceDefault {
			t.Errorf("snapshot = %+v", snap)
		}
	})
}

// TestLoadSnapshot_MatchesLoad: the screen must show what every other command
// resolves.
func TestLoadSnapshot_MatchesLoad(t *testing.T) {
	clearConfigEnv(t)
	path := writeConfig(t, "grpc_port: \"50052\"\nlog:\n  level: error\n")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	snap, err := LoadSnapshot(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cfg, snap.Config) {
		t.Errorf("snapshot config differs from Load")
	}
}
