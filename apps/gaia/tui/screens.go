package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// helpEntry is one key hint shown in the help bar.
type helpEntry struct {
	key  string
	desc string
}

// screenSpec describes everything the shared frame needs to know about a
// screen: the breadcrumb path, the heading, the help bar hints, how its
// content is rendered and whether it uses the whole width (otherwise it gets
// the centred column).
type screenSpec struct {
	crumbs []string
	// title is the heading of the screen; meta, when set, returns the short
	// fact shown at the right end of the heading (a count, the client in
	// view).
	title string
	meta  func(m *model) string
	// help is the default set of key hints. helpFn, when set, returns the
	// hints for the screen's current mode (a list being filtered, a dialog
	// open over a list); nil from helpFn means the default set.
	help   []helpEntry
	helpFn func(m *model) []helpEntry
	fill   bool
	// body renders the content of the screen into w columns and h rows.
	body   func(m *model, w, h int) string
	update func(m *model, msg tea.Msg) (tea.Model, tea.Cmd)
	// textEntry reports whether the screen is currently capturing typed text
	// (a form field or a list filter). While it does, printable keys that are
	// also global shortcuts, such as "q", belong to the screen. nil means never.
	textEntry func(m *model) bool
}

// helpFor returns the key hints of the screen in its current mode.
func (s screenSpec) helpFor(m *model) []helpEntry {
	if s.helpFn != nil {
		if h := s.helpFn(m); len(h) > 0 {
			return h
		}
	}
	return s.help
}

// alwaysTextEntry is the textEntry of screens that are a form from start to end.
func alwaysTextEntry(*model) bool { return true }

// listRecordsTextEntry is true while the inspector's edit form is open or one
// of its lists is in filter mode.
func listRecordsTextEntry(m *model) bool {
	if m.inspector == nil {
		return false
	}
	return m.inspector.editing ||
		m.inspector.secretsList.FilterState() == list.Filtering ||
		m.inspector.clientsList.FilterState() == list.Filtering
}

// capturesText reports whether the active screen is capturing typed text.
func (m *model) capturesText() bool {
	spec, ok := screenSpecs[m.activeScreen]
	return ok && spec.textEntry != nil && spec.textEntry(m)
}

// Reusable help sets. Each names keys the screen really handles.
var (
	helpMenu = []helpEntry{
		{"↑/↓", "navigate"}, {"enter", "select"}, {"b/esc", "back"},
	}
	helpForm = []helpEntry{
		{"tab", "next field"}, {"enter", "submit"}, {"esc", "cancel"},
	}
	helpFilter = []helpEntry{
		{"type", "to filter"}, {"enter", "apply"}, {"esc", "cancel"},
	}
	helpConfirm = []helpEntry{
		{"y", "confirm"}, {"n/esc", "cancel"},
	}
	helpChoose = []helpEntry{
		{"↑/↓", "choose"}, {"enter", "select"}, {"esc", "back"},
	}
)

// menuBody renders the navigation menu of screen s.
func menuBody(s screen) func(m *model, w, h int) string {
	return func(m *model, _, _ int) string {
		l := m.menus()[s]
		span, ok := m.menuSpan(l)
		return menuView(l, span, ok)
	}
}

