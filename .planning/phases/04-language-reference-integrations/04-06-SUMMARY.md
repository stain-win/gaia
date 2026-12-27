---
phase: 04-language-reference-integrations
plan: 06
subsystem: testing
tags: [protobuf, ci, drift-gate, grpc, client-waiver, docker]

requires:
  - phase: 04-language-reference-integrations (plan 04)
    provides: "--local-libs, apps/docs/data/client-waiver.yaml, the guides matrix and ci-workflow.test.mjs"
provides:
  - "make proto-generate and make proto-check-drift (scripts/check-proto-drift.sh)"
  - "CI job proto-drift with pinned protoc, Go plugins and locked crates"
  - "make rehearse-client-break (scripts/rehearse-client-break.sh), a manual proof that a wire break is caught and that a waiver covers it"
affects: [04-05, 04-09, 04-13, release]

actuals:
  tokens: 52054
  basis: touched
  tasks: 2
  commits: 4
plan_head_before: 009acf54c89a097bb59b51a23f7ab0cac6576ed6
plan_head_after: 7aa3d45050a758546fcf0075f74d9f61e79de1bb

tech-stack:
  added: []
  patterns:
    - "Drift gate: regenerate in place, compare with the index, ignore only the version lines of generated Go headers"
    - "Rehearsal: work in a clone, own image tag, remove only what carries the run's Compose project name"

key-files:
  created:
    - scripts/check-proto-drift.sh
    - scripts/rehearse-client-break.sh
    - apps/docs/test/proto-drift.test.mjs
    - .planning/phases/04-language-reference-integrations/deferred-items.md
  modified:
    - Makefile
    - .github/workflows/ci.yml
    - apps/docs/test/ci-workflow.test.mjs
    - libs/rust/src/proto.rs

key-decisions:
  - "The gate compares filtered copies of the index and the working file, not `git diff -I`"
  - "The CI job runs `cargo fetch --locked` before the gate, so the Rust generator is built from the committed lock file (T-04-SC)"
  - "The rehearsal learns each run's Compose project name from a line added to the clone's teardown, and removes only what carries it"

requirements-completed: [INTEG-07]

coverage:
  - id: D1
    description: "Drift gate: make proto-generate and make proto-check-drift"
    requirement: "INTEG-07"
    verification:
      - kind: integration
        ref: "apps/docs/test/proto-drift.test.mjs (real script on temporary git repositories)"
        status: pass
      - kind: manual_procedural
        ref: "Secret.value renumbered in proto/gaia-client.proto; make proto-check-drift failed naming the Go, Rust and JS files; reverted, clean again"
        status: pass
    human_judgment: false
  - id: D2
    description: "CI job proto-drift"
    requirement: "INTEG-07"
    verification:
      - kind: unit
        ref: "apps/docs/test/ci-workflow.test.mjs#the proto drift job regenerates with pinned tools and nothing can skip it"
        status: pass
    human_judgment: true
    rationale: "The job has not run on GitHub. The gate and its tests ran on macOS only, so the first CI run is what proves the Linux install steps"
  - id: D3
    description: "Rust bindings regenerated from the current .proto (comment lines only)"
    verification:
      - kind: integration
        ref: "cargo test in libs/rust; diff with comment lines removed is empty"
        status: pass
    human_judgment: false
  - id: D4
    description: "Wire break rehearsal with the four expected outcomes"
    requirement: "INTEG-07"
    verification:
      - kind: e2e
        ref: "make rehearse-client-break"
        status: pass
      - kind: manual_procedural
        ref: "full run with a placeholder image behind gaia-hero:local; an interrupted run (INT to the process group)"
        status: pass
    human_judgment: false

duration: 22min
completed: 2026-12-27
status: complete
---

# Phase 4 Plan 06: Proto drift gate and wire break rehearsal Summary

**CI now fails when a generated client file does not match its `.proto`, and a deliberate renumbering of `Secret.value` fails the Go guide runs unless a Go waiver is in place.**

## Performance

- **Duration:** about 22 min
- **Started:** 2026-12-27T21:55:04Z
- **Completed:** 2026-12-27T22:17Z
- **Tasks:** 2
- **Files modified:** 8, plus deferred-items.md

## Accomplishments

- `make proto-generate` rebuilds everything that comes from a `.proto`; `make proto-check-drift` fails on any difference from the index and names each file.
- The `proto-drift` job runs that gate on every push and pull request CI handles, with protoc 29.3 checked against a SHA-256.
- The committed Rust bindings were regenerated once; only comment lines changed.
- `make rehearse-client-break` shows the four outcomes D-24 and D-29 promise.

