// Package config manages configuration for the Gaia daemon.
// It loads settings from config.yaml and environment variables, providing defaults
// for all configuration options including server ports, file paths, and timeouts.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"gopkg.in/yaml.v3"
)

// Struct tags on the types below describe each field for the generated config
// reference (see Schema in schema.go) and are guarded by tests:
//
//	doc       what the key controls (required on every YAML-tagged field)
//	env       the GAIA_* variable loadConfigFromEnv reads for this field
//	flag      the CLI flag(s) that write it, as "<command path> --<flag>"
//	defaults  "per-os" when the default depends on the operating system
//	sensitive "true" when the value must never be rendered in documentation
//
// Doc text must not contain double quotes (they would end the tag value).

// DaemonConfig holds settings specific to the Gaia daemon's operation.
type DaemonConfig struct {
	ListenAddr string        `yaml:"listen_addr" doc:"Address the gRPC server binds, as host:port. The default listens on loopback only; set 0.0.0.0:50051 to listen on all interfaces. The start --port flag replaces the whole value, and a bare port number binds all interfaces." env:"GAIA_LISTEN_ADDR" flag:"start --port"` // Combines host and port (e.g., "0.0.0.0:50051")
	DBFile     string        `yaml:"db_file" doc:"Path of the embedded BoltDB database file that stores the encrypted secrets and daemon metadata. The default depends on the operating system." env:"GAIA_DB_FILE" flag:"start --db-file, init --db-file" defaults:"per-os"`                                                     // Path to the BoltDB database file
	Timeout    time.Duration `yaml:"timeout" doc:"General server-side operation timeout, as a Go duration such as 10s. It is parsed from the file, but nothing in the current daemon reads it, so changing it has no effect. An unparsable GAIA_DAEMON_TIMEOUT value is ignored." env:"GAIA_DAEMON_TIMEOUT"`                      // General server-side operation timeout
}

// LogConfig holds settings for structured logging and log rotation.
type LogConfig struct {
	FilePath   string `yaml:"file_path" doc:"Path of the daemon log file, written as JSON lines and rotated. The default depends on the operating system." env:"GAIA_LOG_FILE" defaults:"per-os"`                                // Path to log file
	MaxSizeMB  int    `yaml:"max_size_mb" doc:"Intended log rotation size in megabytes. It is parsed from the file, but the logger currently rotates at a fixed 10 MB, so changing it has no effect."`                           // Maximum size in MB before rotation
	MaxBackups int    `yaml:"max_backups" doc:"Intended number of rotated log files to keep. It is parsed from the file, but the logger currently keeps a fixed 5 files, so changing it has no effect."`                         // Maximum number of old log files to keep
	MaxAgeDays int    `yaml:"max_age_days" doc:"Intended maximum age in days of rotated log files. It is parsed from the file, but the logger currently keeps rotated files for a fixed 10 days, so changing it has no effect."` // Maximum days to keep old log files
	Level      string `yaml:"level" doc:"Log verbosity: debug, info, warn or error. The match is case-insensitive and warning is accepted as warn. An unknown or empty value falls back to info." env:"GAIA_LOG_LEVEL"`          // Log level: debug, info, warn, error
}

