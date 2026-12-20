---
phase: quick
plan: 2026-12-20-ci-lint-clean
subsystem: cli
tags: [golangci-lint, errcheck, ineffassign, staticcheck, gofmt, ci]

requires: []
provides:
  - "apps/gaia passes golangci-lint v2.11.1 with 0 issues (host and GOOS=linux) and is gofmt-clean"
affects: [release, ci]

actuals:
  tokens: 1587
  tasks: 4
  commits: 4
plan_head_before: af4cea1ba27d01ce4abed9e72751f06a57f7b353
plan_head_after: 19810e4acc12c07d93a033cd27f5c817d9f9b8c0

tech-stack:
  added: []
  patterns: []

key-files:
  created: []
  modified:
    - apps/gaia/cmd/errors.go
    - apps/gaia/cmd/init.go
    - apps/gaia/cmd/certs_test.go
    - apps/gaia/cmd/policy_test.go

key-decisions:
  - "WithHint mutates its receiver and returns the same pointer, so the three hints were already applied; the fix returns that value in each branch and changes no output"
  - "certState is declared with var: both branches of runInit assign it before its only use"

requirements-completed: []

coverage:
  - id: D1
    description: "golangci-lint v2.11.1 reports 0 issues in apps/gaia (5 before); gofmt -l is empty"
    verification:
      - kind: other
        ref: "cd apps/gaia && GOWORK=off golangci-lint run ./... (also with GOOS=linux GOARCH=amd64); gofmt -l ."
        status: pass
    human_judgment: false
  - id: D2
    description: "No behaviour change: ErrCertificateNotFound returns the same code, message and hints; gaia init prints the same output"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/errors_test.go#TestErrCertificateNotFoundHintsByType, #TestCertHintCommandsResolve"
        status: pass
      - kind: integration
        ref: "before/after binaries built from af4cea1 and 19810e4: 8 gaia init scenarios byte-identical; runInit disassembly identical; scratch probe of ErrCertificateNotFound byte-identical"
        status: pass
    human_judgment: false

duration: 25min
completed: 2026-12-20
status: complete
---

# Quick task 2026-12-20-ci-lint-clean: CI lint clean before the release Summary

**The five golangci-lint findings and the one gofmt finding in apps/gaia/cmd are fixed with no change in what the binary does: lint reports 0 issues, and before/after builds print identical output on every init path tried.**

## Performance

- **Duration:** about 25 min
- **Completed:** 2026-12-20T16:22Z
- **Tasks:** 4
- **Files modified:** 4

## Findings: before, after, and why nothing changes

### 1. cmd/errors.go:319, 321, 324 (errcheck)

- **Before:** `ErrCertificateNotFound` built `e` and called `e.WithHint(...)` as a bare statement in each switch branch, then `return e`.
- **What WithHint does (errors.go:56):** pointer receiver, `e.Hints = append(e.Hints, hint)`, `return e`. It mutates the receiver and returns the same pointer. The hints were applied before this change. This is the lint-only case, not the dropped-hints case.
- **After:** each branch is `return e.WithHint(...)` (the default branch keeps its two-call chain). This is how every other `WithHint` call in `cmd/` is written: the value is used in a `return`.
- **Neutral because:** the returned pointer is the same object with the same hints.
- **Evidence:** a scratch probe compiled into copies of the tree at af4cea1 and at 19810e4 dumped Code, Message, Cause, DocsURL, every hint, `Error()` and `FormatError` for the types server, client, CA, mystery, SERVER, Client and the empty string: 118 lines, byte-identical. `TestErrCertificateNotFoundHintsByType` and `TestCertHintCommandsResolve` pass.
- **Observation, not changed:** `ErrCertificateNotFound` has no caller outside `errors_test.go`, and the symbol is absent from both built binaries. The shipped binary cannot print these hints at all.

### 2. cmd/init.go:155 (ineffassign)

- **Before:** `certState := certsStateNone`, then an `if !skipCerts { ... } else { ... }`.
- **Reading:** the `if` branch assigns `certState, err = handleCertificateSetup(cfg)` and returns on error; the `else` branch assigns `certState, _ = certsOnDisk(cfg, true)`. The only use is `printSuccessSummary(cfg, certState)` after both. The initial value was never read.
- **After:** `var certState certsState`.
- **Evidence:** `go tool objdump` of `cmd.runInit` from the two builds is identical after address normalisation (712 instructions). Eight `gaia init --unsafe --dir <scratch> --passphrase-file <f>` runs per binary gave byte-identical output and the same exit codes: `--skip-certs` on an empty directory (Skipped), `--auto-certs` on an empty directory (Generated), `--skip-certs` with certificates present (Reused), `--auto-certs` with certificates present (Reused), `--skip-certs` with only the CA (CA files found, server certificate missing), no flag without a terminal (exit 1), a second `--skip-certs` run, and init over an existing database (exit 1).
- **Test coverage note:** no existing test drives `runInit` past the passphrase step, so the changed line is covered by the comparison above, not by a unit test. The init tests that exist all pass (listed below).

