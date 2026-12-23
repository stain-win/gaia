package daemon

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc"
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

// importStream is an in-memory GaiaAdmin_ImportSecretsServer: Recv replays
// reqs, then io.EOF, and SendAndClose keeps the response.
type importStream struct {
	grpc.ServerStream
	reqs []*pb.ImportSecretsRequest
	resp *pb.ImportSecretsResponse
}

func (s *importStream) Recv() (*pb.ImportSecretsRequest, error) {
	if len(s.reqs) == 0 {
		return nil, io.EOF
	}
	req := s.reqs[0]
	s.reqs = s.reqs[1:]
	return req, nil
}

func (s *importStream) SendAndClose(resp *pb.ImportSecretsResponse) error {
	s.resp = resp
	return nil
}

func newImportStream(overwrite bool, items ...*pb.ImportSecretItem) *importStream {
	s := &importStream{reqs: []*pb.ImportSecretsRequest{{
		Payload: &pb.ImportSecretsRequest_Config{Config: &pb.ImportSecretsConfig{Overwrite: overwrite}},
	}}}
	for _, item := range items {
		s.reqs = append(s.reqs, &pb.ImportSecretsRequest{Payload: &pb.ImportSecretsRequest_Item{Item: item}})
	}
	return s
}

// TestImportSecrets_ValidatesNames verifies that a bulk import applies the same
// name checks as AddSecret and DeleteSecret, and that one bad name keeps the
// whole file out. Without the check an import could store a secret that no
// other admin call accepts, so it could never be edited or deleted again.
func TestImportSecrets_ValidatesNames(t *testing.T) {
	tests := []struct {
		name           string
		client, ns, id string
		wantCode       codes.Code
	}{
		{"valid names", "acme", "prod", "api_key", codes.OK},
		{"common client", "common", "shared", "log-level", codes.OK},
		{"uppercase id", "acme", "prod", "DATABASE_URL", codes.InvalidArgument},
		{"empty id", "acme", "prod", "", codes.InvalidArgument},
		{"null byte in id", "acme", "prod", "a\x00b", codes.InvalidArgument},
		{"slash in namespace", "acme", "prod/eu", "api_key", codes.InvalidArgument},
		{"null byte in namespace", "acme", "a\x00b", "c", codes.InvalidArgument},
		{"invalid client name", "Acme", "prod", "api_key", codes.InvalidArgument},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			d := setupTestDaemon(t, "SomeSecurePassphrase123!")
			if err := d.RegisterClient("acme"); err != nil {
				t.Fatalf("failed to register test client: %v", err)
			}
			stream := newImportStream(false,
				&pb.ImportSecretItem{ClientName: "acme", Namespace: "prod", Id: "always-valid", Value: "v1"},
				&pb.ImportSecretItem{ClientName: tc.client, Namespace: tc.ns, Id: tc.id, Value: "hunter2"},
			)

			err := (&gaiaAdminServer{d: d}).ImportSecrets(stream)

			if got := status.Code(err); got != tc.wantCode {
				t.Fatalf("expected code %v, got %v (%v)", tc.wantCode, got, err)
			}
			stored, listErr := d.ListSecrets("acme")
			if listErr != nil {
				t.Fatalf("ListSecrets: %v", listErr)
			}
			if tc.wantCode == codes.OK {
				if stream.resp.GetSecretsImported() != 2 {
					t.Errorf("expected 2 secrets imported, got %d", stream.resp.GetSecretsImported())
				}
				return
			}
			if len(stored) != 0 {
				t.Errorf("a rejected import stored secrets: %v", stored)
			}
			if strings.Contains(err.Error(), "hunter2") {
				t.Errorf("the error leaks a secret value: %v", err)
			}
		})
	}
}

// TestImportSecrets_ListsInvalidNames verifies that the error names every
// offending secret in a stable order, up to the cap, and none of the valid ones.
func TestImportSecrets_ListsInvalidNames(t *testing.T) {
	d := setupTestDaemon(t, "SomeSecurePassphrase123!")
	srv := &gaiaAdminServer{d: d}

	err := srv.ImportSecrets(newImportStream(true,
		&pb.ImportSecretItem{ClientName: "common", Namespace: "prod", Id: "B_KEY"},
		&pb.ImportSecretItem{ClientName: "common", Namespace: "prod", Id: "good"},
		&pb.ImportSecretItem{ClientName: "common", Namespace: "prod", Id: "A_KEY"},
	))
	msg := status.Convert(err).Message()
	if !strings.Contains(msg, `2 secret(s)`) || !strings.Contains(msg, `"common/prod/A_KEY", "common/prod/B_KEY"`) {
		t.Errorf("expected both invalid names, sorted, got: %s", msg)
	}
	if strings.Contains(msg, "good") {
		t.Errorf("the error lists a valid name: %s", msg)
	}

	var many []*pb.ImportSecretItem
	for i := range maxReportedImportNames + 3 {
		many = append(many, &pb.ImportSecretItem{ClientName: "common", Namespace: "prod", Id: fmt.Sprintf("KEY_%02d", i)})
	}
	msg = status.Convert(srv.ImportSecrets(newImportStream(true, many...))).Message()
	if got := strings.Count(msg, "common/prod/"); got != maxReportedImportNames {
		t.Errorf("expected %d listed names, got %d: %s", maxReportedImportNames, got, msg)
	}
	if !strings.Contains(msg, "and 3 more") {
		t.Errorf("expected the rest to be counted: %s", msg)
	}
}
