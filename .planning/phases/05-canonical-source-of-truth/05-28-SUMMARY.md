---
phase: 05-canonical-source-of-truth
plan: 28
subsystem: docs
tags: [skills, versioning, ci, github-actions, shell, changelog]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-08 (metadata.version and requires-base in the skill headers, the version sentences and the changelog on each skill page)"
provides:
  - "apps/docs/scripts/check-skill-versions.mjs and npm script skills:check-base: the base-commit check of the skill versions"
  - "apps/docs/scripts/lib/skill-interface.mjs: interfaceOf(text), the names a skill depends on"
  - "Two steps in the docs-site job, one for pull requests and one for pushes"
  - "make release-pins raises the patch version of each skill it changes and adds a changelog entry"
affects: [any change to .claude/skills/consuming-gaia-secrets*, releases, 05 verification of success criterion 5]

actuals:
  tokens: 86000
  basis: touched
  tasks: 2
  commits: 7

tech-stack:
  added: []
  patterns:
    - "A script that changes a skill also changes its version on every surface, and a test runs the CI check on the result"

key-files:
  created:
    - apps/docs/scripts/check-skill-versions.mjs
    - apps/docs/scripts/lib/skill-interface.mjs
    - apps/docs/test/skill-versions.test.mjs
  modified:
    - apps/docs/package.json
    - .github/workflows/ci.yml
    - apps/docs/test/ci-workflow.test.mjs
    - scripts/set-release-pins.sh
    - apps/docs/test/release-pin.test.mjs

key-decisions:
  - "The check counts short flags too, outside source listings: D-18 names flags, and gaia clients register -o is one"
  - "A NAME: value entry under environment: or env: counts as an assigned variable, or the four GAIA_* variables of the Compose file would not be seen"
  - "Removing a listed skill is a notice, not a failure: its published URL is already held by urls.manifest, and a failure would make removal impossible"
  - "release-pins checks the version line, the page sentence, the changelog heading and the index item before it changes anything"

patterns-established:
  - "The version check has one argument, --base, and no option, marker or environment variable that turns a rule off"

requirements-completed: [AGENT-07]

coverage:
  - id: D1
    description: "A changed skill without a higher version, or a changed interface without a higher major version, fails the check, which names what changed"
    requirement: "AGENT-07"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill-versions.test.mjs#any changed byte needs a higher version, compared by number"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill-versions.test.mjs#an interface change needs a higher major version, and the message lists what changed"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill-versions.test.mjs#a changed skill needs a changelog entry for its new version on its page"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill-versions.test.mjs#an unknown base ref, or one that starts with a dash, is an error and not a pass"
        status: pass
    human_judgment: false
  - id: D2
    description: "The docs-site job runs the check against the pull request base and against the commit before a push"
    requirement: "AGENT-07"
    verification:
      - kind: unit
        ref: "apps/docs/test/ci-workflow.test.mjs#CI compares the skill versions with the base of a pull request and of a push"
        status: pass
    human_judgment: true
    rationale: "The test reads ci.yml. The two steps have not run on GitHub."
  - id: D3
    description: "release-pins gives each skill it changes a patch version and a changelog entry, a second run changes nothing, and the result passes the check"
    requirement: "AGENT-07"
    verification:
      - kind: integration
        ref: "apps/docs/test/release-pin.test.mjs#release-pins gives each skill it changes a patch version and a changelog entry, and the version check passes"
        status: pass
    human_judgment: false
  - id: D4
    description: "The names counted as a skill's interface are the ones D-18 lists"
    requirement: "AGENT-07"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill-versions.test.mjs#the real skills yield the names they are known to depend on"
        status: pass
    human_judgment: true
    rationale: "Which names break an installed copy is a judgment. A test holds a sample of them, not the whole set."

duration: 14min
completed: 2026-12-29
status: complete
plan_head_before: b1576bd20e5732b70325524fa7cfcd1f4c7d57b8
plan_head_after: 9bc9f97ef9e2eb45a1bc091b53867885d68c753c
commits: 7
---

# Phase 05 Plan 28: Skill Version Check Summary

**CI now refuses a skill change without the right version by comparing the four skills with the base commit, and `make release-pins` raises the version of each skill it changes.**

## Performance

- **Duration:** about 14 min of work after the reading
- **Started:** 2026-12-29T03:44:07Z (recorded after the orientation)
- **Completed:** 2026-12-29T03:57Z
- **Tasks:** 2
- **Files modified:** 8

## Accomplishments

- `check-skill-versions.mjs --base <ref>` holds five rules: a new skill starts at 1.0.0 or higher, a changed byte needs a higher version, a changed interface a higher major, a changed skill a changelog entry, and no `requires-base` is above the base skill's version.
- The `docs-site` job runs it on pull requests and on pushes.
- `make release-pins` moves the header, the page sentence, the index item and the changelog together.
- What the check reads as interface is in `skill-interface.mjs`: the header name, `gaia` commands (also as arguments of the `admin` container), flags, environment variables, file paths and referenced skill names.

