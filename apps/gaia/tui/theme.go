package tui

import (
	"math"

	"github.com/charmbracelet/lipgloss"
)

// theme.go is the only file in package tui allowed to construct colours.
// Every other file references the semantic tokens below, so the whole TUI can
// be re-themed here and reads well on both light and dark terminals.
// theme_test.go fails the build if a colour literal appears anywhere else.

// paletteColor is the type of every palette token, for the files that pass
// tokens around but may not name a lipgloss colour type themselves.
type paletteColor = lipgloss.AdaptiveColor

// Semantic palette. Each token is an AdaptiveColor: lipgloss picks Light or
// Dark depending on the terminal background.
var (
	// colorBrand is the earth green used for marks and the land of the splash globe.
	colorBrand = lipgloss.AdaptiveColor{Dark: "#10B981", Light: "#047857"}
	// colorBrandAlt is the teal used for policy paths.
	colorBrandAlt = lipgloss.AdaptiveColor{Dark: "#14B8A6", Light: "#0F766E"}
	// colorSea is the sea of the splash globe: bluer and quieter than the
	// brand green, so land and water differ in hue as well as in dot density.
	colorSea = lipgloss.AdaptiveColor{Dark: "#0EA5E9", Light: "#0369A1"}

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

	// colorInfo is for neutral notices and work in progress: info banners and
	// the loading indicator.
	colorInfo = lipgloss.AdaptiveColor{Dark: "#38BDF8", Light: "#0369A1"}

	// Tinted backgrounds for message banners.
	colorSuccessSurface = lipgloss.AdaptiveColor{Dark: "#064E3B", Light: "#D1FAE5"}
	colorWarningSurface = lipgloss.AdaptiveColor{Dark: "#78350F", Light: "#FEF3C7"}
	colorDangerSurface  = lipgloss.AdaptiveColor{Dark: "#7F1D1D", Light: "#FEE2E2"}
	colorInfoSurface    = lipgloss.AdaptiveColor{Dark: "#0C4A6E", Light: "#E0F2FE"}
)

// mixColor blends palette token a into b; t is clamped to [0, 1] and the
// endpoints reproduce the tokens exactly. Animations use it to ease between
// two states without leaving the palette.
func mixColor(a, b paletteColor, t float64) paletteColor {
	return blendAdaptive(a, b, t)
}

// globeColor is the colour of a cell of the splash globe. land is the share of
// the cell that is land (0 is open sea, 1 is all land) and light is how lit it
// is (0 is the night side, 1 is full sun); both are clamped to [0, 1]. The
// night side fades towards the background rather than to black, so it works
// on light terminals too. Light and Dark values are blended separately.
func globeColor(land, light float64) lipgloss.AdaptiveColor {
	surface := blendAdaptive(colorSea, colorBrand, land)
	return blendAdaptive(colorSurfaceAlt, surface, globeNightGlow+(1-globeNightGlow)*clamp01(light))
}

// globeNightGlow is how much colour the night side of the globe keeps.
const globeNightGlow = 0.38

// fadeInColor blends colorSurfaceAlt into c, for text that fades in from the
// background; t is clamped to [0, 1].
func fadeInColor(c lipgloss.AdaptiveColor, t float64) lipgloss.AdaptiveColor {
	return blendAdaptive(colorSurfaceAlt, c, t)
}

func blendAdaptive(a, b lipgloss.AdaptiveColor, t float64) lipgloss.AdaptiveColor {
	t = clamp01(t)
	return lipgloss.AdaptiveColor{
		Light: blendHex(a.Light, b.Light, t),
		Dark:  blendHex(a.Dark, b.Dark, t),
	}
}

// blendHex linearly interpolates two "#RRGGBB" colours in RGB space. The
// endpoints are returned verbatim so t=0 and t=1 reproduce the palette tokens.
func blendHex(a, b string, t float64) string {
	if t <= 0 {
		return a
	}
	if t >= 1 {
		return b
	}
	ar, ag, ab, okA := parseHex(a)
	br, bg, bb, okB := parseHex(b)
	if !okA || !okB {
		return a
	}
	mix := func(x, y int) int { return int(math.Round(float64(x) + float64(y-x)*t)) }
	return formatHex(mix(ar, br), mix(ag, bg), mix(ab, bb))
}

// parseHex reads a "#RRGGBB" string.
func parseHex(s string) (r, g, b int, ok bool) {
	if len(s) != 7 || s[0] != '#' {
		return 0, 0, 0, false
	}
	var v [3]int
	for i := 0; i < 3; i++ {
		hi, okHi := hexDigit(s[1+2*i])
		lo, okLo := hexDigit(s[2+2*i])
		if !okHi || !okLo {
			return 0, 0, 0, false
		}
		v[i] = hi<<4 | lo
	}
	return v[0], v[1], v[2], true
}

func hexDigit(c byte) (int, bool) {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0'), true
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10, true
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10, true
	}
	return 0, false
}

func formatHex(r, g, b int) string {
	const digits = "0123456789ABCDEF"
	clamp := func(v int) int { return min(max(v, 0), 255) }
	r, g, b = clamp(r), clamp(g), clamp(b)
	return string([]byte{'#',
		digits[r>>4], digits[r&15],
		digits[g>>4], digits[g&15],
		digits[b>>4], digits[b&15]})
}
