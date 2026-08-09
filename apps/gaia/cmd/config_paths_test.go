package cmd

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// resetConfigPathsFlags saves the package-level flag-backed vars this
// command reads, sets them to a clean pre-init state, and returns a restore
// func — other test files in this package (and other subtests) mutate the
// same shared vars (cfgFile, dbFile, certsDir), so tests must not leak state.
func resetConfigPathsFlags(t *testing.T, dir string) {
	t.Helper()
	t.Setenv("HOME", dir)
	t.Setenv("APPDATA", dir)

	origCfgFile, origDBFile, origCertsDir, origJSON := cfgFile, dbFile, certsDir, configPathsJSON
	cfgFile, dbFile, certsDir, configPathsJSON = "", "", "", false
	t.Cleanup(func() {
		cfgFile, dbFile, certsDir, configPathsJSON = origCfgFile, origDBFile, origCertsDir, origJSON
	})
}

// TestConfigPathsCmd_PreInit asserts `gaia config paths` works on a machine
// that has never run `gaia init`: no config file, no database, no certs
// (D-28). Every row must appear with Source default.
func TestConfigPathsCmd_PreInit(t *testing.T) {
	dir := t.TempDir()
	resetConfigPathsFlags(t, dir)

	var buf bytes.Buffer
	configPathsCmd.SetOut(&buf)
	defer configPathsCmd.SetOut(nil)

	if err := configPathsCmd.RunE(configPathsCmd, nil); err != nil {
		t.Fatalf("RunE returned error: %v", err)
	}

	output := buf.String()
	wantIDs := []string{"database", "config_file", "certs_directory", "log_file", "audit_log"}
	for _, id := range wantIDs {
		if !bytes.Contains(buf.Bytes(), []byte(id)) {
			t.Errorf("output missing row id %q; output:\n%s", id, output)
		}
	}
	if !bytes.Contains(buf.Bytes(), []byte(string(config.SourceDefault))) {
		t.Errorf("output missing source %q; output:\n%s", config.SourceDefault, output)
	}
	if bytes.Contains(buf.Bytes(), []byte(string(config.SourceEnv))) || bytes.Contains(buf.Bytes(), []byte(string(config.SourceFlag))) {
		t.Errorf("output reports an env/flag source with nothing set; output:\n%s", output)
	}
}

// TestConfigPathsCmd_JSONMatchesHuman asserts the --json and human-table
// renderings agree on the same row ids in the same order for the same
// input.
func TestConfigPathsCmd_JSONMatchesHuman(t *testing.T) {
	dir := t.TempDir()
	resetConfigPathsFlags(t, dir)

	cfg, prov, err := config.LoadWithProvenance("")
	if err != nil {
		t.Fatalf("LoadWithProvenance: %v", err)
	}
	rows := config.ResolvedPaths(cfg, prov)

	var humanBuf bytes.Buffer
	if err := renderPaths(&humanBuf, rows, false); err != nil {
		t.Fatalf("renderPaths (human): %v", err)
	}

	var jsonBuf bytes.Buffer
	if err := renderPaths(&jsonBuf, rows, true); err != nil {
		t.Fatalf("renderPaths (json): %v", err)
	}

	var decoded []config.PathInfo
	if err := json.Unmarshal(jsonBuf.Bytes(), &decoded); err != nil {
		t.Fatalf("failed to unmarshal JSON output: %v\n%s", err, jsonBuf.String())
	}

	if len(decoded) != len(rows) {
		t.Fatalf("JSON has %d rows, want %d", len(decoded), len(rows))
	}

	humanOut := humanBuf.String()
	for i, row := range rows {
		if decoded[i].ID != row.ID {
			t.Errorf("JSON row %d id = %q, want %q (order mismatch)", i, decoded[i].ID, row.ID)
		}
		if !bytes.Contains([]byte(humanOut), []byte(row.ID)) {
			t.Errorf("human table missing row id %q present in JSON", row.ID)
		}
	}

	// Confirm JSON row order strictly matches the human table's row order by
	// checking each id appears after the previous one in the rendered text.
	lastIdx := -1
	for _, row := range decoded {
		idx := bytes.Index([]byte(humanOut), []byte(row.ID))
		if idx == -1 {
			t.Fatalf("row id %q from JSON not found in human output", row.ID)
		}
		if idx < lastIdx {
			t.Errorf("row id %q appears out of order in human output relative to JSON order", row.ID)
		}
		lastIdx = idx
	}
}

// TestConfigCmd_HasExactlyOneSubcommand asserts the config command group
// stays minimal (D-25): "paths" only, "show"/"validate" deliberately not
// built yet.
func TestConfigCmd_HasExactlyOneSubcommand(t *testing.T) {
	if got := len(configCmd.Commands()); got != 1 {
		t.Errorf("configCmd has %d subcommands, want exactly 1: %v", got, configCmd.Commands())
	}
	if configCmd.Commands()[0].Name() != "paths" {
		t.Errorf("configCmd's only subcommand is %q, want %q", configCmd.Commands()[0].Name(), "paths")
	}
}
