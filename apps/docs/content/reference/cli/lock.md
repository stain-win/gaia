---
title: "gaia lock"
description: "Lock the Gaia daemon"
---

# gaia lock

Lock the Gaia daemon

## Usage

`gaia lock [flags]`

## Details

```text
Sends a command to the running Gaia daemon to immediately lock its storage.

Once locked, the daemon will no longer serve secrets to clients until it is
unlocked again with the master passphrase. This is a crucial security measure
to take before performing maintenance or if a potential threat is detected.

Use this when: immediately revoking in-memory access to secrets on a
running daemon — before maintenance, or in response to a suspected
compromise.

Use instead: to unlock again afterward, use 'gaia unlock' interactively, or
the --passphrase-file / GAIA_PASSPHRASE_FILE mechanism on 'gaia start' for
the unattended path this locks against.
```
