package config

import (
	"os"
	"path/filepath"
)

// PathSource names the configuration layer that produced a resolved path.
// The zero value is never used directly — every PathInfo carries one of the
// named constants below.
type PathSource string

const (
	// SourceDefault means no config file, environment variable, or CLI flag
	// set the value; it is the platform default from NewDefaultConfig / the
	// per-OS getDefault* resolvers.
	SourceDefault PathSource = "default"
	// SourceConfigFile means a value present in the loaded gaia-config.yaml
	// (new-format or legacy-format) set the value.
	SourceConfigFile PathSource = "config_file"
	// SourceEnv means a GAIA_* environment variable set the value.
	SourceEnv PathSource = "env"
	// SourceFlag means an explicit CLI flag (--config, --db-file,
	// --certs-dir) set the value.
	SourceFlag PathSource = "flag"
	// SourceCWD means the config file itself was auto-discovered from a
	// gaia-config.yaml in the current working directory (rootCmd's
	// PersistentPreRunE rule), rather than an explicit --config flag.
	SourceCWD PathSource = "cwd"
	// SourceNotConfigured means there is nothing to report — used only for
	// the audit_log row when no "file" audit backend is configured (D-27).
	SourceNotConfigured PathSource = "not_configured"
)

// PathInfo describes one resolvable Gaia file-system location: its stable
// row id, human label, resolved absolute path, which configuration layer
// produced that path, and whether the path currently exists on disk.
//
// Phase 2's REF-03 generates the config reference — including the
// precedence table — from this exact shape and from ResolvedPaths' fixed
// row-id order. Do not rename fields or JSON tags without updating that
// generator.
type PathInfo struct {
	ID     string     `json:"id"`
	Label  string     `json:"label"`
	Path   string     `json:"path"`
	Source PathSource `json:"source"`
	Exists bool       `json:"exists"`
}

// Provenance records which configuration layer produced each
// ONBRD-05-tracked field, captured during LoadWithProvenance so the
// reported precedence can never drift from what Load actually does — Load
// is a thin wrapper around LoadWithProvenance that simply discards this
// value.
type Provenance struct {
	DBFile         PathSource
	LogFile        PathSource
	CertsDirectory PathSource
	ConfigFile     PathSource

	// ConfigFilePath is the config-file path LoadWithProvenance actually
	// attempted to read: the caller-supplied path, or the platform default
	// location when none was supplied.
	ConfigFilePath string
}

// PathField names a Provenance field a CLI command can mark as flag-sourced
// after LoadWithProvenance returns, once it knows a corresponding flag was
// actually passed by the user — config.Load has no notion of CLI flags, so
// this distinction can only be made by the caller.
type PathField int

const (
	FieldDBFile PathField = iota
	FieldCertsDirectory
	FieldConfigFile
)

// SetFlag marks field as sourced from an explicit CLI flag. It is the only
// mutation this package exposes for Provenance after LoadWithProvenance
// returns — kept deliberately minimal (one setter, not a general mutation
// API).
func (p *Provenance) SetFlag(field PathField) {
	switch field {
	case FieldDBFile:
		p.DBFile = SourceFlag
	case FieldCertsDirectory:
		p.CertsDirectory = SourceFlag
	case FieldConfigFile:
		p.ConfigFile = SourceFlag
	}
}

// newDefaultProvenance returns a Provenance with every field set to
// SourceDefault and ConfigFilePath resolved to the platform default config
// location. Used both as LoadWithProvenance's starting point and as the
// fallback ResolvedPaths builds when called with a nil Provenance.
func newDefaultProvenance() *Provenance {
	defaultCfgPath, _ := getDefaultConfigPath()
	return &Provenance{
		DBFile:         SourceDefault,
		LogFile:        SourceDefault,
		CertsDirectory: SourceDefault,
		ConfigFile:     SourceDefault,
		ConfigFilePath: defaultCfgPath,
	}
}

