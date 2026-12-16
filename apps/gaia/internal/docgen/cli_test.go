package docgen

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/stain-win/gaia/apps/gaia/cmd"
)

// update rewrites the golden files under testdata/cli instead of comparing
// with them: go test ./internal/docgen -run TestCLIGolden -update
var update = flag.Bool("update", false, "rewrite the golden files under testdata/cli")

// committedDocsDir is the repository's apps/docs directory, resolved from this
// package's directory (apps/gaia/internal/docgen).
const committedDocsDir = "../../../docs"

// writeSince writes a since table into a fresh docs directory and returns the
// directory. kv is key, value, key, value, ...
func writeSince(t *testing.T, kv ...string) string {
	t.Helper()
	if len(kv)%2 != 0 {
		t.Fatal("writeSince needs key/value pairs")
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for i := 0; i < len(kv); i += 2 {
		b.WriteString(kv[i] + ": " + kv[i+1] + "\n")
	}
	if err := os.WriteFile(filepath.Join(dir, "data", "since.yaml"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// installCommittedSince copies the committed since table into docsDir so a
// test can render the live tree there.
func installCommittedSince(t *testing.T, docsDir string) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(committedDocsDir, "data", "since.yaml"))
	if err != nil {
		t.Fatalf("read committed since table: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(docsDir, "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docsDir, "data", "since.yaml"), b, 0o644); err != nil {
		t.Fatal(err)
	}
}

// wantDevOnlyForm is the dev-only marker form this test expects the generator
// to produce: "alert" (a GitHub-alert blockquote the docs theme renders as a
// warning callout) or "plain" (a plain blockquote). The expected form is a
// committed literal here, never read from the generator, so changing the
// generator constant alone fails the test. The UI-SPEC R3 fallback sets this
// to "plain" together with devOnlyAlertOpener in cli.go.
const wantDevOnlyForm = "alert"

// devOnlyMarkerPrefix is the fixed start of every marker line in both forms.
const devOnlyMarkerPrefix = "> **Local development only — not for production.** "

// TestDevOnlyMarker pins the output of renderDevOnlyMarker for both R3 forms.
// Every expected value is a literal; none is built by calling the helper or by
// reading devOnlyAlertOpener.
func TestDevOnlyMarker(t *testing.T) {
	tests := []struct {
		name     string
		opener   string
		sentence string
		want     string
	}{
		{
			name:     "alert form",
			opener:   "[!WARNING]",
			sentence: "S.",
			want:     "> [!WARNING]\n>\n> **Local development only — not for production.** S.\n",
		},
		{
			name:     "plain form",
			opener:   "",
			sentence: "S.",
			want:     "> **Local development only — not for production.** S.\n",
		},
		{
			name:     "alert form collapses a line break",
			opener:   "[!WARNING]",
			sentence: "one\ntwo",
			want:     "> [!WARNING]\n>\n> **Local development only — not for production.** one two\n",
		},
		{
			name:     "plain form collapses CRLF and CR",
			opener:   "",
			sentence: "one\r\ntwo\rthree",
			want:     "> **Local development only — not for production.** one two three\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderDevOnlyMarker(tt.opener, tt.sentence)
			if got != tt.want {
				t.Errorf("renderDevOnlyMarker(%q, %q) =\n%q\nwant\n%q", tt.opener, tt.sentence, got, tt.want)
			}
			for _, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
				if !strings.HasPrefix(line, ">") {
					t.Errorf("line %q is outside the blockquote", line)
				}
			}
		})
	}
}

// renderLiveCLIPages renders the live command tree through the cli section and
// returns every page keyed by its path under the docs directory.
func renderLiveCLIPages(t *testing.T) map[string]string {
	t.Helper()
	files, err := cliSection{}.Render(Inputs{Root: cmd.RootCommand(), DocsDir: committedDocsDir})
	if err != nil {
		t.Fatalf("cli section Render: %v", err)
	}
	pages := map[string]string{}
	for _, f := range files {
		pages[f.Path] = string(f.Content)
	}
	return pages
}

