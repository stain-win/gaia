package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
)

var (
	outputDir  string
	caName     string
	serverName string
	clientName string
	// caForce lets create-ca and generate replace a CA that already exists.
	// It is separate from clientForce (clients register --force).
	caForce bool
)

// certsCmd represents the base command for certificate management
var certsCmd = &cobra.Command{
	Use:   "certs",
	Short: "Manage Gaia's mTLS certificates",
	Long:  `The certs command provides subcommands to manage the TLS certificates used by Gaia and its clients.`,
}

// getCertsConfig loads the config and applies output-dir override if specified
func getCertsConfig(cmd *cobra.Command) (*config.Config, error) {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Check if output-dir was explicitly set
	// For persistent flags inherited from parent, we need to check both the flag's Changed property
	// and whether the outputDir variable has been set to a non-empty value
	flag := cmd.Flags().Lookup("output-dir")
	if (flag != nil && flag.Changed) || outputDir != "" {
		cfg.TLS.CertsDirectory = outputDir
	}

	return cfg, nil
}

// caRefusal describes what certs commands found where they are about to write
// a CA.
type caRefusal struct {
	// present lists the CA file names that exist in the certificates directory.
	present []string
	// statPath and statErr name a CA path that could not be inspected (an error
	// other than "does not exist").
	statPath string
	statErr  error
	// dbExists is true when a database exists at the db path, or when it could
	// not be inspected (the safe assumption is that one exists).
	dbExists bool
}

// inspectExistingCA looks at the CA files in cfg.TLS.CertsDirectory and at the
// database path, without writing anything.
func inspectExistingCA(cfg *config.Config) caRefusal {
	var r caRefusal
	for _, name := range []string{cfg.TLS.CACert, "ca.key"} {
		path := filepath.Join(cfg.TLS.CertsDirectory, name)
		if _, err := os.Stat(path); err == nil {
			r.present = append(r.present, name)
		} else if !errors.Is(err, os.ErrNotExist) && r.statErr == nil {
			r.statPath, r.statErr = path, err
		}
	}
	if len(r.present) > 0 || r.statErr != nil {
		if _, err := os.Stat(cfg.Daemon.DBFile); err == nil || !errors.Is(err, os.ErrNotExist) {
			r.dbExists = true
		}
	}
	return r
}

// refuseExistingCA returns a *GaiaError when a CA file is present (or cannot
// be inspected) in the certificates directory and --force was not given. The
// whole remedy is in the message: Execute prints only the message text, not
// the hints. The error is returned unwrapped so wrapError cannot re-label it
// as a missing CA.
func refuseExistingCA(cfg *config.Config) error {
	if caForce {
		return nil
	}
	r := inspectExistingCA(cfg)
	dir, db := cfg.TLS.CertsDirectory, cfg.Daemon.DBFile
	switch {
	case r.statErr != nil:
		return NewGaiaError(ErrCodeCAExists, fmt.Sprintf(
			"cannot tell whether a CA already exists: %s could not be inspected (%v). Nothing was written. Fix the permissions on %s, or give --output-dir a directory you can read, and run this command again.",
			r.statPath, r.statErr, dir), r.statErr)
	case len(r.present) == 0:
		return nil
	case r.dbExists:
		return NewGaiaError(ErrCodeCAExists, fmt.Sprintf(
			"a CA already exists in %s (%s) and a Gaia database exists at %s. Do not replace the CA: every certificate issued from it would stop working. Issue certificates from the existing CA instead: for the daemon, gaia certs create-server <hostname>; for the admin CLI, gaia certs create-client gaia_client --admin; for an application, gaia clients register <client-name>.",
			dir, strings.Join(r.present, ", "), db), nil)
	default:
		return NewGaiaError(ErrCodeCAExists, fmt.Sprintf(
			"a CA already exists in %s (%s) and no Gaia database exists at %s. If an earlier setup stopped before `gaia init` finished, re-run this command with --force, or remove the certificates directory %s and run it again. Replacing the CA invalidates every certificate issued from it.",
			dir, strings.Join(r.present, ", "), db, dir), nil)
	}
}

// createCaCmd represents the `certs create-ca` subcommand.
var createCaCmd = &cobra.Command{
	Use:   "create-ca",
	Short: "Create a new self-signed Certificate Authority (CA)",
	Long: `Creates a new root Certificate Authority for Gaia.

This command generates two files:
- ca.crt: The public root certificate.
- ca.key: The private key for the CA (keep this secure).

This is the first step in setting up Gaia's mTLS security. The generated CA
will be used to sign all server and client certificates.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getCertsConfig(cmd)
		if err != nil {
			return err
		}
		if err := refuseExistingCA(cfg); err != nil {
			return err
		}

		fmt.Printf("Generating new Certificate Authority in %s...\n", cfg.TLS.CertsDirectory)

		if err := certs.GenerateCA(cfg, caName); err != nil {
			return fmt.Errorf("failed to generate CA: %w", err)
		}

		fmt.Printf("\n✔ Certificate Authority created successfully in %s/\n", cfg.TLS.CertsDirectory)
		fmt.Println("  - ca.crt (public certificate)")
		fmt.Println("  - ca.key (private key - KEEP SAFE!)")
		return nil
	},
}

// createServerCmd represents the `certs create-server` subcommand.
var createServerCmd = &cobra.Command{
	Use:   "create-server [hostname]",
	Short: "Create a new server certificate signed by the CA",
	Long: `Creates a new server certificate and private key for the Gaia daemon.

This command requires that a CA has already been created (ca.crt and ca.key).
It will use the CA to sign a new certificate for the specified server hostname.
The hostname should be the address clients will use to connect to the daemon.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getCertsConfig(cmd)
		if err != nil {
			return err
		}

		serverName = args[0]
		fmt.Printf("Generating new server certificate for %s in %s...\n", serverName, cfg.TLS.CertsDirectory)

		if err := certs.GenerateServerCertificate(cfg, serverName); err != nil {
			return fmt.Errorf("failed to generate server certificate: %w", err)
		}

		fmt.Printf("\n✔ Server certificate created successfully in %s/\n", cfg.TLS.CertsDirectory)
		fmt.Println("  - server.crt (public certificate)")
		fmt.Println("  - server.key (private key)")
		return nil
	},
}

