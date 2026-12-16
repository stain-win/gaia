package tui

import (
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
)

// updatePolicyManagement handles updates for the policy management menu screen.
func (m *model) updatePolicyManagement(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case policiesLoadedMsg:
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("❌ Error loading policies: %v", msg.err)
			return m, nil
		}
		m.policies = msg.policies
		pw, ph := m.policyViewSize()
		m.policyListView = renderPolicyList(m.policies, pw, ph)
		m.activeScreen = listPolicies
		m.statusMessage = fmt.Sprintf("Loaded %d policies", len(m.policies))
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "enter":
			selected := m.policyMenu.SelectedItem().(menuItem)
			switch selected.title {
			case "List All Policies":
				if isDaemonLocked(m.daemonStatus) {
					m.statusMessage = "⚠️ Cannot access policies - Gaia is locked. Please unlock first."
					return m, nil
				}
				if isOffline(m.daemonStatus) {
					m.statusMessage = "⚠️ Cannot access policies - Daemon is not running."
					return m, nil
				}
				m.statusMessage = "Loading policies..."
				return m, fetchPoliciesCmd(m.config)
			case "View Policy":
				if isDaemonLocked(m.daemonStatus) || isOffline(m.daemonStatus) {
					m.statusMessage = "⚠️ Cannot access policies - Daemon is not available."
					return m, nil
				}
				m.policyOperation = "view"
				m.statusMessage = "Loading clients..."
				m.activeScreen = selectPolicyClient
				return m, fetchClientsForPolicyCmd(m.config, "view")
			case "Create New Policy":
				if isDaemonLocked(m.daemonStatus) || isOffline(m.daemonStatus) {
					m.statusMessage = "⚠️ Cannot create policy - Daemon is not available."
					return m, nil
				}
				m.policyOperation = "create"
				m.statusMessage = "Loading clients..."
				m.activeScreen = selectPolicyClient
				return m, fetchClientsForPolicyCmd(m.config, "create")
			case "Edit Policy":
				if isDaemonLocked(m.daemonStatus) || isOffline(m.daemonStatus) {
					m.statusMessage = "⚠️ Cannot edit policy - Daemon is not available."
					return m, nil
				}
				m.policyOperation = "edit"
				m.statusMessage = "Loading clients..."
				m.activeScreen = selectPolicyClient
				return m, fetchClientsForPolicyCmd(m.config, "edit")
			case "Delete Policy":
				if isDaemonLocked(m.daemonStatus) || isOffline(m.daemonStatus) {
					m.statusMessage = "⚠️ Cannot delete policy - Daemon is not available."
					return m, nil
				}
				m.policyOperation = "delete"
				m.statusMessage = "Loading clients..."
				m.activeScreen = selectPolicyClient
				return m, fetchClientsForPolicyCmd(m.config, "delete")
			case "Export Policy":
				if isDaemonLocked(m.daemonStatus) || isOffline(m.daemonStatus) {
					m.statusMessage = "⚠️ Cannot export policy - Daemon is not available."
					return m, nil
				}
				m.policyOperation = "export"
				m.statusMessage = "Loading clients..."
				m.activeScreen = selectPolicyClient
				return m, fetchClientsForPolicyCmd(m.config, "export")
			case "Back":
				m.activeScreen = accessManagement
			}
		case "b", "esc":
			m.activeScreen = accessManagement
			return m, nil
		}
	}
	m.policyMenu, cmd = m.policyMenu.Update(msg)
	return m, cmd
}

// updateListPolicies handles updates for the list policies screen.
func (m *model) updateListPolicies(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// While the filter is being typed every key belongs to the list: "b"
		// is text, enter applies the filter and esc cancels it.
		if m.policyListView.FilterState() == list.Filtering {
			break
		}
		switch msg.String() {
		case "b", "esc":
			m.activeScreen = policyManagement
			m.statusMessage = ""
			return m, nil
		case "enter":
			if selected, ok := m.policyListView.SelectedItem().(policyListItem); ok {
				m.policyOperation = "view"
				m.statusMessage = fmt.Sprintf("Loading policy for '%s'...", selected.clientName)
				return m, fetchPolicyCmd(m.config, selected.clientName)
			}
			return m, nil
		}
	case policyLoadedMsg:
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("❌ Error loading policy: %v", msg.err)
			return m, nil
		}
		m.selectedPolicy = newPolicyDetailModel(msg.policy)
		m.selectedPolicy.setSize(m.policyViewSize())
		m.activeScreen = viewPolicy
		m.statusMessage = fmt.Sprintf("Viewing policy for '%s'", msg.policy.ClientName)
		return m, nil
	}
	var cmd tea.Cmd
	m.policyListView, cmd = m.policyListView.Update(msg)
	return m, cmd
}

