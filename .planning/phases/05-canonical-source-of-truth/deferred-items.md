## Deferred Items

- From 05-07: the long help of `gaia update` is wrong about unsigned releases
  status: open
  **What:** `apps/gaia/cmd/version.go` says releases without a signature "fall back to checksum-only verification with a warning". `authenticateChecksums` in `version_check.go` refuses them. The sentence is also on the generated page `/reference/cli/update`, which `/operations/install` links.

- From 05-07: the manual steps `gaia update` prints do not verify the download
  status: open
  **What:** `linuxUpdateInstructions` and `macOSUpdateInstructions` in `apps/gaia/cmd/version_check.go` print download, extract and move, with no signature or checksum step. The install page tells the reader to use its own steps instead.

- From 05-07: audit entries leave out which client some calls changed
  status: open
  **What:** `extractRequestData` in `apps/gaia/audit/interceptor.go` records no name for `SetPolicy` (the request holds the name inside `policy`), for `ImportSecrets` or for `ListSecretsStream`. The stream interceptor also writes `stream_type: server_streaming` for the client stream `ImportSecrets`.

- From 05-03: the skill page still says the doctor does not cover the service's key mode
  status: resolved by 48b7906 (05-08)
  **What:** `apps/docs/content/skills/consuming-gaia-secrets.md` lists under "Check it" "what the doctor does not cover, such as the mode of the service's own key". The skill now gives `gaia doctor --bundle` for the release after 0.0.2. The page is not in the files of 05-03.

- From 05-03: names from certificates and configuration are printed unescaped outside `--bundle`
  status: open
  **What:** `gaia doctor` without `--bundle` prints the configured certificate paths, and `policy.access` the Common Name of the caller's certificate, without a check for control characters. 05-03 added that check for `--bundle` only (`printable` in `apps/gaia/daemon/doctor.go`).

- From 05-10: `write` and `delete` in a policy grant nothing
  status: open
  **What:** policies accept both capabilities, but the application-facing API has no call that uses them. The example in `gaia policy set --help` grants both.

- From 05-10: `gaia policy validate` does not check paths
  status: open
  **What:** its help claims "Path format correctness". `ValidatePolicy` in `apps/gaia/policy/policy.go` checks no path, so a rule that can never match, such as `*/production/*`, passes.

- From 05-10: shipped policy templates grant nothing
  status: open
  **What:** the TUI's read-only template and `examples/policy-readonly.json` match no secret, and neither do the cross-client rules in the other example policy files.

- From 05-12: CRITICAL: registering a client named `ca` or `server` in the TUI overwrites the daemon's own keys
  status: open
  **What:** `registerClientCmd` in `apps/gaia/tui/messages.go` writes `<name>.crt` and `<name>.key` into the configured certificates directory without looking for existing files, and neither name is in `reservedClientNames`. `ca` replaces the CA key, `server` the server key. The CLI refuses to overwrite without `--force`.

- From 05-13: HIGH: a wrong passphrase on an unlocked daemon breaks it
  status: open
  **What:** `UnlockDB` in `apps/gaia/daemon/daemon_crypto.go` closes the open database first and returns on a mismatch without reopening it or marking the daemon locked. Status stays `unlocked` and `gaia secrets export` fails with an internal error. Only an admin certificate can call it. Recovery by a correct unlock is not tested.

- From 05-12: HIGH: the TUI record editor changes multi-line values
  status: open
  **What:** Saving an unchanged multi-line value turns its line breaks and tabs into spaces.

- From 05-12: HIGH: Create New Policy in the TUI replaces an existing policy without asking
  status: open
  **What:** Seen on a scratch daemon.

- From 05-12: smaller TUI defects
  status: open
  **What:** The policy editor cannot save after Esc with a path and no capability. The Default template's text says full access but gives `read` and `list`. Revoked clients look active. The key is lost when writing the files fails after a registration. Enter while filtering records opens the editor. A second Create Certificates in one session submits the old answers. A policy for `common` cannot be opened, edited, deleted or exported. `b` from View Policy shows an empty list.

- From 05-11: `gaia exec` passes no signals to its child
  status: open
  **What:** SIGTERM sent to `gaia` alone leaves the child running (`apps/gaia/cmd/exec.go`).

- From 05-11: `gaia exec` selection and names
  status: open
  **What:** `-n production` with the admin certificate injects nothing, although the help shows it. With a client certificate, `-n` leaves out shared secrets of that namespace. Two secrets that map to one variable name are resolved at random without `--no-namespace`.

- From 05-11: `gaia secrets export` failures end up in the export
  status: open
  **What:** A failed export writes a partial result and the error text to stdout (`reportError` in `apps/gaia/cmd/root.go`). The stream skips a secret it cannot decrypt and only warns in the daemon log. The help says the output works with `import`, but import reads JSON only.

- From 05-13: the passphrase is held as a Go string
  status: open
  **What:** TUI unlock form, `gaia init` prompt and the Unlock request. A string cannot be wiped.

- From 05-13: the audit logger drops entries when its buffer is full
  status: open
  **What:** It counts them (`apps/gaia/audit/logger.go`).
