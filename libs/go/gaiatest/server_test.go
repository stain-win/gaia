package gaiatest_test

import (
	"context"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/stain-win/gaia/libs/go/client"
	"github.com/stain-win/gaia/libs/go/gaiatest"
)

// needsBinary skips a test that has no gaia binary, except in CI, where a
// skipped test would hide that nothing was tested.
func needsBinary(t *testing.T) {
	t.Helper()
	if os.Getenv("GAIA_BIN") != "" {
		return
	}
	if os.Getenv("CI") != "" {
		t.Fatal("GAIA_BIN is not set in CI")
	}
	t.Skip("GAIA_BIN not set; skipping integration test")
}

func connect(t *testing.T, srv *gaiatest.Server) *client.Client {
	t.Helper()
	c, err := client.NewClient(srv.ClientConfig())
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func TestNewServer_ServesTheSecrets(t *testing.T) {
	needsBinary(t)
	// Settings of the developer's own daemon must not reach the test daemon.
	t.Setenv("GAIA_LISTEN_ADDR", "127.0.0.1:1")
	t.Setenv("GAIA_DB_FILE", "/nonexistent/gaia.db")

	want := map[string]map[string]string{
		"app":    {"db-password": "a\nb\tc \"ü😀\" ", "empty-ish": " "},
		"common": {"shared": "for all"},
	}
	srv := gaiatest.NewServer(t, gaiatest.WithSecrets(want))
	c := connect(t, srv)

	got, err := c.ListSecrets(context.Background())
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("ListSecrets = %q, %v\nwant %q", got, err, want)
	}
	if v, err := c.GetSecret(context.Background(), "common", "shared"); err != nil || v != "for all" {
		t.Errorf("GetSecret = %q, %v", v, err)
	}
	if _, err := c.GetSecret(context.Background(), "app", "missing"); err == nil {
		t.Error("a missing secret was found")
	}
}

func TestNewServer_WithoutSecretsIsEmpty(t *testing.T) {
	needsBinary(t)
	got, err := connect(t, gaiatest.NewServer(t)).ListSecrets(context.Background())
	if err != nil || len(got) != 0 {
		t.Errorf("ListSecrets = %q, %v", got, err)
	}
}

// The directory holds a client's files only: no CA key and no admin certificate.
func TestNewServer_CertDirHoldsOnlyTheClientBundle(t *testing.T) {
	needsBinary(t)
	entries, err := os.ReadDir(gaiatest.NewServer(t).CertDir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	if want := []string{"ca.crt", "gaia_client.crt", "gaia_client.key"}; !reflect.DeepEqual(names, want) {
		t.Errorf("files = %v, want %v", names, want)
	}
}

func TestCleanup_LeavesNothingBehind(t *testing.T) {
	needsBinary(t)
	srv := gaiatest.NewServer(t)
	srv.Cleanup()
	srv.Cleanup() // t.Cleanup calls it again

	if _, err := os.Stat(srv.CertDir); !os.IsNotExist(err) {
		t.Errorf("the certificates are still there: %v", err)
	}
	if conn, err := net.DialTimeout("tcp", srv.Addr, time.Second); err == nil {
		_ = conn.Close()
		t.Error("the daemon still listens")
	}
}

// A test run that times out, panics elsewhere or calls os.Exit runs no cleanup.
func TestNewServer_EndsWithTheTestProcess(t *testing.T) {
	needsBinary(t)
	if runtime.GOOS == "windows" {
		t.Skip("there is no guard process on Windows")
	}
	out := filepath.Join(t.TempDir(), "server")
	if os.Getenv("GAIATEST_EXIT") != "" {
		srv := gaiatest.NewServer(t)
		_ = os.WriteFile(os.Getenv("GAIATEST_EXIT"), []byte(srv.Addr+"\n"+srv.CertDir), 0o600)
		os.Exit(1)
	}
	cmd := exec.Command(os.Args[0], "-test.run=^TestNewServer_EndsWithTheTestProcess$")
	cmd.Env = append(os.Environ(), "GAIATEST_EXIT="+out)
	_ = cmd.Run()
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	addr, certDir, _ := strings.Cut(string(data), "\n")
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		conn, dialErr := net.DialTimeout("tcp", addr, time.Second)
		if dialErr == nil {
			_ = conn.Close()
		}
		_, statErr := os.Stat(certDir)
		if dialErr != nil && os.IsNotExist(statErr) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("left behind: daemon %v, files %v", dialErr == nil, statErr == nil)
		}
	}
}
