package docgen

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/stain-win/gaia/apps/gaia/cmd"
	"github.com/stain-win/gaia/apps/gaia/config"
)

// configGolden is the golden page for the synthetic input below; -update
// rewrites it (go test ./internal/docgen -run TestConfigGolden -update).
const configGolden = "testdata/config/config.golden.md"

// sensitiveNoticeText is the UI-SPEC copy for a sensitive key, pinned here as a
// literal so changing the renderer's constant alone fails the test.
const sensitiveNoticeText = "Sensitive — never commit this value; supply it from a secret store or file with 0600 permissions."

// configTestTree is a small command tree for the flag-validation cases: start
// and init carry the flags the synthetic fields name, plus a hidden flag and a
// hidden command that must not be accepted.
func configTestTree() *cobra.Command {
	root := &cobra.Command{Use: "gaia", Short: "Synthetic root", Run: noRun}
	root.PersistentFlags().StringP("config", "c", "", "config file path")

	start := &cobra.Command{Use: "start", Short: "Start", Run: noRun}
	start.Flags().String("port", "", "bind address")
	start.Flags().String("db-file", "", "database file")
	start.Flags().String("hidden-flag", "", "hidden")
	_ = start.Flags().MarkHidden("hidden-flag")

	init := &cobra.Command{Use: "init", Short: "Init", Run: noRun}
	init.Flags().String("db-file", "", "database file")

	secret := &cobra.Command{Use: "secret", Short: "Secret", Hidden: true, Run: noRun}
	secret.Flags().String("x", "", "x")

	root.AddCommand(start, init, secret)
	return root
}

// configTestFields is the synthetic schema: a sensitive field whose Default is
// set (the renderer must ignore it), a per-OS field, fields with an env and
// two flags, a string whose default is the empty string, a list element, and
// text containing <, |, backticks and braces.
func configTestFields() []config.FieldDoc {
	return []config.FieldDoc{
		{Key: "audit", GoType: "config.AuditConfig", Type: "object", Doc: "Where audit events go."},
		{Key: "audit.backends", GoType: "[]config.AuditBackend", Type: "list of objects", Doc: "One entry per audit backend."},
		{Key: "audit.backends[].options.headers", GoType: "map[string]string", Type: "object", Doc: "HTTP headers sent to the webhook, such as an Authorization header.", Sensitive: true},
		{Key: "audit.backends[].type", GoType: "string", Type: "string", Doc: "Backend type: file, internal or webhook."},
		{Key: "audit.hmac_key", GoType: "string", Type: "string", Default: "TOPSECRET-VALUE", Doc: "Secret key for audit hashes; see `docs` for <details> | more.", Sensitive: true},
		{Key: "daemon", GoType: "config.DaemonConfig", Type: "object", Doc: "Settings for the daemon process."},
		{Key: "daemon.db_file", GoType: "string", Type: "string", Doc: "Path of the database {file}.", Env: "GAIA_DB_FILE", Flags: []string{"start --db-file", "init --db-file"}, PerOS: true},
		{Key: "daemon.listen_addr", GoType: "string", Type: "string", Default: "0.0.0.0:50051", Doc: "Address the daemon binds.", Env: "GAIA_LISTEN_ADDR", Flags: []string{"start --port"}},
		{Key: "daemon.name", GoType: "string", Type: "string", Doc: "A name; empty by default."},
		{Key: "daemon.timeout", GoType: "time.Duration", Type: "duration", Default: "10s", Doc: "Operation timeout.", Env: "GAIA_DAEMON_TIMEOUT"},
		{Key: "gaia_client_cert_file", GoType: "string", Type: "string", Default: "client.crt", Doc: "Client certificate."},
		{Key: "tags", GoType: "[]string", Type: "list of strings", Default: `["a", "b"]`, Doc: "A list."},
	}
}

func configTestInputs() configInputs {
	return configInputs{
		Root:   configTestTree(),
		Fields: configTestFields(),
		Legacy: []config.LegacyKey{
			{Legacy: "grpc_port", Current: "daemon.listen_addr", Note: "Becomes 0.0.0.0:<port>."},
			{Legacy: "grpc_server_name", Current: "", Note: "Accepted but ignored."},
		},
		Env: []config.EnvVar{
			{Name: "GAIA_PASSPHRASE", Doc: "The passphrase, inline.", DevOnly: true},
			{Name: "GAIA_PASSPHRASE_FILE", Doc: "Path to a passphrase file."},
		},
		Precedence: config.Precedence,
	}
}

