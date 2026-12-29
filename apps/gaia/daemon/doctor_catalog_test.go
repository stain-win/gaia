package daemon

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"math/big"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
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
	for _, info := range first {
		for _, p := range info.Procedures {
			if len(p.Steps) > 0 {
				p.Steps[0].Text = "tampered"
			}
		}
	}

	again := CheckCatalog()
	if again[0].RemediationTemplates[0] == "tampered" || again[0].Summary == "tampered" {
		t.Error("editing the returned catalog changed what the next call returns")
	}
	for _, info := range again {
		for _, p := range info.Procedures {
			if len(p.Steps) > 0 && p.Steps[0].Text == "tampered" {
				t.Error("editing a returned procedure step changed what the next call returns")
			}
		}
	}
}

// procedurePlaceholders is the closed set of placeholders a procedure command
// may contain.
var procedurePlaceholders = map[string]bool{
	"<client-name>":  true,
	"<new-name>":     true,
	"<certs-dir>":    true,
	"<policy-file>":  true,
	"<secrets-file>": true,
}

// TestCheckCatalog_Procedures proves the lost-certificate procedure is on
// cert.valid alone and gives the steps in the order that works (D-26), that the
// revoked-client case follows it (D-22), and that both certificate checks say
// how to check a service's folder (D-21).
func TestCheckCatalog_Procedures(t *testing.T) {
	for _, id := range lockedCheckIDs {
		if id != CheckIDCertValid && id != CheckIDCertPermissions && len(catalogEntry(t, id).Procedures) != 0 {
			t.Errorf("%s has a procedure; only the certificate checks have one", id)
		}
	}

	procedures := catalogEntry(t, CheckIDCertValid).Procedures
	if len(procedures) != 3 {
		t.Fatalf("cert.valid has %d procedures, want 3", len(procedures))
	}
	p := procedures[0]
	if p.Title != "The client is registered and its certificate or key is lost" {
		t.Errorf("Title = %q", p.Title)
	}
	operatorFirst := "Ask the operator before you start: revoking cannot be undone, and a revoked name cannot be registered again. "
	if !strings.HasPrefix(p.When, operatorFirst) {
		t.Errorf("When does not start with %q: %s", operatorFirst, p.When)
	}
	for _, want := range []string{"with or without `--force`", "revoked name", "never used", "admin certificate", "`gaia policy list`"} {
		if !strings.Contains(p.When, want) {
			t.Errorf("When does not say %q: %s", want, p.When)
		}
	}

	wantSteps := []struct{ text, command string }{
		{"lost key", "gaia clients revoke <client-name>"},
		{"<new-name>/", "gaia clients register <new-name> -o <certs-dir> --policy <policy-file>"},
		{"belong to a client name", "gaia secrets import <secrets-file>"},
		{"restart", ""},
	}
	if len(p.Steps) != len(wantSteps) {
		t.Fatalf("steps = %d, want %d", len(p.Steps), len(wantSteps))
	}
	for i, step := range p.Steps {
		if step.Command != wantSteps[i].command {
			t.Errorf("step %d command = %q, want %q", i+1, step.Command, wantSteps[i].command)
		}
		if !strings.Contains(step.Text, wantSteps[i].text) {
			t.Errorf("step %d does not say %q: %s", i+1, wantSteps[i].text, step.Text)
		}
		for _, ph := range placeholderPattern.FindAllString(step.Command, -1) {
			if !procedurePlaceholders[ph] {
				t.Errorf("step %d uses placeholder %s outside the allowed set", i+1, ph)
			}
		}
	}

	// Revocation leaves admin access in place (revocation.go), so the step
	// that says a lost key is stopped has to say where it is not.
	if !strings.Contains(p.Steps[0].Text, "tls.admin_common_names") {
		t.Errorf("step 1 does not state the admin name limit: %s", p.Steps[0].Text)
	}

	all := p.When
	for _, step := range p.Steps {
		all += " " + step.Text + " " + step.Command
	}
	if strings.Contains(all, "create-client") {
		t.Errorf("the procedure offers the offline certificate command: %s", all)
	}

	// The second procedure points at steps of the first by number.
	revoked := procedures[1]
	wantRevoked := "The daemon answers `client has been revoked`. The revocation may be deliberate, " +
		"so ask the operator before you do anything else. If the operator wants the service back, " +
		"follow steps 2 to 4 above with a new name."
	if revoked.Title != "The client has been revoked" || revoked.When != wantRevoked || len(revoked.Steps) != 0 {
		t.Errorf("revoked procedure = %+v", revoked)
	}
	if len(p.Steps) != 4 || p.Steps[0].Command != "gaia clients revoke <client-name>" {
		t.Error("\"steps 2 to 4\" no longer means the steps after the revoke")
	}

	permissions := catalogEntry(t, CheckIDCertPermissions).Procedures
	if len(permissions) != 1 {
		t.Fatalf("cert.permissions has %d procedures, want 1", len(permissions))
	}
	for id, note := range map[string]Procedure{CheckIDCertValid: procedures[2], CheckIDCertPermissions: permissions[0]} {
		for _, want := range []string{"`gaia doctor --bundle <certs-dir>`", "Releases up to 0.0.2 do not have"} {
			if !strings.Contains(note.When, want) || len(note.Steps) != 0 {
				t.Errorf("%s bundle note = %+v, want %q and no steps", id, note, want)
			}
		}
	}
}

