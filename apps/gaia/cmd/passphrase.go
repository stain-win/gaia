package cmd

import (
	"fmt"
	"os"

	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/daemon"
	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
)

// resolvePassphraseSource resolves a passphrase using the shared precedence chain
// used by `gaia start`, `gaia init`, `gaia unlock`, and `gaia rotate-password`
// (D-17):
//
//  1. flagPath (--passphrase-file), if non-empty
//  2. GAIA_PASSPHRASE_FILE env var, if set
//  3. inline GAIA_PASSPHRASE env var — only when cfg.UnsafeMode is true; it is
//     unset immediately after being read so it does not linger in the process
//     environment block or leak to child processes
//  4. the prompt callback (interactive fallback)
//
// In safe mode, an inline GAIA_PASSPHRASE with no file source configured is
// refused (D-13, D-14): the secret is visible in `docker inspect`,
// `/proc/<pid>/environ`, and systemd `Environment=`. GAIA_PASSPHRASE_FILE and
// --passphrase-file carry a path instead, which is not sensitive.
//
// The file branches delegate to daemon.ReadPassphraseFile so the permission gate
// (D-12) exists in exactly one place. resolvePassphraseSource never returns a
// string — every non-prompt return path yields a []byte the caller can wipe.
func resolvePassphraseSource(cfg *config.Config, flagPath string, prompt func() ([]byte, error)) ([]byte, error) {
	path := flagPath
	if path == "" {
		path = os.Getenv("GAIA_PASSPHRASE_FILE")
	}
	if path != "" {
		return daemon.ReadPassphraseFile(path)
	}

	if envPass := os.Getenv("GAIA_PASSPHRASE"); envPass != "" {
		if !cfg.UnsafeMode {
			return nil, fmt.Errorf(
				"%w: an inline GAIA_PASSPHRASE environment variable is visible in `docker inspect`, `/proc/<pid>/environ`, and systemd `Environment=`; use GAIA_PASSPHRASE_FILE or --passphrase-file instead",
				gaiaerrors.ErrInlinePassphraseNotAllowed,
			)
		}
		// IMPORTANT: unset immediately so it doesn't linger in the process
		// environment block or leak to child processes.
		_ = os.Unsetenv("GAIA_PASSPHRASE")
		return []byte(envPass), nil
	}

	return prompt()
}
