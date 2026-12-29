package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/daemon"
	"github.com/stain-win/gaia/apps/gaia/internal/validation"
)

var (
	doctorJSON   bool
	doctorClient string
	doctorBundle string
)

// doctorCmd represents the `doctor` command.
var doctorCmd = &cobra.Command{
	Use:   "doctor",
	Short: "Diagnose whether Gaia is correctly set up and reachable",
	Long: `doctor runs every registered diagnostic check and reports each one as
exactly one of pass, fail, or skipped, where skipped carries the reason it
could not run. Non-passing checks carry a copy-exact remediation command and
a docs link.

doctor is safe to run at any time, including before 'gaia init' — it never
modifies state. With no database, no config file, and no certificates at
all, it still reports every check id with an honest verdict.

Use --client <name> to diagnose a named client's policy access instead of
the caller's own configured identity.

Use --bundle <dir> to check the certificate folder of a service, the one
'gaia clients register -o' wrote. cert.valid and cert.permissions read that
folder and the other three checks are skipped, so the run needs no daemon and
no admin certificate. Releases up to 0.0.2 do not have --bundle.

Use this when: diagnosing why something is not working, or confirming a
fresh install is healthy. Safe to run at any time, including before 'gaia
init' — it never modifies state.

Use instead: 'gaia config paths' when only the resolved file locations are
needed, with no live checks against a running daemon.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		opts, err := buildDoctorOptions(ctx, gaiaDaemon.GetConfig(), doctorClient,
			doctorBundle, cmd.Flags().Changed("bundle"))
		if err != nil {
			return err
		}

		results := daemon.RunChecks(ctx, opts)

		if err := renderDoctor(os.Stdout, results, doctorJSON); err != nil {
			return fmt.Errorf("failed to render doctor output: %w", err)
		}

		// A failing check is a diagnostic verdict, not a command failure.
		// root.go's Execute() maps any non-nil RunE error to exit 1, so the
		// exit code is computed from the aggregated results and set
		// explicitly here instead — see doctorExitCode's doc comment.
		os.Exit(doctorExitCode(results))
		return nil
	},
}

// buildDoctorOptions assembles DoctorOptions from the command's own --client
// flag, config, and a bounded context. Factored out of RunE so the --client
// wiring (D-18: diagnose a named client's policy access instead of the
// caller's own configured identity) is unit-testable without invoking
// Execute() — mirrors renderDoctor/doctorExitCode's factoring in
// 01-04-PLAN.md.
//
// This function is also the CLI trust boundary for --client (T-04-02's
// third injection vector): a non-empty clientFlag is validated with
// validation.ValidateClient before it is ever placed on DoctorOptions, so a
// hostile value is refused here — loudly, as a caller error — rather than
// silently placeholdered downstream the way a certificate Subject CN is
// (see safeIdentity in doctor_daemon_checks.go). That asymmetry is
// intentional: a bad --client is the caller's own mistake and should stop
// the run; a bad CN is a property of a file already on disk, and doctor
// must still produce an honest verdict about it rather than aborting the
// whole run (D-19, D-22). An empty clientFlag (the default, no-flag case)
// stays valid and unvalidated — it means "diagnose the caller's own
// identity" (D-18), not "a client named empty string".
//
// bundleSet says that --bundle was given, so that an empty value, as from an
// unset shell variable, is refused and does not turn into a check of this
// machine's own certificate.
func buildDoctorOptions(ctx context.Context, cfg *config.Config, clientFlag, bundleFlag string, bundleSet bool) (daemon.DoctorOptions, error) {
	if clientFlag != "" {
		if err := validation.ValidateClient(clientFlag); err != nil {
			return daemon.DoctorOptions{}, fmt.Errorf("invalid --client flag %q: %w", clientFlag, err)
		}
	}
	if bundleSet {
		var refusal error
		switch {
		case bundleFlag == "":
			refusal = errors.New("name the folder to check")
		case clientFlag != "":
			refusal = errors.New("cannot be used with --client, which asks the daemon about a client")
		}
		if refusal != nil {
			return daemon.DoctorOptions{}, fmt.Errorf("invalid --bundle flag %q: %w", bundleFlag, refusal)
		}
	}
	return daemon.DoctorOptions{
		Config:     cfg,
		ClientName: clientFlag,
		BundleDir:  bundleFlag,
		Ctx:        ctx,
	}, nil
}

// doctorOutput is the --json top-level shape for `gaia doctor --json`: a
// single object carrying the results array and nothing else, so the output
// pipes cleanly into `jq .` with nothing else on stdout (D-21, ONBRD-04).
type doctorOutput struct {
	Results []daemon.CheckResult `json:"results"`
}

// renderDoctor writes results to w as either the human table or a single
// JSON document, depending on asJSON. It is a plain function over an
// io.Writer (not tied to os.Stdout) so it is unit-testable with a
// bytes.Buffer, without spawning a process.
func renderDoctor(w io.Writer, results []daemon.CheckResult, asJSON bool) error {
	if asJSON {
		return emitJSON(w, doctorOutput{Results: results})
	}

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	for _, r := range results {
		// Print the id, never only prose — the ids are the machine-facing
		// contract, and printing them in the human view is what lets a
		// person and an agent talk about the same check (D-21).
		if _, err := fmt.Fprintf(tw, "%s\t%s\t%s\n", statusMarker(r.Status), r.ID, r.Message); err != nil {
			return err
		}
		if r.Status != daemon.CheckPass && r.Remediation != nil {
			// Remediation on its own indented line so it can be copied
			// verbatim, with no marker/id prefix to strip first.
			if _, err := fmt.Fprintf(tw, "\t\t  %s\n", r.Remediation.Command); err != nil {
				return err
			}
		}
	}
	return tw.Flush()
}

// statusMarker returns a short, unambiguous marker for a check's status in
// the human table.
func statusMarker(status daemon.CheckStatus) string {
	switch status {
	case daemon.CheckPass:
		return "[pass]"
	case daemon.CheckFail:
		return "[fail]"
	case daemon.CheckSkipped:
		return "[skip]"
	default:
		return "[" + string(status) + "]"
	}
}

// doctorExitCode returns 1 when any result's status is fail, 0 otherwise. A
// skipped result never contributes to a failure (D-20) — skipped alone
// never fails the run.
func doctorExitCode(results []daemon.CheckResult) int {
	for _, r := range results {
		if r.Status == daemon.CheckFail {
			return 1
		}
	}
	return 0
}

func init() {
	rootCmd.AddCommand(doctorCmd)
	doctorCmd.Flags().BoolVar(&doctorJSON, "json", false, "Emit machine-readable JSON output: {results: [{id, status, message, remediation: {command, docs_url}}]}")
	doctorCmd.Flags().StringVar(&doctorClient, "client", "", "Diagnose this client's policy access instead of the caller's own configured identity")
	doctorCmd.Flags().StringVar(&doctorBundle, "bundle", "", "Check a service's certificate folder, the one 'gaia clients register -o' wrote, instead of this machine's own certificate; the daemon is not contacted")
}
