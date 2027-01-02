package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/daemon"
	"github.com/stain-win/gaia/apps/gaia/encrypt"
	"github.com/stain-win/gaia/apps/gaia/internal/docmeta"
	"github.com/stain-win/gaia/apps/gaia/internal/secutil"
	"golang.org/x/term"
)

var (
	autoGenCerts       bool
	skipCerts          bool
	initUnsafeMode     bool
	initPassphraseFile string
)

// stdinIsInteractive reports whether stdin is attached to a real terminal.
// It is a function variable rather than a direct term.IsTerminal call so
// tests can force both the interactive and the non-interactive row
// deterministically, instead of depending on whatever stdin the test
// harness happens to attach.
var stdinIsInteractive = func() bool { return term.IsTerminal(int(os.Stdin.Fd())) }

// errNonInteractive is the sentinel every non-interactive guard error
// wraps, so callers can distinguish "the guard fired" from any other error
// a downstream step (e.g. an actual TUI form) might produce.
var errNonInteractive = errors.New("no terminal is available")

// nonInteractiveError builds a guard message for a command surface that
// requires an interactive terminal. It states that no terminal is
// available, names the surface that needs one, and names the flags that
// make the run non-interactive — deliberately never the TUI library, so the
// reader is pointed at the fix rather than at the layer that failed (UAT
// gap 2: the raw huh "could not open a new TTY" error used to leak here).
func nonInteractiveError(surface string, flags ...string) error {
	return fmt.Errorf("%w: %s requires an interactive terminal; pass %s to continue non-interactively",
		errNonInteractive, surface, strings.Join(flags, " or "))
}

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("86")).
			MarginBottom(1)

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("42"))

	warningStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("214"))

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("196"))

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("246"))

	stepStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("99"))
)

// initCmd is the Cobra command for `gaia init`.
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize Gaia secure storage",
	Long: `The init command guides you through the process of setting up Gaia's encrypted database and mTLS certificates.

This is a one-time operation that:
  • Creates an encrypted database with your master passphrase
  • Generates mTLS certificates for secure communication (optional)
  • Sets up the necessary directory structure

Once initialized, this command will not run again unless the database file is deleted.

Use this when: setting up a real installation for the first time. init
creates the database and derives the master key. It accepts
--passphrase-file (or GAIA_PASSPHRASE_FILE) for non-interactive use; in safe
mode an inline GAIA_PASSPHRASE environment variable is refused — pass a
passphrase file instead.

Use instead: 'gaia setup' for a guided interactive walkthrough with more
hand-holding; 'gaia dev' for a throwaway local instance that also generates
certificates and starts the daemon automatically.
`,
	RunE: runInit,
}

func runInit(_ *cobra.Command, _ []string) error {
	cfg := gaiaDaemon.GetConfig()
	if dbFile != "" {
		cfg.Daemon.DBFile = dbFile
	}
	if initUnsafeMode {
		// Resolve the same --dir-based layout that `gaia start --unsafe` uses,
		// so the database `init` creates is the one `start` looks for.
		if err := configureUnsafeMode(cfg); err != nil {
			return err
		}
	}

	// Print welcome banner
	fmt.Println()
	fmt.Println(titleStyle.Render("🔐 Welcome to Gaia - Secure Secret Management"))
	fmt.Println()
	fmt.Println(infoStyle.Render("This wizard will guide you through the initial setup."))
	fmt.Println()

	// Check if already initialized
	if _, err := os.Stat(cfg.Daemon.DBFile); err == nil {
		fmt.Println(errorStyle.Render("✗ Gaia is already initialized"))
		fmt.Printf("\n  Database file found at: %s\n", cfg.Daemon.DBFile)
		fmt.Println("\n  To re-initialize, please delete the existing database file first:")
		fmt.Printf("    rm %s\n", cfg.Daemon.DBFile)
		fmt.Println()
		return errors.New("database already exists")
	}

	// Step 1: Setup passphrase
	fmt.Println(stepStyle.Render("Step 1/3: Master Passphrase Setup"))
	fmt.Println()

	passphraseBytes, err := resolvePassphraseSource(cfg, initPassphraseFile, func() ([]byte, error) {
		return promptForPassphraseInteractive(cfg)
	})
	if err != nil {
		fmt.Println()
		fmt.Println(warningStyle.Render("Initialization cancelled."))
		return err
	}
	defer secutil.WipeBytes(passphraseBytes)
	passphrase := string(passphraseBytes)

	// The prompt checks the passphrase as it is typed; one from a file is checked
	// here, before any certificate is written.
	if !cfg.UnsafeMode {
		if err := daemon.CheckNewPassphrase(passphrase); err != nil {
			fmt.Println()
			fmt.Println(errorStyle.Render("✗ The master passphrase is too weak. Nothing was written"))
			return err
		}
	}

	// Step 2: Certificate setup
	fmt.Println()
	fmt.Println(stepStyle.Render("Step 2/3: mTLS Certificate Setup"))
	fmt.Println()

	var certState certsState
	if !skipCerts {
		var err error
		certState, err = handleCertificateSetup(cfg)
		if err != nil {
			fmt.Println()
			fmt.Println(errorStyle.Render("✗ Certificate setup failed"))
			return err
		}
	} else {
		fmt.Println(infoStyle.Render("Certificate generation skipped (--skip-certs flag)"))
		// --skip-certs says init must not generate, not that nothing is there:
		// report what the certs directory actually holds so the summary never
		// recommends regenerating a CA that already exists (WR-17).
		certState, _ = certsOnDisk(cfg, true)
	}

	// Step 3: Initialize database
	fmt.Println()
	fmt.Println(stepStyle.Render("Step 3/3: Database Initialization"))
	fmt.Println()

	if err := initializeDatabase(cfg, passphrase); err != nil {
		fmt.Println()
		fmt.Println(errorStyle.Render("✗ Database initialization failed"))
		return err
	}

	// Success summary
	printSuccessSummary(cfg, certState)

	return nil
}

