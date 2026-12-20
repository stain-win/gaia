package tui

import (
	"math"
	"strings"
	"sync"

	"github.com/charmbracelet/lipgloss"
)

// The splash globe is the Earth drawn in braille. Every terminal cell holds a
// 2x4 grid of braille dots, so a globe of c x r cells is a 2c x 4r dot bitmap
// that is shaded dot by dot: land is drawn dense, sea as a sparse lattice, and
// both thin out towards the night side. The continents therefore read through
// dot density alone, and colour (one per cell) only reinforces them.

// landMask is a coarse equirectangular map of the Earth: 72x36 cells of five
// degrees each. Row 0 is 90..85 N and column 0 is 180..175 W; '#' is land.
// It is deliberately rough: sampleLandMask smooths it into rounded coastlines.
var landMask = [landMaskRows]string{
	"........................................................................", // 87.5 N
	"..................##############........................................", // 82.5 N
	"............#########.##########.......##..............###..............", // 77.5 N
	"...........###########...#######...............#..############..........", // 72.5 N
	"##.#####################.######........#################################", // 67.5 N
	"...###############..###...##...##....###################################", // 62.5 N
	"....#....########...####...........#.###########################...##...", // 57.5 N
	"..........###############.........##.############################..#....", // 52.5 N
	"...........##############..........##############################.......", // 47.5 N
	"...........###########............###.####..##.################.#.......", // 42.5 N
	"...........##########.............##.....#####.#############.#.#........", // 37.5 N
	"............########..............#####.#..#################..#.........", // 32.5 N
	".............####..#.............###########################............", // 27.5 N
	"...............##..##............##########.####..#########.#...........", // 22.5 N
	"...............####..#...........###########.##....##..###..#...........", // 17.5 N
	"..................#.............#############......#....##..#...........", // 12.5 N
	"...................######........#############.....#....#...#...........", //  7.5 N
	"....................######............#######..........##.##............", //  2.5 N
	"....................########..........######............#.#.#.##........", //  2.5 S
	"....................#########.........######.............##....###......", //  7.5 S
	"....................########...........#####.#................#.#.......", // 12.5 S
	".....................#######..........######.#..............#####.......", // 17.5 S
	"......................######...........####..#.............#######......", // 22.5 S
	"......................####.............####................########.....", // 27.5 S
	"......................####..............##.................##..####.....", // 32.5 S
	".....................####.......................................##.....#", // 37.5 S
	".....................##..........................................#....#.", // 42.5 S
	".....................##..............................................#..", // 47.5 S
	".....................##.................................................", // 52.5 S
	"........................................................................", // 57.5 S
	"........................#...............................................", // 62.5 S
	"......................##......................######################....", // 67.5 S
	".....###################........#####################################...", // 72.5 S
	"....#####################....########################################...", // 77.5 S
	"########################################################################", // 82.5 S
	"########################################################################", // 87.5 S
}

const (
	landMaskCols = 72
	landMaskRows = 36

	// landGridCols and landGridRows size the one-degree grid the renderer
	// looks dots up in.
	landGridCols = 360
	landGridRows = 180
)

// sampleLandMask returns the land coverage (0..1) at a point, interpolating
// landMask bilinearly between cell centres. Longitude wraps; latitude clamps.
func sampleLandMask(lat, lon float64) float64 {
	const step = 360.0 / landMaskCols
	u := (lon+180)/step - 0.5
	v := (90-lat)/step - 0.5
	u0, v0 := math.Floor(u), math.Floor(v)
	fu, fv := u-u0, v-v0

	at := func(row, col int) float64 {
		row = min(max(row, 0), landMaskRows-1)
		col = ((col % landMaskCols) + landMaskCols) % landMaskCols
		if landMask[row][col] == '#' {
			return 1
		}
		return 0
	}
	r, c := int(v0), int(u0)
	top := at(r, c)*(1-fu) + at(r, c+1)*fu
	bottom := at(r+1, c)*(1-fu) + at(r+1, c+1)*fu
	return top*(1-fv) + bottom*fv
}

// landGrid is landMask resampled once to one-degree cells, so a frame costs
// one array lookup per dot. Row 0 is 90..89 N, column 0 is 180..179 W.
var landGrid = sync.OnceValue(func() *[landGridRows][landGridCols]bool {
	var g [landGridRows][landGridCols]bool
	for r := range g {
		lat := 89.5 - float64(r)
		for c := range g[r] {
			g[r][c] = sampleLandMask(lat, float64(c)-179.5) > 0.5
		}
	}
	return &g
})

// isLand reports whether a point (degrees north, degrees east) is on land.
func isLand(lat, lon float64) bool {
	return landGrid()[landGridRow(lat)][landGridCol(lon)]
}