// LoadWithProvenance reads the configuration from the specified path (or
// the platform default path if empty), returning both the resolved *Config
// and a *Provenance describing which layer produced each tracked field.
//
// This is the single implementation of configuration resolution — Load is
// a thin wrapper that calls this function and discards the provenance, so
// the two can never drift apart.
func LoadWithProvenance(path string) (*Config, *Provenance, error) {
	cfg := NewDefaultConfig()
	prov := &Provenance{
		DBFile:         SourceDefault,
		LogFile:        SourceDefault,
		CertsDirectory: SourceDefault,
		ConfigFile:     SourceDefault,
	}

	if path == "" {
		var err error
		path, err = getDefaultConfigPath()
		if err != nil {
			return nil, nil, err
		}
	} else {
		// A non-empty path here means either an explicit --config flag or
		// rootCmd's PersistentPreRunE cwd gaia-config.yaml auto-discovery
		// rule; this package cannot distinguish the two from the path
		// string alone. Default to cwd — the CLI layer upgrades this to
		// SourceFlag once it knows --config was actually passed.
		prov.ConfigFile = SourceCWD
	}
	prov.ConfigFilePath = path

	if _, err := os.Stat(path); err == nil {
		if err := loadConfigFromFile(path, cfg, prov); err != nil {
			return nil, nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, nil, err
	}

	loadConfigFromEnv(cfg, prov)

	return cfg, prov, nil
}

// ResolvedPaths returns the fixed-order rows ONBRD-05 requires: database,
// config_file, certs_directory, log_file, then one row per configured
// "file" audit backend (or a single not_configured row when none exist).
//
// prov may be nil, in which case every row reports Source SourceDefault so
// a caller holding only a *Config still gets usable output.
func ResolvedPaths(cfg *Config, prov *Provenance) []PathInfo {
	if prov == nil {
		prov = newDefaultProvenance()
	}

	rows := make([]PathInfo, 0, 5)

	rows = append(rows, resolveRow("database", "Database", cfg.Daemon.DBFile, prov.DBFile))
	rows = append(rows, resolveRow("config_file", "Config file", prov.ConfigFilePath, prov.ConfigFile))
	// os.Stat works identically for directories, so certs_directory's
	// Exists field naturally means "the directory exists" with no
	// special-casing needed.
	rows = append(rows, resolveRow("certs_directory", "Certs directory", cfg.TLS.CertsDirectory, prov.CertsDirectory))
	rows = append(rows, resolveRow("log_file", "Log file", cfg.Log.FilePath, prov.LogFile))
	rows = append(rows, resolveAuditRows(cfg)...)

	return rows
}

// resolveAuditRows implements D-27: one audit_log row per configured "file"
// audit backend (Source config_file, using that backend's own path), or —
// when there are none — exactly one row with an empty Path, Source
// not_configured, and Exists false. No invented per-OS default, no eighth
// GAIA_ env var.
func resolveAuditRows(cfg *Config) []PathInfo {
	var rows []PathInfo
	for _, backend := range cfg.Audit.Backends {
		if backend.Type != "file" {
			continue
		}
		rows = append(rows, resolveRow("audit_log", "Audit log", backend.Path, SourceConfigFile))
	}
	if len(rows) == 0 {
		return []PathInfo{{
			ID:     "audit_log",
			Label:  "Audit log",
			Path:   "",
			Source: SourceNotConfigured,
			Exists: false,
		}}
	}
	return rows
}

// resolveRow builds a PathInfo, making a non-empty path absolute and
// checking its existence via os.Stat. An empty path (the not_configured
// audit case) is passed through unchanged and reported as not existing.
func resolveRow(id, label, path string, source PathSource) PathInfo {
	if path == "" {
		return PathInfo{ID: id, Label: label, Path: "", Source: source, Exists: false}
	}

	absPath := path
	if p, err := filepath.Abs(path); err == nil {
		absPath = p
	}

	_, statErr := os.Stat(absPath)
	return PathInfo{ID: id, Label: label, Path: absPath, Source: source, Exists: statErr == nil}
}
