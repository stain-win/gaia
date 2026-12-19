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
// identifier or path (`github.com/stain-win/gaia `, `libgaia `). Group 1 is
// the character before `gaia` (empty at the start of the text); a quote or
// backtick there marks prose that merely names a command.
var gaiaInvocationRe = regexp.MustCompile(`(^|[^A-Za-z0-9_./-])gaia[ \t]+`)

// gaiaPlaceholderRe matches one placeholder token: <name> or [name].
var gaiaPlaceholderRe = regexp.MustCompile(`^(?:<[^<>\s]+>|\[[^\[\]\s]+\])$`)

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

// gaiaInvocation is one `gaia ...` occurrence found in a string literal.
type gaiaInvocation struct {
	// words are the command words: the plain words up to the first
	// placeholder, flag, path, quote or the end of the phrase. Positional
	// arguments written as plain words (`localhost`) are among them until
	// resolveGaiaCommand separates the command path from them.
	words []string
	// quoted is true when the character before `gaia` is a quote or backtick:
	// prose naming a command, not a line to paste.
	quoted bool
	// afterPlaceholder are plain words that follow a placeholder; they can only
	// be positional arguments.
	afterPlaceholder []string
	// placeholders counts <name> and [name] tokens met before the scan ended.
	placeholders int
	// complete is true when the scan ended at the end of the text, the end of
	// the line or sentence punctuation. It is false when the scan stopped at a
	// flag, a path or file name, a format verb or another token that is not a
	// word or placeholder: the positional count is then unknown.
	complete bool
}

// scanGaiaInvocations returns every `gaia <word>...` occurrence in literal.
// Scanning an occurrence stops at a flag (-x, --x), a path or file name
// (anything that is neither a plain word nor a placeholder), a newline, the
// end of the string, or after a token that carries trailing punctuation (end
// of the sentence). A placeholder (<...>, [...]) ends the command words but
// the scan continues so later arguments are counted. A bare `gaia` with no
// following word yields nothing.
func scanGaiaInvocations(literal string) []gaiaInvocation {
	var out []gaiaInvocation
	for _, loc := range gaiaInvocationRe.FindAllStringSubmatchIndex(literal, -1) {
		rest := literal[loc[1]:]
		if nl := strings.IndexByte(rest, '\n'); nl >= 0 {
			rest = rest[:nl]
		}
		inv := gaiaInvocation{complete: true}
		switch literal[loc[2]:loc[3]] {
		case "'", "\"", "`":
			inv.quoted = true
		}
		seenPlaceholder := false
	scan:
		for _, tok := range strings.Fields(rest) {
			trimmed := strings.TrimRight(tok, ".,;:)'\"`!?&")
			switch {
			case gaiaWordRe.MatchString(trimmed):
				if seenPlaceholder {
					inv.afterPlaceholder = append(inv.afterPlaceholder, trimmed)
				} else {
					inv.words = append(inv.words, trimmed)
				}
			case gaiaPlaceholderRe.MatchString(trimmed):
				seenPlaceholder = true
				inv.placeholders++
			default:
				inv.complete = false
				break scan
			}
			if trimmed != tok {
				break
			}
		}
		if len(inv.words) > 0 {
			out = append(out, inv)
		}
	}
	return out
}

// extractGaiaCommands returns, for each `gaia <word>[ <word>...]` occurrence
// in literal, the command words (see scanGaiaInvocations for where scanning
// stops).
func extractGaiaCommands(literal string) [][]string {
	var out [][]string
	for _, inv := range scanGaiaInvocations(literal) {
		out = append(out, inv.words)
	}
	return out
}

// validateGaiaArgs reports whether the found command's cobra Args validator
// accepts the arguments the invocation gives it: the leftover words after the
// command path, the plain words after a placeholder, and one stand-in per
// placeholder. It checks nothing for a quoted occurrence (prose naming a
// command) or one whose scan stopped at a flag, path or format verb (its
// positional count is unknown).
func validateGaiaArgs(inv gaiaInvocation) error {
	if inv.quoted || !inv.complete {
		return nil
	}
	found, leftover, err := rootCmd.Find(inv.words)
	if err != nil {
		return err
	}
	args := append([]string(nil), leftover...)
	args = append(args, inv.afterPlaceholder...)
	for i := 0; i < inv.placeholders; i++ {
		args = append(args, "placeholder")
	}
	if err := found.ValidateArgs(args); err != nil {
		return fmt.Errorf("`%s` given %d argument(s): %w", found.CommandPath(), len(args), err)
	}
	return nil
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
// does not resolve in the Cobra tree, or whose unquoted, fully scanned form
// gives it a number of arguments its Args validator rejects. An agent copies a hint from an error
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
			for _, inv := range scanGaiaInvocations(s) {
				phrase := "gaia " + strings.Join(inv.words, " ")
				if _, allowed := hintAllowlist[phrase]; allowed {
					continue
				}
				pos := fset.Position(lit.Pos())
				if err := resolveGaiaCommand(inv.words); err != nil {
					t.Errorf("%s:%d: %q names `%s`, which does not exist: %v",
						pos.Filename, pos.Line, s, phrase, err)
					continue
				}
				if err := validateGaiaArgs(inv); err != nil {
					t.Errorf("%s:%d: %q gives `%s` arguments cobra rejects: %v",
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

// TestHintArgsValidation pins the argument check on literals: a pasted hint
// must give its command the positional arguments cobra requires, counting each
// <placeholder> or [placeholder] as one.
func TestHintArgsValidation(t *testing.T) {
	tests := []struct {
		name    string
		literal string
		reject  bool
	}{
		{"create-server without hostname", "Run: gaia certs create-server", true},
		{"create-server without hostname, sentence end", "then gaia certs create-server.", true},
		{"create-server with hostname", "Run: gaia certs create-server localhost", false},
		{"create-server with placeholder", "Run: gaia certs create-server <hostname>", false},
		{"create-server with optional placeholder", "Run: gaia certs create-server [hostname]", false},
		{"create-server with two arguments", "Run: gaia certs create-server localhost extra", true},
		{"register with placeholder", "gaia clients register <client-name>", false},
		{"register with name and flag", "gaia clients register my-app -o ./creds", false},
		{"quoted prose is not checked", "run 'gaia certs create-server' to add one", false},
		{"backtick prose is not checked", "run `gaia certs create-server` to add one", false},
		{"flag ends the scan", "gaia certs create-server --config x", false},
		{"path ends the scan", "gaia certs create-server ./host.name", false},
		{"format verb ends the scan", "gaia certs create-server %s", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			invs := scanGaiaInvocations(tt.literal)
			if len(invs) != 1 {
				t.Fatalf("scanGaiaInvocations(%q) found %d occurrences, want 1", tt.literal, len(invs))
			}
			if err := resolveGaiaCommand(invs[0].words); err != nil {
				t.Fatalf("resolve %v: %v", invs[0].words, err)
			}
			err := validateGaiaArgs(invs[0])
			if tt.reject && err == nil {
				t.Errorf("validateGaiaArgs(%q) = nil, want a rejection", tt.literal)
			}
			if !tt.reject && err != nil {
				t.Errorf("validateGaiaArgs(%q) = %v, want nil", tt.literal, err)
			}
		})
	}
}
