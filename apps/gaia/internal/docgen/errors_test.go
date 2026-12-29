package docgen

import (
	"encoding/json"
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
	want := "---\ntitle: \"Error messages\"\ndescription: \"Every Gaia error message with its cause and its fix.\"\n---\n" +
		"\n# Error messages\n\nEvery Gaia error message with its cause and its fix.\n\n## All errors\n\n" +
		"| Message | Printed by | Cause | Fix |\n" +
		"| --- | --- | --- | --- |\n" +
		"| `daemon is locked` [daemon-locked](#daemon-locked) | daemon | The daemon has no key. | Run `gaia unlock`. Run the command again. |\n" +
		"| `want a\\|b for <name>` [cli-pipe](#cli-pipe) | cli, go | One \\| two. | Pick one. [More about this](/troubleshooting/cert.valid). |\n"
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
	if len(got[1]) != 4 || got[1]["id"] != "cli-pipe" || got[1]["message"] != "want a|b for <name>" || got[1]["cause"] != "One | two." {
		t.Errorf("object = %v, want id, surfaces, message and cause, as written", got[1])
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
