package cmd

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// TestCreateDirectoriesWithProgress_CreatesAt0700 verifies WR-04's fix: the
// db/certs/log directories setup creates are 0700, not the looser 0755 that
// let any local user enumerate gaia.db/cert/key/log filenames and mtimes.
func TestCreateDirectoriesWithProgress_CreatesAt0700(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = filepath.Join(tmpDir, "db", "gaia.db")
	cfg.TLS.CertsDirectory = filepath.Join(tmpDir, "certs")
	cfg.Log.FilePath = filepath.Join(tmpDir, "logs", "gaia.log")

	if err := createDirectoriesWithProgress(cfg); err != nil {
		t.Fatalf("createDirectoriesWithProgress: %v", err)
	}

	assertDirMode0700(t, filepath.Dir(cfg.Daemon.DBFile))
	assertDirMode0700(t, cfg.TLS.CertsDirectory)
	assertDirMode0700(t, filepath.Dir(cfg.Log.FilePath))
}

// setupCAFile is a file placed in the certificates directory of a setup CA
// guard test, with content the test later compares byte for byte.
type setupCAFile struct {
	name    string
	content string
}

// TestGenerateCertificatesWithProgress_CAGuard pins that `gaia setup` never
// replaces CA material it can see, or cannot rule out, in its certificates
// directory: with no CA it generates, with a CA certificate it reuses it as
// before, and with a lone ca.key or an uninspectable path it refuses and
// leaves every file as it was.
func TestGenerateCertificatesWithProgress_CAGuard(t *testing.T) {
	tests := []struct {
		name string
		// files are written into the certificates directory before the call.
		files []setupCAFile
		// wantErr is "" when setup must succeed, otherwise a substring of the
		// refusal message.
		wantErr string
		// wantGenerated is true when the call must have issued a fresh CA, a
		// server certificate and a client certificate.
		wantGenerated bool
	}{
		{
			name:          "no CA generates",
			wantGenerated: true,
		},
		{
			name:  "complete CA is reused",
			files: []setupCAFile{{"ca.crt", "existing ca certificate"}, {"ca.key", "existing ca key"}},
		},
		{
			name:  "CA certificate without key is reused as before",
			files: []setupCAFile{{"ca.crt", "existing ca certificate"}},
		},
		{
			name:    "CA key without certificate is refused",
			files:   []setupCAFile{{"ca.key", "existing ca key"}},
			wantErr: "ca.crt is missing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := config.NewDefaultConfig()
			cfg.TLS.CertsDirectory = dir
			for _, f := range tt.files {
				if err := os.WriteFile(filepath.Join(dir, f.name), []byte(f.content), 0600); err != nil {
					t.Fatal(err)
				}
			}

			err := generateCertificatesWithProgress(cfg)

			if tt.wantErr != "" {
				assertSetupCARefusal(t, err, tt.wantErr)
			} else if err != nil {
				t.Fatalf("generateCertificatesWithProgress: %v", err)
			}

			for _, f := range tt.files {
				got, rerr := os.ReadFile(filepath.Join(dir, f.name))
				if rerr != nil || string(got) != f.content {
					t.Errorf("%s changed: %q (read error %v), want %q", f.name, got, rerr, f.content)
				}
			}
			names := listSetupCADir(t, dir)
			if tt.wantGenerated {
				for _, want := range []string{"ca.crt", "ca.key", cfg.TLS.ServerCert, "gaia_client.crt"} {
					if !slices.Contains(names, want) {
						t.Errorf("%s was not generated; directory holds %v", want, names)
					}
				}
			} else if len(names) != len(tt.files) {
				t.Errorf("files appeared or vanished: directory holds %v, want only the %d placed files", names, len(tt.files))
			}
		})
	}
}

// TestGenerateCertificatesWithProgress_UninspectableDirectoryRefused pins that
// a certificates directory setup cannot look into is never read as "no CA":
// the call refuses, names the path and the underlying error, and writes nothing.
func TestGenerateCertificatesWithProgress_UninspectableDirectoryRefused(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read any directory")
	}
	dir := filepath.Join(t.TempDir(), "certs")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	cfg := config.NewDefaultConfig()
	cfg.TLS.CertsDirectory = dir
	if err := os.Chmod(dir, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0700) })

	err := generateCertificatesWithProgress(cfg)

	assertSetupCARefusal(t, err, "could not be inspected")
	var ge *GaiaError
	if errors.As(err, &ge) && !strings.Contains(ge.Message, filepath.Join(dir, "ca.crt")) {
		t.Errorf("refusal does not name the path that could not be inspected: %q", ge.Message)
	}
	if !errors.Is(err, fs.ErrPermission) {
		t.Errorf("refusal does not wrap the inspection error (%%w): %v", err)
	}
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if names := listSetupCADir(t, dir); len(names) != 0 {
		t.Errorf("the refused call wrote %v", names)
	}
}

// assertSetupCARefusal checks that err is a CA_EXISTS GaiaError whose message
// contains want and says nothing was created or replaced.
func assertSetupCARefusal(t *testing.T, err error, want string) {
	t.Helper()
	var ge *GaiaError
	if !errors.As(err, &ge) || ge.Code != ErrCodeCAExists {
		t.Fatalf("want a %s refusal, got %#v", ErrCodeCAExists, err)
	}
	for _, s := range []string{want, "No certificate was created or replaced"} {
		if !strings.Contains(ge.Message, s) {
			t.Errorf("refusal message lacks %q: %q", s, ge.Message)
		}
	}
}

// TestSetupCertificateStepKeepsCARefusal pins that the setup wizard reports the
// refusal itself, not the generic "Setup failed during certificate generation":
// Execute prints only the message text of the error it receives.
func TestSetupCertificateStepKeepsCARefusal(t *testing.T) {
	refusal := NewGaiaError(ErrCodeCAExists, "a CA problem", nil)
	if got := setupCertificateStepError(refusal); got != error(refusal) {
		t.Errorf("a CA_EXISTS refusal was re-wrapped: %v", got)
	}
	other := errors.New("boom")
	var ge *GaiaError
	if got := setupCertificateStepError(other); !errors.As(got, &ge) || !errors.Is(got, other) {
		t.Errorf("another failure is not wrapped as a setup error: %v", got)
	}
}

// listSetupCADir returns the names of the entries in dir.
func listSetupCADir(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}
