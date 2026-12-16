package daemon

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/audit"
	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/internal/grpcclient"
	"github.com/stain-win/gaia/apps/gaia/policy"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

// bareConfig returns a Config pointed at an empty temp directory, so every
// local check runs against a machine with no certificates at all.
func bareConfig(t *testing.T) *config.Config {
	t.Helper()
	dir := t.TempDir()
	cfg := config.NewDefaultConfig()
	cfg.TLS.CertsDirectory = dir
	return cfg
}

// TestRunChecks_OrderIsStable asserts RunChecks returns identical id
// sequences across repeated calls on identical input (must_haves.truths:
// "a fixed, documented order that does not vary between runs").
func TestRunChecks_OrderIsStable(t *testing.T) {
	cfg := bareConfig(t)

	first := RunChecks(context.Background(), DoctorOptions{Config: cfg})
	second := RunChecks(context.Background(), DoctorOptions{Config: cfg})

	if len(first) != len(second) {
		t.Fatalf("result count changed between runs: %d vs %d", len(first), len(second))
	}
	for i := range first {
		if first[i].ID != second[i].ID {
			t.Errorf("id at position %d changed: %q vs %q", i, first[i].ID, second[i].ID)
		}
	}
}

// TestRunChecks_BareMachine asserts that on a machine with no certificates
// at all, every registered check runs, the result set is non-empty, and no
// check reports pass (D-22, must_haves.truths, must_haves.prohibitions).
func TestRunChecks_BareMachine(t *testing.T) {
	cfg := bareConfig(t)

	results := RunChecks(context.Background(), DoctorOptions{Config: cfg})

	if len(results) == 0 {
		t.Fatal("expected a non-empty result set")
	}
	if len(results) != len(checks) {
		t.Fatalf("expected one result per registered check: got %d, want %d", len(results), len(checks))
	}
	for _, r := range results {
		if r.Status == CheckPass {
			t.Errorf("expected no pass results on a bare machine, got pass for %q", r.ID)
		}
	}
}

// TestRunChecks_NilConfigDoesNotPanic asserts RunChecks tolerates a nil
// Config (D-22 — doctor must work before init, with no config file loaded
// at all) and still returns one result per registered check with a
// non-empty id.
func TestRunChecks_NilConfigDoesNotPanic(t *testing.T) {
	results := RunChecks(context.Background(), DoctorOptions{})

	if len(results) != len(checks) {
		t.Fatalf("expected %d results, got %d", len(checks), len(results))
	}
	for _, r := range results {
		if r.ID == "" {
			t.Error("found empty ID in nil-config run")
		}
	}
}

// TestCheckResults_AlwaysHaveIDAndRemediation asserts no result has an
// empty id, and no failing result has a nil Remediation.
func TestCheckResults_AlwaysHaveIDAndRemediation(t *testing.T) {
	cfg := bareConfig(t)

	results := RunChecks(context.Background(), DoctorOptions{Config: cfg})
	for _, r := range results {
		if r.ID == "" {
			t.Error("found a result with an empty ID")
		}
		if r.Status == CheckFail && r.Remediation == nil {
			t.Errorf("check %q failed but has a nil Remediation", r.ID)
		}
	}
}

// TestRunChecks_CertValidFailsWithAbsolutePathAndRemediation covers the
// cert.valid behavior row: on a machine with no certificate, the check
// fails, names the absolute path it looked at, and carries a copy-exact
// remediation command.
func TestRunChecks_CertValidFailsWithAbsolutePathAndRemediation(t *testing.T) {
	cfg := bareConfig(t)

	results := RunChecks(context.Background(), DoctorOptions{Config: cfg})
	result := findResult(t, results, CheckIDCertValid)

	if result.Status != CheckFail {
		t.Errorf("expected fail, got %s", result.Status)
	}
	wantPath, err := filepath.Abs(filepath.Join(cfg.TLS.CertsDirectory, cfg.GaiaClientCertFile))
	if err != nil {
		t.Fatalf("filepath.Abs: %v", err)
	}
	if !strings.Contains(result.Message, wantPath) {
		t.Errorf("expected message to name absolute path %q, got %q", wantPath, result.Message)
	}
	if result.Remediation == nil || result.Remediation.Command == "" {
		t.Error("expected a non-empty remediation command")
	}
	if result.Remediation != nil && result.Remediation.DocsURL == "" {
		t.Error("expected a non-empty remediation docs_url")
	}
	if result.Remediation != nil {
		assertRemediationMatchesCatalog(t, CheckIDCertValid, result.Remediation.Command)
	}
}

