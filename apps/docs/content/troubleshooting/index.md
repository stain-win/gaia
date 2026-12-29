---
title: "Troubleshooting"
description: "What each gaia doctor check verifies, and the command that fixes it when it fails."
---

# Troubleshooting

`gaia doctor` runs a fixed set of checks against this machine and reports each one as `pass`, `fail` or `skipped`. A failing check carries a fix command and a link to its page below. The pages are generated from the same list the binary runs, so each lists exactly the fixes `gaia doctor` can print.

## Find an error message

Paste the message into search, or look it up in [Error messages](/troubleshooting/errors).

## Run the checks

Print a readable report:

```sh
gaia doctor
```

Print the same result as JSON, for a script or an agent:

```sh
gaia doctor --json
```

See [`gaia doctor`](/reference/cli/doctor) for every flag.

## Checks

| Check | What it verifies |
| --- | --- |
| [`daemon.reachable`](/troubleshooting/daemon.reachable) | Verifies that this machine can open an mTLS connection to the daemon at the configured listen address. |
| [`database.unlocked`](/troubleshooting/database.unlocked) | Verifies that the daemon's database is unlocked and ready to serve secrets. |
| [`cert.valid`](/troubleshooting/cert.valid) | Verifies that the client certificate exists, parses as an X.509 certificate and is inside its validity period. |
| [`cert.permissions`](/troubleshooting/cert.permissions) | Verifies that the client private key can be read by its owner only, with no group or other permission bits set. |
| [`policy.access`](/troubleshooting/policy.access) | Verifies that the diagnosed client has a policy that grants the list capability. |
