package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/internal/grpcclient"
)

// assertHintCommandsResolve feeds text through the same scanner TestHintsResolve
// uses and fails when a `gaia ...` command in it does not exist or is given
// arguments its cobra validator rejects. It also fails when the text names no
// gaia command at all, so a test cannot pass by scanning an empty hint.
func assertHintCommandsResolve(t *testing.T, text string) {
	t.Helper()
	invs := scanGaiaInvocations(text)
	if len(invs) == 0 {
		t.Fatalf("no gaia command found in %q", text)
	}
	for _, inv := range invs {
		phrase := "gaia " + strings.Join(inv.words, " ")
		if err := resolveGaiaCommand(inv.words); err != nil {
			t.Errorf("%q names `%s`, which does not exist: %v", text, phrase, err)
			continue
		}
		if err := validateGaiaArgs(inv); err != nil {
			t.Errorf("%q gives `%s` arguments cobra rejects: %v", text, phrase, err)
		}
	}
}

// joinedHints returns the hints of e as one string.
func joinedHints(e *GaiaError) string {
	return strings.Join(e.Hints, "\n")
}

// A plain error is shown as it is. No hint is guessed from its words.
func TestFormatErrorPlainErrorHasNoHint(t *testing.T) {
	const msg = "x509: certificate signed by unknown authority"
	got := FormatError(errors.New(msg))
	if !strings.Contains(got, msg) {
		t.Errorf("output lacks the error's own text:\n%s", got)
	}
	for _, added := range []string{"To fix this", "See:", "Error [", "Certificate validation failed"} {
		if strings.Contains(got, added) {
			t.Errorf("output adds %q to a plain error:\n%s", added, got)
		}
	}
}

func TestFormatErrorGaiaError(t *testing.T) {
	got := FormatError(NewGaiaError(ErrCodeDaemonOffline, "daemon gone", errors.New("dial refused")).
		WithHint("Start it").WithDocs("/operations"))
	for _, want := range []string{"[" + ErrCodeDaemonOffline + "]", "daemon gone", "Cause: dial refused", "1. Start it", "See: /operations"} {
		if !strings.Contains(got, want) {
			t.Errorf("output lacks %q:\n%s", want, got)
		}
	}
}

func TestWrapErrorExpiredCertHints(t *testing.T) {
	err := errors.New("x509: certificate has expired or is not yet valid: current time 2030-01-01T00:00:00Z is after 2029-01-01T00:00:00Z")
	got := wrapError(err)
	if got.Code != ErrCodeCertExpired {
		t.Fatalf("code = %s, want %s", got.Code, ErrCodeCertExpired)
	}
	hints := joinedHints(got)
	for _, want := range []string{"gaia certs create-server <hostname>", "gaia certs create-client <client-name> --admin"} {
		if !strings.Contains(hints, want) {
			t.Errorf("hints lack %q:\n%s", want, hints)
		}
	}
	if strings.Contains(hints, "certs generate") {
		t.Errorf("hints must not name `certs generate`:\n%s", hints)
	}
}

func TestWrapErrorUnknownAuthorityIsNotExpired(t *testing.T) {
	for _, msg := range []string{
		"x509: certificate signed by unknown authority",
		"tls: failed to verify certificate: x509: certificate signed by unknown authority (possibly because of \"x509: invalid signature\")",
	} {
		got := wrapError(errors.New(msg))
		if got.Code != ErrCodeCertInvalid {
			t.Errorf("wrapError(%q).Code = %s, want %s", msg, got.Code, ErrCodeCertInvalid)
		}
		if strings.Contains(joinedHints(got), "certs generate") {
			t.Errorf("hints for %q must not name `certs generate`", msg)
		}
	}
}

func TestWrapErrorCertNotFoundHints(t *testing.T) {
	got := wrapError(errors.New("client certificate not found: /x/app.crt"))
	if got.Code != ErrCodeCertNotFound {
		t.Fatalf("code = %s, want %s", got.Code, ErrCodeCertNotFound)
	}
	hints := joinedHints(got)
	for _, want := range []string{"gaia certs create-server <hostname>", "gaia certs create-client <client-name> --admin", "gaia setup"} {
		if !strings.Contains(hints, want) {
			t.Errorf("hints lack %q:\n%s", want, hints)
		}
	}
	if strings.Contains(hints, "certs generate") {
		t.Errorf("hints must not name `certs generate`:\n%s", hints)
	}
	// `gaia setup` is first-setup advice only.
	for _, h := range got.Hints {
		if strings.Contains(h, "gaia setup") && !strings.Contains(strings.ToLower(h), "first setup") {
			t.Errorf("hint %q offers `gaia setup` without saying it is for first setup", h)
		}
	}
}

