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
// directory and the remedy, and leaves every file as it was. The remedy acts on
// the directory that was inspected: both commands carry --output-dir with that
// directory, quoted so that it survives a paste into a shell (RO-02).
func TestGenerateCertsRefusesExistingCA(t *testing.T) {
	cases := []struct {
		name  string
		dir   string // directory below t.TempDir()
		files map[string]string
		// quoted is the form the directory takes on a command line.
		quoted func(dir string) string
	}{
		{"CA certificate and key", "certs", map[string]string{"ca.crt": "CA-CERT-BYTES", "ca.key": "CA-KEY-BYTES"}, func(d string) string { return d }},
		{"CA key only", "certs", map[string]string{"ca.key": "CA-KEY-BYTES"}, func(d string) string { return d }},
		{"CA certificate only", "certs", map[string]string{"ca.crt": "CA-CERT-BYTES"}, func(d string) string { return d }},
		{"directory with a space", "my certs", map[string]string{"ca.crt": "CA-CERT-BYTES", "ca.key": "CA-KEY-BYTES"}, func(d string) string { return "'" + d + "'" }},
		{"directory with an apostrophe", "o'brien", map[string]string{"ca.crt": "CA-CERT-BYTES", "ca.key": "CA-KEY-BYTES"}, func(d string) string { return "'" + strings.ReplaceAll(d, "'", `'\''`) + "'" }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), tc.dir)
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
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
			q := tc.quoted(dir)
			for _, want := range []string{
				"A CA already exists in " + dir + " (",
				"choose another output directory",
				"gaia certs create-server <hostname> --output-dir " + q,
				"gaia certs generate --force --output-dir " + q,
				"--force replaces the CA and invalidates every certificate issued from it",
			} {
				if !strings.Contains(m.statusMessage, want) && !strings.Contains(strings.ToLower(m.statusMessage), strings.ToLower(want)) {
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

// TestGenerateCertsRefusalNamesResolvedDirectory: a relative path typed into the
// form is inspected relative to the working directory, so the message names the
// absolute directory that was inspected, not the text typed.
func TestGenerateCertsRefusalNamesResolvedDirectory(t *testing.T) {
	base := t.TempDir()
	t.Chdir(base)
	if err := os.Mkdir("certs", 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join("certs", "ca.key"), []byte("CA-KEY-BYTES"), 0o600); err != nil {
		t.Fatal(err)
	}
	want, err := filepath.Abs("certs")
	if err != nil {
		t.Fatal(err)
	}
	m := newCertsTestModel()

	m.generateCerts("./certs", "Test CA", "localhost", "gaia_client")

	for _, wantText := range []string{"A CA already exists in " + want + " (", "gaia certs generate --force --output-dir " + want} {
		if !strings.Contains(m.statusMessage, wantText) {
			t.Errorf("message lacks %q: %s", wantText, m.statusMessage)
		}
	}
	if strings.Contains(m.statusMessage, "./certs") {
		t.Errorf("message names the typed path, not the resolved directory: %s", m.statusMessage)
	}
}

// TestGenerateCertsRefusesBlankOutputDirectory: a blank Output Directory must
// not silently mean the working directory. It is refused like the other
// required fields of the TUI forms ("<field> is required"); nothing is
// inspected or written, even where the working directory holds a CA.
func TestGenerateCertsRefusesBlankOutputDirectory(t *testing.T) {
	cases := []struct {
		name    string
		path    string
		withCA  bool
		wantNot string
	}{
		{"empty, working directory holds a CA", "", true, "A CA already exists in  ("},
		{"spaces, working directory holds a CA", "   ", true, "A CA already exists in"},
		{"empty, working directory is empty", "", false, "generated successfully"},
		{"tab, working directory is empty", "\t", false, "generated successfully"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cwd := t.TempDir()
			t.Chdir(cwd)
			if tc.withCA {
				for _, name := range []string{"ca.crt", "ca.key"} {
					if err := os.WriteFile(name, []byte("CA-BYTES"), 0o600); err != nil {
						t.Fatal(err)
					}
				}
			}
			before, _ := os.ReadDir(cwd)
			m := newCertsTestModel()

			m.generateCerts(tc.path, "Test CA", "localhost", "gaia_client")

			if m.statusMessageType != msgError {
				t.Errorf("status type = %v, want msgError (message %q)", m.statusMessageType, m.statusMessage)
			}
			if !strings.Contains(m.statusMessage, "Enter an output directory") {
				t.Errorf("message does not ask for a directory: %s", m.statusMessage)
			}
			if strings.Contains(m.statusMessage, tc.wantNot) {
				t.Errorf("message contains %q: %s", tc.wantNot, m.statusMessage)
			}
			if after, _ := os.ReadDir(cwd); len(after) != len(before) {
				t.Errorf("working directory changed: %d entries before, %d after", len(before), len(after))
			}
		})
	}
}

// TestValidateOutputDir: the form refuses a blank Output Directory before it
// completes, the same way the other forms refuse a blank required field.
func TestValidateOutputDir(t *testing.T) {
	for _, tc := range []struct {
		in      string
		wantErr bool
	}{
		{"", true}, {" ", true}, {"\t\n", true},
		{"./certs", false}, {"/srv/staging/certs", false}, {"my certs", false},
	} {
		if err := validateOutputDir(tc.in); (err != nil) != tc.wantErr {
			t.Errorf("validateOutputDir(%q) = %v, wantErr %v", tc.in, err, tc.wantErr)
		}
	}
}

// TestQuoteShellArg: a directory is quoted only when a shell would otherwise
// split or expand it, and the quoting round-trips.
func TestQuoteShellArg(t *testing.T) {
	for _, tc := range []struct {
		in, posix, windows string
	}{
		{"/srv/staging/certs", "/srv/staging/certs", "/srv/staging/certs"},
		{"/srv/my certs", "'/srv/my certs'", `"/srv/my certs"`},
		{"/srv/o'brien", `'/srv/o'\''brien'`, `"/srv/o'brien"`},
		{"/srv/$HOME/x", "'/srv/$HOME/x'", `"/srv/$HOME/x"`},
		{`C:\Program Files\gaia`, `'C:\Program Files\gaia'`, `"C:\Program Files\gaia"`},
		{"/srv/a;b", "'/srv/a;b'", `"/srv/a;b"`},
	} {
		if got := quoteShellArg(tc.in, false); got != tc.posix {
			t.Errorf("quoteShellArg(%q, posix) = %s, want %s", tc.in, got, tc.posix)
		}
		if got := quoteShellArg(tc.in, true); got != tc.windows {
			t.Errorf("quoteShellArg(%q, windows) = %s, want %s", tc.in, got, tc.windows)
		}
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
