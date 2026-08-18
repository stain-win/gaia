package certs

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// TestInspectCertificate covers every row of 01-04-PLAN.md Task 2's behavior
// block for InspectCertificate. Test certificates are generated with this
// package's own (unexported) generation helpers rather than embedded fixture
// PEM blobs, per the plan's action text.
func TestInspectCertificate(t *testing.T) {
	caKey, caCert, err := generateCA("Test CA", 3650)
	if err != nil {
		t.Fatalf("generateCA: %v", err)
	}

	t.Run("missing path reports absence, not an error", func(t *testing.T) {
		dir := t.TempDir()
		info, err := InspectCertificate(filepath.Join(dir, "missing.crt"))
		if err != nil {
			t.Fatalf("expected no error for a missing file, got %v", err)
		}
		if info.Exists {
			t.Error("expected Exists false")
		}
		if info.Parsed {
			t.Error("expected Parsed false")
		}
	})

	t.Run("non-certificate PEM reports exists true, parsed false, and an error", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "garbage.crt")
		if err := os.WriteFile(path, []byte("not a certificate at all"), 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		info, err := InspectCertificate(path)
		if err == nil {
			t.Fatal("expected a parse error")
		}
		if !info.Exists {
			t.Error("expected Exists true")
		}
		if info.Parsed {
			t.Error("expected Parsed false")
		}
	})

	t.Run("valid in-date certificate reports parsed, not expired, NotAfter set", func(t *testing.T) {
		certPEM, _, err := generateClientCertData("valid-client", caCert, caKey, 365)
		if err != nil {
			t.Fatalf("generateClientCertData: %v", err)
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "valid.crt")
		if err := os.WriteFile(path, certPEM, 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		info, err := InspectCertificate(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !info.Exists || !info.Parsed {
			t.Fatalf("expected Exists and Parsed true, got %+v", info)
		}
		if info.Expired {
			t.Error("expected Expired false")
		}
		if info.ExpiringSoon {
			t.Error("expected ExpiringSoon false")
		}
		if info.NotAfter.IsZero() {
			t.Error("expected NotAfter to be set")
		}
	})

	t.Run("certificate expiring in under 30 days reports ExpiringSoon", func(t *testing.T) {
		certPEM, _, err := generateClientCertData("soon-client", caCert, caKey, 10)
		if err != nil {
			t.Fatalf("generateClientCertData: %v", err)
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "soon.crt")
		if err := os.WriteFile(path, certPEM, 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		info, err := InspectCertificate(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !info.ExpiringSoon {
			t.Error("expected ExpiringSoon true")
		}
		if info.Expired {
			t.Error("expected Expired false")
		}
	})

	t.Run("expired certificate reports Expired true", func(t *testing.T) {
		certPEM, _, err := generateClientCertData("expired-client", caCert, caKey, -1)
		if err != nil {
			t.Fatalf("generateClientCertData: %v", err)
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "expired.crt")
		if err := os.WriteFile(path, certPEM, 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		info, err := InspectCertificate(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !info.Expired {
			t.Error("expected Expired true")
		}
	})

	t.Run("reports file mode and platform mode-enforcement", func(t *testing.T) {
		certPEM, _, err := generateClientCertData("mode-client", caCert, caKey, 365)
		if err != nil {
			t.Fatalf("generateClientCertData: %v", err)
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "mode.crt")
		if err := os.WriteFile(path, certPEM, 0640); err != nil {
			t.Fatalf("write: %v", err)
		}
		// os.WriteFile's requested mode is subject to the process umask; force
		// the exact mode afterward so this assertion is umask-independent.
		if err := os.Chmod(path, 0640); err != nil {
			t.Fatalf("chmod: %v", err)
		}
		info, err := InspectCertificate(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		wantEnforced := runtime.GOOS != "windows"
		if info.ModeEnforced != wantEnforced {
			t.Errorf("expected ModeEnforced=%v, got %v", wantEnforced, info.ModeEnforced)
		}
		if runtime.GOOS != "windows" && info.Mode != 0640 {
			t.Errorf("expected Mode 0640, got %o", info.Mode)
		}
	})
}

// TestInspectFileMetadata covers InspectFileMetadata (T-04-01): the
// metadata-only stat path checkCertPermissions must use instead of
// InspectCertificate, so a private key file's contents are never read.
func TestInspectFileMetadata(t *testing.T) {
	t.Run("missing path reports absence, not an error", func(t *testing.T) {
		dir := t.TempDir()
		info, err := InspectFileMetadata(filepath.Join(dir, "missing.key"))
		if err != nil {
			t.Fatalf("expected no error for a missing file, got %v", err)
		}
		if info.Exists {
			t.Error("expected Exists false")
		}
	})

	t.Run("existing file reports mode and platform mode-enforcement", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "gaia_client.key")
		if err := os.WriteFile(path, []byte("dummy key bytes"), 0600); err != nil {
			t.Fatalf("write: %v", err)
		}
		// os.WriteFile's requested mode is subject to the process umask;
		// force the exact mode afterward so this assertion is
		// umask-independent.
		if err := os.Chmod(path, 0600); err != nil {
			t.Fatalf("chmod: %v", err)
		}

		info, err := InspectFileMetadata(path)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !info.Exists {
			t.Fatal("expected Exists true")
		}
		wantEnforced := runtime.GOOS != "windows"
		if info.ModeEnforced != wantEnforced {
			t.Errorf("expected ModeEnforced=%v, got %v", wantEnforced, info.ModeEnforced)
		}
		if runtime.GOOS != "windows" && info.Mode != 0600 {
			t.Errorf("expected Mode 0600, got %o", info.Mode)
		}
	})

	t.Run("a file that is not a certificate at all still reports correct metadata", func(t *testing.T) {
		// Proves the metadata path never attempts a parse: arbitrary,
		// non-PEM, non-certificate bytes must not produce an error or
		// affect Exists/Mode.
		dir := t.TempDir()
		path := filepath.Join(dir, "not-a-cert")
		if err := os.WriteFile(path, []byte{0x00, 0xFF, 0x01, 0x02, 0x03}, 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		if err := os.Chmod(path, 0644); err != nil {
			t.Fatalf("chmod: %v", err)
		}

		info, err := InspectFileMetadata(path)
		if err != nil {
			t.Fatalf("expected no error from a metadata-only inspection, got %v", err)
		}
		if !info.Exists {
			t.Fatal("expected Exists true")
		}
		if runtime.GOOS != "windows" && info.Mode != 0644 {
			t.Errorf("expected Mode 0644, got %o", info.Mode)
		}
	})
}
