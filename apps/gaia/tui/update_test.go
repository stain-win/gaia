package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/stain-win/gaia/apps/gaia/policy"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

// Characterisation tests for screen transitions. They pin the behaviour of the
// per-screen Update handlers so the update.go split (and any later change)
// cannot silently alter navigation, status messages or key handling.

func runeKey(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }

var (
	keyEnter = tea.KeyMsg{Type: tea.KeyEnter}
	keyEsc   = tea.KeyMsg{Type: tea.KeyEsc}
	keyDown  = tea.KeyMsg{Type: tea.KeyDown}
	keyCtrlC = tea.KeyMsg{Type: tea.KeyCtrlC}
)

// stepCase is one scenario: messages sent in order sent to a model plus the expectations after it.
type stepCase struct {
	name  string
	setup func(m *model)
	msgs  []tea.Msg

	wantScreen screen
	// wantMsg is checked only when non-nil; use ptr("") to expect no message.
	wantMsg     *string
	wantMsgType *messageType
	wantContain string
	wantCmd     bool // a non-nil command is expected
}

func ptr[T any](v T) *T { return &v }

func runStepCases(t *testing.T, cases []stepCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := newTestModel(t, 80, 24)
			m.activeScreen = mainMenu
			if tc.setup != nil {
				tc.setup(m)
			}
			var cmd tea.Cmd
			for _, msg := range tc.msgs {
				var next tea.Model
				next, cmd = m.Update(msg)
				m = next.(*model)
			}
			if m.activeScreen != tc.wantScreen {
				t.Errorf("screen = %v, want %v", m.activeScreen, tc.wantScreen)
			}
			if tc.wantMsg != nil && m.statusMessage != *tc.wantMsg {
				t.Errorf("message = %q, want %q", m.statusMessage, *tc.wantMsg)
			}
			if tc.wantContain != "" && !strings.Contains(m.statusMessage, tc.wantContain) {
				t.Errorf("message = %q, want it to contain %q", m.statusMessage, tc.wantContain)
			}
			if tc.wantMsgType != nil && m.statusMessageType != *tc.wantMsgType {
				t.Errorf("message type = %v, want %v", m.statusMessageType, *tc.wantMsgType)
			}
			if tc.wantCmd && cmd == nil {
				t.Error("expected a non-nil command")
			}
		})
	}
}

func onScreen(s screen) func(*model) { return func(m *model) { m.activeScreen = s } }

func withStatus(s screen, status string) func(*model) {
	return func(m *model) {
		m.activeScreen = s
		m.daemonStatus = status
		m.rebuildMainMenu()
	}
}

func testPolicy(client string) policy.Policy {
	return policy.Policy{
		ClientName: client,
		Rules: []policy.PolicyRule{{
			Path:         client + "/*",
			Capabilities: []policy.Capability{policy.CapabilityRead},
		}},
	}
}

func TestUpdateMenuNavigation(t *testing.T) {
	runStepCases(t, []stepCase{
		{name: "main menu down+enter opens access management", msgs: []tea.Msg{keyDown, keyEnter}, wantScreen: accessManagement},
		{name: "access management b goes home", setup: onScreen(accessManagement), msgs: []tea.Msg{runeKey("b")}, wantScreen: mainMenu},
		{name: "access management esc goes home", setup: onScreen(accessManagement), msgs: []tea.Msg{keyEsc}, wantScreen: mainMenu},
		{name: "access management enter opens certificates", setup: onScreen(accessManagement), msgs: []tea.Msg{keyEnter}, wantScreen: certManagement},
		{name: "access management down+enter opens policies", setup: onScreen(accessManagement), msgs: []tea.Msg{keyDown, keyEnter}, wantScreen: policyManagement},
		{name: "certificates esc returns to access", setup: onScreen(certManagement), msgs: []tea.Msg{keyEsc}, wantScreen: accessManagement},
		{name: "policies b returns to access", setup: onScreen(policyManagement), msgs: []tea.Msg{runeKey("b")}, wantScreen: accessManagement},
		{name: "data management b goes home", setup: onScreen(dataManagement), msgs: []tea.Msg{runeKey("b")}, wantScreen: mainMenu},
	})
}

