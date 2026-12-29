---
phase: 05-canonical-source-of-truth
plan: 27
subsystem: docs
tags: [css-target, next-app-router, history-api, chrome-devtools-protocol, nextra]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-01: table rows with ids, the search wrapper, verify-search.mjs"
provides:
  - "tr:target outline, the site's one custom CSS rule"
  - "Re-trigger in the search wrapper, so :target follows client-side page changes"
  - "Back and Forward keep working after a `#` navigation the browser did by itself"
  - "Six highlight and history checks in verify-search.mjs (11 checks in all)"
affects: [05-09]

actuals:
  tokens: 29585
  basis: touched
  tasks: 2
  commits: 4
plan_head_before: 9f41e7b213554d101ee486e5a7b39d3a317c2e51
plan_head_after: 0d8381bd1c9d4849cfae5329c006816bcc9dfd51

tech-stack:
  added: []
  patterns:
    - "location.replace(location.hash) with history.state kept, to set :target after history.pushState"
    - "DevTools Fetch interception to add a fragment to a real content link"

key-files:
  created:
    - apps/docs/app/target-row.css
  modified:
    - apps/docs/app/layout.jsx
    - apps/docs/components/error-search.jsx
    - apps/docs/scripts/verify-search.mjs
    - apps/docs/test/site-chrome.test.mjs

key-decisions:
  - "The wrapper also restores the router state on browser-made fragment entries (popstate with no state); without it Back did not change the page after a result picked on the error page"
  - "The content-link case adds the fragment to the served document, because next/link navigates to its prop and ignores an href edited in the page"

patterns-established:
  - "A browser case about a client-side page change sets a window marker and asserts it survived"
  - "Back and Forward checks assert the page heading, not only the address"

requirements-completed: [DOCS-05, DOCS-06]

coverage:
  - id: D1
    description: "A row opened by its own link is outlined, by the one custom CSS rule"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/docs/test/site-chrome.test.mjs (two stylesheets, one rule, no style or class in the wrapper)"
        status: pass
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#a direct link outlines its row"
        status: pass
    human_judgment: false
  - id: D2
    description: "The row is outlined after a result picked on another page or on the error page, and after a content link"
    requirement: "DOCS-06"
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080"
        status: pass
    human_judgment: false
  - id: D3
    description: "Back and Forward change the page after each of those arrivals"
    requirement: "DOCS-06"
    verification:
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#Back and Forward work after a result picked on the error page"
        status: pass
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#Back and Forward work after a result picked on another page"
        status: pass
    human_judgment: false
  - id: D4
    description: "The outline is visible around the whole row in Safari and Firefox, in light and in dark"
    requirement: "DOCS-05"
    verification: []
    human_judgment: true
    rationale: "Only Chrome is driven, and it asserts the computed style, not what is painted. The plan leaves Safari and Firefox to a person; if Safari paints no outline, the UI-SPEC fallback rule replaces the one rule"
  - id: D5
    description: "In Safari and Firefox, a result picked from another page outlines its row, and Back and Forward then change the page"
    requirement: "DOCS-06"
    verification: []
    human_judgment: true
    rationale: "The re-trigger and the kept state were run in Chrome only. The plan's Safari and Firefox check opens a direct link, which does not run them"

duration: 6min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 27: Linked row highlight Summary

**The error row a reader arrives at is outlined after a direct link, a search result (from another page or the error page) and a content link, checked in headless Chrome against the running container.**

## Performance

- **Duration:** about 6 min from the first commit ledger entry, after the plan and references were read
- **Started:** 2026-12-29T02:11:15Z
- **Completed:** 2026-12-29T02:17:35Z
- **Tasks:** 2 of 2
- **Files modified:** 5

## Accomplishments

- One `tr:target` rule, copied from the UI-SPEC, imported after the theme stylesheet
- The search wrapper re-triggers `:target` after a client-side page change and keeps `history.state`
- Back and Forward now change the page after a result picked on the error page, which they did not before

## Task Commits

1. **Task 1: Outline the row a direct link points at** (TDD)
   - `199b48f` (test) failing stylesheet tests
   - `ba04a08` (feat) the rule and its import
2. **Task 2: Keep the outline on the right row after a client-side page change** (TDD)
   - `706b2c6` (test) failing browser cases
   - `0d8381b` (feat) the re-trigger and the kept state

## Files Created/Modified

