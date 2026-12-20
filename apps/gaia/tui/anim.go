package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

// anim.go is where the framed screens will animate. For now every screen is
// drawn still: the hooks the frame and the Update wrapper call are in place
// and each returns its resting value.

// uiFPS is the frame rate of the framed screens' animations.
const uiFPS = 30

// uiTickMsg advances the running animations by one frame.
type uiTickMsg time.Time

// animState is the animation state of the framed screens.
type animState struct {
	frame int // frames since the tick started; turns the loading globes

	// busyScreen is the screen a busy message was raised on; leaving it
	// stops the indicator (the reply will never reach the new screen).
	busyScreen screen
}

// uiState is what the Update wrapper compares before and after a message.
type uiState struct {
	screen  screen
	message string
	busy    bool
}

// snapshot captures the state the frame reacts to.
func (m *model) snapshot() uiState {
	return uiState{screen: m.activeScreen, message: m.statusMessage, busy: m.busy}
}

// react applies what a state change calls for. It runs after every message.
func (m *model) react(before uiState) {
	// A busy message belongs to the screen that raised it.
	if m.busy && (!before.busy || before.message != m.statusMessage) {
		m.anim.busyScreen = m.activeScreen
	}
	if m.busy && m.activeScreen != m.anim.busyScreen {
		m.busy = false
	}
}

// startShake marks a wrong passphrase on the active screen.
func (m *model) startShake() {}

// shakeOffset is the horizontal offset of the body on this frame; 0 at rest.
func (m *model) shakeOffset() int { return 0 }

// ensureTick schedules the animation tick when something is moving.
func (m *model) ensureTick() tea.Cmd { return nil }

// advance plays one frame of every running animation.
func (m *model) advance() tea.Cmd { return nil }

// menuSpan is the selection bar of the active menu on this frame.
func (m *model) menuSpan(l *list.Model) (barSpan, bool) {
	return menuBarRest(l, m.menuShapes[m.activeScreen])
}

// statusLook maps a daemon status to the text, glyph and colour of its pill.
// The mapping from status to text is what the admin relies on to know whether
// Gaia is locked.
func statusLook(status string) (text, glyph string, kind pillKind) {
	switch status {
	case DaemonStatusUnlocked:
		return "UNLOCKED", glyphOn, pillSuccess
	case DaemonStatusLocked:
		return "LOCKED", glyphHalf, pillWarning
	case DaemonStatusOffline, DaemonStatusStopped, DaemonStatusStarting:
		return "OFFLINE", glyphOff, pillDanger
	default:
		return "UNKNOWN", glyphOff, pillDanger
	}
}

// statusBadge renders the daemon status pill at rest.
func statusBadge(status string) string {
	text, glyph, kind := statusLook(status)
	return solidPill(glyph+" "+text, kind)
}

// statusPill renders the daemon status pill on this frame.
func (m *model) statusPill() string { return statusBadge(m.daemonStatus) }

// sparkle renders the two cells left of the status pill. They are blank at
// rest.
func (m *model) sparkle() string { return headerBarStyle.Render("  ") }

// bannerLook returns the glyph, the solid colour and the tinted surface of a
// message banner.
func bannerLook(t messageType) (glyph string, solid, surface paletteColor) {
	switch t {
	case msgError:
		return glyphError, colorDanger, colorDangerSurface
	case msgSuccess:
		return glyphSuccess, colorSuccess, colorSuccessSurface
	case msgWarning:
		return glyphWarning, colorWarning, colorWarningSurface
	default:
		return glyphOn, colorInfo, colorInfoSurface
	}
}

// bannerSurface is the banner background on this frame.
func (m *model) bannerSurface(_, surface paletteColor) paletteColor { return surface }
