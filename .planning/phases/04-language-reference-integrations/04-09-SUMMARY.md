---
phase: 04-language-reference-integrations
plan: 09
subsystem: docs
tags: [nextjs, integration-guide, client-swap, npm, ci]

requires:
  - phase: 04-language-reference-integrations (plan 08)
    provides: examples/nextjs
  - phase: 04-language-reference-integrations (plans 04-06)
    provides: guide runner, client swap and waiver, Go and Rust references
provides:
  - "/integrations/nextjs, run by CI with three failures and recoveries"
  - "examples/nextjs/compose.gaia.yaml (127.0.0.1:8083)"
  - "js recipe in client-swap.mjs"
  - "example-tests CI job for the Rust and Next.js examples' own tests"
affects: [04-11 browser leak scan, 04-12 skill excerpts, 04-13]

commits: 4
plan_head_before: 38c69b6cb4ee03edbf05f58d2f679e21f55cf0f3
plan_head_after: 3bfb5123a58a51ae711884158962dd550295049f

actuals:
  tokens: 45500
  tasks: 2
  commits: 4

tech-stack:
  added: []
  patterns:
    - "A JavaScript client is proven by the installed version and the lock file's `resolved` in the build stage"

key-files:
  created:
    - examples/nextjs/compose.gaia.yaml
    - apps/docs/content/integrations/nextjs.md
    - apps/docs/data/guides/integration-nextjs.yaml
  modified:
    - apps/docs/scripts/lib/client-swap.mjs
    - apps/docs/scripts/lib/extract-commands.mjs
    - apps/docs/test/client-swap.test.mjs
    - apps/docs/test/ci-workflow.test.mjs
    - .github/workflows/ci.yml
    - apps/docs/content/integrations/index.md
    - apps/docs/content/integrations/_meta.js
    - apps/docs/urls.manifest

key-decisions:
  - "The stamped version is 0.0.0-local.g<short commit>: npm rewrites an all-digit commit with a leading zero (0123456 became 123456)"
  - "The npm proof needs both the version and the lock's source: an x.y.z from registry.npmjs.org is published, a stamp from .libs is local, anything else is an error"
  - "No tmpfs: the standalone server ran as the host UID with all capabilities dropped and wrote nothing it needed a folder for"

requirements-completed: [INTEG-05, INTEG-06, INTEG-07]

coverage:
  - id: D1
    description: "A reader copies examples/nextjs, registers a client, starts it by overlay, sees Secret loaded (34 characters) on port 8083, and runs three failures and three recoveries"
    requirement: INTEG-06
    verification:
      - kind: integration
        ref: "run-guide.mjs integration-nextjs (33/33 blocks, PASS)"
        status: pass
    human_judgment: false
  - id: D2
    description: "/integrations/nextjs is in urls.manifest and the page says server-only does not stop a server component from passing the value on"
    requirement: INTEG-05
    verification:
      - kind: integration
        ref: "npm --prefix apps/docs run build (59 published URLs match) and npm --prefix apps/docs test"
        status: pass
    human_judgment: false
  - id: D3
    description: "The same page runs with the client packed from libs/js, and the build stage proves which client was built"
    requirement: INTEG-07
    verification:
      - kind: unit
        ref: "apps/docs/test/client-swap.test.mjs"
        status: pass
      - kind: integration
        ref: "run-guide.mjs integration-nextjs, with and without --local-libs"
        status: pass
    human_judgment: false
  - id: D4
    description: "CI runs the Rust and Next.js examples' own tests on every push and pull request"
    verification:
      - kind: unit
        ref: "apps/docs/test/ci-workflow.test.mjs#each example test rule finds the workflow that breaks it"
        status: pass
    human_judgment: true
    rationale: "The job has not run on GitHub yet; its commands passed in Linux containers as a non-root user"

duration: 21min
completed: 2026-12-28
status: complete
---

# Phase 4 Plan 09: Next.js reference guide Summary

**`/integrations/nextjs` adds `examples/nextjs` to the hero stack on port 8083, causes and fixes three startup failures in CI, and runs both with the published JavaScript client 0.0.2 and with one packed from `libs/js`.**

## Performance

- **Duration:** 21min
- **Started:** 2026-12-28T13:50:14Z
- **Completed:** 2026-12-28T14:11:00Z
- **Tasks:** 2 of 2, plus the orchestrator's CI addition
- **Files modified:** 11, plus this summary

