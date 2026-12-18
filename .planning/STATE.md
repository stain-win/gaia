---
gsd_state_version: "1.0"
milestone: v1.0
current_phase: 3
current_phase_name: Hero Deployment & Core-Value Proof
status: planning
stopped_at: Phase 02 complete, ready to plan Phase 3
last_updated: "2026-12-18T14:03:01.695Z"
last_activity: 2026-12-18
last_activity_desc: Phase 02 complete, transitioned to Phase 3
state_head: c2a2ca4ea6b02ef920c2c362228a52b22ca061ef
progress:
  total_phases: 8
  completed_phases: 2
  total_plans: 14
  completed_plans: 7
  percent: 25
milestone_name: milestone
---

# Project State

## Project Reference

See: .planning/PROJECT.md (updated 2026-12-15)

**Core value:** An AI coding agent can wire Gaia into a new project unattended, end to end — register the client, place the certs, add the code — with no human hand-holding.
**Current focus:** Phase 02 — Docs Site & Drift-Proof Reference

## Current Position

Phase: 3 — Hero Deployment & Core-Value Proof
Plan: Not started
Status: Ready to plan
Last activity: 2026-12-18 — Phase 02 complete, transitioned to Phase 3

Progress: [███░░░░░░░] 25%

## Performance Metrics

**Velocity:**

- Total plans completed: 24
- Average duration: —
- Total execution time: 0.0 hours

**By Phase:**

| Phase | Plans | Total | Avg/Plan |
|-------|-------|-------|----------|
| 01 | 8 | - | - |
| 02 | 16 | - | - |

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
- [Phase 1]: No SIGINT/SIGTERM handler in the daemon — accepted as-is by the user 2026-12-15 (UAT 11)

### Pending Todos

See `.planning/todos/pending/`:

- `stale-gaia-binary-shadows-new-commands.md` (major) — an old `gaia` on PATH hides `dev`, `doctor`, `config`
- `register-json-stdout-not-pure-json.md` (major) — `clients register --json` prints a prose line before the JSON
- `daemon-has-no-signal-handler.md` (minor) — optional follow-up to the accepted UAT 11 deviation

### Blockers/Concerns

- [Research] Nextra 4.6.x is confirmed only against Next.js 16.1.x — pin the docs site and do not drift to 16.2.x (affects Phase 2)
- [Research] Pagefind + Nextra static-export edge case tracked at `shuding/nextra#3987` — verify status before Phase 5 search work
- [Research] Generator output quality unverified — review `cobra/doc` and `protoc-gen-doc` markdown before wiring into site nav (affects Phase 2)
- [Research] Cold-start verification scope undecided — is the quickstart smoke test a CI container job or a manual gate? Resolve during Phase 3 planning
- [Research] Skills versioning mechanism undefined — decide the model during Phase 5 (AGENT-07)
- ⚠️ [Phase 1] Pre-existing data race under `go test -race ./daemon/...` (`Status()` vs `Start()` in the doctor test helpers) — deferred, no owning plan (see `01-.../deferred-items.md`)
- ⚠️ [Phase 1] `gaia clients register --json` stdout is not pure JSON — breaks `| jq` for an unattended caller; affects the Phase 3 core-value proof and any Phase 2 reference page documenting `--json`
- ⚠️ [Phase 1] Daemon exits on SIGTERM without the graceful path (no key wipe, no DB close) — this is how systemd/Docker stop services; decide during Phase 3 planning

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

Last session: 2026-12-16T01:19:52.486Z
Stopped at: Phase 02 complete, ready to plan Phase 3
Resume file: .planning/phases/02-docs-site-drift-proof-reference/02-UI-SPEC.md
