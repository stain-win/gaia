package docgen

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/cmd"
)

func TestEscapeInline(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain", "hello world", "hello world"},
		{"angle placeholder", "<name>.crt", `\<name\>.crt`},
		{"pipe", "a|b", `a\|b`},
		{"backtick", "use `x`", "use \\`x\\`"},
		{"braces", "{client_name, ca_path}", `\{client\_name, ca\_path\}`},
		{"leading hash", "# not a heading", `\# not a heading`},
		{"inner hash", "issue #4", "issue #4"},
		{"backslash", `C:\dir`, `C:\\dir`},
		{"brackets", "[link](x)", `\[link\](x)`},
		{"star underscore", "*a* _b_", `\*a\* \_b\_`},
		{"entity", "&lt;", `\&lt;`},
		{"newline collapses", "one\ntwo\r\nthree", "one two three"},
		{"unicode untouched", "naïve — ok", "naïve — ok"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := EscapeInline(tt.in); got != tt.want {
				t.Errorf("EscapeInline(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCodeSpan(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"plain", "gaia init", "`gaia init`"},
		{"angle", "<name>", "`<name>`"},
		{"braces", "{a}", "`{a}`"},
		{"run of one", "a`b", "``a`b``"},
		{"run of three", "a```b", "````a```b````"},
		{"run of four", "a````b", "`````a````b`````"},
		{"leading backtick padded", "`a", "`` `a ``"},
		{"trailing backtick padded", "a`", "`` a` ``"},
		{"newline collapses", "a\nb", "`a b`"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := CodeSpan(tt.in); got != tt.want {
				t.Errorf("CodeSpan(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestCodeSpanCell(t *testing.T) {
	if got, want := CodeSpanCell("a|b"), "`a\\|b`"; got != want {
		t.Errorf("CodeSpanCell(a|b) = %q, want %q", got, want)
	}
}

func TestFenceFor(t *testing.T) {
	tests := []struct {
		name, in string
		wantLen  int
	}{
		{"no backticks", "plain", 3},
		{"run of one", "a`b", 3},
		{"run of two", "a``b", 3},
		{"run of three", "a```b", 4},
		{"run of four", "a````b", 5},
		{"mixed runs", "`` ````` `", 6},
		{"angle braces pipes", "<a> | {b}", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := FenceFor(tt.in)
			if got != strings.Repeat("`", tt.wantLen) {
				t.Errorf("FenceFor(%q) = %q, want %d backticks", tt.in, got, tt.wantLen)
			}
		})
	}
}

func TestFencedBlock(t *testing.T) {
	body := "line one\n```\nnot a close\n```\n"
	got := FencedBlock("text", body)
	fence := "````"
	want := fence + "text\nline one\n```\nnot a close\n```\n" + fence + "\n"
	if got != want {
		t.Errorf("FencedBlock = %q, want %q", got, want)
	}
}

func TestFrontmatter(t *testing.T) {
	got, err := Frontmatter("gaia clients register", `Register a "client" with <name> & more`)
	if err != nil {
		t.Fatalf("Frontmatter: %v", err)
	}
	want := "---\ntitle: \"gaia clients register\"\n" +
		"description: \"Register a \\\"client\\\" with <name> & more\"\n---\n"
	if got != want {
		t.Errorf("Frontmatter = %q, want %q", got, want)
	}

	rejects := []struct{ name, title, desc string }{
		{"empty description", "t", ""},
		{"blank description", "t", "   "},
		{"multi-line description", "t", "a\nb"},
		{"carriage return description", "t", "a\rb"},
		{"empty title", "", "d"},
	}
	for _, tt := range rejects {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Frontmatter(tt.title, tt.desc); err == nil {
				t.Errorf("Frontmatter(%q, %q) = nil error, want error", tt.title, tt.desc)
			}
		})
	}
}

func TestTableRow(t *testing.T) {
	if got, want := TableRow("a", "", "c"), "| a |  | c |\n"; got != want {
		t.Errorf("TableRow = %q, want %q", got, want)
	}
	defer func() {
		if recover() == nil {
			t.Error("TableRow with a raw newline did not panic")
		}
	}()
	TableRow("a\nb")
}

// readTree returns every file under dir keyed by slash-relative path.
func readTree(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = b
		return nil
	})
	if err != nil {
		t.Fatalf("walk %s: %v", dir, err)
	}
	return out
}

func liveInputs(t *testing.T, docsDir string) Inputs {
	t.Helper()
	installCommittedSince(t, docsDir)
	installCommittedProse(t, docsDir)
	return Inputs{Root: cmd.RootCommand(), ProtoDir: liveProtoDir(t), DocsDir: docsDir, LibsDir: liveLibsDir}
}

// installCommittedProse copies the committed prose of the client pages into
// docsDir so a test can render the live tree there.
func installCommittedProse(t *testing.T, docsDir string) {
	t.Helper()
	for _, l := range liveClientLanguages {
		name := filepath.Join(filepath.FromSlash(clientsProseDir), l.Slug+".md")
		b, err := os.ReadFile(filepath.Join(committedDocsDir, name))
		if err != nil {
			t.Fatalf("read committed prose: %v", err)
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(docsDir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(docsDir, name), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGenerate_Deterministic(t *testing.T) {
	a, b := t.TempDir(), t.TempDir()
	if err := Generate(liveInputs(t, a)); err != nil {
		t.Fatalf("Generate(a): %v", err)
	}
	if err := Generate(liveInputs(t, b)); err != nil {
		t.Fatalf("Generate(b): %v", err)
	}
	ta, tb := readTree(t, a), readTree(t, b)
	if len(ta) == 0 {
		t.Fatal("Generate produced no files")
	}
	if len(ta) != len(tb) {
		t.Fatalf("file counts differ: %d vs %d", len(ta), len(tb))
	}
	for p, ca := range ta {
		cb, ok := tb[p]
		if !ok {
			t.Errorf("%s only present in first run", p)
			continue
		}
		if !bytes.Equal(ca, cb) {
			t.Errorf("%s differs between runs", p)
		}
	}
	// Running again over an already-generated tree must not change it either.
	if err := Generate(liveInputs(t, a)); err != nil {
		t.Fatalf("Generate(a, again): %v", err)
	}
	for p, ca := range readTree(t, a) {
		if !bytes.Equal(ca, tb[p]) {
			t.Errorf("%s changed on regeneration", p)
		}
	}
}

func TestGenerate_Encoding(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(liveInputs(t, dir)); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	tree := readTree(t, dir)
	for _, want := range []string{"content/reference/cli/index.md", "content/reference/cli/clients-register.md", "generated/site.json"} {
		if _, ok := tree[want]; !ok {
			t.Errorf("expected generated file %s", want)
		}
	}
	for p, c := range tree {
		if bytes.HasPrefix(c, []byte("\xef\xbb\xbf")) {
			t.Errorf("%s starts with a BOM", p)
		}
		if bytes.ContainsRune(c, '\r') {
			t.Errorf("%s contains a carriage return", p)
		}
		if !bytes.HasSuffix(c, []byte("\n")) || bytes.HasSuffix(c, []byte("\n\n")) {
			t.Errorf("%s does not end with exactly one newline", p)
		}
		if !isValidUTF8(c) {
			t.Errorf("%s is not valid UTF-8", p)
		}
	}
}

func isValidUTF8(b []byte) bool { return strings.ToValidUTF8(string(b), "\ufffd") == string(b) }

// backtickRun returns the length of the backtick run starting at s[i].
func backtickRun(s string, i int) int {
	n := 0
	for i+n < len(s) && s[i+n] == '`' {
		n++
	}
	return n
}

// stripCode removes fenced code blocks and inline code spans from a markdown
// body, mirroring the CommonMark rules the generator targets: a fence closes
// on a line of at least as many backticks, a code span closes on a backtick
// run of exactly the opening length.
func stripCode(body string) string {
	var kept []string
	fence := 0
	for _, line := range strings.Split(body, "\n") {
		if fence > 0 {
			if n := backtickRun(line, 0); n >= fence && strings.Trim(line, "`") == "" {
				fence = 0
			}
			continue
		}
		if n := backtickRun(line, 0); n >= 3 {
			fence = n
			continue
		}
		kept = append(kept, line)
	}
	text := strings.Join(kept, "\n")

	var b strings.Builder
	for i := 0; i < len(text); {
		if text[i] != '`' {
			b.WriteByte(text[i])
			i++
			continue
		}
		n := backtickRun(text, i)
		j, closed := i+n, false
		for j < len(text) {
			if text[j] != '`' {
				j++
				continue
			}
			m := backtickRun(text, j)
			if m == n {
				closed = true
				j += m
				break
			}
			j += m
		}
		if closed {
			i = j
		} else {
			b.WriteString(text[i : i+n])
			i += n
		}
	}
	return b.String()
}

// TestGenerate_NoRawMarkup proves no source-derived text reaches a page as raw
// HTML or an MDX expression: outside fenced blocks, code spans and
// frontmatter, every "<", ">", "{" and "}" must be backslash-escaped (T-02-01).
func TestGenerate_NoRawMarkup(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(liveInputs(t, dir)); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	for p, c := range readTree(t, dir) {
		if !strings.HasSuffix(p, ".md") {
			continue
		}
		body := string(c)
		if rest, ok := strings.CutPrefix(body, "---\n"); ok {
			if _, after, found := strings.Cut(rest, "\n---\n"); found {
				body = after
			}
		}
		body = stripCode(body)
		for i := 0; i < len(body); i++ {
			switch body[i] {
			case '<', '>', '{', '}':
				// A ">" that is the first byte of a line is a blockquote
				// marker (the dev-only marker, UI-SPEC R3); a line-leading
				// ">" cannot open an HTML tag. Every other unescaped
				// character still fails.
				if body[i] == '>' && (i == 0 || body[i-1] == '\n') {
					continue
				}
				if i == 0 || body[i-1] != '\\' {
					t.Errorf("%s: unescaped %q outside code at %q", p, body[i], snippet(body, i))
				}
			}
		}
	}
}

func snippet(s string, i int) string {
	lo, hi := i-20, i+20
	if lo < 0 {
		lo = 0
	}
	if hi > len(s) {
		hi = len(s)
	}
	return s[lo:hi]
}

func TestGenerate_WipesOwnedPaths(t *testing.T) {
	dir := t.TempDir()
	stale := filepath.Join(dir, "content", "reference", "cli", "removed-command.md")
	bystander := filepath.Join(dir, "content", "reference", "other", "keep.md")
	for _, p := range []string{stale, bystander} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := Generate(liveInputs(t, dir)); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale page in an owned directory survived Generate (err=%v)", err)
	}
	if _, err := os.Stat(bystander); err != nil {
		t.Errorf("file outside every owned path was touched: %v", err)
	}
}

// fakeSection is a Section whose output a test controls.
type fakeSection struct {
	name  string
	owns  []string
	files []File
	err   error
}

func (f fakeSection) Name() string   { return f.name }
func (f fakeSection) Owns() []string { return f.owns }
func (f fakeSection) Render(Inputs) ([]File, error) {
	return f.files, f.err
}

func TestGenerate_RejectsUnownedPaths(t *testing.T) {
	tests := []struct {
		name string
		sec  fakeSection
	}{
		{"outside owns", fakeSection{name: "alpha", owns: []string{"content/a"}, files: []File{{Path: "content/b/x.md", Content: []byte("x")}}}},
		{"sibling prefix", fakeSection{name: "alpha", owns: []string{"content/a"}, files: []File{{Path: "content/ab/x.md", Content: []byte("x")}}}},
		{"dot dot", fakeSection{name: "alpha", owns: []string{"content/a"}, files: []File{{Path: "content/a/../../evil.md", Content: []byte("x")}}}},
		{"absolute", fakeSection{name: "alpha", owns: []string{"content/a"}, files: []File{{Path: "/etc/evil.md", Content: []byte("x")}}}},
		{"backslash", fakeSection{name: "alpha", owns: []string{"content/a"}, files: []File{{Path: `content/a\x.md`, Content: []byte("x")}}}},
		{"owns dot dot", fakeSection{name: "alpha", owns: []string{"../outside"}, files: nil}},
		{"owns docs root", fakeSection{name: "alpha", owns: []string{"."}, files: nil}},
		{"render error", fakeSection{name: "alpha", owns: []string{"content/a"}, err: os.ErrInvalid}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			sentinel := filepath.Join(dir, "content", "a", "existing.md")
			if err := os.MkdirAll(filepath.Dir(sentinel), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(sentinel, []byte("keep\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			err := generate(Inputs{DocsDir: dir}, []Section{tt.sec})
			if err == nil {
				t.Fatal("generate succeeded, want failure")
			}
			if !strings.Contains(err.Error(), "docgen alpha") {
				t.Errorf("error %q does not name the section", err)
			}
			if _, statErr := os.Stat(sentinel); statErr != nil {
				t.Errorf("a failed generate must leave the tree untouched, but: %v", statErr)
			}
			if _, statErr := os.Stat(filepath.Join(filepath.Dir(dir), "evil.md")); statErr == nil {
				t.Error("a file escaped the docs directory")
			}
		})
	}
}

func TestGenerate_RejectsOverlapAndDuplicates(t *testing.T) {
	dir := t.TempDir()
	overlap := []Section{
		fakeSection{name: "a", owns: []string{"content/x"}},
		fakeSection{name: "b", owns: []string{"content/x/y"}},
	}
	if err := generate(Inputs{DocsDir: dir}, overlap); err == nil {
		t.Error("overlapping owned paths were accepted")
	}
	dup := []Section{
		fakeSection{name: "a", owns: []string{"one"}, files: []File{{Path: "one/f.md", Content: []byte("x")}}},
		fakeSection{name: "b", owns: []string{"two"}, files: []File{{Path: "two/f.md", Content: []byte("x")}, {Path: "two/f.md", Content: []byte("y")}}},
	}
	if err := generate(Inputs{DocsDir: dir}, dup); err == nil {
		t.Error("a path produced twice was accepted")
	}
	if err := generate(Inputs{}, nil); err == nil {
		t.Error("an empty DocsDir was accepted")
	}
}

func TestGenerate_NormalizesOutput(t *testing.T) {
	dir := t.TempDir()
	sec := fakeSection{name: "n", owns: []string{"out"}, files: []File{
		{Path: "out/a.md", Content: []byte("\xef\xbb\xbfone\r\ntwo\r\n\r\n\r\n")},
	}}
	if err := generate(Inputs{DocsDir: dir}, []Section{sec}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "out", "a.md"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "one\ntwo\n"; string(got) != want {
		t.Errorf("normalized content = %q, want %q", got, want)
	}
}

func TestRegisterPanicsOnDuplicate(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("registering the same section name twice did not panic")
		}
	}()
	Register(cliSection{})
}

func TestCLISection_SkipsHiddenAndAutoCommands(t *testing.T) {
	root := &cobra.Command{Use: "gaia", Short: "root"}
	visible := &cobra.Command{Use: "visible", Short: "visible command", Run: func(*cobra.Command, []string) {}}
	hidden := &cobra.Command{Use: "secret", Short: "hidden command", Hidden: true, Run: func(*cobra.Command, []string) {}}
	help := &cobra.Command{Use: "help", Short: "help", Run: func(*cobra.Command, []string) {}}
	completion := &cobra.Command{Use: "completion", Short: "completion", Run: func(*cobra.Command, []string) {}}
	root.AddCommand(visible, hidden, help, completion)

	files, err := cliSection{}.Render(Inputs{Root: root, DocsDir: writeSince(t, "gaia", "v0.0.1-alpha", "gaia visible", "v0.0.1-alpha")})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	var paths []string
	for _, f := range files {
		paths = append(paths, f.Path)
	}
	sort.Strings(paths)
	want := []string{cliDir + "/index.md", cliDir + "/visible.md"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Errorf("pages = %v, want %v", paths, want)
	}
}

func TestCLISection_SlugCollision(t *testing.T) {
	root := &cobra.Command{Use: "gaia", Short: "root"}
	ab := &cobra.Command{Use: "a-b", Short: "dashed", Run: func(*cobra.Command, []string) {}}
	a := &cobra.Command{Use: "a", Short: "parent", Run: func(*cobra.Command, []string) {}}
	a.AddCommand(&cobra.Command{Use: "b", Short: "child", Run: func(*cobra.Command, []string) {}})
	root.AddCommand(ab, a)

	since := writeSince(t, "gaia", "v0.0.1-alpha", "gaia a-b", "v0.0.1-alpha", "gaia a", "v0.0.1-alpha", "gaia a b", "v0.0.1-alpha")
	_, err := cliSection{}.Render(Inputs{Root: root, DocsDir: since})
	if err == nil {
		t.Fatal("slug collision was accepted")
	}
	for _, want := range []string{"gaia a-b", "gaia a b"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %q", err, want)
		}
	}
}

func TestCLISection_RequiresShort(t *testing.T) {
	root := &cobra.Command{Use: "gaia"}
	if _, err := (cliSection{}).Render(Inputs{Root: root, DocsDir: writeSince(t, "gaia", "v0.0.1-alpha")}); err == nil {
		t.Error("a command without a Short description was accepted")
	}
}

// TestGenerate_NoMachinePaths proves no committed output depends on the
// machine that generated it (T-02-02): no home directory, no repository root,
// no temp output directory.
func TestGenerate_NoMachinePaths(t *testing.T) {
	dir := t.TempDir()
	if err := Generate(liveInputs(t, dir)); err != nil {
		t.Fatalf("Generate: %v", err)
	}

	forbidden := map[string]string{"temp output dir": dir}
	if resolved, err := filepath.EvalSymlinks(dir); err == nil {
		forbidden["resolved temp output dir"] = resolved
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && home != "/" {
		forbidden["home directory"] = home
	}
	if wd, err := os.Getwd(); err == nil {
		// The test runs in apps/gaia/internal/docgen; the repo root is three up.
		forbidden["repository root"] = filepath.Clean(filepath.Join(wd, "..", "..", "..", ".."))
		forbidden["working directory"] = wd
	}
	if tmp := os.TempDir(); tmp != "" && tmp != "/" {
		forbidden["temp directory"] = tmp
	}

	for p, c := range readTree(t, dir) {
		for what, val := range forbidden {
			if val != "" && bytes.Contains(c, []byte(val)) {
				t.Errorf("%s contains the %s (%q)", p, what, val)
			}
		}
	}
}
