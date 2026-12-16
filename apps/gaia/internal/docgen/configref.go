package docgen

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// configFile is the page the config section owns, relative to DocsDir. It is
// served at /reference/config.
const configFile = "content/reference/config.md"

// sensitiveNotice is appended to the description of every sensitive key
// (UI-SPEC copywriting contract, "Sensitive config key").
const sensitiveNotice = "Sensitive — never commit this value; supply it from a secret store or file with 0600 permissions."

// perOSMarker fills the Default cell of a key whose default depends on the
// operating system; the Per-OS defaults section gives the values.
const perOSMarker = "per OS — see below"

// perOSSettings maps each per-OS key to its row in the Per-OS defaults table.
// A key tagged defaults:"per-os" that is missing here fails generation, so a
// new per-OS key cannot be left out of that table.
var perOSSettings = []struct {
	key   string
	label string
	pick  func(config.DefaultPaths) string
}{
	{"daemon.db_file", "Database file", func(p config.DefaultPaths) string { return p.DBFile }},
	{"log.file_path", "Log file", func(p config.DefaultPaths) string { return p.LogFile }},
	{"tls.certs_directory", "Certificates directory", func(p config.DefaultPaths) string { return p.CertsDirectory }},
}

// precedenceText describes each configuration layer; the text is authored
// markdown, written to the page as is. A layer config.Precedence lists that is
// missing here fails generation.
var precedenceText = map[config.PathSource]struct{ name, text string }{
	config.SourceDefault:    {"Default", "the built-in default shown in the Keys tables, including the per-OS locations."},
	config.SourceConfigFile: {"Config file", "the value in the configuration file. A key the file leaves out keeps its default."},
	config.SourceEnv:        {"Environment variable", "a `GAIA_*` environment variable, for the keys that have one (see Environment variables)."},
	config.SourceFlag:       {"Flag", "a command-line flag, for the keys that have one (the Flag column). A flag overrides every other layer."},
}

func init() { Register(configSection{schema: config.Schema}) }

// configInputs is everything the page is rendered from. Render fills it from
// the config package; tests fill it with synthetic data.
type configInputs struct {
	Root       *cobra.Command
	Fields     []config.FieldDoc
	Legacy     []config.LegacyKey
	Env        []config.EnvVar
	Precedence []config.PathSource
}

// configSection renders /reference/config from the config package's schema.
// schema is config.Schema; it is a field so a test can make it fail.
type configSection struct {
	schema func() ([]config.FieldDoc, error)
}

func (configSection) Name() string   { return "config" }
func (configSection) Owns() []string { return []string{configFile} }

func (s configSection) Render(in Inputs) ([]File, error) {
	if in.Root == nil {
		return nil, errors.New("Inputs.Root is required")
	}
	schema := s.schema
	if schema == nil {
		schema = config.Schema
	}
	fields, err := schema()
	if err != nil {
		return nil, fmt.Errorf("config schema: %w", err)
	}
	page, err := renderConfigPage(configInputs{
		Root:       in.Root,
		Fields:     fields,
		Legacy:     config.LegacyKeys(),
		Env:        config.RuntimeEnv,
		Precedence: config.Precedence,
	})
	if err != nil {
		return nil, err
	}
	return []File{{Path: configFile, Content: []byte(page)}}, nil
}

// renderConfigPage renders the configuration reference page. Every value on it
// comes from in; per-OS defaults come from config.DefaultPathsFor with symbolic
// placeholders for the home and application-data directories, so the page is
// the same on every host.
func renderConfigPage(in configInputs) (string, error) {
	if in.Root == nil {
		return "", errors.New("config page: command tree is required")
	}
	if len(in.Fields) == 0 {
		return "", errors.New("config page: the schema has no keys")
	}

	cfgFlag := in.Root.PersistentFlags().Lookup("config")
	if cfgFlag == nil {
		return "", errors.New("config page: the root command has no persistent --config flag")
	}

	rows := make(map[string]string, len(in.Fields))
	for _, f := range in.Fields {
		row, err := configRow(in.Root, f)
		if err != nil {
			return "", err
		}
		rows[f.Key] = row
	}

	fm, err := Frontmatter("Configuration reference",
		"Every key Gaia accepts in its configuration file, with type, default, environment variable, flag and description, plus precedence, per-OS defaults and legacy keys.")
	if err != nil {
		return "", err
	}

	var b strings.Builder
	b.WriteString(fm)
	b.WriteString("\n# Configuration reference\n\n")
	b.WriteString("This page lists every key Gaia accepts in its YAML configuration file, with its type, default, the environment variable and command-line flag that can override it, and what it controls. " +
		"It is generated from the Go configuration types, so it matches the binary. " +
		"The repository ships a starting point, the template file " + CodeSpan("gaia-config.template.yaml") + ".\n\n")

	writeConfigLookup(&b, cfgFlag)
	if err := writePrecedence(&b, in.Precedence); err != nil {
		return "", err
	}
	writeConfigKeys(&b, in.Fields, rows)
	if err := writePerOSDefaults(&b, in.Fields); err != nil {
		return "", err
	}
	if err := writeEnvironment(&b, in); err != nil {
		return "", err
	}
	writeLegacy(&b, in.Legacy)
	return b.String(), nil
}

