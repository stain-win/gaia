---
title: "cert.valid"
description: "Verifies that the client certificate exists, parses as an X.509 certificate and is inside its validity period."
---

# cert.valid

Verifies that the client certificate exists, parses as an X.509 certificate and is inside its validity period.

## What this check verifies

`gaia doctor` runs the check `cert.valid` and reports it as exactly one of `pass`, `fail` or `skipped`. A `skipped` result carries the reason the check could not run, and is never a pass. Only a `fail` can carry a fix command.

## Fix

When this check fails, `gaia doctor` can print one of these commands as `remediation.command`:

```sh
gaia clients register <name> -o <certs-dir>
```

```sh
gaia clients register <name> -o <certs-dir> --force
```

`gaia doctor` prints the exact command for your setup in `remediation.command`. Replace each angle-bracket placeholder with your own value before you run a command from this page. A failing result with no command to print has no `remediation` field; its `message` field says what went wrong.

## Machine-readable result

Run `gaia doctor --json` and branch on the `id` and `status` of the result whose id is `cert.valid`. The fix command is `remediation.command`. The field `remediation.docs_url` points at this page, whose path is `/troubleshooting/cert.valid`.

See [`gaia doctor`](/reference/cli/doctor) for the full output shape and every flag.
