package cmd

import (
	"context"
	"fmt"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/encrypt"
	"github.com/stain-win/gaia/apps/gaia/internal/docmeta"
	"github.com/stain-win/gaia/apps/gaia/internal/secutil"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"golang.org/x/term"
)

// rotatePassphraseFile is bound to rotatePasswordCmd's --passphrase-file flag. It
// resolves the CURRENT passphrase only (D-14) — the new passphrase is always
// entered interactively with confirmation, since a file-based mechanism has no
// sane way to combine "new value" with "confirm the new value".
var rotatePassphraseFile string

// rotateUnsafeMode is bound to rotatePasswordCmd's --unsafe flag (WR-02). It
// mirrors the --unsafe/--dir pattern already used by `start`/`dev`/`init`
// (see configureUnsafeMode): resolving cfg.UnsafeMode is required both to
// point cfg.TLS.CertsDirectory at the unsafe daemon's own certs (otherwise
// this command cannot even dial an unsafe/dev daemon) and so the daemon's
// existing unsafe-mode strength-validation bypass
// (TestRotatePassword_UnsafeMode_SkipsValidation) is actually reachable from
// the CLI. --dir reuses the shared unsafeDir var declared in cmd/daemon.go.
var rotateUnsafeMode bool

// rotatePasswordCmd represents the `rotate-password` command.
var rotatePasswordCmd = &cobra.Command{
	Use:   "rotate-password",
	Short: "Rotate the master passphrase",
	Long: `Rotates the master passphrase used to encrypt secrets in the Gaia database.

This operation:
  1. Validates your current passphrase
  2. Creates a backup of the database
  3. Re-encrypts ALL secrets with a new key derived from the new passphrase
  4. Updates the salt and key hash atomically

The daemon must be running and unlocked to perform this operation.
A database backup is created before any changes are made.

  --unsafe     Target an unsafe local dev daemon (see 'gaia start --unsafe').
               Relaxes the new-passphrase strength check to match the
               daemon's own unsafe-mode bypass, and resolves cfg.TLS
               to the unsafe daemon's own certs directory.
  --dir        Working directory of the unsafe dev daemon (default:
               ./gaia-dev; requires --unsafe).`,
	RunE: runRotatePassword,
}

func runRotatePassword(cmd *cobra.Command, args []string) error {
	cfg := gaiaDaemon.GetConfig()

	// Resolve unsafe-mode config the same way start/dev/init do, so this
	// command can both dial an unsafe/dev daemon (whose certs live under
	// <dir>/certs, not the safe-mode default) and correctly gate the
	// unsafe-mode-only behavior below (WR-02).
	if rotateUnsafeMode {
		if err := configureUnsafeMode(cfg); err != nil {
			return err
		}
	}

	// Step 1: Resolve the CURRENT passphrase through the shared flag/env/file/
	// prompt precedence chain (D-17). In safe mode this refuses an inline
	// GAIA_PASSPHRASE with no file source configured (D-14) instead of only
	// warning as before.
	currentPassphrase, err := resolvePassphraseSource(cfg, rotatePassphraseFile, func() ([]byte, error) {
		fmt.Print("Enter current master passphrase: ")
		pw, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			return nil, fmt.Errorf("failed to read passphrase: %w", err)
		}
		fmt.Println()
		return pw, nil
	})
	if err != nil {
		return err
	}
	defer secutil.WipeBytes(currentPassphrase)

	// Step 2: Resolve the NEW passphrase. There is no separate file/env source for
	// a brand-new secret in this plan's scope, so — unless the same
	// GAIA_PASSPHRASE_FILE / --passphrase-file used above for the current
	// passphrase is also configured (in which case rotation safely fails
	// downstream with ErrPassphraseSameAsCurrent rather than silently rotating to
	// an identical value) — this call always reaches the interactive prompt with
	// confirmation.
	newPassphrase, err := resolvePassphraseSource(cfg, "", func() ([]byte, error) {
		fmt.Print("Enter new master passphrase: ")
		pw, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			return nil, fmt.Errorf("failed to read new passphrase: %w", err)
		}
		fmt.Println()

		fmt.Print("Confirm new master passphrase: ")
		confirmPw, err := term.ReadPassword(int(syscall.Stdin))
		if err != nil {
			secutil.WipeBytes(pw)
			return nil, fmt.Errorf("failed to read confirmation passphrase: %w", err)
		}
		fmt.Println()
		defer secutil.WipeBytes(confirmPw)

		if string(pw) != string(confirmPw) {
			secutil.WipeBytes(pw)
			return nil, fmt.Errorf("new passphrases do not match")
		}
		return pw, nil
	})
	if err != nil {
		return err
	}
	defer secutil.WipeBytes(newPassphrase)

	// Step 3: Client-side password strength validation for fast feedback.
	// Skipped in unsafe mode so the CLI doesn't reject a passphrase the
	// target unsafe daemon's own RotatePassword handler would accept
	// (cfg.UnsafeMode is set above when --unsafe is passed).
	if !cfg.UnsafeMode {
		if _, err := encrypt.ValidatePassword(string(newPassphrase)); err != nil {
			return fmt.Errorf("new passphrase too weak: %w", err)
		}
	}

	// Step 4: Make gRPC call with an extended timeout (scrypt + re-encryption can be slow)
	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	conn, err := getClientConn(cfg)
	if err != nil {
		return fmt.Errorf("could not connect to daemon: %w", err)
	}
	defer closeConn(conn)

	fmt.Println("Rotating master passphrase... (this may take a moment)")

	client := pb.NewGaiaAdminClient(conn)
	resp, err := client.RotatePassword(ctx, &pb.RotatePasswordRequest{
		CurrentPassphrase: string(currentPassphrase),
		NewPassphrase:     string(newPassphrase),
	})
	if err != nil {
		return fmt.Errorf("password rotation failed: %w", err)
	}

	if !resp.Success {
		return fmt.Errorf("password rotation failed: %s", resp.Message)
	}

	fmt.Println("Password rotated successfully.")
	fmt.Printf("  Secrets re-encrypted: %d\n", resp.SecretsRotated)
	fmt.Printf("  Database backup: %s\n", resp.BackupPath)

	return nil
}

func init() {
	rotatePasswordCmd.Flags().StringVar(&rotatePassphraseFile, "passphrase-file", "", "Path to a file holding the current master passphrase (or set GAIA_PASSPHRASE_FILE)")
	rotatePasswordCmd.Flags().BoolVar(&rotateUnsafeMode, "unsafe", false, "Target an unsafe local dev daemon (relaxes new-passphrase strength validation to match the daemon's own bypass)")
	mustAnnotateFlag(rotatePasswordCmd, "unsafe", docmeta.AnnotationDevOnly)
	rotatePasswordCmd.Flags().StringVar(&unsafeDir, "dir", "", "Working directory of the unsafe dev daemon to target (default: ./gaia-dev; requires --unsafe)")
	mustAnnotateFlag(rotatePasswordCmd, "dir", docmeta.AnnotationDevOnly)
}
