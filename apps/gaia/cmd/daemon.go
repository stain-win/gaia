package cmd

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/daemon"
	"github.com/stain-win/gaia/apps/gaia/internal/docmeta"
	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
	gaialog "github.com/stain-win/gaia/apps/gaia/log"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

const DaemonStopTimeout = 5 * time.Second

// ExitCodeUnlockFailed is returned by `gaia start` when a non-interactive unlock
// via --passphrase-file / GAIA_PASSPHRASE_FILE fails (wrong passphrase, loose file
// permissions, or a missing file). It is distinct from a generic exit 1 so an
// orchestrator (systemd, Docker, Kubernetes) can tell "won't unlock" apart from any
// other startup failure rather than seeing an identical crash loop (D-16).
const ExitCodeUnlockFailed = 3

var (
	grpcPort       string
	dbFile         string
	certsDir       string
	unsafeMode     bool
	unsafeDir      string
	ephemeralMode  bool
	passphraseFile string
)

// startCmd is the Cobra command for `gaia start`.
var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the Gaia daemon",
	Long: `The start command launches the Gaia daemon process.

The daemon runs in the foreground and is designed to be managed by a service
manager like systemd or launchd. It will start, open its database, and begin
listening for secure gRPC connections from authorized clients.

By default, the daemon starts in a locked state and must be explicitly unlocked
with the 'gaia unlock' command before it will serve secrets. This ensures that
even after a system reboot, secrets are not exposed until an operator
intervenes.

Configuration values can be overridden from the config file using flags.
For example:
  gaia start --db-file /var/lib/gaia/data.db
  gaia start --grpc-port :60051

Use this when: running the daemon for real — a service manager (systemd,
launchd, Docker, Kubernetes) supervises the process in the foreground. By
default it comes up locked; pass --passphrase-file (or set
GAIA_PASSPHRASE_FILE — the flag wins when both are set) for a non-interactive
unlock, or run 'gaia unlock' separately.

  --unsafe     Local development against a persistent local directory with
               relaxed passphrase strength. The flag is sticky to the
               database in both directions — a safe database refuses
               --unsafe and an unsafe database refuses a safe start — and
               there is no migration path from an unsafe database to a
               production one.
  --ephemeral  Everything lives in memory only and is gone on process exit.
               Requires --unsafe.

Use instead: 'gaia dev' when initialization and unlock should happen
automatically instead of as separate steps; 'gaia setup' for an interactive
first-time walkthrough.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Starting Gaia daemon. Press Ctrl+C to stop.")

		cfg := gaiaDaemon.GetConfig()

		// Override with flags if set
		if grpcPort != "" {
			normalizedAddr, err := normalizeListenAddr(grpcPort)
			if err != nil {
				return err
			}
			cfg.Daemon.ListenAddr = normalizedAddr
		}
		if dbFile != "" {
			cfg.Daemon.DBFile = dbFile
		}
		if certsDir != "" {
			cfg.TLS.CertsDirectory = certsDir
			cfg.TLS.CACert = "ca.crt"
			cfg.TLS.ServerCert = "server.crt"
			cfg.TLS.ServerKey = "server.key"
		}

		// --ephemeral requires --unsafe
		if ephemeralMode && !unsafeMode {
			return fmt.Errorf("--ephemeral requires --unsafe; ephemeral mode is for local development only")
		}

		// Handle unsafe local dev mode
		if unsafeMode {
			if err := configureUnsafeMode(cfg); err != nil {
				return err
			}
			// configureUnsafeMode rewrites cfg.Log.FilePath to point inside the
			// unsafe dir — re-init the logger so it (and everything logged
			// below) actually goes there instead of the pre-override path (CR-01).
			gaialog.Init(gaialog.ParseLevel(cfg.Log.Level), cfg.Log.FilePath, true)
			gaialog.Get().Warn("daemon running in UNSAFE LOCAL DEV MODE",
				"dir", cfg.UnsafeDir,
				"mode", "unsafe",
			)
		}

		// Handle ephemeral mode (requires --unsafe)
		if ephemeralMode {
			if err := configureEphemeralMode(cfg); err != nil {
				return err
			}
		}

		// Serialize the resolved unsafe-mode config so a later
		// `gaia -c <dir>/gaia-config.yaml` invocation (clients register,
		// policy set, doctor) reaches this daemon instead of falling back
		// to the platform default listen address (UAT gap 1). Placed after
		// every flag override and both mode configurations above, so the
		// written file reflects the fully-resolved runtime config.
		if unsafeMode {
			writtenPath, err := writeUnsafeConfigIfAbsent(cfg)
			if err != nil {
				return err
			}
			if writtenPath != "" {
				fmt.Printf("Wrote unsafe-mode config: %s\n", writtenPath)
			} else if !cfg.EphemeralMode {
				target := filepath.Join(cfg.UnsafeDir, "gaia-config.yaml")
				if notice := staleAddressNotice(cfg, target); notice != "" {
					fmt.Fprintln(os.Stderr, notice)
				}
			}
		}

		// Resolve the non-interactive-unlock passphrase file path with
		// flag-wins-over-env precedence (D-17). The secret itself never enters
		// the environment or argv — only this path does, and a path is not
		// sensitive.
		resolvedPassphraseFile := passphraseFile
		if resolvedPassphraseFile == "" {
			resolvedPassphraseFile = os.Getenv("GAIA_PASSPHRASE_FILE")
		}
		if resolvedPassphraseFile != "" {
			absPath, err := filepath.Abs(resolvedPassphraseFile)
			if err != nil {
				return fmt.Errorf("failed to resolve --passphrase-file path: %w", err)
			}
			cfg.PassphraseFile = absPath
		}

		// Re-create daemon with updated config
		gaiaDaemon = daemon.NewDaemon(cfg)

		// SIGINT/SIGTERM take the same graceful path as `gaia stop`. Installed
		// before Start so a signal landing while Start is still loading
		// credentials or reading the passphrase file is not lost: Start checks
		// for it immediately before binding the listener.
		signalReceived, releaseShutdown := notifyShutdown(gaiaDaemon, shutdownGrace, os.Exit)

		if cfg.UnsafeMode || cfg.EphemeralMode {
			host, _, err := net.SplitHostPort(cfg.Daemon.ListenAddr)
			if err == nil && host != "127.0.0.1" && host != "::1" && host != "localhost" {
				gaialog.Get().Error("CRITICAL WARNING: Running in UNSAFE mode bound to a non-loopback address. This exposes a weakened daemon to the network!", "listen_addr", cfg.Daemon.ListenAddr)
				fmt.Fprintf(os.Stderr, "\nCRITICAL WARNING: Running in UNSAFE mode bound to a non-loopback address. This exposes a weakened daemon to the network!\n\n")
			}
		}

		err := gaiaDaemon.Start(cfg)
		releaseShutdown()

		// Clean up ephemeral temp dir after daemon stops
		if ephemeralMode && cfg.EphemeralDir != "" {
			_ = os.RemoveAll(cfg.EphemeralDir)
		}

		if err != nil {
			// A signal that landed before the listener was bound: no listener
			// was ever bound and the key was wiped. Exit 128+signal so a
			// supervisor sees the interrupted start for what it is.
			if errors.Is(err, daemon.ErrStartInterrupted) {
				sig := signalReceived()
				fmt.Fprintf(os.Stderr, "daemon start interrupted by %v; no listener was bound\n", sig)
				os.Exit(exitCodeForSignal(sig))
			}
			// A failed non-interactive unlock gets a distinct exit code so an
			// orchestrator can tell "won't unlock" apart from any other startup
			// failure instead of seeing a generic exit 1 (D-16).
			if errors.Is(err, gaiaerrors.ErrInvalidPassphrase) ||
				errors.Is(err, gaiaerrors.ErrPassphraseFilePermissions) ||
				errors.Is(err, gaiaerrors.ErrPassphraseFileMissing) {
				fmt.Fprintf(os.Stderr, "daemon failed to start: %v\n", err)
				os.Exit(ExitCodeUnlockFailed)
			}
			return fmt.Errorf("daemon failed to start: %w", err)
		}
		return nil
	},
}

// stopCmd is the Cobra command for `gaia stop`.
var stopCmd = &cobra.Command{
	Use:   "stop",
	Short: "Stop the Gaia daemon",
	Long:  `The stop command gracefully shuts down the running Gaia daemon.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Sending stop command to Gaia daemon...")
		ctx, cancel := context.WithTimeout(context.Background(), DaemonStopTimeout)
		defer cancel()

		cfg := gaiaDaemon.GetConfig()
		conn, err := getClientConn(cfg)
		if err != nil {
			return fmt.Errorf("could not connect to daemon (is it running?): %w", err)
		}
		defer closeConn(conn)

		client := pb.NewGaiaAdminClient(conn)
		if _, err = client.Stop(ctx, &pb.StopRequest{}); err != nil {
			return fmt.Errorf("failed to send stop command: %w", err)
		}

		fmt.Println("Gaia daemon stop command sent successfully.")
		return nil
	},
}

