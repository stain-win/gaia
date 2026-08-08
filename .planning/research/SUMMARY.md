# Research Synthesis Summary

**Milestone:** Gaia adoption/DX layer — docs site, agent-readable docs, MCP server, reference integrations, onboarding-friction fixes
**Synthesized:** 2026-08-08
**Scope:** Coordinating findings from STACK, FEATURES, ARCHITECTURE, and PITFALLS research

---

## Executive Summary

Gaia's daemon is functionally mature; the barrier to adoption is not capability but **discoverability and friction**. An AI agent attempting to wire Gaia into a project encounters four specific stall points — mTLS cert distribution, unattended unlock in containers, entry-point confusion (init/setup/start variants), and config/path discovery — each technically solvable but collectively blocking the core-value outcome ("agent wires Gaia end to end unattended"). This milestone addresses those stall points directly through a combination of **targeted product friction-reduction** (code-shaped changes) and **structural documentation fixes** (generation from source-of-truth, elimination of hand-maintained duplicates).

The highest-risk deliverable is a full-admin MCP server exposed to agent contexts. Four researchers independently flagged this as requiring its own dedicated design → threat-model → implementation → hardening arc, sequenced **after** (not alongside) the lower-risk docs and skills work. The converged consensus is clear: build the docs site and validate the "agent follows instructions unattended" core value first in a context where mistakes cost doc edits, not leaked secrets; then bring in the MCP server with threat-modeling as a hard gate.

Documentation drift is Gaia's most acute pre-existing failure mode (Rust README documents removed methods like `get_status`, `is_unlocked`). The fix is structural, not procedural: generate CLI reference from Cobra command tree, API reference from `.proto` files, config reference from struct tags at build time. Test code examples by extracting them from CI-passing source files. This mechanism makes falsehood in reference docs a build failure, not a review miss.

---

## Key Findings from Each Research File

### From STACK.md (Technology Recommendations)

**Core stack choices (HIGH confidence where pinned to existing projects):**
- Nextra 4.6.1 + Next.js 16.1.x (matching existing `playground/web` stack, reusing Node tooling already present)
- Pagefind for static, self-hosted full-text search (no third-party SaaS dependency)
- Official `modelcontextprotocol/go-sdk` v1.0.0+ (official, spec-compliant; prefer over community `mark3labs/mcp-go`)
- MCP stdio transport by default (local subprocess, no network exposure, matches agent-spawned-server pattern); HTTP Streamable transport explicitly deferred as "remote use case" not yet required

**Critical versioning constraint:** Nextra 4.6.1 confirmed compatible with Next.js 16.1.x, but no released version yet supports Next.js 16.2.x — pin the docs site to 16.1.x line until Nextra publishes a 16.2 fix; do not drift independently.

**Key anti-patterns identified:**
- Nextra 1/2/3 (Pages Router) is dead; v4 is App-Router-only
- Deprecated HTTP+SSE MCP transport (spec 2024-11-05) is obsolete; use Streamable HTTP only if network transport ever needed
- Third-party `@turbodocx/next-plugin-llms` packages for llms.txt generation are too immature (single-maintainer, no security track record); recommend hand-rolled script instead

**Confidence: MEDIUM** — individual items range HIGH (playground/web as proven in-repo) to LOW (MCP SDK specifics verified via web search, not yet exercised in this repo; systemd `LoadCredential=` recommendations cross-referenced but not verified against actual system setup).

---

### From FEATURES.md (Feature Landscape)

**Researchers converged on these as non-negotiable for Core Value test:**

**Table Stakes (agent/human must have or core value fails):**

