package tui

import (
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
)

// components.go holds the building blocks every screen body is made of: the
// heading, pills, the table, the dialog box and the empty and loading states.
// Screens compose these instead of styling their own, so the whole TUI reads
// as one product.

// The glyph set. Every glyph is a single-cell text character: emoji are not
// used anywhere, because their width differs between terminals and breaks
// alignment. components_test.go enforces both rules.
const (
	glyphMark     = "◆" // brand mark in the header
	glyphOn       = "●" // unlocked, active, info
	glyphHalf     = "◐" // locked
	glyphOff      = "○" // offline, inactive
	glyphCrumb    = "›" // breadcrumb separator
	glyphBar      = "┃" // selection and focus bar
	glyphEdge     = "▌" // left edge of a message banner
	glyphSuccess  = "✓"
	glyphError    = "✕"
	glyphWarning  = "▲"
	glyphEmpty    = "◌" // empty state
	glyphDot      = "·" // separator between hints and between facts
	glyphPage     = "•" // pagination dot
	glyphRule     = "─"
	glyphRuleBold = "━"
	glyphEllipsis = "…"
	glyphSpark    = "✦" // unlock sparkle, bright
	glyphSparkDim = "✧" // unlock sparkle, fading
)

// glyphTurn is the half disc of the locked status at each quarter turn. The
// status pill spins through it while the daemon unlocks.
var glyphTurn = [...]string{glyphHalf, "◓", "◑", "◒"}

// pillKind selects the colour of a pill.
type pillKind int

const (
	pillNeutral pillKind = iota
	pillSuccess
	pillWarning
	pillDanger
	pillInfo
	pillKey
)

// pillColors returns the solid colour and the tinted surface of a pill kind.
func pillColors(kind pillKind) (solid, surface paletteColor) {
	switch kind {
	case pillSuccess:
		return colorSuccess, colorSuccessSurface
	case pillWarning:
		return colorWarning, colorWarningSurface
	case pillDanger:
		return colorDanger, colorDangerSurface
	case pillInfo:
		return colorInfo, colorInfoSurface
	case pillKey:
		return colorKey, colorSurface
	default:
		return colorTextMuted, colorSurface
	}
}

// pill renders a small tinted label: coloured text on the matching surface.
// It is the inline member of the status pill set; solidPill is the loud one.
func pill(text string, kind pillKind) string {
	solid, surface := pillColors(kind)
	return lipgloss.NewStyle().
		Foreground(solid).
		Background(surface).
		Padding(0, 1).
		Render(text)
}

// solidPill renders a filled, bold label for the one status that must not be
// missed: the daemon state in the header.
func solidPill(text string, kind pillKind) string {
	return solidPillStyle(kind).Render(text)
}

// solidPillStyle is the style of a solidPill, for callers that blend its
// colours during an animation.
func solidPillStyle(kind pillKind) lipgloss.Style {
	solid, _ := pillColors(kind)
	fg := colorOnFill
	if kind == pillDanger {
		fg = colorOnDanger
	}
	return lipgloss.NewStyle().
		Foreground(fg).
		Background(solid).
		Bold(true).
		Padding(0, 1)
}

// heading renders the two rows every screen body starts with: the title on
// the left, an optional fact about the screen (a count, the client in view)
// on the right, and a rule whose accented part underlines the title.
func heading(title, meta string, w int) string {
	w = max(w, 1)
	title = truncateCells(title, w)
	tw := lipgloss.Width(title)
	row := headingTitleStyle.Render(title)
	if mw := lipgloss.Width(meta); meta != "" && tw+2+mw <= w {
		row += strings.Repeat(" ", w-tw-mw) + headingMetaStyle.Render(meta)
	}
	rule := headingAccentStyle.Render(strings.Repeat(glyphRuleBold, tw)) +
		headingRuleStyle.Render(strings.Repeat(glyphRule, w-tw))
	return row + "\n" + rule
}

// sectionLabel renders the small upper-case label above a pane or a group of
// fields. A focused label takes the accent colour.
func sectionLabel(text string, focused bool) string {
	if focused {
		return sectionLabelFocusedStyle.Render(strings.ToUpper(text))
	}
	return sectionLabelStyle.Render(strings.ToUpper(text))
}

// emptyState renders the "nothing here" block: what is missing and, in a
// quieter second line, what to do about it.
func emptyState(title, hint string, w int) string {
	w = max(w, 1)
	indent := lipgloss.Width(glyphEmpty) + 1
	lines := []string{
		emptyGlyphStyle.Render(glyphEmpty) + " " + emptyTitleStyle.Render(truncateCells(title, max(w-indent, 1))),
	}
	if hint != "" {
		lines = append(lines, strings.Repeat(" ", indent)+emptyHintStyle.Render(truncateCells(hint, max(w-indent, 1))))
	}
	return strings.Join(lines, "\n")
}

// Loading indicator geometry: a small globe for a loading body and a two-cell
// one that fits in the message bar.
const (
	loadingGlobeCols = 6
	loadingGlobeRows = 3
	spinnerGlobeCols = 2
	spinnerGlobeRows = 1

	// loadingSpin is how far the loading globes turn per animation frame, in
	// degrees: one revolution every three seconds at uiFPS.
	loadingSpin = 4.0
)

