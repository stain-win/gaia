package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// Frame geometry. The frame is, top to bottom: header, breadcrumb, body,
// message rows, help bar. The body is a column: blank rows, the screen
// heading, then the screen's content. Every screen uses the same column, so
// headings, lists and form fields start at the same place on every screen.
const (
	minFrameWidth   = 30
	minFrameHeight  = 8
	contentMaxWidth = 76

	// frameChromeRows is header + breadcrumb + help; message rows come on top.
	frameChromeRows = 3

	// minMessageCap is the least number of rows the message bar may grow to.
	minMessageCap = 3

	// bannerPrefix is the width of what precedes the text of a message: the
	// edge, a space, the two-cell glyph slot and a space.
	bannerPrefix = 5
)

// layout is the geometry of the body for the current terminal size and
// message. It is the spacing scale of the TUI: screens never choose margins.
type layout struct {
	bodyH    int // rows between the breadcrumb and the message bar
	left     int // blank cells left of the column
	top      int // blank rows above the heading
	headRows int // rows the heading takes, including the blank row under it
	colW     int // width of the column: heading and content
	contentH int // rows left for the content
}

// layoutFor computes the body geometry. A fill screen (the record inspector)
// gets the whole width; every other screen gets a centred column of at most
// contentMaxWidth cells.
func (m *model) layoutFor(fill bool) layout {
	w := max(m.width, 1)
	margin := 2
	if w < 44 {
		margin = 1
	}
	colW := max(w-2*margin, 1)
	if !fill {
		colW = min(colW, contentMaxWidth)
	}

	lay := layout{
		bodyH:    max(m.height-frameChromeRows-m.messageRows(), 1),
		colW:     colW,
		left:     (w - colW) / 2,
		headRows: 3,
	}
	switch {
	case lay.bodyH >= 30:
		lay.top = 2
	case lay.bodyH >= 14:
		lay.top = 1
	}
	if lay.bodyH < 9 {
		// Too short for the rule and the blank row: the title alone.
		lay.headRows = 1
	}
	lay.contentH = max(lay.bodyH-lay.top-lay.headRows, 1)
	return lay
}

// policyViewSize returns the size of the content area of the policy list and
// policy detail screens.
func (m *model) policyViewSize() (w, h int) {
	lay := m.layoutFor(false)
	return lay.colW, lay.contentH
}

// menus returns the navigation menus by the screen that shows them.
func (m *model) menus() map[screen]*list.Model {
	return map[screen]*list.Model{
		mainMenu:         &m.mainMenu,
		dataManagement:   &m.dataMenu,
		accessManagement: &m.accessMenu,
		certManagement:   &m.certMenu,
		policyManagement: &m.policyMenu,
	}
}

// resizeSubModels fits every sub-model into the body. It runs after every
// message, so a sub-model created or changed by a handler (a new form, a
// rebuilt menu, a list that entered filter mode) is always laid out for the
// current terminal and the current height of the message bar.
func (m *model) resizeSubModels() {
	col, fill := m.layoutFor(false), m.layoutFor(true)

	if m.menuShapes == nil {
		m.menuShapes = make(map[screen]itemDelegate)
	}
	for s, l := range m.menus() {
		m.menuShapes[s] = fitMenu(l, col.colW, col.contentH)
	}

	if m.inspector != nil {
		m.inspector.SetSize(fill.colW, fill.contentH)
	}
	if len(m.policyListView.Items()) > 0 {
		fitItemList(&m.policyListView, policyListDelegate(col.contentH), col.colW, col.contentH)
	}
	if m.selectedPolicy != nil {
		m.selectedPolicy.setSize(col.colW, col.contentH)
	}

	if m.settings != nil {
		m.settings.setSize(col.colW, col.contentH)
	}

	// A form's error rows are indented by the gutter after huh wraps them,
	// so the form is always at least that much narrower than the column.
	formW := max(min(col.colW-itemGutter, formWidth), 1)
	fitForm(m.certForm, formW, col.contentH)
	fitForm(m.clientSelectorForm, formW, col.contentH)
	if m.addRecordFormModel != nil {
		fitForm(m.addRecordFormModel.form, formW, col.contentH)
	}
	if m.registerClientFormModel != nil {
		fitForm(m.registerClientFormModel.form, formW, col.contentH)
	}
	if m.unlockFormModel != nil {
		fitForm(m.unlockFormModel.form, formW, col.contentH)
	}
	if m.policyEditorModel != nil {
		fitForm(m.policyEditorModel.form, formW, max(col.contentH-m.policyEditorModel.guideRows(), 3))
	}
	if m.policyDeleteModel != nil {
		fitForm(m.policyDeleteModel.form, dialogInnerWidth(col.colW), max(col.contentH-dialogChromeRows, 1))
	}
}

