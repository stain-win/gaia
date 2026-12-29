package errorcatalog

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
)

// The scanned packages, relative to the repository root.
const (
	errorsDir = "apps/gaia/internal/errors"
	configDir = "apps/gaia/config"
	daemonDir = "apps/gaia/daemon"
	cmdDir    = "apps/gaia/cmd"
	// The client the commands dial with: its errors are printed by the CLI.
	dialDir  = "apps/gaia/internal/grpcclient"
	goLibDir = "libs/go"
)

var (
	// The packages whose package-level errors.New values are defined errors.
	sentinelDirs = []string{errorsDir, configDir, daemonDir}

	// surfaceDirs are the packages a row of a surface may quote. A command
	// prints what the daemon's packages return as well as its own words. The
	// Rust and JavaScript sources are not Go, so a row of theirs has nowhere to
	// be found yet and is reported dead.
	surfaceDirs = map[string][]string{
		"cli":    {cmdDir, dialDir, errorsDir, configDir, daemonDir},
		"daemon": sentinelDirs,
		"doctor": {daemonDir},
		"go":     {goLibDir},
	}

	verbPattern = regexp.MustCompile(`%(%|[-+#0]*(\[\d+\])?(\*|\d+)?(\.(\*|\d+)?)?(\[\d+\])?[a-zA-Z])`)
	// The same shape of slot the search box splits a message at.
	slotPattern = regexp.MustCompile(`<[^<>]+>`)
	slotRun     = regexp.MustCompile(`(<>)+`)
)

// Defined is one error message a Go source defines.
type Defined struct {
	// Surface is the program that prints it: daemon or cli.
	Surface string
	// File is relative to the repository root, with slashes.
	File string
	Line int
	// Text is the message as the source writes it, Go verbs included.
	Text string
}

// DefinedErrors returns the defined errors of the sources under root, in file
// and line order (D-12): the package-level errors.New values of the daemon's
// packages, the messages of the daemon's gRPC statuses, and the messages given
// to NewGaiaError. A message it cannot read is an error, never a silent skip.
func DefinedErrors(root string) ([]Defined, error) { return newSourceTree(root).defined() }

// Unlisted returns the defined errors that no entry is the row of. A row is the
// row of an error when it names the error's surface and its whole message is the
// error's, a <name> slot standing for each Go verb.
func Unlisted(root string, entries []Entry) ([]Defined, error) {
	return newSourceTree(root).unlisted(entries)
}

// Dead returns the ids of the entries whose message is not in the source: the
// literal parts of the message do not occur in order in one string of the
// packages of each surface the entry names.
func Dead(root string, entries []Entry) ([]string, error) {
	return newSourceTree(root).dead(entries)
}

// CheckSources holds the sources and the table against each other (D-13).
func CheckSources(root string, entries []Entry) error {
	tree := newSourceTree(root)
	missing, err := tree.unlisted(entries)
	if err != nil {
		return err
	}
	gone, err := tree.dead(entries)
	if err != nil {
		return err
	}
	var findings []string
	for _, d := range missing {
		findings = append(findings, fmt.Sprintf("%s:%d: the %s error %q has no row", d.File, d.Line, d.Surface, d.Text))
	}
	for _, id := range gone {
		findings = append(findings, fmt.Sprintf("row %q: its message is no longer in the source of each surface it names", id))
	}
	if len(findings) == 0 {
		return nil
	}
	return fmt.Errorf("the error table (apps/gaia/internal/errorcatalog/errors.yaml) and the sources disagree:\n  %s",
		strings.Join(findings, "\n  "))
}

type sourceFile struct {
	name string // relative to the root, with slashes
	ast  *ast.File
}

// sourceTree is the Go sources under one repository root, each package read once.
type sourceTree struct {
	root string
	fset *token.FileSet
	read map[string][]sourceFile
}

func newSourceTree(root string) *sourceTree {
	return &sourceTree{root: root, fset: token.NewFileSet(), read: map[string][]sourceFile{}}
}