// promptForPassphrase interactively prompts for and confirms a new master
// passphrase. Reading from GAIA_PASSPHRASE / GAIA_PASSPHRASE_FILE happens one
// layer up in resolvePassphraseSource (D-13, D-14); this function is only the
// interactive fallback.
func promptForPassphrase(unsafeMode bool) (string, error) {
	var passphrase string
	var passphraseConfirm string

	validatePassphrase := func(s string) error {
		if unsafeMode {
			if len(s) == 0 {
				return errors.New("passphrase cannot be empty")
			}
			return nil
		}
		if len(s) < 8 {
			return errors.New("passphrase must be at least 8 characters")
		}
		_, err := encrypt.ValidatePassword(s)
		if err != nil {
			return fmt.Errorf("weak passphrase: %v", err)
		}
		return nil
	}

	noteDesc := "Your master passphrase encrypts all secrets in the database.\n" +
		"Requirements:\n" +
		"  • At least 8 characters\n" +
		"  • Mix of uppercase and lowercase recommended\n" +
		"  • Include numbers and special characters\n" +
		"\n⚠️  This passphrase cannot be recovered if lost!"
	if unsafeMode {
		noteDesc = "Your master passphrase encrypts all secrets in the database.\n" +
			"⚠️  UNSAFE MODE: Passphrase strength is NOT enforced.\n" +
			"\n⚠️  This passphrase cannot be recovered if lost!"
	}

	form := huh.NewForm(
		huh.NewGroup(
			huh.NewNote().
				Title("Secure Your Data").
				Description(noteDesc),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("Master passphrase").
				Description("Choose a strong passphrase").
				Value(&passphrase).
				EchoMode(huh.EchoModePassword).
				Validate(validatePassphrase),
		),
		huh.NewGroup(
			huh.NewInput().
				Title("Confirm passphrase").
				Description("Enter the same passphrase again").
				Value(&passphraseConfirm).
				EchoMode(huh.EchoModePassword).
				Validate(func(s string) error {
					if s != passphrase {
						return errors.New("passphrases do not match")
					}
					return nil
				}),
		),
	)

	if err := form.Run(); err != nil {
		return "", err
	}

	fmt.Println(successStyle.Render("✓ Passphrase validated"))
	return passphrase, nil
}

// promptForPassphraseInteractive is the interactive fallback runInit passes
// to resolvePassphraseSource. It guards against a non-interactive stdin
// before constructing any TUI form (UAT gap 2). The guard lives here,
// inside the callback, rather than inside resolvePassphraseSource itself —
// that helper is shared with start, unlock, and rotate-password, and
// widening its behavior is out of this plan's scope.
func promptForPassphraseInteractive(cfg *config.Config) ([]byte, error) {
	if !stdinIsInteractive() {
		return nil, nonInteractiveError("passphrase prompt", "--passphrase-file")
	}
	s, err := promptForPassphrase(cfg.UnsafeMode)
	if err != nil {
		return nil, err
	}
	return []byte(s), nil
}

