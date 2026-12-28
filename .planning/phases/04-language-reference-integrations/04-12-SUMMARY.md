---
phase: 04-language-reference-integrations
plan: 12
subsystem: docs
tags: [agent-skill, rust, actix, nextjs, mtls, guide-runner, llms-txt]

requires:
  - phase: 04-09
    provides: "examples/nextjs and the Next.js integration guide"
  - phase: 04-10
    provides: "the skill list, the excerpt rules and the Go skill pattern"
provides:
  - "skills consuming-gaia-secrets-rust-actix and consuming-gaia-secrets-nextjs, their pages, raw URLs and run specs"
  - "a base skill whose description sends Go, Rust/Actix and Next.js connect code to the language skills"
affects: [04-13, "any change to examples/rust-actix or examples/nextjs"]

actuals:
  tokens: 73500
  basis: touched
  tasks: 2
  commits: 3
commits: 3
plan_head_before: be61e9126f2d0a6a26d68860e57dbec8ef55862c
plan_head_after: 86d4013060d2b481a270e816c543a94736368908

tech-stack:
  added: []
  patterns:
    - "A skill description names its own stack or the shared steps; tests keep the four apart"

key-files:
  created:
    - .claude/skills/consuming-gaia-secrets-rust-actix/SKILL.md
    - .claude/skills/consuming-gaia-secrets-nextjs/SKILL.md
    - apps/docs/content/skills/consuming-gaia-secrets-rust-actix.md
    - apps/docs/content/skills/consuming-gaia-secrets-nextjs.md
    - apps/docs/data/guides/skill-rust-actix.yaml
    - apps/docs/data/guides/skill-nextjs.yaml
  modified:
    - .claude/skills/consuming-gaia-secrets/SKILL.md
    - apps/docs/scripts/lib/skills.mjs
    - apps/docs/content/skills/_meta.js
    - apps/docs/content/skills/index.md
    - apps/docs/content/skills/consuming-gaia-secrets.md
    - apps/docs/test/skill.test.mjs
    - apps/docs/urls.manifest
    - deploy/docker/Dockerfile.docs
    - deploy/docker/Dockerfile.docs.dockerignore
    - .claude/CLAUDE.md
    - .planning/PROJECT.md

key-decisions:
  - "The language skills try only the locked-daemon failure; the certificate and key failures are table rows, because their demo blocks would break the base-step and key-mode rules"
  - "The Next.js skill needs no third Compose file: the example overlay has no tmpfs"
  - "The base description keeps a clause for other stacks, so plain Node or other frameworks still find the skill"

requirements-completed: [AGENT-05]

coverage:
  - id: D1
    description: "The Rust/Actix skill takes the base skill's state to a service that answers from my-service, and recovers from a locked daemon"
    requirement: "AGENT-05"
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs skill-rust-actix (published client, final tree: PASS when run alone, after one failure beside another run)"
        status: pass
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs skill-rust-actix --local-libs"
        status: pass
    human_judgment: false
  - id: D2
    description: "The Next.js skill takes the base skill's state to an app whose page and health route answer, and recovers from a locked daemon"
    requirement: "AGENT-05"
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs skill-nextjs (published client)"
        status: pass
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs skill-nextjs --local-libs"
        status: pass
    human_judgment: false
  - id: D3
    description: "Both skills are published at stable URLs, listed in llms.txt, and their listings are excerpts of the examples"
    requirement: "AGENT-05"
    verification:
      - kind: unit
        ref: "npm --prefix apps/docs test (553 pass), including skill.test.mjs and skill-excerpts.test.mjs"
        status: pass
      - kind: other
        ref: "cmp of the four built out/skills/*/skill.md with their sources; four /skill.md lines in out/llms.txt"
        status: pass
    human_judgment: false
  - id: D4
    description: "The base skill's description, overview and Connect section fit the family, and its missing-bundle row covers the messages an agent meets"
    requirement: "AGENT-05"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-19 tests"
        status: pass
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs skill (27/27 blocks)"
        status: pass
    human_judgment: false
  - id: D5
    description: "Two lines of .claude/CLAUDE.md and the PROJECT.md sentence behind the first are up to date"
    verification:
      - kind: other
        ref: "git diff --numstat 7a08ebd -- .claude/CLAUDE.md (2 added, 2 removed); grep -qxF of the new line in both files; grep -ci playground PROJECT.md = 3; table row equals the skill description"
        status: pass
    human_judgment: true
    rationale: "The change to an instruction file rests on D-30 as recorded in 04-CONTEXT.md and relayed by the orchestrator, not on a user message in this session"
  - id: D6
    description: "An agent facing one of the task shapes loads the matching skill and succeeds with it"
    requirement: "AGENT-05"
    verification: []
    human_judgment: true
    rationale: "Which skill loads for a task cannot be tested here; D-23 covers it with hand-started runs at phase verification"

duration: 18min
completed: 2026-12-28
status: complete
---

# Phase 4 Plan 12: Rust/Actix and Next.js skills, and the base skill's trigger Summary