// files returns the source files of a package and the packages below it,
// without test files and generated code. A package that is not there is an
// error.
func (t *sourceTree) files(dir string) ([]sourceFile, error) {
	if files, ok := t.read[dir]; ok {
		return files, nil
	}
	var files []sourceFile
	err := filepath.WalkDir(filepath.Join(t.root, filepath.FromSlash(dir)), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		parsed, err := parser.ParseFile(t.fset, path, nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if ast.IsGenerated(parsed) {
			return nil
		}
		rel, err := filepath.Rel(t.root, path)
		if err != nil {
			return err
		}
		files = append(files, sourceFile{name: filepath.ToSlash(rel), ast: parsed})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the sources of %s: %w", dir, err)
	}
	t.read[dir] = files
	return files, nil
}

func (t *sourceTree) defined() ([]Defined, error) {
	var found []Defined
	var unreadable []error
	// add records the message that expr gives to a call or a declaration.
	add := func(surface string, f sourceFile, at ast.Node, expr ast.Expr) {
		line := t.fset.Position(at.Pos()).Line
		text, passedOn, ok := messageOf(f.ast, expr)
		switch {
		case !ok:
			unreadable = append(unreadable, fmt.Errorf("%s:%d: cannot read the %s error's message; write it as a string literal or a fmt.Sprintf of one", f.name, line, surface))
		// A message that only hands on another error, such as err.Error() or
		// "%v", is not a message of its own.
		case !passedOn && strings.IndexFunc(unverb(text, ""), unicode.IsLetter) >= 0:
			found = append(found, Defined{Surface: surface, File: f.name, Line: line, Text: text})
		}
	}

	for _, dir := range sentinelDirs {
		files, err := t.files(dir)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			for _, decl := range f.ast.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.VAR {
					continue
				}
				for _, spec := range gen.Specs {
					for _, value := range spec.(*ast.ValueSpec).Values {
						if call, ok := value.(*ast.CallExpr); ok && len(call.Args) == 1 && isCall(f.ast, call, "errors", "New") {
							add("daemon", f, call, call.Args[0])
						}
					}
				}
			}
		}
	}

	daemonFiles, err := t.files(daemonDir)
	if err != nil {
		return nil, err
	}
	for _, f := range daemonFiles {
		ast.Inspect(f.ast, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && len(call.Args) >= 2 &&
				isCall(f.ast, call, "google.golang.org/grpc/status", "Error", "Errorf", "New", "Newf") {
				add("daemon", f, call, call.Args[1])
			}
			return true
		})
	}

	cmdFiles, err := t.files(cmdDir)
	if err != nil {
		return nil, err
	}
	for _, f := range cmdFiles {
		ast.Inspect(f.ast, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && len(call.Args) >= 2 {
				if fun, ok := call.Fun.(*ast.Ident); ok && fun.Name == "NewGaiaError" {
					add("cli", f, call, call.Args[1])
				}
			}
			return true
		})
	}

	if len(unreadable) > 0 {
		return nil, errors.Join(unreadable...)
	}
	slices.SortStableFunc(found, func(a, b Defined) int {
		return cmp.Or(cmp.Compare(a.File, b.File), cmp.Compare(a.Line, b.Line))
	})
	return found, nil
}

func (t *sourceTree) unlisted(entries []Entry) ([]Defined, error) {
	defined, err := t.defined()
	if err != nil {
		return nil, err
	}
	listed := map[[2]string]bool{}
	for _, e := range entries {
		for _, surface := range e.Surfaces {
			listed[[2]string{surface, shape(e.Message)}] = true
		}
	}
	var missing []Defined
	for _, d := range defined {
		if !listed[[2]string{d.Surface, shape(unverb(d.Text, "<>"))}] {
			missing = append(missing, d)
		}
	}
	return missing, nil
}

