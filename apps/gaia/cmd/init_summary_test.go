package cmd

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/daemon"
)

// gaiaCommandLines returns, for each line of text that names the gaia binary,
// the command as printed: everything from `gaia ` to the end of the line.
func gaiaCommandLines(text string) []string {
	var out []string
	for _, line := range strings.Split(text, "\n") {
		if i := strings.Index(line, "gaia "); i >= 0 {
			out = append(out, strings.TrimSpace(line[i:]))
		}
	}
	return out
}

// containsLine reports whether lines holds want exactly.
func containsLine(lines []string, want string) bool {
	for _, l := range lines {
		if l == want {
			return true
		}
	}
	return false
}

// runnableCreateServer is the one create-server line init may print: the
// command needs a hostname, and localhost is the name init itself gives the
// server certificate (GO-01).
const runnableCreateServer = "gaia certs create-server localhost"

// TestCertsSummaryLines pins the certificate block of the `gaia init` success
// summary. It must tell the truth in every outcome: certificates generated
// now, existing certificates reused, an existing CA without a server
// certificate, certificates skipped on request, and none at all.
// Reusing existing certificates used to print "Status: Not generated", which
// sent a reader off to regenerate certificates that were already fine.
func TestCertsSummaryLines(t *testing.T) {
	const dir = "/srv/gaia/certs"

	tests := []struct {
		name        string
		state       certsState
		wantAll     []string
		wantAbsent  []string
		wantSection string
	}{
		{
			name:        "generated",
			state:       certsStateGenerated,
			wantAll:     []string{"Generated", dir, "ca.key"},
			wantAbsent:  []string{"Not generated", "Reused"},
			wantSection: "Certificates",
		},
		{
			name:        "reused",
			state:       certsStateReused,
			wantAll:     []string{"Reused existing certificates in " + dir},
			wantAbsent:  []string{"Not generated", "Generated", "gaia certs generate"},
			wantSection: "Certificates",
		},
		{
			name:        "none",
			state:       certsStateNone,
			wantAll:     []string{"Not generated", "gaia certs generate"},
			wantAbsent:  []string{"Reused", "Generated"},
			wantSection: "Certificates",
		},
		{
			name:        "skipped",
			state:       certsStateSkipped,
			wantAll:     []string{"Skipped (--skip-certs)", "gaia certs generate"},
			wantAbsent:  []string{"Not generated", "Reused", "Generated"},
			wantSection: "Certificates",
		},
		{
			name:        "ca only",
			state:       certsStateCAOnly,
			wantAll:     []string{"CA files found", "server certificate missing", dir, runnableCreateServer, "DNS name"},
			wantAbsent:  []string{"Not generated", "Reused", "Generated", "gaia certs generate"},
			wantSection: "Certificates",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := certsSummaryLines(tt.state, dir, certsDetail{})
			if len(lines) == 0 {
				t.Fatal("certsSummaryLines returned no lines")
			}
			if lines[0] != tt.wantSection {
				t.Errorf("first line = %q, want the section heading %q", lines[0], tt.wantSection)
			}
			joined := strings.Join(lines, "\n")
			for _, want := range tt.wantAll {
				if !strings.Contains(joined, want) {
					t.Errorf("summary lacks %q:\n%s", want, joined)
				}
			}
			for _, absent := range tt.wantAbsent {
				if strings.Contains(joined, absent) {
					t.Errorf("summary must not contain %q:\n%s", absent, joined)
				}
			}
			if tt.state == certsStateCAOnly && !containsLine(gaiaCommandLines(joined), runnableCreateServer) {
				t.Errorf("summary lacks the exact line %q:\n%s", runnableCreateServer, joined)
			}
		})
	}
}

