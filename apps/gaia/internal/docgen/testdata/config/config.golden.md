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

Where audit events go.

| Key | Type | Default | Env | Flag | Description |
| --- | --- | --- | --- | --- | --- |
| `audit.backends` | list of objects |  |  |  | One entry per audit backend. |
| `audit.backends[].options.headers` | object |  |  |  | HTTP headers sent to the webhook, such as an Authorization header. Sensitive — never commit this value; supply it from a secret store or file with 0600 permissions. |
| `audit.backends[].type` | string |  |  |  | Backend type: file, internal or webhook. |
| `audit.hmac_key` | string |  |  |  | Secret key for audit hashes; see \`docs\` for \<details\> \| more. Sensitive — never commit this value; supply it from a secret store or file with 0600 permissions. |

### daemon

Settings for the daemon process.

| Key | Type | Default | Env | Flag | Description |
| --- | --- | --- | --- | --- | --- |
| `daemon.db_file` | string | per OS — see below | `GAIA_DB_FILE` | [`gaia start --db-file`](/reference/cli/start), [`gaia init --db-file`](/reference/cli/init) | Path of the database \{file\}. |
| `daemon.listen_addr` | string | `0.0.0.0:50051` | `GAIA_LISTEN_ADDR` | [`gaia start --port`](/reference/cli/start) | Address the daemon binds. |
| `daemon.name` | string | `""` |  |  | A name; empty by default. |
| `daemon.timeout` | duration | `10s` | `GAIA_DAEMON_TIMEOUT` |  | Operation timeout. |

### Top-level keys

| Key | Type | Default | Env | Flag | Description |
| --- | --- | --- | --- | --- | --- |
| `gaia_client_cert_file` | string | `client.crt` |  |  | Client certificate. |
| `tags` | list of strings | `["a", "b"]` |  |  | A list. |

## Per-OS defaults

These keys default to a location that depends on the operating system. Paths starting with `~` are relative to the user's home directory, and `%APPDATA%` is the Windows application-data directory.

| Setting | Linux | macOS | Windows | Other |
| --- | --- | --- | --- | --- |
| Database file (`daemon.db_file`) | `/var/lib/gaia/gaia.db` | `~/Library/Application Support/Gaia/gaia.db` | `%APPDATA%\Gaia\gaia.db` | `gaia.db` |
| Config file | `/etc/gaia/gaia-config.yaml` | `~/Library/Application Support/Gaia/gaia-config.yaml` | `%APPDATA%\Gaia\gaia-config.yaml` | none: use `--config` or `./gaia-config.yaml` |

The Other column applies to any operating system that is not Linux, macOS or Windows. On macOS, when the home directory cannot be resolved, and on Windows, when `%APPDATA%` is not set, the database, log and certificates locations fall back to the working-directory values in the Other column, and the default config file cannot be resolved. In that case name a file with `--config` or keep a `gaia-config.yaml` in the working directory.

## Environment variables

Every `GAIA_*` variable the binary reads. A variable that overrides a configuration key beats the config file; a flag for the same key beats the variable.

| Variable | Config key | Description |
| --- | --- | --- |
| `GAIA_DAEMON_TIMEOUT` | `daemon.timeout` | Operation timeout. |
| `GAIA_DB_FILE` | `daemon.db_file` | Path of the database \{file\}. |
| `GAIA_LISTEN_ADDR` | `daemon.listen_addr` | Address the daemon binds. |
| `GAIA_PASSPHRASE` | none (read directly by the CLI) | The passphrase, inline. |
| `GAIA_PASSPHRASE_FILE` | none (read directly by the CLI) | Path to a passphrase file. |

> [!WARNING]
>
> **Local development only — not for production.** The variable `GAIA_PASSPHRASE` is honoured only with `--unsafe` or by `gaia dev`; do not use it against a production daemon.

## Legacy keys

Gaia still reads the older flat configuration format. Each legacy key maps to the current key shown.

| Legacy key | Current key | Note |
| --- | --- | --- |
| `grpc_port` | `daemon.listen_addr` | Becomes 0.0.0.0:\<port\>. |
| `grpc_server_name` | none | Accepted but ignored. |