// restartCmd is the Cobra command for `gaia restart`.
var restartCmd = &cobra.Command{
	Use:   "restart",
	Short: "Restart the Gaia daemon",
	Long: `The restart command stops the running Gaia daemon.

Since the daemon runs in the foreground, you will need to start it again
manually after it stops. This is equivalent to running 'gaia stop' followed
by 'gaia start'.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Stopping Gaia daemon for restart...")
		ctx, cancel := context.WithTimeout(context.Background(), DaemonStopTimeout)
		defer cancel()

		cfg := gaiaDaemon.GetConfig()
		conn, err := getClientConn(cfg)
		if err != nil {
			return fmt.Errorf("could not connect to daemon (is it running?): %w", err)
		}
		defer closeConn(conn)

		client := pb.NewGaiaAdminClient(conn)
		if _, err = client.Stop(ctx, &pb.StopRequest{}); err != nil {
			return fmt.Errorf("failed to send stop command: %w", err)
		}

		fmt.Println("Gaia daemon stopped successfully.")
		fmt.Println("To complete the restart, run: gaia start")
		return nil
	},
}

// statusCmd is the Cobra command for `gaia status`.
var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show the status of the Gaia daemon",
	Long:  `The status command returns the current operational status of the Gaia daemon.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := gaiaDaemon.GetConfig()
		ctx, cancel := context.WithTimeout(context.Background(), cfg.GRPCClientTimeout)
		defer cancel()

		conn, err := getClientConn(cfg)
		if err != nil {
			fmt.Printf("Gaia daemon status: %s\n", daemon.StatusStopped)
			return nil
		}
		defer closeConn(conn)

		client := pb.NewGaiaAdminClient(conn)
		res, err := client.GetStatus(ctx, &pb.GetStatusRequest{})
		if err != nil {
			return fmt.Errorf("failed to get daemon status: %w", err)
		}

		fmt.Printf("Gaia daemon status: %s\n", res.Status)
		return nil
	},
}

