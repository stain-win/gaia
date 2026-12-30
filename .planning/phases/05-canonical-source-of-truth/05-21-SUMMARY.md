---
phase: 05-canonical-source-of-truth
plan: 21
subsystem: docs
tags: [journal-ledger, docs-tests, tdd, repository-hygiene]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-10 to 05-13 and 05-17 to 05-19: seven ledger fragments and the pages they name"
provides:
  - "05-JOURNAL-LEDGER.md: one checked line for each of the 100 journal files, for the review in 05-22"
  - "apps/docs/test/journal-links.test.mjs: no tracked file outside .planning/ may name a journal file"
  - ".idea/copilotDiffState.xml removed from the index"
affects: [05-22]

actuals:
  tokens: 98000
  basis: touched
  tasks: 2
  commits: 5
plan_head_before: f48e8c5203eda50cfa55bf9409d93f1cff0265b3
plan_head_after: 4254a3b59dc146d8d68b709363f59bad5dc59c8b

tech-stack:
  added: []
  patterns:
    - "A test that searches the repository reports path and line number only, never the matched line"

key-files:
  created:
    - .planning/phases/05-canonical-source-of-truth/05-JOURNAL-LEDGER.md
    - apps/docs/test/journal-links.test.mjs
    - apps/docs/test/fixtures/journal-files.txt
  modified:
    - apps/docs/content/operations/tui.md

key-decisions:
  - "The ledger lists above its table what is on no page of the site, so that the approval of the deletion sees it"
  - "One outcome changed, from covered to moved, and no page a line names; nine reasons were restated"
  - "The journal-link finder does not match the end of a longer folder name, and reads the target of a symlink"

patterns-established: []

requirements-completed: [DOCS-07]

coverage:
  - id: D1
    description: "One ledger with exactly one line for each of the 100 journal files, with outcome, page and reason"
    requirement: "DOCS-07"
    verification:
      - kind: other
        ref: "the plan's diff of the journal file list against the ledger rows, and a one-off check of rows, pages, manifest, redirects and page sources"
        status: pass
    human_judgment: true
    rationale: "Whether each outcome is right is what the user approves before the journal is deleted (D-09); the journal files were not read in full here"
  - id: D2
    description: "A docs test that fails when a tracked file outside .planning/ names a journal file"
    requirement: "DOCS-07"
    verification:
      - kind: unit
        ref: "apps/docs/test/journal-links.test.mjs#no tracked file outside .planning/ names a journal file"
        status: pass
    human_judgment: false
  - id: D3
    description: "The IDE state file that held journal text is no longer tracked"
    requirement: "DOCS-07"
    verification:
      - kind: other
        ref: "test -z \"$(git ls-files .idea/copilotDiffState.xml)\""
        status: pass
    human_judgment: false

duration: about 12min
completed: 2026-12-30
status: complete
---

# Phase 5 Plan 21: The journal ledger and the link test Summary

**One ledger of 100 checked lines (26 moved, 20 covered, 54 dropped) is ready for the user's review, and a docs test now keeps tracked files free of links to the journal.**

## Performance

- **Duration:** about 12 min to the last task commit
- **Started:** 2026-12-30T21:00:12Z
- **Completed:** 2026-12-30T21:11Z
- **Tasks:** 2 of 2
- **Files:** 4 created or changed, 8 removed from the index, plus this summary

## Accomplishments

- `05-JOURNAL-LEDGER.md` replaces the seven fragments.
- A permanent test with the 100 file names as its fixture.
- `.idea/copilotDiffState.xml` is out of the index.

## Task Commits

1. **Task 1: assemble and check the ledger** - `dc4589b` (docs)
2. **Task 2, RED: the link test** - `b95e7fa` (test)
3. **Task 2, GREEN: stop tracking the IDE state file** - `5747fa7` (fix)

After the first summary (`4003318`), `4254a3b` (docs) wrote into the ledger how far it was checked and relabelled one line.

## Deleted from the index

All under `.planning/phases/05-canonical-source-of-truth/journal-ledger/`, joined into the ledger (`dc4589b`):
`clients.md`, `config-misc.md`, `exec-import.md`, `policy.md`, `release-ci.md`, `rust-build.md`, `tui.md`.

`.idea/copilotDiffState.xml` (`5747fa7`), with `git rm --cached`. It stays on disk in this worktree and `.idea/.gitignore` ignores it. Counted by pattern, it holds no private key, no token, no assigned password and no home path. None of its content was printed.

## How far the ledger was checked

- The count: 100 files, 100 rows, each file once, in both directions.
- All 46 `moved` and `covered` lines: the page has a source file, is in `urls.manifest` and is not redirected, and what the line says about the page was compared with the page text. No line names an anchor.
- The journal side of those 46 lines: the headings of each file, and single sections where a heading suggested something the page might lack. **The files were not read in full.**
- The 54 `dropped` lines were not checked again.
- Reasons: no quoted text, address, host name or home path by pattern search, and read through.
- A pattern scan of the journal for keys and tokens found no real credential. The one key-shaped match, in `ECDSA_MIGRATION.md`, is an elided placeholder.