| Feature | Why Core-Value Blocking | Complexity |
|---------|------------------------|-----------|
| **Quickstart page (copy-exact command blocks)** | Every comparable tool leads here; agent fetches this first; must work from zero → registered client → fetched secret in one linear script | LOW |
| **Concepts page** | Agent and human both need mental model before commands make sense — an agent that doesn't understand "daemon starts locked" will not know why `GetSecret` fails | LOW |
| **CLI reference (auto-generated from Cobra)** | **Must be generated, not hand-written**, to prevent Rust-README drift failure mode | MEDIUM |
| **Config reference** (YAML fields, env-var overrides, defaults, precedence) | Agents parse tables more reliably than prose | LOW–MEDIUM |
| **Deployment guides** (Docker Compose, systemd, Ansible) with unlock story | Project's active requirement; must include unlock story explicitly (guide stopping at "start container" without unlock path is not agent-completable) | MEDIUM |
| **`gaia doctor` command** | Single highest-leverage feature for "agent gets stuck" failure mode; all comparable tools (Flutter, Salesforce CLI, Laravel) have converged on this pattern | MEDIUM |
| **Unlock-lifecycle fix for unattended contexts** | Daemon-starts-locked-with-no-documented-unlock-path is hard stop for "agent wires it unattended"; **arguably the single most core-value-critical table stake** | MEDIUM |

**Unlock-lifecycle recommendation (Pattern 1, highest-impact):**
Passphrase supplied via restricted-permission file (`mode 0400`) + env var pointing at it (e.g., `GAIA_UNLOCK_PASSPHRASE_FILE=/run/secrets/gaia-unlock`). Daemon reads once at startup, wipes via `secutil.Wipe`. Mirrors Docker secrets / systemd `LoadCredential=` conventions. **Explicitly document the tradeoff:** whoever can read that file can unlock the daemon — no worse than equivalent tradeoff for the DB encryption key itself, but honest about it.

