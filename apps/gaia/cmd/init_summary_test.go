package cmd

import (
	"strings"
	"testing"
)

// TestCertsSummaryLines pins the certificate block of the `gaia init` success
// summary. It must tell the truth in all three outcomes: certificates
// generated now, existing certificates reused, and no certificates at all.
// Reusing existing certificates used to print "Status: Not generated", which
// sent a reader off to regenerate certificates that were already fine.
func TestCertsSummaryLines(t *testing.T) {
	const dir = "/srv/gaia/certs"

	tests := []struct {
		name        string
		state       certsState
		wantAll     []string
		wantAbsent  []string
		wantSection string
	}{
		{
			name:        "generated",
			state:       certsStateGenerated,
			wantAll:     []string{"Generated", dir, "ca.key"},
			wantAbsent:  []string{"Not generated", "Reused"},
			wantSection: "Certificates",
		},
		{
			name:        "reused",
			state:       certsStateReused,
			wantAll:     []string{"Reused existing certificates in " + dir},
			wantAbsent:  []string{"Not generated", "Generated", "gaia certs generate"},
			wantSection: "Certificates",
		},
		{
			name:        "none",
			state:       certsStateNone,
			wantAll:     []string{"Not generated", "gaia certs generate"},
			wantAbsent:  []string{"Reused", "Generated"},
			wantSection: "Certificates",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := certsSummaryLines(tt.state, dir)
			if len(lines) == 0 {
				t.Fatal("certsSummaryLines returned no lines")
			}
			if lines[0] != tt.wantSection {
				t.Errorf("first line = %q, want the section heading %q", lines[0], tt.wantSection)
			}
			joined := strings.Join(lines, "\n")
			for _, want := range tt.wantAll {
				if !strings.Contains(joined, want) {
					t.Errorf("summary lacks %q:\n%s", want, joined)
				}
			}
			for _, absent := range tt.wantAbsent {
				if strings.Contains(joined, absent) {
					t.Errorf("summary must not contain %q:\n%s", absent, joined)
				}
			}
		})
	}
}

// TestInitNextSteps asserts the next-steps block names only runnable commands:
// start, client registration with an output directory and a policy, and secret
// import. The non-existent `gaia secrets add` must not come back, and every
// command in the block must resolve in the Cobra tree.
func TestInitNextSteps(t *testing.T) {
	lines := initNextSteps()
	if len(lines) == 0 {
		t.Fatal("initNextSteps returned no lines")
	}
	joined := strings.Join(lines, "\n")

	for _, want := range []string{
		"gaia start",
		"gaia clients register my-app -o ./my-app-creds --policy policy.json",
		"gaia secrets import secrets.json",
	} {
		if !strings.Contains(joined, want) {
			t.Errorf("next steps lack %q:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "secrets add") {
		t.Errorf("next steps still name the non-existent `gaia secrets add`:\n%s", joined)
	}

	commands := 0
	for _, line := range lines {
		for _, args := range extractGaiaCommands(line) {
			commands++
			if err := resolveGaiaCommand(args); err != nil {
				t.Errorf("next step %q names `gaia %s`, which does not exist: %v", line, strings.Join(args, " "), err)
			}
		}
	}
	if commands < 3 {
		t.Errorf("found %d gaia commands in the next steps, want at least 3", commands)
	}
}