// handleCertificateSetup runs the certificate step of `gaia init` and reports
// what it did: certsStateGenerated for a fresh generation, certsStateReused when
// the existing certificates were kept, certsStateNone when none were made.
func handleCertificateSetup(cfg *config.Config) (certsState, error) {
	// Non-interactive guard, checked before anything else in this function:
	// one guard at the entry point covers both form paths below (the
	// reuse-existing confirm and the generation form), because every route
	// through this function that reaches a form does so with autoGenCerts
	// false — --skip-certs already bypasses this function entirely at the
	// caller. The guard returns an error; it never falls through to
	// generation and never behaves as though --skip-certs had been passed
	// (D-12 principle: mTLS stays mandatory).
	if !autoGenCerts && !stdinIsInteractive() {
		return certsStateNone, nonInteractiveError("certificate setup", "--auto-certs", "--skip-certs")
	}

	// Check if certificates already exist
	// Only "does not exist" means absent: a certificates directory that cannot
	// be inspected is a failure, never a licence to generate (a CA init could
	// not see must not be replaced).
	diskState, diskDetail := certsOnDisk(cfg, false)
	if diskState == certsStateUnreadable {
		return certsStateNone, fmt.Errorf("cannot tell whether certificates already exist in %s: %w. Nothing was written. Fix access to that directory and run `gaia init` again",
			cfg.TLS.CertsDirectory, diskDetail.Err)
	}
	certsExist := diskState == certsStateReused
	// replaceConfirmed is true only when the operator answered the "Use existing
	// certificates?" form with no: the one explicit decision to replace what is
	// on disk.
	replaceConfirmed := false

	if certsExist {
		fmt.Println(infoStyle.Render("Existing certificates found"))

		if autoGenCerts {
			fmt.Println(infoStyle.Render("Automated mode: relying on existing certs..."))
			return certsStateReused, nil
		}

		var useCerts bool
		useForm := huh.NewForm(
			huh.NewGroup(
				huh.NewConfirm().
					Title("Use existing certificates?").
					Description(fmt.Sprintf("Found certificates in %s/\nDo you want to use them?", cfg.TLS.CertsDirectory)).
					Value(&useCerts),
			),
		)

		if err := useForm.Run(); err != nil {
			return certsStateNone, err
		}

		if useCerts {
			fmt.Println(successStyle.Render("✓ Using existing certificates"))
			return certsStateReused, nil
		}
		replaceConfirmed = true
	}

	// A CA on disk without a server certificate is not an empty directory:
	// generating here would silently replace it and invalidate every
	// certificate issued from it. Refuse, with the remedy for what is there.
	if !replaceConfirmed && (diskState == certsStateCAOnly || diskState == certsStateCAIncomplete) {
		return certsStateNone, fmt.Errorf("a CA already exists in %s and `gaia init` will not replace it, since every certificate issued from it would stop working. Nothing was written. %s",
			cfg.TLS.CertsDirectory, certsDeclineHint(diskState, diskDetail))
	}

	// Prompt for certificate generation
	var generateCerts bool

	if autoGenCerts {
		generateCerts = true
	} else {
		certForm := huh.NewForm(
			huh.NewGroup(
				huh.NewNote().
					Title("mTLS Certificates").
					Description("Gaia uses mutual TLS (mTLS) for secure communication.\n"+
						"This requires:\n"+
						"  • A Certificate Authority (CA)\n"+
						"  • A server certificate\n"+
						"  • Client certificates (generated when registering clients)\n"),
			),
			huh.NewGroup(
				huh.NewConfirm().
					Title("Generate certificates now?").
					Description("Recommended for new installations").
					Value(&generateCerts).
					Affirmative("Yes, generate them").
					Negative("No, I'll do it later"),
			),
		)

		if err := certForm.Run(); err != nil {
			return certsStateNone, err
		}
	}

	if !generateCerts {
		fmt.Println(warningStyle.Render("⚠ Certificates not generated"))
		state, detail := certsOnDisk(cfg, false)
		fmt.Println(infoStyle.Render("  " + certsDeclineHint(state, detail)))
		return state, nil
	}

	// Generate certificates
	fmt.Println()
	fmt.Println(infoStyle.Render("Generating mTLS certificates..."))

	// Create a certs directory. 0700, not 0755, matching the 0700 convention
	// documented in CLAUDE.md and already followed by configureUnsafeMode /
	// writeClientBundle (WR-04) — otherwise any local user can enumerate
	// ca.crt/ca.key filenames and mtimes even though the files themselves
	// are 0600/0644.
	if err := os.MkdirAll(cfg.TLS.CertsDirectory, 0700); err != nil {
		return certsStateNone, fmt.Errorf("failed to create certs directory: %w", err)
	}

	// Generate CA
	fmt.Print(infoStyle.Render("  • Creating Certificate Authority... "))
	if err := certs.GenerateCA(cfg, "Gaia Root CA"); err != nil {
		fmt.Println(errorStyle.Render("✗"))
		return certsStateNone, fmt.Errorf("failed to generate CA: %w", err)
	}
	fmt.Println(successStyle.Render("✓"))

	// Generate server certificate
	fmt.Print(infoStyle.Render("  • Creating server certificate... "))
	if err := certs.GenerateServerCertificate(cfg, "localhost"); err != nil {
		fmt.Println(errorStyle.Render("✗"))
		return certsStateNone, fmt.Errorf("failed to generate server certificate: %w", err)
	}
	fmt.Println(successStyle.Render("✓"))

	// Generate admin client certificate
	fmt.Print(infoStyle.Render("  • Creating admin client certificate... "))
	if err := certs.GenerateAdminClientCertificate(cfg, "gaia_client"); err != nil {
		fmt.Println(errorStyle.Render("✗"))
		return certsStateNone, fmt.Errorf("failed to generate client certificate: %w", err)
	}
	fmt.Println(successStyle.Render("✓"))

	fmt.Println()
	fmt.Println(successStyle.Render("✓ Certificates generated successfully"))

	return certsStateGenerated, nil
}

