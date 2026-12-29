---
phase: 05-canonical-source-of-truth
plan: 06
subsystem: docs
tags: [pagefind, nextra, combobox, chrome-devtools-protocol, github-actions, tls]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-01 search wrapper and verify-search.mjs, 05-27 row highlight and history handling"
provides:
  - "search-results.mjs: order of the groups, empty and failure states, 10-second limit"
  - "Matching errors at once, full-text results joined below them"
  - "Failure state for an index file that does not load"
  - "verify-search.mjs with 31 checks, run by the docs-site CI job"
  - "https origins in verify-site.mjs and verify-search.mjs, certificate checked"
affects: [05-05, 05-09, 05-23, operations-pages, contributing-pages]

actuals:
  tokens: 64244
  basis: touched
  tasks: 2
  commits: 5

commits: 5
plan_head_before: e6122311807cbfbc4b066d9ad2befb6acb5d8eca
plan_head_after: ccc2dd86677ceaa8d0bbf76da74185cf836e06be

tech-stack:
  added: []
  patterns:
    - "A second delivery to the theme's search box by entering the same text again, with U+2060 and then without"
    - "Pagefind on the page's own thread, with its requests watched for failures"
    - "Browser states made with DevTools Fetch: fail, hold or rewrite a request"

key-files:
  created:
    - apps/docs/scripts/lib/search-results.mjs
    - apps/docs/test/search-results.test.mjs
  modified:
    - apps/docs/components/error-search.jsx
    - apps/docs/scripts/lib/error-match.mjs
    - apps/docs/test/error-match.test.mjs
    - apps/docs/scripts/verify-search.mjs
    - apps/docs/scripts/verify-site.mjs
    - apps/docs/test/verify-site.test.mjs
    - .github/workflows/ci.yml
    - apps/docs/test/ci-workflow.test.mjs

key-decisions:
  - "The theme asks once per query, so the wrapper enters the text again (with a word joiner, then without) to deliver full-text results below the matching errors; no second combobox"
  - "Pagefind runs with noWorker and window.fetch is wrapped for /_pagefind/ requests, because Pagefind swallows a failed index chunk and reports no results"
  - "All result data is resolved before sorting, not only the first twenty"
  - "Synthetic titles stay unescaped (the theme renders them as text); only excerpts are escaped, as decided in 05-01"

patterns-established:
  - "A browser case about a search state asserts on what is listed, never on a console or policy event"

requirements-completed: [DOCS-06]

coverage:
  - id: D1
    description: "Results come in the order matching errors, troubleshooting, other pages, Contributing, with at most three matching errors"
    requirement: "DOCS-06"
    verification:
      - kind: unit
        ref: "apps/docs/test/search-results.test.mjs"
        status: pass
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#troubleshooting pages are listed before other pages"
        status: pass
    human_judgment: false
  - id: D2
    description: "Empty and failure states: no match, failed or blocked index, no answer in 10 seconds, blank query"
    requirement: "DOCS-06"
    verification:
      - kind: unit
        ref: "apps/docs/test/search-results.test.mjs"
        status: pass
      - kind: e2e
        ref: "node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080"
        status: pass
    human_judgment: false
  - id: D3
    description: "Matching errors are listed at once with the first active, and full-text results join below them"
    requirement: "DOCS-06"
    verification:
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#matching errors are listed at once, and pages join below the active first one"
        status: pass
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#a match picked before the index answers leaves the box empty"
        status: pass
    human_judgment: false
  - id: D4
    description: "Keys, a scrolling list, a 2,000-character paste, the md placeholder and a long title at phone width behave as the contract says"
    requirement: "DOCS-06"
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080"
        status: pass
    human_judgment: false
  - id: D5
    description: "The docs-site CI job runs the browser check, and nothing in the workflow can skip it"
    requirement: "DOCS-06"
    verification:
      - kind: unit
        ref: "apps/docs/test/ci-workflow.test.mjs#each search check rule finds the workflow that breaks it"
        status: pass
    human_judgment: true
    rationale: "The workflow file is tested, but the step has never run on GitHub: nothing was pushed, and Chrome at /usr/bin/google-chrome on the runner image is an assumption (A2)"
  - id: D6
    description: "Both check scripts take an https origin and refuse an untrusted certificate"
    verification:
      - kind: unit
        ref: "apps/docs/test/verify-site.test.mjs"
        status: pass
      - kind: manual_procedural
        ref: "verify-search.mjs against a self-signed local server: net::ERR_CERT_AUTHORITY_INVALID, exit 1"
        status: pass
    human_judgment: true
    rationale: "verify-search.mjs was never run to the end against a trusted https site; plan 05-23 does that with the live host"
  - id: D7
    description: "Search works in Safari and Firefox"
    requirement: "DOCS-06"
    verification: []
    human_judgment: true
    rationale: "Only Chrome is driven; the second delivery and the request watch are new and ran in Chrome only"

duration: 30min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 06: Search states and CI check Summary

**The search box now lists matching errors at once with full-text results below them, shows a stated empty or failure state instead of loading without end, and a 31-case browser check covers it and is wired into the docs CI job.**

## Performance

- **Duration:** about 30 min
- **Started:** 2026-12-29T02:33:51Z
- **Completed:** 2026-12-29T03:05Z
- **Tasks:** 2 of 2
- **Files modified:** 10

## Accomplishments

- Order, empty state, failure state and the 10-second limit, as pure functions with Node tests
- Matching errors first, full-text results joined below in the theme's own search box
- A failed index file gives "Search unavailable", not "no results"
- Browser check of the states, run by CI after the served-site check
- Both check scripts accept https and check the certificate

## Task Commits

1. **Task 1: Give every search state its documented result** (TDD)
   - `a4bc65d` (test) failing tests and a stub module
   - `5b1131e` (feat) result lists and the wrapper
