package cmd

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// TestRotatePasswordCmd_UnsafeFlagsRegistered verifies WR-02's fix: --unsafe
// and --dir are registered on rotate-password, mirroring start/dev/init.
func TestRotatePasswordCmd_UnsafeFlagsRegistered(t *testing.T) {
	unsafeFlag := rotatePasswordCmd.Flags().Lookup("unsafe")
	if unsafeFlag == nil {
		t.Fatal("expected rotate-password to register a --unsafe flag")
	}
	if unsafeFlag.DefValue != "false" {
		t.Errorf("--unsafe default = %q, want %q", unsafeFlag.DefValue, "false")
	}

	dirFlag := rotatePasswordCmd.Flags().Lookup("dir")
	if dirFlag == nil {
		t.Fatal("expected rotate-password to register a --dir flag")
	}
}

// TestRotatePasswordCmd_UnsafeModeResolvesConfig verifies that setting
// --unsafe (rotateUnsafeMode) and --dir (the shared unsafeDir var) resolves
// cfg.UnsafeMode and points cfg.TLS.CertsDirectory inside the target unsafe
// dev daemon's directory — required both to dial the daemon (its certs live
// under <dir>/certs, not the safe-mode default) and to reach the daemon's
// own unsafe-mode strength-validation bypass from the CLI (WR-02).
func TestRotatePasswordCmd_UnsafeModeResolvesConfig(t *testing.T) {
	savedUnsafeDir := unsafeDir
	savedRotateUnsafeMode := rotateUnsafeMode
	t.Cleanup(func() {
		unsafeDir = savedUnsafeDir
		rotateUnsafeMode = savedRotateUnsafeMode
	})

	dir := filepath.Join(t.TempDir(), "dev")
	unsafeDir = dir
	rotateUnsafeMode = true

	cfg := config.NewDefaultConfig()
	if !rotateUnsafeMode {
		t.Fatal("test setup: rotateUnsafeMode should be true")
	}
	if err := configureUnsafeMode(cfg); err != nil {
		t.Fatalf("configureUnsafeMode: %v", err)
	}

	if !cfg.UnsafeMode {
		t.Error("expected cfg.UnsafeMode to be true after configureUnsafeMode")
	}
	absDir, _ := filepath.Abs(dir)
	if !strings.HasPrefix(cfg.TLS.CertsDirectory, absDir) {
		t.Errorf("CertsDirectory %q does not resolve inside unsafe dir %q", cfg.TLS.CertsDirectory, absDir)
	}
}