func initializeDatabase(cfg *config.Config, passphrase string) error {
	fmt.Println(infoStyle.Render("Creating encrypted database..."))

	// Ensure the directory exists. 0700, not 0755 (WR-04) — see the
	// certs-directory comment in handleCertificateSetup above.
	dbDir := filepath.Dir(cfg.Daemon.DBFile)
	if err := os.MkdirAll(dbDir, 0700); err != nil {
		return fmt.Errorf("failed to create database directory: %w", err)
	}

	// Initialize the database
	d := daemon.NewDaemon(cfg)
	if err := d.InitializeDB(passphrase); err != nil {
		return fmt.Errorf("failed to initialize database: %w", err)
	}

	fmt.Println(successStyle.Render("✓ Database initialized"))
	return nil
}

// certsState records what the certificate step of `gaia init` did, so the
// success summary can report it truthfully.
type certsState int

const (
	// certsStateNone: no certificates were generated or reused and no CA is on
	// disk (the operator declined generation).
	certsStateNone certsState = iota
	// certsStateGenerated: a new CA, server and admin client certificate were generated.
	certsStateGenerated
	// certsStateReused: existing certificates were kept.
	certsStateReused
	// certsStateSkipped: --skip-certs was used and the certs directory holds no
	// CA. Recommending `gaia certs generate` is safe in this state only.
	certsStateSkipped
	// certsStateCAOnly: a complete CA (certificate and key) is on disk but there
	// is no server certificate. `gaia certs generate` would replace that CA and
	// invalidate every client bundle issued from it, so the advice is
	// `gaia certs create-server localhost` (the command needs a hostname;
	// localhost is the name init itself gives the server certificate).
	certsStateCAOnly
	// certsStateCAIncomplete: exactly one of the CA certificate and the CA key is
	// on disk. Neither `gaia certs generate` (replaces the CA) nor
	// `gaia certs create-server` (needs both files) fixes that, so the advice
	// is to restore the missing file and no command is printed.
	certsStateCAIncomplete
	// certsStateUnreadable: a certificate file could not be inspected for a
	// reason other than not existing (a permission error, say). Nothing can be
	// said about the CA, so no command is advised: `gaia certs generate` would
	// replace a CA init merely failed to see.
	certsStateUnreadable
)

// certsDetail carries what certsSummaryLines and certsDeclineHint need beyond
// the state.
type certsDetail struct {
	// Err is the inspection error behind certsStateUnreadable.
	Err error
	// MissingCA is the CA file name absent in certsStateCAIncomplete.
	MissingCA string
}

