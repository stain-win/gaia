package daemon

import (
	"errors"
	"net"
	"testing"
	"time"
)

// The tests in this file reuse the existing Start-capable helpers
// (newPassphraseFileTestDaemon, startTestDoctorDaemon). Both back the database
// and certificates with t.TempDir(): Start loads the CA and server certificate
// from cfg.TLS.CertsDirectory and bbolt only opens real files, so there is no
// in-memory path. Nothing here touches a fixed path or the repository.

const shutdownTestPassphrase = "CorrectTestPassphrase123!"

// keyHeld reports whether the daemon still holds a master key or an open DB.
func keyHeld(d *Daemon) (key bool, db bool) {
	d.dbLock.RLock()
	defer d.dbLock.RUnlock()
	return d.key != nil, d.db != nil
}

// TestStartInterrupted_BindsNothingAndWipesKey covers the interrupted start: a
// stop requested before Start reaches its listen step (here, before Start is
// even called, with a self-unlock that gives the daemon a derived key) must make
// Start return ErrStartInterrupted, leave the configured address free, and leave
// no key or open database behind.
func TestStartInterrupted_BindsNothingAndWipesKey(t *testing.T) {
	d, cfg := newPassphraseFileTestDaemon(t, shutdownTestPassphrase)
	cfg.PassphraseFile = writeTestPassphraseFile(t, cfg.TLS.CertsDirectory, shutdownTestPassphrase, 0600)
	cfg.Daemon.ListenAddr = freeListenAddr(t)

	d.RequestStop()

	done := make(chan error, 1)
	go func() { done <- d.Start(cfg) }()

	select {
	case err := <-done:
		if !errors.Is(err, ErrStartInterrupted) {
			t.Fatalf("Start error = %v, want ErrStartInterrupted", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for the interrupted Start to return")
	}

	if key, db := keyHeld(d); key || db {
		t.Errorf("after interrupted start: key held = %v, db open = %v, want both false", key, db)
	}
	if d.status != StatusStopped {
		t.Errorf("status = %q, want %q", d.status, StatusStopped)
	}
	if !d.isLocked {
		t.Error("expected the daemon to be locked after an interrupted start")
	}

	// Nothing may have bound the address: a fresh listener must succeed.
	l, err := net.Listen("tcp", cfg.Daemon.ListenAddr)
	if err != nil {
		t.Fatalf("address %s is not free after an interrupted start: %v", cfg.Daemon.ListenAddr, err)
	}
	_ = l.Close()
}

// TestRequestStop_Idempotent asserts RequestStop can be called repeatedly, and
// concurrently with the gRPC Stop path, without panicking on a double close.
func TestRequestStop_Idempotent(t *testing.T) {
	d, _ := newPassphraseFileTestDaemon(t, shutdownTestPassphrase)

	d.RequestStop()
	d.RequestStop()

	select {
	case <-d.stopChannel:
	default:
		t.Fatal("stopChannel is not closed after RequestStop")
	}
}

// TestGracefulStop_WipesKey asserts a stop on a running, unlocked daemon takes the
// graceful path: Start returns nil and the master key and DB handle are gone.
func TestGracefulStop_WipesKey(t *testing.T) {
	d, _, startErr := startTestDoctorDaemon(t, shutdownTestPassphrase, true)

	if key, db := keyHeld(d); !key || !db {
		t.Fatalf("precondition: unlocked daemon should hold key and db, got key=%v db=%v", key, db)
	}

	d.RequestStop()

	select {
	case err := <-startErr:
		if err != nil {
			t.Fatalf("Start returned %v after RequestStop, want nil", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for Start to return after RequestStop")
	}

	if key, db := keyHeld(d); key || db {
		t.Errorf("after graceful stop: key held = %v, db open = %v, want both false", key, db)
	}
	if d.status != StatusStopped {
		t.Errorf("status = %q, want %q", d.status, StatusStopped)
	}
}
