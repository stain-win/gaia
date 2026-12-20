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
)

// plain strips the colour sequences from rendered output.
func plain(s string) string { return ansiSGR.ReplaceAllString(s, "") }

// send feeds msgs to m in order.
func send(m *model, msgs ...tea.Msg) *model {
	for _, msg := range msgs {
		next, _ := m.Update(msg)
		m = next.(*model)
	}
	return m
}

// assertFits fails when block is wider than w or, with h > 0, not h rows tall.
func assertFits(t *testing.T, block string, w, h int) {
	t.Helper()
	lines := strings.Split(block, "\n")
	if h > 0 && len(lines) != h {
		t.Fatalf("height = %d, want %d", len(lines), h)
	}
	for i, line := range lines {
		if lw := lipgloss.Width(line); lw > w {
			t.Fatalf("line %d is %d wide, want at most %d: %q", i, lw, w, line)
		}
	}
}

// TestGlyphsAreSingleCell: every glyph of the set takes exactly one cell, so
// no glyph can push a row out of alignment.
func TestGlyphsAreSingleCell(t *testing.T) {
	glyphs := map[string]string{
		"mark": glyphMark, "on": glyphOn, "half": glyphHalf, "off": glyphOff,
		"crumb": glyphCrumb, "bar": glyphBar, "edge": glyphEdge,
		"success": glyphSuccess, "error": glyphError, "warning": glyphWarning,
		"empty": glyphEmpty, "dot": glyphDot, "page": glyphPage, "rule": glyphRule,
		"ruleBold": glyphRuleBold, "ellipsis": glyphEllipsis,
		"spark": glyphSpark, "sparkDim": glyphSparkDim,
	}
	for i, g := range glyphTurn {
		glyphs[fmt.Sprintf("turn%d", i)] = g
	}
	for name, g := range glyphs {
		if n := len([]rune(g)); n != 1 {
			t.Errorf("glyph %s = %q is %d runes, want 1", name, g, n)
		}
		if w := lipgloss.Width(g); w != 1 {
			t.Errorf("glyph %s = %q is %d cells wide, want 1", name, g, w)
		}
	}
}

// TestNoEmojiInSource: emoji are two cells wide in some terminals and one in
// others, which breaks alignment, so the TUI draws none. The check covers
// every non-test file: no variation selector, nothing from the emoji planes or
// the miscellaneous-symbols block, and no rune wider than one cell.
func TestNoEmojiInSource(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for i, line := range strings.Split(string(src), "\n") {
			for _, r := range line {
				switch {
				case r < 0x80:
				case r == 0xFE0F:
					t.Errorf("%s:%d: emoji variation selector", name, i+1)
				case r >= 0x1F000 || (r >= 0x2600 && r <= 0x26FF):
					t.Errorf("%s:%d: emoji %q", name, i+1, r)
				case lipgloss.Width(string(r)) > 1:
					t.Errorf("%s:%d: %q is wider than one cell", name, i+1, r)
				}
			}
		}
	}
}

func TestHeading(t *testing.T) {
	tests := []struct {
		name     string
		title    string
		meta     string
		w        int
		wantMeta bool
	}{
		{"title and meta", "Records", "3 clients", 60, true},
		{"no meta", "Records", "", 60, false},
		{"meta dropped when it does not fit", "Registered Clients", "a long fact about it", 30, false},
		{"title cut to the width", "Registered Clients", "", 8, false},
		{"one cell", "Records", "x", 1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := heading(tt.title, tt.meta, tt.w)
			assertFits(t, out, tt.w, 2)
			rows := strings.Split(out, "\n")
			if got := lipgloss.Width(rows[1]); got != tt.w {
				t.Errorf("rule is %d wide, want %d", got, tt.w)
			}
			if got := tt.meta != "" && strings.Contains(rows[0], tt.meta); got != tt.wantMeta {
				t.Errorf("meta shown = %v, want %v: %q", got, tt.wantMeta, rows[0])
			}
			if tt.wantMeta && lipgloss.Width(rows[0]) != tt.w {
				t.Errorf("meta is not right-aligned: row is %d wide, want %d", lipgloss.Width(rows[0]), tt.w)
			}
		})
	}
}

