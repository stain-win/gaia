package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/stain-win/gaia/apps/gaia/policy"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// creatingFor is the TUI after "Create New Policy" and the choice of svc.
func creatingFor(t *testing.T) *model {
	t.Helper()
	m := newTestModel(t, 100, 40)
	m.activeScreen = selectPolicyClient
	m.policyOperation = "create"
	m.selectedClientName = "svc"
	return m
}

// pressAndStopAtTheDaemon is deliver without the answer of a daemon, which a
// test does not have.
func pressAndStopAtTheDaemon(m *model, msgs ...tea.Msg) {
	for len(msgs) > 0 {
		msg := msgs[0]
		msgs = msgs[1:]
		if _, ok := msg.(policyLoadedMsg); ok {
			continue
		}
		next, cmd := m.Update(msg)
		*m = *next.(*model)
		msgs = append(msgs, cmdMsgs(cmd)...)
	}
}

var existingPolicy = policy.Policy{ClientName: "svc", Rules: []policy.PolicyRule{
	{Path: "svc/prod/*", Capabilities: []policy.Capability{"read"}},
	{Path: "common/*", Capabilities: []policy.Capability{"read"}},
}}

// Saving from the editor replaces the client's policy, so the editor must not
// open before the daemon has said whether there is one.
func TestCreatePolicy_AsksTheDaemonFirst(t *testing.T) {
	m := creatingFor(t)
	_, cmd := m.proceedWithSelectedClient()
	if m.activeScreen == createPolicy || cmd == nil {
		t.Errorf("screen = %v, command = %v: the editor opened without a look at the existing policy", m.activeScreen, cmd != nil)
	}
}

func TestCreatePolicy_WithoutAPolicyOpensTheEditor(t *testing.T) {
	m := creatingFor(t)
	m.Update(policyLoadedMsg{err: status.Error(codes.NotFound, "policy not found")})
	if m.activeScreen != createPolicy || m.policyEditorModel == nil || len(m.policyEditorModel.rules) != 0 {
		t.Errorf("screen = %v", m.activeScreen)
	}
}

func TestCreatePolicy_OtherErrorsDoNotOpenTheEditor(t *testing.T) {
	for _, code := range []codes.Code{codes.Internal, codes.Unavailable, codes.InvalidArgument} {
		m := creatingFor(t)
		m.Update(policyLoadedMsg{err: status.Error(code, "boom")})
		if m.activeScreen != policyManagement || m.statusMessageType != msgError {
			t.Errorf("%v: screen = %v, message %q", code, m.activeScreen, m.statusMessage)
		}
	}
}

func TestCreatePolicy_ExistingPolicyIsAskedAbout(t *testing.T) {
	ask := func(t *testing.T) *model {
		m := creatingFor(t)
		deliver(m, policyLoadedMsg{policy: existingPolicy})
		if m.activeScreen != selectPolicyClient {
			t.Fatalf("screen = %v, want the question", m.activeScreen)
		}
		if v := m.View(); !strings.Contains(v, "already has a policy") || !strings.Contains(v, "2 rules") {
			t.Fatalf("the question is not on screen:\n%s", v)
		}
		return m
	}

	t.Run("edit is the first choice and keeps the rules", func(t *testing.T) {
		m := ask(t)
		pressAndStopAtTheDaemon(m, keyEnter)
		if m.policyOperation != "edit" {
			t.Fatalf("operation = %q", m.policyOperation)
		}
		deliver(m, policyLoadedMsg{policy: existingPolicy})
		if m.activeScreen != editPolicy || len(m.policyEditorModel.rules) != 2 {
			t.Errorf("screen = %v", m.activeScreen)
		}
	})
	t.Run("replace starts from nothing", func(t *testing.T) {
		m := ask(t)
		deliver(m, runeKey("j"), keyEnter)
		if m.activeScreen != createPolicy || len(m.policyEditorModel.rules) != 0 {
			t.Errorf("screen = %v", m.activeScreen)
		}
	})
	t.Run("cancel goes back", func(t *testing.T) {
		m := ask(t)
		deliver(m, runeKey("j"), runeKey("j"), keyEnter)
		if m.activeScreen != policyManagement {
			t.Errorf("screen = %v", m.activeScreen)
		}
	})
}