func (t *sourceTree) dead(entries []Entry) ([]string, error) {
	quotable := map[string][]string{}
	var gone []string
	for _, e := range entries {
		parts := slotPattern.Split(e.Message, -1)
		// A message that is all slots would be found anywhere.
		found := strings.TrimSpace(strings.Join(parts, "")) != ""
		for _, surface := range e.Surfaces {
			if !found {
				break
			}
			texts, ok := quotable[surface]
			if !ok {
				var err error
				if texts, err = t.texts(surfaceDirs[surface]); err != nil {
					return nil, err
				}
				quotable[surface] = texts
			}
			found = slices.ContainsFunc(texts, func(s string) bool { return inOrder(s, parts) })
		}
		if !found {
			gone = append(gone, e.ID)
		}
	}
	return gone, nil
}

// texts returns every string the packages write, joined where the source joins
// literals with "+". Each Go verb becomes a NUL, which no row can quote.
func (t *sourceTree) texts(dirs []string) ([]string, error) {
	var texts []string
	for _, dir := range dirs {
		files, err := t.files(dir)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			ast.Inspect(f.ast, func(n ast.Node) bool {
				if _, ok := n.(*ast.ImportSpec); ok {
					return false
				}
				expr, ok := n.(ast.Expr)
				if !ok {
					return true
				}
				s, ok := literal(expr)
				if ok {
					texts = append(texts, unverb(s, "\x00"))
				}
				return !ok
			})
		}
	}
	return texts, nil
}

// literal is the value of a string literal, or of literals joined with "+".
func literal(expr ast.Expr) (string, bool) {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind != token.STRING {
			return "", false
		}
		s, err := strconv.Unquote(e.Value)
		return s, err == nil
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false
		}
		left, ok := literal(e.X)
		if !ok {
			return "", false
		}
		right, ok := literal(e.Y)
		return left + right, ok
	case *ast.ParenExpr:
		return literal(e.X)
	}
	return "", false
}

// messageOf reads the message an expression gives. passedOn says that it is
// another error's message, and ok is false for a form it does not know.
func messageOf(f *ast.File, expr ast.Expr) (text string, passedOn, ok bool) {
	if s, ok := literal(expr); ok {
		return s, false, true
	}
	call, isCallExpr := expr.(*ast.CallExpr)
	if !isCallExpr {
		return "", false, false
	}
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok && sel.Sel.Name == "Error" && len(call.Args) == 0 {
		return "", true, true
	}
	if len(call.Args) > 0 && isCall(f, call, "fmt", "Sprintf") {
		s, ok := literal(call.Args[0])
		return s, false, ok
	}
	return "", false, false
}

// isCall reports whether call is one of the named functions of the package f
// imports from path, under whatever name it imports it.
func isCall(f *ast.File, call *ast.CallExpr, path string, names ...string) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || !slices.Contains(names, sel.Sel.Name) {
		return false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	return slices.ContainsFunc(f.Imports, func(spec *ast.ImportSpec) bool {
		if imported, err := strconv.Unquote(spec.Path.Value); err != nil || imported != path {
			return false
		}
		if spec.Name != nil {
			return spec.Name.Name == pkg.Name
		}
		return pkg.Name == path[strings.LastIndex(path, "/")+1:]
	})
}

// unverb replaces each Go verb of s by slot, and "%%" by "%".
func unverb(s, slot string) string {
	return verbPattern.ReplaceAllStringFunc(s, func(verb string) string {
		if verb == "%%" {
			return "%"
		}
		return slot
	})
}

// shape is a message with every variable part written the same way, and the
// parts that follow each other written as one.
func shape(message string) string {
	return slotRun.ReplaceAllString(slotPattern.ReplaceAllString(message, "<>"), "<>")
}

// inOrder reports whether s holds the parts one after the other.
func inOrder(s string, parts []string) bool {
	for _, part := range parts {
		at := strings.Index(s, part)
		if at < 0 {
			return false
		}
		s = s[at+len(part):]
	}
	return true
}