func mustRenderConfig(t *testing.T, in configInputs) string {
	t.Helper()
	page, err := renderConfigPage(in)
	if err != nil {
		t.Fatalf("renderConfigPage: %v", err)
	}
	return page
}

func TestConfigGolden(t *testing.T) {
	got := mustRenderConfig(t, configTestInputs())
	if *update {
		if err := os.MkdirAll(filepath.Dir(configGolden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(configGolden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(configGolden)
	if err != nil {
		t.Fatalf("read golden (run with -update to create it): %v", err)
	}
	if got != string(want) {
		t.Errorf("page differs from %s:\n--- got ---\n%s\n--- want ---\n%s", configGolden, got, want)
	}
}

// TestConfigPageStructure pins the fixed parts of the page against literals, so
// the golden file is not the only statement of what the page says.
func TestConfigPageStructure(t *testing.T) {
	page := mustRenderConfig(t, configTestInputs())
	lines := strings.Split(page, "\n")

	if !strings.HasPrefix(page, "---\ntitle: \"Configuration reference\"\ndescription: \"") {
		t.Errorf("page does not open with the expected frontmatter:\n%s", firstLines(page, 5))
	}

	var headings []string
	for _, l := range lines {
		if strings.HasPrefix(l, "# ") || strings.HasPrefix(l, "## ") || strings.HasPrefix(l, "### ") {
			headings = append(headings, l)
		}
	}
	want := []string{
		"# Configuration reference",
		"## Where Gaia looks for its config file",
		"## Precedence",
		"## Keys",
		"### audit",
		"### daemon",
		"### Top-level keys",
		"## Per-OS defaults",
		"## Environment variables",
		"## Legacy keys",
	}
	if strings.Join(headings, "\n") != strings.Join(want, "\n") {
		t.Errorf("headings =\n%s\nwant\n%s", strings.Join(headings, "\n"), strings.Join(want, "\n"))
	}

	for _, line := range []string{
		"| Key | Type | Default | Env | Flag | Description |",
		"| Setting | Linux | macOS | Windows | Other |",
		"| Legacy key | Current key | Note |",
	} {
		if !strings.Contains(page, line+"\n") {
			t.Errorf("page lacks the table header %q", line)
		}
	}

	if !strings.Contains(page, "`gaia-config.template.yaml`") {
		t.Error("intro does not name the template file")
	}
	for _, flag := range []string{"`--config`", "`-c`", "`./gaia-config.yaml`"} {
		if !strings.Contains(page, flag) {
			t.Errorf("config file lookup section lacks %s", flag)
		}
	}
}

func TestConfigPrecedenceOrder(t *testing.T) {
	page := mustRenderConfig(t, configTestInputs())
	section := sectionBody(page, "## Precedence")
	if section == "" {
		t.Fatal("no Precedence section")
	}
	var items []string
	for _, l := range strings.Split(section, "\n") {
		if m := regexp.MustCompile(`^(\d+)\. \*\*([^*]+)\*\*`).FindStringSubmatch(l); m != nil {
			items = append(items, m[1]+":"+m[2])
		}
	}
	want := "1:Default,2:Config file,3:Environment variable,4:Flag"
	if got := strings.Join(items, ","); got != want {
		t.Errorf("precedence items = %q, want %q", got, want)
	}
}

func TestConfigPrecedenceUnknownSource(t *testing.T) {
	in := configTestInputs()
	in.Precedence = []config.PathSource{config.SourceDefault, "mystery"}
	if _, err := renderConfigPage(in); err == nil || !strings.Contains(err.Error(), "mystery") {
		t.Errorf("error = %v, want one naming the unknown source", err)
	}
}

func TestConfigHostIndependence(t *testing.T) {
	page := mustRenderConfig(t, configTestInputs())
	for _, want := range []string{
		"`~/Library/Application Support/Gaia/gaia.db`",
		"`%APPDATA%\\Gaia\\gaia.db`",
		"`/var/lib/gaia/gaia.db`",
		"`%APPDATA%\\Gaia\\gaia-config.yaml`",
		"`~/Library/Application Support/Gaia/gaia-config.yaml`",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks %s", want)
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && home != "/" && strings.Contains(page, home) {
		t.Errorf("page contains the host home directory %q", home)
	}
	if appData := os.Getenv("APPDATA"); appData != "" && strings.Contains(page, appData) {
		t.Errorf("page contains the host APPDATA %q", appData)
	}
}

// TestConfigSensitive proves a sensitive field's row shows neither a default
// nor any value, and carries the never-commit notice, even when the input
// FieldDoc has a Default.
func TestConfigSensitive(t *testing.T) {
	page := mustRenderConfig(t, configTestInputs())
	if strings.Contains(page, "TOPSECRET-VALUE") {
		t.Fatal("a sensitive field's Default reached the page")
	}
	rows := 0
	for _, l := range strings.Split(page, "\n") {
		if !strings.HasPrefix(l, "| `audit.hmac_key` ") && !strings.HasPrefix(l, "| `audit.backends[].options.headers` ") {
			continue
		}
		rows++
		cells := strings.Split(strings.Trim(l, "| "), " | ")
		if len(cells) != 6 {
			t.Fatalf("row %q has %d cells, want 6", l, len(cells))
		}
		if cells[2] != "" {
			t.Errorf("sensitive row shows a default %q", cells[2])
		}
		if !strings.HasSuffix(cells[5], sensitiveNoticeText) {
			t.Errorf("sensitive row description %q does not end with the notice", cells[5])
		}
	}
	if rows != 2 {
		t.Errorf("found %d sensitive rows, want 2", rows)
	}
	if n := strings.Count(page, "never commit this value"); n != 2 {
		t.Errorf("notice appears %d times, want 2 (one per sensitive row)", n)
	}
}

// TestConfigDevOnlyMarker pins the dev-only environment variable marker: one
// standalone blockquote, produced by the shared helper, with a blank line on
// each side, placed after the variable listing.
func TestConfigDevOnlyMarker(t *testing.T) {
	page := mustRenderConfig(t, configTestInputs())

	sentence := "The variable `GAIA_PASSPHRASE` is honoured only with `--unsafe` or by `gaia dev`; do not use it against a production daemon."
	block := "\n" + devOnlyMarker(sentence) + "\n"
	if n := strings.Count(page, block); n != 1 {
		t.Fatalf("page carries the dev-only block %d times, want 1; block:\n%s", n, block)
	}
	if n := strings.Count(page, devOnlyMarkerLead); n != 1 {
		t.Errorf("marker lead appears %d times, want 1", n)
	}

	// sectionBody drops the blank line that ends the section; restore it.
	env := sectionBody(page, "## Environment variables") + "\n"
	if !strings.Contains(env, block) {
		t.Error("the marker is not inside the Environment variables section")
	}
	if i, j := strings.Index(env, "| `GAIA_PASSPHRASE_FILE` "), strings.Index(env, block); i < 0 || j < i {
		t.Error("the marker does not follow the variable listing")
	}
	for _, l := range strings.Split(page, "\n") {
		if strings.HasPrefix(l, "|") && strings.Contains(l, devOnlyMarkerLead) {
			t.Errorf("marker inside a table row: %q", l)
		}
	}

	t.Run("none when no variable is dev-only", func(t *testing.T) {
		in := configTestInputs()
		in.Env = in.Env[1:]
		page := mustRenderConfig(t, in)
		if strings.Contains(page, devOnlyMarkerLead) || strings.Contains(page, devOnlyAlertOpener) {
			t.Error("page carries a dev-only marker although no variable is dev-only")
		}
	})

	t.Run("two variables are named together", func(t *testing.T) {
		in := configTestInputs()
		in.Env = append(in.Env, config.EnvVar{Name: "GAIA_OTHER", Doc: "Other.", DevOnly: true})
		page := mustRenderConfig(t, in)
		want := devOnlyMarker("The variables `GAIA_OTHER` and `GAIA_PASSPHRASE` are honoured only with `--unsafe` or by `gaia dev`; do not use them against a production daemon.")
		if !strings.Contains(page, "\n"+want+"\n") {
			t.Errorf("page lacks the two-variable marker:\n%s", want)
		}
	})
}

func TestConfigEnvironmentVariables(t *testing.T) {
	page := mustRenderConfig(t, configTestInputs())
	env := sectionBody(page, "## Environment variables")
	var names []string
	for _, l := range strings.Split(env, "\n") {
		if m := regexp.MustCompile("^\\| `(GAIA_[A-Z_]+)` ").FindStringSubmatch(l); m != nil {
			names = append(names, m[1])
		}
	}
	want := "GAIA_DAEMON_TIMEOUT,GAIA_DB_FILE,GAIA_LISTEN_ADDR,GAIA_PASSPHRASE,GAIA_PASSPHRASE_FILE"
	if got := strings.Join(names, ","); got != want {
		t.Errorf("environment variables = %s, want %s (sorted, env tags and runtime variables)", got, want)
	}
}

// TestConfigSensitivity: dropping one FieldDoc removes its row.
func TestConfigSensitivity(t *testing.T) {
	full := mustRenderConfig(t, configTestInputs())
	in := configTestInputs()
	var kept []config.FieldDoc
	for _, f := range in.Fields {
		if f.Key != "daemon.name" {
			kept = append(kept, f)
		}
	}
	in.Fields = kept
	less := mustRenderConfig(t, in)
	if less == full {
		t.Fatal("dropping a FieldDoc did not change the page")
	}
	if !strings.Contains(full, "| `daemon.name` ") || strings.Contains(less, "daemon.name") {
		t.Error("the dropped field's row did not disappear")
	}
}

func TestConfigRowsEscaped(t *testing.T) {
	page := mustRenderConfig(t, configTestInputs())
	for _, want := range []string{
		"Secret key for audit hashes; see \\`docs\\` for \\<details\\> \\| more.",
		"Path of the database \\{file\\}.",
		"Becomes 0.0.0.0:\\<port\\>.",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("page lacks the escaped text %q", want)
		}
	}
	cells := func(l string) int { return strings.Count(strings.ReplaceAll(l, "\\|", ""), "|") }
	for _, block := range tableBlocks(page) {
		for _, l := range block[1:] {
			if cells(l) != cells(block[0]) {
				t.Errorf("row %q has a different cell count than its header %q", l, block[0])
			}
		}
	}
}

func TestConfigRowDetails(t *testing.T) {
	page := mustRenderConfig(t, configTestInputs())
	rowOf := func(key string) []string {
		for _, l := range strings.Split(page, "\n") {
			if strings.HasPrefix(l, "| `"+key+"` ") {
				return strings.Split(strings.Trim(l, "| "), " | ")
			}
		}
		t.Fatalf("no row for %s", key)
		return nil
	}

	db := rowOf("daemon.db_file")
	if db[2] != "per OS — see below" {
		t.Errorf("per-OS default cell = %q", db[2])
	}
	if db[3] != "`GAIA_DB_FILE`" {
		t.Errorf("env cell = %q", db[3])
	}
	if want := "[`gaia start --db-file`](/reference/cli/start), [`gaia init --db-file`](/reference/cli/init)"; db[4] != want {
		t.Errorf("flag cell = %q, want %q", db[4], want)
	}

	if got := rowOf("daemon.name")[2]; got != "`\"\"`" {
		t.Errorf("empty-string default cell = %q", got)
	}
	if got := rowOf("daemon.timeout")[2]; got != "`10s`" {
		t.Errorf("duration default cell = %q", got)
	}
	if got := rowOf("tags")[2]; got != "`[\"a\", \"b\"]`" {
		t.Errorf("list default cell = %q", got)
	}
	if got := rowOf("audit.backends[].type")[2]; got != "" {
		t.Errorf("list-element default cell = %q, want empty", got)
	}
}

func TestConfigFlagValidation(t *testing.T) {
	tests := []struct {
		name  string
		flags []string
		want  []string
	}{
		{"missing command", []string{"nosuch --port"}, []string{"daemon.listen_addr", "nosuch --port", "command"}},
		{"missing flag", []string{"start --nosuch"}, []string{"daemon.listen_addr", "start --nosuch", "--nosuch"}},
		{"flag on a different command", []string{"init --port"}, []string{"daemon.listen_addr", "init --port"}},
		{"no flag part", []string{"start"}, []string{"daemon.listen_addr", `"start"`}},
		{"hidden flag", []string{"start --hidden-flag"}, []string{"daemon.listen_addr", "start --hidden-flag", "hidden"}},
		{"hidden command", []string{"secret --x"}, []string{"daemon.listen_addr", "secret --x", "hidden"}},
		{"short form is not a name", []string{"start -p"}, []string{"daemon.listen_addr", "start -p"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := configTestInputs()
			for i := range in.Fields {
				if in.Fields[i].Key == "daemon.listen_addr" {
					in.Fields[i].Flags = tt.flags
				}
			}
			_, err := renderConfigPage(in)
			if err == nil {
				t.Fatal("expected an error")
			}
			for _, w := range tt.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("error %q does not mention %q", err, w)
				}
			}
		})
	}

	t.Run("inherited flag is valid", func(t *testing.T) {
		in := configTestInputs()
		for i := range in.Fields {
			if in.Fields[i].Key == "daemon.listen_addr" {
				in.Fields[i].Flags = []string{"start --config"}
			}
		}
		if _, err := renderConfigPage(in); err != nil {
			t.Errorf("a persistent flag inherited from the root was rejected: %v", err)
		}
	})

	t.Run("root has no config flag", func(t *testing.T) {
		in := configTestInputs()
		in.Root = &cobra.Command{Use: "gaia", Run: noRun}
		if _, err := renderConfigPage(in); err == nil || !strings.Contains(err.Error(), "--config") {
			t.Errorf("error = %v, want one naming --config", err)
		}
	})
}

func TestConfigRequiresRootAndFields(t *testing.T) {
	in := configTestInputs()
	in.Root = nil
	if _, err := renderConfigPage(in); err == nil {
		t.Error("a nil root was accepted")
	}
	in = configTestInputs()
	in.Fields = nil
	if _, err := renderConfigPage(in); err == nil {
		t.Error("an empty schema was accepted")
	}
}

func TestConfigSectionSchemaError(t *testing.T) {
	cause := errors.New(`config: field DaemonConfig.Timeout (yaml key "daemon.timeout") has no doc tag`)
	sec := configSection{schema: func() ([]config.FieldDoc, error) { return nil, cause }}
	_, err := sec.Render(Inputs{Root: cmd.RootCommand()})
	if !errors.Is(err, cause) {
		t.Fatalf("error = %v, want it to wrap the schema error", err)
	}
	if !strings.Contains(err.Error(), "DaemonConfig.Timeout") {
		t.Errorf("error %q does not name the Go field", err)
	}
}

func TestConfigRegistered(t *testing.T) {
	var found Section
	for _, s := range sections() {
		if s.Name() == "config" {
			found = s
		}
	}
	if found == nil {
		t.Fatal("the config section is not registered")
	}
	if got := strings.Join(found.Owns(), ","); got != "content/reference/config.md" {
		t.Errorf("Owns() = %q", got)
	}
}

// liveConfigPage renders the page from the real schema and command tree.
func liveConfigPage(t *testing.T) string {
	t.Helper()
	files, err := configSection{schema: config.Schema}.Render(Inputs{Root: cmd.RootCommand(), DocsDir: committedDocsDir})
	if err != nil {
		t.Fatalf("config section Render: %v", err)
	}
	if len(files) != 1 || files[0].Path != "content/reference/config.md" {
		t.Fatalf("files = %v", filePaths(files))
	}
	return string(files[0].Content)
}

// TestConfigLive renders the real schema against the real command tree. It
// fails when a flag tag names a flag the binary lacks, and proves the page
// documents every key, legacy key and variable.
func TestConfigLive(t *testing.T) {
	page := liveConfigPage(t)

	fields, err := config.Schema()
	if err != nil {
		t.Fatal(err)
	}
	if len(fields) == 0 {
		t.Fatal("empty schema")
	}
	for _, f := range fields {
		if f.Type == "object" && !strings.Contains(f.Key, ".") && !strings.Contains(f.Key, "[]") {
			if !strings.Contains(page, "\n### "+EscapeInline(f.Key)+"\n") {
				t.Errorf("no section for %s", f.Key)
			}
			continue
		}
		if !strings.Contains(page, "| "+CodeSpanCell(f.Key)+" |") {
			t.Errorf("no row for key %s", f.Key)
		}
		if f.Env != "" && !strings.Contains(page, "| "+CodeSpanCell(f.Env)+" |") {
			t.Errorf("no environment variable row for %s", f.Env)
		}
	}
	for _, l := range config.LegacyKeys() {
		if !strings.Contains(page, "| "+CodeSpanCell(l.Legacy)+" |") {
			t.Errorf("no row for legacy key %s", l.Legacy)
		}
	}
	for _, e := range config.RuntimeEnv {
		if !strings.Contains(page, "| "+CodeSpanCell(e.Name)+" |") {
			t.Errorf("no row for runtime variable %s", e.Name)
		}
	}
	for _, want := range []string{"GAIA_CLIENT_TIMEOUT", "## Legacy keys", "## Per-OS defaults"} {
		if !strings.Contains(page, want) {
			t.Errorf("live page lacks %s", want)
		}
	}
}

// builtInHMACKey reads the audit package's fallback HMAC key from its source,
// so the test follows the code instead of a copy of the value.
func builtInHMACKey(t *testing.T) string {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("..", "..", "audit", "redactor.go"))
	if err != nil {
		t.Fatalf("read audit/redactor.go: %v", err)
	}
	m := regexp.MustCompile(`k = \[\]byte\("([^"]+)"\)`).FindSubmatch(src)
	if m == nil {
		t.Fatal("cannot find the built-in HMAC key in audit/redactor.go; update this guard to where the fallback key lives now")
	}
	return string(m[1])
}

// TestConfigLiveNoSecretValue proves no sensitive value reaches the generated
// output: not the built-in fallback HMAC key, and not any Default a sensitive
// field's FieldDoc carries (the schema leaves it empty; the renderer would
// drop it regardless, as TestConfigSensitive shows).
func TestConfigLiveNoSecretValue(t *testing.T) {
	page := liveConfigPage(t)

	if key := builtInHMACKey(t); strings.Contains(page, key) {
		t.Errorf("the built-in fallback HMAC key %q appears in the page", key)
	}
	if strings.Contains(page, "default-hmac-key") {
		t.Error("the page mentions the built-in HMAC key")
	}

	fields, err := config.Schema()
	if err != nil {
		t.Fatal(err)
	}
	sensitive := 0
	for _, f := range fields {
		if !f.Sensitive {
			continue
		}
		sensitive++
		if f.Default != "" {
			t.Errorf("sensitive field %s carries a default %q", f.Key, f.Default)
		}
	}
	if sensitive < 2 {
		t.Errorf("schema has %d sensitive fields, want at least 2 (audit.hmac_key and the webhook headers)", sensitive)
	}
	if n := strings.Count(page, sensitiveNoticeText); n != sensitive {
		t.Errorf("notice appears %d times, want %d (one per sensitive field)", n, sensitive)
	}
}

// TestConfigLiveHostIndependent proves the live page is the same on every host
// by checking for the symbolic placeholders and the absence of host values.
func TestConfigLiveHostIndependent(t *testing.T) {
	page := liveConfigPage(t)
	for _, want := range []string{
		"`~/Library/Application Support/Gaia/gaia.db`",
		"`%APPDATA%\\Gaia\\gaia.db`",
		"`/var/lib/gaia/gaia.db`",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("live page lacks %s", want)
		}
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" && home != "/" && strings.Contains(page, home) {
		t.Errorf("live page contains the host home directory %q", home)
	}
}

// TestConfigLiveDevOnly proves the live page marks every dev-only runtime
// variable through the shared helper.
func TestConfigLiveDevOnly(t *testing.T) {
	page := liveConfigPage(t)
	var names []string
	for _, e := range config.RuntimeEnv {
		if e.DevOnly {
			names = append(names, CodeSpan(e.Name))
		}
	}
	if len(names) == 0 {
		t.Skip("no dev-only runtime variable")
	}
	if n := strings.Count(page, devOnlyMarkerLead); n != 1 {
		t.Errorf("live page carries the marker %d times, want 1", n)
	}
	for _, n := range names {
		for _, l := range strings.Split(page, "\n") {
			if strings.HasPrefix(l, devOnlyMarkerPrefix) && !strings.Contains(l, n) {
				t.Errorf("marker line does not name %s: %q", n, l)
			}
		}
	}
	if wantDevOnlyForm == "alert" && strings.Count(page, "\n> [!WARNING]\n>\n") != 1 {
		t.Error("the alert form needs its opener directly before the marker line")
	}
}
