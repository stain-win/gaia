package docgen

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	// clientsDir is the directory the clients section owns, relative to
	// DocsDir. Pages are served at /reference/clients/<slug>.
	clientsDir = "content/reference/clients"
	// clientsProseDir holds the hand-written prose, one <slug>.md a language.
	clientsProseDir = "data/clients"
)

// clientLanguage is one client library with a page.
type clientLanguage struct {
	Slug  string // page address and prose file name
	Title string // name in the navigation
	Dir   string // folder below LibsDir that holds api.json
	Fence string // info string of the signature blocks
}

// liveClientLanguages is what the site documents, in navigation order.
var liveClientLanguages = []clientLanguage{
	{Slug: "go", Title: "Go", Dir: "go", Fence: "go"},
	{Slug: "rust", Title: "Rust", Dir: "rust", Fence: "rust"},
	{Slug: "javascript", Title: "JavaScript", Dir: "js", Fence: "ts"},
}

func init() { Register(clientsSection{languages: liveClientLanguages}) }

// clientSymbol is one public item of a library, as its api.json records it.
type clientSymbol struct {
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	Parent    string `json:"parent"`
	Signature string `json:"signature"`
	Doc       string `json:"doc"`
}

// key names a symbol on its page and in the prose file.
func (s clientSymbol) key() string {
	if s.Parent == "" {
		return s.Name
	}
	return s.Parent + "." + s.Name
}

// clientSnapshot is a library's api.json. The library's own test writes it and
// fails when it differs from the sources.
type clientSnapshot struct {
	Library string         `json:"library"`
	Package string         `json:"package"`
	Symbols []clientSymbol `json:"symbols"`
}

// clientProse is the hand-written part of a page.
type clientProse struct {
	intro, install, connect, errors string
	symbols                         map[string]string // by symbol key
}

// clientsSection renders one page per client library plus an index, from each
// library's api.json and prose file (D-03).
type clientsSection struct{ languages []clientLanguage }

func (clientsSection) Name() string   { return "clients" }
func (clientsSection) Owns() []string { return []string{clientsDir} }

func (s clientsSection) Render(in Inputs) ([]File, error) {
	if in.LibsDir == "" {
		return nil, errors.New("Inputs.LibsDir is required")
	}
	var files []File
	var meta, rows strings.Builder
	meta.WriteString("export default {\n  index: 'Overview'")
	for _, l := range s.languages {
		snapshot, err := loadClientSnapshot(filepath.Join(in.LibsDir, l.Dir, "api.json"))
		if err != nil {
			return nil, err
		}
		prose, err := loadClientProse(filepath.Join(in.DocsDir, filepath.FromSlash(clientsProseDir), l.Slug+".md"), snapshot)
		if err != nil {
			return nil, err
		}
		page, err := renderClientPage(l, snapshot, prose)
		if err != nil {
			return nil, err
		}
		files = append(files, File{Path: clientsDir + "/" + l.Slug + ".md", Content: []byte(page)})
		fmt.Fprintf(&meta, ",\n  %s: '%s'", l.Slug, l.Title)
		rows.WriteString(clientIndexRow(l, prose))
	}
	meta.WriteString("\n}\n")

	index, err := Frontmatter("Client libraries", "The Gaia client libraries, with the install command and the integration guide of each.")
	if err != nil {
		return nil, err
	}
	index += "\n# Client libraries\n\n" +
		"Each library reads secrets from the Gaia daemon over mTLS with a client certificate.\n\n" +
		"| Library | Install | Guide |\n| --- | --- | --- |\n" + rows.String()

	return append(files,
		File{Path: clientsDir + "/_meta.js", Content: []byte(meta.String())},
		File{Path: clientsDir + "/index.md", Content: []byte(index)},
	), nil
}

func loadClientSnapshot(path string) (clientSnapshot, error) {
	var snapshot clientSnapshot
	data, err := os.ReadFile(path)
	if err != nil {
		return snapshot, fmt.Errorf("read the API snapshot: %w", err)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&snapshot); err != nil {
		return snapshot, fmt.Errorf("parse %s: %w", path, err)
	}
	seen := map[string]bool{}
	for _, symbol := range snapshot.Symbols {
		key := symbol.key()
		if symbol.Name == "" || symbol.Signature == "" {
			return snapshot, fmt.Errorf("%s: the symbol %q lacks a name or a signature", path, key)
		}
		if seen[key] {
			return snapshot, fmt.Errorf("%s: the symbol %q is listed twice", path, key)
		}
		seen[key] = true
	}
	return snapshot, nil
}

// proseHeading matches a markdown heading line.
var proseHeading = regexp.MustCompile(`^ {0,3}(#{1,6})(?:\s+(.*?))?\s*$`)

// proseFence matches the line that opens or closes a fenced code block.
var proseFence = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")