## Lines corrected

`TUI_ACTUAL_WORKING_FIXES.md` went from `covered` to `moved`, because its page gained a sentence in this plan (below). No line names another page than before. Nine reasons were restated.

| File | What was wrong in the reason |
|------|------------------------------|
| `BULK_IMPORT_EXPORT_FEATURE.md` | did not say that its gpg recipe is nowhere on the site |
| `CERTIFICATE_ECDSA_STANDARDIZATION.md` | said the migration steps fail because a name cannot be registered again; they register a new name |
| `EXEC_COMMAND_COMPLETE_SUMMARY.md` | counted its Docker recipe as neither on the page nor left out |
| `GAIA_EXEC_GUIDE.md` | did not say that its Docker and systemd recipes are left out |
| `IMPORT_EXPORT_QUICK_REF.md` | said all backup recipes keep clear-text files; the gpg one does not |
| `NPM_PUBLISHING_SETUP.md` | did not say that publishing by hand is left out |
| `RUST_CI_PROTO_AUTOMATION.md` | written before the releasing page existed |
| `RUST_CRATE_PUBLISHING_SETUP.md` | written as work still to do |
| `RUST_RELEASE_CHECKLIST.md` | written as work still to do |

One page was corrected for `TUI_ACTUAL_WORKING_FIXES.md`: its line says that the status **and the menu** follow the daemon without a restart, and `operations/tui.md` said so only of the status. The sentence added there was checked in `apps/gaia/tui/update.go` (a status update rebuilds the main menu), not on a running TUI.

## The three defects fixed since the older lines

No ledger line names 422aa1a, fff1617 or 83ca8a6, and a search for their subjects (the TUI overwriting files, a wrong passphrase, `make clean`) finds no line that rests on the old behaviour.

## Value found nowhere on the site

Also listed in the ledger itself, above the table.

1. Encrypting an export with gpg and importing it again. Not tried against the code.
2. Publishing a client library by hand when the release workflow cannot.
3. `gaia exec` as a Docker entrypoint or systemd service: left out on purpose, since it passes no signals on.
4. The findings of `PROJECT_CHECKUP_2026_01_31.md` and `code_review.md`, both `dropped` as work on the code. They were not checked against the current code here.

## TDD Gate Compliance

- **RED** (`b95e7fa`): `node --test --test-reporter=tap apps/docs/test/journal-links.test.mjs` exited 1; 2 tests passed, `no tracked file outside .planning/ names a journal file` failed on its assertion with one place, `.idea/copilotDiffState.xml:26`. `check tdd-red-evidence` returned `RED_EVIDENCE_OK`. Semantic assessment: the target ran and failed for the planned reason.
- **GREEN** (`5747fa7`): the same command, 3 of 3 pass.
- **REFACTOR:** none.

The other two tests pass from the start: the fixture and the finder are part of the test file.

## Verification

- Task 1 `<verify>`: exit 0.
- Task 2 `<verify>`: exit 0.
- Acceptance: with the IDE state file added back to the index, the test exits 1 and names it. The file was removed from the index again.
- `npm --prefix apps/docs run build`: exit 0, 77 published URLs match the manifest.
- `npm --prefix apps/docs test`: 796 tests, 794 pass, 0 fail, 2 skipped.
- Not run: `make docs-check-drift`, the Go tests (no Go file changed), the docs container.

## Decisions Made

The three in the frontmatter.

## Deviations from Plan

**1. [Rule 1 - Bug] The TUI page lacked part of what a ledger line claimed for it**
- **Found during:** Task 1
- **Fix:** one sentence in `apps/docs/content/operations/tui.md`, which is not in `files_modified`
- **Committed in:** `dc4589b`

**Added beyond the plan:** the ledger has a section `What is not on the site` between the totals and the table.

**Total deviations:** 1 auto-fixed. **Impact:** no code changed.

## Issues Encountered

- Merging `5747fa7` into a checkout that has `.idea/copilotDiffState.xml` removes its copy of the file when the copy is unmodified, and git refuses the merge when it is modified. The main checkout's copy was not checked: a worktree agent may not run git there.
- Outside this plan, low: `troubleshooting/cert.valid` covers a lost client certificate (revoke, then a new name) and has no section on an expired one. Whether `gaia certs create-client` can renew one for a registered name was not run.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

05-22 can put the ledger in front of the user. `DOCS-07` is shared with later plans and is not marked complete. `STATE.md`, `ROADMAP.md` and `REQUIREMENTS.md` were not touched.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-30*

## Self-Check: PASSED

The created files exist, the three commits are ancestors of HEAD, and `uat.classify-coverage` read the coverage block with no errors.
