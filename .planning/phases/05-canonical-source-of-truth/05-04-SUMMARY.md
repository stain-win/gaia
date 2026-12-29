---
phase: 05-canonical-source-of-truth
plan: 04
subsystem: testing
tags: [guide-runner, docker-compose, signals, client-proof, rust]

requires: []
provides:
  - An interrupted guide run removes its sandbox (keys, passphrase file) before the process ends
  - A --local-libs run fails unless its Compose service ran an image built after the client was swapped
  - cargo fmt --check passes in examples/rust-actix
affects: [guide runner, adding guide specs with a client key]

actuals:
  tokens: 37538
  basis: touched
  tasks: 2
  commits: 7

plan_head_before: 4cb247e9ccb2f77b4380531b6c61b4e0c93f2a10
plan_head_after: 6ff7008abd71617b0a22df56c8ee67f5975c5728

tech-stack:
  added: []
  patterns:
    - "One clean-up promise, returned to every caller; signal handlers stay until it resolves"
    - "Image proof by id: the set of images at the swap against the image the container ran, never creation times"

key-files:
  created:
    - apps/docs/test/guide-cleanup.test.mjs
  modified:
    - apps/docs/scripts/run-guide.mjs
    - apps/docs/scripts/lib/client-swap.mjs
    - apps/docs/test/client-swap.test.mjs
    - examples/rust-actix/src/startup.rs

key-decisions:
  - "The client proof does not compare image creation times: a build from the cache keeps the time of its first build, so the planned rule refused correct runs"
  - "The image a service ran must be absent from the images read at the swap and must carry this run's Compose project label"
  - "The Compose service of a client project is the one named after its folder; --local-libs fails when no container of it exists"

patterns-established:
  - "A guide page with a client key names its Compose service after client.dir's last part and leaves its container in place at the end"

requirements-completed: [DOCS-09]

coverage:
  - id: D1
    description: "An interrupted guide run removes its sandbox before the process ends, runs the teardown once and exits 130 or 143"
    requirement: DOCS-09
    verification:
      - kind: integration
        ref: "node --test apps/docs/test/guide-cleanup.test.mjs"
        status: pass
    human_judgment: false
  - id: D2
    description: "A --local-libs run is refused when its service ran an image that was there before the swap"
    requirement: DOCS-09
    verification:
      - kind: unit
        ref: "node --test apps/docs/test/client-swap.test.mjs"
        status: pass
      - kind: e2e
        ref: "run-guide.mjs on a throwaway page, stale and rebuilt variants, real Docker"
        status: pass
      - kind: e2e
        ref: "run-guide.mjs --local-libs for all 7 local specs of the Go, Rust and Next.js clients"
        status: pass
    human_judgment: false
  - id: D3
    description: "cargo fmt --check passes in examples/rust-actix"
    requirement: DOCS-09
    verification:
      - kind: other
        ref: "cargo fmt --check && cargo test --locked (18 passed)"
        status: pass
    human_judgment: false

duration: 25min
completed: 2026-12-29
status: complete
---

# Phase 05 Plan 04: Guide Runner Cleanup and Client Proof Summary

**An interrupted guide run now removes its keys and passphrase file, and a `--local-libs` run fails if its Compose service ran an image from before the client swap.**

## Performance

- **Duration:** 25 min
- **Started:** 2026-12-29T01:25:26Z
- **Completed:** 2026-12-29T01:50:36Z
- **Tasks:** 2
- **Files:** 5 created or modified, 2 todo files removed

## Accomplishments

- Cleanup is one promise that every exit path waits for. Signal handlers stay registered until it resolves, and nothing new is started after a signal (D-23).
- The runner reads the service's images at the swap and the image its container ran at the end (D-25).
- `examples/rust-actix` is formatted; only `src/startup.rs` changed and no skill or guide listing changed (D-24).

## Task Commits