// updateViewPolicy handles updates for viewing a specific policy.
func (m *model) updateViewPolicy(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "b", "esc":
			m.activeScreen = listPolicies
			m.statusMessage = ""
			return m, nil
		}

		// Pass viewport controls to the policy detail model
		if m.selectedPolicy != nil {
			m.selectedPolicy.viewport, _ = m.selectedPolicy.viewport.Update(msg)
		}
	case tea.WindowSizeMsg:
		if m.selectedPolicy != nil && !m.selectedPolicy.ready {
			m.selectedPolicy.setSize(msg.Width, msg.Height)
		}
	}
	return m, nil
}

// proceedWithSelectedClient routes to the correct screen after a client is chosen.
func (m *model) proceedWithSelectedClient() (tea.Model, tea.Cmd) {
	switch m.policyOperation {
	case "create":
		m.policyEditorModel = newPolicyEditorModel(m.selectedClientName, nil)
		if m.policyEditorModel != nil {
			m.policyEditorModel.form = m.policyEditorModel.Init()
			m.activeScreen = createPolicy
			m.statusMessage = "Creating new policy..."
			return m, m.policyEditorModel.form.Init()
		}
		return m, nil
	default:
		m.statusMessage = fmt.Sprintf("Loading policy for '%s'...", m.selectedClientName)
		return m, fetchPolicyCmd(m.config, m.selectedClientName)
	}
}

// updateSelectPolicyClient handles client selection for policy operations
func (m *model) updateSelectPolicyClient(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "b", "esc":
			m.activeScreen = policyManagement
			m.statusMessage = ""
			m.selectedClientName = ""
			m.policyOperation = ""
			m.clientSelectorForm = nil
			return m, nil
		}
	case clientsForPolicyMsg:
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("❌ Error loading clients: %v", msg.err)
			m.activeScreen = policyManagement
			return m, nil
		}

		m.clients = msg.clients
		m.policyOperation = msg.operation

		// Auto-select when only one client
		if len(m.clients) == 1 {
			m.selectedClientName = m.clients[0]
			return m.proceedWithSelectedClient()
		}

		// Multiple clients — build the interactive selector form
		selectorTitle := "Select client"
		switch m.policyOperation {
		case "view":
			selectorTitle = "Select a client to view their policy"
		case "edit":
			selectorTitle = "Select a client to edit their policy"
		case "create":
			selectorTitle = "Select a client to create a policy"
		case "delete":
			selectorTitle = "Select a client to delete their policy"
		case "export":
			selectorTitle = "Select a client to export their policy"
		}
		m.clientSelectorForm = createClientSelector(m.clients, selectorTitle)
		return m, m.clientSelectorForm.Init()

	case policyLoadedMsg:
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("❌ Error loading policy: %v", msg.err)
			m.activeScreen = policyManagement
			return m, nil
		}

		switch m.policyOperation {
		case "view":
			m.selectedPolicy = newPolicyDetailModel(msg.policy)
			m.selectedPolicy.setSize(m.policyViewSize())
			m.activeScreen = viewPolicy
			m.statusMessage = fmt.Sprintf("Viewing policy for '%s'", msg.policy.ClientName)
		case "edit":
			m.policyEditorModel = newPolicyEditorModel(msg.policy.ClientName, &msg.policy)
			m.policyEditorModel.form = m.policyEditorModel.Init()
			m.activeScreen = editPolicy
			m.statusMessage = fmt.Sprintf("Editing policy for '%s' — %d existing rules. Add more or press Esc to save.", msg.policy.ClientName, len(msg.policy.Rules))
			return m, m.policyEditorModel.form.Init()
		case "delete":
			m.policyDeleteModel = newPolicyDeleteModel(msg.policy.ClientName, msg.policy)
			m.activeScreen = deletePolicy
			m.statusMessage = fmt.Sprintf("Confirm deletion for '%s'", msg.policy.ClientName)
		case "export":
			m.selectedPolicy = newPolicyDetailModel(msg.policy)
			m.activeScreen = policyExport
			m.statusMessage = "Press 'j' for JSON or 'y' for YAML"
		}
		return m, nil
	}

	// Process the client selector form when it's active
	if m.clientSelectorForm != nil {
		form, cmd := m.clientSelectorForm.Update(msg)
		if f, ok := form.(*huh.Form); ok {
			m.clientSelectorForm = f
			if f.State == huh.StateCompleted {
				m.selectedClientName = f.GetString("client")
				m.clientSelectorForm = nil
				return m.proceedWithSelectedClient()
			}
		}
		return m, cmd
	}

	return m, nil
}