var (
	loadingGlobe = sync.OnceValue(func() *globe { return newGlobe(loadingGlobeCols, loadingGlobeRows) })
	spinnerGlobe = sync.OnceValue(func() *globe { return newGlobe(spinnerGlobeCols, spinnerGlobeRows) })
)

// globeLon is the longitude the loading globes face at an animation frame.
// Frame 0 is the resting view the splash ends on, so a still indicator (no
// animation) shows the same globe as the splash.
func globeLon(frame int) float64 {
	return splashFinalLon - loadingSpin*float64(frame)
}

// loadingState renders the "work in progress" block: the small globe, turning
// with the animation frame, beside what is being waited for.
func loadingState(label string, frame, w int) string {
	w = max(w, 1)
	rows := loadingGlobe().render(globeLon(frame), 1)
	gap := "  "
	textW := max(w-loadingGlobeCols-len(gap), 1)
	for i := range rows {
		if i == len(rows)/2 {
			rows[i] += gap + loadingLabelStyle.Render(truncateCells(label, textW))
		}
	}
	return strings.Join(rows, "\n")
}

// ansiSGR matches the colour sequences lipgloss writes.
var ansiSGR = regexp.MustCompile("\x1b\\[[0-9;]*m")

// spinnerCells returns the two cells of the tiny globe used as the busy mark
// in the message bar, without colour: the banner paints them on its own
// background.
func spinnerCells(frame int) string {
	cells := ansiSGR.ReplaceAllString(spinnerGlobe().render(globeLon(frame), 1)[0], "")
	return cells + strings.Repeat(" ", max(spinnerGlobeCols-lipgloss.Width(cells), 0))
}

// tableColumn is one column of a table: its header and its width in cells.
type tableColumn struct {
	title string
	width int
}

// renderTable renders a header row, a rule and the rows. Cells may be styled;
// they are measured by their printed width, cut to the column and padded, so
// columns always line up. Columns are separated by two blank cells.
func renderTable(cols []tableColumn, rows [][]string) string {
	const gap = "  "
	cell := func(s string, w int) string {
		if lipgloss.Width(s) > w {
			s = lipgloss.NewStyle().MaxWidth(w).Render(s)
		}
		return s + strings.Repeat(" ", max(w-lipgloss.Width(s), 0))
	}

	total := 0
	header := make([]string, len(cols))
	for i, c := range cols {
		header[i] = cell(tableHeaderStyle.Render(truncateCells(strings.ToUpper(c.title), c.width)), c.width)
		total += c.width
	}
	total += len(gap) * max(len(cols)-1, 0)

	out := []string{
		strings.Join(header, gap),
		headingRuleStyle.Render(strings.Repeat(glyphRule, total)),
	}
	for _, r := range rows {
		cells := make([]string, len(cols))
		for i, c := range cols {
			v := ""
			if i < len(r) {
				v = r[i]
			}
			cells[i] = cell(v, c.width)
		}
		out = append(out, strings.Join(cells, gap))
	}
	return strings.Join(out, "\n")
}

const (
	// dialogMaxWidth is the widest a dialog box gets.
	dialogMaxWidth = 60

	// dialogChromeRows is the rows a dialog box adds around its content:
	// border and padding, top and bottom.
	dialogChromeRows = 4
)

// dialogInnerWidth is the width available to the content of a dialog drawn in
// a column of w cells: the box border and padding take six cells.
func dialogInnerWidth(w int) int {
	return max(min(w, dialogMaxWidth)-6, 1)
}

// dialog renders the one boxed panel of the TUI, used for questions that
// interrupt a screen: confirmations, in-place edits and choices. A danger
// dialog (something is about to be deleted) takes a red border.
func dialog(title, body string, w int, danger bool) string {
	inner := dialogInnerWidth(w)
	border := colorBorder
	titleStyle := dialogTitleStyle
	if danger {
		border = colorDanger
		titleStyle = dialogDangerTitleStyle
	}
	content := body
	if title != "" {
		content = titleStyle.Render(truncateCells(title, inner)) + "\n\n" + body
	}
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(1, 2).
		Width(inner + 4).
		Render(content)
}

// squareBlock cuts every line of s to w cells and pads it to exactly w, so
// the block can be placed as one rectangle. lipgloss centres each line of a
// ragged block on its own, which pulls footers and error lines out of line
// with the content above them.
func squareBlock(s string, w int) string {
	w = max(w, 1)
	s = lipgloss.NewStyle().MaxWidth(w).Render(s)
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = line + strings.Repeat(" ", max(w-lipgloss.Width(line), 0))
	}
	return strings.Join(lines, "\n")
}

// indentBlock shifts every line of s right by n cells.
func indentBlock(s string, n int) string {
	if n <= 0 {
		return s
	}
	pad := strings.Repeat(" ", n)
	lines := strings.Split(s, "\n")
	for i, line := range lines {
		lines[i] = pad + line
	}
	return strings.Join(lines, "\n")
}

// countLabel renders "1 secret" / "3 secrets": n and the matching noun form.
func countLabel(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + plural
}

// boxBlock makes s exactly w cells wide and h rows tall, cutting what does
// not fit and padding the rest with blanks.
func boxBlock(s string, w, h int) string {
	w, h = max(w, 1), max(h, 1)
	lines := strings.Split(squareBlock(s, w), "\n")
	if len(lines) > h {
		lines = lines[:h]
	}
	for len(lines) < h {
		lines = append(lines, strings.Repeat(" ", w))
	}
	return strings.Join(lines, "\n")
}