// normalizeListenAddr converts a caller-supplied --port value into a valid
// gRPC bind address (UAT gap 3). Empty input returns empty with no error,
// so an unset flag still means "no override" and the loopback default in
// config.NewDefaultConfig survives untouched.
//
// A bare port (no colon) normalizes to ":PORT" — all interfaces — per
// Decision 2 in 01-08-PLAN.md: "-p :50078" already works today and has
// always meant all interfaces, and the command's own Long text already
// documents "--grpc-port :60051". Normalizing a bare port to loopback
// instead would make "-p 50078" and "-p :50078" bind different addresses,
// a worse trap than the one being fixed (T-08-03, an accepted residual —
// the loopback default itself is unchanged when the flag is absent).
//
// A value already containing a colon is validated with net.SplitHostPort
// and returned unchanged on success. Every rejection names both accepted
// forms — a bare port and a host:port pair — so the caller reads its own
// contract rather than net.Listen's "missing port in address".
func normalizeListenAddr(v string) (string, error) {
	if v == "" {
		return "", nil
	}

	const usage = "expected a bare port (e.g. 50078, which binds all interfaces) or a host:port pair (e.g. 127.0.0.1:50078)"

	if !strings.Contains(v, ":") {
		port, err := strconv.Atoi(v)
		if err != nil || port < 1 || port > 65535 {
			return "", fmt.Errorf("invalid --port value %q: %s", v, usage)
		}
		return ":" + v, nil
	}

	_, port, err := net.SplitHostPort(v)
	if err != nil {
		return "", fmt.Errorf("invalid --port value %q: %s (%v)", v, usage, err)
	}
	portNum, err := strconv.Atoi(port)
	if err != nil || portNum < 1 || portNum > 65535 {
		return "", fmt.Errorf("invalid --port value %q: %s", v, usage)
	}

	return v, nil
}

