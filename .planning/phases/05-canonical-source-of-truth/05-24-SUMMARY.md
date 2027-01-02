---
phase: 05-canonical-source-of-truth
plan: 24
subsystem: docs
tags: [readme, npm, crates-io, pkg-go-dev, node-test]

# Dependency graph
requires:
  - phase: 05-canonical-source-of-truth
    provides: "the pointer test and its REDUCED table (05-23), the client pages and their prose files (05-14, 05-16)"
provides:
  - "Three client library READMEs of 13 lines: sentence, install command, guide link, license"
  - "apps/gaia/README.md of 3 lines that points at the site"
  - "libs/js/QUICKSTART.md removed"
affects: [05-25, release]

actuals:
  tokens: 51726
  basis: touched
  tasks: 2
  commits: 4
plan_head_before: eb0b639a94bab93d796fd2e196eb49b9c2e1e6c0
plan_head_after: f1b24ea9d4225de9082d74fa832d643e8e6f436e

tech-stack:
  added: []
  patterns:
    - "A reduced README row may fix the install command: `command` must equal all that the code block holds"

key-files:
  created: []
  modified:
    - libs/go/README.md
    - libs/js/README.md
    - libs/rust/README.md
    - apps/gaia/README.md
    - apps/docs/test/readme-pointers.test.mjs
    - apps/docs/test/shipped-surfaces.test.mjs
    - apps/docs/data/clients/rust.md
    - apps/docs/data/clients/javascript.md
    - apps/docs/content/reference/clients/rust.md
    - apps/docs/content/reference/clients/javascript.md
  deleted:
    - libs/js/QUICKSTART.md

key-decisions:
  - "The app README links the page by its title, Gaia documentation (UI-SPEC copy), not by its sidebar label Overview"
  - "The License section of a client README is the word MIT without a link, since a relative link may not resolve on a package page"
  - "Only checked facts moved to the client pages; untested claims (Node 14, platform list) were dropped"

requirements-completed: [DOCS-09]

coverage:
  - id: D1
    description: "Each client library README is one sentence, one install command, one guide link and the license, with no API or usage code"
    requirement: "DOCS-09"
    verification:
      - kind: unit
        ref: "apps/docs/test/readme-pointers.test.mjs#libs/go/README.md, libs/rust/README.md and libs/js/README.md are pointers to the docs site"
        status: pass
    human_judgment: false
  - id: D2
    description: "Each install command works as written in an empty project"
    requirement: "DOCS-09"
    verification:
      - kind: manual_procedural
        ref: "go get github.com/stain-win/gaia/libs/go; cargo add gaia-client; npm install @stain-win/gaia-client, each in a new mktemp project, exit 0"
        status: pass
    human_judgment: false
  - id: D3
    description: "The pointer test refuses another package name or a second line in the install command"
    verification:
      - kind: unit
        ref: "apps/docs/test/readme-pointers.test.mjs#another package name or a second line in the install command is refused"
        status: pass
    human_judgment: false
  - id: D4
    description: "libs/js/QUICKSTART.md is gone, apps/gaia/README.md is a pointer, and no test or package manifest expects their old content"
    requirement: "DOCS-09"
    verification:
      - kind: unit
        ref: "npm --prefix apps/docs test (810 tests, 0 failed, 2 skipped); npm pack --dry-run in libs/js"
        status: pass
    human_judgment: false
  - id: D5
    description: "The Rust and JavaScript client pages hold the upgrade note, the require() note and the UNAVAILABLE note"
    verification:
      - kind: manual_procedural
        ref: "probes against the published 0.0.1/0.0.2 packages; make docs-check-drift exit 0"
        status: pass
    human_judgment: false
  - id: D6
    description: "npm, crates.io and pkg.go.dev show the short README and its guide link works from there"
    requirement: "DOCS-09"
    verification: []
    human_judgment: true
    rationale: "npm and crates.io take a new README only with the next release, and nothing was pushed or published"

duration: 4 min
completed: 2027-01-02
status: complete
---

# Phase 5 Plan 24: Library and application READMEs Summary

**The client READMEs went to 13 lines each and the application README to 3, each pinned by the pointer test, and the JavaScript quick start is deleted.**

## Performance

- **Duration:** about 4 min from the recorded start, which was taken after most of the required reading
- **Started:** 2027-01-02T11:37:21Z
- **Completed:** 2027-01-02T11:41:27Z (measured before this summary)
- **Tasks:** 2
- **Files:** 10 modified, 1 deleted; 80 lines added, 1348 removed

## Accomplishments

- The three client READMEs are short pointers with an exact install command
- The pointer test now compares the code block with the command
- `apps/gaia/README.md` is a pointer and `libs/js/QUICKSTART.md` is gone
- Three checked facts moved to the client pages

## The three install commands

Each ran on 2027-01-02 in a new, empty project in a temporary directory, which was removed afterwards.

| Command | Exit | Resolved to |
|---------|------|-------------|
| `go get github.com/stain-win/gaia/libs/go` (after `go mod init`) | 0 | pseudo-version `v0.0.0-20270102110830-2d6054462a83` |
| `cargo add gaia-client` (after `cargo init`) | 0 | `gaia-client = "0.0.2"` |
| `npm install @stain-win/gaia-client` (after `npm init -y`) | 0 | `^0.0.2`, installed 0.0.2, not the older 0.1.0 |

