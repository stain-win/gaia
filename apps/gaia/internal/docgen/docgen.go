// Package docgen renders Gaia's committed reference documentation from the
// code that defines it (the Cobra command tree today; protobuf and config
// schema in later plans). Every reference page is generated, never
// hand-typed, so a CI drift gate can regenerate and diff it (D-14, D-16).
//
// The contract every section builds on is small: a Section declares the
// paths it Owns, renders deterministic Files under them, and Generate wipes
// and rewrites exactly those owned paths. Output is UTF-8, LF line endings,
// no BOM, one trailing newline, and never contains a machine-specific path.
package docgen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/spf13/cobra"
)

// Inputs is everything a Section may read while rendering. Sections must not
// derive output from anything else (cwd, environment, clock) so that two runs
// on different machines produce byte-identical files.
type Inputs struct {
	// Root is the root of the Cobra command tree (cmd.RootCommand()).
	Root *cobra.Command
	// ProtoDir is the directory holding gaia.proto and gaia-client.proto.
	ProtoDir string
	// DocsDir is the apps/docs directory generated files are written under.
	DocsDir string
	// LibsDir is the directory holding the client libraries and their api.json.
	LibsDir string
}

// File is one generated file. Path is slash-separated and relative to
// Inputs.DocsDir.
type File struct {
	Path    string
	Content []byte
}

// Section renders one family of generated files.
type Section interface {
	// Name is the unique section name; Generate runs sections sorted by it.
	Name() string
	// Owns lists the slash-separated paths (directories or single files),
	// relative to DocsDir, this section is allowed to write. Generate deletes
	// every owned path before writing so removed sources lose their output.
	Owns() []string
	// Render returns the section's files. It must be deterministic.
	Render(in Inputs) ([]File, error)
}

var (
	registryMu sync.Mutex
	registry   = map[string]Section{}
)

// Register adds a section to the generator. It is called from each section
// file's init() and panics on a duplicate Name.
func Register(s Section) {
	registryMu.Lock()
	defer registryMu.Unlock()
	if _, dup := registry[s.Name()]; dup {
		panic(fmt.Sprintf("docgen: section %q registered twice", s.Name()))
	}
	registry[s.Name()] = s
}

// sections returns the registered sections sorted by Name.
func sections() []Section {
	registryMu.Lock()
	defer registryMu.Unlock()
	names := make([]string, 0, len(registry))
	for name := range registry {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]Section, 0, len(names))
	for _, name := range names {
		out = append(out, registry[name])
	}
	return out
}

// Generate renders every registered section and writes the result under
// in.DocsDir. All sections are rendered and validated before anything on disk
// changes, so a failing section never leaves the tree half-wiped. Each
// section's owned paths are then deleted and rewritten, which is how a removed
// command loses its page.
func Generate(in Inputs) error {
	return generate(in, sections())
}

type rendered struct {
	section Section
	files   []File
}

func generate(in Inputs, secs []Section) error {
	if in.DocsDir == "" {
		return errors.New("docgen: Inputs.DocsDir is required")
	}

	if err := checkOwnership(secs); err != nil {
		return err
	}

	var all []rendered
	seen := map[string]string{} // path -> section name
	for _, s := range secs {
		files, err := s.Render(in)
		if err != nil {
			return fmt.Errorf("docgen %s: %w", s.Name(), err)
		}
		for i := range files {
			if err := validateFilePath(s, files[i].Path); err != nil {
				return fmt.Errorf("docgen %s: %w", s.Name(), err)
			}
			if prev, dup := seen[files[i].Path]; dup {
				return fmt.Errorf("docgen %s: %w", s.Name(),
					fmt.Errorf("path %q already produced by section %q", files[i].Path, prev))
			}
			seen[files[i].Path] = s.Name()
			files[i].Content = normalize(files[i].Content)
		}
		all = append(all, rendered{section: s, files: files})
	}

	for _, r := range all {
		name := r.section.Name()
		for _, own := range r.section.Owns() {
			if err := os.RemoveAll(filepath.Join(in.DocsDir, filepath.FromSlash(own))); err != nil {
				return fmt.Errorf("docgen %s: %w", name, fmt.Errorf("wipe %s: %w", own, err))
			}
		}
		for _, f := range r.files {
			dst := filepath.Join(in.DocsDir, filepath.FromSlash(f.Path))
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return fmt.Errorf("docgen %s: %w", name, err)
			}
			if err := os.WriteFile(dst, f.Content, 0o644); err != nil {
				return fmt.Errorf("docgen %s: %w", name, err)
			}
		}
	}
	return nil
}