// TestRunChecks_CertPermissionsFailsOnLooseMode covers the cert.permissions
// behavior row: a key file with any bit beyond owner fails and the message
// states the actual octal mode.
func TestRunChecks_CertPermissionsFailsOnLooseMode(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "gaia_client.key")
	if err := os.WriteFile(keyPath, []byte("dummy"), 0644); err != nil {
		t.Fatalf("write key: %v", err)
	}
	if err := os.Chmod(keyPath, 0644); err != nil {
		t.Fatalf("chmod: %v", err)
	}

	result := checkCertPermissions(keyPath, "linux")

	if result.Status != CheckFail {
		t.Errorf("expected fail, got %s", result.Status)
	}
	if !strings.Contains(result.Message, "0644") {
		t.Errorf("expected message to state the actual octal mode, got %q", result.Message)
	}
	if result.Remediation == nil || result.Remediation.Command == "" {
		t.Error("expected a non-empty remediation command")
	}
	if result.Remediation != nil {
		assertRemediationMatchesCatalog(t, CheckIDCertPermissions, result.Remediation.Command)
	}
}

// TestRunChecks_CertPermissionsSkippedOnWindows covers the cert.permissions
// behavior row for Windows: skipped with a reason naming the platform
// limitation — never pass (T-04-05, must_haves.prohibitions).
func TestRunChecks_CertPermissionsSkippedOnWindows(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "gaia_client.key")
	if err := os.WriteFile(keyPath, []byte("dummy"), 0600); err != nil {
		t.Fatalf("write key: %v", err)
	}

	result := checkCertPermissions(keyPath, "windows")

	if result.Status != CheckSkipped {
		t.Errorf("expected skipped on windows, got %s", result.Status)
	}
	if result.Status == CheckPass {
		t.Fatal("must never report pass on windows")
	}
}

// assertNoUnquotedMetachars walks cmd left to right, toggling an in-quote
// flag on each single quote encountered, and fails if any of
// `; | & $ ( )`, a backtick, a double quote, `\n`, or `\r` occurs while
// unquoted. `<` and `>` are deliberately excluded — they belong to the
// pre-existing `<name>` / `<dir>` / `<policy-file>` placeholder convention
// locked by D-21 and are not caller-influenced (T-07-04, an accepted
// residual, not a gap this assertion exists to catch).
func assertNoUnquotedMetachars(t *testing.T, cmd string) {
	t.Helper()
	inQuote := false
	for _, r := range cmd {
		if r == '\'' {
			inQuote = !inQuote
			continue
		}
		if inQuote {
			continue
		}
		switch r {
		case ';', '|', '&', '$', '(', ')', '`', '"', '\n', '\r':
			t.Errorf("found unquoted metacharacter %q in command: %q", r, cmd)
		}
	}
}

// assertHostilePayloadNeverUnquoted asserts that if payload's exact bytes
// appear anywhere in cmd, they appear only inside a single-quoted span —
// i.e. quotePath wrapped the whole value rather than leaving the hostile
// substring exposed outside the quotes.
func assertHostilePayloadNeverUnquoted(t *testing.T, cmd, payload string) {
	t.Helper()
	idx := strings.Index(cmd, payload)
	if idx == -1 {
		// The payload's exact bytes are gone entirely (e.g. escaped) —
		// stronger than merely quoted, and therefore also safe.
		return
	}
	inQuote := false
	for _, r := range cmd[:idx] {
		if r == '\'' {
			inQuote = !inQuote
		}
	}
	if !inQuote {
		t.Errorf("hostile payload %q appears unquoted in command: %q", payload, cmd)
	}
}

// hostileKeyDir creates a real, on-disk directory named exactly
// hostileSegment (a single path component — POSIX permits any byte but '/'
// and NUL in a filename, so every hostile payload below is a legal
// directory name) under base, writes a loose-mode (0644) gaia_client.key
// inside it, and returns the directory's path. This is what lets a hostile
// certsDir table row actually reach cert.permissions' chmod remediation
// (rather than short-circuiting on "no key file at %s"): the key file must
// really exist, with a really-loose mode, at the exact path the hostile
// certsDir resolves to.
func hostileKeyDir(t *testing.T, base, hostileSegment string) string {
	t.Helper()
	dir := filepath.Join(base, hostileSegment)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("failed to create hostile-named directory %q: %v", dir, err)
	}
	keyPath := filepath.Join(dir, "gaia_client.key")
	if err := os.WriteFile(keyPath, []byte("dummy"), 0644); err != nil {
		t.Fatalf("write key: %v", err)
	}
	if err := os.Chmod(keyPath, 0644); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	return dir
}

