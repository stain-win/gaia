package docgen

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"gopkg.in/yaml.v3"

	"github.com/stain-win/gaia/apps/gaia/internal/docmeta"
)

// cliDir is the directory the cli section owns, relative to DocsDir. Pages
// are served at /reference/cli/<slug> (D-05/D-06).
const cliDir = "content/reference/cli"

func init() { Register(cliSection{}) }

// cliSection renders one markdown page per non-hidden Cobra command.
type cliSection struct{}

func (cliSection) Name() string   { return "cli" }
func (cliSection) Owns() []string { return []string{cliDir} }

func (cliSection) Render(in Inputs) ([]File, error) {
	if in.Root == nil {
		return nil, errors.New("Inputs.Root is required")
	}
	prepareTree(in.Root)

	if err := validateFlagMentions(in.Root); err != nil {
		return nil, err
	}
	since, err := loadSince(in.DocsDir, in.Root)
	if err != nil {
		return nil, err
	}

	var files []File
	bySlug := map[string]string{} // slug -> command path
	var walk func(c *cobra.Command) error
	walk = func(c *cobra.Command) error {
		slug := cliSlug(c)
		if prev, dup := bySlug[slug]; dup {
			return fmt.Errorf("commands %q and %q both map to page slug %q", prev, c.CommandPath(), slug)
		}
		bySlug[slug] = c.CommandPath()

		page, err := renderCLIPage(c, since[c.CommandPath()])
		if err != nil {
			return fmt.Errorf("command %q: %w", c.CommandPath(), err)
		}
		files = append(files, File{Path: cliDir + "/" + slug + ".md", Content: []byte(page)})

		for _, child := range cliChildren(c) {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	if err := walk(in.Root); err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

// prepareTree puts every command into the state Cobra itself reaches before it
// prints help: parent persistent flags merged in and the default --help flag
// added. Cobra's UseLine and flag sets are lazily computed and cache that
// work on the command, so without this step the rendered usage line (the
// "[flags]" suffix) would depend on whether anything had already inspected the
// command, and a second Generate over the same tree would differ from the
// first. Both calls are idempotent.
func prepareTree(c *cobra.Command) {
	c.InitDefaultHelpFlag()
	for _, child := range c.Commands() {
		prepareTree(child)
	}
}

// cliSlug is CommandPath() minus the leading root word, joined with "-". The
// root command is "index".
func cliSlug(c *cobra.Command) string {
	words := strings.Fields(c.CommandPath())
	if len(words) <= 1 {
		return "index"
	}
	return strings.Join(words[1:], "-")
}

// cliURL is the served URL of a command's page (no trailing slash, no
// extension). The root command is the section index, /reference/cli.
func cliURL(c *cobra.Command) string {
	slug := cliSlug(c)
	if slug == "index" {
		return "/reference/cli"
	}
	return "/reference/cli/" + slug
}

// cliChildren returns the documented children of c sorted by name. Hidden
// commands are skipped, as are Cobra's auto-added help and completion (which
// only exist after Execute, but are excluded so the output cannot depend on
// whether the tree was ever executed).
func cliChildren(c *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, child := range c.Commands() {
		if child.Hidden || child.Name() == "help" || child.Name() == "completion" {
			continue
		}
		out = append(out, child)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

// cliFlags returns the command's own documented flags sorted by name: local
// non-persistent flags plus the command's own persistent flags. Hidden flags
// and the auto-added --help are skipped so output does not depend on whether
// Cobra has initialised its default help flag.
func cliFlags(c *cobra.Command) []*pflag.Flag {
	byName := map[string]*pflag.Flag{}
	add := func(f *pflag.Flag) {
		if f.Hidden || f.Name == "help" {
			return
		}
		byName[f.Name] = f
	}
	c.LocalNonPersistentFlags().VisitAll(add)
	c.PersistentFlags().VisitAll(add)

	names := make([]string, 0, len(byName))
	for name := range byName {
		names = append(names, name)
	}
	sort.Strings(names)
	out := make([]*pflag.Flag, 0, len(names))
	for _, name := range names {
		out = append(out, byName[name])
	}
	return out
}

// cliInheritedFlags returns the documented flags c inherits from its ancestors'
// persistent flag sets, sorted by name. Hidden flags and the auto-added --help
// are skipped, as in cliFlags.
func cliInheritedFlags(c *cobra.Command) []*pflag.Flag {
	var out []*pflag.Flag
	c.InheritedFlags().VisitAll(func(f *pflag.Flag) {
		if !f.Hidden && f.Name != "help" {
			out = append(out, f)
		}
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// writeFlagTable writes a heading and the Flag/Default/Description table for
// flags. It writes nothing when flags is empty: a heading with no rows is never
// rendered.
func writeFlagTable(b *strings.Builder, heading string, flags []*pflag.Flag) {
	if len(flags) == 0 {
		return
	}
	b.WriteString("\n## " + heading + "\n\n")
	b.WriteString(TableRow("Flag", "Default", "Description"))
	b.WriteString(TableRow("---", "---", "---"))
	for _, f := range flags {
		name := CodeSpanCell("--" + f.Name)
		if f.Shorthand != "" {
			name += ", " + CodeSpanCell("-"+f.Shorthand)
		}
		def := ""
		if f.DefValue != "" {
			def = CodeSpanCell(f.DefValue)
		}
		b.WriteString(TableRow(name, def, EscapeInline(f.Usage)))
	}
}

// sinceLine is the paragraph that states when a command first shipped: the
// release tag, or for the literal "unreleased" a sentence that tells a reader
// with an older binary why the command may be missing. The tag has been
// checked against sinceTagPattern, so it needs no escaping.
func sinceLine(since string) string {
	if since == sinceUnreleased {
		return "Not yet in a tagged release \u2014 if `gaia --help` does not list this command, your installed binary predates it; compare with `gaia version`."
	}
	return "Available since: " + since
}

func renderCLIPage(c *cobra.Command, since string) (string, error) {
	title := c.CommandPath()
	fm, err := Frontmatter(title, c.Short)
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(fm)
	b.WriteString("\n# " + EscapeInline(title) + "\n\n")
	b.WriteString(EscapeInline(c.Short) + "\n\n")
	b.WriteString(sinceLine(since) + "\n\n")

	if sentence := devOnlySentence(c); sentence != "" {
		b.WriteString(devOnlyMarker(sentence) + "\n")
	}

	b.WriteString("## Usage\n\n")
	b.WriteString(CodeSpan(c.UseLine()) + "\n")

	writeFlagTable(&b, "Flags", cliFlags(c))
	writeFlagTable(&b, "Inherited flags", cliInheritedFlags(c))

	if kids := cliChildren(c); len(kids) > 0 {
		b.WriteString("\n## Subcommands\n\n")
		for _, k := range kids {
			b.WriteString("- [" + CodeSpan(k.CommandPath()) + "](" + cliURL(k) + ")")
			if k.Short != "" {
				b.WriteString(": " + EscapeInline(k.Short))
			}
			b.WriteString("\n")
		}
	}

	if strings.TrimSpace(c.Long) != "" {
		b.WriteString("\n## Details\n\n")
		b.WriteString(FencedBlock("text", c.Long))
	}
	return b.String(), nil
}

// sinceUnreleased is the since value for a command that is in no tagged
// release yet.
const sinceUnreleased = "unreleased"

// sinceTagPattern is what a since value must match besides sinceUnreleased: a
// release tag such as v0.0.1-rc.7.
var sinceTagPattern = regexp.MustCompile(`^v\d+\.\d+\.\d+(-[0-9A-Za-z.]+)?$`)

// sinceFile is the since table, relative to Inputs.DocsDir.
const sinceFile = "data/since.yaml"

// loadSince reads the since table (D-17) and checks it against the documented
// commands under root: every command has exactly one entry, every entry names a
// command that has a page, and every value is a release tag or "unreleased".
// Each failure names the key. Errors are reported in sorted order so the
// message does not depend on map iteration.
func loadSince(docsDir string, root *cobra.Command) (map[string]string, error) {
	raw, err := os.ReadFile(filepath.Join(docsDir, filepath.FromSlash(sinceFile)))
	if err != nil {
		return nil, fmt.Errorf("read since table %s: %w", sinceFile, err)
	}
	var table map[string]string
	if err := yaml.Unmarshal(raw, &table); err != nil {
		return nil, fmt.Errorf("parse since table %s: %w", sinceFile, err)
	}

	paths := map[string]bool{}
	var collect func(c *cobra.Command)
	collect = func(c *cobra.Command) {
		paths[c.CommandPath()] = true
		for _, child := range cliChildren(c) {
			collect(child)
		}
	}
	collect(root)

	keys := make([]string, 0, len(table))
	for k := range table {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if !paths[k] {
			return nil, fmt.Errorf("since table %s: entry %q names a command that is not in the command tree", sinceFile, k)
		}
		if v := table[k]; v != sinceUnreleased && !sinceTagPattern.MatchString(v) {
			return nil, fmt.Errorf("since table %s: entry %q has value %q, which is neither a release tag like v0.0.1-rc.7 nor %q", sinceFile, k, v, sinceUnreleased)
		}
	}
	missing := make([]string, 0)
	for p := range paths {
		if _, ok := table[p]; !ok {
			missing = append(missing, p)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		return nil, fmt.Errorf("since table %s: command %q has no entry", sinceFile, missing[0])
	}
	return table, nil
}

// validateFlagMentions fails when any Short, Long or flag usage text in the
// tree mentions a --flag that no command defines (T-02-12): published
// reference must not cite flags the binary lacks. Mentions are found only by
// docmeta.FlagMentions, the function the cmd test also uses, so the two checks
// apply one rule. There is no allow-list.
func validateFlagMentions(root *cobra.Command) error {
	known := map[string]bool{"help": true}
	var collect func(c *cobra.Command)
	collect = func(c *cobra.Command) {
		add := func(f *pflag.Flag) { known[f.Name] = true }
		c.Flags().VisitAll(add)
		c.PersistentFlags().VisitAll(add)
		for _, child := range c.Commands() {
			collect(child)
		}
	}
	collect(root)

	check := func(c *cobra.Command, field, text string) error {
		for _, name := range docmeta.FlagMentions(text) {
			if !known[name] {
				return fmt.Errorf("command %q: %s mentions --%s, which no command defines", c.CommandPath(), field, name)
			}
		}
		return nil
	}
	var walk func(c *cobra.Command) error
	walk = func(c *cobra.Command) error {
		if err := check(c, "Short", c.Short); err != nil {
			return err
		}
		if err := check(c, "Long", c.Long); err != nil {
			return err
		}
		var ferr error
		visit := func(f *pflag.Flag) {
			if ferr == nil {
				ferr = check(c, "usage of flag --"+f.Name, f.Usage)
			}
		}
		c.Flags().VisitAll(visit)
		c.PersistentFlags().VisitAll(visit)
		if ferr != nil {
			return ferr
		}
		children := append([]*cobra.Command(nil), c.Commands()...)
		sort.Slice(children, func(i, j int) bool { return children[i].Name() < children[j].Name() })
		for _, child := range children {
			if err := walk(child); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(root)
}

// devOnlyAlertOpener is the GitHub-alert opener of the dev-only marker
// (UI-SPEC Plan Reconciliation R3): the docs theme renders a blockquote that
// opens with it as a yellow warning callout. The R3 fallback to a plain
// blockquote is this line set to "" together with wantDevOnlyForm set to
// "plain" in cli_test.go; both edits are visible in review. The .md siblings
// never carry the opener (build-agent-surface.mjs drops it).
const devOnlyAlertOpener = "[!WARNING]"

// devOnlyMarkerLead is the fixed bold text every marker starts with.
const devOnlyMarkerLead = "**Local development only — not for production.**"

// devOnlyMarker is the one producer of the dev-only marker block for a
// sentence naming the annotated surface. Plan 14 reuses it for dev-only
// environment variables.
func devOnlyMarker(sentence string) string {
	return renderDevOnlyMarker(devOnlyAlertOpener, sentence)
}

// renderDevOnlyMarker returns the marker blockquote. With a non-empty opener
// it is the alert form: the opener line, a bare ">" line (the theme matches
// only a paragraph that is exactly the opener), then the marker line. With an
// empty opener it is only the marker line. Line breaks in sentence collapse to
// spaces so every line stays inside the blockquote. The opener is written
// literally, never through EscapeInline.
func renderDevOnlyMarker(opener, sentence string) string {
	sentence = strings.NewReplacer("\r\n", " ", "\r", " ", "\n", " ").Replace(sentence)
	var b strings.Builder
	if opener != "" {
		b.WriteString("> " + opener + "\n>\n")
	}
	b.WriteString("> " + devOnlyMarkerLead + " " + sentence + "\n")
	return b.String()
}

// isDevOnlyFlag reports whether f carries the dev-only annotation.
func isDevOnlyFlag(f *pflag.Flag) bool {
	v := f.Annotations[docmeta.AnnotationDevOnly]
	return len(v) == 1 && v[0] == "true"
}

// devOnlySentence returns the sentence for c's marker, or "" when neither c
// nor one of its documented flags is dev-only. A dev-only command is named
// whole; otherwise the dev-only flags are named as code spans in name order.
func devOnlySentence(c *cobra.Command) string {
	const tail = " for unsafe local development mode only; do not use "
	if c.Annotations[docmeta.AnnotationDevOnly] == "true" {
		return CodeSpan(c.CommandPath()) + " is" + tail + "it against a production daemon."
	}
	var names []string
	for _, f := range cliFlags(c) {
		if isDevOnlyFlag(f) {
			names = append(names, CodeSpan("--"+f.Name))
		}
	}
	switch len(names) {
	case 0:
		return ""
	case 1:
		return "The flag " + names[0] + " is" + tail + "it against a production daemon."
	default:
		list := strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
		return "The flags " + list + " are" + tail + "them against a production daemon."
	}
}
