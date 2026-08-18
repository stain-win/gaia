---
phase: 01-unattended-onboarding-path
plan: 07
subsystem: security
tags: [gaia-doctor, command-injection, information-disclosure, go, stat, quoting, validation]

# Dependency graph
requires:
  - phase: 01-unattended-onboarding-path
    provides: "gaia doctor's five-check registry (01-04), the daemon-dependent checks and policy.access (01-05)"
provides:
  - "certs.InspectFileMetadata: a stat-only, no-read function for cert.permissions"
  - "quotePath: the sole choke point for a filesystem path entering a Remediation.Command"
  - "safeIdentity + policySetRemediation: the sole choke point for a caller-influenced identity entering a Remediation.Command"
  - "buildDoctorOptions as the CLI trust boundary for --client, rejecting a hostile value before DoctorOptions"
affects: [gsd-secure-phase-01-rerun, phase-02-docs-site (doctor is documented there), any future doctor check]

actuals:
  tokens: 9424
  tasks: 3
  commits: 3

tech-stack:
  added: []
  patterns:
    - "Single choke-point-per-value-class for command interpolation: quotePath for filesystem paths, safeIdentity for caller-supplied identities"
    - "Metadata-only stat function (InspectFileMetadata) separated from a read-and-parse function (InspectCertificate) so a caller needing only Exists/Mode never allocates a sensitive read buffer"
    - "FIFO-based behavioral proof (syscall.Mkfifo + goroutine + time.After) for 'this code path performs no read', stronger than asserting on output shape"

key-files:
  created:
    - apps/gaia/daemon/doctor_noread_unix_test.go
  modified:
    - apps/gaia/certs/inspect.go
    - apps/gaia/certs/inspect_test.go
    - apps/gaia/daemon/doctor.go
    - apps/gaia/daemon/doctor_daemon_checks.go
    - apps/gaia/daemon/doctor_test.go
    - apps/gaia/cmd/doctor.go
    - apps/gaia/cmd/doctor_test.go

key-decisions:
  - "Kept the single Remediation.Command string; did not add a structured-args field (plan Decision 1) — one field, one safety guarantee."
  - "Split treatment by value class: identities are validated and placeholdered on failure (closed namespace); paths are quoted, never rejected (open namespace) — plan Decision 2."
  - "TestPolicyAccess_HostileCommonName tests policySetRemediation (a small standalone function, factored the same way checkCertValid/checkCertPermissions already were) directly, rather than driving policyAccessChecker.Run end to end: the daemon's own GetPolicy RPC handler validates req.ClientName via validation.ValidateClient before it could ever return codes.NotFound, so every hostile identity would be intercepted server-side before reaching the Sprintf line — a live round trip could only prove the server's guarantee, never this package's own client-side one."
  - "The 'leading-dash path' row (quotePath must not let a value starting with '-' reach chmod unquoted) is tested by calling quotePath directly rather than through the full certPaths pipeline: filepath.Abs always prepends the working directory (or drive root) on every supported platform, so a real on-disk keyPath can never itself begin with '-' — confirmed empirically before writing the test."

requirements-completed: [ONBRD-03, ONBRD-04]