// TLSConfig holds settings for mTLS (mutual TLS).
type TLSConfig struct {
	CertsDirectory string `yaml:"certs_directory" doc:"Directory that holds the CA, server and client certificates and keys. The default depends on the operating system." env:"GAIA_CERTS_DIR" flag:"start --certs-dir" defaults:"per-os"`                    // Base directory for all certificates
	CACert         string `yaml:"ca_cert" doc:"File name of the CA certificate, relative to certs_directory."`                                                                                                                                                 // CA certificate file (relative to CertsDirectory)
	ServerCert     string `yaml:"server_cert" doc:"File name of the server certificate, relative to certs_directory."`                                                                                                                                         // Server certificate file (relative to CertsDirectory)
	ServerKey      string `yaml:"server_key" doc:"File name of the server private key, relative to certs_directory."`                                                                                                                                          // Server private key file (relative to CertsDirectory)
	KeyAlgorithm   string `yaml:"key_algorithm" doc:"Intended key algorithm, ECDSA or RSA. It is shown by gaia setup but certificate generation does not read it: the CA uses RSA-4096, the server certificate RSA-2048 and client certificates ECDSA P-256."` // Key algorithm: "ECDSA" or "RSA"
	KeySize        string `yaml:"key_size" doc:"Intended key size, such as P256 for ECDSA or 2048 for RSA. Certificate generation does not read it; see key_algorithm for the sizes actually used."`                                                           // Key size: "P256", "P384", "P521" for ECDSA; "2048", "3072", "4096" for RSA
	CertExpiryDays int    `yaml:"cert_expiry_days" doc:"Validity period in days of the server and client certificates the daemon issues."`                                                                                                                     // Certificate validity period in days

	// CAExpiryDays is the validity period of the root CA certificate in days.
	// Kept explicit (rather than a hidden multiple of cert_expiry_days) so
	// operators can reason about the root-of-trust lifetime. When zero, it
	// falls back to 10x cert_expiry_days, the historical behaviour.
	CAExpiryDays int `yaml:"ca_expiry_days" doc:"Validity period in days of the root CA certificate. When it is not positive, the CA validity falls back to 10 times cert_expiry_days."`

	// AdminCommonNames lists certificate Common Names authorized for the privileged
	// GaiaAdmin service in addition to any certificate carrying the admin OU marker.
	// It exists for backward compatibility with admin certificates issued before the
	// OU marker was introduced. Empty it to require the OU marker for all admin calls.
	AdminCommonNames []string `yaml:"admin_common_names" doc:"Certificate Common Names authorized for the privileged admin service, in addition to any certificate that carries the admin organizational unit marker. It exists for admin certificates issued before the marker was introduced; empty the list to require the marker for every admin call."`
}

// AuditBackendConfig holds settings for a single audit backend.
type AuditBackendConfig struct {
	Type    string              `yaml:"type" doc:"Backend type: file, internal or webhook. An unknown type makes audit initialization fail, and the daemon then runs with audit logging off."`                                                  // Backend type: "file", "internal", "webhook"
	Path    string              `yaml:"path,omitempty" doc:"For the file backend, the log file path, or - (or empty) for standard output. For the webhook backend, the endpoint URL, which is required. The internal backend does not use it."` // Path for file backend or URL for webhook
	Options AuditBackendOptions `yaml:"options,omitempty" doc:"Backend-specific options. Each backend reads only the options listed for it, and a zero value selects that option's default."`                                                   // Backend-specific options
}

// AuditBackendOptions holds optional settings for audit backends.
type AuditBackendOptions struct {
	// File backend options
	MaxSizeMB  int `yaml:"max_size_mb,omitempty" doc:"File backend only: size in megabytes at which the audit log file is rotated. Zero selects 100."`               // Maximum file size in MB before rotation
	MaxBackups int `yaml:"max_backups,omitempty" doc:"File backend only: number of rotated audit log files to keep. Zero selects 5."`                                // Maximum number of old files to keep
	MaxAgeDays int `yaml:"max_age_days,omitempty" doc:"File backend only: maximum age in days of rotated audit log files before they are removed. Zero selects 30."` // Maximum days to keep old files

	// Internal backend options
	RetentionDays int `yaml:"retention_days,omitempty" doc:"Internal backend only: number of days audit entries are kept in the database. Zero or a negative value selects 30."` // Days to retain entries in BoltDB

	// Webhook backend options
	RateLimitPerSec int    `yaml:"rate_limit_per_sec,omitempty" doc:"Webhook backend only: maximum requests per second sent to the endpoint. Zero or a negative value selects 100."`                                                                                   // Max requests per second
	TimeoutSeconds  int    `yaml:"timeout_seconds,omitempty" doc:"Webhook backend only: per-request timeout in seconds. Zero or a negative value selects 10."`                                                                                                         // Request timeout
	Headers         string `yaml:"headers,omitempty" doc:"Webhook backend only: extra HTTP headers as a JSON object string, for example to carry an authorization header. The value is not shown in this reference because it can hold credentials." sensitive:"true"` // Custom headers as JSON object
}