func TestUpdateMainMenuDaemonStates(t *testing.T) {
	warning := msgWarning
	runStepCases(t, []stepCase{
		{
			name:        "offline daemon blocks data management",
			msgs:        []tea.Msg{statusUpdatedMsg{status: "offline"}, keyEnter},
			wantScreen:  mainMenu,
			wantMsgType: &warning,
			wantContain: "Daemon is not running",
		},
		{
			name:        "locked daemon blocks data management",
			setup:       withStatus(mainMenu, DaemonStatusLocked),
			msgs:        []tea.Msg{keyDown, keyEnter},
			wantScreen:  mainMenu,
			wantMsgType: &warning,
			wantContain: "Gaia is locked",
		},
		{
			name:       "locked daemon offers unlock first",
			msgs:       []tea.Msg{statusUpdatedMsg{status: "locked"}, keyEnter},
			wantScreen: unlockScreen,
			wantCmd:    true,
		},
	})

	t.Run("locked status puts unlock first", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		next, _ := m.Update(statusUpdatedMsg{status: "locked"})
		first := next.(*model).mainMenu.Items()[0].(menuItem)
		if first.title != "Unlock Gaia" {
			t.Errorf("first item = %q, want %q", first.title, "Unlock Gaia")
		}
	})
}

func TestUpdateQuit(t *testing.T) {
	for name, k := range map[string]tea.KeyMsg{"q": runeKey("q"), "ctrl+c": keyCtrlC} {
		t.Run(name, func(t *testing.T) {
			m := newTestModel(t, 80, 24)
			m.activeScreen = mainMenu
			next, cmd := m.Update(k)
			if !next.(*model).quitting {
				t.Error("quitting not set")
			}
			if cmd == nil {
				t.Fatal("expected a quit command")
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Error("command did not yield tea.QuitMsg")
			}
		})
	}
}

func TestUpdateDataFlow(t *testing.T) {
	info, success, errType := msgInfo, msgSuccess, msgError
	runStepCases(t, []stepCase{
		{
			name:        "add record loads clients first",
			setup:       withStatus(dataManagement, DaemonStatusUnlocked),
			msgs:        []tea.Msg{keyEnter},
			wantScreen:  dataManagement,
			wantMsg:     ptr("Loading clients..."),
			wantMsgType: &info,
			wantCmd:     true,
		},
		{
			name:        "clients loaded opens the add record form",
			setup:       withStatus(dataManagement, DaemonStatusUnlocked),
			msgs:        []tea.Msg{clientsLoadedMsg{clients: []*pb.Client{{Name: "svc"}}}},
			wantScreen:  addRecord,
			wantMsg:     ptr("Enter new record details."),
			wantMsgType: &info,
			wantCmd:     true,
		},
		{
			name:        "clients load error stays put",
			setup:       withStatus(dataManagement, DaemonStatusUnlocked),
			msgs:        []tea.Msg{clientsLoadedMsg{err: errors.New("boom")}},
			wantScreen:  dataManagement,
			wantContain: "Error loading clients",
			wantMsgType: &errType,
		},
		{
			name:       "add record esc returns and clears message",
			setup:      func(m *model) { m.activeScreen = addRecord; m.setInfo("x") },
			msgs:       []tea.Msg{keyEsc},
			wantScreen: dataManagement,
			wantMsg:    ptr(""),
		},
		{
			name:        "record added returns to data management",
			setup:       onScreen(addRecord),
			msgs:        []tea.Msg{recordAddedMsg{}},
			wantScreen:  dataManagement,
			wantMsg:     ptr("Record added successfully!"),
			wantMsgType: &success,
		},
		{name: "backToDataManagement from list records", setup: onScreen(listRecords), msgs: []tea.Msg{backToDataManagementMsg{}}, wantScreen: dataManagement},
		{name: "backToDataManagement from policy menu", setup: onScreen(policyManagement), msgs: []tea.Msg{backToDataManagementMsg{}}, wantScreen: dataManagement},
	})
}

func TestUpdateAccessFlow(t *testing.T) {
	errType := msgError
	runStepCases(t, []stepCase{
		{
			name:       "all clients loaded opens client list",
			setup:      onScreen(certManagement),
			msgs:       []tea.Msg{allClientsLoadedMsg{clients: []*pb.Client{{Name: "svc", Status: "active"}}}},
			wantScreen: listClients,
		},
		{name: "client list b returns", setup: onScreen(listClients), msgs: []tea.Msg{runeKey("b")}, wantScreen: certManagement},
		{name: "create certs esc returns", setup: onScreen(createCerts), msgs: []tea.Msg{keyEsc}, wantScreen: certManagement},
		{name: "register client back", setup: onScreen(registerClient), msgs: []tea.Msg{BackMsg{}}, wantScreen: certManagement},
		{
			name:        "register client failure",
			setup:       onScreen(registerClient),
			msgs:        []tea.Msg{clientRegisteredMsg{err: errors.New("boom")}},
			wantScreen:  certManagement,
			wantMsgType: &errType,
			wantContain: "Error registering client",
		},
	})

	t.Run("all clients loaded fills the registered list", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		m.activeScreen = certManagement
		next, _ := m.Update(allClientsLoadedMsg{clients: []*pb.Client{{Name: "svc", Status: "active"}}})
		got := next.(*model)
		if len(got.registeredClients) != 1 || got.registeredClients[0].name != "svc" {
			t.Errorf("registeredClients = %+v", got.registeredClients)
		}
	})
}

