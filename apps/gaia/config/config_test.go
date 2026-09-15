package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestSave_CreatesParentDirAt0700 verifies WR-04's fix: Save's parent
// directory creation uses 0700, matching the 0700-directory convention
// documented in CLAUDE.md and already followed by configureUnsafeMode /
// writeClientBundle, instead of the looser 0755 that let any local user
// enumerate config/cert/db filenames and mtimes even though the files
// themselves are written at 0600.
func TestSave_CreatesParentDirAt0700(t *testing.T) {
	cfg := NewDefaultConfig()
	target := filepath.Join(t.TempDir(), "nested", "gaia-config.yaml")

	if _, err := Save(cfg, target); err != nil {
		t.Fatalf("Save: %v", err)
	}

	info, err := os.Stat(filepath.Dir(target))
	if err != nil {
		t.Fatalf("os.Stat(parent dir): %v", err)
	}

	if runtime.GOOS == "windows" {
		// os.MkdirAll's mode argument is a partial no-op on Windows (D-10) —
		// a false "secured" claim there is worse than no assertion at all.
		t.Log("skipping mode assertion on Windows: os.MkdirAll mode is a partial no-op there (D-10)")
		return
	}
	if mode := info.Mode().Perm(); mode != 0700 {
		t.Errorf("parent dir mode = %o, want 0700", mode)
	}
}
