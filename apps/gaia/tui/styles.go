package tui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// All colours come from the semantic palette in theme.go; this file only
// composes them into styles. Screens do not build styles of their own: they
// use the components in components.go, which draw from the styles below.

// Header styles.
var (
	headerBarStyle = lipgloss.NewStyle().
			Foreground(colorText).
			Background(colorSurface)

	markStyle = lipgloss.NewStyle().
			Foreground(colorBrand).
			Background(colorSurface).
			Bold(true)

	wordmarkStyle = lipgloss.NewStyle().
			Foreground(colorAccent).
			Background(colorSurface).
			Bold(true)

	versionStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted).
			Background(colorSurface)
)

// Breadcrumb styles.
var (
	breadcrumbBarStyle = lipgloss.NewStyle().
				Foreground(colorTextMuted).
				Background(colorSurfaceAlt).
				Padding(0, 1)

	breadcrumbSegmentStyle = lipgloss.NewStyle().
				Foreground(colorTextMuted).
				Background(colorSurfaceAlt)

	breadcrumbActiveStyle = lipgloss.NewStyle().
				Foreground(colorAccent).
				Background(colorSurfaceAlt).
				Bold(true)

	breadcrumbSepStyle = lipgloss.NewStyle().
				Foreground(colorBorder).
				Background(colorSurfaceAlt)
)

// Help bar styles.
var (
	helpBarStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted).
			Background(colorSurfaceAlt).
			Padding(0, 1)

	helpKeyStyle = lipgloss.NewStyle().
			Foreground(colorKey).
			Background(colorSurfaceAlt).
			Bold(true)

	helpDescStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted).
			Background(colorSurfaceAlt)

	helpSepStyle = lipgloss.NewStyle().
			Foreground(colorBorder).
			Background(colorSurfaceAlt)
)

// Heading and section label styles: the one title style of the TUI.
var (
	headingTitleStyle = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true)

	headingMetaStyle = lipgloss.NewStyle().
				Foreground(colorTextMuted)

	headingAccentStyle = lipgloss.NewStyle().
				Foreground(colorAccent)

	headingRuleStyle = lipgloss.NewStyle().
				Foreground(colorBorder)

	sectionLabelStyle = lipgloss.NewStyle().
				Foreground(colorTextMuted).
				Bold(true)

	sectionLabelFocusedStyle = lipgloss.NewStyle().
					Foreground(colorAccent).
					Bold(true)
)

// List item styles: the one list and selection style of the TUI. The
// selection is marked by an accent bar in the gutter and accent text.
var (
	itemTitleStyle = lipgloss.NewStyle().
			Foreground(colorText)

	itemDescStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted)

	itemSelectedTitleStyle = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true)

	itemSelectedDescStyle = lipgloss.NewStyle().
				Foreground(colorAccentMuted)

	// A selected row in a list that does not have the keyboard focus.
	itemHeldTitleStyle = lipgloss.NewStyle().
				Foreground(colorText).
				Bold(true)

	itemDimStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted)

	itemNoteStyle = lipgloss.NewStyle().
			Foreground(colorWarning)

	barStyle = lipgloss.NewStyle().
			Foreground(colorAccent)

	barHeldStyle = lipgloss.NewStyle().
			Foreground(colorBorder)
)

// Detail, table, empty, loading and dialog styles.
var (
	detailKeyStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted)

	detailValueStyle = lipgloss.NewStyle().
				Foreground(colorText)

	detailStrongStyle = lipgloss.NewStyle().
				Foreground(colorBrandAlt).
				Bold(true)

	separatorStyle = lipgloss.NewStyle().
			Foreground(colorBorder)

	tableHeaderStyle = lipgloss.NewStyle().
				Foreground(colorKey).
				Bold(true)

	emptyGlyphStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted)

	emptyTitleStyle = lipgloss.NewStyle().
			Foreground(colorText)

	emptyHintStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted)

	loadingLabelStyle = lipgloss.NewStyle().
				Foreground(colorTextMuted)

	dialogTitleStyle = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true)

	dialogDangerTitleStyle = lipgloss.NewStyle().
				Foreground(colorDanger).
				Bold(true)

	optionKeyStyle = lipgloss.NewStyle().
			Foreground(colorKey).
			Bold(true)
)

// applyListTheme paints the list chrome (filter, pagination, empty state)
// from the palette. The filter prompt and the pagination dots are copied into
// the list's sub-models when it is built, so they are set there directly.
func applyListTheme(l *list.Model) {
	l.Styles.TitleBar = lipgloss.NewStyle().PaddingLeft(itemGutter)
	l.Styles.Title = headingTitleStyle
	l.Styles.NoItems = lipgloss.NewStyle().Foreground(colorTextMuted).PaddingLeft(itemGutter)
	l.Styles.PaginationStyle = lipgloss.NewStyle().PaddingLeft(itemGutter)

	l.Styles.FilterPrompt = lipgloss.NewStyle().Foreground(colorKey).Bold(true)
	l.Styles.FilterCursor = lipgloss.NewStyle().Foreground(colorAccent)
	l.FilterInput.Prompt = "Filter " + glyphCrumb + " "
	l.FilterInput.PromptStyle = l.Styles.FilterPrompt
	l.FilterInput.TextStyle = lipgloss.NewStyle().Foreground(colorText)
	l.FilterInput.Cursor.Style = l.Styles.FilterCursor

	l.Styles.ActivePaginationDot = lipgloss.NewStyle().Foreground(colorAccent).SetString(glyphPage)
	l.Styles.InactivePaginationDot = lipgloss.NewStyle().Foreground(colorBorder).SetString(glyphPage)
	l.Paginator.ActiveDot = l.Styles.ActivePaginationDot.String()
	l.Paginator.InactiveDot = l.Styles.InactivePaginationDot.String()
}

