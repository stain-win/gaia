package errorcatalog

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func load(t *testing.T) []Entry {
	t.Helper()
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return entries
}

// The ids other things point at. client-revoked is the address the check of the
// daemon's real messages looks up.
func TestLoad(t *testing.T) {
	entries := load(t)
	for id, want := range map[string]struct{ surface, message string }{
		"daemon-locked":      {"daemon", "daemon is locked"},
		"client-revoked":     {"daemon", "client has been revoked"},
		"rust-daemon-locked": {"rust", "daemon is locked, unlock it first"},
	} {
		i := slices.IndexFunc(entries, func(e Entry) bool { return e.ID == id })
		if i < 0 {
			t.Errorf("there is no %s entry", id)
			continue
		}
		if e := entries[i]; e.Message != want.message || !slices.Contains(e.Surfaces, want.surface) {
			t.Errorf("%s = %q %v, want %q on the %s surface", id, e.Message, e.Surfaces, want.message, want.surface)
		}
	}
}

// The table and the sources of this repository agree (D-13).
func TestTableMatchesSources(t *testing.T) {
	if err := CheckSources("../../../..", load(t)); err != nil {
		t.Fatal(err)
	}
}

// The search box shows a cause as plain text, so markdown in it would be read
// as it is written.
func TestCausesArePlainText(t *testing.T) {
	for _, e := range load(t) {
		if strings.ContainsAny(e.Cause, "`<>{}*") || strings.Contains(e.Cause, "](") {
			t.Errorf("%s: the cause holds markup: %s", e.ID, e.Cause)
		}
	}
}

// A fix never tells a reader to switch a check off.
func TestFixesKeepTheProtectionsOn(t *testing.T) {
	for _, e := range load(t) {
		for _, fix := range e.Fix {
			for _, flag := range []string{"--skip-signature", "--skip-certs"} {
				if strings.Contains(fix, flag) {
					t.Errorf("%s: the fix names %s: %s", e.ID, flag, fix)
				}
			}
		}
	}
}

const good = `
- id: daemon-locked
  surfaces: [daemon]
  message: daemon is locked
  cause: The daemon has no key.
  fix: [Run the unlock command.]
`

func TestParse(t *testing.T) {
	entries, err := parse([]byte(good + "  docs: /troubleshooting\n"))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(entries) != 1 || entries[0].Docs != "/troubleshooting" || len(entries[0].Fix) != 1 {
		t.Errorf("parse = %+v", entries)
	}
}

func TestParseRejects(t *testing.T) {
	change := func(old, new string) string { return strings.Replace(good, old, new, 1) }
	for name, row := range map[string]struct{ yaml, want string }{
		"no entries":        {"[]", "no entries"},
		"empty file":        {"", "no entries"},
		"empty id":          {change("id: daemon-locked", `id: ""`), "entry 1"},
		"id with a capital": {change("id: daemon-locked", "id: Daemon-locked"), `"Daemon-locked"`},
		"id with a space":   {change("id: daemon-locked", "id: daemon locked"), `"daemon locked"`},
		"repeated id":       {good + good, `"daemon-locked"`},
		"empty message":     {change("message: daemon is locked", `message: " "`), `"daemon-locked"`},
		"message two lines": {change("message: daemon is locked", `message: "a\nb"`), `"daemon-locked"`},
		"empty cause":       {change("cause: The daemon has no key.", `cause: ""`), `"daemon-locked"`},
		"cause two lines":   {change("cause: The daemon has no key.", `cause: "a\nb"`), `"daemon-locked"`},
		"no fix":            {change("fix: [Run the unlock command.]", "fix: []"), `"daemon-locked"`},
		"empty fix":         {change("fix: [Run the unlock command.]", `fix: [""]`), `"daemon-locked"`},
		"three fixes":       {change("fix: [Run the unlock command.]", "fix: [a, b, c]"), `"daemon-locked"`},
		"no surface":        {change("surfaces: [daemon]", "surfaces: []"), `"daemon-locked"`},
		"unknown surface":   {change("surfaces: [daemon]", "surfaces: [ruby]"), `"daemon-locked"`},
		"docs off the site": {good + "  docs: https://example.test/x\n", `"daemon-locked"`},
		"docs another host": {good + "  docs: //example.test/x\n", `"daemon-locked"`},
		"unknown key":       {good + "  mesage: typo\n", "mesage"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := parse([]byte(row.yaml))
			if err == nil || !strings.Contains(err.Error(), row.want) {
				t.Errorf("parse error = %v, want one that names %s", err, row.want)
			}
		})
	}
}

