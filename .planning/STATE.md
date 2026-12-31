---
gsd_state_version: "1.0"
milestone: v1.0
current_phase: 05
current_phase_name: Canonical Source of Truth
status: executing
stopped_at: "Phase 05: 25/29 plans done; 05-23 waits for the docs host"
last_updated: "2026-12-31T12:47:34.649Z"
last_activity: 2026-12-29
last_activity_desc: Phase 05 execution started
state_head: 39d7aebc04bd2f399b5560695575acc9ab6db722
progress:
  total_phases: 8
  completed_phases: 4
  total_plans: 20
  completed_plans: 7
  percent: 50
milestone_name: milestone
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-12-28)

**Core value:** An AI coding agent can wire Gaia into a new project unattended, end to end — register the client, place the certs, add the code — with no human hand-holding.
**Current focus:** Phase 05 — Canonical Source of Truth

## Current Position

Phase: 05 (Canonical Source of Truth) — EXECUTING
Plan: 1 of 29
Status: Executing Phase 05
Last activity: 2026-12-29 — Phase 05 execution started

Progress: [█████░░░░░] 50%

## Performance Metrics

**Velocity:**

- Total plans completed: 83
- Average duration: —
- Total execution time: 0.0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 01 | 8 | - | - |
| 02 | 16 | - | - |
| 03 | 46 | - | - |
| 4 | 13 | - | - |

**Recent Trend:**

- Last 5 plans: —
- Trend: —

*Updated after each plan completion*

## Accumulated Context

### Decisions

Decisions are logged in PROJECT.md Key Decisions table.
Recent decisions affecting current work:

- [Roadmap]: PROJECT_MODE is mvp — every phase delivers an end-to-end capability, never a technical layer
- [Roadmap]: Hero-first integration — Docker Compose/systemd built and core-value-tested (INTEG-02) before Go, Rust/Actix, Next.js
- [Roadmap]: MCP sequenced last with its own arc; MCP-01 threat model is a standalone gate phase (Phase 6), never merged into implementation
- [Roadmap]: Phase 7 ships a non-destructive MCP tool surface only; destructive tools do not exist until Phase 8's confirmation and cap exist
- [Roadmap]: Phases 1∥2 and 5∥6 can run concurrently; all other ordering is a hard dependency
- [Phase 1]: Onboarding friction fixed in the product — `--passphrase-file` self-unlock, one-command credential bundle, `gaia doctor`, `gaia config paths`, signposted help
- [Phase 1]: Phase 1 UAT checklist is automated as a spawned-binary suite (`apps/gaia/e2e/uat_test.go`) that runs under `make test`
- [Phase 1]: No SIGINT/SIGTERM handler in the daemon — accepted as-is by the user 2026-12-15 (UAT 11); superseded by Phase 2 (02-02), which added the graceful signal path
- [Phase 2]: CLI, gRPC and config reference is generated from source, committed, and gated in CI (`make docs-check-drift`)
- [Phase 2]: Docs site is a Nextra static export served by a hardened Caddy container; `next` is held at the exact pin 16.1.7
- [Phase 2]: Every page has a `.md` sibling; `llms.txt` comes from the same page list; URLs are locked in `apps/docs/urls.manifest` with redirects
- [Phase 2]: Docs host is provisionally `release-env-only` (default `https://docs.gaia.dev`); the user deferred the decision at UAT 2026-12-18
- [Phase 03]: UI safety gate waived by the user after wave 7 (2026-12-18) for one change: the default meta description string in apps/docs/app/layout.jsx (plan 03-13), a text-only change with no layout effect; no UI-SPEC written for phase 03
- [Phase 03]: Plan 03-30 checkpoint (2026-12-19): user chose approve-full — strengthen the frozen check.sh and put postcheck.sh under FREEZE before the first real agent run; no reason text given; narrowing the lying-wrapper escape was not approved
- [Phase 03]: 2026-12-19: user approved a second unfreeze of harness/core-value/postcheck.sh (verbatim: 'approve the second unfreeze') to fix the gap re-review findings located in the frozen files (GH-04, GH-05, GH-06, GH-08, GH-13, known items a and b), before any real agent run; no reason text given; baked-admin-cert rule not designed or approved
- [Phase 03]: 2026-12-19: user approved a third unfreeze of harness/core-value/postcheck.sh (verbatim: '3rd unfreeze approved'), limited to making the admin-name check (app-identity, finding RH-01) fail on a daemon config style it cannot read, before any real agent run; no reason text given by the user
- [Phase 03]: 2026-12-20: user approved a fourth unfreeze of harness/core-value/check.sh and postcheck.sh (verbatim: 'i approve a fourth unfreeze of check.sh and postcheck.sh'), limited to the two harness findings logged in 03-DEFECTS.md from the first real Codex run (named-volume certificates not inspected; ${HOME} in Compose resolved differently at grading). This is a grader change after a real agent run.
- [Phase 03]: 2026-12-27: user accepted the Codex run's reuse of the host gaia-hero:local image, accepted the recorded 2026-12-20 grader selftest instead of a rerun, and chose to leave harness evidence folders untracked (D-13 override)
- [Phase 03]: 2026-12-27: user read the 2026-12-27 Claude harness transcript and decided that is enough; the Codex transcript was not read by a person (override recorded in 03-VERIFICATION.md)
- [Phase 4]: A revoked client is a stop sign: messages and skills send the reader to the operator before any new name is registered
- [Phase 4]: Every guide runs in CI against the published and the in-repo client library; only a block that exits non-zero can be waived
- [Phase 4]: 2026-12-28: user passed all six UAT items and had the "required CI checks" ruleset created on `main`, with an admin bypass