// configureUnsafeMode sets up the config for unsafe local dev mode.
// It resolves the --dir path, creates directories, overrides all config paths,
// and prints a warning banner.
func configureUnsafeMode(cfg *config.Config) error {
	dir := unsafeDir
	if dir == "" {
		dir = "gaia-dev"
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("failed to resolve unsafe dir path: %w", err)
	}

	// Create directories
	if err := os.MkdirAll(absDir, 0700); err != nil {
		return fmt.Errorf("failed to create unsafe dir: %w", err)
	}
	certsPath := filepath.Join(absDir, "certs")
	if err := os.MkdirAll(certsPath, 0700); err != nil {
		return fmt.Errorf("failed to create unsafe certs dir: %w", err)
	}

	// Override all config paths to point inside the unsafe dir
	cfg.Daemon.DBFile = filepath.Join(absDir, "gaia.db")
	cfg.TLS.CertsDirectory = certsPath
	cfg.TLS.CACert = "ca.crt"
	cfg.TLS.ServerCert = "server.crt"
	cfg.TLS.ServerKey = "server.key"
	cfg.Log.FilePath = filepath.Join(absDir, "gaia.log")
	cfg.UnsafeMode = true
	cfg.UnsafeDir = absDir

	// Override audit file backend paths if configured
	for i := range cfg.Audit.Backends {
		if cfg.Audit.Backends[i].Type == "file" {
			cfg.Audit.Backends[i].Path = filepath.Join(absDir, "audit.log")
		}
	}

	printUnsafeWarning(absDir)
	return nil
}

// writeUnsafeConfigIfAbsent is the single place this codebase serializes a
// running unsafe-mode daemon's resolved config to
// <cfg.UnsafeDir>/gaia-config.yaml (UAT gap 1, T-08-01, T-08-02). It exists
// so a later `gaia -c <dir>/gaia-config.yaml` invocation — clients register,
// policy set, doctor — reaches the daemon this process actually configured,
// instead of falling back to the platform default listen address.
//
// It returns the resolved path written, or an empty path and no error when
// nothing was written (not unsafe mode, ephemeral mode, or the file already
// exists).
//
// It never overwrites an existing file: CLAUDE.md's unsafe-mode directory
// layout says the config is "auto-generated if absent", and 01-UAT.md's
// missing[] says the same in as many words. A retrying agent must never
// invalidate a config a running service is using (T-08-02). Callers should
// use staleAddressNotice when nothing was written, so a stale on-disk
// address is a named condition rather than a silent connection refusal
// later.
//
// Serialization is delegated entirely to config.Save — the codebase's
// single config writer — so this function can never drift from it. It
// already writes mode 0600 and already excludes the five runtime-only
// fields (UnsafeMode, UnsafeDir, EphemeralMode, EphemeralDir,
// PassphraseFile) via their yaml:"-" tags. The emitted file MAY carry
// audit.hmac_key when the base config declares one (T-08-01) — it is
// copied, never invented, and protected at rest by the same 0600 file mode
// inside the 0700 directory configureUnsafeMode already created — so this
// file must never be committed to version control.
//
// Ephemeral runs (cfg.EphemeralMode) write nothing: an ephemeral
// certificate directory is a temp path removed after Stop, so persisting a
// config that points at it would be actively misleading.
func writeUnsafeConfigIfAbsent(cfg *config.Config) (string, error) {
	if !cfg.UnsafeMode || cfg.EphemeralMode {
		return "", nil
	}

	target := filepath.Join(cfg.UnsafeDir, "gaia-config.yaml")
	if _, err := os.Stat(target); err == nil {
		return "", nil
	}

	if _, err := config.Save(cfg, target); err != nil {
		return "", fmt.Errorf("failed to write unsafe-mode config: %w", err)
	}
	return target, nil
}

// staleAddressNotice compares the in-memory resolved bind address against
// the daemon.listen_addr already recorded in an existing
// <cfg.UnsafeDir>/gaia-config.yaml, returning a one-line message naming the
// file and both addresses when they differ, or an empty string when they
// agree or the existing file cannot be loaded. It is a pure
// string-returning function — deliberately not printed here — so it stays
// unit-testable without capturing stderr; the caller decides where to emit
// it.
func staleAddressNotice(cfg *config.Config, existingPath string) string {
	existing, err := config.Load(existingPath)
	if err != nil {
		return ""
	}
	if existing.Daemon.ListenAddr == cfg.Daemon.ListenAddr {
		return ""
	}
	return fmt.Sprintf(
		"notice: %s already records daemon.listen_addr %q; this start is binding %q — the on-disk config was not updated (existing files are never overwritten)",
		existingPath, existing.Daemon.ListenAddr, cfg.Daemon.ListenAddr,
	)
}

