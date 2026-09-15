package daemon

import (
	"context"
	"testing"

	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// TestDeleteSecret_ValidatesInput verifies that the DeleteSecret gRPC handler
// rejects malformed client_name/namespace/id fields exactly like AddSecret
// does, before the request ever reaches daemon.DeleteSecret. In particular a
// null byte embedded in namespace or id must be rejected — otherwise a caller
// could pick a (namespace, id) pair whose null-byte-delimited concatenation
// collides with a different legitimate (namespace, id) pair's composite DB
// key (CR-03).
func TestDeleteSecret_ValidatesInput(t *testing.T) {
	d := setupTestDaemon(t, "SomeSecurePassphrase123!")
	srv := &gaiaAdminServer{d: d}

	if err := d.RegisterClient("acme"); err != nil {
		t.Fatalf("failed to register test client: %v", err)
	}
	if err := d.AddSecret("acme", "prod", "api-key", "s3cr3t"); err != nil {
		t.Fatalf("failed to seed test secret: %v", err)
	}

	tests := []struct {
		name       string
		clientName string
		namespace  string
		id         string
		wantCode   codes.Code
	}{
		{
			name:       "valid request succeeds",
			clientName: "acme",
			namespace:  "prod",
			id:         "api-key",
			wantCode:   codes.OK,
		},
		{
			name:       "null byte in namespace rejected",
			clientName: "acme",
			namespace:  "a\x00b",
			id:         "c",
			wantCode:   codes.InvalidArgument,
		},
		{
			name:       "null byte in id rejected",
			clientName: "acme",
			namespace:  "a",
			id:         "b\x00c",
			wantCode:   codes.InvalidArgument,
		},
		{
			name:       "invalid client name rejected",
			clientName: "not valid!",
			namespace:  "prod",
			id:         "api-key",
			wantCode:   codes.InvalidArgument,
		},
		{
			name:       "invalid namespace rejected",
			clientName: "acme",
			namespace:  "Not_Valid/Ns",
			id:         "api-key",
			wantCode:   codes.InvalidArgument,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := srv.DeleteSecret(context.Background(), &pb.DeleteSecretRequest{
				ClientName: tc.clientName,
				Namespace:  tc.namespace,
				Id:         tc.id,
			})

			if tc.wantCode == codes.OK {
				if err != nil {
					t.Fatalf("expected success, got error: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected error with code %v, got nil", tc.wantCode)
			}
			st, ok := status.FromError(err)
			if !ok {
				t.Fatalf("expected a gRPC status error, got: %v", err)
			}
			if st.Code() != tc.wantCode {
				t.Errorf("expected code %v, got %v (message: %s)", tc.wantCode, st.Code(), st.Message())
			}
		})
	}
}
