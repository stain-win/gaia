---
phase: 01-unattended-onboarding-path
plan: 06
subsystem: cli
tags: [cobra, help-text, cli, testing, security-regression]

# Dependency graph
requires:
  - phase: 01-unattended-onboarding-path
    provides: "01-01's --passphrase-file / GAIA_PASSPHRASE_FILE semantics and safe-mode inline-env refusal (named accurately in start/init/unlock/dev help text)"
  - phase: 01-unattended-onboarding-path
    provides: "01-02's three-file bundle, --force/--policy/--json flags, and --admin removal (named accurately in clients register / certs create-client help text)"
  - phase: 01-unattended-onboarding-path
    provides: "01-03's gaia config paths command (signposted in root.go's table and given its own Use this when/Use instead blocks)"
  - phase: 01-unattended-onboarding-path
    provides: "01-04/01-05's gaia doctor command and locked five-check registry (signposted; docsURLHost and check-id set left untouched)"
provides:
  - "The signposting convention: every entry point's Long field opens with a 'Use this when:' block and carries a 'Use instead:' block naming the alternative — fixed literals, mechanically assertable"
  - "rootCmd.Long situation-to-command table (five rows: first-time setup, local dev, unattended/container start, guided interactive setup, diagnosing a broken install)"
  - "cmd.TestEntryPointHelpSignposting / cmd.TestEntryPointFlagsUnchanged — the mechanical proof that the signposting pass changed only text"
  - "daemon.TestUnsafeModeStartMatrix — the consolidated four-row safe/unsafe start regression guard, both directions asserted, gating CI on every push via the existing make test step"
affects: ["phase-2-REF-01 (CLI reference generator reads this Cobra tree's Long fields verbatim)", "phase-3-quickstart (depends on entry-point guidance being stable)"]

# Actuals (#2632) — pairs with the plan's `estimate` to calibrate future estimates.
actuals:
  tokens: 5560
  tasks: 2
  commits: 2

tech-stack:
  added: []
  patterns:
    - "Signposting convention: Long field opens with a 'Use this when:' block (the situation this command answers) followed by a 'Use instead:' block (the alternative command and its situation) — fixed literals so a test can assert presence instead of relying on review"
    - "Table-driven security-boundary regression guard: struct{name, input booleans, wantErr, wantErrMsg}, one t.Run per named row, t.Parallel() per row with its own t.TempDir(), asserting exact error message (not just non-nil) so a row cannot pass on the wrong error"

key-files:
  created:
    - apps/gaia/cmd/help_test.go
  modified:
    - apps/gaia/cmd/root.go
    - apps/gaia/cmd/daemon.go
    - apps/gaia/cmd/init.go
    - apps/gaia/cmd/setup.go
    - apps/gaia/cmd/certs.go
    - apps/gaia/cmd/dev.go
    - apps/gaia/cmd/state.go
    - apps/gaia/cmd/clients.go
    - apps/gaia/cmd/doctor.go
    - apps/gaia/cmd/config_paths.go
    - apps/gaia/daemon/daemon_test.go

key-decisions:
  - "Signposting was applied to clients register (clients.go), doctor (doctor.go), and config paths (config_paths.go) despite those three files being absent from this plan's files_modified/Task 1 <files> list. The plan's own action text explicitly requires the convention on all 10 named entry points and TestEntryPointHelpSignposting's 10-subtest acceptance criterion cannot pass otherwise — treated as a Rule 3 file-scope omission (same pattern as 01-05's deviations 2/3), not a scope violation, since only Short/Long string literals were touched in each"
  - "TestUnsafeModeStartMatrix's row-superseding comment intentionally avoids spelling out the two old test function names verbatim, because two of this task's own acceptance criteria grep for those exact identifiers and require a zero count — a descriptive comment naming them would have failed its own gate"

patterns-established:
  - "Fixed-literal help convention ('Use this when:' / 'Use instead:') is now the standard for any future entry point's Long field; Phase 2's REF-01 CLI reference generator can key off these same literals when it extracts guidance from the Cobra tree"

requirements-completed: [ONBRD-06, ONBRD-07]