// TestDevOnlyMarkerRendered asserts the marker on the live pages from literal
// lines for the form named by wantDevOnlyForm.
func TestDevOnlyMarkerRendered(t *testing.T) {
	switch {
	case wantDevOnlyForm == "alert" && devOnlyAlertOpener == "[!WARNING]":
	case wantDevOnlyForm == "plain" && devOnlyAlertOpener == "":
	default:
		t.Fatalf("wantDevOnlyForm %q disagrees with devOnlyAlertOpener %q: the R3 form is changed in two reviewed places (the constant in cli.go and wantDevOnlyForm in cli_test.go)", wantDevOnlyForm, devOnlyAlertOpener)
	}

	pages := renderLiveCLIPages(t)

	tests := []struct {
		slug string
		// sentence is the literal sentence the marker line carries.
		sentence string
	}{
		{"dev", "`gaia dev` is for unsafe local development mode only; do not use it against a production daemon."},
		{"start", "The flags `--dir`, `--ephemeral` and `--unsafe` are for unsafe local development mode only; do not use them against a production daemon."},
		{"init", "The flags `--dir` and `--unsafe` are for unsafe local development mode only; do not use them against a production daemon."},
		{"setup", "The flags `--dir` and `--unsafe` are for unsafe local development mode only; do not use them against a production daemon."},
		{"rotate-password", "The flags `--dir` and `--unsafe` are for unsafe local development mode only; do not use them against a production daemon."},
	}
	for _, tt := range tests {
		t.Run(tt.slug, func(t *testing.T) {
			page, ok := pages["content/reference/cli/"+tt.slug+".md"]
			if !ok {
				t.Fatalf("no page for %q", tt.slug)
			}
			lines := strings.Split(page, "\n")

			var markers []int
			for i, l := range lines {
				if strings.HasPrefix(l, devOnlyMarkerPrefix) {
					markers = append(markers, i)
				}
			}
			if len(markers) != 1 {
				t.Fatalf("page has %d marker lines, want 1", len(markers))
			}
			m := markers[0]
			if want := devOnlyMarkerPrefix + tt.sentence; lines[m] != want {
				t.Errorf("marker line =\n%q\nwant\n%q", lines[m], want)
			}

			// first is the first line of the marker block, last the line before
			// the blank line that must follow it.
			first, last := m, m
			switch wantDevOnlyForm {
			case "alert":
				if m < 2 || lines[m-2] != "> [!WARNING]" || lines[m-1] != ">" {
					t.Fatalf("alert form needs the lines %q and %q directly before the marker line", "> [!WARNING]", ">")
				}
				first = m - 2
				if n := strings.Count(page, "\n> [!WARNING]\n"); n != 1 {
					t.Errorf("alert opener line appears %d times, want 1", n)
				}
			case "plain":
				for _, l := range lines {
					if strings.HasPrefix(l, "> [!") {
						t.Errorf("plain form must not carry an alert opener, found %q", l)
					}
				}
			default:
				t.Fatalf("unknown wantDevOnlyForm %q", wantDevOnlyForm)
			}

			// Placement: after the summary paragraph, before ## Usage, with a
			// blank line on both sides.
			if first < 1 || lines[first-1] != "" {
				t.Errorf("marker block needs a blank line before it")
			}
			if last+1 >= len(lines) || lines[last+1] != "" {
				t.Errorf("marker block needs a blank line after it")
			}
			title, usage := -1, -1
			for i, l := range lines {
				switch {
				case strings.HasPrefix(l, "# gaia") && title < 0:
					title = i
				case l == "## Usage" && usage < 0:
					usage = i
				}
			}
			if title < 0 || usage < 0 {
				t.Fatalf("page lacks its title (%d) or ## Usage (%d)", title, usage)
			}
			if !(title < first-2 && last < usage) {
				t.Errorf("marker block (lines %d-%d) must sit after the summary paragraph (title at %d) and before ## Usage (line %d)", first, last, title, usage)
			}
		})
	}

	t.Run("control page has no marker", func(t *testing.T) {
		page, ok := pages["content/reference/cli/version.md"]
		if !ok {
			t.Fatal("no page for version")
		}
		for _, l := range strings.Split(page, "\n") {
			if strings.HasPrefix(l, devOnlyMarkerPrefix) || l == "> [!WARNING]" {
				t.Errorf("version page carries a dev-only marker line %q", l)
			}
		}
	})
}

