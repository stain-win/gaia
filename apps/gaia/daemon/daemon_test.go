package daemon

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stain-win/gaia/apps/gaia/config"
	"go.etcd.io/bbolt"
)

// TestUnlockDB_InvalidPassphrase verifies that unlocking with wrong passphrase fails.
func TestUnlockDB_InvalidPassphrase(t *testing.T) {
	// Create a temporary directory for test database
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_gaia.db")

	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = dbPath
	cfg.TLS.CertsDirectory = tmpDir

	d := NewDaemon(cfg)

	// Initialize database with a known passphrase
	correctPassphrase := "correct-test-passphrase-12345"
	err := d.InitializeDB(correctPassphrase)
	if err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	// Try to unlock with wrong passphrase
	wrongPassphrase := "wrong-passphrase"
	err = d.UnlockDB(wrongPassphrase)
	if err == nil {
		t.Fatal("Expected error when unlocking with wrong passphrase, got nil")
	}
	if err.Error() != "invalid passphrase" {
		t.Errorf("Expected 'invalid passphrase' error, got: %v", err)
	}

	// Verify daemon is still locked
	if !d.isLocked {
		t.Error("Expected daemon to remain locked after failed unlock")
	}

	// Verify unlock works with correct passphrase
	// First, need to create dummy certs for the test
	createDummyCerts(t, tmpDir)

	err = d.UnlockDB(correctPassphrase)
	if err != nil {
		t.Fatalf("Failed to unlock with correct passphrase: %v", err)
	}
	if d.isLocked {
		t.Error("Expected daemon to be unlocked after correct passphrase")
	}

	// Clean up
	d.LockDB()
}

// setupTestDaemon creates and initializes a test daemon with the given passphrase, ready for use.
func setupTestDaemon(t *testing.T, passphrase string) *Daemon {
	t.Helper()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_gaia.db")

	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = dbPath
	cfg.TLS.CertsDirectory = tmpDir

	d := NewDaemon(cfg)

	if err := d.InitializeDB(passphrase); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	createDummyCerts(t, tmpDir)

	if err := d.UnlockDB(passphrase); err != nil {
		t.Fatalf("Failed to unlock database: %v", err)
	}

	return d
}

// TestRotatePassword_Success verifies the full rotation flow: add secrets, rotate, verify decryption.
func TestRotatePassword_Success(t *testing.T) {
	oldPass := "OldSecurePassphrase123!"
	newPass := "NewSecurePassphrase456!"

	d := setupTestDaemon(t, oldPass)
	defer d.LockDB()

	// Add some secrets
	if err := d.AddSecret("common", "common", "key1", "secret-value-1"); err != nil {
		t.Fatalf("Failed to add secret: %v", err)
	}
	if err := d.AddSecret("common", "common", "key2", "secret-value-2"); err != nil {
		t.Fatalf("Failed to add secret: %v", err)
	}

	// Rotate password
	rotated, backupPath, err := d.RotatePassword(oldPass, newPass)
	if err != nil {
		t.Fatalf("RotatePassword failed: %v", err)
	}

	if rotated != 2 {
		t.Errorf("Expected 2 secrets rotated, got %d", rotated)
	}

	if backupPath == "" {
		t.Error("Expected non-empty backup path")
	}

	// Verify backup file exists
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Errorf("Backup file does not exist at %s", backupPath)
	}

	// Verify secrets are still accessible with the new key (use ListSecrets which doesn't enforce policies)
	allSecrets, err := d.ListSecrets("common")
	if err != nil {
		t.Fatalf("Failed to list secrets after rotation: %v", err)
	}
	commonSecrets, ok := allSecrets["common"]
	if !ok {
		t.Fatal("Expected 'common' namespace in secrets")
	}
	if commonSecrets["key1"] != "secret-value-1" {
		t.Errorf("Expected 'secret-value-1', got '%s'", commonSecrets["key1"])
	}
	if commonSecrets["key2"] != "secret-value-2" {
		t.Errorf("Expected 'secret-value-2', got '%s'", commonSecrets["key2"])
	}

	// Verify we can lock and unlock with the new passphrase
	d.LockDB()
	createDummyCerts(t, d.config.TLS.CertsDirectory)
	if err := d.UnlockDB(newPass); err != nil {
		t.Fatalf("Failed to unlock with new passphrase: %v", err)
	}

	// Verify old passphrase no longer works
	d.LockDB()
	createDummyCerts(t, d.config.TLS.CertsDirectory)
	if err := d.UnlockDB(oldPass); err == nil {
		t.Fatal("Expected error when unlocking with old passphrase, got nil")
	}
}

