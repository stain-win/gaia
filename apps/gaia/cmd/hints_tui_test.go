package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/tui"
)

// splitShellWords splits a command line the way a POSIX shell does for the
// constructs the hints use: whitespace separates words, single quotes keep
// everything literal, double quotes keep everything but \" and \\, and a
// backslash outside quotes escapes the next character. An unterminated quote is
// an error, so a hint whose path is badly quoted fails the test.
func splitShellWords(line string) ([]string, error) {
	var words []string
	var cur strings.Builder
	inWord := false
	rs := []rune(line)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch {
		case r == ' ' || r == '\t':
			if inWord {
				words = append(words, cur.String())
				cur.Reset()
				inWord = false
			}
		case r == '\'':
			inWord = true
			j := i + 1
			for j < len(rs) && rs[j] != '\'' {
				cur.WriteRune(rs[j])
				j++
			}
			if j == len(rs) {
				return nil, fmt.Errorf("unterminated single quote in %q", line)
			}
			i = j
		case r == '"':
			inWord = true
			j := i + 1
			for j < len(rs) && rs[j] != '"' {
				if rs[j] == '\\' && j+1 < len(rs) && (rs[j+1] == '"' || rs[j+1] == '\\') {
					j++
				}
				cur.WriteRune(rs[j])
				j++
			}
			if j == len(rs) {
				return nil, fmt.Errorf("unterminated double quote in %q", line)
			}
			i = j
		case r == '\\' && i+1 < len(rs):
			inWord = true
			i++
			cur.WriteRune(rs[i])
		default:
			inWord = true
			cur.WriteRune(r)
		}
	}
	if inWord {
		words = append(words, cur.String())
	}
	return words, nil
}

// hintCommandLineRe finds a pasteable command in a multi-line message: a line
// whose last text is `gaia ...`. The commands the TUI prints end their line so a
// quoted path with spaces needs no delimiter guesswork.
var hintCommandLineRe = regexp.MustCompile(`(?m)\bgaia (?:[a-z][a-z0-9-]*)( .*)?$`)

// hintCommands returns each `gaia ...` command line of a message as shell words
// (without the leading `gaia`).
func hintCommands(t *testing.T, msg string) [][]string {
	t.Helper()
	var out [][]string
	for _, line := range hintCommandLineRe.FindAllString(msg, -1) {
		words, err := splitShellWords(line)
		if err != nil {
			t.Fatalf("command line %q does not split like a shell line: %v", line, err)
		}
		out = append(out, words[1:])
	}
	return out
}

// parseHint resolves a hinted command line in the real Cobra tree and parses
// its flags with the command's own flag set, then validates its positional
// arguments (a <placeholder> counts as one). It returns the command and the
// flag values the line sets. Cobra flags bind to package variables and keep a
// Changed bit, so everything the parse touches is put back afterwards.
func parseHint(t *testing.T, words []string) (*cobra.Command, map[string]string) {
	t.Helper()
	savedDir, savedForce, savedCA, savedServer, savedClient := outputDir, caForce, caName, serverName, clientName
	// Other tests leave the Changed bit set on --output-dir, and pflag records a
	// flag as set only while that bit is clear, so clear it for the parse and put
	// every bit and bound variable back at once (the bit is shared by every
	// command that inherits the persistent flag).
	type flagState struct {
		f       *pflag.Flag
		changed bool
	}
	var states []flagState
	snapshot := func(fs *pflag.FlagSet) {
		fs.VisitAll(func(f *pflag.Flag) { states = append(states, flagState{f, f.Changed}); f.Changed = false })
	}
	snapshot(certsCmd.PersistentFlags())
	snapshot(generateCmd.Flags())
	snapshot(createServerCmd.Flags())
	defer func() {
		for _, st := range states {
			st.f.Changed = st.changed
		}
		outputDir, caForce, caName, serverName, clientName = savedDir, savedForce, savedCA, savedServer, savedClient
	}()

	if err := resolveGaiaCommand(commandWords(words)); err != nil {
		t.Fatalf("`gaia %s` does not resolve: %v", strings.Join(words, " "), err)
	}
	found, rest, err := rootCmd.Find(words)
	if err != nil {
		t.Fatalf("Find(%v): %v", words, err)
	}
	if err := found.ParseFlags(rest); err != nil {
		t.Fatalf("`gaia %s` does not parse with the real flags: %v", strings.Join(words, " "), err)
	}
	set := map[string]string{}
	found.Flags().Visit(func(f *pflag.Flag) {
		set[f.Name] = f.Value.String()
	})
	args := append([]string(nil), found.Flags().Args()...)
	for i, a := range args {
		if gaiaPlaceholderRe.MatchString(a) {
			args[i] = "placeholder"
		}
	}
	if err := found.ValidateArgs(args); err != nil {
		t.Errorf("`gaia %s`: arguments rejected: %v", strings.Join(words, " "), err)
	}

	return found, set
}

