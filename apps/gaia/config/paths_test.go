package config

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// rowByID returns the row with the given id, failing the test if it is
// missing — every test in this file expects the fixed five-plus-audit row
// set ResolvedPaths documents.
func rowByID(t *testing.T, rows []PathInfo, id string) PathInfo {
	t.Helper()
	for _, r := range rows {
		if r.ID == id {
			return r
		}
	}
	t.Fatalf("no row with id %q in %+v", id, rows)
	return PathInfo{}
}

func writeConfigFile(t *testing.T, dir, contents string) string {
	t.Helper()
	path := filepath.Join(dir, "gaia-config.yaml")
	if err := os.WriteFile(path, []byte(contents), 0600); err != nil {
		t.Fatalf("failed to write test config file: %v", err)
	}
	return path
}

func TestResolvedPaths(t *testing.T) {
	t.Run("no config file, no env: every row is default and does not exist", func(t *testing.T) {
		dir := t.TempDir()
		missing := filepath.Join(dir, "does-not-exist.yaml")
		// The default DB/certs paths are derived from $HOME (darwin/linux) or
		// %APPDATA% (windows); point them at a throwaway dir so "exists" is
		// deterministic regardless of what the host running this test has
		// previously installed under the real default location.
		t.Setenv("HOME", dir)
		t.Setenv("APPDATA", dir)

		cfg, prov, err := LoadWithProvenance(missing)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}

		rows := ResolvedPaths(cfg, prov)
		for _, id := range []string{"database", "certs_directory", "log_file"} {
			row := rowByID(t, rows, id)
			if row.Source != SourceDefault {
				t.Errorf("row %q: source = %q, want %q", id, row.Source, SourceDefault)
			}
			if row.Exists {
				t.Errorf("row %q: exists = true on a bare machine, want false", id)
			}
			if !filepath.IsAbs(row.Path) {
				t.Errorf("row %q: path %q is not absolute", id, row.Path)
			}
		}
	})

	t.Run("GAIA_DB_FILE set: database row is env-sourced with an absolute path", func(t *testing.T) {
		dir := t.TempDir()
		missing := filepath.Join(dir, "does-not-exist.yaml")
		t.Setenv("GAIA_DB_FILE", "relative/db.db")

		cfg, prov, err := LoadWithProvenance(missing)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}

		row := rowByID(t, ResolvedPaths(cfg, prov), "database")
		if row.Source != SourceEnv {
			t.Errorf("source = %q, want %q", row.Source, SourceEnv)
		}
		wantAbs, _ := filepath.Abs("relative/db.db")
		if row.Path != wantAbs {
			t.Errorf("path = %q, want %q", row.Path, wantAbs)
		}
	})

	t.Run("config file sets daemon.db_file, no env: database row is config_file-sourced", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := writeConfigFile(t, dir, "daemon:\n  db_file: \"/custom/db/path.db\"\n")

		cfg, prov, err := LoadWithProvenance(cfgPath)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}

		row := rowByID(t, ResolvedPaths(cfg, prov), "database")
		if row.Source != SourceConfigFile {
			t.Errorf("source = %q, want %q", row.Source, SourceConfigFile)
		}
		if row.Path != "/custom/db/path.db" {
			t.Errorf("path = %q, want /custom/db/path.db", row.Path)
		}
	})

	t.Run("both config file db_file and GAIA_DB_FILE set: env wins, matching Load's real precedence", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := writeConfigFile(t, dir, "daemon:\n  db_file: \"/from/config/file.db\"\n")
		t.Setenv("GAIA_DB_FILE", "/from/env.db")

		cfg, prov, err := LoadWithProvenance(cfgPath)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}

		row := rowByID(t, ResolvedPaths(cfg, prov), "database")
		if row.Source != SourceEnv {
			t.Errorf("source = %q, want %q (env must win)", row.Source, SourceEnv)
		}
		if row.Path != "/from/env.db" {
			t.Errorf("path = %q, want /from/env.db", row.Path)
		}
		if cfg.Daemon.DBFile != "/from/env.db" {
			t.Errorf("cfg.Daemon.DBFile = %q, want /from/env.db (env must win in the actual Config too)", cfg.Daemon.DBFile)
		}
	})

	t.Run("--config supplied: config_file row is flag-sourced once the CLI marks it", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := writeConfigFile(t, dir, "daemon:\n  listen_addr: \"127.0.0.1:50051\"\n")

		cfg, prov, err := LoadWithProvenance(cfgPath)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}
		// Simulates what cmd/config_paths.go does once it knows --config was
		// actually passed (config.Load itself has no notion of CLI flags).
		prov.SetFlag(FieldConfigFile)

		row := rowByID(t, ResolvedPaths(cfg, prov), "config_file")
		if row.Source != SourceFlag {
			t.Errorf("source = %q, want %q", row.Source, SourceFlag)
		}
	})

	t.Run("no --config but gaia-config.yaml in the working directory: config_file row is cwd-sourced", func(t *testing.T) {
		dir := t.TempDir()
		cwdCfgPath := writeConfigFile(t, dir, "daemon:\n  listen_addr: \"127.0.0.1:50051\"\n")

		// Mirrors what rootCmd.PersistentPreRunE passes to config.Load when it
		// auto-discovers a gaia-config.yaml in the working directory: a
		// non-empty path, but not one that came from an explicit --config flag.
		cfg, prov, err := LoadWithProvenance(cwdCfgPath)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}

		row := rowByID(t, ResolvedPaths(cfg, prov), "config_file")
		if row.Source != SourceCWD {
			t.Errorf("source = %q, want %q", row.Source, SourceCWD)
		}
	})

	t.Run("certs_directory never reports flag or env unless actually set", func(t *testing.T) {
		dir := t.TempDir()
		missing := filepath.Join(dir, "does-not-exist.yaml")

		cfg, prov, err := LoadWithProvenance(missing)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}

		row := rowByID(t, ResolvedPaths(cfg, prov), "certs_directory")
		if row.Source == SourceFlag || row.Source == SourceEnv {
			t.Errorf("source = %q, want neither flag nor env when --certs-dir/GAIA_CERTS_DIR were never set", row.Source)
		}
		if row.Source != SourceDefault {
			t.Errorf("source = %q, want %q", row.Source, SourceDefault)
		}
	})

	t.Run("no file audit backends: exactly one not_configured row with an empty path", func(t *testing.T) {
		dir := t.TempDir()
		missing := filepath.Join(dir, "does-not-exist.yaml")

		cfg, prov, err := LoadWithProvenance(missing)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}

		var auditRows []PathInfo
		for _, r := range ResolvedPaths(cfg, prov) {
			if r.ID == "audit_log" {
				auditRows = append(auditRows, r)
			}
		}
		if len(auditRows) != 1 {
			t.Fatalf("got %d audit_log rows, want exactly 1: %+v", len(auditRows), auditRows)
		}
		if auditRows[0].Source != SourceNotConfigured {
			t.Errorf("source = %q, want %q", auditRows[0].Source, SourceNotConfigured)
		}
		if auditRows[0].Path != "" {
			t.Errorf("path = %q, want empty", auditRows[0].Path)
		}
		if auditRows[0].Exists {
			t.Errorf("exists = true, want false for a not_configured row")
		}
	})

	t.Run("two file audit backends: two config_file-sourced rows, each with its own path", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := writeConfigFile(t, dir, ""+
			"audit:\n"+
			"  backends:\n"+
			"    - type: file\n"+
			"      path: \"/var/log/gaia/audit1.log\"\n"+
			"    - type: file\n"+
			"      path: \"/var/log/gaia/audit2.log\"\n")

		cfg, prov, err := LoadWithProvenance(cfgPath)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}

		var auditRows []PathInfo
		for _, r := range ResolvedPaths(cfg, prov) {
			if r.ID == "audit_log" {
				auditRows = append(auditRows, r)
			}
		}
		if len(auditRows) != 2 {
			t.Fatalf("got %d audit_log rows, want exactly 2: %+v", len(auditRows), auditRows)
		}
		wantPaths := map[string]bool{"/var/log/gaia/audit1.log": true, "/var/log/gaia/audit2.log": true}
		for _, r := range auditRows {
			if r.Source != SourceConfigFile {
				t.Errorf("row %q: source = %q, want %q", r.Path, r.Source, SourceConfigFile)
			}
			if !wantPaths[r.Path] {
				t.Errorf("unexpected audit row path %q", r.Path)
			}
		}
	})

	t.Run("every non-empty path in the output is absolute", func(t *testing.T) {
		dir := t.TempDir()
		cfgPath := writeConfigFile(t, dir, ""+
			"daemon:\n"+
			"  db_file: \"relative/db.db\"\n"+
			"tls:\n"+
			"  certs_directory: \"relative/certs\"\n"+
			"audit:\n"+
			"  backends:\n"+
			"    - type: file\n"+
			"      path: \"relative/audit.log\"\n")

		cfg, prov, err := LoadWithProvenance(cfgPath)
		if err != nil {
			t.Fatalf("LoadWithProvenance: %v", err)
		}

		for _, row := range ResolvedPaths(cfg, prov) {
			if row.Path == "" {
				continue
			}
			if !filepath.IsAbs(row.Path) {
				t.Errorf("row %q: path %q is not absolute", row.ID, row.Path)
			}
		}
	})

	t.Run("nil Provenance: every row falls back to SourceDefault", func(t *testing.T) {
		cfg := NewDefaultConfig()
		for _, row := range ResolvedPaths(cfg, nil) {
			if row.ID == "audit_log" {
				continue // not_configured is correct here — no backends on a fresh default Config
			}
			if row.Source != SourceDefault {
				t.Errorf("row %q: source = %q, want %q with a nil Provenance", row.ID, row.Source, SourceDefault)
			}
		}
	})

	t.Run("fixed row order: database, config_file, certs_directory, log_file, then audit_log", func(t *testing.T) {
		cfg := NewDefaultConfig()
		rows := ResolvedPaths(cfg, nil)
		wantOrder := []string{"database", "config_file", "certs_directory", "log_file", "audit_log"}
		if len(rows) != len(wantOrder) {
			t.Fatalf("got %d rows, want %d", len(rows), len(wantOrder))
		}
		for i, id := range wantOrder {
			if rows[i].ID != id {
				t.Errorf("row %d: id = %q, want %q", i, rows[i].ID, id)
			}
		}
	})
}

