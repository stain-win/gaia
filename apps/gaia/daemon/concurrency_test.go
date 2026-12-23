package daemon

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/certs"
	"github.com/stain-win/gaia/apps/gaia/config"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
)

// Handlers read the lock state, the policy store and the CA key while Lock and
// Unlock replace them. Run with -race: any call may fail with "daemon is
// locked", none may race or panic.
func TestHandlers_ConcurrentWithLockAndUnlock(t *testing.T) {
	const pass = "dev"
	d := setupTestDaemonUnsafe(t, pass)
	t.Cleanup(d.LockDB)
	if err := d.RegisterClient("app"); err != nil {
		t.Fatalf("RegisterClient: %v", err)
	}

	admin := &gaiaAdminServer{d: d}
	client := &gaiaClientServer{daemon: d}
	ctx := ctxWithCert("app", nil)
	pol := &pb.Policy{ClientName: "app", Rules: []*pb.PolicyRule{{Path: "app/*", Capabilities: []string{"read", "list"}}}}

	calls := []func(){
		func() { _, _ = admin.ListPolicies(ctx, &pb.ListPoliciesRequest{}) },
		func() { _, _ = admin.GetPolicy(ctx, &pb.GetPolicyRequest{ClientName: "app"}) },
		func() { _, _ = admin.SetPolicy(ctx, &pb.SetPolicyRequest{Policy: pol}) },
		func() { _, _ = admin.DeletePolicy(ctx, &pb.DeletePolicyRequest{ClientName: "other"}) },
		func() { _, _ = admin.RegisterClient(ctx, &pb.RegisterClientRequest{ClientName: "app"}) },
		func() { _, _ = admin.GetStatus(ctx, &pb.GetStatusRequest{}) },
		func() { _, _ = admin.ListSecrets(ctx, &pb.ListSecretsRequest{ClientName: "app"}) },
		func() { _ = d.authorizePeer(ctx, listSecretsMethod) },
		func() { _, _ = client.ListSecrets(ctx, &pb.ClientListSecretsRequest{}) },
		func() { _, _ = client.GetSecret(ctx, &pb.GetSecretRequest{Namespace: "production", Id: "x"}) },
	}

	done := make(chan struct{})
	var wg sync.WaitGroup
	for _, call := range calls {
		wg.Go(func() {
			for {
				select {
				case <-done:
					return
				default:
					call()
				}
			}
		})
	}
	for range 3 {
		if _, err := admin.Lock(context.Background(), &pb.LockRequest{}); err != nil {
			t.Errorf("Lock: %v", err)
		}
		if err := d.UnlockDB(pass); err != nil {
			t.Errorf("UnlockDB: %v", err)
		}
	}
	close(done)
	wg.Wait()
}

// A self-unlock whose passphrase is right but whose CA key is unreadable must
// return an error, and the failed attempt must reach the audit log.
func TestStart_SelfUnlockWithoutCAKey(t *testing.T) {
	const pass = "StrongTestPassphrase123!"
	d := setupTestDaemon(t, pass)
	d.LockDB()

	dir := d.config.TLS.CertsDirectory
	passFile := filepath.Join(dir, "passphrase")
	if err := os.WriteFile(passFile, []byte(pass), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := certs.GenerateServerCertificate(d.config, "localhost"); err != nil {
		t.Fatalf("GenerateServerCertificate: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "ca.key")); err != nil {
		t.Fatal(err)
	}
	auditLog := filepath.Join(dir, "audit.log")

	cfg := *d.config
	cfg.Daemon.ListenAddr = "127.0.0.1:0"
	cfg.PassphraseFile = passFile
	cfg.Audit = config.AuditConfig{Enabled: true, LogRequest: true, LogResponse: true, HMACKey: "made-up",
		Backends: []config.AuditBackendConfig{{Type: "file", Path: auditLog}}}
	if err := NewDaemon(&cfg).Start(&cfg); err == nil {
		t.Fatal("Start succeeded without a CA key")
	}
	entries, err := os.ReadFile(auditLog)
	if err != nil {
		t.Fatalf("read the audit log: %v", err)
	}
	if len(entries) == 0 {
		t.Error("the failed self-unlock is missing from the audit log")
	}
}
