---
phase: 05-canonical-source-of-truth
plan: 19
subsystem: docs
tags: [docs, nextra, contributing, release, goreleaser, npm, crates, journal-ledger]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-18: the Contributing section and its path check; 05-28: what release-pins does to skill versions; 05-10: the ledger fragment format"
provides:
  - "/contributing/releasing"
  - "journal-ledger/release-ci.md: sixteen journal files"
affects: [05-21, 05-23, 05-25]

actuals:
  tokens: 46491
  tasks: 2
  commits: 4

commits: 4
plan_head_before: 115e0fc7775b820539f6f6f9c25a98388262ab74
plan_head_after: fdd8b53b27da14cb8f2719faf1a72abf0eb77fe3

tech-stack:
  added: []
  patterns: []

key-files:
  created:
    - apps/docs/content/contributing/releasing.md
    - .planning/phases/05-canonical-source-of-truth/journal-ledger/release-ci.md
  modified:
    - apps/docs/content/contributing/index.md
    - apps/docs/content/contributing/_meta.js
    - apps/docs/urls.manifest

key-decisions:
  - "A version must be free on npm and crates.io; the page recommends one above 0.1.0"
  - "The release-pins gap (one versioned link) is a manual step on the page; the script is not in this plan's files"
  - "The Semantic Versioning rule of the journal is kept; only one release step (v0.0.1 to v0.0.2, a patch with fixes) backs it"

requirements-completed: [DOCS-07, DOCS-08]

coverage:
  - id: D1
    description: "Ledger lines for the sixteen release and CI files of the journal"
    requirement: DOCS-07
    verification:
      - kind: other
        ref: "the plan's node check: each of the sixteen files has exactly one line with a valid outcome"
        status: pass
    human_judgment: true
    rationale: "The user approves outcomes and reasons before the journal is deleted"
  - id: D2
    description: "/contributing/releasing is built, in the index, the navigation and the URL manifest"
    requirement: DOCS-08
    verification:
      - kind: integration
        ref: "npm --prefix apps/docs ci, run build, test, and the manifest check of the plan (exit 0)"
        status: pass
    human_judgment: false
  - id: D3
    description: "What the page says about the workflow, failures and withdrawal is right"
    requirement: DOCS-08
    verification: []
    human_judgment: true
    rationale: "Read from the workflow and from documented registry rules; no release was made"

duration: about 6min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 19: Releasing and publishing Summary

**`/contributing/releasing` describes a release from the tag to the archives, the npm package and the crate, including the steps before the tag and what to do when a job fails; the sixteen release and CI files of the journal have ledger lines.**

## Performance

- **Duration:** about 6 min from 05:07Z to 05:13Z; the reading and the trial runs before 05:07Z are not counted
- **Completed:** 2026-12-29
- **Tasks:** 2 of 2
- **Files:** 5 changed, plus this summary

## Accomplishments

- The page covers all four jobs of `release.yml`.
- Ledger: 4 moved, 3 covered, 9 dropped.
- No possible credential was found in the batch (a pattern scan and reading). One file holds a personal home path; it was not copied.

## Task Commits

1. **Task 1: sixteen release and CI files of the journal** - `8e268c3` (docs)
2. **Task 2: Releasing and publishing** - `edb2b6a` (docs), `fdd8b53` (fix: one sentence claimed that a lower version publishes, which was not checked)

The first version of this summary is `c8d7c54`.

## The ledger is at 89 of 100

The must-have "completes all 100" and the Task 1 `<done>` line do **not** hold yet. The seven fragments are six so far: 73 lines before this plan, 16 from it. The other 11 files are the client-library ones, which belong to `journal-ledger/clients.md` (05-17), not in this branch's base.

The two `moved` rows of `rust-build.md` that point here (`RUST_CRATE_PUBLISHING_SETUP.md`, `RUST_RELEASE_CHECKLIST.md`) now hold: the page has the `CARGO_TOKEN` secret, versions from the tag, the checks on crates.io and docs.rs, and yanking. Manual local publishing and editing versions by hand are left out on purpose.

## Journal claims the workflow contradicts