// newItemList builds a themed list with the shared item delegate. The frame
// draws the screen heading and the key hints, so the list's own title, status
// bar and help line are off; the filter row appears only while a filter is
// being typed (see syncFilterRow).
func newItemList(items []list.Item, d itemDelegate) list.Model {
	l := list.New(items, d, 0, 0)
	applyListTheme(&l)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetShowFilter(false)
	l.SetShowPagination(false)
	return l
}

// newMenuList builds one of the navigation menus: a themed list that cannot
// be filtered. Its selection bar is drawn by menuView, which can glide it.
func newMenuList(items []list.Item) list.Model {
	l := newItemList(items, itemDelegate{focused: true, desc: true})
	l.SetFilteringEnabled(false)
	return l
}

// formWidth is the widest a form gets; narrower terminals shrink it.
const formWidth = 64

// formTheme returns the huh theme used by every form: the one form field
// style of the TUI. The focused field carries the same accent bar as the
// selected row of a list; its label is accented, its hint is muted and its
// error is red.
func formTheme() *huh.Theme {
	t := huh.ThemeBase()
	f := &t.Focused

	f.Base = f.Base.BorderForeground(colorAccent)
	f.Card = f.Base
	f.Title = f.Title.Foreground(colorAccent).Bold(true)
	f.NoteTitle = f.NoteTitle.Foreground(colorAccent).Bold(true).MarginBottom(1)
	f.Description = f.Description.Foreground(colorTextMuted)
	f.ErrorIndicator = lipgloss.NewStyle().Foreground(colorDanger).SetString(" " + glyphError)
	f.ErrorMessage = lipgloss.NewStyle().Foreground(colorDanger).SetString(glyphError)
	f.SelectSelector = lipgloss.NewStyle().Foreground(colorAccent).SetString(glyphCrumb + " ")
	f.NextIndicator = f.NextIndicator.Foreground(colorKey)
	f.PrevIndicator = f.PrevIndicator.Foreground(colorKey)
	f.Option = f.Option.Foreground(colorText)
	f.MultiSelectSelector = lipgloss.NewStyle().Foreground(colorAccent).SetString(glyphCrumb + " ")
	f.SelectedOption = f.SelectedOption.Foreground(colorSuccess)
	f.SelectedPrefix = lipgloss.NewStyle().Foreground(colorSuccess).SetString("[" + glyphSuccess + "] ")
	f.UnselectedOption = f.UnselectedOption.Foreground(colorText)
	f.UnselectedPrefix = lipgloss.NewStyle().Foreground(colorTextMuted).SetString("[ ] ")
	f.FocusedButton = f.FocusedButton.Foreground(colorOnFill).Background(colorAccent).Bold(true)
	f.Next = f.FocusedButton
	f.BlurredButton = f.BlurredButton.Foreground(colorText).Background(colorSurface)
	f.TextInput.Cursor = f.TextInput.Cursor.Foreground(colorAccent)
	f.TextInput.Placeholder = f.TextInput.Placeholder.Foreground(colorTextMuted)
	f.TextInput.Prompt = f.TextInput.Prompt.Foreground(colorKey).Bold(true)
	f.TextInput.Text = f.TextInput.Text.Foreground(colorText)

	// Blurred is Focused without the bar: a hidden border keeps the fields
	// aligned, the label drops to the text colour and the selectors go quiet.
	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base
	t.Blurred.Title = lipgloss.NewStyle().Foreground(colorText).Bold(true)
	t.Blurred.SelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Blurred.MultiSelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Blurred.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(colorTextMuted).Bold(false)
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()

	// The group style only wraps the footer, where huh lists the errors of
	// the fields: indent it to the field text, wrapped rows included.
	t.Group.Base = lipgloss.NewStyle().PaddingLeft(itemGutter)
	t.Group.Title = t.Focused.Title
	t.Group.Description = t.Focused.Description
	return t
}

// dialogFormTheme is formTheme for a form shown inside a dialog box. The box
// already frames the question, so the field loses its focus bar; a danger
// dialog asks in red.
func dialogFormTheme(danger bool) *huh.Theme {
	t := formTheme()
	t.Focused.Base = lipgloss.NewStyle()
	t.Focused.Card = t.Focused.Base
	t.Blurred.Base = lipgloss.NewStyle()
	t.Blurred.Card = t.Blurred.Base
	t.Group.Base = lipgloss.NewStyle()
	if danger {
		t.Focused.Title = dialogDangerTitleStyle
	} else {
		t.Focused.Title = dialogTitleStyle
	}
	return t
}

// newForm builds a form with the shared theme. huh's own key hints are off:
// the frame's help bar shows them, in one place, for every screen.
func newForm(groups ...*huh.Group) *huh.Form {
	return huh.NewForm(groups...).WithTheme(formTheme()).WithShowHelp(false)
}

// newDialogForm builds a form that is drawn inside a dialog box.
func newDialogForm(danger bool, groups ...*huh.Group) *huh.Form {
	return huh.NewForm(groups...).WithTheme(dialogFormTheme(danger)).WithShowHelp(false)
}
