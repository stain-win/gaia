package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// itemGutter is the width of the gutter left of every list row. The selection
// bar lives in its first cell; form fields are indented by the same amount, so
// list text and field text share one left edge.
const itemGutter = 2

// notedItem is implemented by list items whose description is a caveat (the
// entry cannot be used right now); the caveat is drawn in the warning colour.
type notedItem interface {
	Noted() bool
}

// itemDelegate renders the rows of every list in the TUI: menus, the policy
// list and both lists of the record inspector. One delegate means one
// selection style: an accent bar in the gutter and accent text, muted when the
// list does not have the keyboard focus.
type itemDelegate struct {
	focused bool // the list has the keyboard focus
	desc    bool // rows show the item description under the title
	gap     bool // a blank row separates the items
	bar     bool // the delegate draws the selection bar (menus draw their own)
}

// Height is the number of rows one item takes.
func (d itemDelegate) Height() int {
	if d.desc {
		return 2
	}
	return 1
}

// Spacing is the number of blank rows between items.
func (d itemDelegate) Spacing() int {
	if d.gap {
		return 1
	}
	return 0
}

// pitch is the distance in rows from one item to the next.
func (d itemDelegate) pitch() int { return d.Height() + d.Spacing() }

// Update is a no-op: rows have no behaviour of their own.
func (d itemDelegate) Update(tea.Msg, *list.Model) tea.Cmd { return nil }

// Render draws one row. While a filter is being typed nothing is selected and
// the matched runes are underlined, as the stock bubbles delegate does.
func (d itemDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	it, ok := item.(list.DefaultItem)
	if !ok {
		return
	}
	textW := max(m.Width()-itemGutter, 1)
	title := truncateCells(it.Title(), textW)
	desc := truncateCells(it.Description(), textW)

	filtering := m.FilterState() == list.Filtering
	selected := index == m.Index() && !filtering
	noted := false
	if n, ok := item.(notedItem); ok {
		noted = n.Noted()
	}

	titleStyle, descStyle := itemTitleStyle, itemDescStyle
	gutter := strings.Repeat(" ", itemGutter)
	switch {
	case filtering && m.FilterValue() == "":
		titleStyle, descStyle = itemDimStyle, itemDimStyle
	case selected && d.focused:
		titleStyle, descStyle = itemSelectedTitleStyle, itemSelectedDescStyle
		if d.bar {
			gutter = barStyle.Render(glyphBar) + strings.Repeat(" ", itemGutter-1)
		}
	case selected:
		titleStyle = itemHeldTitleStyle
		if d.bar {
			gutter = barHeldStyle.Render(glyphBar) + strings.Repeat(" ", itemGutter-1)
		}
	case noted:
		titleStyle = itemDimStyle
	}
	if noted {
		descStyle = itemNoteStyle
	}

	if m.FilterState() != list.Unfiltered {
		title = lipgloss.StyleRunes(title, m.MatchesForItem(index), titleStyle.Underline(true), titleStyle)
	} else {
		title = titleStyle.Render(title)
	}

	_, _ = fmt.Fprint(w, gutter+title)
	if d.Height() > 1 {
		_, _ = fmt.Fprint(w, "\n"+strings.Repeat(" ", itemGutter)+descStyle.Render(desc))
	}
}

// fitItemList sizes a list to w x h and chooses what it can afford to show.
// The pagination dots take a row, so they appear only when the items do not
// fit on one page; the filter row appears only while a filter is being typed.
func fitItemList(l *list.Model, d itemDelegate, w, h int) {
	w, h = max(w, 1), max(h, 1)
	filtering := l.FilterState() == list.Filtering
	avail := h
	if filtering {
		avail--
	}
	paged := len(l.VisibleItems()) > max(avail/d.pitch(), 1)

	l.SetDelegate(d)
	if l.ShowFilter() != filtering {
		l.SetShowFilter(filtering)
	}
	if l.ShowPagination() != paged {
		l.SetShowPagination(paged)
	}
	l.SetSize(w, h)
}

// itemShapes are the densities a list of described items can take, roomiest
// first: description and a blank row between items, description only, title
// only.
var itemShapes = [...]itemDelegate{
	{desc: true, gap: true},
	{desc: true},
	{},
}

// shapeFor returns the roomiest shape in which n items fit in h rows, or the
// densest one when none does.
func shapeFor(n, h int) itemDelegate {
	for _, d := range itemShapes {
		if n*d.pitch()-d.Spacing() <= h {
			return d
		}
	}
	return itemShapes[len(itemShapes)-1]
}

// fitMenu sizes a navigation menu and returns the shape it was given. A menu
// shows each entry with its description and a blank row under it; when that
// does not fit in h rows it tightens, and it pages when even one row per entry
// is too tall.
func fitMenu(l *list.Model, w, h int) itemDelegate {
	w, h = max(w, 1), max(h, 1)
	n := len(l.Items())
	d := shapeFor(n, h)
	d.focused = true
	// The list needs a whole pitch per entry to keep them on one page; the
	// blank row under the last entry may fall outside the body.
	rows := n * d.pitch()
	paged := rows-d.Spacing() > h
	if paged {
		rows = h
	}

	// The page dots take a row of their own; below three rows the entries
	// need it more.
	dots := paged && h >= 3

	l.SetDelegate(d)
	if l.ShowPagination() != dots {
		l.SetShowPagination(dots)
	}
	l.SetSize(w, max(rows, 1))
	return d
}

// barSpan is the rows [top, bottom) of a list view covered by the selection
// bar.
type barSpan struct {
	top, bottom int
}

// menuBarRest returns where the selection bar of a menu rests: beside the
// selected entry. ok is false when the menu has nothing selected.
func menuBarRest(l *list.Model, d itemDelegate) (span barSpan, ok bool) {
	if len(l.Items()) == 0 {
		return barSpan{}, false
	}
	row := l.Index() - l.Paginator.Page*l.Paginator.PerPage
	if row < 0 {
		return barSpan{}, false
	}
	return barSpan{top: row * d.pitch(), bottom: row*d.pitch() + d.Height()}, true
}

// menuView renders a menu with its selection bar drawn over the gutter at
// span. Drawing the bar here, rather than in the row delegate, is what lets it
// glide between entries (see glideSpan).
func menuView(l *list.Model, span barSpan, ok bool) string {
	view := l.View()
	if !ok {
		return view
	}
	lines := strings.Split(view, "\n")
	bar := barStyle.Render(glyphBar)
	for i := max(span.top, 0); i < span.bottom && i < len(lines); i++ {
		switch {
		case lines[i] == "":
			lines[i] = bar
		case strings.HasPrefix(lines[i], " "):
			lines[i] = bar + lines[i][1:]
		}
	}
	return strings.Join(lines, "\n")
}
