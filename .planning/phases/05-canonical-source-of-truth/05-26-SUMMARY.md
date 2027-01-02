---
phase: 05-canonical-source-of-truth
plan: 26
subsystem: docs
tags: [documentation, claude-md, goreleaser, security-rules, pointers]
requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-15 section table, 05-23 verified docs origin, 05-25 reduced READMEs and pointer test"
provides:
  - "No documentation/ folder, and a release archive that builds without it"
  - "A root CLAUDE.md of agent instructions, with its security tables locked by a test"
  - "gaia init names the docs site; a scan for links to removed headings and files"
affects: [phase-05-verification, release-archives]
actuals:
  tokens: 121000
  basis: touched
  tasks: 3
  commits: 7
plan_head_before: 9518a4910e4e7d582eba953bd18d3dff2fed74b8
plan_head_after: 4ef15b9a25476a6006a626d97ea1a0eb3c511b3d
tech-stack:
  added: []
  patterns:
    - "A security table of an instructions file is held cell by cell to a copy in a test"
key-files:
  created:
    - apps/docs/test/claude-md.test.mjs
  modified:
    - CLAUDE.md
    - .claude/CLAUDE.md
    - .goreleaser.yaml
    - apps/docs/test/readme-pointers.test.mjs
    - apps/docs/content/operations/secrets.md
    - apps/docs/content/contributing/releasing.md
    - apps/gaia/cmd/init.go
    - apps/gaia/daemon/doctor.go
key-decisions:
  - "Both security tables and the sentence under each are byte for byte; the rules that sat in the removed plan and architecture text are six bullets under them"
  - "gaia init uses the host the build points at (new daemon.DocsHost), so a DOCS_HOST build names its own site"
  - "Key Packages stays in CLAUDE.md; CI/CD, versioning, quick reference, gRPC table and security model are gone"
requirements-completed: [DOCS-07, DOCS-08]
coverage:
  - id: D1
    description: "documentation/ is gone, and a release archive builds with LICENSE, README.md and the binary"
    requirement: "DOCS-08"
    verification:
      - kind: other
        ref: "goreleaser check; goreleaser release --snapshot --skip=sign,publish; tar -tzf of the Darwin arm64 archive"
        status: pass
    human_judgment: false
  - id: D2
    description: "Every section of the two deleted files is on the site or was left out for a stated reason"
    requirement: "DOCS-08"
    verification: []
    human_judgment: true
    rationale: "Comparing two texts with the pages is a reading judgment; no test does it"
  - id: D3
    description: "The export section says that gaia secrets export drops null characters"
    verification:
      - kind: other
        ref: "temporary daemon test, not committed: GetSecret returned \"a\\x00b\", ListSecretsStream returned \"ab\""
        status: pass
    human_judgment: false
  - id: D4
    description: "CLAUDE.md holds agent instructions only, and both security tables stay"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "apps/docs/test/claude-md.test.mjs"
        status: pass
    human_judgment: true
    rationale: "The test holds the tables and the named rules; whether another rule was lost in 488 removed lines needs a reader"
  - id: D5
    description: "The closing message of gaia init names the docs site"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestInitDocumentationLines"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/docs_host_test.go#TestDocsHost"
        status: pass
    human_judgment: false
  - id: D6
    description: "No tracked file links to a heading a reduced README lost, or names a removed documentation file"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "apps/docs/test/readme-pointers.test.mjs#no tracked file outside .planning/ sends a reader to a heading or a documentation file that is gone"
        status: pass
    human_judgment: false
  - id: D7
    description: "A fresh agent with only the docs origin finds the cause and fix of a locked daemon"
    verification: []
    human_judgment: true
    rationale: "Open: the orchestrator runs it. It is the project's core value and no unit test covers it"
duration: 12min
completed: 2027-01-02
status: complete
---

# Phase 5 Plan 26: Last second home of the documentation, and CLAUDE.md Summary

**`documentation/` is deleted, `CLAUDE.md` went from 796 to 388 lines of agent instructions with its two security tables locked by a test, and `gaia init` names the docs site.**

## Performance

- **Duration:** about 12 min from the recorded start, which was taken after most of the required reading
- **Started:** 2027-01-02T12:16:41Z
- **Completed:** 2027-01-02T12:28:20Z
- **Tasks:** 3

## Deleted Files

