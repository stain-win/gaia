package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/policy"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

// clientOutputDir is the output directory for registered client credential bundles.
// This is separate from the certs command's outputDir to avoid conflicts.
var (
	clientOutputDir  string
	clientForce      bool
	clientPolicyFile string
	clientJSON       bool
)

// clientsCmd represents the base command for client management.
var clientsCmd = &cobra.Command{
	Use:   "clients",
	Short: "Manage Gaia clients and their certificates",
	Long: `The clients command has one subcommand: 'gaia clients register <client-name>' registers a
new client with the daemon and writes its complete mTLS credential bundle (CA
certificate, client certificate and private key) to an output directory.`,
}

// bundlePaths holds the absolute paths of the three files writeClientBundle
// writes, plus whether the OS actually enforced the requested file modes.
type bundlePaths struct {
	CA            string
	Cert          string
	Key           string
	ModesEnforced bool
}

// registerResult is the --json output shape for `clients register` (D-05).
// Field names are a contract once agents branch on them — do not rename.
type registerResult struct {
	ClientName string `json:"client_name"`
	CAPath     string `json:"ca_path"`
	CertPath   string `json:"cert_path"`
	KeyPath    string `json:"key_path"`
}

// bundleConflictError names the first bundle file that already exists when a
// non-forced write is attempted, so a retrying agent knows exactly what
// blocked it and that --force overrides.
type bundleConflictError struct {
	Path string
}

func (e *bundleConflictError) Error() string {
	return fmt.Sprintf("%s already exists; use --force to overwrite", e.Path)
}

// writeClientBundle writes the three-file mTLS credential bundle (ca.crt,
// <name>.crt, <name>.key) into dir, hardening permissions and refusing to
// clobber an existing bundle unless force is set. See 01-02-PLAN.md Task 2
// behavior block for the full contract this implements.
func writeClientBundle(dir, clientName string, caPEM, certPEM, keyPEM []byte, force bool) (bundlePaths, error) {
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return bundlePaths{}, fmt.Errorf("failed to resolve absolute path for %q: %w", dir, err)
	}

	if err := os.MkdirAll(absDir, 0700); err != nil {
		return bundlePaths{}, fmt.Errorf("failed to create output directory: %w", err)
	}
	// MkdirAll applies the process umask when it creates a directory, and does
	// nothing to a directory that already existed — force the mode explicitly
	// in both cases (D-02).
	if err := os.Chmod(absDir, 0700); err != nil {
		return bundlePaths{}, fmt.Errorf("failed to set output directory permissions: %w", err)
	}

	caPath := filepath.Join(absDir, "ca.crt")
	certPath := filepath.Join(absDir, clientName+".crt")
	keyPath := filepath.Join(absDir, clientName+".key")

	if !force {
		// Conflict check runs before any write, in the fixed order ca.crt,
		// <name>.crt, <name>.key, so a refusal is atomic (D-03).
		for _, p := range []string{caPath, certPath, keyPath} {
			if _, statErr := os.Stat(p); statErr == nil {
				return bundlePaths{}, &bundleConflictError{Path: p}
			} else if !os.IsNotExist(statErr) {
				return bundlePaths{}, fmt.Errorf("failed to check existing bundle file %q: %w", p, statErr)
			}
		}
	}

	if err := os.WriteFile(caPath, caPEM, 0644); err != nil {
		return bundlePaths{}, fmt.Errorf("failed to write CA certificate: %w", err)
	}
	if err := os.WriteFile(certPath, certPEM, 0644); err != nil {
		return bundlePaths{}, fmt.Errorf("failed to write client certificate: %w", err)
	}

	if err := writeKeyAtomically(absDir, keyPath, keyPEM); err != nil {
		return bundlePaths{}, fmt.Errorf("failed to write client key: %w", err)
	}

	// Best-effort: if dir has an operator-configured default ACL (e.g. granting
	// a docker/app group read access), unblock its effective permissions
	// without widening this file's own mode bits — see apps/gaia/certs/disk.go
	// for why this fixup is needed and why it's safe.
	certs.RelaxKeyACLMask(keyPath)

	return bundlePaths{
		CA:            caPath,
		Cert:          certPath,
		Key:           keyPath,
		ModesEnforced: runtime.GOOS != "windows",
	}, nil
}