coverage:
  - id: D1
    description: "Every signposted entry point's Long field contains both a 'Use this when:' block and a 'Use instead:' block naming the alternative command"
    requirement: "ONBRD-06"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/help_test.go#TestEntryPointHelpSignposting (10 subtests: init, setup, start, dev, unlock, lock, clients register, certs create-client, doctor, config paths)"
        status: pass
    human_judgment: false
  - id: D2
    description: "rootCmd.Long carries a situation-to-command table so the decision is answerable without opening five subcommand help pages"
    requirement: "ONBRD-06"
    verification:
      - kind: manual_procedural
        ref: "go run . --help — table renders with 5 rows (first-time setup, local dev, unattended/container start, guided setup, diagnosing a broken install)"
        status: pass
    human_judgment: false
  - id: D3
    description: "No entry point was narrowed, hidden, deprecated, or given a changed flag set by this plan — the change is text only"
    requirement: "ONBRD-06"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/help_test.go#TestEntryPointFlagsUnchanged (8 subtests: start, init, setup, dev, unlock, clients register, doctor, config paths — snapshot match + Hidden/Deprecated assertion)"
        status: pass
      - kind: automated
        ref: "grep -c 'Hidden:' cmd/*.go == 0; grep -c 'Deprecated:' cmd/*.go == 0"
        status: pass
    human_judgment: false
  - id: D4
    description: "certs create-client is signposted as the offline, no-daemon path that issues a certificate without creating a client record, and points at clients register as the normal path"
    requirement: "ONBRD-06"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/help_test.go#TestEntryPointHelpSignposting/certs_create-client"
        status: pass
      - kind: manual_procedural
        ref: "go run . certs create-client --help — Long reads exactly as the offline path, names 'gaia clients register' as the normal path, --admin flag and behavior unchanged"
        status: pass
    human_judgment: false
  - id: D5
    description: "All four rows of the safe/unsafe start matrix are asserted in one table-driven test: safe/safe permits, safe/unsafe refuses, unsafe/safe refuses, unsafe/unsafe permits — both directions, one named subtest per row"
    requirement: "ONBRD-07"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/daemon_test.go#TestUnsafeModeStartMatrix (4 named subtests: safe_db_safe_start, safe_db_unsafe_start, unsafe_db_safe_start, unsafe_db_unsafe_start)"
        status: pass
    human_judgment: false
  - id: D6
    description: "The two superseded single-case tests are removed, not left to drift alongside the new table"
    requirement: "ONBRD-07"
    verification:
      - kind: automated
        ref: "grep -c 'TestStart_SafeDB_RefusesUnsafeFlag' daemon/daemon_test.go == 0; grep -c 'TestStart_UnsafeDB_RefusesSafeStart' daemon/daemon_test.go == 0"
        status: pass
    human_judgment: false
  - id: D7
    description: "The documented ephemeral exception to the matrix still holds after consolidation"
    requirement: "ONBRD-07"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/daemon_test.go#TestEphemeral_SkipsConsistencyCheck"
        status: pass
    human_judgment: false
  - id: D8
    description: "No production code changed to make the new matrix test pass"
    requirement: "ONBRD-07"
    verification:
      - kind: automated
        ref: "git diff --stat apps/gaia/daemon/daemon_lifecycle.go apps/gaia/daemon/daemon.go apps/gaia/daemon/daemon_crypto.go — empty"
        status: pass
    human_judgment: false
  - id: D9
    description: "TestUnsafeModeStartMatrix gates on every push via the existing CI test job"
    requirement: "ONBRD-07"
    verification:
      - kind: automated
        ref: "grep -c 'make test' .github/workflows/ci.yml == 1 (existing step, unmodified — go test ./... runs the whole daemon package including the new test)"
        status: pass
    human_judgment: false
  - id: D10
    description: "No numeric threshold, rounding, truncation, or tie-break was introduced into the safe/unsafe start decision — it remains a comparison of two booleans"
    requirement: "ONBRD-07"
    verification: []
    human_judgment: true
    rationale: "Backstop marker per the plan's must_haves.truths (verification: backstop) — there is no numeric surface in a two-boolean comparison to assert mechanically. Reviewed by inspection: TestUnsafeModeStartMatrix's four rows and checkUnsafeModeConsistency's switch statement both operate purely on dbUnsafe/startUnsafe booleans; no threshold, percentage, or rounding was added anywhere in this plan's diff."
  - id: D11
    description: "Reading gaia --help, gaia init --help, gaia setup --help, gaia start --help, gaia dev --help, and gaia certs create-client --help cold gives exactly one obvious answer per situation"
    requirement: "ONBRD-06"
    verification: []
    human_judgment: true
    rationale: "Readability judgement, not a string assertion — recorded as such in the plan's own planner_assumptions (ONBRD-06/unclassified). The mechanically-assertable half (both fixed literals present on every entry point) is covered by D1/TestEntryPointHelpSignposting; whether the prose actually reads as unambiguous to a first-time reader is deferred to the phase's end-of-phase human-check per workflow.human_verify_mode, same deferral pattern as plans 01 and 05."

# Metrics
duration: ~30min
completed: 2026-08-09
status: complete
---

# Phase 1 Plan 06: Entry-Point Signposting & Safe/Unsafe Start Matrix Summary

