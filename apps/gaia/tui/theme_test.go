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

func TestGradientColorEndpointsAndClamping(t *testing.T) {
	if got := gradientColor(0); got != colorBrand {
		t.Errorf("gradientColor(0) = %v, want colorBrand", got)
	}
	if got := gradientColor(1); got != colorBrandAlt {
		t.Errorf("gradientColor(1) = %v, want colorBrandAlt", got)
	}
	if got := gradientColor(-3); got != colorBrand {
		t.Errorf("gradientColor(-3) = %v, want clamp to colorBrand", got)
	}
	if got := gradientColor(7); got != colorBrandAlt {
		t.Errorf("gradientColor(7) = %v, want clamp to colorBrandAlt", got)
	}
}

func TestGradientColorMidpointIsBetweenEndpoints(t *testing.T) {
	mid := gradientColor(0.5)
	if mid == colorBrand || mid == colorBrandAlt {
		t.Errorf("midpoint %v should differ from both endpoints", mid)
	}
	for _, s := range []string{mid.Dark, mid.Light} {
		if !hexLiteral.MatchString(s) {
			t.Errorf("midpoint component %q is not a hex colour", s)
		}
	}
}

func TestFadeColorEndpoints(t *testing.T) {
	if got := fadeColor(1); got != colorTextMuted {
		t.Errorf("fadeColor(1) = %v, want colorTextMuted", got)
	}
	if got := fadeColor(0); got != colorSurfaceAlt {
		t.Errorf("fadeColor(0) = %v, want colorSurfaceAlt", got)
	}
	if got := fadeColor(2); got != colorTextMuted {
		t.Errorf("fadeColor(2) = %v, want clamp to colorTextMuted", got)
	}
}
