package daemon

import (
	"strings"
	"testing"
	"time"

	"github.com/stain-win/gaia/apps/gaia/audit"
	"github.com/stain-win/gaia/apps/gaia/config"
	"go.etcd.io/bbolt"
)

// TestInternalAuditBackend_SurvivesUnlock asserts entries reach the database
// after an unlock and after a lock and a second unlock. Each unlock closes the
// database and opens it again, and the backend used to keep the first handle, so
// it stored nothing for the whole life of an unlocked daemon.
func TestInternalAuditBackend_SurvivesUnlock(t *testing.T) {
	const pass = "Tr0ub4dor&3-correct-horse-battery-staple"
	d, cfg := newPassphraseFileTestDaemon(t, pass)
	cfg.Audit.Enabled = true
	cfg.Audit.LogRequest, cfg.Audit.LogResponse = true, true
	cfg.Audit.HMACKey = "0123456789abcdef0123456789abcdef"
	cfg.Audit.Backends = []config.AuditBackendConfig{{Type: "internal"}}

	log := func(id string) {
		d.auditLogger.Log(audit.NewResponseEntry(id, "test", "", audit.Auth{}, true, 0))
	}
	stored := func(id string) bool {
		found := false
		d.dbLock.RLock()
		defer d.dbLock.RUnlock()
		if d.db == nil {
			return false
		}
		_ = d.db.View(func(tx *bbolt.Tx) error {
			if b := tx.Bucket([]byte("audit_log")); b != nil {
				return b.ForEach(func(k, _ []byte) error {
					found = found || strings.HasSuffix(string(k), "_"+id)
					return nil
				})
			}
			return nil
		})
		return found
	}
	wantStored := func(id string) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
			if stored(id) {
				return
			}
		}
		t.Errorf("entry %q is not in the database", id)
	}

	// The order of Start: open, attach the audit logger, unlock.
	if err := d.openDB(); err != nil {
		t.Fatal(err)
	}
	if err := d.initAuditLogger(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.auditLogger.Close(); d.LockDB() })
	log("before-unlock")
	wantStored("before-unlock")

	if err := d.UnlockDB(pass); err != nil {
		t.Fatal(err)
	}
	log("unlocked")
	wantStored("unlocked")

	d.LockDB()
	log("while-locked")
	time.Sleep(200 * time.Millisecond) // let the worker see the closed database
	if err := d.UnlockDB("a wrong passphrase"); err == nil {
		t.Fatal("a wrong passphrase unlocked the database")
	}
	if err := d.UnlockDB(pass); err != nil {
		t.Fatal(err)
	}
	wantStored("while-locked")
	log("unlocked-again")
	wantStored("unlocked-again")
}
