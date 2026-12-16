---
title: "gaia rotate-password"
description: "Rotate the master passphrase"
---

# gaia rotate-password

Rotate the master passphrase

Available since: v0.0.1-rc.10

> [!WARNING]
>
> **Local development only — not for production.** The flags `--dir` and `--unsafe` are for unsafe local development mode only; do not use them against a production daemon.

## Usage

`gaia rotate-password [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--dir` |  | Working directory of the unsafe dev daemon to target (default: ./gaia-dev; requires --unsafe) |
| `--passphrase-file` |  | Path to a file holding the current master passphrase (or set GAIA\_PASSPHRASE\_FILE) |
| `--unsafe` | `false` | Target an unsafe local dev daemon (relaxes new-passphrase strength validation to match the daemon's own bypass) |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Rotates the master passphrase used to encrypt secrets in the Gaia database.

This operation:
  1. Validates your current passphrase
  2. Creates a backup of the database
  3. Re-encrypts ALL secrets with a new key derived from the new passphrase
  4. Updates the salt and key hash atomically

The daemon must be running and unlocked to perform this operation.
A database backup is created before any changes are made.

  --unsafe     Target an unsafe local dev daemon (see 'gaia start --unsafe').
               Relaxes the new-passphrase strength check to match the
               daemon's own unsafe-mode bypass, and resolves cfg.TLS
               to the unsafe daemon's own certs directory.
  --dir        Working directory of the unsafe dev daemon (default:
               ./gaia-dev; requires --unsafe).
```
