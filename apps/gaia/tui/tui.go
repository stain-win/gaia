// Package tui provides the interactive terminal user interface for Gaia.
// It uses Bubble Tea to create a full-screen TUI for managing secrets, clients,
// and interacting with the Gaia daemon.
package tui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stain-win/gaia/apps/gaia/config"
)

// Run initializes and runs the TUI application. configPath is the config file
// cfg was loaded from, or "" for the platform default; the Settings screen reads
// and edits that file.
func Run(cfg *config.Config, configPath string) error {
	m := initialModel(cfg)
	m.configPath = configPath
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