// fitForm tells a form how much room it has. huh sizes a form from the window
// size message: the width becomes the field width, and the height caps the
// form, which then scrolls to keep the focused field in view. A nil form is
// ignored.
func fitForm(f *huh.Form, w, h int) {
	if f == nil {
		return
	}
	// The command huh returns here only re-evaluates dynamic field
	// properties, which no form in this TUI uses.
	_, _ = f.Update(tea.WindowSizeMsg{Width: max(w, 1), Height: max(h, 1)})
}

// renderHeader renders the one-row header: mark, wordmark and version on the
// left, status pill on the right. When narrow it drops the version first,
// then the word; the pill always stays.
func (m *model) renderHeader(w int) string {
	badge := m.statusPill()
	pad := headerBarStyle.Render(" ")
	mark := markStyle.Render(glyphMark)
	word := wordmarkStyle.Render("gaia")
	ver := versionStyle.Render(displayVersion())
	gap := headerBarStyle.Render("  ")
	space := headerBarStyle.Render(" ")

	candidates := []string{
		pad + mark + space + word + gap + ver,
		pad + mark + space + word,
		pad + mark,
	}
	left := candidates[len(candidates)-1]
	for _, c := range candidates {
		if lipgloss.Width(c)+lipgloss.Width(badge)+lipgloss.Width(pad) <= w {
			left = c
			break
		}
	}

	fill := max(w-lipgloss.Width(left)-lipgloss.Width(badge)-lipgloss.Width(pad), 0)
	spacer := headerBarStyle.Render(strings.Repeat(" ", fill))
	if fill >= 2 {
		// The two cells beside the pill are where the unlock spark plays.
		spacer = headerBarStyle.Render(strings.Repeat(" ", fill-2)) + m.sparkle()
	}
	row := left + spacer + badge + pad
	return lipgloss.NewStyle().MaxWidth(w).Render(row)
}

// renderBreadcrumbRow renders the breadcrumb path on a single row. When the
// path does not fit, the leading segments are replaced by an ellipsis.
func renderBreadcrumbRow(spec screenSpec, w int) string {
	sep := breadcrumbSepStyle.Render(" " + glyphCrumb + " ")
	build := func(segs []string, ellipsis bool) string {
		parts := make([]string, 0, len(segs)+1)
		if ellipsis {
			parts = append(parts, breadcrumbSegmentStyle.Render(glyphEllipsis))
		}
		for i, s := range segs {
			if i == len(segs)-1 {
				parts = append(parts, breadcrumbActiveStyle.Render(s))
			} else {
				parts = append(parts, breadcrumbSegmentStyle.Render(s))
			}
		}
		return strings.Join(parts, sep)
	}

	segs := spec.crumbs
	ellipsis := false
	crumb := build(segs, ellipsis)
	// breadcrumbBarStyle pads one cell on each side.
	for lipgloss.Width(crumb)+2 > w && len(segs) > 1 {
		segs = segs[1:]
		ellipsis = true
		crumb = build(segs, ellipsis)
	}
	return breadcrumbBarStyle.Width(w).MaxWidth(w).MaxHeight(1).Render(crumb)
}

// messageCap is the most rows the message bar may take: half of what the
// frame leaves for the body, and never fewer than minMessageCap. A long
// message (the existing-CA refusal names a directory and two commands) is
// shown whole on any terminal of ordinary size.
func (m *model) messageCap() int {
	return max(minMessageCap, (m.height-frameChromeRows)/2)
}

// messageRows is the number of rows the message bar takes right now.
func (m *model) messageRows() int {
	return lipgloss.Height(m.renderMessageRows(max(m.width, 1)))
}