// writeKeyAtomically writes key material to a temp file in dir, chmod'ed 0600
// before any bytes land, then renames it into place at finalPath. This keeps
// a killed or crashed run from ever leaving a partially-written key at the
// umask-derived mode (D-02, concurrency truth in must_haves.truths).
func writeKeyAtomically(dir, finalPath string, data []byte) error {
	tmp, err := os.CreateTemp(dir, "."+filepath.Base(finalPath)+".*")
	if err != nil {
		return fmt.Errorf("failed to create temp key file: %w", err)
	}
	tmpPath := tmp.Name()
	renamed := false
	defer func() {
		_ = tmp.Close()
		if !renamed {
			_ = os.Remove(tmpPath)
		}
	}()

	if err := tmp.Chmod(0600); err != nil {
		return fmt.Errorf("failed to chmod temp key file: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("failed to write temp key file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("failed to sync temp key file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("failed to close temp key file: %w", err)
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return fmt.Errorf("failed to rename temp key file into place: %w", err)
	}
	renamed = true
	return nil
}

// applyClientPolicy reads and unmarshals policyFile using the same code path
// policySetCmd uses, forces the policy's ClientName to the just-registered
// client (a policy file can never retarget another client), and applies it
// via the same SetPolicy RPC connection used for registration (D-07).
func applyClientPolicy(ctx context.Context, c pb.GaiaAdminClient, clientName, policyFile string) error {
	data, err := os.ReadFile(policyFile)
	if err != nil {
		return fmt.Errorf("failed to read policy file: %w", err)
	}

	var pol policy.Policy
	if err := json.Unmarshal(data, &pol); err != nil {
		return fmt.Errorf("failed to parse policy file: %w", err)
	}
	pol.ClientName = clientName

	if err := policy.ValidatePolicy(pol); err != nil {
		return fmt.Errorf("invalid policy: %w", err)
	}

	resp, err := c.SetPolicy(ctx, &pb.SetPolicyRequest{Policy: policyToProto(&pol)})
	if err != nil {
		return fmt.Errorf("SetPolicy RPC failed: %w", err)
	}
	if !resp.Success {
		return fmt.Errorf("%s", resp.Message)
	}
	return nil
}

// modeOf returns the octal permission string for path, or "?" if it cannot be
// stat'ed (should not happen immediately after writeClientBundle succeeds).
func modeOf(path string) string {
	info, err := os.Stat(path)
	if err != nil {
		return "?"
	}
	return fmt.Sprintf("0%o", info.Mode().Perm())
}

// printRegisterSummary prints the human-readable (non --json) summary of a
// completed registration: resolved absolute paths with modes (D-05, D-08),
// an honest note when the OS did not enforce the requested modes (D-10), and
// — when no policy was applied — the exact command that grants one (D-07).
func printRegisterSummary(clientName string, paths bundlePaths, policyRequested, policyApplied bool) {
	fmt.Printf("Client %q registered successfully.\n\n", clientName)
	fmt.Printf("  %s  (mode %s)\n", paths.CA, modeOf(paths.CA))
	fmt.Printf("  %s  (mode %s)\n", paths.Cert, modeOf(paths.Cert))
	fmt.Printf("  %s  (mode %s)\n", paths.Key, modeOf(paths.Key))

	if !paths.ModesEnforced {
		fmt.Println("\nNote: this operating system did not enforce the requested file " +
			"permissions (see golang/go#70524). The bundle was written but is not owner-only secured by the OS.")
	}

	switch {
	case policyRequested && policyApplied:
		fmt.Println("\nPolicy applied.")
	case !policyRequested:
		fmt.Printf("\nThis client has no policy yet. Grant access with:\n  gaia policy set %s <policy-file>\n", clientName)
	}
	// The policyRequested && !policyApplied case is reported by the caller as
	// a distinct non-zero exit, after this summary is printed (D-07).
}

// printRegisterProgress writes the "Registering new client" progress line to w.
// RunE passes cmd.ErrOrStderr() so stdout carries only the --json document (or
// the human summary), the same stdout contract `gaia doctor --json` holds.
func printRegisterProgress(w io.Writer, name string) {
	_, _ = fmt.Fprintf(w, "Registering new client: %s\n", name)
}

// registerClientCmd represents the `clients register` subcommand.
var registerClientCmd = &cobra.Command{
	Use:   "register [name]",
	Short: "Register a new client and receive a complete mTLS credential bundle",
	Long: `Registers a new client with the Gaia daemon and writes a complete,
correctly-permissioned mTLS credential bundle to the output directory in a
single command.

This command communicates with the daemon to:
1. Create a new client certificate signed by Gaia's Certificate Authority.
2. Register the client's name in the daemon's database.

It then writes exactly three files into the output directory (created mode
0700):
  - ca.crt        the issuing CA certificate      (mode 0644)
  - <name>.crt    the client certificate           (mode 0644)
  - <name>.key    the client private key           (mode 0600)

Nothing needs to be chmod'ed afterward, and the CA certificate never needs to
be located separately — it comes from the daemon's RegisterClient response,
so this command works even when the CLI runs on a different host from the
daemon.

Re-running register against a directory that already holds any of the three
bundle files refuses, naming the conflicting file, and writes nothing; pass
--force to overwrite. This protects a running service's certificate from
being silently invalidated by a retrying caller.

Registration confers no access on its own. Pass --policy <file> to apply a
policy in the same call; without it the client has no policy until one is
set separately with 'gaia policy set'.

Use this when: the normal path for granting an application access — it
creates the client record AND writes the three-file bundle in one call. It
requires a running, unlocked daemon and an admin identity.

Use instead: 'gaia certs create-client' when there is no daemon to talk to
(the offline path); it issues a certificate from the local CA without
creating a client record.`,
	Args: cobra.ExactArgs(1), // Enforce that the client name is provided as an argument.
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		printRegisterProgress(cmd.ErrOrStderr(), name)

		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		cfg := gaiaDaemon.GetConfig()
		conn, err := getClientConn(cfg)
		if err != nil {
			return fmt.Errorf("could not connect to daemon: %w", err)
		}
		defer closeConn(conn)

		c := pb.NewGaiaAdminClient(conn)

		res, err := c.RegisterClient(ctx, &pb.RegisterClientRequest{ClientName: name})
		if err != nil {
			return fmt.Errorf("gRPC RegisterClient failed: %w", err)
		}

		paths, err := writeClientBundle(clientOutputDir, name, []byte(res.CaCertificate), []byte(res.Certificate), []byte(res.PrivateKey), clientForce)
		if err != nil {
			return fmt.Errorf("failed to write client bundle: %w", err)
		}

		var policyErr error
		policyRequested := clientPolicyFile != ""
		if policyRequested {
			policyErr = applyClientPolicy(ctx, c, name, clientPolicyFile)
		}
		policyApplied := policyRequested && policyErr == nil

		if clientJSON {
			result := registerResult{
				ClientName: name,
				CAPath:     paths.CA,
				CertPath:   paths.Cert,
				KeyPath:    paths.Key,
			}
			if err := emitJSON(os.Stdout, result); err != nil {
				return fmt.Errorf("failed to write JSON output: %w", err)
			}
		} else {
			printRegisterSummary(name, paths, policyRequested, policyApplied)
		}

		if policyRequested && !policyApplied {
			return fmt.Errorf("client bundle was written but policy was NOT applied: %w (retry with 'gaia policy set %s %s', or re-run register with --force)", policyErr, name, clientPolicyFile)
		}

		return nil
	},
}

func init() {
	clientsCmd.AddCommand(registerClientCmd)

	registerClientCmd.Flags().StringVarP(&clientOutputDir, "output-dir", "o", "./certs", "Output directory for the new client credential bundle (ca.crt, <name>.crt, <name>.key)")
	registerClientCmd.Flags().BoolVar(&clientForce, "force", false, "Overwrite an existing bundle in the output directory")
	registerClientCmd.Flags().StringVar(&clientPolicyFile, "policy", "", "Apply this policy JSON file to the client in the same call")
	registerClientCmd.Flags().BoolVar(&clientJSON, "json", false, "Emit machine-readable JSON output: {client_name, ca_path, cert_path, key_path}")
}
