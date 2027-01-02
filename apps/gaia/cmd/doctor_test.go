package cmd

import (
	"bytes"
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/daemon"
)

// TestDoctorExitCode table-drives the pass/fail/skipped combinations from
// 01-04-PLAN.md Task 3's behavior block (D-20: 0 = all pass, 1 = any fail,
// skipped alone never fails the run).
func TestDoctorExitCode(t *testing.T) {
	tests := []struct {
		name    string
		results []daemon.CheckResult
		want    int
	}{
		{
			name: "all pass exits 0",
			results: []daemon.CheckResult{
				{ID: "a", Status: daemon.CheckPass},
				{ID: "b", Status: daemon.CheckPass},
			},
			want: 0,
		},
		{
			name: "any fail exits 1",
			results: []daemon.CheckResult{
				{ID: "a", Status: daemon.CheckPass},
				{ID: "b", Status: daemon.CheckFail},
			},
			want: 1,
		},
		{
			name: "skipped alone exits 0",
			results: []daemon.CheckResult{
				{ID: "a", Status: daemon.CheckSkipped},
				{ID: "b", Status: daemon.CheckSkipped},
			},
			want: 0,
		},
		{
			name: "mix of pass and skipped exits 0",
			results: []daemon.CheckResult{
				{ID: "a", Status: daemon.CheckPass},
				{ID: "b", Status: daemon.CheckSkipped},
			},
			want: 0,
		},
		{
			name: "mix of skipped and fail exits 1",
			results: []daemon.CheckResult{
				{ID: "a", Status: daemon.CheckSkipped},
				{ID: "b", Status: daemon.CheckFail},
			},
			want: 1,
		},
		{
			name:    "empty result set exits 0",
			results: nil,
			want:    0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := doctorExitCode(tt.results)
			if got != tt.want {
				t.Errorf("doctorExitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}

// TestRenderDoctor_JSONOnlyOnStdout asserts the --json branch writes a
// single parseable JSON document and no human table text.
func TestRenderDoctor_JSONOnlyOnStdout(t *testing.T) {
	results := []daemon.CheckResult{
		{ID: "cert.valid", Status: daemon.CheckFail, Message: "no certificate", Remediation: &daemon.Remediation{Command: "gaia clients register <name> -o ./certs", DocsURL: "https://stain-win.github.io/troubleshooting/cert.valid"}},
		{ID: "cert.permissions", Status: daemon.CheckPass, Message: "ok"},
	}

	var buf bytes.Buffer
	if err := renderDoctor(&buf, results, true); err != nil {
		t.Fatalf("renderDoctor: %v", err)
	}

	var parsed doctorOutput
	if err := json.Unmarshal(buf.Bytes(), &parsed); err != nil {
		t.Fatalf("expected a single parseable JSON document, got error: %v\noutput: %s", err, buf.String())
	}
	if len(parsed.Results) != len(results) {
		t.Fatalf("expected %d results, got %d", len(results), len(parsed.Results))
	}

	// The human table's status markers must never appear in the JSON
	// branch's output.
	for _, marker := range []string{"[pass]", "[fail]", "[skip]"} {
		if strings.Contains(buf.String(), marker) {
			t.Errorf("expected no human table markers in JSON output, found %q", marker)
		}
	}
}

// TestRenderDoctor_SameOrder asserts the human and JSON branches list the
// same ids in the same order for the same input.
func TestRenderDoctor_SameOrder(t *testing.T) {
	results := []daemon.CheckResult{
		{ID: "cert.valid", Status: daemon.CheckFail, Message: "no certificate", Remediation: &daemon.Remediation{Command: "gaia clients register <name>", DocsURL: "https://stain-win.github.io/troubleshooting/cert.valid"}},
		{ID: "cert.permissions", Status: daemon.CheckPass, Message: "ok"},
	}
	wantOrder := []string{"cert.valid", "cert.permissions"}

	var humanBuf bytes.Buffer
	if err := renderDoctor(&humanBuf, results, false); err != nil {
		t.Fatalf("renderDoctor (human): %v", err)
	}
	humanOrder := extractHumanIDs(t, humanBuf.String())
	if !equalStrings(humanOrder, wantOrder) {
		t.Errorf("human view id order = %v, want %v", humanOrder, wantOrder)
	}

	var jsonBuf bytes.Buffer
	if err := renderDoctor(&jsonBuf, results, true); err != nil {
		t.Fatalf("renderDoctor (json): %v", err)
	}
	var parsed doctorOutput
	if err := json.Unmarshal(jsonBuf.Bytes(), &parsed); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	var jsonOrder []string
	for _, r := range parsed.Results {
		jsonOrder = append(jsonOrder, r.ID)
	}
	if !equalStrings(jsonOrder, wantOrder) {
		t.Errorf("json view id order = %v, want %v", jsonOrder, wantOrder)
	}
}

// extractHumanIDs pulls the check id (second whitespace-delimited field)
// out of every record line in the human table, identified by its leading
// "[status]" marker.
func extractHumanIDs(t *testing.T, output string) []string {
	t.Helper()
	var ids []string
	for _, line := range strings.Split(output, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "[") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			t.Fatalf("malformed record line: %q", line)
		}
		ids = append(ids, fields[1])
	}
	return ids
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestDoctorCmd_HasJSONAndClientFlags asserts doctor.go registers exactly
// the two flags 01-04-PLAN.md Task 3 specifies, and self-registers via its
// own init() rather than modifying root.go.
func TestDoctorCmd_HasJSONAndClientFlags(t *testing.T) {
	if doctorCmd.Flags().Lookup("json") == nil {
		t.Error("expected a --json flag")
	}
	if doctorCmd.Flags().Lookup("client") == nil {
		t.Error("expected a --client flag")
	}

	found := false
	for _, c := range rootCmd.Commands() {
		if c == doctorCmd {
			found = true
		}
	}
	if !found {
		t.Error("expected doctorCmd to be registered on rootCmd")
	}
}

// TestDoctorCmd_ClientFlagTargetsNamedClient asserts the --client flag's
// value flows into DoctorOptions.ClientName (D-18), and that the rendered
// output names the diagnosed identity — matching policy.access's real
// Message content, which is the mechanism doctor uses to surface which
// identity (the caller's own, or a named --client) was diagnosed.
func TestDoctorCmd_ClientFlagTargetsNamedClient(t *testing.T) {
	opts, err := buildDoctorOptions(context.Background(), nil, "svc-a", "", false)
	if err != nil {
		t.Fatalf("buildDoctorOptions: unexpected error for a legitimate name: %v", err)
	}

	if opts.ClientName != "svc-a" {
		t.Errorf("expected DoctorOptions.ClientName %q, got %q", "svc-a", opts.ClientName)
	}

	results := []daemon.CheckResult{
		{ID: "policy.access", Status: daemon.CheckPass, Message: "svc-a is permitted to list secrets"},
	}
	var buf bytes.Buffer
	if err := renderDoctor(&buf, results, false); err != nil {
		t.Fatalf("renderDoctor: %v", err)
	}
	if !strings.Contains(buf.String(), "svc-a") {
		t.Errorf("expected rendered output to name the diagnosed identity %q, got %q", "svc-a", buf.String())
	}

	// The default (no --client) case must not silently target the empty
	// string as if it were a client name.
	defaultOpts, err := buildDoctorOptions(context.Background(), nil, "", "", false)
	if err != nil {
		t.Fatalf("buildDoctorOptions: unexpected error for the default (no --client) case: %v", err)
	}
	if defaultOpts.ClientName != "" {
		t.Errorf("expected empty ClientName with no --client flag, got %q", defaultOpts.ClientName)
	}
}

// TestDoctorCmd_ClientFlagRejectsInvalidName covers the CLI-boundary
// rejection half of T-04-02: buildDoctorOptions is the trust boundary
// --client crosses, and a hostile value must be refused here, before it
// ever reaches DoctorOptions, rather than merely placeholdered downstream
// (contrast with safeIdentity's treatment of a certificate Subject CN,
// D-19/D-22 — a bad --client is caller error to report loudly, a bad CN is
// a property of a file already on disk that must still produce an honest
// verdict).
func TestDoctorCmd_ClientFlagRejectsInvalidName(t *testing.T) {
	hostileRows := []struct {
		name       string
		clientFlag string
	}{
		{name: "semicolon chain", clientFlag: "svc-a; touch /tmp/gaia-pwned"},
		{name: "pipe to shell", clientFlag: "svc-a| sh"},
		{name: "command substitution dollar", clientFlag: "$(id)"},
		{name: "command substitution backtick", clientFlag: "`id`"},
		{name: "embedded newline", clientFlag: "svc-a\nid"},
		{name: "uppercase fails the name regex", clientFlag: "Svc-A"},
	}

	for _, row := range hostileRows {
		t.Run(row.name, func(t *testing.T) {
			opts, err := buildDoctorOptions(context.Background(), nil, row.clientFlag, "", false)
			if err == nil {
				t.Fatalf("expected an error for hostile --client %q, got nil (opts: %+v)", row.clientFlag, opts)
			}
			if opts.ClientName != "" {
				t.Errorf("expected a zero DoctorOptions on validation failure, got ClientName %q", opts.ClientName)
			}
		})
	}

	t.Run("empty string (no --client given) is valid and unvalidated", func(t *testing.T) {
		opts, err := buildDoctorOptions(context.Background(), nil, "", "", false)
		if err != nil {
			t.Fatalf("expected no error for the default (no --client) case, got %v", err)
		}
		if opts.ClientName != "" {
			t.Errorf("expected empty ClientName, got %q", opts.ClientName)
		}
	})

	t.Run("legitimate name is valid", func(t *testing.T) {
		opts, err := buildDoctorOptions(context.Background(), nil, "svc-a", "", false)
		if err != nil {
			t.Fatalf("expected no error for a legitimate name, got %v", err)
		}
		if opts.ClientName != "svc-a" {
			t.Errorf("expected ClientName %q, got %q", "svc-a", opts.ClientName)
		}
	})
}

// TestDoctorCmd_BundleFlag covers --bundle at the CLI boundary: the flag's
// value reaches DoctorOptions, and a run that could not mean what was typed is
// refused before any check runs.
func TestDoctorCmd_BundleFlag(t *testing.T) {
	flag := doctorCmd.Flags().Lookup("bundle")
	if flag == nil {
		t.Fatal("expected a --bundle flag")
	}
	if !strings.Contains(flag.Usage, "gaia clients register -o") {
		t.Errorf("help does not name the folder that register wrote: %q", flag.Usage)
	}

	t.Run("the folder reaches the options", func(t *testing.T) {
		opts, err := buildDoctorOptions(context.Background(), nil, "", "some/dir", true)
		if err != nil {
			t.Fatalf("buildDoctorOptions: %v", err)
		}
		if opts.BundleDir != "some/dir" {
			t.Errorf("BundleDir = %q, want %q", opts.BundleDir, "some/dir")
		}
	})

	refused := []struct {
		name, client, bundle, want string
	}{
		{"together with --client", "svc-a", "some/dir", "--client"},
		// An unset shell variable must not turn into a check of this
		// machine's own certificate, which can pass.
		{"empty value", "", "", "folder"},
	}
	for _, row := range refused {
		t.Run(row.name, func(t *testing.T) {
			opts, err := buildDoctorOptions(context.Background(), nil, row.client, row.bundle, true)
			if err == nil {
				t.Fatalf("expected an error, got options %+v", opts)
			}
			if !strings.Contains(err.Error(), "invalid --bundle flag") || !strings.Contains(err.Error(), row.want) {
				t.Errorf("error = %q, want it to name --bundle and %q", err, row.want)
			}
			if opts.BundleDir != "" || opts.ClientName != "" {
				t.Errorf("expected zero options, got %+v", opts)
			}
		})
	}
}

// doctorUse matches a `gaia doctor` command in the check data, with the options
// and placeholders written after it.
var doctorUse = regexp.MustCompile(`gaia doctor((?:[ =]+(?:--[A-Za-z0-9-]+|<[^<>\s]*>))*)`)

// TestDoctorCheckData_OptionsAreReal: the troubleshooting pages are generated
// from the check data, so an option named there must be one the command has.
func TestDoctorCheckData_OptionsAreReal(t *testing.T) {
	var texts []string
	for _, check := range daemon.CheckCatalog() {
		texts = append(texts, check.Summary)
		texts = append(texts, check.RemediationTemplates...)
		for _, p := range check.Procedures {
			texts = append(texts, p.Title, p.When)
			for _, step := range p.Steps {
				texts = append(texts, step.Text, step.Command)
			}
		}
	}

	options := 0
	for _, text := range texts {
		for _, use := range doctorUse.FindAllStringSubmatch(text, -1) {
			for _, word := range strings.FieldsFunc(use[1], func(r rune) bool { return r == ' ' || r == '=' }) {
				name, isOption := strings.CutPrefix(word, "--")
				if !isOption {
					continue
				}
				options++
				if doctorCmd.Flags().Lookup(name) == nil {
					t.Errorf("the check data gives %q to gaia doctor, which has no such flag: %s", word, text)
				}
			}
		}
	}
	if options == 0 {
		t.Fatal("no option of gaia doctor was found in the check data")
	}
}
