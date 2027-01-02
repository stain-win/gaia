---
phase: 05-canonical-source-of-truth
reviewed: 2027-01-02T12:44:57Z
depth: standard
files_reviewed: 54
files_reviewed_list:
  - .github/workflows/ci.yml
  - .goreleaser.yaml
  - Makefile
  - apps/docs/app/[[...mdxPath]]/page.jsx
  - apps/docs/app/layout.jsx
  - apps/docs/app/target-row.css
  - apps/docs/components/error-search.jsx
  - apps/docs/next.config.mjs
  - apps/docs/scripts/build-agent-surface.mjs
  - apps/docs/scripts/check-skill-versions.mjs
  - apps/docs/scripts/lib/client-swap.mjs
  - apps/docs/scripts/lib/csp.mjs
  - apps/docs/scripts/lib/error-match.mjs
  - apps/docs/scripts/lib/page-dates.mjs
  - apps/docs/scripts/lib/row-anchors.mjs
  - apps/docs/scripts/lib/search-panel-loader.mjs
  - apps/docs/scripts/lib/search-results.mjs
  - apps/docs/scripts/lib/skill-interface.mjs
  - apps/docs/scripts/lib/skills.mjs
  - apps/docs/scripts/run-guide.mjs
  - apps/docs/scripts/verify-search.mjs
  - apps/docs/scripts/verify-site.mjs
  - apps/gaia/cmd/certs.go
  - apps/gaia/cmd/doctor.go
  - apps/gaia/cmd/errors.go
  - apps/gaia/cmd/init.go
  - apps/gaia/cmd/setup.go
  - apps/gaia/cmd/version_check.go
  - apps/gaia/daemon/daemon_crypto.go
  - apps/gaia/daemon/doctor.go
  - apps/gaia/go.mod
  - apps/gaia/internal/docgen/clients.go
  - apps/gaia/internal/docgen/docgen.go
  - apps/gaia/internal/docgen/errors.go
  - apps/gaia/internal/docgen/troubleshooting.go
  - apps/gaia/internal/errorcatalog/catalog.go
  - apps/gaia/internal/errorcatalog/errors.yaml
  - apps/gaia/internal/errorcatalog/sources.go
  - apps/gaia/tools/gen-docs/main.go
  - apps/gaia/tui/messages.go
  - examples/go-service/compose.gaia.yaml
  - examples/go-service/startup.go
  - examples/nextjs/compose.gaia.yaml
  - examples/nextjs/lib/startup-error.ts
  - examples/rust-actix/compose.gaia.yaml
  - examples/rust-actix/src/startup.rs
  - libs/js/src/gaiatest.ts
  - libs/js/src/index.ts
  - libs/rust/Cargo.toml
  - libs/rust/src/client.rs
  - libs/rust/src/error.rs
  - libs/rust/src/lib.rs
  - libs/rust/src/proto.rs
  - scripts/set-release-pins.sh
findings:
  critical: 0
  warning: 5
  info: 1
  total: 6
  necessity: 0
status: issues_found
---

# Phase 5: Code Review Report

**Reviewed:** 2027-01-02T12:44:57Z
**Depth:** standard
**Files Reviewed:** 54
**Status:** issues_found

## Summary

Reviewed the changes since `4cb247e` in the daemon, CLI, TUI, Rust and JavaScript clients, release-pin script, CI workflow, error catalog, docs generator and docs-site code. No blocker was found. The findings are in the remedies Gaia prints or publishes, in one new doctor mode, in crate metadata, and in a published claim about the error table.

Necessity: the new guards were checked against the five subtypes; none was provably unreachable or redundant enough to report.

Not reported: four `ci.yml` jobs (`check-client-proto-sync`, `test`, `build`, `lint`) have no `timeout-minutes`. That is older than this phase; the phase only added a step to `test`.

Coverage limits:

