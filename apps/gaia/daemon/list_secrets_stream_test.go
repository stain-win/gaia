package daemon

import (
	"testing"

	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"go.etcd.io/bbolt"
	"google.golang.org/grpc"
)

// recordingStream keeps what the daemon sends on a ListSecretsStream.
type recordingStream struct {
	grpc.ServerStream
	sent []*pb.ListSecretsStreamResponse
}

func (s *recordingStream) Send(r *pb.ListSecretsStreamResponse) error {
	s.sent = append(s.sent, r)
	return nil
}

func streamCommonSecrets(t *testing.T, d *Daemon, reportUnreadable bool) []*pb.ListSecretsStreamResponse {
	t.Helper()
	stream := &recordingStream{}
	req := &pb.ListSecretsRequest{ClientName: "common", ReportUnreadable: reportUnreadable}
	if err := (&gaiaAdminServer{d: d}).ListSecretsStream(req, stream); err != nil {
		t.Fatalf("ListSecretsStream: %v", err)
	}
	return stream.sent
}

func TestListSecretsStream_SendsValuesAsStored(t *testing.T) {
	d := setupTestDaemon(t, "TestPassphrase123!Secure")
	defer d.LockDB()

	want := "a\x00b\nc\td \x00"
	if err := d.AddSecret("common", "common", "binary", want); err != nil {
		t.Fatal(err)
	}

	sent := streamCommonSecrets(t, d, false)
	if len(sent) != 1 || sent[0].Secret.Value != want {
		t.Fatalf("value changed on the way out: got %q, want %q", sent, want)
	}
}

func TestListSecretsStream_UnreadableSecrets(t *testing.T) {
	d := setupTestDaemon(t, "TestPassphrase123!Secure")
	defer d.LockDB()

	for _, id := range []string{"damaged", "good"} {
		if err := d.AddSecret("common", "common", id, "value-of-"+id); err != nil {
			t.Fatal(err)
		}
	}
	err := d.db.Update(func(tx *bbolt.Tx) error {
		client, _, err := d.findClientByName(tx, "common")
		if err != nil {
			return err
		}
		b := tx.Bucket([]byte(secretsBucket))
		if err := b.Put(constructDBKey(client.ID, "common", "damaged"), []byte("not a ciphertext")); err != nil {
			return err
		}
		// An entry whose key has no separator between the namespace and the id.
		return b.Put([]byte(client.ID+"\x00noseparator"), []byte("x"))
	})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("left out by default, as older commands expect", func(t *testing.T) {
		sent := streamCommonSecrets(t, d, false)
		if len(sent) != 1 || sent[0].Secret.Id != "good" || sent[0].Unreadable {
			t.Fatalf("got %v, want only the good secret", sent)
		}
	})

	t.Run("named on request, without a value", func(t *testing.T) {
		unreadable := map[string]bool{}
		readable := 0
		for _, r := range streamCommonSecrets(t, d, true) {
			if !r.Unreadable {
				readable++
				continue
			}
			if r.Secret.Value != "" {
				t.Errorf("unreadable secret %q carries a value", r.Secret.Id)
			}
			unreadable[r.Namespace+"/"+r.Secret.Id] = true
		}
		if readable != 1 || len(unreadable) != 2 || !unreadable["common/damaged"] || !unreadable["noseparator/"] {
			t.Fatalf("readable %d, unreadable %v", readable, unreadable)
		}
	})
}