- `documentation/technical_documentation.md`
- `documentation/security-and-deploy-review.md`

Nothing else was deleted. Git history keeps both.

## The two files against the 05-15 table

Both were read in full. The pages were spot-checked by text search and by reading the parts named below: `/concepts`, `/operations/secrets`, `/operations/install`, `/operations/tui`, `/operations/audit-logging`, `/deployment/ansible`, `/reference/config`, `/reference/grpc/gaia-admin`, `/reference/clients/*`, `/contributing/building`.

- **One fact was true and on no page:** `gaia secrets export` drops null characters from a value (`apps/gaia/daemon/daemon_secrets.go:396`, the 2026 review's note on `ListSecretsStream`). It is now on `/operations/secrets`, committed before the deletion.
- The package overview, marked "planned" in the table with no owning plan, is on `/contributing/building` ("Where the code is").
- Left out: the review's code notes (`findClientByName` matches an error text, key-loading code is duplicated), its optional follow-ups (SBOM, `go mod verify`), and statements that are no longer true (the updater's checksum-only fallback, the composite key built from a client name).

## CLAUDE.md

- **Word for word:** both security tables, the sentence under each, and everything from the Nx marker to the end (diffed).
- **Added under `## Security rules`:** six bullets with the rules of the removed text: starts locked and mTLS only; unsafe mode only from the command line (`--unsafe` or `gaia dev`), never a config file or environment variable, and no change to other code paths; warning on every unsafe start; no new crypto parameters; the unsafe directory and `certs/` are mode 0700; unlock takes the derivation from the stored version and never tries both (the last two came from a review after the summary's first commit). The removed plan's demand for a visible opt-in in non-interactive builds is held by the second bullet.
- **Corrected against the code:** the command table (every command checked against `gaia --help` and the `AddCommand` calls); `secutil.Wipe` to `secutil.WipeBytes` in the sensitive-data rule; `audit/redact.go` to `audit/redactor.go`; the daemon tests use `t.TempDir()`, not an in-memory database; the daemon's file list; `encrypt.go` holds the key derivation; no "connection pooling".
- **Layout:** `documentation/` gone; `apps/docs/`, `harness/`, `demo/` added.
- **Dropped row:** `make debug_build`, which runs a script in `build/`, a folder git does not track.
- **Removed:** the unsafe-mode plan, client examples, configuration listing, deployment, release, CI/CD and versioning sections, quick reference, component model, data hierarchy, gRPC table and security model.

## Changed in `.claude/CLAUDE.md`

Two lines, made false by this phase: `tonic 0.11` to `tonic 0.14`, `prost 0.12` to `prost 0.14`.

## The five success criteria of the phase

| # | Criterion | Confirmed by |
|---|-----------|--------------|
| 1 | A pasted error finds its troubleshooting row | `verify-search.mjs http://127.0.0.1:8080`: 84 checks, 0 failed; the same against https://stain-win.github.io: 84, 0. Person still open: Safari and Firefox |
| 2 | Search works on the static site with no request leaving its host | the same two runs ("every request went to the served site"); `make docs-verify` 364 checks, 0 failed. Chrome only |
| 3 | `docs/` is gone, its true content is on the site, nothing links back | the user approved the ledger (05-22); `docs/` is absent from the main checkout (checked here); `journal-links.test.mjs` in the docs tests |
| 4 | Root and client READMEs are short pointers | `readme-pointers.test.mjs`; `libs/rust/README.md` names none of `get_status`, `is_unlocked`, `get_namespaces` |
| 5 | Every skill has a version, and a change without a bump is caught | `check-skill-versions.mjs --base origin/main`: the 4 skills keep the rules; `skill-versions.test.mjs` in the docs tests |

Criteria 1 and 2 were also run against the live site, which is built from `main` and does not have this plan's changes yet.

## Full suite

| Command | Outcome |
|---------|---------|
| `make test` | exit 0, all packages ok |
| `go -C apps/gaia test ./cmd/...` | exit 0 |
| `go vet ./...` (apps/gaia) | exit 0 |
| `golangci-lint run ./cmd/... ./daemon/...` | exit 0, 0 issues |
| `npm --prefix apps/docs test` | 823 tests, 821 passed, 0 failed, 2 skipped (PowerShell, `pwsh` is not on PATH) |
| `npm --prefix libs/js test` | 9 of 9 |
| `cargo test --locked` (libs/rust) | exit 0, 2 ignored |
| `check-skill-versions.mjs --base origin/main` | exit 0 |
| `make docs-check-drift` | exit 0, tree clean |
| `npm --prefix apps/docs run build` | exit 0, 77 addresses match the manifest |
| `make docs-up`, `make docs-verify` | exit 0, 364 checks, 0 failed |
| `verify-search.mjs http://127.0.0.1:8080` | 84 checks, 0 failed |
| `verify-site.mjs --static-host` on the live site | 353 checks, 0 failed |
| `goreleaser check`, snapshot release | exit 0 |

`05-VALIDATION.md` names `npm exec nx check-drift docs` and `npm exec nx test docs`. The worktree has no root `package.json`, so the `make` and `npm` commands behind those targets ran instead. `make docs-down` ran after the checks.

## Open human check (not run)

Task 3: give a fresh coding agent only https://stain-win.github.io and the message "gRPC status error: daemon is locked", and ask for the cause and the fix. Expected: it finds the row through `llms.txt` or `/troubleshooting/errors.md` and names the unlock step. It belongs to the orchestrator.

## TDD Gate Compliance

- **RED:** `bbd43ee`. `the two security tables are in the Security rules section, row for row` failed on its comparison; `check tdd-red-evidence` returned `RED_EVIDENCE_OK`. Four of the five tests failed, and the one on sensitive data and generated code passed, as those rules were there before the trim.
- **GREEN:** `3ca65f2`. Both test files passed, 21 of 21. Removing one row of either table made the test fail.
- **REFACTOR:** none.
- Tasks 1 and 3 are not `tdd`. The scan of task 3 passed at once; an added stale link in `Makefile` made it fail, and the file was restored.

## Task Commits

1. **Task 1:** `c2637e3` (docs: the export fact), `5c0d986` (docs: the removal)
2. **Task 2:** `bbd43ee` (test), `3ca65f2` (feat)
3. **Task 3:** `8e96815` (feat)
4. **After review:** `4ef15b9` (fix: two more rules in `CLAUDE.md`)

The count of 7 includes `54cd4d5`, the first commit of this summary.

## Deviations from Plan

**1. [Rule 3 - Blocking] A new exported function for the docs host**
- **Found during:** Task 3
- **Issue:** The host a build points at is the unexported `docsURLHost`; only the default was exported
- **Fix:** `daemon.DocsHost()`, with the validation `docs_url` already used, and two tests
- **Files modified:** `apps/gaia/daemon/doctor.go`, `docs_host_test.go`, `apps/gaia/cmd/init.go`, `init_summary_test.go`
- **Committed in:** `8e96815`

**2. [Rule 1 - Bug] More wrong lines in CLAUDE.md than the plan named**
- **Found during:** Task 2
- **Fix:** listed under "CLAUDE.md"
- **Committed in:** `3ca65f2`

Outside `files_modified`, as the plan's actions ask: `secrets.md` (move before deleting), `releasing.md` (it named `documentation/`).

**Total deviations:** 2 auto-fixed (1 blocking, 1 bug). **Impact:** none on scope.

## Issues Encountered

Found, not fixed, not part of this plan:

1. The Security Boundaries table names `secutil.Wipe`; the functions are `secutil.WipeBytes` and `WipeString`. The row is unchanged.
2. `gaia secrets export` drops null characters without a message. The page now says so; the behavior stands.
3. `make debug_build` and its `make help` line point at an untracked `build/` folder.
4. `.claude/CLAUDE.md` is generated, and its source `.planning/codebase/STACK.md` still says `tonic 0.11`, so a regeneration would bring the old lines back.
5. The Nx section of `CLAUDE.md` says to run tasks through `nx`, which a fresh checkout cannot do without a root `package.json`.

## User Setup Required

None - no external service configuration required.

## Known Stubs

None.

## Next Phase Readiness

- The two page changes are on the public site only after it is built from `main`.
- Open for verification: the agent check above, Safari and Firefox search.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2027-01-02*

## Self-Check: PASSED

`claude-md.test.mjs` and `CLAUDE.md` exist, commits `c2637e3`, `5c0d986`, `bbd43ee`, `3ca65f2` and `8e96815` are ancestors of HEAD, and `uat.classify-coverage` read the coverage block (exit 0).
