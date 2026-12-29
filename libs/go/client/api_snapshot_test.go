package client_test

// api.json records the public API of this module. The docs site builds the Go
// client page from it, so TestAPISnapshot fails when the file and the sources
// differ.

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/doc"
	"go/format"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const (
	moduleRoot    = ".."
	modulePath    = "github.com/stain-win/gaia/libs/go"
	snapshotFile  = "../api.json"
	updateCommand = "cd libs/go && UPDATE_API_SNAPSHOT=1 GOWORK=off go test ./client -run TestAPISnapshot"
)

// apiPackages are the folders of the module whose exported items the snapshot
// lists. proto holds generated gRPC code, which the client wraps.
var apiPackages = []string{"client", "gaiatest"}

const generatedPackage = "proto"

type apiSymbol struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Parent    string `json:"parent"`
	Signature string `json:"signature"`
	Doc       string `json:"doc"`
}

type apiSnapshot struct {
	Library string      `json:"library"`
	Package string      `json:"package"`
	Symbols []apiSymbol `json:"symbols"`
}

// goAPI lists the exported items of the packages in dirs, sorted by parent and
// name. A parent is the package name, or the package and type name for a
// method.
func goAPI(fset *token.FileSet, root string, dirs []string) ([]apiSymbol, error) {
	var symbols []apiSymbol
	for _, dir := range dirs {
		pkg, err := parsePackage(fset, filepath.Join(root, dir), modulePath+"/"+dir)
		if err != nil {
			return nil, err
		}
		found, err := packageSymbols(fset, pkg)
		if err != nil {
			return nil, err
		}
		symbols = append(symbols, found...)
	}
	slices.SortFunc(symbols, func(a, b apiSymbol) int {
		return cmp.Or(strings.Compare(a.Parent, b.Parent), strings.Compare(a.Name, b.Name))
	})
	return symbols, nil
}

// parsePackage reads the files of one package folder, without its tests.
func parsePackage(fset *token.FileSet, dir, importPath string) (*doc.Package, error) {
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files = append(files, file)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s holds no Go file", dir)
	}
	return doc.NewFromFiles(fset, files, importPath)
}

// packageSymbols lists what go/doc kept, which is the exported items only.
// go/doc files constructors, constants and variables under the type they
// return or have, so both places are read.
func packageSymbols(fset *token.FileSet, pkg *doc.Package) ([]apiSymbol, error) {
	var symbols []apiSymbol
	var failed []error

	add := func(name, kind, parent string, decl ast.Decl, comment string) {
		var signature bytes.Buffer
		if err := format.Node(&signature, fset, decl); err != nil {
			failed = append(failed, fmt.Errorf("print %s.%s: %w", parent, name, err))
			return
		}
		summary := pkg.Synopsis(comment)
		if summary == "" {
			failed = append(failed, fmt.Errorf("%s.%s has no doc comment", parent, name))
			return
		}
		symbols = append(symbols, apiSymbol{name, kind, parent, signature.String(), summary})
	}
	values := func(kind string, list []*doc.Value) {
		for _, v := range list {
			for _, name := range v.Names {
				if token.IsExported(name) {
					add(name, kind, pkg.Name, v.Decl, v.Doc)
				}
			}
		}
	}
	functions := func(list []*doc.Func) {
		for _, f := range list {
			add(f.Name, "function", pkg.Name, f.Decl, f.Doc)
		}
	}

	values("const", pkg.Consts)
	values("var", pkg.Vars)
	functions(pkg.Funcs)
	for _, t := range pkg.Types {
		add(t.Name, "type", pkg.Name, t.Decl, t.Doc)
		values("const", t.Consts)
		values("var", t.Vars)
		functions(t.Funcs)
		for _, m := range t.Methods {
			add(m.Name, "method", pkg.Name+"."+t.Name, m.Decl, m.Doc)
		}
	}
	return symbols, errors.Join(failed...)
}

func renderSnapshot(t *testing.T, symbols []apiSymbol) []byte {
	t.Helper()
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(apiSnapshot{Library: "go", Package: modulePath, Symbols: symbols}); err != nil {
		t.Fatalf("encode the snapshot: %v", err)
	}
	return b.Bytes()
}

// symbolLines is one line for each symbol of a snapshot, to name what differs.
func symbolLines(data []byte) []string {
	var snapshot apiSnapshot
	if json.Unmarshal(data, &snapshot) != nil {
		return nil
	}
	lines := make([]string, len(snapshot.Symbols))
	for i, s := range snapshot.Symbols {
		lines[i] = s.Parent + "." + s.Name + " (" + s.Kind + "): " + strings.Join(strings.Fields(s.Signature), " ") + " // " + s.Doc
	}
	return lines
}

