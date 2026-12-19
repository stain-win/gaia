package cmd

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// withStdinInteractivity overrides the stdinIsInteractive seam for the
// duration of a test and restores the previous value on cleanup — the
// deterministic substitute for whatever stdin the test harness happens to
// attach, per 01-08-PLAN.md Task 3's <action> rationale.
func withStdinInteractivity(t *testing.T, interactive bool) {
	t.Helper()
	saved := stdinIsInteractive
	stdinIsInteractive = func() bool { return interactive }
	t.Cleanup(func() { stdinIsInteractive = saved })
}

// withAutoGenCerts overrides the package-level --auto-certs flag value for
// the duration of a test and restores it on cleanup.
func withAutoGenCerts(t *testing.T, value bool) {
	t.Helper()
	saved := autoGenCerts
	autoGenCerts = value
	t.Cleanup(func() { autoGenCerts = saved })
}

// TestHandleCertificateSetup_NonInteractiveGuard covers 01-08-PLAN.md Task
// 3's certificate guard (UAT gap 2): a non-interactive stdin without
// --auto-certs or --skip-certs must fail with a named, actionable error
// before any TUI form is constructed, and must never fall through to
// certificate generation as though --skip-certs had been passed (D-12).
func TestHandleCertificateSetup_NonInteractiveGuard(t *testing.T) {
	t.Run("non-interactive without either flag", func(t *testing.T) {
		withStdinInteractivity(t, false)
		withAutoGenCerts(t, false)

		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = t.TempDir()

		_, err := handleCertificateSetup(cfg)
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if !errors.Is(err, errNonInteractive) {
			t.Errorf("expected the non-interactive guard to fire, got: %v", err)
		}
		if !strings.Contains(err.Error(), "--auto-certs") || !strings.Contains(err.Error(), "--skip-certs") {
			t.Errorf("expected error to name both --auto-certs and --skip-certs, got: %v", err)
		}

		entries, readErr := os.ReadDir(cfg.TLS.CertsDirectory)
		if readErr != nil {
			t.Fatalf("os.ReadDir: %v", readErr)
		}
		if len(entries) != 0 {
			t.Errorf("expected no certificates generated, found %d entries in %s", len(entries), cfg.TLS.CertsDirectory)
		}
	})

	t.Run("non-interactive with --auto-certs", func(t *testing.T) {
		withStdinInteractivity(t, false)
		withAutoGenCerts(t, true)

		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = t.TempDir()

		_, err := handleCertificateSetup(cfg)
		if err != nil {
			t.Fatalf("expected the automated path to remain usable, got error: %v", err)
		}
	})

	t.Run("interactive without either flag", func(t *testing.T) {
		withStdinInteractivity(t, true)
		withAutoGenCerts(t, false)

		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = t.TempDir()

		// Do not drive a real form here — assert only that the guard is not
		// the thing that stopped it. Whatever error a TTY-less form.Run()
		// itself surfaces in this test environment is not under test.
		_, err := handleCertificateSetup(cfg)
		if err != nil && errors.Is(err, errNonInteractive) {
			t.Errorf("expected the guard not to fire when stdinIsInteractive reports true, got guard error: %v", err)
		}
	})

	t.Run("existing certificates, non-interactive, with --auto-certs", func(t *testing.T) {
		withStdinInteractivity(t, false)
		withAutoGenCerts(t, true)

		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = t.TempDir()
		cfg.TLS.CACert = "ca.crt"
		cfg.TLS.ServerCert = "server.crt"
		if err := os.WriteFile(filepath.Join(cfg.TLS.CertsDirectory, cfg.TLS.CACert), []byte("dummy"), 0600); err != nil {
			t.Fatalf("os.WriteFile: %v", err)
		}
		if err := os.WriteFile(filepath.Join(cfg.TLS.CertsDirectory, cfg.TLS.ServerCert), []byte("dummy"), 0600); err != nil {
			t.Fatalf("os.WriteFile: %v", err)
		}

		state, err := handleCertificateSetup(cfg)
		if err != nil {
			t.Fatalf("expected a clean return using existing certificates, got error: %v", err)
		}
		if state != certsStateReused {
			t.Errorf("state = %v, want certsStateReused: existing certificates must be reported as reused, not generated", state)
		}
	})

	t.Run("existing certificates, non-interactive, without --auto-certs", func(t *testing.T) {
		withStdinInteractivity(t, false)
		withAutoGenCerts(t, false)

		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = t.TempDir()
		cfg.TLS.CACert = "ca.crt"
		cfg.TLS.ServerCert = "server.crt"
		if err := os.WriteFile(filepath.Join(cfg.TLS.CertsDirectory, cfg.TLS.CACert), []byte("dummy"), 0600); err != nil {
			t.Fatalf("os.WriteFile: %v", err)
		}
		if err := os.WriteFile(filepath.Join(cfg.TLS.CertsDirectory, cfg.TLS.ServerCert), []byte("dummy"), 0600); err != nil {
			t.Fatalf("os.WriteFile: %v", err)
		}

		_, err := handleCertificateSetup(cfg)
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if !errors.Is(err, errNonInteractive) {
			t.Errorf("expected the guard to fire before the reuse-confirm form, got: %v", err)
		}
	})
}

