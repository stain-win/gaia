// Package cmd implements the Gaia CLI commands using Cobra.
// It provides commands for daemon management, secret operations, client registration,
// and the interactive TUI for easy secret management.
package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/daemon"
	gaialog "github.com/stain-win/gaia/apps/gaia/log"
	"github.com/stain-win/gaia/apps/gaia/tui"
)

// gaiaDaemon is the single, global daemon instance.
var (
	cfgFile    string
	gaiaDaemon *daemon.Daemon
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "gaia",
	Short: "Gaia is a secure runtime context daemon for web applications.",
	Long: `Gaia is a daemon that securely stores and provides runtime context and
credentials to web applications running on the same server.

Use this when: you are not sure which gaia subcommand fits your situation.
Match your situation to a row below — each command's own --help expands on
the details.

  Situation                                           Command
  ---------------------------------------------------  --------------------------------
  Setting up a real installation for the first time    gaia init
  Running Gaia locally while developing                 gaia dev
  Starting Gaia unattended in a container or systemd    gaia start --passphrase-file
  Being walked through setup interactively              gaia setup
  Diagnosing a broken installation                      gaia doctor

Use instead: any subcommand's own --help (e.g. "gaia init --help") for that
command's full "Use this when:" / "Use instead:" guidance.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// If no explicit --config flag, check for a local gaia-config.yaml in the
		// current working directory first (written by "gaia setup --unsafe").
		// This lets all subsequent commands work without requiring --config.
		if cfgFile == "" {
			if _, err := os.Stat("gaia-config.yaml"); err == nil {
				cfgFile = "gaia-config.yaml"
			}
		}

		cfg, err := config.Load(cfgFile)
		if canRunWithoutConfig(cmd, err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("failed to load configuration: %w", err)
		}

		// Initialize the logger from the resolved config's log.level /
		// log.file_path (CR-01). Commands that further rewrite cfg.Log.FilePath
		// after this point (start --unsafe/--ephemeral, dev) re-init the logger
		// again once those overrides are applied — see cmd/daemon.go and
		// cmd/dev.go.
		gaialog.Init(gaialog.ParseLevel(cfg.Log.Level), cfg.Log.FilePath, true)
		gaiaDaemon = daemon.NewDaemon(cfg)

		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		// Default behavior: launch the interactive TUI if no command is given.
		if len(args) == 0 {
			cfg := gaiaDaemon.GetConfig()
			err := tui.Run(cfg, cfgFile)
			if err != nil {
				if strings.Contains(err.Error(), "open /dev/tty") {
					fmt.Println("Error: Could not open a new TTY. Please run Gaia in a real terminal (not in an IDE or redirected environment).\nDetails:", err)
				} else {
					fmt.Println("TUI exited with error:", err)
				}
			}
		} else {
			err := cmd.Help()
			if err != nil {
				return
			}
		}
	},
}

// canRunWithoutConfig reports whether cmd can go on after loading the
// configuration failed with err. Only `gaia version` can, and only when the file
// may not be read: on a server /etc/gaia is closed to everyone but the service
// account, and any other user can still ask which version is installed.
func canRunWithoutConfig(cmd *cobra.Command, err error) bool {
	return err != nil && errors.Is(err, fs.ErrPermission) && cmd.CommandPath() == "gaia version"
}

// reportError prints err after Cobra has printed its message. A GaiaError also
// carries the cause and what to do about it, which the message leaves out, so
// that goes to stderr; any other error is repeated on stdout, as before.
func reportError(stdout, stderr io.Writer, err error) {
	var gaiaErr *GaiaError
	if errors.As(err, &gaiaErr) {
		_, _ = fmt.Fprintln(stderr, FormatError(gaiaErr))
		return
	}
	_, _ = fmt.Fprintln(stdout, err)
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		reportError(os.Stdout, os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Commands are registered in their own init() functions
	// Only add commands here that don't have their own init()
	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(stopCmd)
	rootCmd.AddCommand(restartCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(clientsCmd)
	rootCmd.AddCommand(secretsCmd)
	rootCmd.AddCommand(policyCmd)
	rootCmd.AddCommand(lockCmd)
	rootCmd.AddCommand(unlockCmd)
	rootCmd.AddCommand(execCmd)
	rootCmd.AddCommand(versionCmd)
	rootCmd.AddCommand(rotatePasswordCmd)

	// Add persistent flags that apply to all subcommands
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "", "config file path (default: searches standard locations)")

	// Cobra automatically adds the -v / --version flag to the rootCmd
	// if we set the Version field. This provides a convenient shortcut.
	rootCmd.Version = version
	rootCmd.SetVersionTemplate(`{{printf "%s\n" .Version}}`)
}