func onlyIn(these, others []string) string {
	var b strings.Builder
	for _, line := range these {
		if !slices.Contains(others, line) {
			b.WriteString("\n    " + line)
		}
	}
	return b.String()
}

func TestAPISnapshot(t *testing.T) {
	symbols, err := goAPI(token.NewFileSet(), moduleRoot, apiPackages)
	if err != nil {
		t.Fatal(err)
	}
	current := renderSnapshot(t, symbols)
	if os.Getenv("UPDATE_API_SNAPSHOT") == "1" {
		if err := os.WriteFile(snapshotFile, current, 0o644); err != nil {
			t.Fatalf("write the snapshot: %v", err)
		}
		return
	}

	committed, err := os.ReadFile(snapshotFile)
	if err != nil {
		t.Fatalf("read the snapshot: %v\nWrite it with:\n  %s", err, updateCommand)
	}
	if !bytes.Equal(committed, current) {
		old, updated := symbolLines(committed), symbolLines(current)
		t.Errorf("libs/go/api.json does not match the public API of the module.\n"+
			"  Only in the sources:%s\n  Only in api.json:%s\nUpdate the file with:\n  %s",
			onlyIn(updated, old), onlyIn(old, updated), updateCommand)
	}
}

// A new package would otherwise be public without ever reaching the snapshot.
func TestAPISnapshot_ListsEveryPackage(t *testing.T) {
	found := map[string]bool{}
	err := filepath.WalkDir(moduleRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != moduleRoot && (name == "internal" || name == "testdata" || name == "examples" || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			rel, err := filepath.Rel(moduleRoot, filepath.Dir(path))
			if err != nil {
				return err
			}
			found[filepath.ToSlash(rel)] = true
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	delete(found, generatedPackage)
	for _, dir := range apiPackages {
		if !found[dir] {
			t.Errorf("the listed package %q holds no Go file", dir)
		}
		delete(found, dir)
	}
	for dir := range found {
		t.Errorf("package %q is not in apiPackages, so its exported items reach no snapshot", dir)
	}
}

// writeFixture writes one package folder below a temporary module root.
func writeFixture(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, source := range files {
		if err := os.WriteFile(filepath.Join(root, "demo", name), []byte(source), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestAPISnapshot_ListsExportedItems(t *testing.T) {
	root := writeFixture(t, map[string]string{
		"demo.go": `package demo

// Limit is the largest size. It is not a suggestion.
const Limit = 3

// ErrFull reports a full store.
var ErrFull error

// Options configures a Store.
type Options struct {
	// Name labels the store.
	Name string
	seed int
}

// Store holds values.
type Store struct{ n int }

// NewStore makes a Store. It never fails.
func NewStore(o Options) *Store { return nil }

// Put adds a value.
func (s *Store) Put(v string) error { return nil }

// Reset empties every store.
func Reset() {}

func (s *Store) hidden() {}

type private struct{}

// Exported on an unexported type, so no user can name it.
func (private) Visible() {}
`,
		"demo_test.go": `package demo

// InTest is only in a test file.
func InTest() {}
`,
	})

	got, err := goAPI(token.NewFileSet(), root, []string{"demo"})
	if err != nil {
		t.Fatal(err)
	}
	want := []apiSymbol{
		{"ErrFull", "var", "demo", "var ErrFull error", "ErrFull reports a full store."},
		{"Limit", "const", "demo", "const Limit = 3", "Limit is the largest size."},
		{"NewStore", "function", "demo", "func NewStore(o Options) *Store", "NewStore makes a Store."},
		{"Options", "type", "demo", "type Options struct {\n\t// Name labels the store.\n\tName string\n\t// contains filtered or unexported fields\n}", "Options configures a Store."},
		{"Reset", "function", "demo", "func Reset()", "Reset empties every store."},
		{"Store", "type", "demo", "type Store struct {\n\t// contains filtered or unexported fields\n}", "Store holds values."},
		{"Put", "method", "demo.Store", "func (s *Store) Put(v string) error", "Put adds a value."},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("symbols differ\n got: %#v\nwant: %#v", got, want)
	}
}

func TestAPISnapshot_RequiresDocComments(t *testing.T) {
	for name, source := range map[string]string{
		"demo.Store":     "package demo\n\ntype Store struct{}\n",
		"demo.Open":      "package demo\n\nfunc Open() {}\n",
		"demo.Store.Put": "package demo\n\n// Store holds values.\ntype Store struct{}\n\nfunc (Store) Put() {}\n",
		"demo.Limit":     "package demo\n\nconst Limit = 3\n",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := goAPI(token.NewFileSet(), writeFixture(t, map[string]string{"demo.go": source}), []string{"demo"})
			if err == nil || !strings.Contains(err.Error(), name+" has no doc comment") {
				t.Errorf("error = %v, want it to say that %s has no doc comment", err, name)
			}
		})
	}
}
