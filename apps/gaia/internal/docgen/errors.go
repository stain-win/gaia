package docgen

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/stain-win/gaia/apps/gaia/internal/errorcatalog"
)

// The error table and the data the site's search box matches pasted text
// against. Both are written by the troubleshooting section, which owns the
// folder the table lives in.
const (
	errorsPageFile = troubleshootingDir + "/errors.md"
	errorsJSONFile = "generated/errors.json"

	errorsTitle = "Error messages"
	// The page's description and its one sentence of introduction.
	errorsSummary = "Gaia's error messages, each with its cause and its fix."
)

// surfaceOrder is the order of the table: the programs before the libraries.
var surfaceOrder = []string{"cli", "doctor", "daemon", "go", "rust", "js"}

// sortedEntries is a copy of entries, ordered by the first surface of each and
// then by id.
func sortedEntries(entries []errorcatalog.Entry) []errorcatalog.Entry {
	first := func(e errorcatalog.Entry) int {
		if len(e.Surfaces) == 0 {
			return len(surfaceOrder)
		}
		return slices.Index(surfaceOrder, e.Surfaces[0])
	}
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, func(a, b errorcatalog.Entry) int {
		return cmp.Or(cmp.Compare(first(a), first(b)), cmp.Compare(a.ID, b.ID))
	})
	return sorted
}

// renderErrorsPage renders /troubleshooting/errors: one table with a row per
// entry. The message cell ends with a link to the row itself; the site build
// turns that link's target into the row's id (scripts/lib/row-anchors.mjs).
func renderErrorsPage(entries []errorcatalog.Entry) (string, error) {
	fm, err := Frontmatter(errorsTitle, errorsSummary)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(fm)
	b.WriteString("\n# " + errorsTitle + "\n\n" + errorsSummary + "\n\n")
	b.WriteString("## All errors\n\n")
	b.WriteString(TableRow("Message", "Printed by", "Cause", "Fix"))
	b.WriteString(TableRow("---", "---", "---", "---"))
	for _, e := range sortedEntries(entries) {
		fix := strings.Join(e.Fix, " ")
		if e.Docs != "" {
			fix += " [More about this](" + e.Docs + ")."
		}
		b.WriteString(TableRow(
			CodeSpanCell(e.Message)+" ["+e.ID+"](#"+e.ID+")",
			strings.Join(e.Surfaces, ", "),
			markdownCell(e.Cause),
			markdownCell(fix),
		))
	}
	return b.String(), nil
}

// markdownCell is hand-written markdown used as a table cell. Unlike
// EscapeInline it keeps code spans and links; only a "|", which would end the
// cell, is escaped.
func markdownCell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

// renderErrorsJSON renders the part of each entry the search box needs.
func renderErrorsJSON(entries []errorcatalog.Entry) ([]byte, error) {
	type row struct {
		ID       string   `json:"id"`
		Surfaces []string `json:"surfaces"`
		Message  string   `json:"message"`
		Cause    string   `json:"cause"`
	}
	rows := make([]row, 0, len(entries))
	for _, e := range sortedEntries(entries) {
		rows = append(rows, row{e.ID, e.Surfaces, e.Message, e.Cause})
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	if err := enc.Encode(rows); err != nil {
		return nil, fmt.Errorf("encode errors.json: %w", err)
	}
	return buf.Bytes(), nil
}
