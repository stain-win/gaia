package daemon

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
)

// TestUnlockDB_OnUnlockedDaemon verifies that an unlock request on a daemon that
// is already unlocked, whatever its result, leaves the daemon able to serve and
// store secrets.
func TestUnlockDB_OnUnlockedDaemon(t *testing.T) {
	const passphrase = "correct-test-passphrase-12345"
	regular := func(t *testing.T) (*Daemon, string) { return setupTestDaemon(t, passphrase), passphrase }
	ephemeral := func(t *testing.T) (*Daemon, string) { return setupTestDaemonEphemeral(t), "dev" }

	tests := []struct {
		name     string
		setup    func(*testing.T) (*Daemon, string)
		wrong    bool
		breakCA  bool
		wantErr  bool
		wantIsPP bool
	}{
		{name: "wrong passphrase", setup: regular, wrong: true, wantErr: true, wantIsPP: true},
		{name: "wrong passphrase, ephemeral", setup: ephemeral, wrong: true, wantErr: true, wantIsPP: true},
		{name: "correct passphrase", setup: regular},
		{name: "correct passphrase, ephemeral", setup: ephemeral},
		{name: "correct passphrase, CA key unreadable", setup: regular, breakCA: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, pass := tt.setup(t)
			defer d.LockDB()
			if err := d.RegisterClient("app"); err != nil {
				t.Fatalf("RegisterClient before the unlock: %v", err)
			}
			if err := d.AddSecret("app", "app", "before", "value-before"); err != nil {
				t.Fatalf("AddSecret before the unlock: %v", err)
			}
			if tt.breakCA {
				if err := os.Remove(filepath.Join(d.config.TLS.CertsDirectory, "ca.key")); err != nil {
					t.Fatal(err)
				}
			}
			if tt.wrong {
				pass = "wrong-passphrase"
			}

			err := d.UnlockDB(pass)
			if (err != nil) != tt.wantErr {
				t.Fatalf("UnlockDB error = %v, want an error: %v", err, tt.wantErr)
			}
			if tt.wantIsPP && !errors.Is(err, gaiaerrors.ErrInvalidPassphrase) {
				t.Errorf("UnlockDB error = %v, want ErrInvalidPassphrase", err)
			}

			if d.locked() {
				t.Error("the daemon is locked after the unlock request")
			}
			if d.caCert == nil || d.caKey == nil {
				t.Error("the CA credentials are gone after the unlock request")
			}
			got, err := d.GetSecret("app", "app", "before")
			if err != nil || got != "value-before" {
				t.Errorf("GetSecret = %q, %v; want the value stored before", got, err)
			}
			if err := d.AddSecret("app", "app", "after", "value-after"); err != nil {
				t.Errorf("AddSecret after the unlock: %v", err)
			}
		})
	}
}
