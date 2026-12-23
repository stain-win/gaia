package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/daemon"
)

// setupSeedTestDaemon creates and unlocks a fresh daemon for seedSecrets
// tests — no certs or gRPC listener required since seedSecrets only calls
// RegisterClient/AddSecret directly.
func setupSeedTestDaemon(t *testing.T, passphrase string) *daemon.Daemon {
	t.Helper()

	tmpDir := t.TempDir()
	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = filepath.Join(tmpDir, "test_gaia.db")
	cfg.TLS.CertsDirectory = tmpDir

	if err := certs.GenerateCA(cfg, "Test CA"); err != nil {
		t.Fatalf("GenerateCA: %v", err)
	}

	d := daemon.NewDaemon(cfg)
	if err := d.InitializeDB(passphrase); err != nil {
		t.Fatalf("InitializeDB: %v", err)
	}
	if err := d.UnlockDB(passphrase); err != nil {
		t.Fatalf("UnlockDB: %v", err)
	}
	return d
}

// TestSeedSecrets_NonCommonNamespace verifies CR-02's fix: a seed entry
// targeting a non-"common" client is registered on demand and the secret is
// stored under that client, instead of failing with "client not found"
// because seedSecrets used to pass the namespace as the client name.
func TestSeedSecrets_NonCommonNamespace(t *testing.T) {
	d := setupSeedTestDaemon(t, "SomeSecurePassphrase123!")

	seedPath := filepath.Join(t.TempDir(), "seed.yaml")
	writeSeedFile(t, seedPath, `
secrets:
  - client: myapp
    namespace: prod
    key: api-key
    value: s3cr3t
`)

	if err := seedSecrets(d, seedPath); err != nil {
		t.Fatalf("seedSecrets: %v", err)
	}

	secrets, err := d.ListSecrets("myapp")
	if err != nil {
		t.Fatalf("ListSecrets: %v", err)
	}
	if got := secrets["prod"]["api-key"]; got != "s3cr3t" {
		t.Errorf("secret value = %q, want %q", got, "s3cr3t")
	}
}

// TestSeedSecrets_DefaultsToCommonClient verifies backward compatibility: a
// seed entry with no "client" field still seeds into the "common"
// pseudo-client, matching pre-CR-02 behavior for the one namespace value
// ("common") that used to work.
func TestSeedSecrets_DefaultsToCommonClient(t *testing.T) {
	d := setupSeedTestDaemon(t, "SomeSecurePassphrase123!")

	seedPath := filepath.Join(t.TempDir(), "seed.yaml")
	writeSeedFile(t, seedPath, `
secrets:
  - namespace: common
    key: shared-key
    value: shared-value
`)

	if err := seedSecrets(d, seedPath); err != nil {
		t.Fatalf("seedSecrets: %v", err)
	}

	secrets, err := d.ListSecrets("common")
	if err != nil {
		t.Fatalf("ListSecrets: %v", err)
	}
	if got := secrets["common"]["shared-key"]; got != "shared-value" {
		t.Errorf("secret value = %q, want %q", got, "shared-value")
	}
}

// TestSeedSecrets_RepeatedClientTolerated verifies two seed entries sharing
// the same non-common client don't fail on the second RegisterClient call
// (ErrClientExists must be tolerated).
func TestSeedSecrets_RepeatedClientTolerated(t *testing.T) {
	d := setupSeedTestDaemon(t, "SomeSecurePassphrase123!")

	seedPath := filepath.Join(t.TempDir(), "seed.yaml")
	writeSeedFile(t, seedPath, `
secrets:
  - client: myapp
    namespace: prod
    key: first
    value: one
  - client: myapp
    namespace: prod
    key: second
    value: two
`)

	if err := seedSecrets(d, seedPath); err != nil {
		t.Fatalf("seedSecrets: %v", err)
	}

	secrets, err := d.ListSecrets("myapp")
	if err != nil {
		t.Fatalf("ListSecrets: %v", err)
	}
	if secrets["prod"]["first"] != "one" || secrets["prod"]["second"] != "two" {
		t.Errorf("unexpected secrets: %+v", secrets["prod"])
	}
}

func writeSeedFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatalf("failed to write seed file: %v", err)
	}
}

// TestSeedSecrets_NoEntries asserts a file in another shape (here the nested one
// that `gaia secrets import` reads) is refused, not reported as seeded.
func TestSeedSecrets_NoEntries(t *testing.T) {
	seedPath := filepath.Join(t.TempDir(), "seed.yaml")
	if err := os.WriteFile(seedPath, []byte("common:\n  production:\n    api_key: abc\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := seedSecrets(nil, seedPath); err == nil || !strings.Contains(err.Error(), "no entries under 'secrets:'") {
		t.Errorf("err = %v, want it to name the missing entries", err)
	}
}
