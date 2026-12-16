---
title: "gaia start"
description: "Start the Gaia daemon"
---

# gaia start

Start the Gaia daemon

Available since: v0.0.1-alpha

> [!WARNING]
>
> **Local development only — not for production.** The flags `--dir`, `--ephemeral` and `--unsafe` are for unsafe local development mode only; do not use them against a production daemon.

## Usage

`gaia start [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--certs-dir`, `-C` |  | The directory containing TLS certificates |
| `--db-file`, `-d` |  | The path to the BoltDB file |
| `--dir` |  | Working directory for unsafe mode (default: ./gaia-dev) |
| `--ephemeral` | `false` | Run in ephemeral mode: all data is in-memory only and lost on exit (requires --unsafe) |
| `--passphrase-file` |  | Path to a file holding the master passphrase, for non-interactive unlock (or set GAIA\_PASSPHRASE\_FILE) |
| `--port`, `-p` |  | The gRPC bind address: a bare port (e.g. 50078, binds ALL interfaces) or a host:port pair (e.g. 127.0.0.1:50078) |
| `--unsafe` | `false` | Run in unsafe local dev mode (relaxed passphrase, local directory) |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
The start command launches the Gaia daemon process.

The daemon runs in the foreground and is designed to be managed by a service
manager like systemd or launchd. It will start, open its database, and begin
listening for secure gRPC connections from authorized clients.

By default, the daemon starts in a locked state and must be explicitly unlocked
with the 'gaia unlock' command before it will serve secrets. This ensures that
even after a system reboot, secrets are not exposed until an operator
intervenes.

Configuration values can be overridden from the config file using flags.
For example:
  gaia start --db-file /var/lib/gaia/data.db
  gaia start --port :60051

Use this when: running the daemon for real — a service manager (systemd,
launchd, Docker, Kubernetes) supervises the process in the foreground. By
default it comes up locked; pass --passphrase-file (or set
GAIA_PASSPHRASE_FILE — the flag wins when both are set) for a non-interactive
unlock, or run 'gaia unlock' separately.

  --unsafe     Local development against a persistent local directory with
               relaxed passphrase strength. The flag is sticky to the
               database in both directions — a safe database refuses
               --unsafe and an unsafe database refuses a safe start — and
               there is no migration path from an unsafe database to a
               production one.
  --ephemeral  Everything lives in memory only and is gone on process exit.
               Requires --unsafe.

Use instead: 'gaia dev' when initialization and unlock should happen
automatically instead of as separate steps; 'gaia setup' for an interactive
first-time walkthrough.
```
