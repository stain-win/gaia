package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// splashFrames is the number of frames the splash runs for.
const splashFrames = int(splashDuration * splashFPS / time.Second)

// legacySplashDuration is how long the block-letter splash this one replaced
// ran for (110 frames at 60 fps); the globe must not be slower.
const legacySplashDuration = 110 * time.Second / 60

// runSplash drives a fresh splash to completion and returns the frame count.
// check, when non-nil, sees every rendered frame (frames count from 1).
func runSplash(t *testing.T, w, h int, check func(frame int, s *splashModel, view string)) int {
	t.Helper()
	s := newSplashModel()
	s.width = w
	s.height = h
	for frame := 1; frame <= 1000; frame++ {
		done, _ := s.Update()
		view := s.View()
		if check != nil {
			check(frame, s, view)
		}
		if done {
			return frame
		}
	}
	t.Fatalf("splash did not complete within 1000 frames at %dx%d", w, h)
	return 0
}

// hasBraille reports whether s holds at least one non-blank braille rune.
func hasBraille(s string) bool {
	return countBrailleDots(s) > 0
}

// countBrailleDots counts the raised dots of every braille rune in s.
func countBrailleDots(s string) int {
	n := 0
	for _, r := range s {
		if r <= brailleBlank || r > brailleBlank+0xFF {
			continue
		}
		for bits := r - brailleBlank; bits != 0; bits &= bits - 1 {
			n++
		}
	}
	return n
}

func TestSplashLayoutSelection(t *testing.T) {
	tests := []struct {
		w, h int
		want splashLayout
	}{
		{120, 36, splashLarge},
		{80, 24, splashLarge},
		{60, 20, splashLarge},
		{28, 20, splashLarge},
		{60, 19, splashMedium},
		{60, 18, splashMedium},
		{60, 17, splashCompact},
		{40, 12, splashCompact},
		{28, 11, splashCompact},
		{27, 24, splashMinimal},
		{50, 8, splashInline},
		{41, 7, splashInline},
		{40, 7, splashMinimal},
		{80, 6, splashMinimal},
		{20, 6, splashMinimal},
		{12, 2, splashMinimal},
		{1, 1, splashMinimal},
		{0, 0, splashLarge},
	}
	for _, tt := range tests {
		if got := splashLayoutFor(tt.w, tt.h); got != tt.want {
			t.Errorf("splashLayoutFor(%d, %d) = %v, want %v", tt.w, tt.h, got, tt.want)
		}
	}
}

// TestSplashGlobesAreRoundOnScreen holds every layout to a globe twice as wide
// in cells as it is tall, which is round on a terminal.
func TestSplashGlobesAreRoundOnScreen(t *testing.T) {
	for _, l := range []splashLayout{splashLarge, splashMedium, splashCompact, splashInline} {
		cols, rows := l.globeSize()
		if cols != 2*rows || rows == 0 {
			t.Errorf("layout %v globe is %dx%d cells, want cols = 2*rows", l, cols, rows)
		}
	}
	if cols, rows := splashMinimal.globeSize(); cols != 0 || rows != 0 {
		t.Errorf("minimal layout has a %dx%d globe, want none", cols, rows)
	}
}

func TestSplashBlockBounds(t *testing.T) {
	bounds := map[splashLayout][2]int{
		splashLarge:   {26, 18},
		splashMedium:  {26, 16},
		splashCompact: {26, 9},
		splashInline:  {39, 5},
	}
	for l, want := range bounds {
		if w, h := splashBlockSize(l); w > want[0] || h > want[1] {
			t.Errorf("layout %v block is %dx%d, want at most %dx%d", l, w, h, want[0], want[1])
		}
	}
}

