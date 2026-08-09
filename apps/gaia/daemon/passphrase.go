package daemon

import (
	"bytes"
	"fmt"
	"os"
	"runtime"

	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
	"github.com/stain-win/gaia/apps/gaia/internal/secutil"
)

// ReadPassphraseFile reads a passphrase from a file, enforcing the same
// owner-only permission gate SSH uses for private keys: mode 0600 or 0400 only.
// A missing file wraps gaiaerrors.ErrPassphraseFileMissing; a file readable by
// anyone but its owner wraps gaiaerrors.ErrPassphraseFilePermissions. There is no
// flag, env var, or config key that bypasses the permission check (D-12).
//
// On Windows, POSIX permission bits are not meaningful, so the mode gate is
// skipped entirely rather than falsely claim enforcement (consistent with D-10's
// precedent elsewhere in the codebase).
//
// The returned []byte never passes through a string conversion (D-15) so callers
// can wipe it with secutil.WipeBytes.
func ReadPassphraseFile(path string) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("passphrase file %q not found: %w", path, gaiaerrors.ErrPassphraseFileMissing)
		}
		return nil, fmt.Errorf("failed to stat passphrase file %q: %w", path, err)
	}

	if runtime.GOOS != "windows" {
		perm := info.Mode().Perm()
		if perm&0077 != 0 {
			return nil, fmt.Errorf("passphrase file %q has mode %04o; like an SSH private key, it must be readable only by its owner (mode 0600 or 0400): %w",
				path, perm, gaiaerrors.ErrPassphraseFilePermissions)
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read passphrase file %q: %w", path, err)
	}

	// A file written by `echo` carries a trailing newline; strip it in place
	// without ever converting the buffer to a string (D-15).
	data = bytes.TrimRight(data, "\r\n")

	return data, nil
}

// selfUnlockFromPassphraseFile performs a non-interactive unlock using the
// passphrase file configured via --passphrase-file / GAIA_PASSPHRASE_FILE
// (cfg.PassphraseFile). It is a no-op when no passphrase file is configured, in
// which case Start proceeds locked exactly as it did before this feature (D-11).
func (d *Daemon) selfUnlockFromPassphraseFile() error {
	if d.config.PassphraseFile == "" {
		return nil
	}

	passphrase, err := ReadPassphraseFile(d.config.PassphraseFile)
	if err != nil {
		return err
	}
	defer secutil.WipeBytes(passphrase)

	// UnlockDB takes an immutable Go string, so the copy derived at that boundary
	// cannot itself be wiped (RESEARCH Pitfall 1). This is a known, pre-existing
	// limitation; changing UnlockDB's signature is out of scope for this phase —
	// it would ripple into the UnlockRequest proto message and cmd/dev.go's
	// shipped auto-unlock. The copy is short-lived and reclaimed by the GC.
	if err := d.UnlockDB(string(passphrase)); err != nil {
		return fmt.Errorf("self-unlock from passphrase file failed: %w", err)
	}
	return nil
}
