//go:build linux

package certs

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// writeTestKey creates an owner-only file the way the key writers do.
func writeTestKey(t *testing.T, dir string) string {
	t.Helper()
	p := filepath.Join(dir, "svc.key")
	if err := os.WriteFile(p, []byte("k"), 0600); err != nil {
		t.Fatalf("write key: %v", err)
	}
	return p
}

func TestRelaxKeyACLMask_NoDefaultACL_LeavesMode0600(t *testing.T) {
	if _, err := exec.LookPath("setfacl"); err != nil {
		t.Skip("setfacl not installed; the helper is a no-op here")
	}
	key := writeTestKey(t, t.TempDir())

	RelaxKeyACLMask(key)

	info, err := os.Stat(key)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := info.Mode().Perm(); got != 0600 {
		t.Errorf("key mode = %04o after RelaxKeyACLMask in a directory with no default ACL, want 0600", got)
	}
}

func TestRelaxKeyACLMask_DefaultACL_MakesNamedEntryEffective(t *testing.T) {
	if _, err := exec.LookPath("setfacl"); err != nil {
		t.Skip("setfacl not installed")
	}
	dir := t.TempDir()
	// Owner-only, like a certs directory: the default ACL's own group entry is
	// copied from these bits, so the owning group starts with no access.
	if err := os.Chmod(dir, 0700); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	// Group 0 always exists; the test only needs some named entry.
	if out, err := exec.Command("setfacl", "-d", "-m", "g:0:r-X", dir).CombinedOutput(); err != nil {
		t.Skipf("filesystem does not support default ACLs: %v: %s", err, out)
	}
	if !hasDefaultACL(dir) {
		t.Fatalf("hasDefaultACL(%s) = false after setting a default ACL", dir)
	}
	key := writeTestKey(t, dir)

	RelaxKeyACLMask(key)

	out, err := exec.Command("getfacl", "-c", key).CombinedOutput()
	if err != nil {
		t.Fatalf("getfacl: %v: %s", err, out)
	}
	acl := string(out)
	if !strings.Contains(acl, "mask::r--") {
		t.Errorf("mask not relaxed to r-- for a key in a default-ACL directory:\n%s", acl)
	}
	if !strings.Contains(acl, "group:0:r-x") && !strings.Contains(acl, "group:root:r-x") {
		t.Errorf("named entry from the default ACL is missing:\n%s", acl)
	}
	if !strings.Contains(acl, "group::---") {
		t.Errorf("owning group gained access; want group::---:\n%s", acl)
	}
	if strings.Contains(acl, "other::r") {
		t.Errorf("others gained access:\n%s", acl)
	}
}

func TestHasDefaultACL_PlainDirectory(t *testing.T) {
	if hasDefaultACL(t.TempDir()) {
		t.Error("hasDefaultACL = true for a fresh temp directory")
	}
	if hasDefaultACL(filepath.Join(t.TempDir(), "missing")) {
		t.Error("hasDefaultACL = true for a missing directory")
	}
}

// A default ACL lets containers read application keys. An admin key made in the
// same directory must not become readable with them.
func TestGenerateAdminClientCertificate_KeepsKeyOwnerOnlyUnderDefaultACL(t *testing.T) {
	if _, err := exec.LookPath("setfacl"); err != nil {
		t.Skip("setfacl not installed")
	}
	cfg := config.NewDefaultConfig()
	cfg.TLS.CertsDirectory = t.TempDir()
	if err := os.Chmod(cfg.TLS.CertsDirectory, 0700); err != nil {
		t.Fatal(err)
	}
	if err := GenerateCA(cfg, "Test CA"); err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command("setfacl", "-d", "-m", "g:0:r-X", cfg.TLS.CertsDirectory).CombinedOutput(); err != nil {
		t.Skipf("filesystem does not support default ACLs: %v: %s", err, out)
	}
	if err := GenerateAdminClientCertificate(cfg, "ops"); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(cfg.TLS.CertsDirectory, "ops.key"))
	if err != nil {
		t.Fatal(err)
	}
	// With an ACL, the group bits of the mode are the mask of its named entries.
	if got := info.Mode().Perm(); got != 0600 {
		t.Errorf("admin key mode = %04o, want 0600", got)
	}
}