// TestCertMessages_SayARegisteredClientCannotBeRegisteredAgain covers the five
// results that print the register command (D-33): the message gains a sentence
// and the cert.valid page, and nothing else of the result changes.
func TestCertMessages_SayARegisteredClientCannotBeRegisteredAgain(t *testing.T) {
	saved := docsURLHost
	t.Cleanup(func() { docsURLHost = saved })
	docsURLHost = "https://docs.example.test"

	note := "; a client that is already registered, or an administrator, cannot be registered again: " +
		"see https://docs.example.test/troubleshooting/cert.valid"

	tmp := t.TempDir()
	write := func(name, content string, mode os.FileMode) string {
		t.Helper()
		path := filepath.Join(tmp, name)
		if err := os.WriteFile(path, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Fatal(err)
		}
		return path
	}
	garbage := write("garbage.crt", "not a certificate", 0o600)
	expired := filepath.Join(tmp, "expired.crt")
	writeTestCert(t, expired, time.Now().Add(-48*time.Hour), time.Now().Add(-24*time.Hour))
	missing := filepath.Join(tmp, "missing", "gaia_client")
	// A path below a regular file cannot be inspected: stat fails with ENOTDIR.
	belowFile := filepath.Join(write("plain", "x", 0o600), "gaia_client.key")

	register := func(path, suffix string) string {
		return "gaia clients register <name> -o " + quotePath(filepath.Dir(path)) + suffix
	}
	cases := []struct {
		label   string
		res     CheckResult
		start   string
		command string
		page    string
	}{
		{"no certificate", checkCertValid(missing + ".crt"), "no certificate at " + missing + ".crt", register(missing+".crt", ""), "cert.valid"},
		{"not parseable", checkCertValid(garbage), "certificate at " + garbage + " could not be parsed", register(garbage, " --force"), "cert.valid"},
		{"expired", checkCertValid(expired), "certificate at " + expired + " expired on ", register(expired, " --force"), "cert.valid"},
		{"key not inspectable", checkCertPermissions(belowFile, "linux"), "could not inspect key file " + belowFile + ": ", register(belowFile, ""), "cert.permissions"},
		{"no key file", checkCertPermissions(missing+".key", "linux"), "no key file at " + missing + ".key", register(missing+".key", ""), "cert.permissions"},
	}
	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			if tc.res.Status != CheckFail || tc.res.Remediation == nil {
				t.Fatalf("result = %+v, want a failure with a remediation", tc.res)
			}
			if !strings.HasPrefix(tc.res.Message, tc.start) {
				t.Errorf("message = %q, want it to start with %q", tc.res.Message, tc.start)
			}
			if !strings.HasSuffix(tc.res.Message, note) || strings.Count(tc.res.Message, "cannot be registered again") != 1 {
				t.Errorf("message = %q, want it to end with %q once", tc.res.Message, note)
			}
			if strings.ContainsAny(tc.res.Message, "\r\n") {
				t.Errorf("message spans lines: %q", tc.res.Message)
			}
			if tc.res.Remediation.Command != tc.command {
				t.Errorf("command = %q, want %q", tc.res.Remediation.Command, tc.command)
			}
			if want := "https://docs.example.test/troubleshooting/" + tc.page; tc.res.Remediation.DocsURL != want {
				t.Errorf("docs_url = %q, want %q", tc.res.Remediation.DocsURL, want)
			}
		})
	}

	valid := filepath.Join(tmp, "valid.crt")
	writeTestCert(t, valid, time.Now().Add(-time.Hour), time.Now().Add(365*24*time.Hour))
	for label, res := range map[string]CheckResult{
		"valid certificate": checkCertValid(valid),
		"loose key":         checkCertPermissions(write("loose.key", "key", 0o644), "linux"),
		"owner-only key":    checkCertPermissions(write("tight.key", "key", 0o600), "linux"),
		"skipped":           checkCertPermissions(missing+".key", "windows"),
	} {
		if strings.Contains(res.Message, "registered") {
			t.Errorf("%s: message = %q, want it unchanged", label, res.Message)
		}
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

// writeTestCert writes a self-signed certificate valid from notBefore to
// notAfter.
func writeTestCert(t *testing.T, path string, notBefore, notAfter time.Time) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "svc"},
		NotBefore:    notBefore,
		NotAfter:     notAfter,
	}
	der, err := x509.CreateCertificate(rand.Reader, &template, &template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o600); err != nil {
		t.Fatal(err)
	}
}
