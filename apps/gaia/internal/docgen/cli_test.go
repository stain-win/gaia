package docgen

import (
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/cmd"
)

// wantDevOnlyForm is the dev-only marker form this test expects the generator
// to produce: "alert" (a GitHub-alert blockquote the docs theme renders as a
// warning callout) or "plain" (a plain blockquote). The expected form is a
// committed literal here, never read from the generator, so changing the
// generator constant alone fails the test. The UI-SPEC R3 fallback sets this
// to "plain" together with devOnlyAlertOpener in cli.go.
const wantDevOnlyForm = "alert"

// devOnlyMarkerPrefix is the fixed start of every marker line in both forms.
const devOnlyMarkerPrefix = "> **Local development only — not for production.** "

// TestDevOnlyMarker pins the output of renderDevOnlyMarker for both R3 forms.
// Every expected value is a literal; none is built by calling the helper or by
// reading devOnlyAlertOpener.
func TestDevOnlyMarker(t *testing.T) {
	tests := []struct {
		name     string
		opener   string
		sentence string
		want     string
	}{
		{
			name:     "alert form",
			opener:   "[!WARNING]",
			sentence: "S.",
			want:     "> [!WARNING]\n>\n> **Local development only — not for production.** S.\n",
		},
		{
			name:     "plain form",
			opener:   "",
			sentence: "S.",
			want:     "> **Local development only — not for production.** S.\n",
		},
		{
			name:     "alert form collapses a line break",
			opener:   "[!WARNING]",
			sentence: "one\ntwo",
			want:     "> [!WARNING]\n>\n> **Local development only — not for production.** one two\n",
		},
		{
			name:     "plain form collapses CRLF and CR",
			opener:   "",
			sentence: "one\r\ntwo\rthree",
			want:     "> **Local development only — not for production.** one two three\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := renderDevOnlyMarker(tt.opener, tt.sentence)
			if got != tt.want {
				t.Errorf("renderDevOnlyMarker(%q, %q) =\n%q\nwant\n%q", tt.opener, tt.sentence, got, tt.want)
			}
			for _, line := range strings.Split(strings.TrimSuffix(got, "\n"), "\n") {
				if !strings.HasPrefix(line, ">") {
					t.Errorf("line %q is outside the blockquote", line)
				}
			}
		})
	}
}

// renderLiveCLIPages renders the live command tree through the cli section and
// returns every page keyed by its path under the docs directory.
func renderLiveCLIPages(t *testing.T) map[string]string {
	t.Helper()
	files, err := cliSection{}.Render(Inputs{Root: cmd.RootCommand()})
	if err != nil {
		t.Fatalf("cli section Render: %v", err)
	}
	pages := map[string]string{}
	for _, f := range files {
		pages[f.Path] = string(f.Content)
	}
	return pages
}

// TestDevOnlyMarkerRendered asserts the marker on the live pages from literal
// lines for the form named by wantDevOnlyForm.
func TestDevOnlyMarkerRendered(t *testing.T) {
	switch {
	case wantDevOnlyForm == "alert" && devOnlyAlertOpener == "[!WARNING]":
	case wantDevOnlyForm == "plain" && devOnlyAlertOpener == "":
	default:
		t.Fatalf("wantDevOnlyForm %q disagrees with devOnlyAlertOpener %q: the R3 form is changed in two reviewed places (the constant in cli.go and wantDevOnlyForm in cli_test.go)", wantDevOnlyForm, devOnlyAlertOpener)
	}

	pages := renderLiveCLIPages(t)

	tests := []struct {
		slug string
		// sentence is the literal sentence the marker line carries.
		sentence string
	}{
		{"dev", "`gaia dev` is for unsafe local development mode only; do not use it against a production daemon."},
		{"start", "The flags `--dir`, `--ephemeral` and `--unsafe` are for unsafe local development mode only; do not use them against a production daemon."},
		{"init", "The flag `--unsafe` is for unsafe local development mode only; do not use it against a production daemon."},
		{"setup", "The flag `--unsafe` is for unsafe local development mode only; do not use it against a production daemon."},
		{"rotate-password", "The flag `--unsafe` is for unsafe local development mode only; do not use it against a production daemon."},
	}
	for _, tt := range tests {
		t.Run(tt.slug, func(t *testing.T) {
			page, ok := pages["content/reference/cli/"+tt.slug+".md"]
			if !ok {
				t.Fatalf("no page for %q", tt.slug)
			}
			lines := strings.Split(page, "\n")

			var markers []int
			for i, l := range lines {
				if strings.HasPrefix(l, devOnlyMarkerPrefix) {
					markers = append(markers, i)
				}
			}
			if len(markers) != 1 {
				t.Fatalf("page has %d marker lines, want 1", len(markers))
			}
			m := markers[0]
			if want := devOnlyMarkerPrefix + tt.sentence; lines[m] != want {
				t.Errorf("marker line =\n%q\nwant\n%q", lines[m], want)
			}

			// first is the first line of the marker block, last the line before
			// the blank line that must follow it.
			first, last := m, m
			switch wantDevOnlyForm {
			case "alert":
				if m < 2 || lines[m-2] != "> [!WARNING]" || lines[m-1] != ">" {
					t.Fatalf("alert form needs the lines %q and %q directly before the marker line", "> [!WARNING]", ">")
				}
				first = m - 2
				if n := strings.Count(page, "\n> [!WARNING]\n"); n != 1 {
					t.Errorf("alert opener line appears %d times, want 1", n)
				}
			case "plain":
				for _, l := range lines {
					if strings.HasPrefix(l, "> [!") {
						t.Errorf("plain form must not carry an alert opener, found %q", l)
					}
				}
			default:
				t.Fatalf("unknown wantDevOnlyForm %q", wantDevOnlyForm)
			}

			// Placement: after the summary paragraph, before ## Usage, with a
			// blank line on both sides.
			if first < 1 || lines[first-1] != "" {
				t.Errorf("marker block needs a blank line before it")
			}
			if last+1 >= len(lines) || lines[last+1] != "" {
				t.Errorf("marker block needs a blank line after it")
			}
			title, usage := -1, -1
			for i, l := range lines {
				switch {
				case strings.HasPrefix(l, "# gaia") && title < 0:
					title = i
				case l == "## Usage" && usage < 0:
					usage = i
				}
			}
			if title < 0 || usage < 0 {
				t.Fatalf("page lacks its title (%d) or ## Usage (%d)", title, usage)
			}
			if !(title < first-2 && last < usage) {
				t.Errorf("marker block (lines %d-%d) must sit after the summary paragraph (title at %d) and before ## Usage (line %d)", first, last, title, usage)
			}
		})
	}

	t.Run("control page has no marker", func(t *testing.T) {
		page, ok := pages["content/reference/cli/version.md"]
		if !ok {
			t.Fatal("no page for version")
		}
		for _, l := range strings.Split(page, "\n") {
			if strings.HasPrefix(l, devOnlyMarkerPrefix) || l == "> [!WARNING]" {
				t.Errorf("version page carries a dev-only marker line %q", l)
			}
		}
	})
}
