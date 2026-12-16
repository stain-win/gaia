package tui

import "github.com/charmbracelet/lipgloss"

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
