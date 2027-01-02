// Package errorcatalog holds the one hand-written table of the error messages a
// user can meet, with the cause and the fix of each (D-12, D-13).
package errorcatalog

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

//go:embed errors.yaml
var source []byte

// Entry is one row of the table.
type Entry struct {
	// ID is the row's address on the site, so it is never renamed.
	ID string `yaml:"id"`
	// Surfaces are the programs that print the message.
	Surfaces []string `yaml:"surfaces"`
	// Message is the message as printed, with <name> for each part that varies.
	Message string `yaml:"message"`
	// Cause is one sentence of markdown.
	Cause string `yaml:"cause"`
	// Fix is one or two sentences of markdown.
	Fix []string `yaml:"fix"`
	// Docs is the optional site path of a longer procedure.
	Docs string `yaml:"docs,omitempty"`
}

var (
	idPattern = regexp.MustCompile(`^[a-z0-9-]+$`)
	// A path on the docs site itself: "//host" and "https://host" do not match.
	docsPattern = regexp.MustCompile(`^/([a-z0-9][a-z0-9._-]*(/[a-z0-9][a-z0-9._-]*)*)?(#[a-z0-9._-]+)?$`)

	surfaceNames = []string{"cli", "doctor", "daemon", "go", "rust", "js"}
)

// Load returns the entries of the embedded table, or an error that names the
// entry the site cannot be built from.
func Load() ([]Entry, error) { return parse(source) }

// Hints returns the fix of row id as the CLI prints it (D-13): one hint for each
// sentence, without the code marks, without the full stop behind a command, and
// with each <name> slot filled from values["name"]. An unknown id and a slot with no value are errors.
func Hints(id string, values map[string]string) ([]string, error) {
	entries, err := Load()
	if err != nil {
		return nil, err
	}
	return HintsFrom(entries, id, values)
}

// HintsFrom is Hints over the given rows.
func HintsFrom(entries []Entry, id string, values map[string]string) ([]string, error) {
	i := slices.IndexFunc(entries, func(e Entry) bool { return e.ID == id })
	if i < 0 {
		return nil, fmt.Errorf("errors.yaml has no row %q", id)
	}
	var hints, missing []string
	for _, fix := range entries[i].Fix {
		// The full stop would be copied with the command it follows.
		if command, ok := strings.CutSuffix(fix, "`."); ok {
			fix = command
		}
		// The marks go before the values come in, so a value keeps its own.
		hints = append(hints, slotPattern.ReplaceAllStringFunc(strings.ReplaceAll(fix, "`", ""), func(slot string) string {
			value, ok := values[slot[1:len(slot)-1]]
			if !ok {
				missing = append(missing, slot)
			}
			return Printable(value)
		}))
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("row %q: no value for %s", id, strings.Join(missing, ", "))
	}
	return hints, nil
}

// Printable shows each character of s that a terminal would not print, such as
// an escape or a line break, as its Go escape.
func Printable(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strconv.IsPrint(r) {
			b.WriteRune(r)
			continue
		}
		quoted := strconv.QuoteRune(r)
		b.WriteString(quoted[1 : len(quoted)-1])
	}
	return b.String()
}

func parse(data []byte) ([]Entry, error) {
	var entries []Entry
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&entries); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read errors.yaml: %w", err)
	}
	if len(entries) == 0 {
		return nil, errors.New("errors.yaml has no entries")
	}
	seen := map[string]bool{}
	for i, e := range entries {
		if e.ID == "" {
			return nil, fmt.Errorf("errors.yaml entry %d has no id", i+1)
		}
		if !idPattern.MatchString(e.ID) {
			return nil, fmt.Errorf("error id %q may hold only a-z, 0-9 and hyphens", e.ID)
		}
		if seen[e.ID] {
			return nil, fmt.Errorf("duplicate error id %q", e.ID)
		}
		seen[e.ID] = true
		if err := validate(e); err != nil {
			return nil, fmt.Errorf("error %q: %w", e.ID, err)
		}
	}
	return entries, nil
}

// validate rejects an entry that would leave a hole in its table row, or break
// the row apart.
func validate(e Entry) error {
	if len(e.Surfaces) == 0 {
		return errors.New("has no surface")
	}
	for _, s := range e.Surfaces {
		if !slices.Contains(surfaceNames, s) {
			return fmt.Errorf("surface %q is not one of %s", s, strings.Join(surfaceNames, ", "))
		}
	}
	if len(e.Fix) == 0 || len(e.Fix) > 2 {
		return fmt.Errorf("needs a fix of one or two sentences, has %d", len(e.Fix))
	}
	fields := append([]string{e.Message, e.Cause}, e.Fix...)
	for _, f := range fields {
		if strings.TrimSpace(f) == "" || strings.ContainsAny(f, "\r\n") {
			return errors.New("needs a message, a cause and fixes that are each one non-empty line")
		}
	}
	if e.Docs != "" && !docsPattern.MatchString(e.Docs) {
		return fmt.Errorf("docs %q is not a path on the docs site", e.Docs)
	}
	return nil
}
