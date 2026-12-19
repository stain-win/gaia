package grpcclient

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// adminConnectionError builds a config over a fresh temporary certs directory,
// creates the named (empty) files in it, and returns the error NewAdminConnection
// gives. Every case returns before the files are parsed or any address is
// dialled, so empty files and no network are enough.
func adminConnectionError(t *testing.T, certFile, keyFile string, present ...string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	for _, name := range present {
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}
	cfg := &config.Config{GaiaClientCertFile: certFile, GaiaClientKeyFile: keyFile}
	cfg.TLS.CertsDirectory = dir
	cfg.TLS.CACert = "ca.crt"
	cfg.Daemon.ListenAddr = "127.0.0.1:1"
	conn, err := NewAdminConnection(cfg, nil)
	if err == nil {
		_ = conn.Close()
		t.Fatalf("NewAdminConnection succeeded, want a missing-file error")
	}
	return err.Error(), dir
}

func requireContains(t *testing.T, msg string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(msg, w) {
			t.Errorf("message lacks %q:\n%s", w, msg)
		}
	}
}

func TestAdminConnectionNothingPresentSuggestsFirstSetup(t *testing.T) {
	msg, dir := adminConnectionError(t, "gaia_client.crt", "gaia_client.key")
	requireContains(t, msg,
		"gaia setup", "gaia certs generate",
		filepath.Join(dir, "ca.crt"),
		filepath.Join(dir, "gaia_client.crt"),
		filepath.Join(dir, "gaia_client.key"),
		"Looking in directory: "+dir)
}

func TestAdminConnectionCAPresentSuggestsCreateClient(t *testing.T) {
	msg, dir := adminConnectionError(t, "gaia_client.crt", "gaia_client.key", "ca.crt", "ca.key")
	requireContains(t, msg,
		"gaia certs create-client gaia_client --admin",
		filepath.Join(dir, "gaia_client.crt"),
		"Looking in directory: "+dir)
	if strings.Contains(msg, "certs generate") {
		t.Errorf("message must not name `certs generate` when a CA exists:\n%s", msg)
	}
}

func TestAdminConnectionCustomClientFileNames(t *testing.T) {
	msg, _ := adminConnectionError(t, "admin.pem", "admin-key.pem", "ca.crt", "ca.key")
	requireContains(t, msg,
		"gaia certs create-client <client-name> --admin",
		"gaia_client_cert_file", "gaia_client_key_file")
	if strings.Contains(msg, "certs generate") {
		t.Errorf("message must not name `certs generate` when a CA exists:\n%s", msg)
	}
}

func TestAdminConnectionCAKeyWithoutCertSuggestsRestore(t *testing.T) {
	msg, _ := adminConnectionError(t, "gaia_client.crt", "gaia_client.key", "ca.key")
	requireContains(t, msg,
		"restore ca.crt from a backup",
		"gaia certs generate --force",
		"invalidates every certificate")
	// `certs generate` may appear only with --force.
	for _, loc := range regexp.MustCompile(`certs generate\S*( --force)?`).FindAllStringSubmatch(msg, -1) {
		if loc[1] != " --force" {
			t.Errorf("message offers `certs generate` without --force (%q):\n%s", loc[0], msg)
		}
	}
	if strings.Contains(msg, "gaia setup") {
		t.Errorf("message must not offer first setup when ca.key exists:\n%s", msg)
	}
}

func TestAdminConnectionCACertWithoutKeySuggestsCopy(t *testing.T) {
	msg, _ := adminConnectionError(t, "gaia_client.crt", "gaia_client.key", "ca.crt")
	requireContains(t, msg, "ca.key", "copy the admin certificate and key")
	if strings.Contains(msg, "certs generate") || strings.Contains(msg, "gaia setup") {
		t.Errorf("message must not offer a command that replaces the CA:\n%s", msg)
	}
}

func TestAdminConnectionNamesNoSecretMaterial(t *testing.T) {
	dir := t.TempDir()
	const secret = "TOPSECRET-KEY-MATERIAL"
	if err := os.WriteFile(filepath.Join(dir, "ca.key"), []byte(secret), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{GaiaClientCertFile: "gaia_client.crt", GaiaClientKeyFile: "gaia_client.key"}
	cfg.TLS.CertsDirectory = dir
	cfg.TLS.CACert = "ca.crt"
	_, err := NewAdminConnection(cfg, nil)
	if err == nil || strings.Contains(err.Error(), secret) {
		t.Fatalf("want an error that holds file paths only, got %v", err)
	}
}
