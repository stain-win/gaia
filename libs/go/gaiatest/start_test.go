package gaiatest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A daemon that cannot start must be reported at once and with its own words.
func TestStart_ReportsWhatTheBinarySaid(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "gaia")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho 'no such luck' >&2\nexit 3\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	_, err := start(serverConfig{bin: bin}, t.TempDir())
	if err == nil || !strings.Contains(err.Error(), "no such luck") {
		t.Errorf("err = %v", err)
	}
}

func TestStart_MissingBinary(t *testing.T) {
	t.Setenv("GAIA_BIN", "")
	t.Setenv("PATH", t.TempDir())
	if _, err := start(serverConfig{}, t.TempDir()); err == nil || !strings.Contains(err.Error(), "GAIA_BIN") {
		t.Errorf("err = %v", err)
	}
}
