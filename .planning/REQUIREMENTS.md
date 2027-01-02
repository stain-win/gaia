# Requirements: Gaia — Adoption & DX Milestone

**Defined:** 2026-08-08
**Core Value:** An AI coding agent can wire Gaia into a new project unattended, end to end — register the client, place the certs, add the code — with no human hand-holding.

## v1 Requirements

Requirements for this milestone. Each maps to exactly one roadmap phase.

### Docs Site (DOCS)

- [x] **DOCS-01**: Docs site builds and serves from a self-hosted static export (`apps/docs`, Nextra 4.6.x on Next.js 16.1.x), with a URL/slug scheme locked before content migration
- [x] **DOCS-02**: Quickstart page takes a reader from zero to a successfully fetched secret using copy-exact commands, each stating its working directory explicitly
- [x] **DOCS-03**: Concepts page explains the client → namespace → record hierarchy, the locked/unlocked lifecycle, and the mTLS identity model
- [x] **DOCS-04**: Deployment guides exist for Docker Compose, systemd, and Ansible, and each one includes a working unlock path rather than stopping at "start the daemon"
- [x] **DOCS-05**: Troubleshooting page maps each common error message to its cause and its fix in a single dense reference table
- [x] **DOCS-06**: Full-text search works on the self-hosted static site with no third-party service dependency
- [x] **DOCS-07**: Surviving content from the 100-file `docs/` journal is migrated into the site, and the `docs/` directory is deleted
- [x] **DOCS-08**: Root `README.md` is reduced to a short pointer at the docs site
- [x] **DOCS-09**: The three client-library READMEs are replaced with stubs pointing at the docs site, removing the Rust client drift

### Generated Reference (REF)

Anti-drift mechanism. Anything mechanically derivable is generated, never hand-maintained.

- [x] **REF-01**: CLI reference is generated from the Cobra command tree
- [x] **REF-02**: gRPC API reference is generated from `proto/gaia.proto` and `proto/gaia-client.proto`
- [x] **REF-03**: Config reference is generated from the config struct, covering YAML fields, `GAIA_` env-var overrides, per-OS default paths, and flag-vs-config precedence
- [x] **REF-04**: CI regenerates all reference docs and fails the build when the committed output differs from a fresh regeneration

### Onboarding (ONBRD)

Code changes in `apps/gaia/`, not documentation. These are the four places an unattended agent stalls.

- [x] **ONBRD-01**: A single command emits `ca.crt`, the client certificate, and the client key to a chosen directory with correct file permissions
- [x] **ONBRD-02**: Daemon can unlock non-interactively from a passphrase file referenced by an env var, reading it once at startup and wiping it from memory afterward
- [x] **ONBRD-03**: `gaia doctor` reports each precondition — daemon reachable, database unlocked, certificates present/valid/correctly-permissioned, policy permits the caller — with a pass/fail and a remediation hint per check
- [x] **ONBRD-04**: `gaia doctor --json` emits machine-readable output an agent can parse to decide its next action
- [x] **ONBRD-05**: `gaia config paths` shows the resolved locations of database, config, certs, log, and audit log for the current platform
- [x] **ONBRD-06**: Command help signposts which entry point to use, so `init` vs `setup` vs `start` vs `--unsafe` vs ephemeral has one obvious answer per situation
- [x] **ONBRD-07**: The four-row safe/unsafe database matrix still holds after the onboarding changes (regression guard on a load-bearing security boundary)

### Agent Surface (AGENT)

- [x] **AGENT-01**: Every docs page has a flat-markdown sibling generated from the same source, so an agent fetching a URL gets clean content
- [x] **AGENT-02**: `llms.txt` is published at the docs root and generated at build time from the same source as the site
- [x] **AGENT-03**: URL scheme is locked and redirects are in place, so a doc URL hardcoded in a skill keeps resolving after pages move
- [x] **AGENT-04**: The `consuming-gaia-secrets` skill is updated to teach the post-fix onboarding path, not the current friction-laden one
- [x] **AGENT-05**: A skill exists for each shipped reference integration
- [ ] **AGENT-06**: An MCP usage skill exists covering server registration, the permission model, and confirmation-gate behavior
- [x] **AGENT-07**: Skills carry an explicit version, and breaking changes require a version bump