// treeOpts varies the synthetic tree for the ordering and sensitivity tests.
type treeOpts struct {
	// reverse registers commands and flags in the opposite order.
	reverse bool
	// dropFlag names a "<command path>:<flag>" pair to leave out.
	dropFlag string
}

func noRun(*cobra.Command, []string) {}

// syntheticTree builds a small tree whose strings are hostile to markdown:
// angle brackets, pipes, backtick runs, braces, a leading "#", and a Long with
// a triple-backtick block.
func syntheticTree(o treeOpts) *cobra.Command {
	root := &cobra.Command{Use: "gaia", Short: "Synthetic root", Run: noRun}
	root.PersistentFlags().Bool("verbose", false, "Print more `detail` | and {braces}")

	has := func(path, name string) bool { return o.dropFlag != path+":"+name }

	alpha := &cobra.Command{
		Use:   "alpha <name>",
		Short: "Run alpha for <name> | now {ok}",
		Long: "# Not a heading\nUse --mode to pick a mode and --count for the number.\n\n" +
			"```\nfenced ``` inside\n```\nEnd {braces} <tag>",
		Run: noRun,
	}
	alphaFlags := []func(){
		func() {
			if has("gaia alpha", "mode") {
				alpha.Flags().StringP("mode", "m", "a`b", "Mode of | operation <x>")
			}
		},
		func() {
			if has("gaia alpha", "count") {
				alpha.Flags().Int("count", 3, "How many")
			}
		},
		func() {
			if has("gaia alpha", "quiet") {
				alpha.Flags().Bool("quiet", false, "Be quiet")
			}
		},
		func() {
			alpha.Flags().String("secret-knob", "", "Hidden flag")
			if err := alpha.Flags().MarkHidden("secret-knob"); err != nil {
				panic(err)
			}
		},
	}

	beta := &cobra.Command{Use: "beta", Short: "Parent command", Run: noRun}
	beta.PersistentFlags().String("region", "eu", "Region to use")
	gamma := &cobra.Command{Use: "gamma", Short: "Child gamma", Run: noRun}
	gamma.Flags().Bool("force", false, "Force it")
	delta := &cobra.Command{Use: "delta", Short: "#1 child delta", Run: noRun}
	beta.AddCommand(gamma, delta)

	secret := &cobra.Command{Use: "secret", Short: "Hidden command", Hidden: true, Run: noRun}

	devcmd := &cobra.Command{
		Use:         "devcmd",
		Short:       "A dev command",
		Annotations: map[string]string{docmetaDevOnly: "true"},
		Run:         noRun,
	}
	gizmo := &cobra.Command{Use: "gizmo", Short: "Gizmo", Run: noRun}
	gizmo.Flags().Bool("unsafe", false, "Skip checks")
	if err := gizmo.Flags().SetAnnotation("unsafe", docmetaDevOnly, []string{"true"}); err != nil {
		panic(err)
	}

	kids := []*cobra.Command{alpha, beta, secret, devcmd, gizmo}
	if o.reverse {
		for i, j := 0, len(kids)-1; i < j; i, j = i+1, j-1 {
			kids[i], kids[j] = kids[j], kids[i]
		}
		for i, j := 0, len(alphaFlags)-1; i < j; i, j = i+1, j-1 {
			alphaFlags[i], alphaFlags[j] = alphaFlags[j], alphaFlags[i]
		}
	}
	for _, f := range alphaFlags {
		f()
	}
	root.AddCommand(kids...)
	return root
}

// docmetaDevOnly is the literal dev-only annotation key. It is written out
// here, not imported, so renaming the key in docmeta fails the golden files.
const docmetaDevOnly = "gaia.docs/dev-only"

// syntheticSince is a complete since table for syntheticTree. The hidden
// command has no page, so it has no entry.
var syntheticSince = []string{
	"gaia", "v0.0.1-alpha",
	"gaia alpha", "v0.0.1-rc.10",
	"gaia beta", "v0.0.1-rc.6",
	"gaia beta delta", "v0.0.1-rc.6",
	"gaia beta gamma", "v0.0.1-rc.7",
	"gaia devcmd", "v0.0.1-rc.13",
	"gaia gizmo", "unreleased",
}