// TestSplashBlockNeverChangesSize renders the block of every layout at every
// frame: it must always be a full rectangle of exactly splashBlockSize, or
// the splash would jitter as the text fades in.
func TestSplashBlockNeverChangesSize(t *testing.T) {
	for _, l := range []splashLayout{splashLarge, splashMedium, splashCompact, splashInline} {
		wantW, wantH := splashBlockSize(l)
		s := newSplashModel()
		for frame := 1; ; frame++ {
			done, _ := s.Update()
			lines := strings.Split(s.renderBlock(l), "\n")
			if len(lines) != wantH {
				t.Fatalf("layout %v frame %d: block has %d rows, want %d", l, frame, len(lines), wantH)
			}
			// Every row, not just the widest: lipgloss centres the lines of
			// a block one by one, so a ragged block comes out skewed.
			for i, line := range lines {
				if w := lipgloss.Width(line); w != wantW {
					t.Fatalf("layout %v frame %d row %d: %d wide, want %d: %q", l, frame, i, w, wantW, line)
				}
			}
			if done {
				break
			}
		}
	}
}

// TestSplashConverges verifies the splash signals completion on schedule
// (1.6 to 2.2 seconds, and no slower than the splash it replaced) and ends on
// the complete picture.
func TestSplashConverges(t *testing.T) {
	if splashDuration < 1600*time.Millisecond || splashDuration > 2200*time.Millisecond {
		t.Errorf("splash runs for %v, want 1.6s to 2.2s", splashDuration)
	}
	if splashDuration > legacySplashDuration {
		t.Errorf("splash runs for %v, longer than the %v of the one it replaced", splashDuration, legacySplashDuration)
	}

	for _, sz := range [][2]int{{120, 36}, {80, 24}, {60, 18}, {40, 12}, {50, 8}} {
		t.Run(fmt.Sprintf("%dx%d", sz[0], sz[1]), func(t *testing.T) {
			var s *splashModel
			var final string
			frames := runSplash(t, sz[0], sz[1], func(_ int, m *splashModel, view string) {
				s, final = m, view
			})
			if frames != splashFrames {
				t.Errorf("splash took %d frames, want %d", frames, splashFrames)
			}
			if s.globeReveal() < 1 {
				t.Errorf("globe reveal = %f at the end, want 1", s.globeReveal())
			}
			if got := s.versionOpacity(); got < 0.99 {
				t.Errorf("version opacity = %f at the end, want it settled", got)
			}

			if !hasBraille(final) {
				t.Errorf("final frame has no globe:\n%s", final)
			}
			for _, want := range []string{splashWordmark(), splashTagline, displayVersion()} {
				if !strings.Contains(final, want) {
					t.Errorf("final frame missing %q:\n%s", want, final)
				}
			}
		})
	}
}

// TestSplashFramesFitTerminal checks that every frame of the splash is
// exactly the terminal's size: never taller, never wider, at any layout.
func TestSplashFramesFitTerminal(t *testing.T) {
	sizes := [][2]int{{120, 36}, {80, 24}, {60, 20}, {60, 18}, {40, 12}, {50, 8}, {20, 6}, {10, 3}, {3, 2}, {1, 1}}
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			runSplash(t, w, h, func(frame int, _ *splashModel, view string) {
				lines := strings.Split(view, "\n")
				if len(lines) != h {
					t.Fatalf("frame %d has %d rows, terminal has %d", frame, len(lines), h)
				}
				for i, line := range lines {
					if lw := lipgloss.Width(line); lw != w {
						t.Fatalf("frame %d line %d is %d wide, terminal is %d: %q", frame, i, lw, w, line)
					}
				}
			})
		})
	}
}

// TestSplashSurvivesDegenerateSizes runs the whole splash at sizes no real
// terminal should report. It must never panic, and must never draw outside a
// size that is at least 1x1.
func TestSplashSurvivesDegenerateSizes(t *testing.T) {
	sizes := [][2]int{{0, 0}, {1, 1}, {0, 5}, {5, 0}, {2, 1}, {1, 40}, {300, 1}, {-1, -1}}
	for _, sz := range sizes {
		w, h := sz[0], sz[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			runSplash(t, w, h, func(frame int, _ *splashModel, view string) {
				if w <= 0 || h <= 0 {
					return
				}
				if rows := lipgloss.Height(view); rows > h {
					t.Fatalf("frame %d has %d rows, terminal has %d", frame, rows, h)
				}
				if lw := lipgloss.Width(view); lw > w {
					t.Fatalf("frame %d is %d wide, terminal is %d", frame, lw, w)
				}
			})
		})
	}
}