// commandWords returns the leading command words of a split command line: the
// words before the first flag or placeholder.
func commandWords(words []string) []string {
	var out []string
	for _, w := range words {
		if !gaiaWordRe.MatchString(w) {
			break
		}
		out = append(out, w)
	}
	return out
}

// TestTUIExistingCARemedyResolves: the command lines in the TUI's refusal over
// an existing CA are checked against the real Cobra tree, flags included. The
// hint scan above reads only package cmd; tui cannot be imported from it, so the
// message is rendered here and every command in it is resolved, parsed with its
// own flag set, and held to the directory the form inspected (RO-02, RO-07).
func TestTUIExistingCARemedyResolves(t *testing.T) {
	cases := []struct {
		name string
		dir  string // directory name below t.TempDir()
	}{
		{"plain directory", "certs"},
		{"directory with a space", "my certs"},
		{"directory with an apostrophe", "o'brien"},
		{"directory with shell metacharacters", "a;b $HOME"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), tc.dir)
			if err := os.Mkdir(dir, 0o700); err != nil {
				t.Fatal(err)
			}
			cfg := config.NewDefaultConfig()
			cfg.TLS.CertsDirectory = dir
			for _, name := range []string{cfg.TLS.CACert, "ca.key"} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte("CA-BYTES"), 0o600); err != nil {
					t.Fatal(err)
				}
			}

			msg := tui.ExistingCAMessage(cfg)
			if msg == "" {
				t.Fatal("no refusal over an existing CA")
			}
			cmds := hintCommands(t, msg)

			var sawGenerate, sawServer bool
			for _, words := range cmds {
				found, set := parseHint(t, words)
				if got := set["output-dir"]; got != dir {
					t.Errorf("`gaia %s` targets %q, want the inspected directory %q (message: %s)",
						strings.Join(words, " "), got, dir, msg)
				}
				switch found.CommandPath() {
				case "gaia certs generate":
					sawGenerate = true
					if set["force"] != "true" {
						t.Errorf("`gaia %s` lacks --force: the remedy is the deliberate replacement", strings.Join(words, " "))
					}
				case "gaia certs create-server":
					sawServer = true
					if _, forced := set["force"]; forced {
						t.Errorf("`gaia %s` carries --force; issuing a server certificate must not", strings.Join(words, " "))
					}
				default:
					t.Errorf("unexpected command in the refusal: gaia %s", strings.Join(words, " "))
				}
			}
			if !sawGenerate || !sawServer {
				t.Errorf("refusal must carry both remedies (generate --force: %v, create-server: %v): %s", sawGenerate, sawServer, msg)
			}
			if !strings.Contains(msg, "--force replaces the CA and invalidates every certificate issued from it") {
				t.Errorf("message does not say what --force does: %s", msg)
			}
		})
	}
}

// TestTUIExistingCARemedyPersistentFlagOnCerts pins the two facts the message
// relies on: --output-dir (-o) is a persistent flag of `certs`, so it is valid
// after any certs subcommand, and `generate` has --force.
func TestTUIExistingCARemedyPersistentFlagOnCerts(t *testing.T) {
	if f := certsCmd.PersistentFlags().Lookup("output-dir"); f == nil || f.Shorthand != "o" {
		t.Fatalf("certs has no persistent --output-dir/-o flag: %v", f)
	}
	if generateCmd.Flags().Lookup("force") == nil {
		t.Fatal("certs generate has no --force flag")
	}
}