func landGridRow(lat float64) int {
	return min(max(int(math.Floor(90-lat)), 0), landGridRows-1)
}

func landGridCol(lon float64) int {
	c := int(math.Floor(lon+180)) % landGridCols
	if c < 0 {
		c += landGridCols
	}
	return c
}

// Braille geometry.
const (
	brailleBlank = '\u2800'
	brailleDotsX = 2 // dot columns per cell
	brailleDotsY = 4 // dot rows per cell

	// cellAspect is the assumed height/width ratio of a terminal cell. At 2
	// the dot pitch is the same in both directions, so a globe of 2n x n
	// cells is round.
	cellAspect = 2.0
)

// brailleBits maps a dot at [row][column] within a cell to its bit in the
// Unicode braille block.
var brailleBits = [brailleDotsY][brailleDotsX]rune{
	{0x01, 0x08},
	{0x02, 0x10},
	{0x04, 0x20},
	{0x40, 0x80},
}

// bayer4 is the 4x4 ordered-dither matrix; ditherThreshold normalises it.
var bayer4 = [4][4]float64{
	{0, 8, 2, 10},
	{12, 4, 14, 6},
	{3, 11, 1, 9},
	{15, 7, 13, 5},
}

// ditherThreshold is the screen-fixed threshold a density must exceed for the
// dot at (x, y) to be drawn. Being fixed to the screen, the pattern does not
// shimmer while the globe turns underneath it.
func ditherThreshold(x, y int) float64 {
	return (bayer4[y%4][x%4] + 0.5) / 16
}

// View and lighting of the globe.
const (
	// globeTilt is the latitude at the centre of the disc: the globe is seen
	// from slightly north of the equator so Europe and North America show.
	globeTilt = 16.0

	// Light comes from the upper left, in front of the globe (x right, y up,
	// z towards the viewer). The vector need not be normalised.
	globeLightX = -0.45
	globeLightY = 0.42
	globeLightZ = 0.79

	// globeLightWrap lets light reach a little past the geometric terminator,
	// which softens it.
	globeLightWrap = 0.25

	// globeFullLight is the light level from which a surface is drawn at its
	// full density and colour. Below it both fall off towards the night side.
	globeFullLight = 0.55

	// Dot densities in full light and on the night side. Land stays several
	// times denser than sea everywhere, so the picture survives without colour.
	landDensityLit  = 1.00
	landDensityDark = 0.42
	seaDensityLit   = 0.27
	seaDensityDark  = 0.10

	globeShadeLevels = 8 // lighting steps of the cell colour
	globeLandLevels  = 5 // land/sea mix steps of the cell colour
)

// globeDot is one braille dot inside the disc.
type globeDot struct {
	bit    rune    // bit of this dot within its cell's braille rune
	row    int     // landGrid row under this dot (its latitude never changes)
	lon    float64 // degrees east of the central meridian
	landOn bool    // drawn when the dot lies on land
	seaOn  bool    // drawn when the dot lies on sea
	reveal float64 // the dot appears once the fade-in passes this value (0..1)
}

// globeCell is one terminal cell of the globe.
type globeCell struct {
	dots  []globeDot
	shade int // lighting level, 0 (night) .. globeShadeLevels-1
}

// globe is the precomputed geometry of a globe of a given cell size. Only the
// land lookup depends on the rotation, so rendering a frame is cheap.
type globe struct {
	cols, rows int
	cells      []globeCell // row-major
}

