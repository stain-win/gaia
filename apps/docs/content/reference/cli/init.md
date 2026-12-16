---
title: "gaia init"
description: "Initialize Gaia secure storage"
---

# gaia init

Initialize Gaia secure storage

Available since: v0.0.1-alpha

> [!WARNING]
>
> **Local development only — not for production.** The flags `--dir` and `--unsafe` are for unsafe local development mode only; do not use them against a production daemon.

## Usage

`gaia init [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--auto-certs` | `false` | Automatically generate certificates without prompting |
| `--db-file`, `-d` |  | Path to the database file |
| `--dir` |  | Working directory for unsafe mode (default: ./gaia-dev) |
| `--passphrase-file` |  | Path to a file holding the master passphrase (or set GAIA\_PASSPHRASE\_FILE) |
| `--skip-certs` | `false` | Skip certificate generation entirely |
| `--unsafe` | `false` | Initialize in unsafe local dev mode (relaxed passphrase) |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
The init command guides you through the process of setting up Gaia's encrypted database and mTLS certificates.

This is a one-time operation that:
  • Creates an encrypted database with your master passphrase
  • Generates mTLS certificates for secure communication (optional)
  • Sets up the necessary directory structure

Once initialized, this command will not run again unless the database file is deleted.

Use this when: setting up a real installation for the first time. init
creates the database and derives the master key. It accepts
--passphrase-file (or GAIA_PASSPHRASE_FILE) for non-interactive use; in safe
mode an inline GAIA_PASSPHRASE environment variable is refused — pass a
passphrase file instead.

Use instead: 'gaia setup' for a guided interactive walkthrough with more
hand-holding; 'gaia dev' for a throwaway local instance that also generates
certificates and starts the daemon automatically.
```
