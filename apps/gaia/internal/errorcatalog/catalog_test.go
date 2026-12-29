package errorcatalog

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("Load returned %d entries, want 1", len(entries))
	}
	e := entries[0]
	if e.ID != "daemon-locked" || e.Message != "daemon is locked" || !slices.Equal(e.Surfaces, []string{"daemon"}) {
		t.Errorf("entry = %q %q %v, want daemon-locked, \"daemon is locked\", [daemon]", e.ID, e.Message, e.Surfaces)
	}
}

// The message is the daemon's own: a reworded sentinel must not leave a dead
// row behind.
func TestLockedMessageIsInTheSource(t *testing.T) {
	entries, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	source, err := os.ReadFile("../errors/errors.go")
	if err != nil {
		t.Fatalf("read errors.go: %v", err)
	}
	i := slices.IndexFunc(entries, func(e Entry) bool { return e.ID == "daemon-locked" })
	if i < 0 {
		t.Fatal("there is no daemon-locked entry")
	}
	if !strings.Contains(string(source), `errors.New("`+entries[i].Message+`")`) {
		t.Errorf("internal/errors/errors.go defines no error with the message %q", entries[i].Message)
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
