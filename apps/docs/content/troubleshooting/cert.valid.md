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

## The client is registered and its certificate or key is lost

Ask the operator before you start: revoking cannot be undone, and a revoked name cannot be registered again. `gaia clients register` refuses a registered name, with or without `--force`, and a revoked name still counts as registered, so the commands above work only for a name that was never used. Follow these steps when the certificate or key of a registered client is lost for good. They need a working admin certificate; if the lost one is the administrator's own, `gaia policy list` on the daemon's host prints the fix for the files that are left there.

1. Revoke the old client. The client API then refuses anyone who has the lost key. If the name is also in `tls.admin_common_names`, it keeps admin access until you take it out of that list and restart the daemon.

   ```sh
   gaia clients revoke <client-name>
   ```

   Reference: [`gaia clients revoke`](/reference/cli/clients-revoke).

2. Register a new name with its own policy file. The paths in that policy now start with `<new-name>/`.

   ```sh
   gaia clients register <new-name> -o <certs-dir> --policy <policy-file>
   ```

   Reference: [`gaia clients register`](/reference/cli/clients-register).

3. Import the secrets again under the new name, because secrets belong to a client name. The top-level key of the file is the new name.

   ```sh
   gaia secrets import <secrets-file>
   ```

   Reference: [`gaia secrets import`](/reference/cli/secrets-import).

4. Point the service's mount and its certificate and key variables at the new bundle, then restart the service.

## The client has been revoked

The daemon answers `client has been revoked`. The revocation may be deliberate, so ask the operator before you do anything else. If the operator wants the service back, follow steps 2 to 4 above with a new name.

## Check a service's certificate folder

`gaia doctor --bundle <certs-dir>` runs this check and `cert.permissions` on the folder that `gaia clients register -o` wrote for a service, without contacting the daemon. It also checks that the `ca.crt` in that folder signed the certificate. Releases up to 0.0.2 do not have the `--bundle` option.

## Machine-readable result

Run `gaia doctor --json` and branch on the `id` and `status` of the result whose id is `cert.valid`. The fix command is `remediation.command`. The field `remediation.docs_url` points at this page, whose path is `/troubleshooting/cert.valid`.

See [`gaia doctor`](/reference/cli/doctor) for the full output shape and every flag.
