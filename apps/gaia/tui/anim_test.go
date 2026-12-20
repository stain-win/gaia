package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/stain-win/gaia/apps/gaia/config"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// newStillModel returns a model built with animations switched off, sized
// w x h. It starts on the main menu: there is no splash to skip.
func newStillModel(t *testing.T, w, h int) *model {
	t.Helper()
	t.Setenv(noMotionEnvVars[0], "1")
	m := initialModel(&config.Config{})
	updated, _ := m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return updated.(*model)
}

// newMovingModel returns a model with animations on, past the splash.
func newMovingModel(t *testing.T, w, h int) *model {
	t.Helper()
	m := newTestModel(t, w, h)
	if !m.anim.motion {
		t.Fatal("animations are off in a test model: TestMain must clear the switches")
	}
	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(*model)
	if m.activeScreen != mainMenu {
		t.Fatalf("screen = %v after skipping the splash, want mainMenu", m.activeScreen)
	}
	return m
}

// settle plays the animation tick until nothing moves, checking that every
// frame fits the terminal. It returns the number of frames played.
func settle(t *testing.T, m *model) int {
	t.Helper()
	for frame := 0; frame < 20*uiFPS; frame++ {
		assertFits(t, m.View(), m.width, m.height)
		if !m.animating() {
			if m.anim.ticking {
				// The pending tick finds nothing to do and must not renew.
				if _, cmd := m.Update(uiTickMsg{}); cmd != nil {
					t.Fatalf("frame %d: a settled TUI scheduled another tick", frame)
				}
			}
			return frame
		}
		if !m.anim.ticking {
			t.Fatalf("frame %d: something is animating but no tick is scheduled", frame)
		}
		if _, cmd := m.Update(uiTickMsg{}); cmd == nil && m.animating() {
			t.Fatalf("frame %d: the tick stopped while something still animates", frame)
		}
	}
	t.Fatal("the animations did not settle within 20 seconds")
	return 0
}

func TestMotionEnabled(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"unset", "", true},
		{"one", "1", false},
		{"true", "true", false},
		{"any other text", "please", false},
		{"zero", "0", true},
		{"false", "false", true},
		{"off", " OFF ", true},
		{"no", "no", true},
	}
	for _, env := range noMotionEnvVars {
		for _, tt := range tests {
			t.Run(env+"/"+tt.name, func(t *testing.T) {
				t.Setenv(env, tt.value)
				if got := motionEnabled(); got != tt.want {
					t.Errorf("%s=%q: motionEnabled() = %v, want %v", env, tt.value, got, tt.want)
				}
			})
		}
	}
}

// TestNoMotionSkipsSplash: with the switch on there is no splash, and the
// first frame is the main menu.
func TestNoMotionSkipsSplash(t *testing.T) {
	for _, env := range noMotionEnvVars {
		t.Run(env, func(t *testing.T) {
			t.Setenv(env, "1")
			m := initialModel(&config.Config{})
			if m.splash != nil || !m.splashComplete || m.activeScreen != mainMenu {
				t.Fatalf("splash = %v, complete = %v, screen = %v; want no splash on the main menu",
					m.splash != nil, m.splashComplete, m.activeScreen)
			}
			if m.Init() == nil {
				t.Fatal("Init must still start the status check")
			}
			m = send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
			out := m.View()
			assertFits(t, out, 80, 24)
			if !strings.Contains(out, "Main Menu") {
				t.Errorf("the first frame is not the main menu:\n%s", out)
			}
			// A stray splash tick must not bring the splash back.
			if _, cmd := m.Update(animationTickMsg{}); cmd != nil || m.activeScreen != mainMenu {
				t.Errorf("a splash tick changed a TUI without a splash")
			}
		})
	}
}

// scenario is a state change that starts one of the animations.
type scenario struct {
	name  string
	setup func(m *model)
	msgs  []tea.Msg
	// moves reports whether the animation is expected to play frames.
	moves bool
}