// assertDirMode0700 fails the test unless dir exists at mode 0700, skipping
// the assertion on Windows where os.MkdirAll's mode argument is a partial
// no-op (D-10) — a false "secured" claim there is worse than no assertion.
func assertDirMode0700(t *testing.T, dir string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Log("skipping mode assertion on Windows: os.MkdirAll mode is a partial no-op there (D-10)")
		return
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("os.Stat(%s): %v", dir, err)
	}
	if mode := info.Mode().Perm(); mode != 0700 {
		t.Errorf("%s mode = %o, want 0700", dir, mode)
	}
}

// TestHandleCertificateSetup_CreatesCertsDirAt0700 verifies WR-04's fix: a
// freshly created certs directory is 0700, not the looser 0755 that let any
// local user enumerate ca.crt/ca.key filenames and mtimes even though the
// files themselves are written at 0600/0644.
func TestHandleCertificateSetup_CreatesCertsDirAt0700(t *testing.T) {
	withStdinInteractivity(t, false)
	withAutoGenCerts(t, true)

	cfg := config.NewDefaultConfig()
	// A nested, not-yet-existing path so MkdirAll actually creates it at the
	// requested mode instead of a no-op against a pre-existing t.TempDir().
	cfg.TLS.CertsDirectory = filepath.Join(t.TempDir(), "nested", "certs")

	if _, err := handleCertificateSetup(cfg); err != nil {
		t.Fatalf("handleCertificateSetup: %v", err)
	}

	assertDirMode0700(t, cfg.TLS.CertsDirectory)
}

// TestInitializeDatabase_CreatesDbDirAt0700 verifies WR-04's fix: a freshly
// created database directory is 0700, not 0755.
func TestInitializeDatabase_CreatesDbDirAt0700(t *testing.T) {
	cfg := config.NewDefaultConfig()
	tmpDir := t.TempDir()
	cfg.TLS.CertsDirectory = tmpDir
	dbDir := filepath.Join(tmpDir, "nested", "db")
	cfg.Daemon.DBFile = filepath.Join(dbDir, "gaia.db")

	if err := initializeDatabase(cfg, "SomeSecurePassphrase123!"); err != nil {
		t.Fatalf("initializeDatabase: %v", err)
	}

	assertDirMode0700(t, dbDir)
}

// TestRunInit_NonInteractivePassphraseGuard covers 01-08-PLAN.md Task 3's
// passphrase guard: on a non-interactive stdin with no --passphrase-file /
// GAIA_PASSPHRASE_FILE source configured, the interactive prompt callback
// must return an error naming --passphrase-file instead of constructing a
// TUI form.
func TestRunInit_NonInteractivePassphraseGuard(t *testing.T) {
	withStdinInteractivity(t, false)

	cfg := config.NewDefaultConfig()
	_, err := promptForPassphraseInteractive(cfg)
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if !errors.Is(err, errNonInteractive) {
		t.Errorf("expected the non-interactive guard to fire, got: %v", err)
	}
	if !strings.Contains(err.Error(), "--passphrase-file") {
		t.Errorf("expected error to name --passphrase-file, got: %v", err)
	}
}

