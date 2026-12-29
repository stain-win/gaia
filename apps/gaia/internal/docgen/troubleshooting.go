package docgen

import (
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/stain-win/gaia/apps/gaia/daemon"
	"github.com/stain-win/gaia/apps/gaia/internal/errorcatalog"
)

// troubleshootingDir is the directory the troubleshooting section owns,
// relative to DocsDir. It is served at /troubleshooting; each check page is
// served at /troubleshooting/<check-id> (D-08), the URL `gaia doctor` prints.
const troubleshootingDir = "content/troubleshooting"

// checkIDPattern is the shape of a doctor check id: dotted, lowercase. It keeps
// an id usable as a file name and a URL segment with no further escaping.
var checkIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*(\.[a-z][a-z0-9_-]*)*$`)

func init() {
	Register(troubleshootingSection{catalog: daemon.CheckCatalog, check: errorcatalog.CheckSources})
}

// troubleshootingSection renders the pages `remediation.docs_url` points at,
// from the doctor check registry (D-07), and the error table from the error
// catalog. catalog is daemon.CheckCatalog; it is a field so a test can render a
// synthetic registry.
//
// check holds the error table against the sources of the repository before the
// table is rendered, so `make docs-check-drift` fails on an error without a row
// and on a row whose message is gone (D-13). The registered section has it; a
// test of the pages alone leaves it out.
type troubleshootingSection struct {
	catalog func() []daemon.CheckInfo
	check   func(root string, entries []errorcatalog.Entry) error
}

func (troubleshootingSection) Name() string { return "troubleshooting" }
func (troubleshootingSection) Owns() []string {
	return []string{troubleshootingDir, errorsJSONFile}
}

func (s troubleshootingSection) Render(in Inputs) ([]File, error) {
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

	entries, err := errorcatalog.Load()
	if err != nil {
		return nil, err
	}
	if s.check != nil {
		if in.ProtoDir == "" {
			return nil, errors.New("Inputs.ProtoDir is required: the error table is checked against the sources around it")
		}
		// The proto directory sits at the root of the repository.
		if err := s.check(filepath.Join(in.ProtoDir, ".."), entries); err != nil {
			return nil, err
		}
	}
	table, err := renderErrorsPage(entries)
	if err != nil {
		return nil, err
	}
	data, err := renderErrorsJSON(entries)
	if err != nil {
		return nil, err
	}
	return append(files,
		File{Path: errorsPageFile, Content: []byte(table)},
		File{Path: errorsJSONFile, Content: data},
		File{Path: troubleshootingDir + "/_meta.js", Content: []byte(renderTroubleshootingMeta(checks))},
	), nil
}

// renderTroubleshootingMeta renders the folder's sidebar order: the overview,
// the error table, then the checks in registry order. Without it the site
// orders by address and the table is lost among the checks. A check id holds no
// quote (checkIDPattern), so it needs no escaping.
func renderTroubleshootingMeta(checks []daemon.CheckInfo) string {
	entries := []string{"  index: 'Overview'", "  errors: '" + errorsTitle + "'"}
	for _, c := range checks {
		entries = append(entries, "  '"+c.ID+"': '"+c.ID+"'")
	}
	return "export default {\n" + strings.Join(entries, ",\n") + "\n}\n"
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
		// "index" and "errors" are pages of this folder already.
		if !checkIDPattern.MatchString(c.ID) || c.ID == "index" || c.ID == "errors" {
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
		if err := validateProcedures(c); err != nil {
			return err
		}
	}
	return nil
}

// validateProcedures rejects a procedure with no title or text, a step with no
// text, and a command that spans lines. A procedure may have no steps.
func validateProcedures(c daemon.CheckInfo) error {
	for _, p := range c.Procedures {
		if strings.TrimSpace(p.Title) == "" || strings.TrimSpace(p.When) == "" {
			return fmt.Errorf("check %q has a procedure without a title or a condition", c.ID)
		}
		for _, step := range p.Steps {
			if strings.TrimSpace(step.Text) == "" || strings.ContainsAny(step.Command, "\r\n") {
				return fmt.Errorf("check %q: procedure %q has a step with no text or a multi-line command", c.ID, p.Title)
			}
		}
	}
	return nil
}

// procedureText escapes procedure prose for markdown, keeping each `backtick
// span` as a code span.
func procedureText(s string) string {
	parts := strings.Split(s, "`")
	// An unpaired backtick is prose: every backtick is escaped.
	if len(parts)%2 == 0 {
		return EscapeInline(s)
	}
	for i, part := range parts {
		if i%2 == 1 {
			parts[i] = CodeSpan(part)
		} else {
			parts[i] = EscapeInline(part)
		}
	}
	return strings.Join(parts, "")
}

// referenceLink links the generated CLI reference page of the gaia command that
// command runs: the words before its first flag or placeholder. It returns ""
// for a command that does not run gaia.
func referenceLink(command string) string {
	fields := strings.Fields(command)
	if len(fields) < 2 || fields[0] != "gaia" {
		return ""
	}
	words := []string{}
	for _, f := range fields[1:] {
		if strings.HasPrefix(f, "-") || strings.HasPrefix(f, "<") {
			break
		}
		words = append(words, f)
	}
	if len(words) == 0 {
		return ""
	}
	return "[" + CodeSpan("gaia "+strings.Join(words, " ")) + "](/reference/cli/" + strings.Join(words, "-") + ")"
}

// renderProcedure writes one procedure: a heading, when it applies and a
// numbered list of steps, each command in its own fenced block.
func renderProcedure(b *strings.Builder, p daemon.Procedure) {
	b.WriteString("## " + procedureText(p.Title) + "\n\n")
	b.WriteString(procedureText(p.When) + "\n\n")
	for i, step := range p.Steps {
		marker := fmt.Sprintf("%d. ", i+1)
		indent := strings.Repeat(" ", len(marker))
		b.WriteString(marker + procedureText(step.Text) + "\n\n")
		if step.Command == "" {
			continue
		}
		for _, line := range strings.SplitAfter(FencedBlock("sh", step.Command), "\n") {
			if line != "" {
				b.WriteString(indent + line)
			}
		}
		b.WriteString("\n")
		if link := referenceLink(step.Command); link != "" {
			b.WriteString(indent + "Reference: " + link + ".\n\n")
		}
	}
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
	b.WriteString("## Find an error message\n\n")
	b.WriteString("Paste the message into search, or look it up in [Error messages](/troubleshooting/errors).\n\n")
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

	for _, p := range c.Procedures {
		renderProcedure(&b, p)
	}

	b.WriteString("## Machine-readable result\n\n")
	b.WriteString("Run " + CodeSpan("gaia doctor --json") + " and branch on the " + CodeSpan("id") + " and " + CodeSpan("status") +
		" of the result whose id is " + CodeSpan(c.ID) + ". " +
		"The fix command is " + CodeSpan("remediation.command") + ". " +
		"The field " + CodeSpan("remediation.docs_url") + " points at this page, whose path is " + CodeSpan("/troubleshooting/"+c.ID) + ".\n\n")
	b.WriteString("See [`gaia doctor`](/reference/cli/doctor) for the full output shape and every flag.\n")
	return b.String(), nil
}
