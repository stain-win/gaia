package tui

import (
	"math"
	"os"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// anim.go holds the small animations of the framed screens. They share three
// rules:
//
//   - They are driven by one tick (uiTickMsg) that is scheduled only while
//     something is moving. A settled TUI schedules nothing.
//   - Each one is a clip: a frame counter that runs to its end and stops. At
//     rest a clip reports progress 1, and every renderer is written so that
//     progress 1 draws exactly the frame a TUI with animations off draws.
//   - They change colours, glyphs and positions inside rows that already
//     exist. No animation adds or removes a row, so every frame fits the
//     terminal exactly like the settled one.
//
// Animations are off when motionEnabled reports false; then no clip ever
// starts, the loading globes stand still and the splash is skipped.

const (
	// uiFPS is the frame rate of the framed screens' animations.
	uiFPS          = 30
	uiTickInterval = time.Second / uiFPS

	bannerFrames  = 8  // message banner settling into its tint, ~270ms
	unlockFrames  = 30 // status pill turning to UNLOCKED, 1s
	offlineFrames = 24 // status pill pulsing twice on going offline, 800ms
	glideFrames   = 5  // selection bar gliding to the next menu entry, ~170ms
)

// shakeOffsets is the horizontal offset, in cells, of the unlock form on each
// frame after a wrong passphrase: a short, damped head shake (~270ms). The
// last offset is 0, the resting position.
var shakeOffsets = [...]int{2, -2, 2, -2, 1, -1, 1, 0}

// noMotionEnvVars are the environment variables that turn animations off:
// the conventional reduced-motion requests. motionEnabled reads each of them
// by its literal name, so that the environment audit in the config package
// can see every read; a test keeps the two in step.
var noMotionEnvVars = [...]string{"NO_MOTION", "REDUCE_MOTION"}

// motionEnabled reports whether the TUI may animate. Any of noMotionEnvVars
// set to something other than an explicit "off" value disables it.
func motionEnabled() bool {
	for _, value := range [...]string{os.Getenv("NO_MOTION"), os.Getenv("REDUCE_MOTION")} {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "", "0", "false", "no", "off":
		default:
			return false
		}
	}
	return true
}

// uiTickMsg advances the running animations by one frame.
type uiTickMsg time.Time

// uiTick schedules the next animation frame.
func uiTick() tea.Cmd {
	return tea.Tick(uiTickInterval, func(t time.Time) tea.Msg { return uiTickMsg(t) })
}

// clip is a run-once animation measured in frames. The zero value is at rest.
type clip struct {
	frame, frames int
}

// start begins the clip at its first frame.
func (c *clip) start(frames int) { *c = clip{frames: frames} }

// stop puts the clip at rest.
func (c *clip) stop() { *c = clip{} }

// active reports whether the clip is still running.
func (c clip) active() bool { return c.frame < c.frames }

// step advances a running clip by one frame.
func (c *clip) step() {
	if c.active() {
		c.frame++
	}
}

// progress is 0 on the first frame and 1 at rest.
func (c clip) progress() float64 {
	if !c.active() {
		return 1
	}
	return float64(c.frame) / float64(c.frames)
}

// pillMotion names the transition the status pill is playing.
type pillMotion int

const (
	pillSteady    pillMotion = iota
	pillUnlocking            // locked -> unlocked
	pillDropping             // reachable -> offline
)

// animState is the animation state of the framed screens.
type animState struct {
	motion  bool // animations are allowed (see motionEnabled)
	ticking bool // a uiTick is scheduled
	frame   int  // frames since the tick started; turns the loading globes

	banner clip // message banner settling
	pill   clip // status pill transition
	glide  clip // menu selection bar
	shake  clip // unlock form after a wrong passphrase

	pillMotion pillMotion
	glideFrom  barSpan
	glideTo    barSpan

	// busyScreen is the screen a busy message was raised on; leaving it
	// stops the indicator (the reply will never reach the new screen).
	busyScreen screen
}

