---
phase: 03-hero-deployment-core-value-proof
plan: 02
subsystem: daemon
tags: [go, grpc, namespaces, policy, getsecret, docs]

requires:
  - phase: 02-docs-site
    provides: library READMEs and the consuming-gaia-secrets skill this plan keeps truthful
provides:
  - "GetSecret resolves the caller's own namespace first (D-24)"
  - "Policy denial on GetSecret maps to gRPC PERMISSION_DENIED instead of INTERNAL"
  - "Namespaces and errors sections in the Go, JS and Rust READMEs and the skill"
affects: [03-06 hero integration, 03-09 concepts page, 03-10 skill rewrite, 03-17 proto contract comments]

actuals:
  tokens: 4700
  tasks: 2
  commits: 3

plan_head_before: 7766db9ebd723d64f262e044650dcf4d7bbf9ec7
plan_head_after: e826ae0e7ec1071c4d7b261a11e5781b5985d932

tech-stack:
  added: []
  patterns:
    - "resolveSecretOwner: resolution selects which path the policy checks, never skips the check"

key-files:
  created:
    - apps/gaia/daemon/daemon_getsecret_test.go
  modified:
    - apps/gaia/daemon/daemon_secrets.go
    - libs/go/README.md
    - libs/js/README.md
    - libs/rust/README.md
    - .claude/skills/consuming-gaia-secrets/SKILL.md

key-decisions:
  - "Own-namespace ownership is detected by key-prefix presence (caller.ID, namespace) in the secrets bucket; there is no client-namespace registry, matching how ListSecrets groups namespaces"
  - "An unresolved namespace is policy-checked on the caller's own path so the status reflects the caller's rights (T-03-05 accepted)"
  - "Rust README matches on GaiaError::StatusError and tonic::Code, because get_secret converts tonic::Status via From and never produces GaiaError::SecretNotFound"

patterns-established:
  - "Policy denials wrap gaiaerrors.ErrPermissionDenied with fmt.Errorf(\"%w: %w\") so mapErrorToGRPCStatus yields PERMISSION_DENIED"

requirements-completed: [INTEG-01, DOCS-03]

coverage:
  - id: D1
    description: "A client that owns secrets under namespace production reads them with GetSecret(\"production\", id); resolution order own -> common -> legacy client-named -> caller is pinned"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/daemon_getsecret_test.go#TestGetSecret_NamespaceResolution"
        status: pass
    human_judgment: false
  - id: D2
    description: "Policy denial returns PERMISSION_DENIED, permitted missing id returns NOT_FOUND, locked daemon returns FAILED_PRECONDITION, never INTERNAL"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/daemon_getsecret_test.go#TestGetSecret_NamespaceResolution"
        status: pass
    human_judgment: false
  - id: D3
    description: "Go, JS and Rust READMEs and the consuming-gaia-secrets skill state the same resolution order and status codes as the daemon"
    requirement: DOCS-03
    verification:
      - kind: other
        ref: "Task 2 grep check (readmes-ok)"
        status: pass
    human_judgment: true
    rationale: "Wording accuracy and fit with the concepts page (Plan 09) and skill rewrite (Plan 10) need a reader's judgment; the grep only proves the key facts are present"

duration: 3min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 02: GetSecret Namespace Resolution Summary

**GetSecret now resolves a caller's own namespace first (own, then common, then legacy client-named, then the caller's own path) and reports policy denials as PERMISSION_DENIED instead of INTERNAL, with the three library READMEs and the skill describing the same behaviour.**

## Performance

- **Duration:** 3 min
- **Started:** 2026-12-18T17:31:26Z
- **Completed:** 2026-12-18T17:34:09Z
- **Tasks:** 2
- **Files modified:** 6 (1 created, 5 modified)

## Accomplishments

- `GetSecret("production", "database_url")` works for a client that owns a `production` namespace; before this it failed with INTERNAL (`namespace 'production' does not exist`).
- `resolveSecretOwner` implements the D-24 order; `CheckPermission` runs on every branch before any key read (T-03-04).
- A policy denial wraps `gaiaerrors.ErrPermissionDenied`, so `mapErrorToGRPCStatus` returns PERMISSION_DENIED; absent ids return NOT_FOUND; a locked daemon returns FAILED_PRECONDITION.
- `TestGetSecret_NamespaceResolution` pins 11 cases at daemon and gRPC-status level.
- Go, JS and Rust READMEs and the skill gained a "Namespaces and errors" description with the policy path `my-app/production/database_url`; the Go example no longer uses the `my-app-namespace` placeholder.

## Task Commits