func TestBlockHelpers(t *testing.T) {
	ragged := "a\nlonger line\n\nmid"
	t.Run("squareBlock pads every row", func(t *testing.T) {
		for _, w := range []int{1, 5, 11, 30} {
			for i, line := range strings.Split(squareBlock(ragged, w), "\n") {
				if got := lipgloss.Width(line); got != w {
					t.Errorf("width %d: row %d is %d wide", w, i, got)
				}
			}
		}
	})
	t.Run("boxBlock is exact", func(t *testing.T) {
		for _, sz := range [][2]int{{1, 1}, {4, 2}, {20, 4}, {20, 9}} {
			out := boxBlock(ragged, sz[0], sz[1])
			assertFits(t, out, sz[0], sz[1])
			for i, line := range strings.Split(out, "\n") {
				if got := lipgloss.Width(line); got != sz[0] {
					t.Errorf("%dx%d: row %d is %d wide", sz[0], sz[1], i, got)
				}
			}
		}
	})
	t.Run("indentBlock shifts every row", func(t *testing.T) {
		for _, line := range strings.Split(indentBlock("a\nb", 3), "\n") {
			if !strings.HasPrefix(line, "   ") {
				t.Errorf("row %q is not indented", line)
			}
		}
		if indentBlock("a", 0) != "a" || indentBlock("a", -2) != "a" {
			t.Error("a non-positive indent must leave the block alone")
		}
	})
}

// TestRenderTableAlignsStyledCells: styled cells are measured by their printed
// width, so a pill in one row and plain text in the next start in the same
// column, under the header.
func TestRenderTableAlignsStyledCells(t *testing.T) {
	cols := []tableColumn{{"Name", 10}, {"Status", 12}, {"Created", 8}}
	out := plain(renderTable(cols, [][]string{
		{detailValueStyle.Render("web-app"), clientStatusPill("active"), "2026"},
		{"a-very-long-client-name", pill("revoked", pillDanger), "2025"},
		{"short"},
	}))
	rows := strings.Split(out, "\n")
	if len(rows) != 5 {
		t.Fatalf("rows = %d, want header, rule and 3 rows:\n%s", len(rows), out)
	}
	want := 10 + 2 + 12 + 2 + 8
	for i, row := range rows {
		if got := lipgloss.Width(row); got != want {
			t.Errorf("row %d is %d wide, want %d: %q", i, got, want, row)
		}
	}
	// column is the cell at which text starts in row.
	column := func(row, text string) int {
		i := strings.Index(row, text)
		if i < 0 {
			return -1
		}
		return lipgloss.Width(row[:i])
	}
	if column(rows[0], "NAME") != 0 || column(rows[0], "STATUS") != 12 || column(rows[0], "CREATED") != 26 {
		t.Errorf("header columns are misplaced: %q", rows[0])
	}
	for i, year := range map[int]string{2: "2026", 3: "2025"} {
		if got := column(rows[i], year); got != 26 {
			t.Errorf("row %d: third column starts at %d, want 26: %q", i, got, rows[i])
		}
	}
}

func TestDialogWidth(t *testing.T) {
	for _, w := range []int{20, 40, 60, 76, 140} {
		for _, danger := range []bool{false, true} {
			out := dialog("Delete it?", "body\nmore", w, danger)
			want := min(w, dialogMaxWidth)
			for i, line := range strings.Split(out, "\n") {
				if got := lipgloss.Width(line); got != want {
					t.Fatalf("w=%d danger=%v: row %d is %d wide, want %d", w, danger, i, got, want)
				}
			}
			if rows := lipgloss.Height(out); rows != lipgloss.Height("body\nmore")+2+dialogChromeRows {
				t.Errorf("w=%d: dialog is %d rows", w, rows)
			}
		}
	}
}

