---
phase: 03-hero-deployment-core-value-proof
plan: 03
subsystem: cli
tags: [cobra, error-hints, gaia-init, ast-scan, tdd, go]

requires:
  - phase: 02-reference-docs
    provides: generated CLI reference under apps/docs/content/reference/cli (must not move)
provides:
  - TestHintsResolve, an AST scan that fails on any `gaia ...` command string in package cmd that is not in the Cobra tree
  - Error hints, setup wizard text and init next steps that name only commands that exist
  - gaia init summary that reports reused certificates truthfully (certsState)
affects: [03-hero-deployment-core-value-proof plans that rely on CLI hints, docs-site CLI reference]

actuals:
  tokens: 6630
  tasks: 2
  commits: 4

plan_head_before: 7766db9ebd723d64f262e044650dcf4d7bbf9ec7
plan_head_after: 0809bffe38377e7f31bdc3afd93ec139078d4026

tech-stack:
  added: []
  patterns:
    - "AST scan of string literals resolved against the live Cobra tree (hints_test.go), with a phrase-keyed allowlist"
    - "Pure summary helpers (certsSummaryLines, initNextSteps) return plain lines; the printer applies styles"

key-files:
  created:
    - apps/gaia/cmd/hints_test.go
    - apps/gaia/cmd/init_summary_test.go
  modified:
    - apps/gaia/cmd/errors.go
    - apps/gaia/cmd/setup.go
    - apps/gaia/cmd/init.go
    - apps/gaia/cmd/init_test.go

key-decisions:
  - "Allowlist is keyed by the extracted phrase (`gaia <words>`), not the whole literal, so an entry cannot hide a real stale command elsewhere in the same literal"
  - "gaia clients list and gaia secrets list hints replaced with `gaia policy list` and the bare-`gaia` TUI, because those subcommands do not exist"
  - "handleCertificateSetup now returns certsState instead of bool"

patterns-established:
  - "New CLI hint text is checked by TestHintsResolve automatically; no per-string test needed"

requirements-completed: [INTEG-01]

coverage:
  - id: D1
    description: "TestHintsResolve fails naming file, line and string for any gaia command in package cmd that does not resolve"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/hints_test.go#TestHintsResolve"
        status: pass
    human_judgment: false
  - id: D2
    description: "Daemon-not-running and daemon-locked hints tell the reader to run gaia start / gaia unlock / gaia status"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/hints_test.go#TestHintsResolve"
        status: pass
    human_judgment: false
  - id: D3
    description: "gaia init next steps name gaia start, gaia clients register -o --policy, and gaia secrets import"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestInitNextSteps"
        status: pass
    human_judgment: false
  - id: D4
    description: "gaia init summary says certificates were reused and where, instead of Not generated"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestCertsSummaryLines"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/init_test.go#TestHandleCertificateSetup_NonInteractiveGuard"
        status: pass
    human_judgment: false

duration: 25min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 03: CLI Hints and Init Summary Summary

**Every `gaia ...` command the CLI prints now resolves in the Cobra tree, enforced by an AST-scanning `TestHintsResolve`, and `gaia init` reports reused certificates instead of "Not generated".**

## Performance

- **Duration:** about 25 min
- **Completed:** 2026-12-18
- **Tasks:** 2 (both TDD)
- **Files modified:** 6 (2 created, 4 modified)

## Accomplishments

- `TestHintsResolve` parses the non-test `.go` files of package `cmd`, extracts each `gaia <word>...` occurrence from every string literal, and resolves it with `rootCmd.Find`. It also rejects a leftover word when the found command has subcommands, because Cobra's `legacyArgs` accepts unknown subcommands of non-root commands. The pure helper `extractGaiaCommands` and the resolver are pinned by `TestExtractGaiaCommands` and `TestResolveGaiaCommand_FixtureReportsBadCommand`.
- Error hints now say `gaia start`, `gaia status`, `gaia unlock`. The setup wizard says `gaia start` and `gaia start --passphrase-file <file> &` for background use (no inline passphrase, T-03-07).
- `gaia init` tracks a `certsState` (generated, reused, none). The summary renders through `certsSummaryLines` and `initNextSteps`, so reuse prints `Reused existing certificates in <dir>`, and next steps name `gaia clients register my-app -o ./my-app-creds --policy policy.json` and `gaia secrets import secrets.json`.
- The generated CLI reference is unchanged against phase base `c6d9f18` (`make docs-generate` then `git diff --exit-code` is clean). No Cobra `Use`, `Short` or `Long` text was touched.

## TDD Gate Compliance