- `errors.yaml` (1071 lines) was not read row by row. It was checked by script (every `gaia` command and long flag it names exists; fixes that mention destructive words were read).
- `sources.go` and `verify-search.mjs` were read in part (the checks and gate paths, not the whole Rust and JavaScript lexers or every browser scenario).
- `client-swap.mjs`, `verify-site.mjs` and several large files were reviewed as diffs.
- `verify-site`, `verify-search`, the docs build and container runs were not executed, as requested.
- `HEAD` moved to `5214304` during the review (license file and tracking only).

Verified without finding:

- CLI hint rows: `hints_test.go` reads every `withRowHints` call, so a mistyped row id or slot does not pass silently.
- `set-release-pins.sh` runs with `set -euo pipefail`.
- `UnlockDB`: every reader of `d.key` runs under `dbLock` (`secretsOf` is called only from `ListSecrets` and `ListClientSecrets`, which hold it); a wrong passphrase on an unlocked daemon still counts against the rate limit; handlers tolerate `d.db == nil`.
- `make release-pins 0.0.3` on a temporary clone: skill versions bump, the skill version check passes, and the release-pin and skill tests pass (after the already deferred Ansible link edit).
- Rust release path: regenerated `proto.rs` is identical to the committed one and `cargo test` passes.

## Warnings

### WR-01: The error table tells the reader to undo a revocation without asking

**File:** `apps/gaia/internal/errorcatalog/errors.yaml:151-156`

**Issue:** The fix for `client has been revoked` is "Register the application as a new client under another name and give it the new bundle, because a revoked name stays taken." It is published in the error table and listed by site search for a pasted error. Every other surface of the project says the opposite: the doctor procedure added in this phase ("The revocation may be deliberate, so ask the operator before you do anything else"), the four skills and the three reference services. An agent that follows the table, with the admin certificate it uses for wiring, restores access that an operator removed on purpose.

**Fix:**
```yaml
  fix:
    - "Stop and ask the operator, because the client may have been revoked on purpose."
    - "Only with their agreement, register the application under a new name, because a revoked name stays taken."
```
Then run `make docs-generate`.

### WR-02: `gaia doctor --bundle` passes a folder that has no `ca.crt`

**File:** `apps/gaia/daemon/doctor.go:653-745`

**Issue:** This is a gap in the new mode, not a regression (`gaia doctor` without `--bundle` does not check the CA either). `resolveBundle` only looks for one non-CA `.crt` and its `.key`. Neither bundle check looks at `ca.crt`, or whether the certificate was signed by it. Reproduced with a folder that holds only a self-signed `svc.crt` and `svc.key` (mode 0600): `cert.valid` and `cert.permissions` both report `[pass]` and the command exits 0. No Gaia client can connect with that folder. A partial copy of a bundle, or a bundle from another daemon's CA, is a likely deployment fault, and this mode exists to find faults in a service's folder.

**Fix:** In `checkBundleCert`, after `checkCertValid` passes, read `<dir>/ca.crt`, fail when it is missing or unparsable, and verify the client certificate against it:
```go
pool := x509.NewCertPool()
if !pool.AppendCertsFromPEM(caPEM) { /* fail: ca.crt is not a certificate */ }
if _, err := leaf.Verify(x509.VerifyOptions{Roots: pool, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth}}); err != nil {
    // fail: the certificate was not issued by the CA in this folder
}
```
Add a test case for a bundle without `ca.crt`.

### WR-03: Commands in CLI hints now end with a period and break when copied

**File:** `apps/gaia/internal/errorcatalog/errors.yaml:609,674,755,756` and the other rows listed below (rendered by `apps/gaia/internal/errorcatalog/catalog.go:62-88`)

**Issue:** A row's fix is a sentence. `HintsFrom` removes the backticks and keeps the final period, so a command at the end of a sentence is printed with the period attached. The earlier hand-written hints ended at the command. Actual output of `Hints`:

- `... sudo '/usr/local/bin/gaia' update --install --yes.`
- `... update.yml --extra-vars "gaia_version=0.0.3".` (the shell passes `gaia_version=0.0.3.`, a release that does not exist)
- `... mkdir -p '/etc/gaia/certs'.` (creates `certs.`)

