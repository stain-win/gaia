package cmd

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/daemon"
	"github.com/stain-win/gaia/apps/gaia/internal/docmeta"
	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
	gaialog "github.com/stain-win/gaia/apps/gaia/log"
	"gopkg.in/yaml.v3"
)

// devCommonClient is the built-in pseudo-client name every registered client
// can read from. A devSeedSecret with no explicit "client" field seeds into
// it by default, mirroring the pre-CR-02 behavior for existing seed files.
const devCommonClient = "common"

var (
	devDir        string
	devPassphrase string
	devSeedFile   string
)

// devSeedConfig is the schema for the optional --seed file.
type devSeedConfig struct {
	Secrets []devSeedSecret `yaml:"secrets"`
}

type devSeedSecret struct {
	// Client is the client the secret is scoped to. Optional — defaults to
	// "common" (the built-in pseudo-client every registered client can read)
	// when omitted, so existing seed files with no client field keep working.
	Client    string `yaml:"client"`
	Namespace string `yaml:"namespace"`
	Key       string `yaml:"key"`
	Value     string `yaml:"value"`
}

// devCmd is the Cobra command for `gaia dev`.
var devCmd = &cobra.Command{
	Use:   "dev",
	Short: "Start Gaia in unsafe dev mode (auto-init + auto-unlock)",
	Long: `The dev command starts Gaia in unsafe local dev mode with automatic
initialization and unlock — suitable for local development and CI pipelines.

  • Creates ./gaia-dev/ (or --dir) if it does not exist
  • Initializes the database on first run (passphrase via --passphrase, GAIA_PASSPHRASE env, or prompt)
  • Starts the daemon, auto-unlocks, and optionally seeds secrets from a YAML file
  • Prints the gRPC address and cert paths for connecting

WARNING: NOT for production. Passphrase strength is NOT enforced.

Use this when: the one-command local development loop — it initializes on
first run, starts the daemon, and unlocks it automatically, all from a
single command. Safe mode's inline-passphrase refusal (--passphrase-file /
GAIA_PASSPHRASE_FILE for real installs) does not apply here — dev is always
unsafe mode.

Use instead: 'gaia start --unsafe' when the initialization and unlock steps
should stay separate, for example when scripting each step independently.`,
	RunE: runDev,
	// Dev-only: the docs generator renders the local-development marker on
	// this command's page.
	Annotations: map[string]string{docmeta.AnnotationDevOnly: "true"},
}

// mustAnnotateFlag sets annotation key to "true" on the named flag of c. The
// flag must already be defined, so a failure is a programmer error and
// panics at init, the same way cobra treats a malformed command tree.
func mustAnnotateFlag(c *cobra.Command, flag, key string) {
	if err := c.Flags().SetAnnotation(flag, key, []string{"true"}); err != nil {
		panic(fmt.Sprintf("annotate %s --%s: %v", c.Name(), flag, err))
	}
}

func runDev(_ *cobra.Command, _ []string) error {
	cfg := gaiaDaemon.GetConfig()

	// Configure unsafe mode (resolves --dir, overrides paths)
	savedUnsafeDir := unsafeDir
	unsafeDir = devDir
	if err := configureUnsafeMode(cfg); err != nil {
		return err
	}
	unsafeDir = savedUnsafeDir

	// configureUnsafeMode rewrites cfg.Log.FilePath to point inside the dev
	// dir — re-init the logger so it goes there instead of the
	// pre-override path (CR-01).
	gaialog.Init(gaialog.ParseLevel(cfg.Log.Level), cfg.Log.FilePath, true)

	// Serialize the resolved unsafe-mode config so the connection hint
	// printDevConnectionInfo already prints below becomes true rather than
	// aspirational (UAT gap 1). This is the second binding call site of
	// writeUnsafeConfigIfAbsent — see cmd/daemon.go for the full rationale.
	if writtenPath, err := writeUnsafeConfigIfAbsent(cfg); err != nil {
		return err
	} else if writtenPath != "" {
		fmt.Printf("Wrote unsafe-mode config: %s\n", writtenPath)
	}

	// Resolve passphrase
	pass, err := resolveDevPassphrase(cfg.UnsafeMode)
	if err != nil {
		return err
	}

	// Auto-init if the database does not yet exist
	if _, statErr := os.Stat(cfg.Daemon.DBFile); os.IsNotExist(statErr) {
		fmt.Println("Initializing new Gaia dev database...")

		if err := os.MkdirAll(cfg.TLS.CertsDirectory, 0700); err != nil {
			return fmt.Errorf("failed to create certs directory: %w", err)
		}
		if err := certs.GenerateCA(cfg, "Gaia Dev CA"); err != nil {
			return fmt.Errorf("failed to generate CA: %w", err)
		}
		if err := certs.GenerateServerCertificate(cfg, "localhost"); err != nil {
			return fmt.Errorf("failed to generate server cert: %w", err)
		}
		if err := certs.GenerateAdminClientCertificate(cfg, "gaia_client"); err != nil {
			return fmt.Errorf("failed to generate client cert: %w", err)
		}

		d := daemon.NewDaemon(cfg)
		if err := d.InitializeDB(pass); err != nil {
			return fmt.Errorf("failed to initialize database: %w", err)
		}
		fmt.Println("Database initialized.")
	}

	// Create the daemon instance
	gaiaDaemon = daemon.NewDaemon(cfg)

	// SIGINT/SIGTERM take the same graceful path as `gaia stop` (and `gaia start`).
	signalReceived, releaseShutdown := notifyShutdown(gaiaDaemon, shutdownGrace, os.Exit)
	defer releaseShutdown()

	// Start daemon in the background
	startErr := make(chan error, 1)
	go func() {
		startErr <- gaiaDaemon.Start(cfg)
	}()

	// Wait until the daemon is running (in locked state)
	if err := waitForDaemon(gaiaDaemon, 30*time.Second, startErr); err != nil {
		if errors.Is(err, daemon.ErrStartInterrupted) {
			sig := signalReceived()
			fmt.Fprintf(os.Stderr, "daemon start interrupted by %v; no listener was bound\n", sig)
			os.Exit(exitCodeForSignal(sig))
		}
		return err
	}

	// Auto-unlock
	if err := gaiaDaemon.UnlockDB(pass); err != nil {
		return fmt.Errorf("failed to auto-unlock daemon: %w", err)
	}
	fmt.Println("Daemon unlocked.")

	// Seed secrets if --seed provided
	if devSeedFile != "" {
		if err := seedSecrets(gaiaDaemon, devSeedFile); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: seed failed: %v\n", err)
		} else {
			fmt.Println("Secrets seeded from " + devSeedFile + ".")
		}
	}

	printDevConnectionInfo(cfg)

	// Block until daemon stops
	return <-startErr
}