1. **Task 1: Clean up fully when a guide run is interrupted**
   - `d774ee4` (test, RED)
   - `d32e72e` (fix, GREEN, includes the formatting and the todo removal)
   - `98eaec5` (fix, one more signal check found in review)
   - `6ff7008` (test, another run's sandbox and process survive an interrupt)
2. **Task 2: Refuse a client proof for an image that was not rebuilt after the swap**
   - `0f27b47` (test, RED)
   - `f028be1` (fix, GREEN, includes the todo removal)

## TDD Evidence

**Task 1 RED.** Against the old `cleanup`, `node --test --test-reporter=tap apps/docs/test/guide-cleanup.test.mjs` failed 6 of 6 tests on their assertions. The target test (SIGINT during a block) failed with "the sandbox is still there". The `--keep` case exited 1 instead of 130. `check tdd-red-evidence` returned `RED_EVIDENCE_OK`. After the fix: 6 of 6 pass.

**Task 2 RED.** Against the old runner, `client-swap.test.mjs` had 34 passing and 5 failing. The target test (a page that writes and starts its project in one block) failed with `ok: true`, "the service ran the published client". `check tdd-red-evidence` returned `RED_EVIDENCE_OK`. After the fix: 39 of 39 pass.

`6ff7008` came after the fix and passes on it. It tests the plan's prohibition: cleaning up removes only what the run created. `fec6751` is the first commit of this summary. No refactor commits.

## Can a cached build give an old creation time after a swap?

**Yes.** A swap changes the build context compared with the same run before it, but not compared with an earlier `--local-libs` run on the same machine. Engine: Docker 29.10.2 (Docker Desktop), containerd image store, buildx 0.39.0, Compose 5.8.1.

- Two Compose projects with identical content, built about 20 s apart: the second image got a new id and the first build's `Created` (2026-12-29T01:28:49.585Z).
- Images left by earlier guide runs: nine `go-service` images of different runs share `Created` 2026-12-27T21:09:15Z, tagged up to 16 hours later.
- This plan's correct runs: the images that `go-service` and `my-service` ran have `Created` 2026-12-28T17:27:19Z, and `app` has 2026-12-27T21:31:37Z. All are older than the run, so a "created before the swap" rule would have refused all three.

Also seen: on this image store a rebuild of unchanged content still gives a new id. The classic image store and CI's engine were not tested.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] The planned creation-time condition was not implemented**
- **Found during:** Task 2
- **Issue:** The action says to refuse an image created before the swap. That refuses correct runs on a machine with a warm cache, which the task's `fails_when` counts as a failure.
- **Fix:** No clock comparison. The ran image must not be among the images read at the swap (built for the service, or run by its containers). It must also carry this run's Compose project label, which covers an image built some other way. Containers that run different images are refused too.
- **Verification:** unit tests, the throwaway page with real Docker, and 7 local guide runs.
- **Committed in:** `f028be1`

**2. [Rule 2 - Missing Critical] Nothing new starts after a signal**
- **Found during:** Task 1
- **Issue:** The clean-up runs teardowns before it stops process groups, so the main path could start the next block, or a swap or a file copy, during the clean-up.
- **Fix:** The run checks for a signal before each of these.
- **Committed in:** `d32e72e`, `98eaec5`

---

**Total deviations:** 2 (1 bug in the planned check, 1 missing safeguard). No files outside the plan's list.

## Verification Results

| Check | Result |
|---|---|
| Task 1 `<verify>` (`npm ci`, cleanup test, `cargo fmt --check`, `cargo test --locked`, listing tests) | exit 0 |
| Task 2 `<verify>` (swap test, both binaries, `integration-go` published and `--local-libs`) | exit 0 |
| `npm --prefix apps/docs test` after Task 2 | 629 of 629 pass |
| `--local-libs`: `deployment-docker-compose`, `skill-go`, `integration-rust-actix`, `skill-rust-actix`, `integration-nextjs`, `skill-nextjs` | all PASS |
| Throwaway page, service only restarted after the swap | refused: "from an image built before the swap" |
| Throwaway page, service rebuilt after the swap | PASS |
| Real Compose run, SIGINT while a block ran `docker compose up` | exit 130, sandbox gone, no container or network left |

Not run: the published variants of the specs other than `integration-go` (their verdict logic did not change), and anything in CI.

## Issues Encountered

None.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

Two things outside this plan's file list, left for the orchestrator:

- `apps/docs/README.md`, "**The proof.**" paragraph, does not yet mention the image check or that the Compose service must be named after the client folder. Plans 05-19, 05-20, 05-21 and 05-25 edit that file.
- `.planning/phases/04-language-reference-integrations/deferred-items.md` still lists the sandbox leak as `status: open`, although this plan fixes it.

The guide runs left their tagged `gaia-guide-*` images on this machine, as the runner always does. No containers, volumes, networks or sandboxes of these runs remain.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED
