---
title: "gaia setup"
description: "Interactive setup wizard for Gaia"
---

# gaia setup

Interactive setup wizard for Gaia

Available since: v0.0.1-rc.9

> [!WARNING]
>
> **Local development only — not for production.** The flags `--dir` and `--unsafe` are for unsafe local development mode only; do not use them against a production daemon.

## Usage

`gaia setup [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--dir` |  | Working directory for unsafe mode (default: ./gaia-dev) |
| `--unsafe` | `false` | Setup in unsafe local dev mode (relaxed passphrase) |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
The setup command provides a guided, interactive experience to get Gaia 
up and running in minutes.

This wizard will:
  • Create necessary directories
  • Generate mTLS certificates for secure communication
  • Initialize the encrypted database
  • Optionally start the daemon
  • Check for updates

Perfect for first-time users or when setting up Gaia on a new system.

Use this when: a human is at a terminal and wants to be walked through
setup step by step.

Use instead: setup is NOT the path for an unattended agent or a CI job — it
requires interactive prompts. Use 'gaia init' followed by
'gaia start --passphrase-file' instead; both accept a passphrase file and
never block waiting for terminal input.
```