// renderSynthetic renders a tree with the given since table and returns the
// pages keyed by file name (for example "alpha.md").
func renderSynthetic(t *testing.T, root *cobra.Command, since []string) map[string]string {
	t.Helper()
	files, err := cliSection{}.Render(Inputs{Root: root, DocsDir: writeSince(t, since...)})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[strings.TrimPrefix(f.Path, cliDir+"/")] = string(f.Content)
	}
	return out
}

// TestCLIGolden compares the rendered synthetic pages with the committed
// golden files; -update rewrites them.
func TestCLIGolden(t *testing.T) {
	pages := renderSynthetic(t, syntheticTree(treeOpts{}), syntheticSince)
	goldenDir := filepath.Join("testdata", "cli")

	if *update {
		if err := os.RemoveAll(goldenDir); err != nil {
			t.Fatal(err)
		}
		if err := os.MkdirAll(goldenDir, 0o755); err != nil {
			t.Fatal(err)
		}
		for name, content := range pages {
			if err := os.WriteFile(filepath.Join(goldenDir, name), []byte(content), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}

	entries, err := os.ReadDir(goldenDir)
	if err != nil {
		t.Fatalf("read golden dir (run with -update to create it): %v", err)
	}
	onDisk := map[string]bool{}
	for _, e := range entries {
		onDisk[e.Name()] = true
	}
	for name, got := range pages {
		want, err := os.ReadFile(filepath.Join(goldenDir, name))
		if err != nil {
			t.Errorf("no golden file for %s (run with -update)", name)
			continue
		}
		delete(onDisk, name)
		if got != string(want) {
			t.Errorf("%s differs from its golden file:\n--- got ---\n%s\n--- want ---\n%s", name, got, want)
		}
	}
	for name := range onDisk {
		t.Errorf("golden file %s has no rendered page", name)
	}

	if _, ok := pages["secret.md"]; ok {
		t.Error("the hidden command has a page")
	}
}

// lineIndex returns the index of the first line that satisfies match, or -1.
func lineIndex(lines []string, match func(string) bool) int {
	for i, l := range lines {
		if match(l) {
			return i
		}
	}
	return -1
}

// TestCLISinceLinePosition pins the UI-SPEC CLI page order: title, summary
// paragraph, since line, dev-only marker, ## Usage.
func TestCLISinceLinePosition(t *testing.T) {
	pages := renderSynthetic(t, syntheticTree(treeOpts{}), syntheticSince)

	tests := []struct {
		page     string
		sinceLn  string
		wantMark bool
	}{
		{"alpha.md", "Available since: v0.0.1-rc.10", false},
		{"devcmd.md", "Available since: v0.0.1-rc.13", true},
		{"gizmo.md", "Not yet in a tagged release \u2014 if `gaia --help` does not list this command, your installed binary predates it; compare with `gaia version`.", true},
	}
	for _, tt := range tests {
		t.Run(tt.page, func(t *testing.T) {
			lines := strings.Split(pages[tt.page], "\n")
			title := lineIndex(lines, func(l string) bool { return strings.HasPrefix(l, "# gaia ") })
			since := lineIndex(lines, func(l string) bool { return l == tt.sinceLn })
			mark := lineIndex(lines, func(l string) bool { return strings.HasPrefix(l, "> ") })
			usage := lineIndex(lines, func(l string) bool { return l == "## Usage" })
			if title < 0 || since < 0 || usage < 0 {
				t.Fatalf("title %d, since %d, usage %d: a line is missing\n%s", title, since, usage, pages[tt.page])
			}
			// title, blank, summary, blank, since, blank
			if !(title+2 < since && since+1 < len(lines) && lines[since-1] == "" && lines[since+1] == "") {
				t.Errorf("since line (%d) must follow the summary paragraph (title at %d) with blank lines around it", since, title)
			}
			if tt.wantMark {
				if mark < 0 || !(since < mark && mark < usage) {
					t.Errorf("marker (%d) must sit between the since line (%d) and ## Usage (%d)", mark, since, usage)
				}
			} else if mark >= 0 {
				t.Errorf("unexpected blockquote at line %d", mark)
			}
			if !(since < usage) {
				t.Errorf("since line (%d) must come before ## Usage (%d)", since, usage)
			}
		})
	}
}

// TestCLIInheritedFlags: a persistent flag on an ancestor shows in a
// descendant's Inherited flags table and not in its own Flags table; a page
// with nothing inherited has no such heading.
func TestCLIInheritedFlags(t *testing.T) {
	pages := renderSynthetic(t, syntheticTree(treeOpts{}), syntheticSince)

	gamma := pages["beta-gamma.md"]
	_, inherited, ok := strings.Cut(gamma, "\n## Inherited flags\n")
	if !ok {
		t.Fatalf("beta-gamma has no ## Inherited flags section:\n%s", gamma)
	}
	for _, want := range []string{"`--region`", "`--verbose`"} {
		if !strings.Contains(inherited, want) {
			t.Errorf("Inherited flags lacks %s:\n%s", want, inherited)
		}
	}
	own, _, _ := strings.Cut(gamma, "\n## Inherited flags\n")
	if strings.Contains(own, "`--region`") || strings.Contains(own, "`--verbose`") {
		t.Errorf("an inherited flag is listed under ## Flags:\n%s", own)
	}
	if !strings.Contains(own, "`--force`") {
		t.Errorf("the local flag --force is missing:\n%s", own)
	}
	if strings.Index(gamma, "\n## Flags\n") > strings.Index(gamma, "\n## Inherited flags\n") {
		t.Error("## Inherited flags must come directly after ## Flags")
	}
	if strings.Contains(pages["index.md"], "## Inherited flags") {
		t.Error("the root page, which inherits nothing, has an ## Inherited flags heading")
	}
	if strings.Contains(pages["beta.md"], "`--verbose`") && !strings.Contains(pages["beta.md"], "## Inherited flags") {
		t.Error("beta lists --verbose but has no Inherited flags heading")
	}
}

// TestSinceValidation covers the three since failures and the unreleased
// sentence. Each failure names the offending key.
func TestSinceValidation(t *testing.T) {
	complete := func(override ...string) []string {
		out := append([]string{}, syntheticSince...)
		return append(out, override...)
	}
	without := func(key string) []string {
		var out []string
		for i := 0; i < len(syntheticSince); i += 2 {
			if syntheticSince[i] != key {
				out = append(out, syntheticSince[i], syntheticSince[i+1])
			}
		}
		return out
	}
	tests := []struct {
		name    string
		since   []string
		wantErr []string // all must appear in the error; nil means success
	}{
		{"complete table passes", syntheticSince, nil},
		{"command without an entry", without("gaia beta gamma"), []string{"gaia beta gamma"}},
		{"root without an entry", without("gaia"), []string{`"gaia"`}},
		{"entry for a command that no longer exists", complete("gaia ghost", "v0.0.1-alpha"), []string{"gaia ghost"}},
		{"entry for a hidden command", complete("gaia secret", "v0.0.1-alpha"), []string{"gaia secret"}},
	}
	for _, bad := range []string{"v1", "latest", "1.2.3", "v1.2", "v1.2.3.4", "Unreleased", `"unreleased "`, "v1.2.3-"} {
		tests = append(tests, struct {
			name    string
			since   []string
			wantErr []string
		}{"value " + bad, append(without("gaia alpha"), "gaia alpha", bad), []string{"gaia alpha", strings.Trim(bad, `"`)}})
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := cliSection{}.Render(Inputs{Root: syntheticTree(treeOpts{}), DocsDir: writeSince(t, tt.since...)})
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("Render: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("Render accepted the table")
			}
			for _, want := range tt.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err, want)
				}
			}
		})
	}

	t.Run("a missing table is an error", func(t *testing.T) {
		_, err := cliSection{}.Render(Inputs{Root: syntheticTree(treeOpts{}), DocsDir: t.TempDir()})
		if err == nil || !strings.Contains(err.Error(), "since.yaml") {
			t.Errorf("error %v does not name since.yaml", err)
		}
	})
	t.Run("a duplicate key is an error", func(t *testing.T) {
		_, err := cliSection{}.Render(Inputs{Root: syntheticTree(treeOpts{}), DocsDir: writeSince(t, append(syntheticSince, "gaia alpha", "v0.0.1-alpha")...)})
		if err == nil {
			t.Error("a duplicate key was accepted")
		}
	})
}