### Pending Todos

See `.planning/todos/pending/`:

- `stale-gaia-binary-shadows-new-commands.md` (major) — an old `gaia` on PATH hides `dev`, `doctor`, `config`
- `register-json-stdout-not-pure-json.md` (major) — `clients register --json` prints a prose line before the JSON
- `daemon-has-no-signal-handler.md` (minor) — optional follow-up to the accepted UAT 11 deviation
- `bump-client-pins-after-release.md`, `client-proof-examines-rebuilt-image.md`, `phase-04-small-follow-ups.md`, `rust-client-tonic-upgrade.md`, `doctor-misses-open-service-key.md`

### Blockers/Concerns

- [Research] Pagefind + Nextra static-export edge case tracked at `shuding/nextra#3987` — verify status before Phase 5 search work
- [Research] Cold-start verification scope undecided — is the quickstart smoke test a CI container job or a manual gate? Resolve during Phase 3 planning
- [Research] Skills versioning mechanism undefined — decide the model during Phase 5 (AGENT-07)
- ⚠️ [Phase 1] Pre-existing data race under `go test -race ./daemon/...` (`Status()` vs `Start()` in the doctor test helpers) — deferred, no owning plan (see `01-.../deferred-items.md`)
- ⚠️ [Phase 2] Open review findings awaiting a user decision (`02-REVIEW-DISPOSITION.md`): CR-01 (`make clean` deletes tracked `libs/js` and `libs/rust` source) and WR-04 (5 s forced exit after a signal versus the 30 s graceful stop — relevant to Phase 3 systemd/Docker stop behaviour)
- ⚠️ [Phase 4] Revocation covers only the client API: a certificate marked admin, or named in `tls.admin_common_names`, keeps admin access. Recommended as a separate task; relevant to the Phase 6 threat model; no user decision yet
- ⚠️ [Phase 4] GitHub reports dependency alerts in `apps/docs` and `libs/js` (some critical); no owning plan

### Quick Tasks Completed

| # | Description | Date | Commit | Directory |
|---|-------------|------|--------|-----------|
| 261216-1bb | Refresh the TUI splash and overhaul the TUI: one palette, one shared frame, update.go split per screen | 2026-12-16 | 0fd489f | [261216-1bb-refresh-the-tui-splash-screen-and-overha](./quick/261216-1bb-refresh-the-tui-splash-screen-and-overha/) |
| 2 | Fix TUI quitting on q while typing in a form field or list filter | 2026-12-16 | ff89c63 | — |
| 3 | Fix policy list filter: b, esc and enter no longer leave the screen while filtering | 2026-12-16 | c3acb94 | — |
| 4 | Close two content-gate bypasses in apps/docs: GFM parser parity and attribute checks on allowed components | 2026-12-16 | 2e42b94 | — |
| 5 | Fix command injection through git tag names in the build and cross-build Makefile targets | 2026-12-16 | 04c621e | — |
| 6 | Mark --dir on init, setup and rotate-password as dev-only in the CLI reference | 2026-12-16 | 94a5669 | — |
| 7 | Remove prose backslash escapes from the agent .md copies | 2026-12-16 | 17cb126 | — |
| 8 | Harden the docs no-third-party-assets gate after three security reviews (browser-style URL resolution, entity decoding, single-pass CSS reader) | 2026-12-17 | e8116a2 | — |
| 9 | Add a same-site Content-Security-Policy and nosniff header to the docs container (user request; closes review IN-04) | 2026-12-17 | df001f2 | — |
| 10 | Fix private keys reading as mode 0640 on Linux hosts with setfacl (RelaxKeyACLMask now acts only under a default ACL); found by the first CI run of phase 1 tests | 2026-12-17 | e41e633 | — |

## Deferred Items

Items acknowledged and carried forward from previous milestone close:

| Category | Item | Status | Deferred At |
|----------|------|--------|-------------|
| *(none)* | | | |

## Session Continuity

Last session: 2026-12-31T12:47:34.091Z
Stopped at: Phase 05: 25/29 plans done; 05-23 waits for the docs host
Resume file: .planning/phases/05-canonical-source-of-truth/.continue-here.md
