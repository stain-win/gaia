package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// setupUnsafeTestDir points the package-level unsafeDir seam at a fresh
// t.TempDir() subdirectory, restores the previous value on cleanup, and runs
// configureUnsafeMode against it — the CLAUDE.md table-driven test-harness
// convention (cmd/doctor_test.go), constructing values directly and calling
// unexported helpers rather than a cobra Execute() round trip.
func setupUnsafeTestDir(t *testing.T) *config.Config {
	t.Helper()
	saved := unsafeDir
	unsafeDir = filepath.Join(t.TempDir(), "dev")
	t.Cleanup(func() { unsafeDir = saved })

	cfg := config.NewDefaultConfig()
	if err := configureUnsafeMode(cfg); err != nil {
		t.Fatalf("configureUnsafeMode: %v", err)
	}
	return cfg
}

// TestWriteUnsafeConfigIfAbsent_RoundTrip covers 01-08-PLAN.md Task 2's
// round-trip behavior: an in-memory unsafe-mode config, serialized by
// writeUnsafeConfigIfAbsent, must reload via a fresh config.Load into the
// same addresses, database, and certificate paths a later CLI invocation
// would dial (UAT gap 1).
func TestWriteUnsafeConfigIfAbsent_RoundTrip(t *testing.T) {
	t.Run("fresh directory", func(t *testing.T) {
		cfg := setupUnsafeTestDir(t)

		path, err := writeUnsafeConfigIfAbsent(cfg)
		if err != nil {
			t.Fatalf("writeUnsafeConfigIfAbsent: %v", err)
		}
		if path == "" {
			t.Fatal("expected a non-empty written path")
		}

		info, err := os.Stat(path)
		if err != nil {
			t.Fatalf("os.Stat(%s): %v", path, err)
		}
		if runtime.GOOS != "windows" {
			if mode := info.Mode().Perm(); mode != 0600 {
				t.Errorf("expected mode 0600, got %o", mode)
			}
		} else {
			// os.Chmod is a partial no-op on Windows (D-10) — a false
			// "secured" claim there is worse than no assertion at all.
			t.Log("skipping mode assertion on Windows: os.Chmod is a partial no-op there (D-10)")
		}

		reloaded, err := config.Load(path)
		if err != nil {
			t.Fatalf("config.Load(%s): %v", path, err)
		}
		if reloaded.Daemon.DBFile != cfg.Daemon.DBFile {
			t.Errorf("DBFile = %q, want %q", reloaded.Daemon.DBFile, cfg.Daemon.DBFile)
		}
		if reloaded.TLS.CertsDirectory != cfg.TLS.CertsDirectory {
			t.Errorf("CertsDirectory = %q, want %q", reloaded.TLS.CertsDirectory, cfg.TLS.CertsDirectory)
		}
		if reloaded.Log.FilePath != cfg.Log.FilePath {
			t.Errorf("Log.FilePath = %q, want %q", reloaded.Log.FilePath, cfg.Log.FilePath)
		}
		if reloaded.TLS.CACert != cfg.TLS.CACert || reloaded.TLS.ServerCert != cfg.TLS.ServerCert || reloaded.TLS.ServerKey != cfg.TLS.ServerKey {
			t.Errorf("cert filenames did not round-trip: got %+v, want %+v", reloaded.TLS, cfg.TLS)
		}
		if !strings.HasPrefix(reloaded.Daemon.DBFile, cfg.UnsafeDir) {
			t.Errorf("DBFile %q does not resolve inside dev dir %q", reloaded.Daemon.DBFile, cfg.UnsafeDir)
		}
		if !strings.HasPrefix(reloaded.TLS.CertsDirectory, cfg.UnsafeDir) {
			t.Errorf("CertsDirectory %q does not resolve inside dev dir %q", reloaded.TLS.CertsDirectory, cfg.UnsafeDir)
		}
		if !strings.HasPrefix(reloaded.Log.FilePath, cfg.UnsafeDir) {
			t.Errorf("Log.FilePath %q does not resolve inside dev dir %q", reloaded.Log.FilePath, cfg.UnsafeDir)
		}
	})

	t.Run("non-default listen address round-trips", func(t *testing.T) {
		cfg := setupUnsafeTestDir(t)
		cfg.Daemon.ListenAddr = ":50419"

		path, err := writeUnsafeConfigIfAbsent(cfg)
		if err != nil {
			t.Fatalf("writeUnsafeConfigIfAbsent: %v", err)
		}

		reloaded, err := config.Load(path)
		if err != nil {
			t.Fatalf("config.Load: %v", err)
		}
		if reloaded.Daemon.ListenAddr != ":50419" {
			t.Errorf("ListenAddr = %q, want %q", reloaded.Daemon.ListenAddr, ":50419")
		}
		if reloaded.Daemon.ListenAddr == "127.0.0.1:50051" {
			t.Error("reloaded ListenAddr is the platform default — this is precisely the bug that made `clients register` dial the wrong port")
		}
	})

	t.Run("audit backends are not invented — nil stays nil", func(t *testing.T) {
		cfg := setupUnsafeTestDir(t)
		// cfg.Audit.Backends is nil by default (config.NewDefaultConfig).

		path, err := writeUnsafeConfigIfAbsent(cfg)
		if err != nil {
			t.Fatalf("writeUnsafeConfigIfAbsent: %v", err)
		}
		reloaded, err := config.Load(path)
		if err != nil {
			t.Fatalf("config.Load: %v", err)
		}
		if len(reloaded.Audit.Backends) != 0 {
			t.Errorf("expected no audit backends (D-27: report reality, invent no structure), got %d", len(reloaded.Audit.Backends))
		}
	})

	t.Run("audit backends are not invented — pre-declared file backend survives", func(t *testing.T) {
		saved := unsafeDir
		unsafeDir = filepath.Join(t.TempDir(), "dev")
		t.Cleanup(func() { unsafeDir = saved })

		cfg := config.NewDefaultConfig()
		cfg.Audit.Backends = []config.AuditBackendConfig{{Type: "file", Path: "/some/original/audit.log"}}
		if err := configureUnsafeMode(cfg); err != nil {
			t.Fatalf("configureUnsafeMode: %v", err)
		}

		path, err := writeUnsafeConfigIfAbsent(cfg)
		if err != nil {
			t.Fatalf("writeUnsafeConfigIfAbsent: %v", err)
		}
		reloaded, err := config.Load(path)
		if err != nil {
			t.Fatalf("config.Load: %v", err)
		}
		if len(reloaded.Audit.Backends) != 1 {
			t.Fatalf("expected exactly 1 audit backend, got %d", len(reloaded.Audit.Backends))
		}
		if !strings.HasPrefix(reloaded.Audit.Backends[0].Path, cfg.UnsafeDir) {
			t.Errorf("audit backend path %q does not resolve inside dev dir %q", reloaded.Audit.Backends[0].Path, cfg.UnsafeDir)
		}
	})

	t.Run("ephemeral mode writes nothing", func(t *testing.T) {
		cfg := setupUnsafeTestDir(t)
		cfg.EphemeralMode = true

		path, err := writeUnsafeConfigIfAbsent(cfg)
		if err != nil {
			t.Fatalf("writeUnsafeConfigIfAbsent: %v", err)
		}
		if path != "" {
			t.Errorf("expected no path written for an ephemeral run, got %q", path)
		}
		if _, statErr := os.Stat(filepath.Join(cfg.UnsafeDir, "gaia-config.yaml")); !os.IsNotExist(statErr) {
			t.Errorf("expected no config file for an ephemeral run, os.Stat err = %v", statErr)
		}
	})
}