func scenarios() []scenario {
	return []scenario{
		{
			name:  "status pill turns to unlocked",
			setup: withStatus(mainMenu, DaemonStatusLocked),
			msgs:  []tea.Msg{statusUpdatedMsg{status: DaemonStatusUnlocked}},
			moves: true,
		},
		{
			name:  "status pill pulses on going offline",
			setup: withStatus(mainMenu, DaemonStatusUnlocked),
			msgs:  []tea.Msg{statusUpdatedMsg{status: DaemonStatusOffline}},
			moves: true,
		},
		{
			name:  "first status report does not animate the pill",
			msgs:  []tea.Msg{statusUpdatedMsg{status: DaemonStatusLocked}},
			moves: false,
		},
		{
			name:  "selection bar glides down the menu",
			setup: onScreen(policyManagement),
			msgs:  []tea.Msg{keyDown, keyDown, keyDown},
			moves: true,
		},
		{
			name:  "selection bar glides back up",
			setup: func(m *model) { m.activeScreen = policyManagement; m.policyMenu.Select(4) },
			msgs:  []tea.Msg{tea.KeyMsg{Type: tea.KeyUp}},
			moves: true,
		},
		{
			name:  "message banner settles",
			setup: withStatus(dataManagement, DaemonStatusUnlocked),
			msgs:  []tea.Msg{clientsLoadedMsg{err: errors.New("boom")}},
			moves: true,
		},
		{
			name:  "unlock form shakes on a wrong passphrase",
			setup: onScreen(unlockScreen),
			msgs:  []tea.Msg{unlockResultMsg{success: false}},
			moves: true,
		},
		{
			name:  "busy globe turns until the reply arrives",
			setup: withStatus(dataManagement, DaemonStatusUnlocked),
			msgs:  []tea.Msg{keyEnter},
			moves: true,
		},
	}
}

// TestAnimationsSettleToStillFrame is the contract of every animation: each
// frame fits the terminal, the tick stops, and the frame it stops on is the
// frame a TUI with animations off draws for the same state.
func TestAnimationsSettleToStillFrame(t *testing.T) {
	for _, sz := range [][2]int{{100, 30}, {80, 24}, {60, 18}, {40, 12}} {
		for _, sc := range scenarios() {
			t.Run(fmt.Sprintf("%dx%d/%s", sz[0], sz[1], sc.name), func(t *testing.T) {
				moving := newMovingModel(t, sz[0], sz[1])
				still := newStillModel(t, sz[0], sz[1])
				for _, m := range []*model{moving, still} {
					if sc.setup != nil {
						sc.setup(m)
					}
				}
				moving, still = send(moving, sc.msgs...), send(still, sc.msgs...)

				if still.animating() || still.anim.ticking {
					t.Fatal("a TUI with animations off is animating")
				}
				if got := moving.animating(); got != sc.moves {
					t.Fatalf("animating = %v, want %v", got, sc.moves)
				}

				if moving.busy {
					// Busy work has no end of its own: it turns until the
					// reply replaces the message.
					for i := 0; i < 2*uiFPS; i++ {
						assertFits(t, moving.View(), moving.width, moving.height)
						if _, cmd := moving.Update(uiTickMsg{}); cmd == nil {
							t.Fatalf("tick %d: the busy globe stopped before the reply", i)
						}
					}
					reply := clientsLoadedMsg{err: errors.New("boom")}
					moving, still = send(moving, reply), send(still, reply)
				}

				frames := settle(t, moving)
				if sc.moves && frames == 0 {
					t.Error("the animation played no frame")
				}
				if frames > 2*uiFPS {
					t.Errorf("the animation ran for %d frames, over two seconds", frames)
				}
				if got, want := moving.View(), still.View(); got != want {
					t.Errorf("the settled frame differs from the still frame\n--- settled ---\n%s\n--- still ---\n%s", got, want)
				}
			})
		}
	}
}

// TestNoMotionNeverTicks: with animations off no state change schedules the
// animation tick, and a stray tick is answered with nothing.
func TestNoMotionNeverTicks(t *testing.T) {
	for _, sc := range scenarios() {
		t.Run(sc.name, func(t *testing.T) {
			m := newStillModel(t, 80, 24)
			if sc.setup != nil {
				sc.setup(m)
			}
			m = send(m, sc.msgs...)
			if m.anim.ticking || m.animating() {
				t.Fatalf("ticking = %v, animating = %v; want neither", m.anim.ticking, m.animating())
			}
			before := m.View()
			if _, cmd := m.Update(uiTickMsg{}); cmd != nil {
				t.Error("a stray tick scheduled another one")
			}
			if m.View() != before {
				t.Error("a stray tick changed the frame")
			}
		})
	}
}

// TestIdleSchedulesNoTick: a settled TUI with animations on does not tick
// either. Keys that change nothing visible must not start one.
func TestIdleSchedulesNoTick(t *testing.T) {
	m := newMovingModel(t, 80, 24)
	for _, msg := range []tea.Msg{
		tea.WindowSizeMsg{Width: 90, Height: 28},
		tea.KeyMsg{Type: tea.KeyUp}, // already on the first entry
		statusUpdatedMsg{status: ""},
		runeKey("x"),
	} {
		if _, cmd := m.Update(msg); cmd != nil {
			t.Errorf("%T scheduled a command on a settled TUI", msg)
		}
		if m.anim.ticking {
			t.Fatalf("%T left a tick pending", msg)
		}
	}
}

