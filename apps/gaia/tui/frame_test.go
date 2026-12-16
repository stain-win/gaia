package tui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/policy"
)

// newTestModel returns a fresh model sized w x h. It stays on the splash
// screen; tests set activeScreen explicitly.
func newTestModel(t *testing.T, w, h int) *model {
	t.Helper()
	m := initialModel(&config.Config{})
	updated, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return updated.(*model)
}

// seedFixtures fills the sub-models so every screen has real content to draw.
func seedFixtures(m *model) {
	pol := policy.Policy{
		ClientName: "svc",
		Rules: []policy.PolicyRule{{
			Path:         "svc/*",
			Capabilities: []policy.Capability{policy.CapabilityRead},
			Description:  "own namespace",
		}},
	}
	m.policies = []policyListItem{{clientName: "svc", ruleCount: 1, summary: "own namespace"}}
	pw, ph := m.policyViewSize()
	m.policyListView = renderPolicyList(m.policies, pw, ph)
	m.selectedPolicy = newPolicyDetailModel(pol)
	m.selectedPolicy.setSize(pw, ph)
	m.registeredClients = []registeredClientItem{{name: "svc", status: "active", timeCreated: "2026-01-01T00:00:00Z"}}
	m.clients = []string{"svc", "other"}
	m.clientSelectorForm = createClientSelector(m.clients, "Select a client")
	m.policyEditorModel = newPolicyEditorModel("svc", nil)
	m.policyEditorModel.form = m.policyEditorModel.Init()
	m.policyDeleteModel = newPolicyDeleteModel("svc", pol)
}

// registeredScreens lists every screen that renders through the frame.
func registeredScreens() []screen {
	var out []screen
	for s := mainMenu; s < numScreens; s++ {
		out = append(out, s)
	}
	return out
}

func TestScreenSpecsComplete(t *testing.T) {
	for _, s := range registeredScreens() {
		spec, ok := screenSpecs[s]
		if !ok {
			t.Errorf("screen %d has no spec", s)
			continue
		}
		if len(spec.crumbs) == 0 {
			t.Errorf("screen %d has no crumbs", s)
		}
		if len(spec.help) == 0 {
			t.Errorf("screen %d has no help entries", s)
		}
		if spec.body == nil {
			t.Errorf("screen %d has no body renderer", s)
		}
	}
	if _, ok := screenSpecs[splashScreen]; ok {
		t.Error("the splash must stay outside the frame registry")
	}
}

func TestFrameFitsTerminal(t *testing.T) {
	sizes := [][2]int{{120, 40}, {80, 24}, {60, 20}, {40, 12}}
	for _, s := range registeredScreens() {
		for _, sz := range sizes {
			for _, fixtures := range []bool{false, true} {
				name := fmt.Sprintf("screen%d/%dx%d/fixtures=%v", s, sz[0], sz[1], fixtures)
				t.Run(name, func(t *testing.T) {
					w, h := sz[0], sz[1]
					m := newTestModel(t, w, h)
					m.daemonStatus = DaemonStatusUnlocked
					if fixtures {
						seedFixtures(m)
					}
					m.activeScreen = s
					out := m.View()

					if got := lipgloss.Height(out); got != h {
						t.Fatalf("height = %d, want %d", got, h)
					}
					for i, line := range strings.Split(out, "\n") {
						if lw := lipgloss.Width(line); lw > w {
							t.Fatalf("line %d is %d wide, terminal is %d: %q", i, lw, w, line)
						}
					}
					if w >= 60 {
						crumbs := screenSpecs[s].crumbs
						if last := crumbs[len(crumbs)-1]; !strings.Contains(out, last) {
							t.Errorf("output missing last crumb %q", last)
						}
						if !strings.Contains(out, "UNLOCKED") {
							t.Error("output missing status badge")
						}
					}
				})
			}
		}
	}
}

func TestFrameMultilineMessage(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.activeScreen = certManagement
	m.setSuccess("Client 'svc' registered successfully!\nCert: /tmp/c.crt\nKey: /tmp/c.key")
	out := m.View()
	if got := lipgloss.Height(out); got != 24 {
		t.Fatalf("height = %d, want 24", got)
	}
	if !strings.Contains(out, "Cert:") || !strings.Contains(out, "Key:") {
		t.Errorf("multi-line message not fully shown:\n%s", out)
	}
}