// symbolic placeholders for the directories a host-independent page cannot
// know; DefaultPathsFor joins them the way the real platform would.
const (
	docHome    = "~"
	docAppData = "%APPDATA%"
)

func writeConfigLookup(b *strings.Builder, cfgFlag *pflag.Flag) {
	flagText := CodeSpan("--" + cfgFlag.Name)
	if cfgFlag.Shorthand != "" {
		flagText += " (" + CodeSpan("-"+cfgFlag.Shorthand) + ")"
	}
	linux := config.DefaultPathsFor("linux", docHome, docAppData)
	darwin := config.DefaultPathsFor("darwin", docHome, docAppData)
	windows := config.DefaultPathsFor("windows", docHome, docAppData)

	b.WriteString("## Where Gaia looks for its config file\n\n")
	b.WriteString("Gaia reads one configuration file. It uses the first of these that applies:\n\n")
	b.WriteString("1. The file named by the " + flagText + " flag, which every command accepts.\n")
	b.WriteString("2. " + CodeSpan("./gaia-config.yaml") + " in the working directory, when that file exists.\n")
	b.WriteString("3. The default location for the operating system, below.\n\n")
	b.WriteString(TableRow("Operating system", "Default config file"))
	b.WriteString(TableRow("---", "---"))
	b.WriteString(TableRow("Linux", CodeSpanCell(linux.ConfigFile)))
	b.WriteString(TableRow("macOS", CodeSpanCell(darwin.ConfigFile)))
	b.WriteString(TableRow("Windows", CodeSpanCell(windows.ConfigFile)))
	b.WriteString("\nIf no file exists at the chosen path, Gaia does not report an error: it continues with the defaults and any environment variables.\n\n")
}

func writePrecedence(b *strings.Builder, order []config.PathSource) error {
	b.WriteString("## Precedence\n\n")
	b.WriteString("Gaia resolves each setting in the order below, lowest to highest. A later layer overrides an earlier one.\n\n")
	for i, src := range order {
		p, ok := precedenceText[src]
		if !ok {
			return fmt.Errorf("config page: precedence source %q has no description in precedenceText", src)
		}
		fmt.Fprintf(b, "%d. **%s**: %s\n", i+1, p.name, p.text)
	}
	b.WriteString("\n")
	return nil
}

// topSegment is the first path segment of a dotted key: "daemon" for
// "daemon.db_file" and "tags" for "tags[].name".
func topSegment(key string) string {
	if i := strings.IndexAny(key, ".["); i >= 0 {
		return key[:i]
	}
	return key
}

func writeConfigKeys(b *strings.Builder, fields []config.FieldDoc, rows map[string]string) {
	const header = "| Key | Type | Default | Env | Flag | Description |\n| --- | --- | --- | --- | --- | --- |\n"

	sections := map[string][]string{}
	var sectionOrder []string
	var top []string
	docs := map[string]config.FieldDoc{}
	for _, f := range fields {
		if f.Key == topSegment(f.Key) && f.Type == "object" {
			docs[f.Key] = f
			sectionOrder = append(sectionOrder, f.Key)
		}
	}
	isSection := map[string]bool{}
	for _, name := range sectionOrder {
		isSection[name] = true
	}
	for _, f := range fields {
		seg := topSegment(f.Key)
		switch {
		case isSection[seg] && f.Key != seg:
			sections[seg] = append(sections[seg], f.Key)
		case !isSection[seg]:
			top = append(top, f.Key)
		}
	}

	b.WriteString("## Keys\n\n")
	b.WriteString("Keys are dotted paths: " + CodeSpan("daemon.listen_addr") + " is the key " + CodeSpan("listen_addr") + " inside the " + CodeSpan("daemon") + " section. A " + CodeSpan("[]") + " in a path stands for one element of a list.\n")
	for _, name := range sectionOrder {
		b.WriteString("\n### " + EscapeInline(name) + "\n\n")
		b.WriteString(EscapeInline(docs[name].Doc) + "\n")
		if len(sections[name]) == 0 {
			continue
		}
		b.WriteString("\n" + header)
		for _, key := range sections[name] {
			b.WriteString(rows[key])
		}
	}
	if len(top) > 0 {
		b.WriteString("\n### Top-level keys\n\n")
		b.WriteString(header)
		for _, key := range top {
			b.WriteString(rows[key])
		}
	}
	b.WriteString("\n")
}

