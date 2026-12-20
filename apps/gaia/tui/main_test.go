package tui

import (
	"os"
	"testing"
)

// TestMain clears the animation switches before the tests run, so a developer
// who has one of them exported still gets the animated code paths the tests
// drive frame by frame. Tests of the switch itself set it with t.Setenv.
func TestMain(m *testing.M) {
	for _, name := range noMotionEnvVars {
		_ = os.Unsetenv(name)
	}
	os.Exit(m.Run())
}