// updateCreatePolicy handles policy creation workflow
func (m *model) updateCreatePolicy(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle esc explicitly before forwarding to the form
	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" {
		if m.policyEditorModel != nil && m.policyEditorModel.step == 2 {
			m.policyEditorModel.addRule()
			pol := m.policyEditorModel.buildPolicy()
			valid, warnings := validatePolicyWithFeedback(pol)
			if !valid {
				m.statusMessage = fmt.Sprintf("❌ Invalid policy: %s", warnings[0])
				return m, nil
			}
			if len(warnings) > 0 {
				m.statusMessage = fmt.Sprintf("⚠️ Warning: %s", warnings[0])
			}
			m.statusMessage = "Saving policy..."
			return m, savePolicyCmd(m.config, pol)
		}
		m.activeScreen = policyManagement
		m.statusMessage = ""
		m.policyEditorModel = nil
		return m, nil
	}

	switch msg := msg.(type) {
	case policySavedMsg:
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("❌ Error saving policy: %v", msg.err)
		} else {
			m.statusMessage = fmt.Sprintf("✓ Policy created for '%s'", msg.clientName)
		}
		m.activeScreen = policyManagement
		m.policyEditorModel = nil
		return m, nil
	}

	// Forward ALL message types to the form (huh needs non-key msgs for cursor, focus, etc.)
	if m.policyEditorModel != nil && m.policyEditorModel.form != nil {
		form, cmd := m.policyEditorModel.form.Update(msg)
		if f, ok := form.(*huh.Form); ok {
			m.policyEditorModel.form = f
			if f.State == huh.StateCompleted {
				if m.policyEditorModel.step == 2 {
					// Rule form completed — add the rule and offer another
					m.policyEditorModel.addRule()
					m.statusMessage = fmt.Sprintf("%d rule(s) added. Fill another or press Esc to save.", len(m.policyEditorModel.rules))
					m.policyEditorModel.form = m.policyEditorModel.initRuleForm()
					return m, m.policyEditorModel.form.Init()
				}
				// Template selection completed — apply and move to rule editing
				if m.policyEditorModel.selectedTemplate != "" {
					m.policyEditorModel.applyTemplate()
				}
				m.policyEditorModel.step = 2
				m.policyEditorModel.form = m.policyEditorModel.Init()
				if len(m.policyEditorModel.rules) > 0 {
					m.statusMessage = fmt.Sprintf("Template applied with %d rule(s). Add more or press Esc to save.", len(m.policyEditorModel.rules))
				} else {
					m.statusMessage = "Add rules to the policy. Press Esc when done to save."
				}
				return m, m.policyEditorModel.form.Init()
			}
		}
		return m, cmd
	}
	return m, nil
}

// updateEditPolicy handles policy editing workflow
func (m *model) updateEditPolicy(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Handle esc explicitly before forwarding to the form
	if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMsg.String() == "esc" {
		if m.policyEditorModel != nil && m.policyEditorModel.step == 2 {
			m.policyEditorModel.addRule()
			pol := m.policyEditorModel.buildPolicy()
			valid, warnings := validatePolicyWithFeedback(pol)
			if !valid {
				m.statusMessage = fmt.Sprintf("❌ Invalid policy: %s", warnings[0])
				return m, nil
			}
			if len(warnings) > 0 {
				m.statusMessage = fmt.Sprintf("⚠️ Warning: %s", warnings[0])
			}
			m.statusMessage = "Saving changes..."
			return m, savePolicyCmd(m.config, pol)
		}
		m.activeScreen = policyManagement
		m.statusMessage = ""
		m.policyEditorModel = nil
		return m, nil
	}

	switch msg := msg.(type) {
	case policySavedMsg:
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("❌ Error saving policy: %v", msg.err)
		} else {
			m.statusMessage = fmt.Sprintf("✓ Policy updated for '%s'", msg.clientName)
		}
		m.activeScreen = policyManagement
		m.policyEditorModel = nil
		return m, nil
	}

	// Forward ALL message types to the form (huh needs non-key msgs for cursor, focus, etc.)
	if m.policyEditorModel != nil && m.policyEditorModel.form != nil {
		form, cmd := m.policyEditorModel.form.Update(msg)
		if f, ok := form.(*huh.Form); ok {
			m.policyEditorModel.form = f
			if f.State == huh.StateCompleted {
				m.policyEditorModel.addRule()
				m.statusMessage = fmt.Sprintf("%d rule(s). Fill another or press Esc to save.", len(m.policyEditorModel.rules))
				m.policyEditorModel.form = m.policyEditorModel.initRuleForm()
				return m, m.policyEditorModel.form.Init()
			}
		}
		return m, cmd
	}
	return m, nil
}

