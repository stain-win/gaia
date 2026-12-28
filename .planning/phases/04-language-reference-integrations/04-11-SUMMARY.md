---
phase: 04-language-reference-integrations
plan: 11
subsystem: testing
tags: [nextjs, rsc, secret-leak, guide-runner, ci, playground]

requires:
  - phase: 04-language-reference-integrations
    provides: "plan 09: examples/nextjs, its guide and the integration-nextjs spec"
provides:
  - "apps/docs/scripts/scan-browser-leak.mjs: scans what a browser can receive for a secret (exit 0 clean, 1 leak, 2 could not scan)"
  - "integration-nextjs-leak: CI-only chain that scans the Next.js reference, then makes it leak and requires a catch"
  - "test-only nextjs-leak download key, refused for published pages and skills"
  - "the tracked playground/ folder is removed"
affects: [04-12, 04-13, ci, docs-site]

commits: 4
plan_head_before: be61e9126f2d0a6a26d68860e57dbec8ef55862c
plan_head_after: fee9b9862f6b845115b732e856d5831eb2d77631

actuals:
  tokens: 156146
  basis: touched
  tasks: 3
  commits: 4

tech-stack:
  added: []
  patterns:
    - "A security check ships with a positive control: the same run makes the thing fail and requires the check to notice"
    - "Test-only material enters a guide run through a download key that published pages cannot use"

key-files:
  created:
    - apps/docs/scripts/scan-browser-leak.mjs
    - apps/docs/test/scan-browser-leak.test.mjs
    - apps/docs/test/fixtures/nextjs-leak/app/page.tsx
    - apps/docs/test/fixtures/nextjs-leak/app/leak-client.tsx
    - apps/docs/test/guides/nextjs-leak-scan.md
    - apps/docs/data/guides/integration-nextjs-leak.yaml
  modified:
    - apps/docs/scripts/lib/extract-commands.mjs
    - apps/docs/scripts/run-guide.mjs
    - apps/docs/test/extract-commands.test.mjs
    - apps/docs/README.md

key-decisions:
  - "Exit 2 wins over exit 1: an incomplete scan reports 2 even when it also found something (the LEAK lines are still printed), so 0 and 1 always mean a complete scan."
  - "The error page must answer 404, the page, RSC and health 200; another status is a scan that could not be done."
  - "The test-only key is refused by validateBlock, so it fails while pages are read, before any block runs, also with --no-substitute."
  - "No separate URL-safe Base64 or upper-case hex search: for a hex sentinel these are byte for byte the forms already searched."

patterns-established:
  - "Base64 is searched at all three bit offsets, so a secret inside a longer encoded text is found too."

requirements-completed: [INTEG-05]

coverage:
  - id: D1
    description: "Scanner that finds a secret in the HTML, RSC payload, health answer, error page, response headers and static files, and tells a leak from a scan it could not do"
    requirement: "INTEG-05"
    verification:
      - kind: unit
        ref: "node --test apps/docs/test/scan-browser-leak.test.mjs (31 cases); removing any one form, surface or check from a copy of the scanner made at least one fail (22 of 22)"
        status: pass
    human_judgment: false
  - id: D2
    description: "The Next.js reference passes the scan and the deliberately leaking build is reported in the HTML and RSC payload"
    requirement: "INTEG-05"
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs integration-nextjs-leak --binary bin/guide/gaia-darwin-arm64 --linux-binary bin/guide/gaia-linux-arm64 (PASS, twice)"
        status: pass
      - kind: e2e
        ref: "the same chain from a copy of the page without the fixture step: the last block fails with 'got exit 0'"
        status: pass
    human_judgment: false
  - id: D3
    description: "CI runs the leak scan on every push"
    requirement: "INTEG-05"
    verification:
      - kind: other
        ref: "node apps/docs/scripts/run-guide.mjs --matrix --json lists integration-nextjs-leak"
        status: pass
    human_judgment: true
    rationale: "The job has not run on GitHub yet. It passed on Apple Silicon; the runner is Linux amd64."
  - id: D4
    description: "The 22 tracked playground files are removed and no tracked file outside .planning/ and .claude/CLAUDE.md mentions the folder"
    requirement: "INTEG-05"
    verification:
      - kind: other
        ref: "git ls-files playground is empty; git grep -i playground outside .planning and .claude/CLAUDE.md exits 1"
        status: pass
    human_judgment: false
  - id: D5
    description: "The owner's untracked and ignored files under playground/ in the main checkout survive the merge"
    verification: []
    human_judgment: true
    rationale: "Only checkable in the main checkout after the merge; this plan ran in a worktree that does not hold those files."

duration: 13min
completed: 2026-12-28
status: complete
---

# Phase 4 Plan 11: Browser leak proof and playground removal Summary

**CI now seeds a random secret into the Next.js reference, requires a scan of everything the browser receives to find nothing, then builds a leaking copy and requires the scan to report it in the HTML and RSC payload; the old `playground/` example is gone.**

## Performance

- **Duration:** 13min from the recorded start, after reading the plan and its context
- **Started:** 2026-12-28T14:23:48Z
- **Completed:** 2026-12-28T14:36:00Z
- **Tasks:** 3 of 3
- **Files:** 10 created or modified, 22 removed

