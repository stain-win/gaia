---
phase: 05-canonical-source-of-truth
plan: 25
subsystem: docs
tags: [readme, deployment, contributing, core-value-harness, node-test]

# Dependency graph
requires:
  - phase: 05-canonical-source-of-truth
    provides: "the pointer test and its REDUCED table (05-23, 05-24), the deployment pages (05-15), the contributing pages (05-18, 05-20)"
provides:
  - "Five deployment and contributor READMEs of 3 lines each"
  - "harness/core-value/README.md with a short introduction and a link to the overview page"
  - "The rest of apps/docs/README.md on /contributing/docs-site"
affects: [05-26, verification]

actuals:
  tokens: 92000
  basis: touched
  tasks: 2
  commits: 6
plan_head_before: c804f8e5163b6d4fb2d4753beaacda0b14ba34c4
plan_head_after: c860be33330c012ff8b4de2ce7aa960c14ccf3d4

tech-stack:
  added: []
  patterns:
    - "A README that only points at the site is one moved() row of the pointer test"
    - "A README that stays long but links the site gets its own link test, not a row"

key-files:
  created: []
  modified:
    - deploy/docker/README.md
    - deploy/ansible/README.md
    - examples/README.md
    - libs/rust/proto/README.md
    - apps/docs/README.md
    - harness/core-value/README.md
    - scripts/set-release-pins.sh
    - Makefile
    - apps/docs/content/contributing/docs-site.md
    - apps/docs/content/contributing/releasing.md
    - apps/docs/content/deployment/ansible.md
    - apps/docs/test/ansible-rerun.test.mjs
    - apps/docs/test/readme-pointers.test.mjs

key-decisions:
  - "The harness intro keeps D-14 (what the agent sees) and D-15 (both agents must pass): the removed Purpose section was their only full statement, and they are rules of a run"
  - "In the harness Running section, only the tool list, the credentials and the two commands became the link; port, helper image, release tag, binary flag and model pins stay"
  - "sharp has no install script at 0.35.6, so that half of the docs README sentence was not carried"

patterns-established: []

requirements-completed: [DOCS-08]

coverage:
  - id: D1
    description: "The Docker and Ansible deployment READMEs are a title and one pointer sentence"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "apps/docs/test/readme-pointers.test.mjs#deploy/docker/README.md and deploy/ansible/README.md are pointers to the docs site"
        status: pass
    human_judgment: false
  - id: D2
    description: "The check that no text claims a stopped Ansible play changed nothing reads the site page and the role"
    verification:
      - kind: unit
        ref: "apps/docs/test/ansible-rerun.test.mjs#the role and the Ansible page do not claim that a stopped play changed nothing (RO-04)"
        status: pass
      - kind: manual_procedural
        ref: "a 'nothing was changed' line added to the Ansible page made that test fail; restored"
        status: pass
    human_judgment: false
  - id: D3
    description: "The examples, Rust proto and docs site READMEs are a title and one pointer sentence"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "apps/docs/test/readme-pointers.test.mjs#examples/README.md, libs/rust/proto/README.md and apps/docs/README.md are pointers to the docs site"
        status: pass
    human_judgment: false
  - id: D4
    description: "What the docs README held and /contributing/docs-site lacked is on the page"
    requirement: "DOCS-08"
    verification:
      - kind: integration
        ref: "npm --prefix apps/docs test; npm --prefix apps/docs run build"
        status: pass
    human_judgment: true
    rationale: "Whether the page now holds all that mattered in 457 lines is a reading judgment; no test compares the two texts"
  - id: D5
    description: "The harness README has a short introduction and a link for the basic run steps; its rules of a run are unchanged"
    verification:
      - kind: unit
        ref: "apps/docs/test/readme-pointers.test.mjs#the docs links of the harness README are published pages"
        status: pass
      - kind: unit
        ref: "apps/docs/test/harness-page.test.mjs#no page and no raw skill holds one of the names (the plan's prohibition: grading details stay off the site)"
        status: pass
      - kind: other
        ref: "run.sh --verify-freeze (freeze ok); no other harness file changed; 1026 lines; only the Purpose heading is gone"
        status: pass
    human_judgment: true
    rationale: "The harness rules decide the phase's core-value test; a person should read the new introduction"
  - id: D6
    description: "The releasing page, the release script comment and the make help line no longer send a reader to the docs README or understate release-pins"
    verification:
      - kind: other
        ref: "built releasing.html links /contributing/docs-site#moving-a-published-pin-after-a-release and docs-site.html has that id; bash -n; make help"
        status: pass
    human_judgment: false

duration: 12min
completed: 2027-01-02
status: complete
---

# Phase 5 Plan 25: Deployment and contributor READMEs Summary

**Five READMEs are now a title and one link to the site, and the harness README links the overview page for its introduction while its rules of a run stay in the repository.**

## Performance

- **Duration:** about 12 min from the recorded start, which was taken after the required reading
- **Started:** 2027-01-02T11:56:27Z
- **Completed:** 2027-01-02T12:08:48Z (measured after the last content commit)
- **Tasks:** 2
- **Files:** 13 modified, none deleted; 68 lines added, 1071 removed (without `.planning/`)

## Accomplishments

- Both deployment READMEs are pointers, and the Ansible wording check moved to the site page
- The examples, Rust proto and docs site READMEs are pointers
- The rest of the docs site README is on `/contributing/docs-site`
- The harness README is shorter at the top and in Running
- Nothing tracked outside `.planning/` sends a reader to `apps/docs/README.md`

## Task Commits

1. **Task 1:** `25f3fc8` (test), `d5edcad` (feat)
2. **Task 2:** `7a9f34d` (docs: rest of the README to the site), `1a73143` (docs: the cut)
3. **Both, after a review of the result:** `c860be3` (docs: last facts and a harness reference)