// TestSplashViewBeforeSize ensures rendering is safe before a window size arrives.
func TestSplashViewBeforeSize(t *testing.T) {
	s := newSplashModel()
	if got := s.View(); got == "" {
		t.Error("expected non-empty view even before size is known")
	}
}

// TestSplashEntranceOrder checks the choreography: the globe first, then the
// name letter by letter, then the tagline, then the version.
func TestSplashEntranceOrder(t *testing.T) {
	first := map[string]int{}
	mark := func(key string, frame int, seen bool) {
		if _, ok := first[key]; seen && !ok {
			first[key] = frame
		}
	}
	firstLetters := make([]int, len(splashName))
	runSplash(t, 80, 24, func(frame int, s *splashModel, view string) {
		mark("globe", frame, hasBraille(view))
		mark("name", frame, strings.Contains(view, splashWordmark()))
		mark("tagline", frame, strings.Contains(view, splashTagline))
		mark("version", frame, strings.Contains(view, displayVersion()))
		for i := range firstLetters {
			if firstLetters[i] == 0 && s.letterOpacity(i) >= splashTextFloor {
				firstLetters[i] = frame
			}
		}
	})

	order := []string{"globe", "name", "tagline", "version"}
	for i, key := range order {
		at, ok := first[key]
		if !ok {
			t.Fatalf("%s never appeared", key)
		}
		if i > 0 && at <= first[order[i-1]] {
			t.Errorf("%s appeared at frame %d, not after %s (frame %d)", key, at, order[i-1], first[order[i-1]])
		}
	}
	for i := 1; i < len(firstLetters); i++ {
		if firstLetters[i] <= firstLetters[i-1] {
			t.Errorf("letter %d appeared at frame %d, not after letter %d (frame %d)",
				i, firstLetters[i], i-1, firstLetters[i-1])
		}
	}
	if at := first["version"]; at > splashFrames*3/4 {
		t.Errorf("version first shown at frame %d of %d: too late to be read", at, splashFrames)
	}
}

// TestSplashGlobeFadesInThenTurnsSmoothly watches the globe alone. The
// fade-in only moves forward; once the globe is whole it keeps turning (every
// frame differs from the last) without flicker (only a few cells change).
func TestSplashGlobeFadesInThenTurnsSmoothly(t *testing.T) {
	s := newSplashModel()
	cols, rows := splashLarge.globeSize()
	g := s.globeFor(cols, rows)

	var prev []string
	prevReveal, prevLon, wholeAt := 0.0, 0.0, 0
	for frame := 1; frame <= splashFrames; frame++ {
		s.Update()
		reveal, lon := s.globeReveal(), s.centerLon()
		cur := g.render(lon, reveal)

		if reveal < prevReveal {
			t.Errorf("frame %d: reveal fell from %f to %f", frame, prevReveal, reveal)
		}
		if frame > 1 {
			if step := prevLon - lon; step <= 0 || step > 1.5 {
				t.Errorf("frame %d: the globe turned %.2f degrees, want a small eastward step", frame, step)
			}
		}

		switch {
		case wholeAt == 0:
			if reveal >= 1 {
				wholeAt = frame
			}
		default:
			changed := 0
			for y := range cur {
				a, b := []rune(prev[y]), []rune(cur[y])
				for x := range a {
					if a[x] != b[x] {
						changed++
					}
				}
			}
			if changed == 0 {
				t.Errorf("frame %d: the globe did not turn", frame)
			}
			if limit := cols * rows / 5; changed > limit {
				t.Errorf("frame %d: %d of %d cells changed in one frame (limit %d): flicker", frame, changed, cols*rows, limit)
			}
		}
		prev, prevReveal, prevLon = cur, reveal, lon
	}

	if wholeAt == 0 {
		t.Fatal("the globe never finished fading in")
	}
	if at := time.Duration(wholeAt) * time.Second / splashFPS; at > 600*time.Millisecond {
		t.Errorf("globe whole after %v, want within 0.6s", at)
	}
	if lon := s.centerLon(); lon != splashFinalLon {
		t.Errorf("the splash ends facing %v E, want %v E", lon, splashFinalLon)
	}
}

