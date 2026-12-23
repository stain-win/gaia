package tui

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/cursor"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/huh"
	"github.com/stain-win/gaia/apps/gaia/config"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

// The policy delete dialog, driven the way the Bubble Tea runtime drives it:
// every key goes through model.Update, and every command the model returns is
// run and its message fed back, down to the gRPC call that reaches a daemon.
// Sending the result message by hand (as TestUpdatePolicyFlow does for
// policyDeletedMsg) skips the dialog and cannot tell whether "Yes" deletes.

// fakeAdmin is a GaiaAdmin daemon that answers DeletePolicy only and records
// the client names it was asked to delete.
type fakeAdmin struct {
	pb.UnimplementedGaiaAdminServer

	mu      sync.Mutex
	deleted []string
}

func (f *fakeAdmin) DeletePolicy(_ context.Context, in *pb.DeletePolicyRequest) (*pb.DeletePolicyResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.deleted = append(f.deleted, in.GetClientName())
	return &pb.DeletePolicyResponse{}, nil
}

func (f *fakeAdmin) deletedClients() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.deleted...)
}

// startFakeAdmin serves a fakeAdmin over mTLS on a loopback port and returns
// it with a config whose admin connection reaches it. The certificates live
// in a test directory and are throwaway ECDSA ones: the TUI only needs a
// daemon it can dial.
func startFakeAdmin(t *testing.T) (*fakeAdmin, *config.Config) {
	t.Helper()
	dir := t.TempDir()

	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("CA key: %v", err)
	}
	caTmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTmpl, caTmpl, &caKey.PublicKey, caKey)
	if err != nil {
		t.Fatalf("CA certificate: %v", err)
	}
	caCert, err := x509.ParseCertificate(caDER)
	if err != nil {
		t.Fatalf("parse CA certificate: %v", err)
	}
	writePEM(t, filepath.Join(dir, "ca.crt"), "CERTIFICATE", caDER)

	issue := func(name string, serial int64, usage x509.ExtKeyUsage) {
		key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		if err != nil {
			t.Fatalf("%s key: %v", name, err)
		}
		tmpl := &x509.Certificate{
			SerialNumber: big.NewInt(serial),
			Subject:      pkix.Name{CommonName: name},
			NotBefore:    time.Now().Add(-time.Hour),
			NotAfter:     time.Now().Add(time.Hour),
			KeyUsage:     x509.KeyUsageDigitalSignature,
			ExtKeyUsage:  []x509.ExtKeyUsage{usage},
			DNSNames:     []string{"localhost"},
			IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		}
		der, err := x509.CreateCertificate(rand.Reader, tmpl, caCert, &key.PublicKey, caKey)
		if err != nil {
			t.Fatalf("%s certificate: %v", name, err)
		}
		keyDER, err := x509.MarshalECPrivateKey(key)
		if err != nil {
			t.Fatalf("%s key encoding: %v", name, err)
		}
		writePEM(t, filepath.Join(dir, name+".crt"), "CERTIFICATE", der)
		writePEM(t, filepath.Join(dir, name+".key"), "EC PRIVATE KEY", keyDER)
	}
	issue("server", 2, x509.ExtKeyUsageServerAuth)
	issue("admin", 3, x509.ExtKeyUsageClientAuth)

	serverCert, err := tls.LoadX509KeyPair(filepath.Join(dir, "server.crt"), filepath.Join(dir, "server.key"))
	if err != nil {
		t.Fatalf("load server certificate: %v", err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(caCert)

	lis, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	srv := grpc.NewServer(grpc.Creds(credentials.NewTLS(&tls.Config{
		Certificates: []tls.Certificate{serverCert},
		ClientCAs:    pool,
		ClientAuth:   tls.RequireAndVerifyClientCert,
		MinVersion:   tls.VersionTLS13,
	})))
	admin := &fakeAdmin{}
	pb.RegisterGaiaAdminServer(srv, admin)
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	cfg := &config.Config{}
	cfg.Daemon.ListenAddr = lis.Addr().String()
	cfg.TLS.CertsDirectory = dir
	cfg.TLS.CACert = "ca.crt"
	cfg.GaiaClientCertFile = "admin.crt"
	cfg.GaiaClientKeyFile = "admin.key"
	return admin, cfg
}

func writePEM(t *testing.T, path, kind string, der []byte) {
	t.Helper()
	data := pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der})
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// cmdMsgs runs cmd and returns the messages it produces, with batches and
// sequences unpacked into their own messages. Animation ticks are dropped:
// they only move frames, and a busy message would keep them coming.
func cmdMsgs(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	msg := cmd()
	switch msg := msg.(type) {
	case nil, uiTickMsg:
		return nil
	case tea.BatchMsg:
		var out []tea.Msg
		for _, c := range msg {
			out = append(out, cmdMsgs(c)...)
		}
		return out
	}
	// So is the cursor of a text field, which would blink forever.
	if reflect.TypeOf(msg).PkgPath() == reflect.TypeOf(cursor.BlinkMsg{}).PkgPath() {
		return nil
	}
	// tea.Sequence yields an unexported slice of commands.
	cmdSlice := reflect.TypeOf([]tea.Cmd(nil))
	if v := reflect.ValueOf(msg); v.Kind() == reflect.Slice && v.Type().ConvertibleTo(cmdSlice) {
		var out []tea.Msg
		for _, c := range v.Convert(cmdSlice).Interface().([]tea.Cmd) {
			out = append(out, cmdMsgs(c)...)
		}
		return out
	}
	return []tea.Msg{msg}
}