// cleanRel reports whether p is a clean, slash-separated, relative path that
// stays inside the docs directory.
func cleanRel(p string) error {
	switch {
	case p == "" || p == ".":
		return errors.New("empty path")
	case strings.Contains(p, `\`):
		return fmt.Errorf("path %q contains a backslash", p)
	case strings.ContainsRune(p, 0):
		return fmt.Errorf("path %q contains a NUL byte", p)
	case path.IsAbs(p):
		return fmt.Errorf("path %q is absolute", p)
	case path.Clean(p) != p:
		return fmt.Errorf("path %q is not clean", p)
	}
	for _, seg := range strings.Split(p, "/") {
		if seg == ".." {
			return fmt.Errorf("path %q contains \"..\"", p)
		}
	}
	return nil
}

// checkOwnership validates every section's Owns entries and rejects two
// sections whose owned paths overlap (one would wipe the other's output).
func checkOwnership(secs []Section) error {
	type owner struct{ section, path string }
	var owned []owner
	for _, s := range secs {
		if len(s.Owns()) == 0 {
			return fmt.Errorf("docgen %s: %w", s.Name(), errors.New("section owns no paths"))
		}
		for _, own := range s.Owns() {
			if err := cleanRel(own); err != nil {
				return fmt.Errorf("docgen %s: %w", s.Name(), fmt.Errorf("owned %w", err))
			}
			owned = append(owned, owner{s.Name(), own})
		}
	}
	for i := range owned {
		for j := i + 1; j < len(owned); j++ {
			a, b := owned[i], owned[j]
			if within(a.path, b.path) || within(b.path, a.path) {
				return fmt.Errorf("docgen %s: %w", a.section,
					fmt.Errorf("owned path %q overlaps %q owned by section %q", a.path, b.path, b.section))
			}
		}
	}
	return nil
}

// within reports whether p equals dir or lies beneath it.
func within(p, dir string) bool {
	return p == dir || strings.HasPrefix(p, dir+"/")
}

func validateFilePath(s Section, p string) error {
	if err := cleanRel(p); err != nil {
		return err
	}
	for _, own := range s.Owns() {
		if within(p, own) {
			return nil
		}
	}
	return fmt.Errorf("path %q is outside the paths this section owns %v", p, s.Owns())
}

// normalize enforces the output encoding contract: no BOM, LF line endings,
// exactly one trailing newline.
func normalize(b []byte) []byte {
	b = bytes.TrimPrefix(b, []byte("\xef\xbb\xbf"))
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	b = bytes.ReplaceAll(b, []byte("\r"), []byte("\n"))
	b = bytes.TrimRight(b, "\n")
	return append(b, '\n')
}

// escapeSet lists the characters EscapeInline backslash-escapes. Beyond the
// markdown inline-syntax characters it covers "{" and "}" (MDX expression
// delimiters) and "&" (entity references), so source text can never become
// markup, an HTML tag or an MDX expression in any renderer.
const escapeSet = "\\`*_[]<>|{}&"

// EscapeInline escapes free text for use inside a markdown paragraph or table
// cell: every markdown/MDX-significant character gets a backslash, a leading
// "#" is escaped so it cannot open a heading, and newlines collapse to a
// single space.
func EscapeInline(s string) string {
	s = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(s)
	var b strings.Builder
	b.Grow(len(s) + 8)
	for i, r := range s {
		if (i == 0 && r == '#') || (r < 0x80 && strings.ContainsRune(escapeSet, r)) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

// CodeSpan wraps s in an inline code span. The delimiter is one backtick
// longer than the longest backtick run inside s, and s is padded with a space
// when it starts or ends with a backtick. Newlines collapse to a space so the
// span is safe inside a table cell.
func CodeSpan(s string) string {
	s = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(s)
	delim := strings.Repeat("`", longestBacktickRun(s)+1)
	if strings.HasPrefix(s, "`") || strings.HasSuffix(s, "`") {
		s = " " + s + " "
	}
	return delim + s + delim
}

// CodeSpanCell is CodeSpan for use inside a table cell: a "|" inside a code
// span would still end the cell, so it is written as "\|" (GFM reads that back
// as a literal pipe inside the span).
func CodeSpanCell(s string) string {
	return strings.ReplaceAll(CodeSpan(s), "|", `\|`)
}

func longestBacktickRun(s string) int {
	longest, run := 0, 0
	for _, r := range s {
		if r == '`' {
			run++
			if run > longest {
				longest = run
			}
		} else {
			run = 0
		}
	}
	return longest
}

// FenceFor returns a backtick fence long enough that s cannot close it early
// (at least three backticks, one longer than the longest run inside s).
func FenceFor(s string) string {
	n := longestBacktickRun(s) + 1
	if n < 3 {
		n = 3
	}
	return strings.Repeat("`", n)
}

// FencedBlock renders s verbatim inside a fenced code block with the given
// info string. The fence is chosen with FenceFor so any content is safe.
func FencedBlock(lang, s string) string {
	fence := FenceFor(s)
	s = strings.TrimRight(s, "\n")
	return fence + lang + "\n" + s + "\n" + fence + "\n"
}

// Frontmatter renders a YAML frontmatter block with title and description.
// Scalars are JSON-encoded, which is valid YAML 1.2, so no title or
// description can break out of its value. It errors when the description is
// empty or spans lines: a page without a one-line description is a docs
// defect, not something to paper over.
func Frontmatter(title, description string) (string, error) {
	if strings.TrimSpace(title) == "" {
		return "", errors.New("frontmatter: title is empty")
	}
	if strings.TrimSpace(description) == "" {
		return "", fmt.Errorf("frontmatter %q: description is empty", title)
	}
	if strings.ContainsAny(description, "\r\n") {
		return "", fmt.Errorf("frontmatter %q: description contains a newline", title)
	}
	t, err := jsonScalar(title)
	if err != nil {
		return "", err
	}
	d, err := jsonScalar(description)
	if err != nil {
		return "", err
	}
	return "---\ntitle: " + t + "\ndescription: " + d + "\n---\n", nil
}

// jsonScalar JSON-encodes a string without HTML escaping, so "<" and "&" stay
// readable in the committed file (still valid YAML 1.2 double-quoted scalars).
func jsonScalar(s string) (string, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(s); err != nil {
		return "", fmt.Errorf("encode scalar: %w", err)
	}
	return strings.TrimRight(buf.String(), "\n"), nil
}

// TableRow renders one markdown table row. Cells must already be escaped by
// the caller (EscapeInline / CodeSpanCell); a raw newline in a cell would
// split the row, so it panics rather than emit a broken table.
func TableRow(cells ...string) string {
	for _, c := range cells {
		if strings.ContainsAny(c, "\r\n") {
			panic(fmt.Sprintf("docgen: table cell contains a raw newline: %q", c))
		}
	}
	return "| " + strings.Join(cells, " | ") + " |\n"
}
