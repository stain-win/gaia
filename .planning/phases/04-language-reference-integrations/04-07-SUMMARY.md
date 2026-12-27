---
phase: 04-language-reference-integrations
plan: 07
subsystem: docs
tags: [agent-skill, docker-compose, troubleshooting, mtls, gaia-doctor]

# Dependency graph
requires:
  - phase: 04-language-reference-integrations (plan 02)
    provides: the earlier wave this plan depends on
  - phase: 04-language-reference-integrations (plan 03)
    provides: the rewritten /troubleshooting/cert.valid page with the revoke-and-register steps
provides:
  - "consuming-gaia-secrets writes compose.my-service.yaml through an executed block"
  - "exact fix and docs link for a locked daemon and for a missing, unreadable or lost certificate"
  - "tests that hold the overlay safety rules and the failure text"
affects: [04-10 and 04-12 language skills, which point to this base skill]

commits: 2
plan_head_before: 009acf54c89a097bb59b51a23f7ab0cac6576ed6
plan_head_after: 3ab458aac7a4f5defe3c2102f2a684aa67d526f2

actuals:
  tokens: 42002
  basis: touched
  tasks: 2
  commits: 2

tech-stack:
  added: []
  patterns:
    - "A service is added to the hero stack with a second Compose file, never by editing compose.yaml"

key-files:
  created: []
  modified:
    - .claude/skills/consuming-gaia-secrets/SKILL.md
    - apps/docs/content/skills/consuming-gaia-secrets.md
    - apps/docs/test/skill.test.mjs

key-decisions:
  - "The doctor exception is worded by command, not by check id: no printed `gaia clients register` is run, with or without --force; a printed chmod is run"
  - "The PERMISSION_DENIED and NOT_FOUND rows got a command and a link too, because the acceptance criterion rejects any fix that only names the problem"
  - "The overlay safety rules are restated in skill.test.mjs; examples.test.mjs does not export them and is outside this plan's files"

requirements-completed: [AGENT-05, INTEG-06]

coverage:
  - id: D1
    description: "An executed block writes compose.my-service.yaml and Compose accepts it; compose.yaml is not edited"
    requirement: "AGENT-05"
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs skill (block SKILL.md:134 ok, PASS skill)"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-19: an executed block writes compose.my-service.yaml and has Compose check it"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-19: the overlay rules reject a wider mount, a created host path, kept capabilities, root and a public port"
        status: pass
    human_judgment: false
  - id: D2
    description: "A locked daemon and a missing or unreadable bundle each have a row with an exact fix and a troubleshooting link"
    requirement: "INTEG-06"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-19: a locked daemon and a missing or unreadable bundle each have a row with a published troubleshooting link"
        status: pass
      - kind: manual_procedural
        ref: "own Compose project: policy set, lock, restart daemon, up --wait daemon (status unlocked), restart my-service"
        status: pass
    human_judgment: true
    rationale: "Tests hold the rows and links. The missing-file and unreadable-key errors were not reproduced here (their texts come from 04-RESEARCH), so whether each fix suits its failure needs a reader."
  - id: D3
    description: "A lost certificate leads to revoke-and-register by link; a register command printed by the doctor is not run; no shell block revokes"
    requirement: "INTEG-06"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-26, D-33: the certificate rows and the doctor steps send a register command to the cert.valid page instead"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-26: no advice pairs --force with replacing a bundle"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-26: no shell block in the skill revokes a client"
        status: pass
    human_judgment: false
  - id: D4
    description: "The skill suggests no wider key mode, no root user and keeps no Compose listing to merge"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-19: the skill suggests no wider key mode and no root user"
        status: pass
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-19: the skill has no Compose listing left to merge by hand"
        status: pass
      - kind: unit
        ref: "apps/docs/test/shipped-surfaces.test.mjs#no shipped surface shows --unsafe, gaia dev or an inline passphrase"
        status: pass
    human_judgment: false
  - id: D5
    description: "The skill's docs page describes the new mount step and failure handling"
    verification: []
    human_judgment: true
    rationale: "No test reads the wording of the 'What it teaches' list."

duration: 12min
completed: 2026-12-27
status: complete
---

# Phase 4 Plan 07: Base skill gaps Summary

**`consuming-gaia-secrets` now mounts a service's bundle with an executed Compose overlay and names an exact fix for a locked daemon and for a missing, unreadable or lost certificate.**

## Performance