// configRow renders one row of a Keys table.
func configRow(root *cobra.Command, f config.FieldDoc) (string, error) {
	var flagLinks []string
	for _, entry := range f.Flags {
		c, err := resolveConfigFlag(root, f.Key, entry)
		if err != nil {
			return "", err
		}
		flagLinks = append(flagLinks, "["+CodeSpanCell("gaia "+entry)+"]("+cliURL(c)+")")
	}

	def := ""
	switch {
	case f.Sensitive:
		// No default or example value is ever printed for a sensitive key, even
		// when the FieldDoc carries one.
	case f.PerOS:
		def = perOSMarker
	case f.Default != "":
		def = CodeSpanCell(f.Default)
	case f.Type == "string" && !strings.Contains(f.Key, "[]"):
		def = CodeSpanCell(`""`)
	}

	env := ""
	if f.Env != "" {
		env = CodeSpanCell(f.Env)
	}
	return TableRow(CodeSpanCell(f.Key), EscapeInline(f.Type), def, env, strings.Join(flagLinks, ", "), describe(f)), nil
}

// describe is the description cell: the key's doc text, plus the never-commit
// notice for a sensitive key.
func describe(f config.FieldDoc) string {
	text := EscapeInline(f.Doc)
	if f.Sensitive {
		text += " " + EscapeInline(sensitiveNotice)
	}
	return text
}

// resolveConfigFlag checks one flag tag ("<command path after gaia> --<flag>")
// against the live command tree and returns the command it names. Hidden
// commands and flags are rejected: the reference does not document them.
func resolveConfigFlag(root *cobra.Command, key, entry string) (*cobra.Command, error) {
	words := strings.Fields(entry)
	last := ""
	if len(words) > 0 {
		last = words[len(words)-1]
	}
	name, ok := strings.CutPrefix(last, "--")
	if !ok || name == "" || strings.Contains(name, "=") {
		return nil, fmt.Errorf("config key %q: flag entry %q must read \"<command path> --<flag>\"", key, entry)
	}

	c := root
	for _, w := range words[:len(words)-1] {
		var next *cobra.Command
		for _, child := range c.Commands() {
			if child.Name() == w {
				next = child
				break
			}
		}
		switch {
		case next == nil:
			return nil, fmt.Errorf("config key %q: flag entry %q names the command %q, which %q has no subcommand of", key, entry, w, c.CommandPath())
		case next.Hidden:
			return nil, fmt.Errorf("config key %q: flag entry %q names the command %q, which is hidden and not documented", key, entry, next.CommandPath())
		}
		c = next
	}

	f := c.Flags().Lookup(name)
	if f == nil {
		f = c.PersistentFlags().Lookup(name)
	}
	if f == nil {
		f = c.InheritedFlags().Lookup(name)
	}
	switch {
	case f == nil:
		return nil, fmt.Errorf("config key %q: flag entry %q names --%s, which %q does not define", key, entry, name, c.CommandPath())
	case f.Hidden:
		return nil, fmt.Errorf("config key %q: flag entry %q names --%s, which is hidden and not documented", key, entry, name)
	}
	return c, nil
}

