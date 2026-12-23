package daemon

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

func TestInitializeDB_ChecksPassphraseStrength(t *testing.T) {
	for _, tc := range []struct {
		name, passphrase string
		unsafe, wantErr  bool
	}{
		{name: "empty", passphrase: "", wantErr: true},
		{name: "trivial", passphrase: "123", wantErr: true},
		{name: "strong", passphrase: "StrongTestPassphrase123!"},
		{name: "trivial in unsafe mode", passphrase: "123", unsafe: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.NewDefaultConfig()
			cfg.Daemon.DBFile = filepath.Join(t.TempDir(), "gaia.db")
			cfg.UnsafeMode = tc.unsafe

			err := NewDaemon(cfg).InitializeDB(tc.passphrase)
			if (err != nil) != tc.wantErr {
				t.Fatalf("InitializeDB = %v, want error %v", err, tc.wantErr)
			}
			if _, statErr := os.Stat(cfg.Daemon.DBFile); tc.wantErr != os.IsNotExist(statErr) {
				t.Errorf("database file: %v, want it absent %v", statErr, tc.wantErr)
			}
		})
	}
}