## Rehearsal result (commit cf7d9bb, the final script)

```
rehearsal: case 1 OK      as committed, no waiver: fails in the hero page, "production/database_url is empty" (exit 1: FAIL integration-go: content/deployment/docker-compose.md:407: expected output line not found: sample-app: read production/database_url over mTLS (35 characters))
rehearsal: case 2 OK      against libs/, no waiver: fails in the hero page, still on the published client (exit 1: FAIL integration-go: content/deployment/docker-compose.md:407: expected output line not found: sample-app: read production/database_url over mTLS (35 characters))
rehearsal: case 3 OK      as committed, Go waiver: passes, waived (exit 0: PASS integration-go)
rehearsal: case 4 OK      against libs/, Go waiver: passes, the waiver unused (exit 0: PASS integration-go)
```

In cases 1 and 2 the failing block's output holds `sample-app: production/database_url is empty`. After the runs, Docker's image and container lists matched the ones taken before the first run.

**`gaia-hero:local`.** For the plan's trial, a placeholder image (an empty import) was put behind the tag, the whole rehearsal ran, the id was unchanged, and the tag was given back its image (`sha256:f120d5cb…`). This was done after 04-07 had finished. 04-07 removed and rebuilt the tag at about 22:05Z to 22:06Z; the first rehearsal started at 22:08:08Z, so no check here overlaps that window.

## Task Commits

1. **Task 1** - `0195c6d` (chore: Rust bindings), `ad741ec` (test: failing tests), `cf7d9bb` (feat: gate, make targets, CI job)
2. **Task 2** - `7aa3d45` (feat: rehearsal script and target)

## RED evidence (Task 1)

`node --test --test-reporter=tap test/proto-drift.test.mjs`: 21 of 21 failed; the classifier returned `RED_EVIDENCE_OK` for "one field number is drift, and every file that differs is named". Semantic assessment: the target ran and failed on its exit status assertion (127 instead of 1) because the gate did not exist; no setup, import or fixture fault. The two new `proto-drift` tests in `ci-workflow.test.mjs` failed because the job was missing.

## Release note

The Rust regeneration touches `libs/`, so **the next release will publish the client libraries again**.

## Decisions Made

- Filtered copies instead of `git diff -I`: the header lines are dropped only above the first blank line of a `.go` file, so the result does not depend on how git groups hunks.
- `make proto-check-drift` ends with make's own status 2 on drift; the script underneath exits 1 for drift and 2 for a wrong tool or a failed generator.
- The protoc SHA-256 (`3e866620…0021a`) was computed from a `gh release download` of the v29.3 Linux archive. GitHub publishes no digest for that release, so there was nothing to cross-check it against.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing critical] Locked crates in the drift job (T-04-SC)**
- **Found during:** Task 1
- **Issue:** `scripts/regenerate-rust-proto.sh` builds without `--locked`, so the threat register's "crates come from the committed lock file" was not enforced.
- **Fix:** the job runs `cargo fetch --locked` before the gate, and `ci-workflow.test.mjs` requires it.
- **Committed in:** `cf7d9bb`

**2. [Rule 2 - Missing critical] Removing what the rehearsal's runs leave behind**
- **Found during:** Task 2
- **Issue:** `docker compose down -v` keeps built images, so each guide run leaves `gaia-guide-*` images, and other runs on the machine use the same prefix.
- **Fix:** a line in the clone's teardown records each run's project name; only what carries it is removed.
- **Committed in:** `7aa3d45`

**3. [Rule 1 - Bug] An interrupted rehearsal left a guide sandbox behind**
- **Found during:** Task 2, the interrupt check
- **Issue:** the runner exits before deleting its sandbox when a signal arrives during a block.
- **Fix:** the script gives the runner a `TMPDIR` inside its own work folder. The runner itself is unchanged and the cause is in `deferred-items.md`.
- **Committed in:** `7aa3d45`

**Total deviations:** 3 auto-fixed (2 missing critical, 1 bug).
**Impact on plan:** no scope change.

## Issues Encountered

None open beyond the deferred runner item.

## Known Stubs

None.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- A later change to a `.proto` needs `make proto-generate` and the result committed. CLAUDE.md still names only the three older `protoc` targets.
- INTEG-07 is also declared by 04-04, 04-05, 04-09 and 04-13. `requirements.ready-ids` reports it blocked, so REQUIREMENTS.md was not touched.
- Watch the first GitHub run of `proto-drift`.

---
*Phase: 04-language-reference-integrations*
*Completed: 2026-12-27*

## Self-Check: PASSED