// AuditConfig holds settings for audit logging.
type AuditConfig struct {
	Enabled     bool                 `yaml:"enabled" doc:"Turns audit logging on. When false, no audit entries are written. When true with no backends configured, entries go to a file backend that writes to standard output."`                                                                                               // Enable audit logging
	HMACKey     string               `yaml:"hmac_key,omitempty" doc:"Secret key used to compute HMAC-SHA256 hashes of sensitive values in audit entries, so equal values can be correlated without being recorded. When empty, a built-in default key is used, so set your own value in any real deployment." sensitive:"true"` // HMAC key for hashing sensitive values
	LogRequest  bool                 `yaml:"log_request" doc:"Record an audit entry for each incoming gRPC request."`                                                                                                                                                                                                           // Log incoming requests
	LogResponse bool                 `yaml:"log_response" doc:"Record an audit entry for each gRPC response."`                                                                                                                                                                                                                  // Log outgoing responses
	Backends    []AuditBackendConfig `yaml:"backends,omitempty" doc:"List of audit backends that each receive every entry. Each item sets a type and, depending on the type, a path and options. If any backend fails to initialize, the daemon logs a warning and runs with audit logging off."`                               // List of audit backends
}

// Config holds all configurable settings for Gaia.
type Config struct {
	Daemon DaemonConfig `yaml:"daemon" doc:"Settings for the daemon process: where it listens, where its database lives and its operation timeout."`                         // Daemon-specific settings
	Log    LogConfig    `yaml:"log" doc:"Daemon logging: log file location, rotation settings and verbosity."`                                                               // Logging settings
	TLS    TLSConfig    `yaml:"tls" doc:"mTLS settings: certificate directory and file names, key and validity settings, and which certificate names are treated as admin."` // TLS/mTLS settings
	Audit  AuditConfig  `yaml:"audit" doc:"Audit logging: whether it is on, what is recorded and where entries are written."`                                                // Audit logging settings

	GRPCClientTimeout   time.Duration `yaml:"grpc_client_timeout" doc:"Timeout for the gRPC request that gaia status sends to the daemon, as a Go duration such as 5s. An unparsable GAIA_CLIENT_TIMEOUT value is ignored." env:"GAIA_CLIENT_TIMEOUT"` // Timeout for gRPC client operations
	GaiaTuiTickInterval time.Duration `yaml:"gaia_tui_tick_interval" doc:"How often the interactive TUI refreshes its data, as a Go duration such as 2s."`                                                                                             // TUI refresh interval

	// Client certificate files for the Gaia CLI/TUI (relative to TLS.CertsDirectory)
	GaiaClientCertFile string `yaml:"gaia_client_cert_file" doc:"File name of the admin client certificate the CLI and TUI present to the daemon, relative to tls.certs_directory."` // Gaia client certificate file
	GaiaClientKeyFile  string `yaml:"gaia_client_key_file" doc:"File name of the matching admin client private key, relative to tls.certs_directory."`                               // Gaia client private key file

	// Unsafe local dev mode (runtime-only, never persisted to config file)
	UnsafeMode bool   `yaml:"-"` // When true, relaxes passphrase strength and uses faster key derivation
	UnsafeDir  string `yaml:"-"` // Resolved absolute path of --dir for unsafe mode

	// Ephemeral mode (runtime-only, never persisted to config file)
	EphemeralMode bool   `yaml:"-"` // When true, all data lives in a temp file unlinked at startup
	EphemeralDir  string `yaml:"-"` // Temp dir created for ephemeral certs; cleaned up after Stop

	// PassphraseFile is the resolved absolute path to a file holding the master
	// passphrase, used for non-interactive unlock (runtime-only, never persisted
	// to config file or read from GAIA_ env vars by loadConfigFromEnv — it is a
	// runtime input resolved in cmd/, not a Config YAML field).
	PassphraseFile string `yaml:"-"`
}