// TestRemediationCommand_HostileCertsDirectory is the Task 1 tracer: proves
// the whole path — config's tls.certs_directory -> certPaths ->
// checkCertPermissions -> Remediation.Command -> RunChecks' result set — is
// inert against a hostile certs directory for the cert.permissions check
// specifically, before the same choke point (quotePath) is applied to the
// remaining path interpolations in Task 3.
func TestRemediationCommand_HostileCertsDirectory(t *testing.T) {
	base := t.TempDir()

	rows := []struct {
		name           string
		hostileSegment string
		hostilePayload string
	}{
		{name: "semicolon chain", hostileSegment: "certs; touch /tmp/gaia-pwned", hostilePayload: "touch /tmp/gaia-pwned"},
		{name: "pipe to shell", hostileSegment: "certs| sh", hostilePayload: "| sh"},
		{name: "command substitution dollar", hostileSegment: "certs$(id)", hostilePayload: "$(id)"},
		{name: "command substitution backtick", hostileSegment: "certs`id`", hostilePayload: "`id`"},
		{name: "embedded newline", hostileSegment: "certs\nid", hostilePayload: "\nid"},
		{name: "background ampersand", hostileSegment: "certs& id", hostilePayload: "& id"},
		{name: "benign path with a space", hostileSegment: "my certs"},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			dir := hostileKeyDir(t, base, row.hostileSegment)
			cfg := bareConfig(t)
			cfg.TLS.CertsDirectory = dir

			results := RunChecks(context.Background(), DoctorOptions{Config: cfg})
			result := findResult(t, results, CheckIDCertPermissions)

			if result.Status != CheckFail {
				t.Fatalf("expected fail (loose mode), got %s: %s", result.Status, result.Message)
			}
			if result.Remediation == nil || result.Remediation.Command == "" {
				t.Fatal("expected a non-empty remediation command")
			}
			assertNoUnquotedMetachars(t, result.Remediation.Command)
			if row.hostilePayload != "" {
				assertHostilePayloadNeverUnquoted(t, result.Remediation.Command, row.hostilePayload)
			} else if !strings.Contains(result.Remediation.Command, "gaia_client.key") {
				// The benign-with-a-space row: the fix must not simply drop
				// the path information, only quote it.
				t.Errorf("expected the quoted path to still be present in the command, got %q", result.Remediation.Command)
			}
		})
	}

	t.Run("ordinary path produces byte-identical output to before the change", func(t *testing.T) {
		dir := hostileKeyDir(t, base, "ordinary")
		cfg := bareConfig(t)
		cfg.TLS.CertsDirectory = dir

		results := RunChecks(context.Background(), DoctorOptions{Config: cfg})
		result := findResult(t, results, CheckIDCertPermissions)

		keyPath, err := filepath.Abs(filepath.Join(dir, "gaia_client.key"))
		if err != nil {
			t.Fatalf("filepath.Abs: %v", err)
		}
		want := fmt.Sprintf("chmod 600 %s", keyPath)
		if result.Remediation == nil || result.Remediation.Command != want {
			t.Errorf("expected byte-identical command %q, got %v", want, result.Remediation)
		}
	})

	t.Run("leading-dash path is quoted rather than passed as a bare flag", func(t *testing.T) {
		// certPaths always resolves keyPath through filepath.Abs, which on
		// every supported platform prepends the working directory (or a
		// drive root), so a real on-disk keyPath can never itself begin
		// with '-'. quotePath's exclusion of '-' from its first-character
		// class is defense for a value that is not reachable through
		// certPaths today but would be through any future caller that
		// interpolates a raw path — exercised directly against quotePath
		// since there is no way to construct this case end-to-end through
		// RunChecks.
		got := quotePath("-rf")
		if got == "-rf" {
			t.Errorf("expected a leading-dash path to be quoted, got it unquoted: %q", got)
		}
		if !strings.HasPrefix(got, "'") {
			t.Errorf("expected a leading-dash path to be single-quoted, got %q", got)
		}
	})
}

