package tui

import (
	"fmt"
	"os"
	"path/filepath"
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

// TestFrameMessageBarIsBounded: however long a message is, the frame keeps
// its height and its chrome, the message bar stays within its cap, and a
// message that was cut says so.
func TestFrameMessageBarIsBounded(t *testing.T) {
	long := strings.Repeat("line\n", 30)
	for _, sz := range [][2]int{{120, 40}, {80, 24}, {60, 18}, {40, 12}, {minFrameWidth, minFrameHeight}} {
		t.Run(fmt.Sprintf("%dx%d", sz[0], sz[1]), func(t *testing.T) {
			m := newTestModel(t, sz[0], sz[1])
			m.daemonStatus = DaemonStatusLocked
			m.activeScreen = certManagement
			m.setError(long)
			out := m.View()
			assertFits(t, out, sz[0], sz[1])

			rows := strings.Split(out, "\n")
			if !strings.Contains(rows[0], "LOCKED") {
				t.Errorf("the header lost the status: %q", rows[0])
			}
			if !strings.Contains(rows[len(rows)-1], "navigate") {
				t.Errorf("the help bar is gone: %q", rows[len(rows)-1])
			}
			if got, limit := m.messageRows(), m.messageCap(); got != limit {
				t.Errorf("message bar is %d rows, want the cap of %d", got, limit)
			}
			if m.messageCap() > (sz[1]-frameChromeRows)/2 && m.messageCap() != minMessageCap {
				t.Errorf("cap %d leaves the body less than half of the frame", m.messageCap())
			}
			if !strings.Contains(out, "more lines") {
				t.Error("a cut message must say that it was cut")
			}
		})
	}
}

// TestFrameShowsWholeExistingCAMessage: the existing-CA refusal is the
// longest and the most important message of the TUI. On a terminal of
// ordinary size every part of it is on screen: the directory, both commands
// with --output-dir, and what --force does.
func TestFrameShowsWholeExistingCAMessage(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "certs")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"ca.crt", "ca.key"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// squash removes every blank, so a string that was wrapped still matches.
	squash := func(s string) string { return strings.Join(strings.Fields(s), "") }

	for _, sz := range [][2]int{{140, 40}, {100, 30}} {
		t.Run(fmt.Sprintf("%dx%d", sz[0], sz[1]), func(t *testing.T) {
			m := newCertsTestModel()
			m = send(m, tea.WindowSizeMsg{Width: sz[0], Height: sz[1]}, tea.KeyMsg{Type: tea.KeyEnter})
			m.activeScreen = certManagement
			m.generateCerts(dir, "Test CA", "localhost", "gaia_client")
			if m.statusMessageType != msgError {
				t.Fatalf("status type = %v, want msgError", m.statusMessageType)
			}
			m = send(m, tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
			out := m.View()
			assertFits(t, out, sz[0], sz[1])
			if strings.Contains(out, "more lines") {
				t.Fatalf("the refusal was cut:\n%s", out)
			}

			// The message rows, without the banner's edge and glyph columns.
			rows := strings.Split(plain(out), "\n")
			var text strings.Builder
			for _, row := range rows[len(rows)-1-m.messageRows() : len(rows)-1] {
				text.WriteString(string([]rune(row)[bannerPrefix:]))
			}
			got := squash(text.String())
			for _, want := range []string{
				"A CA already exists in " + dir + " (ca.crt, ca.key), so no certificates were generated.",
				"Choose another output directory, or issue certificates from that CA with:",
				"gaia certs create-server <hostname> --output-dir " + dir,
				"To replace the CA deliberately (--force replaces the CA and invalidates every certificate issued from it):",
				"gaia certs generate --force --output-dir " + dir,
			} {
				if !strings.Contains(got, squash(want)) {
					t.Errorf("the frame does not show %q\n%s", want, out)
				}
			}
			if squash(m.statusMessage) != got {
				t.Errorf("the message bar shows something other than the message:\n%q\n%q", got, squash(m.statusMessage))
			}
		})
	}
}

// TestFrameBodyKeepsColumnEdge: every row of a screen's body starts at the
// column's left edge or right of it, on every screen. A row centred on its
// own (a form's error line, a list's footer) would start left of it.
func TestFrameBodyKeepsColumnEdge(t *testing.T) {
	for _, s := range registeredScreens() {
		for _, sz := range [][2]int{{140, 40}, {100, 30}, {80, 24}} {
			t.Run(fmt.Sprintf("screen%d/%dx%d", s, sz[0], sz[1]), func(t *testing.T) {
				m := newTestModel(t, sz[0], sz[1])
				m.daemonStatus = DaemonStatusUnlocked
				seedFixtures(m)
				m.activeScreen = s
				m = send(m, tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
				lay := m.layoutFor(screenSpecs[s].fill)

				rows := strings.Split(plain(m.View()), "\n")
				body := rows[2 : len(rows)-2]
				title := body[lay.top]
				if got := len(title) - len(strings.TrimLeft(title, " ")); got != lay.left {
					t.Errorf("heading starts at column %d, want %d: %q", got, lay.left, title)
				}
				if !strings.Contains(title, screenSpecs[s].title) {
					t.Errorf("row %d is not the heading %q: %q", lay.top, screenSpecs[s].title, title)
				}
				for i, row := range body {
					if strings.TrimSpace(row) == "" {
						continue
					}
					if indent := len(row) - len(strings.TrimLeft(row, " ")); indent < lay.left {
						t.Errorf("body row %d starts at column %d, left of the column edge %d: %q", i, indent, lay.left, row)
					}
				}
			})
		}
	}
}

// TestHelpFollowsMode: the help bar names the keys of what the screen is
// doing right now, not of the list underneath a dialog.
func TestHelpFollowsMode(t *testing.T) {
	item := secretItem{client: "c", namespace: "ns", id: "k", value: "v"}
	tests := []struct {
		name    string
		setup   func(m *model)
		want    []string
		wantNot []string
	}{
		{
			name:  "record list",
			setup: func(m *model) { m.activeScreen = listRecords },
			want:  []string{"enter edit", "d/del delete", "tab clients"},
		},
		{
			name: "record list while it loads",
			setup: func(m *model) {
				m.activeScreen = listRecords
				m.inspector.loading = true
			},
			want:    []string{"b/esc back"},
			wantNot: []string{"edit", "delete", "filter"},
		},
		{
			name: "edit dialog over the record list",
			setup: func(m *model) {
				m.activeScreen = listRecords
				m.inspector.secretsList.SetItems([]list.Item{item})
				m.inspector.startEditing()
			},
			want:    []string{"enter save", "esc cancel"},
			wantNot: []string{"filter", "delete"},
		},
		{
			name: "delete dialog over the record list",
			setup: func(m *model) {
				m.activeScreen = listRecords
				m.inspector.secretsList.SetItems([]list.Item{item})
				m.inspector.startDeleting()
			},
			want:    []string{"y confirm", "n/esc cancel"},
			wantNot: []string{"filter", "edit"},
		},
		{
			name: "client pane of the record list",
			setup: func(m *model) {
				m.activeScreen = listRecords
				m.inspector.focusedPane = clientsPane
			},
			want:    []string{"choose client"},
			wantNot: []string{"delete"},
		},
		{
			name: "policy list while filtering",
			setup: func(m *model) {
				seedFixtures(m)
				m.activeScreen = listPolicies
				m.Update(runeKey("/"))
			},
			want:    []string{"enter apply", "esc cancel"},
			wantNot: []string{"b/esc back"},
		},
		{
			name: "policy editor, template step",
			setup: func(m *model) {
				seedFixtures(m)
				m.activeScreen = createPolicy
			},
			want:    []string{"enter select", "esc cancel"},
			wantNot: []string{"save policy"},
		},
		{
			name: "policy editor, rule step",
			setup: func(m *model) {
				seedFixtures(m)
				m.policyEditorModel.step = 2
				m.policyEditorModel.form = m.policyEditorModel.Init()
				m.activeScreen = editPolicy
			},
			want:    []string{"enter add rule", "esc save policy"},
			wantNot: []string{"esc cancel"},
		},
		{
			name:    "policy detail has no filter",
			setup:   func(m *model) { seedFixtures(m); m.activeScreen = viewPolicy },
			want:    []string{"scroll", "b/esc back"},
			wantNot: []string{"filter"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel(t, 120, 40)
			tt.setup(m)
			rows := strings.Split(plain(m.View()), "\n")
			help := rows[len(rows)-1]
			for _, want := range tt.want {
				if !strings.Contains(help, want) {
					t.Errorf("help bar lacks %q: %q", want, help)
				}
			}
			for _, not := range tt.wantNot {
				if strings.Contains(help, not) {
					t.Errorf("help bar must not offer %q here: %q", not, help)
				}
			}
		})
	}
}

// TestPolicyDeleteDialogAsksItsQuestion: the confirmation for deleting a
// policy shows what is about to be deleted before the admin answers.
func TestPolicyDeleteDialogAsksItsQuestion(t *testing.T) {
	m := newTestModel(t, 100, 30)
	m.activeScreen = selectPolicyClient
	m.policyOperation = "delete"
	m = send(m, policyLoadedMsg{policy: testPolicy("svc")})
	if m.activeScreen != deletePolicy {
		t.Fatalf("screen = %v, want deletePolicy", m.activeScreen)
	}
	out := plain(m.View())
	assertFits(t, out, 100, 30)
	for _, want := range []string{"Delete policy for 'svc'?", "This will remove 1 rules and deny all access.", "Yes, delete", "No, cancel"} {
		if !strings.Contains(out, want) {
			t.Errorf("the dialog does not show %q:\n%s", want, out)
		}
	}
}

// TestMenusKeepEveryEntryInView: at the usual terminal sizes every entry of
// every menu is on screen; a short terminal tightens the rows instead of
// hiding entries behind pages.
func TestMenusKeepEveryEntryInView(t *testing.T) {
	for _, sz := range [][2]int{{120, 40}, {100, 30}, {80, 24}, {60, 18}} {
		m := newTestModel(t, sz[0], sz[1])
		m.daemonStatus = DaemonStatusUnlocked
		for s, l := range m.menus() {
			m.activeScreen = s
			out := plain(m.View())
			for _, it := range l.Items() {
				if title := it.(menuItem).title; !strings.Contains(out, title) {
					t.Errorf("%dx%d screen %d: entry %q is not on screen", sz[0], sz[1], s, title)
				}
			}
			if l.Paginator.TotalPages != 1 {
				t.Errorf("%dx%d screen %d: menu has %d pages", sz[0], sz[1], s, l.Paginator.TotalPages)
			}
		}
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

// TestClientTableStatusColumn: the status column is shown when the daemon
// reports a status for at least one client, and left out when it reports
// none, so the table never carries a column of blanks.
func TestClientTableStatusColumn(t *testing.T) {
	tests := []struct {
		name       string
		clients    []registeredClientItem
		wantStatus bool
		want       []string
	}{
		{
			name:       "no status reported",
			clients:    []registeredClientItem{{name: "web-app", timeCreated: "2026-12-20T10:46:50Z"}, {name: "common", timeCreated: "not a time"}},
			wantStatus: false,
			want:       []string{"NAME", "CREATED (UTC)", "web-app", "2026-12-20 10:46", "not a time"},
		},
		{
			name:       "status reported",
			clients:    []registeredClientItem{{name: "web-app", status: "active"}, {name: "old", status: "revoked"}, {name: "odd"}},
			wantStatus: true,
			want:       []string{"NAME", "STATUS", "active", "revoked"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel(t, 100, 30)
			m.registeredClients = tt.clients
			m.activeScreen = listClients
			out := plain(m.View())
			assertFits(t, out, 100, 30)
			if got := strings.Contains(out, "STATUS"); got != tt.wantStatus {
				t.Errorf("status column shown = %v, want %v", got, tt.wantStatus)
			}
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("table lacks %q:\n%s", want, out)
				}
			}
			if !strings.Contains(out, countLabel(len(tt.clients), "client", "clients")) {
				t.Errorf("the heading does not count the clients")
			}
		})
	}
}
