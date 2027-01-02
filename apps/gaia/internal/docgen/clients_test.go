package docgen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const liveLibsDir = "../../../../libs"

const demoSnapshot = `{
  "library": "go",
  "package": "example.com/demo",
  "symbols": [
    {"name": "Client", "kind": "type", "parent": "client", "signature": "type Client struct{}", "doc": "Client reads secrets."},
    {"name": "Get", "kind": "method", "parent": "client.Client", "signature": "func (c *Client) Get() string", "doc": "Get reads one secret."}
  ]
}`

const demoProse = "The demo client.\n" +
	"\n## Install\n\n```sh\ngo get example.com/demo\n```\n" +
	"\n## Connect\n\nRead the [demo guide](/integrations/demo).\n" +
	"\n## `client.Client.Get`\n\nExtra words on Get.\n\n```sh\n## a comment, not a heading\n```\n" +
	"\n## Errors\n\n### Codes\n\nWhat the codes mean.\n"

// clientFixture writes a snapshot and a prose file for each language given.
func clientFixture(t *testing.T, snapshots, prose map[string]string) Inputs {
	t.Helper()
	in := Inputs{LibsDir: t.TempDir(), DocsDir: t.TempDir()}
	write := func(path, content string) {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for dir, content := range snapshots {
		write(filepath.Join(in.LibsDir, dir, "api.json"), content)
	}
	for slug, content := range prose {
		write(filepath.Join(in.DocsDir, "data", "clients", slug+".md"), content)
	}
	return in
}

var demoLanguage = clientLanguage{Slug: "go", Title: "Go", Dir: "go", Fence: "go"}

// renderClients renders the section and returns its files by name.
func renderClients(t *testing.T, in Inputs, languages ...clientLanguage) map[string]string {
	t.Helper()
	files, err := clientsSection{languages: languages}.Render(in)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[strings.TrimPrefix(f.Path, clientsDir+"/")] = string(f.Content)
	}
	return out
}

// assertInOrder fails unless each of parts follows the one before it in text.
func assertInOrder(t *testing.T, text string, parts ...string) {
	t.Helper()
	rest := text
	for _, part := range parts {
		i := strings.Index(rest, part)
		if i < 0 {
			t.Fatalf("%q is missing or out of order in:\n%s", part, text)
		}
		rest = rest[i+len(part):]
	}
}

func TestClientsSection_RendersThePageInOrder(t *testing.T) {
	in := clientFixture(t, map[string]string{"go": demoSnapshot}, map[string]string{"go": demoProse})
	files := renderClients(t, in, demoLanguage)

	assertInOrder(t, files["go.md"],
		`title: "Go client"`,
		"\n# Go client\n",
		"\nThe demo client.\n",
		"\n## Install\n",
		"go get example.com/demo",
		"\n## Connect\n",
		"(/integrations/demo)",
		"\n## Types and methods\n",
		"| Symbol | Summary |",
		"| `client.Client` | Client reads secrets. |",
		"| `client.Client.Get` | Get reads one secret. |",
		"\n### client.Client\n",
		"```go\ntype Client struct{}\n```",
		"Client reads secrets.",
		"\n### client.Client.Get\n",
		"```go\nfunc (c *Client) Get() string\n```",
		"Get reads one secret.",
		"Extra words on Get.",
		"## a comment, not a heading",
		"\n## Errors\n",
		"[Error messages](/troubleshooting/errors)",
		"\n### Codes\n",
	)
	assertInOrder(t, files["index.md"],
		"\n# Client libraries\n",
		"| Library | Install | Guide |",
		"| [Go](/reference/clients/go) | `go get example.com/demo` | [Go guide](/integrations/demo) |",
	)
}

func TestClientsSection_LeavesOutEmptySections(t *testing.T) {
	in := clientFixture(t,
		map[string]string{"go": `{"library": "go", "package": "example.com/demo", "symbols": []}`},
		map[string]string{"go": "The demo client.\n"})
	page := renderClients(t, in, demoLanguage)["go.md"]

	for _, heading := range []string{"## Install", "## Connect", "## Types and methods"} {
		if strings.Contains(page, heading) {
			t.Errorf("the page has %q with nothing to show:\n%s", heading, page)
		}
	}
	// The link to the error table is always there to show.
	assertInOrder(t, page, "\n## Errors\n", "(/troubleshooting/errors)")
}

