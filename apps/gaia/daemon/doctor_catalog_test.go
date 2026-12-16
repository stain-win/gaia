package daemon

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// lockedCheckIDs is the published, ordered five-check contract (01-04 Task 1
// checkpoint). The catalog is generated documentation for exactly these ids.
var lockedCheckIDs = []string{
	CheckIDDaemonReachable,
	CheckIDDatabaseUnlocked,
	CheckIDCertValid,
	CheckIDCertPermissions,
	CheckIDPolicyAccess,
}

// templatePlaceholders is the closed set of placeholders a remediation
// template may contain. A template never carries a real path, host or value:
// it is published on a public docs page.
var templatePlaceholders = map[string]bool{
	"<name>":        true,
	"<certs-dir>":   true,
	"<key-file>":    true,
	"<client-name>": true,
	"<policy-file>": true,
	"<0600-file>":   true,
}

var placeholderPattern = regexp.MustCompile(`<[^<>]*>`)

// templatePrefix is the literal text of a template before its first
// placeholder, right-trimmed. A command a check emits must begin with it.
func templatePrefix(tmpl string) string {
	if i := strings.Index(tmpl, "<"); i >= 0 {
		return strings.TrimRight(tmpl[:i], " ")
	}
	return tmpl
}

// shellWord matches one shell word as the doctor builds it: a bare token, or a
// POSIX single-quoted string (quotePath's output for an unusual path).
const shellWord = `(?:'(?:[^']|'\\'')*'|\S+)`

// templateShape compiles a template into an anchored pattern: literal text
// stays literal and every placeholder stands for one shell word.
func templateShape(t *testing.T, tmpl string) *regexp.Regexp {
	t.Helper()
	var b strings.Builder
	b.WriteString("^")
	last := 0
	for _, loc := range placeholderPattern.FindAllStringIndex(tmpl, -1) {
		b.WriteString(regexp.QuoteMeta(tmpl[last:loc[0]]))
		b.WriteString(shellWord)
		last = loc[1]
	}
	b.WriteString(regexp.QuoteMeta(tmpl[last:]))
	b.WriteString("$")
	re, err := regexp.Compile(b.String())
	if err != nil {
		t.Fatalf("template %q does not compile to a pattern: %v", tmpl, err)
	}
	return re
}

func catalogEntry(t *testing.T, id string) CheckInfo {
	t.Helper()
	for _, info := range CheckCatalog() {
		if info.ID == id {
			return info
		}
	}
	t.Fatalf("CheckCatalog has no entry for %q", id)
	return CheckInfo{}
}

// assertRemediationMatchesCatalog fails unless command begins with the literal
// prefix of one of the check's published templates. It is the guard that keeps
// a documentation page from showing a fix the binary would not print.
func assertRemediationMatchesCatalog(t *testing.T, id, command string) {
	t.Helper()
	info := catalogEntry(t, id)
	for _, tmpl := range info.RemediationTemplates {
		if strings.HasPrefix(command, templatePrefix(tmpl)) {
			return
		}
	}
	t.Errorf("%s emitted %q, which begins with none of its templates %q", id, command, info.RemediationTemplates)
}

// TestCheckCatalog proves the catalog is the registry, in order, and that every
// entry carries the documentation a troubleshooting page is built from.
func TestCheckCatalog(t *testing.T) {
	catalog := CheckCatalog()

	var got []string
	for _, info := range catalog {
		got = append(got, info.ID)
	}
	if strings.Join(got, ",") != strings.Join(lockedCheckIDs, ",") {
		t.Fatalf("catalog ids = %v, want the locked five in order %v", got, lockedCheckIDs)
	}

	var registry []string
	for _, c := range checks {
		registry = append(registry, c.ID())
	}
	if strings.Join(got, ",") != strings.Join(registry, ",") {
		t.Errorf("catalog ids = %v, registry ids = %v: the catalog must be built from the registry", got, registry)
	}

	for _, info := range catalog {
		t.Run(info.ID, func(t *testing.T) {
			if strings.TrimSpace(info.Summary) == "" {
				t.Fatal("Summary is empty")
			}
			if strings.ContainsAny(info.Summary, "\r\n") {
				t.Errorf("Summary spans lines: %q", info.Summary)
			}
			if !strings.HasSuffix(info.Summary, ".") {
				t.Errorf("Summary is not a sentence ending in a full stop: %q", info.Summary)
			}
			if len(info.RemediationTemplates) == 0 {
				t.Fatal("no remediation templates")
			}
			for _, tmpl := range info.RemediationTemplates {
				if strings.TrimSpace(tmpl) == "" {
					t.Errorf("empty template in %q", info.RemediationTemplates)
				}
				for _, ph := range placeholderPattern.FindAllString(tmpl, -1) {
					if !templatePlaceholders[ph] {
						t.Errorf("template %q uses placeholder %s outside the allowed set", tmpl, ph)
					}
				}
				if strings.Contains(tmpl, "/") && !strings.Contains(tmpl, "<") {
					t.Errorf("template %q names a literal path; use a placeholder", tmpl)
				}
			}
		})
	}
}

