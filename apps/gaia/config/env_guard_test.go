package config

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

// moduleRoot returns the directory holding the nearest go.mod above the test's
// working directory (apps/gaia).
func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("no go.mod found above the test's working directory")
		}
		dir = parent
	}
}

// envBinding is one env tag on a Config field.
type envBinding struct {
	Path  string // Go field path, e.g. "Daemon.ListenAddr"
	Index []int  // reflect index path from Config
	Type  reflect.Type
}

// envTagBindings collects every env tag reachable from typ, including fields
// tagged yaml:"-" so a stray tag there is caught too.
func envTagBindings(t *testing.T, typ reflect.Type) map[string]envBinding {
	t.Helper()
	out := map[string]envBinding{}
	var walk func(rt reflect.Type, path string, index []int)
	walk = func(rt reflect.Type, path string, index []int) {
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			if !f.IsExported() {
				continue
			}
			p := f.Name
			if path != "" {
				p = path + "." + f.Name
			}
			idx := append(append([]int{}, index...), i)
			if env := f.Tag.Get("env"); env != "" {
				if !strings.HasPrefix(env, "GAIA_") {
					t.Errorf("%s: env tag %q must start with GAIA_", p, env)
				}
				if prev, dup := out[env]; dup {
					t.Errorf("env tag %q is on both %s and %s", env, prev.Path, p)
				}
				out[env] = envBinding{Path: p, Index: idx, Type: f.Type}
			}
			if f.Type.Kind() == reflect.Struct && f.Type != reflect.TypeOf(time.Duration(0)) {
				walk(f.Type, p, idx)
			}
		}
	}
	walk(typ, "", nil)
	return out
}

// osEnvName reports the string-literal name when call is os.Getenv("...") or
// os.LookupEnv("..."). isEnvCall is true for any such call, even when the
// argument is not a literal.
func osEnvName(call *ast.CallExpr) (name string, isEnvCall, literal bool) {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return "", false, false
	}
	pkg, ok := sel.X.(*ast.Ident)
	if !ok || pkg.Name != "os" || (sel.Sel.Name != "Getenv" && sel.Sel.Name != "LookupEnv") {
		return "", false, false
	}
	if len(call.Args) != 1 {
		return "", true, false
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", true, false
	}
	s, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", true, false
	}
	return s, true, true
}

// cfgFieldPath turns a selector chain rooted at the identifier cfg
// (cfg.Daemon.Timeout) into "Daemon.Timeout". Chains rooted elsewhere, such as
// prov.DBFile, are not config fields.
func cfgFieldPath(e ast.Expr) (string, bool) {
	var parts []string
	for {
		sel, ok := e.(*ast.SelectorExpr)
		if !ok {
			break
		}
		parts = append([]string{sel.Sel.Name}, parts...)
		e = sel.X
	}
	root, ok := e.(*ast.Ident)
	if !ok || root.Name != "cfg" || len(parts) == 0 {
		return "", false
	}
	return strings.Join(parts, "."), true
}

// loaderBindings parses src and returns, for loadConfigFromEnv, the Go fields
// each GAIA_ variable is assigned to. unrecognised counts os.Getenv calls whose
// shape the guard cannot map to a field.
func loaderBindings(t *testing.T, filename string) (bindings map[string][]string, unrecognised int) {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), filename, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", filename, err)
	}
	var fn *ast.FuncDecl
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Name.Name == "loadConfigFromEnv" {
			fn = fd
		}
	}
	if fn == nil {
		t.Fatalf("loadConfigFromEnv not found in %s", filename)
	}

	totalCalls := 0
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if _, isEnv, _ := osEnvName(call); isEnv {
				totalCalls++
			}
		}
		return true
	})

	bindings = map[string][]string{}
	recognised := 0
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		ifs, ok := n.(*ast.IfStmt)
		if !ok || ifs.Init == nil {
			return true
		}
		as, ok := ifs.Init.(*ast.AssignStmt)
		if !ok || len(as.Rhs) != 1 {
			return true
		}
		call, ok := as.Rhs[0].(*ast.CallExpr)
		if !ok {
			return true
		}
		name, isEnv, literal := osEnvName(call)
		if !isEnv || !literal {
			return true
		}
		recognised++
		ast.Inspect(ifs.Body, func(m ast.Node) bool {
			asg, ok := m.(*ast.AssignStmt)
			if !ok {
				return true
			}
			for _, lhs := range asg.Lhs {
				if p, ok := cfgFieldPath(lhs); ok {
					bindings[name] = append(bindings[name], p)
				}
			}
			return true
		})
		if _, ok := bindings[name]; !ok {
			bindings[name] = nil
		}
		return true
	})
	return bindings, totalCalls - recognised
}

