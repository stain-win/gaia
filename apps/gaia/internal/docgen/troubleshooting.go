package docgen

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/stain-win/gaia/apps/gaia/daemon"
)

// troubleshootingDir is the directory the troubleshooting section owns,
// relative to DocsDir. It is served at /troubleshooting; each check page is
// served at /troubleshooting/<check-id> (D-08), the URL `gaia doctor` prints.
const troubleshootingDir = "content/troubleshooting"

// checkIDPattern is the shape of a doctor check id: dotted, lowercase. It keeps
// an id usable as a file name and a URL segment with no further escaping.
var checkIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*(\.[a-z][a-z0-9_-]*)*$`)

func init() { Register(troubleshootingSection{catalog: daemon.CheckCatalog}) }

// troubleshootingSection renders the pages `remediation.docs_url` points at,
// from the doctor check registry (D-07). catalog is daemon.CheckCatalog; it is
// a field so a test can render a synthetic registry.
type troubleshootingSection struct {
	catalog func() []daemon.CheckInfo
}

func (troubleshootingSection) Name() string   { return "troubleshooting" }
func (troubleshootingSection) Owns() []string { return []string{troubleshootingDir} }

func (s troubleshootingSection) Render(Inputs) ([]File, error) {
	catalog := s.catalog
	if catalog == nil {
		catalog = daemon.CheckCatalog
	}
	checks := catalog()
	if err := validateCatalog(checks); err != nil {
		return nil, err
	}

	index, err := renderTroubleshootingIndex(checks)
	if err != nil {
		return nil, err
	}
	files := []File{{Path: troubleshootingDir + "/index.md", Content: []byte(index)}}
	for _, c := range checks {
		page, err := renderCheckPage(c)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: troubleshootingDir + "/" + c.ID + ".md", Content: []byte(page)})
	}
	return files, nil
}

// validateCatalog rejects a registry the pages cannot be built from: no
// checks, an id that is not a safe file name, a duplicate id, a summary that is
// empty or spans lines, or a check with no remediation template.
func validateCatalog(checks []daemon.CheckInfo) error {
	if len(checks) == 0 {
		return errors.New("the doctor registry has no checks")
	}
	seen := map[string]bool{}
	for _, c := range checks {
		if !checkIDPattern.MatchString(c.ID) || c.ID == "index" {
			return fmt.Errorf("check id %q is not a dotted lowercase id usable as a page name", c.ID)
		}
		if seen[c.ID] {
			return fmt.Errorf("duplicate check id %q", c.ID)
		}
		seen[c.ID] = true
		if strings.TrimSpace(c.Summary) == "" || strings.ContainsAny(c.Summary, "\r\n") {
			return fmt.Errorf("check %q needs a one-line summary", c.ID)
		}
		if len(c.RemediationTemplates) == 0 {
			return fmt.Errorf("check %q has no remediation template", c.ID)
		}
		for _, tmpl := range c.RemediationTemplates {
			if strings.TrimSpace(tmpl) == "" || strings.ContainsAny(tmpl, "\r\n") {
				return fmt.Errorf("check %q has a blank or multi-line remediation template", c.ID)
			}
		}
	}
	return nil
}

// renderTroubleshootingIndex renders /troubleshooting: how to run the checks
// and a table of every check in registry order.
func renderTroubleshootingIndex(checks []daemon.CheckInfo) (string, error) {
	fm, err := Frontmatter("Troubleshooting",
		"What each gaia doctor check verifies, and the command that fixes it when it fails.")
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(fm)
	b.WriteString("\n# Troubleshooting\n\n")
	b.WriteString("`gaia doctor` runs a fixed set of checks against this machine and reports each one as `pass`, `fail` or `skipped`. " +
		"A failing check carries a fix command and a link to its page below. " +
		"The pages are generated from the same list the binary runs, so each lists exactly the fixes `gaia doctor` can print.\n\n")
	b.WriteString("## Run the checks\n\n")
	b.WriteString("Print a readable report:\n\n")
	b.WriteString(FencedBlock("sh", "gaia doctor"))
	b.WriteString("\nPrint the same result as JSON, for a script or an agent:\n\n")
	b.WriteString(FencedBlock("sh", "gaia doctor --json"))
	b.WriteString("\nSee [`gaia doctor`](/reference/cli/doctor) for every flag.\n\n")
	b.WriteString("## Checks\n\n")
	b.WriteString(TableRow("Check", "What it verifies"))
	b.WriteString(TableRow("---", "---"))
	for _, c := range checks {
		b.WriteString(TableRow("["+CodeSpanCell(c.ID)+"](/troubleshooting/"+c.ID+")", EscapeInline(c.Summary)))
	}
	return b.String(), nil
}

// renderCheckPage renders /troubleshooting/<id>: what the check verifies, the
// fix templates it can print, and the fields a script branches on.
func renderCheckPage(c daemon.CheckInfo) (string, error) {
	fm, err := Frontmatter(c.ID, c.Summary)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(fm)
	b.WriteString("\n# " + c.ID + "\n\n")
	b.WriteString(EscapeInline(c.Summary) + "\n\n")

	b.WriteString("## What this check verifies\n\n")
	b.WriteString("`gaia doctor` runs the check " + CodeSpan(c.ID) + " and reports it as exactly one of `pass`, `fail` or `skipped`. " +
		"A `skipped` result carries the reason the check could not run, and is never a pass. " +
		"Only a `fail` can carry a fix command.\n\n")

	b.WriteString("## Fix\n\n")
	b.WriteString("When this check fails, `gaia doctor` can print one of these commands as `remediation.command`:\n\n")
	for i, tmpl := range c.RemediationTemplates {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(FencedBlock("sh", tmpl))
	}
	b.WriteString("\n`gaia doctor` prints the exact command for your setup in `remediation.command`. " +
		"Replace each angle-bracket placeholder with your own value before you run a command from this page. " +
		"A failing result with no command to print has no `remediation` field; its `message` field says what went wrong.\n\n")

	b.WriteString("## Machine-readable result\n\n")
	b.WriteString("Run " + CodeSpan("gaia doctor --json") + " and branch on the " + CodeSpan("id") + " and " + CodeSpan("status") +
		" of the result whose id is " + CodeSpan(c.ID) + ". " +
		"The fix command is " + CodeSpan("remediation.command") + ". " +
		"The field " + CodeSpan("remediation.docs_url") + " points at this page, whose path is " + CodeSpan("/troubleshooting/"+c.ID) + ".\n\n")
	b.WriteString("See [`gaia doctor`](/reference/cli/doctor) for the full output shape and every flag.\n")
	return b.String(), nil
}