// TestRotatePassword_WrongCurrentPassphrase verifies rotation fails cleanly with wrong passphrase.
func TestRotatePassword_WrongCurrentPassphrase(t *testing.T) {
	d := setupTestDaemon(t, "CorrectPassphrase123!")
	defer d.LockDB()

	if err := d.AddSecret("common", "common", "key1", "value1"); err != nil {
		t.Fatalf("Failed to add secret: %v", err)
	}

	_, _, err := d.RotatePassword("WrongPassphrase999!", "NewPassphrase456!")
	if err == nil {
		t.Fatal("Expected error for wrong current passphrase, got nil")
	}

	// Verify the secret is still accessible (no mutation occurred)
	allSecrets, err := d.ListSecrets("common")
	if err != nil {
		t.Fatalf("Secret should still be accessible after failed rotation: %v", err)
	}
	commonSecrets := allSecrets["common"]
	if commonSecrets["key1"] != "value1" {
		t.Errorf("Expected 'value1', got '%s'", commonSecrets["key1"])
	}
}

// TestRotatePassword_SamePassphrase verifies rotation is rejected when old == new.
func TestRotatePassword_SamePassphrase(t *testing.T) {
	pass := "SamePassphrase123!"
	d := setupTestDaemon(t, pass)
	defer d.LockDB()

	_, _, err := d.RotatePassword(pass, pass)
	if err == nil {
		t.Fatal("Expected error when new passphrase equals current, got nil")
	}
}

// TestRotatePassword_WeakNewPassphrase verifies weak new passphrases are rejected.
func TestRotatePassword_WeakNewPassphrase(t *testing.T) {
	d := setupTestDaemon(t, "StrongPassphrase123!")
	defer d.LockDB()

	_, _, err := d.RotatePassword("StrongPassphrase123!", "weak")
	if err == nil {
		t.Fatal("Expected error for weak new passphrase, got nil")
	}
}

// TestRotatePassword_DaemonLocked verifies rotation fails when daemon is locked.
func TestRotatePassword_DaemonLocked(t *testing.T) {
	pass := "TestPassphrase123!"
	d := setupTestDaemon(t, pass)
	d.LockDB()

	_, _, err := d.RotatePassword(pass, "NewPassphrase456!")
	if err == nil {
		t.Fatal("Expected error when daemon is locked, got nil")
	}
}

// TestRotatePassword_EmptyDatabase verifies rotation works with zero secrets.
func TestRotatePassword_EmptyDatabase(t *testing.T) {
	oldPass := "OldPassphrase123!"
	newPass := "NewPassphrase456!"

	d := setupTestDaemon(t, oldPass)
	defer d.LockDB()

	rotated, backupPath, err := d.RotatePassword(oldPass, newPass)
	if err != nil {
		t.Fatalf("RotatePassword failed on empty database: %v", err)
	}

	if rotated != 0 {
		t.Errorf("Expected 0 secrets rotated, got %d", rotated)
	}

	if backupPath == "" {
		t.Error("Expected non-empty backup path")
	}

	// Verify unlock works with new passphrase
	d.LockDB()
	createDummyCerts(t, d.config.TLS.CertsDirectory)
	if err := d.UnlockDB(newPass); err != nil {
		t.Fatalf("Failed to unlock with new passphrase after empty rotation: %v", err)
	}
}