// TestWriteUnsafeConfigIfAbsent_DoesNotOverwrite covers 01-08-PLAN.md Task
// 2's no-overwrite guard and the accompanying stale-address notice: an
// existing gaia-config.yaml is left byte-identical, and a divergent bind
// address produces a one-line notice naming the file and both addresses.
func TestWriteUnsafeConfigIfAbsent_DoesNotOverwrite(t *testing.T) {
	cfg := setupUnsafeTestDir(t)
	target := filepath.Join(cfg.UnsafeDir, "gaia-config.yaml")

	sentinel := config.NewDefaultConfig()
	sentinel.Daemon.ListenAddr = ":19999"
	if _, err := config.Save(sentinel, target); err != nil {
		t.Fatalf("config.Save(sentinel): %v", err)
	}
	before, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("os.ReadFile: %v", err)
	}

	cfg.Daemon.ListenAddr = ":50419"
	path, err := writeUnsafeConfigIfAbsent(cfg)
	if err != nil {
		t.Fatalf("writeUnsafeConfigIfAbsent: %v", err)
	}
	if path != "" {
		t.Errorf("expected an empty path when the file already exists, got %q", path)
	}

	after, err := os.ReadFile(target)
	if err != nil {
		t.Fatalf("os.ReadFile: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Error("expected the pre-existing config file to be byte-identical after writeUnsafeConfigIfAbsent")
	}

	notice := staleAddressNotice(cfg, target)
	if notice == "" {
		t.Fatal("expected a non-empty stale-address notice when addresses diverge")
	}
	if !strings.Contains(notice, target) {
		t.Errorf("notice %q does not name the config file path %q", notice, target)
	}
	if !strings.Contains(notice, ":19999") || !strings.Contains(notice, ":50419") {
		t.Errorf("notice %q does not name both addresses (:19999 and :50419)", notice)
	}

	cfg.Daemon.ListenAddr = ":19999"
	if notice := staleAddressNotice(cfg, target); notice != "" {
		t.Errorf("expected an empty notice when addresses agree, got %q", notice)
	}
}

