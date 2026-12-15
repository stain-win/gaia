---
title: "gaia unlock"
description: "Unlock the Gaia daemon with the master passphrase"
---

# gaia unlock

Unlock the Gaia daemon with the master passphrase

## Usage

`gaia unlock [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--passphrase-file` |  | Path to a file holding the master passphrase (or set GAIA\_PASSPHRASE\_FILE) |

## Details

```text
Sends the master passphrase to the running Gaia daemon to unlock its storage.

The daemon must be unlocked before it can serve secrets to clients. You will be
prompted to enter the master passphrase securely.

Use this when: the daemon is already running and locked, and a human or
script needs to unlock it interactively or via --passphrase-file /
GAIA_PASSPHRASE_FILE after the fact.

Use instead: for an unattended start that never needs a separate unlock
step, pass --passphrase-file (or set GAIA_PASSPHRASE_FILE) to 'gaia start'
directly — the daemon self-unlocks before it ever binds a listener.
```
