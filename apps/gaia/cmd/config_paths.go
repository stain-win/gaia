package cmd

import (
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/config"
)

// configPathsJSON controls `gaia config paths --json` output.
var configPathsJSON bool

// configCmd is the parent command for configuration-inspection
// subcommands. It exists so those subcommands (currently just "paths") have
// an obvious, discoverable home; "config show" and "config validate" are
// deliberately not built yet (D-25).
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Inspect Gaia's configuration",
	Long: `The config command group inspects Gaia's configuration without
connecting to a running daemon.`,
}

// configPathsCmd is the `gaia config paths` subcommand.
var configPathsCmd = &cobra.Command{
	Use:   "paths",
	Short: "Print the resolved locations of Gaia's files and which layer chose them",
	Long: `paths reports where this installation keeps its database, config
file, certificates directory, log file, and audit log — for the current
platform — following the exact precedence Gaia's daemon uses (default <
config file < environment variable < CLI flag), and whether each location
currently exists.

This command reports locations only. It never prints file contents or any
configuration value that could be a secret or a credential. It is safe to
run before 'gaia init' and does not require a running daemon.

Use this when: finding out where this installation keeps its files — and
which layer (default, config file, environment variable, or flag) chose
each path. Safe before 'gaia init' and never requires a running daemon.

Use instead: 'gaia doctor' when the question is not just "where" but "is
it working" — doctor connects to the daemon and validates certificates,
lock state, and policy access.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, prov, err := config.LoadWithProvenance(cfgFile)
		if err != nil {
			return fmt.Errorf("failed to resolve configuration: %w", err)
		}

		// config.LoadWithProvenance has no notion of CLI flags — it can only
		// guess "cwd" vs "flag" for the config file, and it has no idea
		// --db-file/--certs-dir exist at all. Upgrade the provenance here,
		// but only for flags the user actually passed (D-26: the command
		// renders config's output; it re-derives nothing itself).
		if cmd.Flags().Changed("config") {
			prov.SetFlag(config.FieldConfigFile)
		}
		if dbFile != "" {
			cfg.Daemon.DBFile = dbFile
			prov.SetFlag(config.FieldDBFile)
		}
		if certsDir != "" {
			cfg.TLS.CertsDirectory = certsDir
			prov.SetFlag(config.FieldCertsDirectory)
		}

		rows := config.ResolvedPaths(cfg, prov)
		return renderPaths(cmd.OutOrStdout(), rows, configPathsJSON)
	},
}

// renderPaths writes rows either as an aligned human table or, when asJSON
// is true, as JSON via the shared emitJSON helper. Factored out so tests
// can drive rendering directly without executing a process.
func renderPaths(w io.Writer, rows []config.PathInfo, asJSON bool) error {
	if asJSON {
		return emitJSON(w, rows)
	}

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	if _, err := fmt.Fprintln(tw, "ID\tPATH\tSOURCE\tEXISTS"); err != nil {
		return err
	}
	for _, row := range rows {
		path := row.Path
		if path == "" {
			path = "-"
		}
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\t%t\n", row.ID, path, row.Source, row.Exists); err != nil {
			return err
		}
	}
	return tw.Flush()
}

func init() {
	configCmd.AddCommand(configPathsCmd)
	rootCmd.AddCommand(configCmd)

	configPathsCmd.Flags().BoolVar(&configPathsJSON, "json", false, "Emit machine-readable JSON output")
	// Bound to the same package-level vars as `gaia start`'s --db-file /
	// --certs-dir (cmd/daemon.go) so this command previews the exact same
	// override Source flag-source marking reads real values, not a
	// re-derivation of what "gaia start" would do.
	configPathsCmd.Flags().StringVarP(&dbFile, "db-file", "d", "", "Preview the resolved database path as if this were passed to 'gaia start'")
	configPathsCmd.Flags().StringVarP(&certsDir, "certs-dir", "C", "", "Preview the resolved certs directory as if this were passed to 'gaia start'")
}