// TestInitNextSteps asserts the next-steps block names only runnable commands:
// start, client registration with an output directory and a policy, and secret
// import. The non-existent `gaia secrets add` must not come back, and every
// command in the block must resolve in the Cobra tree.
func TestInitNextSteps(t *testing.T) {
	lines := initNextSteps()
	if len(lines) == 0 {
		t.Fatal("initNextSteps returned no lines")
	}
	joined := strings.Join(lines, "\n")

	for _, want := range []string{
		"gaia start",
		"gaia clients register my-app -o ./my-app-creds --policy policy.json",
		"gaia secrets import secrets.json",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("next steps lack %q:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "secrets add") {
		t.Errorf("next steps still name the non-existent `gaia secrets add`:\n%s", joined)
	}

	commands := 0
	for _, line := range lines {
		for _, args := range extractGaiaCommands(line) {
			commands++
			if err := resolveGaiaCommand(args); err != nil {
				t.Errorf("next step %q names `gaia %s`, which does not exist: %v", line, strings.Join(args, " "), err)
			}
		}
	}
	if commands < 3 {
		t.Errorf("found %d gaia commands in the next steps, want at least 3", commands)
	}
}

// TestInitDocumentationLines asserts the closing block names the docs site this
// build points at, and no README: the READMEs only point at the site.
func TestInitDocumentationLines(t *testing.T) {
	joined := strings.Join(initDocumentationLines(), "\n")
	if !strings.Contains(joined, daemon.DocsHost()) {
		t.Errorf("documentation lines lack the docs host %q:\n%s", daemon.DocsHost(), joined)
	}
	if strings.Contains(joined, "README") {
		t.Errorf("documentation lines still send the reader to a README:\n%s", joined)
	}
}

// certsTestConfig returns a config whose certs directory is a fresh temp dir
// with the default certificate file names.
func certsTestConfig(t *testing.T) *config.Config {
	t.Helper()
	cfg := &config.Config{}
	cfg.TLS.CertsDirectory = t.TempDir()
	cfg.TLS.CACert = "ca.crt"
	cfg.TLS.ServerCert = "server.crt"
	return cfg
}

// touchCertFiles writes empty placeholder files; certsOnDisk only stats them.
func touchCertFiles(t *testing.T, dir string, names ...string) {
	t.Helper()
	for _, name := range names {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
}

// TestCertsOnDisk pins how the init certificate step reads the certs
// directory: a CA certificate or CA key means a CA exists, and a CA must never
// be treated as absent. `gaia init --skip-certs` over a populated directory
// used to report "Not generated" and recommend `gaia certs generate`, which
// regenerates the CA and invalidates every issued client bundle (WR-17).
func TestCertsOnDisk(t *testing.T) {
	tests := []struct {
		name    string
		files   []string
		skipped bool
		want    certsState
	}{
		{"ca and server cert", []string{"ca.crt", "server.crt"}, true, certsStateReused},
		{"ca, ca key and server cert", []string{"ca.crt", "ca.key", "server.crt"}, false, certsStateReused},
		{"ca cert only", []string{"ca.crt"}, true, certsStateCAIncomplete},
		{"ca key only", []string{"ca.key"}, true, certsStateCAIncomplete},
		{"ca key and server cert without ca cert", []string{"ca.key", "server.crt"}, false, certsStateCAIncomplete},
		{"ca cert and key without server cert", []string{"ca.crt", "ca.key"}, false, certsStateCAOnly},
		{"server cert without a CA, skipped", []string{"server.crt"}, true, certsStateSkipped},
		{"empty dir, skipped", nil, true, certsStateSkipped},
		{"empty dir, not skipped", nil, false, certsStateNone},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := certsTestConfig(t)
			touchCertFiles(t, cfg.TLS.CertsDirectory, tt.files...)
			if got, _ := certsOnDisk(cfg, tt.skipped); got != tt.want {
				t.Errorf("certsOnDisk = %d, want %d", got, tt.want)
			}
		})
	}

	t.Run("missing directory", func(t *testing.T) {
		cfg := certsTestConfig(t)
		cfg.TLS.CertsDirectory = filepath.Join(cfg.TLS.CertsDirectory, "absent")
		if got, _ := certsOnDisk(cfg, true); got != certsStateSkipped {
			t.Errorf("certsOnDisk over a missing directory = %d, want skipped (%d)", got, certsStateSkipped)
		}
	})

	t.Run("honours configured file names", func(t *testing.T) {
		cfg := certsTestConfig(t)
		cfg.TLS.CACert = "root.pem"
		cfg.TLS.ServerCert = "srv.pem"
		touchCertFiles(t, cfg.TLS.CertsDirectory, "root.pem", "srv.pem")
		if got, _ := certsOnDisk(cfg, true); got != certsStateReused {
			t.Errorf("certsOnDisk with custom names = %d, want reused (%d)", got, certsStateReused)
		}
	})
}

// TestCertsAdviceNeverRegeneratesExistingCA is the WR-17 invariant: for every
// state in which a CA was seen on disk, neither the success summary nor the
// decline hint may recommend `gaia certs generate`.
func TestCertsAdviceNeverRegeneratesExistingCA(t *testing.T) {
	const dir = "/srv/gaia/certs"
	for _, state := range []certsState{certsStateReused, certsStateCAOnly, certsStateCAIncomplete, certsStateUnreadable} {
		summary := strings.Join(certsSummaryLines(state, dir, certsDetail{}), "\n")
		if strings.Contains(summary, "certs generate") {
			t.Errorf("state %d summary recommends `gaia certs generate` with a CA present:\n%s", state, summary)
		}
		if hint := certsDeclineHint(state, certsDetail{}); strings.Contains(hint, "certs generate") {
			t.Errorf("state %d decline hint recommends `gaia certs generate` with a CA present: %q", state, hint)
		}
	}
	if hint := certsDeclineHint(certsStateNone, certsDetail{}); !strings.Contains(hint, "gaia certs generate") {
		t.Errorf("decline hint with no CA = %q, want it to name `gaia certs generate`", hint)
	}
	hint := certsDeclineHint(certsStateCAOnly, certsDetail{})
	if !containsLine(gaiaCommandLines(hint), runnableCreateServer) {
		t.Errorf("decline hint with a CA = %q, want the exact line %q", hint, runnableCreateServer)
	}
	for _, l := range gaiaCommandLines(hint) {
		if l == "gaia certs create-server" {
			t.Errorf("decline hint prints the bare command, which needs a hostname: %q", hint)
		}
	}
}

