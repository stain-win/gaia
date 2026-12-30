---
phase: 05-canonical-source-of-truth
plan: 09
subsystem: docs
tags: [error-table, search, go-ast, grpc, mtls, chrome-devtools-protocol, nextra]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-02 and 05-29 error table and source check, 05-05 matcher, 05-06 search groups, 05-27 row highlight"
provides:
  - "Error table of 152 rows over all six surfaces: CLI, doctor, daemon, Go, Rust and JavaScript"
  - "Source check for doctor and client library messages; a new one without a row fails go test and the drift job"
  - "45 messages printed by real programs, pasted against the matcher and in the browser"
  - "The message of the error itself is listed before the wrapper around it"
  - "verify-search.mjs with 83 checks: every capture, the linked row, the table widths, the reader's active option"
affects: [05-19, troubleshooting-pages, client-libraries]

actuals:
  tokens: 35000
  tasks: 4
  commits: 10

commits: 10
plan_head_before: 115e0fc7775b820539f6f6f9c25a98388262ab74
plan_head_after: 182a12e625c8e48fb6500040cb632a8ac71dc6b5

tech-stack:
  added: []
  patterns:
    - "Go libraries and doctor messages read with go/ast; Rust and JavaScript with a small scanner that fails on a form it does not know"
    - "Captured output in a fixture file, with the expected row written by hand from the cause of the situation"
    - "An option of the theme's combobox is restored by ArrowDown key events after the theme's Loading state removed the options"

key-files:
  created:
    - apps/docs/test/fixtures/paste-errors.json
  modified:
    - apps/gaia/internal/errorcatalog/errors.yaml
    - apps/gaia/internal/errorcatalog/sources.go
    - apps/gaia/internal/errorcatalog/sources_test.go
    - apps/gaia/internal/errorcatalog/catalog_test.go
    - apps/gaia/internal/docgen/errors_test.go
    - apps/docs/content/troubleshooting/errors.md
    - apps/docs/generated/errors.json
    - apps/docs/scripts/lib/error-match.mjs
    - apps/docs/components/error-search.jsx
    - apps/docs/scripts/verify-search.mjs
    - apps/docs/test/error-match.test.mjs
    - apps/docs/test/shipped-surfaces.test.mjs

key-decisions:
  - "A message that follows a gRPC status or a failed doctor check ranks first, then the longest literal match, then the case as pasted"
  - "A part of a captured message means a part of the output that still holds all the fixed text of the row; a cut through that text finds nothing, as before"
  - "The reader's option is restored after the theme's Loading state, not after typing: typing does not reset it"

patterns-established:
  - "A captured message is never edited to make a check pass; the row or the matcher is changed"

requirements-completed: [DOCS-05, DOCS-06]

coverage:
  - id: D1
    description: "The error table covers the doctor checks and the Go, Rust and JavaScript libraries, checked against their sources in both directions"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/internal/errorcatalog/sources_test.go#TestSyntheticLibraryErrors"
        status: pass
      - kind: unit
        ref: "apps/gaia/internal/errorcatalog/catalog_test.go#TestTableMatchesSources"
        status: pass
    human_judgment: false
  - id: D2
    description: "Messages captured from the Go, Rust and JavaScript clients, the CLI and gaia doctor list their row first"
    requirement: "DOCS-06"
    verification:
      - kind: unit
        ref: "apps/docs/test/error-match.test.mjs#each captured message finds its row first"
        status: pass
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#capture"
        status: pass
    human_judgment: false
  - id: D3
    description: "What a revoked client sees, from Go, JavaScript and both Rust versions, finds client-revoked"
    requirement: "DOCS-06"
    verification:
      - kind: unit
        ref: "apps/docs/test/error-match.test.mjs#a revoked client is covered for each client library, and for both Rust versions"
        status: pass
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#capture"
        status: pass
    human_judgment: false
  - id: D4
    description: "In Chrome, the first, a striped, the last and a wrapped row are outlined from a direct load, and the table scrolls in its own box at 390px and keeps Cause and Fix readable at 1280px"
    requirement: "DOCS-05"
    verification:
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#the first, a striped and the last row are outlined from a direct load"
        status: pass
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#at 390px the table scrolls in its own box and the page does not"
        status: pass
    human_judgment: false
  - id: D5
    description: "The outline of a linked row is painted all round in Chrome, Firefox and Safari, in light and dark"
    requirement: "DOCS-05"
    verification: []
    human_judgment: true
    rationale: "Painting of outlines on table rows differs by browser. The automated check reads computed style and boxes in Chrome only, and nobody has looked at Firefox or Safari."
  - id: D6
    description: "A second match the reader moved to stays active when the full-text results join"
    requirement: "DOCS-06"
    verification:
      - kind: e2e
        ref: "apps/docs/scripts/verify-search.mjs#a second match the reader moved to stays active when the pages join"
        status: pass
    human_judgment: false

