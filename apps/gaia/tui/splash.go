package tui

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/lipgloss"
)

// The splash is a small braille globe (Gaia is the Earth) turning slowly above
// a quiet lowercase wordmark. The globe dithers in first, then the letters of
// the name, then the tagline and version. It has five layouts so it never
// clips: two globe sizes above the name, a small globe above or beside the
// name, and a single line for very small terminals.

const (
	// splashName is the wordmark; it is drawn letter-spaced.
	splashName = "gaia"
	// splashTagline is shown under the wordmark.
	splashTagline = "self-hosted secret manager"
	// splashMark stands in for the globe in the one-line layout.
	splashMark = "●"
)

// splashLayout selects how much of the splash fits the terminal.
type splashLayout int

const (
	splashLarge   splashLayout = iota // 26x13 globe above the name
	splashMedium                      // 22x11 globe above the name
	splashCompact                     // 10x5 globe above the name
	splashInline                      // 10x5 globe beside the name
	splashMinimal                     // one line, no globe
)

// splashInlineGap separates the globe from the text in the inline layout.
const splashInlineGap = 3

// globeSize returns the globe's size in cells for a layout; the minimal
// layout has no globe.
func (l splashLayout) globeSize() (cols, rows int) {
	switch l {
	case splashLarge:
		return 26, 13
	case splashMedium:
		return 22, 11
	case splashCompact, splashInline:
		return 10, 5
	default:
		return 0, 0
	}
}

// splashTextWidth is the width the layouts reserve for the text rows. A
// version longer than this is cut to fit rather than widening the block.
func splashTextWidth() int {
	return max(lipgloss.Width(splashWordmark()), lipgloss.Width(splashTagline))
}

// splashWordmark is the letter-spaced name, e.g. "g a i a".
func splashWordmark() string {
	return strings.Join(strings.Split(splashName, ""), " ")
}

// splashBlockSize is the size in cells of the block a layout draws.
func splashBlockSize(l splashLayout) (w, h int) {
	cols, rows := l.globeSize()
	switch l {
	case splashLarge, splashMedium:
		// Globe, blank, name, blank, tagline, version.
		return max(cols, splashTextWidth()), rows + 5
	case splashCompact:
		// Globe, blank, name, tagline, version.
		return max(cols, splashTextWidth()), rows + 4
	case splashInline:
		return cols + splashInlineGap + splashTextWidth(), rows
	default:
		return lipgloss.Width(splashMark + " " + splashName + " " + displayVersion()), 1
	}
}

// splashLayoutFor picks the first layout that fits with a one-cell margin on
// every side. An unknown size (0x0, before the first resize) is large.
func splashLayoutFor(w, h int) splashLayout {
	if w <= 0 || h <= 0 {
		return splashLarge
	}
	for _, l := range []splashLayout{splashLarge, splashMedium, splashCompact, splashInline} {
		bw, bh := splashBlockSize(l)
		if bw+2 <= w && bh+2 <= h {
			return l
		}
	}
	return splashMinimal
}

// Animation timing. The splash is driven by a frame counter, not the wall
// clock, so it is deterministic and never blocks.
const (
	splashFPS          = 30                      // frame rate
	splashTickInterval = time.Second / splashFPS // ~33ms per frame

	splashWordmarkDelay = 450 * time.Millisecond  // the name starts once the globe is nearly in
	splashCaptionDelay  = 850 * time.Millisecond  // tagline and version follow the name
	splashDuration      = 1800 * time.Millisecond // total run before the main menu

	// The globe turns eastwards (the surface moves left to right) at
	// splashSpin degrees per second and ends with splashFinalLon facing the
	// viewer: Africa and Europe centred, the Americas on the western limb.
	splashSpin     = 30.0
	splashFinalLon = 8.0
)

// Spring tuning. Every spring is critically damped: an ease that starts
// gently and settles without overshoot.
const (
	globeFrequency    = 8.0
	wordmarkFrequency = 10.0
	captionFrequency  = 9.0
	springDamping     = 1.0
)

const (
	// splashTextFloor is the opacity below which fading text is left blank,
	// so the stagger still shows on terminals without colour.
	splashTextFloor = 0.08
	// splashVersionTone is how much of the muted text colour the version
	// keeps; the rest is background.
	splashVersionTone = 0.7
)