func TestEnvTagsMatchLoader(t *testing.T) {
	tags := envTagBindings(t, reflect.TypeOf(Config{}))
	loader, unrecognised := loaderBindings(t, "config.go")

	if unrecognised != 0 {
		t.Errorf("loadConfigFromEnv has %d os.Getenv call(s) not of the form `if v := os.Getenv(\"GAIA_X\"); ... { cfg.Field = v }`; the guard cannot map them", unrecognised)
	}

	tagPairs := map[string]string{}
	for name, b := range tags {
		tagPairs[name] = b.Path
	}
	loaderPairs := map[string]string{}
	for name, fields := range loader {
		switch len(fields) {
		case 0:
			t.Errorf("loadConfigFromEnv reads %s but assigns it to no cfg field", name)
		case 1:
			loaderPairs[name] = fields[0]
		default:
			t.Errorf("loadConfigFromEnv assigns %s to several fields: %v", name, fields)
		}
	}
	if len(tagPairs) == 0 {
		t.Fatal("no env tags found on Config; the config fields are not tagged")
	}
	if !reflect.DeepEqual(tagPairs, loaderPairs) {
		t.Errorf("env tags do not match loadConfigFromEnv\n tags:   %v\n loader: %v", tagPairs, loaderPairs)
	}
}

// sampleFor returns a value valid for typ together with its expected parsed form.
func sampleFor(t *testing.T, typ reflect.Type) (raw string, want any) {
	t.Helper()
	switch typ {
	case reflect.TypeOf(time.Duration(0)):
		return "42m", 42 * time.Minute
	case reflect.TypeOf(""):
		return "sample-value", "sample-value"
	}
	t.Fatalf("no sample value for env-tagged field type %s; extend sampleFor", typ)
	return "", nil
}

func TestEnvTagsBehaviour(t *testing.T) {
	tags := envTagBindings(t, reflect.TypeOf(Config{}))
	if len(tags) == 0 {
		t.Fatal("no env tags found on Config")
	}
	names := make([]string, 0, len(tags))
	for n := range tags {
		names = append(names, n)
	}
	sort.Strings(names)

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			for _, other := range names {
				t.Setenv(other, "")
			}
			b := tags[name]
			raw, want := sampleFor(t, b.Type)
			t.Setenv(name, raw)

			cfg := NewDefaultConfig()
			loadConfigFromEnv(cfg, nil)

			got := reflect.ValueOf(cfg).Elem().FieldByIndex(b.Index).Interface()
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("%s=%q set %s to %v, want %v", name, raw, b.Path, got, want)
			}

			// Restore the field; everything else must still equal the defaults.
			base := NewDefaultConfig()
			reflect.ValueOf(cfg).Elem().FieldByIndex(b.Index).Set(reflect.ValueOf(base).Elem().FieldByIndex(b.Index))
			if !reflect.DeepEqual(cfg, base) {
				t.Errorf("%s changed more than %s", name, b.Path)
			}
		})
	}
}

// scanGaiaEnvReads walks the non-test Go files under root (skipping the
// generated proto directory) and reports every os.Getenv/os.LookupEnv call:
// literal GAIA_ names with their locations, plus calls whose name is not a
// string literal and so cannot be audited.
func scanGaiaEnvReads(t *testing.T, root string) (reads map[string][]string, unresolved []string) {
	t.Helper()
	reads = map[string][]string{}
	protoDir := filepath.Join(root, "proto")
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path == protoDir || (path != root && strings.HasPrefix(d.Name(), ".")) || d.Name() == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
		rel, _ := filepath.Rel(root, path)
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, isEnv, literal := osEnvName(call)
			if !isEnv {
				return true
			}
			where := fmt.Sprintf("%s:%d", rel, fset.Position(call.Pos()).Line)
			if !literal {
				unresolved = append(unresolved, where)
			} else if strings.HasPrefix(name, "GAIA_") {
				reads[name] = append(reads[name], where)
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatalf("scan %s: %v", root, err)
	}
	return reads, unresolved
}

