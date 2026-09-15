package log

import "testing"

// TestParseLevel verifies config-file/env-var level strings map to the
// expected Level, with unknown or empty values falling back to LevelInfo so
// an unset `logging.level` never breaks startup (CR-01).
func TestParseLevel(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  Level
	}{
		{"debug lowercase", "debug", LevelDebug},
		{"info lowercase", "info", LevelInfo},
		{"warn lowercase", "warn", LevelWarn},
		{"warning alias", "warning", LevelWarn},
		{"error lowercase", "error", LevelError},
		{"uppercase", "DEBUG", LevelDebug},
		{"mixed case with whitespace", "  Error  ", LevelError},
		{"empty string defaults to info", "", LevelInfo},
		{"unknown value defaults to info", "verbose", LevelInfo},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ParseLevel(tc.input); got != tc.want {
				t.Errorf("ParseLevel(%q) = %v, want %v", tc.input, got, tc.want)
			}
		})
	}
}