// TestSplashMinimalIsCutToWidth checks the one-line layout at every narrow
// width: it never exceeds the terminal and keeps as much as fits.
func TestSplashMinimalIsCutToWidth(t *testing.T) {
	full := splashMark + " " + splashName + " " + displayVersion()
	for w := 1; w <= lipgloss.Width(full)+2; w++ {
		s := newSplashModel()
		s.width, s.height = w, 1
		got := s.renderMinimal()
		if lw := lipgloss.Width(got); lw > w {
			t.Errorf("width %d: line %q is %d wide", w, got, lw)
		}
		if !strings.HasPrefix(got, splashMark) {
			t.Errorf("width %d: line %q does not start with the mark", w, got)
		}
		if w >= lipgloss.Width(full) && got != full {
			t.Errorf("width %d: line = %q, want %q", w, got, full)
		}
	}
}

func TestTruncateCells(t *testing.T) {
	tests := []struct {
		text  string
		width int
		want  string
	}{
		{"v1.2.3", 10, "v1.2.3"},
		{"v1.2.3", 6, "v1.2.3"},
		{"v1.2.3", 5, "v1.2…"},
		{"v1.2.3", 1, "…"},
		{"v1.2.3", 0, ""},
		{"v1.2.3", -4, ""},
		{"", 3, ""},
	}
	for _, tt := range tests {
		if got := truncateCells(tt.text, tt.width); got != tt.want {
			t.Errorf("truncateCells(%q, %d) = %q, want %q", tt.text, tt.width, got, tt.want)
		}
	}
}

func TestSplashSkipAndQuitAtModelLevel(t *testing.T) {
	t.Run("any key skips to main menu", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
		got := updated.(*model)
		if got.activeScreen != mainMenu || !got.splashComplete {
			t.Errorf("screen = %v, splashComplete = %v; want mainMenu, true", got.activeScreen, got.splashComplete)
		}
	})

	t.Run("a key skips mid-animation", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		for i := 0; i < splashFrames/2; i++ {
			m.Update(animationTickMsg(time.Now()))
		}
		if m.activeScreen != splashScreen {
			t.Fatalf("screen = %v halfway through, want the splash", m.activeScreen)
		}
		updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		got := updated.(*model)
		if got.activeScreen != mainMenu || !got.splashComplete {
			t.Errorf("screen = %v, splashComplete = %v; want mainMenu, true", got.activeScreen, got.splashComplete)
		}
	})

	t.Run("q quits", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
		if cmd == nil {
			t.Fatal("expected a quit command")
		}
		if _, ok := cmd().(tea.QuitMsg); !ok {
			t.Errorf("command did not yield tea.QuitMsg")
		}
	})

	t.Run("ticks finish on main menu", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		ticks := 0
		for ; ticks < splashFrames && m.activeScreen == splashScreen; ticks++ {
			m.Update(animationTickMsg(time.Now()))
		}
		if m.activeScreen != mainMenu || !m.splashComplete {
			t.Errorf("screen = %v after %d ticks, want mainMenu", m.activeScreen, ticks)
		}
		if ticks != splashFrames {
			t.Errorf("splash ended after %d ticks, want %d", ticks, splashFrames)
		}
	})

	t.Run("a tick after the splash is ignored", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		m.Update(tea.KeyMsg{Type: tea.KeyEnter})
		_, cmd := m.Update(animationTickMsg(time.Now()))
		if cmd != nil {
			t.Error("a stale splash tick scheduled another frame")
		}
	})

	t.Run("the splash frame fills the terminal", func(t *testing.T) {
		m := newTestModel(t, 80, 24)
		m.Update(animationTickMsg(time.Now()))
		view := m.View()
		if w, h := lipgloss.Width(view), lipgloss.Height(view); w != 80 || h != 24 {
			t.Errorf("splash view is %dx%d, want 80x24", w, h)
		}
	})
}
