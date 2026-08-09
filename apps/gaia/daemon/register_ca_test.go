package daemon

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
)

// loadTestCACertificate generates a CA via the exported certs package (never a
// hand-embedded fixture PEM) and returns the parsed certificate for use in
// encodeCACertificatePEM tests.
func loadTestCACertificate(t *testing.T) *x509.Certificate {
	t.Helper()

	tmpDir := t.TempDir()
	cfg := config.NewDefaultConfig()
	cfg.TLS.CertsDirectory = tmpDir

	if err := certs.GenerateCA(cfg, "Test CA"); err != nil {
		t.Fatalf("failed to generate test CA: %v", err)
	}

	caCertPath := filepath.Join(tmpDir, cfg.TLS.CACert)
	caCertPEM, err := os.ReadFile(caCertPath)
	if err != nil {
		t.Fatalf("failed to read generated CA certificate: %v", err)
	}

	block, _ := pem.Decode(caCertPEM)
	if block == nil {
		t.Fatal("failed to decode generated CA certificate PEM")
	}

	caCert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		t.Fatalf("failed to parse generated CA certificate: %v", err)
	}

	return caCert
}

// TestEncodeCACertificatePEM covers the round-trip and nil-input behavior
// documented in 01-02-PLAN.md's behavior block for Task 1.
func TestEncodeCACertificatePEM(t *testing.T) {
	t.Run("round-trips through pem.Decode and x509.ParseCertificate", func(t *testing.T) {
		caCert := loadTestCACertificate(t)

		encoded, err := encodeCACertificatePEM(caCert)
		if err != nil {
			t.Fatalf("encodeCACertificatePEM returned error: %v", err)
		}

		block, _ := pem.Decode([]byte(encoded))
		if block == nil {
			t.Fatal("failed to decode PEM produced by encodeCACertificatePEM")
		}
		if block.Type != "CERTIFICATE" {
			t.Errorf("expected PEM block type CERTIFICATE, got %q", block.Type)
		}

		decoded, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			t.Fatalf("failed to parse round-tripped certificate: %v", err)
		}

		if !bytes.Equal(decoded.Raw, caCert.Raw) {
			t.Error("round-tripped certificate Raw bytes do not match original")
		}
		if decoded.Subject.String() != caCert.Subject.String() {
			t.Errorf("round-tripped Subject = %q, want %q", decoded.Subject.String(), caCert.Subject.String())
		}
	})

	t.Run("nil input returns an error instead of panicking", func(t *testing.T) {
		if _, err := encodeCACertificatePEM(nil); err == nil {
			t.Fatal("expected an error for a nil certificate, got nil")
		}
	})
}