func TestFrameMessageCappedAtThreeRows(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.activeScreen = certManagement
	m.setError(strings.Repeat("line\n", 10))
	if got := lipgloss.Height(m.View()); got != 24 {
		t.Fatalf("height = %d, want 24", got)
	}
}

func TestFrameTooSmall(t *testing.T) {
	sizes := [][2]int{{1, 1}, {10, 4}, {29, 8}, {30, 7}, {29, 7}}
	for _, sz := range sizes {
		t.Run(fmt.Sprintf("%dx%d", sz[0], sz[1]), func(t *testing.T) {
			m := newTestModel(t, sz[0], sz[1])
			m.activeScreen = mainMenu
			out := m.View()
			if rows := lipgloss.Height(out); rows > sz[1] {
				t.Errorf("rows = %d, want at most %d", rows, sz[1])
			}
			for i, line := range strings.Split(out, "\n") {
				if lw := lipgloss.Width(line); lw > sz[0] {
					t.Errorf("line %d is %d wide, terminal is %d", i, lw, sz[0])
				}
			}
		})
	}
}

func TestFrameMinimumSizeRenders(t *testing.T) {
	m := newTestModel(t, minFrameWidth, minFrameHeight)
	m.activeScreen = mainMenu
	out := m.View()
	if strings.Contains(out, "too small") {
		t.Errorf("minimum size should render the frame, got:\n%s", out)
	}
	if got := lipgloss.Height(out); got != minFrameHeight {
		t.Errorf("height = %d, want %d", got, minFrameHeight)
	}
}

func TestHeaderStatusBadge(t *testing.T) {
	tests := []struct {
		status string
		want   string
	}{
		{"unlocked", "● UNLOCKED"},
		{"locked", "◐ LOCKED"},
		{"offline", "○ OFFLINE"},
		{"stopped", "○ OFFLINE"},
		{"starting", "○ OFFLINE"},
		{"", "○ UNKNOWN"},
		{"bogus", "○ UNKNOWN"},
	}
	for _, tt := range tests {
		t.Run(tt.status, func(t *testing.T) {
			m := newTestModel(t, 80, 24)
			m.daemonStatus = tt.status
			header := m.renderHeader(80)
			if !strings.Contains(header, tt.want) {
				t.Errorf("header for status %q = %q, want badge %q", tt.status, header, tt.want)
			}
			if lipgloss.Width(header) > 80 || lipgloss.Height(header) != 1 {
				t.Errorf("header must be one row of at most 80 cols, got %dx%d", lipgloss.Width(header), lipgloss.Height(header))
			}
		})
	}
}

func TestHeaderDropsVersionBeforeBadge(t *testing.T) {
	m := newTestModel(t, 80, 24)
	m.daemonStatus = DaemonStatusLocked
	for _, w := range []int{80, 40, 30, 20, 14} {
		header := m.renderHeader(w)
		if !strings.Contains(header, "LOCKED") {
			t.Errorf("width %d: badge missing from %q", w, header)
		}
		if lipgloss.Width(header) > w {
			t.Errorf("width %d: header is %d wide", w, lipgloss.Width(header))
		}
	}
}

// TestFrameNeverRendersSecretValue (T-1bb-01): the frame chrome and every
// non-inspector screen must never draw a secret value.
func TestFrameNeverRendersSecretValue(t *testing.T) {
	const sentinel = "S3NT1NEL-VALUE-DO-NOT-RENDER"
	for _, s := range registeredScreens() {
		t.Run(fmt.Sprintf("screen%d", s), func(t *testing.T) {
			m := newTestModel(t, 80, 24)
			m.daemonStatus = DaemonStatusUnlocked
			seedFixtures(m)
			item := secretItem{client: "c", namespace: "ns", id: "k", value: sentinel}
			m.inspector.allSecrets = append(m.inspector.allSecrets, item)
			m.inspector.secretsList.SetItems([]list.Item{item})
			m.activeScreen = s
			out := m.View()

			if s != listRecords {
				if strings.Contains(out, sentinel) {
					t.Fatalf("secret value rendered on screen %d", s)
				}
				return
			}
			rows := strings.Split(out, "\n")
			chrome := append(append([]string{}, rows[:2]...), rows[len(rows)-2:]...)
			if strings.Contains(strings.Join(chrome, "\n"), sentinel) {
				t.Fatal("secret value rendered in the frame chrome")
			}
		})
	}
}