// resolveDevPassphrase returns the passphrase from flag, env var, or prompts the user.
func resolveDevPassphrase(unsafeMode bool) (string, error) {
	if devPassphrase != "" {
		gaialog.Get().Warn("Passphrase provided via CLI flag. This is visible in the system process list (e.g., 'ps aux'). Prefer interactive prompts or environment variables.")
		fmt.Fprintln(os.Stderr, "\nWARNING: Passphrase provided via CLI flag. This is visible in the system process list (e.g., 'ps aux'). Prefer interactive prompts or environment variables.")
		return devPassphrase, nil
	}
	if p := os.Getenv("GAIA_PASSPHRASE"); p != "" {
		_ = os.Unsetenv("GAIA_PASSPHRASE")
		return p, nil
	}
	return promptForPassphrase(unsafeMode)
}

// waitForDaemon polls until the daemon reaches "locked" or "unlocked" running state.
func waitForDaemon(d *daemon.Daemon, timeout time.Duration, startErr <-chan error) error {
	deadline := time.Now().Add(timeout)
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for time.Now().Before(deadline) {
		select {
		case err := <-startErr:
			return fmt.Errorf("daemon failed to start: %w", err)
		case <-ticker.C:
			s := d.Status()
			if s == "locked" || s == "unlocked" {
				return nil
			}
		}
	}
	return fmt.Errorf("timeout waiting for daemon to start")
}

// seedSecrets imports secrets from a YAML seed file into the daemon.
func seedSecrets(d *daemon.Daemon, seedPath string) error {
	data, err := os.ReadFile(seedPath)
	if err != nil {
		return fmt.Errorf("failed to read seed file: %w", err)
	}

	var sc devSeedConfig
	if err := yaml.Unmarshal(data, &sc); err != nil {
		return fmt.Errorf("failed to parse seed file: %w", err)
	}
	// An unknown shape (for example the nested JSON that 'secrets import' reads)
	// parses to an empty list: say so instead of reporting a seeded database.
	if len(sc.Secrets) == 0 {
		return fmt.Errorf("%s has no entries under 'secrets:'; each entry needs namespace, key and value (client is optional)", seedPath)
	}

	for _, s := range sc.Secrets {
		client := s.Client
		if client == "" {
			client = devCommonClient
		}

		// Register the seed client on demand — "gaia dev" is meant to work
		// unattended with no separate registration step, and RegisterClient
		// rejects "common" as a reserved name, so only register non-common
		// clients. Tolerate a client that is already registered (e.g. a
		// previous seed run, or two seed entries sharing a client).
		if client != devCommonClient {
			if err := d.RegisterClient(client); err != nil && !errors.Is(err, gaiaerrors.ErrClientExists) {
				return fmt.Errorf("failed to register seed client %q: %w", client, err)
			}
		}

		if err := d.AddSecret(client, s.Namespace, s.Key, s.Value); err != nil {
			return fmt.Errorf("failed to seed %s/%s/%s: %w", client, s.Namespace, s.Key, err)
		}
	}
	return nil
}

func printDevConnectionInfo(cfg *config.Config) {
	fmt.Println()
	fmt.Println("╔══════════════════════════════════════════╗")
	fmt.Println("║  Gaia dev daemon is running              ║")
	fmt.Println("╚══════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("  Address:   %s\n", cfg.Daemon.ListenAddr)
	fmt.Printf("  Certs:     %s/\n", cfg.TLS.CertsDirectory)
	fmt.Printf("  CA cert:   %s/%s\n", cfg.TLS.CertsDirectory, cfg.TLS.CACert)
	fmt.Println()
	fmt.Println("  Example client connection:")
	fmt.Printf("    gaia --config %s/gaia-config.yaml secrets export\n", cfg.UnsafeDir)
	fmt.Println()
	fmt.Println("  Press Ctrl+C to stop.")
	fmt.Println()
}

func init() {
	rootCmd.AddCommand(devCmd)
	devCmd.Flags().StringVar(&devDir, "dir", "", "Working directory for dev mode (default: ./gaia-dev)")
	devCmd.Flags().StringVar(&devPassphrase, "passphrase", "", "Master passphrase (or set GAIA_PASSPHRASE env var)")
	devCmd.Flags().StringVar(&devSeedFile, "seed", "", "Path to a YAML file with secrets to seed on startup")
}