- `apps/docs/app/target-row.css` - the one custom rule
- `apps/docs/app/layout.jsx` - imports it after the theme stylesheet
- `apps/docs/components/error-search.jsx` - `retarget`, `keepState`, an effect on `usePathname()`
- `apps/docs/scripts/verify-search.mjs` - highlight and Back/Forward cases, `withRowLink`
- `apps/docs/test/site-chrome.test.mjs` - two stylesheets, one rule, no style or class

## TDD Gate Compliance

- **RED, Task 1** (`199b48f`): "the layout imports the theme stylesheet and then target-row.css, and no other" and "target-row.css holds exactly one rule, for tr:target" both `RED_EVIDENCE_OK` (TAP). Semantic assessment: each ran and failed on its own assertion (one stylesheet, no rules). The third new test, "the layout and the search wrapper set no style and no class", is a guard and passed from the start.
- **GREEN, Task 1** (`ba04a08`): 10 of 10 pass. A second rule appended by hand made the one-rule test fail; it was then removed.
- **RED, Task 2** (`706b2c6`), against the container built from Task 1: `verify-search: 11 checks, 3 failed` (picked on another page: `:target` null; content link: `:target` null; Back after a pick on the error page: the page did not change). Its own output is not a format the classifier reads, so an ignored file under `.gsd/tdd-evidence/05-27/` ran the same script under `node --test --test-reporter=tap`, one test per failing check: three `RED_EVIDENCE_OK`. Each failed on the planned behaviour, with no load or setup fault.
- **GREEN, Task 2** (`0d8381b`): `verify-search: 11 checks, 0 failed`.
- **REFACTOR:** none.

## Verification

The plan's Task 2 command exited 0: site-chrome 10/10, build, `make docs-up`, `verify-search` 11/11. Also `npm --prefix apps/docs test` 643/643, `make docs-verify` 300/300, and three further `verify-search` runs at 11/11. Task 1's command ran as `npm ci --ignore-scripts`, the test and the build.

A hand-run probe, not committed, also passed: Back and Forward between the error page with and without the fragment, clicking the row's own `#daemon-locked` link once and twice, leaving and going Back, and a reload. No console error or warning.

Not run: the human checks in Safari and Firefox (D4, D5). For D5: on `/`, paste `daemon is locked` into search, press Enter, look for the outline, then go Back and Forward.

## Decisions Made

See key-decisions.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Back did not change the page after a result picked on the error page**
- **Found during:** Task 2, RED run
- **Issue:** on the current page the theme sets `location.href = '#…'`, which makes a history entry with no state. The router ignores Back and Forward to it, so after leaving the page Back changed the address only. This came with 05-01's search, before this plan.
- **Fix:** a `popstate` handler gives such an entry the router's state for the same pathname. It also covers `#` links.
- **Files modified:** apps/docs/components/error-search.jsx, apps/docs/scripts/verify-search.mjs
- **Committed in:** 706b2c6, 0d8381b

**2. [Rule 3 - Blocking] The content-link case could not edit the link in the page**
- **Found during:** Task 2
- **Issue:** `next/link` navigates to its `href` prop, so a fragment added to the DOM attribute is dropped on click.
- **Fix:** the check adds the fragment to the served `/troubleshooting` document, then clicks the real link. The content files are unchanged.
- **Committed in:** 706b2c6

**3. [Rule 2 - Missing check] More than the four cases and one Back and Forward check**
- Back and Forward are checked after each kind of arrival, the direct-link case reads the computed outline, and a unit test guards the "no inline style, no script-set class" prohibition.

**Total deviations:** 3 (1 bug, 1 blocking, 1 missing check). No new file beyond the plan's list.

## Issues Encountered

**One known limit, not fixed.** On the error page with a row marked, clicking the sidebar link "Error messages" removes the fragment from the address but leaves the row outlined, until the next page change or `#` navigation. The router does this with `pushState` on the same pathname, which `usePathname()` does not report. Fixing it means wrapping `history.pushState`; no case or must-have asks for it.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

- 05-09 adds the fifth highlight case, the last row of the full table. `ROW`, `PASTED_TARGET` and `targeted()` in `verify-search.mjs` name `daemon-locked` only.
- Back and Forward between two different rows are not verified; the table has one row.
- The container was stopped and removed with `make docs-down`. The image `gaia-docs:local` holds this build.
- `STATE.md`, `ROADMAP.md` and `REQUIREMENTS.md` were not touched. DOCS-05 and DOCS-06 are shared with later plans.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

The created file exists, the four task commits are ancestors of HEAD, and the coverage block classifies without errors (5 entries).