// loadClientProse reads a prose file. The text before the first "## " heading
// is the introduction. The headings are Install, Connect, Errors and, in code
// ticks, the key of a symbol in the snapshot.
func loadClientProse(path string, snapshot clientSnapshot) (clientProse, error) {
	prose := clientProse{symbols: map[string]string{}}
	data, err := os.ReadFile(path)
	if err != nil {
		return prose, fmt.Errorf("read the prose file: %w", err)
	}
	known := map[string]bool{}
	for _, symbol := range snapshot.Symbols {
		known[symbol.key()] = true
	}

	var section, fence string
	var text []string
	seen := map[string]bool{}
	store := func() {
		body := strings.Trim(strings.Join(text, "\n"), "\n")
		text = nil
		switch section {
		case "":
			prose.intro = body
		case "Install":
			prose.install = body
		case "Connect":
			prose.connect = body
		case "Errors":
			prose.errors = body
		default:
			prose.symbols[strings.Trim(section, "`")] = body
		}
	}
	for number, line := range strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n") {
		fail := func(format string, args ...any) (clientProse, error) {
			return prose, fmt.Errorf("%s:%d: "+format, append([]any{path, number + 1}, args...)...)
		}
		if m := proseFence.FindStringSubmatch(line); m != nil {
			switch {
			case fence == "":
				fence = m[1]
			case strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "":
				fence = ""
			}
		} else if m := proseHeading.FindStringSubmatch(line); m != nil && fence == "" {
			level, title := len(m[1]), m[2]
			key, isSymbol := strings.CutPrefix(section, "`")
			switch {
			case level == 1:
				return fail("a level 1 heading: the generator writes the page title")
			case level > 2 && isSymbol:
				return fail("a heading below %s would read as a symbol of the page", strings.TrimSuffix(key, "`"))
			case level == 2:
				store()
				name, ticked := strings.CutPrefix(title, "`")
				name, closed := strings.CutSuffix(name, "`")
				switch {
				case ticked && closed:
					if !known[name] {
						return fail("%s names no symbol of the library", name)
					}
				case title != "Install" && title != "Connect" && title != "Errors":
					return fail("unknown section %q", title)
				}
				if seen[title] {
					return fail("the section %s is there twice", title)
				}
				seen[title], section = true, title
				continue
			}
		}
		text = append(text, line)
	}
	if fence != "" {
		return prose, fmt.Errorf("%s: a code fence is not closed", path)
	}
	store()
	return prose, nil
}

func renderClientPage(l clientLanguage, snapshot clientSnapshot, prose clientProse) (string, error) {
	title := l.Title + " client"
	page, err := Frontmatter(title, "Install the Gaia client library for "+l.Title+" and look up its types, functions and methods.")
	if err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString(page)
	add := func(blocks ...string) {
		for _, block := range blocks {
			if block != "" {
				b.WriteString("\n" + strings.TrimRight(block, "\n") + "\n")
			}
		}
	}
	section := func(heading, body string) {
		if body != "" {
			add("## "+heading, body)
		}
	}

	add("# "+EscapeInline(title), prose.intro)
	section("Install", prose.install)
	section("Connect", prose.connect)
	if len(snapshot.Symbols) > 0 {
		table := "| Symbol | Summary |\n| --- | --- |\n"
		for _, s := range snapshot.Symbols {
			table += "| " + CodeSpanCell(s.key()) + " | " + cellText(s.Doc) + " |\n"
		}
		add("## Types and methods", table)
		for _, s := range snapshot.Symbols {
			add("### "+EscapeInline(s.key()), FencedBlock(l.Fence, s.Signature), blockText(s.Doc), prose.symbols[s.key()])
		}
	}
	add("## Errors", "For the messages and their fixes, see [Error messages](/troubleshooting/errors).", prose.errors)
	return b.String(), nil
}

// guideLink matches the link to an integration guide.
var guideLink = regexp.MustCompile(`\]\((/integrations/[A-Za-z0-9._/-]+)\)`)

// installCommand is the line of the first code block of the Install section,
// or nothing when that block does not hold exactly one.
func installCommand(install string) string {
	var lines []string
	in := false
	for _, line := range strings.Split(install, "\n") {
		if proseFence.MatchString(line) {
			if in {
				break
			}
			in = true
			continue
		}
		if in {
			lines = append(lines, strings.TrimSpace(line))
		}
	}
	if len(lines) != 1 {
		return ""
	}
	return lines[0]
}

// clientIndexRow is one language's row of the index table.
func clientIndexRow(l clientLanguage, prose clientProse) string {
	var command, guide string
	if c := installCommand(prose.install); c != "" {
		command = CodeSpanCell(c)
	}
	if m := guideLink.FindStringSubmatch(prose.connect); m != nil {
		guide = "[" + l.Title + " guide](" + m[1] + ")"
	}
	return "| [" + l.Title + "](/reference/clients/" + l.Slug + ") | " + command + " | " + guide + " |\n"
}
