---
phase: 04-language-reference-integrations
plan: 04
subsystem: testing
tags: [ci, guide-runner, go, docker, client-libraries, waiver]

requires:
  - phase: 04-language-reference-integrations
    provides: "Plan 01: examples/go-service, lib/example-files.mjs, the integration-go spec; Plan 02: the rewritten hero stack"
provides:
  - "spec key client { lang, dir }, runner options --local-libs and --matrix --json"
  - "scripts/lib/client-swap.mjs: per-language swap and proof recipes (go; rust and js follow)"
  - "scripts/lib/client-waiver.mjs and data/client-waiver.yaml (committed empty)"
  - "CI guides matrix over spec and client"
affects: [04-05, 04-06, 04-08, 04-09, 04-11]

actuals:
  tokens: 87746
  basis: touched
  tasks: 3
  commits: 7
plan_head_before: 30665f4312c22d3cd74ce7158b44d910c2b24d4c
plan_head_after: f36eb97f1a76f64bd20c50f482e3c888c32ca161

tech-stack:
  added: []
  patterns:
    - "A reference page that starts a service prints that service's log when the start fails"
    - "Every client swap is proven from the image's build stage; a new language adds a RECIPES entry and its name in CLIENT_LANGS"

key-files:
  created:
    - apps/docs/scripts/lib/client-swap.mjs
    - apps/docs/scripts/lib/client-waiver.mjs
    - apps/docs/data/client-waiver.yaml
    - apps/docs/test/client-swap.test.mjs
    - apps/docs/test/client-waiver.test.mjs
    - apps/docs/test/ci-workflow.test.mjs
  modified:
    - apps/docs/scripts/run-guide.mjs
    - apps/docs/scripts/lib/extract-commands.mjs
    - apps/docs/scripts/lib/example-files.mjs
    - apps/docs/data/guides/integration-go.yaml
    - apps/docs/data/guides/deployment-docker-compose.yaml
    - apps/docs/content/integrations/go.md
    - apps/docs/test/content-gate.test.mjs
    - apps/docs/README.md
    - .github/workflows/ci.yml

key-decisions:
  - "The hero switch under a waiver applies to both kinds of run; the verdict applies only to the run with the published client"
  - "Only a failure in a block of the tested page can be waived: a failed swap, proof or prerequisite never is"
  - "The recipes run go with the runner's environment and GOWORK=off, so the module cache never lands in the sandbox"
  - "A client key is allowed only in an env: dir spec"

requirements-completed: [INTEG-07]

coverage:
  - id: D1
    description: "--local-libs runs a Go reference with this repository's libs/go, and both kinds of run prove which client was built"
    requirement: INTEG-07
    verification:
      - kind: e2e
        ref: "run-guide.mjs integration-go and deployment-docker-compose, each with and without --local-libs (4 PASS)"
        status: pass
      - kind: unit
        ref: "apps/docs/test/client-swap.test.mjs"
        status: pass
    human_judgment: false
  - id: D2
    description: "A version-keyed waiver inverts only the run with the published client, and switches a prerequisite of its language (D-29)"
    requirement: INTEG-07
    verification:
      - kind: unit
        ref: "apps/docs/test/client-waiver.test.mjs"
        status: pass
      - kind: e2e
        ref: "rehearsal outside the repository: integration-go with a temporary go waiver and an empty secret value (PASS, waived)"
        status: pass
    human_judgment: false
  - id: D3
    description: "CI runs every reference with both clients, with no filter, condition or continue-on-error that could skip one"
    requirement: INTEG-07
    verification:
      - kind: unit
        ref: "apps/docs/test/ci-workflow.test.mjs"
        status: pass
    human_judgment: true
    rationale: "The workflow has not run on GitHub. The first CI run must show both jobs for each spec with a client."
  - id: D4
    description: "The Go guide prints the service's log when the service does not start"
    verification:
      - kind: e2e
        ref: "the same rehearsal: refused without the line (message absent), waived with it"
        status: pass
    human_judgment: false
  - id: D5
    description: "The content gate test no longer plants a page in content/, which made parallel tests fail at random"
    verification:
      - kind: unit
        ref: "node --test apps/docs/test/*.test.mjs, 25 runs, 0 failures"
        status: pass
    human_judgment: false

duration: 22min
completed: 2026-12-27
status: complete
---

# Phase 4 Plan 04: Client swap, waiver and CI matrix Summary

**Each Go reference now runs with the published client and with `libs/go`, proves from the image which one it built, and only a version-keyed waiver lets an intentional break through.**

## Performance

- **Duration:** about 22 min
- **Started:** 2026-12-27T21:22:48Z
- **Completed:** 2026-12-27T21:44:29Z
- **Tasks:** 3
- **Files modified:** 15

## Accomplishments

