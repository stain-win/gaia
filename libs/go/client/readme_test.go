package client_test

import (
	"os"
	"regexp"
	"strings"
	"testing"
)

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

// readmeErrorsBlock returns the lines of the go block that follows the
// "### Namespaces and errors" heading, split into its import group and body.
func readmeErrorsBlock(t *testing.T) (imports, body []string) {
	t.Helper()
	data, err := os.ReadFile("../README.md")
	if err != nil {
		t.Fatalf("read README: %v", err)
	}
	lines := strings.Split(string(data), "\n")

	i := 0
	for ; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "### Namespaces and errors" {
			break
		}
	}
	if i == len(lines) {
		t.Fatal(`README has no "### Namespaces and errors" heading`)
	}
	for ; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "```go" {
			break
		}
	}
	if i == len(lines) {
		t.Fatal(`no go block after "### Namespaces and errors"`)
	}
	var block []string
	for i++; i < len(lines) && strings.TrimSpace(lines[i]) != "```"; i++ {
		block = append(block, lines[i])
	}

	if len(block) > 0 && strings.HasPrefix(block[0], "import (") {
		end := 0
		for end < len(block) && block[end] != ")" {
			end++
		}
		if end == len(block) {
			t.Fatal("README import group is not closed")
		}
		imports = block[1:end]
		block = block[end+1:]
	}
	return imports, trimBlankEdges(block)
}

// exampleBody returns the lines of ExampleClient_GetSecret_errors between the
// README markers, dedented by the function body's one tab and with remaining
// leading tabs converted to four spaces.
func exampleBody(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile("example_test.go")
	if err != nil {
		t.Fatalf("read example_test.go: %v", err)
	}
	var body []string
	in := false
	for _, line := range strings.Split(string(data), "\n") {
		switch strings.TrimSpace(line) {
		case "// README:begin":
			in = true
			continue
		case "// README:end":
			in = false
			continue
		}
		if in {
			body = append(body, leadingTabsToSpaces(strings.TrimPrefix(line, "\t")))
		}
	}
	if len(body) == 0 {
		t.Fatal("example_test.go has no lines between the README:begin and README:end markers")
	}
	return trimBlankEdges(body)
}

// TestReadmeErrorsExample holds the README's error-handling snippet equal to
// the compiled example, so the code an integrator copies compiles (WR-16: the
// snippet once used an undefined ctx and left secret unused).
func TestReadmeErrorsExample(t *testing.T) {
	imports, readme := readmeErrorsBlock(t)
	want := exampleBody(t)

	if strings.Join(readme, "\n") != strings.Join(want, "\n") {
		t.Errorf("README block under \"Namespaces and errors\" differs from the compiled example body\n--- README ---\n%s\n--- example ---\n%s",
			strings.Join(readme, "\n"), strings.Join(want, "\n"))
	}

	// Every package the body uses must be named in the README's import group.
	used := map[string]bool{}
	for _, m := range regexp.MustCompile(`\b([a-z]+)\.[A-Z]`).FindAllStringSubmatch(strings.Join(want, "\n"), -1) {
		used[m[1]] = true
	}
	if len(used) == 0 {
		t.Fatal("found no package references in the example body")
	}
	importText := strings.Join(imports, "\n")
	for pkg := range used {
		if !regexp.MustCompile(`"([^"]*/)?` + pkg + `"`).MatchString(importText) {
			t.Errorf("example body uses package %q but the README import group does not list it:\n%s", pkg, importText)
		}
	}
}