coverage:
  - id: D1
    description: "cert.permissions reaches its verdict from os.Stat metadata alone — no read of the private key file, proven by a FIFO that stats instantly but blocks forever on open-for-read"
    requirement: "ONBRD-04"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_noread_unix_test.go#TestCheckCertPermissions_DoesNotReadKeyFile"
        status: pass
      - kind: unit
        ref: "apps/gaia/certs/inspect_test.go#TestInspectFileMetadata"
        status: pass
    human_judgment: false
  - id: D2
    description: "certs.InspectCertificate's exported signature, CertificateInfo field set, and all three cmd/setup.go call sites are unchanged"
    requirement: "ONBRD-04"
    verification:
      - kind: unit
        ref: "apps/gaia/certs/inspect_test.go#TestInspectCertificate"
        status: pass
      - kind: other
        ref: "git diff --quiet -- apps/gaia/cmd/setup.go"
        status: pass
    human_judgment: false
  - id: D3
    description: "A hostile tls.certs_directory, a hostile certificate Subject CN, and a hostile --client value each provably fail to place their bytes into any remediation.command"
    requirement: "ONBRD-03"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRemediationCommand_HostileCertsDirectory"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRemediationCommand_NoInjection"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestPolicyAccess_HostileCommonName"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/doctor_test.go#TestDoctorCmd_ClientFlagRejectsInvalidName"
        status: pass
    human_judgment: false
  - id: D4
    description: "Legitimate inputs produce byte-identical remediation output to before this plan; the five locked check ids, docs URL shape, and {\"results\":[...]} shape are unchanged; TestRunChecks_BareMachine passes unmodified"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_BareMachine"
        status: pass
      - kind: other
        ref: "grep -c 'CheckID[A-Za-z]+ +=' daemon/doctor.go daemon/doctor_daemon_checks.go == 5"
        status: pass
    human_judgment: false
  - id: D5
    description: "gaia doctor on a normal machine still prints the same human table and copy-pasteable commands, and gaia doctor --client 'not a name' prints a validation error"
    verification: []
    human_judgment: true
    rationale: "workflow.human_verify_mode is end-of-phase per config.json — this is a review item, not a blocking checkpoint. Automated spot-check performed (go run . doctor --json against this dev machine's real config) confirmed no crash and unchanged daemon.reachable command text, but a human eyeballing the interactive table on their own machine is the check the plan itself requests."

duration: ~35min
completed: 2026-08-19
status: complete
---

# Phase 01 Plan 07: Doctor Security Gap Closure Summary

**Closed T-04-01 (private key read) and T-04-02 (remediation command injection) in `gaia doctor` with a metadata-only stat path and per-value-class command-quoting choke points, all behind FIFO/hostile-input tests that would have caught the original defects.**

## Performance

- **Duration:** ~35 min
- **Started:** 2026-08-18T22:54:00Z (approx, first task commit)
- **Completed:** 2026-08-18T23:10:53Z (WINDOWS ledger entry, last action before this summary)
- **Tasks:** 3
- **Files modified:** 7 modified, 1 created

## Accomplishments

- **T-04-01 closed:** Added `certs.InspectFileMetadata` (stat-only: `Exists`, `Mode`, `ModeEnforced`, no `os.ReadFile`, no PEM decode, no X.509 parse). `checkCertPermissions` now calls it instead of `certs.InspectCertificate`, so the private client key is never read into an unwiped heap buffer during a `gaia doctor` run. Proven behaviorally, not just by output shape: `TestCheckCertPermissions_DoesNotReadKeyFile` points the check at a FIFO that stats instantly but blocks forever on open-for-read; a still-reading implementation would hang and fail the test's 3s timeout.
- **T-04-02 closed:** Added `quotePath` (the sole route by which a filesystem path enters a `Remediation.Command` — inert paths pass through unchanged, everything else is POSIX single-quoted) and `safeIdentity`/`policySetRemediation` (the sole route by which a caller-influenced identity enters a `Remediation.Command` — a name failing `validation.ValidateName` is substituted with the constant placeholder `<name>`). Every one of the six path interpolations and two identity interpolations in the package now routes through exactly one of these two choke points.
- **CLI boundary added:** `buildDoctorOptions` now returns `(daemon.DoctorOptions, error)` and validates a non-empty `--client` via `validation.ValidateClient` before it ever reaches `DoctorOptions`; `doctorCmd.RunE` returns that error before `RunChecks` is called. The default (no `--client`) case stays valid and unvalidated (D-18: "diagnose the caller's own identity").
- **Regression fences held:** the five locked check ids, the `/troubleshooting/<check-id>` docs URL shape, the `{"results":[...]}` top-level JSON shape, `cmd/setup.go` (untouched, no diff), `go.mod`/`go.sum` (untouched, no diff), and `TestRunChecks_BareMachine` (unmodified, passing) are all intact.
- **No test weakened:** the diff-based "no deleted assertion line" gate returns 0 across every task's touched test files.

## Task Commits

Each task was committed atomically:

1. **Task 1: End-to-end tracer — hostile certs_directory cannot inject into a remediation command** — `bf93c10` (feat) — added `quotePath`, routed `cert.permissions`' `chmod` command through it, added `TestRemediationCommand_HostileCertsDirectory`.
2. **Task 2: Close T-04-01 — cert.permissions verdicts from metadata alone, no key read** — `fdb0ae5` (fix) — added `certs.InspectFileMetadata`, refactored `InspectCertificate` to use it, routed `checkCertPermissions` off `InspectCertificate`, added the FIFO test and `TestInspectFileMetadata`.
3. **Task 3: Close T-04-02 — validate identities at the boundary, quote every remaining path** — `19f6c57` (fix) — added `safeIdentity`/`policySetRemediation`, routed the remaining path/identity interpolations, added CLI-boundary rejection in `buildDoctorOptions`, added `TestRemediationCommand_NoInjection`, `TestPolicyAccess_HostileCommonName`, `TestDoctorCmd_ClientFlagRejectsInvalidName`.

**Plan metadata:** committed alongside this SUMMARY (see final commit).

_Note: each task followed RED (failing test) → GREEN (implementation) per `tdd="true"`; no REFACTOR commit was needed since no post-GREEN cleanup was required beyond what GREEN already produced._

## Files Created/Modified

- `apps/gaia/certs/inspect.go` — added `FileMetadata`/`InspectFileMetadata`; refactored `InspectCertificate` to call it for the stat portion; updated doc comments to stop sanctioning key-file reuse.
- `apps/gaia/certs/inspect_test.go` — added `TestInspectFileMetadata` (missing/existing/non-certificate rows).
- `apps/gaia/daemon/doctor.go` — added `pathSafeCharset`/`quotePath`; routed `chmod`, both `checkCertValid` register commands, and `checkCertPermissions`' remaining commands through it; `checkCertPermissions` now calls `InspectFileMetadata` and handles its error explicitly; updated `Remediation`'s doc comment to describe the two-choke-point mechanism.
- `apps/gaia/daemon/doctor_daemon_checks.go` — added `identityPlaceholder`/`safeIdentity`/`policySetRemediation`; routed both `gaia policy set` commands through it.
- `apps/gaia/daemon/doctor_noread_unix_test.go` — new, `//go:build unix`, the FIFO behavioral proof.
- `apps/gaia/daemon/doctor_test.go` — added `assertNoUnquotedMetachars`, `assertHostilePayloadNeverUnquoted`, `hostileKeyDir`, `TestRemediationCommand_HostileCertsDirectory`, `TestRemediationCommand_NoInjection`, `TestPolicyAccess_HostileCommonName`.
- `apps/gaia/cmd/doctor.go` — `buildDoctorOptions` now returns `(daemon.DoctorOptions, error)`; `doctorCmd.RunE` checks the error before `RunChecks`.
- `apps/gaia/cmd/doctor_test.go` — updated `TestDoctorCmd_ClientFlagTargetsNamedClient`'s call sites for the new return value (assertions unchanged); added `TestDoctorCmd_ClientFlagRejectsInvalidName`.
- `.planning/phases/01-unattended-onboarding-path/deferred-items.md` — new, documents the pre-existing out-of-scope race (see Deviations).
- `.planning/WINDOWS.md` — new (via `gsd-tools windows append`), one open `deviation` entry for the pre-existing race.

## Decisions Made

