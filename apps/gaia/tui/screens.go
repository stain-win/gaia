package tui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// helpEntry is one key hint shown in the help bar.
type helpEntry struct {
	key  string
	desc string
}

// screenSpec describes everything the shared frame needs to know about a
// screen: the breadcrumb path, the help bar hints, how its body is rendered
// and whether the body fills the whole body area (otherwise it is centred).
type screenSpec struct {
	crumbs []string
	help   []helpEntry
	fill   bool
	body   func(m *model) string
	update func(m *model, msg tea.Msg) (tea.Model, tea.Cmd)
}

// Reusable help sets. The strings are the ones the screens always showed.
var (
	helpMenu = []helpEntry{
		{"↑/↓", "navigate"}, {"enter", "select"}, {"b/esc", "back"},
	}
	helpForm = []helpEntry{
		{"tab", "next field"}, {"enter", "submit"}, {"esc", "cancel"},
	}
	helpScroll = []helpEntry{
		{"↑/↓", "scroll"}, {"/", "filter"}, {"b/esc", "back"},
	}
)

// screenSpecs is the single registry of non-splash screens. The splash is
// excluded: it renders full screen with no chrome.
var screenSpecs = map[screen]screenSpec{
	mainMenu: {
		crumbs: []string{"Home"},
		help:   []helpEntry{{"↑/↓", "navigate"}, {"enter", "select"}, {"q", "quit"}},
		body:   func(m *model) string { return m.mainMenu.View() },
		update: (*model).updateMainMenu,
	},
	dataManagement: {
		crumbs: []string{"Home", "Data"},
		help:   helpMenu,
		body:   func(m *model) string { return m.dataMenu.View() },
		update: (*model).updateDataManagement,
	},
	addRecord: {
		crumbs: []string{"Home", "Data", "Add Record"},
		help:   helpForm,
		body:   func(m *model) string { return m.addRecordFormModel.View() },
		update: (*model).updateAddRecord,
	},
	listRecords: {
		crumbs: []string{"Home", "Data", "All Records"},
		help: []helpEntry{
			{"↑/↓", "scroll"}, {"/", "filter"}, {"b/esc", "back"},
			{"enter", "edit"}, {"d/del", "delete"},
		},
		fill:   true,
		body:   func(m *model) string { return m.inspector.View() },
		update: (*model).updateListRecords,
	},
	accessManagement: {
		crumbs: []string{"Home", "Access"},
		help:   helpMenu,
		body:   func(m *model) string { return m.accessMenu.View() },
		update: (*model).updateAccessManagement,
	},
	certManagement: {
		crumbs: []string{"Home", "Access", "Certificates"},
		help:   helpMenu,
		body:   func(m *model) string { return m.certMenu.View() },
		update: (*model).updateCertManagement,
	},
	createCerts: {
		crumbs: []string{"Home", "Access", "Certificates", "Create"},
		help:   helpForm,
		body:   func(m *model) string { return m.certForm.View() },
		update: (*model).updateCreateCerts,
	},
	listClients: {
		crumbs: []string{"Home", "Access", "Certificates", "Registered Clients"},
		help:   helpMenu,
		body:   func(m *model) string { return m.renderClientListView() },
		update: (*model).updateListClients,
	},
	registerClient: {
		crumbs: []string{"Home", "Access", "Certificates", "Register Client"},
		help:   helpForm,
		body:   func(m *model) string { return m.registerClientFormModel.View() },
		update: (*model).updateRegisterClient,
	},
	policyManagement: {
		crumbs: []string{"Home", "Access", "Policies"},
		help:   helpMenu,
		body:   func(m *model) string { return m.policyMenu.View() },
		update: (*model).updatePolicyManagement,
	},
	listPolicies: {
		crumbs: []string{"Home", "Access", "Policies", "List"},
		help:   helpScroll,
		body:   func(m *model) string { return m.renderPolicyListView() },
		update: (*model).updateListPolicies,
	},
	viewPolicy: {
		crumbs: []string{"Home", "Access", "Policies", "View"},
		help:   helpScroll,
		body: func(m *model) string {
			if m.selectedPolicy != nil {
				return m.selectedPolicy.viewport.View()
			}
			return "No policy selected"
		},
		update: (*model).updateViewPolicy,
	},
	createPolicy: {
		crumbs: []string{"Home", "Access", "Policies", "Create"},
		help:   helpForm,
		body:   policyEditorBody,
		update: (*model).updateCreatePolicy,
	},
	editPolicy: {
		crumbs: []string{"Home", "Access", "Policies", "Edit"},
		help:   helpForm,
		body:   policyEditorBody,
		update: (*model).updateEditPolicy,
	},
	deletePolicy: {
		crumbs: []string{"Home", "Access", "Policies", "Delete"},
		help:   []helpEntry{{"y", "confirm"}, {"n/esc", "cancel"}},
		body: func(m *model) string {
			if m.policyDeleteModel != nil && m.policyDeleteModel.form != nil {
				return m.policyDeleteModel.form.View()
			}
			return "Loading..."
		},
		update: (*model).updateDeletePolicy,
	},
	selectPolicyClient: {
		crumbs: []string{"Home", "Access", "Policies", "Select Client"},
		help:   []helpEntry{{"esc", "back"}, {"q", "quit"}},
		body:   func(m *model) string { return m.renderClientSelectorView() },
		update: (*model).updateSelectPolicyClient,
	},
	policyExport: {
		crumbs: []string{"Home", "Access", "Policies", "Export"},
		help:   []helpEntry{{"j", "export JSON"}, {"y", "export YAML"}, {"esc", "cancel"}},
		body:   func(m *model) string { return m.renderExportOptionsView() },
		update: (*model).updatePolicyExport,
	},
	unlockScreen: {
		crumbs: []string{"Home", "Unlock"},
		help:   []helpEntry{{"enter", "unlock"}, {"esc", "cancel"}},
		body:   func(m *model) string { return m.unlockFormModel.View() },
		update: (*model).updateUnlockScreen,
	},
}

// policyEditorBody renders the create/edit policy form or a loading hint.
func policyEditorBody(m *model) string {
	if m.policyEditorModel != nil && m.policyEditorModel.form != nil {
		return m.policyEditorModel.form.View()
	}
	return "Loading..."
}

// unknownScreenSpec is the fallback chrome for a screen missing from the
// registry; the body names the unknown screen as before.
func unknownScreenSpec(s screen) screenSpec {
	return screenSpec{
		crumbs: []string{"Home"},
		help:   []helpEntry{{"esc", "back"}, {"q", "quit"}},
		body:   func(*model) string { return fmt.Sprintf("unknown screen: %v", s) },
	}
}