**Two thin agent skills build the Rust/Actix and Next.js references on top of the base skill, run end to end from the hero guide, and the base skill now sends connect code to the three language skills.**

## Performance

- **Duration:** about 18 min
- **Started:** 2026-12-28T14:17:38Z
- **Completed:** 2026-12-28T14:35:55Z
- **Tasks:** 2
- **Files changed:** 17, plus this summary and deferred-items.md

## Accomplishments

- `consuming-gaia-secrets-rust-actix` (219 lines) and `consuming-gaia-secrets-nextjs` (246 lines) are published, listed in `llms.txt` and run by specs `skill-rust-actix` and `skill-nextjs`. The base skill is 345 lines.
- `run-guide.mjs --matrix --json` lists both new specs, each with the published and the local client, so CI runs them.
- The base skill's description names the shared steps and errors; "Connect" links the three language skills first.
- Two lines of `.claude/CLAUDE.md` changed (D-30), and no other line of that file.

## Task Commits

1. **Task 1: The Rust/Actix and Next.js skills** - `d9212c2` (feat); `462547e` (docs: where the whole files behind the listings are)
2. **Task 2: Fit the base skill's trigger to the family** - `86d4013` (feat)

## Guide run times

All on Docker Desktop arm64 with cached image layers. They are not cold CI times.

| Run | Published | `--local-libs` | Published, final tree |
|-----|-----------|----------------|-----------------------|
| skill-rust-actix | 32 s | 54 s | 32 s (failed beside another run), 32 s PASS alone |
| skill-nextjs | 32 s | 79 s | 48 s |
| skill | | | 21 s |

The CI job limit is 30 minutes. A cold run of a whole chain was not measured; plan 04-05 measured 59 s for an uncached build of the Rust example image on this machine. Spec limits: `skill-rust-actix` 1700 s, `skill-nextjs` 1500 s.

## Decisions Made

See `key-decisions` above.

## Deviations from Plan

**1. [Rule 3 - Blocking] Linux guide binary command**
- **Issue:** `make guide-binary GOOS=linux GOARCH=...` misnames its output on this Mac (GNU Make 3.81).
- **Fix:** `make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64`, then `make guide-binary`, with `GOWORK=off`. The Makefile is unchanged.

**2. [Rule 2 - Missing critical] Base skill missing-bundle row**
- **Found during:** Task 2 (carried from 04-07 and the three reference guides)
- **Issue:** no row named `bind source path does not exist` or `that file does not exist`.
- **Fix:** extended the one row, with a different action for a client that was never registered. A test asserts both messages.
- **Committed in:** `86d4013`

**3. [Rule 2 - Missing critical] Where the whole files are**
- **Issue:** both new skills tell an agent with its own code to use the listings, which are excerpts and do not compile on their own.
- **Fix:** each names its example folder and the guide that downloads it.
- **Committed in:** `462547e`

**Also outside the plan's file list:** only `deferred-items.md`.

**Total deviations:** 3 auto-fixed. No new package.

## Issues Encountered

- One of the three published-client runs of `skill-rust-actix` (the final tree, beside the `skill` run) failed at its last block, 32 of 32, with `container ...-my-service-1 exited (1)`, while Compose recreated `init` and `daemon`. It passed when run again alone. The likely cause, not proven, is the shared `gaia-hero:local` tag changing under the run: plan 04-11 wrote it too and, as the orchestrator reports, saw the same recreation in one of its runs. Successful blocks print no output, so their logs cannot show whether they recreated anything. Guide runs on one machine should go one after the other. Logged in `deferred-items.md`.
- Expected failures: the first docs build stopped at `check-urls` with the four new URLs missing from the manifest, before `urls:update`; three new tests failed before the base skill was edited (31 of 34 passed).
- The session's guard on protected files refused the first edit of the base skill's frontmatter and asked for the whole frontmatter block in one edit; it was sent that way.

## Checked with a throwaway Compose project

- A missing bundle folder stops `up` with `invalid mount config for type "bind": bind source path does not exist`; `config --quiet` still passes.
- A folder removed later makes `restart` fail with `no such file or directory`.
- Naming only `compose.yaml` warns about orphan containers, and `--remove-orphans` removes the other file's service. The base skill's advice holds.

## For the user

- `.planning/PROJECT.md` changed too, in one line (the source of `.claude/CLAUDE.md`'s tech-stack line), so a regeneration keeps the new text. Its three other mentions of `playground/web` are history and stay.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- Plan 13 (one install command): each skill page holds exactly one `sh` block, and a test asserts it.
- The docs image was not rebuilt here; its two new lines are checked by `docs-host.test.mjs`.
- D-23 (which skill loads for a task) is still open.
- The base skill's description is repeated in `.claude/CLAUDE.md`; changing it leaves that row stale, and D-30 allows no further edit there.
- The base skill is 345 lines, and each language skill must stay shorter (a test asserts it).
- The recovery block of all three language skills prints no service log when `up --wait` fails, so such a failure shows no cause.

## Self-Check: PASSED