See `key-decisions` in frontmatter. In summary: kept the single `Remediation.Command` string (no structured-args field); split treatment by value class (validate+placeholder for identities, quote for paths); tested the identity choke point (`policySetRemediation`) and the leading-dash `quotePath` case directly rather than through a full round trip, because both are provably unreachable that way in the current architecture (server-side `ValidateClient` for the former, `filepath.Abs`'s guaranteed leading `/` for the latter) — direct testing proves the client-side guarantee more strongly than a live round trip could.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Avoided double-wrapped error message in `InspectCertificate`'s stat-error path**
- **Found during:** Task 2, while refactoring `InspectCertificate` to call `InspectFileMetadata`.
- **Issue:** A naive refactor would have re-wrapped `InspectFileMetadata`'s already-contextualized stat error (`"failed to stat %q: %w"`) inside a second `"failed to stat certificate %q: %w"`, producing a redundant, confusing double-wrapped message.
- **Fix:** `InspectCertificate` now returns `InspectFileMetadata`'s error unchanged on that path, with a comment explaining why no re-wrap is needed.
- **Files modified:** `apps/gaia/certs/inspect.go`
- **Commit:** `fdb0ae5`

**2. [Rule 2 - Missing Critical] Added explicit error handling in `checkCertPermissions` for `InspectFileMetadata`'s error return**
- **Found during:** Task 2. `InspectFileMetadata` returns `(FileMetadata, error)`; the plan's action text says to "handle the returned error explicitly rather than discarding it."
- **Issue:** A silent `_` discard of a real stat error (e.g. a permission-denied parent directory) would produce a confusing generic "no key file" message instead of naming the actual failure.
- **Fix:** Added a `CheckFail` branch reporting `"could not inspect key file %s: %v"` with the same register remediation as the `!Exists` branch, routed through `quotePath` for consistency with every other path interpolation in the function.
- **Files modified:** `apps/gaia/daemon/doctor.go`
- **Commit:** `fdb0ae5`

### Not fixed — logged as deferred (out of scope, pre-existing)

**Pre-existing data race in the doctor test daemon startup helpers**
- **Found during:** Whole-plan `<verification>` gate 1 (`go test -race ./...`).
- **What:** `go test -race ./daemon/...` fails `TestSelfUnlockFromPassphraseFile` and every live-daemon subtest of `TestPolicyAccessCheck`, racing on `(*Daemon).Status()`/`(*Daemon).Start()` during `openDB`/`InitializeDB`.
- **Confirmed pre-existing:** reproduced identically against the plan's starting commit (`174126f`, via a clean `git archive` checkout) before any of this plan's changes.
- **Why not fixed:** none of this plan's touched files (`certs/inspect.go`, `daemon/doctor.go`, `daemon/doctor_daemon_checks.go`, `cmd/doctor.go`, their tests) overlap with the race's files (`daemon/daemon.go`, `daemon/daemon_lifecycle.go`, `daemon/daemon_crypto.go`, `daemon/passphrase_test.go`); hard constraint 6 ("these two threats only") forbids touching them here.
- **Verification this plan's own code is race-clean:** `go test -race ./daemon/... -run` scoped to every new test plus `TestRunChecks_*` passes cleanly; `go test -race ./cmd/... ./certs/...` (this plan's other two touched packages) passes cleanly in full.
- **Logged to:** `.planning/phases/01-unattended-onboarding-path/deferred-items.md` and `.planning/WINDOWS.md` (kind: `deviation`, id 1, status `open`).

---

**Total deviations:** 2 auto-fixed (1 bug, 1 missing-critical), 1 deferred (pre-existing, out of scope).
**Impact on plan:** Both auto-fixes are small, necessary correctness improvements inside the exact functions this plan already touches. The deferred race is unrelated to doctor/certs and does not affect this plan's `threats_open` outcome.

## Issues Encountered

- **`GOWORK` environment variable pointed at the main repo's `go.work`, not this worktree's.** Every `go test`/`go build`/`go vet`/`make` invocation in this worktree required `GOWORK=off` (or, for `make`, `GOWORK=off make ...`) to resolve `apps/gaia`'s own `go.mod` instead of failing with "directory prefix ... does not contain modules listed in go.work". This is an environment artifact of running inside a git worktree with an inherited `GOWORK`, not a code issue; documented here so a future agent in this worktree doesn't re-diagnose it.
- **The "leading-dash path" test row (Task 1) could not be constructed end-to-end through `RunChecks`.** Verified empirically (a small throwaway Go program) that `filepath.Abs` always prepends the working directory on this platform, so a real on-disk `keyPath` can never begin with `-`. Resolved by testing `quotePath` directly for this row, with a comment explaining why.
- **`TestPolicyAccess_HostileCommonName` could not exercise `policyAccessChecker.Run` end-to-end with a hostile identity.** The daemon's `GetPolicy` RPC handler validates `req.ClientName` via `validation.ValidateClient` before ever returning `codes.NotFound`, so a hostile identity is always intercepted server-side first — the "gaia policy set" `Sprintf` line the test needs to exercise is provably unreachable via a live round trip for hostile input. Resolved by factoring `policySetRemediation` out as a standalone function (matching the existing `checkCertValid`/`checkCertPermissions` convention) and testing it directly.