### Reference Integrations (INTEG)

Hero-first: Docker Compose/systemd is built and validated before the other three.

- [x] **INTEG-01**: Docker Compose / systemd reference integration runs end to end using non-interactive unlock and mounted certificates
- [x] **INTEG-02**: The core-value test passes against the hero integration — an agent wires Gaia into a fresh project unattended, with no human intervention
- [x] **INTEG-03**: Go service reference integration builds and fetches a secret over mTLS
- [x] **INTEG-04**: Rust / Actix reference integration builds and fetches a secret over mTLS
- [x] **INTEG-05**: Next.js / Node reference integration (hardened from the existing playground) fetches a secret server-side
- [x] **INTEG-06**: Each integration documents at least two common failure states (daemon locked, cert missing or mis-permissioned) and their remediation
- [x] **INTEG-07**: CI re-verifies every reference integration when the daemon or proto definitions change

### MCP Server (MCP)

Sequenced last. Design gate must pass before implementation begins.

- [ ] **MCP-01**: A threat model document covering confused-deputy exposure, secret leakage into agent transcripts, tool-description poisoning, the server's own credential storage, and destructive-call limits is written and approved before any implementation starts
- [ ] **MCP-02**: `gaia mcp serve` subcommand runs an MCP server over stdio using the official Go SDK
- [ ] **MCP-03**: The MCP server authenticates with its own dedicated admin certificate (distinct CN/OU), so agent-initiated actions are distinguishable from human ones in the existing audit trail
- [ ] **MCP-04**: The MCP server refuses to start without that dedicated certificate — opt-in is enforced technically, not just documented
- [ ] **MCP-05**: Destructive operations require a two-call confirmation implemented at the MCP tool layer, not inside the gRPC handlers
- [ ] **MCP-06**: A per-session cap limits destructive calls, bounding blast radius independently of the confirmation gate
- [ ] **MCP-07**: Every MCP tool invocation is logged through the existing audit backends with full arguments, results, and session context
- [ ] **MCP-08**: Tool descriptions are reviewed as attack surface — short, literal, and free of instruction-like language an attacker could echo
- [ ] **MCP-09**: Confirmation-gate behavior is verified against at least one real MCP host rather than assumed from the SDK

## v2 Requirements

Deferred. Tracked but not in this roadmap.

### MCP Transport

- **MCPV2-01**: Streamable HTTP transport for remote agent access (stdio covers the local case; no remote use case exists yet)

### Docs

- **DOCSV2-01**: Versioned documentation for multiple Gaia releases
- **DOCSV2-02**: Internationalization

### Product

- **PRODV2-01**: TUI feature completion — "List Existing Certificates" and "View policy details" dead-end menu items, hardcoded first-client selection
- **PRODV2-02**: `tui/update.go` decomposition (103-case handler) and TUI test coverage above 5%
- **PRODV2-03**: CLI integration test suite (`cmd/` currently at 14% coverage)
- **PRODV2-04**: Certificate expiry checking and renewal warnings
- **PRODV2-05**: Graceful shutdown signal handler in the daemon

## Out of Scope

Explicitly excluded. Documented to prevent scope creep.

