package daemon

import "testing"

// TestUnlockDB_StatusByDaemonState pins what UnlockDB does to the operational
// status. A daemon that is still starting has no bound listener yet (Start's
// self-unlock and the ephemeral auto-unlock both run before net.Listen), so it
// must not report "unlocked" (which means running) until Start says so. Every
// other state keeps the promotion to running that callers without Start rely on.
func TestUnlockDB_StatusByDaemonState(t *testing.T) {
	const pass = "correct-horse-battery-staple-test-only"

	tests := []struct {
		name       string
		status     string
		wantStatus string
	}{
		{name: "starting stays starting", status: StatusStarting, wantStatus: StatusStarting},
		{name: "stopped is promoted to running", status: StatusStopped, wantStatus: "unlocked"},
		{name: "running and locked becomes unlocked", status: StatusRunning, wantStatus: "unlocked"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, _ := newPassphraseFileTestDaemon(t, pass)
			t.Cleanup(d.LockDB)
			d.setStatus(tt.status)

			if err := d.UnlockDB(pass); err != nil {
				t.Fatalf("UnlockDB failed: %v", err)
			}

			if got := d.Status(); got != tt.wantStatus {
				t.Errorf("Status() after UnlockDB from %q = %q, want %q", tt.status, got, tt.wantStatus)
			}
			// The unlock itself must have taken effect in every state: the status
			// is the only thing a starting daemon holds back.
			if d.locked() {
				t.Error("expected the daemon to be unlocked after UnlockDB")
			}
		})
	}
}
