package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View renders the active screen. Every screen except the splash is drawn
// inside the shared frame (see frame.go); screens only supply their body.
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
	return m.renderFrame(spec, spec.body(m))
}

func (m *model) renderPolicyListView() string {
	if len(m.policies) == 0 {
		emptyMsg := policyErrorStyle.Render("No policies found")
		helpMsg := policyDescStyle.Render("Press 'b' to go back")
		return lipgloss.JoinVertical(lipgloss.Center, emptyMsg, helpMsg)
	}

	countMsg := policySuccessStyle.Render(fmt.Sprintf("%d policies loaded — press enter to view", len(m.policies)))
	return lipgloss.JoinVertical(lipgloss.Center, m.policyListView.View(), countMsg)
}

func (m *model) renderClientSelectorView() string {
	if len(m.clients) == 0 {
		emptyMsg := policyErrorStyle.Render("No clients found")
		helpMsg := policyDescStyle.Render("Press 'b' to go back")
		return lipgloss.JoinVertical(lipgloss.Center, emptyMsg, helpMsg)
	}

	if m.clientSelectorForm != nil {
		return lipgloss.JoinVertical(lipgloss.Center, m.clientSelectorForm.View())
	}

	return policyDescStyle.Render("Loading...")
}

func (m *model) renderClientListView() string {
	if len(m.registeredClients) == 0 {
		emptyMsg := policyErrorStyle.Render("No registered clients found")
		helpMsg := policyDescStyle.Render("Press 'b' to go back")
		return lipgloss.JoinVertical(lipgloss.Center, emptyMsg, helpMsg)
	}

	var rows []string
	headerStyle := lipgloss.NewStyle().Bold(true).Foreground(colorKey)
	header := fmt.Sprintf("%-24s  %-12s  %s",
		headerStyle.Render("NAME"),
		headerStyle.Render("STATUS"),
		headerStyle.Render("CREATED"),
	)
	rows = append(rows, header)
	rows = append(rows, strings.Repeat("─", 60))

	rowStyle := lipgloss.NewStyle().Foreground(colorText)
	for _, c := range m.registeredClients {
		created := c.timeCreated
		if len(created) > 19 {
			created = created[:19] // trim to YYYY-MM-DDTHH:MM:SS
		}
		rows = append(rows, rowStyle.Render(fmt.Sprintf("%-24s  %-12s  %s", c.name, c.status, created)))
	}

	countMsg := policySuccessStyle.Render(fmt.Sprintf("%d client(s) registered", len(m.registeredClients)))
	table := strings.Join(rows, "\n")
	return lipgloss.JoinVertical(lipgloss.Left, table, "", countMsg)
}

func (m *model) renderExportOptionsView() string {
	if m.selectedPolicy == nil {
		return "Loading policy..."
	}

	boxStyle := contentBoxStyle.
		Width(50).
		Align(lipgloss.Center)

	title := titleStyle.Render(fmt.Sprintf("Export Policy: %s", m.selectedPolicy.policy.ClientName))

	optionStyle := lipgloss.NewStyle().
		Foreground(colorKey).
		Padding(0, 2)

	options := []string{
		"",
		optionStyle.Render("[j] Export as JSON"),
		optionStyle.Render("[y] Export as YAML"),
		"",
	}

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		title,
		strings.Join(options, "\n"),
	)

	return boxStyle.Render(content)
}
