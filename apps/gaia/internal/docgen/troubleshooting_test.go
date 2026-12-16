package docgen

import (
	"sort"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/daemon"
)

// troubleshootingCatalog is a synthetic registry: three checks, one template
// each except the second, plus text the renderer must keep inert.
func troubleshootingCatalog() []daemon.CheckInfo {
	return []daemon.CheckInfo{
		{ID: "alpha.ready", Summary: "Checks that alpha is ready.", RemediationTemplates: []string{"alpha start"}},
		{ID: "beta.valid", Summary: "Checks a <b>beta</b> {value} | more.", RemediationTemplates: []string{
			"beta register <name> -o <certs-dir>",
			"beta register <name> -o <certs-dir> --force",
		}},
		{ID: "gamma.open", Summary: "Checks that gamma is open.", RemediationTemplates: []string{"chmod 600 <key-file>"}},
	}
}

func renderTroubleshootingFiles(t *testing.T, catalog []daemon.CheckInfo) map[string]string {
	t.Helper()
	s := troubleshootingSection{catalog: func() []daemon.CheckInfo { return catalog }}
	files, err := s.Render(Inputs{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	out := map[string]string{}
	for _, f := range files {
		out[f.Path] = string(f.Content)
	}
	return out
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func TestTroubleshootingSection_Owns(t *testing.T) {
	s := troubleshootingSection{}
	if s.Name() != "troubleshooting" {
		t.Errorf("Name = %q, want troubleshooting", s.Name())
	}
	if got := strings.Join(s.Owns(), ","); got != "content/troubleshooting" {
		t.Errorf("Owns = %q, want content/troubleshooting", got)
	}
}

// TestTroubleshootingPages_FollowTheCatalog proves one page per catalog entry
// plus the index: an extra check yields an extra page, a removed one removes it.
func TestTroubleshootingPages_FollowTheCatalog(t *testing.T) {
	cat := troubleshootingCatalog()

	got := sortedKeys(renderTroubleshootingFiles(t, cat))
	want := []string{
		"content/troubleshooting/alpha.ready.md",
		"content/troubleshooting/beta.valid.md",
		"content/troubleshooting/gamma.open.md",
		"content/troubleshooting/index.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("pages =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}

	extra := append(append([]daemon.CheckInfo{}, cat...), daemon.CheckInfo{
		ID: "delta.extra", Summary: "Checks delta.", RemediationTemplates: []string{"delta fix"},
	})
	if _, ok := renderTroubleshootingFiles(t, extra)["content/troubleshooting/delta.extra.md"]; !ok {
		t.Error("an added check did not gain a page")
	}

	fewer := renderTroubleshootingFiles(t, cat[:2])
	if _, ok := fewer["content/troubleshooting/gamma.open.md"]; ok {
		t.Error("a removed check kept its page")
	}
	if strings.Contains(fewer["content/troubleshooting/index.md"], "gamma.open") {
		t.Error("a removed check is still listed on the index")
	}
}

func TestTroubleshootingIndex(t *testing.T) {
	idx := renderTroubleshootingFiles(t, troubleshootingCatalog())["content/troubleshooting/index.md"]

	for _, want := range []string{
		"title: \"Troubleshooting\"",
		"description: \"",
		"# Troubleshooting",
		"gaia doctor",
		"gaia doctor --json",
		"[`alpha.ready`](/troubleshooting/alpha.ready)",
		"[`beta.valid`](/troubleshooting/beta.valid)",
		"[`gamma.open`](/troubleshooting/gamma.open)",
		"Checks that alpha is ready.",
	} {
		if !strings.Contains(idx, want) {
			t.Errorf("index lacks %q:\n%s", want, idx)
		}
	}
	// Registry order, not alphabetical-by-accident: the order of the catalog.
	a, b, g := strings.Index(idx, "alpha.ready"), strings.Index(idx, "beta.valid"), strings.Index(idx, "gamma.open")
	if !(a < b && b < g) {
		t.Errorf("index rows are not in catalog order (positions %d %d %d)", a, b, g)
	}
	if !strings.Contains(idx, "```sh\ngaia doctor\n```") || !strings.Contains(idx, "```sh\ngaia doctor --json\n```") {
		t.Errorf("the doctor commands are not in fenced sh blocks:\n%s", idx)
	}
}

func TestTroubleshootingCheckPage(t *testing.T) {
	pages := renderTroubleshootingFiles(t, troubleshootingCatalog())
	page := pages["content/troubleshooting/beta.valid.md"]

	for _, want := range []string{
		"title: \"beta.valid\"",
		"# beta.valid",
		"## What this check verifies",
		"## Fix",
		"## Machine-readable result",
		"```sh\nbeta register <name> -o <certs-dir>\n```",
		"```sh\nbeta register <name> -o <certs-dir> --force\n```",
		"`remediation.command`",
		"`remediation.docs_url`",
		"`/troubleshooting/beta.valid`",
		"`gaia doctor --json`",
		"(/reference/cli/doctor)",
		"placeholder",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %q:\n%s", want, page)
		}
	}
	// The summary is source text: in the body its markup is escaped, never raw
	// (the frontmatter is YAML, not rendered).
	_, body, found := strings.Cut(strings.TrimPrefix(page, "---\n"), "\n---\n")
	if !found {
		t.Fatalf("page has no frontmatter:\n%s", page)
	}
	if strings.Contains(body, "<b>") || strings.Contains(body, "{value}") {
		t.Errorf("summary markup reached the page body unescaped:\n%s", body)
	}
	if !strings.Contains(body, `\<b\>beta\</b\> \{value\} \| more.`) {
		t.Errorf("summary is not escaped inline:\n%s", body)
	}
	// The page must not name a host: the host is a build-time value (D-03).
	if strings.Contains(page, "http://") || strings.Contains(page, "https://") {
		t.Errorf("page names a host:\n%s", page)
	}
}

func TestTroubleshootingRejectsBadCatalog(t *testing.T) {
	good := daemon.CheckInfo{ID: "ok.check", Summary: "Checks ok.", RemediationTemplates: []string{"fix"}}
	rows := []struct {
		name string
		cat  []daemon.CheckInfo
		want string
	}{
		{"empty catalog", nil, "no checks"},
		{"empty summary", []daemon.CheckInfo{{ID: "a.b", RemediationTemplates: []string{"x"}}}, "summary"},
		{"multi-line summary", []daemon.CheckInfo{{ID: "a.b", Summary: "one\ntwo", RemediationTemplates: []string{"x"}}}, "summary"},
		{"no templates", []daemon.CheckInfo{{ID: "a.b", Summary: "Checks.", RemediationTemplates: nil}}, "template"},
		{"blank template", []daemon.CheckInfo{{ID: "a.b", Summary: "Checks.", RemediationTemplates: []string{"  "}}}, "template"},
		{"path in id", []daemon.CheckInfo{{ID: "../x", Summary: "Checks.", RemediationTemplates: []string{"x"}}}, "id"},
		{"slash in id", []daemon.CheckInfo{{ID: "a/b", Summary: "Checks.", RemediationTemplates: []string{"x"}}}, "id"},
		{"uppercase id", []daemon.CheckInfo{{ID: "Daemon.Reachable", Summary: "Checks.", RemediationTemplates: []string{"x"}}}, "id"},
		{"index as id", []daemon.CheckInfo{{ID: "index", Summary: "Checks.", RemediationTemplates: []string{"x"}}}, "id"},
		{"duplicate id", []daemon.CheckInfo{good, good}, "duplicate"},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			s := troubleshootingSection{catalog: func() []daemon.CheckInfo { return row.cat }}
			_, err := s.Render(Inputs{})
			if err == nil {
				t.Fatal("expected an error")
			}
			if !strings.Contains(strings.ToLower(err.Error()), row.want) {
				t.Errorf("error %q does not mention %q", err, row.want)
			}
		})
	}
}

// TestTroubleshootingLiveCatalog renders the real doctor registry: the five
// locked ids, each with a page, plus the index.
func TestTroubleshootingLiveCatalog(t *testing.T) {
	pages := renderTroubleshootingFiles(t, daemon.CheckCatalog())
	got := sortedKeys(pages)
	want := []string{
		"content/troubleshooting/cert.permissions.md",
		"content/troubleshooting/cert.valid.md",
		"content/troubleshooting/daemon.reachable.md",
		"content/troubleshooting/database.unlocked.md",
		"content/troubleshooting/index.md",
		"content/troubleshooting/policy.access.md",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("pages =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for p, page := range pages {
		if strings.HasSuffix(p, "/index.md") {
			continue
		}
		id := strings.TrimSuffix(strings.TrimPrefix(p, "content/troubleshooting/"), ".md")
		if !strings.Contains(page, "`/troubleshooting/"+id+"`") {
			t.Errorf("%s does not name its own docs_url path", p)
		}
		if !strings.Contains(page, "(/reference/cli/doctor)") {
			t.Errorf("%s does not link the doctor reference", p)
		}
	}
}