// animationTickMsg drives the splash animation forward.
type animationTickMsg time.Time

// splashModel holds the animation state for the startup splash.
type splashModel struct {
	width  int
	height int

	frame int // frames elapsed since the splash started

	// Each spring runs 0 -> 1 and drives one stage of the entrance.
	globeSpring    harmonica.Spring
	globePos       float64
	globeVel       float64
	wordmarkSpring harmonica.Spring
	wordmarkPos    float64
	wordmarkVel    float64
	captionSpring  harmonica.Spring
	captionPos     float64
	captionVel     float64

	// globes caches the precomputed sphere per globe size.
	globes map[[2]int]*globe
}

// newSplashModel creates a fresh splash animation model.
func newSplashModel() *splashModel {
	dt := harmonica.FPS(splashFPS)
	return &splashModel{
		globeSpring:    harmonica.NewSpring(dt, globeFrequency, springDamping),
		wordmarkSpring: harmonica.NewSpring(dt, wordmarkFrequency, springDamping),
		captionSpring:  harmonica.NewSpring(dt, captionFrequency, springDamping),
		globes:         make(map[[2]int]*globe),
	}
}

// tick schedules the next animation frame.
func (s *splashModel) tick() tea.Cmd {
	return tea.Tick(splashTickInterval, func(t time.Time) tea.Msg {
		return animationTickMsg(t)
	})
}

// Init starts the animation tick.
func (s *splashModel) Init() tea.Cmd {
	return s.tick()
}

// elapsed is the animation time at the current frame. It is computed from
// the frame count so that frame n lands on exactly n/splashFPS seconds.
func (s *splashModel) elapsed() time.Duration {
	return time.Duration(s.frame) * time.Second / splashFPS
}

// Update advances the animation by one frame.
// Returns true when the splash has run its course and the app should move on.
func (s *splashModel) Update() (bool, tea.Cmd) {
	s.frame++
	t := s.elapsed()

	s.globePos, s.globeVel = s.globeSpring.Update(s.globePos, s.globeVel, 1.0)
	if t >= splashWordmarkDelay {
		s.wordmarkPos, s.wordmarkVel = s.wordmarkSpring.Update(s.wordmarkPos, s.wordmarkVel, 1.0)
	}
	if t >= splashCaptionDelay {
		s.captionPos, s.captionVel = s.captionSpring.Update(s.captionPos, s.captionVel, 1.0)
	}

	if t >= splashDuration {
		return true, nil // Animation complete
	}
	return false, s.tick()
}

// centerLon is the longitude facing the viewer at the current frame.
func (s *splashModel) centerLon() float64 {
	remaining := (splashDuration - s.elapsed()).Seconds()
	return splashFinalLon + splashSpin*remaining
}

// globeReveal is the fade-in progress of the globe; it reaches 1 (every dot
// shown) a little before the spring settles.
func (s *splashModel) globeReveal() float64 {
	return clamp01(s.globePos * 1.08)
}

// letterOpacity staggers the letters of the wordmark: each starts a little
// after the one before it.
func (s *splashModel) letterOpacity(i int) float64 {
	return clamp01(s.wordmarkPos*2.5 - float64(i)*0.4)
}

// taglineOpacity and versionOpacity fade the captions in, tagline first.
func (s *splashModel) taglineOpacity() float64 { return clamp01(s.captionPos * 1.6) }
func (s *splashModel) versionOpacity() float64 { return clamp01(s.captionPos*1.6 - 0.5) }

// View renders the current animation frame. With a known terminal size the
// result is exactly width x height cells.
func (s *splashModel) View() string {
	block := s.renderBlock(splashLayoutFor(s.width, s.height))

	// Before the first WindowSizeMsg we have no viewport.
	if s.width <= 0 || s.height <= 0 {
		return block
	}

	placed := lipgloss.Place(s.width, s.height, lipgloss.Center, lipgloss.Center, block)
	return lipgloss.NewStyle().MaxWidth(s.width).MaxHeight(s.height).Render(placed)
}

