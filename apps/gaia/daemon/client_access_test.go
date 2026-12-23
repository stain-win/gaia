package daemon

import (
	"context"
	"errors"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/certs"
	gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"
	"github.com/stain-win/gaia/apps/gaia/policy"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const listSecretsMethod = "/gaia.GaiaClient/ListSecrets"

// listAs runs ListSecrets the way the server does: the authorization
// interceptor first, then the handler. The result is flattened to
// "namespace/id" -> value.
func listAs(t *testing.T, d *Daemon, ctx context.Context, namespace string) (map[string]string, error) {
	t.Helper()
	srv := &gaiaClientServer{daemon: d}
	resp, err := d.authUnaryInterceptor()(ctx,
		&pb.ClientListSecretsRequest{Namespace: namespace},
		&grpc.UnaryServerInfo{FullMethod: listSecretsMethod},
		func(ctx context.Context, req any) (any, error) {
			return srv.ListSecrets(ctx, req.(*pb.ClientListSecretsRequest))
		})
	if err != nil {
		return nil, err
	}
	got := map[string]string{}
	for _, ns := range resp.(*pb.ListSecretsResponse).Namespaces {
		for _, s := range ns.Secrets {
			got[ns.Name+"/"+s.Id] = s.Value
		}
	}
	return got, nil
}

func assertSecrets(t *testing.T, got map[string]string, want ...string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("got %d secrets %v, want %v", len(got), keysOf(got), want)
	}
	for _, w := range want {
		if _, ok := got[w]; !ok {
			t.Errorf("secret %q is missing from %v", w, keysOf(got))
		}
	}
}

func keysOf(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func newClientAccessDaemon(t *testing.T) *Daemon {
	t.Helper()
	d := setupTestDaemon(t, "StrongTestPassphrase123!")
	t.Cleanup(d.LockDB)
	if err := d.RegisterClient("app"); err != nil {
		t.Fatalf("RegisterClient: %v", err)
	}
	for _, s := range [][4]string{
		{"app", "production", "database_url", "made-up-prod"},
		{"app", "staging", "database_url", "made-up-staging"},
		{"common", "common", "shared_key", "made-up-shared"},
	} {
		if err := d.AddSecret(s[0], s[1], s[2], s[3]); err != nil {
			t.Fatalf("AddSecret(%v): %v", s[:3], err)
		}
	}
	return d
}

func setRules(t *testing.T, d *Daemon, client string, rules ...policy.PolicyRule) {
	t.Helper()
	if err := d.policyStore.SetPolicy(policy.Policy{ClientName: client, Rules: rules}); err != nil {
		t.Fatalf("SetPolicy: %v", err)
	}
}

func rule(path string, caps ...policy.Capability) policy.PolicyRule {
	return policy.PolicyRule{Path: path, Capabilities: caps}
}

func TestClientListSecrets_EnforcesPolicy(t *testing.T) {
	const read, list = policy.CapabilityRead, policy.CapabilityList

	tests := []struct {
		name      string
		policy    func(t *testing.T, d *Daemon)
		namespace string
		want      []string
		wantCode  codes.Code
	}{
		{
			name:   "default policy keeps own and common secrets",
			policy: func(*testing.T, *Daemon) {},
			want:   []string{"production/database_url", "staging/database_url", "common/shared_key"},
		},
		{
			name:      "default policy with a namespace filter",
			policy:    func(*testing.T, *Daemon) {},
			namespace: "production",
			want:      []string{"production/database_url"},
		},
		{
			name:   "one namespace granted",
			policy: func(t *testing.T, d *Daemon) { setRules(t, d, "app", rule("app/production/*", read, list)) },
			want:   []string{"production/database_url"},
		},
		{
			name:      "filter on a namespace that is not granted",
			policy:    func(t *testing.T, d *Daemon) { setRules(t, d, "app", rule("app/production/*", read, list)) },
			namespace: "common",
		},
		{
			name: "read and list from separate rules",
			policy: func(t *testing.T, d *Daemon) {
				setRules(t, d, "app", rule("app/*", list), rule("app/staging/*", read))
			},
			want: []string{"staging/database_url"},
		},
		{
			// The Go client library lists once when it connects, so this is not an error.
			name:   "read without list",
			policy: func(t *testing.T, d *Daemon) { setRules(t, d, "app", rule("app/*", read)) },
		},
		{
			name:   "list without read",
			policy: func(t *testing.T, d *Daemon) { setRules(t, d, "app", rule("app/*", list)) },
		},
		{
			name: "deleted policy",
			policy: func(t *testing.T, d *Daemon) {
				if err := d.policyStore.DeletePolicy("app"); err != nil {
					t.Fatalf("DeletePolicy: %v", err)
				}
			},
			wantCode: codes.PermissionDenied,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := newClientAccessDaemon(t)
			tc.policy(t, d)
			got, err := listAs(t, d, ctxWithCert("app", nil), tc.namespace)
			if status.Code(err) != tc.wantCode {
				t.Fatalf("status = %v (%v), want %v; secrets %v", status.Code(err), err, tc.wantCode, keysOf(got))
			}
			assertSecrets(t, got, tc.want...)
		})
	}
}

