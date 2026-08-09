package cmd

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
)

// TestResolvePassphraseSource covers every row in the plan's <behavior> block for
// the shared flag/env/file/prompt precedence chain used by start, init, unlock, and
// rotate-password (D-17).
func TestResolvePassphraseSource(t *testing.T) {
	notCalled := func() ([]byte, error) {
		return nil, errors.New("prompt should not have been called")
	}

	t.Run("safe mode inline GAIA_PASSPHRASE is refused", func(t *testing.T) {
		t.Setenv("GAIA_PASSPHRASE", "inline-secret")
		cfg := config.NewDefaultConfig()
		cfg.UnsafeMode = false

		_, err := resolvePassphraseSource(cfg, "", notCalled)
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if !errors.Is(err, gaiaerrors.ErrInlinePassphraseNotAllowed) {
			t.Errorf("expected error wrapping ErrInlinePassphraseNotAllowed, got: %v", err)
		}
	})

	t.Run("unsafe mode inline GAIA_PASSPHRASE is accepted", func(t *testing.T) {
		t.Setenv("GAIA_PASSPHRASE", "inline-secret")
		cfg := config.NewDefaultConfig()
		cfg.UnsafeMode = true

		got, err := resolvePassphraseSource(cfg, "", notCalled)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if string(got) != "inline-secret" {
			t.Errorf("expected %q, got %q", "inline-secret", got)
		}
	})

	t.Run("unsafe mode inline path leaves the process environment clean afterward", func(t *testing.T) {
		t.Setenv("GAIA_PASSPHRASE", "inline-secret")
		cfg := config.NewDefaultConfig()
		cfg.UnsafeMode = true

		if _, err := resolvePassphraseSource(cfg, "", notCalled); err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if v := os.Getenv("GAIA_PASSPHRASE"); v != "" {
			t.Errorf("expected GAIA_PASSPHRASE to be unset after resolution, got %q", v)
		}
	})

	t.Run("flag wins over GAIA_PASSPHRASE_FILE", func(t *testing.T) {
		dir := t.TempDir()
		flagPath := filepath.Join(dir, "flag-passphrase")
		envPath := filepath.Join(dir, "env-passphrase")
		if err := os.WriteFile(flagPath, []byte("flag-value"), 0600); err != nil {
			t.Fatalf("failed to write flag passphrase file: %v", err)
		}
		if err := os.WriteFile(envPath, []byte("env-value"), 0600); err != nil {
			t.Fatalf("failed to write env passphrase file: %v", err)
		}
		t.Setenv("GAIA_PASSPHRASE_FILE", envPath)

		cfg := config.NewDefaultConfig()
		got, err := resolvePassphraseSource(cfg, flagPath, notCalled)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if string(got) != "flag-value" {
			t.Errorf("expected flag value %q, got %q", "flag-value", got)
		}
	})

	t.Run("only GAIA_PASSPHRASE_FILE set uses the file", func(t *testing.T) {
		dir := t.TempDir()
		envPath := filepath.Join(dir, "env-passphrase")
		if err := os.WriteFile(envPath, []byte("env-only-value"), 0600); err != nil {
			t.Fatalf("failed to write env passphrase file: %v", err)
		}
		t.Setenv("GAIA_PASSPHRASE_FILE", envPath)

		cfg := config.NewDefaultConfig()
		got, err := resolvePassphraseSource(cfg, "", notCalled)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if string(got) != "env-only-value" {
			t.Errorf("expected %q, got %q", "env-only-value", got)
		}
	})

	t.Run("loose file mode surfaces ErrPassphraseFilePermissions unchanged", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("POSIX permission bits are not enforced on Windows (golang/go#70524)")
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "loose-passphrase")
		if err := os.WriteFile(path, []byte("value"), 0644); err != nil {
			t.Fatalf("failed to write passphrase file: %v", err)
		}

		cfg := config.NewDefaultConfig()
		_, err := resolvePassphraseSource(cfg, path, notCalled)
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if !errors.Is(err, gaiaerrors.ErrPassphraseFilePermissions) {
			t.Errorf("expected error wrapping ErrPassphraseFilePermissions, got: %v", err)
		}
	})

	t.Run("nothing set falls through to prompt", func(t *testing.T) {
		cfg := config.NewDefaultConfig()
		called := false
		prompt := func() ([]byte, error) {
			called = true
			return []byte("prompted-value"), nil
		}

		got, err := resolvePassphraseSource(cfg, "", prompt)
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if !called {
			t.Error("expected the prompt callback to be invoked")
		}
		if string(got) != "prompted-value" {
			t.Errorf("expected %q, got %q", "prompted-value", got)
		}
	})
}