duration: about 40min of work, not counting the wait at the gate
completed: 2026-12-30
status: complete
---

# Phase 5 Plan 09: Errors from every surface Summary

**The error table has 152 rows over all six surfaces, checked against the sources, and 45 messages printed by real programs, a revoked client's included, each find their row first in the matcher and in the browser.**

## Accomplishments

- Added the doctor, Go, Rust and JavaScript messages to the table, with a source check that fails on a new message without a row.
- Captured 45 messages from a scratch daemon: Go, JavaScript, published Rust 0.0.2, `libs/rust`, the CLI and `gaia doctor`.
- Changed the matcher so that the error's own message is listed before a longer wrapper around it.
- Added browser checks for every capture, the linked row in light and dark, and the table at 390px and 1280px.
- Kept the reader's active match when the full-text results join.

## Task Commits

| Task | Name | Commits |
| ---- | ---- | ------- |
| 1 | Doctor and library errors, checked against their sources | f8abee3 (test), 536152a (feat), 0e9d442 (fix) |
| 2 | Real captured messages find their row | 89a1f97 (test), 6597273 (feat) |
| 3 | The user revoked one scratch client | no commit; a gate |
| 4 | Revoked client, browser, row and width checks | 6180fc4 (test), 8823946 (feat), e419f87 (test) |
| 4 (added) | The active option no longer jumps back | 8604cb9 (test), 182a12e (fix) |

## Task 3, the gate

The user ran `gaia clients revoke paste-revoked` against the scratch daemon and the orchestrator passed on the command's output. No agent ran a revoke. Checked afterwards with all four programs: `paste-revoked` was refused with `client has been revoked`, and `paste-reader` still read.

## TDD Gate Compliance

| Task | RED | GREEN | Record |
| ---- | --- | ----- | ------ |
| 1 | f8abee3 | 536152a | `go test ./internal/errorcatalog/` exit 1, 18 failing tests, `RED_EVIDENCE_OK`, target `TestSyntheticLibraryErrors` ("no library or doctor message is returned") |
| 2 | 89a1f97 | 6597273 | `node --test` exit 1, 15 tests, 5 failing, `RED_EVIDENCE_OK`; 10 captures listed another row first |
| 4 guard | 6180fc4 | 8823946 | exit 1, 16 tests, 2 failing, `RED_EVIDENCE_OK` |
| 4 active option | 8604cb9 | 182a12e | verify-search 83 checks, 1 failed: "got 0, want 1" |

- Task 2: the first evidence record used the default reporter and was rejected as an unsupported format. The valid record (TAP) was made after commit 89a1f97 and before any production edit.
- Task 4: the revoked fixtures were generated before the guard was written. The committed fixture file was restored for the RED run, then the new one was put back.
- Task 4 browser checks in e419f87 passed on their first run; they test what was already built.

## Verification

| Check | Result |
| ----- | ------ |
| `GOWORK=off go -C apps/gaia test -count=1 ./...` | exit 0, 16 packages ok |
| golangci-lint on errorcatalog and docgen | 0 issues |
| `make docs-check-drift` for `troubleshooting` and `generated` | pass |
| `node --test apps/docs/test/error-match.test.mjs` | 16 of 16 pass |
| Task 4 fixture check | 45 fixtures, 6 surfaces |
| `npm --prefix apps/docs test` | 786 tests, 784 pass, 0 fail, 2 skipped |
| `make docs-verify` (built container) | 345 checks, 0 failed |
| `verify-search.mjs` (built container) | 83 checks, 0 failed, three runs in a row |