// TestRemediationCommand_NoInjection extends Task 1's tracer table across
// the entire RunChecks result set (not just cert.permissions), so a future
// check that interpolates a path without routing it through quotePath is
// caught here rather than only on the one check Task 1 proved. This is the
// gate that must hold after Task 3 routes checkCertValid's two remaining
// path interpolations and checkCertPermissions' "no key file" remediation
// through quotePath.
func TestRemediationCommand_NoInjection(t *testing.T) {
	base := t.TempDir()

	rows := []struct {
		name           string
		hostileSegment string
		hostilePayload string
	}{
		{name: "semicolon chain", hostileSegment: "certs; touch /tmp/gaia-pwned", hostilePayload: "touch /tmp/gaia-pwned"},
		{name: "pipe to shell", hostileSegment: "certs| sh", hostilePayload: "| sh"},
		{name: "command substitution dollar", hostileSegment: "certs$(id)", hostilePayload: "$(id)"},
		{name: "command substitution backtick", hostileSegment: "certs`id`", hostilePayload: "`id`"},
		{name: "embedded newline", hostileSegment: "certs\nid", hostilePayload: "\nid"},
		{name: "background ampersand", hostileSegment: "certs& id", hostilePayload: "& id"},
		{name: "benign path with a space", hostileSegment: "my certs"},
		{name: "ordinary path", hostileSegment: "ordinary"},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			dir := hostileKeyDir(t, base, row.hostileSegment)
			cfg := bareConfig(t)
			cfg.TLS.CertsDirectory = dir

			results := RunChecks(context.Background(), DoctorOptions{Config: cfg})
			for _, result := range results {
				if result.Remediation == nil {
					continue
				}
				assertNoUnquotedMetachars(t, result.Remediation.Command)
				if row.hostilePayload != "" {
					assertHostilePayloadNeverUnquoted(t, result.Remediation.Command, row.hostilePayload)
				}
			}
		})
	}
}

// TestPolicyAccess_HostileCommonName covers the identity choke point
// (safeIdentity, T-04-02) that guards both "gaia policy set" remediation
// call sites in policyAccessChecker.Run. It calls policySetRemediation
// directly rather than driving policyAccessChecker.Run end to end: the
// daemon's own GetPolicy RPC handler already validates req.ClientName via
// validation.ValidateClient before it could ever return the NotFound status
// this code path requires, so every hostile row would be intercepted by
// that server-side gate before reaching either "gaia policy set"
// Sprintf — a live round trip could only ever prove the server's guarantee,
// never this package's own client-side one. Testing policySetRemediation
// directly proves the choke point holds on its own terms, independent of
// what any particular server implementation does or does not validate,
// which is exactly the "future check cannot reintroduce the injection path
// by accident" property must_haves.truths calls for.
func TestPolicyAccess_HostileCommonName(t *testing.T) {
	rows := []struct {
		name           string
		identity       string
		hostilePayload string
		wantVerbatim   bool
	}{
		{name: "semicolon chain", identity: "svc-a; touch /tmp/gaia-pwned", hostilePayload: "touch /tmp/gaia-pwned"},
		{name: "pipe to shell", identity: "svc-a| sh", hostilePayload: "| sh"},
		{name: "command substitution dollar", identity: "$(id)", hostilePayload: "$(id)"},
		{name: "command substitution backtick", identity: "`id`", hostilePayload: "`id`"},
		{name: "embedded newline", identity: "svc-a\nid", hostilePayload: "\nid"},
		{name: "uppercase fails the name regex, not a metachar blacklist", identity: "Svc-A", hostilePayload: "Svc-A"},
		{name: "legitimate identity is interpolated verbatim", identity: "svc-a", wantVerbatim: true},
	}

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			remediation := policySetRemediation(row.identity)
			if remediation == nil || remediation.Command == "" {
				t.Fatal("expected a non-empty remediation command")
			}

			if row.wantVerbatim {
				want := fmt.Sprintf("gaia policy set %s <policy-file>", row.identity)
				if remediation.Command != want {
					t.Errorf("expected legitimate identity interpolated verbatim: got %q, want %q", remediation.Command, want)
				}
				return
			}

			if !strings.Contains(remediation.Command, identityPlaceholder) {
				t.Errorf("expected the placeholder %q in command, got %q", identityPlaceholder, remediation.Command)
			}
			if strings.Contains(remediation.Command, row.hostilePayload) {
				t.Errorf("hostile identity payload %q leaked into command: %q", row.hostilePayload, remediation.Command)
			}
		})
	}
}