// updateDeletePolicy handles policy deletion with confirmation
func (m *model) updateDeletePolicy(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.activeScreen = policyManagement
			m.statusMessage = ""
			m.policyDeleteModel = nil
			return m, nil
		}

		// Handle confirmation form
		if m.policyDeleteModel != nil && m.policyDeleteModel.form != nil {
			form, cmd := m.policyDeleteModel.form.Update(msg)
			if f, ok := form.(*huh.Form); ok {
				m.policyDeleteModel.form = f

				if f.State == huh.StateCompleted {
					if m.policyDeleteModel.confirmed {
						// User confirmed deletion
						m.statusMessage = fmt.Sprintf("Deleting policy for '%s'...", m.policyDeleteModel.clientName)
						return m, deletePolicyCmd(m.config, m.policyDeleteModel.clientName)
					} else {
						// User cancelled
						m.statusMessage = "Deletion cancelled"
						m.activeScreen = policyManagement
						m.policyDeleteModel = nil
						return m, nil
					}
				}
			}
			return m, cmd
		}
	case policyLoadedMsg:
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("❌ Error loading policy: %v", msg.err)
			m.activeScreen = policyManagement
			return m, nil
		}

		// Show confirmation dialog
		m.policyDeleteModel = newPolicyDeleteModel(msg.policy.ClientName, msg.policy)
		m.statusMessage = fmt.Sprintf("Confirm deletion for '%s'", msg.policy.ClientName)
		return m, nil
	case policyDeletedMsg:
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("❌ Error deleting policy: %v", msg.err)
		} else {
			m.statusMessage = fmt.Sprintf("✓ Policy deleted for '%s'", msg.clientName)
		}
		m.activeScreen = policyManagement
		m.policyDeleteModel = nil
		return m, nil
	}
	return m, nil
}

// updatePolicyExport handles policy export
func (m *model) updatePolicyExport(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "esc":
			m.activeScreen = policyManagement
			m.statusMessage = ""
			return m, nil
		case "j", "1":
			// Export as JSON
			if m.selectedPolicy != nil {
				err := exportPolicyToFile(m.selectedPolicy.policy, "json")
				if err != nil {
					m.statusMessage = fmt.Sprintf("❌ Export failed: %v", err)
				} else {
					filename := fmt.Sprintf("%s-policy-%s.json", m.selectedPolicy.policy.ClientName, time.Now().Format("20060102-150405"))
					m.statusMessage = fmt.Sprintf("✓ Exported to %s", filename)
				}
				m.activeScreen = policyManagement
				return m, nil
			}
		case "y", "2":
			// Export as YAML
			if m.selectedPolicy != nil {
				err := exportPolicyToFile(m.selectedPolicy.policy, "yaml")
				if err != nil {
					m.statusMessage = fmt.Sprintf("❌ Export failed: %v", err)
				} else {
					filename := fmt.Sprintf("%s-policy-%s.yaml", m.selectedPolicy.policy.ClientName, time.Now().Format("20060102-150405"))
					m.statusMessage = fmt.Sprintf("✓ Exported to %s", filename)
				}
				m.activeScreen = policyManagement
				return m, nil
			}
		}
	case policyLoadedMsg:
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("❌ Error loading policy: %v", msg.err)
			m.activeScreen = policyManagement
			return m, nil
		}

		// Store policy and show export options
		m.selectedPolicy = newPolicyDetailModel(msg.policy)
		m.statusMessage = "Press 'j' for JSON or 'y' for YAML"
		return m, nil
	}
	return m, nil
}