// newGlobe precomputes the sphere for a globe of cols x rows cells.
func newGlobe(cols, rows int) *globe {
	cols, rows = max(cols, 0), max(rows, 0)
	g := &globe{cols: cols, rows: rows, cells: make([]globeCell, cols*rows)}
	if cols == 0 || rows == 0 {
		return g
	}

	dotsW, dotsH := cols*brailleDotsX, rows*brailleDotsY
	// Vertical dot pitch in units of the horizontal one.
	pitchY := cellAspect * brailleDotsX / brailleDotsY
	radius := math.Min(float64(dotsW), float64(dotsH)*pitchY) / 2

	lightLen := math.Sqrt(globeLightX*globeLightX + globeLightY*globeLightY + globeLightZ*globeLightZ)
	tiltSin, tiltCos := math.Sincos(globeTilt * math.Pi / 180)

	for cy := 0; cy < rows; cy++ {
		for cx := 0; cx < cols; cx++ {
			cell := &g.cells[cy*cols+cx]
			lightSum := 0.0
			for dy := 0; dy < brailleDotsY; dy++ {
				for dx := 0; dx < brailleDotsX; dx++ {
					px, py := cx*brailleDotsX+dx, cy*brailleDotsY+dy
					x := (float64(px) + 0.5 - float64(dotsW)/2) / radius
					y := (float64(dotsH)/2 - float64(py) - 0.5) * pitchY / radius
					rr := x*x + y*y
					if rr > 1 {
						continue
					}
					z := math.Sqrt(1 - rr)

					// Lambert shading with a little wrap for a soft terminator,
					// eased so the day side is evenly bright.
					light := (x*globeLightX + y*globeLightY + z*globeLightZ) / lightLen
					light = smoothstep(clamp01((light+globeLightWrap)/(1+globeLightWrap)) / globeFullLight)
					lightSum += light

					// Undo the tilt to find the point on the unrotated Earth.
					ey := y*tiltCos + z*tiltSin
					ez := -y*tiltSin + z*tiltCos
					lat := math.Asin(min(max(ey, -1), 1)) * 180 / math.Pi
					lon := math.Atan2(x, ez) * 180 / math.Pi

					threshold := ditherThreshold(px, py)
					cell.dots = append(cell.dots, globeDot{
						bit:    brailleBits[dy][dx],
						row:    landGridRow(lat),
						lon:    lon,
						landOn: landDensityDark+(landDensityLit-landDensityDark)*light > threshold,
						seaOn:  seaDensityDark+(seaDensityLit-seaDensityDark)*light > threshold,
						reveal: revealThreshold(x, y, px, py),
					})
				}
			}
			if n := len(cell.dots); n > 0 {
				level := int(math.Round(lightSum / float64(n) * (globeShadeLevels - 1)))
				cell.shade = min(max(level, 0), globeShadeLevels-1)
			}
		}
	}
	return g
}

// smoothstep eases t from 0 to 1 with zero slope at both ends; t is clamped.
func smoothstep(t float64) float64 {
	t = clamp01(t)
	return t * t * (3 - 2*t)
}

// revealThreshold orders the fade-in: dots appear from the lit upper left
// towards the night side, broken up by a fixed per-dot noise so the edge of
// the sweep is dithered rather than a hard line. The result is in [0, 1).
func revealThreshold(x, y float64, px, py int) float64 {
	sweep := clamp01((x - y + math.Sqrt2) / (2 * math.Sqrt2))
	// Interleaved gradient noise: cheap, stable and evenly spread.
	n := 52.9829189 * math.Mod(0.06711056*float64(px)+0.00583715*float64(py), 1)
	noise := n - math.Floor(n)
	return 0.999 * (0.6*sweep + 0.4*noise)
}

// globeStyles holds one style per (shade, land mix) pair, built once.
var globeStyles = sync.OnceValue(func() [globeShadeLevels][globeLandLevels]lipgloss.Style {
	var styles [globeShadeLevels][globeLandLevels]lipgloss.Style
	for s := range styles {
		light := float64(s) / (globeShadeLevels - 1)
		for l := range styles[s] {
			land := float64(l) / (globeLandLevels - 1)
			styles[s][l] = lipgloss.NewStyle().Foreground(globeColor(land, light))
		}
	}
	return styles
})

// render draws the globe with centerLon (degrees east) facing the viewer.
// reveal runs 0..1 over the fade-in; at 1 every dot is shown. Every returned
// row is exactly g.cols cells wide.
func (g *globe) render(centerLon, reveal float64) []string {
	grid := landGrid()
	styles := globeStyles()
	out := make([]string, g.rows)

	var b strings.Builder
	run := make([]rune, 0, g.cols)
	for cy := 0; cy < g.rows; cy++ {
		b.Reset()
		run = run[:0]
		runShade, runLand := -1, -1 // -1: the run is unstyled blanks
		flush := func() {
			if len(run) == 0 {
				return
			}
			if runShade < 0 {
				b.WriteString(string(run))
			} else {
				b.WriteString(styles[runShade][runLand].Render(string(run)))
			}
			run = run[:0]
		}

		for cx := 0; cx < g.cols; cx++ {
			cell := &g.cells[cy*g.cols+cx]
			var bits rune
			land := 0
			for i := range cell.dots {
				d := &cell.dots[i]
				onLand := grid[d.row][landGridCol(d.lon+centerLon)]
				if onLand {
					land++
				}
				if d.reveal >= reveal {
					continue
				}
				if (onLand && d.landOn) || (!onLand && d.seaOn) {
					bits |= d.bit
				}
			}

			shade, mix, r := -1, -1, ' '
			if bits != 0 {
				shade = cell.shade
				mix = (land*(globeLandLevels-1)*2 + len(cell.dots)) / (2 * len(cell.dots))
				r = brailleBlank + bits
			}
			if shade != runShade || mix != runLand {
				flush()
				runShade, runLand = shade, mix
			}
			run = append(run, r)
		}
		flush()
		out[cy] = b.String()
	}
	return out
}
