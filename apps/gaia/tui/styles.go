package tui

import (
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/lipgloss"
)

// All colours come from the semantic palette in theme.go; this file only
// composes them into styles.

// titleStyle is used for menu and list titles.
var titleStyle = lipgloss.NewStyle().
	Bold(true).
	Foreground(colorAccent).
	PaddingLeft(1)

// Header styles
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

	// Status badges with high visibility
	statusBadgeUnlocked = lipgloss.NewStyle().
				Foreground(colorOnFill).
				Background(colorSuccess).
				Bold(true).
				Padding(0, 1)

	statusBadgeLocked = lipgloss.NewStyle().
				Foreground(colorOnFill).
				Background(colorWarning).
				Bold(true).
				Padding(0, 1)

	statusBadgeOffline = lipgloss.NewStyle().
				Foreground(colorOnDanger).
				Background(colorDanger).
				Bold(true).
				Padding(0, 1)
)

// Message banner styles
var (
	messageBannerBase = lipgloss.NewStyle().
				Padding(0, 2).
				Bold(true)

	errorBannerStyle = messageBannerBase.
				Foreground(colorText).
				Background(colorDangerSurface)

	successBannerStyle = messageBannerBase.
				Foreground(colorText).
				Background(colorSuccessSurface)

	warningBannerStyle = messageBannerBase.
				Foreground(colorText).
				Background(colorWarningSurface)

	infoBannerStyle = messageBannerBase.
			Foreground(colorText).
			Background(colorSurface)
)

// Help bar styles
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

// Title banner style (indigo fill)
var viewerTitleStyle = lipgloss.NewStyle().
	Foreground(colorOnFill).
	Background(colorKey).
	Bold(true).
	Padding(0, 1)

// Subtitle style (muted text)
var viewerSubtitleStyle = lipgloss.NewStyle().
	Foreground(colorTextMuted).
	Padding(1, 0, 1, 0)

// Custom list item styles
var (
	itemTitleStyle = lipgloss.NewStyle().
			Foreground(colorText)

	itemDescStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted)

	selectedItemTitleStyle = lipgloss.NewStyle().
				Foreground(colorAccent).
				Bold(true)

	selectedItemDescStyle = lipgloss.NewStyle().
				Foreground(colorAccentMuted)

	paneBorderUnselectedStyle = lipgloss.NewStyle().
					Padding(0, 1)

	detailKeyStyle = lipgloss.NewStyle().
			Foreground(colorTextMuted)

	detailValueStyle = lipgloss.NewStyle().
				Foreground(colorText)

	separatorStyle = lipgloss.NewStyle().
			Foreground(colorBorder)

	statusBarTextStyle = lipgloss.NewStyle().
				Foreground(colorTextMuted).
				Padding(0, 1)

	statusBarReadyStyle = lipgloss.NewStyle().
				Foreground(colorOnFill).
				Background(colorBrand).
				Bold(true).
				Padding(0, 1)
)

// Content box styles
var contentBoxStyle = lipgloss.NewStyle().
	Border(lipgloss.RoundedBorder()).
	BorderForeground(colorBorder).
	Padding(1, 2)

// Breadcrumb styles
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

// newThemedDelegate returns a list item delegate styled from the palette,
// replacing the default magenta selection.
func newThemedDelegate() list.DefaultDelegate {
	d := list.NewDefaultDelegate()
	d.Styles.NormalTitle = d.Styles.NormalTitle.Foreground(colorText)
	d.Styles.NormalDesc = d.Styles.NormalDesc.Foreground(colorTextMuted)
	d.Styles.SelectedTitle = d.Styles.SelectedTitle.
		Foreground(colorAccent).
		BorderForeground(colorAccent).
		Bold(true)
	d.Styles.SelectedDesc = d.Styles.SelectedDesc.
		Foreground(colorAccentMuted).
		BorderForeground(colorAccent)
	d.Styles.DimmedTitle = d.Styles.DimmedTitle.Foreground(colorTextMuted)
	d.Styles.DimmedDesc = d.Styles.DimmedDesc.Foreground(colorTextMuted)
	return d
}

