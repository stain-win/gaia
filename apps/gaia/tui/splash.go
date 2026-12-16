package tui

import (
	"math"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/harmonica"
	"github.com/charmbracelet/lipgloss"
)

// The splash is a left-to-right gradient reveal of the GAIA wordmark followed
// by a fade-in of the tagline and version. It has three layouts so it never
// clips: a large block-letter wordmark, a compact mark-and-name, and a single
// line for very small terminals.

// splashTagline shown under the wordmark during the splash.
const splashTagline = "Self-hosted Secret Manager"

// gaiaLetters is the GAIA wordmark: chunky block letters, six rows of ten
// columns each, drawn with full and half blocks.
var gaiaLetters = [4][6]string{
	{ // G
		" ▄██████▄ ",
		"███▀▀▀▀███",
		"███       ",
		"███  █████",
		"███▄▄▄▄███",
		" ▀██████▀ ",
	},
	{ // A
		" ▄██████▄ ",
		"███▀▀▀▀███",
		"███    ███",
		"██████████",
		"███    ███",
		"███    ███",
	},
	{ // I
		"██████████",
		"   ████   ",
		"   ████   ",
		"   ████   ",
		"   ████   ",
		"██████████",
	},
	{ // A
		" ▄██████▄ ",
		"███▀▀▀▀███",
		"███    ███",
		"██████████",
		"███    ███",
		"███    ███",
	},
}

// gaiaWordmark is the assembled wordmark: the four letters side by side above
// a shaded horizon line that gives it an earthy base.
var gaiaWordmark = buildWordmark()

func buildWordmark() []string {
	var rows []string
	for r := 0; r < len(gaiaLetters[0]); r++ {
		parts := make([]string, len(gaiaLetters))
		for i, letter := range gaiaLetters {
			parts[i] = letter[r]
		}
		rows = append(rows, strings.Join(parts, " "))
	}

	// Horizon: shading deepens from the edges towards the centre.
	width := len([]rune(rows[0]))
	horizon := make([]rune, width)
	for i := range horizon {
		edge := min(i, width-1-i)
		switch {
		case edge < 3:
			horizon[i] = '░'
		case edge < 6:
			horizon[i] = '▒'
		case edge < 9:
			horizon[i] = '▓'
		default:
			horizon[i] = '█'
		}
	}
	return append(rows, string(horizon))
}

// splashLayout selects how much of the splash fits the terminal.
type splashLayout int

const (
	splashLarge splashLayout = iota
	splashCompact
	splashMinimal
)

// splashMarkRows returns the revealed rows (the "mark") for a layout.
func splashMarkRows(l splashLayout) []string {
	switch l {
	case splashCompact:
		return []string{markGlyph + " gaia"}
	case splashMinimal:
		return []string{"gaia " + displayVersion()}
	default:
		return gaiaWordmark
	}
}

// splashCaptionRows returns the rows that fade in under the mark.
func splashCaptionRows(l splashLayout) []string {
	if l == splashMinimal {
		return nil
	}
	return []string{splashTagline, displayVersion()}
}

// splashBlockRows is the full block for a layout, every row centred to the
// block width: the mark, then (when there are captions) a blank row, the
// tagline and the version.
func splashBlockRows(l splashLayout) []string {
	var rows []string
	rows = append(rows, splashMarkRows(l)...)
	if captions := splashCaptionRows(l); len(captions) > 0 {
		rows = append(rows, "")
		rows = append(rows, captions...)
	}

	width := 0
	for _, r := range rows {
		width = max(width, lipgloss.Width(r))
	}
	for i, r := range rows {
		rows[i] = lipgloss.PlaceHorizontal(width, lipgloss.Center, r)
	}
	return rows
}

// splashBlockSize measures the unstyled block for a layout.
func splashBlockSize(l splashLayout) (w, h int) {
	rows := splashBlockRows(l)
	return lipgloss.Width(strings.Join(rows, "\n")), len(rows)
}