// NewDefaultConfig returns a Config with default values.
func NewDefaultConfig() *Config {
	return &Config{
		Daemon: DaemonConfig{
			// Loopback by default: a secrets daemon should not be network-reachable
			// unless the operator explicitly opts in (e.g. "0.0.0.0:50051").
			ListenAddr: "127.0.0.1:50051",
			DBFile:     getDefaultDBPath(),
			Timeout:    10 * time.Second,
		},
		Log: LogConfig{
			FilePath:   getDefaultLogPath(),
			MaxSizeMB:  10,
			MaxBackups: 5,
			MaxAgeDays: 7,
			Level:      "info",
		},
		TLS: TLSConfig{
			CertsDirectory:   getDefaultCertsDirectory(),
			CACert:           "ca.crt",
			ServerCert:       "server.crt",
			ServerKey:        "server.key",
			KeyAlgorithm:     "ECDSA",
			KeySize:          "P256",
			CertExpiryDays:   365,
			CAExpiryDays:     3650,
			AdminCommonNames: []string{"gaia_client"},
		},
		Audit: AuditConfig{
			Enabled:     false, // Disabled by default for backward compatibility
			LogRequest:  true,
			LogResponse: true,
			Backends:    nil, // No backends configured by default
		},
		GRPCClientTimeout:   5 * time.Second,
		GaiaTuiTickInterval: 2 * time.Second,
		GaiaClientCertFile:  "gaia_client.crt",
		GaiaClientKeyFile:   "gaia_client.key",
	}
}

// hostDefaultPaths resolves the per-OS defaults for the host this process runs
// on. All the platform logic lives in DefaultPathsFor (schema.go) so the
// generated config reference and the daemon can never disagree. An
// unresolvable home directory yields "", which DefaultPathsFor treats as the
// same fallback the daemon has always used.
func hostDefaultPaths() DefaultPaths {
	home, _ := os.UserHomeDir()
	return DefaultPathsFor(runtime.GOOS, home, os.Getenv("APPDATA"))
}

// getDefaultDBPath returns the OS-specific default database file path.
func getDefaultDBPath() string {
	return hostDefaultPaths().DBFile
}

// getDefaultLogPath returns the OS-specific default log file path.
func getDefaultLogPath() string {
	return hostDefaultPaths().LogFile
}

// getDefaultCertsDirectory returns the OS-specific default certificates directory.
func getDefaultCertsDirectory() string {
	return hostDefaultPaths().CertsDirectory
}

// Save writes the configuration to the specified path, or the default config path if empty.
// Runtime-only fields (UnsafeMode, UnsafeDir) are excluded via yaml:"-" tags.
// Returns the resolved path that was written.
func Save(cfg *Config, path string) (string, error) {
	if path == "" {
		var err error
		path, err = getDefaultConfigPath()
		if err != nil {
			return "", err
		}
	}

	// 0700, not 0755: this directory holds gaia-config.yaml (which may carry
	// audit.hmac_key) alongside cert/key/db paths on some layouts — matching
	// the 0700 convention documented in CLAUDE.md and already followed by
	// configureUnsafeMode/writeClientBundle (WR-04).
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return "", fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(cfg)
	if err != nil {
		return "", fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return "", fmt.Errorf("failed to write config file '%s': %w", path, err)
	}

	return path, nil
}