func TestUpdateUnlockFlow(t *testing.T) {
	success, errType := msgSuccess, msgError
	runStepCases(t, []stepCase{
		{name: "unlock back", setup: onScreen(unlockScreen), msgs: []tea.Msg{BackMsg{}}, wantScreen: mainMenu},
		{
			name:        "wrong passphrase stays on the form",
			setup:       onScreen(unlockScreen),
			msgs:        []tea.Msg{unlockResultMsg{success: false}},
			wantScreen:  unlockScreen,
			wantMsg:     ptr("Unlock failed: Invalid passphrase"),
			wantMsgType: &errType,
			wantCmd:     true,
		},
		{
			name:        "successful unlock returns home",
			setup:       onScreen(unlockScreen),
			msgs:        []tea.Msg{unlockResultMsg{success: true}},
			wantScreen:  mainMenu,
			wantMsgType: &success,
			wantCmd:     true,
		},
	})
}

func TestUpdatePolicyFlow(t *testing.T) {
	// The outcome of a policy change is carried by the message type, which
	// the message bar draws as a glyph and a colour; the text holds no mark.
	success := msgSuccess
	runStepCases(t, []stepCase{
		{
			name:       "policies loaded opens the list",
			setup:      onScreen(policyManagement),
			msgs:       []tea.Msg{policiesLoadedMsg{policies: []policyListItem{{clientName: "svc", ruleCount: 1}}}},
			wantScreen: listPolicies,
			wantMsg:    ptr("Loaded 1 policies"),
		},
		{
			name:       "policy list esc returns and clears message",
			setup:      func(m *model) { m.activeScreen = listPolicies; m.statusMessage = "x" },
			msgs:       []tea.Msg{keyEsc},
			wantScreen: policyManagement,
			wantMsg:    ptr(""),
		},
		{name: "view policy b returns to list", setup: onScreen(viewPolicy), msgs: []tea.Msg{runeKey("b")}, wantScreen: listPolicies},
		{
			name: "select client esc clears the pending operation",
			setup: func(m *model) {
				m.activeScreen = selectPolicyClient
				m.selectedClientName = "x"
				m.policyOperation = "edit"
			},
			msgs:       []tea.Msg{keyEsc},
			wantScreen: policyManagement,
			wantMsg:    ptr(""),
		},
		{
			name:       "single client auto-selects for create",
			setup:      onScreen(selectPolicyClient),
			msgs:       []tea.Msg{clientsForPolicyMsg{clients: []string{"svc"}, operation: "create"}},
			wantScreen: selectPolicyClient,
			wantMsg:    ptr("Loading policy for 'svc'..."),
			wantCmd:    true,
		},
		{
			name:       "policy loaded for view opens the detail",
			setup:      func(m *model) { m.activeScreen = selectPolicyClient; m.policyOperation = "view" },
			msgs:       []tea.Msg{policyLoadedMsg{policy: testPolicy("svc")}},
			wantScreen: viewPolicy,
			wantMsg:    ptr("Viewing policy for 'svc'"),
		},
		{name: "create policy esc without editor", setup: onScreen(createPolicy), msgs: []tea.Msg{keyEsc}, wantScreen: policyManagement, wantMsg: ptr("")},
		{
			name:        "policy saved after create",
			setup:       onScreen(createPolicy),
			msgs:        []tea.Msg{policySavedMsg{clientName: "svc"}},
			wantScreen:  policyManagement,
			wantMsg:     ptr("Policy created for 'svc'"),
			wantMsgType: &success,
		},
		{name: "edit policy esc without editor", setup: onScreen(editPolicy), msgs: []tea.Msg{keyEsc}, wantScreen: policyManagement},
		{name: "delete policy esc", setup: onScreen(deletePolicy), msgs: []tea.Msg{keyEsc}, wantScreen: policyManagement},
		{
			name:        "policy deleted",
			setup:       onScreen(deletePolicy),
			msgs:        []tea.Msg{policyDeletedMsg{clientName: "svc"}},
			wantScreen:  policyManagement,
			wantMsg:     ptr("Policy deleted for 'svc'"),
			wantMsgType: &success,
		},
		{name: "export esc", setup: onScreen(policyExport), msgs: []tea.Msg{keyEsc}, wantScreen: policyManagement},
	})
}

func TestUpdateGlobalMessages(t *testing.T) {
	t.Run("tick schedules a status check", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		m.activeScreen = mainMenu
		next, cmd := m.Update(time.Time{})
		if cmd == nil {
			t.Error("expected a command")
		}
		if next.(*model).activeScreen != mainMenu {
			t.Error("screen changed on tick")
		}
	})

	t.Run("window size is stored", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		next, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
		got := next.(*model)
		if got.width != 100 || got.height != 30 {
			t.Errorf("size = %dx%d, want 100x30", got.width, got.height)
		}
	})
}

