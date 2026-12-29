package cmd

import (
	"archive/tar"
	"crypto/sha256"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/internal/errorcatalog"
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

// hintSite is one call of withRowHints in the sources.
type hintSite struct {
	pos   token.Position
	id    string
	slots []string
}

// hintSites reads the calls of withRowHints in the non-test files of package
// cmd. It also fails on a hint that does not come from the table: a WithHint
// call, or the table read past withRowHints.
func hintSites(t *testing.T) []hintSite {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("glob: %v", err)
	}
	fset := token.NewFileSet()
	var sites []hintSite
	reads := 0
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			if sel, ok := n.(*ast.SelectorExpr); ok {
				if x, ok := sel.X.(*ast.Ident); ok && x.Name == "errorcatalog" && strings.HasPrefix(sel.Sel.Name, "Hints") {
					reads++
				}
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pos := fset.Position(call.Pos())
			switch sel.Sel.Name {
			case "WithHint":
				t.Errorf("%s: WithHint: write the fix in errors.yaml and read it with withRowHints", pos)
			case "withRowHints":
				site, err := readHintSite(call)
				if err != nil {
					t.Errorf("%s: %v", pos, err)
					return true
				}
				site.pos = pos
				sites = append(sites, site)
			}
			return true
		})
	}
	if reads != 1 {
		t.Errorf("errorcatalog.Hints is named %d times, want once, in rowHints: a site that reads it directly is not checked", reads)
	}
	return sites
}

// readHintSite takes the row id and the slot names of a call, which must be
// written as literals so that they can be checked here.
func readHintSite(call *ast.CallExpr) (hintSite, error) {
	literal := func(e ast.Expr) (string, error) {
		lit, ok := e.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return "", fmt.Errorf("write the row id and the slot names as string literals")
		}
		return strconv.Unquote(lit.Value)
	}
	var site hintSite
	if len(call.Args) != 2 {
		return site, fmt.Errorf("withRowHints takes an id and values")
	}
	id, err := literal(call.Args[0])
	if err != nil {
		return site, err
	}
	site.id = id
	switch values := call.Args[1].(type) {
	case *ast.Ident:
		if values.Name != "nil" {
			return site, fmt.Errorf("write the values as nil or as a map literal")
		}
	case *ast.CompositeLit:
		for _, element := range values.Elts {
			pair, ok := element.(*ast.KeyValueExpr)
			if !ok {
				return site, fmt.Errorf("write each value as name: value")
			}
			slot, err := literal(pair.Key)
			if err != nil {
				return site, err
			}
			site.slots = append(site.slots, slot)
		}
	default:
		return site, fmt.Errorf("write the values as nil or as a map literal")
	}
	return site, nil
}

// Every row a call site names exists, every slot of it gets a value there, and
// every command in it exists (D-13).
func TestHintSitesMatchTheTable(t *testing.T) {
	sites := hintSites(t)
	if len(sites) == 0 {
		t.Fatal("found no call of withRowHints")
	}
	entries, err := errorcatalog.Load()
	if err != nil {
		t.Fatal(err)
	}
	slot := regexp.MustCompile(`<([^<>]+)>`)
	code := regexp.MustCompile("`([^`]*)`")
	for _, site := range sites {
		i := slices.IndexFunc(entries, func(e errorcatalog.Entry) bool { return e.ID == site.id })
		if i < 0 {
			t.Errorf("%s: errors.yaml has no row %q", site.pos, site.id)
			continue
		}
		var want []string
		for _, fix := range entries[i].Fix {
			if strings.Contains(fix, "](") {
				t.Errorf("%s: row %s holds a markdown link, which a terminal prints as it is", site.pos, site.id)
			}
			for _, m := range slot.FindAllStringSubmatch(fix, -1) {
				want = append(want, m[1])
			}
			// TestHintsResolve reads the sources only, so the commands of the
			// rows are checked here.
			for _, span := range code.FindAllStringSubmatch(fix, -1) {
				for _, inv := range scanGaiaInvocations(span[1]) {
					if err := resolveGaiaCommand(inv.words); err != nil {
						t.Errorf("row %s: `%s` does not exist: %v", site.id, span[1], err)
					} else if err := validateGaiaArgs(inv); err != nil {
						t.Errorf("row %s: cobra rejects the arguments of `%s`: %v", site.id, span[1], err)
					}
				}
			}
		}
		slices.Sort(want)
		got := slices.Sorted(slices.Values(site.slots))
		if !slices.Equal(got, slices.Compact(want)) {
			t.Errorf("%s: row %s has the slots %q, the call gives %q", site.pos, site.id, want, got)
		}
	}
}