// TestOneTickChain: several animations share one tick. A second state change
// while a tick is pending does not schedule a second chain.
func TestOneTickChain(t *testing.T) {
	m := newMovingModel(t, 80, 24)
	m.activeScreen = policyManagement
	m = send(m, keyDown)
	if !m.anim.ticking {
		t.Fatal("the glide scheduled no tick")
	}
	m = send(m, statusUpdatedMsg{status: DaemonStatusLocked}, statusUpdatedMsg{status: DaemonStatusUnlocked})
	if !m.anim.pill.active() || !m.anim.glide.active() {
		t.Fatal("expected the glide and the pill transition to run together")
	}
	if cmd := m.ensureTick(); cmd != nil {
		t.Error("a second tick was scheduled while one is pending")
	}
	settle(t, m)
}

// TestStatusPillKeepsItsWidth: a transition changes the glyph and the fill of
// the pill, never its size or its text, so the header never moves.
func TestStatusPillKeepsItsWidth(t *testing.T) {
	tests := []struct {
		name     string
		from, to string
		wantText string
	}{
		{"unlock", DaemonStatusLocked, DaemonStatusUnlocked, "UNLOCKED"},
		{"offline", DaemonStatusUnlocked, DaemonStatusOffline, "OFFLINE"},
		{"offline from locked", DaemonStatusLocked, DaemonStatusStopped, "OFFLINE"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newMovingModel(t, 80, 24)
			m = send(m, statusUpdatedMsg{status: tt.from}, statusUpdatedMsg{status: tt.to})
			if !m.anim.pill.active() {
				t.Fatal("the transition did not start")
			}
			rest := lipgloss.Width(statusBadge(tt.to))
			glyphs := map[string]bool{}
			for m.anim.pill.active() {
				pill := m.statusPill()
				if got := lipgloss.Width(pill); got != rest {
					t.Fatalf("frame %d: pill is %d wide, want %d", m.anim.pill.frame, got, rest)
				}
				if !strings.Contains(pill, tt.wantText) {
					t.Fatalf("frame %d: pill %q does not say %s", m.anim.pill.frame, pill, tt.wantText)
				}
				header := m.renderHeader(80)
				if lipgloss.Width(header) != 80 || lipgloss.Height(header) != 1 {
					t.Fatalf("frame %d: header is %dx%d", m.anim.pill.frame, lipgloss.Width(header), lipgloss.Height(header))
				}
				glyphs[string([]rune(strings.TrimSpace(plain(pill)))[0])] = true
				m.Update(uiTickMsg{})
			}
			if m.statusPill() != statusBadge(tt.to) {
				t.Error("the pill did not come to rest on the plain badge")
			}
			if tt.name == "unlock" && len(glyphs) < 4 {
				t.Errorf("the unlock turn showed only %d glyphs", len(glyphs))
			}
		})
	}
}

func TestGlideSpan(t *testing.T) {
	tests := []struct {
		name     string
		from, to barSpan
	}{
		{"down one entry", barSpan{0, 2}, barSpan{3, 5}},
		{"up one entry", barSpan{6, 8}, barSpan{3, 5}},
		{"down three compact entries", barSpan{0, 1}, barSpan{3, 4}},
		{"no move", barSpan{3, 5}, barSpan{3, 5}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lo, hi := min(tt.from.top, tt.to.top), max(tt.from.bottom, tt.to.bottom)
			stretched := false
			for frame := 0; frame <= glideFrames; frame++ {
				got := glideSpan(tt.from, tt.to, float64(frame)/glideFrames)
				if got.top < lo || got.bottom > hi || got.bottom <= got.top {
					t.Fatalf("frame %d: span %+v leaves [%d, %d)", frame, got, lo, hi)
				}
				if got.bottom-got.top > tt.to.bottom-tt.to.top {
					stretched = true
				}
			}
			if got := glideSpan(tt.from, tt.to, 0); got != tt.from {
				t.Errorf("start = %+v, want %+v", got, tt.from)
			}
			if got := glideSpan(tt.from, tt.to, 1); got != tt.to {
				t.Errorf("end = %+v, want %+v", got, tt.to)
			}
			if tt.from != tt.to && !stretched {
				t.Error("the bar never stretched across the gap")
			}
		})
	}
}

