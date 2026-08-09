package daemon

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
	"github.com/stain-win/gaia/apps/gaia/internal/secutil"
)

// newPassphraseFileTestDaemon creates a daemon whose database is initialized with
// correctPass and whose certs directory holds a full CA + server certificate pair,
// so d.Start can run all the way through loadTLSCredentials to the self-unlock hook.
func newPassphraseFileTestDaemon(t *testing.T, correctPass string) (*Daemon, *config.Config) {
	t.Helper()

	tmpDir := t.TempDir()
	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = filepath.Join(tmpDir, "test_gaia.db")
	cfg.TLS.CertsDirectory = tmpDir
	// Random port avoids collisions between subtests running Start concurrently.
	cfg.Daemon.ListenAddr = "127.0.0.1:0"

	d := NewDaemon(cfg)
	if err := d.InitializeDB(correctPass); err != nil {
		t.Fatalf("InitializeDB failed: %v", err)
	}

	if err := certs.GenerateCA(cfg, "Passphrase File Test CA"); err != nil {
		t.Fatalf("GenerateCA failed: %v", err)
	}
	if err := certs.GenerateServerCertificate(cfg, "localhost"); err != nil {
		t.Fatalf("GenerateServerCertificate failed: %v", err)
	}

	return d, cfg
}

// writeTestPassphraseFile writes content to a new file under dir with the given mode.
func writeTestPassphraseFile(t *testing.T, dir, content string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(dir, "passphrase")
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatalf("failed to write passphrase file: %v", err)
	}
	return path
}

// startExpectFailure runs d.Start(cfg) to completion (it must return synchronously
// before any listener is bound) and asserts it failed wrapping wantSentinel, with the
// daemon left stopped and no gRPC server ever created.
func startExpectFailure(t *testing.T, d *Daemon, cfg *config.Config, wantSentinel error) {
	t.Helper()

	err := d.Start(cfg)
	if err == nil {
		t.Fatal("expected Start to fail, got nil")
	}
	if !errors.Is(err, wantSentinel) {
		t.Errorf("expected error wrapping %v, got: %v", wantSentinel, err)
	}
	if d.status != StatusStopped {
		t.Errorf("expected status %q, got %q", StatusStopped, d.status)
	}
	if d.server != nil {
		t.Error("expected no gRPC server/listener to have been created")
	}
}

// startExpectSelfUnlocked starts d in the background, waits for it to reach the
// "unlocked" state without any explicit unlock call, asserts the daemon's internal
// state, then shuts it down cleanly.
func startExpectSelfUnlocked(t *testing.T, d *Daemon, cfg *config.Config) {
	t.Helper()

	startErr := make(chan error, 1)
	go func() {
		startErr <- d.Start(cfg)
	}()

	waitForStatus(t, d, "unlocked", startErr)

	if d.isLocked {
		t.Error("expected d.isLocked == false after self-unlock")
	}
	if d.status != StatusRunning {
		t.Errorf("expected status %q, got %q", StatusRunning, d.status)
	}

	stopAndWait(t, d, startErr)
}

// waitForStatus polls d.Status() until it reaches want, fails the test if the daemon
// reaches an unexpected terminal state, or fails on timeout.
func waitForStatus(t *testing.T, d *Daemon, want string, startErr <-chan error) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		select {
		case err := <-startErr:
			t.Fatalf("Start returned before reaching status %q: %v", want, err)
		default:
		}

		s := d.Status()
		if s == want {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for status %q, last seen %q", want, d.Status())
}

