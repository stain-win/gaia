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