// TestCertsUnreadableAndIncompleteStates pins GO-05: a certs directory init
// cannot inspect must not read as "no CA" (that advised `gaia certs generate`
// over a CA it merely failed to see), and a CA with one of its two files
// missing must not read as "CA found, no server certificate".
func TestCertsUnreadableAndIncompleteStates(t *testing.T) {
	const dir = "/srv/gaia/certs"

	t.Run("unreadable directory", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("root can search a mode 0000 directory")
		}
		cfg := certsTestConfig(t)
		touchCertFiles(t, cfg.TLS.CertsDirectory, "ca.crt", "ca.key")
		if err := os.Chmod(cfg.TLS.CertsDirectory, 0o000); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		t.Cleanup(func() { _ = os.Chmod(cfg.TLS.CertsDirectory, 0o700) })

		for _, skipped := range []bool{true, false} {
			state, detail := certsOnDisk(cfg, skipped)
			if state != certsStateUnreadable {
				t.Fatalf("certsOnDisk(skipped=%v) = %d, want unreadable (%d)", skipped, state, certsStateUnreadable)
			}
			if detail.Err == nil || !errors.Is(detail.Err, fs.ErrPermission) {
				t.Errorf("detail.Err = %v, want a wrapped permission error", detail.Err)
			}
		}

		_, detail := certsOnDisk(cfg, true)
		summary := strings.Join(certsSummaryLines(certsStateUnreadable, cfg.TLS.CertsDirectory, detail), "\n")
		for _, want := range []string{cfg.TLS.CertsDirectory, "permission denied"} {
			if !strings.Contains(summary, want) {
				t.Errorf("summary lacks %q:\n%s", want, summary)
			}
		}
		if strings.Contains(summary, "gaia certs") {
			t.Errorf("summary names a `gaia certs` command for a directory init could not inspect:\n%s", summary)
		}
		hint := certsDeclineHint(certsStateUnreadable, detail)
		if strings.Contains(hint, "gaia certs") || !strings.Contains(hint, "permission denied") {
			t.Errorf("decline hint = %q, want the error and no `gaia certs` command", hint)
		}
	})

	t.Run("a file where the directory should be", func(t *testing.T) {
		cfg := certsTestConfig(t)
		file := filepath.Join(cfg.TLS.CertsDirectory, "not-a-dir")
		touchCertFiles(t, cfg.TLS.CertsDirectory, "not-a-dir")
		cfg.TLS.CertsDirectory = file
		if state, detail := certsOnDisk(cfg, false); state != certsStateUnreadable || detail.Err == nil {
			t.Errorf("certsOnDisk = %d, %v; want unreadable with an error", state, detail.Err)
		}
	})

	incomplete := []struct {
		name    string
		files   []string
		missing string
	}{
		{"ca key and server cert without ca cert", []string{"ca.key", "server.crt"}, "ca.crt"},
		{"ca cert alone", []string{"ca.crt"}, "ca.key"},
	}
	for _, tt := range incomplete {
		t.Run(tt.name, func(t *testing.T) {
			cfg := certsTestConfig(t)
			touchCertFiles(t, cfg.TLS.CertsDirectory, tt.files...)
			state, detail := certsOnDisk(cfg, false)
			if state != certsStateCAIncomplete || detail.MissingCA != tt.missing {
				t.Fatalf("certsOnDisk = %d, %+v; want incomplete CA missing %q", state, detail, tt.missing)
			}
			summary := strings.Join(certsSummaryLines(state, dir, detail), "\n")
			for _, want := range []string{"incomplete", tt.missing, "backup"} {
				if !strings.Contains(summary, want) {
					t.Errorf("summary lacks %q:\n%s", want, summary)
				}
			}
			if strings.Contains(summary, "no server certificate") || strings.Contains(summary, "server certificate missing") {
				t.Errorf("summary claims a complete CA that lacks only a server certificate:\n%s", summary)
			}
			hint := certsDeclineHint(state, detail)
			for _, text := range []string{summary, hint} {
				if strings.Contains(text, "gaia certs") {
					t.Errorf("incomplete-CA text offers a `gaia certs` command:\n%s", text)
				}
			}
			if !strings.Contains(hint, tt.missing) {
				t.Errorf("decline hint = %q, want it to name %s", hint, tt.missing)
			}
		})
	}

	t.Run("complete CA without server cert stays CA-only", func(t *testing.T) {
		cfg := certsTestConfig(t)
		touchCertFiles(t, cfg.TLS.CertsDirectory, "ca.crt", "ca.key")
		state, _ := certsOnDisk(cfg, false)
		if state != certsStateCAOnly {
			t.Fatalf("certsOnDisk = %d, want CA-only (%d)", state, certsStateCAOnly)
		}
		summary := strings.Join(certsSummaryLines(state, dir, certsDetail{}), "\n")
		if !containsLine(gaiaCommandLines(summary), runnableCreateServer) {
			t.Errorf("summary lacks the exact line %q:\n%s", runnableCreateServer, summary)
		}
	})
}
