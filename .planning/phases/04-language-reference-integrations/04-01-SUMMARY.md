---
phase: 04-language-reference-integrations
plan: 01
subsystem: docs
tags: [go, grpc, mtls, docker-compose, nextra, guide-runner, integration]

requires:
  - phase: 03
    provides: the hero Compose stack (deploy/docker), the guide runner and the consuming-gaia-secrets commands
provides:
  - examples/go-service, a Go HTTP service that reads one secret over mTLS at start
  - a Compose overlay shape that joins the hero stack without editing it
  - runner download key example/<name> and exampleFiles(name, repoRoot)
  - startup-error contract (cause, fix, URL; fixed order) and the failure-section shape
  - published pages /integrations and /integrations/go
  - apps/docs/test/examples.test.mjs, the contract every later example must pass
affects: [rust-actix example, nextjs example, language skills, integration CI legs]

actuals:
  tokens: 58000
  basis: touched
  tasks: 3
  commits: 5
plan_head_before: 3e679bd044af39a95846557409347738530aa218
plan_head_after: d4712c786331b438c67c1e173df04633f4d7cad8

tech-stack:
  added:
    - "github.com/stain-win/gaia/libs/go v0.0.0-20261223150011-ac493a6bf89c (example module)"
    - "google.golang.org/grpc v1.83.2 (example module, direct)"
  patterns:
    - "Overlay file examples/<name>/compose.gaia.yaml with paths relative to the hero directory"
    - "Startup order: variables, then CA, certificate, key, then the daemon"
    - "Failure blocks read only `logs --since $T` and end with a recovered service"

key-files:
  created:
    - examples/go-service/main.go
    - examples/go-service/startup.go
    - examples/go-service/startup_test.go
    - examples/go-service/go.mod
    - examples/go-service/go.sum
    - examples/go-service/Dockerfile
    - examples/go-service/compose.gaia.yaml
    - examples/go-service/.dockerignore
    - examples/go-service/.gitignore
    - apps/docs/scripts/lib/example-files.mjs
    - apps/docs/test/examples.test.mjs
    - apps/docs/data/guides/integration-go.yaml
    - apps/docs/content/integrations/go.md
    - apps/docs/content/integrations/index.md
    - apps/docs/content/integrations/_meta.js
  modified:
    - apps/docs/scripts/lib/extract-commands.mjs
    - apps/docs/scripts/run-guide.mjs
    - apps/docs/test/extract-commands.test.mjs
    - apps/docs/content/_meta.js
    - apps/docs/reserved-prefixes.txt
    - apps/docs/urls.manifest

key-decisions:
  - "exampleFiles returns paths relative to examples/<name>, sorted"
  - "The example contract allow-lists overlay service keys and top-level keys, so a later example that needs another key must extend SERVICE_KEYS"
  - "A bundle file that fails to open for a reason other than missing or forbidden is reported on cert.valid, not as an unreachable daemon"

requirements-completed: [INTEG-03, INTEG-06]

coverage:
  - id: D1
    description: "examples/go-service builds from its own folder and reads production/database_url through the hero stack; GET / answers with the length"
    requirement: INTEG-03
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs integration-go (25 blocks, PASS)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Every startup failure is one line with cause, fix and URL, in a fixed order, and never holds the secret value"
    requirement: INTEG-06
    verification:
      - kind: unit
        ref: "examples/go-service/startup_test.go (GOWORK=off go test ./...)"
        status: pass
    human_judgment: false
  - id: D3
    description: "The Go guide causes, shows, fixes and re-checks a locked daemon, a missing certificate and an unreadable key"
    requirement: INTEG-06
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs integration-go, blocks 20-25"
        status: pass
    human_judgment: false
  - id: D4
    description: "/integrations and /integrations/go are published and listed in urls.manifest and llms.txt"
    requirement: INTEG-03
    verification:
      - kind: other
        ref: "npm --prefix apps/docs run build; grep of urls.manifest and out/llms.txt"
        status: pass
    human_judgment: false
  - id: D5
    description: "Contract test for every example folder, and execution of the page's real download command"
    verification:
      - kind: unit
        ref: "apps/docs/test/examples.test.mjs"
        status: pass
    human_judgment: false
  - id: D6
    description: "Guide runner download key example/<name>"
    verification:
      - kind: unit
        ref: "apps/docs/test/extract-commands.test.mjs (parse, bad name, empty path, exampleFiles)"
        status: pass
      - kind: e2e
        ref: "run-guide integration-go, download step replaced: examples/go-service"
        status: pass
    human_judgment: false
  - id: D7
    description: "No page or message tells a reader to widen a key's mode, run as root or start the daemon in a development mode"
    verification: []
    human_judgment: true
    rationale: "The plan marks this prohibition 'judgment'; a unit test covers only the unreadable-key message"
  - id: D8
    description: "The three failure causes fail the same way on Linux (assumption A2)"
    verification: []
    human_judgment: true
    rationale: "Run on Docker Desktop arm64 only; the first Linux Guide integration-go job settles it"

duration: 18min
completed: 2026-12-27
status: complete
---

# Phase 4 Plan 01: Go reference integration Summary