// TestCheckCatalog_IsACopy proves a caller cannot alter the registry's
// documentation by editing what CheckCatalog returns.
func TestCheckCatalog_IsACopy(t *testing.T) {
	first := CheckCatalog()
	if len(first) == 0 || len(first[0].RemediationTemplates) == 0 {
		t.Fatal("catalog is empty")
	}
	first[0].RemediationTemplates[0] = "tampered"
	first[0].Summary = "tampered"

	again := CheckCatalog()
	if again[0].RemediationTemplates[0] == "tampered" || again[0].Summary == "tampered" {
		t.Error("editing the returned catalog changed what the next call returns")
	}
}

// TestRemediationTemplatePrefixes drives every remediation branch of every
// check, then proves both directions: each command a check emits begins with
// one of its templates' literal prefixes, and each template is the shape of at
// least one emitted command, so the page can neither omit nor invent a fix.
func TestRemediationTemplatePrefixes(t *testing.T) {
	emitted := map[string][]string{}
	record := func(res CheckResult) {
		t.Helper()
		if res.Status != CheckFail || res.Remediation == nil {
			t.Fatalf("driver for %s did not produce a failing result with a remediation: %+v", res.ID, res)
		}
		emitted[res.ID] = append(emitted[res.ID], res.Remediation.Command)
	}

	tmp := t.TempDir()
	cfg := bareConfig(t)

	// daemon.reachable: the shared dial failed.
	record(daemonReachableChecker{}.Run(context.Background(), DoctorOptions{
		Config: cfg,
		runCtx: &runContext{address: "127.0.0.1:0", dialErr: errors.New("connection refused")},
	}))

	// database.unlocked: the daemon answered "locked".
	record(databaseUnlockedChecker{}.Run(context.Background(), DoctorOptions{
		Config: cfg,
		runCtx: &runContext{address: "127.0.0.1:0", status: "locked"},
	}))

	// cert.valid: missing certificate, then an unparseable one.
	record(checkCertValid(filepath.Join(tmp, "missing", "gaia_client.crt")))
	garbage := filepath.Join(tmp, "garbage.crt")
	if err := os.WriteFile(garbage, []byte("not a certificate"), 0o600); err != nil {
		t.Fatal(err)
	}
	record(checkCertValid(garbage))

	// cert.permissions: no key file, then a key readable by others.
	record(checkCertPermissions(filepath.Join(tmp, "missing", "gaia_client.key"), "linux"))
	loose := filepath.Join(tmp, "loose.key")
	if err := os.WriteFile(loose, []byte("key"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(loose, 0o644); err != nil {
		t.Fatal(err)
	}
	record(checkCertPermissions(loose, "linux"))

	// policy.access: the caller's own certificate cannot be read (no
	// connection is needed to reach that branch), then a missing policy.
	record(policyAccessChecker{}.Run(context.Background(), DoctorOptions{
		Config: cfg,
		runCtx: &runContext{address: "127.0.0.1:0", status: "unlocked"},
	}))
	res := CheckResult{ID: CheckIDPolicyAccess, Status: CheckFail, Remediation: policySetRemediation("svc-a")}
	record(res)

	for _, id := range lockedCheckIDs {
		info := catalogEntry(t, id)
		t.Run(info.ID, func(t *testing.T) {
			cmds := emitted[info.ID]
			if len(cmds) == 0 {
				t.Fatalf("no driver emitted a remediation for %s", info.ID)
			}
			for _, cmd := range cmds {
				assertRemediationMatchesCatalog(t, info.ID, cmd)
			}
			for _, tmpl := range info.RemediationTemplates {
				shape := templateShape(t, tmpl)
				matched := false
				for _, cmd := range cmds {
					if shape.MatchString(cmd) {
						matched = true
						break
					}
				}
				if !matched {
					t.Errorf("template %q is the shape of no command %s emitted (emitted: %q)", tmpl, info.ID, cmds)
				}
			}
		})
	}
}