func TestClientsSection_ListsOnlyItsLanguagesInOrder(t *testing.T) {
	languages := []clientLanguage{
		demoLanguage,
		{Slug: "rust", Title: "Rust", Dir: "rust", Fence: "rust"},
		{Slug: "javascript", Title: "JavaScript", Dir: "js", Fence: "ts"},
	}
	in := clientFixture(t,
		map[string]string{"go": demoSnapshot, "rust": demoSnapshot, "js": demoSnapshot, "python": demoSnapshot},
		map[string]string{"go": demoProse, "rust": demoProse, "javascript": demoProse, "python": demoProse})
	files := renderClients(t, in, languages...)

	var names []string
	for name := range files {
		names = append(names, name)
	}
	slices.Sort(names)
	if got, want := strings.Join(names, " "), "_meta.js go.md index.md javascript.md rust.md"; got != want {
		t.Errorf("files = %s, want %s", got, want)
	}
	want := "export default {\n  index: 'Overview',\n  go: 'Go',\n  rust: 'Rust',\n  javascript: 'JavaScript'\n}\n"
	if files["_meta.js"] != want {
		t.Errorf("_meta.js = %q, want %q", files["_meta.js"], want)
	}
	assertInOrder(t, files["index.md"], "[Go](/reference/clients/go)", "[Rust](/reference/clients/rust)", "[JavaScript](/reference/clients/javascript)")
	if strings.Contains(files["index.md"], "python") {
		t.Error("the index lists a language that has no page")
	}
}

func TestClientsSection_RejectsBadSources(t *testing.T) {
	one := func(s string) map[string]string { return map[string]string{"go": s} }
	for _, tc := range []struct {
		name            string
		snapshot, prose map[string]string
		want            string
	}{
		{"no snapshot", nil, one(demoProse), "api.json"},
		{"no prose file", one(demoSnapshot), nil, "go.md"},
		{"a key that names no symbol", one(demoSnapshot), one("## `client.Client.Gone`\n\nText.\n"), "client.Client.Gone"},
		{"an unknown section", one(demoSnapshot), one("## Usage\n\nText.\n"), `"Usage"`},
		{"a section twice", one(demoSnapshot), one("## Install\n\nA.\n\n## Install\n\nB.\n"), "twice"},
		{"a heading below a symbol", one(demoSnapshot), one("## `client.Client`\n\n### client.Client.Gone\n"), "heading"},
		{"a second page title", one(demoSnapshot), one("# Another title\n"), "heading"},
		{"an open code fence", one(demoSnapshot), one("```go\n## Errors\n"), "fence"},
		{"a symbol twice", one(`{"library":"go","package":"p","symbols":[{"name":"A","kind":"type","parent":"","signature":"a","doc":""},{"name":"A","kind":"type","parent":"","signature":"b","doc":""}]}`), one("Intro.\n"), "twice"},
		{"a field of another format", one(`{"library":"go","package":"p","symbols":[],"extra":1}`), one("Intro.\n"), "extra"},
		{"a symbol without a signature", one(`{"library":"go","package":"p","symbols":[{"name":"A","kind":"type","parent":"","signature":"","doc":""}]}`), one("Intro.\n"), "signature"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := clientsSection{languages: []clientLanguage{demoLanguage}}.Render(clientFixture(t, tc.snapshot, tc.prose))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %v, want one that says %s", err, tc.want)
			}
		})
	}
	if _, err := (clientsSection{languages: []clientLanguage{demoLanguage}}).Render(Inputs{DocsDir: t.TempDir()}); err == nil || !strings.Contains(err.Error(), "LibsDir") {
		t.Errorf("error = %v, want it to name Inputs.LibsDir", err)
	}
}

func TestClientsSection_EscapesSnapshotText(t *testing.T) {
	snapshot := "{\"library\":\"go\",\"package\":\"p\",\"symbols\":[{\"name\":\"A\",\"kind\":\"type\",\"parent\":\"demo\"," +
		"\"signature\":\"type A struct {\\n\\t// ``` closes nothing\\n}\"," +
		"\"doc\":\"A <script>alert(1)</script> | {expr} [link](http://example.com) `tick`.\"}]}"
	in := clientFixture(t, map[string]string{"go": snapshot}, map[string]string{"go": "Intro.\n"})
	page := renderClients(t, in, demoLanguage)["go.md"]

	escaped := "A \\<script\\>alert(1)\\</script\\> \\| \\{expr\\} \\[link\\](http://example.com) \\`tick\\`."
	if n := strings.Count(page, escaped); n != 2 {
		t.Errorf("the comment is escaped %d times, want in the table and under the heading:\n%s", n, page)
	}
	if strings.Contains(page, "<script>") {
		t.Errorf("markup of the comment reached the page:\n%s", page)
	}
	assertInOrder(t, page, "````go\ntype A struct {", "// ``` closes nothing", "}\n````\n")
}

