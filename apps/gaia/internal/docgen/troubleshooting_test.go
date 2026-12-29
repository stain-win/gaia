package docgen

import (
	"sort"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/cmd"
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
	if got := strings.Join(s.Owns(), ","); got != "content/troubleshooting,generated/errors.json" {
		t.Errorf("Owns = %q, want content/troubleshooting,generated/errors.json", got)
	}
}

// TestTroubleshootingPages_FollowTheCatalog proves one page per catalog entry
// plus the index and the error table's three files: an extra check yields an extra page, a removed one removes it.
func TestTroubleshootingPages_FollowTheCatalog(t *testing.T) {
	cat := troubleshootingCatalog()

	got := sortedKeys(renderTroubleshootingFiles(t, cat))
	want := []string{
		"content/troubleshooting/_meta.js",
		"content/troubleshooting/alpha.ready.md",
		"content/troubleshooting/beta.valid.md",
		"content/troubleshooting/errors.md",
		"content/troubleshooting/gamma.open.md",
		"content/troubleshooting/index.md",
		"generated/errors.json",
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
		"content/troubleshooting/_meta.js",
		"content/troubleshooting/cert.permissions.md",
		"content/troubleshooting/cert.valid.md",
		"content/troubleshooting/daemon.reachable.md",
		"content/troubleshooting/database.unlocked.md",
		"content/troubleshooting/errors.md",
		"content/troubleshooting/index.md",
		"content/troubleshooting/policy.access.md",
		"generated/errors.json",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("pages =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	for p, page := range pages {
		// Only the check pages name their own address.
		if strings.HasSuffix(p, "/index.md") || strings.HasSuffix(p, "/errors.md") || !strings.HasSuffix(p, ".md") {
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

func procedureCatalog() []daemon.CheckInfo {
	catalog := troubleshootingCatalog()
	catalog[1].Procedures = []daemon.Procedure{{
		Title: "The <thing> is lost",
		When:  "When `beta --force` does not {help}.",
		Steps: []daemon.ProcedureStep{
			{Text: "Revoke the old one.", Command: "gaia clients revoke <client-name>"},
			{Text: "Run beta.", Command: "beta run"},
			{Text: "Restart it."},
		},
	}}
	return catalog
}

func TestTroubleshootingProcedure(t *testing.T) {
	const name = "content/troubleshooting/beta.valid.md"
	plain := renderTroubleshootingFiles(t, troubleshootingCatalog())[name]
	page := renderTroubleshootingFiles(t, procedureCatalog())[name]

	want := "## The \\<thing\\> is lost\n\n" +
		"When `beta --force` does not \\{help\\}.\n\n" +
		"1. Revoke the old one.\n\n" +
		"   ```sh\n   gaia clients revoke <client-name>\n   ```\n\n" +
		"   Reference: [`gaia clients revoke`](/reference/cli/clients-revoke).\n\n" +
		"2. Run beta.\n\n" +
		"   ```sh\n   beta run\n   ```\n\n" +
		"3. Restart it.\n\n"

	// The procedure is inserted after the fix commands; nothing else changes.
	before, after, found := strings.Cut(plain, "## Machine-readable result")
	if !found {
		t.Fatalf("page has no result section:\n%s", plain)
	}
	if expected := before + want + "## Machine-readable result" + after; page != expected {
		t.Errorf("page =\n%s\nwant\n%s", page, expected)
	}
}

func TestTroubleshootingRejectsBadProcedure(t *testing.T) {
	step := []daemon.ProcedureStep{{Text: "Do it."}}
	rows := []struct {
		name string
		p    daemon.Procedure
	}{
		{"empty title", daemon.Procedure{When: "When.", Steps: step}},
		{"empty condition", daemon.Procedure{Title: "T", Steps: step}},
		{"empty step text", daemon.Procedure{Title: "T", When: "When.", Steps: []daemon.ProcedureStep{{Command: "x"}}}},
		{"multi-line command", daemon.Procedure{Title: "T", When: "When.", Steps: []daemon.ProcedureStep{{Text: "Do.", Command: "x\ny"}}}},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			catalog := []daemon.CheckInfo{{ID: "a.b", Summary: "Checks.", RemediationTemplates: []string{"x"}, Procedures: []daemon.Procedure{row.p}}}
			s := troubleshootingSection{catalog: func() []daemon.CheckInfo { return catalog }}
			_, err := s.Render(Inputs{})
			if err == nil || !strings.Contains(err.Error(), "procedure") {
				t.Errorf("err = %v, want a rejected procedure", err)
			}
		})
	}
}

// TestTroubleshootingSteplessProcedure: a procedure with no steps of its own is
// a heading and its text, with no list.
func TestTroubleshootingSteplessProcedure(t *testing.T) {
	catalog := troubleshootingCatalog()
	catalog[1].Procedures = []daemon.Procedure{{Title: "The client is gone", When: "Follow `beta` above."}}
	s := troubleshootingSection{catalog: func() []daemon.CheckInfo { return catalog }}
	files, err := s.Render(Inputs{})
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	want := "## The client is gone\n\nFollow `beta` above.\n\n## Machine-readable result"
	for _, f := range files {
		if f.Path == "content/troubleshooting/beta.valid.md" {
			if !strings.Contains(string(f.Content), want) {
				t.Errorf("page =\n%s\nwant it to hold\n%s", f.Content, want)
			}
			return
		}
	}
	t.Fatal("no beta.valid page")
}

// TestProcedureCommandsAreReal checks every command of every live procedure
// against the Cobra tree: the path, its flags and its argument count.
func TestProcedureCommandsAreReal(t *testing.T) {
	commands := 0
	for _, check := range daemon.CheckCatalog() {
		for _, procedure := range check.Procedures {
			for _, step := range procedure.Steps {
				if step.Command == "" {
					continue
				}
				commands++
				fields := strings.Fields(step.Command)
				if fields[0] != "gaia" {
					t.Errorf("%q does not run gaia", step.Command)
					continue
				}
				found, rest, err := cmd.RootCommand().Find(fields[1:])
				if err != nil || !found.Runnable() || !found.HasParent() {
					t.Errorf("%q is not a runnable command: %v", step.Command, err)
					continue
				}
				var args []string
				for i := 0; i < len(rest); i++ {
					if !strings.HasPrefix(rest[i], "-") {
						args = append(args, rest[i])
						continue
					}
					name := strings.TrimLeft(rest[i], "-")
					flag := found.Flags().Lookup(name)
					if len(name) == 1 {
						flag = found.Flags().ShorthandLookup(name)
					}
					if flag == nil {
						t.Errorf("%q: unknown flag %s", step.Command, rest[i])
					} else if flag.Value.Type() != "bool" {
						i++
					}
				}
				if err := found.ValidateArgs(args); err != nil {
					t.Errorf("%q: %v", step.Command, err)
				}
			}
		}
	}
	if commands == 0 {
		t.Fatal("no procedure command was checked")
	}
}
