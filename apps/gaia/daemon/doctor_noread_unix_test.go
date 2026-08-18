//go:build unix

package daemon

import (
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestCheckCertPermissions_DoesNotReadKeyFile is the behavioral proof for
// T-04-01: it points checkCertPermissions at a FIFO (named pipe) instead of
// a regular file. A FIFO can be stat'ed instantly — its metadata is
// available with no reader or writer present — but opening it for reading
// blocks indefinitely until a writer shows up. If checkCertPermissions
// still calls os.ReadFile (or anything else that opens the FIFO for
// reading) on this path, the goroutine below never delivers a result and
// the test times out. A metadata-only implementation returns promptly
// regardless, because it never opens the file at all.
//
// This is the "strong" proof T-04-02's plan text calls for: "the output has
// no key in it" was already true before this fix and proves nothing on its
// own — only a test that would actually hang on a still-reading
// implementation proves the read was removed, not merely its visible
// output.
func TestCheckCertPermissions_DoesNotReadKeyFile(t *testing.T) {
	dir := t.TempDir()
	keyPath := filepath.Join(dir, "gaia_client.key")

	if err := syscall.Mkfifo(keyPath, 0600); err != nil {
		t.Fatalf("failed to create FIFO at %s: %v", keyPath, err)
	}

	resultCh := make(chan CheckResult, 1)
	go func() {
		resultCh <- checkCertPermissions(keyPath, "linux")
	}()

	select {
	case result := <-resultCh:
		if result.Status != CheckPass {
			t.Errorf("expected pass for a FIFO with mode 0600, got %s: %s", result.Status, result.Message)
		}
		if !strings.Contains(result.Message, "0600") {
			t.Errorf("expected message to report mode 0600, got %q", result.Message)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("T-04-01: checkCertPermissions did not return within 3s against a FIFO — " +
			"this means it is still opening the key file for reading (a FIFO blocks on open " +
			"for read until a writer connects; a metadata-only check never opens it at all)")
	}
}
