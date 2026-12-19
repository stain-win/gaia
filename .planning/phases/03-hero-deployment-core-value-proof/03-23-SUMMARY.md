---
phase: 03-hero-deployment-core-value-proof
plan: 23
subsystem: docs
tags: [docs, tests, wr-09, gap-closure]
requires: []
provides:
  - "Compose guide section 8 and deploy/docker/README.md name only real gaia commands"
  - "Command-existence scan over every docs page, deploy README and library README (fences, inline spans, unfenced prose)"
affects: [apps/docs/test/shipped-surfaces.test.mjs, apps/docs/content/deployment/docker-compose.md, deploy/docker/README.md]
tech-stack:
  added: []
  patterns: ["second surface collector for the command check, kept apart from surfaces() so FORBIDDEN stays on the narrow set"]
key-files:
  created: []
  modified:
    - apps/docs/test/shipped-surfaces.test.mjs
    - apps/docs/content/deployment/docker-compose.md
    - deploy/docker/README.md
key-decisions:
  - "Unfenced prose is scanned too: a bare `docker compose run --rm admin <cmd>` always counts, a bare `gaia <words>` counts only when its first word is a real top-level command"
  - "The two replacement commands are `policy list`, `doctor` (README) and `status`, `policy list`, `clients register` (guide), all present in the generated CLI reference"
requirements-completed: [DOCS-04, INTEG-01]
status: complete
duration: 25min
completed: 2026-12-19
commits: 2
plan_head_before: a17a3a7d1870c427f585f310c30b3c76a3079ff0
plan_head_after: 2e2da0cdc7d7101a414fffafd34b7cbdb69a47bf
actuals:
  tokens: 9000
  tasks: 2
  commits: 2
---

# Phase 3 Plan 23: Real admin commands and a wider no-fake-commands scan Summary

WR-09 is closed: the Compose guide and deploy/docker/README.md no longer tell the reader to run `clients list` and `secrets list` (neither exists), and the static test now resolves every command in 58 shipped files against the generated CLI reference.

## What changed

- `apps/docs/content/deployment/docker-compose.md` section 8: the examples are now `status`, `policy list` and `clients register`.
- `deploy/docker/README.md` Admin commands block: `status` kept; the other two lines are `docker compose run --rm admin policy list` and `docker compose run --rm admin doctor`.
- `apps/docs/test/shipped-surfaces.test.mjs`:
  - `commandSurfaces()` walks every .md/.mdx under `apps/docs/content` (generated reference included), every `README.md` under `deploy/` (found by walk), and `libs/{go,js,rust}/README.md`. The root README.md is not read.
  - `splitCode()` separates fenced blocks, inline code spans and the remaining prose. `spanCommands()` reads a span whose first word is a top-level command as if `gaia` preceded it. `proseCommands()` reads unfenced prose (see Task 2).
  - `checkCommands()` returns the problems and the number of commands resolved. FORBIDDEN and its test still read only `surfaces()`.
  - PROSE gained `gaia subcommand fits your situation` (the generated root help phrase on the CLI index page, mirroring hintAllowlist). Confirmed needed: without it the index page is reported.
  - Fixture tests: the old three-line admin block gives 2 problems and 3 commands resolved; span shapes (`clients list` reported; `status`, `policy list`, `config.yaml`, `secrets` accepted); `splitCode`; bare prose.
  - Real-tree test with floors: 55 files (measured 58) and 320 commands (measured 337).

## RED run (Task 1)

Before the two content fixes, `npm test` failed on the new real-tree test with exactly four problems, in exactly two files:

- `apps/docs/content/deployment/docker-compose.md`: `gaia clients list`, `gaia secrets list` (inline code span)
- `deploy/docker/README.md`: `gaia clients list`, `gaia secrets list` (fenced block)

No other file was reported. After the fix: `npm test` 305 pass, 0 fail.

## Mutation checks (Task 2), none committed

1. A bare line `docker compose run --rm admin secrets list` appended to the prose end of deploy/docker/README.md: the Task 1 scan PASSED it (a gap). Fixed the scan (unfenced prose is now read), re-ran: fails, `deploy/docker/README.md: gaia secrets list is not a command ... in prose`.
2. The same command in a fenced block appended to deploy/docker/README.md: fails, naming `deploy/docker/README.md ... in a fenced block`.
3. ``Run `clients list` to see them.`` appended to apps/docs/content/troubleshooting/index.md: fails, naming `apps/docs/content/troubleshooting/index.md ... in an inline code span`.
4. Both files restored from copies: `npm test` 305 pass, 0 fail; `git diff a17a3a7 -- apps/docs/content/troubleshooting` is empty; the README differs from the base only by the Task 1 change.

## Deviations from Plan

**1. [Rule 2 - Missing critical functionality] Scan also reads unfenced prose.** Found during Task 2: mutation 1 (a bare admin command in README prose) passed the scan as Task 1 specified it, which the plan says to fix in the scan. Added `proseCommands()`, with a first-word guard so sentences like "gaia is a daemon" are not flagged. Commit 2e2da0c. Real-tree floors were measured after this change (337 commands).

Otherwise the plan ran as written.

## Parallel-wave note

The widened scan also read `deploy/ansible/README.md` and `apps/docs/content/deployment/ansible.md` as they exist on the wave base (a17a3a7): both pass. No fake command was found in any file outside this plan. If 03-21 or 03-22 introduce one, the phase-level `npm test` will name the file and line text.

## Known Stubs

None.

## Threat Flags

None. T-03-51 mitigated: every command in every shipped page and README in scope is resolved by the CI test, and mutation-checked.

## Commits

- 05b9ace fix(03-23): name real admin commands and widen the no-fake-commands scan
- 2e2da0c test(03-23): scan unfenced prose too, found by the mutation check

## Self-Check: PASSED

Files and both commits verified present; `apps/docs` `npm test` 305 pass / 0 fail; `git diff a17a3a7 -- apps/docs/content/reference apps/docs/app apps/docs/components` is empty.
