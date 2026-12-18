package daemon

import (
	"errors"
	"testing"

	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
	"github.com/stain-win/gaia/apps/gaia/policy"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestGetSecret_NamespaceResolution pins the D-24 resolution order of GetSecret
// (the caller's own namespace, then the shared common namespace, then the legacy
// namespace named after another registered client) and the status code that every
// resolution or policy outcome maps to. INTERNAL must never be returned for any of
// them.
func TestGetSecret_NamespaceResolution(t *testing.T) {
	const caller = "app"

	mustRegister := func(t *testing.T, d *Daemon, name string) {
		t.Helper()
		if err := d.RegisterClient(name); err != nil {
			t.Fatalf("RegisterClient(%q): %v", name, err)
		}
	}
	mustAdd := func(t *testing.T, d *Daemon, client, ns, id, value string) {
		t.Helper()
		if err := d.AddSecret(client, ns, id, value); err != nil {
			t.Fatalf("AddSecret(%q, %q, %q): %v", client, ns, id, err)
		}
	}
	mustPolicy := func(t *testing.T, d *Daemon, paths ...string) {
		t.Helper()
		rules := make([]policy.PolicyRule, 0, len(paths))
		for _, p := range paths {
			rules = append(rules, policy.PolicyRule{
				Path:         p,
				Capabilities: []policy.Capability{policy.CapabilityRead},
			})
		}
		if err := d.policyStore.SetPolicy(policy.Policy{ClientName: caller, Rules: rules}); err != nil {
			t.Fatalf("SetPolicy: %v", err)
		}
	}

	tests := []struct {
		name      string
		setup     func(t *testing.T, d *Daemon)
		namespace string
		id        string
		wantValue string
		wantErr   error
		wantCode  codes.Code
	}{
		{
			name: "own namespace is read by name",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustAdd(t, d, caller, "production", "database_url", "postgres://own")
				mustPolicy(t, d, "app/*")
			},
			namespace: "production",
			id:        "database_url",
			wantValue: "postgres://own",
			wantCode:  codes.OK,
		},
		{
			name: "own namespace, id absent",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustAdd(t, d, caller, "production", "database_url", "postgres://own")
				mustPolicy(t, d, "app/*")
			},
			namespace: "production",
			id:        "no_such_id",
			wantErr:   gaiaerrors.ErrSecretNotFound,
			wantCode:  codes.NotFound,
		},
		{
			name: "own namespace, policy grants only common",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustAdd(t, d, caller, "production", "database_url", "postgres://own")
				mustPolicy(t, d, "common/*")
			},
			namespace: "production",
			id:        "database_url",
			wantErr:   gaiaerrors.ErrPermissionDenied,
			wantCode:  codes.PermissionDenied,
		},
		{
			name: "common namespace",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustAdd(t, d, "common", "common", "shared_key", "shared-value")
				mustPolicy(t, d, "common/*")
			},
			namespace: "common",
			id:        "shared_key",
			wantValue: "shared-value",
			wantCode:  codes.OK,
		},
		{
			name: "own namespace named common shadows the shared one",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustAdd(t, d, "common", "common", "k", "shared-value")
				mustAdd(t, d, caller, "common", "k", "own-value")
				mustPolicy(t, d, "app/*", "common/*")
			},
			namespace: "common",
			id:        "k",
			wantValue: "own-value",
			wantCode:  codes.OK,
		},
		{
			name: "legacy namespace named after another client",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustRegister(t, d, "svc-b")
				mustAdd(t, d, "svc-b", "svc-b", "token", "svc-b-token")
				mustPolicy(t, d, "svc-b/svc-b/*")
			},
			namespace: "svc-b",
			id:        "token",
			wantValue: "svc-b-token",
			wantCode:  codes.OK,
		},
		{
			name: "legacy namespace without a granting rule",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustRegister(t, d, "svc-b")
				mustAdd(t, d, "svc-b", "svc-b", "token", "svc-b-token")
				mustPolicy(t, d, "app/*", "common/*")
			},
			namespace: "svc-b",
			id:        "token",
			wantErr:   gaiaerrors.ErrPermissionDenied,
			wantCode:  codes.PermissionDenied,
		},
		{
			name: "unresolved namespace, own-path policy permits",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustPolicy(t, d, "app/*")
			},
			namespace: "nowhere",
			id:        "k",
			wantErr:   gaiaerrors.ErrSecretNotFound,
			wantCode:  codes.NotFound,
		},
		{
			name: "unresolved namespace, own-path policy denies",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustPolicy(t, d, "common/*")
			},
			namespace: "nowhere",
			id:        "k",
			wantErr:   gaiaerrors.ErrPermissionDenied,
			wantCode:  codes.PermissionDenied,
		},
		{
			name: "caller without a policy",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustAdd(t, d, caller, "production", "database_url", "postgres://own")
				if err := d.policyStore.DeletePolicy(caller); err != nil {
					t.Fatalf("DeletePolicy: %v", err)
				}
			},
			namespace: "production",
			id:        "database_url",
			wantErr:   gaiaerrors.ErrPermissionDenied,
			wantCode:  codes.PermissionDenied,
		},
		{
			name: "locked daemon",
			setup: func(t *testing.T, d *Daemon) {
				mustRegister(t, d, caller)
				mustAdd(t, d, caller, "production", "database_url", "postgres://own")
				d.LockDB()
			},
			namespace: "production",
			id:        "database_url",
			wantErr:   gaiaerrors.ErrDaemonLocked,
			wantCode:  codes.FailedPrecondition,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := setupTestDaemon(t, "OldSecurePassphrase123!")
			defer d.LockDB()
			tt.setup(t, d)

			got, err := d.GetSecret(caller, tt.namespace, tt.id)

			if tt.wantErr == nil && err != nil {
				t.Fatalf("GetSecret returned error %v, want none", err)
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("GetSecret error = %v, want errors.Is %v", err, tt.wantErr)
			}
			if code := status.Code(mapErrorToGRPCStatus(err)); code != tt.wantCode {
				t.Errorf("gRPC code = %v, want %v (err = %v)", code, tt.wantCode, err)
			}
			if got != tt.wantValue {
				t.Errorf("value = %q, want %q", got, tt.wantValue)
			}
		})
	}
}