// screenSpecs is the single registry of non-splash screens. The splash is
// excluded: it renders full screen with no chrome.
var screenSpecs = map[screen]screenSpec{
	mainMenu: {
		crumbs: []string{"Home"},
		title:  "Main Menu",
		meta:   mainMenuMeta,
		help:   []helpEntry{{"↑/↓", "navigate"}, {"enter", "select"}, {"q", "quit"}},
		body:   menuBody(mainMenu),
		update: (*model).updateMainMenu,
	},
	dataManagement: {
		crumbs: []string{"Home", "Data"},
		title:  "Data",
		meta:   func(*model) string { return "secret records" },
		help:   helpMenu,
		body:   menuBody(dataManagement),
		update: (*model).updateDataManagement,
	},
	addRecord: {
		crumbs:    []string{"Home", "Data", "Add Record"},
		title:     "Add Record",
		meta:      func(*model) string { return "a new secret" },
		help:      append([]helpEntry{{"alt+enter", "new line"}}, helpForm...),
		body:      func(m *model, _, _ int) string { return m.addRecordFormModel.View() },
		update:    (*model).updateAddRecord,
		textEntry: alwaysTextEntry,
	},
	listRecords: {
		crumbs: []string{"Home", "Data", "All Records"},
		title:  "Records",
		meta:   func(m *model) string { return m.inspector.summary() },
		help: []helpEntry{
			{"↑/↓", "scroll"}, {"/", "filter"}, {"b/esc", "back"},
			{"enter", "edit"}, {"d/del", "delete"}, {"tab", "clients"},
		},
		helpFn: func(m *model) []helpEntry { return m.inspector.help() },
		fill:   true,
		body: func(m *model, _, _ int) string {
			m.inspector.frame = m.anim.frame
			return m.inspector.View()
		},
		update:    (*model).updateListRecords,
		textEntry: listRecordsTextEntry,
	},
	accessManagement: {
		crumbs: []string{"Home", "Access"},
		title:  "Access",
		meta:   func(*model) string { return "certificates and policies" },
		help:   helpMenu,
		body:   menuBody(accessManagement),
		update: (*model).updateAccessManagement,
	},
	certManagement: {
		crumbs: []string{"Home", "Access", "Certificates"},
		title:  "Certificates",
		meta:   func(*model) string { return "mTLS certificates and clients" },
		help:   helpMenu,
		body:   menuBody(certManagement),
		update: (*model).updateCertManagement,
	},
	createCerts: {
		crumbs:    []string{"Home", "Access", "Certificates", "Create"},
		title:     "Create Certificates",
		meta:      func(*model) string { return "a CA, a server and a client certificate" },
		help:      helpForm,
		body:      func(m *model, _, _ int) string { return m.certForm.View() },
		update:    (*model).updateCreateCerts,
		textEntry: alwaysTextEntry,
	},
	listClients: {
		crumbs: []string{"Home", "Access", "Certificates", "Registered Clients"},
		title:  "Registered Clients",
		meta: func(m *model) string {
			return countLabel(len(m.registeredClients), "client", "clients")
		},
		help:   []helpEntry{{"b/esc", "back"}, {"q", "quit"}},
		body:   (*model).renderClientListView,
		update: (*model).updateListClients,
	},
	registerClient: {
		crumbs:    []string{"Home", "Access", "Certificates", "Register Client"},
		title:     "Register Client",
		meta:      func(*model) string { return "a new mTLS identity" },
		help:      []helpEntry{{"enter", "register"}, {"esc", "cancel"}},
		body:      func(m *model, _, _ int) string { return m.registerClientFormModel.View() },
		update:    (*model).updateRegisterClient,
		textEntry: alwaysTextEntry,
	},
	policyManagement: {
		crumbs: []string{"Home", "Access", "Policies"},
		title:  "Policies",
		meta:   func(*model) string { return "authorization policies" },
		help:   helpMenu,
		body:   menuBody(policyManagement),
		update: (*model).updatePolicyManagement,
	},
	listPolicies: {
		crumbs: []string{"Home", "Access", "Policies", "List"},
		title:  "All Policies",
		meta: func(m *model) string {
			return countLabel(len(m.policies), "policy", "policies")
		},
		help: []helpEntry{{"↑/↓", "navigate"}, {"enter", "view"}, {"/", "filter"}, {"b/esc", "back"}},
		helpFn: func(m *model) []helpEntry {
			if m.policyListView.FilterState() == list.Filtering {
				return helpFilter
			}
			return nil
		},
		body:      (*model).renderPolicyListView,
		update:    (*model).updateListPolicies,
		textEntry: func(m *model) bool { return m.policyListView.FilterState() == list.Filtering },
	},
	viewPolicy: {
		crumbs: []string{"Home", "Access", "Policies", "View"},
		title:  "Policy",
		meta:   selectedPolicyMeta,
		help:   []helpEntry{{"↑/↓", "scroll"}, {"b/esc", "back"}},
		body: func(m *model, w, _ int) string {
			if m.selectedPolicy != nil {
				return m.selectedPolicy.viewport.View()
			}
			return emptyState("No policy selected", "Press b to go back and pick one", w)
		},
		update: (*model).updateViewPolicy,
	},
	createPolicy: {
		crumbs:    []string{"Home", "Access", "Policies", "Create"},
		title:     "Create Policy",
		meta:      policyEditorMeta,
		help:      helpForm,
		helpFn:    policyEditorHelp,
		body:      policyEditorBody,
		update:    (*model).updateCreatePolicy,
		textEntry: alwaysTextEntry,
	},
	editPolicy: {
		crumbs:    []string{"Home", "Access", "Policies", "Edit"},
		title:     "Edit Policy",
		meta:      policyEditorMeta,
		help:      helpForm,
		helpFn:    policyEditorHelp,
		body:      policyEditorBody,
		update:    (*model).updateEditPolicy,
		textEntry: alwaysTextEntry,
	},
	deletePolicy: {
		crumbs: []string{"Home", "Access", "Policies", "Delete"},
		title:  "Delete Policy",
		meta: func(m *model) string {
			if m.policyDeleteModel == nil {
				return ""
			}
			return m.policyDeleteModel.clientName
		},
		help: helpConfirm,
		body: func(m *model, w, _ int) string {
			if m.policyDeleteModel != nil && m.policyDeleteModel.form != nil {
				return dialog("", m.policyDeleteModel.form.View(), w, true)
			}
			return loadingState("Loading policy", m.anim.frame, w)
		},
		update: (*model).updateDeletePolicy,
	},
	selectPolicyClient: {
		crumbs: []string{"Home", "Access", "Policies", "Select Client"},
		title:  "Select Client",
		meta: func(m *model) string {
			if m.policyOperation == "" {
				return ""
			}
			return "to " + m.policyOperation + " a policy"
		},
		help:   helpChoose,
		body:   (*model).renderClientSelectorView,
		update: (*model).updateSelectPolicyClient,
	},
	policyExport: {
		crumbs: []string{"Home", "Access", "Policies", "Export"},
		title:  "Export Policy",
		meta:   selectedPolicyMeta,
		help:   []helpEntry{{"j", "export JSON"}, {"y", "export YAML"}, {"esc", "cancel"}},
		body:   (*model).renderExportOptionsView,
		update: (*model).updatePolicyExport,
	},
	settingsScreen: {
		crumbs: []string{"Home", "Settings"},
		title:  "Settings",
		meta:   settingsMeta,
		help:   []helpEntry{{"↑/↓", "navigate"}, {"enter", "edit"}, {"b/esc", "back"}},
		helpFn: settingsHelp,
		body: func(m *model, w, _ int) string {
			if m.settings == nil {
				return loadingState("Reading the configuration", m.anim.frame, w)
			}
			return m.settings.view(w, m.anim.frame)
		},
		update:    (*model).updateSettings,
		textEntry: func(m *model) bool { return m.settings != nil && m.settings.form != nil },
	},
	unlockScreen: {
		crumbs:    []string{"Home", "Unlock"},
		title:     "Unlock Gaia",
		help:      []helpEntry{{"enter", "unlock"}, {"esc", "cancel"}},
		body:      func(m *model, _, _ int) string { return m.unlockFormModel.View() },
		update:    (*model).updateUnlockScreen,
		textEntry: alwaysTextEntry,
	},
}