// TestScreenSpecsHaveUpdate: every registered screen must have a handler.
func TestScreenSpecsHaveUpdate(t *testing.T) {
	for _, s := range registeredScreens() {
		if screenSpecs[s].update == nil {
			t.Errorf("screen %d has no update handler", s)
		}
	}
}

// TestQuitKeyNotStolenFromTextEntry guards against the global quit binding
// swallowing a literal "q" typed into a form field or a list filter: only
// ctrl+c may quit while a screen is capturing text.
func TestQuitKeyNotStolenFromTextEntry(t *testing.T) {
	textScreens := []screen{addRecord, createCerts, registerClient, createPolicy, editPolicy, unlockScreen}
	for _, s := range textScreens {
		t.Run(fmt.Sprintf("screen_%d_q_falls_through", s), func(t *testing.T) {
			m := newTestModel(t, 80, 24)
			m.activeScreen = s
			handled, _, cmd := m.handleGlobal(runeKey("q"))
			if handled || cmd != nil || m.quitting {
				t.Errorf("q on a text-entry screen: handled=%v cmd!=nil=%v quitting=%v, want it passed to the screen", handled, cmd != nil, m.quitting)
			}
		})
		t.Run(fmt.Sprintf("screen_%d_ctrl_c_quits", s), func(t *testing.T) {
			m := newTestModel(t, 80, 24)
			m.activeScreen = s
			handled, _, cmd := m.handleGlobal(keyCtrlC)
			if !handled || cmd == nil || !m.quitting {
				t.Errorf("ctrl+c on a text-entry screen: handled=%v cmd!=nil=%v quitting=%v, want quit", handled, cmd != nil, m.quitting)
			}
		})
	}

	t.Run("q reaches the focused form field", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		m.activeScreen = createCerts
		m.certForm.Init()
		next, _ := m.Update(runeKey("q"))
		m = next.(*model)
		if m.quitting {
			t.Fatal("typing q in the certificate form quit the TUI")
		}
		if m.activeScreen != createCerts {
			t.Errorf("screen = %v, want createCerts", m.activeScreen)
		}
		// The form writes each keystroke through to its bound value.
		if m.caName != "q" {
			t.Errorf("caName = %q, want %q", m.caName, "q")
		}
	})

	t.Run("q while filtering the policy list", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		seedFixtures(m)
		m.activeScreen = listPolicies
		next, _ := m.Update(runeKey("/"))
		m = next.(*model)
		if m.policyListView.FilterState() != list.Filtering {
			t.Skip("policy list did not enter filter mode with this fixture")
		}
		next, _ = m.Update(runeKey("q"))
		if next.(*model).quitting {
			t.Error("typing q in the policy list filter quit the TUI")
		}
	})

	t.Run("b, esc and enter belong to the policy list filter", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		seedFixtures(m)
		m.activeScreen = listPolicies
		next, _ := m.Update(runeKey("/"))
		m = next.(*model)
		if m.policyListView.FilterState() != list.Filtering {
			t.Fatal("policy list did not enter filter mode")
		}
		next, _ = m.Update(runeKey("b"))
		m = next.(*model)
		if m.activeScreen != listPolicies {
			t.Fatalf("typing b in the filter left the screen: %v", m.activeScreen)
		}
		if got := m.policyListView.FilterValue(); got != "b" {
			t.Errorf("filter = %q, want %q", got, "b")
		}
		next, cmd := m.Update(keyEnter)
		m = next.(*model)
		if m.policyOperation == "view" || strings.Contains(m.statusMessage, "Loading policy") {
			t.Error("enter while filtering opened a policy instead of applying the filter")
		}
		_ = cmd
		next, _ = m.Update(runeKey("/"))
		m = next.(*model)
		next, _ = m.Update(keyEsc)
		m = next.(*model)
		if m.activeScreen != listPolicies {
			t.Errorf("esc while filtering left the screen: %v", m.activeScreen)
		}
		if m.policyListView.FilterState() == list.Filtering {
			t.Error("esc did not cancel the filter")
		}
		// Outside filter mode b still goes back.
		m.policyListView.ResetFilter()
		next, _ = m.Update(runeKey("b"))
		if got := next.(*model).activeScreen; got != policyManagement {
			t.Errorf("b outside the filter: screen = %v, want policyManagement", got)
		}
	})

	t.Run("q still quits on a menu", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		m.activeScreen = dataManagement
		if handled, _, cmd := m.handleGlobal(runeKey("q")); !handled || cmd == nil || !m.quitting {
			t.Error("q no longer quits on a menu screen")
		}
	})
}