func TestEmptyAndLoadingStates(t *testing.T) {
	for _, w := range []int{12, 40, 76} {
		assertFits(t, emptyState("No policies yet", "Create one from the menu", w), w, 2)
		assertFits(t, emptyState("Nothing", "", w), w, 1)
		for _, frame := range []int{0, 1, 17, 90} {
			assertFits(t, loadingState("Loading secrets", frame, w), w, loadingGlobeRows)
		}
	}
	if loadingState("x", 0, 40) == loadingState("x", 9, 40) {
		t.Error("the loading globe does not turn with the frame")
	}
	if !hasBraille(loadingState("x", 0, 40)) {
		t.Error("the loading state has no globe")
	}
}

// TestSpinnerCells: the busy mark is always two uncoloured cells, so the
// banner can paint it and the text beside it never moves.
func TestSpinnerCells(t *testing.T) {
	seen := map[string]bool{}
	for frame := 0; frame < 3*uiFPS; frame++ {
		cells := spinnerCells(frame)
		if w := lipgloss.Width(cells); w != spinnerGlobeCols {
			t.Fatalf("frame %d: %q is %d cells wide, want %d", frame, cells, w, spinnerGlobeCols)
		}
		if strings.Contains(cells, "\x1b") {
			t.Fatalf("frame %d: the cells carry colour", frame)
		}
		seen[cells] = true
	}
	if len(seen) < 4 {
		t.Errorf("the spinner shows only %d distinct frames", len(seen))
	}
	if globeLon(0) != splashFinalLon {
		t.Errorf("a still globe faces %v, want the splash's resting view %v", globeLon(0), splashFinalLon)
	}
}

