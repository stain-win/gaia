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
  status: open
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
