package cmd

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// gaiaWordRe matches one command word: a lowercase letter followed by
// lowercase letters, digits or hyphens.
var gaiaWordRe = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// gaiaInvocationRe finds an occurrence of the `gaia` binary followed by
// whitespace. The leading class keeps it from matching inside a longer
// identifier or path (`github.com/stain-win/gaia `, `libgaia `).
var gaiaInvocationRe = regexp.MustCompile(`(?:^|[^A-Za-z0-9_./-])gaia[ \t]+`)

// hintAllowlist is the explicit escape hatch for prose that mentions the
// product name followed by words that look like a command path but are not
// one. Key: the extracted phrase exactly as the scanner reports it
// (`gaia <words>`), so an entry never hides a real stale command elsewhere
// in the same literal. Value: the one-line reason the phrase is prose.
var hintAllowlist = map[string]string{
	"gaia subcommand fits your situation": "prose in the root command's Long text (\"which gaia subcommand fits your situation\"); Long text is frozen by the generated CLI reference",
	"gaia binary":                         "prose in the update instructions (\"replace your existing gaia binary\"); the word after the product name is a noun, not a command",
	"gaia binary not found in":            "format string \"gaia binary not found in %s\"; the words after the product name are an error message, not a command",
}

// extractGaiaCommands returns, for each `gaia <word>[ <word>...]` occurrence
// in literal, the command words. Scanning an occurrence stops at a flag
// (-x, --x), a placeholder (<...>, [...]), a quote, a path or file name
// (anything that is not a plain word), a newline, the end of the string, or
// after a word that carries trailing punctuation (end of the sentence).
// A bare `gaia` with no following word yields nothing.
func extractGaiaCommands(literal string) [][]string {
	var out [][]string
	for _, loc := range gaiaInvocationRe.FindAllStringIndex(literal, -1) {
		rest := literal[loc[1]:]
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			rest = rest[:nl]
		}
		var words []string
		for _, tok := range strings.Fields(rest) {
			trimmed := strings.TrimRight(tok, ".,;:)'\"`!?&")
			if !gaiaWordRe.MatchString(trimmed) {
				break
			}
			words = append(words, trimmed)
			if trimmed != tok {
				break
			}
		}
		if len(words) > 0 {
			out = append(out, words)
		}
	}
	return out
}

// resolveGaiaCommand reports whether args name a real command in the Cobra
// tree. rootCmd.Find alone is not enough: Cobra's legacyArgs only rejects an
// unknown subcommand on the root command, so `gaia clients bogus` resolves to
// `clients` with the leftover argument `bogus`. A leftover word is an error
// only when the found command has subcommands; on a leaf command it is a
// positional argument (`gaia clients register my-app`).
func resolveGaiaCommand(args []string) error {
	found, leftover, err := rootCmd.Find(args)
	if err != nil {
		return err
	}
	if found == rootCmd {
		return fmt.Errorf("resolves to the root command only (unknown command %q)", args[0])
	}
	if found.HasSubCommands() && len(leftover) > 0 {
		return fmt.Errorf("unknown subcommand %q of %q", leftover[0], found.CommandPath())
	}
	return nil
}

// TestExtractGaiaCommands pins the scanner on good and bad literals before the
// repo-wide scan relies on it.
func TestExtractGaiaCommands(t *testing.T) {
	tests := []struct {
		name    string
		literal string
		want    [][]string
	}{
		{"hint with command", "Start the daemon: gaia daemon start", [][]string{{"daemon", "start"}}},
		{"quoted command", "Run 'gaia daemon status' to check daemon state", [][]string{{"daemon", "status"}}},
		{"stops at placeholder", "Register the client: gaia clients register <name>", [][]string{{"clients", "register"}}},
		{"stops at flag", "gaia start --passphrase-file <file> &", [][]string{{"start"}}},
		{"stops at argument path", "gaia secrets import secrets.json", [][]string{{"secrets", "import"}}},
		{"two occurrences", "gaia init, then gaia start", [][]string{{"init"}, {"start"}}},
		{"trailing sentence punctuation", "List clients with gaia clients list.", [][]string{{"clients", "list"}}},
		{"bare binary name", "gaia → select 'Unlock Gaia'", nil},
		{"config template file", "See template: gaia-config.template.yaml", nil},
		{"capitalised product name", "Gaia daemon is locked", nil},
		{"module path", "github.com/stain-win/gaia daemon", nil},
		{"flag only", "gaia --config /path/to/config.yaml", nil},
		{"stops at newline", "gaia init\nnext line words", [][]string{{"init"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := extractGaiaCommands(tt.literal)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("extractGaiaCommands(%q) = %v, want %v", tt.literal, got, tt.want)
			}
		})
	}
}

// TestResolveGaiaCommand_FixtureReportsBadCommand proves the resolver reports
// a nonexistent command, including the unknown-subcommand-of-a-real-parent
// case Cobra's Find alone would accept.
func TestResolveGaiaCommand_FixtureReportsBadCommand(t *testing.T) {
	good := [][]string{{"start"}, {"unlock"}, {"clients", "register"}, {"clients", "register", "my-app"}, {"secrets", "import"}}
	for _, args := range good {
		if err := resolveGaiaCommand(args); err != nil {
			t.Errorf("resolveGaiaCommand(%v) = %v, want nil", args, err)
		}
	}
	bad := [][]string{{"daemon", "start"}, {"daemon", "status"}, {"clients", "bogus"}, {"secrets", "add"}, {"nonexistent"}}
	for _, args := range bad {
		if err := resolveGaiaCommand(args); err == nil {
			t.Errorf("resolveGaiaCommand(%v) = nil, want an error", args)
		}
	}
}

// TestHintsResolve scans every string literal in the non-test files of package
// cmd and fails, naming file, line and string, for any `gaia ...` command that
// does not resolve in the Cobra tree. An agent copies a hint from an error
// message and runs it; a stale hint is an unknown command (RESEARCH Pitfall 9).
func TestHintsResolve(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	fset := token.NewFileSet()
	scanned := 0
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		scanned++
		ast.Inspect(f, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			for _, args := range extractGaiaCommands(s) {
				phrase := "gaia " + strings.Join(args, " ")
				if _, allowed := hintAllowlist[phrase]; allowed {
					continue
				}
				if err := resolveGaiaCommand(args); err != nil {
					pos := fset.Position(lit.Pos())
					t.Errorf("%s:%d: %q names `%s`, which does not exist: %v",
						pos.Filename, pos.Line, s, phrase, err)
				}
			}
			return true
		})
	}
	if scanned == 0 {
		t.Fatal("scanned no source files; the test is running from the wrong directory")
	}
}