- `--local-libs` swaps only the Gaia client, once the client project is complete, and the run fails unless the build stage holds the expected client.
- `client-waiver.yaml` (committed as `waivers: []`) with a strict verdict and the D-29 hero switch.
- The `guides` job takes its matrix from `--matrix --json`: 9 runs today, 2 of them `(local libs)`. Published job names are unchanged.
- The Go guide prints the service's log on a failed start.
- A latent race in the docs tests is fixed.

## Task Commits

1. **Task 1: client swap and proof** - `496eb1e` (test), `a5a31e9` (feat)
2. **Task 2: waiver** - `4a86f19` (test), `deaf015` (feat), `a2b3d81` (fix, Go guide)
3. **Task 3: CI matrix** - `66127f4` (fix, test race), `f36eb97` (feat)

## Verification

- `npm --prefix apps/docs test`: 443 tests (368 before this plan), all pass.
- `integration-go` and `deployment-docker-compose` pass with both clients on the final commit. Published proof: `dep github.com/stain-win/gaia/libs/go v0.0.0-20261223150011-ac493a6bf89c h1:...`. Local proof: `... v0.0.0-20261223150011-ac493a6bf89c => ./.libs/go (devel)`.
- `npm --prefix apps/docs run build` passes; `go vet` and `go test` pass in `examples/go-service`.
- `examples/` and `deploy/` are unchanged by the runs.
- **Assumption A3 is settled for Go:** the replacement takes effect inside the Docker build, for both Dockerfiles.
- **D-29 tests tried by hand:** with the switch changed to "always", 5 tests fail; changed to "for any entry", 3 fail. The file was restored.
- **RED evidence:** tasks 1 and 2 were classified `RED_EVIDENCE_OK` before implementation. In each, the target test ran and failed on its assertion (`validateSpec` rejected `client`; the runner rejected `--waivers`), with no load or fixture fault.
- Each guide run took under 60 s with a warm cache, so the 30-minute job limit is unchanged.

## Decisions Made

See `key-decisions`. Small additions beyond the plan: a project that is complete only after the last block fails a swapped run; the proof of a published run also compares the version with the pin; the proof build passes `--load`; `--waivers` is the tests-only option the plan asked for.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] The Go guide hid the cause when the service did not start**
- **Found during:** Task 2
- **Issue:** under `bash -e`, a failed `docker compose up --wait` stopped the block before `docker compose logs`. A reader saw no cause, and a `go` waiver could not match the service's message, so one `go` entry could not cover both Go programs.
- **Fix:** the block prints the service's log and stops when the start fails.
- **Files modified:** apps/docs/content/integrations/go.md (not in the plan's list)
- **Verification:** the waiver rehearsal was refused before the change and passed as waived after it.
- **Committed in:** `a2b3d81`

**2. [Rule 3 - Blocking] Docs tests failed at random once the new test files existed**
- **Found during:** Task 3
- **Issue:** `content-gate.test.mjs` planted `zz-gate-scratch.md` in the real `content/` tree while other test files read it. Without the three new files 0 of 12 full runs failed; with them about 7 of 12.
- **Fix:** the test plants the page in a temporary copy of the app.
- **Files modified:** apps/docs/test/content-gate.test.mjs
- **Verification:** 25 full runs, 0 failures.
- **Committed in:** `66127f4`

**3. [Rule 3 - Blocking] The plan's guide-binary command misnames its output on this Mac**
- **Issue:** with GNU Make 3.81, `make guide-binary GOOS=linux GOARCH=arm64` writes a Linux binary to `bin/guide/gaia-darwin-arm64`.
- **Fix:** used `make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64 && make guide-binary`. The Makefile is unchanged.

**4. A file outside the plan's list:** `lib/example-files.mjs` now exports `repoFiles`, so the swap copies `libs/go` with the same listing as the examples (`a5a31e9`).

**Total deviations:** 3 auto-fixed (1 bug, 2 blocking) and 1 extra file.

## Issues Encountered

None open.

## Notes for later plans

- **Plans 05 and 09 pages:** the block that starts the service must print its log on failure, as the Go page now does, or a waiver cannot match the program's message.
- **Plans 05 and 09 recipes:** add the recipe to `RECIPES` and the language to `CLIENT_LANGS`; a test keeps them equal.
- **Limit of the proof:** it builds the build stage from the project folder after the run. It is sound while the swap happens before the page's first build. A page that wrote the last project file and built in one block would be built before the swap, and the proof would not see that. No page does this today.
- A swap runs `go mod tidy`, so if `libs/go` ever needs a newer module than the pinned client, that module moves with it.
- Branch protection was not inspected. If required checks are configured, the owner may want to add the `(local libs)` jobs.
- INTEG-07 is not marked complete in REQUIREMENTS.md: `requirements.ready-ids` reports it blocked by the other plans that declare it.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

The mechanism for ROADMAP criterion 5 is in place; Plan 06 rehearses a real break.

---
*Phase: 04-language-reference-integrations*
*Completed: 2026-12-27*

## Self-Check: PASSED

The six created files exist, the seven task commits are ancestors of HEAD, and `uat.classify-coverage` exits 0 with no missing block and no errors (D3 goes to a human).