func TestErrCertificateNotFoundHintsByType(t *testing.T) {
	const replaced = "invalidates every certificate issued from the old one"
	tests := []struct {
		certType string
		want     []string
		notWant  []string
		wantCost bool
	}{
		{"server", []string{"gaia certs create-server <hostname>"}, []string{"certs generate", "gaia setup"}, false},
		{"client", []string{"gaia certs create-client <client-name> --admin"}, []string{"certs generate", "gaia setup"}, false},
		{"CA", []string{"gaia setup"}, []string{"certs generate"}, true},
		{"mystery", []string{"gaia setup"}, []string{"certs generate"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.certType, func(t *testing.T) {
			got := ErrCertificateNotFound(tt.certType, "/x/file.crt")
			hints := joinedHints(got)
			for _, w := range tt.want {
				if !strings.Contains(hints, w) {
					t.Errorf("hints lack %q:\n%s", w, hints)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(hints, w) {
					t.Errorf("hints must not contain %q:\n%s", w, hints)
				}
			}
			if tt.wantCost && !strings.Contains(hints, replaced) {
				t.Errorf("hints lack the statement that a new CA %s:\n%s", replaced, hints)
			}
		})
	}
}

// TestCertHintCommandsResolve checks that every gaia command named in the
// certificate hints exists and passes its argument validator.
func TestCertHintCommandsResolve(t *testing.T) {
	cases := map[string]*GaiaError{
		"expired":           wrapError(errors.New("x509: certificate has expired or is not yet valid")),
		"unknown authority": wrapError(errors.New("x509: certificate signed by unknown authority")),
		"not found":         wrapError(errors.New("client certificate not found: /x/app.crt")),
		"type server":       ErrCertificateNotFound("server", "/x/server.crt"),
		"type client":       ErrCertificateNotFound("client", "/x/gaia_client.crt"),
		"type CA":           ErrCertificateNotFound("CA", "/x/ca.crt"),
	}
	for name, e := range cases {
		t.Run(name, func(t *testing.T) {
			for _, h := range e.Hints {
				if len(scanGaiaInvocations(h)) == 0 {
					continue // a hint that names no command has nothing to resolve
				}
				assertHintCommandsResolve(t, h)
			}
		})
	}
}

// TestAdminConnectionHintsResolve checks, for each state NewAdminConnection
// distinguishes, that every gaia command in its error text exists and passes
// its argument validator, and that the states where the CA exists or is
// unrecoverable here name no command that would replace it.
func TestAdminConnectionHintsResolve(t *testing.T) {
	states := []struct {
		name        string
		files       []string
		wantCommand bool
	}{
		{"nothing present", nil, true},
		{"CA present, admin files missing", []string{"ca.crt", "ca.key"}, true},
		{"ca.key without ca.crt", []string{"ca.key"}, true},
		{"ca.crt without ca.key", []string{"ca.crt"}, false},
	}
	for _, st := range states {
		t.Run(st.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, f := range st.files {
				if err := os.WriteFile(filepath.Join(dir, f), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			cfg := &config.Config{GaiaClientCertFile: "gaia_client.crt", GaiaClientKeyFile: "gaia_client.key"}
			cfg.TLS.CertsDirectory = dir
			cfg.TLS.CACert = "ca.crt"
			_, err := grpcclient.NewAdminConnection(cfg, nil)
			if err == nil {
				t.Fatal("NewAdminConnection succeeded, want a missing-file error")
			}
			text := err.Error()
			if !st.wantCommand {
				if n := len(scanGaiaInvocations(text)); n != 0 {
					t.Fatalf("expected no gaia command in %q, found %d", text, n)
				}
				return
			}
			assertHintCommandsResolve(t, text)
		})
	}
}