// Load reads the configuration from the specified path or the default path
// if empty. It is a thin wrapper around LoadWithProvenance (paths.go) that
// discards the provenance — LoadWithProvenance is the single resolution
// implementation both share, so the two can never drift apart.
func Load(path string) (*Config, error) {
	cfg, _, err := LoadWithProvenance(path)
	return cfg, err
}

// getDefaultConfigPath returns the OS-specific path for the config file.
func getDefaultConfigPath() (string, error) {
	var home, appData string
	switch runtime.GOOS {
	case "windows":
		appData = os.Getenv("APPDATA")
		if appData == "" {
			return "", fmt.Errorf("APPDATA environment variable not set")
		}
	case "darwin": // macOS
		var err error
		home, err = os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get user home directory: %w", err)
		}
	case "linux":
	default:
		return "", fmt.Errorf("unsupported operating system: %s", runtime.GOOS)
	}
	return DefaultPathsFor(runtime.GOOS, home, appData).ConfigFile, nil
}

// loadConfigFromFile reads the configuration from the specified file path
// and unmarshal it into the Config struct. When prov is non-nil, each field
// this call actually sets (new-format or legacy-format) is upgraded to
// SourceConfigFile — the only place that decides this, so ResolvedPaths'
// reported provenance can never drift from what was actually applied.
func loadConfigFromFile(path string, cfg *Config, prov *Provenance) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read config file '%s': %w", path, err)
	}

	if err := applyConfigData(data, cfg, prov); err != nil {
		return fmt.Errorf("failed to unmarshal config from file '%s': %w", path, err)
	}
	return nil
}

// applyConfigData applies the content of a config file to cfg. It is the
// single reading of a config document: loadConfigFromFile uses it to load one
// and SetFileValue (edit.go) to check what an edited one means.
func applyConfigData(data []byte, cfg *Config, prov *Provenance) error {
	// First try the new nested config format
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return err
	}

	if prov != nil {
		// yaml.Unmarshal only overwrites fields actually present in the
		// document, leaving cfg's pre-existing defaults for everything
		// else — so unmarshalling the same bytes into a zero-value probe
		// (no defaults to mask presence) tells us exactly which fields the
		// file itself set.
		var probe Config
		if perr := yaml.Unmarshal(data, &probe); perr == nil {
			if probe.Daemon.DBFile != "" {
				prov.DBFile = SourceConfigFile
			}
			if probe.TLS.CertsDirectory != "" {
				prov.CertsDirectory = SourceConfigFile
			}
			if probe.Log.FilePath != "" {
				prov.LogFile = SourceConfigFile
			}
		}
	}

	// Check if we loaded any meaningful nested config
	// If not, try legacy flat format for backwards compatibility
	if cfg.Daemon.ListenAddr == "" || cfg.Daemon.ListenAddr == "127.0.0.1:50051" {
		var legacy legacyConfig
		if err := yaml.Unmarshal(data, &legacy); err == nil {
			applyLegacyConfig(&legacy, cfg, prov)
		}
	}

	return nil
}

// legacyConfig represents the old flat configuration format for backwards compatibility
type legacyConfig struct {
	GRPCServerName      string `yaml:"grpc_server_name"`
	GRPCPort            string `yaml:"grpc_port"`
	DBFile              string `yaml:"db_file"`
	CertsDirectory      string `yaml:"certs_directory"`
	CACertFile          string `yaml:"ca_cert_file"`
	ServerCertFile      string `yaml:"server_cert_file"`
	ServerKeyFile       string `yaml:"server_key_file"`
	GaiaClientCertFile  string `yaml:"gaia_client_cert_file"`
	GaiaClientKeyFile   string `yaml:"gaia_client_key_file"`
	GRPCClientTimeout   string `yaml:"grpc_client_timeout"`
	GaiaTuiTickInterval string `yaml:"gaia_tui_tick_interval"`
	CertExpiryDays      int    `yaml:"cert_expiry_days"`
}