func findResult(t *testing.T, results []CheckResult, id string) CheckResult {
	t.Helper()
	for _, r := range results {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("no result found for id %q", id)
	return CheckResult{}
}

// freeListenAddr reserves an ephemeral 127.0.0.1 port, releases it
// immediately, and returns its address. Used both for "reserved but nothing
// is listening there" (daemon-unreachable) scenarios and as the ListenAddr
// a real test daemon then binds to.
func freeListenAddr(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("failed to reserve a free port: %v", err)
	}
	addr := l.Addr().String()
	if err := l.Close(); err != nil {
		t.Fatalf("failed to release reserved port: %v", err)
	}
	return addr
}

// startTestDoctorDaemon spins up a real Daemon with a real gRPC listener and
// a full CA + server + admin-client certificate chain generated via the
// certs package (never a fixture PEM), so a doctor check dialing against the
// returned config genuinely exercises the mTLS path (Task 1's action text).
// The database is always initialized; unlock controls whether UnlockDB is
// also called before returning. Callers must defer stopAndWait(t, d,
// startErr) (from passphrase_test.go) to shut the daemon down cleanly.
func startTestDoctorDaemon(t *testing.T, passphrase string, unlock bool) (*Daemon, *config.Config, <-chan error) {
	t.Helper()

	tmpDir := t.TempDir()
	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = filepath.Join(tmpDir, "test_gaia.db")
	cfg.TLS.CertsDirectory = tmpDir
	cfg.Daemon.ListenAddr = freeListenAddr(t)

	d := NewDaemon(cfg)
	if err := d.InitializeDB(passphrase); err != nil {
		t.Fatalf("InitializeDB failed: %v", err)
	}

	createDummyCerts(t, tmpDir)
	if err := certs.GenerateServerCertificate(cfg, "localhost"); err != nil {
		t.Fatalf("GenerateServerCertificate failed: %v", err)
	}
	if err := certs.GenerateAdminClientCertificate(cfg, "gaia_client"); err != nil {
		t.Fatalf("GenerateAdminClientCertificate failed: %v", err)
	}

	startErr := make(chan error, 1)
	go func() { startErr <- d.Start(cfg) }()
	waitForStatus(t, d, "locked", startErr)

	if unlock {
		if err := d.UnlockDB(passphrase); err != nil {
			t.Fatalf("UnlockDB failed: %v", err)
		}
		waitForStatus(t, d, "unlocked", startErr)
	}

	return d, cfg, startErr
}

// TestDaemonReachableCheck covers the daemon.reachable behavior rows: no
// listener, missing client certificate files, and a real daemon reachable
// whether locked or unlocked.
func TestDaemonReachableCheck(t *testing.T) {
	t.Run("no daemon listening reports fail naming the address", func(t *testing.T) {
		tmpDir := t.TempDir()
		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = tmpDir
		cfg.Daemon.ListenAddr = freeListenAddr(t) // reserved then released; nothing listens here
		createDummyCerts(t, tmpDir)
		if err := certs.GenerateAdminClientCertificate(cfg, "gaia_client"); err != nil {
			t.Fatalf("GenerateAdminClientCertificate: %v", err)
		}

		result := daemonReachableChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckFail {
			t.Errorf("expected fail, got %s", result.Status)
		}
		if !strings.Contains(result.Message, cfg.Daemon.ListenAddr) {
			t.Errorf("expected message to name the address %q, got %q", cfg.Daemon.ListenAddr, result.Message)
		}
		if result.Remediation == nil || result.Remediation.Command == "" {
			t.Error("expected a non-empty remediation command")
		} else {
			assertRemediationMatchesCatalog(t, CheckIDDaemonReachable, result.Remediation.Command)
		}
	})

	t.Run("client certificate files missing surfaces the dial helper's error", func(t *testing.T) {
		tmpDir := t.TempDir()
		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = tmpDir // empty: no CA, no client cert/key at all
		cfg.Daemon.ListenAddr = "127.0.0.1:0"

		result := daemonReachableChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckFail {
			t.Errorf("expected fail, got %s", result.Status)
		}
		if !strings.Contains(result.Message, "not found") {
			t.Errorf("expected message to surface the missing-certificate-file error, got %q", result.Message)
		}
	})

	t.Run("daemon running and locked reports pass", func(t *testing.T) {
		d, cfg, startErr := startTestDoctorDaemon(t, "CorrectTestPassphrase123!", false)
		defer stopAndWait(t, d, startErr)

		result := daemonReachableChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckPass {
			t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
		}
	})

	t.Run("daemon running and unlocked reports pass", func(t *testing.T) {
		d, cfg, startErr := startTestDoctorDaemon(t, "CorrectTestPassphrase123!", true)
		defer stopAndWait(t, d, startErr)

		result := daemonReachableChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckPass {
			t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
		}
	})
}

