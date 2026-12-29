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
