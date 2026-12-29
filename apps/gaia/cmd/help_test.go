package cmd

import (
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// entryPointSignpostLiterals are the two fixed literals every signposted
// entry point's Long field must contain (D-29). Fixed literals make the
// convention assertable by a test instead of by review.
const (
	useThisWhenLiteral = "Use this when:"
	useInsteadLiteral  = "Use instead:"
)

// TestEntryPointHelpSignposting asserts every signposted entry point's Long
// field carries both convention blocks, so a newcomer reading --help gets
// one obvious answer for their situation and is told the alternative
// (ONBRD-06, D-29).
func TestEntryPointHelpSignposting(t *testing.T) {
	tests := []struct {
		name string
		cmd  *cobra.Command
	}{
		{"init", initCmd},
		{"setup", setupCmd},
		{"start", startCmd},
		{"dev", devCmd},
		{"unlock", unlockCmd},
		{"lock", lockCmd},
		{"clients register", registerClientCmd},
		{"certs create-client", createClientCmd},
		{"doctor", doctorCmd},
		{"config paths", configPathsCmd},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !strings.Contains(tt.cmd.Long, useThisWhenLiteral) {
				t.Errorf("%s.Long missing the %q block", tt.name, useThisWhenLiteral)
			}
			if !strings.Contains(tt.cmd.Long, useInsteadLiteral) {
				t.Errorf("%s.Long missing the %q block", tt.name, useInsteadLiteral)
			}
		})
	}
}

// entryPointFlagSnapshot is the pre-edit sorted flag-name list for each
// command in scope, recorded before this plan's text-only Short/Long edits.
// A mismatch here means a flag was added, removed, or renamed by a change
// that was only supposed to touch string literals — the mechanical
// enforcement of this plan's prohibition against behavior change. A flag added
// on purpose by a later decision is added here: doctor --bundle (D-21).
var entryPointFlagSnapshot = map[string][]string{
	"start":            {"certs-dir", "db-file", "dir", "ephemeral", "passphrase-file", "port", "unsafe"},
	"init":             {"auto-certs", "db-file", "dir", "passphrase-file", "skip-certs", "unsafe"},
	"setup":            {"dir", "unsafe"},
	"dev":              {"dir", "passphrase", "seed"},
	"unlock":           {"passphrase-file"},
	"clients register": {"force", "json", "output-dir", "policy"},
	"doctor":           {"bundle", "client", "json"},
	"config paths":     {"certs-dir", "db-file", "json"},
}

// TestEntryPointFlagsUnchanged is the mechanical gate that turns "text
// only" from an intention into an enforced prohibition: no signposted
// entry point's flag set, default, or availability may change, and none
// may become Hidden or Deprecated.
func TestEntryPointFlagsUnchanged(t *testing.T) {
	cmds := map[string]*cobra.Command{
		"start":            startCmd,
		"init":             initCmd,
		"setup":            setupCmd,
		"dev":              devCmd,
		"unlock":           unlockCmd,
		"clients register": registerClientCmd,
		"doctor":           doctorCmd,
		"config paths":     configPathsCmd,
	}

	for name, cmd := range cmds {
		t.Run(name, func(t *testing.T) {
			var got []string
			cmd.Flags().VisitAll(func(f *pflag.Flag) {
				got = append(got, f.Name)
			})
			sort.Strings(got)

			want := append([]string(nil), entryPointFlagSnapshot[name]...)
			sort.Strings(want)

			if len(got) != len(want) {
				t.Fatalf("%s flag set = %v, want %v", name, got, want)
			}
			for i := range got {
				if got[i] != want[i] {
					t.Errorf("%s flag set = %v, want %v", name, got, want)
					break
				}
			}

			if cmd.Hidden {
				t.Errorf("%s must not be Hidden", name)
			}
			if cmd.Deprecated != "" {
				t.Errorf("%s must not be Deprecated (got %q)", name, cmd.Deprecated)
			}
		})
	}
}
