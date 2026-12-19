package tui

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

func newCertsTestModel() *model {
	cfg := config.NewDefaultConfig()
	return initialModel(cfg)
}

// TestGenerateCertsRefusesExistingCA: the access form must never replace a CA
// that is already in the chosen directory. It shows an error that names the
// directory and the remedy, and leaves every file as it was.
func TestGenerateCertsRefusesExistingCA(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
	}{
		{"CA certificate and key", map[string]string{"ca.crt": "CA-CERT-BYTES", "ca.key": "CA-KEY-BYTES"}},
		{"CA key only", map[string]string{"ca.key": "CA-KEY-BYTES"}},
		{"CA certificate only", map[string]string{"ca.crt": "CA-CERT-BYTES"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, content := range tc.files {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			m := newCertsTestModel()
			m.activeScreen = createCerts

			m.generateCerts(dir, "Test CA", "localhost", "gaia_client")

			if m.statusMessageType != msgError {
				t.Errorf("status type = %v, want msgError (message %q)", m.statusMessageType, m.statusMessage)
			}
			for _, want := range []string{dir, "A CA already exists", "gaia certs generate --force", "choose another output directory"} {
				if !strings.Contains(strings.ToLower(m.statusMessage), strings.ToLower(want)) {
					t.Errorf("message lacks %q: %s", want, m.statusMessage)
				}
			}
			for name, content := range tc.files {
				got, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil || string(got) != content {
					t.Errorf("%s changed: %q (err %v), want %q", name, got, err, content)
				}
			}
			entries, _ := os.ReadDir(dir)
			if len(entries) != len(tc.files) {
				t.Errorf("found %d files, want %d: nothing may be written beside an existing CA", len(entries), len(tc.files))
			}
		})
	}
}

// TestGenerateCertsRefusesUninspectableDirectory: a directory whose CA files
// cannot be stat'ed is not "empty"; the form refuses and writes nothing.
func TestGenerateCertsRefusesUninspectableDirectory(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX directory permissions that bind the current user")
	}
	dir := filepath.Join(t.TempDir(), "certs")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })

	m := newCertsTestModel()
	m.generateCerts(dir, "Test CA", "localhost", "gaia_client")

	if m.statusMessageType != msgError {
		t.Errorf("status type = %v, want msgError (message %q)", m.statusMessageType, m.statusMessage)
	}
	for _, want := range []string{dir, "Cannot tell whether a CA already exists", "No certificates were generated"} {
		if !strings.Contains(m.statusMessage, want) {
			t.Errorf("message lacks %q: %s", want, m.statusMessage)
		}
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("expected nothing written, found %v", entries)
	}
}

// TestGenerateCertsFreshDirectoryStillGenerates: the guard only refuses where a
// CA exists; a directory without one is generated into as before.
func TestGenerateCertsFreshDirectoryStillGenerates(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "fresh")
	m := newCertsTestModel()

	m.generateCerts(dir, "Test CA", "localhost", "gaia_client")

	if m.statusMessageType != msgSuccess {
		t.Fatalf("status type = %v, want msgSuccess (message %q)", m.statusMessageType, m.statusMessage)
	}
	for _, name := range []string{"ca.crt", "ca.key", "server.crt", "gaia_client.crt"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("expected %s to be generated: %v", name, err)
		}
	}
}
