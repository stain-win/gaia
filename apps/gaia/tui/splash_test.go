package tui

import (
	"fmt"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// legacySplashFrames is the frame count of the splash this one replaced
// (measured at 60 fps, about 3.07 s); the refreshed splash must not be slower.
const legacySplashFrames = 184

// runSplash drives a fresh splash to completion and returns the frame count.
// check, when non-nil, sees every rendered frame.
func runSplash(t *testing.T, w, h int, check func(frame int, view string)) int {
	t.Helper()
	s := newSplashModel()
	s.width = w
	s.height = h
	for frame := 1; frame <= 1000; frame++ {
		done, _ := s.Update()
		view := s.View()
		if check != nil {
			check(frame, view)
		}
		if done {
			return frame
		}
	}
	t.Fatalf("splash did not complete within 1000 frames at %dx%d", w, h)
	return 0
}

func TestSplashLayoutSelection(t *testing.T) {
	tests := []struct {
		w, h int
		want splashLayout
	}{
		{80, 24, splashLarge},
		{60, 20, splashLarge},
		{40, 12, splashCompact},
		{12, 2, splashMinimal},
		{0, 0, splashLarge},
	}
	for _, tt := range tests {
		if got := splashLayoutFor(tt.w, tt.h); got != tt.want {
			t.Errorf("splashLayoutFor(%d, %d) = %v, want %v", tt.w, tt.h, got, tt.want)
		}
	}
}

func TestSplashBlockBounds(t *testing.T) {
	if w, h := splashBlockSize(splashLarge); w > 64 || h > 12 {
		t.Errorf("large block is %dx%d, want at most 64x12", w, h)
	}
	if w, h := splashBlockSize(splashCompact); w > 38 || h > 5 {
		t.Errorf("compact block is %dx%d, want at most 38x5", w, h)
	}
}

// TestSplashConverges verifies the splash settles and signals completion no
// slower than the splash it replaced, ending on the fully revealed layout.
func TestSplashConverges(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {40, 12}} {
		t.Run(fmt.Sprintf("%dx%d", sz[0], sz[1]), func(t *testing.T) {
			s := newSplashModel()
			s.width, s.height = sz[0], sz[1]
			frames := 0
			done := false
			for ; frames < legacySplashFrames && !done; frames++ {
				done, _ = s.Update()
				_ = s.View() // rendering must never panic
			}
			if !done {
				t.Fatalf("splash not done within %d frames", legacySplashFrames)
			}
			t.Logf("splash completed in %d frames", frames)

			if s.revealPos < 0.999 {
				t.Errorf("expected reveal to reach ~1.0, got %f", s.revealPos)
			}
			final := s.View()
			if !strings.Contains(final, "Secret Manager") {
				t.Errorf("final frame missing tagline:\n%s", final)
			}
			if !strings.Contains(final, displayVersion()) {
				t.Errorf("final frame missing version %q:\n%s", displayVersion(), final)
			}
		})
	}
}

func TestSplashFramesFitTerminal(t *testing.T) {
	for _, sz := range [][2]int{{80, 24}, {60, 20}, {40, 12}, {20, 6}, {10, 3}} {
		w, h := sz[0], sz[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			runSplash(t, w, h, func(frame int, view string) {
				if rows := lipgloss.Height(view); rows > h {
					t.Fatalf("frame %d has %d rows, terminal has %d", frame, rows, h)
				}
				for i, line := range strings.Split(view, "\n") {
					if lw := lipgloss.Width(line); lw > w {
						t.Fatalf("frame %d line %d is %d wide, terminal is %d", frame, i, lw, w)
					}
				}
			})
		})
	}
}

func TestSplashFinalFrameShowsWordmarkAtLargeSize(t *testing.T) {
	s := newSplashModel()
	s.width, s.height = 80, 24
	for i := 0; i < 1000; i++ {
		if done, _ := s.Update(); done {
			break
		}
	}
	final := s.View()
	// The wordmark is drawn with block characters.
	if !strings.ContainsAny(final, "█▀▄") {
		t.Errorf("expected block-letter wordmark in final frame:\n%s", final)
	}
}

// TestSplashViewBeforeSize ensures rendering is safe before a window size arrives.
func TestSplashViewBeforeSize(t *testing.T) {
	s := newSplashModel()
	if got := s.View(); got == "" {
		t.Error("expected non-empty view even before size is known")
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
		for i := 0; i < legacySplashFrames && m.activeScreen == splashScreen; i++ {
			m.Update(animationTickMsg(time.Now()))
		}
		if m.activeScreen != mainMenu || !m.splashComplete {
			t.Errorf("screen = %v after ticks, want mainMenu", m.activeScreen)
		}
	})
}
