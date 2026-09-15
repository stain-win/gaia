package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stain-win/gaia/apps/gaia/config"
	"github.com/stain-win/gaia/apps/gaia/daemon"
)

// TestLoadPolicyFile covers 01-08-PLAN.md Task 4's policy-file pre-flight
// (UAT gap 4): an absent or blank client_name must be reported as a missing
// required field, pointing at `gaia policy set --help`, rather than as a
// value mismatch that renders as "file has ''".
func TestLoadPolicyFile(t *testing.T) {
	writeFile := func(t *testing.T, content string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "policy.json")
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatalf("os.WriteFile: %v", err)
		}
		return path
	}

	t.Run("client_name absent entirely", func(t *testing.T) {
		path := writeFile(t, `{"rules":[{"path":"common/*","capabilities":["read"]}]}`)

		_, err := loadPolicyFile(path, "my-app")
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "client_name") {
			t.Errorf("expected error to name client_name, got: %v", err)
		}
		if !strings.Contains(err.Error(), "policy set --help") {
			t.Errorf("expected error to point at `gaia policy set --help`, got: %v", err)
		}
		if strings.Contains(err.Error(), "mismatch") {
			t.Errorf("expected an omission error, not a mismatch error, got: %v", err)
		}
	})

	t.Run("client_name present but empty", func(t *testing.T) {
		path := writeFile(t, `{"client_name":"","rules":[{"path":"common/*","capabilities":["read"]}]}`)

		_, err := loadPolicyFile(path, "my-app")
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "client_name") {
			t.Errorf("expected error to name client_name, got: %v", err)
		}
		if !strings.Contains(err.Error(), "policy set --help") {
			t.Errorf("expected error to point at `gaia policy set --help`, got: %v", err)
		}
		if strings.Contains(err.Error(), "mismatch") {
			t.Errorf("expected an omission error, not a mismatch error, got: %v", err)
		}
	})

	t.Run("client_name present and different", func(t *testing.T) {
		path := writeFile(t, `{"client_name":"other-app","rules":[{"path":"common/*","capabilities":["read"]}]}`)

		_, err := loadPolicyFile(path, "my-app")
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		want := "client name mismatch: file has 'other-app', command specified 'my-app'"
		if err.Error() != want {
			t.Errorf("expected the original mismatch wording preserved:\n got:  %q\n want: %q", err.Error(), want)
		}
	})

	t.Run("client_name present and matching", func(t *testing.T) {
		path := writeFile(t, `{"client_name":"my-app","rules":[{"path":"common/*","capabilities":["read","list"]},{"path":"my-app/*","capabilities":["read"]}]}`)

		pol, err := loadPolicyFile(path, "my-app")
		if err != nil {
			t.Fatalf("expected no error, got: %v", err)
		}
		if pol.ClientName != "my-app" {
			t.Errorf("expected ClientName %q, got %q", "my-app", pol.ClientName)
		}
		if len(pol.Rules) != 2 {
			t.Errorf("expected 2 rules, got %d", len(pol.Rules))
		}
	})

	t.Run("file missing", func(t *testing.T) {
		_, err := loadPolicyFile(filepath.Join(t.TempDir(), "does-not-exist.json"), "my-app")
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "failed to read policy file") {
			t.Errorf("expected the existing read error preserved, got: %v", err)
		}
	})

	t.Run("malformed JSON", func(t *testing.T) {
		path := writeFile(t, `{not valid json`)

		_, err := loadPolicyFile(path, "my-app")
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "failed to parse policy file") {
			t.Errorf("expected the existing parse error preserved, got: %v", err)
		}
	})

	t.Run("matching name, invalid capability", func(t *testing.T) {
		path := writeFile(t, `{"client_name":"my-app","rules":[{"path":"common/*","capabilities":["bogus"]}]}`)

		_, err := loadPolicyFile(path, "my-app")
		if err == nil {
			t.Fatal("expected an error, got nil")
		}
		if !strings.Contains(err.Error(), "invalid capability") && !strings.Contains(err.Error(), "invalid policy") {
			t.Errorf("expected policy.ValidatePolicy's error to still surface, got: %v", err)
		}
	})
}

// TestPolicyDeleteCmd_YesFlagSkipsConfirmationPrompt verifies WR-03's fix: with
// --yes set, policyDeleteCmd.RunE must never block on fmt.Scanln reading
// stdin — it should proceed straight to the (here, failing) gRPC call. This
// is asserted by running it with no stdin attached and a bounded timeout: a
// reintroduced blocking prompt would hang the test until the suite's overall
// timeout instead of returning quickly with a connection error.
func TestPolicyDeleteCmd_YesFlagSkipsConfirmationPrompt(t *testing.T) {
	tmpDir := t.TempDir()
	cfg := config.NewDefaultConfig()
	cfg.TLS.CertsDirectory = tmpDir // no cert files present -> getClientConn fails fast

	savedDaemon := gaiaDaemon
	savedYes := policyDeleteYes
	t.Cleanup(func() {
		gaiaDaemon = savedDaemon
		policyDeleteYes = savedYes
	})

	gaiaDaemon = daemon.NewDaemon(cfg)
	policyDeleteYes = true

	done := make(chan error, 1)
	go func() {
		done <- policyDeleteCmd.RunE(policyDeleteCmd, []string{"someclient"})
	}()

	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected an error connecting to a nonexistent daemon, got nil")
		}
		if !strings.Contains(err.Error(), "could not connect to daemon") {
			t.Errorf("expected a connection error, got: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("policyDeleteCmd.RunE did not return within 5s — --yes may not be skipping the confirmation prompt")
	}
}
