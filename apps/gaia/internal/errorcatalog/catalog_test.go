package errorcatalog

import (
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
	for id, message := range map[string]string{
		"daemon-locked":  "daemon is locked",
		"client-revoked": "client has been revoked",
	} {
		i := slices.IndexFunc(entries, func(e Entry) bool { return e.ID == id })
		if i < 0 {
			t.Errorf("there is no %s entry", id)
			continue
		}
		if e := entries[i]; e.Message != message || !slices.Contains(e.Surfaces, "daemon") {
			t.Errorf("%s = %q %v, want %q on the daemon surface", id, e.Message, e.Surfaces, message)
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