// pageSymbols returns the "### " headings under "## Types and methods".
func pageSymbols(page string) []string {
	_, types, _ := strings.Cut(page, "\n## Types and methods\n")
	types, _, _ = strings.Cut(types, "\n## ")
	var headings []string
	for _, line := range strings.Split(types, "\n") {
		if name, ok := strings.CutPrefix(line, "### "); ok {
			headings = append(headings, strings.ReplaceAll(name, `\`, ""))
		}
	}
	return headings
}

// The committed pages list every public symbol and name no other (D-03).
func TestClientsSection_CommittedPagesMatchTheSnapshots(t *testing.T) {
	for _, l := range liveClientLanguages {
		t.Run(l.Slug, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join(liveLibsDir, l.Dir, "api.json"))
			if err != nil {
				t.Fatal(err)
			}
			var snapshot clientSnapshot
			if err := json.Unmarshal(data, &snapshot); err != nil {
				t.Fatal(err)
			}
			var want []string
			for _, s := range snapshot.Symbols {
				want = append(want, s.key())
			}
			page, err := os.ReadFile(filepath.Join(committedDocsDir, filepath.FromSlash(clientsDir), l.Slug+".md"))
			if err != nil {
				t.Fatalf("read the committed page (run make docs-generate): %v", err)
			}
			if got := pageSymbols(string(page)); len(want) == 0 || !slices.Equal(got, want) {
				t.Errorf("the page names %v, the library has %v (run make docs-generate)", got, want)
			}
		})
	}
}

// committedClientFile reads a committed file of the clients section.
func committedClientFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(committedDocsDir, filepath.FromSlash(clientsDir), name))
	if err != nil {
		t.Fatalf("read the committed page (run make docs-generate): %v", err)
	}
	return string(data)
}

// Every page has the same sections in the same order, and writes each
// signature in a fence of its own language.
func TestClientsSection_CommittedPagesShareTheirShape(t *testing.T) {
	var pages []string
	for _, l := range liveClientLanguages {
		pages = append(pages, l.Slug+":"+l.Fence)
	}
	if got, want := strings.Join(pages, " "), "go:go rust:rust javascript:ts"; got != want {
		t.Fatalf("the live languages are %q, want %q", got, want)
	}
	for _, l := range liveClientLanguages {
		t.Run(l.Slug, func(t *testing.T) {
			page := committedClientFile(t, l.Slug+".md")
			assertInOrder(t, page, "\n## Install\n", "\n## Connect\n", "(/integrations/", "\n## Types and methods\n", "\n## Errors\n", "(/troubleshooting/errors)")
			snapshot, err := loadClientSnapshot(filepath.Join(liveLibsDir, l.Dir, "api.json"))
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range snapshot.Symbols {
				block := "\n### " + EscapeInline(s.key()) + "\n\n" + FencedBlock(l.Fence, s.Signature)
				if !strings.Contains(page, strings.TrimRight(block, "\n")) {
					t.Errorf("%s has no signature in a %s fence below its heading", s.key(), l.Fence)
				}
			}
		})
	}
}

func TestClientsSection_CommittedIndexListsInstallAndGuide(t *testing.T) {
	assertInOrder(t, committedClientFile(t, "index.md"),
		"| [Go](/reference/clients/go) | `go get github.com/stain-win/gaia/libs/go` | [Go guide](/integrations/go) |",
		"| [Rust](/reference/clients/rust) | `cargo add gaia-client` | [Rust guide](/integrations/rust-actix) |",
		"| [JavaScript](/reference/clients/javascript) | `npm install @stain-win/gaia-client` | [JavaScript guide](/integrations/nextjs) |",
	)
}

// The test servers of the released version 0.0.2 do not work, which the pages say.
// The Rust README named methods that the crate no longer has.
func TestClientsSection_CommittedPagesTellWhatDoesNotWork(t *testing.T) {
	for file, warning := range map[string]string{
		"go.md":         "> [!WARNING]\n>\n> In version 0.0.2 a client cannot connect to this server",
		"javascript.md": "> [!WARNING]\n>\n> In version 0.0.2 it is a placeholder",
		"rust.md":       "needs the feature `gaiatest`. Version 0.0.2 does not have it.",
	} {
		if !strings.Contains(committedClientFile(t, file), warning) {
			t.Errorf("%s does not say that the test server needs a later version", file)
		}
	}
	rust := committedClientFile(t, "rust.md")
	for _, gone := range []string{"get_status", "is_unlocked", "get_namespaces"} {
		if strings.Contains(rust, gone) {
			t.Errorf("the Rust page names %s, which the crate does not have", gone)
		}
	}
}

func TestClientsRegistered(t *testing.T) {
	for _, s := range sections() {
		if s.Name() != "clients" {
			continue
		}
		if got := strings.Join(s.Owns(), ","); got != "content/reference/clients" {
			t.Errorf("Owns() = %q", got)
		}
		return
	}
	t.Fatal("the clients section is not registered")
}