// drive sends msgs to the model in order. After each one it runs the commands
// the model returned and feeds their messages back until none is left, which
// is what the runtime does between two key presses.
func drive(t *testing.T, m *model, msgs ...tea.Msg) *model {
	t.Helper()
	for _, msg := range msgs {
		queue := []tea.Msg{msg}
		for steps := 0; len(queue) > 0; steps++ {
			if steps > 200 {
				t.Fatalf("the model did not settle after %T", msg)
			}
			next, cmd := m.Update(queue[0])
			queue = queue[1:]
			m = next.(*model)
			queue = append(queue, cmdMsgs(cmd)...)
		}
	}
	return m
}

// openPolicyDeleteDialog returns a model showing the delete confirmation for
// client, opened the way the Policies menu opens it: the policy arrives from
// the daemon while "delete" is the pending operation.
func openPolicyDeleteDialog(t *testing.T, cfg *config.Config, client string) *model {
	t.Helper()
	m := newTestModel(t, 80, 24)
	m.config = cfg
	m.activeScreen = selectPolicyClient
	m.policyOperation = "delete"
	m = drive(t, m, policyLoadedMsg{policy: testPolicy(client)})
	if m.activeScreen != deletePolicy {
		t.Fatalf("screen = %v, want the delete confirmation", m.activeScreen)
	}
	if m.policyDeleteModel == nil || m.policyDeleteModel.form == nil {
		t.Fatal("the delete confirmation has no form")
	}
	return m
}

func TestPolicyDeleteDialog(t *testing.T) {
	keyLeft := tea.KeyMsg{Type: tea.KeyLeft}
	keyRight := tea.KeyMsg{Type: tea.KeyRight}

	cases := []struct {
		name string
		keys []tea.Msg

		wantDeleted []string
		wantMsg     string
		wantMsgType messageType
	}{
		{
			name:        "y deletes",
			keys:        []tea.Msg{runeKey("y")},
			wantDeleted: []string{"svc"},
			wantMsg:     "Policy deleted for 'svc'",
			wantMsgType: msgSuccess,
		},
		{
			name:        "moving to Yes and pressing enter deletes",
			keys:        []tea.Msg{keyLeft, keyEnter},
			wantDeleted: []string{"svc"},
			wantMsg:     "Policy deleted for 'svc'",
			wantMsgType: msgSuccess,
		},
		{
			// The dialog opens on "No, cancel": enter alone must not delete.
			name:        "enter on the default answer keeps the policy",
			keys:        []tea.Msg{keyEnter},
			wantMsg:     "Deletion cancelled",
			wantMsgType: msgInfo,
		},
		{
			name:        "n keeps the policy",
			keys:        []tea.Msg{runeKey("n")},
			wantMsg:     "Deletion cancelled",
			wantMsgType: msgInfo,
		},
		{
			name:        "moving to Yes and back to No keeps the policy",
			keys:        []tea.Msg{keyLeft, keyRight, keyEnter},
			wantMsg:     "Deletion cancelled",
			wantMsgType: msgInfo,
		},
		{
			// Esc leaves the dialog the way it leaves every policy screen:
			// back to the menu with the message bar cleared.
			name:        "esc keeps the policy",
			keys:        []tea.Msg{keyEsc},
			wantMsg:     "",
			wantMsgType: msgInfo,
		},
		{
			name:        "esc after moving to Yes keeps the policy",
			keys:        []tea.Msg{keyLeft, keyEsc},
			wantMsg:     "",
			wantMsgType: msgInfo,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			admin, cfg := startFakeAdmin(t)
			m := openPolicyDeleteDialog(t, cfg, "svc")

			m = drive(t, m, tc.keys...)

			if got := admin.deletedClients(); !reflect.DeepEqual(got, tc.wantDeleted) {
				t.Errorf("DeletePolicy calls = %q, want %q", got, tc.wantDeleted)
			}
			if m.activeScreen != policyManagement {
				t.Errorf("screen = %v, want the Policies menu (%v)", m.activeScreen, policyManagement)
			}
			if m.statusMessage != tc.wantMsg {
				t.Errorf("message = %q, want %q", m.statusMessage, tc.wantMsg)
			}
			if m.statusMessageType != tc.wantMsgType {
				t.Errorf("message type = %v, want %v", m.statusMessageType, tc.wantMsgType)
			}
			if m.policyDeleteModel != nil {
				t.Error("the delete confirmation is still held after it closed")
			}
		})
	}
}