// TestFlagMentionValidation: the generator refuses help text that cites a flag
// no command defines, through docmeta.FlagMentions (T-02-12).
func TestFlagMentionValidation(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(root *cobra.Command)
		wantErr []string // nil means success
	}{
		{"shipped synthetic text passes", func(*cobra.Command) {}, nil},
		{"Long cites an invented flag", func(r *cobra.Command) {
			findCmd(r, "gaia alpha").Long = "Use --nope to pick."
		}, []string{"gaia alpha", "--nope"}},
		{"Short cites an invented flag", func(r *cobra.Command) {
			findCmd(r, "gaia beta").Short = "Parent --nope command"
		}, []string{"gaia beta", "--nope"}},
		{"flag usage cites an invented flag", func(r *cobra.Command) {
			findCmd(r, "gaia alpha").Flags().Lookup("count").Usage = "see -- --nope"
		}, []string{"gaia alpha", "--nope"}},
		{"Long cites a real flag of another command", func(r *cobra.Command) {
			findCmd(r, "gaia alpha").Long = "Pair it with --force and --region and --help."
		}, nil},
		{"child-program flag after the separator passes", func(r *cobra.Command) {
			findCmd(r, "gaia alpha").Long = "gaia exec -- ./bin --nope"
		}, nil},
		{"invented flag before the separator fails", func(r *cobra.Command) {
			findCmd(r, "gaia alpha").Long = "gaia exec --nope -- ./bin"
		}, []string{"gaia alpha", "--nope"}},
		{"separator without gaia does not exempt", func(r *cobra.Command) {
			findCmd(r, "gaia alpha").Long = "run it -- then --nope"
		}, []string{"gaia alpha", "--nope"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := syntheticTree(treeOpts{})
			tt.mutate(root)
			_, err := cliSection{}.Render(Inputs{Root: root, DocsDir: writeSince(t, syntheticSince...)})
			if tt.wantErr == nil {
				if err != nil {
					t.Fatalf("Render: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatal("Render accepted the text")
			}
			for _, want := range tt.wantErr {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not name %q", err, want)
				}
			}
		})
	}
}