// TestRotatePassword_BackupCreated verifies backup file is created and is valid.
func TestRotatePassword_BackupCreated(t *testing.T) {
	d := setupTestDaemon(t, "TestPassphrase123!")
	defer d.LockDB()

	_, backupPath, err := d.RotatePassword("TestPassphrase123!", "NewPassphrase456!")
	if err != nil {
		t.Fatalf("RotatePassword failed: %v", err)
	}

	info, err := os.Stat(backupPath)
	if err != nil {
		t.Fatalf("Backup file not found: %v", err)
	}

	if info.Size() == 0 {
		t.Error("Backup file is empty")
	}

	// Verify backup file permissions are restrictive
	if info.Mode().Perm() != 0600 {
		t.Errorf("Expected backup file permissions 0600, got %o", info.Mode().Perm())
	}
}

// setupTestDaemonUnsafe creates and initializes a test daemon in unsafe mode.
func setupTestDaemonUnsafe(t *testing.T, passphrase string) *Daemon {
	t.Helper()

	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_gaia.db")

	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = dbPath
	cfg.TLS.CertsDirectory = tmpDir
	cfg.UnsafeMode = true

	d := NewDaemon(cfg)

	if err := d.InitializeDB(passphrase); err != nil {
		t.Fatalf("Failed to initialize database: %v", err)
	}

	createDummyCerts(t, tmpDir)

	if err := d.UnlockDB(passphrase); err != nil {
		t.Fatalf("Failed to unlock database: %v", err)
	}

	return d
}