Summary commits: `11c2991` and the one that holds this text.

## TDD Gate Compliance

- **RED:** `25f3fc8`. `deploy/docker/README.md` and `deploy/ansible/README.md` are pointers: both failed on their assertion (10 pass, 2 fail). `check tdd-red-evidence` returned `RED_EVIDENCE_OK`. By inspection the target ran and failed for the planned reason: the old headings, 13 code blocks in the Ansible file and no pointer sentence.
- The repointed Ansible test passed at once against the page, as the plan expected; it is not the RED.
- **GREEN:** `d5edcad`. The docs tests passed (812 tests, 810 passed, 2 skipped); after the last commit, 816 tests, 814 passed, 0 failed, 2 skipped.
- **REFACTOR:** none.

## The docs README against the page

Compared text by text, not only by the 05-20 table. The README had changed since that table (Next.js 16.5.3, `postcss` gone from the tooling entry).

Added to `/contributing/docs-site`, each because it was in the README, not on the page and not listed by 05-20 as dropped:

- `make docs-image`, `Dockerfile.docs` and `docker-compose.docs.yml` (also from the Docker README's "Docs site" section)
- an `export` stays above the subshell of a pasted block
- `make guide-binary` stamps the binary with the release tag
- `release-pins` takes `VERSION=x.y.z` and changes nothing when the `REF=` lines disagree
- what a client proof must show
- why zod 4.4 fails (Nextra's `Layout` validation)
- the site does not need `sharp`
- nothing from a request reaches a redirect's `Location`
- a guide page needs at least one `sh` block
- no `go.sum` is committed for the sample app, and what the pin tests catch

Left out beyond the 05-20 list, as detail of the implementation or of one CI file: the names of the build scripts, the `\<name\>` escape, that the drift job never commits and fails on whitespace, and that the CI guide job passes the spec and client in quoted environment variables.

The accepted advisories are the page's list. `npm audit` on 2027-01-02 named only packages that list covers (and their dependents); `sharp` and `postcss` are not among them.

## Harness README

- The sentence "with the commands above" under "The two real runs" pointed at the removed commands; it now names the linked page.
- Removed: the opening description, the `Purpose` section, the tool list, the two credentials and the two command blocks.
- Kept: every other heading and line, including the run details under Running.
- `run.sh --verify-freeze` printed `freeze ok (frozen)` before and after.

## Checks not run

- Live-site check (`verify-site.mjs`): nothing was pushed, so the public site cannot show these changes.
- `make docs-check-drift`: no generated page or its source changed.
- Guide specs: only prose changed on the pages, no `sh` block.
- Harness runner and self tests, and real agent runs: the plan names none, and no script of the harness changed.
- The container image (`make docs-up`): the plan names no image check.

## Decisions Made

- See `key-decisions`. The link text of each pointer is the page title, and each README keeps its old title.

## Deviations from Plan

**1. [Rule 3 - Blocking] The Task 2 check needed `sharp` on the page, and the page no longer had it**
- **Found during:** Task 2
- **Issue:** The Next.js update removed the `sharp` advisory entry from the page, so the plan's `node -e` check exited 1 before any edit. The README still held a sentence on `sharp`.
- **Fix:** Carried the part of that sentence that is true (not needed with unoptimized images) into the `next` entry. It is not a new accepted advisory. "Its install script is skipped" is false now: no package in the lockfile has one.
- **Committed in:** `7a9f34d`

**2. [Rule 1 - Bug] The `make help` line for `release-pins` was out of date**
- **Found during:** Task 2
- **Issue:** It did not name the example downloads or the skill versions. `Makefile` is not in `files_modified`.
- **Fix:** Rewrote the help line and the comment above the target. The harness watches the `Makefile` during a run, so a merge during a run would be reported there.
- **Committed in:** `1a73143`

**3. [Rule 2 - Missing] Two facts of the Ansible README were on no page**
- **Found during:** review after Task 2
- **Issue:** The refusal of a passphrase path that is a symlink or not a regular file, and the `getfacl` check of the Docker ACL. 05-15 counted their sections as covered, so the cut removed the only copy (D-04).
- **Fix:** One sentence for each on `/deployment/ansible`. The refusal was checked in `tasks/passphrase.yml`; the command got `sudo`, as the role keeps `/etc/gaia` closed to other users.
- **Committed in:** `c860be3`

Besides these, the pages under `apps/docs/content/` are outside `files_modified`, as the plan's action and the logged finding from 05-20 ask. `shipped-surfaces.test.mjs` needed no change: its floors still hold.

**Total deviations:** 3 auto-fixed (1 blocking, 1 bug, 1 missing). **Impact:** none on scope.

## Issues Encountered

Found, not fixed, not part of this plan:

1. The root `CLAUDE.md` (lines 385 and 394) sends a reader to the two deployment READMEs for certificate volumes, variables and the role structure. They now only point at the site.
2. `harness/core-value/README.md` says the pages download tag `v0.0.1-rc.17`; `apps/docs/data/release.yaml` says `v0.0.2`.
3. The dev image section of the Docker README is not on the site (05-15 dropped it: the image does not start). `make docker-dev` remains.

## User Setup Required

None - no external service configuration required.

## Known Stubs

None.

## Next Phase Readiness

- The new text of the two contributing pages and the Ansible page is on the public site only after it is built from `main`.
- `DOCS-08` is not marked complete: `requirements.ready-ids` reports it blocked by a sibling plan.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2027-01-02*

## Self-Check: PASSED

The six changed READMEs exist, commits `25f3fc8`, `d5edcad`, `7a9f34d`, `1a73143` and `c860be3` are ancestors of HEAD, and `uat.classify-coverage` read the coverage block (exit 0, no errors).