// TestNonInteractiveError_NamesEscapeHatches asserts every non-interactive
// guard message names its escape hatches and does not name the TUI library
// — the reader should be pointed at the fix, not at the layer that failed
// (UAT gap 2 is precisely a leaked library error).
func TestNonInteractiveError_NamesEscapeHatches(t *testing.T) {
	tests := []struct {
		name  string
		err   error
		names []string
	}{
		{
			name:  "certificate guard",
			err:   nonInteractiveError("certificate setup", "--auto-certs", "--skip-certs"),
			names: []string{"--auto-certs", "--skip-certs"},
		},
		{
			name:  "passphrase guard",
			err:   nonInteractiveError("passphrase prompt", "--passphrase-file"),
			names: []string{"--passphrase-file"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := tt.err.Error()
			for _, want := range tt.names {
				if !strings.Contains(msg, want) {
					t.Errorf("expected message to name %q, got: %q", want, msg)
				}
			}
			if strings.Contains(strings.ToLower(msg), "huh") {
				t.Errorf("expected message not to name the TUI library, got: %q", msg)
			}
			if strings.Contains(msg, "/dev/tty") {
				t.Errorf("expected message not to leak the library's /dev/tty error text, got: %q", msg)
			}
		})
	}
}

// writeCertsDirFile writes content to name inside dir.
func writeCertsDirFile(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", name, err)
	}
}

// TestHandleCertificateSetup_UninspectableCertsDirIsAFailure: with --auto-certs,
// a certificates directory whose files cannot be stat'ed must end the step with
// a wrapped error, never be read as "no certificates yet" and generate a CA.
func TestHandleCertificateSetup_UninspectableCertsDirIsAFailure(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX directory permissions that bind the current user")
	}
	withStdinInteractivity(t, false)
	withAutoGenCerts(t, true)

	cfg := config.NewDefaultConfig()
	dir := filepath.Join(t.TempDir(), "certs")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	cfg.TLS.CertsDirectory = dir
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	state, err := handleCertificateSetup(cfg)
	if err == nil {
		t.Fatal("expected an error for an uninspectable certificates directory, got nil")
	}
	if state != certsStateNone {
		t.Errorf("state = %v, want certsStateNone", state)
	}
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("error does not wrap the stat error: %v", err)
	}
	for _, want := range []string{dir, "Nothing was written"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error lacks %q: %v", want, err)
		}
	}

	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	entries, readErr := os.ReadDir(dir)
	if readErr != nil || len(entries) != 0 {
		t.Errorf("expected nothing written to %s, got %v (err %v)", dir, entries, readErr)
	}
}

// TestHandleCertificateSetup_AutoCertsNeverReplacesExistingCA: a CA on disk
// without a server certificate is not "existing certificates" (nothing to reuse)
// and is not an empty directory either. --auto-certs must refuse and leave the
// CA files byte for byte as they were.
func TestHandleCertificateSetup_AutoCertsNeverReplacesExistingCA(t *testing.T) {
	cases := []struct {
		name    string
		files   map[string]string
		wantMsg string
	}{
		{"CA certificate and key, no server certificate", map[string]string{"ca.crt": "CA-CERT-BYTES", "ca.key": "CA-KEY-BYTES"}, "gaia certs create-server localhost"},
		{"CA key only", map[string]string{"ca.key": "CA-KEY-BYTES"}, "restore it from a backup"},
		{"CA certificate only", map[string]string{"ca.crt": "CA-CERT-BYTES"}, "restore it from a backup"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withStdinInteractivity(t, false)
			withAutoGenCerts(t, true)

			cfg := config.NewDefaultConfig()
			cfg.TLS.CertsDirectory = t.TempDir()
			for name, content := range tc.files {
				writeCertsDirFile(t, cfg.TLS.CertsDirectory, name, content)
			}

			state, err := handleCertificateSetup(cfg)
			if err == nil {
				t.Fatal("expected a refusal, got nil")
			}
			if state != certsStateNone {
				t.Errorf("state = %v, want certsStateNone", state)
			}
			for _, want := range []string{"a CA already exists", cfg.TLS.CertsDirectory, tc.wantMsg} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error lacks %q: %v", want, err)
				}
			}
			if strings.Contains(err.Error(), "certs generate") {
				t.Errorf("error must not advise `certs generate` over an existing CA: %v", err)
			}
			for name, content := range tc.files {
				got, readErr := os.ReadFile(filepath.Join(cfg.TLS.CertsDirectory, name))
				if readErr != nil || string(got) != content {
					t.Errorf("%s changed: %q (err %v), want %q", name, got, readErr, content)
				}
			}
			entries, _ := os.ReadDir(cfg.TLS.CertsDirectory)
			if len(entries) != len(tc.files) {
				t.Errorf("expected %d files, found %d: nothing may be generated beside an existing CA", len(tc.files), len(entries))
			}
		})
	}
}