// uiState is what the Update wrapper compares before and after a message to
// decide which animations to start.
type uiState struct {
	screen    screen
	status    string
	message   string
	msgType   messageType
	busy      bool
	menu      *list.Model
	menuItems int
	menuPage  int
	menuBar   barSpan
	menuBarOK bool
}

// snapshot captures the state the animations react to.
func (m *model) snapshot() uiState {
	s := uiState{
		screen:  m.activeScreen,
		status:  m.daemonStatus,
		message: m.statusMessage,
		msgType: m.statusMessageType,
		busy:    m.busy,
	}
	if l := m.menus()[m.activeScreen]; l != nil {
		s.menu = l
		s.menuItems = len(l.Items())
		s.menuPage = l.Paginator.Page
		s.menuBar, s.menuBarOK = menuBarRest(l, m.menuShapes[m.activeScreen])
	}
	return s
}

// react starts the animations a state change calls for. It runs after every
// message except the animation tick itself.
func (m *model) react(before uiState) {
	after := m.snapshot()
	a := &m.anim

	// A busy message belongs to the screen that raised it.
	if m.busy && (!before.busy || before.message != after.message) {
		a.busyScreen = after.screen
	}
	if m.busy && after.screen != a.busyScreen {
		m.busy = false
	}

	if !a.motion {
		return
	}

	if after.message != "" && (after.message != before.message || after.msgType != before.msgType) {
		a.banner.start(bannerFrames)
	}
	if after.message == "" {
		a.banner.stop()
	}

	if after.status != before.status {
		switch {
		case isDaemonLocked(before.status) && after.status == DaemonStatusUnlocked:
			a.pillMotion = pillUnlocking
			a.pill.start(unlockFrames)
		case isOffline(after.status) && (isDaemonLocked(before.status) || before.status == DaemonStatusUnlocked):
			a.pillMotion = pillDropping
			a.pill.start(offlineFrames)
		default:
			a.pillMotion = pillSteady
			a.pill.stop()
		}
	}

	switch {
	case after.menu == nil || after.menu != before.menu ||
		after.menuItems != before.menuItems || after.menuPage != before.menuPage ||
		!after.menuBarOK || !before.menuBarOK:
		a.glide.stop()
	case after.menuBar != before.menuBar:
		// Start from wherever the bar is right now, so a second key press
		// during a glide does not make it jump.
		from := before.menuBar
		if a.glide.active() {
			from = glideSpan(a.glideFrom, a.glideTo, a.glide.progress())
		}
		a.glideFrom, a.glideTo = from, after.menuBar
		a.glide.start(glideFrames)
	}

	if after.screen != before.screen {
		a.shake.stop()
	}
}

// startShake plays the wrong-passphrase head shake on the active screen.
func (m *model) startShake() {
	if m.anim.motion {
		m.anim.shake.start(len(shakeOffsets))
	}
}

// shakeOffset is the horizontal offset of the body on this frame; 0 at rest.
func (m *model) shakeOffset() int {
	if !m.anim.shake.active() {
		return 0
	}
	return shakeOffsets[m.anim.shake.frame]
}

// loadingBody reports whether the active screen's body is a loading state
// with a turning globe.
func (m *model) loadingBody() bool {
	return m.activeScreen == listRecords && m.inspector != nil && m.inspector.loading
}

// animating reports whether any animation still has frames to play.
func (m *model) animating() bool {
	a := &m.anim
	if !a.motion || m.activeScreen == splashScreen {
		return false
	}
	return a.banner.active() || a.pill.active() || a.glide.active() || a.shake.active() ||
		m.busy || m.loadingBody()
}

// ensureTick schedules the animation tick when something is moving and no
// tick is pending. It returns nil for a settled TUI.
func (m *model) ensureTick() tea.Cmd {
	if m.anim.ticking || !m.animating() {
		return nil
	}
	m.anim.ticking = true
	return uiTick()
}

