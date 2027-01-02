package daemon

import (
	"context"
	"testing"

	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"go.etcd.io/bbolt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Whoever asks for a policy may write a new one when there is none, so a policy
// that is there but cannot be read must not be called missing.
func TestGetPolicy_DamagedIsNotMissing(t *testing.T) {
	d := setupTestDaemon(t, "TestPassphrase123!Secure")
	defer d.LockDB()
	srv := &gaiaAdminServer{d: d}

	get := func() codes.Code {
		_, err := srv.GetPolicy(context.Background(), &pb.GetPolicyRequest{ClientName: "svc"})
		return status.Code(err)
	}
	if got := get(); got != codes.NotFound {
		t.Errorf("without a policy: %v, want NotFound", got)
	}
	if err := d.db.Update(func(tx *bbolt.Tx) error {
		return tx.Bucket([]byte("policies")).Put([]byte("svc"), []byte("{not json"))
	}); err != nil {
		t.Fatal(err)
	}
	if got := get(); got != codes.Internal {
		t.Errorf("with a damaged policy: %v, want Internal", got)
	}
}