// assertRowHints checks that err prints the fix of row id, filled with values.
func assertRowHints(t *testing.T, err error, id string, values map[string]string) {
	t.Helper()
	var ge *GaiaError
	if !errors.As(err, &ge) {
		t.Fatalf("error = %v, want a GaiaError", err)
	}
	want, readErr := errorcatalog.Hints(id, values)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if !slices.Equal(ge.Hints, want) {
		t.Errorf("hints = %q\nrow %s says %q", ge.Hints, id, want)
	}
}

// keepUpdateState puts the settings of the update command back after a test.
func keepUpdateState(t *testing.T) {
	t.Helper()
	executable, ver, yes, force, skip := currentExecutable, version, updateYes, updateForce, updateSkipSignature
	t.Cleanup(func() {
		currentExecutable, version, updateYes, updateForce, updateSkipSignature = executable, ver, yes, force, skip
	})
	version, updateYes, updateForce, updateSkipSignature = "1.0.0", true, false, false
}

func TestUpdateRefusalsPrintTheirRows(t *testing.T) {
	keepUpdateState(t)
	release := &GitHubRelease{TagName: "v9.9.9", HTMLURL: "https://github.com/stain-win/gaia/releases/tag/v9.9.9"}

	_, err := findReleaseAsset(release, "linux", "amd64")
	name, nameErr := releaseArchiveName("v9.9.9", "linux", "amd64")
	if nameErr != nil {
		t.Fatal(nameErr)
	}
	assertRowHints(t, err, "cli-update-no-asset", map[string]string{"asset": name})

	_, err = findChecksumAsset(release)
	assertRowHints(t, err, "cli-update-no-checksums", nil)

	for _, platform := range [][2]string{{"plan9", "amd64"}, {"linux", "386"}} {
		_, _, err = platformReleaseNames(platform[0], platform[1])
		assertRowHints(t, err, "cli-update-unsupported", nil)
	}

	err = authenticateChecksums(t.Context(), release, t.TempDir(), nil)
	assertRowHints(t, err, "cli-update-unsigned", map[string]string{"signature-file": sigstoreBundleAssetName})

	err = runVersionInstall(release, "9.9.10", "9.9.9", 1)
	assertRowHints(t, err, "cli-update-downgrade", map[string]string{"release-url": release.HTMLURL})

	version = "dev"
	err = runVersionInstall(release, "dev", "9.9.9", -1)
	assertRowHints(t, err, "cli-update-dev-build", nil)

	serveRelease(t, nil)
	assertRowHints(t, runVersionCheck(nil, nil), "cli-update-check", nil)
}

func TestUpdateDownloadsPrintTheirRows(t *testing.T) {
	keepUpdateState(t)
	name, err := releaseArchiveName("v9.9.9", runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Skipf("no release archive for this platform: %v", err)
	}
	const base = "https://github.com/stain-win/gaia/releases/download/v9.9.9/"
	release := &GitHubRelease{TagName: "v9.9.9", Assets: []GitHubAsset{
		{Name: name, BrowserDownloadURL: base + name},
		{Name: "checksums.txt", BrowserDownloadURL: base + "checksums.txt"},
		{Name: sigstoreBundleAssetName, BrowserDownloadURL: base + sigstoreBundleAssetName},
	}}
	installed := filepath.Join(t.TempDir(), "gaia")
	if err := os.WriteFile(installed, []byte("original"), 0o755); err != nil {
		t.Fatal(err)
	}
	currentExecutable = func() (string, error) { return installed, nil }

	files := map[string][]byte{}
	for _, step := range []struct {
		id, address, body string
		values            map[string]string
	}{
		{"cli-update-download-asset", base + name, "archive", map[string]string{"url": base + name}},
		{"cli-update-download-checksums", base + "checksums.txt", "sums", map[string]string{"url": base + "checksums.txt"}},
		{"cli-update-download-signature", base + sigstoreBundleAssetName, "not a bundle", map[string]string{"url": base + sigstoreBundleAssetName}},
		{"cli-update-signature-failed", "", "", nil},
	} {
		serveRelease(t, files)
		assertRowHints(t, runVersionInstall(release, "1.0.0", "9.9.9", -1), step.id, step.values)
		files[step.address] = []byte(step.body)
	}
}

