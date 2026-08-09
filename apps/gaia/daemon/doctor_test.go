package daemon

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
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