**Every Gaia CLI entry point now opens its `--help` with a fixed `Use this when:` / `Use instead:` block pair (plus a root-level situation-to-command table), and the safe/unsafe database start boundary is now asserted in one named, both-directions, table-driven regression test — both changes proven not to touch any command's flags, defaults, or production logic.**

## Performance

- **Duration:** ~30 min
- **Completed:** 2026-08-09
- **Tasks:** 2
- **Files modified:** 12 (1 created, 11 modified)

## Accomplishments

- Ten entry points — `init`, `setup`, `start` (covering `--unsafe`/`--ephemeral`), `dev`, `unlock`, `lock`, `clients register`, `certs create-client`, `doctor`, `config paths` — each carry a `Use this when:` block naming the situation they answer and a `Use instead:` block naming the alternative and its situation, using fixed literals so the convention is assertable by a test rather than by review
- `rootCmd.Long` gained a compact situation-to-command table (first-time setup → `gaia init`, local dev → `gaia dev`, unattended/container start → `gaia start --passphrase-file`, guided interactive setup → `gaia setup`, diagnosing a broken install → `gaia doctor`)
- `certs create-client` — which previously had no `Long` field at all, only `Short` — now clearly reads as the offline, no-daemon path that issues a certificate without creating a client record, naming `clients register` as the normal path (D-06); its `--admin` flag, behavior, and output are byte-for-byte unchanged
- `apps/gaia/cmd/help_test.go`: `TestEntryPointHelpSignposting` (10 subtests, both literals) and `TestEntryPointFlagsUnchanged` (8 subtests: flag-set snapshot match plus `Hidden`/`Deprecated` assertions) — the mechanical enforcement that this pass changed only text
- `apps/gaia/daemon/daemon_test.go`: `TestUnsafeModeStartMatrix` consolidates the four-row safe/unsafe database start boundary into one named, table-driven test (`safe_db_safe_start`, `safe_db_unsafe_start`, `unsafe_db_safe_start`, `unsafe_db_unsafe_start`), asserting the exact refusal message on the two refusing rows and no error on the two permitting rows — both directions covered, so a regression that loosened OR tightened the gate would be caught
- The two single-case tests this table supersedes (`TestStart_SafeDB_RefusesUnsafeFlag`, `TestStart_UnsafeDB_RefusesSafeStart`) are deleted, not left to drift alongside the new table; `TestEphemeral_SkipsConsistencyCheck` (the documented exception to the matrix) is unchanged and still passes
- No production code touched: `checkUnsafeModeConsistency`, `daemon_lifecycle.go`, `daemon.go`, and `daemon_crypto.go` have zero diff for this plan — confirmed by `git diff --stat`
- Full suite (`make test`, `go vet ./...`, `go build ./...`) is green

## Task Commits

Each task was committed atomically:

1. **Task 1: Entry-point signposting — text only, zero behavior change** - `482574d` (feat)
2. **Task 2: One named table-driven test for all four safe/unsafe start rows** - `2523d65` (test)

## Files Created/Modified

- `apps/gaia/cmd/root.go` - `rootCmd.Long` gains the situation-to-command table and its own `Use this when:` / `Use instead:` framing
- `apps/gaia/cmd/daemon.go` - `startCmd.Long` gains the convention plus `--unsafe`/`--ephemeral` explanation
- `apps/gaia/cmd/init.go` - `initCmd.Long` gains the convention
- `apps/gaia/cmd/setup.go` - `setupCmd.Long` gains the convention, states plainly it is not the unattended-agent path
- `apps/gaia/cmd/certs.go` - `createClientCmd` gains a full `Long` field (previously had none) with the convention
- `apps/gaia/cmd/dev.go` - `devCmd.Long` gains the convention
- `apps/gaia/cmd/state.go` - `unlockCmd.Long` and `lockCmd.Long` both gain the convention
- `apps/gaia/cmd/clients.go` - `registerClientCmd.Long` gains the convention (outside stated file scope — see Deviations)
- `apps/gaia/cmd/doctor.go` - `doctorCmd.Long` gains the convention (outside stated file scope — see Deviations)
- `apps/gaia/cmd/config_paths.go` - `configPathsCmd.Long` gains the convention (outside stated file scope — see Deviations)
- `apps/gaia/cmd/help_test.go` (created) - `TestEntryPointHelpSignposting`, `TestEntryPointFlagsUnchanged`, `entryPointFlagSnapshot`
- `apps/gaia/daemon/daemon_test.go` - `TestUnsafeModeStartMatrix` added; `TestStart_SafeDB_RefusesUnsafeFlag` and `TestStart_UnsafeDB_RefusesSafeStart` removed

## Decisions Made