All rows that the CLI prints as hints and that end a sentence with a command or URL:

| Row | Printed at the end of the sentence |
| --- | --- |
| `cli-daemon-offline` | `gaia start.`, `gaia status.` |
| `cli-daemon-locked` | `gaia unlock.` |
| `cli-setup-failed` | `gaia init --help.` |
| `cli-setup-directory` | `mkdir -p <path>.` |
| `cli-update-dev-build` | `ansible-playbook ... update.yml.`, `gaia update --install --force.` |
| `cli-update-downgrade` | `<release-url>.` |
| `cli-update-permission` | `sudo <executable> update --install --yes.`, `ansible-playbook ... "gaia_version=<version>".` |

**Fix:** Reword each such row so the command is not the end of the sentence, for example "Run `sudo <executable> update --install --yes` to update with elevated permissions." Alternatively have `HintsFrom` drop a period that directly follows a closing backtick. Add a test that no hint ends with a command or URL followed by a period.

### WR-04: The Rust crate needs Rust 1.88 but does not declare it

**File:** `libs/rust/Cargo.toml:1-22`

**Issue:** The move to tonic 0.14 raised the minimum Rust version to 1.88 (`rust-version = "1.88"` in tonic 0.14.11). The docs page says so, but the crate has no `rust-version`. The next release publishes it this way. A user on an older toolchain gets an error about a transitive dependency, and Cargo's MSRV-aware resolver cannot keep them on a version that works. Nothing in CI or the release notices a further rise.

**Fix:**
```toml
[package]
edition = "2021"
rust-version = "1.88"
```

### WR-05: The error table claims to be complete, and most inline CLI errors have no row and no check

**File:** `apps/gaia/internal/docgen/errors.go:23`, `apps/docs/content/contributing/docs-site.md:72,83`, `apps/gaia/internal/errorcatalog/sources.go:247-254`

**Issue:** The public page says "Every Gaia error message with its cause and its fix", and the contributing page says "a new message without a row fails". For `cmd/` the check only reads `NewGaiaError` calls. About 130 of the 169 `fmt.Errorf`/`errors.New` literals in `cmd/*.go` have no matching row, for example `aborted: nothing was revoked`, `failed to parse policy file` and `invalid --port value`. Reproduced: adding `fmt.Errorf("a brand new message nobody listed: %w", err)` in a temporary clone leaves `go test ./internal/errorcatalog/` passing. The narrow definition of a "defined error" was a recorded user ruling (D-12), which also asks for hand-written rows where users meet inline errors. The defect is that the published text promises more than the ruling and the gate deliver.

**Fix:** Say what is covered on the page and in the contributing text (for example "Gaia's defined error messages and the common command-line ones"; "a new `NewGaiaError`, daemon, doctor or library message without a row fails"). Or widen the check to `fmt.Errorf`/`errors.New` in `cmd/` with an explicit ignore list.

## Info

### IN-01: Dead code left after `wrapError` was removed

**File:** `apps/gaia/cmd/errors.go:15-36,65,176`

**Issue:** 13 `ErrCode*` constants now have no user (`ErrCodeConfigLoad`, `ErrCodeConfigParse`, `ErrCodeDatabaseOpen`, `ErrCodeDatabaseLocked`, `ErrCodeCertNotFound`, `ErrCodeCertExpired`, `ErrCodeCertInvalid`, `ErrCodeDaemonConnect`, `ErrCodeAuthFailed`, `ErrCodeSecretNotFound`, `ErrCodeClientNotFound`, `ErrCodePassphrase`, `ErrCodeTimeout`). `WithDocs` has no caller in `cmd/`, so the `DocsURL` branch of `FormatError` never runs, and a row's `docs` path is not shown by the CLI.

**Fix:** Delete the constants. Either remove `WithDocs`/`DocsURL`, or have `withRowHints` set `DocsURL` from the row's `docs` and `daemon.DocsHost()`.

---

_Reviewed: 2027-01-02T12:44:57Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