// splashLayoutFor picks the largest layout that fits with a 2-column and
// 2-row margin. An unknown size (0x0, before the first resize) is large.
func splashLayoutFor(w, h int) splashLayout {
	if w <= 0 || h <= 0 {
		return splashLarge
	}
	for _, l := range []splashLayout{splashLarge, splashCompact} {
		bw, bh := splashBlockSize(l)
		if bw+2 <= w && bh+2 <= h {
			return l
		}
	}
	return splashMinimal
}

// Animation timing
const (
	splashFPS          = 60                      // Spring simulation / frame rate
	splashTickInterval = time.Second / splashFPS // ~16ms per frame
	splashHoldDuration = 500 * time.Millisecond  // Hold after the reveal completes
)

// Spring tuning. Both springs are critically damped: monotonic, never overshoot.
const (
	revealFrequency  = 7.0  // Left-to-right reveal speed
	revealDamping    = 1.0  // Critically damped
	taglineFrequency = 10.0 // Tagline fade-in speed
	taglineDamping   = 1.0
)

// animationTickMsg drives the splash animation forward.
type animationTickMsg time.Time

// splashModel holds the spring-based animation state for the startup splash.
type splashModel struct {
	width  int
	height int

	// reveal: 0 -> 1, drives how many columns of the mark are visible.
	revealSpring harmonica.Spring
	revealPos    float64
	revealVel    float64

	// tagline: 0 -> 1, drives the fade-in once the reveal is nearly done.
	taglineSpring harmonica.Spring
	taglinePos    float64
	taglineVel    float64

	holdElapsed time.Duration
}

// newSplashModel creates a fresh splash animation model.
func newSplashModel() *splashModel {
	dt := harmonica.FPS(splashFPS)
	return &splashModel{
		revealSpring:  harmonica.NewSpring(dt, revealFrequency, revealDamping),
		taglineSpring: harmonica.NewSpring(dt, taglineFrequency, taglineDamping),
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

// Update advances every spring by one frame.
// Returns true when the animation has settled and the app should transition.
func (s *splashModel) Update() (bool, tea.Cmd) {
	s.revealPos, s.revealVel = s.revealSpring.Update(s.revealPos, s.revealVel, 1.0)

	// The tagline only starts fading in once the mark is mostly revealed.
	if s.revealPos > 0.85 {
		s.taglinePos, s.taglineVel = s.taglineSpring.Update(s.taglinePos, s.taglineVel, 1.0)
	}

	if s.revealPos >= 0.999 {
		s.holdElapsed += splashTickInterval
		if s.holdElapsed >= splashHoldDuration {
			return true, nil // Animation complete
		}
	}

	return false, s.tick()
}

// View renders the current animation frame.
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
func (s *splashModel) renderBlock(l splashLayout) string {
	rows := splashBlockRows(l)
	markRows := len(splashMarkRows(l))
	blockWidth, _ := splashBlockSize(l)
	revealCol := int(math.Round(clamp01(s.revealPos) * float64(blockWidth)))

	out := make([]string, len(rows))
	for i, row := range rows {
		switch {
		case i < markRows:
			out[i] = revealRow(row, revealCol, blockWidth)
		case strings.TrimSpace(row) == "":
			out[i] = row
		default:
			// markRows+1 is the tagline (after the blank spacer row).
			out[i] = s.fadedRow(row, i == markRows+1)
		}
	}
	return strings.Join(out, "\n")
}

// revealRow draws the first revealCol columns of row in the brand gradient and
// blanks the rest.
func revealRow(row string, revealCol, totalCols int) string {
	var b strings.Builder
	for i, r := range []rune(row) {
		if i >= revealCol || r == ' ' {
			b.WriteRune(' ')
			continue
		}
		t := 0.0
		if totalCols > 1 {
			t = float64(i) / float64(totalCols-1)
		}
		b.WriteString(lipgloss.NewStyle().Foreground(gradientColor(t)).Bold(true).Render(string(r)))
	}
	return b.String()
}

// fadedRow draws a caption row fading in from the background colour. Until the
// fade starts it is blank so the block never changes size.
func (s *splashModel) fadedRow(row string, italic bool) string {
	if s.taglinePos <= 0.01 {
		return strings.Repeat(" ", lipgloss.Width(row))
	}
	return lipgloss.NewStyle().Foreground(fadeColor(s.taglinePos)).Italic(italic).Render(row)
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
