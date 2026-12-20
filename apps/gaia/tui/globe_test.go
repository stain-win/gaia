package tui

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
)

// globeSizes are the globe sizes the splash layouts use.
var globeSizes = [][2]int{{26, 13}, {22, 11}, {10, 5}}

func TestLandMaskShape(t *testing.T) {
	for r, row := range landMask {
		if len(row) != landMaskCols {
			t.Errorf("row %d is %d cells, want %d", r, len(row), landMaskCols)
		}
		if strings.Trim(row, "#.") != "" {
			t.Errorf("row %d holds characters other than '#' and '.': %q", r, row)
		}
	}
}

// TestLandMaskKnownPlaces pins the map to the real Earth: if a row is shifted
// or mirrored while editing, the continents stop being where they should be.
func TestLandMaskKnownPlaces(t *testing.T) {
	tests := []struct {
		name     string
		lat, lon float64
		land     bool
	}{
		{"Sahara", 22, 10, true},
		{"Congo basin", 0, 22, true},
		{"South Africa", -30, 24, true},
		{"Amazon", -5, -60, true},
		{"Patagonia", -45, -70, true},
		{"Great Plains", 42, -100, true},
		{"Alaska", 65, -150, true},
		{"Greenland", 73, -40, true},
		{"Central Europe", 50, 12, true},
		{"Iberia", 40, -4, true},
		{"Britain", 53, -3, true},
		{"Siberia", 62, 100, true},
		{"India", 20, 78, true},
		{"China", 33, 105, true},
		{"Australia", -25, 134, true},
		{"Antarctica", -85, 0, true},

		{"mid Atlantic", 0, -25, false},
		{"North Atlantic", 40, -40, false},
		{"South Atlantic", -30, -15, false},
		{"central Pacific", 0, -150, false},
		{"North Pacific", 40, 175, false},
		{"Indian Ocean", -25, 80, false},
		{"Arctic Ocean", 88, 0, false},
		{"Southern Ocean", -58, 100, false},
		{"Mediterranean", 37, 12, false},
		{"Gulf of Mexico", 25, -90, false},
		{"Hudson Bay", 60, -86, false},
		{"Bay of Bengal", 15, 90, false},
	}
	for _, tt := range tests {
		if got := isLand(tt.lat, tt.lon); got != tt.land {
			t.Errorf("%s (%v, %v): land = %v, want %v", tt.name, tt.lat, tt.lon, got, tt.land)
		}
	}
}

// TestLandMaskLandShare guards against a mask that is mostly land or mostly
// sea. Weighted by area the real Earth is about 29% land; the coarse map only
// has to be in the neighbourhood.
func TestLandMaskLandShare(t *testing.T) {
	var land, total float64
	for r := 0; r < landGridRows; r++ {
		lat := 89.5 - float64(r)
		weight := math.Cos(lat * math.Pi / 180)
		for c := 0; c < landGridCols; c++ {
			total += weight
			if isLand(lat, float64(c)-179.5) {
				land += weight
			}
		}
	}
	if share := land / total; share < 0.22 || share > 0.36 {
		t.Errorf("land covers %.0f%% of the globe, want 22%% to 36%%", share*100)
	}
}

func TestLandGridWrapsAndClamps(t *testing.T) {
	if isLand(5, 20) != isLand(5, 20+360) || isLand(5, 20) != isLand(5, 20-720) {
		t.Error("longitude does not wrap")
	}
	for _, lat := range []float64{90, 91, 500} {
		if isLand(lat, 0) {
			t.Errorf("latitude %v: the pole should clamp to the Arctic Ocean", lat)
		}
	}
	for _, lat := range []float64{-90, -91, -500} {
		if !isLand(lat, 0) {
			t.Errorf("latitude %v: the pole should clamp to Antarctica", lat)
		}
	}
}