1. npm and the crate are published on every release. Only when `libs/` changed since the previous tag.
2. The npm job needs a stored `NPM_TOKEN`. It uses trusted publishing.
3. The npm job uses Node.js 20 and depends on `release` only. It uses Node 24 and also needs `check-libs-changes`.
4. `Cargo.toml` and `package.json` are edited before a release. The jobs write the version from the tag.
5. Versions in archive names carry a `v`. They do not.
6. With versions from the tag, a publish can no longer collide with an existing version. npm already holds 0.1.0.
7. A release can be tried with a test tag that is deleted afterwards. Every tag that starts with `v` publishes, and deleting it unpublishes nothing.
8. The libraries are always released together with the same version as the binaries. They are skipped when `libs/` did not change.
9. The builds are reproducible. The build date is built into the binary.
10. A local snapshot build is `goreleaser release --snapshot --clean`. The configuration now signs with cosign, so the page adds `--skip=sign` (the form without it was not run).

## What was checked, and how

**Run in a scratch clone of the base commit** (deleted afterwards):

| Command | Result |
|---|---|
| `make release-pins VERSION=0.0.3` | exit 0, 19 files changed |
| `check-skill-versions.mjs --base HEAD~1` after it | exit 0 |
| `npm --prefix apps/docs test` after it | **exit 1**, 1 failure: the Ansible page does not link the defaults file of its own release |
| the same after changing that link by hand | exit 0, 776 pass, 2 skipped |
| the `unreleased` entry of `since.yaml` set to `v0.0.3`, `make docs-generate`, docs tests | exit 0; one reference page changed |
| `make docs-check-drift` after the pins | exit 0 (a first run failed only on a `node_modules` link I had put in the clone) |
| `goreleaser release --snapshot --clean --skip=sign` (`GOWORK=off`, `GOPROXY=off`, `DOCS_HOST=https://docs.example.test`, no GitHub token) | exit 0, six archives and `checksums.txt` |

Also run in the worktree: `goreleaser check`, the `git diff` command of the Tag section, `npm view` and `cargo info` (reads of the registries).

**Read from the workflow, not run:** what each job does, the skip rule, the pre-release tag on npm.

**Only a real release or the user can show:** that npm's trusted publisher is set, that `CARGO_TOKEN` is valid, that `DOCS_HOST` is set, signing in CI, what a re-run does after a partial GitHub release, and that "Re-run failed jobs" runs the skipped library jobs. `npm deprecate` and `cargo yank` were not run.

`release.yml` is unchanged since tag `v0.0.2`.

## Verification

- Task 1 `<verify>`: exit 0.
- Task 2 `<verify>`: exit 0, run before two one-sentence wording changes. After the last one (`fdd8b53`) the build and the docs tests were rerun: exit 0, 776 pass, 2 skipped.
- `GOWORK=off make docs-check-drift` on `fdd8b53`: exit 0.
- Before the verify passed, `urls:update` and then the build failed: `urls:update` needs a build output, and the build refuses a page that the manifest does not list.

## Decisions Made

See `key-decisions`. The orchestrator asked that the page say a release needs a higher number than npm's 0.1.0. The page separates the two: a number that is taken fails; a lower free number would leave the older build as the highest on npm.

## Deviations from Plan

None in scope. No file outside the plan's list was changed; `pages-order.test.mjs` did not need the allowed change.

## Findings outside this plan's files

Not fixed and not added to `deferred-items.md`.

- **Medium:** `scripts/set-release-pins.sh` does not move the `blob/v<tag>/` link in `content/deployment/ansible.md`, so the docs tests, and CI, fail on a pins commit. When this is fixed, step 3 of "Before the tag" must go.
- **Medium:** `check-libs-changes` compares with the previous tag whether or not it was released. After a failed publish, or for a final release after a release candidate, the libraries can be silently skipped.
- **Low:** the crate is generated with the runner's `protoc`, not the pinned 29.3; GoReleaser and the Go plugins are unpinned in the release workflow.
- **Note:** one command in `since.yaml` is still `unreleased` (the client revoke command); the next release sets it.

## Known Stubs

None.

## Threat Flags

None. No package was added to any manifest. The page names secrets by name and purpose only (T-05-34).

## User Setup Required

None now. Before the next release, the three repository and registry settings on the page must be in place.

## Next Phase Readiness

- 05-21 needs `journal-ledger/clients.md` from 05-17 for the last 11 files.
- `STATE.md`, `ROADMAP.md`, `REQUIREMENTS.md` and `WINDOWS.md` were not touched.
- Not checked: the served site and phone width (no docs container was started), CI on GitHub.

## Self-Check: PASSED

Both created files and both task commits are present, and the coverage block classifies without errors.