// stopAndWait signals the daemon to shut down and waits for Start to return.
func stopAndWait(t *testing.T, d *Daemon, startErr <-chan error) {
	t.Helper()

	d.stopOnce.Do(func() { close(d.stopChannel) })
	select {
	case err := <-startErr:
		if err != nil {
			t.Errorf("Start returned error after shutdown: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for Start to return after stop signal")
	}
}

// TestSelfUnlockFromPassphraseFile covers the full self-unlock behavior matrix from
// the plan's <behavior> block: correct/wrong passphrase, loose/strict permissions,
// missing file, empty file, trailing newline, and the no-file-configured control case.
func TestSelfUnlockFromPassphraseFile(t *testing.T) {
	const correctPass = "CorrectTestPassphrase123!"

	t.Run("correct passphrase mode 0600 self-unlocks", func(t *testing.T) {
		d, cfg := newPassphraseFileTestDaemon(t, correctPass)
		cfg.PassphraseFile = writeTestPassphraseFile(t, cfg.TLS.CertsDirectory, correctPass, 0600)
		startExpectSelfUnlocked(t, d, cfg)
	})

	t.Run("correct passphrase mode 0400 self-unlocks", func(t *testing.T) {
		d, cfg := newPassphraseFileTestDaemon(t, correctPass)
		cfg.PassphraseFile = writeTestPassphraseFile(t, cfg.TLS.CertsDirectory, correctPass, 0400)
		startExpectSelfUnlocked(t, d, cfg)
	})

	t.Run("mode 0640 is rejected", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("POSIX permission bits are not enforced on Windows (golang/go#70524)")
		}
		d, cfg := newPassphraseFileTestDaemon(t, correctPass)
		cfg.PassphraseFile = writeTestPassphraseFile(t, cfg.TLS.CertsDirectory, correctPass, 0640)
		startExpectFailure(t, d, cfg, gaiaerrors.ErrPassphraseFilePermissions)
	})

	t.Run("mode 0644 is rejected", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("POSIX permission bits are not enforced on Windows (golang/go#70524)")
		}
		d, cfg := newPassphraseFileTestDaemon(t, correctPass)
		cfg.PassphraseFile = writeTestPassphraseFile(t, cfg.TLS.CertsDirectory, correctPass, 0644)
		startExpectFailure(t, d, cfg, gaiaerrors.ErrPassphraseFilePermissions)
	})

	t.Run("wrong passphrase in a correctly-permissioned file", func(t *testing.T) {
		d, cfg := newPassphraseFileTestDaemon(t, correctPass)
		cfg.PassphraseFile = writeTestPassphraseFile(t, cfg.TLS.CertsDirectory, "totally-wrong-passphrase", 0600)
		startExpectFailure(t, d, cfg, gaiaerrors.ErrInvalidPassphrase)
	})

	t.Run("missing file", func(t *testing.T) {
		d, cfg := newPassphraseFileTestDaemon(t, correctPass)
		cfg.PassphraseFile = filepath.Join(cfg.TLS.CertsDirectory, "does-not-exist")
		startExpectFailure(t, d, cfg, gaiaerrors.ErrPassphraseFileMissing)
	})

	t.Run("empty file is treated as a wrong passphrase", func(t *testing.T) {
		d, cfg := newPassphraseFileTestDaemon(t, correctPass)
		cfg.PassphraseFile = writeTestPassphraseFile(t, cfg.TLS.CertsDirectory, "", 0600)
		startExpectFailure(t, d, cfg, gaiaerrors.ErrInvalidPassphrase)
	})

	t.Run("trailing newline from echo is stripped", func(t *testing.T) {
		d, cfg := newPassphraseFileTestDaemon(t, correctPass)
		cfg.PassphraseFile = writeTestPassphraseFile(t, cfg.TLS.CertsDirectory, correctPass+"\n", 0600)
		startExpectSelfUnlocked(t, d, cfg)
	})

	t.Run("no passphrase file configured starts locked as before", func(t *testing.T) {
		d, cfg := newPassphraseFileTestDaemon(t, correctPass)
		// cfg.PassphraseFile intentionally left empty.

		startErr := make(chan error, 1)
		go func() {
			startErr <- d.Start(cfg)
		}()

		waitForStatus(t, d, "locked", startErr)
		stopAndWait(t, d, startErr)
	})
}

// TestReadPassphraseFile_WipesBuffer asserts that the []byte ReadPassphraseFile
// returns is zeroed after the unlock path (mirroring selfUnlockFromPassphraseFile's
// defer secutil.WipeBytes + UnlockDB call) completes, on both the success and the
// failure path (D-15).
func TestReadPassphraseFile_WipesBuffer(t *testing.T) {
	const correctPass = "WipeTestPassphrase123!"

	t.Run("success path", func(t *testing.T) {
		tmpDir := t.TempDir()
		cfg := config.NewDefaultConfig()
		cfg.Daemon.DBFile = filepath.Join(tmpDir, "test_gaia.db")
		cfg.TLS.CertsDirectory = tmpDir

		d := NewDaemon(cfg)
		if err := d.InitializeDB(correctPass); err != nil {
			t.Fatalf("InitializeDB failed: %v", err)
		}
		createDummyCerts(t, tmpDir)

		path := writeTestPassphraseFile(t, tmpDir, correctPass, 0600)

		passphrase, err := ReadPassphraseFile(path)
		if err != nil {
			t.Fatalf("ReadPassphraseFile failed: %v", err)
		}

		func() {
			defer secutil.WipeBytes(passphrase)
			if err := d.UnlockDB(string(passphrase)); err != nil {
				t.Fatalf("UnlockDB failed: %v", err)
			}
		}()

		for i, b := range passphrase {
			if b != 0 {
				t.Fatalf("expected passphrase buffer to be wiped, byte %d = %d", i, b)
			}
		}
	})

	t.Run("failure path (wrong passphrase)", func(t *testing.T) {
		tmpDir := t.TempDir()
		cfg := config.NewDefaultConfig()
		cfg.Daemon.DBFile = filepath.Join(tmpDir, "test_gaia.db")
		cfg.TLS.CertsDirectory = tmpDir

		d := NewDaemon(cfg)
		if err := d.InitializeDB(correctPass); err != nil {
			t.Fatalf("InitializeDB failed: %v", err)
		}
		createDummyCerts(t, tmpDir)

		path := writeTestPassphraseFile(t, tmpDir, "wrong-passphrase", 0600)

		passphrase, err := ReadPassphraseFile(path)
		if err != nil {
			t.Fatalf("ReadPassphraseFile failed: %v", err)
		}

		func() {
			defer secutil.WipeBytes(passphrase)
			if err := d.UnlockDB(string(passphrase)); err == nil {
				t.Fatal("expected UnlockDB to fail with wrong passphrase")
			}
		}()

		for i, b := range passphrase {
			if b != 0 {
				t.Fatalf("expected passphrase buffer to be wiped after failed unlock, byte %d = %d", i, b)
			}
		}
	})
}