// dotGrid lays the globe's dots out as a bitmap, true where a dot is inside
// the disc.
func dotGrid(g *globe) [][]bool {
	grid := make([][]bool, g.rows*brailleDotsY)
	for y := range grid {
		grid[y] = make([]bool, g.cols*brailleDotsX)
	}
	for i, cell := range g.cells {
		cx, cy := i%g.cols, i/g.cols
		for _, d := range cell.dots {
			for dy := 0; dy < brailleDotsY; dy++ {
				for dx := 0; dx < brailleDotsX; dx++ {
					if brailleBits[dy][dx] == d.bit {
						grid[cy*brailleDotsY+dy][cx*brailleDotsX+dx] = true
					}
				}
			}
		}
	}
	return grid
}

// TestGlobeIsRound checks the disc is a circle in dot space: it touches all
// four edges of its box, is mirror-symmetric both ways, and has the area of a
// circle of that diameter.
func TestGlobeIsRound(t *testing.T) {
	for _, sz := range globeSizes {
		t.Run(fmt.Sprintf("%dx%d", sz[0], sz[1]), func(t *testing.T) {
			grid := dotGrid(newGlobe(sz[0], sz[1]))
			h, w := len(grid), len(grid[0])
			if w != h {
				t.Fatalf("dot box is %dx%d, want square", w, h)
			}

			total := 0
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					if !grid[y][x] {
						continue
					}
					total++
					if !grid[y][w-1-x] || !grid[h-1-y][x] {
						t.Fatalf("dot (%d, %d) has no mirror image", x, y)
					}
				}
			}

			touches := func(cells []bool) bool {
				for _, on := range cells {
					if on {
						return true
					}
				}
				return false
			}
			left, right := make([]bool, h), make([]bool, h)
			for y := 0; y < h; y++ {
				left[y], right[y] = grid[y][0], grid[y][w-1]
			}
			if !touches(grid[0]) || !touches(grid[h-1]) || !touches(left) || !touches(right) {
				t.Error("the disc does not reach all four edges of its box")
			}

			want := math.Pi * float64(w) * float64(w) / 4
			if diff := math.Abs(float64(total)-want) / want; diff > 0.03 {
				t.Errorf("disc has %d dots, want about %.0f (off by %.1f%%)", total, want, diff*100)
			}
		})
	}
}

// TestGlobeRowsHaveExactWidth: whatever the rotation or fade-in state, every
// row is as wide as the globe, so the splash layout can rely on it.
func TestGlobeRowsHaveExactWidth(t *testing.T) {
	for _, sz := range globeSizes {
		g := newGlobe(sz[0], sz[1])
		for _, lon := range []float64{-720, -180, -33.3, 0, 8, 56, 179.9, 1000} {
			for _, reveal := range []float64{-1, 0, 0.3, 1, 2} {
				rows := g.render(lon, reveal)
				if len(rows) != sz[1] {
					t.Fatalf("%dx%d lon %v: %d rows", sz[0], sz[1], lon, len(rows))
				}
				for y, row := range rows {
					if w := lipgloss.Width(row); w != sz[0] {
						t.Fatalf("%dx%d lon %v reveal %v row %d: width %d", sz[0], sz[1], lon, reveal, y, w)
					}
				}
			}
		}
	}
}

func TestGlobeDegenerateSizes(t *testing.T) {
	for _, sz := range [][2]int{{0, 0}, {-3, 2}, {4, 0}, {1, 1}, {2, 1}} {
		rows := newGlobe(sz[0], sz[1]).render(0, 1) // must not panic
		if want := max(sz[1], 0); sz[0] > 0 && len(rows) != want {
			t.Errorf("%dx%d: %d rows, want %d", sz[0], sz[1], len(rows), want)
		}
	}
}

// TestGlobeRevealIsMonotonic: the fade-in only ever adds dots, starts from
// nothing and ends with all of them.
func TestGlobeRevealIsMonotonic(t *testing.T) {
	g := newGlobe(26, 13)
	if n := countBrailleDots(strings.Join(g.render(8, 0), "")); n != 0 {
		t.Errorf("reveal 0 draws %d dots, want none", n)
	}
	prev := 0
	for step := 0; step <= 20; step++ {
		n := countBrailleDots(strings.Join(g.render(8, float64(step)/20), ""))
		if n < prev {
			t.Errorf("reveal %.2f draws %d dots, fewer than the %d before it", float64(step)/20, n, prev)
		}
		prev = n
	}
	if full := countBrailleDots(strings.Join(g.render(8, 5), "")); prev != full || full == 0 {
		t.Errorf("reveal 1 draws %d dots, want all %d", prev, full)
	}
}

