package errorcatalog

import (
	"cmp"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The scanned sources, relative to the repository root.
const (
	errorsDir = "apps/gaia/internal/errors"
	configDir = "apps/gaia/config"
	daemonDir = "apps/gaia/daemon"
	cmdDir    = "apps/gaia/cmd"
	// The client the commands dial with: its errors are printed by the CLI.
	dialDir  = "apps/gaia/internal/grpcclient"
	goLibDir = "libs/go"
	rustDir  = "libs/rust/src"
	jsDir    = "libs/js/src"
)

var (
	// The packages whose package-level errors.New values are defined errors.
	sentinelDirs = []string{errorsDir, configDir, daemonDir}

	// surfaceDirs are the sources a row of a surface may quote. A command
	// prints what the daemon's packages return as well as its own words.
	surfaceDirs = map[string][]string{
		"cli":    {cmdDir, dialDir, errorsDir, configDir, daemonDir},
		"daemon": sentinelDirs,
		"doctor": {daemonDir},
		"go":     {goLibDir},
		"rust":   {rustDir},
		"js":     {jsDir},
	}

	verbPattern = regexp.MustCompile(`%(%|[-+#0]*(\[\d+\])?(\*|\d+)?(\.(\*|\d+)?)?(\[\d+\])?[a-zA-Z])`)
	// The same shape of slot the search box splits a message at.
	slotPattern = regexp.MustCompile(`<[^<>]+>`)
	slotRun     = regexp.MustCompile(`(<>)+`)
)

// Defined is one error message a source defines.
type Defined struct {
	// Surface is the program that prints it: cli, doctor, daemon, go, rust or js.
	Surface string
	// File is relative to the repository root, with slashes.
	File string
	Line int
	// Text is the message as the source writes it, with its variable parts: a
	// Go verb, a Rust {..} or a JavaScript ${..}.
	Text string
}

// definedError is a defined error and the shape of its message.
type definedError struct {
	Defined
	shape string
}

// DefinedErrors returns the defined errors of the sources under root, in file
// and line order (D-12): the package-level errors.New values of the daemon's
// packages, the messages of the daemon's gRPC statuses, the messages given to
// NewGaiaError, the messages of the doctor checks that do not pass, the
// fmt.Errorf and errors.New messages of the Go library, every #[error] of the
// Rust library and every message of a JavaScript Error. A message it cannot
// read is an error, never a silent skip.
func DefinedErrors(root string) ([]Defined, error) {
	found, err := newSourceTree(root).defined()
	if err != nil {
		return nil, err
	}
	defined := make([]Defined, len(found))
	for i, d := range found {
		defined[i] = d.Defined
	}
	return defined, nil
}

// Unlisted returns the defined errors that no entry is the row of. A row is the
// row of an error when it names the error's surface and its whole message is the
// error's, a <name> slot standing for each variable part.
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

// sourceTree is the sources under one repository root, each directory read once.
type sourceTree struct {
	root  string
	fset  *token.FileSet
	read  map[string][]sourceFile
	lexed map[string][]lexedFile
}

func newSourceTree(root string) *sourceTree {
	return &sourceTree{root: root, fset: token.NewFileSet(), read: map[string][]sourceFile{}, lexed: map[string][]lexedFile{}}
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

func (t *sourceTree) defined() ([]definedError, error) {
	var found []definedError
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
		case !passedOn && hasLetters(unverb(text, "")):
			found = append(found, definedError{Defined{surface, f.name, line, text}, shape(unverb(text, "<>"))})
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

	doctor, bad := t.doctorErrors(daemonFiles)
	found, unreadable = append(found, doctor...), append(unreadable, bad...)

	libFiles, err := t.files(goLibDir)
	if err != nil {
		return nil, err
	}
	for _, f := range libFiles {
		ast.Inspect(f.ast, func(n ast.Node) bool {
			if call, ok := n.(*ast.CallExpr); ok && len(call.Args) >= 1 &&
				(isCall(f.ast, call, "fmt", "Errorf") || isCall(f.ast, call, "errors", "New")) {
				add("go", f, call, call.Args[0])
			}
			return true
		})
	}

	for _, library := range []struct {
		dir  string
		read func([]lexedFile) ([]definedError, []error)
	}{{rustDir, rustErrors}, {jsDir, jsErrors}} {
		files, err := t.lexedFiles(library.dir)
		if err != nil {
			return nil, err
		}
		messages, bad := library.read(files)
		found, unreadable = append(found, messages...), append(unreadable, bad...)
	}

	if len(unreadable) > 0 {
		return nil, errors.Join(unreadable...)
	}
	slices.SortStableFunc(found, func(a, b definedError) int {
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
		if !listed[[2]string{d.Surface, d.shape}] {
			missing = append(missing, d.Defined)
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

// texts returns every string the sources write, joined where a source joins
// literals with "+". Each variable part becomes a NUL, which no row can quote.
func (t *sourceTree) texts(dirs []string) ([]string, error) {
	var texts []string
	for _, dir := range dirs {
		if dir == rustDir || dir == jsDir {
			files, err := t.lexedFiles(dir)
			if err != nil {
				return nil, err
			}
			for _, f := range files {
				texts = append(texts, joinedStrings(f.tokens)...)
			}
			// A message joined with a variable part is one text too.
			if dir == jsDir {
				messages, _ := jsErrors(files)
				for _, m := range messages {
					texts = append(texts, strings.ReplaceAll(m.shape, "<>", slotMark))
				}
			}
			continue
		}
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

func hasLetters(s string) bool { return strings.IndexFunc(s, unicode.IsLetter) >= 0 }

// doctorErrors reads the messages of the doctor checks: what a CheckResult that
// does not pass says, and what a bundleProblem hands to one.
func (t *sourceTree) doctorErrors(files []sourceFile) (found []definedError, unreadable []error) {
	constants := stringConstants(files)
	for _, f := range files {
		if !mentions(f.ast, "CheckResult", "bundleProblem") {
			continue
		}
		fail := func(at ast.Node, what string) {
			unreadable = append(unreadable, fmt.Errorf("%s:%d: cannot read the doctor message: %s", f.name, t.fset.Position(at.Pos()).Line, what))
		}
		add := func(expr ast.Expr) {
			text, passedOn, ok := doctorMessage(f.ast, constants, expr)
			switch {
			case !ok:
				fail(expr, "write it as a string literal, a fmt.Sprintf of one, or a literal joined to a value")
			case !passedOn && hasLetters(unverb(text, "")):
				d := Defined{"doctor", f.name, t.fset.Position(expr.Pos()).Line, text}
				found = append(found, definedError{d, shape(unverb(text, "<>"))})
			}
		}
		ast.Inspect(f.ast, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CompositeLit:
				var message ast.Expr
				passes := false
				for _, element := range n.Elts {
					pair, keyed := element.(*ast.KeyValueExpr)
					if !keyed {
						if name, ok := n.Type.(*ast.Ident); ok && (name.Name == "CheckResult" || name.Name == "bundleProblem") {
							fail(n, "name the fields of the "+name.Name)
						}
						return true
					}
					key, ok := pair.Key.(*ast.Ident)
					if !ok {
						continue
					}
					switch key.Name {
					case "Status":
						status, ok := pair.Value.(*ast.Ident)
						passes = ok && status.Name == "CheckPass"
					case "Message", "message":
						message = pair.Value
					}
				}
				if message != nil && !passes {
					add(message)
				}
			case *ast.AssignStmt:
				if len(n.Lhs) != len(n.Rhs) {
					return true
				}
				for i, target := range n.Lhs {
					switch {
					case !holdsMessage(target):
					case n.Tok != token.ASSIGN && n.Tok != token.DEFINE:
						fail(n, "do not append to a message")
					default:
						add(n.Rhs[i])
					}
				}
			case *ast.ValueSpec:
				for i, name := range n.Names {
					if i < len(n.Values) && holdsMessage(name) {
						add(n.Values[i])
					}
				}
			}
			return true
		})
	}
	return found, unreadable
}

// holdsMessage reports whether expr is a variable or field that carries a doctor
// message, whose words are read where they are put into it.
func holdsMessage(expr ast.Expr) bool {
	var name string
	switch e := expr.(type) {
	case *ast.Ident:
		name = e.Name
	case *ast.SelectorExpr:
		name = e.Sel.Name
	}
	return name == "msg" || name == "message" || name == "Message"
}

// doctorMessage reads the message an expression of a doctor check gives. It
// knows the forms of messageOf, a constant, a literal joined to a value, the
// note withRegisteredNote appends, and a fmt.Sprintf that only appends to a
// message it was given.
func doctorMessage(f *ast.File, constants map[string]string, expr ast.Expr) (text string, passedOn, ok bool) {
	if s, ok := literal(expr); ok {
		return s, false, true
	}
	switch e := expr.(type) {
	case *ast.Ident:
		if s, ok := constants[e.Name]; ok {
			return s, false, true
		}
		return "", holdsMessage(e), holdsMessage(e)
	case *ast.SelectorExpr:
		return "", holdsMessage(e), holdsMessage(e)
	case *ast.CallExpr:
		if name, ok := e.Fun.(*ast.Ident); ok && name.Name == "withRegisteredNote" && len(e.Args) == 1 {
			return doctorMessage(f, constants, e.Args[0])
		}
		text, passedOn, ok = messageOf(f, e)
		if ok && strings.HasPrefix(text, "%s") && len(e.Args) > 1 && holdsMessage(e.Args[1]) {
			return "", true, true
		}
		return text, passedOn, ok
	case *ast.BinaryExpr:
		if e.Op != token.ADD {
			return "", false, false
		}
		var b strings.Builder
		written := false
		for _, operand := range operands(e) {
			if s, ok := literal(operand); ok {
				b.WriteString(strings.ReplaceAll(s, "%", "%%"))
				written = true
			} else {
				b.WriteString("%v")
			}
		}
		return b.String(), false, written
	}
	return "", false, false
}

// operands are the parts of a chain of "+".
func operands(expr ast.Expr) []ast.Expr {
	if sum, ok := expr.(*ast.BinaryExpr); ok && sum.Op == token.ADD {
		return append(operands(sum.X), operands(sum.Y)...)
	}
	return []ast.Expr{expr}
}

func stringConstants(files []sourceFile) map[string]string {
	constants := map[string]string{}
	for _, f := range files {
		for _, decl := range f.ast.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			for _, spec := range gen.Specs {
				value := spec.(*ast.ValueSpec)
				for i, name := range value.Names {
					if i < len(value.Values) {
						if s, ok := literal(value.Values[i]); ok {
							constants[name.Name] = s
						}
					}
				}
			}
		}
	}
	return constants
}

func mentions(f *ast.File, names ...string) bool {
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok && slices.Contains(names, id.Name) {
			found = true
		}
		return !found
	})
	return found
}

// The Rust and JavaScript libraries are not Go, and the generator has no parser
// for them. It reads them as words, strings and single characters, which is
// enough to find their errors and to tell a message from a comment.

type tokenKind int

const (
	wordToken   tokenKind = iota // an identifier or keyword
	stringToken                  // a string or template literal
	punctToken                   // one punctuation character
	otherToken                   // a number, character, lifetime or regular expression
)

// slotMark stands for a variable part of a string; no source string holds it.
const slotMark = "\x00"

type lexToken struct {
	kind tokenKind
	// text is the word or character; of a string, its value as the source
	// writes it, with its variable parts.
	text string
	// slotted is a string's value with each variable part replaced by slotMark.
	slotted string
	line    int
	// inner are the tokens of the expressions of a template literal.
	inner []lexToken
}

func (t lexToken) is(punct string) bool { return t.kind == punctToken && t.text == punct }

func (t lexToken) word(word string) bool { return t.kind == wordToken && t.text == word }

type lexedFile struct {
	name   string // relative to the root, with slashes
	tokens []lexToken
}

// lexedFiles returns the files of the Rust or JavaScript library, without tests,
// type declarations and generated code.
func (t *sourceTree) lexedFiles(dir string) ([]lexedFile, error) {
	if files, ok := t.lexed[dir]; ok {
		return files, nil
	}
	suffixes := []string{".rs"}
	if dir == jsDir {
		suffixes = []string{".ts", ".tsx", ".mts", ".cts", ".js", ".mjs", ".cjs"}
	}
	var files []lexedFile
	err := filepath.WalkDir(filepath.Join(t.root, filepath.FromSlash(dir)), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if slices.Contains([]string{"testdata", "__tests__", "node_modules"}, d.Name()) {
				return fs.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !slices.Contains(suffixes, filepath.Ext(name)) || strings.Contains(name, ".test.") ||
			strings.Contains(name, ".spec.") || strings.HasSuffix(name, ".d.ts") {
			return nil
		}
		source, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		head := strings.Join(strings.SplitN(string(source), "\n", 6)[:min(5, strings.Count(string(source), "\n")+1)], "\n")
		if strings.Contains(head, "@generated") || strings.Contains(head, "DO NOT EDIT") {
			return nil
		}
		rel, err := filepath.Rel(t.root, path)
		if err != nil {
			return err
		}
		lex := &lexer{src: string(source), line: 1, rust: dir == rustDir}
		tokens, err := lex.tokens(false)
		if err != nil {
			return fmt.Errorf("%s:%w", filepath.ToSlash(rel), err)
		}
		files = append(files, lexedFile{name: filepath.ToSlash(rel), tokens: tokens})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read the sources of %s: %w", dir, err)
	}
	t.lexed[dir] = files
	return files, nil
}

type lexer struct {
	src  string
	pos  int
	line int
	rust bool
}

func (l *lexer) rest() string { return l.src[l.pos:] }

// advance moves over n bytes and counts their lines.
func (l *lexer) advance(n int) {
	l.line += strings.Count(l.src[l.pos:l.pos+n], "\n")
	l.pos += n
}

func isWordRune(r rune) bool {
	return r == '_' || r == '$' || unicode.IsLetter(r) || unicode.IsDigit(r)
}

func (l *lexer) wordLength() int {
	n := strings.IndexFunc(l.rest(), func(r rune) bool { return !isWordRune(r) })
	if n < 0 {
		return len(l.rest())
	}
	return n
}

var rustRawString = regexp.MustCompile(`^[bc]?r(#*)"`)

// tokens reads to the end of the source, or, inside a template expression, to
// the brace that closes it.
func (l *lexer) tokens(inTemplate bool) ([]lexToken, error) {
	var out []lexToken
	depth, opened := 0, l.line
	for l.pos < len(l.src) {
		rest, line := l.rest(), l.line
		r, size := utf8.DecodeRuneInString(rest)
		emit := func(kind tokenKind, n int) {
			out = append(out, lexToken{kind: kind, text: rest[:n], line: line})
			l.advance(n)
		}
		switch {
		case unicode.IsSpace(r):
			l.advance(size)
		case strings.HasPrefix(rest, "//"):
			n := strings.IndexByte(rest, '\n')
			if n < 0 {
				n = len(rest)
			}
			l.advance(n)
		case strings.HasPrefix(rest, "/*"):
			if err := l.blockComment(); err != nil {
				return nil, err
			}
		case l.rust && rustRawString.MatchString(rest):
			match := rustRawString.FindStringSubmatch(rest)
			end := strings.Index(rest[len(match[0]):], `"`+match[1])
			if end < 0 {
				return nil, fmt.Errorf("%d: a raw string has no end", line)
			}
			value := rest[len(match[0]) : len(match[0])+end]
			out = append(out, l.str(value, rustSlots(value), line))
			l.advance(len(match[0]) + end + 1 + len(match[1]))
		case l.rust && (strings.HasPrefix(rest, `b"`) || strings.HasPrefix(rest, `c"`) || strings.HasPrefix(rest, "b'")):
			l.advance(1)
		case r == '"' || (r == '\'' && !l.rust):
			value, err := l.quoted(byte(r))
			if err != nil {
				return nil, err
			}
			slotted := value
			if l.rust {
				slotted = rustSlots(value)
			}
			out = append(out, l.str(value, slotted, line))
		case r == '\'':
			// A character such as '"', or a lifetime such as 'a.
			next, width := utf8.DecodeRuneInString(rest[1:])
			switch {
			case next == '\\':
				if _, err := l.quoted('\''); err != nil {
					return nil, err
				}
				out = append(out, lexToken{kind: otherToken, line: line})
			case strings.HasPrefix(rest[1+width:], "'"):
				emit(otherToken, width+2)
			default:
				emit(otherToken, 1)
			}
		case r == '`' && !l.rust:
			token, err := l.template()
			if err != nil {
				return nil, err
			}
			out = append(out, token)
		case r == '/' && !l.rust && regexMayFollow(out):
			n, err := regexLength(rest)
			if err != nil {
				return nil, fmt.Errorf("%d: %w", line, err)
			}
			emit(otherToken, n)
		case isWordRune(r):
			n := l.wordLength()
			kind := wordToken
			if unicode.IsDigit(r) {
				kind = otherToken
			}
			emit(kind, n)
		default:
			if inTemplate && r == '}' && depth == 0 {
				l.advance(1)
				return out, nil
			}
			switch r {
			case '{':
				depth++
			case '}':
				depth--
			}
			emit(punctToken, size)
		}
	}
	if inTemplate {
		return nil, fmt.Errorf("%d: a template expression has no end", opened)
	}
	return out, nil
}

func (l *lexer) str(value, slotted string, line int) lexToken {
	return lexToken{kind: stringToken, text: value, slotted: slotted, line: line}
}

// blockComment skips a comment. Rust comments nest, JavaScript ones do not.
func (l *lexer) blockComment() error {
	opened := l.line
	depth := 1
	l.advance(2)
	for depth > 0 {
		rest := l.rest()
		switch {
		case rest == "":
			return fmt.Errorf("%d: a comment has no end", opened)
		case strings.HasPrefix(rest, "*/"):
			depth--
			l.advance(2)
		case l.rust && strings.HasPrefix(rest, "/*"):
			depth++
			l.advance(2)
		default:
			l.advance(1)
		}
	}
	return nil
}

// escape reads the escape that starts the rest and returns what it stands for.
func (l *lexer) escape() string {
	rest := l.rest()
	if len(rest) < 2 {
		l.advance(len(rest))
		return ""
	}
	r, size := utf8.DecodeRuneInString(rest[1:])
	n, value := 1+size, string(r)
	switch r {
	case 'n':
		value = "\n"
	case 't':
		value = "\t"
	case 'r':
		value = "\r"
	case '0':
		value = string(utf8.RuneError)
	case 'x', 'u':
		digits, width := rest[2:], 2
		if r == 'u' {
			width = 4
		}
		if strings.HasPrefix(digits, "{") {
			if end := strings.IndexByte(digits, '}'); end > 0 {
				digits, width, n = digits[1:end], end-1, end+3
			}
		} else {
			n = 2 + width
		}
		if width <= len(digits) && n <= len(rest) {
			if code, err := strconv.ParseUint(digits[:width], 16, 32); err == nil && code != 0 {
				value = string(rune(code))
			}
		} else {
			n = 2
		}
	case '\n', '\r':
		// A line that ends in a backslash goes on; Rust drops the indent too.
		value = ""
		if l.rust {
			n = len(rest) - len(strings.TrimLeft(rest[1:], " \t\r\n"))
		} else if strings.HasPrefix(rest[1:], "\r\n") {
			n = 3
		}
	}
	l.advance(n)
	return value
}

// quoted reads the string or character that starts the rest. A Rust string may
// run over lines, a JavaScript one may not.
func (l *lexer) quoted(quote byte) (string, error) {
	opened := l.line
	l.advance(1)
	var b strings.Builder
	for l.pos < len(l.src) {
		switch c := l.src[l.pos]; {
		case c == quote:
			l.advance(1)
			return b.String(), nil
		case c == '\\':
			b.WriteString(l.escape())
		case c == '\n' && !l.rust:
			return "", fmt.Errorf("%d: a string has no end", opened)
		default:
			b.WriteByte(c)
			l.advance(1)
		}
	}
	return "", fmt.Errorf("%d: a string has no end", opened)
}

// template reads a template literal with the expressions inside it.
func (l *lexer) template() (lexToken, error) {
	token := lexToken{kind: stringToken, line: l.line}
	var written, slotted strings.Builder
	l.advance(1)
	for l.pos < len(l.src) {
		switch rest := l.rest(); {
		case rest[0] == '`':
			l.advance(1)
			token.text, token.slotted = written.String(), slotted.String()
			return token, nil
		case rest[0] == '\\':
			value := l.escape()
			written.WriteString(value)
			slotted.WriteString(value)
		case strings.HasPrefix(rest, "${"):
			start := l.pos
			l.advance(2)
			inner, err := l.tokens(true)
			if err != nil {
				return token, err
			}
			token.inner = append(token.inner, inner...)
			written.WriteString(l.src[start:l.pos])
			slotted.WriteString(slotMark)
		default:
			written.WriteByte(rest[0])
			slotted.WriteByte(rest[0])
			l.advance(1)
		}
	}
	return token, fmt.Errorf("%d: a template literal has no end", token.line)
}

// regexMayFollow reports whether a "/" after these tokens starts a regular
// expression rather than divides.
func regexMayFollow(before []lexToken) bool {
	if len(before) == 0 {
		return true
	}
	switch last := before[len(before)-1]; last.kind {
	case punctToken:
		return !strings.Contains(")]}", last.text)
	case wordToken:
		return slices.Contains([]string{"return", "typeof", "instanceof", "in", "of", "new", "delete", "void", "throw", "case", "do", "else", "yield", "await"}, last.text)
	}
	return false
}

// regexLength is the length of the regular expression that starts s.
func regexLength(s string) (int, error) {
	inClass := false
	for i := 1; i < len(s); i++ {
		switch s[i] {
		case '\\':
			i++
		case '[':
			inClass = true
		case ']':
			inClass = false
		case '/':
			if !inClass {
				return i + 1, nil
			}
		case '\n':
			return 0, errors.New("a regular expression has no end")
		}
	}
	return 0, errors.New("a regular expression has no end")
}

var rustPlaceholder = regexp.MustCompile(`\{\{|\}\}|\{[^{}]*\}`)

// rustSlots replaces each placeholder of a format string by slotMark.
func rustSlots(s string) string {
	return rustPlaceholder.ReplaceAllStringFunc(s, func(m string) string {
		switch m {
		case "{{":
			return "{"
		case "}}":
			return "}"
		}
		return slotMark
	})
}

// joinedStrings returns the strings of the tokens, literals joined with "+" as
// one, with those inside template expressions.
func joinedStrings(tokens []lexToken) []string {
	var out []string
	for i := 0; i < len(tokens); i++ {
		if tokens[i].kind != stringToken {
			continue
		}
		joined := tokens[i].slotted
		out = append(out, joinedStrings(tokens[i].inner)...)
		for i+2 < len(tokens) && tokens[i+1].is("+") && tokens[i+2].kind == stringToken {
			i += 2
			joined += tokens[i].slotted
			out = append(out, joinedStrings(tokens[i].inner)...)
		}
		out = append(out, joined)
	}
	return out
}

// lexedError is the defined error of a message of a library, unless it only
// hands on another one.
func lexedError(surface, file string, line int, text, slotted string) (definedError, bool) {
	return definedError{Defined{surface, file, line, text}, shape(strings.ReplaceAll(slotted, slotMark, "<>"))},
		hasLetters(strings.ReplaceAll(slotted, slotMark, ""))
}

// closing returns the index of the bracket that closes the one at open, or -1.
func closing(tokens []lexToken, open int) int {
	depth := 0
	for i := open; i < len(tokens); i++ {
		if tokens[i].kind != punctToken {
			continue
		}
		switch tokens[i].text {
		case "(", "[", "{":
			depth++
		case ")", "]", "}":
			if depth--; depth == 0 {
				return i
			}
		}
	}
	return -1
}

// rustErrors reads every #[error("...")] attribute. An attribute that names
// error( in another way, such as transparent or under cfg_attr, is unreadable.
func rustErrors(files []lexedFile) (found []definedError, unreadable []error) {
	for _, f := range files {
		for i := 0; i < len(f.tokens); i++ {
			open := i + 1
			if !f.tokens[i].is("#") {
				continue
			}
			if open < len(f.tokens) && f.tokens[open].is("!") {
				open++
			}
			if open >= len(f.tokens) || !f.tokens[open].is("[") {
				continue
			}
			end := closing(f.tokens, open)
			if end < 0 {
				unreadable = append(unreadable, fmt.Errorf("%s:%d: an attribute has no end", f.name, f.tokens[i].line))
				break
			}
			attribute := f.tokens[open+1 : end]
			isError := len(attribute) > 0 && attribute[0].word("error")
			named := isError
			for j := 1; j < len(attribute); j++ {
				named = named || attribute[j-1].word("error") && attribute[j].is("(")
			}
			switch n := len(attribute); {
			case !named:
			case isError && n >= 4 && attribute[1].is("(") && attribute[2].kind == stringToken &&
				(n == 4 && attribute[3].is(")") || attribute[3].is(",") && closing(attribute, 1) == n-1):
				if d, ok := lexedError("rust", f.name, f.tokens[i].line, attribute[2].text, attribute[2].slotted); ok {
					found = append(found, d)
				}
			default:
				unreadable = append(unreadable, fmt.Errorf("%s:%d: cannot read the rust error attribute; write it as #[error(\"...\")]", f.name, f.tokens[i].line))
			}
			i = end
		}
	}
	return found, unreadable
}

// jsErrors reads the message of every Error the JavaScript library creates.
func jsErrors(files []lexedFile) (found []definedError, unreadable []error) {
	for _, f := range files {
		var walk func(tokens []lexToken)
		walk = func(tokens []lexToken) {
			fail := func(line int, what string) {
				unreadable = append(unreadable, fmt.Errorf("%s:%d: cannot read the js error: %s", f.name, line, what))
			}
			for i, t := range tokens {
				walk(t.inner)
				if t.kind != wordToken || !strings.HasSuffix(t.text, "Error") {
					continue
				}
				// class X extends Error, or extends some.Error
				before := i - 1
				for before > 1 && tokens[before].is(".") {
					before -= 2
				}
				if before >= 0 && tokens[before].word("extends") {
					fail(t.line, "a class of its own; give its messages to new Error(")
					continue
				}
				created := i > 0 && tokens[i-1].word("new")
				if i+1 >= len(tokens) || !tokens[i+1].is("(") || !created && t.text != "Error" {
					continue
				}
				text, slotted, ok := jsMessage(tokens[i+2:])
				if !ok {
					fail(t.line, "write its message as a string or a template, joined with + if needed")
					continue
				}
				if d, ok := lexedError("js", f.name, t.line, text, slotted); ok {
					found = append(found, d)
				}
			}
		}
		walk(f.tokens)
	}
	return found, unreadable
}

// jsMessage reads the first argument of a call: strings and templates joined
// with "+", where a value between them is a variable part.
func jsMessage(tokens []lexToken) (text, slotted string, ok bool) {
	var written, shaped strings.Builder
	literals := 0
	for i := 0; i < len(tokens); i++ {
		if tokens[i].kind == stringToken {
			written.WriteString(tokens[i].text)
			shaped.WriteString(tokens[i].slotted)
			literals++
			i++
		} else {
			var value strings.Builder
			depth := 0
			for ; i < len(tokens); i++ {
				t := tokens[i]
				if depth == 0 && (t.is("+") || t.is(",") || t.is(")")) {
					break
				}
				// A string or a choice inside the value would be a message that
				// the row does not hold.
				if t.kind == stringToken || t.is("?") {
					return "", "", false
				}
				switch {
				case t.is("(") || t.is("[") || t.is("{"):
					depth++
				case t.is(")") || t.is("]") || t.is("}"):
					depth--
				}
				value.WriteString(t.text)
			}
			if value.Len() == 0 {
				return "", "", false
			}
			written.WriteString("${" + value.String() + "}")
			shaped.WriteString(slotMark)
		}
		switch {
		case i >= len(tokens):
			return "", "", false
		case tokens[i].is("+"):
		case tokens[i].is(",") || tokens[i].is(")"):
			return written.String(), shaped.String(), literals > 0
		default:
			return "", "", false
		}
	}
	return "", "", false
}