- Taking out any one of the four revoked fixtures makes `error-match.test.mjs` exit 1.
- Column widths at 1280px: message 241, printed by 92, cause 219, fix 310. No template had to be shortened.
- A new error in the Go, Rust or JavaScript library without a row failed `go test -count=1`; a Rust one also failed the drift job (exit 2). Probes, each removed again:
  - `libs/rust/src/error.rs:51: the rust error "an acceptance probe of rust without a row: {0}" has no row`
  - `libs/js/src/client.ts:402: the js error "an acceptance probe of javascript without a row" has no row`
  - `libs/go/client/client.go:203: the go error "an acceptance probe of go without a row: %d" has no row`

## Deviations from Plan

1. **[Rule 3] `apps/gaia/internal/docgen/errors_test.go`**, outside the plan's files: its synthetic tree needed the three library folders.
2. **[Rule 3] `apps/docs/test/shipped-surfaces.test.mjs`**, outside the plan's files: two exact-phrase entries, because quoted doctor messages that start with "policy access" read as `gaia` commands (0e9d442).
3. **[Rule 1] `apps/docs/scripts/lib/error-match.mjs`**, outside the plan's files: ten captures listed a wrapper row first. The plan says to fix the matcher, not the fixture (6597273).
4. **Added by the orchestrator: `apps/docs/components/error-search.jsx`** and a browser case. A second match the reader had moved to jumped back to the first. The cause is the theme's Loading state on the second delivery. `lib/search-results.mjs` needed no change (182a12e).

## Deletions

- No tracked file was deleted.
- Removed after use: the scratch daemon folder `gaia-05-09.GMpdJx` in the system temporary folder (database, certificates, keys, raw captures, client builds), with its daemon stopped by process id first.
- Removed: the `bin/gaia` build output in the worktree, a temporary browser probe `apps/docs/scripts/_probe.mjs`, and `/tmp/nonexistent`, a copy of the sanitised fixture file that a mistyped command of this run had made.

## Known Stubs

None.

## Open Findings (not fixed)

1. **Cached Go tests miss library changes.** `libs/` is outside the Go module, so `go test ./internal/errorcatalog/` printed `ok (cached)` with a new Rust error in place. `make test`, and CI's test step if its cache is restored, can miss it. The drift job does catch it. `-count=1` in the Makefile would fix it.
2. **The published JavaScript client 0.0.2 cannot connect to an IP address.** With `127.0.0.1` it prints only "Failed to connect before the deadline", because Node refuses an IP address as TLS server name. With `localhost` it works.
3. **No JavaScript row for a wrong path or an unreadable key.** Node prints its own `ENOENT` and `EACCES`, so no fixture exists for these two situations in JavaScript.
4. **`gaia doctor --bundle` passes an unreadable key.** A key with mode 0000 shows `[pass]` for `cert.permissions`.
5. **The generic `permission-denied` row shows as a lower match** for any gRPC `code = PermissionDenied`, because the matcher ignores spaces.
6. **One browser case of the shipped behaviour failed once, in 1 of 10 runs on this branch.** "a match picked before the index answers leaves the box empty" expects a closed panel after the index answers; it got an empty box with the panel shown and the matching error listed. The run used a first attempt at the option fix that was not committed, but this case has one match, so that attempt did nothing here and the path was the same as in the committed code. The cause is not known, and neither is whether it happened before this plan. The docs-site CI job runs this check, so it can fail there.
7. **Firefox and Safari are unchecked** for the row outline (coverage D5). The UI specification holds a fallback rule if Safari paints none.
8. **The width check is measured on macOS only.** The Cause column is 219px against a limit of 200px in macOS Chrome. CI runs the check in Linux Chrome with other fonts, so the margin may not hold there. The script grew from 31 to 83 checks and took 52s here; the CI job allows 20 minutes.

## Self-Check: PASSED

- `apps/docs/test/fixtures/paste-errors.json` exists.
- All ten commits in the table are ancestors of HEAD.
