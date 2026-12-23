package cmd

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/spf13/cobra"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// envVarSanitizer replaces any character that's not A-Z, 0-9, or _ with underscore
var envVarSanitizer = regexp.MustCompile(`[^A-Z0-9_]`)

var execCmd = &cobra.Command{
	Use:   "exec -- <command> [args...]",
	Short: "Execute a command with Gaia secrets injected as environment variables",
	Long: `Execute a command with Gaia secrets injected as environment variables.

Secrets are formatted as GAIA_NAMESPACE_KEY and added to the process environment.

Flags:
  --address    Override Gaia daemon address (host:port)
  --namespace  Only inject secrets from a specific namespace
  --dry-run    Preview injected variable names without running the command
  --strip-prefix  Remove the GAIA_ prefix from variable names
  --no-namespace  Leave the namespace out of variable names

With --strip-prefix and --no-namespace together, production/database_url becomes
DATABASE_URL, the name the client libraries use by default. A secret then
replaces an inherited variable of the same name. If two secrets would get the
same name, --no-namespace refuses to run the command; choose one namespace with
--namespace.

Example:
  gaia exec -- node server.js
  gaia exec -- python app.py
  gaia exec -n production -- ./my-binary --flag value
  gaia exec --dry-run -- echo hello
  gaia exec --strip-prefix -- docker compose up
  gaia exec -n production --strip-prefix --no-namespace -- node server.js

You can override the daemon address:
  gaia exec --address 10.0.0.5:50051 -- node server.js`,
	RunE: runExec,
}

func init() {
	execCmd.Flags().String("address", "", "Override Gaia daemon address (host:port)")
	execCmd.Flags().StringP("namespace", "n", "", "Only inject secrets from this namespace")
	execCmd.Flags().Bool("dry-run", false, "Preview injected variable names without running the command")
	execCmd.Flags().Bool("strip-prefix", false, "Remove the GAIA_ prefix from variable names")
	execCmd.Flags().Bool("no-namespace", false, "Leave the namespace out of variable names")
}

// secretEnvVar is one secret as it appears in the child's environment.
type secretEnvVar struct {
	name  string
	value string
}

// secretEnvVars names every secret GAIA_NAMESPACE_KEY, without the GAIA_ part
// when stripPrefix is set and without the namespace when noNamespace is set.
//
// Without the namespace, two secrets can end up with one name, and the daemon
// returns them in no fixed order, so which value won would change from run to
// run. That is an error naming both secrets.
func secretEnvVars(namespaces []*pb.Namespace, stripPrefix, noNamespace bool) ([]secretEnvVar, error) {
	var vars []secretEnvVar
	sources := map[string]string{}
	for _, ns := range namespaces {
		for _, secret := range ns.Secrets {
			var parts []string
			if !stripPrefix {
				parts = append(parts, "GAIA")
			}
			if !noNamespace {
				parts = append(parts, ns.Name)
			}
			name := strings.ToUpper(strings.Join(append(parts, secret.Id), "_"))
			name = envVarSanitizer.ReplaceAllString(name, "_")

			source := ns.Name + "/" + secret.Id
			if other, taken := sources[name]; taken && noNamespace {
				first, second := min(other, source), max(other, source)
				return nil, fmt.Errorf("%s and %s would both be named %s: choose one namespace with --namespace, or drop --no-namespace", first, second, name)
			}
			sources[name] = source
			vars = append(vars, secretEnvVar{name: name, value: secret.Value})
		}
	}
	return vars, nil
}

func runExec(cmd *cobra.Command, args []string) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	if len(args) == 0 && !dryRun {
		return fmt.Errorf("no command specified after --")
	}

	cfg := gaiaDaemon.GetConfig()
	if addr, _ := cmd.Flags().GetString("address"); addr != "" {
		cfg.Daemon.ListenAddr = addr
	}

	conn, err := getClientConn(cfg)
	if err != nil {
		errMsg := err.Error()
		if strings.Contains(errMsg, "connection refused") || strings.Contains(errMsg, "no such host") {
			PrintError(ErrDaemonOffline())
			return fmt.Errorf("daemon is not reachable")
		}
		return fmt.Errorf("failed to connect to Gaia daemon (%s): %w", cfg.Daemon.ListenAddr, err)
	}
	defer func() { _ = conn.Close() }()

	client := pb.NewGaiaClientClient(conn)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Build request with optional namespace filter
	req := &pb.ClientListSecretsRequest{}
	if ns, _ := cmd.Flags().GetString("namespace"); ns != "" {
		req.Namespace = ns
	}

	resp, err := client.ListSecrets(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			switch st.Code() {
			case codes.FailedPrecondition:
				PrintError(ErrDaemonLocked())
				return fmt.Errorf("daemon is locked")
			case codes.Unavailable:
				PrintError(ErrDaemonOffline())
				return fmt.Errorf("daemon is not reachable")
			}
		}
		return fmt.Errorf("failed to fetch secrets: %w", err)
	}

	stripPrefix, _ := cmd.Flags().GetBool("strip-prefix")
	noNamespace, _ := cmd.Flags().GetBool("no-namespace")

	// Build environment variables from secrets
	secretVars, err := secretEnvVars(resp.Namespaces, stripPrefix, noNamespace)
	if err != nil {
		return err
	}
	env := os.Environ()
	for _, v := range secretVars {
		if dryRun {
			fmt.Fprintf(os.Stderr, "  %s\n", v.name)
		} else {
			env = append(env, fmt.Sprintf("%s=%s", v.name, v.value))
		}
	}
	secretCount := len(secretVars)
	namespaceCount := 0
	for _, ns := range resp.Namespaces {
		if len(ns.Secrets) > 0 {
			namespaceCount++
		}
	}

	// Dry-run: print summary and exit
	if dryRun {
		fmt.Fprintf(os.Stderr, "\n🔍 Dry run: %d secret(s) from %d namespace(s) would be injected\n", secretCount, namespaceCount)
		return nil
	}

	// Print injection summary to stderr (doesn't interfere with stdout)
	fmt.Fprintf(os.Stderr, "✓ Injected %d secret(s) from %d namespace(s)\n", secretCount, namespaceCount)

	// Create command with inherited stdin/stdout/stderr
	command := exec.Command(args[0], args[1:]...)
	command.Env = env
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr

	// Run the command and wait for it to complete
	if err := command.Run(); err != nil {
		// Preserve exit code if available
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		return fmt.Errorf("failed to execute command: %w", err)
	}

	return nil
}