## Accomplishments

- The Next.js guide is published with its overlay and three executed failure sections.
- The `js` swap recipe checks the same page against `libs/js`.
- A new `example-tests` CI job runs the Rust and Next.js examples' own tests.

## Task Commits

1. **Task 1: guide, overlay, spec** - `3c03966` (feat)
2. **Task 2: client swap (TDD)** - `7119b14` (test, RED), `bc980ef` (feat, GREEN). No refactor commit.
3. **Addition: example tests in CI** - `3bfb512` (ci)

## TDD RED evidence (Task 2)

- Command: `cd apps/docs && node --test --test-reporter=tap test/client-swap.test.mjs`, exit 1, against signature-only stubs.
- Target test: `the npm proof tells the published client from the stamped copy of libs/js`.
- Classifier: `RED_EVIDENCE_OK`, `target_test_failed` (33 tests, 7 fail).
- Expected: `source: published` with version and evidence. Actual: the stub returns `undefined`.
- Semantic assessment: the target ran and failed on its `deepEqual` assertion; no load or fixture fault.

## Verification

| Check | Result |
|-------|--------|
| `npm --prefix apps/docs run build`, then `npm test` | pass; 519 tests after Task 1, 526 after Task 2, 548 after the CI addition; none skipped |
| `integration-nextjs`, published client | `PASS`; proof `0.0.2 from https://registry.npmjs.org/...` |
| `integration-nextjs --local-libs` | `PASS`; proof `0.0.0-local.g7119b14 from file:.libs/...` |
| `git status --porcelain libs/js examples/nextjs` after both runs | empty |
| `verify artifacts`, `verify key-links` | 3 of 3, 2 of 2 |
| `cargo test --locked` (macOS and Linux) | 14 pass |
| `npm ci --ignore-scripts && npm test` in `examples/nextjs` (Node 26.7 and 24.24) | 12 pass |

## Settled assumptions

- **A3 (npm):** the swap works inside the Docker build. The swapped lock file differs from the committed one in the client's entry only: no other package or version changes.
- **A9:** on Node 24.24.0 the JavaScript client 0.0.2 connects by IP address when the server certificate carries that IP (`127.0.0.1`, from a container sharing the daemon's network), and prints `DEP0123` (a TLS server name set to an IP address "will be ignored in a future version"). By the daemon's container IP, which the certificate does not carry, it fails with `Failed to connect before the deadline`. `daemon:50051` connects with no warning. The guide's rule stays "use a DNS name".

## Other findings

- Without `serverExternalPackages` or without `outputFileTracingIncludes`, `next build` succeeds and the server stops at start with `the client cannot read its protocol file: ENOENT: no such file or directory`. The guide says so.
- A daemon that is locked reaches the app as gRPC status 9 through the published client, so `startup-error.ts` needed no change.

## Deviations from Plan

1. **[Rule 3 - Blocking] `extract-commands.mjs`** is not in `files_modified`. `js` had to join `CLIENT_LANGS` for the spec to name the recipe.
2. **[Rule 1 - Bug] Stamp has a `g` prefix.** The plan says `0.0.0-local.<short commit>`; see key decisions.
3. **[Rule 3 - Blocking] Guide binaries** were built with `make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64 && make guide-binary`. The plan's command misnames its output with GNU Make 3.81. The Makefile is unchanged.
4. **Addition outside `files_modified`, at the orchestrator's request:** `.github/workflows/ci.yml` and `apps/docs/test/ci-workflow.test.mjs` (`3bfb512`).

**Total deviations:** 4. No new package in any manifest; `npm ci` used the committed lock files with install scripts disabled.

## Issues Encountered

None.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- **Plan 11:** the page is `GET http://127.0.0.1:8083/`, health `GET /api/health`. The page text appears twice in the HTML (the `<h1>` and the RSC payload), so match `<h1>...</h1>` to count one.
- **Plan 12:** the block to equal is `# step: download example/nextjs=./nextjs` in `content/integrations/nextjs.md`. `REF=main` downloads a folder that has no `compose.gaia.yaml` until this work is merged.

---
*Phase: 04-language-reference-integrations*
*Completed: 2026-12-28*

## Self-Check: PASSED

The created files exist, the four commits are on the branch, and the coverage block classifies with no errors.