### 3. cmd/certs_test.go:759 (staticcheck ST1008)

- `runCAWriter` returned `(error, string)`; it now returns `(string, error)`. Its ten callers are updated (`out, err :=` and `_, err :=`). Test-only; no assertion changed.

### 4. cmd/policy_test.go (gofmt)

- `gofmt -w` on this file only. One line changed, in a doc comment: gofmt rewrites two single quotes as a closing double quote, so `"file has ''"` now reads `"file has ”"`. The comment is slightly less clear than before; no code changed.

## Task Commits

1. **errors.go, errcheck** - `8ade94b` (refactor)
2. **init.go, ineffassign** - `3eec5dc` (refactor)
3. **certs_test.go, ST1008** - `13e6e86` (test)
4. **policy_test.go, gofmt** - `19810e4` (style)

## Gates

| Gate | Result |
|------|--------|
| `GOWORK=off make build` | exit 0 (protoc regenerated no diff) |
| `cd apps/gaia && GOWORK=off go vet ./...` | exit 0 |
| `cd apps/gaia && GOWORK=off go test ./... -count=1` | exit 0, 15 packages ok |
| `GOWORK=off golangci-lint run ./...` (v2.11.1) | `0 issues.` (5 before) |
| `gofmt -l .` in apps/gaia | empty |
| `GOWORK=off make docs-check-drift` | exit 0 |
| `bash harness/core-value/run.sh --verify-freeze` | `freeze ok (frozen)` |

Named tests for the touched paths, all passing (27 top-level tests, 78 subtests in the targeted run): `TestErrCertificateNotFoundHintsByType`, `TestCertHintCommandsResolve`, `TestWrapErrorCertNotFoundHints`, `TestHandleCertificateSetup_NonInteractiveGuard`, `TestHandleCertificateSetup_CreatesCertsDirAt0700`, `TestHandleCertificateSetup_UninspectableCertsDirIsAFailure`, `TestHandleCertificateSetup_AutoCertsNeverReplacesExistingCA`, `TestRunInit_NonInteractivePassphraseGuard`, `TestCertsSummaryLines`, `TestInitNextSteps`, `TestCertsOnDisk`, `TestCertsAdviceNeverRegeneratesExistingCA`, `TestCertsUnreadableAndIncompleteStates`, the nine `runCAWriter` tests (`TestGenerateRefuses*`, `TestCreateCaRefusesExistingCA`, `TestCARefusal*`, `Test*ForceReplacesCA`), `TestLoadPolicyFile`.

## Other CI jobs, run locally

| ci.yml job / step | Local result |
|-------------------|--------------|
| check-client-proto-sync | both copies match `proto/gaia-client.proto` |
| test: `go mod tidy` (repo root) | exit 0, no file changed |
| test: `make protoc` | no diff (ran inside `make build`) |
| test: `make test` | pass (run as `go test ./... -count=1`) |
| test: `cd libs/go && GOWORK=off go test ./...` | pass |
| test: `go vet ./...` | pass, also with `GOOS=linux GOARCH=amd64` |
| test: govulncheck | NOT RUN: not installed on this machine, and installing it was outside this task |
| build: `make build` | pass |
| lint | 0 issues on the host and with `GOOS=linux GOARCH=amd64` (CI lints on Linux) |
| docs-drift | pass |
| docs-site: `npm ci --ignore-scripts`, `npm test`, `npm run build` | pass (317 tests; 53 URLs match the manifest) |
| docs-site: container build and `verify-site.mjs` | NOT RUN (Docker; the `gaia-docs` container name and image tag are the user's) |
| guides-list | lists 6 specs |
| guides (6 matrix jobs) | NOT RUN (Docker, up to 30 min each) |

Also run, outside ci.yml: `goreleaser check` validates `.goreleaser.yaml` (exit 0). The rest of release.yml (npm and crates.io publish steps, `libs/js` and `libs/rust` builds) was not run.

Nothing else was found red. Not gated by CI but visible in the install log: `npm ci` in apps/docs reports 15 known vulnerabilities in the dependency tree (6 low, 3 moderate, 5 high, 1 critical).

## Deviations from Plan

None - plan executed as written. No file outside `apps/gaia/cmd/` and this directory was changed.

## Issues Encountered

None.

## Known open items

- govulncheck is the one step of CI's `test` job that was not checked locally; it can still be red on push.
- `ErrCertificateNotFound` is unused by production code (see finding 1).

## Self-Check: PASSED

- Commits 8ade94b, 3eec5dc, 13e6e86, 19810e4 are ancestors of HEAD.
- The four modified files exist; `git status --short` was empty before this file was written (`bin/` removed).
