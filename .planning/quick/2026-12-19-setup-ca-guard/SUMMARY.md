# Quick task: gaia setup never replaces existing CA material silently

Date: 2026-12-19. Request (verbatim): "guard gaia setup too".
Base: 4ecaae1ddba07b78152c056d77429b8cc5c860f7. Code commit: bbe105a.

## What changed

Files: `apps/gaia/cmd/setup.go`, `apps/gaia/cmd/setup_test.go`. Nothing under harness/, deploy/, proto/, the guides or CLAUDE.md files was touched; `gaia dev` (cmd/dev.go) is unchanged.

`generateCertificatesWithProgress` used to guard only on a successful stat of ca.crt. It now calls a new helper `checkSetupCA`, which uses `certs.InspectCAFiles` (the helper shared with `gaia certs generate`, `gaia init` and the TUI access form):

| State of the certificates directory | Result |
|---|---|
| no CA file | generates CA, server and client certificates, as before |
| ca.crt present (with or without ca.key) | reused, "Using existing certificates", as before |
| ca.key without ca.crt | refused (CA_EXISTS): names the missing file, says to restore it from a backup, no new CA |
| directory or CA file cannot be inspected | refused (CA_EXISTS): names the path and wraps the underlying error with %w |

Every refusal says "No certificate was created or replaced." (setup has already saved its config file and created directories by that point, so the claim is about certificates only). The only command named is `gaia setup`, which exists.

The wizard's call site now goes through `setupCertificateStepError`, which returns a CA_EXISTS refusal unwrapped. Without it `wrapSetupError` replaced the message with "Setup failed during certificate generation", and Execute prints only the message text, so the remedy would never have been shown.

Decision on ca.crt without ca.key: the task said to refuse only if setup would need the key. It does not: when ca.crt exists setup skips generation entirely and issues no server or client certificate, so the existing reuse behaviour is kept. No new flag or confirmation flow. The guard runs before the spinner, so nothing blocks in a Bubbletea Update.

## RED evidence (against the old behaviour)

To run the tests I first added `setupCertificateStepError` as a pass-through to the old `wrapSetupError` call, with no guard. Result of `GOWORK=off go test ./cmd/ -run 'TestGenerateCertificatesWithProgress|TestSetupCertificateStep' -count=1`:

- `CA_key_without_certificate_is_refused`: FAIL, "want a CA_EXISTS refusal, got <nil>" (setup generated a CA over the lone ca.key).
- `TestGenerateCertificatesWithProgress_UninspectableDirectoryRefused`: FAIL, got a CERT_GENERATE error from the attempt to generate in a directory it could not read.
- `TestSetupCertificateStepKeepsCARefusal`: FAIL, "a CA_EXISTS refusal was re-wrapped: Setup failed during certificate generation".
- `no_CA_generates`, `complete_CA_is_reused` and `CA_certificate_without_key_is_reused_as_before` passed (existing behaviour).

After the change all of these pass.

## Tests run

- `cd apps/gaia && GOWORK=off go vet ./...`: clean.
- `cd apps/gaia && GOWORK=off go test ./... -count=1`: all packages ok (cmd 16 s, daemon 36 s), including `TestHintsResolve`.
- `make docs-check-drift` (with GOWORK=off): exit 0, no drift. No help string changed.
- The unreadable-directory test skips when running as root.

## Found but not changed

- `gofmt -l apps/gaia/cmd` lists `cmd/policy_test.go`; pre-existing and unrelated, left alone.
- `gaia dev` (cmd/dev.go) was not examined or changed, as instructed.
- If ca.crt exists but ca.key cannot be inspected, setup still reuses the CA (it writes nothing in that case).