2. **Task 2: Check the states in a real browser, and do it in CI** (TDD)
   - `4e8bb82` (test) browser cases and failing tests for https and the CI step
   - `98e81f9` (feat) https in both scripts, the CI step, one more browser case
3. `ccc2dd8` (test) a query with markup and emoji is compared as text

## How the second delivery works

The theme's `search.js` runs a query only when the text changes, and draws one list per run. `onSearch` cannot start a run. When the full list is ready, the wrapper puts the same text plus U+2060 (a word joiner, no width) into the box as typing would, answers from the list it already has, and then puts the reader's text back. No second combobox and no theme markup is copied. The committed browser check asserts that the text is as before, that a panel closed with Escape stays closed, and that a result picked before the index answers leaves the box empty. A hand-run probe, not committed, showed that the caret stays put and that typing in the middle of the text goes on correctly.

**Known limit.** If the reader has moved down to a second matching error before the full-text results arrive, the active option goes back to the first one. A hand-run probe with a second error row added to the served script showed this (active 1 before, 0 after). The current table has one row, so it cannot happen yet; it can once 05-05 adds rows. The must-have asks only that the first match stays active.

## Why Pagefind no longer runs in its worker

Pagefind 1.6.0 catches the error of an index chunk that does not load and returns fewer results or none. The worker reports nothing to the page. So the wrapper sets `noWorker: true` and counts failed `/_pagefind/` requests by wrapping `window.fetch`; all other requests pass through unchanged. Searching now runs on the page's own thread (65 pages, not timed). The Content-Security-Policy is unchanged.

Negative control, run once and reverted: with the request count ignored, "blocking the chunks of the index" and "search works again" failed (29 checks, 2 failed).

After a failure, the next query makes Pagefind read the index again. A 10-second timeout does not do that. If `pagefind.js` itself failed to load, the browser may keep that failure until the page is reloaded; that case was not tried.

## TDD Gate Compliance

- **RED, Task 1** (`a4bc65d`): "nothing in 10 seconds gives the failure state" `RED_EVIDENCE_OK` (TAP), 15 of 15 tests failing against the stub, each on its own assertion.
- **GREEN, Task 1** (`5b1131e`): 23 of 23 pass.
- **RED, Task 2** (`4e8bb82`): "verify-site checks an https origin whose certificate is trusted" and "CI tries the search box of the built container and nothing can skip it" `RED_EVIDENCE_OK`; the raw requests did not arrive and the workflow had no such step. The browser cases were already green in this commit, since Task 1 had built what they check. The source check "neither check script has a way to turn certificate checks off" is a guard and passed from the start.
- **GREEN, Task 2** (`98e81f9`): 92 of 92 pass.
- **REFACTOR:** none.

## Verification

On the final code, with `GOWORK=off`: Task 1's command (`npm ci`, both test files, build) exit 0; Task 2's command (92 tests, `make docs-up`, `docs-verify` 312/312, `verify-search` 31/31) exit 0; `npm --prefix apps/docs test` 689 pass, 0 fail, 2 skipped (PowerShell cases, `pwsh` is not installed). Three further runs of `verify-search` passed 31/31, about 31 s each. The last commit adds one unit test only; its two test files then passed 24/24. `make docs-down` ran; the container is removed and port 8080 is free.

Not run: the CI step on GitHub; the human check in Safari and Firefox (paste "daemon is locked", the matching error is first and Enter opens its row; typing "policy" gives full-text results).

## Decisions Made

See key-decisions.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing critical check] A swallowed index failure**
- **Found during:** Task 1
- **Issue:** catching errors was not enough for the prohibition "a failed index is reported as unavailable": Pagefind raises none for a failed chunk.
- **Fix:** `noWorker` and the watch on index requests (above).
- **Files modified:** apps/docs/components/error-search.jsx
- **Committed in:** 5b1131e

**2. [Rule 1 - Bug] Old results for an emptied box**
- **Found during:** Task 1
- **Issue:** an answer that arrives after the reader erased the text would be listed for an empty box.
- **Fix:** the wrapper then returns an empty list. No browser case covers this.
- **Committed in:** 5b1131e

**3. [Behaviour line read with 05-01] Titles are not escaped**
- The behaviour line says excerpts and titles come out escaped, and T-05-15 says every synthetic text. The theme renders a title as a text node, so escaping it would show entities. Excerpts are escaped in the module; titles are passed as written. The browser case at phone width serves a title and a cause with `<img onerror>` in them and checks that both show as text and nothing runs.

**4. [Rule 2 - Missing check] More browser cases than listed**
- Added: a paste with file paths and names (D-16), Escape while loading, a pick while loading, recovery after a failure, four kinds of blocked file, a 10-second case, and the menu drawer's box.
- `matchGroup` and the escape function moved from `error-match.mjs` to `search-results.mjs`.

**Total deviations:** 4. No new dependency, no file outside the plan's list.

## Issues Encountered

- The browser order case covers troubleshooting before other pages only. No Contributing page exists in this tree, so "Contributing last" has unit coverage only.
- The advisor call before implementation timed out; the design was checked in the browser and reviewed after Task 1.
- The first run of the extended browser check failed 6 of 29 cases. The causes were in the check: it read every result under the first group's title, a script rewritten by one case stayed in the browser cache, and the long paste was under 2,000 characters.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

- 05-05: with two or three matching rows, decide whether the reader's arrow position has to survive the second delivery.
- 05-23 can run both check scripts against the live https host.
- `STATE.md`, `ROADMAP.md` and `REQUIREMENTS.md` were not touched.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

The created files exist, the five commits are ancestors of HEAD, and the coverage block classifies without errors (7 entries).
