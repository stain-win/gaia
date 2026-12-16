---
title: "gaia dev"
description: "Start Gaia in unsafe dev mode (auto-init + auto-unlock)"
---

# gaia dev

Start Gaia in unsafe dev mode (auto-init + auto-unlock)

Available since: v0.0.1-rc.13

> [!WARNING]
>
> **Local development only — not for production.** `gaia dev` is for unsafe local development mode only; do not use it against a production daemon.

## Usage

`gaia dev [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--dir` |  | Working directory for dev mode (default: ./gaia-dev) |
| `--passphrase` |  | Master passphrase (or set GAIA\_PASSPHRASE env var) |
| `--seed` |  | Path to a YAML file with secrets to seed on startup |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
The dev command starts Gaia in unsafe local dev mode with automatic
initialization and unlock — suitable for local development and CI pipelines.

  • Creates ./gaia-dev/ (or --dir) if it does not exist
  • Initializes the database on first run (passphrase via --passphrase, GAIA_PASSPHRASE env, or prompt)
  • Starts the daemon, auto-unlocks, and optionally seeds secrets from a YAML file
  • Prints the gRPC address and cert paths for connecting

WARNING: NOT for production. Passphrase strength is NOT enforced.

Use this when: the one-command local development loop — it initializes on
first run, starts the daemon, and unlocks it automatically, all from a
single command. Safe mode's inline-passphrase refusal (--passphrase-file /
GAIA_PASSPHRASE_FILE for real installs) does not apply here — dev is always
unsafe mode.

Use instead: 'gaia start --unsafe' when the initialization and unlock steps
should stay separate, for example when scripting each step independently.
```