// A certificate signed by the CA is not enough: its client must be registered.
func TestClientService_RejectsUnregisteredCertificate(t *testing.T) {
	d := newClientAccessDaemon(t)

	for _, ns := range []string{"", "common", "production"} {
		got, err := listAs(t, d, ctxWithCert("never-registered", nil), ns)
		if status.Code(err) != codes.PermissionDenied {
			t.Errorf("namespace %q: status = %v, want PermissionDenied; secrets %v", ns, status.Code(err), keysOf(got))
		}
	}
	if err := d.authorizePeer(ctxWithCert("never-registered", nil), "/gaia.GaiaClient/GetSecret"); status.Code(err) != codes.PermissionDenied {
		t.Errorf("GetSecret: status = %v, want PermissionDenied", status.Code(err))
	}

	if err := d.RevokeClient("app"); err != nil {
		t.Fatalf("RevokeClient: %v", err)
	}
	if got, err := listAs(t, d, ctxWithCert("app", nil), ""); status.Code(err) != codes.PermissionDenied {
		t.Errorf("revoked client: status = %v, want PermissionDenied; secrets %v", status.Code(err), keysOf(got))
	}
}

// `gaia exec` with the admin certificate lists the common secrets. An admin may
// read every secret through GaiaAdmin, so this stays, for certificates from
// before the admin marker too.
func TestClientListSecrets_AdminCertificateKeepsCommon(t *testing.T) {
	d := newClientAccessDaemon(t)
	d.config.TLS.AdminCommonNames = []string{"gaia_client"}

	for name, ctx := range map[string]context.Context{
		"admin marker":     ctxWithCert("ops", []string{certs.AdminOU}),
		"admin name alone": ctxWithCert("gaia_client", nil),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := listAs(t, d, ctx, "")
			if err != nil {
				t.Fatalf("ListSecrets: %v", err)
			}
			assertSecrets(t, got, "common/shared_key")
		})
	}
}

func TestRegisterClient_RefusesPrivilegedNames(t *testing.T) {
	d := setupTestDaemon(t, "StrongTestPassphrase123!")
	t.Cleanup(d.LockDB)
	d.config.TLS.AdminCommonNames = []string{"gaia_client", "ops-admin"}
	srv := &gaiaAdminServer{d: d}

	for _, name := range []string{"gaia", "gaia_client", "ops-admin", "common"} {
		_, err := srv.RegisterClient(context.Background(), &pb.RegisterClientRequest{ClientName: name})
		if status.Code(err) != codes.InvalidArgument {
			t.Errorf("RegisterClient(%q): status = %v, want InvalidArgument", name, status.Code(err))
		}
		if err := d.RegisterClient(name); !errors.Is(err, gaiaerrors.ErrReservedName) {
			t.Errorf("Daemon.RegisterClient(%q) = %v, want ErrReservedName", name, err)
		}
	}

	// An emptied allow-list still reserves the names Gaia itself uses.
	d.config.TLS.AdminCommonNames = nil
	if err := d.RegisterClient("gaia_client"); !errors.Is(err, gaiaerrors.ErrReservedName) {
		t.Errorf("Daemon.RegisterClient(gaia_client) with an empty allow-list = %v, want ErrReservedName", err)
	}
	if err := d.RegisterClient("gaia-web"); err != nil {
		t.Errorf("Daemon.RegisterClient(gaia-web) = %v, want nil", err)
	}
}