// TestInitializeDB_UnsafeMode verifies that unsafe mode stores the correct metadata keys.
func TestInitializeDB_UnsafeMode(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_gaia.db")

	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = dbPath
	cfg.TLS.CertsDirectory = tmpDir
	cfg.UnsafeMode = true

	d := NewDaemon(cfg)

	// Use a weak passphrase — should work in unsafe mode
	if err := d.InitializeDB("dev"); err != nil {
		t.Fatalf("InitializeDB failed in unsafe mode: %v", err)
	}

	// Verify metadata was stored
	db, err := bbolt.Open(dbPath, 0600, nil)
	if err != nil {
		t.Fatalf("Failed to open DB: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Failed to close DB: %v", err)
		}
	})

	err = db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(secretsBucket))
		if b == nil {
			t.Fatal("secrets bucket not found")
		}

		// Check unsafe mode key
		unsafeVal := b.Get([]byte(unsafeModeKey))
		if unsafeVal == nil {
			t.Error("Expected unsafeModeKey to be set")
		}

		// Check derivation version
		deriveVal := b.Get([]byte(derivationVersionKey))
		if deriveVal == nil {
			t.Fatal("Expected derivationVersionKey to be set")
		}
		if string(deriveVal) != derivationV1Legacy {
			t.Errorf("Expected derivation version %q, got %q", derivationV1Legacy, string(deriveVal))
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestInitializeDB_SafeMode_StoresDerivationVersion verifies safe mode stores derivation version.
func TestInitializeDB_SafeMode_StoresDerivationVersion(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "test_gaia.db")

	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = dbPath
	cfg.TLS.CertsDirectory = tmpDir

	d := NewDaemon(cfg)

	if err := d.InitializeDB("StrongPassphrase123!"); err != nil {
		t.Fatalf("InitializeDB failed: %v", err)
	}

	db, err := bbolt.Open(dbPath, 0600, nil)
	if err != nil {
		t.Fatalf("Failed to open DB: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("Failed to close DB: %v", err)
		}
	})

	err = db.View(func(tx *bbolt.Tx) error {
		b := tx.Bucket([]byte(secretsBucket))
		if b == nil {
			t.Fatal("secrets bucket not found")
		}

		// Should NOT have unsafe mode key
		if v := b.Get([]byte(unsafeModeKey)); v != nil {
			t.Error("Safe mode DB should not have unsafeModeKey")
		}

		// Should have derivation version v1
		deriveVal := b.Get([]byte(derivationVersionKey))
		if deriveVal == nil {
			t.Fatal("Expected derivationVersionKey to be set")
		}
		if string(deriveVal) != derivationV1 {
			t.Errorf("Expected derivation version %q, got %q", derivationV1, string(deriveVal))
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestUnsafeModeStartMatrix asserts all four rows of the safe/unsafe
// database start matrix in a single named, table-driven test (ONBRD-07,
// D-30). This is the CLAUDE.md "Database-Level Unsafe Flag" table, encoded:
// the sticky flag must refuse a safe database started --unsafe and an
// unsafe database started safe, while continuing to permit the two matching
// combinations. Each row is named so a failing subtest states exactly which
// combination broke, and asserts the boundary in both directions — the two
// permitting rows are as load-bearing as the two refusing rows, since a
// regression that rejected everything would still leave a refusal-only test
// green while breaking every legitimate start.
//
// Supersedes the two single-case regression tests this file used to carry
// for the refusing rows, folded into two of this table's four rows so the
// boundary is asserted in exactly one place in this file.
func TestUnsafeModeStartMatrix(t *testing.T) {
	tests := []struct {
		name        string
		dbUnsafe    bool
		startUnsafe bool
		wantErr     bool
		wantErrMsg  string
	}{
		{
			name:        "safe_db_safe_start",
			dbUnsafe:    false,
			startUnsafe: false,
			wantErr:     false,
		},
		{
			name:        "safe_db_unsafe_start",
			dbUnsafe:    false,
			startUnsafe: true,
			wantErr:     true,
			wantErrMsg:  "database was created without --unsafe and cannot be started in unsafe mode",
		},
		{
			name:        "unsafe_db_safe_start",
			dbUnsafe:    true,
			startUnsafe: false,
			wantErr:     true,
			wantErrMsg:  "database was created in unsafe mode; you must pass --unsafe to start it",
		},
		{
			name:        "unsafe_db_unsafe_start",
			dbUnsafe:    true,
			startUnsafe: true,
			wantErr:     false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			// Each row gets its own t.TempDir() so rows cannot contaminate
			// each other and can run with t.Parallel().
			tmpDir := t.TempDir()
			dbPath := filepath.Join(tmpDir, "test_gaia.db")

			// Initialize the database with the row's dbUnsafe state. A
			// strong passphrase always works (unsafe mode only relaxes the
			// strength check, it doesn't reject a strong one).
			initCfg := config.NewDefaultConfig()
			initCfg.Daemon.DBFile = dbPath
			initCfg.TLS.CertsDirectory = tmpDir
			initCfg.UnsafeMode = tt.dbUnsafe

			initDaemon := NewDaemon(initCfg)
			if err := initDaemon.InitializeDB("StrongPassphrase123!"); err != nil {
				t.Fatalf("%s: InitializeDB failed: %v", tt.name, err)
			}

			// Open the same database again with the row's startUnsafe state
			// and run the exact consistency check Start uses.
			startCfg := config.NewDefaultConfig()
			startCfg.Daemon.DBFile = dbPath
			startCfg.TLS.CertsDirectory = tmpDir
			startCfg.UnsafeMode = tt.startUnsafe

			startDaemon := NewDaemon(startCfg)
			if err := startDaemon.openDB(); err != nil {
				t.Fatalf("%s: openDB failed: %v", tt.name, err)
			}
			t.Cleanup(func() {
				if err := startDaemon.db.Close(); err != nil {
					t.Errorf("%s: failed to close DB: %v", tt.name, err)
				}
			})

			err := startDaemon.checkUnsafeModeConsistency()
			if tt.wantErr {
				if err == nil {
					t.Fatalf("%s: expected error, got nil", tt.name)
				}
				// Assert against the exact message so a row cannot pass on
				// the wrong error.
				if err.Error() != tt.wantErrMsg {
					t.Errorf("%s: error = %q, want %q", tt.name, err.Error(), tt.wantErrMsg)
				}
			} else if err != nil {
				t.Errorf("%s: expected no error, got: %v", tt.name, err)
			}
		})
	}
}

// TestUnlockDB_UsesLegacyDerivation verifies an unsafe DB uses DeriveKeyLegacy for unlock.
func TestUnlockDB_UsesLegacyDerivation(t *testing.T) {
	passphrase := "dev"

	d := setupTestDaemonUnsafe(t, passphrase)
	d.LockDB()

	// Re-create certs and unlock again
	createDummyCerts(t, d.config.TLS.CertsDirectory)
	if err := d.UnlockDB(passphrase); err != nil {
		t.Fatalf("Failed to unlock unsafe DB: %v", err)
	}

	if d.isLocked {
		t.Error("Expected daemon to be unlocked")
	}
	d.LockDB()
}

// TestRotatePassword_UnsafeMode_SkipsValidation verifies weak passphrase accepted in unsafe mode.
func TestRotatePassword_UnsafeMode_SkipsValidation(t *testing.T) {
	d := setupTestDaemonUnsafe(t, "dev")
	defer d.LockDB()

	// Add a secret to verify rotation works end-to-end
	if err := d.AddSecret("common", "common", "key1", "value1"); err != nil {
		t.Fatalf("Failed to add secret: %v", err)
	}

	// Rotate to another weak passphrase — should succeed in unsafe mode
	rotated, _, err := d.RotatePassword("dev", "new")
	if err != nil {
		t.Fatalf("RotatePassword failed in unsafe mode: %v", err)
	}
	if rotated != 1 {
		t.Errorf("Expected 1 secret rotated, got %d", rotated)
	}

	// Verify secret still accessible
	allSecrets, err := d.ListSecrets("common")
	if err != nil {
		t.Fatalf("Failed to list secrets: %v", err)
	}
	if allSecrets["common"]["key1"] != "value1" {
		t.Errorf("Expected 'value1', got '%s'", allSecrets["common"]["key1"])
	}
}

// setupTestDaemonEphemeral creates a daemon in ephemeral+unsafe mode for testing.
func setupTestDaemonEphemeral(t *testing.T) *Daemon {
	t.Helper()

	tmpDir := t.TempDir()

	cfg := config.NewDefaultConfig()
	cfg.TLS.CertsDirectory = tmpDir
	cfg.UnsafeMode = true
	cfg.EphemeralMode = true
	// DBFile intentionally empty; InitializeDB creates a temp file.

	d := NewDaemon(cfg)

	if err := d.InitializeDB("dev"); err != nil {
		t.Fatalf("ephemeral InitializeDB failed: %v", err)
	}

	createDummyCerts(t, tmpDir)

	if err := d.UnlockDB("dev"); err != nil {
		t.Fatalf("ephemeral UnlockDB failed: %v", err)
	}

	return d
}

// TestEphemeral_DataGoneAfterRestart verifies that ephemeral data does not persist between instances.
func TestEphemeral_DataGoneAfterRestart(t *testing.T) {
	tmpDir := t.TempDir()

	makeDaemon := func() *Daemon {
		cfg := config.NewDefaultConfig()
		cfg.TLS.CertsDirectory = tmpDir
		cfg.UnsafeMode = true
		cfg.EphemeralMode = true
		return NewDaemon(cfg)
	}

	// Session 1: init, unlock, write a secret.
	d1 := makeDaemon()
	if err := d1.InitializeDB("pass"); err != nil {
		t.Fatalf("session1 InitializeDB failed: %v", err)
	}
	createDummyCerts(t, tmpDir)
	if err := d1.UnlockDB("pass"); err != nil {
		t.Fatalf("session1 UnlockDB failed: %v", err)
	}
	if err := d1.AddSecret("common", "common", "ephemeral-key", "ephemeral-value"); err != nil {
		t.Fatalf("session1 AddSecret failed: %v", err)
	}
	d1.LockDB()

	// Session 2: new daemon, new temp file — data from session 1 must be absent.
	d2 := makeDaemon()
	if err := d2.InitializeDB("pass"); err != nil {
		t.Fatalf("session2 InitializeDB failed: %v", err)
	}
	createDummyCerts(t, tmpDir)
	if err := d2.UnlockDB("pass"); err != nil {
		t.Fatalf("session2 UnlockDB failed: %v", err)
	}
	defer d2.LockDB()

	allSecrets, err := d2.ListSecrets("common")
	if err != nil {
		t.Fatalf("session2 ListSecrets failed: %v", err)
	}
	if _, found := allSecrets["common"]["ephemeral-key"]; found {
		t.Error("ephemeral secret leaked across sessions; data should not persist")
	}
}

// TestEphemeral_SkipsConsistencyCheck verifies that ephemeral DBs bypass the unsafe-flag check.
func TestEphemeral_SkipsConsistencyCheck(t *testing.T) {
	d := setupTestDaemonEphemeral(t)
	defer d.LockDB()

	// openDB was already called by UnlockDB; call checkUnsafeModeConsistency directly.
	// It must return nil regardless of what flags are in the DB.
	if err := d.checkUnsafeModeConsistency(); err != nil {
		t.Errorf("expected no error for ephemeral mode, got: %v", err)
	}
}

// TestEphemeral_InitializeDB_CreatesTempFile verifies that InitializeDB in ephemeral mode
// creates a temp file and stores its path in d.config.Daemon.DBFile.
func TestEphemeral_InitializeDB_CreatesTempFile(t *testing.T) {
	tmpDir := t.TempDir()

	cfg := config.NewDefaultConfig()
	cfg.Daemon.DBFile = "" // intentionally empty for ephemeral
	cfg.TLS.CertsDirectory = tmpDir
	cfg.UnsafeMode = true
	cfg.EphemeralMode = true

	d := NewDaemon(cfg)

	if err := d.InitializeDB("dev"); err != nil {
		t.Fatalf("InitializeDB failed: %v", err)
	}

	// The DB path must have been set to a temp file.
	if d.config.Daemon.DBFile == "" {
		t.Fatal("expected d.config.Daemon.DBFile to be set after ephemeral InitializeDB")
	}

	// After UnlockDB (which calls openDB and unlinks the file), the path no longer exists on disk.
	createDummyCerts(t, tmpDir)
	if err := d.UnlockDB("dev"); err != nil {
		t.Fatalf("UnlockDB failed: %v", err)
	}
	defer d.LockDB()

	// The temp file should be unlinked by openDB.
	if _, err := os.Stat(d.config.Daemon.DBFile); !os.IsNotExist(err) {
		t.Error("expected temp DB file to be unlinked after openDB in ephemeral mode")
	}
}

// TestEphemeral_WriteAndRead verifies that secrets written in an ephemeral session are readable.
func TestEphemeral_WriteAndRead(t *testing.T) {
	d := setupTestDaemonEphemeral(t)
	defer d.LockDB()

	if err := d.AddSecret("common", "common", "k", "v"); err != nil {
		t.Fatalf("AddSecret failed: %v", err)
	}

	allSecrets, err := d.ListSecrets("common")
	if err != nil {
		t.Fatalf("ListSecrets failed: %v", err)
	}
	if allSecrets["common"]["k"] != "v" {
		t.Errorf("expected 'v', got %q", allSecrets["common"]["k"])
	}
}

// createDummyCerts creates properly formatted CA certs for testing.
func createDummyCerts(t *testing.T, dir string) {
	t.Helper()

	// Generate a proper RSA key for testing
	caKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("Failed to generate CA key: %v", err)
	}

	// Create a self-signed CA certificate
	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			CommonName:   "Test CA",
			Organization: []string{"Gaia Test"},
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().AddDate(1, 0, 0),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		BasicConstraintsValid: true,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("Failed to create CA certificate: %v", err)
	}

	// Write CA key
	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(caKey),
	})
	if err := os.WriteFile(filepath.Join(dir, "ca.key"), keyPEM, 0600); err != nil {
		t.Fatalf("Failed to write test CA key: %v", err)
	}

	// Write CA certificate
	certPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certDER,
	})
	if err := os.WriteFile(filepath.Join(dir, "ca.crt"), certPEM, 0644); err != nil {
		t.Fatalf("Failed to write test CA cert: %v", err)
	}
}