1. **Task 1 RED: failing resolution test** - `ac5c569` (test)
2. **Task 1 GREEN: resolve namespace against the caller first** - `64ce960` (fix)
3. **Task 2: READMEs and skill** - `e826ae0` (docs)

**Plan metadata:** committed after this file (docs: complete plan)

## TDD Gate Compliance

- **RED:** `test(03-02)` commit `ac5c569`. `go test ./daemon/... -run TestGetSecret -v` exited 1; `gsd_run check tdd-red-evidence` returned `RED_EVIDENCE_OK` (`target_test_failed`). 8 of 11 subtests failed on their assertions with the planned expected-vs-actual mismatch (INTERNAL `namespace 'production' does not exist`, unwrapped policy errors, shadowing returning the common value); the `common`, `legacy` and `locked` cases passed at HEAD because that behaviour pre-exists. `semanticAssessment`: the target executed, compiled, and failed for the intended reason (no import, setup or fixture fault).
- **GREEN:** `fix(03-02)` commit `64ce960`; all 11 subtests pass, full `apps/gaia` suite green.
- **REFACTOR:** none needed.

## Files Created/Modified

- `apps/gaia/daemon/daemon_getsecret_test.go` - table test for resolution order and status mapping.
- `apps/gaia/daemon/daemon_secrets.go` - `resolveSecretOwner` helper and rewritten owner/policy section of `GetSecret`.
- `libs/go/README.md`, `libs/js/README.md`, `libs/rust/README.md` - "Namespaces and errors" sections with language-idiomatic checks.
- `.claude/skills/consuming-gaia-secrets/SKILL.md` - resolution-order and status-code paragraph under the examples.

## Decisions Made

- Ownership of a namespace is key-prefix presence in the secrets bucket (the plan's flagged assumption); no registry was added.
- The Rust README matches `GaiaError::StatusError` and `tonic::Code` rather than the `SecretNotFound` arm it showed before, because `get_secret` never produces that variant (it converts `tonic::Status` via `From`).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Rust README error example could never match**
- **Found during:** Task 2
- **Issue:** The existing README matched `GaiaError::SecretNotFound` and `DaemonLocked` for `get_secret`, but `get_secret` returns every daemon refusal as `GaiaError::StatusError(Box<tonic::Status>)`. The new section had to state codes truthfully.
- **Fix:** The "Namespaces and Errors" section matches `StatusError` and `status.code()` and notes that `tonic` must be a direct dependency to name `tonic::Code`. The library code was not changed.
- **Files modified:** `libs/rust/README.md`
- **Commit:** `e826ae0`

### Environment note (not a plan deviation)

`go test ./daemon/...` from `apps/gaia` fails inside this worktree with `directory prefix daemon does not contain modules listed in go.work`, because the worktree lives under the main checkout and Go finds the parent `go.work`. All Go commands were run with `GOWORK=off` (same code, module-local resolution). The plan's literal verify command needs that prefix when run inside a nested worktree.

**Total deviations:** 1 auto-fixed (1 Rule 1). **Impact:** documentation accuracy only; no scope change.

## Issues Encountered

None beyond the `GOWORK` note above.

## Verification

- `cd apps/gaia && GOWORK=off go test ./daemon/... -run TestGetSecret -count=1 -v` - 11/11 subtests PASS.
- `GOWORK=off go vet ./daemon/... && GOWORK=off go build ./...` - clean.
- `GOWORK=off go test ./... -count=1` over `apps/gaia` - all packages `ok`, including `daemon`, `cmd`, `e2e`.
- Task 2 grep check printed `readmes-ok`; acceptance greps: `TestGetSecret_NamespaceResolution` 1, `ErrPermissionDenied` (non-comment) 1, `resolveSecretOwner` (non-comment) 1, `PERMISSION_DENIED` in Go/Rust/skill 2/2/1, `my-app-namespace` 0.
- `make test` was not run literally; it wraps the same `go test ./...` and hits the `GOWORK` issue above in this nested worktree.

## Known Stubs

None.

## Threat Flags

None. T-03-04 mitigated (policy checked on every branch, pinned by the denied-caller cases); T-03-06 held (no new log statement, errors carry client/namespace/id and policy path only, no value); T-03-05 accepted as planned.

## Next Phase Readiness

Ready for Plan 06 (hero integration depends on the own-namespace call) and Plan 17 (proto comments and generated gRPC reference still describe the old contract by design, next wave).

## Self-Check: PASSED

- FOUND: apps/gaia/daemon/daemon_getsecret_test.go
- FOUND: apps/gaia/daemon/daemon_secrets.go (resolveSecretOwner)
- FOUND commits: ac5c569, 64ce960, e826ae0 (ancestors of HEAD)
