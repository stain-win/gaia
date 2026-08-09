package cmd

import (
	"context"
	"fmt"
	"syscall"
	"time"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/internal/secutil"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"golang.org/x/term"
)

// lockCmd represents the `lock` command.
var lockCmd = &cobra.Command{
	Use:   "lock",
	Short: "Lock the Gaia daemon",
	Long: `Sends a command to the running Gaia daemon to immediately lock its storage.

Once locked, the daemon will no longer serve secrets to clients until it is
unlocked again with the master passphrase. This is a crucial security measure
to take before performing maintenance or if a potential threat is detected.

Use this when: immediately revoking in-memory access to secrets on a
running daemon — before maintenance, or in response to a suspected
compromise.

Use instead: to unlock again afterward, use 'gaia unlock' interactively, or
the --passphrase-file / GAIA_PASSPHRASE_FILE mechanism on 'gaia start' for
the unattended path this locks against.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		cfg := gaiaDaemon.GetConfig()
		conn, err := getClientConn(cfg)
		if err != nil {
			return fmt.Errorf("could not connect to daemon: %w", err)
		}
		defer closeConn(conn)

		client := pb.NewGaiaAdminClient(conn)
		_, err = client.Lock(ctx, &pb.LockRequest{})
		if err != nil {
			return fmt.Errorf("gRPC Lock failed: %w", err)
		}

		fmt.Println("Daemon locked successfully.")
		return nil
	},
}

// unlockPassphraseFile is bound to unlockCmd's --passphrase-file flag.
var unlockPassphraseFile string

// unlockCmd represents the `unlock` command.
var unlockCmd = &cobra.Command{
	Use:   "unlock",
	Short: "Unlock the Gaia daemon with the master passphrase",
	Long: `Sends the master passphrase to the running Gaia daemon to unlock its storage.

The daemon must be unlocked before it can serve secrets to clients. You will be
prompted to enter the master passphrase securely.

Use this when: the daemon is already running and locked, and a human or
script needs to unlock it interactively or via --passphrase-file /
GAIA_PASSPHRASE_FILE after the fact.

Use instead: for an unattended start that never needs a separate unlock
step, pass --passphrase-file (or set GAIA_PASSPHRASE_FILE) to 'gaia start'
directly — the daemon self-unlocks before it ever binds a listener.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := gaiaDaemon.GetConfig()

		passphrase, err := resolvePassphraseSource(cfg, unlockPassphraseFile, func() ([]byte, error) {
			fmt.Print("Enter master passphrase: ")
			pw, err := term.ReadPassword(int(syscall.Stdin))
			if err != nil {
				return nil, fmt.Errorf("failed to read passphrase: %w", err)
			}
			fmt.Println() // Newline after password input
			return pw, nil
		})
		if err != nil {
			return err
		}

		// Ensure passphrase is wiped from memory when function exits
		defer secutil.WipeBytes(passphrase)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		conn, err := getClientConn(cfg)
		if err != nil {
			return fmt.Errorf("could not connect to daemon: %w", err)
		}
		defer closeConn(conn)

		client := pb.NewGaiaAdminClient(conn)
		_, err = client.Unlock(ctx, &pb.UnlockRequest{Passphrase: string(passphrase)})
		if err != nil {
			return fmt.Errorf("gRPC Unlock failed: %w", err)
		}

		fmt.Println("Daemon unlocked successfully.")
		return nil
	},
}

func init() {
	unlockCmd.Flags().StringVar(&unlockPassphraseFile, "passphrase-file", "", "Path to a file holding the master passphrase (or set GAIA_PASSPHRASE_FILE)")
}