// certsOnDisk reads the certs directory and returns the state init should
// report. Each file is stat'ed once; only "does not exist" means absent. Any
// other stat error ends the inspection with certsStateUnreadable and that
// error in the detail, because a CA init could not see must never be treated
// as missing. A CA certificate (cfg.TLS.CACert) together with a server
// certificate is certsStateReused, as is a complete CA (certificate and
// ca.key, the name certs.GenerateCA writes) with one; a complete CA alone is
// certsStateCAOnly; exactly one of the two CA files without that pairing is
// certsStateCAIncomplete. With no CA file on disk the result is
// certsStateSkipped when init was run with --skip-certs, else certsStateNone.
// It only stats the files and never reads their contents.
func certsOnDisk(cfg *config.Config, skipped bool) (certsState, certsDetail) {
	var inspectErr error
	exists := func(name string) bool {
		if inspectErr != nil {
			return false
		}
		path := filepath.Join(cfg.TLS.CertsDirectory, name)
		_, err := os.Stat(path)
		switch {
		case err == nil:
			return true
		case errors.Is(err, fs.ErrNotExist):
			return false
		default:
			inspectErr = fmt.Errorf("inspect %s: %w", path, err)
			return false
		}
	}
	hasCert := exists(cfg.TLS.CACert)
	hasKey := exists("ca.key")
	hasServer := exists(cfg.TLS.ServerCert)
	switch {
	case inspectErr != nil:
		return certsStateUnreadable, certsDetail{Err: inspectErr}
	case hasCert && hasServer:
		// A CA certificate with a server certificate is a usable layout even
		// without the CA key (handleCertificateSetup reuses it the same way).
		return certsStateReused, certsDetail{}
	case hasCert && hasKey:
		return certsStateCAOnly, certsDetail{}
	case hasCert:
		return certsStateCAIncomplete, certsDetail{MissingCA: "ca.key"}
	case hasKey:
		return certsStateCAIncomplete, certsDetail{MissingCA: cfg.TLS.CACert}
	case skipped:
		return certsStateSkipped, certsDetail{}
	default:
		return certsStateNone, certsDetail{}
	}
}

// certsDeclineHint is the follow-up line printed when certificate generation
// was declined interactively. With a CA already on disk, or with a directory
// init could not inspect, it never names `gaia certs generate`, which would
// regenerate a CA.
func certsDeclineHint(state certsState, detail certsDetail) string {
	switch state {
	case certsStateReused:
		return "The existing certificates were left in place."
	case certsStateCAOnly:
		return "A CA already exists; add the server certificate with: gaia certs create-server localhost\n" +
			"    (use the daemon's DNS name instead of localhost if clients connect from other hosts)"
	case certsStateCAIncomplete:
		return fmt.Sprintf("The CA files are incomplete (%s is missing); restore it from a backup instead of creating a new CA.", detail.MissingCA)
	case certsStateUnreadable:
		return fmt.Sprintf("The certificates directory could not be inspected (%s); fix access to it before creating any certificate.", certsErrText(detail.Err))
	default:
		return "You can generate them later with: gaia certs generate"
	}
}

// certsErrText is the inspection error as text, with a fallback for a detail
// that carries none.
func certsErrText(err error) string {
	if err == nil {
		return "unknown error"
	}
	return err.Error()
}

// certsSummaryLines returns the plain-text lines of the certificate block of
// the init success summary. The first line is the section heading. Reusing
// existing certificates is reported as such, with where they are, instead of
// "Not generated": that wording sent readers off to regenerate certificates
// that were already in place.
func certsSummaryLines(state certsState, dir string, detail certsDetail) []string {
	switch state {
	case certsStateGenerated:
		return []string{
			"Certificates",
			"  Status:   Generated",
			fmt.Sprintf("  Location: %s/", dir),
			"  Files:",
			"    • ca.crt, ca.key          (Certificate Authority)",
			"    • server.crt, server.key  (Server certificate)",
			"    • gaia_client.crt, .key    (Admin client)",
			"",
			"  ⚠  Keep ca.key and *.key files secure!",
		}
	case certsStateReused:
		return []string{
			"Certificates",
			"  Status:   Reused existing certificates in " + dir,
		}
	case certsStateCAOnly:
		return []string{
			"Certificates",
			"  Status: CA files found in " + dir + ", server certificate missing",
			"  Run:    gaia certs create-server localhost",
			"          (use the daemon's DNS name instead of localhost if clients connect from other hosts)",
			"  Do not regenerate the CA: that invalidates every issued client bundle.",
		}
	case certsStateCAIncomplete:
		return []string{
			"Certificates",
			"  Status: The CA files in " + dir + " are incomplete: " + detail.MissingCA + " is missing",
			"  Restore " + detail.MissingCA + " from a backup. Do not regenerate the CA: that invalidates every issued client bundle.",
		}
	case certsStateUnreadable:
		return []string{
			"Certificates",
			"  Status: Could not inspect the certificates directory " + dir,
			"  Error:  " + certsErrText(detail.Err),
			"  Fix access to the directory first; no certificate was created or replaced.",
		}
	case certsStateSkipped:
		return []string{
			"Certificates",
			"  Status: Skipped (--skip-certs); no CA found in " + dir,
			"  Run:    gaia certs generate",
		}
	default:
		return []string{
			"Certificates",
			"  Status: Not generated",
			"  Run:    gaia certs generate",
		}
	}
}