// renderBlock draws the block for a layout at the current animation state.
// The block keeps its size for the whole animation, so nothing shifts as the
// text fades in.
func (s *splashModel) renderBlock(l splashLayout) string {
	if l == splashMinimal {
		return s.renderMinimal()
	}

	cols, rows := l.globeSize()
	globeRows := s.globeFor(cols, rows).render(s.centerLon(), s.globeReveal())
	text := []string{s.renderWordmark(), s.renderTagline(), s.renderVersion()}

	width, _ := splashBlockSize(l)
	if l == splashInline {
		// The three text rows sit beside the middle of the globe, left
		// aligned. Every row is padded to the block width: lipgloss centres
		// each line of a block on its own, so ragged rows would drift apart.
		gap := strings.Repeat(" ", splashInlineGap)
		first := (rows - len(text)) / 2
		for i := range globeRows {
			line := ""
			if j := i - first; j >= 0 && j < len(text) {
				line = text[j]
			}
			globeRows[i] = lipgloss.PlaceHorizontal(width, lipgloss.Left, globeRows[i]+gap+line)
		}
		return strings.Join(globeRows, "\n")
	}

	lines := append(globeRows, "", text[0])
	if l != splashCompact {
		lines = append(lines, "")
	}
	lines = append(lines, text[1], text[2])
	for i, line := range lines {
		lines[i] = lipgloss.PlaceHorizontal(width, lipgloss.Center, line)
	}
	return strings.Join(lines, "\n")
}

// globeFor returns the cached globe geometry for a size.
func (s *splashModel) globeFor(cols, rows int) *globe {
	if s.globes == nil {
		s.globes = make(map[[2]int]*globe)
	}
	key := [2]int{cols, rows}
	g, ok := s.globes[key]
	if !ok {
		g = newGlobe(cols, rows)
		s.globes[key] = g
	}
	return g
}

// renderWordmark draws the letter-spaced name, each letter fading in on its
// own. Letters that have not started yet are blank, so the row keeps its width.
func (s *splashModel) renderWordmark() string {
	letters := strings.Split(splashName, "")
	for i, letter := range letters {
		letters[i] = fadeText(letter, colorText, s.letterOpacity(i), true)
	}
	return strings.Join(letters, " ")
}

func (s *splashModel) renderTagline() string {
	return fadeText(splashTagline, colorTextMuted, s.taglineOpacity(), false)
}

// renderVersion draws the version, cut to the text width of the block. It is
// a step quieter than the tagline.
func (s *splashModel) renderVersion() string {
	version := truncateCells(displayVersion(), splashTextWidth())
	return fadeText(version, fadeInColor(colorTextMuted, splashVersionTone), s.versionOpacity(), false)
}

// renderMinimal is the one-line splash: a dot for the globe, the name and the
// version, cut to the terminal width.
func (s *splashModel) renderMinimal() string {
	budget := s.width
	if budget <= 0 {
		budget = lipgloss.Width(splashMark + " " + splashName + " " + displayVersion())
	}
	parts := []struct {
		text  string
		style lipgloss.Style
	}{
		{splashMark, lipgloss.NewStyle().Foreground(colorBrand)},
		{" " + splashName, lipgloss.NewStyle().Foreground(colorText).Bold(true)},
		{" " + displayVersion(), lipgloss.NewStyle().Foreground(colorTextMuted)},
	}

	var b strings.Builder
	for _, p := range parts {
		text := truncateCells(p.text, budget)
		if text == "" {
			break
		}
		budget -= lipgloss.Width(text)
		b.WriteString(p.style.Render(text))
	}
	return b.String()
}

// fadeText draws text fading in from the background towards colour c. Below
// splashTextFloor it is blank, at the same width.
func fadeText(text string, c paletteColor, opacity float64, bold bool) string {
	if opacity < splashTextFloor {
		return strings.Repeat(" ", lipgloss.Width(text))
	}
	return lipgloss.NewStyle().Foreground(fadeInColor(c, opacity)).Bold(bold).Render(text)
}

// truncateCells cuts unstyled text to at most width cells, marking the cut
// with an ellipsis when there is room for one.
func truncateCells(text string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(text) <= width {
		return text
	}
	runes := []rune(text)
	for len(runes) > 0 && lipgloss.Width(string(runes))+1 > width {
		runes = runes[:len(runes)-1]
	}
	if len(runes) == 0 {
		return "…"
	}
	return string(runes) + "…"
}

// clamp01 constrains v to the [0, 1] range.
func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