// advance plays one frame of every running animation and schedules the next
// tick only if something is still moving.
func (m *model) advance() tea.Cmd {
	a := &m.anim
	a.ticking = false
	if !m.animating() {
		a.frame = 0
		return nil
	}
	a.frame++
	a.banner.step()
	a.pill.step()
	a.glide.step()
	a.shake.step()
	if !a.pill.active() {
		a.pillMotion = pillSteady
	}
	if !m.animating() {
		a.frame = 0
		return nil
	}
	a.ticking = true
	return uiTick()
}

// easeOut decelerates towards 1.
func easeOut(t float64) float64 {
	t = clamp01(t)
	return 1 - (1-t)*(1-t)*(1-t)
}

// glideSpan returns the selection bar while it travels from one entry to the
// next. Its leading edge runs ahead and its trailing edge catches up, so the
// bar stretches across the gap and then closes on the new entry. At progress
// 1 it is exactly to.
func glideSpan(from, to barSpan, progress float64) barSpan {
	if progress >= 1 {
		return to
	}
	lead := easeOut(progress * 1.8)
	trail := smoothstep(progress)
	lerp := func(a, b int, t float64) int {
		return a + int(math.Round(float64(b-a)*t))
	}
	if to.top >= from.top {
		return barSpan{top: lerp(from.top, to.top, trail), bottom: lerp(from.bottom, to.bottom, lead)}
	}
	return barSpan{top: lerp(from.top, to.top, lead), bottom: lerp(from.bottom, to.bottom, trail)}
}

// menuSpan is the selection bar of the active menu on this frame.
func (m *model) menuSpan(l *list.Model) (barSpan, bool) {
	rest, ok := menuBarRest(l, m.menuShapes[m.activeScreen])
	if !ok || !m.anim.glide.active() {
		return rest, ok
	}
	return glideSpan(m.anim.glideFrom, m.anim.glideTo, m.anim.glide.progress()), true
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

// statusPill renders the daemon status pill on this frame. The text is always
// the current status; a transition only turns the glyph and blends the fill.
func (m *model) statusPill() string {
	a := &m.anim
	if !a.pill.active() {
		return statusBadge(m.daemonStatus)
	}
	text, glyph, kind := statusLook(m.daemonStatus)
	t := a.pill.progress()
	style := solidPillStyle(kind)

	switch a.pillMotion {
	case pillUnlocking:
		// The half disc of LOCKED turns, filling in as the pill goes from
		// the warning colour to the success colour, then settles.
		if t < 0.7 {
			glyph = glyphTurn[(a.pill.frame/2)%len(glyphTurn)]
		}
		style = style.Background(mixColor(colorWarning, colorSuccess, smoothstep(t/0.7)))
	case pillDropping:
		// Two soft pulses towards the warning colour and back.
		pulse := 0.5 - 0.5*math.Cos(t*4*math.Pi)
		style = style.Background(mixColor(colorDanger, colorWarning, 0.55*pulse))
	}
	return style.Render(glyph + " " + text)
}

// sparkle renders the two cells left of the status pill. They are blank at
// rest; while the daemon unlocks a spark twinkles there and fades.
func (m *model) sparkle() string {
	a := &m.anim
	blank := headerBarStyle.Render("  ")
	if !a.pill.active() || a.pillMotion != pillUnlocking {
		return blank
	}
	t := a.pill.progress()
	var glyph string
	var c paletteColor
	switch {
	case t < 0.15:
		return blank
	case t < 0.45:
		glyph, c = glyphSpark, colorAccent
	case t < 0.75:
		glyph, c = glyphSparkDim, colorSuccess
	case t < 0.9:
		glyph, c = glyphDot, colorTextMuted
	default:
		return blank
	}
	return lipgloss.NewStyle().Foreground(c).Background(colorSurface).Bold(true).Render(glyph) +
		headerBarStyle.Render(" ")
}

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

// bannerSurface is the banner background on this frame: a new message arrives
// a shade brighter and settles into its tint.
func (m *model) bannerSurface(solid, surface paletteColor) paletteColor {
	if !m.anim.banner.active() {
		return surface
	}
	return mixColor(mixColor(surface, solid, 0.45), surface, easeOut(m.anim.banner.progress()))
}
