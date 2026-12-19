package certs

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

func TestInspectCAFiles(t *testing.T) {
	cases := []struct {
		name       string
		files      []string
		wantPres   []string
		wantBlocks bool
	}{
		{"empty directory", nil, nil, false},
		{"CA certificate and key", []string{"ca.crt", "ca.key"}, []string{"ca.crt", "ca.key"}, true},
		{"CA key only", []string{"ca.key"}, []string{"ca.key"}, true},
		{"CA certificate only", []string{"ca.crt"}, []string{"ca.crt"}, true},
		{"leaf files are not a CA", []string{"server.crt", "gaia_client.crt"}, nil, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := config.NewDefaultConfig()
			cfg.TLS.CertsDirectory = t.TempDir()
			for _, f := range tc.files {
				if err := os.WriteFile(filepath.Join(cfg.TLS.CertsDirectory, f), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			got := InspectCAFiles(cfg)
			if got.StatErr != nil {
				t.Fatalf("StatErr = %v, want nil", got.StatErr)
			}
			if len(got.Present) != len(tc.wantPres) {
				t.Fatalf("Present = %v, want %v", got.Present, tc.wantPres)
			}
			for i := range tc.wantPres {
				if got.Present[i] != tc.wantPres[i] {
					t.Errorf("Present = %v, want %v", got.Present, tc.wantPres)
				}
			}
			if got.Blocks() != tc.wantBlocks {
				t.Errorf("Blocks() = %v, want %v", got.Blocks(), tc.wantBlocks)
			}
		})
	}
}

func TestInspectCAFilesUninspectableDirectoryBlocks(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX directory permissions that bind the current user")
	}
	cfg := config.NewDefaultConfig()
	cfg.TLS.CertsDirectory = filepath.Join(t.TempDir(), "certs")
	if err := os.Mkdir(cfg.TLS.CertsDirectory, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(cfg.TLS.CertsDirectory, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(cfg.TLS.CertsDirectory, 0o700) })

	got := InspectCAFiles(cfg)
	if got.StatErr == nil || !errors.Is(got.StatErr, os.ErrPermission) {
		t.Fatalf("StatErr = %v, want a permission error", got.StatErr)
	}
	if got.StatPath == "" || !got.Blocks() {
		t.Errorf("StatPath = %q, Blocks() = %v: an uninspectable directory must block", got.StatPath, got.Blocks())
	}
}