// findCmd returns the command whose CommandPath is path.
func findCmd(root *cobra.Command, path string) *cobra.Command {
	if root.CommandPath() == path {
		return root
	}
	for _, c := range root.Commands() {
		if got := findCmd(c, path); got != nil {
			return got
		}
	}
	return nil
}

// TestCLIOrdering (REF-04): registering the same commands and flags in the
// opposite order renders byte-identical pages.
func TestCLIOrdering(t *testing.T) {
	a := renderSynthetic(t, syntheticTree(treeOpts{}), syntheticSince)
	b := renderSynthetic(t, syntheticTree(treeOpts{reverse: true}), syntheticSince)
	if len(a) == 0 {
		t.Fatal("no pages")
	}
	if len(a) != len(b) {
		t.Fatalf("page counts differ: %d vs %d", len(a), len(b))
	}
	for name, pa := range a {
		if pb, ok := b[name]; !ok || pa != pb {
			t.Errorf("%s differs between registration orders", name)
		}
	}
}

// TestCLISensitivity: removing one flag changes that command's page and only
// that page, so the drift gate can see the change.
func TestCLISensitivity(t *testing.T) {
	base := renderSynthetic(t, syntheticTree(treeOpts{}), syntheticSince)
	dropped := renderSynthetic(t, syntheticTree(treeOpts{dropFlag: "gaia alpha:quiet"}), syntheticSince)

	if !strings.Contains(base["alpha.md"], "`--quiet`") {
		t.Fatal("the flag to drop is not on the base page")
	}
	var changed []string
	for name, p := range base {
		if dropped[name] != p {
			changed = append(changed, name)
		}
	}
	sort.Strings(changed)
	if strings.Join(changed, ",") != "alpha.md" {
		t.Errorf("changed pages = %v, want only [alpha.md]", changed)
	}
	if strings.Contains(dropped["alpha.md"], "`--quiet`") {
		t.Error("the dropped flag is still on the page")
	}
}