// applyListTheme paints the list chrome (title, status, pagination, filter)
// from the palette.
func applyListTheme(l *list.Model) {
	l.Styles.Title = titleStyle
	l.Styles.StatusBar = l.Styles.StatusBar.Foreground(colorTextMuted)
	l.Styles.StatusEmpty = l.Styles.StatusEmpty.Foreground(colorTextMuted)
	l.Styles.StatusBarActiveFilter = l.Styles.StatusBarActiveFilter.Foreground(colorKey)
	l.Styles.StatusBarFilterCount = l.Styles.StatusBarFilterCount.Foreground(colorTextMuted)
	l.Styles.NoItems = l.Styles.NoItems.Foreground(colorTextMuted)
	l.Styles.FilterPrompt = l.Styles.FilterPrompt.Foreground(colorKey)
	l.Styles.FilterCursor = l.Styles.FilterCursor.Foreground(colorAccent)
	l.Styles.ActivePaginationDot = l.Styles.ActivePaginationDot.Foreground(colorAccent)
	l.Styles.InactivePaginationDot = l.Styles.InactivePaginationDot.Foreground(colorBorder)
	l.Styles.DividerDot = l.Styles.DividerDot.Foreground(colorBorder)
}

// newMenuList builds one of the themed navigation menus. Filtering and the
// status bar stay off exactly as before; the list's own help line is hidden
// because the frame's help bar already shows the key hints.
func newMenuList(items []list.Item, title string) list.Model {
	l := list.New(items, newThemedDelegate(), 0, 0)
	l.Title = title
	applyListTheme(&l)
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)
	l.SetShowHelp(false)
	return l
}

// formTheme returns the huh theme used by every form, built from the palette
// and mirroring the field structure of huh's own ThemeCharm.
func formTheme() *huh.Theme {
	t := huh.ThemeBase()
	f := &t.Focused

	f.Base = f.Base.BorderForeground(colorBorder)
	f.Card = f.Base
	f.Title = f.Title.Foreground(colorAccent).Bold(true)
	f.NoteTitle = f.NoteTitle.Foreground(colorAccent).Bold(true).MarginBottom(1)
	f.Description = f.Description.Foreground(colorTextMuted)
	f.ErrorIndicator = f.ErrorIndicator.Foreground(colorDanger)
	f.ErrorMessage = f.ErrorMessage.Foreground(colorDanger)
	f.SelectSelector = f.SelectSelector.Foreground(colorKey)
	f.NextIndicator = f.NextIndicator.Foreground(colorKey)
	f.PrevIndicator = f.PrevIndicator.Foreground(colorKey)
	f.Option = f.Option.Foreground(colorText)
	f.MultiSelectSelector = f.MultiSelectSelector.Foreground(colorKey)
	f.SelectedOption = f.SelectedOption.Foreground(colorSuccess)
	f.SelectedPrefix = f.SelectedPrefix.Foreground(colorSuccess)
	f.UnselectedOption = f.UnselectedOption.Foreground(colorText)
	f.UnselectedPrefix = f.UnselectedPrefix.Foreground(colorTextMuted)
	f.FocusedButton = f.FocusedButton.Foreground(colorOnFill).Background(colorAccent)
	f.Next = f.FocusedButton
	f.BlurredButton = f.BlurredButton.Foreground(colorText).Background(colorSurface)
	f.TextInput.Cursor = f.TextInput.Cursor.Foreground(colorAccent)
	f.TextInput.Placeholder = f.TextInput.Placeholder.Foreground(colorTextMuted)
	f.TextInput.Prompt = f.TextInput.Prompt.Foreground(colorKey)

	// Blurred is Focused with a hidden border, dimmed titles and no
	// navigation indicators.
	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base
	t.Blurred.Title = t.Focused.Title.Foreground(colorTextMuted)
	t.Blurred.MultiSelectSelector = lipgloss.NewStyle().SetString("  ")
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()

	t.Group.Title = t.Focused.Title
	t.Group.Description = t.Focused.Description
	return t
}
