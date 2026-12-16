---
title: "Configuration reference"
description: "Every key Gaia accepts in its configuration file, with type, default, environment variable, flag and description, plus precedence, per-OS defaults and legacy keys."
---

# Configuration reference

This page lists every key Gaia accepts in its YAML configuration file, with its type, default, the environment variable and command-line flag that can override it, and what it controls. It is generated from the Go configuration types, so it matches the binary. The repository ships a starting point, the template file `gaia-config.template.yaml`.

## Where Gaia looks for its config file

Gaia reads one configuration file. It uses the first of these that applies:

1. The file named by the `--config` (`-c`) flag, which every command accepts.
2. `./gaia-config.yaml` in the working directory, when that file exists.
3. The default location for the operating system, below.

| Operating system | Default config file |
| --- | --- |
| Linux | `/etc/gaia/gaia-config.yaml` |
| macOS | `~/Library/Application Support/Gaia/gaia-config.yaml` |
| Windows | `%APPDATA%\Gaia\gaia-config.yaml` |

If no file exists at the chosen path, Gaia does not report an error: it continues with the defaults and any environment variables.

## Precedence

Gaia resolves each setting in the order below, lowest to highest. A later layer overrides an earlier one.

1. **Default**: the built-in default shown in the Keys tables, including the per-OS locations.
2. **Config file**: the value in the configuration file. A key the file leaves out keeps its default.
3. **Environment variable**: a `GAIA_*` environment variable, for the keys that have one (see Environment variables).
4. **Flag**: a command-line flag, for the keys that have one (the Flag column). A flag overrides every other layer.

## Keys

Keys are dotted paths: `daemon.listen_addr` is the key `listen_addr` inside the `daemon` section. A `[]` in a path stands for one element of a list.

### audit

Audit logging: whether it is on, what is recorded and where entries are written.

| Key | Type | Default | Env | Flag | Description |
| --- | --- | --- | --- | --- | --- |
| `audit.backends` | list of objects |  |  |  | List of audit backends that each receive every entry. Each item sets a type and, depending on the type, a path and options. If any backend fails to initialize, the daemon logs a warning and runs with audit logging off. |
| `audit.backends[].options` | object |  |  |  | Backend-specific options. Each backend reads only the options listed for it, and a zero value selects that option's default. |
| `audit.backends[].options.headers` | string |  |  |  | Webhook backend only: extra HTTP headers as a JSON object string, for example to carry an authorization header. The value is not shown in this reference because it can hold credentials. Sensitive — never commit this value; supply it from a secret store or file with 0600 permissions. |
| `audit.backends[].options.max_age_days` | integer |  |  |  | File backend only: maximum age in days of rotated audit log files before they are removed. Zero selects 30. |
| `audit.backends[].options.max_backups` | integer |  |  |  | File backend only: number of rotated audit log files to keep. Zero selects 5. |
| `audit.backends[].options.max_size_mb` | integer |  |  |  | File backend only: size in megabytes at which the audit log file is rotated. Zero selects 100. |
| `audit.backends[].options.rate_limit_per_sec` | integer |  |  |  | Webhook backend only: maximum requests per second sent to the endpoint. Zero or a negative value selects 100. |
| `audit.backends[].options.retention_days` | integer |  |  |  | Internal backend only: number of days audit entries are kept in the database. Zero or a negative value selects 30. |
| `audit.backends[].options.timeout_seconds` | integer |  |  |  | Webhook backend only: per-request timeout in seconds. Zero or a negative value selects 10. |
| `audit.backends[].path` | string |  |  |  | For the file backend, the log file path, or - (or empty) for standard output. For the webhook backend, the endpoint URL, which is required. The internal backend does not use it. |
| `audit.backends[].type` | string |  |  |  | Backend type: file, internal or webhook. An unknown type makes audit initialization fail, and the daemon then runs with audit logging off. |
| `audit.enabled` | boolean | `false` |  |  | Turns audit logging on. When false, no audit entries are written. When true with no backends configured, entries go to a file backend that writes to standard output. |
| `audit.hmac_key` | string |  |  |  | Secret key used to compute HMAC-SHA256 hashes of sensitive values in audit entries, so equal values can be correlated without being recorded. When empty, a built-in default key is used, so set your own value in any real deployment. Sensitive — never commit this value; supply it from a secret store or file with 0600 permissions. |
| `audit.log_request` | boolean | `true` |  |  | Record an audit entry for each incoming gRPC request. |
| `audit.log_response` | boolean | `true` |  |  | Record an audit entry for each gRPC response. |

### daemon

Settings for the daemon process: where it listens, where its database lives and its operation timeout.

