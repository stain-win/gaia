---
phase: 05-canonical-source-of-truth
plan: 08
subsystem: docs
tags: [skills, versioning, llms-txt, verify-site, changelog, shell]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-03 (gaia doctor --bundle and the base skill's text for it) and 05-06 (verify-site and the headless Chrome harness)"
provides:
  - "metadata.version 1.0.0 in the four skills, metadata.requires-base in the three language skills"
  - "versionsOf, versionSentencesOf and compareCommandOf in apps/docs/scripts/lib/skills.mjs"
  - "Versions in llms.txt, on the skill pages and on the skills index, a compare command and a changelog per skill page"
affects: [05-28 version check in CI and release script]

actuals:
  tokens: 85572
  tasks: 2
  commits: 4

tech-stack:
  added: []
  patterns:
    - "A skill's version is written only in its header; every surface reads it from there"
    - "A command a page tells the reader to paste is built from the skill list and run from the page's own text by a test"

key-files:
  created: []
  modified:
    - .claude/skills/consuming-gaia-secrets/SKILL.md
    - .claude/skills/consuming-gaia-secrets-go/SKILL.md
    - .claude/skills/consuming-gaia-secrets-rust-actix/SKILL.md
    - .claude/skills/consuming-gaia-secrets-nextjs/SKILL.md
    - apps/docs/scripts/lib/skills.mjs
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/scripts/verify-site.mjs
    - apps/docs/content/skills/index.md
    - apps/docs/content/skills/consuming-gaia-secrets.md
    - apps/docs/content/skills/consuming-gaia-secrets-go.md
    - apps/docs/content/skills/consuming-gaia-secrets-rust-actix.md
    - apps/docs/content/skills/consuming-gaia-secrets-nextjs.md
    - apps/docs/test/skill.test.mjs
    - apps/docs/test/llms.test.mjs
    - apps/docs/test/docs-host.test.mjs

key-decisions:
  - "The build fails on a header without the line `  version: \"x.y.z\"`, because the compare command reads that exact line"
  - "The compare command also exits non-zero when a download succeeds but holds no x.y.z version"
  - "The changelog rule treats every x.0.0 as a major entry except the oldest, 1.0.0, which is the first release and broke nothing"

patterns-established:
  - "verify-site compares a served command with the one built from the checkout and runs nothing that a server sent"

requirements-completed: [AGENT-07]

coverage:
  - id: D1
    description: "Each skill header holds its quoted version, a language skill also the base version it needs, and llms.txt shows the version of each file"
    requirement: "AGENT-07"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-17: a skill header holds name, description and its quoted versions, and nothing else"
        status: pass
      - kind: unit
        ref: "apps/docs/test/llms.test.mjs#D-19: each skill line of llms.txt shows the version that stands in its file"
        status: pass
      - kind: unit
        ref: "apps/docs/test/llms.test.mjs#D-17: a skill header without a quoted x.y.z version fails the build naming the file"
        status: pass
    human_judgment: false
  - id: D2
    description: "The skill pages and the skills index show the version sentences of the skill files"
    requirement: "AGENT-07"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-19: each skill page states the version of its skill file under the title and summary"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-19: each item of the skills index ends with the version of its skill file"
        status: pass
    human_judgment: false
  - id: D3
    description: "One command on the skills index compares installed copies with the published ones and changes no file"
    requirement: "AGENT-07"
    verification:
      - kind: integration
        ref: "apps/docs/test/skill.test.mjs#D-19: the compare command reports each installed copy, fails on a lost download and changes no file (sh, bash, zsh)"
        status: pass
      - kind: e2e
        ref: "node apps/docs/scripts/verify-site.mjs against the built container (317 checks, 0 failed)"
        status: pass
    human_judgment: false
  - id: D4
    description: "Each skill page ends with a changelog, newest first, that starts with the documented first entry"
    requirement: "AGENT-07"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-20: every skill page ends with its changelog, newest first"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-20: the changelog rules accept one entry or many and name each fault"
        status: pass
    human_judgment: false
  - id: D5
    description: "No skill fetches a published skill or compares versions in its own steps"
    requirement: "AGENT-07"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-19: no skill fetches a published skill or compares versions in its own steps"
        status: pass
    human_judgment: false
  - id: D6
    description: "In a 390 px window the compare command scrolls inside its code block, the page does not scroll sideways and the list items wrap"
    verification:
      - kind: manual_procedural
        ref: "Headless Chrome at 390x844 on the built container: page scroll width 390, block 358 of 1111 px and scrollable, no list item or paragraph overflowing; the screenshots of the index and the Go skill page were looked at, the base skill page was measured only"
        status: pass
    human_judgment: false
  - id: D7
    description: "The base skill's page says that gaia doctor --bundle checks the service's certificate folder"
    verification: []
    human_judgment: true
    rationale: "Page wording; no test reads this sentence"

duration: 8min
completed: 2026-12-29
status: complete
plan_head_before: 7ee00e00ebe4c6313a585926302be285cb3e9673
plan_head_after: 48b7906070c6c964aa013619ab253b64a5b3f36c
commits: 4
---

# Phase 05 Plan 08: Skill Versions Summary

**The four skills are at version 1.0.0 in their headers, llms.txt and the skill pages read that version from the files, and one read-only command on the skills index says which installed copies differ.**

## Performance

- **Duration:** about 8 min of work after the reading
- **Started:** 2026-12-29T03:15:47Z (recorded after the orientation)
- **Completed:** 2026-12-29T03:23Z
- **Tasks:** 2
- **Files modified:** 15

## Accomplishments

- Each skill header holds `metadata.version`, each language skill also `metadata.requires-base`. No header has a top-level `version`.
- llms.txt, the skill pages and the skills index show the version of each file.
- `## Check installed versions` on the skills index has one command that prints `<name> installed=<version, none or missing> published=<version or unknown>`.
- Each skill page ends with `## Changelog`.

## Task Commits

1. **Task 1** - `d29262e` (test), `c84c706` (feat)
2. **Task 2** - `1687325` (test), `48b7906` (feat)

## TDD Gate Compliance

Each `test` commit comes before its `feat`. No REFACTOR commit.

| Target | RED failure | Verdict |
|---|---|---|
| `D-19: each skill line of llms.txt shows the version that stands in its file` | the lines carried no version | `RED_EVIDENCE_OK` |
| `D-19: the compare command reports each installed copy, ...` | the skills index had no compare command | `RED_EVIDENCE_OK` |

Semantic assessment: both targets ran and failed on their own assertions. The other new tests of pages and headers failed on assertions in the same runs (5 failures in Task 1, 7 in Task 2).

Two new tests passed from the start. One checks the changelog rules on sample pages, and the rules live in the test file. The other holds the committed skills to "no self-update", which they already met.

One older assertion (`D-21: llms.txt has one line per raw skill`) was not updated in the RED commit and was fixed in `c84c706`.

## Decisions Made

- **Version line.** The reader in `skills.mjs` requires `  version: "x.y.z"` as written. A YAML parse alone does not see whether the value is quoted. `requires-base` is held by the header test, not by the build.
- **Compare command.** It runs in a subshell, writes no file, and keeps of a published copy only a header version line that is `x.y.z`. It strips CR, so a copy checked out with Windows line ends is read.
- **verify-site.** The install check now reads the `sh` blocks that start with `curl `. A second check wants exactly two blocks, the second equal to the compare command. It never runs it.
- **Index text.** Beyond the contract's sentences, the section says what `missing` means and that the command changes no file.

## Deviations from Plan

**1. [Rule 3 - Blocking] A test file outside the plan's list**
- **Found during:** Task 1
- **Issue:** the fixture in `apps/docs/test/docs-host.test.mjs` builds skills without a version, which the build now refuses.
- **Fix:** added `metadata.version` to that fixture.
- **Committed in:** `c84c706`

**2. [Coordinator's note] Sentence on the base skill page**
- `apps/docs/content/skills/consuming-gaia-secrets.md`, "What it teaches", said that the doctor does not cover the mode of the service's own key. It now says that `gaia doctor --bundle <folder>` checks the service's certificate folder, including the mode of its key, and that releases up to 0.0.2 lack the option.
- **Committed in:** `48b7906`

**3. Slightly stricter than the contract**
- The compare command exits non-zero also when a downloaded copy has no readable version, not only when a download fails.

**Total deviations:** 3. No package was added.

## Verification Results

| Check | Result |
|---|---|
| Task 1 `<verify>` command, on the final commit | exit 0 |
| Task 2 `<verify>` command, on the final commit | exit 0 |
| `npm --prefix apps/docs test` | 707 tests, 705 pass, 0 fail, 2 skipped (`pwsh` not on PATH) |
| `verify-site.mjs` against a container built from this tree | 317 checks, 0 failed |
| Compare command under `sh`, `bash`, `zsh` (test), and by hand under `dash` and `zsh -i` | expected lines |
| `out/skills.md` and `llms-full.txt` hold the command as `skills.mjs` yields it | yes |

The container and image were my own (`gaia-docs-05-08`, `gaia-docs:05-08`, a random port) and are removed. `gaia-docs:local` and port 8080 were not used.

Not run: the compare command on Linux or Windows, CI, `verify-search.mjs`, the Go tests and `make docs-check-drift` (no Go file and no generated page changed).

## Issues Encountered

None open. The first full test run of Task 2 failed six tests of `verify-site.test.mjs`, because the new check's failure text held the words "install command". The text was changed before the commit.

## Notes for Later Plans

- **05-28:** `scripts/set-release-pins.sh` rewrites `REF=` in the skills. Under D-18 that edit needs a patch bump and a changelog entry.
- **deferred-items.md:** the 05-03 item about this page's doctor sentence is resolved by `48b7906`. The file is not in this plan's list and was not edited.
- **Contract wording:** the sentence under the command says to run the install command again for each differing line. A project that installed only the base skill sees the other three as `missing`, which also differs.
- Agents other than Claude Code were not checked for how they treat `metadata`.

## Known Stubs

None.

## User Setup Required

None.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

The four task commits are ancestors of HEAD and the coverage block classifies (7 entries, no errors reported).