// configureEphemeralMode sets up the config for ephemeral (in-memory) mode.
// It creates a temp directory for certs, auto-generates them, and sets EphemeralMode=true.
// The DB file path is set by daemon.InitializeDB at startup (new temp file each run).
func configureEphemeralMode(cfg *config.Config) error {
	tmpDir, err := os.MkdirTemp("", "gaia-ephemeral-*")
	if err != nil {
		return fmt.Errorf("failed to create ephemeral temp dir: %w", err)
	}

	certsPath := filepath.Join(tmpDir, "certs")
	if err := os.MkdirAll(certsPath, 0700); err != nil {
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("failed to create ephemeral certs dir: %w", err)
	}

	cfg.TLS.CertsDirectory = certsPath
	cfg.TLS.CACert = "ca.crt"
	cfg.TLS.ServerCert = "server.crt"
	cfg.TLS.ServerKey = "server.key"
	cfg.EphemeralMode = true
	cfg.EphemeralDir = tmpDir

	// Auto-generate certs for the ephemeral session (mTLS still active)
	if err := certs.GenerateCA(cfg, "Gaia Ephemeral CA"); err != nil {
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("failed to generate ephemeral CA: %w", err)
	}
	if err := certs.GenerateServerCertificate(cfg, "localhost"); err != nil {
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("failed to generate ephemeral server cert: %w", err)
	}
	if err := certs.GenerateClientCertificate(cfg, "gaia_client"); err != nil {
		_ = os.RemoveAll(tmpDir)
		return fmt.Errorf("failed to generate ephemeral client cert: %w", err)
	}

	printEphemeralWarning()
	return nil
}

func printEphemeralWarning() {
	fmt.Fprintf(os.Stderr, "\n"+
		"╔══════════════════════════════════════════════════════════════════╗\n"+
		"║  ⚠  UNSAFE LOCAL DEV MODE — EPHEMERAL (NO DATA PERSISTENCE) ⚠  ║\n"+
		"║                                                                  ║\n"+
		"║  All data is IN-MEMORY ONLY. Nothing survives process exit.     ║\n"+
		"║  ALL DATA AND AUDIT LOGS WILL BE LOST ON EXIT.                  ║\n"+
		"║  mTLS is still active. Do NOT store real secrets here.          ║\n"+
		"╚══════════════════════════════════════════════════════════════════╝\n\n")
}

func printUnsafeWarning(absDir string) {
	fmt.Fprintf(os.Stderr, "\n"+
		"╔══════════════════════════════════════════════════════════════╗\n"+
		"║  WARNING: UNSAFE LOCAL DEV MODE — NOT FOR PRODUCTION USE    ║\n"+
		"║                                                              ║\n"+
		"║  All data is stored in:                                      ║\n"+
		"║    %s\n"+
		"║                                                              ║\n"+
		"║  Passphrase strength is NOT enforced.                        ║\n"+
		"║  This database CANNOT be migrated to safe mode.             ║\n"+
		"║  Do NOT store real secrets here.                             ║\n"+
		"╚══════════════════════════════════════════════════════════════╝\n\n",
		absDir)
}

func init() {
	startCmd.Flags().StringVarP(&grpcPort, "port", "p", "", "The gRPC bind address: a bare port (e.g. 50078, binds ALL interfaces) or a host:port pair (e.g. 127.0.0.1:50078)")
	startCmd.Flags().StringVarP(&dbFile, "db-file", "d", "", "The path to the BoltDB file")
	startCmd.Flags().StringVarP(&certsDir, "certs-dir", "C", "", "The directory containing TLS certificates")
	startCmd.Flags().BoolVar(&unsafeMode, "unsafe", false, "Run in unsafe local dev mode (relaxed passphrase, local directory)")
	startCmd.Flags().StringVar(&unsafeDir, "dir", "", "Working directory for unsafe mode (default: ./gaia-dev)")
	startCmd.Flags().BoolVar(&ephemeralMode, "ephemeral", false, "Run in ephemeral mode: all data is in-memory only and lost on exit (requires --unsafe)")
	mustAnnotateFlag(startCmd, "unsafe", docmeta.AnnotationDevOnly)
	mustAnnotateFlag(startCmd, "dir", docmeta.AnnotationDevOnly)
	mustAnnotateFlag(startCmd, "ephemeral", docmeta.AnnotationDevOnly)
	startCmd.Flags().StringVar(&passphraseFile, "passphrase-file", "", "Path to a file holding the master passphrase, for non-interactive unlock (or set GAIA_PASSPHRASE_FILE)")
}
