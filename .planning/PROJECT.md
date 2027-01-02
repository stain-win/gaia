# Gaia

## What This Is

Gaia is a secure, self-hosted, lightweight secret management daemon written in Go — a "toy version of HashiCorp Vault" with a deliberately cherry-picked feature set, built to be easy and fun for a single developer or a small team. It solves the gap for small web projects where Docker secrets are too simple and Vault is huge overkill. The primary interface is an interactive TUI, supplemented by a powerful CLI for scripting and administration.

This milestone is not about new secret-management capabilities. The daemon is functionally mature. This milestone is about **adoption and developer experience**: making Gaia something a teammate — or an AI coding agent — can pick up and wire into a project without a guided tour from the author.

## Core Value

**An AI coding agent can wire Gaia into a new project unattended, end to end** — register the client, place the certs, add the code — with no human hand-holding.

This is the test that decides everything. If an agent gets stuck, a human would have gotten stuck at the same place. Every deliverable in this milestone is instrumental to that one outcome.

## Requirements

### Validated

Inferred from the existing codebase (see `.planning/codebase/`). These are shipped, working, and relied upon.

- ✓ gRPC daemon exposing `GaiaAdmin` (full CRUD) and `GaiaClient` (read-only) services over mTLS — existing
- ✓ AES-256-GCM encryption at rest with scrypt-derived master key, stored in embedded BoltDB — existing
- ✓ Locked/unlocked daemon lifecycle with rate-limited unlock attempts and constant-time passphrase comparison — existing
- ✓ Built-in self-signed CA issuing server certs (RSA-2048) and client certs (ECDSA P-256), with `gaia-admin` OU marker for admin identities — existing
- ✓ Policy-based authorization (`read`/`write`/`delete`/`list` capabilities, glob path matching on `client/namespace/secret`) enforced at the gRPC handler layer — existing
- ✓ Bubbletea interactive TUI as the primary user interface — existing
- ✓ Cobra CLI covering daemon lifecycle, secrets, clients, policy, certs, init, setup, rotate — existing
- ✓ `gaia exec` — inject secrets into a subprocess environment without writing them to disk — existing
- ✓ Bulk secret import/export, including streaming export via `ListSecretsStream` — existing
- ✓ Audit logging with file (JSONL), internal (BoltDB), and webhook backends — existing
- ✓ Client libraries for Go, TypeScript/JavaScript (npm), and Rust (crates.io) — existing
- ✓ Unsafe local dev mode (`--unsafe`) and ephemeral mode, with a sticky database-level flag that cannot be silently promoted to production — existing
- ✓ Memory wiping of sensitive byte slices via `internal/secutil` — existing
- ✓ Release pipeline: GoReleaser cross-builds, npm publish, crates.io publish, sigstore-verifiable checksums — existing
- ✓ Deployment assets: Docker Compose, Ansible playbooks, systemd units — existing
- ✓ mTLS certificate distribution friction removed: `gaia clients register -o <dir> --json` writes the three-file bundle with correct permissions in one command — Phase 1
- ✓ Unattended unlock: `gaia start --passphrase-file` (or `GAIA_PASSPHRASE_FILE`) self-unlocks with no human at a terminal; wrong passphrase exits 3 with no listener bound — Phase 1
- ✓ Entry points signposted: root situation table plus "Use this when:" / "Use instead:" blocks on `init`, `setup`, `start`, `dev`, `certs create-client` — Phase 1
- ✓ Config and file-path discovery: `gaia config paths` reports resolved locations and which layer chose each; `gaia doctor [--json]` diagnoses a broken install with copy-exact remediations — Phase 1
- ✓ Self-hosted docs site serving CLI, gRPC and config reference generated from source (Cobra tree, both protos, config struct): Nextra static export in `apps/docs`, served by a hardened Caddy container (`make docs-up`) — Phase 2
- ✓ Agent-readable documentation output: a flat-markdown `.md` sibling for every page (also via `Accept: text/markdown`), `llms.txt` and `llms-full.txt` built from the same page list, a locked URL manifest with redirects — Phase 2
- ✓ Generated reference cannot drift: CI regenerates it and fails with the stale page named when the committed output differs (`make docs-check-drift`, `Docs drift` job) — Phase 2
- ✓ Docker Compose and systemd deployment guides with certificate volumes and unattended unlock, plus quickstart and concepts pages; every command block runs in CI — Phase 3
- ✓ Working reference integrations for Go, Rust/Actix and Next.js (`examples/{go-service,rust-actix,nextjs}`), each with a guide, startup errors that link to their fix, and CI runs against the published and in-repo client library — Phase 4
- ✓ Agent skills shipped in the repository: `consuming-gaia-secrets` and one per language, confirmed by one headless agent run per language — Phases 3 and 4
- ✓ Client contract is CI-gated: a proto drift check, and a waiver file for planned breaking changes — Phase 4

