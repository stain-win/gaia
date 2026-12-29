package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/internal/errorcatalog"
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

// The two daemon errors print the fix of their rows (D-13).
func TestDaemonErrorsPrintTheirRows(t *testing.T) {
	for _, row := range []struct {
		id    string
		err   *GaiaError
		first string
	}{
		{"cli-daemon-offline", ErrDaemonOffline(), "Start the daemon with gaia start."},
		{"cli-daemon-locked", ErrDaemonLocked(), "Unlock it with gaia unlock."},
	} {
		t.Run(row.id, func(t *testing.T) {
			want, err := errorcatalog.Hints(row.id, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(row.err.Hints, want) {
				t.Errorf("hints = %q, the row says %q", row.err.Hints, want)
			}
			if got := FormatError(row.err); !strings.Contains(got, "1. "+row.first) {
				t.Errorf("output lacks %q:\n%s", row.first, got)
			}
		})
	}
}

// changeRow makes the hints of this test come from a table whose row id has fix.
func changeRow(t *testing.T, id string, fix ...string) {
	t.Helper()
	entries, err := errorcatalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(entries, func(e errorcatalog.Entry) bool { return e.ID == id })
	if i < 0 {
		t.Fatalf("no row %s", id)
	}
	entries[i].Fix = fix
	saved := rowHints
	t.Cleanup(func() { rowHints = saved })
	rowHints = func(id string, values map[string]string) ([]string, error) {
		return errorcatalog.HintsFrom(entries, id, values)
	}
}

func TestChangedRowChangesThePrintedBox(t *testing.T) {
	changeRow(t, "cli-daemon-locked", "Say `open sesame`.")
	got := FormatError(ErrDaemonLocked())
	if !strings.Contains(got, "1. Say open sesame.") {
		t.Errorf("output does not follow the changed row:\n%s", got)
	}
}

// A row that cannot be read never costs the user the message.
func TestUnreadableRowKeepsTheMessage(t *testing.T) {
	saved := rowHints
	t.Cleanup(func() { rowHints = saved })
	rowHints = func(string, map[string]string) ([]string, error) { return nil, errors.New("no such row") }
	got := FormatError(ErrDaemonLocked())
	if !strings.Contains(got, "Gaia daemon is locked - secrets are not accessible") || strings.Contains(got, "To fix this") {
		t.Errorf("want the message and no hints:\n%s", got)
	}
}

// Text from a file or the network cannot drive the terminal.
func TestErrorTextShowsControlCharacters(t *testing.T) {
	e := NewGaiaError(ErrCodeNetwork, "tag v1\x1b]0;x\a", errors.New("first line\nsecond\u009b31m\r\x1b[2J")).
		WithHint("run \x1b[8m this")
	for _, got := range []string{FormatError(e), e.Error(), FormatError(errors.New("plain \x1b[2J"))} {
		if strings.ContainsAny(got, "\x1b\a\r\u009b") {
			t.Errorf("a control character reaches the terminal: %q", got)
		}
	}
	if got := FormatError(e); !strings.Contains(got, "first line") || !strings.Contains(got, `second\u009b31m`) {
		t.Errorf("the cause lost its text:\n%s", got)
	}
}
