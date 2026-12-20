package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/lipgloss"
)

// View renders the active screen. Every screen except the splash is drawn
// inside the shared frame (see frame.go); screens only supply their content.
func (m *model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	// Splash screen: full-screen animation, no chrome
	if m.activeScreen == splashScreen && m.splash != nil {
		m.splash.width = m.width
		m.splash.height = m.height
		return m.splash.View()
	}

	if m.tooSmall() {
		return m.renderTooSmall()
	}

	spec, ok := screenSpecs[m.activeScreen]
	if !ok {
		spec = unknownScreenSpec(m.activeScreen)
	}
	return m.renderFrame(spec)
}

// policyListDelegate returns the row shape of the policy list for h rows.
func policyListDelegate(h int) itemDelegate {
	d := itemDelegate{focused: true, desc: true, gap: true, bar: true}
	if h < 8 {
		d.gap = false
	}
	return d
}

// filterNote says which filter a list is showing, or "" when it shows
// everything. The list hides its filter row once the filter is applied, so
// this is what tells the admin the list is narrowed.
func filterNote(l *list.Model) string {
	if l.FilterState() != list.FilterApplied {
		return ""
	}
	return pill("filter: "+l.FilterValue(), pillKey) + " " +
		emptyHintStyle.Render(fmt.Sprintf("%d shown %s esc clears", len(l.VisibleItems()), glyphDot))
}

// renderPolicyListView renders the list of every stored policy.
func (m *model) renderPolicyListView(w, _ int) string {
	if len(m.policies) == 0 {
		return emptyState("No policies yet", "Create one from Policies "+glyphCrumb+" Create New Policy", w)
	}
	view := m.policyListView.View()
	if note := filterNote(&m.policyListView); note != "" {
		// The note takes the list's last row, which is blank or pagination.
		lines := strings.Split(view, "\n")
		lines[len(lines)-1] = strings.Repeat(" ", itemGutter) + note
		view = strings.Join(lines, "\n")
	}
	return view
}

// renderClientSelectorView renders the client choice that precedes a policy
// operation.
func (m *model) renderClientSelectorView(w, _ int) string {
	if m.clientSelectorForm != nil {
		return m.clientSelectorForm.View()
	}
	if !m.busy && len(m.clients) == 0 {
		return emptyState("No clients registered", "Register one from Certificates "+glyphCrumb+" Register Client", w)
	}
	return loadingState("Loading", m.anim.frame, w)
}

// clientStatusPill renders a client's registration status. A client whose
// status the daemon did not report gets a quiet dash, not a made-up state.
func clientStatusPill(status string) string {
	switch strings.ToLower(status) {
	case "active":
		return pill(glyphOn+" "+status, pillSuccess)
	case "revoked":
		return pill(glyphError+" "+status, pillDanger)
	case "":
		return emptyHintStyle.Render(glyphDot)
	default:
		return pill(glyphOff+" "+status, pillNeutral)
	}
}

// formatCreated shortens an RFC 3339 timestamp to "2006-01-02 15:04" in UTC.
// A value in another format is shown as it is.
func formatCreated(v string) string {
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return v
	}
	return t.UTC().Format("2006-01-02 15:04")
}

// renderClientListView renders the table of registered clients.
func (m *model) renderClientListView(w, h int) string {
	if len(m.registeredClients) == 0 {
		return emptyState("No clients registered", "Register one from Certificates "+glyphCrumb+" Register Client", w)
	}

	// ListClients does not report the status yet. The column appears as soon
	// as one client carries one, so the table never shows a column of blanks.
	withStatus := false
	for _, c := range m.registeredClients {
		withStatus = withStatus || c.status != ""
	}

	const statusW, createdW = 12, 16
	nameW := w - createdW - 2
	if withStatus {
		nameW -= statusW + 2
	}
	nameW = max(min(nameW, 32), 8)

	cols := []tableColumn{{"Name", nameW}}
	if withStatus {
		cols = append(cols, tableColumn{"Status", statusW})
	}
	cols = append(cols, tableColumn{"Created (UTC)", createdW})

	rows := make([][]string, 0, len(m.registeredClients))
	for _, c := range m.registeredClients {
		row := []string{detailValueStyle.Render(truncateCells(c.name, nameW))}
		if withStatus {
			row = append(row, clientStatusPill(c.status))
		}
		rows = append(rows, append(row, detailKeyStyle.Render(formatCreated(c.timeCreated))))
	}
	// The header and its rule take two rows; say so when rows are cut.
	if room := h - 2; len(rows) > room && room >= 2 {
		hidden := len(rows) - (room - 1)
		rows = append(rows[:room-1], []string{emptyHintStyle.Render(fmt.Sprintf("%s %d more", glyphEllipsis, hidden))})
	}
	return renderTable(cols, rows)
}

// renderExportOptionsView renders the dialog that asks for the export format.
func (m *model) renderExportOptionsView(w, _ int) string {
	if m.selectedPolicy == nil {
		return loadingState("Loading policy", m.anim.frame, w)
	}

	option := func(key, label string) string {
		return optionKeyStyle.Render(key) + "  " + detailValueStyle.Render(label)
	}
	body := lipgloss.JoinVertical(lipgloss.Left,
		option("j", "Export as JSON"),
		option("y", "Export as YAML"),
		"",
		emptyHintStyle.Render("The file is written to the current directory."),
	)
	return dialog("Export policy for "+m.selectedPolicy.policy.ClientName, body, w, false)
}