// TestGlideDoesNotCrossScreens: the glide belongs to one menu. Opening
// another screen, or a menu whose entries changed, puts the bar at rest.
func TestGlideDoesNotCrossScreens(t *testing.T) {
	m := newMovingModel(t, 80, 24)
	m = send(m, keyDown)
	if !m.anim.glide.active() {
		t.Fatal("moving down the main menu started no glide")
	}
	m = send(m, keyEnter)
	if m.activeScreen != accessManagement || m.anim.glide.active() {
		t.Errorf("screen = %v, glide = %v; want the access menu with the bar at rest", m.activeScreen, m.anim.glide.active())
	}
	settle(t, m)

	m.activeScreen = mainMenu
	m = send(m, statusUpdatedMsg{status: DaemonStatusLocked})
	if m.anim.glide.active() {
		t.Error("rebuilding the menu started a glide")
	}
}

// TestBusyBelongsToItsScreen: a busy message turns only while the admin stays
// on the screen that is waiting. Leaving it keeps the text, as before, but
// stops the globe, so a reply that never arrives cannot tick forever.
func TestBusyBelongsToItsScreen(t *testing.T) {
	m := newMovingModel(t, 80, 24)
	m.daemonStatus = DaemonStatusUnlocked
	m.activeScreen = dataManagement
	m = send(m, keyEnter)
	if !m.busy || m.statusMessage != "Loading clients..." {
		t.Fatalf("busy = %v, message = %q; want the loading message", m.busy, m.statusMessage)
	}
	if !strings.Contains(m.View(), spinnerCells(m.anim.frame)) {
		t.Error("the busy message does not show the globe")
	}
	m = send(m, runeKey("b"))
	if m.activeScreen != mainMenu {
		t.Fatalf("screen = %v, want mainMenu", m.activeScreen)
	}
	if m.busy || m.statusMessage != "Loading clients..." {
		t.Errorf("busy = %v, message = %q; want the text kept and the globe stopped", m.busy, m.statusMessage)
	}
	settle(t, m)
}

func TestStatusSetters(t *testing.T) {
	tests := []struct {
		name     string
		set      func(m *model)
		wantType messageType
		wantBusy bool
	}{
		{"info", func(m *model) { m.setInfo("x") }, msgInfo, false},
		{"busy", func(m *model) { m.setBusy("x") }, msgInfo, true},
		{"success", func(m *model) { m.setSuccess("x") }, msgSuccess, false},
		{"warning", func(m *model) { m.setWarning("x") }, msgWarning, false},
		{"error", func(m *model) { m.setError("x") }, msgError, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newTestModel(t, 80, 24)
			m.setBusy("earlier work")
			tt.set(m)
			if m.statusMessage != "x" || m.statusMessageType != tt.wantType || m.busy != tt.wantBusy {
				t.Errorf("message = %q, type = %v, busy = %v", m.statusMessage, m.statusMessageType, m.busy)
			}
			m.clearStatus()
			if m.statusMessage != "" || m.busy {
				t.Errorf("clearStatus left message %q, busy %v", m.statusMessage, m.busy)
			}
		})
	}
}

// TestInspectorLoadingState: the record inspector shows the globe from the
// moment it is opened until every client's secrets have arrived, and the tick
// runs only while it is on screen.
func TestInspectorLoadingState(t *testing.T) {
	m := newMovingModel(t, 80, 24)
	m.daemonStatus = DaemonStatusUnlocked
	m.activeScreen = dataManagement
	m = send(m, keyDown, keyEnter)
	if m.activeScreen != listRecords || !m.inspector.loading {
		t.Fatalf("screen = %v, loading = %v; want the inspector loading", m.activeScreen, m.inspector.loading)
	}
	if !m.animating() || !strings.Contains(m.View(), "Loading secrets") {
		t.Errorf("animating = %v; want the loading state on screen:\n%s", m.animating(), m.View())
	}

	m = send(m, allClientsLoadedMsg{clients: []*pb.Client{{Name: "svc"}}})
	if !m.inspector.loading {
		t.Fatal("loading ended before the secrets arrived")
	}
	m = send(m, secretsForClientLoadedMsg{clientName: "svc"})
	if m.inspector.loading {
		t.Fatal("loading did not end with the last client")
	}
	settle(t, m)
	if strings.Contains(m.View(), "Loading secrets") {
		t.Error("the loading state is still on screen")
	}
}

func TestErrText(t *testing.T) {
	rpc := status.Error(codes.Unauthenticated, "invalid passphrase")
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"plain error", errors.New("boom"), "boom"},
		{"gRPC status", rpc, "invalid passphrase"},
		{"wrapped gRPC status", fmt.Errorf("unlock: %w", rpc), "unlock: invalid passphrase"},
		{"gRPC status without a description", status.Error(codes.Unavailable, ""), status.Error(codes.Unavailable, "").Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errText(tt.err); got != tt.want {
				t.Errorf("errText = %q, want %q", got, tt.want)
			}
		})
	}
}