func writePerOSDefaults(b *strings.Builder, fields []config.FieldDoc) error {
	present := map[string]bool{}
	for _, f := range fields {
		present[f.Key] = true
	}
	known := map[string]bool{}
	for _, s := range perOSSettings {
		known[s.key] = true
	}
	for _, f := range fields {
		if f.PerOS && !known[f.Key] {
			return fmt.Errorf("config key %q is tagged defaults:\"per-os\" but has no row in perOSSettings", f.Key)
		}
	}

	linux := config.DefaultPathsFor("linux", docHome, docAppData)
	darwin := config.DefaultPathsFor("darwin", docHome, docAppData)
	windows := config.DefaultPathsFor("windows", docHome, docAppData)
	other := config.DefaultPathsFor("other", "", "")

	b.WriteString("## Per-OS defaults\n\n")
	b.WriteString("These keys default to a location that depends on the operating system. " +
		"Paths starting with " + CodeSpan("~") + " are relative to the user's home directory, and " + CodeSpan("%APPDATA%") + " is the Windows application-data directory.\n\n")
	b.WriteString(TableRow("Setting", "Linux", "macOS", "Windows", "Other"))
	b.WriteString(TableRow("---", "---", "---", "---", "---"))
	for _, s := range perOSSettings {
		if !present[s.key] {
			continue
		}
		b.WriteString(TableRow(
			s.label+" ("+CodeSpan(s.key)+")",
			CodeSpanCell(s.pick(linux)), CodeSpanCell(s.pick(darwin)), CodeSpanCell(s.pick(windows)), CodeSpanCell(s.pick(other))))
	}
	b.WriteString(TableRow("Config file",
		CodeSpanCell(linux.ConfigFile), CodeSpanCell(darwin.ConfigFile), CodeSpanCell(windows.ConfigFile),
		"none: use "+CodeSpan("--config")+" or "+CodeSpan("./gaia-config.yaml")))
	b.WriteString("\nThe Other column applies to any operating system that is not Linux, macOS or Windows. " +
		"On macOS, when the home directory cannot be resolved, and on Windows, when " + CodeSpan("%APPDATA%") + " is not set, " +
		"the database, log and certificates locations fall back to the working-directory values in the Other column, " +
		"and the default config file cannot be resolved. " +
		"In that case name a file with " + CodeSpan("--config") + " or keep a " + CodeSpan("gaia-config.yaml") + " in the working directory.\n\n")
	return nil
}

func writeEnvironment(b *strings.Builder, in configInputs) error {
	type envRow struct {
		name, key, doc string
		sensitive      bool
		devOnly        bool
	}
	var rows []envRow
	seen := map[string]bool{}
	add := func(r envRow) error {
		if seen[r.name] {
			return fmt.Errorf("config page: environment variable %s is declared more than once", r.name)
		}
		seen[r.name] = true
		rows = append(rows, r)
		return nil
	}
	for _, f := range in.Fields {
		if f.Env == "" {
			continue
		}
		if err := add(envRow{name: f.Env, key: f.Key, doc: f.Doc, sensitive: f.Sensitive}); err != nil {
			return err
		}
	}
	for _, e := range in.Env {
		if err := add(envRow{name: e.Name, doc: e.Doc, devOnly: e.DevOnly}); err != nil {
			return err
		}
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].name < rows[j].name })

	b.WriteString("## Environment variables\n\n")
	b.WriteString("Every " + CodeSpan("GAIA_*") + " variable the binary reads. A variable that overrides a configuration key beats the config file; a flag for the same key beats the variable.\n\n")
	b.WriteString(TableRow("Variable", "Config key", "Description"))
	b.WriteString(TableRow("---", "---", "---"))
	var devOnly []string
	for _, r := range rows {
		key := "none (read directly by the CLI)"
		if r.key != "" {
			key = CodeSpanCell(r.key)
		}
		desc := EscapeInline(r.doc)
		if r.sensitive {
			desc += " " + EscapeInline(sensitiveNotice)
		}
		b.WriteString(TableRow(CodeSpanCell(r.name), key, desc))
		if r.devOnly {
			devOnly = append(devOnly, CodeSpan(r.name))
		}
	}
	b.WriteString("\n")
	if len(devOnly) > 0 {
		b.WriteString(devOnlyMarker(devOnlyEnvSentence(devOnly)) + "\n")
	}
	return nil
}

// devOnlyEnvSentence is the sentence of the dev-only marker for the named
// variables (already code spans, in name order).
func devOnlyEnvSentence(names []string) string {
	const mode = " honoured only with `--unsafe` or by `gaia dev`; do not use "
	if len(names) == 1 {
		return "The variable " + names[0] + " is" + mode + "it against a production daemon."
	}
	list := strings.Join(names[:len(names)-1], ", ") + " and " + names[len(names)-1]
	return "The variables " + list + " are" + mode + "them against a production daemon."
}

func writeLegacy(b *strings.Builder, legacy []config.LegacyKey) {
	b.WriteString("## Legacy keys\n\n")
	b.WriteString("Gaia still reads the older flat configuration format. Each legacy key maps to the current key shown.\n\n")
	b.WriteString(TableRow("Legacy key", "Current key", "Note"))
	b.WriteString(TableRow("---", "---", "---"))
	for _, l := range legacy {
		current := "none"
		if l.Current != "" {
			current = CodeSpanCell(l.Current)
		}
		b.WriteString(TableRow(CodeSpanCell(l.Legacy), current, EscapeInline(l.Note)))
	}
}