`go get` of the module adds only the `require` line. A program that imports `client` then fails to build with `missing go.sum entry` until `go mod tidy`; after `go mod tidy` it built. So "the command works as written" (D2) is met by the command itself, not by a build that follows it; `/reference/clients/go` shows the same command with no further step. npm warned that the `postinstall` script of `protobufjs` is not yet in `allowScripts`.

## TDD Gate Compliance

- **RED:** `7f667b7`. The three library rows failed on their assertion against the old READMEs (6 pass, 3 fail). `check tdd-red-evidence` returned `RED_EVIDENCE_OK` for `libs/rust/README.md is a pointer to the docs site`; by inspection it failed for the planned reason (old headings, 18 code blocks, no guide link).
- The first run returned `INVALID_RED` (`invalid_record`): node's TAP reporter wrote the array of messages as invalid YAML. The assertion now compares one joined string, and the run was repeated.
- **GREEN:** `6cc3371`. 9 of 9 passed.
- **REFACTOR:** none.

## Task Commits

1. **Task 1:** `7f667b7` (test), `299c468` (docs: facts to the client pages), `6cc3371` (feat)
2. **Task 2:** `f1b24ea` (docs)

## Deleted Files

- `libs/js/QUICKSTART.md`

No package file list named it (`files` in `libs/js/package.json` is `dist`, `proto`, `README.md`). `git grep QUICKSTART` outside `.planning/` finds nothing; the remaining `quickstart.md` hits name the site page `content/quickstart.md`.

## Facts: moved and dropped

Moved to the client pages, each checked first:

- **Upgrading the Rust crate while it is 0.0.x.** The README said to run `cargo add` again. That is false: with `0.0.1` in `Cargo.toml`, both `cargo update` and `cargo add gaia-client` kept `0.0.1`. The page says to name the version, and `cargo add gaia-client@0.0.2` did move it.
- **CommonJS.** `require('@stain-win/gaia-client')` gave `createClient` with the published 0.0.2.
- **`UNAVAILABLE`.** With 0.0.2, `getSecret` after the server stopped rejected with code 14.

Not carried:

- Go "see the `./examples` directory": `libs/go` has no such folder.
- Rust "1.70 or later": wrong, tonic 0.14 needs 1.88, which the site states.
- Node.js >= 14.x: no `engines` field and no test backs it.
- Rust platform list (Linux, macOS, Windows): not verified.
- The Express.js examples: framework wiring.
- The sample programs (`libs/rust/examples`, `libs/js/examples/basic-usage.ts`): repository samples; the integration guides carry runnable examples.
- From the quick start, "Certificate validation failed" is a message `libs/js/src` does not contain; the error table has the certificate rows.

The Go README held nothing that was missing from the site. `apps/gaia/README.md` rests on the section table of 05-15; its ephemeral mode and dev image rows were already recorded there as not carried. Of its Make targets, the site does not name `make build-js-client` (the contributing page builds that library with `npm run build`) or `make docker-dev` (the dev image 05-15 dropped).

## Command floor

`shipped-surfaces.test.mjs` keeps both floors. It now reads 84 files (floor 55) and finds 575 commands (floor 320), down from 615. The only change there is that the deleted file left the two lists.

## Decisions Made

- `[Gaia documentation]` is the link text of the app README: the UI-SPEC asks for the page title; the plan calls the page the Overview, which is its sidebar label.
- Each client README keeps its old title.

## Deviations from Plan

**1. [Rule 1 - Bug] The pointer test's assertion compared an array**
- **Found during:** Task 1 (RED)
- **Issue:** The failing report could not be parsed, so the RED evidence was refused
- **Fix:** Compare the problems joined into one string
- **Files modified:** `apps/docs/test/readme-pointers.test.mjs`
- **Committed in:** `7f667b7`

Besides that, four files outside `files_modified` changed (`apps/docs/data/clients/{rust,javascript}.md` and their generated pages), as the plan's action asks for facts that are on no site page.

**Total deviations:** 1 auto-fixed (1 bug). **Impact:** none on scope.

## Issues Encountered

- `make docs-check-drift` first failed because the untracked `go.work` of the main checkout leaked in; with `GOWORK=off` it passed.
- Not re-run here: the live-site check. The guide links are in `urls.manifest`, which 05-23 checked against the live host.

## User Setup Required

None - no external service configuration required.

## Known Stubs

None.

## Next Phase Readiness

- The new client page text is on the site only after it is built and published from `main`.
- npm and crates.io show the new READMEs only after the next release.
- 05-25 adds its files to `REDUCED`.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2027-01-02*

## Self-Check: PASSED

The changed files exist, `libs/js/QUICKSTART.md` is gone, commits `7f667b7`, `299c468`, `6cc3371` and `f1b24ea` are ancestors of HEAD, and `uat.classify-coverage` read the coverage block (exit 0). `requirements.ready-ids` reported DOCS-09 ready, and it is marked complete.