See `key-decisions` in frontmatter: the file-scope extension to `clients.go`/`doctor.go`/`config_paths.go`, and the deliberate avoidance of the two old test function names inside the new test's comment (their own acceptance criteria grep for a zero count of those literal strings).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - file scope omission] Signposting applied to `clients register`, `doctor`, and `config paths` despite being outside Task 1's stated `<files>` list**

- **Found during:** Task 1, assembling the 10-entry-point table for `TestEntryPointHelpSignposting`.
- **Issue:** Task 1's `<files>` list is `root.go, daemon.go, init.go, setup.go, certs.go, dev.go, state.go, help_test.go` — it does not include `clients.go`, `doctor.go`, or `config_paths.go`. The action text, however, explicitly lists `clients register`, `doctor`, and `config paths` among the 10 commands the convention must apply to, and the acceptance criterion "`TestEntryPointHelpSignposting` ... reports at least 10 subtests" cannot be satisfied without editing those three files.
- **Fix:** Added the same `Use this when:` / `Use instead:` blocks to `registerClientCmd.Long`, `doctorCmd.Long`, and `configPathsCmd.Long`, touching only those `Long` string literals — no `RunE`, flag, or behavior changed in any of the three files.
- **Files modified:** `apps/gaia/cmd/clients.go`, `apps/gaia/cmd/doctor.go`, `apps/gaia/cmd/config_paths.go`.
- **Verification:** `TestEntryPointHelpSignposting` passes all 10 subtests; `TestEntryPointFlagsUnchanged` confirms `registerClientCmd`/`doctorCmd`/`configPathsCmd`'s flag sets are unchanged and none is `Hidden`/`Deprecated`.
- **Committed in:** `482574d` (Task 1 commit).

---

**Total deviations:** 1 auto-fixed (Rule 3, file-scope omission — same pattern as plan 01-05's deviations 2/3).
**Impact on plan:** Necessary to satisfy the plan's own 10-command acceptance criterion; no scope creep — only `Short`/`Long` string literals were touched in the three additional files.

## Issues Encountered

- **Worktree `GOWORK` isolation** (same as plans 01, 02, 03, 04, 05): `go env GOWORK` resolves to the main checkout's `go.work`, which does not resolve against this worktree's own `go.mod`. Every `go build`/`go test`/`go vet`/`make test` invocation in this session used `GOWORK=off`. Pre-existing environment quirk, not a code change.
- Table alignment in `rootCmd.Long`'s situation-to-command table drifts slightly in a raw terminal due to the em-dash's rendered width in the header separator row — cosmetic only; does not affect `TestEntryPointHelpSignposting`'s literal-presence assertion or the content's readability.

## Known Stubs

None.

## Threat Flags

None. This plan's own `<threat_model>` register (T-06-01 through T-06-06, T-06-SC) covers every surface touched: `TestUnsafeModeStartMatrix` mitigates T-06-01/T-06-02 directly, the signposting content mitigates T-06-03, `TestEntryPointFlagsUnchanged` mitigates T-06-04, and no help text introduces a credential or a real path (T-06-05).

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- ONBRD-06 and ONBRD-07 are both satisfied; this closes Phase 1.
- Phase 2's REF-01 CLI reference generator can read this Cobra tree's `Long` fields directly — the signposting convention (`Use this when:` / `Use instead:` fixed literals) is now stable and locked by `TestEntryPointHelpSignposting`, so REF-01 will not need to re-derive guidance text from a moving target.
- Phase 3's quickstart docs can rely on the entry-point guidance recorded here (which command for which situation) without re-deriving it from the diff.
- The end-of-phase human-check from this plan's `<verify>` block (reading `--help` cold across the five documented situations) remains outstanding per `workflow.human_verify_mode: end-of-phase` — flagged as coverage item D11's `human_judgment: true` above, consistent with plans 01 and 05's same deferral pattern.
- No blockers for downstream phases.

---
*Phase: 01-unattended-onboarding-path*
*Completed: 2026-08-09*

## Self-Check: PASSED

All claimed files verified present on disk (`apps/gaia/cmd/help_test.go`, `apps/gaia/cmd/root.go`, `apps/gaia/cmd/daemon.go`, `apps/gaia/cmd/init.go`, `apps/gaia/cmd/setup.go`, `apps/gaia/cmd/certs.go`, `apps/gaia/cmd/dev.go`, `apps/gaia/cmd/state.go`, `apps/gaia/cmd/clients.go`, `apps/gaia/cmd/doctor.go`, `apps/gaia/cmd/config_paths.go`, `apps/gaia/daemon/daemon_test.go`, this SUMMARY.md). Both task commits (`482574d`, `2523d65`) verified present in `git log`.