## Threat Flags

| Flag | File | Description |
|------|------|--------------|
| threat_flag: reduced-defense-in-depth | `apps/gaia/daemon/doctor_daemon_checks.go` | `safeIdentity`'s guarantee is currently redundant with server-side `validation.ValidateClient` for every reachable call site in this package (the server always intercepts a hostile `ClientName` before `GetPolicy` could return `codes.NotFound`). This is intentional defense-in-depth per Decision 2, not a gap — but it means the choke point's value is proven by direct unit test (`TestPolicyAccess_HostileCommonName`) rather than by an end-to-end round trip, so a future refactor that bypasses `GetPolicy`'s server-side validation (e.g. a new check that reads a Subject CN and interpolates it into a command without an RPC round trip at all) is the scenario this choke point actually protects against. |
| threat_flag: pre-existing-race | `apps/gaia/daemon/daemon.go`, `daemon/daemon_lifecycle.go` | Confirmed pre-existing data race (see Deviations) unrelated to this plan's scope; logged to `.planning/WINDOWS.md` for phase-01 ship-gate visibility. |

## T-04-01 / T-04-02 Final Disposition

- **T-04-01 (Information Disclosure, high) — CLOSED.** Evidence: `apps/gaia/certs/inspect.go:44-63` (`InspectFileMetadata`, `os.Stat` only, no `os.ReadFile`); `apps/gaia/daemon/doctor.go` `checkCertPermissions` (calls `certs.InspectFileMetadata`, not `InspectCertificate`); `apps/gaia/daemon/doctor_noread_unix_test.go#TestCheckCertPermissions_DoesNotReadKeyFile` (FIFO timeout proof).
- **T-04-02 (Tampering, high) — CLOSED.** Evidence: `apps/gaia/daemon/doctor.go` (`pathSafeCharset`/`quotePath`, all six path interpolations routed through it); `apps/gaia/daemon/doctor_daemon_checks.go` (`identityPlaceholder`/`safeIdentity`/`policySetRemediation`, both identity interpolations routed through it); `apps/gaia/cmd/doctor.go` (`buildDoctorOptions` returns `(DoctorOptions, error)`, CLI-boundary rejection); `apps/gaia/daemon/doctor_test.go#TestRemediationCommand_NoInjection`, `#TestPolicyAccess_HostileCommonName`; `apps/gaia/cmd/doctor_test.go#TestDoctorCmd_ClientFlagRejectsInvalidName`.
- **Residuals still registered `accept` (unchanged from the plan's `<threat_model>`, honest, not claimed closed):** T-07-01 (mTLS dial genuinely reads the client key via `crypto/tls`), T-07-02 (POSIX quoting is not a guarantee under `cmd.exe`), T-07-04 (the pre-existing `<name>`/`<dir>`/`<policy-file>` placeholder convention emits literal `<`/`>`).

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- `gaia doctor`'s command-injection and information-disclosure gaps are closed; a re-run of `/gsd-secure-phase 01` should report `threats_open: 0`.
- The pre-existing daemon test-daemon-startup race (see Deviations) remains open in `.planning/WINDOWS.md` and blocks nothing about this plan's own outcome, but is a candidate for a future plan that touches `daemon/daemon.go`/`daemon_lifecycle.go`.
- The `<human-check>` items (does `gaia doctor` on a real machine still look/behave the same; does `--client 'not a name'` print a clear validation error) are deferred to end-of-phase per `workflow.human_verify_mode: end-of-phase`.

---
*Phase: 01-unattended-onboarding-path*
*Completed: 2026-08-19*

## Self-Check: PASSED

All 11 created/modified files confirmed present via `git ls-files`; all 4
commit hashes (`bf93c10`, `fdb0ae5`, `19f6c57`, `1af0453`) confirmed present
via `git log --oneline --all`.