| Key | Type | Default | Env | Flag | Description |
| --- | --- | --- | --- | --- | --- |
| `daemon.db_file` | string | per OS — see below | `GAIA_DB_FILE` | [`gaia start --db-file`](/reference/cli/start), [`gaia init --db-file`](/reference/cli/init) | Path of the embedded BoltDB database file that stores the encrypted secrets and daemon metadata. The default depends on the operating system. |
| `daemon.listen_addr` | string | `127.0.0.1:50051` | `GAIA_LISTEN_ADDR` | [`gaia start --port`](/reference/cli/start) | Address the gRPC server binds, as host:port. The default listens on loopback only; set 0.0.0.0:50051 to listen on all interfaces. The start --port flag replaces the whole value, and a bare port number binds all interfaces. |
| `daemon.timeout` | duration | `10s` | `GAIA_DAEMON_TIMEOUT` |  | General server-side operation timeout, as a Go duration such as 10s. It is parsed from the file, but nothing in the current daemon reads it, so changing it has no effect. An unparsable GAIA\_DAEMON\_TIMEOUT value is ignored. |

### log

Daemon logging: log file location, rotation settings and verbosity.

| Key | Type | Default | Env | Flag | Description |
| --- | --- | --- | --- | --- | --- |
| `log.file_path` | string | per OS — see below | `GAIA_LOG_FILE` |  | Path of the daemon log file, written as JSON lines and rotated. The default depends on the operating system. |
| `log.level` | string | `info` | `GAIA_LOG_LEVEL` |  | Log verbosity: debug, info, warn or error. The match is case-insensitive and warning is accepted as warn. An unknown or empty value falls back to info. |
| `log.max_age_days` | integer | `7` |  |  | Intended maximum age in days of rotated log files. It is parsed from the file, but the logger currently keeps rotated files for a fixed 10 days, so changing it has no effect. |
| `log.max_backups` | integer | `5` |  |  | Intended number of rotated log files to keep. It is parsed from the file, but the logger currently keeps a fixed 5 files, so changing it has no effect. |
| `log.max_size_mb` | integer | `10` |  |  | Intended log rotation size in megabytes. It is parsed from the file, but the logger currently rotates at a fixed 10 MB, so changing it has no effect. |

### tls

mTLS settings: certificate directory and file names, key and validity settings, and which certificate names are treated as admin.

| Key | Type | Default | Env | Flag | Description |
| --- | --- | --- | --- | --- | --- |
| `tls.admin_common_names` | list of strings | `[gaia_client]` |  |  | Certificate Common Names authorized for the privileged admin service, in addition to any certificate that carries the admin organizational unit marker. It exists for admin certificates issued before the marker was introduced; empty the list to require the marker for every admin call. |
| `tls.ca_cert` | string | `ca.crt` |  |  | File name of the CA certificate, relative to certs\_directory. |
| `tls.ca_expiry_days` | integer | `3650` |  |  | Validity period in days of the root CA certificate. When it is not positive, the CA validity falls back to 10 times cert\_expiry\_days. |
| `tls.cert_expiry_days` | integer | `365` |  |  | Validity period in days of the server and client certificates the daemon issues. |
| `tls.certs_directory` | string | per OS — see below | `GAIA_CERTS_DIR` | [`gaia start --certs-dir`](/reference/cli/start) | Directory that holds the CA, server and client certificates and keys. The default depends on the operating system. |
| `tls.key_algorithm` | string | `ECDSA` |  |  | Intended key algorithm, ECDSA or RSA. It is shown by gaia setup but certificate generation does not read it: the CA uses RSA-4096, the server certificate RSA-2048 and client certificates ECDSA P-256. |
| `tls.key_size` | string | `P256` |  |  | Intended key size, such as P256 for ECDSA or 2048 for RSA. Certificate generation does not read it; see key\_algorithm for the sizes actually used. |
| `tls.server_cert` | string | `server.crt` |  |  | File name of the server certificate, relative to certs\_directory. |
| `tls.server_key` | string | `server.key` |  |  | File name of the server private key, relative to certs\_directory. |

### Top-level keys

| Key | Type | Default | Env | Flag | Description |
| --- | --- | --- | --- | --- | --- |
| `gaia_client_cert_file` | string | `gaia_client.crt` |  |  | File name of the admin client certificate the CLI and TUI present to the daemon, relative to tls.certs\_directory. |
| `gaia_client_key_file` | string | `gaia_client.key` |  |  | File name of the matching admin client private key, relative to tls.certs\_directory. |
| `gaia_tui_tick_interval` | duration | `2s` |  |  | How often the interactive TUI refreshes its data, as a Go duration such as 2s. |
| `grpc_client_timeout` | duration | `5s` | `GAIA_CLIENT_TIMEOUT` |  | Timeout for the gRPC request that gaia status sends to the daemon, as a Go duration such as 5s. An unparsable GAIA\_CLIENT\_TIMEOUT value is ignored. |

## Per-OS defaults

These keys default to a location that depends on the operating system. Paths starting with `~` are relative to the user's home directory, and `%APPDATA%` is the Windows application-data directory.