| Feature | Reason |
|---------|--------|
| Public OSS community scaffolding (`CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, issue/PR templates) | Audience is the author's own team plus AI agents, not strangers arriving from GitHub. Surface-level completionism for a community that does not exist. |
| Marketing landing page / launch site | The audience is known and does not need to be sold to. |
| New Vault-style features (secret versioning, leases/TTLs, dynamic secrets, transit encryption, Shamir unseal) | The capability set is deliberately cherry-picked and sufficient. Adding features while onboarding is broken makes the problem worse. |
| Cloud KMS / HSM auto-unseal | Vault's answer to unattended unlock, but disproportionate to solo-dev / small-team scale. File-based unlock with an honest documented tradeoff is the right size. |
| Interactive setup wizard as the *primary* onboarding path | Agents cannot reliably drive a multi-prompt TUI. The wizard can remain as a human convenience, but the documented default path must be non-interactive. |
| LLM-summarized docs generated from source without verification | Tempting shortcut for the 100-file journal mining workload, but it produces exactly the hallucinated-command drift bug already present in the Rust README. |
| One giant single-page mega-doc | A continuation of the current 2,000-line README pattern; worse for both humans and agents than a navigable structure. |
| Community forum / Discord / public support channel | No public community exists or is being built this milestone. |
| Scaling work (single-threaded gRPC, BoltDB lock contention) | Irrelevant at the scale Gaia targets. |

## Traceability

Which phases cover which requirements. Populated during roadmap creation.

| Requirement | Phase | Status |
|-------------|-------|--------|
| DOCS-01 | Phase 2 | Complete |
| DOCS-02 | Phase 3 | Complete |
| DOCS-03 | Phase 3 | Complete |
| DOCS-04 | Phase 3 | Complete |
| DOCS-05 | Phase 5 | Complete |
| DOCS-06 | Phase 5 | Complete |
| DOCS-07 | Phase 5 | Complete |
| DOCS-08 | Phase 5 | Complete |
| DOCS-09 | Phase 5 | Complete |
| REF-01 | Phase 2 | Complete |
| REF-02 | Phase 2 | Complete |
| REF-03 | Phase 2 | Complete |
| REF-04 | Phase 2 | Complete |
| ONBRD-01 | Phase 1 | Complete |
| ONBRD-02 | Phase 1 | Complete |
| ONBRD-03 | Phase 1 | Complete |
| ONBRD-04 | Phase 1 | Complete |
| ONBRD-05 | Phase 1 | Complete |
| ONBRD-06 | Phase 1 | Complete |
| ONBRD-07 | Phase 1 | Complete |
| AGENT-01 | Phase 2 | Complete |
| AGENT-02 | Phase 2 | Complete |
| AGENT-03 | Phase 2 | Complete |
| AGENT-04 | Phase 3 | Complete |
| AGENT-05 | Phase 4 | Complete |
| AGENT-06 | Phase 8 | Pending |
| AGENT-07 | Phase 5 | Complete |
| INTEG-01 | Phase 3 | Complete |
| INTEG-02 | Phase 3 | Complete |
| INTEG-03 | Phase 4 | Complete |
| INTEG-04 | Phase 4 | Complete |
| INTEG-05 | Phase 4 | Complete |
| INTEG-06 | Phase 4 | Complete |
| INTEG-07 | Phase 4 | Complete |
| MCP-01 | Phase 6 | Pending |
| MCP-02 | Phase 7 | Pending |
| MCP-03 | Phase 7 | Pending |
| MCP-04 | Phase 7 | Pending |
| MCP-05 | Phase 8 | Pending |
| MCP-06 | Phase 8 | Pending |
| MCP-07 | Phase 7 | Pending |
| MCP-08 | Phase 7 | Pending |
| MCP-09 | Phase 8 | Pending |

**Per-phase totals:**

| Phase | Requirements | Count |
|-------|--------------|-------|
| 1. Unattended Onboarding Path | ONBRD-01 … ONBRD-07 | 7 |
| 2. Docs Site & Drift-Proof Reference | DOCS-01, REF-01 … REF-04, AGENT-01 … AGENT-03 | 8 |
| 3. Hero Deployment & Core-Value Proof | DOCS-02, DOCS-03, DOCS-04, AGENT-04, INTEG-01, INTEG-02 | 6 |
| 4. Language Reference Integrations | INTEG-03 … INTEG-07, AGENT-05 | 6 |
| 5. Canonical Source of Truth | DOCS-05 … DOCS-09, AGENT-07 | 6 |
| 6. MCP Threat Model & Design Gate | MCP-01 | 1 |
| 7. MCP Attributable Admin Surface | MCP-02, MCP-03, MCP-04, MCP-07, MCP-08 | 5 |
| 8. MCP Destructive-Op Guardrails | MCP-05, MCP-06, MCP-09, AGENT-06 | 4 |

**Coverage:**

- v1 requirements: 43 total
- Mapped to phases: 43 ✓
- Unmapped: 0

---
*Requirements defined: 2026-08-08*
*Last updated: 2026-08-08 after roadmap creation (traceability populated)*