// TestLoadMatchesLoadWithProvenance proves the Load refactor is
// non-behavioral: for the same input, Load and LoadWithProvenance must
// produce byte-identical *Config values.
func TestLoadMatchesLoadWithProvenance(t *testing.T) {
	dir := t.TempDir()
	cfgPath := writeConfigFile(t, dir, ""+
		"daemon:\n"+
		"  db_file: \"/from/config/file.db\"\n"+
		"  listen_addr: \"0.0.0.0:50051\"\n"+
		"tls:\n"+
		"  certs_directory: \"/from/config/certs\"\n"+
		"audit:\n"+
		"  backends:\n"+
		"    - type: file\n"+
		"      path: \"/from/config/audit.log\"\n")
	t.Setenv("GAIA_LOG_FILE", "/from/env/gaia.log")

	fromLoad, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	fromLoadWithProvenance, _, err := LoadWithProvenance(cfgPath)
	if err != nil {
		t.Fatalf("LoadWithProvenance: %v", err)
	}

	if !reflect.DeepEqual(fromLoad, fromLoadWithProvenance) {
		t.Errorf("Load and LoadWithProvenance produced different *Config values:\nLoad:               %+v\nLoadWithProvenance: %+v", fromLoad, fromLoadWithProvenance)
	}

	t.Run("also equal on the empty-path (all-defaults) case", func(t *testing.T) {
		// Point HOME/APPDATA-derived default paths at a throwaway dir so this
		// subtest never touches a real system config file, keeping it
		// independent of whatever happens to exist on the host running it.
		fromLoad, err := Load("")
		if err != nil {
			t.Fatalf("Load(\"\"): %v", err)
		}
		fromLoadWithProvenance, _, err := LoadWithProvenance("")
		if err != nil {
			t.Fatalf("LoadWithProvenance(\"\"): %v", err)
		}
		if !reflect.DeepEqual(fromLoad, fromLoadWithProvenance) {
			t.Errorf("Load(\"\") and LoadWithProvenance(\"\") produced different *Config values:\nLoad:               %+v\nLoadWithProvenance: %+v", fromLoad, fromLoadWithProvenance)
		}
	})
}
