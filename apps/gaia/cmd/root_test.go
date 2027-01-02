package cmd

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"testing"
)

// TestReportError asserts the cause and the hints of a GaiaError reach the user:
// `gaia update` used to say "verification FAILED" with no word of an unreachable
// server.
func TestReportError(t *testing.T) {
	t.Run("GaiaError shows cause and hints on stderr", func(t *testing.T) {
		var stderr bytes.Buffer
		err := NewGaiaError(ErrCodeNetwork, "Failed to check for updates", errors.New("no route to host")).
			WithHint("Check your internet connection")

		reportError(&stderr, fmt.Errorf("wrapped: %w", err))

		for _, want := range []string{"Failed to check for updates", "no route to host", "Check your internet connection"} {
			if !strings.Contains(stderr.String(), want) {
				t.Errorf("stderr lacks %q:\n%s", want, stderr.String())
			}
		}
	})

	t.Run("a plain error is not repeated", func(t *testing.T) {
		var stderr bytes.Buffer
		reportError(&stderr, errors.New("plain"))
		if stderr.Len() != 0 {
			t.Errorf("stderr = %q", stderr.String())
		}
	})
}

func TestCanRunWithoutConfig(t *testing.T) {
	denied := fmt.Errorf("stat /etc/gaia/gaia-config.yaml: %w", fs.ErrPermission)
	if !canRunWithoutConfig(versionCmd, denied) {
		t.Error("gaia version must run when the config may not be read")
	}
	if canRunWithoutConfig(versionCmd, errors.New("yaml: line 3")) {
		t.Error("a broken config must still be reported")
	}
	if canRunWithoutConfig(versionCmd, nil) {
		t.Error("with no error the config is used")
	}
	if canRunWithoutConfig(statusCmd, denied) {
		t.Error("only gaia version runs without a config")
	}
}