// applyLegacyConfig migrates legacy config values to the new nested format.
// When prov is non-nil, DBFile and CertsDirectory are upgraded to
// SourceConfigFile when the legacy document actually sets them.
func applyLegacyConfig(legacy *legacyConfig, cfg *Config, prov *Provenance) {
	if legacy.GRPCPort != "" {
		cfg.Daemon.ListenAddr = "0.0.0.0:" + legacy.GRPCPort
	}
	if legacy.DBFile != "" {
		cfg.Daemon.DBFile = legacy.DBFile
		if prov != nil {
			prov.DBFile = SourceConfigFile
		}
	}
	if legacy.CertsDirectory != "" {
		cfg.TLS.CertsDirectory = legacy.CertsDirectory
		if prov != nil {
			prov.CertsDirectory = SourceConfigFile
		}
	}
	if legacy.CACertFile != "" {
		cfg.TLS.CACert = legacy.CACertFile
	}
	if legacy.ServerCertFile != "" {
		cfg.TLS.ServerCert = legacy.ServerCertFile
	}
	if legacy.ServerKeyFile != "" {
		cfg.TLS.ServerKey = legacy.ServerKeyFile
	}
	if legacy.GaiaClientCertFile != "" {
		cfg.GaiaClientCertFile = legacy.GaiaClientCertFile
	}
	if legacy.GaiaClientKeyFile != "" {
		cfg.GaiaClientKeyFile = legacy.GaiaClientKeyFile
	}
	if legacy.GRPCClientTimeout != "" {
		if d, err := time.ParseDuration(legacy.GRPCClientTimeout); err == nil {
			cfg.GRPCClientTimeout = d
		}
	}
	if legacy.GaiaTuiTickInterval != "" {
		if d, err := time.ParseDuration(legacy.GaiaTuiTickInterval); err == nil {
			cfg.GaiaTuiTickInterval = d
		}
	}
	if legacy.CertExpiryDays > 0 {
		cfg.TLS.CertExpiryDays = legacy.CertExpiryDays
	}
}

// loadConfigFromEnv populates the Config struct with values from environment
// variables. Environment variables take precedence over config file
// settings. When prov is non-nil, each field a GAIA_* variable actually sets
// is upgraded to SourceEnv. This reads exactly the same seven GAIA_
// variables as before this field was added — no eighth variable, ever
// (D-27, RESEARCH Pitfall 5).
func loadConfigFromEnv(cfg *Config, prov *Provenance) {
	// Daemon configuration
	if listenAddr := os.Getenv("GAIA_LISTEN_ADDR"); listenAddr != "" {
		cfg.Daemon.ListenAddr = listenAddr
	}
	if dbFile := os.Getenv("GAIA_DB_FILE"); dbFile != "" {
		cfg.Daemon.DBFile = dbFile
		if prov != nil {
			prov.DBFile = SourceEnv
		}
	}
	if timeout := os.Getenv("GAIA_DAEMON_TIMEOUT"); timeout != "" {
		if d, err := time.ParseDuration(timeout); err == nil {
			cfg.Daemon.Timeout = d
		}
	}

	// Log configuration
	if logFile := os.Getenv("GAIA_LOG_FILE"); logFile != "" {
		cfg.Log.FilePath = logFile
		if prov != nil {
			prov.LogFile = SourceEnv
		}
	}
	if logLevel := os.Getenv("GAIA_LOG_LEVEL"); logLevel != "" {
		cfg.Log.Level = logLevel
	}

	// TLS configuration
	if certsDir := os.Getenv("GAIA_CERTS_DIR"); certsDir != "" {
		cfg.TLS.CertsDirectory = certsDir
		if prov != nil {
			prov.CertsDirectory = SourceEnv
		}
	}

	// Client timeouts
	if timeout := os.Getenv("GAIA_CLIENT_TIMEOUT"); timeout != "" {
		if d, err := time.ParseDuration(timeout); err == nil {
			cfg.GRPCClientTimeout = d
		}
	}
}