// TestPolicyDeleteDialogSendsDeleteOnce covers the wait between the answer and
// the daemon's reply: keys pressed then must not send the delete again.
func TestPolicyDeleteDialogSendsDeleteOnce(t *testing.T) {
	admin, cfg := startFakeAdmin(t)
	m := openPolicyDeleteDialog(t, cfg, "svc")

	// Answer "Yes", but hold the command the model returns when the form
	// completes instead of running it: the delete is in flight.
	var held tea.Cmd
	queue := []tea.Msg{runeKey("y")}
	for steps := 0; len(queue) > 0; steps++ {
		if steps > 200 {
			t.Fatal("the model did not settle after the answer")
		}
		next, cmd := m.Update(queue[0])
		queue = queue[1:]
		m = next.(*model)
		if m.policyDeleteModel != nil && m.policyDeleteModel.form.State == huh.StateCompleted {
			held = cmd
			break
		}
		queue = append(queue, cmdMsgs(cmd)...)
	}
	if held == nil {
		t.Fatal("answering Yes did not complete the form")
	}
	if want := "Deleting policy for 'svc'..."; m.statusMessage != want {
		t.Errorf("message while waiting = %q, want %q", m.statusMessage, want)
	}

	m = drive(t, m, keyEnter, runeKey("y"))
	if got := admin.deletedClients(); len(got) != 0 {
		t.Errorf("DeletePolicy calls from keys pressed while waiting = %q, want none", got)
	}
	if m.activeScreen != deletePolicy {
		t.Errorf("screen while waiting = %v, want the delete confirmation (%v)", m.activeScreen, deletePolicy)
	}

	// The held command runs and its reply closes the dialog.
	m = drive(t, m, cmdMsgs(held)...)
	if got, want := admin.deletedClients(), []string{"svc"}; !reflect.DeepEqual(got, want) {
		t.Errorf("DeletePolicy calls = %q, want %q", got, want)
	}
	if want := "Policy deleted for 'svc'"; m.statusMessage != want || m.statusMessageType != msgSuccess {
		t.Errorf("message = %q (type %v), want %q (type %v)", m.statusMessage, m.statusMessageType, want, msgSuccess)
	}
	if m.activeScreen != policyManagement {
		t.Errorf("screen = %v, want the Policies menu (%v)", m.activeScreen, policyManagement)
	}
}

// TestPolicyDeleteDialogReportsDaemonError pins the other end of a confirmed
// delete: when the daemon cannot be reached the dialog closes with the error,
// not with a success message.
func TestPolicyDeleteDialogReportsDaemonError(t *testing.T) {
	admin, cfg := startFakeAdmin(t)
	// No admin certificate: the connection fails before any call is made.
	cfg.GaiaClientCertFile = "missing.crt"
	m := openPolicyDeleteDialog(t, cfg, "svc")

	m = drive(t, m, runeKey("y"))

	if got := admin.deletedClients(); len(got) != 0 {
		t.Errorf("DeletePolicy calls = %q, want none", got)
	}
	if m.activeScreen != policyManagement {
		t.Errorf("screen = %v, want the Policies menu (%v)", m.activeScreen, policyManagement)
	}
	if m.statusMessageType != msgError {
		t.Errorf("message type = %v, want an error; message = %q", m.statusMessageType, m.statusMessage)
	}
}