// TestDatabaseUnlockedCheck covers the database.unlocked behavior rows: an
// unreachable daemon always yields skipped with the fixed reason string,
// never pass or fail; a locked daemon fails with a remediation naming both
// unlock paths; an unlocked daemon passes.
func TestDatabaseUnlockedCheck(t *testing.T) {
	t.Run("no daemon listening reports skipped with reason 'daemon unreachable'", func(t *testing.T) {
		tmpDir := t.TempDir()
		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = tmpDir
		cfg.Daemon.ListenAddr = freeListenAddr(t)
		createDummyCerts(t, tmpDir)
		if err := certs.GenerateAdminClientCertificate(cfg, "gaia_client"); err != nil {
			t.Fatalf("GenerateAdminClientCertificate: %v", err)
		}

		result := databaseUnlockedChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckSkipped {
			t.Errorf("expected skipped, got %s", result.Status)
		}
		if result.Message != reasonDaemonUnreachable {
			t.Errorf("expected reason %q, got %q", reasonDaemonUnreachable, result.Message)
		}
	})

	t.Run("client certificate files missing reports skipped with reason 'daemon unreachable'", func(t *testing.T) {
		tmpDir := t.TempDir()
		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = tmpDir
		cfg.Daemon.ListenAddr = "127.0.0.1:0"

		result := databaseUnlockedChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckSkipped {
			t.Errorf("expected skipped, got %s", result.Status)
		}
		if result.Message != reasonDaemonUnreachable {
			t.Errorf("expected reason %q, got %q", reasonDaemonUnreachable, result.Message)
		}
	})

	t.Run("daemon running and locked reports fail with remediation naming both unlock paths", func(t *testing.T) {
		d, cfg, startErr := startTestDoctorDaemon(t, "CorrectTestPassphrase123!", false)
		defer stopAndWait(t, d, startErr)

		result := databaseUnlockedChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckFail {
			t.Errorf("expected fail, got %s", result.Status)
		}
		if result.Remediation == nil {
			t.Fatal("expected a remediation")
		}
		if !strings.Contains(result.Remediation.Command, "GAIA_PASSPHRASE_FILE") {
			t.Errorf("expected remediation to name the non-interactive unlock path, got %q", result.Remediation.Command)
		}
		if !strings.Contains(result.Remediation.Command, "gaia unlock") {
			t.Errorf("expected remediation to name the interactive unlock path, got %q", result.Remediation.Command)
		}
		assertRemediationMatchesCatalog(t, CheckIDDatabaseUnlocked, result.Remediation.Command)
	})

	t.Run("daemon running and unlocked reports pass", func(t *testing.T) {
		d, cfg, startErr := startTestDoctorDaemon(t, "CorrectTestPassphrase123!", true)
		defer stopAndWait(t, d, startErr)

		result := databaseUnlockedChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckPass {
			t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
		}
	})
}

// startTestDoctorDaemonWithAudit is startTestDoctorDaemon plus a file-backed
// audit logger enabled for both requests and responses, so
// TestPolicyAccessCheck's attribution subtest can read back real audit
// entries and assert on the diagnostic origin marker.
func startTestDoctorDaemonWithAudit(t *testing.T, passphrase string) (*Daemon, *config.Config, <-chan error, string) {
	t.Helper()

	tmpDir := t.TempDir()
	auditPath := filepath.Join(tmpDir, "audit.log")

	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = filepath.Join(tmpDir, "test_gaia.db")
	cfg.TLS.CertsDirectory = tmpDir
	cfg.Daemon.ListenAddr = freeListenAddr(t)
	cfg.Audit.Enabled = true
	cfg.Audit.LogRequest = true
	cfg.Audit.LogResponse = true
	cfg.Audit.Backends = []config.AuditBackendConfig{{Type: "file", Path: auditPath}}

	d := NewDaemon(cfg)
	if err := d.InitializeDB(passphrase); err != nil {
		t.Fatalf("InitializeDB failed: %v", err)
	}

	createDummyCerts(t, tmpDir)
	if err := certs.GenerateServerCertificate(cfg, "localhost"); err != nil {
		t.Fatalf("GenerateServerCertificate failed: %v", err)
	}
	if err := certs.GenerateAdminClientCertificate(cfg, "gaia_client"); err != nil {
		t.Fatalf("GenerateAdminClientCertificate failed: %v", err)
	}

	startErr := make(chan error, 1)
	go func() { startErr <- d.Start(cfg) }()
	waitForStatus(t, d, "locked", startErr)

	if err := d.UnlockDB(passphrase); err != nil {
		t.Fatalf("UnlockDB failed: %v", err)
	}
	waitForStatus(t, d, "unlocked", startErr)

	return d, cfg, startErr, auditPath
}