- **Duration:** about 12 min
- **Started:** 2026-12-27T21:55:29Z
- **Completed:** 2026-12-27T22:06:38Z
- **Tasks:** 2
- **Files modified:** 3

## Accomplishments

- The mount step is a command: it writes `compose.my-service.yaml` (own bundle only, read-only, no capabilities, no port) and checks it with `docker compose config`.
- The failure table covers a locked daemon and a missing or unreadable bundle, each with a command and a troubleshooting link.
- The `--force` advice is gone. A lost certificate goes to the revoke-and-register steps, revoking stays the operator's decision, and a register command printed by the doctor is not run.
- The skill states the DNS-name rule, what an empty value and a JavaScript deadline mean, and that the doctor does not check the service's own key.
- Eight new tests hold these; the docs suite has 456 passing, none failing or skipped.

## Task Commits

1. **Task 1: Make mounting the bundle a command that runs** - `9595d68` (feat)
2. **Task 2: Exact fixes for the failures an agent will meet** - `3ab458a` (fix)

## Files Created/Modified

- `.claude/skills/consuming-gaia-secrets/SKILL.md` - executed mount step, failure table, doctor exception
- `apps/docs/content/skills/consuming-gaia-secrets.md` - "What it teaches" list
- `apps/docs/test/skill.test.mjs` - overlay, failure-row, revoke, `--force` and weakening rules

## Decisions Made

See `key-decisions` above.

## Verification

- Task 1: `npm test` (451 pass), both binaries, `run-guide.mjs skill` ended in `PASS skill`.
- Task 2: docs build, docs tests (456 pass), both binaries, `run-guide.mjs skill` `PASS skill`, and the old-advice `grep` returned 1. Repeated after the last wording edits.
- `deploy/docker/compose.yaml` has no diff from the plan base.
- Beyond the plan, on a Compose project of this run's own: the overlay built and ran a throwaway `my-service`, which ran as the host user, read its key and could not write to `/creds`; `policy set`, then lock, `restart daemon` (status `unlocked`) and `restart my-service` all succeeded; the doctor passed all five checks.
- Not verified: that `--remove-orphans` removes the service's container (Compose behaviour, not run here).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] The plan's Linux binary command misnames its output here**
- **Issue:** With GNU Make 3.81, `make guide-binary GOOS=linux GOARCH=arm64` writes a Linux binary under the darwin name.
- **Fix:** Ran `make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64 && make guide-binary`. The Makefile is unchanged.

**2. [Rule 3 - Blocking] The main checkout's `go.work` is picked up in the worktree**
- **Fix:** Ran `make` with `GOWORK=off`.

**3. [Rule 3 - Blocking] The worktree had no `apps/docs/node_modules`**
- **Fix:** `npm ci --ignore-scripts` from the committed lockfile. No package was added.

**4. [Rule 2 - Missing critical] Orphan-container warning after adding the overlay**
- **Issue:** Once `my-service` runs, a command naming only `compose.yaml` warns about an orphan container and suggests `--remove-orphans`, which an unattended agent might follow.
- **Fix:** One paragraph in the skill says the warning is expected and not to add the flag.
- **Committed in:** `3ab458a`

---

**Total deviations:** 4 auto-fixed (3 blocking, 1 missing critical).
**Impact on plan:** No change of scope.

## Issues Encountered

- Cleaning up the extra Compose project with `down -v --rmi local` also removed the `gaia-hero:local` image tag, which sibling plans write too. No container was using it (Docker would have refused). The next guide run rebuilt the tag within minutes. A sibling run that found the image missing around 23:05 local time was affected by this.

## Open Items

- The open question from 04-03, where secret values come from after a lost certificate if only Gaia holds them, is not answered in the skill.
- `AGENT-05` and `INTEG-06` are shared with unfinished plans (`requirements.ready-ids` reports both blocked), so `REQUIREMENTS.md` was not marked.
- The `description` line is left to Plan 12, as planned.
- The missing-bundle row is keyed on the client's `no such file or directory` or `ENOENT`. With `create_host_path: false`, a missing bundle directory stops earlier, at Compose, with `bind source path does not exist` (04-RESEARCH), which no row names.

## User Setup Required

None.

## Next Phase Readiness

- The language skills can point to this skill for registration, mounting and failure fixes.

## Self-Check: PASSED

The three modified files and this summary exist, commits `9595d68` and `3ab458a` are ancestors of HEAD, and the coverage block classifies with no errors.