## Accomplishments

- A dependency-free scanner with three exit codes that never prints the value.
- A CI-only page and spec, chained after the Next.js guide, that runs the scan both ways.
- A `nextjs-leak` download key that no published page or skill can use.
- `playground/` removed from the repository.

## Task Commits

1. **Task 1: scanner (TDD)** - `5956432` (test, RED), `6cf86cd` (feat, GREEN). No refactor commit.
2. **Task 2: CI leak scan** - `6bfcf34` (feat)
3. **Task 3: remove the playground** - `fee9b98` (chore, 22 deletions only)

## TDD RED evidence (Task 1)

- Command: `node --test --test-reporter=tap apps/docs/test/scan-browser-leak.test.mjs`, exit 1, against a stub scanner that does nothing (33 cases, 33 fail).
- Target: `a clean app: exit 0 and one line per surface with its size`. Classifier: `RED_EVIDENCE_OK`, `target_test_failed`.
- Expected: exit 0, one `read` line per surface. Actual: exit 0 with no output.
- Semantic assessment: the target ran and failed on its line-count assertion; no load or fixture fault.
- The suite has 31 cases now: two upper-case encoding cases went, see deviation 1.

## Verification

| Check | Result |
|-------|--------|
| `npm --prefix apps/docs run build`, then `npm test` | pass; 583 tests, none skipped |
| `integration-nextjs-leak` | `PASS`, 90 s with cached layers; limit 1500 s |
| Scan of the clean app | exit 0, `text/x-component` for the RSC request |
| Scan of the leaking app | exit 1, `LEAK HTML` and `LEAK RSC`, plain text in the body |
| Fixture step left out | last block fails: `expected the scan to report a leak (exit 1), got exit 0` |
| 48-hex tokens in the runner logs | none |
| `git grep -l leak-client -- examples` | exit 1 |
| `integration-nextjs`, `integration-go`, `skill-go` | `PASS` |
| `integration-rust-actix` | failed once, `PASS` alone (see Issues) |
| `verify artifacts`, `verify key-links` | 3 of 3, 2 of 2 |
| Scanner tests on Node 24.24.0, Linux (`node:24-alpine`) | 31 pass |

The `--local-libs` runs were not repeated here: nothing in the client swap changed.

## For the owner: what is left of `playground/`

These are in the main checkout and were not touched. Deleting `/Users/miroslavmitrovic/workspace/gaia/playground` by hand is safe once you no longer want them.

- `/Users/miroslavmitrovic/workspace/gaia/playground/.DS_Store` (ignored by the root `.gitignore`)
- `/Users/miroslavmitrovic/workspace/gaia/playground/web/.DS_Store` (ignored by the root `.gitignore`)
- `/Users/miroslavmitrovic/workspace/gaia/playground/web/node_modules`
- `/Users/miroslavmitrovic/workspace/gaia/playground/web/.next`
- `/Users/miroslavmitrovic/workspace/gaia/playground/web/next-env.d.ts`

After the merge git lists the last three as untracked, because the rule that ignored them (`playground/web/.gitignore`) was one of the removed files and the root `.gitignore` does not cover them. An add-everything command would stage `node_modules`.

## Deviations from Plan

1. **[Rule 1 - Bug] No URL-safe Base64 or upper-case hex form in the scanner.** For a sentinel of hex digits, URL-safe Base64 equals Base64 (no `+` or `/` can occur), and hex and percent-encoding of its bytes use digits only, so upper case is the same text. The removal check showed the upper-case searches could be deleted with no test failing. A URL-safe case stays in the tests.
2. **[Rule 2] Added beyond the listed behaviour:** Base64 at all three offsets, expected status per surface, and file names below a scanned folder.
3. **[Rule 2] `apps/docs/README.md`** got one table row for the new download key. Not in `files_modified`.
4. **Exit 2 takes priority over exit 1** (see key decisions); the plan did not say which wins.
5. **[Rule 3 - Blocking] Guide binaries** were built with `make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64 && make guide-binary`; the Makefile is unchanged.

**Total deviations:** 5. No new package; `npm ci` used the committed lock files with install scripts disabled.

## Issues Encountered

`integration-rust-actix` failed once at `content/integrations/rust-actix.md:157`: `docker compose up --wait` recreated the daemon and the app exited. Likely cause: guide runs from another checkout on this machine retagged the shared image `gaia-hero:local` during the run. It passed when run again with nothing else running. Recorded in `deferred-items.md`.

## Known Stubs

None.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- **Plan 12:** `.claude/CLAUDE.md` line 19 still names `playground/web`; it is the only tracked mention outside `.planning/`.
- **Plan 13:** repeat the `playground` search with no exception; watch the first GitHub run of `Guide integration-nextjs-leak`; confirm the owner's files above are still on disk. A new route in `examples/nextjs` needs a new surface in the scanner.

---
*Phase: 04-language-reference-integrations*
*Completed: 2026-12-28*

## Self-Check: PASSED

The six created files exist, the four commits are on the branch, and the coverage block classifies with no errors.