## Task Commits

1. **Task 1** - `7fa61c1` (test), `9e01697` (feat), then `67d9de4` (test), `9bc9f97` (fix)
2. **Task 2** - `1d462eb` (test), `0f4c2ad` (feat)

`34c8832` is the first version of this summary, made before the fix.

## TDD Gate Compliance

Each `test` commit comes before its `feat` or `fix`. No REFACTOR commit.

| Target | RED failure | Verdict |
|---|---|---|
| `CI compares the skill versions with the base of a pull request and of a push` | neither step was in `ci.yml` | `RED_EVIDENCE_OK` |
| `release-pins gives each skill it changes a patch version and a changelog entry, ...` | the Go skill stayed at 1.0.0, 1.0.1 was wanted | `RED_EVIDENCE_OK` |
| `a gRPC code that a skill gains needs a patch version only` | the check reported `added variable PERMISSION_DENIED` | `RED_EVIDENCE_OK` |

Semantic assessment: all three targets ran and failed on their own assertions.

For the Task 1 RED run the two new modules were uncommitted empty stubs, so that the rule tests failed on assertions and not on import. Three of the new rule tests passed against the stubs (unchanged tree, capital words, rewrapped prose). In the Task 2 run the eight new or rewritten tests failed.

## Decisions Made

See `key-decisions`. Two more:

- **Interface from code only.** Names are read from fenced blocks and inline code; skill names also from prose. In source listings (`go`, `rust`, `ts`, `toml` and similar) commands, long flags and assigned or `$` variables are read, but not paths, short flags or `environment:` entries.
- **Text from files in messages** has its control characters replaced by `?`.

## Deviations from Plan

**1. [Rule 1 - Bug] A gRPC code in a message was read as a variable**
- **Found during:** review after Task 2
- **Issue:** the first rule counted every indented `NAME:` line outside a source listing, so an indented `PERMISSION_DENIED:` in expected output or a shell comment asked for a new major version. This broke a `<behavior>` line of Task 1, and that line had no case in a temporary repository.
- **Fix:** such a line counts only under `environment:` or `env:`. The case is now a temporary-repository test.
- **Files modified:** `apps/docs/scripts/lib/skill-interface.mjs`, `apps/docs/test/skill-versions.test.mjs`
- **Commits:** `67d9de4`, `9bc9f97`

Also within the planned files:

- Two existing tests in `release-pin.test.mjs` asserted that the `REF=` line was the only change to a skill. They now expect the patch bump too.
- After the first green run the path rules were tightened (a closing HTML tag and a bare `.ts` were read as paths). The case is in `skill-versions.test.mjs`, committed with the implementation.

## What the check does not catch

- A change of meaning that keeps every name (the plan's flagged assumption). A reviewer has to see it.
- A variable that appears only as a string in a source listing, for example `"GAIA_ADDRESS"` in Go or `process.env.GAIA_ADDRESS`. The four `GAIA_*` variables are counted in the base skill, through its Compose file.
- A removed skill: a notice only.

## What it will ask for

D-18 is applied as written, so the major rule will fire often. Replayed over the committed history of the skills with the final rules, the interface changed in 7 of 11 edits of the base skill, 3 of 8 of the Next.js skill, 1 of 8 of the Rust skill and 0 of 6 of the Go skill.

Names that are counted although a reader might not call them interface: flags of `docker`, `tar` and `curl`, shell variables such as `REF` and `T`, and paths in expected output. Adding one needs a new major version.

After a force push the commit before the push is not in the history, so the push step fails once. That is the planned behaviour for an unknown base.

## Verification Results

| Check | Result |
|---|---|
| Task 1 `<verify>` command, on `9bc9f97` | exit 0, 126 tests pass |
| Task 2 `<verify>` command, on `9bc9f97` | exit 0, 51 tests pass |
| `npm --prefix apps/docs test` on `9bc9f97` | 760 tests, 758 pass, 0 fail, 2 skipped (`pwsh` not on PATH) |
| `check-skill-versions.mjs --base origin/main` and `--base b1576bd` | exit 0 |

Not run: the workflow on GitHub, the release script on Linux (GNU sed and mawk), the docs build and container checks (no page or build step changed). No tag was made, nothing was pushed, and the release script ran only on temporary copies.

## Follow-ups outside this plan's files

- `apps/docs/README.md` (around lines 140-150 and 228-231) does not mention `skills:check-base` or that `release-pins` changes skill versions.
- The `make help` line of `release-pins` names the guides and inventories only.
- `REQUIREMENTS.md` was not changed; AGENT-07 is shared with 05-08 and is left to the orchestrator.

## Issues Encountered

None.

## Known Stubs

None.

## User Setup Required

None.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

The six code commits are ancestors of HEAD, the three created files exist and the coverage block classifies with no errors.
