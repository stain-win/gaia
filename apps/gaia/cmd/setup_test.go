package cmd

import (
	"path/filepath"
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