// initNextSteps returns the plain-text lines of the init next-steps block.
// Every command line is indented by five spaces and starts with `gaia`, which
// is how printSuccessSummary picks the lines to style as commands. Each
// command is checked by TestHintsResolve, so none can go stale.
func initNextSteps() []string {
	return []string{
		"  1. Start the daemon:",
		"     gaia start",
		"",
		"  2. Unlock with your passphrase:",
		"     gaia unlock",
		"",
		"  3. Register your first client and write its certificates to a directory:",
		"     gaia clients register my-app -o ./my-app-creds --policy policy.json",
		"",
		"  4. Add your first secrets from a JSON file:",
		"     gaia secrets import secrets.json",
		"",
	}
}

// initDocumentationLines says where the documentation is. The docs site is the
// only place Gaia is documented.
func initDocumentationLines() []string {
	return []string{
		"  Read the docs at " + daemon.DocsHost(),
		"  Or list the commands:",
		"     gaia --help",
	}
}

func printSuccessSummary(cfg *config.Config, certState certsState) {
	fmt.Println()
	fmt.Println(titleStyle.Render("🎉 Gaia Initialization Complete!"))
	fmt.Println()

	// Database info
	fmt.Println(successStyle.Render("Database"))
	fmt.Printf("  Location: %s\n", cfg.Daemon.DBFile)
	fmt.Printf("  Status:   %s\n", successStyle.Render("Encrypted and ready"))
	fmt.Println()

	// Certificates info
	heading := successStyle
	if certState != certsStateGenerated && certState != certsStateReused {
		heading = warningStyle
	}
	// The state carries no detail; re-inspect for the two states that name
	// one (the missing CA file, the inspection error).
	var detail certsDetail
	if certState == certsStateCAIncomplete || certState == certsStateUnreadable {
		_, detail = certsOnDisk(cfg, false)
	}
	for i, line := range certsSummaryLines(certState, cfg.TLS.CertsDirectory, detail) {
		switch {
		case i == 0:
			fmt.Println(heading.Render(line))
		case strings.HasPrefix(line, "  ⚠"):
			fmt.Println(warningStyle.Render(line))
		default:
			fmt.Println(line)
		}
	}
	fmt.Println()

	// Next steps
	fmt.Println(stepStyle.Render("Next Steps"))
	fmt.Println()
	for _, line := range initNextSteps() {
		if strings.HasPrefix(line, "     gaia") {
			fmt.Println(infoStyle.Render(line))
		} else {
			fmt.Println(line)
		}
	}

	// Optional: TUI
	fmt.Println(infoStyle.Render("  Or use the interactive TUI:"))
	fmt.Println(infoStyle.Render("     gaia"))
	fmt.Println()

	// Documentation
	fmt.Println(stepStyle.Render("📚 Documentation"))
	for _, line := range initDocumentationLines() {
		fmt.Println(infoStyle.Render(line))
	}
	fmt.Println()
}

func init() {
	rootCmd.AddCommand(initCmd)
	initCmd.Flags().StringVarP(&dbFile, "db-file", "d", "", "Path to the database file")
	initCmd.Flags().BoolVar(&autoGenCerts, "auto-certs", false, "Automatically generate certificates without prompting")
	initCmd.Flags().BoolVar(&skipCerts, "skip-certs", false, "Skip certificate generation entirely")
	initCmd.Flags().BoolVar(&initUnsafeMode, "unsafe", false, "Initialize in unsafe local dev mode (relaxed passphrase)")
	mustAnnotateFlag(initCmd, "unsafe", docmeta.AnnotationDevOnly)
	initCmd.Flags().StringVar(&unsafeDir, "dir", "", "Working directory for unsafe mode (default: ./gaia-dev)")
	mustAnnotateFlag(initCmd, "dir", docmeta.AnnotationDevOnly)
	initCmd.Flags().StringVar(&initPassphraseFile, "passphrase-file", "", "Path to a file holding the master passphrase (or set GAIA_PASSPHRASE_FILE)")
}