// TestWriteUnsafeConfigIfAbsent_CarriesNoSecretMaterial is the behavioral
// proof of the yaml:"-" tags on the five runtime-only Config fields
// (T-08-01) — a restatement of the tag would prove nothing about the
// emitted bytes.
func TestWriteUnsafeConfigIfAbsent_CarriesNoSecretMaterial(t *testing.T) {
	cfg := setupUnsafeTestDir(t)

	passFile := filepath.Join(t.TempDir(), "pass")
	sentinelPass := "sentinel-passphrase-xyz123"
	if err := os.WriteFile(passFile, []byte(sentinelPass), 0600); err != nil {
		t.Fatalf("os.WriteFile: %v", err)
	}
	cfg.PassphraseFile = passFile

	path, err := writeUnsafeConfigIfAbsent(cfg)
	if err != nil {
		t.Fatalf("writeUnsafeConfigIfAbsent: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("os.ReadFile: %v", err)
	}
	text := string(data)

	if strings.Contains(text, sentinelPass) {
		t.Error("emitted config contains the sentinel passphrase bytes")
	}
	for _, field := range []string{"UnsafeMode", "UnsafeDir", "EphemeralMode", "EphemeralDir", "PassphraseFile"} {
		if strings.Contains(text, field) {
			t.Errorf("emitted config contains runtime-only field key %q", field)
		}
	}
}

// TestNormalizeListenAddr covers 01-08-PLAN.md Task 4's --port
// normalization (UAT gap 3, Decision 2): a bare port normalizes to
// all-interfaces (":PORT"), matching what "-p :50078" has always meant,
// rather than to loopback — normalizing to loopback would make "-p 50078"
// and "-p :50078" bind different addresses, a worse trap than the one
// being fixed.
func TestNormalizeListenAddr(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr bool
	}{
		{name: "bare port", in: "50078", want: ":50078"},
		{name: "already prefixed", in: ":50078", want: ":50078"},
		{name: "host and port", in: "127.0.0.1:50078", want: "127.0.0.1:50078"},
		{name: "all interfaces explicit", in: "0.0.0.0:50078", want: "0.0.0.0:50078"},
		{name: "ipv6 literal", in: "[::1]:50078", want: "[::1]:50078"},
		{name: "empty", in: "", want: ""},
		{name: "non-numeric", in: "notaport", wantErr: true},
		{name: "port zero", in: "0", wantErr: true},
		{name: "port out of range", in: "70000", wantErr: true},
		{name: "colon but unparseable", in: "a:b:c", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeListenAddr(tt.in)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("normalizeListenAddr(%q): expected an error, got none (result %q)", tt.in, got)
				}
				if strings.Contains(err.Error(), "missing port in address") {
					t.Errorf("normalizeListenAddr(%q): error text leaks net.Listen's lower-layer message: %v", tt.in, err)
				}
				if !strings.Contains(err.Error(), "50078") && !strings.Contains(strings.ToLower(err.Error()), "port") {
					t.Errorf("normalizeListenAddr(%q): error %q does not name the accepted forms", tt.in, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("normalizeListenAddr(%q): unexpected error: %v", tt.in, err)
			}
			if got != tt.want {
				t.Errorf("normalizeListenAddr(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