### Active

Current scope. Hypotheses until shipped and validated against the Core Value test.

- [ ] Docs site as the only source of truth for Gaia: searchable, READMEs reduced to pointers, one troubleshooting table (reference, guides, quickstart and integration pages shipped in Phases 2 to 4)
- [ ] Skills carry an explicit version, and breaking changes require a version bump (the skills themselves shipped in Phases 3 and 4)
- [ ] MCP server exposing full `GaiaAdmin` capability to coding agents, with guardrails: explicit opt-in, admin mTLS cert required, every action audited, confirmation on destructive operations
- [ ] Mine the 100-file `docs/` work journal for anything still true, migrate it into the docs site, then delete the journal
- [ ] Eliminate documentation drift in hand-written docs (generated reference is CI-gated since Phase 2; e.g. the Rust README documents `get_status`, `is_unlocked`, `get_namespaces` — methods marked broken/removed in `client_libs_review.md`)

### Out of Scope

- **Public OSS community scaffolding** (`CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, issue/PR templates) — the audience is the author's own team plus AI agents, not strangers arriving from GitHub. This is not a stars play.
- **New Vault-style features** (secret versioning/history, leases & TTLs, dynamic secrets, transit encryption, Shamir unseal) — the capability set is deliberately cherry-picked and considered sufficient. Adding features while onboarding is broken makes the problem worse.
- **Marketing landing page / launch** — the docs site serves a known audience; it does not need to sell.
- **TUI feature completion and test-coverage work** (dead-end "List Existing Certificates" and "View policy details" menu items, `update.go` 103-case refactor, `cmd/` integration tests) — real debt, tracked in `.planning/codebase/CONCERNS.md`, but a separate milestone. Deferred, not dismissed.
- **Scaling work** (single-threaded gRPC concerns, BoltDB lock contention) — irrelevant at the solo-dev / small-team scale Gaia targets.

## Context

- **Repository:** `github.com/stain-win/gaia`. Nx-managed monorepo: Go daemon/CLI/TUI in `apps/gaia/`, client libraries in `libs/{go,js,rust}/`, protobuf in `proto/`, deployment assets in `deploy/`.
- **Maturity:** The daemon is functionally complete for its intended scope. Policy authorization shipped across four phases; certificates standardized on ECDSA; import/export and streaming export shipped; three client libraries published.
- **The actual problem:** Everything a newcomer needs technically exists, but it is scattered across a 2,000-line `README.md`, a 100-file `docs/` work journal, three separate library READMEs, and a `playground/` demo — with no single path through it and no guarantee any of it is current.
- **Documentation state at milestone start:** No docs site. No `CONTRIBUTING`/`SECURITY`/`CODE_OF_CONDUCT`. `.github/` has CI and release workflows only. `examples/` contains five files. Two parallel doc directories (`docs/` = work journal, `documentation/` = specs). Known drift in the Rust client README.
- **Existing agent-facing work:** `.claude/skills/consuming-gaia-secrets/` already exists and covers client registration, cert distribution, and the three client libraries. It is the seed pattern for the shipped-skills requirement.
- **Existing dev-mode work:** `--unsafe` local dev mode and ephemeral mode already shorten the local loop; the `gaia-dev` directory layout co-locates db, config, certs, and logs. These are assets for the onboarding requirement, not obstacles.

## Constraints

- **Audience**: Author's own team + AI coding agents — Documents must serve both a narrative human path and unambiguous, addressable, copy-exact agent reference. A site that only does the first fails half the audience.
- **Hosting**: Self-hosted docs site — Consistent with Gaia's self-hosted philosophy; no dependency on a third-party docs host.
- **Tech stack**: Next.js / Nextra for the docs site (`apps/docs`) — Node tooling already present in the Nx workspace.
- **Security**: MCP server carries full admin authority — Requires an admin mTLS identity, explicit opt-in, full audit coverage, and confirmation gates on destructive operations. Not shipped enabled by default.
- **Timeline**: None — Depth over speed. No deadline pressure; do it properly.
- **Compatibility**: Must not weaken the existing security model — mTLS, at-rest encryption, memory wiping, audit logging, and rate limiting stay fully active in every new surface.

## Key Decisions

| Decision | Rationale | Outcome |
|----------|-----------|---------|
| Core value is "an agent can wire Gaia in unattended" | Gives a single brutal pass/fail test; anywhere an agent stalls, a human would stall too | ✓ Phase 3 — the core-value harness passed; Phase 4 repeated a smaller check per language |
| Audience is own team + AI agents, not public OSS | Not a stars play; removes the need for community scaffolding and marketing, sharpens the doc shape toward reference accuracy | — Pending |
| MCP server gets **full admin** authority (read/write/delete/rotate) | User's explicit choice after being shown the narrower metadata-only and read-only options. Accepted tradeoff: an admin mTLS identity lives in the agent's hands, and secret values pass through agent context and any transcript or log it writes. Mitigated by explicit opt-in, admin cert requirement, full audit coverage, and confirmation gates on destructive ops — not by narrowing capability. | — Pending |
| Docs site built with Next.js / Nextra, self-hosted | Matches existing playground stack and Node tooling; self-hosting matches Gaia's philosophy | ✓ Phase 2 — Nextra static export in `apps/docs`, served from a Caddy container with no third-party assets; `next` held at one exact pin (16.5.3 since 2027-01-01, 16.1.7 before); a static export never runs its server features |
| Reference docs are generated from source and committed, with a CI drift gate | A reference that is hand-written goes stale; committing the output keeps diffs reviewable and lets CI name the stale page | ✓ Phase 2 — `make docs-generate` / `make docs-check-drift`; the gate was seen red on a deliberately stale pull request |
| Docs host for releases: `release-env-only`, default `https://docs.gaia.dev` | Chosen provisionally by the orchestrator in 02-06; one `DOCS_HOST` value feeds canonical links, `llms.txt` and the binary | — Pending: user deferred it at UAT 2026-12-18 (no public URL yet). `release.yml` fails a tag build until the `DOCS_HOST` repository variable is set |
| `docs/` journal will be mined then deleted | It is a work journal masquerading as documentation and an active drift source; git history preserves it | — Pending |
| Fix onboarding friction *in the product*, not just document around it | Four friction points (certs, unlock, entry points, config discovery) are the exact places an unattended agent stalls — documentation cannot route around them | ✓ Phase 1 — all four fixed in the product; the unattended chain (init → self-unlocking start → register → doctor → remediation → all-pass) runs end to end and is gated in CI by `apps/gaia/e2e/uat_test.go` |
| Daemon has no SIGINT/SIGTERM handler; accepted as-is for Phase 1 | Deferred wipes do not run on a signal, but the process dies and the OS reclaims its memory; the observable guarantee (non-zero exit, no listener bound) holds and is tested. User decision 2026-12-15 | Superseded — Phase 2 (02-02): SIGINT/SIGTERM route to Daemon.RequestStop; a running daemon stops gracefully (key zeroed, BoltDB closed, exit 0); an interrupted start exits 130/143 with no listener bound; gated by e2e UAT 11 |
| Example downloads follow `REF=main` until a release pins them | The examples need client fixes newer than the last release | Phase 4 — run `make release-pins VERSION=x.y.z` in the next release commit |
| `main` requires all 30 CI checks; repository admins may bypass | A failing guide or drift check should block a merge without blocking the owner. User decision 2026-12-28; the last six (`Build`, `Check client proto sync`, `Docs drift`, `Docs site`, `Guide specs`, `Lint`) added by user decision 2027-01-02 | Phase 4 — GitHub ruleset "required CI checks"; update it when a job is added or renamed |
| TUI completion and test-coverage debt deferred to a later milestone | Real and tracked, but orthogonal to the adoption goal; bundling them would dilute the milestone | — Pending |

## Evolution

This document evolves at phase transitions and milestone boundaries.

**After each phase transition** (via `/gsd-transition`):
1. Requirements invalidated? → Move to Out of Scope with reason
2. Requirements validated? → Move to Validated with phase reference
3. New requirements emerged? → Add to Active
4. Decisions to log? → Add to Key Decisions
5. "What This Is" still accurate? → Update if drifted

**After each milestone** (via `/gsd-complete-milestone`):
1. Full review of all sections
2. Core Value check — still the right priority?
3. Audit Out of Scope — reasons still valid?
4. Update Context with current state

---
*Last updated: 2026-12-28 after Phase 4*