// createClientCmd represents the `certs create-client` subcommand.
var createClientCmd = &cobra.Command{
	Use:   "create-client [client-name]",
	Short: "Create a new client certificate signed by the CA",
	Long: `Creates a new client certificate and private key, without contacting a
running daemon and without creating a client record in the daemon's
database. This command requires that a CA has already been created locally
(ca.crt and ca.key). It will use the CA to sign a new certificate for the
specified client name.

Use this when: the offline path — issuing a certificate from the local CA
when there is no running daemon to talk to. The resulting identity is NOT
registered with the daemon and has no policy, since registration only
happens through the daemon's RegisterClient call.

Use instead: 'gaia clients register' is the normal path — it requires a
running, unlocked daemon, but in exchange it creates the client record AND
writes the complete mTLS bundle (ca.crt, cert, key) in a single call.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getCertsConfig(cmd)
		if err != nil {
			return err
		}

		clientName := args[0]
		adminCert, _ := cmd.Flags().GetBool("admin")

		genFunc := certs.GenerateClientCertificate
		if adminCert {
			genFunc = certs.GenerateAdminClientCertificate
			fmt.Printf("Generating new ADMIN client certificate for %s in %s...\n", clientName, cfg.TLS.CertsDirectory)
		} else {
			fmt.Printf("Generating new client certificate for %s in %s...\n", clientName, cfg.TLS.CertsDirectory)
		}

		if err := genFunc(cfg, clientName); err != nil {
			return fmt.Errorf("failed to generate client certificate: %w", err)
		}

		fmt.Printf("\n✔ Client certificate created successfully in %s/\n", cfg.TLS.CertsDirectory)
		fmt.Printf("  - %s.crt (public certificate)\n", clientName)
		fmt.Printf("  - %s.key (private key)\n", clientName)
		return nil
	},
}

// generateCmd represents the `certs generate` subcommand
var generateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate all necessary mTLS certificates (CA, server, client)",
	Long:  `Generate a new self-signed root CA, a server certificate, and a client certificate pair for Gaia.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := getCertsConfig(cmd)
		if err != nil {
			return err
		}
		if err := refuseExistingCA(cfg); err != nil {
			return err
		}

		fmt.Printf("Generating new TLS certificates in %s...\n", cfg.TLS.CertsDirectory)

		fmt.Println("\nStep 1: Generating Root CA...")
		if err := certs.GenerateCA(cfg, caName); err != nil {
			return fmt.Errorf("failed to generate CA: %w", err)
		}
		fmt.Println("  ✔ CA generated.")

		fmt.Println("\nStep 2: Generating Server Certificate...")
		if err := certs.GenerateServerCertificate(cfg, serverName); err != nil {
			return fmt.Errorf("failed to generate server certificate: %w", err)
		}
		fmt.Println("  ✔ Server certificate generated.")

		fmt.Println("\nStep 3: Generating Admin Client Certificate...")
		if err := certs.GenerateAdminClientCertificate(cfg, clientName); err != nil {
			return fmt.Errorf("failed to generate client certificate: %w", err)
		}
		fmt.Println("  ✔ Client certificate generated.")

		fmt.Printf("\n✔ All certificates generated successfully in %s/\n", cfg.TLS.CertsDirectory)
		fmt.Println("\nGenerated files:")
		fmt.Println("  - ca.crt, ca.key (Certificate Authority)")
		fmt.Println("  - server.crt, server.key (Server certificate)")
		fmt.Printf("  - %s.crt, %s.key (Client certificate)\n", clientName, clientName)
		return nil
	},
}

func init() {
	rootCmd.AddCommand(certsCmd)
	certsCmd.AddCommand(generateCmd)
	certsCmd.AddCommand(createCaCmd)
	certsCmd.AddCommand(createServerCmd)
	certsCmd.AddCommand(createClientCmd)

	createClientCmd.Flags().Bool("admin", false, "Mark the certificate as an administrative certificate authorized for the GaiaAdmin service")

	// Use empty default so we can detect if flag was explicitly set
	certsCmd.PersistentFlags().StringVarP(&outputDir, "output-dir", "o", "", "Override the certificates directory from config")

	createCaCmd.Flags().StringVar(&caName, "ca-name", "Gaia Root CA", "The Common Name for the Root CA")
	createCaCmd.Flags().BoolVar(&caForce, "force", false, "Replace an existing CA; every certificate issued from the old CA stops working")

	generateCmd.Flags().StringVar(&caName, "ca-name", "Gaia Root CA", "The Common Name for the Root CA")
	generateCmd.Flags().StringVar(&serverName, "server-name", "localhost", "The Common Name for the server certificate")
	generateCmd.Flags().StringVar(&clientName, "client-name", "gaia_client", "The Common Name for the CLI client certificate")
	generateCmd.Flags().BoolVar(&caForce, "force", false, "Replace an existing CA; every certificate issued from the old CA stops working")
}
