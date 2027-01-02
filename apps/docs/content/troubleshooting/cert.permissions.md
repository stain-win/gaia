---
title: "cert.permissions"
description: "Verifies that the client private key can be read by its owner only, with no group or other permission bits set."
---

# cert.permissions

Verifies that the client private key can be read by its owner only, with no group or other permission bits set.

## What this check verifies

`gaia doctor` runs the check `cert.permissions` and reports it as exactly one of `pass`, `fail` or `skipped`. A `skipped` result carries the reason the check could not run, and is never a pass. Only a `fail` can carry a fix command.

## Fix

When this check fails, `gaia doctor` can print one of these commands as `remediation.command`:

```sh
gaia clients register <name> -o <certs-dir>
```

```sh
chmod 600 <key-file>
```

`gaia doctor` prints the exact command for your setup in `remediation.command`. Replace each angle-bracket placeholder with your own value before you run a command from this page. A failing result with no command to print has no `remediation` field; its `message` field says what went wrong.

## Check a service's certificate folder

`gaia doctor --bundle <certs-dir>` runs this check and `cert.valid` on the folder that `gaia clients register -o` wrote for a service, without contacting the daemon. It also checks that the `ca.crt` in that folder signed the certificate. Releases up to 0.0.2 do not have the `--bundle` option.

## Machine-readable result

Run `gaia doctor --json` and branch on the `id` and `status` of the result whose id is `cert.permissions`. The fix command is `remediation.command`. The field `remediation.docs_url` points at this page, whose path is `/troubleshooting/cert.permissions`.

See [`gaia doctor`](/reference/cli/doctor) for the full output shape and every flag.
