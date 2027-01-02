---
phase: 05-canonical-source-of-truth
plan: 23
subsystem: docs
tags: [readme, docs-host, github-pages, node-test]

# Dependency graph
requires:
  - phase: 05-canonical-source-of-truth
    provides: "the README section table (05-15), the install page and its test (05-07), the URL manifest and the live-site checks (05-06)"
provides:
  - "README.md of 23 lines that points at https://stain-win.github.io"
  - "apps/docs/test/readme-pointers.test.mjs, a table of reduced READMEs with their shape and link checks"
affects: [05-24, 05-25]

actuals:
  tokens: 69000
  basis: touched
  tasks: 3
  commits: 2
plan_head_before: 2d6054462a8393064ab7a71c1e97375db9767534
plan_head_after: 201a15b0c76674d9aedcf30a0fe607ae627bedb7

tech-stack:
  added: []
  patterns:
    - "A reduced README is one row of REDUCED: headings, code block count, images, paragraph and docs links"
    - "A docs link must be exactly the default host plus a line of urls.manifest"

key-files:
  created:
    - apps/docs/test/readme-pointers.test.mjs
  modified:
    - README.md
  deleted:
    - apps/docs/test/readme-install.test.mjs

key-decisions:
  - "The docs host is https://stain-win.github.io (GitHub Pages), chosen by the user; no own domain for now"
  - "The shape test also fixes the images, the paragraph and the seven link texts, so a badge or a changed copy fails"

requirements-completed: [DOCS-08, DOCS-09]

coverage:
  - id: D1
    description: "One docs host is named in the code, skills, examples and generated data, and it is the live one"
    verification:
      - kind: integration
        ref: "go test ./daemon/... ./cmd/...; docs-check-drift for content and generated; npm --prefix apps/docs test; check-skill-versions.mjs --base origin/main; the three examples' tests"
        status: pass
      - kind: e2e
        ref: "verify-site.mjs --static-host https://stain-win.github.io (353 checks, 0 failed); verify-search.mjs https://stain-win.github.io (84 checks, 0 failed)"
        status: pass
    human_judgment: false
  - id: D2
    description: "The root README is the logo, the name, the demo GIF, one paragraph, seven docs links and the license, with no code block"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "apps/docs/test/readme-pointers.test.mjs#README.md is a pointer to the docs site"
        status: pass
    human_judgment: false
  - id: D3
    description: "Every reduced README is checked for foreign or dead links, badges, extra code blocks and extra headings"
    verification:
      - kind: unit
        ref: "apps/docs/test/readme-pointers.test.mjs#a link that is not the docs host followed by a published path is refused (and the three tests beside it)"
        status: pass
    human_judgment: false
  - id: D4
    description: "On GitHub the logo and the demo GIF show, and each of the seven links opens its page"
    requirement: "DOCS-08"
    verification: []
    human_judgment: true
    rationale: "GitHub's rendering of the pushed branch cannot be run from here; nothing was pushed"

duration: 7 min
completed: 2027-01-02
status: complete
---

# Phase 5 Plan 23: Docs host and root README Summary

**The root README went from 2045 lines to 23 lines that link seven pages on https://stain-win.github.io, and a test now refuses any other docs link.**

## Performance

- **Duration:** about 7 min of measured execution, after the required reading
- **Started:** 2027-01-02T11:15:40Z
- **Completed:** 2027-01-02T11:21:28Z (measured before this summary)
- **Tasks:** 3 (one answered by the user, one verified only, one executed)
- **Files changed:** 3

`requirements-completed` is copied from the plan as the template requires. Neither ID is complete: `requirements.ready-ids` reports DOCS-08 and DOCS-09 as blocked by sibling plans, so REQUIREMENTS.md is unchanged. DOCS-09 (the library READMEs) is not part of this plan's work.

## Accomplishments

- The default docs host is confirmed as one and live (Task 2 needed no change)
- The root README is a short pointer
- `readme-pointers.test.mjs` checks the shape and links of every README in its table

## Task 1: the docs host (blocking-human, answered)

The user answered in the orchestrator's conversation on 2027-01-02: "skip the docs site for now, no domain still, pause it, use github pages for now", then "yes, create the repository and publish the docs there", then "yes, continue phase 05", with https://stain-win.github.io as the docs address. The orchestrator set the repository variable `DOCS_HOST` to that origin and ran both live checks. This run repeated them:

- `verify-site.mjs --static-host https://stain-win.github.io`: 353 checks, 0 failed
- `verify-search.mjs https://stain-win.github.io`: 84 checks, 0 failed

The task's literal verification, `verify-site` without `--static-host`, fails 11 checks there (orchestrator's run, not repeated): response headers, `Accept` negotiation and trailing slashes, which GitHub Pages cannot do. The user was told. The task's acceptance criterion is therefore met only in the static-host form.

## Task 2: one default host (no change)

Done on `main` by commit `18aa4f0` (pull request 19). Checked here:

- `go -C apps/gaia test ./daemon/... ./cmd/...` passed (`GOWORK=off`)
- `npm --prefix apps/docs test`: 803 tests, 801 passed, 0 failed, 2 skipped (PowerShell tests, `pwsh` is not on PATH)
- `make docs-check-drift` for `apps/docs/content` and `apps/docs/generated`: exit 0
- `check-skill-versions.mjs --base origin/main`: the 4 skills keep the version rules; all are at 1.0.1
- The examples' tests: Go passed, Next.js 13 of 13, Rust 18 of 18
- `apps/docs/generated/site.json` and `daemon.DefaultDocsHost` name https://stain-win.github.io

`git grep` finds `docs.gaia.dev` in no tracked file outside `.planning/` (42 files there still name it, as history). No test uses it as a sample.

## Task 3: the README

Precondition: every `#`, `##` and `###` heading of the old README has a row in the 05-15 table (`### Features` occurs twice and has one row key). The table has no rows for the 38 `####` headings; each sits under a `###` row. The 17 rows marked "planned" have their pages now: `/contributing/building` (source build, tools, client library builds, sending a change, reporting issues, recording the demo) and `/reference/clients/*` with the integration guides.

The `####` content was sampled, not checked line by line. Seen on the site: the TUI's state display, menus, Settings screen and keys (`/operations/tui`), and the environment loading of the three client libraries (`/reference/clients/*`). Not found: the "Express.js Integration" example, which is framework wiring and not a fact about Gaia, and the TUI's bar for status messages. The others rest on the 05-15 row above them. "Areas for Contribution" is not carried.

Three known errors of the old README (shared secrets under `common`, TUI masking, `gaia exec` replacing the process) left with the sections that held them. The fourth item of the note, the wrong CLI list, is in the root `CLAUDE.md`, not in the README: the old README names no `gaia secrets add`, `get`, `delete` or `list` and no `gaia clients list`. It still stands. The claims that remain were checked: the licence is MIT (`LICENSE`), the demo tape shows the CLI and the TUI, and the paragraph is the fixed copy of the UI contract. "Secrets encrypted at rest" refers to the values; names and policies are stored in clear, which `/concepts` states.

## TDD Gate Compliance

- **RED:** `41fa7ff`. `README.md is a pointer to the docs site` failed on its assertion (old headings, 82 code blocks, badge images); the four checker tests passed. `check tdd-red-evidence` returned `RED_EVIDENCE_OK`.
- **GREEN:** `201a15b`. 5 of 5 pass.
- **REFACTOR:** none.
- Task 2 was marked `tdd="true"` and changed nothing, so it has no commits.

## Task Commits

1. **Task 1:** no commit (user decision)
2. **Task 2:** no commit (already on `main`)
3. **Task 3:** `41fa7ff` (test), `201a15b` (feat)

## Decisions Made

- The test fixes the images, the paragraph and the seven links besides the headings and code block count the plan asked for.
- `readme-install.test.mjs` is deleted. Its download, PowerShell and archive-name cases are in `install-page.test.mjs`. Its handling of the `releases?per_page=1` tag lookup has no counterpart: the install page pins the tag and does no lookup.
- `shipped-surfaces.test.mjs` needed no change: the command count fell from 699 to 615 (the old README held 84), above its floor of 320.

## Deviations from Plan

No change beyond the plan's files. Two criteria are met in a narrower form than written:

- Task 1's check passed only with `--static-host`, as described above.
- "Every heading of the old README is accounted for in 05-15-SUMMARY.md" holds for `#` to `###`. The 38 `####` headings have no row of their own.

## Issues Encountered

Found, not fixed, not part of this plan:

1. The root `CLAUDE.md` command table is wrong: `gaia secrets` has only `import` and `export`, and there is no `gaia clients list`.
2. The release archive packs `README.md` without `gaia_logo_transparent.png` or `demo/`, so both images are broken inside an archive. It was so before; the links are now absolute.

## User Setup Required

The plan's `user_setup` (a docs host that only the user can provide) is done: the user chose GitHub Pages in place of the plan's own-server setup, and the orchestrator set `DOCS_HOST` to `https://stain-win.github.io`. Nothing is left to configure for this plan. No `05-USER-SETUP.md` was written.

## Known Stubs

None.

## Human Check Still Open

Open the repository page on GitHub from the pushed branch: the logo and the demo GIF show, and each of the seven links opens its page. The live check fetched all seven pages.

## Next Phase Readiness

05-24 and 05-25 add their files to `REDUCED` in `apps/docs/test/readme-pointers.test.mjs`. A pointer with an install command sets `codeBlocks: 1`. The link check wants every docs link in the file listed in `links`. Each further README cut lowers the command count in `shipped-surfaces.test.mjs` (615 now, floor 320).

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2027-01-02*

## Self-Check: PASSED

`README.md` and `readme-pointers.test.mjs` exist, `readme-install.test.mjs` is gone, commits `41fa7ff` and `201a15b` are ancestors of HEAD, and `uat.classify-coverage` read the coverage block (exit 0).