**Differentiators (where Gaia beats comparable tools):**
- MCP server with full admin authority + guardrails (no other small self-hosted secrets tool ships this)
- Entry-point signposting / single decision surface (tiny mental model beats exhaustive docs)
- `gaia doctor --json` as machine-readable precondition contract
- Docs built from same source for both human narrative + agent flat-markdown + llms.txt (structural guarantee they don't drift from each other)
- Skills-as-primary-interface (task-triggered, how agents discover capability)

**Anti-features (deliberately do NOT build):**
- Public OSS community scaffolding (audience doesn't exist)
- Cloud KMS / HSM auto-unseal (disproportionate to solo-dev/small-team scale)
- Interactive setup wizard as primary path (agents cannot reliably drive multi-prompt TUI)
- Auto-generated docs via LLM without verification (exactly the hallucinated-command drift bug already found)

**Confidence: MEDIUM–HIGH** — ecosystem patterns (Vault, Infisical, Teleport, SOPS/age, MCP guardrail literature, "doctor" commands) are well-documented; Gaia-specific complexity estimates are MEDIUM confidence (inferred from codebase map, not telemetry).

---

### From ARCHITECTURE.md (Component Placement & Build Order)

**Tier model for build structure (fully researched dependency chain):**

```
Tier 0 (fully parallel, no dependencies):
├─ A. Docs site skeleton (apps/docs Nx app, Nextra install, empty content tree)
├─ B. Generated-docs tooling (gen-cli-docs.go, protoc-gen-doc wiring, gen-config-docs.go)
├─ C. Onboarding code fixes (cert bootstrap, unattended unlock, gaia config paths)
└─ [proto: optional confirm-field addition to DeleteSecret/RevokeClient/Rotate]

Tier 1 (depends on Tier 0):
├─ A+B integration (wire generated markdown into site nav, add CI drift-check job)
└─ D. MCP server (gaia mcp serve, apps/gaia/mcp/) — soft-depends on proto field, NOT blocked by C

Tier 2 (depends on C + D):
└─ E. Reference integrations (Go, Rust/Actix, Next.js, Docker/systemd) — demonstrate FIXED onboarding path

Tier 3 (depends on E + D):
├─ F. Agent skills v2 (expand consuming-gaia-secrets, add MCP usage skill, per-integration skills)
└─ G. Docs content late pass (onboarding narrative, journal mining, cross-links to E and F)
```

**Critical Tier 2 dependency reasoning:** Building reference integrations BEFORE onboarding-friction fixes (Tier 0/C) means encoding broken flows, then requiring rework post-fix. Wrong order wastes work; worse, leaves a "reference" that quietly teaches the old broken path.

**MCP server placement (Tier 1, NOT Tier 0):**
- Does NOT block by itself (uses existing admin RPC auth, mTLS dials, audit logging)
- Should come after Tier 0 to incorporate any proto changes
- Should come before Tier 2 (reference integrations can optionally showcase it in Docker/systemd narrative)

**Nx workspace placement:** Create `apps/docs/` as sibling to `apps/gaia`, following thin-wrapper pattern (hand-written `project.json` with `nx:run-commands` targets, matching `libs/js/project.json` convention — no new `@nx/next` plugin).

**Anti-patterns to avoid:**
1. Embedding MCP inside daemon process (collapses opt-in into compile-time property)
2. Hand-writing reference docs that duplicate source-of-truth facts (recreates Rust-README drift bug)
3. Blocking gRPC handlers on confirmation prompts (every caller inherits unexpected blocking; do two-call pattern at MCP layer instead)
4. Building reference integrations before onboarding fixes land (encodes friction, requires rewrite)

**Confidence: HIGH** — grounded in read files (`.planning/codebase/ARCHITECTURE.md`, `nx.json`, `project.json` examples, `.claude/skills/consuming-gaia-secrets/SKILL.md`); MEDIUM on MCP SDK specifics (verified API shape via web search, not yet exercised in repo).

---

### From PITFALLS.md (Critical Risks & Prevention)

**Ten critical pitfalls identified, ranked by consequence (worst first):**

| Pitfall | Risk Category | Prevention Phase | Consequence of Failure |
|---------|---------------|------------------|----------------------|
| **MCP confused deputy** (full admin, attacker-steered via prompt injection) | CRITICAL | MCP design phase (must be resolved before implementation) | Agent tricked → secret deletion or leaked via agent's own transcript |
| **Secret plaintext leaks into agent transcripts** | CRITICAL | MCP design + docs/skill phase | Secrets exposed in code provider telemetry, IDE logs, screenshotted histories |
| **Over-broad MCP tool descriptions** (tool poisoning, line jumping) | CRITICAL | MCP design phase | Model reaches for powerful tool when narrower would suffice; attacker-steered invocation |
| **MCP server's own admin credential becomes single point of failure** | CRITICAL | MCP design + onboarding phase | Anyone reading MCP server's env/config has full admin access, routes around daemon's passphrase gate |
| **Documentation drift resumes post-migration** | HIGH | Docs site build/tooling phase | Rust-README failure mode repeats at scale |
| **Docs migration breaks inbound links & deep-link addresses** | HIGH | Docs migration cutover phase | 404s on old links; stale READMEs left in place fail silently |
| **Docs written with implicit human context agent can't supply** | HIGH | Docs content-authoring phase | Agent executes command from wrong dir, missing prerequisites, reports false success |
| **llms.txt / flat-markdown rot the same way HTML did** | MEDIUM–HIGH | Agent-readable docs output phase | llms.txt points at moved pages; agent follows stale content silently |
| **Onboarding friction fixes quietly weaken security** | HIGH | Onboarding-friction product phases | Naive unlock stores passphrase in plaintext; cert distribution loosens permissions; `--unsafe` enforcement regresses |
| **MCP server under-scoped in roadmap as "docs-adjacent item"** | HIGH | Roadmap/phase-structure decision | Under-resourced, rushed, shipped with confirmation gates "described in prose but not actually hardened" |

**Prevention mechanisms ranked by actual effectiveness (strongest first):**

1. **Compile/test-checked code snippets** (extract from `_test.go` files, CI fails if snippet doesn't compile) — only mechanism that *structurally* cannot drift
2. **Generated API reference** (from proto/Cobra/config struct at build time, hand-written prose wraps but doesn't restate) — catches method renames/removals automatically
3. **CI link/anchor checking** (catches structural rot but not semantic drift) — necessary but not sufficient
4. **CLI generation strategy conflict resolution** (if you hand-maintain AND generate, one will drift; pick one) — this is the exact mechanism of the Rust README bug
5. **Removal of old duplicates during migration** (if old README stays, it's a silent ambiguity source) — active PROJECT.md requirement

**MCP security design gates (must be resolved before implementation):**
- Confirmation gates must be **out-of-band from model's token stream** (host-level UI, human must click, not model can generate "yes")
- Tool descriptions reviewed as attack surface (short, literal, free of instruction-like language an attacker could echo)
- Per-session cap on destructive calls (independent of confirmation, ceiling on deletes/rotates to limit blast radius)
- Audit logs capture full arguments/results/session context (not just success/failure)
- Explicit opt-in as a real technical gate (server refuses to start without admin cert issued specifically for it)

**Confidence: HIGH** — MCP security section grounded in documented public incidents (Supabase/Cursor June 2025) and codebase CONCERNS.md; onboarding-friction security bars tied to existing `CLAUDE.md` Security Boundaries.

---

## Convergent Points Across All Four Researchers

Four researchers working independently converged on these critical points (strongest signal in the research set):

1. **Onboarding code fixes must precede reference integrations.** ARCHITECTURE identified Tier 2 dependency; FEATURES identified unlock-lifecycle as core-value-blocking; PITFALLS warned that building integrations before fixes encodes broken flows. This is not a soft preference — it's a hard ordering requirement. Building integrations against pre-fix friction means rebuilding them post-fix.

2. **MCP server is the highest-risk item and needs its own phase arc.** ARCHITECTURE sequenced it in Tier 1; FEATURES flagged it as differentiator but high-complexity; PITFALLS dedicated an entire pitfall (#10) to under-resourcing it as "docs-adjacent work." Consensus: design → threat-model gate → implementation → hardening → opt-in packaging, sequenced after (not alongside) lower-risk docs work.

3. **Documentation drift needs structural mechanism, not process discipline.** STACK noted the Rust README as existing failure case; FEATURES made generated reference a table stake; ARCHITECTURE identified generation-from-source-of-truth as the anti-drift fix; PITFALLS detailed five distinct drift mechanisms and ranked prevention strategies. Consensus: generate anything mechanically derivable (CLI, API, config), test code examples by extracting from CI-passing source, or risk the Rust-README bug repeating at scale.

4. **Docs/skills work should validate core value BEFORE MCP server ships.** ARCHITECTURE suggested sequencing; PITFALLS warned that treating MCP as equal-risk to docs work leads to under-resourcing; FEATURES flagged that docs-site + skills together test "agent follows instructions unattended" in a lower-stakes context. Consensus: ship docs site + reference integrations first, validate core value, then bring in high-risk MCP with threat-modeling as a gate.

---

## Disagreements and Gaps Between Researchers

| Gap | Mentioned By | Implication | Needs Resolution During Planning |
|-----|-------------|-----------|----------------------------------|
| **First-integration priority unclear** | ARCHITECTURE (implied in Tier 2 parallelism) | Four integrations (Go, Rust, Next.js, Docker/systemd) are fully parallelizable once Tier 1C finishes, but is one a faster path to validate "agent can wire Gaia end to end"? | Roadmapper should decide: hero-integration-first strategy vs. full parallel |
| **Skills versioning model undefined** | FEATURES (mentioned semver for shipped skills) | ARCHITECTURE/PITFALLS assume skills reference stable docs/integrations, but no model exists for how agents consume specific skill versions | Decide: how do agents specify/upgrade skill versions? Explicit version pins in agent settings? |
| **"Generate correctly" criteria not specified** | ARCHITECTURE/PITFALLS assume generation eliminates drift, but don't define acceptance criteria | STACK mentions `cobra/doc` and `protoc-gen-doc` but doesn't say "does cobra/doc output acceptable markdown, or does it need post-processing?" | Roadmapper should schedule specific review of generator outputs before Tier 1A wiring |
| **Cold-start verification automation undefined** | PITFALLS mentions smoke tests for "getting started" pages (fresh clone/container) | Is this a CI job that spins up a container and runs every quick-start script? Or manual gate before launch? | Roadmapper should decide: automation scope + acceptance criteria |
| **MCP host confirmation verification** | STACK/ARCHITECTURE mention stdio default + optional HTTP, but MCP host confirmation-gate UX varies | Actually testing confirmation gates against Claude Code, Cursor, Claude Desktop requires access to those hosts; no plan for per-host verification | Roadmapper should schedule explicit verification against each supported host during Tier 1D |

---

## Implications for Roadmap

### Suggested Phase Structure

**Phase 1: Docs Foundation & Onboarding Friction (Tier 0)**

Sequence: These three work streams are fully parallel and independent.

**1A. Docs site skeleton** (apps/docs Nx app, Nextra + Pagefind, empty content tree)
- Deliverable: Nextra site builds and deploys; URL/slug scheme locked; empty nav structure in place
- Why: All other docs work depends on having the target page structure
- Pitfall prevention: Lock URL scheme and redirect config before bulk migration

**1B. Generated-docs tooling** (Cobra CLI ref generator, protoc-gen-doc, config-struct-to-markdown)
- Deliverable: `cobra/doc.GenMarkdownTree`, `protoc-gen-doc` target in Makefile, `gen-config-docs.go` script tested in isolation
- Why: Eliminates the drift mechanism that produced Rust-README bug
- Pitfall prevention: Test generation produces valid markdown; verify deliberately-broken example (deleted method) causes generator to output nothing or error

**1C. Onboarding code fixes** (cert bootstrap, unattended unlock, entry-point clarity, config/path discovery)
- **C1. Cert distribution:** `gaia clients register --output-dir` extended to copy `ca.crt`, or new `gaia clients bootstrap <name>` command
  - Files: `cmd/clients.go`, `daemon/daemon_clients.go`, `certs/disk.go`

- **C2. Unlock lifecycle:** `--unlock-file` (or `$GAIA_UNLOCK_PASSPHRASE_FILE`) non-interactive unlock source
  - Files: `cmd/daemon.go`, `daemon/daemon_lifecycle.go`, `config/config.go`

- **C3. Entry-point signposting:** Tighten `--help` consistency across `init.go`, `setup.go`, `daemon.go`
  - Files: Minor polish to `cmd/`, no new code

- **C4. Config/path discovery:** `gaia config paths` (or `gaia doctor`) diagnostic command
  - Files: `cmd/config.go` or `cmd/doctor.go`, new `config.ResolvedPaths()` method

**Regression test requirement:** Four-row unsafe/safe matrix in `daemon.go` hasn't changed post-refactor (load-bearing per CLAUDE.md Security Boundaries).

---

**Phase 2: MCP Server Design & Threat Modeling (Tier 1 prerequisite)**

Sequence: This phase MUST complete before MCP implementation. It is a design/review gate.

**Deliverable:** Threat model document covering:
- Confused deputy attack surface (attacker reaches full-admin via prompt injection?)
- Secret plaintext leakage paths (where does `GetSecret` result end up?)
- Tool-description poisoning (which descriptions are too instruction-like?)
- MCP server's own credential storage (where does admin cert live, what are permissions assumptions?)
- Per-session destructive-call rate limiting (what's the cap?)

**Verification gate before proceeding to implementation:**
- [ ] Threat model reviewed against PITFALLS.md §1–4 checklist
- [ ] Confirmation-gate design is out-of-band from model's token stream (host-level UI)
- [ ] Tool schema designed with narrow, single-purpose tools (one per gRPC method)
- [ ] Distinct CN/OU for MCP identity decided
- [ ] Opt-in mechanism designed (server refuses to start without admin cert issued specifically for it)

---

**Phase 2A: Docs Site Build & Generated Reference Wiring (Tier 1)**

Depends on: Phase 1A + 1B

**Deliverable:** Docs site builds, generated reference pages wired into nav, CI job fails if generated content out of sync

- Wire B's output into A's site (CLI ref → content/reference/cli/, API ref → content/reference/grpc-api/, config ref → content/reference/config/)
- CI drift-check job: Run `docs-generate` target, then `git diff --exit-code apps/docs/content/reference/` — fail if committed docs don't match regenerated

**Pitfall prevention:**
- Verify Nextra config has `output: 'export'` and `images.unoptimized: true`
- Verify redirects configured for any page renames during scaffolding
- Verify `llms.txt` generation script handles current Nextra structure

---

**Phase 2B: MCP Server Implementation & Hardening (Tier 1)**

Depends on: Phase 2 (threat model gate passed)

Sequence: Can run in parallel with Phase 2A (docs site).

**Deliverable:** `gaia mcp serve` subcommand, stdio transport, hardened per threat model

- MCP server subcommand in `apps/gaia/cmd/mcp.go` + `apps/gaia/mcp/` package
- Uses official `modelcontextprotocol/go-sdk v1.0.0+`
- Holds dedicated admin mTLS identity (distinct CN/OU)
- Dials daemon's `GaiaAdmin` using existing `internal/grpcclient` mTLS helpers
- Implements one MCP tool per gRPC method (or documented narrow groupings)
- Two-call confirmation pattern for destructive operations
- Logs every tool invocation through existing `audit/` backends
- Refuses to start without valid admin cert with matching CN/OU

**Pitfall prevention:**
- Tool descriptions reviewed as security surface (short, literal, no instruction-like language)
- Per-session cap on destructive calls baked into code
- Explicit registration step for MCP admin cert documented and enforced
- MCP server refuses to start if cert directory has loose permissions

---

**Phase 3: Reference Integrations & Verification (Tier 2)**

Depends on: Phase 1C (onboarding fixes complete) + Phase 2B (MCP server working)

Sequence: Only after Phase 1C is done — integrations must demonstrate FIXED onboarding path.

**Deliverable:** Four working, CI-verified reference integrations

- **Go reference integration** (simple service consuming `libs/go` client) — demonstrates cert placement, namespace/secret fetch, error handling
- **Rust/Actix reference integration** (build on `RUST_ACTIX_GAIA_INTEGRATION_GUIDE.md`) — demonstrates async client pattern, cert setup
- **Next.js reference integration** (harden existing `playground/web` SSR demo) — demonstrates server-side secret fetch, environment injection, cert paths
- **Docker Compose + systemd reference integration** — demonstrates non-interactive unlock (pattern 1: file-based), cert mounts, `LoadCredential=`, Docker secrets

**Pitfall prevention:**
- Reference integrations show ONLY secure secret-injection patterns
- Every integration includes 2–3 common failure states (daemon locked, cert missing, wrong permissions) and remediation
- CI re-verifies integrations on every daemon/proto change
- Integrations link to `gaia doctor` as debugging tool

---

**Phase 4: Docs Content & Shipped Skills (Tier 3)**

Depends on: Phase 2A (site structure) + Phase 3 (integrations stabilized) + Phase 2B (MCP server stable)

Sequence: Deliberately last — describes final state of everything else.

**4A. Early pass (parallel with Tier 0/1)** — scaffolding so site isn't empty
- Migrate `documentation/technical_documentation.md` into `apps/docs/content/concepts/`

**4B. Main content pass (after Phase 3)**
- Mine 100-file `docs/` journal; extract anything still true
- Write onboarding narrative: "which command do I run" decision tree, concepts, unlock state machine
- Write MCP server usage guide
- Write skill usage guides
- Cross-link to reference integrations
- Generate `llms.txt` + flat-markdown mirrors

**Deliverable:** Human-narratively complete docs site + agent-readable artifacts

**Pitfall prevention:**
- Every "getting started" page tested end-to-end from `git clone` in empty directory
- Commands state working directory explicitly
- Prerequisites restated adjacent to commands that need them
- Dependency versions extracted from `go.mod`/`package.json`/`Cargo.toml`, not hand-typed
- `llms.txt` generated as build output from same source on every deploy, tested by automated fetch-and-follow CI check
- Anchors are stable and meaningful
- Old READMEs replaced with stub-pointers to docs site (never left as stale duplicates)
- **After** mining from `docs/` confirmed complete, delete the `docs/` directory (git history preserves it)

**Verify-not-done checklist:**
- [ ] Every pre-migration anchor/link resolves (via redirect or replacement)
- [ ] `llms.txt` shipped with automated fetch-and-follow CI check
- [ ] `docs/` journal directory actually removed (git history preserves it)

---

**Phase 5: Skills v2 & Agent Hardening (Tier 3, late)**

Depends on: Phase 4B (docs stable, integrations proven)

**Deliverable:** Expanded, versioned agent skill files in `.claude/skills/`

- Expand existing `consuming-gaia-secrets` with latest friction fixes
- New skill: MCP server usage (registration, permission model, tool invocation, confirmation gates)
- Per-integration skills: Go, Rust/Actix, Next.js, Docker/systemd deployment
- Versioning: Skills carry semantic version; no breaking changes without major-version bump

**Pitfall prevention:**
- Each skill triggered on concrete task shape
- Each skill links to relevant docs-site pages
- Skills document actual successful path (based on Phase 4 dogfooding, not Phase 3 development)

---

## Research Flags for Planning

| Phase | Flag | When to Resolve |
|-------|------|-----------------|
| 1 (Docs + Friction) | Regression test unsafe/safe matrix hasn't changed post-refactor | Before Phase 1 complete |
| 2 (MCP Design) | Threat-model gate must be resolved before implementation — not optional | Phase 2 design phase must include formal threat-model review; block implementation on approval |
| 2A (Docs Site) | Nextra 4.6.1 confirmed with Next.js 16.1.x; Next.js 16.2.x support not yet verified | Before Phase 2A ships if it depends on 16.2 |
| 2A (Docs Site) | Pagefind + Nextra static-export edge case tracked (`shuding/nextra#3987`) | Before Phase 2A ships; verify issue status or find workaround |
| 3 (Integrations) | MCP host confirmation-gate UX varies across Claude Code, Cursor, Claude Desktop | During Phase 3 when integrations document MCP usage; carry verification into Phase 4 docs |
| 4 (Docs Content) | Cold-start smoke test for "getting started" pages (fresh clone/container) | During Phase 4B content authoring; consider CI automation |
| 4B (Docs Content) | Every reference to client-library method should reference actual current method | Before Phase 4B marked done; verify extracted examples + generated API reference are working |

---

## Critical Gaps to Address During Planning

1. **First-integration strategy.** Four integrations are parallelizable once Phase 1C finishes, but should one be sequenced as a "hero" validation of core value before the rest? Or all in parallel? No recommendation in research; roadmapper must decide based on risk tolerance.

2. **Skills versioning model.** ARCHITECTURE/PITFALLS assume skills reference stable docs/integrations, but no model exists for how agents consume specific skill versions. Decide: explicit version pins in agent settings? Symlinked `latest/`? Other?

3. **Generator acceptance criteria.** ARCHITECTURE/PITFALLS assume generation eliminates drift, but don't specify "does `cobra/doc` output acceptable markdown, or does it need post-processing?" Schedule specific review of generator outputs before Tier 1A wiring.

4. **Cold-start verification automation.** PITFALLS mentions smoke tests for "getting started" pages but doesn't specify if this is a CI job (spin up container, run scripts) or manual gate before launch. Decide automation scope + acceptance criteria.

5. **MCP host verification schedule.** STACK/ARCHITECTURE mention stdio default + optional HTTP, but actually testing confirmation gates against Claude Code, Cursor, Claude Desktop requires per-host verification during Phase 2B. Schedule this explicitly rather than assuming the SDK handles it.

6. **Security bar for Tier 0 refactoring.** Onboarding-friction fixes (unlock, certs, entry points) touch `daemon.go`/`cmd/daemon.go` sensitive code. Decide if this tier gets a dedicated security review pass, not just normal code review.

7. **Docs journal disposition.** PROJECT.md says mine then delete; PITFALLS warns about stale duplicates. Decide exactly when `docs/` gets deleted (after Phase 4B mining verified complete?), and whether anything in `docs/` should be archived vs. discarded.

---

## Confidence Assessment

| Area | Confidence | Why | Residual Risks |
|------|-----------|-----|-----------------|
| **Stack choices** | MEDIUM–HIGH | Nextra/Next.js pinned to proven versions in repo (HIGH); MCP SDK specs verified via web search (MEDIUM); systemd `LoadCredential=` researched but not validated against actual system (MEDIUM) | MCP SDK v1.0 API stability post-launch; Nextra 16.2 support (flag for re-check); Pagefind + static-export edge case (GitHub issue) |
| **Feature prioritization** | MEDIUM–HIGH | Ecosystem patterns converged (HIGH); unlock-lifecycle and cert-distribution in PROJECT.md active requirements (HIGH); complexity estimates inferred from codebase map, no telemetry (MEDIUM) | Actual time-to-wire-Gaia once Phase 1 ships; whether all four integrations equal-priority or one is faster win |
| **Architecture / build order** | HIGH | Based on actual nx.json, project.json, ARCHITECTURE.md, consuming-gaia-secrets pattern (HIGH); dependency reasoning grounded in code-shape requirements (HIGH); MCP placement tied to existing admin audit/auth patterns (HIGH) | Minor: exact sequencing of Tier 2 integrations (interdependency TBD); skills versioning model (undefined) |
| **Pitfalls & prevention** | HIGH | MCP security grounded in documented public incidents + codebase CONCERNS.md (HIGH); drift patterns are general SaaS/OSS practice (MEDIUM); onboarding-friction security bars tied to CLAUDE.md Security Boundaries (HIGH) | Actual effectiveness of prevention mechanisms (only knowable post-implementation); MCP host-specific confirmation-gate behavior (untested against real hosts) |

---

## Sources

- `.planning/PROJECT.md` (milestone scope, constraints, active/validated/out-of-scope requirements)
- `.planning/codebase/ARCHITECTURE.md` (existing daemon architecture, layers, security model)
- `.planning/codebase/STRUCTURE.md` (repo/file layout)
- `.planning/codebase/CONCERNS.md` (existing drift/debt, unsafe/safe matrix regression requirement)
- `CLAUDE.md` (project-level and global security/dev conventions)
- `nx.json`, `libs/js/project.json`, `libs/rust/project.json`, `go.work` (actual Nx/Go workspace setup)
- `.claude/skills/consuming-gaia-secrets/SKILL.md` (existing seed pattern)
- Direct repo inspection: `apps/gaia/cmd/`, `daemon/daemon.go`, `config/config.go`, `apps/gaia/certs/` (onboarding-friction files)
- STACK.md research (technology stack, versioning, alternatives, systemd patterns)
- FEATURES.md research (feature prioritization, competitor analysis, unlock-lifecycle patterns, MCP guardrail literature, "doctor" command convergence)
- ARCHITECTURE.md research (component placement, Tier build order, Nx workspace conventions, anti-patterns)
- PITFALLS.md research (10 critical pitfalls, prevention mechanisms ranked by effectiveness, security mistakes, recovery strategies, integration gotchas)

---

*Synthesis completed: 2026-08-08*
*Coordinating research from: STACK.md, FEATURES.md, ARCHITECTURE.md, PITFALLS.md*
*For consumption by: gsd-roadmapper (phase structure and implications)*
