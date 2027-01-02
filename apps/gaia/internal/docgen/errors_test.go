package docgen

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/internal/errorcatalog"
)

func errorEntries() []errorcatalog.Entry {
	return []errorcatalog.Entry{
		{
			ID:       "daemon-locked",
			Surfaces: []string{"daemon"},
			Message:  "daemon is locked",
			Cause:    "The daemon has no key.",
			Fix:      []string{"Run `gaia unlock`.", "Run the command again."},
		},
		{
			ID:       "cli-pipe",
			Surfaces: []string{"cli", "go"},
			Message:  "want a|b for <name>",
			Cause:    "One | two.",
			Fix:      []string{"Pick one."},
			Docs:     "/troubleshooting/cert.valid",
		},
	}
}

func TestRenderErrorsPage(t *testing.T) {
	page, err := renderErrorsPage(errorEntries())
	if err != nil {
		t.Fatalf("renderErrorsPage: %v", err)
	}
	want := "---\ntitle: \"Error messages\"\ndescription: \"Gaia's error messages, each with its cause and its fix.\"\n---\n" +
		"\n# Error messages\n\nGaia's error messages, each with its cause and its fix.\n\n## All errors\n\n" +
		"| Message | Printed by | Cause | Fix |\n" +
		"| --- | --- | --- | --- |\n" +
		"| `want a\\|b for <name>` [cli-pipe](#cli-pipe) | cli, go | One \\| two. | Pick one. [More about this](/troubleshooting/cert.valid). |\n" +
		"| `daemon is locked` [daemon-locked](#daemon-locked) | daemon | The daemon has no key. | Run `gaia unlock`. Run the command again. |\n"
	if page != want {
		t.Errorf("page =\n%s\nwant\n%s", page, want)
	}
}

func TestRenderErrorsJSON(t *testing.T) {
	data, err := renderErrorsJSON(errorEntries())
	if err != nil {
		t.Fatalf("renderErrorsJSON: %v", err)
	}
	var got []map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("not a JSON array of objects: %v\n%s", err, data)
	}
	if len(got) != 2 {
		t.Fatalf("got %d objects, want 2", len(got))
	}
	if len(got[0]) != 4 || got[0]["id"] != "cli-pipe" || got[0]["message"] != "want a|b for <name>" || got[0]["cause"] != "One | two." {
		t.Errorf("object = %v, want id, surfaces, message and cause, as written", got[0])
	}
	if !strings.Contains(string(data), "<name>") {
		t.Errorf("a placeholder is not readable in the committed file:\n%s", data)
	}
}

// The section that owns content/troubleshooting renders the table, its data and
// the folder's page order.
func TestTroubleshootingSection_RendersTheErrorTable(t *testing.T) {
	files := renderTroubleshootingFiles(t, troubleshootingCatalog())

	if page := files["content/troubleshooting/errors.md"]; !strings.Contains(page, "[daemon-locked](#daemon-locked)") {
		t.Errorf("errors.md lacks the self-link of the row:\n%s", page)
	}
	if data := files["generated/errors.json"]; !strings.Contains(data, `"id": "daemon-locked"`) {
		t.Errorf("errors.json lacks the entry:\n%s", data)
	}
	wantMeta := "export default {\n" +
		"  index: 'Overview',\n" +
		"  errors: 'Error messages',\n" +
		"  'alpha.ready': 'alpha.ready',\n" +
		"  'beta.valid': 'beta.valid',\n" +
		"  'gamma.open': 'gamma.open'\n" +
		"}\n"
	if meta := files["content/troubleshooting/_meta.js"]; meta != wantMeta {
		t.Errorf("_meta.js =\n%s\nwant\n%s", meta, wantMeta)
	}

	index := files["content/troubleshooting/index.md"]
	find := strings.Index(index, "## Find an error message\n\nPaste the message into search, or look it up in [Error messages](/troubleshooting/errors).\n")
	run := strings.Index(index, "## Run the checks")
	if find < 0 || find > run {
		t.Errorf("the index does not open with the section that finds a message:\n%s", index)
	}
}

