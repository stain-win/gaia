package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// updateMainMenu handles all updates for the main menu screen.
func (m *model) updateMainMenu(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "enter" {
		selected := m.mainMenu.SelectedItem().(menuItem)
		switch selected.title {
		case "Unlock Gaia":
			m.unlockFormModel = newUnlockFormModel()
			m.activeScreen = unlockScreen
			m.clearStatus()
			return m, m.unlockFormModel.Init()
		case "Manage Data", "Manage Data (Locked)", "Manage Data (Offline)":
			if isDaemonLocked(m.daemonStatus) {
				m.setWarning("Cannot access data - Gaia is locked. Please unlock first.")
				return m, nil
			}
			if isOffline(m.daemonStatus) {
				m.setWarning("Cannot access data - Daemon is not running. Please start the daemon.")
				return m, nil
			}
			m.activeScreen = dataManagement
		case "Manage Access":
			m.activeScreen = accessManagement
		case "Quit":
			m.quitting = true
			return m, tea.Quit
		}
	}
	m.mainMenu, cmd = m.mainMenu.Update(msg)
	return m, cmd
}

// rebuildMainMenu rebuilds the main menu items based on the daemon state.
func (m *model) rebuildMainMenu() {
	// Common menu items that appear in all states
	accessItem := menuItem{"Manage Access", "Manage certificates and authorization policies"}
	quitItem := menuItem{"Quit", "Exit the Gaia application (q)"}

	var items []list.Item

	switch {
	case isDaemonLocked(m.daemonStatus):
		// When locked, show Unlock Gaia first
		items = []list.Item{
			menuItem{"Unlock Gaia", "Unlock the daemon to access secrets"},
			menuItem{"Manage Data (Locked)", "⚠️ Requires unlock - Add, view, or delete secret records"},
			accessItem,
			quitItem,
		}
	case isOffline(m.daemonStatus):
		// When offline/stopped/starting, show a disabled menu
		items = []list.Item{
			menuItem{"Manage Data (Offline)", "⚠️ Daemon not running - Cannot access secret records"},
			accessItem,
			quitItem,
		}
	default:
		// When unlocked or any other state, show a normal menu
		items = []list.Item{
			menuItem{"Manage Data", "Add, view, or delete secret records"},
			accessItem,
			quitItem,
		}
	}

	m.mainMenu.SetItems(items)
}

// updateUnlockScreen handles updates for the unlock screen.
func (m *model) updateUnlockScreen(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case BackMsg:
		m.activeScreen = mainMenu
		m.clearStatus()
		return m, nil
	case UnlockMsg:
		m.setInfo("Unlocking Gaia...")
		return m, unlockDaemonCmd(m.config, msg.Passphrase)
	case unlockResultMsg:
		if msg.err != nil {
			m.setError(fmt.Sprintf("Error unlocking: %v", msg.err))
			m.unlockFormModel = newUnlockFormModel()
			return m, m.unlockFormModel.Init()
		}
		if !msg.success {
			m.setError("Unlock failed: Invalid passphrase")
			m.unlockFormModel = newUnlockFormModel()
			return m, m.unlockFormModel.Init()
		}
		m.setSuccess("Gaia unlocked successfully!")
		m.activeScreen = mainMenu
		// Trigger a status check to update the daemon status
		return m, checkStatusCmd(m.config)
	}

	updatedModel, cmd := m.unlockFormModel.Update(msg)
	m.unlockFormModel = updatedModel.(*unlockFormModel)
	return m, cmd
}