| Setting | Linux | macOS | Windows | Other |
| --- | --- | --- | --- | --- |
| Database file (`daemon.db_file`) | `/var/lib/gaia/gaia.db` | `~/Library/Application Support/Gaia/gaia.db` | `%APPDATA%\Gaia\gaia.db` | `gaia.db` |
| Log file (`log.file_path`) | `/var/log/gaia/gaia.log` | `~/Library/Logs/Gaia/gaia.log` | `%APPDATA%\Gaia\gaia.log` | `gaia.log` |
| Certificates directory (`tls.certs_directory`) | `/etc/gaia/certs` | `~/Library/Application Support/Gaia/certs` | `%APPDATA%\Gaia\certs` | `./certs` |
| Config file | `/etc/gaia/gaia-config.yaml` | `~/Library/Application Support/Gaia/gaia-config.yaml` | `%APPDATA%\Gaia\gaia-config.yaml` | none: use `--config` or `./gaia-config.yaml` |

The Other column applies to any operating system that is not Linux, macOS or Windows. On macOS, when the home directory cannot be resolved, and on Windows, when `%APPDATA%` is not set, the database, log and certificates locations fall back to the working-directory values in the Other column, and the default config file cannot be resolved. In that case name a file with `--config` or keep a `gaia-config.yaml` in the working directory.

## Environment variables

Every `GAIA_*` variable the binary reads. A variable that overrides a configuration key beats the config file; a flag for the same key beats the variable.

| Variable | Config key | Description |
| --- | --- | --- |
| `GAIA_CERTS_DIR` | `tls.certs_directory` | Directory that holds the CA, server and client certificates and keys. The default depends on the operating system. |
| `GAIA_CLIENT_TIMEOUT` | `grpc_client_timeout` | Timeout for the gRPC request that gaia status sends to the daemon, as a Go duration such as 5s. An unparsable GAIA\_CLIENT\_TIMEOUT value is ignored. |
| `GAIA_DAEMON_TIMEOUT` | `daemon.timeout` | General server-side operation timeout, as a Go duration such as 10s. It is parsed from the file, but nothing in the current daemon reads it, so changing it has no effect. An unparsable GAIA\_DAEMON\_TIMEOUT value is ignored. |
| `GAIA_DB_FILE` | `daemon.db_file` | Path of the embedded BoltDB database file that stores the encrypted secrets and daemon metadata. The default depends on the operating system. |
| `GAIA_LISTEN_ADDR` | `daemon.listen_addr` | Address the gRPC server binds, as host:port. The default listens on loopback only; set 0.0.0.0:50051 to listen on all interfaces. The start --port flag replaces the whole value, and a bare port number binds all interfaces. |
| `GAIA_LOG_FILE` | `log.file_path` | Path of the daemon log file, written as JSON lines and rotated. The default depends on the operating system. |
| `GAIA_LOG_LEVEL` | `log.level` | Log verbosity: debug, info, warn or error. The match is case-insensitive and warning is accepted as warn. An unknown or empty value falls back to info. |
| `GAIA_PASSPHRASE` | none (read directly by the CLI) | The master passphrase given inline. It is honoured only in unsafe local development: with --unsafe, or by gaia dev, which always runs in unsafe mode. Outside unsafe mode, init, unlock and rotate-password refuse it with an error and point to GAIA\_PASSPHRASE\_FILE, because an inline value is visible in docker inspect, /proc/\<pid\>/environ and systemd Environment= settings. It is removed from the process environment right after it is read. |
| `GAIA_PASSPHRASE_FILE` | none (read directly by the CLI) | Path to a file that holds the master passphrase, for non-interactive unlock. gaia start, init, unlock and rotate-password read it when --passphrase-file is not given; the flag wins when both are set. On systems other than Windows the file must be readable only by its owner (mode 0600 or 0400). Only the path is placed in the environment, never the passphrase. |

> [!WARNING]
>
> **Local development only — not for production.** The variable `GAIA_PASSPHRASE` is honoured only with `--unsafe` or by `gaia dev`; do not use it against a production daemon.

## Legacy keys

Gaia still reads the older flat configuration format. Each legacy key maps to the current key shown.

| Legacy key | Current key | Note |
| --- | --- | --- |
| `grpc_server_name` | none | Accepted but ignored: nothing reads it. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `grpc_port` | `daemon.listen_addr` | Becomes 0.0.0.0:\<port\>, which listens on all interfaces. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `db_file` | `daemon.db_file` | Moved under daemon. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `certs_directory` | `tls.certs_directory` | Moved under tls. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `ca_cert_file` | `tls.ca_cert` | Renamed and moved under tls. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `server_cert_file` | `tls.server_cert` | Renamed and moved under tls. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `server_key_file` | `tls.server_key` | Renamed and moved under tls. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `gaia_client_cert_file` | `gaia_client_cert_file` | Same key in both formats. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `gaia_client_key_file` | `gaia_client_key_file` | Same key in both formats. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `grpc_client_timeout` | `grpc_client_timeout` | Same key in both formats; an unparsable duration is ignored. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `gaia_tui_tick_interval` | `gaia_tui_tick_interval` | Same key in both formats; an unparsable duration is ignored. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
| `cert_expiry_days` | `tls.cert_expiry_days` | Moved under tls; applied only when greater than zero. Legacy keys are read only while daemon.listen\_addr is unset or at its default. |
