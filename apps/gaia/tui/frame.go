package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

// Frame geometry. The frame is, top to bottom: header, breadcrumb, body,
// message rows (1 to maxMessageLines), help bar.
const (
	minFrameWidth   = 30
	minFrameHeight  = 8
	contentMaxWidth = 76
	maxMessageLines = 3

	// frameChromeRows is header + breadcrumb + help; message rows come on top.
	frameChromeRows = 3

	// markGlyph is the one-cell brand mark shown in the header and compact splash.
	markGlyph = "◆"
)

// bodySize returns the space available to a screen body, reserving one row
// for the message bar. Both values are at least 1.
func (m *model) bodySize() (w, h int) {
	return max(m.width, 1), max(m.height-frameChromeRows-1, 1)
}

// policySubModelReserve is the number of rows the policy list and detail
// helpers subtract from the height they are given (renderPolicyList and
// policyDetailModel.setSize both reserve it for the old screen chrome).
const policySubModelReserve = 10

// policyViewSize returns the size to hand to renderPolicyList and
// policyDetailModel.setSize so the view fills the body area (one row is left
// for the policy count line). Floors keep their internal subtractions
// non-negative.
func (m *model) policyViewSize() (w, h int) {
	bodyW, bodyH := m.bodySize()
	return max(bodyW, 5), max(bodyH-1, 1) + policySubModelReserve
}

// resizeSubModels sizes every sub-model from the available body area.
func (m *model) resizeSubModels() {
	bodyW, bodyH := m.bodySize()

	menuW := max(min(bodyW-4, contentMaxWidth), 1)
	for _, l := range []*list.Model{
		&m.mainMenu, &m.dataMenu, &m.accessMenu, &m.certMenu, &m.policyMenu,
	} {
		l.SetSize(menuW, min(len(l.Items())*3+6, bodyH))
	}

	if m.inspector != nil {
		m.inspector.SetSize(max(bodyW, 15), max(bodyH, 4))
	}
	if len(m.policyListView.Items()) > 0 {
		m.policyListView.SetSize(max(bodyW-4, 1), max(bodyH-1, 1))
	}
	if m.selectedPolicy != nil {
		m.selectedPolicy.setSize(m.policyViewSize())
	}
}

// statusBadge renders the daemon status badge. The mapping from status to
// text is what the admin relies on to know whether Gaia is locked.
func statusBadge(status string) string {
	switch status {
	case DaemonStatusUnlocked:
		return statusBadgeUnlocked.Render("● UNLOCKED")
	case DaemonStatusLocked:
		return statusBadgeLocked.Render("◐ LOCKED")
	case DaemonStatusOffline, DaemonStatusStopped, DaemonStatusStarting:
		return statusBadgeOffline.Render("○ OFFLINE")
	default:
		return statusBadgeOffline.Render("○ UNKNOWN")
	}
}

// renderHeader renders the one-row header: mark, wordmark and version on the
// left, status badge on the right. When narrow it drops the version first,
// then the word; the badge always stays.
func (m *model) renderHeader(w int) string {
	badge := statusBadge(m.daemonStatus)
	pad := headerBarStyle.Render(" ")
	mark := markStyle.Render(markGlyph)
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
	row := left + headerBarStyle.Render(strings.Repeat(" ", fill)) + badge + pad
	return lipgloss.NewStyle().MaxWidth(w).Render(row)
}

// renderBreadcrumbRow renders the breadcrumb path on a single row. When the
// path does not fit, the leading segments are replaced by an ellipsis.
func renderBreadcrumbRow(spec screenSpec, w int) string {
	sep := breadcrumbSepStyle.Render(" › ")
	build := func(segs []string, ellipsis bool) string {
		parts := make([]string, 0, len(segs)+1)
		if ellipsis {
			parts = append(parts, breadcrumbSegmentStyle.Render("…"))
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

// renderMessageRows renders the message bar. It always occupies at least one
// row so the layout does not jump, and at most maxMessageLines.
func (m *model) renderMessageRows(w int) string {
	if m.statusMessage == "" {
		return lipgloss.NewStyle().Width(w).Render("")
	}

	var banner lipgloss.Style
	var label string
	switch m.statusMessageType {
	case msgError:
		banner = errorBannerStyle
		label = "✕ ERROR "
	case msgSuccess:
		banner = successBannerStyle
		label = "✓ "
	case msgWarning:
		banner = warningBannerStyle
		label = "⚠ WARNING "
	default:
		banner = infoBannerStyle
	}
	return banner.Width(w).MaxWidth(w).MaxHeight(maxMessageLines).Render(label + m.statusMessage)
}

// renderHelpRow renders the key hints on a single row, dropping trailing
// entries until the row fits (the first entry is always kept).
func renderHelpRow(spec screenSpec, w int) string {
	sep := helpSepStyle.Render(" · ")
	build := func(n int) string {
		parts := make([]string, 0, n)
		for _, e := range spec.help[:n] {
			parts = append(parts, helpKeyStyle.Render(e.key)+helpDescStyle.Render(" "+e.desc))
		}
		return strings.Join(parts, sep)
	}

	n := len(spec.help)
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

// renderFrame stacks header, breadcrumb, body, message rows and help bar. The
// result is exactly m.height rows and no row is wider than m.width.
func (m *model) renderFrame(spec screenSpec, body string) string {
	w := m.width
	header := m.renderHeader(w)
	crumb := renderBreadcrumbRow(spec, w)
	msgRows := m.renderMessageRows(w)
	help := renderHelpRow(spec, w)

	bodyH := max(m.height-frameChromeRows-lipgloss.Height(msgRows), 1)

	var placed string
	if spec.fill {
		placed = lipgloss.Place(w, bodyH, lipgloss.Left, lipgloss.Top, body)
	} else {
		hpos, vpos := lipgloss.Center, lipgloss.Center
		if lipgloss.Width(body) >= w {
			hpos = lipgloss.Left
		}
		if lipgloss.Height(body) >= bodyH {
			vpos = lipgloss.Top
		}
		placed = lipgloss.Place(w, bodyH, hpos, vpos, body)
	}
	placed = fitBlock(placed, w, bodyH)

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
