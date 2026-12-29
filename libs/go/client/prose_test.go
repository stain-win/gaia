package client_test

// The Go client page of the docs site takes its code from the prose file. These
// tests hold each go block of that file equal to a compiled example, so the code
// an integrator copies compiles (WR-16: a snippet once used an undefined ctx and
// left secret unused). The file is outside this module, so run them with
// -count=1 after editing it: the test cache does not watch it.

import (
	"os"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const proseFile = "../../../apps/docs/data/clients/go.md"

// leadingTabsToSpaces converts the leading tabs of a line to four spaces each.
func leadingTabsToSpaces(line string) string {
	n := len(line) - len(strings.TrimLeft(line, "\t"))
	return strings.Repeat("    ", n) + line[n:]
}

// trimBlankEdges drops blank lines from both ends and trailing spaces from
// every line.
func trimBlankEdges(lines []string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		out[i] = strings.TrimRight(l, " \t")
	}
	for len(out) > 0 && out[0] == "" {
		out = out[1:]
	}
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return out
}

type proseBlock struct {
	heading       string // the last heading above the block
	imports, body []string
}

// proseBlocks returns the go blocks of the prose file, each split into its
// import group and body.
func proseBlocks(t *testing.T) []proseBlock {
	t.Helper()
	data, err := os.ReadFile(proseFile)
	if err != nil {
		t.Fatalf("read the prose file: %v", err)
	}
	var blocks []proseBlock
	var lines []string
	heading, in := "", false
	for _, line := range strings.Split(string(data), "\n") {
		switch {
		case !in && strings.TrimSpace(line) == "```go":
			in, lines = true, nil
		case in && strings.TrimSpace(line) == "```":
			in = false
			block := proseBlock{heading: heading}
			if len(lines) > 0 && strings.HasPrefix(lines[0], "import (") {
				end := slices.Index(lines, ")")
				if end < 0 {
					t.Fatalf("an import group below %q is not closed", heading)
				}
				block.imports, lines = lines[1:end], lines[end+1:]
			}
			block.body = trimBlankEdges(lines)
			blocks = append(blocks, block)
		case in:
			lines = append(lines, line)
		case strings.HasPrefix(line, "#"):
			heading = line
		}
	}
	if len(blocks) == 0 {
		t.Fatal("the prose file has no go block")
	}
	return blocks
}

// exampleBodies returns, for each function of example_test.go, the lines between
// its prose markers, dedented by the function body's one tab and with remaining
// leading tabs converted to four spaces.
func exampleBodies(t *testing.T) map[string]string {
	t.Helper()
	data, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatalf("read example_test.go: %v", err)
	}
	collected := map[string][]string{}
	name, in := "", false
	for _, line := range strings.Split(string(data), "\n") {
		if rest, ok := strings.CutPrefix(line, "func "); ok {
			name, _, _ = strings.Cut(rest, "(")
		}
		switch strings.TrimSpace(line) {
		case "// prose:begin":
			in = true
			continue
		case "// prose:end":
			in = false
			continue
		}
		if in {
			collected[name] = append(collected[name], leadingTabsToSpaces(strings.TrimPrefix(line, "\t")))
		}
	}
	bodies := map[string]string{}
	for name, lines := range collected {
		bodies[name] = strings.Join(trimBlankEdges(lines), "\n")
	}
	if len(bodies) == 0 {
		t.Fatal("example_test.go has no lines between prose:begin and prose:end markers")
	}
	return bodies
}

// TestProseErrorsExample holds the error-handling snippet equal to the compiled
// example, and its import group complete.
func TestProseErrorsExample(t *testing.T) {
	const heading = "### Namespaces and errors"
	blocks := proseBlocks(t)
	i := slices.IndexFunc(blocks, func(b proseBlock) bool { return b.heading == heading })
	if i < 0 {
		t.Fatalf("the prose file has no go block below %q", heading)
	}
	prose := strings.Join(blocks[i].body, "\n")
	want := exampleBodies(t)["ExampleClient_GetSecret_errors"]
	if prose != want {
		t.Errorf("the block below %q differs from the compiled example\n--- prose ---\n%s\n--- example ---\n%s", heading, prose, want)
	}

	// Every package the body uses must be named in the block's import group.
	used := map[string]bool{}
	for _, m := range regexp.MustCompile(`\b([a-z]+)\.[A-Z]`).FindAllStringSubmatch(want, -1) {
		used[m[1]] = true
	}
	if len(used) == 0 {
		t.Fatal("found no package references in the example body")
	}
	imports := strings.Join(blocks[i].imports, "\n")
	for pkg := range used {
		if !regexp.MustCompile(`"([^"]*/)?` + pkg + `"`).MatchString(imports) {
			t.Errorf("the example uses package %q but the import group does not list it:\n%s", pkg, imports)
		}
	}
}

// Every go block of the page is compiled, and every marked example is shown.
func TestProseBlocksAreCompiledExamples(t *testing.T) {
	bodies := exampleBodies(t)
	shown := map[string]bool{}
	for _, block := range proseBlocks(t) {
		prose := strings.Join(block.body, "\n")
		found := false
		for name, body := range bodies {
			if prose == body {
				found, shown[name] = true, true
			}
		}
		if !found {
			t.Errorf("the go block below %q equals no compiled example:\n%s", block.heading, prose)
		}
	}
	for name := range bodies {
		if !shown[name] {
			t.Errorf("the prose file does not show the marked lines of %s", name)
		}
	}
}
