package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
)

// updateDataManagement handles updates for the data management screen.
func (m *model) updateDataManagement(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.KeyMsg:
		if key.Matches(msg, keys.Back) {
			m.activeScreen = mainMenu
			return m, nil
		}
		if key.Matches(msg, keys.Enter) {
			selected := m.dataMenu.SelectedItem().(menuItem)
			switch selected.title {
			case "Add New Record":
				// Check if the daemon is locked or offline
				if isDaemonLocked(m.daemonStatus) {
					m.setWarning("Cannot add records - Gaia is locked. Please unlock first.")
					m.activeScreen = mainMenu
					return m, nil
				}
				if isOffline(m.daemonStatus) {
					m.setWarning("Cannot add records - Daemon is not running. Please start the daemon.")
					m.activeScreen = mainMenu
					return m, nil
				}
				m.setBusy("Loading clients...")
				// Fire the command to fetch the list of clients from the daemon.
				return m, fetchClientsCmd(m.config)

			case "List All Records":
				if isDaemonLocked(m.daemonStatus) {
					m.setWarning("Cannot list records - Gaia is locked. Please unlock first.")
					m.activeScreen = mainMenu
					return m, nil
				}
				if isOffline(m.daemonStatus) {
					m.setWarning("Cannot list records - Daemon is not running. Please start the daemon.")
					m.activeScreen = mainMenu
					return m, nil
				}
				m.activeScreen = listRecords
				return m, m.inspector.Init()

			case "Back":
				m.activeScreen = mainMenu
			}
		}

	case clientsLoadedMsg:
		if msg.err != nil {
			m.setError(fmt.Sprintf("Error loading clients: %s", errText(msg.err)))
			return m, nil
		}
		m.clients = make([]string, len(msg.clients))
		for i, c := range msg.clients {
			m.clients[i] = c.Name
		}
		m.addRecordFormModel = newAddRecordFormModel(m.clients)
		m.activeScreen = addRecord
		m.setInfo("Enter new record details.")
		return m, m.addRecordFormModel.Init()
	}
	m.dataMenu, cmd = m.dataMenu.Update(msg)
	return m, cmd
}

func (m *model) updateAddRecord(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case AddRecordMsg:
		m.setBusy("Adding record...")
		return m, addRecordToDaemonCmd(m.config, msg.ClientName, msg.Namespace, msg.Key, msg.Value)
	case recordAddedMsg:
		if msg.err != nil {
			m.setError(fmt.Sprintf("Error adding record: %s", errText(msg.err)))
		} else {
			m.setSuccess("Record added successfully!")
		}
		// Go back to the data management menu.
		m.activeScreen = dataManagement
		return m, nil

	case tea.KeyMsg:
		// Handle the escape key to exit the form (only 'esc', not 'b' since the form needs input)
		if msg.String() == "esc" {
			m.activeScreen = dataManagement
			m.clearStatus()
			return m, nil
		}
	}

	var updatedForm tea.Model
	updatedForm, cmd = m.addRecordFormModel.Update(msg)
	m.addRecordFormModel = updatedForm.(*addRecordFormModel)

	return m, cmd
}

// updateListRecords forwards messages to the record inspector.
func (m *model) updateListRecords(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.inspector, cmd = m.inspector.Update(msg)
	if text, t, ok := m.inspector.takeNotice(); ok {
		m.setStatus(text, t, false)
	}
	return m, cmd
}