// Rows are ordered by the first of their surfaces in the order cli, doctor,
// daemon, go, rust, js, and then by id, in the page and in its data.
func TestRenderErrors_SortsBySurfaceThenID(t *testing.T) {
	entries := []errorcatalog.Entry{}
	for _, row := range [][2]string{
		{"js-a", "js"}, {"rust-a", "rust"}, {"go-a", "go"}, {"b-daemon", "daemon"},
		{"a-daemon", "daemon"}, {"doctor-a", "doctor"}, {"z-both", "cli"},
	} {
		entries = append(entries, errorcatalog.Entry{ID: row[0], Surfaces: []string{row[1]}, Message: row[0], Cause: "A cause.", Fix: []string{"Fix it."}})
	}
	// A second surface does not move a row.
	entries[6].Surfaces = []string{"cli", "js"}
	given := slices.Clone(entries)
	want := []string{"z-both", "doctor-a", "a-daemon", "b-daemon", "go-a", "rust-a", "js-a"}

	page, err := renderErrorsPage(entries)
	if err != nil {
		t.Fatalf("renderErrorsPage: %v", err)
	}
	var inPage []string
	for _, m := range regexp.MustCompile(`\]\(#([a-z0-9-]+)\)`).FindAllStringSubmatch(page, -1) {
		inPage = append(inPage, m[1])
	}
	if !slices.Equal(inPage, want) {
		t.Errorf("rows of the page = %v, want %v", inPage, want)
	}

	data, err := renderErrorsJSON(entries)
	if err != nil {
		t.Fatalf("renderErrorsJSON: %v", err)
	}
	var got []struct{ ID string }
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatalf("errors.json: %v", err)
	}
	var inData []string
	for _, r := range got {
		inData = append(inData, r.ID)
	}
	if !slices.Equal(inData, want) {
		t.Errorf("objects of the data = %v, want %v", inData, want)
	}
	if !slices.EqualFunc(entries, given, func(a, b errorcatalog.Entry) bool { return a.ID == b.ID }) {
		t.Error("rendering reordered the caller's entries")
	}
}

func TestRenderErrors_KeepsSpecialCharacters(t *testing.T) {
	message := "a `b` | <name> \u2014 é"
	entries := []errorcatalog.Entry{{ID: "x", Surfaces: []string{"cli"}, Message: message, Cause: "A cause.", Fix: []string{"Fix it."}}}

	page, err := renderErrorsPage(entries)
	if err != nil {
		t.Fatalf("renderErrorsPage: %v", err)
	}
	if want := "| ``a `b` \\| <name> \u2014 é`` [x](#x) |"; !strings.Contains(page, want) {
		t.Errorf("page lacks %s:\n%s", want, page)
	}
	data, err := renderErrorsJSON(entries)
	if err != nil {
		t.Fatalf("renderErrorsJSON: %v", err)
	}
	if !strings.Contains(string(data), "\"message\": \""+message+"\"") {
		t.Errorf("errors.json does not hold the message as written:\n%s", data)
	}
}

// The section that is registered, not one made by a test, holds the table
// against the sources next to the proto directory, so `make docs-check-drift`
// fails on an error that has no row (D-13).
func TestTroubleshootingSection_ChecksTheTableAgainstTheSources(t *testing.T) {
	all := sections()
	i := slices.IndexFunc(all, func(s Section) bool { return s.Name() == "troubleshooting" })
	if i < 0 {
		t.Fatal("there is no troubleshooting section")
	}

	root := t.TempDir()
	for _, dir := range []string{"apps/gaia/internal/errors", "apps/gaia/internal/grpcclient", "apps/gaia/config", "apps/gaia/daemon", "apps/gaia/cmd", "libs/go", "libs/rust/src", "libs/js/src"} {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	source := "package errors\n\nimport \"errors\"\n\nvar ErrNew = errors.New(\"a failure without a row\")\n"
	if err := os.WriteFile(filepath.Join(root, "apps/gaia/internal/errors/errors.go"), []byte(source), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := all[i].Render(Inputs{ProtoDir: filepath.Join(root, "proto")})
	if err == nil || !strings.Contains(err.Error(), "a failure without a row") {
		t.Errorf("Render = %v, want an error that names the message without a row", err)
	}
	if _, err := all[i].Render(Inputs{}); err == nil || !strings.Contains(err.Error(), "ProtoDir") {
		t.Errorf("Render without ProtoDir = %v, want an error that names ProtoDir", err)
	}
}