**A Go HTTP service in `examples/go-service` joins the hero Compose stack through an overlay, reads one secret over mTLS at start, and its guide page runs in the guide runner, including three failures and their fixes.**

## Performance

- **Duration:** about 18 min
- **Started:** 2026-12-27T21:01:55Z
- **Completed:** 2026-12-27T21:19Z
- **Tasks:** 3 of 3
- **Files changed:** 21

## Accomplishments

- `examples/go-service` with a pinned published client, committed `go.sum`, no `replace`, and an overlay that leaves `deploy/docker/compose.yaml` unchanged.
- One-line startup failures naming cause, fix and troubleshooting URL.
- `/integrations` and `/integrations/go` published, with the guide as its own CI script.
- Runner download key `example/<name>` and a contract test for every later example.

## Task Commits

1. **Task 1 (tracer):** `3c35d76` (feat). Tracer gate: verification re-run after the commit, PASS, no checkpoint.
2. **Task 2 (TDD):** `e1c06d0` (test, RED), `e573e6d` (feat, GREEN). No separate refactor commit.
3. **Task 3:** `ab43f35` (feat), `d4712c7` (test, the missing `go.work` fixture).

## TDD RED evidence (Task 2)

- Command: `cd examples/go-service && NO_COLOR=1 GOWORK=off go test -v ./...`, exit code 1.
- Target test: `TestLoadSecretDaemonErrors` in `startup_test.go`.
- Classifier: `RED_EVIDENCE_OK`, reason `target_test_failed` (34 tests, 10 pass, 24 fail).
- Expected: each daemon error yields one line with cause, fix and URL. Actual: the loader returned the wrapped error with none of them.
- Semantic assessment: the target ran and failed on its message assertions, not on a build, load or fixture fault.
- `TestNothingHoldsTheSecretValue` passed at RED because it asserts an absence.

## Assumptions

- **A4 settled:** the Go image builds like the hero app image. The final guide run built it from the sandbox copy of the folder, outside this repository. A `--no-cache` build of a copy also passed after Task 1.
- **A5 settled:** `fs.ErrNotExist` and `fs.ErrPermission` unwrap from real `client.NewClient` errors (`TestExplainRealClientFileErrors`).
- **A2 open:** see D8.

## Decisions Made

See `key-decisions` in the frontmatter.

## Deviations from Plan

**1. [Rule 3 - Blocking] The verify command does not work as written on this host**
- **Found during:** Task 1
- **Issue:** with GNU Make 3.81 (macOS), `make guide-binary GOOS=linux GOARCH=arm64` writes a Linux ELF to `bin/guide/gaia-darwin-arm64` and no `gaia-linux-arm64`. `GUIDE_GOOS`/`GUIDE_GOARCH` are computed with `$(shell go env ...)`, which does not see command-line variables in this make.
- **Fix:** ran `make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64`, then `make guide-binary`. The Makefile is unchanged (out of scope).

**2. [TDD] RED was run against stubs, not before `startup.go` existed**
- A Go test that names missing symbols is a build failure, which is not valid RED. The RED commit holds signature-only stubs in `startup.go`, the `main.go` refactor to `loadSecret(getenv, fetch)` and grpc as a direct requirement.

**3. [Rule 1 - Bug] Misleading message for other open errors**
- **Found during:** Task 2
- **Issue:** a bundle path that failed to open for another reason (for example `ENOTDIR`) would have been reported as an unreachable daemon.
- **Fix:** `bundleError` reports it on `cert.valid`; one test added. **Commit:** `e573e6d`.

**4. [Rule 2 - Missing critical] Stricter contract test**
- The helper also rejects unlisted service keys (`privileged`, `env_file`, `secrets` and so on) and any top-level key but `services`, so the "only its own bundle" rule cannot be bypassed. The download test also requires exactly one download step per example, so a later plan must land folder, page and spec together.

**Total deviations:** 4. No scope beyond the plan's files.

## Issues Encountered

- The session scratchpad is shared with the sibling executor, whose run overwrote one of my guide logs. I re-ran the guide with a private log directory; it passed.
- Expected or deliberate failing runs: the Task 2 RED run; the first Task 3 build (`check-urls` rule 2 for the two new pages, before `urls:update`); one mutated-page run of `examples.test.mjs` to prove the download test fails (3 failures), then restored.
- Ten local images named `gaia-guide-integration-go-*` from my guide runs were left in place; the runner does not remove images.

## Known Stubs

None.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- The page's real download command works for readers only once `examples/go-service` is on `main`.
- No CI job runs `go test` in `examples/go-service`; `ci.yml` tests `libs/go` only and this plan added no job.
- STATE.md, ROADMAP.md and REQUIREMENTS.md were not touched (worktree mode).

---
*Phase: 04-language-reference-integrations*
*Completed: 2026-12-27*

## Self-Check: PASSED

- Created files exist on disk; commits `3c35d76`, `e1c06d0`, `e573e6d`, `ab43f35`, `d4712c7` are ancestors of HEAD.
- Final runs: `PASS integration-go`; 363 docs tests pass, 0 skipped; `go test ./...` in the example passes with no skips; `npm --prefix apps/docs run build` passes.