// hintTable holds the shapes a fix takes: code marks, slots, and full stops that
// do not end a sentence.
const hintTable = `
- id: two-sentences
  surfaces: [cli]
  message: one
  cause: A cause.
  fix:
    - "Run ` + "`cp /etc/gaia/gaia.yaml gaia.yaml.bak`" + ` with version 1.2.3 or later."
    - "Read ` + "`gaia_1.2.3_Darwin_arm64.tar.gz`" + ` first."
- id: slots
  surfaces: [cli]
  message: two
  cause: A cause.
  fix: ["Run ` + "`sudo <executable> update`" + ` for ` + "`<version>`" + `."]
`

func hintsOf(t *testing.T, id string, values map[string]string) ([]string, error) {
	t.Helper()
	entries, err := parse([]byte(hintTable))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	return HintsFrom(entries, id, values)
}

func TestHints(t *testing.T) {
	for _, row := range []struct {
		name   string
		id     string
		values map[string]string
		want   []string
	}{
		{"one hint per sentence, without code marks, and a full stop in a path or version splits nothing", "two-sentences", nil, []string{
			"Run cp /etc/gaia/gaia.yaml gaia.yaml.bak with version 1.2.3 or later.",
			"Read gaia_1.2.3_Darwin_arm64.tar.gz first.",
		}},
		{"a value fills its slot as it is", "slots", map[string]string{"executable": `'/tmp/my dir/it'"'"'s ` + "`" + `<version>` + "`" + `'`, "version": "v1.2.3"}, []string{
			`Run sudo '/tmp/my dir/it'"'"'s ` + "`<version>`" + `' update for v1.2.3`,
		}},
		{"a value shows its control characters instead of sending them", "slots", map[string]string{"executable": "a\x1b[31m\nb\u009bc", "version": "1"}, []string{
			`Run sudo a\x1b[31m\nb\u009bc update for 1`,
		}},
	} {
		t.Run(row.name, func(t *testing.T) {
			got, err := hintsOf(t, row.id, row.values)
			if err != nil {
				t.Fatalf("HintsFrom: %v", err)
			}
			if !slices.Equal(got, row.want) {
				t.Errorf("hints = %q\nwant   %q", got, row.want)
			}
		})
	}
}

func TestHintsRefusals(t *testing.T) {
	for _, row := range []struct {
		name   string
		id     string
		values map[string]string
		want   string
	}{
		{"an unknown id", "no-such-row", nil, "no-such-row"},
		{"a slot with no value", "slots", map[string]string{"executable": "gaia"}, "<version>"},
	} {
		t.Run(row.name, func(t *testing.T) {
			got, err := hintsOf(t, row.id, row.values)
			if err == nil || !strings.Contains(err.Error(), row.want) {
				t.Errorf("error = %v, want one that names %s", err, row.want)
			}
			if len(got) != 0 {
				t.Errorf("hints = %q, want none", got)
			}
		})
	}
}

func TestHintsReadTheEmbeddedTable(t *testing.T) {
	got, err := Hints("cli-daemon-offline", nil)
	want := []string{"Start the daemon with gaia start", "Check its state with gaia status"}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("Hints = %q, %v; want %q", got, err, want)
	}
}

// A full stop behind a command is copied with it: `--yes.` is no flag, and
// `gaia_version=0.0.3.` is no release.
func TestHintsEndAtTheCommand(t *testing.T) {
	slot := regexp.MustCompile("<([a-z-]+)>")
	entries, checked := load(t), 0
	for _, e := range entries {
		values := map[string]string{}
		for _, fix := range e.Fix {
			for _, m := range slot.FindAllStringSubmatch(fix, -1) {
				values[m[1]] = "value"
			}
		}
		hints, err := HintsFrom(entries, e.ID, values)
		if err != nil {
			t.Fatal(err)
		}
		for i, fix := range e.Fix {
			if !strings.HasSuffix(fix, "`.") {
				continue
			}
			checked++
			if strings.HasSuffix(hints[i], ".") {
				t.Errorf("%s: the full stop belongs to no command: %q", e.ID, hints[i])
			}
		}
	}
	if checked == 0 {
		t.Error("no row ends a sentence with a command, so nothing was checked")
	}
}

// A slot outside a code span would be read as an HTML tag on the page.
func TestSlotsStayInCodeSpans(t *testing.T) {
	code := regexp.MustCompile("`[^`]*`")
	for _, e := range load(t) {
		for _, fix := range e.Fix {
			if rest := code.ReplaceAllString(fix, ""); strings.ContainsAny(rest, "<>") {
				t.Errorf("%s: a slot outside a code span: %s", e.ID, fix)
			}
		}
	}
}
