package tui

import "github.com/charmbracelet/lipgloss"

// theme.go is the only file in package tui allowed to construct colours.
// Every other file references the semantic tokens below, so the whole TUI can
// be re-themed here and reads well on both light and dark terminals.
// theme_test.go fails the build if a colour literal appears anywhere else.

// Semantic palette. Each token is an AdaptiveColor: lipgloss picks Light or
// Dark depending on the terminal background.
var (
	// colorBrand is the earth green used for marks and the splash gradient start.
	colorBrand = lipgloss.AdaptiveColor{Dark: "#10B981", Light: "#047857"}
	// colorBrandAlt is the teal used for the splash gradient end and policy paths.
	colorBrandAlt = lipgloss.AdaptiveColor{Dark: "#14B8A6", Light: "#0F766E"}

	// colorAccent is for titles, the active crumb and list selection.
	colorAccent = lipgloss.AdaptiveColor{Dark: "#FF8C00", Light: "#C2410C"}
	// colorAccentMuted is for the description of a selected item.
	colorAccentMuted = lipgloss.AdaptiveColor{Dark: "#CC7000", Light: "#9A3412"}
	// colorKey is for key hints, prompts, table headers and title fills.
	colorKey = lipgloss.AdaptiveColor{Dark: "#818CF8", Light: "#4F46E5"}

	// Status colours.
	colorSuccess = lipgloss.AdaptiveColor{Dark: "#10B981", Light: "#047857"}
	colorWarning = lipgloss.AdaptiveColor{Dark: "#F59E0B", Light: "#B45309"}
	colorDanger  = lipgloss.AdaptiveColor{Dark: "#EF4444", Light: "#B91C1C"}

	// Neutrals.
	colorText      = lipgloss.AdaptiveColor{Dark: "#E5E7EB", Light: "#1F2937"}
	colorTextMuted = lipgloss.AdaptiveColor{Dark: "#9CA3AF", Light: "#4B5563"}
	colorBorder    = lipgloss.AdaptiveColor{Dark: "#4B5563", Light: "#D1D5DB"}

	// Surfaces. colorSurface is the header bar and info banner;
	// colorSurfaceAlt is the breadcrumb and help bars.
	colorSurface    = lipgloss.AdaptiveColor{Dark: "#1F2937", Light: "#F3F4F6"}
	colorSurfaceAlt = lipgloss.AdaptiveColor{Dark: "#111827", Light: "#E5E7EB"}

	// Text drawn on top of solid brand/success/warning/key fills.
	colorOnFill   = lipgloss.AdaptiveColor{Dark: "#111827", Light: "#FFFFFF"}
	colorOnDanger = lipgloss.AdaptiveColor{Dark: "#FFFFFF", Light: "#FFFFFF"}

	// Tinted backgrounds for message banners.
	colorSuccessSurface = lipgloss.AdaptiveColor{Dark: "#064E3B", Light: "#D1FAE5"}
	colorWarningSurface = lipgloss.AdaptiveColor{Dark: "#78350F", Light: "#FEF3C7"}
	colorDangerSurface  = lipgloss.AdaptiveColor{Dark: "#7F1D1D", Light: "#FEE2E2"}
)