**Task 1 RED:** `3ed1755`. `TestHintsResolve` failed at HEAD on the stale strings. Classifier `gsd_run check tdd-red-evidence`: `RED_EVIDENCE_OK` (`target_test_failed`, 16 tests, 1 failing: `TestHintsResolve`). Semantic assessment: the test compiled and ran; it failed on the planned assertion, reporting 17 unresolvable commands (`gaia daemon start|status|unlock`, `gaia clients list`, `gaia secrets list`, `gaia secrets add`, plus three prose phrases). No build, load or fixture fault.

**Task 1 GREEN:** `b713e39`. Strings fixed, three prose phrases allowlisted with reasons.

**Task 2 RED:** `d99c292`. `TestCertsSummaryLines` and `TestInitNextSteps` failed against compiling stubs that return nil. Classifier: `RED_EVIDENCE_OK`. Semantic assessment: the target ran all three subtests and failed on "returned no lines", the planned assertion against the stub.

**Task 2 GREEN:** `0809bff`. Helpers implemented, `handleCertificateSetup` returns `certsState`. No REFACTOR commit was needed.

## Task Commits

1. Task 1 RED: `3ed1755` (test) - failing TestHintsResolve
2. Task 1 GREEN: `b713e39` (fix) - replace stale command hints
3. Task 2 RED: `d99c292` (test) - failing summary and next-steps tests
4. Task 2 GREEN: `0809bff` (feat) - init summary reports reused certificates

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Task 1 also touched init.go (one line)**
- **Found during:** Task 1 GREEN
- **Issue:** Task 1's verify runs `TestHintsResolve` and requires it to pass, but `init.go` carried `gaia secrets add`, which Task 2 owns. The test could not go green without it.
- **Fix:** Replaced that one next-step line with `gaia secrets import secrets.json` in Task 1; Task 2 then restructured the block.
- **Files modified:** apps/gaia/cmd/init.go
- **Commit:** b713e39

**2. [Rule 1 - Bug] More stale hints than the plan listed**
- **Found during:** Task 1 RED
- **Issue:** `gaia clients list` (errors.go lines 244, 269) and `gaia secrets list` (line 262) also do not exist; the plan named only the `gaia daemon` strings and `secrets add`.
- **Fix:** Replaced with `gaia policy list` ("Check which clients have a policy") and "Browse secrets in the TUI: gaia". No list subcommand was added (that would be a product change).
- **Files modified:** apps/gaia/cmd/errors.go
- **Commit:** b713e39

**3. [Rule 3 - Blocking] init_test.go updated for the new return type**
- **Found during:** Task 2 GREEN
- **Issue:** `handleCertificateSetup` now returns `certsState`; an existing subtest did `if generated {`, which no longer compiles. `init_test.go` is not in the plan's `files_modified`.
- **Fix:** The subtest now asserts `state == certsStateReused`, which is a stronger check.
- **Files modified:** apps/gaia/cmd/init_test.go
- **Commit:** 0809bff

**4. Allowlist keyed by phrase, not literal**
- The plan describes "literal -> reason". The map is keyed by the extracted `gaia <words>` phrase so an entry cannot mask a genuinely stale command in the same literal. It started empty in the RED commit and gained three prose entries in GREEN (`gaia subcommand fits your situation` in root Long, `gaia binary` and `gaia binary not found in` in version_check.go), each with a one-line reason. Root `Long` could not be reworded (prohibition).

## Issues Encountered

- The worktree lives under the main checkout, which has a `go.work`; `go test ./cmd/...` failed with "directory prefix cmd does not contain modules listed in go.work". All Go commands were run with `GOWORK=off`. Not a code issue.

## Deferred Issues

- `gofmt -l` flags `apps/gaia/cmd/certs.go` and `apps/gaia/cmd/policy_test.go`. Pre-existing and out of scope; not touched.
- With `--skip-certs`, `gaia init` still reports certificates as "Not generated" even if certificates already exist in the directory (the step is skipped without inspecting the directory). Not part of this plan.

## Known Stubs

None.

## Threat Flags

None. T-03-07 mitigated: hints name only resolvable commands, and the background-start hint uses `--passphrase-file`.

## Verification

- `go test ./cmd -run 'TestHintsResolve|TestExtractGaiaCommands|TestCertsSummaryLines|TestInitNextSteps'` pass
- `go test ./e2e -run TestUAT04to07_UnattendedChain` pass
- `go test ./...` in apps/gaia: all packages ok (run with `GOWORK=off`)
- `make docs-generate` then `git diff --exit-code c6d9f18 -- apps/docs/content/reference/cli`: clean
- Acceptance greps: `gaia daemon` in errors.go = 0, in setup.go = 0, `secrets add` in init.go = 0, `func TestHintsResolve` = 1, `func certsSummaryLines` = 1

## Self-Check: PASSED

- FOUND: apps/gaia/cmd/hints_test.go
- FOUND: apps/gaia/cmd/init_summary_test.go
- FOUND commits: 3ed1755, b713e39, d99c292, 0809bff