// readAuditEntries parses a JSON-lines audit log file into loosely-typed
// entries, tolerant of a file that does not exist yet (returns nil, nil).
func readAuditEntries(t *testing.T, path string) []map[string]any {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatalf("failed to read audit log %s: %v", path, err)
	}

	var entries []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if line == "" {
			continue
		}
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("failed to parse audit log line %q: %v", line, err)
		}
		entries = append(entries, entry)
	}
	return entries
}

// TestPolicyAccessCheck covers every policy.access behavior row: permitted,
// no policy, policy that denies the capability, unreachable, locked,
// --client targeting a different identity than the caller's own, and the
// paired attribution subtest distinguishing a marked diagnostic probe from
// an unmarked ordinary call in the audit trail.
func TestPolicyAccessCheck(t *testing.T) {
	const passphrase = "CorrectTestPassphrase123!"

	t.Run("daemon unreachable reports skipped with reason 'daemon unreachable'", func(t *testing.T) {
		tmpDir := t.TempDir()
		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = tmpDir
		cfg.Daemon.ListenAddr = freeListenAddr(t)
		createDummyCerts(t, tmpDir)
		if err := certs.GenerateAdminClientCertificate(cfg, "gaia_client"); err != nil {
			t.Fatalf("GenerateAdminClientCertificate: %v", err)
		}

		result := policyAccessChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckSkipped {
			t.Errorf("expected skipped, got %s", result.Status)
		}
		if result.Message != reasonDaemonUnreachable {
			t.Errorf("expected reason %q, got %q", reasonDaemonUnreachable, result.Message)
		}
	})

	t.Run("daemon reachable but locked reports skipped naming the locked state", func(t *testing.T) {
		d, cfg, startErr := startTestDoctorDaemon(t, passphrase, false)
		defer stopAndWait(t, d, startErr)

		result := policyAccessChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckSkipped {
			t.Errorf("expected skipped, got %s: %s", result.Status, result.Message)
		}
		if !strings.Contains(result.Message, "locked") {
			t.Errorf("expected message to name the locked state, got %q", result.Message)
		}
	})

	t.Run("caller has no policy at all reports fail naming a remediation", func(t *testing.T) {
		d, cfg, startErr := startTestDoctorDaemon(t, passphrase, true)
		defer stopAndWait(t, d, startErr)
		// gaia_client (the caller's own identity, per GenerateAdminClientCertificate
		// above) has no policy set anywhere in this subtest.

		result := policyAccessChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckFail {
			t.Errorf("expected fail, got %s: %s", result.Status, result.Message)
		}
		if !strings.Contains(result.Message, "no policy") {
			t.Errorf("expected message to state no policy was found, got %q", result.Message)
		}
		if result.Remediation == nil || result.Remediation.Command == "" {
			t.Error("expected a non-empty remediation naming the command that sets a policy")
		} else {
			assertRemediationMatchesCatalog(t, CheckIDPolicyAccess, result.Remediation.Command)
		}
	})

	t.Run("caller has a policy that denies the probe reports fail naming the missing capability", func(t *testing.T) {
		d, cfg, startErr := startTestDoctorDaemon(t, passphrase, true)
		defer stopAndWait(t, d, startErr)

		if err := d.policyStore.SetPolicy(policy.Policy{
			ClientName: "gaia_client",
			Rules: []policy.PolicyRule{
				{Path: "common/*", Capabilities: []policy.Capability{policy.CapabilityRead}},
			},
		}); err != nil {
			t.Fatalf("SetPolicy failed: %v", err)
		}

		result := policyAccessChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckFail {
			t.Errorf("expected fail, got %s: %s", result.Status, result.Message)
		}
		if !strings.Contains(result.Message, "list") {
			t.Errorf("expected message to name the missing 'list' capability, got %q", result.Message)
		}
	})

	t.Run("caller has a policy permitting list reports pass naming the diagnosed identity", func(t *testing.T) {
		d, cfg, startErr := startTestDoctorDaemon(t, passphrase, true)
		defer stopAndWait(t, d, startErr)

		if err := d.policyStore.SetPolicy(policy.Policy{
			ClientName: "gaia_client",
			Rules: []policy.PolicyRule{
				{Path: "common/*", Capabilities: []policy.Capability{policy.CapabilityRead, policy.CapabilityList}},
			},
		}); err != nil {
			t.Fatalf("SetPolicy failed: %v", err)
		}

		result := policyAccessChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})

		if result.Status != CheckPass {
			t.Errorf("expected pass, got %s: %s", result.Status, result.Message)
		}
		if !strings.Contains(result.Message, "gaia_client") {
			t.Errorf("expected message to name the diagnosed identity, got %q", result.Message)
		}
	})

	t.Run("--client targets the named client instead of the caller's own identity", func(t *testing.T) {
		d, cfg, startErr := startTestDoctorDaemon(t, passphrase, true)
		defer stopAndWait(t, d, startErr)

		// RegisterClient auto-applies CreateDefaultPolicy, which grants
		// read+list on common/* and svc-a/* — svc-a should pass without any
		// explicit SetPolicy call, while gaia_client (the caller's own
		// identity, untouched in this subtest) has no policy at all.
		if err := d.RegisterClient("svc-a"); err != nil {
			t.Fatalf("RegisterClient failed: %v", err)
		}

		named := policyAccessChecker{}.Run(context.Background(), DoctorOptions{Config: cfg, ClientName: "svc-a"})
		if named.Status != CheckPass {
			t.Errorf("expected --client svc-a to pass, got %s: %s", named.Status, named.Message)
		}
		if !strings.Contains(named.Message, "svc-a") {
			t.Errorf("expected message to name svc-a, got %q", named.Message)
		}

		self := policyAccessChecker{}.Run(context.Background(), DoctorOptions{Config: cfg})
		if self.Status != CheckFail {
			t.Errorf("expected the caller's own identity (no --client) to fail (no policy), got %s: %s", self.Status, self.Message)
		}
	})

	t.Run("a marked probe and an unmarked ordinary call are distinguishable in the audit trail", func(t *testing.T) {
		d, cfg, startErr, auditPath := startTestDoctorDaemonWithAudit(t, passphrase)
		defer stopAndWait(t, d, startErr)

		if err := d.policyStore.SetPolicy(policy.Policy{
			ClientName: "gaia_client",
			Rules: []policy.PolicyRule{
				{Path: "common/*", Capabilities: []policy.Capability{policy.CapabilityRead, policy.CapabilityList}},
			},
		}); err != nil {
			t.Fatalf("SetPolicy failed: %v", err)
		}

		// The diagnostic probe: policy.access's own Run, attributed.
		if result := (policyAccessChecker{}).Run(context.Background(), DoctorOptions{Config: cfg}); result.Status != CheckPass {
			t.Fatalf("expected the probe itself to pass, got %s: %s", result.Status, result.Message)
		}

		// An ordinary, unmarked admin call for comparison — no diagnostic
		// metadata attached, so the interceptor must not mark its entry.
		conn, err := grpcclient.NewAdminConnection(cfg, nil)
		if err != nil {
			t.Fatalf("NewAdminConnection failed: %v", err)
		}
		if _, err := pb.NewGaiaAdminClient(conn).GetStatus(context.Background(), &pb.GetStatusRequest{}); err != nil {
			t.Fatalf("ordinary GetStatus call failed: %v", err)
		}
		_ = conn.Close()

		entries := readAuditEntries(t, auditPath)
		if len(entries) == 0 {
			t.Fatal("expected at least one audit entry to have been written")
		}

		var sawMarked, sawUnmarkedOrdinary bool
		for _, e := range entries {
			op, _ := e["request"].(map[string]any)["operation"].(string)
			origin, _ := e["origin"].(string)
			switch {
			case strings.HasSuffix(op, "/GetPolicy") && origin == audit.OriginDiagnostic:
				sawMarked = true
			case strings.HasSuffix(op, "/GetStatus") && origin == "":
				sawUnmarkedOrdinary = true
			}
		}

		if !sawMarked {
			t.Errorf("expected at least one GetPolicy audit entry carrying origin=%q, entries: %+v", audit.OriginDiagnostic, entries)
		}
		if !sawUnmarkedOrdinary {
			t.Errorf("expected at least one ordinary GetStatus audit entry with no origin marker, entries: %+v", entries)
		}
	})
}