// renderMessageRows renders the message bar. It always occupies at least one
// row so the layout does not jump, and at most messageCap rows; when a message
// is longer than that the last row says how much is hidden.
//
// The banner is an edge and a glyph in the colour of the message type, then
// the text on a tint of that colour. Wrapped rows align under the text. A line
// of the message that starts with two spaces is a command to copy and is drawn
// bold.
func (m *model) renderMessageRows(w int) string {
	if m.statusMessage == "" {
		return lipgloss.NewStyle().Width(w).Render("")
	}

	glyph, solid, surface := bannerLook(m.statusMessageType)
	bg := m.bannerSurface(solid, surface)
	textW := max(w-bannerPrefix-1, 1)
	text := lipgloss.NewStyle().Foreground(colorText).Background(bg)
	accent := lipgloss.NewStyle().Foreground(solid).Background(bg).Bold(true)
	plain := lipgloss.NewStyle().Background(bg)

	var rows []string
	for _, line := range strings.Split(strings.TrimRight(m.statusMessage, "\n"), "\n") {
		style := text
		if strings.HasPrefix(line, "  ") {
			style = style.Bold(true)
		}
		rows = append(rows, strings.Split(style.Width(textW).Render(line), "\n")...)
	}
	if limit := m.messageCap(); len(rows) > limit {
		hidden := len(rows) - (limit - 1)
		note := fmt.Sprintf("%s %d more lines: enlarge the terminal to read the whole message", glyphEllipsis, hidden)
		rows = append(rows[:limit-1], text.Italic(true).Width(textW).Render(truncateCells(note, textW)))
	}

	slot := accent.Render(glyph) + plain.Render(" ")
	if m.busy {
		slot = accent.Foreground(colorBrandAlt).Render(spinnerCells(m.anim.frame))
	}
	edge := accent.Render(glyphEdge)
	first := edge + plain.Render(" ") + slot + plain.Render(" ")
	rest := edge + plain.Render(strings.Repeat(" ", bannerPrefix-1))

	out := make([]string, len(rows))
	for i, row := range rows {
		prefix := rest
		if i == 0 {
			prefix = first
		}
		out[i] = prefix + row + plain.Render(" ")
	}
	return lipgloss.NewStyle().MaxWidth(w).Render(strings.Join(out, "\n"))
}

// renderHelpRow renders the key hints on a single row, dropping trailing
// entries until the row fits (the first entry is always kept).
func renderHelpRow(entries []helpEntry, w int) string {
	sep := helpSepStyle.Render(" " + glyphDot + " ")
	build := func(n int) string {
		parts := make([]string, 0, n)
		for _, e := range entries[:n] {
			parts = append(parts, helpKeyStyle.Render(e.key)+helpDescStyle.Render(" "+e.desc))
		}
		return strings.Join(parts, sep)
	}

	n := len(entries)
	row := build(n)
	// helpBarStyle pads one cell on each side.
	for lipgloss.Width(row)+2 > w && n > 1 {
		n--
		row = build(n)
	}
	return helpBarStyle.Width(w).MaxWidth(w).MaxHeight(1).Render(row)
}

// fitBlock clamps s to at most w columns and exactly h rows, padding with
// blank rows when s is shorter.
func fitBlock(s string, w, h int) string {
	w, h = max(w, 1), max(h, 1)
	s = lipgloss.NewStyle().MaxWidth(w).MaxHeight(h).Render(s)
	if rows := lipgloss.Height(s); rows < h {
		s += strings.Repeat("\n", h-rows)
	}
	return s
}

// renderHeading renders the heading of a screen for the given layout.
func (m *model) renderHeading(spec screenSpec, lay layout) string {
	meta := ""
	if spec.meta != nil {
		meta = spec.meta(m)
	}
	head := heading(spec.title, meta, lay.colW)
	if lay.headRows == 1 {
		return strings.SplitN(head, "\n", 2)[0] + "\n"
	}
	return head + "\n\n"
}

// renderFrame stacks header, breadcrumb, body, message rows and help bar. The
// result is exactly m.height rows and no row is wider than m.width.
func (m *model) renderFrame(spec screenSpec) string {
	w := m.width
	lay := m.layoutFor(spec.fill)
	header := m.renderHeader(w)
	crumb := renderBreadcrumbRow(spec, w)
	msgRows := m.renderMessageRows(w)
	help := renderHelpRow(spec.helpFor(m), w)

	// The body is squared before it is placed, so every row of it (a form's
	// error line as much as its fields) keeps the column's left edge.
	body := m.renderHeading(spec, lay) + spec.body(m, lay.colW, lay.contentH)
	body = squareBlock(body, lay.colW)
	body = indentBlock(body, max(lay.left+m.shakeOffset(), 0))
	body = strings.Repeat("\n", lay.top) + body
	placed := fitBlock(body, w, lay.bodyH)

	return lipgloss.JoinVertical(lipgloss.Left, header, crumb, placed, msgRows, help)
}

// renderTooSmall is shown instead of a clipped frame on tiny terminals.
func (m *model) renderTooSmall() string {
	w, h := max(m.width, 1), max(m.height, 1)
	text := "Terminal too small — resize to at least 30x8"
	if lipgloss.Width(text) > w {
		text = "too small"
	}
	return fitBlock(lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, text), w, h)
}

// tooSmall reports whether the terminal is below the minimum frame size.
func (m *model) tooSmall() bool {
	return m.width < minFrameWidth || m.height < minFrameHeight
}