// mainMenuMeta says, beside the main menu heading, what the daemon state
// means for the menu.
func mainMenuMeta(m *model) string {
	switch {
	case isDaemonLocked(m.daemonStatus):
		return "locked: unlock to manage data"
	case isOffline(m.daemonStatus):
		return "daemon not running"
	case m.daemonStatus == DaemonStatusUnlocked:
		return "ready"
	}
	return ""
}

// selectedPolicyMeta names the policy in view and its size.
func selectedPolicyMeta(m *model) string {
	if m.selectedPolicy == nil {
		return ""
	}
	pol := m.selectedPolicy.policy
	return fmt.Sprintf("%s %s %s", pol.ClientName, glyphDot, countLabel(len(pol.Rules), "rule", "rules"))
}

// policyEditorMeta names the client being edited and how many rules the
// policy has so far.
func policyEditorMeta(m *model) string {
	e := m.policyEditorModel
	if e == nil {
		return ""
	}
	if e.step != 2 {
		return e.clientName
	}
	return fmt.Sprintf("%s %s %s", e.clientName, glyphDot, countLabel(len(e.rules), "rule", "rules"))
}

// policyEditorHelp returns the hints of the policy editor's current step. In
// the rule step esc saves the policy, so the hint must not say "cancel".
func policyEditorHelp(m *model) []helpEntry {
	e := m.policyEditorModel
	if e == nil {
		return nil
	}
	if e.step == 2 {
		return []helpEntry{{"tab", "next field"}, {"x", "toggle"}, {"enter", "add rule"}, {"esc", "save policy"}}
	}
	return []helpEntry{{"↑/↓", "choose"}, {"enter", "select"}, {"esc", "cancel"}}
}

// policyEditorBody renders the create/edit policy form. In the template step
// it adds a guide to the template under the cursor.
func policyEditorBody(m *model, w, _ int) string {
	e := m.policyEditorModel
	if e == nil || e.form == nil {
		return loadingState("Loading policy", m.anim.frame, w)
	}
	body := e.form.View()
	if guide := e.guide(min(w, formWidth)); guide != "" {
		body += "\n\n" + guide
	}
	return body
}

// unknownScreenSpec is the fallback chrome for a screen missing from the
// registry; the body names the unknown screen as before.
func unknownScreenSpec(s screen) screenSpec {
	return screenSpec{
		crumbs: []string{"Home"},
		title:  "Unknown Screen",
		help:   []helpEntry{{"esc", "back"}, {"q", "quit"}},
		body:   func(*model, int, int) string { return fmt.Sprintf("unknown screen: %v", s) },
	}
}
