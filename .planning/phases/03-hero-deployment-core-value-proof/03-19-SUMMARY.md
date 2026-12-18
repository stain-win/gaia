---
phase: 03-hero-deployment-core-value-proof
plan: 19
subsystem: infra
tags: [docker, compose, docs, cleanup]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "Plan 06 reference stack (compose.yaml, Dockerfile.gaia, seed/, app/)"
provides:
  - "deploy/docker/ holds exactly one production Compose stack"
  - "README section 'Reference stack (compose.yaml)' that runs it"
affects: [docs-guides, deployment]

actuals:
  tokens: 3500
  tasks: 1
  commits: 1
plan_head_before: 400975f43585be28baacd0f4db248dc0aa446f28
plan_head_after: 1cc654021cbc8e9ebd0244feb46feb506d92f1f4

tech-stack:
  added: []
  patterns: ["one production stack per deploy directory"]

key-files:
  created: []
  modified:
    - deploy/docker/README.md
    - documentation/security-and-deploy-review.md

key-decisions:
  - "README stays at the dev-image and docs-site sections plus the new reference-stack section; the old numbered production sections are removed"
  - "Passphrase file is created with install -m 0600 /dev/null and edited in an editor, so no passphrase value appears in any command argument or file in the README"

requirements-completed: [INTEG-01]

coverage:
  - id: D1
    description: "The three stale Compose files that call a nonexistent daemon start command are removed from the repository"
    requirement: INTEG-01
    verification:
      - kind: other
        ref: "git ls-files deploy/docker/docker-compose.yml deploy/docker/Dockerfile.daemon deploy/docker/Dockerfile.client (empty)"
        status: pass
    human_judgment: false
  - id: D2
    description: "deploy/docker/README.md documents the reference stack: prerequisites, state directories, 0600 passphrase file, .env, Linux binary, up -d --build, admin commands, stop and restart behaviour"
    requirement: INTEG-01
    verification:
      - kind: other
        ref: "plan 03-19 task 1 automated verify (prints cleanup-ok)"
        status: pass
    human_judgment: true
    rationale: "Whether the README is followable by a reader is a judgment; the README commands were not run end to end by this plan"

duration: 8min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 19: Remove stale Compose files and document the reference stack Summary

**Deleted the three stale Docker files (old compose, daemon and client Dockerfiles) and rewrote `deploy/docker/README.md` around the Plan 06 reference stack, so `deploy/docker/` has one production path.**

## Performance

- **Duration:** 8 min
- **Started:** 2026-12-18T20:22:00Z
- **Completed:** 2026-12-18T20:30:00Z
- **Tasks:** 1
- **Files modified:** 5 (3 deleted, 2 edited)

## Accomplishments
- `git rm` of `deploy/docker/docker-compose.yml`, `deploy/docker/Dockerfile.daemon`, `deploy/docker/Dockerfile.client`. This also ends the "Found multiple config files" warning from Compose.
- New README section "Reference stack (compose.yaml)": prerequisites, `state/{etc,data,creds}`, a 0600 passphrase file outside the directory, `.env` with `GAIA_UID`, `GAIA_GID`, `GAIA_PASSPHRASE_FILE`, the Linux binary in `bin/` (release binary or `make guide-binary`), `docker compose up -d --build`, admin commands through `docker compose run --rm admin`, and stop/restart behaviour (exit within 5 s, `stop_grace_period: 10s`, re-unlock from the secret file). Links to `/deployment/docker-compose`.
- `documentation/security-and-deploy-review.md` finding D4 now names `Dockerfile.gaia` and the reference stack instead of the deleted Dockerfiles.

## Task Commits

1. **Task 1: Remove the stale Compose files and point the README at the reference stack** - `1cc6540` (docs)

**Files deleted by that commit (exactly these three):**
- `deploy/docker/docker-compose.yml`
- `deploy/docker/Dockerfile.daemon`
- `deploy/docker/Dockerfile.client`

## Files Created/Modified
- `deploy/docker/README.md` - production sections replaced by the reference-stack section; dev image and docs site sections unchanged
- `documentation/security-and-deploy-review.md` - D4 wording updated

## Decisions Made
- The README's `.env` is written with `printf` from `id -u`, `id -g` and the passphrase file path only; no passphrase value appears anywhere.
- The README's intro line was changed from "production Docker Compose setup" to "reference stack" to match the new content.

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered
- My first rewrite of the security-review sentence re-used the name `Dockerfile.daemon`, which the plan's verify rejects; reworded to "the original daemon and client Dockerfiles" before committing.
- The historical text in the review's D4 entry still mentions `docker-compose.yml` by name ("the old `docker-compose.yml`") and `apps/docs/test/*.mjs` fixtures use that filename as a string; neither names it as a current file, and the plan's gate does not cover them.

## Verification
- Plan automated verify: printed `cleanup-ok`.
- Acceptance: no tracked stale file; `grep -c 'Reference stack (compose.yaml)'` = 1; `grep -c 'Dockerfile.daemon'` in the security review = 0.
- Not run: the README's commands were not executed against Docker in this plan (the stack itself was exercised by Plan 06).

## Known Stubs

None.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
- `deploy/docker/` is clean; the guide pages (Plan 07 onward) can point at it without a competing stack.

## Self-Check: PASSED
- `deploy/docker/README.md` exists and contains the new section; the three deleted files are absent from `git ls-files`; commit `1cc6540` is an ancestor of HEAD.

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-18*