func TestCountLabel(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{{0, "0 rules"}, {1, "1 rule"}, {2, "2 rules"}, {40, "40 rules"}}
	for _, tt := range tests {
		if got := countLabel(tt.n, "rule", "rules"); got != tt.want {
			t.Errorf("countLabel(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestShapeFor(t *testing.T) {
	tests := []struct {
		n, h int
		want itemDelegate
	}{
		{3, 20, itemDelegate{desc: true, gap: true}},
		{3, 8, itemDelegate{desc: true, gap: true}},
		{3, 7, itemDelegate{desc: true}},
		{7, 20, itemDelegate{desc: true, gap: true}},
		{7, 16, itemDelegate{desc: true}},
		{7, 13, itemDelegate{}},
		{7, 3, itemDelegate{}},
		{0, 1, itemDelegate{desc: true, gap: true}},
	}
	for _, tt := range tests {
		if got := shapeFor(tt.n, tt.h); got != tt.want {
			t.Errorf("shapeFor(%d, %d) = %+v, want %+v", tt.n, tt.h, got, tt.want)
		}
	}
}

// TestFitMenu: a menu shows every entry on one page whenever one row per
// entry fits, and its view never needs more than one row beyond the room it
// was given (the blank row under the last entry).
func TestFitMenu(t *testing.T) {
	for n := 1; n <= 8; n++ {
		for h := 1; h <= 26; h++ {
			items := make([]list.Item, n)
			for i := range items {
				items[i] = menuItem{title: fmt.Sprintf("Entry %d", i), desc: "what it does"}
			}
			l := newMenuList(items)
			d := fitMenu(&l, 40, h)
			view := l.View()
			if rows := lipgloss.Height(view); rows > h+1 {
				t.Fatalf("n=%d h=%d: view is %d rows", n, h, rows)
			}
			assertFits(t, view, 40, 0)
			if n <= h {
				if l.Paginator.TotalPages != 1 {
					t.Fatalf("n=%d h=%d: %d pages, want 1", n, h, l.Paginator.TotalPages)
				}
				if !strings.Contains(view, fmt.Sprintf("Entry %d", n-1)) {
					t.Fatalf("n=%d h=%d: last entry missing:\n%s", n, h, view)
				}
			}
			if d != func() itemDelegate { s := shapeFor(n, h); s.focused = true; return s }() {
				t.Fatalf("n=%d h=%d: shape %+v", n, h, d)
			}
		}
	}
}

// TestMenuViewBar: the selection bar is drawn on the rows of the selected
// entry and nowhere else, in every shape.
func TestMenuViewBar(t *testing.T) {
	for _, h := range []int{20, 7, 4} {
		items := []list.Item{
			menuItem{title: "One", desc: "first"},
			menuItem{title: "Two", desc: "second"},
			menuItem{title: "Three", desc: "third"},
		}
		l := newMenuList(items)
		d := fitMenu(&l, 30, h)
		l.Select(1)
		span, ok := menuBarRest(&l, d)
		if !ok {
			t.Fatalf("h=%d: no bar", h)
		}
		if want := (barSpan{top: d.pitch(), bottom: d.pitch() + d.Height()}); span != want {
			t.Fatalf("h=%d: span = %+v, want %+v", h, span, want)
		}
		view := menuView(&l, span, ok)
		assertFits(t, view, 30, 0)
		for i, line := range strings.Split(plain(view), "\n") {
			inSpan := i >= span.top && i < span.bottom
			if got := strings.HasPrefix(line, glyphBar); got != inSpan {
				t.Errorf("h=%d row %d: bar = %v, want %v: %q", h, i, got, inSpan, line)
			}
		}
		if !strings.Contains(strings.Split(plain(view), "\n")[span.top], "Two") {
			t.Errorf("h=%d: the bar is not beside the selected entry:\n%s", h, plain(view))
		}
	}

	t.Run("an empty menu has no bar", func(t *testing.T) {
		l := newMenuList(nil)
		d := fitMenu(&l, 30, 10)
		if _, ok := menuBarRest(&l, d); ok {
			t.Error("an empty menu reported a bar")
		}
	})
}

// TestItemDelegateRows: rows never exceed the list width, long titles are
// cut, and only a list that draws its own bar shows one.
func TestItemDelegateRows(t *testing.T) {
	long := strings.Repeat("very-long-secret-name-", 6)
	items := []list.Item{
		secretItem{client: "c", namespace: "production", id: long, value: "v"},
		secretItem{client: "c", namespace: "staging", id: "short", value: "v"},
	}
	tests := []struct {
		name    string
		d       itemDelegate
		wantBar bool
	}{
		{"focused list with a bar", itemDelegate{focused: true, desc: true, gap: true, bar: true}, true},
		{"held list with a bar", itemDelegate{desc: true, bar: true}, true},
		{"single row", itemDelegate{focused: true, bar: true}, true},
		{"menu rows leave the bar to the menu", itemDelegate{focused: true, desc: true, gap: true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := newItemList(items, tt.d)
			fitItemList(&l, tt.d, 28, 12)
			view := plain(l.View())
			assertFits(t, view, 28, 12)
			if got := strings.Contains(view, glyphBar); got != tt.wantBar {
				t.Errorf("bar shown = %v, want %v:\n%s", got, tt.wantBar, view)
			}
			if !strings.Contains(view, glyphEllipsis) {
				t.Errorf("the long title was not cut:\n%s", view)
			}
			if got := strings.Contains(view, "staging"); got != tt.d.desc {
				t.Errorf("description shown = %v, want %v", got, tt.d.desc)
			}
		})
	}
}

// TestSecretListRowHidesValue: the list row of a secret names its namespace
// and the size of its value, never the value.
func TestSecretListRowHidesValue(t *testing.T) {
	const sentinel = "S3NT1NEL-VALUE-DO-NOT-RENDER"
	item := secretItem{client: "c", namespace: "production", id: "k", value: sentinel}
	for _, s := range []string{item.Title(), item.Description(), item.FilterValue()} {
		if strings.Contains(s, sentinel) {
			t.Errorf("list text %q holds the secret value", s)
		}
	}
	if want := fmt.Sprintf("production %s %d bytes", glyphDot, len(sentinel)); item.Description() != want {
		t.Errorf("description = %q, want %q", item.Description(), want)
	}
}