// flagCell matches the first cell of a flag table row and captures the long
// name.
var flagCell = regexp.MustCompile("^\\| `--([^`]+)`")

// flagNamesOnPage returns the long flag names listed in the tables of a page.
func flagNamesOnPage(page string) map[string]bool {
	out := map[string]bool{}
	for _, l := range strings.Split(page, "\n") {
		if m := flagCell.FindStringSubmatch(l); m != nil {
			out[m[1]] = true
		}
	}
	return out
}

// commandFlagNames returns the documented flags of c: local, own persistent
// and inherited, without hidden flags and the auto-added help flag.
func commandFlagNames(c *cobra.Command) map[string]bool {
	out := map[string]bool{}
	add := func(f *pflag.Flag) {
		if !f.Hidden && f.Name != "help" {
			out[f.Name] = true
		}
	}
	c.InheritedFlags().VisitAll(add)
	c.Flags().VisitAll(add)
	c.PersistentFlags().VisitAll(add)
	return out
}

// TestCLIRoundTrip: for every command in the live tree, the page lists exactly
// the flags the command has (REF-01), in both directions.
func TestCLIRoundTrip(t *testing.T) {
	root := cmd.RootCommand()
	files, err := cliSection{}.Render(Inputs{Root: root, DocsDir: committedDocsDir})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	pages := map[string]string{}
	for _, f := range files {
		pages[f.Path] = string(f.Content)
	}

	checked := 0
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		if c.Hidden {
			return
		}
		checked++
		page, ok := pages[cliDir+"/"+cliSlug(c)+".md"]
		if !ok {
			t.Errorf("%s has no page", c.CommandPath())
		} else {
			onPage, onCmd := flagNamesOnPage(page), commandFlagNames(c)
			for name := range onCmd {
				if !onPage[name] {
					t.Errorf("%s: flag --%s is on the command but not on its page", c.CommandPath(), name)
				}
			}
			for name := range onPage {
				if !onCmd[name] {
					t.Errorf("%s: the page lists --%s, which the command does not have", c.CommandPath(), name)
				}
			}
		}
		for _, child := range c.Commands() {
			if child.Name() != "help" && child.Name() != "completion" {
				walk(child)
			}
		}
	}
	walk(root)
	if checked < 2 {
		t.Fatalf("only %d commands checked", checked)
	}
}

// TestCLIPageSetMatchesTree: the committed pages under content/reference/cli
// are exactly the pages of the non-hidden commands in the live tree. The
// expected set is computed from the tree, never typed.
func TestCLIPageSetMatchesTree(t *testing.T) {
	want := map[string]bool{}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		want[cliSlug(c)+".md"] = true
		for _, child := range cliChildren(c) {
			walk(child)
		}
	}
	walk(cmd.RootCommand())

	entries, err := os.ReadDir(filepath.Join(committedDocsDir, cliDir))
	if err != nil {
		t.Fatalf("read committed CLI pages: %v", err)
	}
	got := map[string]bool{}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".md") {
			got[e.Name()] = true
		}
	}
	for name := range want {
		if !got[name] {
			t.Errorf("the tree has a command with no committed page %s (run make docs-generate)", name)
		}
	}
	for name := range got {
		if !want[name] {
			t.Errorf("committed page %s has no command in the tree (run make docs-generate)", name)
		}
	}
	if len(want) < 2 {
		t.Fatalf("the live tree yields only %d pages", len(want))
	}
}

// TestCommittedSinceLines pins a few live pages to their real since lines.
func TestCommittedSinceLines(t *testing.T) {
	pages := renderLiveCLIPages(t)
	tests := []struct{ slug, want string }{
		{"clients-register", "\nAvailable since: v0.0.1-alpha\n"},
		{"exec", "\nAvailable since: v0.0.1-rc.7\n"},
		{"doctor", "\nNot yet in a tagged release \u2014 if `gaia --help` does not list this command, your installed binary predates it; compare with `gaia version`.\n"},
	}
	for _, tt := range tests {
		if p := pages[cliDir+"/"+tt.slug+".md"]; !strings.Contains(p, tt.want) {
			t.Errorf("%s lacks the since line %q", tt.slug, tt.want)
		}
	}
}