func undeclared(reads map[string][]string, allowed map[string]bool) []string {
	var out []string
	for name, where := range reads {
		if !allowed[name] {
			out = append(out, fmt.Sprintf("%s (%s)", name, strings.Join(where, ", ")))
		}
	}
	sort.Strings(out)
	return out
}

func TestNoUndeclaredGaiaEnv(t *testing.T) {
	allowed := map[string]bool{}
	for name := range envTagBindings(t, reflect.TypeOf(Config{})) {
		allowed[name] = true
	}
	for _, e := range RuntimeEnv {
		allowed[e.Name] = true
	}
	if len(allowed) == 0 {
		t.Fatal("no env tags and no RuntimeEnv entries; nothing is declared")
	}

	reads, unresolved := scanGaiaEnvReads(t, moduleRoot(t))
	if bad := undeclared(reads, allowed); len(bad) > 0 {
		t.Errorf("GAIA_* variables read in non-test code but neither an env tag nor in config.RuntimeEnv: %v", bad)
	}
	if len(unresolved) > 0 {
		t.Errorf("os.Getenv/os.LookupEnv calls with a non-literal name cannot be audited: %v", unresolved)
	}
	// A declared variable that nothing reads any more is documentation rot.
	for name := range allowed {
		if _, ok := reads[name]; !ok {
			t.Errorf("%s is declared (env tag or RuntimeEnv) but no non-test code reads it", name)
		}
	}

	t.Run("a planted undeclared read is caught", func(t *testing.T) {
		dir := t.TempDir()
		write := func(rel, src string) {
			p := filepath.Join(dir, rel)
			if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(src), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		write("go.mod", "module planted\n")
		write("planted.go", "package planted\n\nimport \"os\"\n\nvar _ = os.Getenv(\"GAIA_SNEAKY\")\nvar _, _ = os.LookupEnv(\"GAIA_ALSO_SNEAKY\")\n")
		write("planted_test.go", "package planted\n\nimport \"os\"\n\nvar _ = os.Getenv(\"GAIA_ONLY_IN_TEST\")\n")
		write("proto/gen.go", "package proto\n\nimport \"os\"\n\nvar _ = os.Getenv(\"GAIA_IN_PROTO\")\n")
		write("dyn.go", "package planted\n\nimport \"os\"\n\nfunc f(k string) string { return os.Getenv(k) }\n")

		reads, unresolved := scanGaiaEnvReads(t, dir)
		bad := undeclared(reads, map[string]bool{})
		joined := strings.Join(bad, " ")
		for _, want := range []string{"GAIA_SNEAKY", "GAIA_ALSO_SNEAKY"} {
			if !strings.Contains(joined, want) {
				t.Errorf("planted read %s not reported; got %v", want, bad)
			}
		}
		for _, notWant := range []string{"GAIA_ONLY_IN_TEST", "GAIA_IN_PROTO"} {
			if strings.Contains(joined, notWant) {
				t.Errorf("%s should be excluded (test file / proto dir) but was reported", notWant)
			}
		}
		if len(unresolved) != 1 {
			t.Errorf("non-literal os.Getenv(k) not reported as unresolved: %v", unresolved)
		}
		if got := undeclared(reads, map[string]bool{"GAIA_SNEAKY": true, "GAIA_ALSO_SNEAKY": true}); len(got) != 0 {
			t.Errorf("declared names still reported: %v", got)
		}
	})
}

func TestRuntimeEnv(t *testing.T) {
	want := map[string]bool{"GAIA_PASSPHRASE_FILE": false, "GAIA_PASSPHRASE": true}
	got := map[string]bool{}
	tags := envTagBindings(t, reflect.TypeOf(Config{}))
	for _, e := range RuntimeEnv {
		if strings.TrimSpace(e.Doc) == "" {
			t.Errorf("%s has no Doc", e.Name)
		}
		if _, dup := got[e.Name]; dup {
			t.Errorf("%s listed twice", e.Name)
		}
		if _, tagged := tags[e.Name]; tagged {
			t.Errorf("%s is both an env tag and a RuntimeEnv entry", e.Name)
		}
		got[e.Name] = e.DevOnly
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("RuntimeEnv (name -> DevOnly) = %v, want %v", got, want)
	}
	for _, e := range RuntimeEnv {
		if e.DevOnly && !strings.Contains(e.Doc, "--unsafe") {
			t.Errorf("%s is DevOnly but its Doc does not say it is honoured only with --unsafe or gaia dev", e.Name)
		}
	}
}
