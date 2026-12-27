---
phase: 03-hero-deployment-core-value-proof
plan: 14
subsystem: release
tags: [release, docs, guides, docker-compose, quickstart]
requires:
  - phase: 03-20
    provides: one docs-host value in every build output
provides:
  - a published release the guides pin (v0.0.2)
  - quickstart and Docker Compose guide proven with the real download step
affects: [03-15, core-value harness, phase verification]
tech-stack:
  added: []
  patterns: []
key-files:
  created: []
  modified: []
key-decisions:
  - "The guides were proven against v0.0.2, the tag release.yaml pins now, not the v0.0.1-rc.17 the plan text names"
requirements-completed: [DOCS-02, INTEG-01]
status: complete
completed: 2026-12-27
actuals:
  tasks: 3
  commits: 1
plan_head_before: ac493a6
---

# Plan 03-14: release and unsubstituted guide runs

The release the guides pin exists, and the quickstart and the Docker Compose guide both pass
with their own download blocks fetching the published archive.

## What happened

This plan was not run by one executor. Its tasks were closed by work done outside it, and this
summary records the state checked on `main` at `ac493a6` on 2026-12-27.

- **Task 1 (first-release table):** already done on `main`. `grep -c ': unreleased$'
  apps/docs/data/since.yaml` is 0; `doctor.md` shows `Available since: v0.0.1-rc.17`.
  `npm --prefix apps/docs test` and `make docs-check-drift` exit 0.
- **Task 2 (the user's release):** the user set `DOCS_HOST` to `https://docs.gaia.dev` and
  directed the push and the `v0.0.1-rc.17` tag on 2026-12-20. Later releases `v0.0.1` and
  `v0.0.2` were cut from upstream pull requests. `v0.0.2` is tagged at `ac493a6`, its release
  workflow is green, and it carries the four Linux and Darwin archives and `checksums.txt`.
- **Task 3 (real download):** both runs made on 2026-12-27 against `v0.0.2`.
  - `node apps/docs/scripts/run-guide.mjs quickstart --no-substitute`: `PASS quickstart`, 11/11 blocks.
  - `node apps/docs/scripts/run-guide.mjs deployment-docker-compose --no-substitute`:
    `PASS deployment-docker-compose`, 14/14 blocks. Run with the user's yes, because it rebuilds
    `gaia-hero:local`.

## Deviations

- **Pinned tag moved.** The plan names `v0.0.1-rc.17`. `apps/docs/data/release.yaml` now says
  `v0.0.2`, changed by upstream pull requests (#11 to #13 and the release pin script), not through
  Task 2's resume signal. Task 3's verify command reads the tag from `release.yaml`, so the runs
  used `v0.0.2`. An earlier quickstart pass against rc.17 (2026-12-20) is superseded.
- **No file changes from this plan.** Every file in `files_modified` already had its final content.

## Docker effects of the Compose run

- `gaia-hero:local` rebuilt (c543e441f12e to 4effe3518e0c).
- New image left behind: `gaia-guide-deployment-docker-compose-18a03253-app:latest`.
- No containers or volumes left; no other image changed. The quickstart run changed nothing.

## Open items found while checking

- `TestSelfUnlockFromPassphraseFile` (package `daemon`) fails on this machine, 4 runs of 4, with
  `daemon start interrupted by a shutdown request before the listener was bound`. The test stops
  the daemon as soon as it reports `unlocked`, which is before the listener is bound; `Start`
  returns `ErrStartInterrupted` since #13. CI is green on the same commit. Not fixed here.
- Both core-value harness passes (Codex and Claude, 2026-12-20) predate #11 to #13. #13 tightens
  client access. They are not evidence for the current `main` without a rerun.