// lockedDir is a directory nothing can be written into, with a name that a
// shell splits and unquotes.
func lockedDir(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a directory that this user cannot write to")
	}
	dir := filepath.Join(t.TempDir(), "my dir's")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
	return dir
}

// A path that goes into a command stays one quoted word there (T-05-50).
func TestUpdatePermissionPrintsItsRow(t *testing.T) {
	keepUpdateState(t)
	name, err := releaseArchiveName("v9.9.9", runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Skipf("no release archive for this platform: %v", err)
	}
	dir := lockedDir(t)
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	installed := filepath.Join(dir, "gaia")
	if err := os.WriteFile(installed, []byte("original"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(dir, 0o500); err != nil {
		t.Fatal(err)
	}
	resolved, err := filepath.EvalSymlinks(installed)
	if err != nil {
		t.Fatal(err)
	}
	currentExecutable = func() (string, error) { return installed, nil }
	updateSkipSignature = true
	const base = "https://github.com/stain-win/gaia/releases/download/v9.9.9/"
	archive := gaiaArchive(t, tar.Header{Name: "gaia", Mode: 0o755, Typeflag: tar.TypeReg}, "new binary")
	serveRelease(t, map[string][]byte{
		base + name:            archive,
		base + "checksums.txt": fmt.Appendf(nil, "%x  %s\n", sha256.Sum256(archive), name),
	})
	release := &GitHubRelease{TagName: "v9.9.9", Assets: []GitHubAsset{
		{Name: name, BrowserDownloadURL: base + name},
		{Name: "checksums.txt", BrowserDownloadURL: base + "checksums.txt"},
	}}

	err = runVersionInstall(release, "1.0.0", "9.9.9", -1)
	assertRowHints(t, err, "cli-update-permission", map[string]string{"executable": shellQuote(resolved), "version": "9.9.9"})
	if got, want := FormatError(err), "sudo "+shellQuote(resolved)+" update --install --yes "; !strings.Contains(got, want) {
		t.Errorf("output lacks %q:\n%s", want, got)
	}
}

func TestSetupFailuresPrintTheirRows(t *testing.T) {
	assertRowHints(t, wrapSetupError("a step", errors.New("boom")), "cli-setup-failed", nil)

	dir := filepath.Join(lockedDir(t), "data")
	cfg := &config.Config{}
	cfg.Daemon.DBFile = filepath.Join(dir, "gaia.db")
	cfg.TLS.CertsDirectory = filepath.Join(dir, "certs")
	cfg.Log.FilePath = filepath.Join(dir, "gaia.log")
	err := createDirectoriesWithProgress(cfg)
	assertRowHints(t, err, "cli-setup-directory", map[string]string{"path": shellQuote(dir)})
	if got, want := FormatError(err), "mkdir -p "+shellQuote(dir)+" "; !strings.Contains(got, want) {
		t.Errorf("output lacks %q:\n%s", want, got)
	}

	locked := lockedDir(t)
	cfg = &config.Config{}
	cfg.TLS.CertsDirectory = locked
	cfg.TLS.CACert = "ca.crt"
	assertRowHints(t, generateCertificatesWithProgress(cfg), "cli-setup-certificates",
		map[string]string{"certs-directory": locked})

	cfg.Daemon.DBFile = filepath.Join(locked, "gaia.db")
	assertRowHints(t, initializeDatabaseWithProgress(cfg, "correct horse battery staple 41!"), "cli-setup-database",
		map[string]string{"database-directory": locked})
}

// The wizard wraps a failed step. The step's own fix and cause must still print:
// FormatError shows only the message of an error's cause.
func TestSetupWrapperKeepsTheFixAndTheCauseOfAStep(t *testing.T) {
	step := NewGaiaError(ErrCodeCertGenerate, "Failed to generate certificates", errors.New("open ca.key: read-only file system")).
		withRowHints("cli-setup-certificates", map[string]string{"certs-directory": "/etc/gaia/certs"})
	for _, wrapped := range []error{
		wrapSetupError("certificate generation", step),
		setupCertificateStepError(step),
	} {
		assertRowHints(t, wrapped, "cli-setup-certificates", map[string]string{"certs-directory": "/etc/gaia/certs"})
		got := FormatError(wrapped)
		for _, want := range []string{"Setup failed during certificate generation", "Failed to generate certificates", "read-only file system"} {
			if !strings.Contains(got, want) {
				t.Errorf("output lacks %q:\n%s", want, got)
			}
		}
		if !errors.Is(wrapped, step) {
			t.Error("the step's error is no longer in the chain")
		}
	}
}