// TestGlobeReadsWithoutColour is the monochrome guarantee: at every lighting
// level land is drawn several times denser than sea, and both are drawn at
// all, so the continents are legible from dot density alone.
func TestGlobeReadsWithoutColour(t *testing.T) {
	for _, sz := range globeSizes {
		g := newGlobe(sz[0], sz[1])
		var dots, landOn, seaOn int
		for _, cell := range g.cells {
			for _, d := range cell.dots {
				dots++
				if d.landOn {
					landOn++
				}
				if d.seaOn {
					seaOn++
				}
				if d.seaOn && !d.landOn {
					t.Fatalf("%dx%d: a dot is drawn on sea but not on land", sz[0], sz[1])
				}
			}
		}
		land, sea := float64(landOn)/float64(dots), float64(seaOn)/float64(dots)
		if sea < 0.08 {
			t.Errorf("%dx%d: sea density %.2f is too thin to outline the globe", sz[0], sz[1], sea)
		}
		if land < 3*sea {
			t.Errorf("%dx%d: land density %.2f is not well above sea density %.2f", sz[0], sz[1], land, sea)
		}
	}
}

// TestGlobeIsLitFromUpperLeft: the upper-left of the disc is brighter than the
// lower-right, and the night side keeps fewer dots.
func TestGlobeIsLitFromUpperLeft(t *testing.T) {
	g := newGlobe(26, 13)
	at := func(cx, cy int) globeCell { return g.cells[cy*g.cols+cx] }
	lit, dark := at(7, 3), at(18, 9)
	if lit.shade <= dark.shade {
		t.Errorf("upper-left shade %d is not brighter than lower-right shade %d", lit.shade, dark.shade)
	}
	count := func(c globeCell) (n int) {
		for _, d := range c.dots {
			if d.landOn {
				n++
			}
		}
		return n
	}
	if count(lit) <= count(dark) {
		t.Errorf("lit land cell has %d dots, night land cell has %d: no thinning", count(lit), count(dark))
	}
}

// TestGlobeFacesTheRequestedLongitude: the middle of the disc shows the
// requested meridian at the tilt latitude, and turning the globe moves it.
func TestGlobeFacesTheRequestedLongitude(t *testing.T) {
	g := newGlobe(26, 13)
	centre := g.cells[(g.rows/2)*g.cols+g.cols/2]
	landShare := func(lon float64) float64 {
		grid := landGrid()
		n := 0
		for _, d := range centre.dots {
			if grid[d.row][landGridCol(d.lon+lon)] {
				n++
			}
		}
		return float64(n) / float64(len(centre.dots))
	}
	if got := landShare(20); got != 1 {
		t.Errorf("facing 20 E the centre is %.0f%% land, want Africa", got*100)
	}
	if got := landShare(-35); got != 0 {
		t.Errorf("facing 35 W the centre is %.0f%% land, want the Atlantic", got*100)
	}
	if got := landShare(104); got != 1 {
		t.Errorf("facing 104 E the centre is %.0f%% land, want Indochina", got*100)
	}
}

// TestGlobeFinalViewShowsAfricaAndEurope checks the frame the splash ends on:
// land dense in the middle (Africa), open Atlantic to its west.
func TestGlobeFinalViewShowsAfricaAndEurope(t *testing.T) {
	g := newGlobe(26, 13)
	rows := g.render(splashFinalLon, 1)
	middle := []rune(rows[g.rows/2])
	africa := countBrailleDots(string(middle[g.cols/2-1 : g.cols/2+3]))
	atlantic := countBrailleDots(string(middle[2:6]))
	if africa < 3*atlantic || atlantic == 0 {
		t.Errorf("middle row %q: Africa %d dots, Atlantic %d dots", string(middle), africa, atlantic)
	}
}

func BenchmarkGlobeRender(b *testing.B) {
	g := newGlobe(26, 13)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = g.render(float64(i%360), 1)
	}
}
