package tui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const lipglossImportPath = "github.com/charmbracelet/lipgloss"

// colourConstructors are the lipgloss identifiers that build a colour. Only
// theme.go may use them; every other file references palette tokens.
var colourConstructors = map[string]bool{
	"Color":                 true,
	"AdaptiveColor":         true,
	"CompleteColor":         true,
	"CompleteAdaptiveColor": true,
	"ANSIColor":             true,
}

var hexLiteral = regexp.MustCompile(`^#[0-9a-fA-F]{3,8}$`)

// TestNoColourLiteralsOutsideTheme enforces the single-palette rule (D-02):
// outside theme.go no non-test file in package tui may construct a colour or
// hold a hex colour literal. It parses the source, so comments never trip it.
func TestNoColourLiteralsOutsideTheme(t *testing.T) {
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var violations []string

	for _, name := range files {
		if strings.HasSuffix(name, "_test.go") || name == "theme.go" {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}

		// Resolve the local name of the lipgloss import (it may be aliased).
		lipglossName := ""
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			if path != lipglossImportPath {
				continue
			}
			lipglossName = "lipgloss"
			if imp.Name != nil {
				lipglossName = imp.Name.Name
			}
		}

		ast.Inspect(f, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.SelectorExpr:
				if id, ok := x.X.(*ast.Ident); ok && lipglossName != "" && id.Name == lipglossName && colourConstructors[x.Sel.Name] {
					violations = append(violations, fset.Position(x.Pos()).String()+": lipgloss."+x.Sel.Name)
				}
			case *ast.BasicLit:
				if x.Kind != token.STRING {
					return true
				}
				if s, err := strconv.Unquote(x.Value); err == nil && hexLiteral.MatchString(s) {
					violations = append(violations, fset.Position(x.Pos()).String()+": hex literal "+x.Value)
				}
			}
			return true
		})
	}

	if len(violations) > 0 {
		t.Errorf("colour construction outside theme.go (use palette tokens):\n  %s", strings.Join(violations, "\n  "))
	}
}

func TestGlobeColorEndpointsAndClamping(t *testing.T) {
	if got := globeColor(1, 1); got != colorBrand {
		t.Errorf("globeColor(1, 1) = %v, want colorBrand for lit land", got)
	}
	if got := globeColor(0, 1); got != colorSea {
		t.Errorf("globeColor(0, 1) = %v, want colorSea for lit sea", got)
	}
	if got := globeColor(4, 9); got != colorBrand {
		t.Errorf("globeColor(4, 9) = %v, want clamp to colorBrand", got)
	}
	if got := globeColor(-2, 9); got != colorSea {
		t.Errorf("globeColor(-2, 9) = %v, want clamp to colorSea", got)
	}
	if globeColor(1, -5) != globeColor(1, 0) {
		t.Error("globeColor does not clamp light below 0")
	}
}

// TestGlobeColorNightSide: the night side is dimmer than the day side but
// still coloured, and land and sea differ at every light level.
func TestGlobeColorNightSide(t *testing.T) {
	for _, land := range []float64{0, 0.5, 1} {
		night, day := globeColor(land, 0), globeColor(land, 1)
		if night == day || night == colorSurfaceAlt {
			t.Errorf("land %.1f: night %v, day %v", land, night, day)
		}
		for _, s := range []string{night.Dark, night.Light, day.Dark, day.Light} {
			if !hexLiteral.MatchString(s) {
				t.Errorf("component %q is not a hex colour", s)
			}
		}
	}
	for _, light := range []float64{0, 0.5, 1} {
		if globeColor(0, light) == globeColor(1, light) {
			t.Errorf("light %.1f: land and sea share a colour", light)
		}
	}
	if mid := globeColor(0.5, 1); mid == colorBrand || mid == colorSea {
		t.Errorf("a half-land cell is %v, want a mix of land and sea", mid)
	}
}

func TestFadeInColorEndpoints(t *testing.T) {
	if got := fadeInColor(colorTextMuted, 1); got != colorTextMuted {
		t.Errorf("fadeInColor(c, 1) = %v, want c", got)
	}
	if got := fadeInColor(colorTextMuted, 0); got != colorSurfaceAlt {
		t.Errorf("fadeInColor(c, 0) = %v, want colorSurfaceAlt", got)
	}
	if got := fadeInColor(colorText, 2); got != colorText {
		t.Errorf("fadeInColor(c, 2) = %v, want clamp to c", got)
	}
	if mid := fadeInColor(colorText, 0.5); mid == colorText || mid == colorSurfaceAlt {
		t.Errorf("midpoint %v should differ from both endpoints", mid)
	}
}
