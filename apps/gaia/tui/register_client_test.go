package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// TestRegisterClientCmd_KeepsExistingFiles verifies that registering a client
// whose file names are taken, such as "ca" or "server" in the daemon's own
// certificates directory, is refused before the daemon is asked. The daemon
// returns a private key once, so a refusal after that would lose it.
func TestRegisterClientCmd_KeepsExistingFiles(t *testing.T) {
	tests := []struct{ client, existing string }{
		{"ca", "ca.crt"},
		{"ca", "ca.key"},
		{"server", "server.crt"},
		{"server", "server.key"},
		{"my-app", "my-app.key"},
	}
	for _, tt := range tests {
		t.Run(tt.client+" with "+tt.existing, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, tt.existing)
			if err := os.WriteFile(path, []byte("keep me"), 0o600); err != nil {
				t.Fatal(err)
			}
			cfg := config.NewDefaultConfig()
			cfg.TLS.CertsDirectory = dir

			// No daemon runs here: only a check made before the call can name the file.
			msg, ok := registerClientCmd(cfg, tt.client)().(clientRegisteredMsg)
			if !ok {
				t.Fatal("registerClientCmd did not return a clientRegisteredMsg")
			}
			if msg.err == nil || !strings.Contains(msg.err.Error(), path+" already exists") {
				t.Errorf("error = %v, want one that says %s already exists", msg.err, path)
			}

			// The write itself refuses too, in case the file appears in between.
			if _, _, err := writeClientFiles(dir, tt.client, "cert", "key"); err == nil {
				t.Error("writeClientFiles overwrote an existing file without an error")
			}
			got, err := os.ReadFile(path)
			if err != nil || string(got) != "keep me" {
				t.Errorf("%s holds %q, %v; want it unchanged", tt.existing, got, err)
			}
		})
	}
}

func TestWriteClientFiles(t *testing.T) {
	dir := t.TempDir()
	certPath, keyPath, err := writeClientFiles(dir, "my-app", "cert", "key")
	if err != nil {
		t.Fatalf("writeClientFiles: %v", err)
	}
	for path, want := range map[string]string{certPath: "cert", keyPath: "key"} {
		got, err := os.ReadFile(path)
		if err != nil || string(got) != want {
			t.Errorf("%s holds %q, %v; want %q", path, got, err, want)
		}
	}
	info, err := os.Stat(keyPath)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Errorf("key mode = %v, want no access for group and others", info.Mode().Perm())
	}
}
