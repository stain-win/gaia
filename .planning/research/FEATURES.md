# Feature Research

**Domain:** Adoption / developer-experience / agent-integration layer for a self-hosted secrets daemon (Gaia)
**Researched:** 2026-08-08
**Confidence:** MEDIUM-HIGH (ecosystem patterns are well-documented across Vault/Infisical/Teleport/SOPS/age and the llms.txt/MCP guardrail literature; Gaia-specific complexity estimates are inferred from the codebase map and are MEDIUM confidence)

## Framing

Every feature below is graded against one test only: **does this help (or hurt) an AI coding agent wiring Gaia into a fresh project, unattended, with no human answering questions mid-flow?** This is not a general "what do docs sites need" survey — features that serve a public-OSS-community audience or a marketing funnel are explicitly out per `PROJECT.md`, so they are catalogued as anti-features rather than deferred table stakes.

Comparable-tool takeaways that shaped the categorization:
- **Vault** has the most complete IA (concepts → guides → CLI ref → HTTP API ref → tutorials) but its scale (dozens of secret engines, auto-unseal via KMS/HSM) is explicitly the shape Gaia's constraints reject — "a toy version of Vault," not a smaller Vault.
- **Infisical/Doppler** show the self-host-vs-cloud onboarding gap directly: cloud onboarding is ~10–15 min, self-hosted is 1–3 hours specifically because of infra + cert/auth provisioning — exactly Gaia's friction point (cert distribution, unlock).
- **age/SOPS** show that a tiny, opinionated mental model ("a key is two lines of text... no keyring to manage") reduces both human and agent confusion more than exhaustive docs do — informs the entry-point-signposting feature.
- **Teleport** shows the value of splitting CLI reference by *role* (`tctl` for admins, `tsh` for end users) — directly maps to Gaia's `GaiaAdmin` vs `GaiaClient` split and should shape the CLI reference IA.
- **llms.txt ecosystem**: the spec is real and adopted by major doc sites (Anthropic, Cursor, Mintlify-hosted sites) but no LLM provider has confirmed it reads llms.txt automatically at inference time — value today is *discoverability for tools/crawlers that do fetch it*, not a guaranteed model behavior. Do not oversell it; pair it with a full flat-markdown mirror, which is unambiguously useful (agents can `curl`/fetch a markdown page and parse it reliably, unlike JS-rendered HTML).
- **MCP guardrail literature** converges on the same pattern regardless of vendor: tool annotations (`readOnlyHint`/`destructiveHint`/`idempotentHint`), fail-closed behavior when the client can't elicit confirmation, and full audit logging as a *layer*, not a substitute for confirmation. This matches the PROJECT.md decision to give the MCP server full admin authority but mitigate via opt-in + audit + confirmation gates rather than narrowing capability.
- **"Doctor" commands** (Flutter, Salesforce CLI, Laravel, Expo, MAUI) are a converged pattern for exactly Gaia's problem: a system with several interdependent preconditions (daemon reachable, certs present and correctly permissioned, DB unlocked, config valid) that fails opaquely without one. This is the single highest-leverage feature for an agent that gets stuck.

---

## Feature Landscape

### Table Stakes (Agent/Human Must Have or Core Value Fails)

| Feature | Why Expected | Complexity | Notes |
|---------|--------------|------------|-------|
| **Quickstart page with copy-exact command blocks** ("time to first secret") | Every comparable tool (Vault, Infisical, Doppler, SOPS) leads with this; it's the page an agent fetches first. Must go from zero → registered client → fetched secret in one linear script, no placeholders that silently fail. | LOW | Content work, not code. Must be generated/verified against the *actual* current CLI, not aspirational — this is where the Rust-README drift bug (`get_status`, `is_unlocked`) came from. |
| **Concepts page** (client → namespace → record hierarchy, locked/unlocked lifecycle, mTLS identity model) | Agents and humans alike need the mental model before commands make sense — an agent that doesn't understand "the daemon starts locked" will not know why `GetSecret` fails after `daemon start`. | LOW | One page. Directly reuses existing `CLAUDE.md` architecture section as source material. |
| **CLI reference, one page/section per command group** | Table stakes across every comparable CLI tool (Vault, Teleport's `tctl`/`tsh` split). Cobra already has `--help` output; the reference should not diverge from it. | MEDIUM | Risk is drift (flags added to `cmd/*.go` without doc update). Strongly prefer generating this from Cobra's command tree at build time over hand-maintaining it — eliminates the exact drift class already found in the Rust README. |
| **Config reference** (all YAML fields, `GAIA_` env var overrides, per-OS default paths, flag-vs-config precedence) | Named directly in PROJECT.md active requirements ("make config and file-path discovery obvious"). Missing this is the single most common agent-stall cause for tools with config-file + env-var + flag override layering. | LOW-MEDIUM | Must be a table, not prose — agents parse tables more reliably than paragraphs of "it depends." |
| **Deployment guides per target** (Docker Compose, systemd, Ansible) with concrete file paths and volume/unit examples | PROJECT.md lists Docker Compose/systemd/Ansible reference integration as active requirements. These deployment assets already exist (`deploy/`) but are not documented as guides. | MEDIUM | Must include the unlock story explicitly (see Unlock Lifecycle Documentation below) — a deployment guide that stops at "start the container" and doesn't say how it gets unlocked is not agent-completable. |
| **Troubleshooting / error-to-cause mapping page** | Directly requested in research question 2. Comparable tools bury this in FAQ/GitHub issues; Gaia should have one dense reference table: literal error string → cause → fix command. | LOW-MEDIUM | High leverage, low cost. Seed it from real errors already known in the codebase (`internal/errors/`, "permission denied" cert ACL gotcha already documented in `consuming-gaia-secrets` skill). |
| **`llms.txt` at docs-site root** | Emerging but real convention; multiple major sites already ship it; effectively free once the docs site exists (Nextra ecosystem has generators). | LOW | Do not treat as sufficient alone — see flat-markdown mirror below, which is the actually load-bearing feature. |
| **Flat-markdown mirror of every doc page** (`.md` sibling for every rendered page, or an `/llms-full.txt` concatenation) | This is what actually lets an agent `fetch`/`curl` a page and get clean text instead of JS-rendered HTML with nav chrome. Nextra (the chosen framework) can emit this from the same MDX source with no content duplication. | LOW-MEDIUM | Depends on docs-site IA being finalized first (page set must exist before it can be mirrored). |
| **Stable, predictable URLs/anchors** | Agents that fetch a doc URL once and cache/re-fetch it (or that a skill file hardcodes a URL into) break silently if pages move without redirects. | LOW | A convention decision (e.g., never delete a URL, only redirect), not a big build. Cheap to get right early, expensive to retrofit. |
| **Explicit file paths + permissions in every cert/secret-handling doc** | Research question flags this directly; it's already the single friction point named in PROJECT.md ("registering a client and getting three files to the right paths with the right permissions"). The existing `consuming-gaia-secrets` skill already does this well (documents `0600`, ACL gotcha) — extend the pattern, don't reinvent it. | LOW | Pattern already proven in-repo; this is "do it everywhere," not "figure out how." |
| **`gaia doctor` (or equivalent diagnose command)** | Converged pattern across Flutter/Salesforce/Laravel/MAUI for exactly this shape of problem: multiple interdependent preconditions that fail opaquely. Gaia's specific precondition chain (daemon running → DB unlocked → certs present/valid/correctly permissioned → policy allows the calling identity) is a textbook fit. This is the single highest-leverage feature for the "agent gets stuck" failure mode named in PROJECT.md's Core Value framing. | MEDIUM | New Go code in `cmd/`, read-only checks only (reachability, cert validity dates, file permissions, unlock state via a lightweight status RPC). Should emit both human-readable and `--json` output so an agent can parse results programmatically instead of screen-scraping text. |
| **Working reference integration per client library** (Go, Rust/Actix, Next.js) that actually builds and runs, verified against current code | Directly named as active requirements. "Decorative" example code (referenced in research area 6) that doesn't compile against the current API is worse than no example — it's exactly the Rust-README-drift failure mode. | MEDIUM-HIGH | Must be CI-checked or at minimum manually re-verified on every daemon/proto change (the existing `playground/` already has this discipline documented in `consuming-gaia-secrets` — "re-verify the playground still builds"). Extend that discipline to the Rust and Go reference integrations too. |
| **Single source of truth per topic (no duplicate/parallel docs)** | Both `docs/` (journal) and `documentation/` (specs) currently exist plus 3 library READMEs plus a 2000-line root README — this is the named root cause of drift in PROJECT.md. Table stakes because it's not a nice-to-have, it's the thing actively breaking the current state. | MEDIUM | Mostly deletion/migration work, not new content generation — mine `docs/` for anything still true, then delete it (already an active requirement). |
| **Versioned, in-repo agent skill files** (expand `consuming-gaia-secrets` pattern) | Already proven valuable — this skill is the seed and is explicitly named as the pattern to expand. Skills are more directly agent-actionable than prose docs: they're triggered by task shape, not requiring the agent to first find the right doc page. | LOW-MEDIUM per skill | Depends on the underlying workflow being *fixed*, not just described — a skill documenting a still-broken cert-distribution flow just formalizes the friction. Write/update skills after the friction-reduction work, not before. |
| **Unlock lifecycle documentation covering unattended contexts** (Docker/systemd) | Named directly as an active requirement and as research question 4. A daemon that starts locked with no documented non-interactive unlock path is a hard stop for "agent wires it up unattended" — this is arguably the single most core-value-critical table stake in the whole list. | MEDIUM (docs) + MEDIUM (possible small code change, e.g., reading passphrase from a file descriptor or `GAIA_UNLOCK_PASSPHRASE_FILE` rather than requiring an interactive prompt, if that path doesn't already exist) | See dedicated section below — this has real security-tradeoff content, not just doc content. |

### Differentiators (Where Gaia's DX Actually Beats Comparable Tools)

| Feature | Value Proposition | Complexity | Notes |
|---------|-------------------|------------|-------|
| **MCP server exposing full `GaiaAdmin` capability, with guardrails** | No comparable small self-hosted secrets tool (Infisical, Doppler self-host, SOPS/age) ships a first-party MCP server. This is Gaia's most direct embodiment of the Core Value — it's not documentation *about* agent integration, it *is* agent integration. Already an explicit PROJECT.md active requirement with the authority tradeoff pre-decided (full admin, mitigated by opt-in + audit + confirmation, not narrowed capability). | HIGH | Depends on: admin mTLS cert flow (exists), full audit logging (exists), and should implement the converged guardrail pattern from research — tool annotations (`destructiveHint` on delete/rotate/revoke operations), fail-closed if the MCP client can't elicit confirmation, and an explicit opt-in flag/env var so the server is never live by default (matches PROJECT.md: "not shipped enabled by default"). |
| **Entry-point signposting / single decision surface** for `init` vs `setup` vs `start` vs `--unsafe` vs ephemeral mode | Named directly as an active requirement. The age/SOPS insight applies directly: a tiny, unambiguous mental model beats an exhaustive one. A single `gaia start` (or a documented one-line decision tree: "first run? → X. CI/ephemeral? → Y. Local dev? → --unsafe. Production? → Z.") removes the exact kind of branching decision an unattended agent cannot resolve by guessing. | LOW-MEDIUM | Mostly a doc/CLI-UX decision, possibly a thin `gaia start` auto-detection improvement (check for existing DB, branch accordingly) rather than new subsystems. |
| **`gaia doctor --json`** as a machine-readable precondition contract | Table stakes as a *human* debugging tool (see above); differentiator specifically because it's designed for programmatic consumption by an agent mid-workflow, not just human troubleshooting. Comparable "doctor" commands (Flutter, Salesforce) target humans; few are explicitly designed as an agent-callable precondition check with structured output. | LOW incremental (on top of the table-stakes `doctor` command) | Depends on the base `doctor` command existing first. |
| **Docs site that builds human narrative and agent flat-markdown from the same source in one step** | Most sites that support llms.txt bolt it on afterward or via a third-party generator against already-fragmented content. Because Gaia is consolidating scattered docs into a single Nextra site *at the same time* as adding agent-readability, it can guarantee the two views never drift from each other — a structural advantage over retrofitting llms.txt onto an existing large docs site. | LOW (once IA is settled) | Depends on: docs-site IA finalized, `docs/` journal mined and merged. |
| **Skills-as-primary-interface, not docs-as-primary-interface, for agent workflows** | Shipping multiple task-shaped skill files (registration, cert distribution, per-language integration, MCP usage, deployment) rather than relying on an agent to navigate a docs site is a genuine differentiator — it matches how coding agents actually discover capability (skill triggers on task shape) better than a "read the whole docs site" expectation. | LOW-MEDIUM per skill, given the pattern is proven | Depends on the underlying workflows being fixed (see table stakes note above) and on the docs site existing as the deeper-detail fallback a skill can point to. |
| **Documented, single non-interactive unlock pattern with an explicit security-tradeoff callout** (see Unlock Lifecycle section) | Vault's ecosystem has a dozen ad hoc third-party "auto-unseal" scripts of wildly varying quality/security precisely because Vault itself is agnostic — Gaia can differentiate by picking and documenting *one* well-reasoned pattern for its (much smaller) threat model, rather than leaving it as an integration exercise. | MEDIUM | See dedicated Unlock Lifecycle section — this is high-value but has real tradeoffs that must be documented, not hidden. |

### Anti-Features (Deliberately Do Not Build)

| Feature | Why Requested | Why Problematic | Alternative |
|---------|---------------|------------------|-------------|
| **Public OSS community scaffolding** (`CONTRIBUTING.md`, `SECURITY.md`, `CODE_OF_CONDUCT.md`, issue/PR templates) | "Every serious open-source repo has these" — surface-level completionism | Explicitly out of scope per PROJECT.md: the audience is the author's team + AI agents, not strangers arriving via GitHub. Building this serves an audience that doesn't exist for this milestone and dilutes the "fix the 4 friction points" focus. | If Gaia ever goes public-facing, revisit in a dedicated milestone with its own audience research. |
| **Marketing landing page / launch site** | "Docs sites usually have a marketing front page" | Explicitly out of scope — the audience is known and doesn't need to be sold. A landing page competes for design/build effort against the actually load-bearing quickstart/reference pages. | Docs site root *is* the quickstart, no separate marketing layer. |
| **Cloud KMS / HSM-based auto-unseal integration** (Vault-style: AWS KMS, GCP KMS, Vault Enterprise HSM) | Vault's "correct" answer to unattended unlock, and the research literature repeatedly flags plain env-var/file-based auto-unseal as "not recommended for production" | Wildly disproportionate to Gaia's stated scale (solo dev / small team, explicitly not competing with Vault's feature completeness). Building a KMS integration is exactly the kind of "new capability while onboarding is broken" scope creep PROJECT.md warns against. Also directly listed as out-of-scope-adjacent (Shamir unseal is explicitly excluded). | Document ONE lightweight, honestly-tradeoffed pattern (e.g., passphrase supplied via a restrictive-permission file referenced by env var, decrypted once at container/service start) with the security tradeoff stated plainly, rather than building infrastructure to eliminate the tradeoff. |
| **Interactive setup wizard / GUI installer as the primary onboarding path** | "Wizards reduce friction for humans" — true, but the audience here explicitly includes unattended agents | An agent cannot reliably drive an interactive multi-prompt wizard (arrow-key menus, TUI confirmation dialogs) the way a human can — every table-stakes onboarding path must be flag-driven and non-interactive-capable, with the existing TUI/wizard as a *human-optional convenience layer*, not the documented agent path. | Keep `gaia setup`'s interactive TUI for humans; document and test the equivalent fully-flagged non-interactive command sequence as the canonical agent path (this is effectively what the quickstart page must be). |
| **Fully auto-generated docs via LLM summarization of source code, unverified** | Tempting given the "100-file docs/ journal to mine" workload — looks like a shortcut | Produces exactly the hallucinated-command / drifted-API failure mode research question 2 flags as the top thing agents get wrong when reading docs (stale paths, methods that don't exist). Auto-generation without verification against actual running behavior would re-introduce the same drift bug currently in the Rust README, at higher volume. | Use codegen only for provably-accurate surfaces (CLI reference generated from Cobra's command tree, config reference generated from the config struct/tags) where the source of truth is unambiguous — not for prose explanation, which still needs a human/agent pass verified against real command output. |
| **One giant single-page mega-doc** (continuation of the current 2000-line README pattern) | Feels like "everything in one place, nothing to get lost" | The opposite is true for both audiences: humans can't scan it, and agents fetching it get a huge, low-signal blob with no stable per-topic anchors to cite or re-fetch selectively — the exact anti-pattern the current README already demonstrates as broken. | Small, single-purpose pages with stable anchors (per the docs-site IA), tied together by clear cross-links and the llms.txt index. |
| **Community forum / Discord / public support channel** | Standard adjunct to a docs site for many OSS projects | No public community exists or is being built this milestone (audience is own team + agents); a support channel with no audience is pure maintenance overhead with zero DX payoff for the stated Core Value. | None needed; troubleshooting page + doctor command serve the actual audience. |

---

## Unlock Lifecycle in Unattended Contexts (Dedicated — Research Area 4)

The daemon starts **locked** by design (memory-only decrypted master key; this must not change — see PROJECT.md compatibility constraint). For a human at a terminal, `gaia unlock` (or the TUI) is fine. For Docker/systemd/CI, three patterns exist in the wild, in increasing order of complexity and decreasing (relative) risk-per-unit-effort for Gaia's scale:

1. **Passphrase via restricted-permission file + env var pointing at it** (e.g., `GAIA_UNLOCK_PASSPHRASE_FILE=/run/secrets/gaia-unlock`, file mode `0400`, owned by the daemon's user). Daemon reads it once at startup (or on an explicit `gaia unlock --passphrase-file`) and does not retain the file open. This mirrors Docker secrets / systemd `LoadCredential=` conventions already familiar to the deployment targets Gaia ships (`deploy/docker`, `deploy/systemd`). **Recommended default pattern** — proportionate to Gaia's threat model, reuses infrastructure operators already have (Docker secrets, systemd credentials), and is honest about the tradeoff (whoever controls that file/credential store controls the master key — no worse than the equivalent tradeoff for the DB encryption key itself).
2. **External unseal-helper sidecar/loop** (the Vault `vault-unseal`-style pattern: a small process polls "is it locked?" and re-supplies the passphrase on restart). More moving parts, more processes with access to the secret, does not clearly improve on pattern 1 for Gaia's scale — note as a documented alternative, not the recommended default.
3. **KMS/HSM-backed auto-unseal.** Explicitly an anti-feature per above — disproportionate complexity, and Gaia does not have (and per PROJECT.md, should not build) the abstraction layer Vault has for pluggable seal backends.

**Recommendation for this milestone:** document and (if not already present) implement pattern 1 only. State the tradeoff plainly in the docs (whoever can read that file can unlock the daemon) rather than pretending it's eliminated — this mirrors the honesty PROJECT.md already models for the `--unsafe` mode warning banner. This is almost certainly the correct point on the complexity/security curve for a tool explicitly not competing with Vault's completeness.

---

## Feature Dependencies

```
Docs-site IA decided (page types: quickstart, concepts, CLI ref, config ref,
deployment guides, troubleshooting)
    └──requires──> flat-markdown mirror / llms.txt generation
                       (can't mirror pages that don't exist yet)

docs/ journal mined for still-true content
    └──requires──> new docs pages written accurately
                       (need the true content extracted before deleting the journal)

Cert-distribution friction fixed (single reduced-friction flow)
    └──requires──> reference integrations (Go/Rust/Next.js) hardened
    └──requires──> agent skill files updated/expanded
                       (a skill or reference app documenting a still-broken
                        flow just formalizes the friction, doesn't remove it)

Unlock-lifecycle friction fixed + documented (pattern 1 above)
    └──requires──> Docker Compose / systemd deployment guides
                       (a deployment guide that stops at "start the container"
                        without a non-interactive unlock story isn't
                        agent-completable — this is the single most
                        core-value-blocking dependency in the whole graph)

gaia doctor command (table stakes)
    └──enhances──> MCP server guardrails (differentiator)
                       (doctor's precondition checks are natural building
                        blocks for MCP tool preflight / confirmation context)

Entry-point signposting (differentiator)
    └──enhances──> Quickstart page (table stakes)
                       (a clean decision tree makes the quickstart script
                        linear instead of branching)

CLI reference generated from Cobra command tree ──conflicts──> hand-maintained
    CLI reference prose
        (pick one generation strategy; hand-maintaining both is the exact
         drift mechanism already found in the Rust client README)

MCP server (differentiator)
    └──requires──> Admin mTLS cert flow (exists)
    └──requires──> Full audit logging (exists)
    └──requires──> Explicit opt-in mechanism (new, small)
```

### Dependency Notes

- **Unlock-lifecycle fix blocks deployment guides, which blocks the reference Docker/systemd integration** — this is the tightest chain in the whole feature set and should be sequenced early. Writing deployment docs before this is fixed produces documentation for a flow that still requires a human.
- **docs/ journal mining blocks new-page accuracy** — skipping straight to writing new pages risks re-losing knowledge that's only recorded in the 100-file journal (the reason PROJECT.md calls for mining before deleting, not deleting-then-recreating from scratch).
- **CLI reference generation strategy conflicts with hand-maintained prose** — this isn't a soft preference, it's the literal mechanism of the drift bug already found (Rust README documenting removed methods). Pick codegen-from-source-of-truth wherever the source is unambiguous.
- **`gaia doctor` enhances but does not block the MCP server** — the MCP server can ship without it, but doctor's precondition-check logic is reusable as the guardrail/preflight layer inside MCP tool handlers, so building doctor first is higher-leverage sequencing even though not a hard dependency.

---

## MVP Definition

### Launch With (this milestone)

Directly required for the Core Value test to pass at all:

- [ ] Docs-site IA + skeleton (quickstart, concepts, CLI ref, config ref, deployment guides, troubleshooting) — nothing else can be built/verified against a target IA until this exists
- [ ] `docs/` journal mined, merged into new pages, journal deleted
- [ ] Cert-distribution friction fix (concrete product change, not just docs) — named directly in PROJECT.md as an active requirement, and it's the first place an agent stalls
- [ ] Unlock-lifecycle fix (pattern 1: file-based passphrase supply) + documentation — the second stall point, and blocks deployment guides
- [ ] Entry-point signposting (single decision surface for init/setup/start/--unsafe/ephemeral)
- [ ] `gaia doctor` command (human + `--json` output)
- [ ] llms.txt + flat-markdown mirror of the finished docs site
- [ ] 3 reference integrations hardened and re-verified (Go, Rust/Actix, Next.js)
- [ ] Docker Compose + systemd deployment guides, verified against the fixed unlock flow
- [ ] Agent skill files expanded from `consuming-gaia-secrets` (registration+certs, per-language integration, deployment, MCP usage)
- [ ] MCP server with guardrails (opt-in, admin cert required, audited, confirmation on destructive ops)

### Add After Validation (later in this milestone, if sequencing requires it)

- [ ] `gaia doctor --json` machine-readable schema stabilized once real agent usage shows what fields matter (ship a basic version day one; iterate the schema after dogfooding)
- [ ] Ansible reference integration hardening (Docker Compose + systemd are higher-value first; Ansible is already an existing asset, lower urgency)

### Future Consideration (beyond this milestone)

- [ ] CI-enforced doc-drift checks (e.g., a test that fails if Cobra command tree diverges from the generated CLI reference) — valuable but is process/tooling hardening, not part of the initial adoption-layer build
- [ ] Public OSS scaffolding — only if/when Gaia's audience actually changes to include the public; explicitly not this milestone's concern
- [ ] KMS/HSM auto-unseal — only if Gaia's deployment scale genuinely outgrows solo-dev/small-team; treat as a signal that Gaia has out-scaled its own design constraints, not a routine roadmap item

---

## Feature Prioritization Matrix

| Feature | User Value | Implementation Cost | Priority |
|---------|------------|---------------------|----------|
| Cert-distribution friction fix | HIGH | MEDIUM | P1 |
| Unlock-lifecycle fix + docs | HIGH | MEDIUM | P1 |
| Docs-site IA + skeleton | HIGH | MEDIUM | P1 |
| `docs/` journal mining + dedup | HIGH | MEDIUM | P1 |
| Entry-point signposting | HIGH | LOW-MEDIUM | P1 |
| `gaia doctor` | HIGH | MEDIUM | P1 |
| llms.txt + flat-markdown mirror | MEDIUM-HIGH | LOW-MEDIUM | P1 |
| Reference integrations (Go/Rust/Next.js) hardened | HIGH | MEDIUM-HIGH | P1 |
| Docker Compose / systemd deployment guides | HIGH | MEDIUM | P1 |
| Agent skill files (expanded) | HIGH | LOW-MEDIUM | P1 |
| MCP server with guardrails | HIGH | HIGH | P1 (per PROJECT.md decision, not deferrable) |
| CLI reference generated from Cobra tree | MEDIUM | MEDIUM | P2 |
| Config reference table | MEDIUM | LOW-MEDIUM | P2 |
| Troubleshooting error-map page | MEDIUM-HIGH | LOW-MEDIUM | P2 |
| `gaia doctor --json` schema hardening | MEDIUM | LOW | P3 |
| CI doc-drift enforcement | MEDIUM | MEDIUM | P3 (future) |

**Priority key:** P1 = must have for this milestone's Core Value test to pass; P2 = should have, high leverage but not individually blocking; P3 = nice to have / future.

---

## Competitor Feature Analysis

| Feature | HashiCorp Vault | Infisical / Doppler | SOPS + age | Gaia's Approach |
|---------|------------------|----------------------|------------|------------------|
| Docs IA | Concepts → Guides → CLI ref → HTTP API ref → Tutorials, split further by role (`tctl`/`tsh` model in Teleport) | Cloud-first quickstart (10–15 min); self-host docs exist but are secondary and admit 1–3 hr setup | Minimal — a README and a handful of usage docs; simplicity is the whole feature | Mirror Vault's IA shape (concepts/guides/CLI ref/deploy/troubleshooting) at 1/10th the surface area — do not replicate Vault's secret-engine sprawl |
| Unattended unlock | Auto-unseal via KMS/HSM/Vault-Enterprise (heavyweight, "not recommended" for the plain env-var variant per multiple sources) | Cloud-hosted sidesteps the problem entirely; self-host punts it to the operator | N/A (age has no "locked" runtime state — decrypt-on-demand from a static key file) | File-based passphrase supply (Docker secrets / systemd credential convention) — proportionate middle ground, documented tradeoff, no KMS dependency |
| Agent-facing integration surface | None first-party (third-party MCP servers exist in the wild, not HashiCorp-maintained) | None first-party found | N/A — not a networked service | **First-party MCP server with guardrails** — a genuine differentiator versus every comparable tool researched |
| Agent-readable docs | Not confirmed to ship llms.txt | Not confirmed to ship llms.txt | N/A | llms.txt + flat-markdown mirror generated from the same Nextra source as the human docs — avoids the retrofit-drift risk larger sites have |
| "Doctor"/diagnose command | `vault status` exists but is narrower (seal state only, not certs/permissions/config) | Not found as a first-party pattern | N/A | `gaia doctor` covering the full precondition chain (daemon reachable, DB unlocked, certs valid+permissioned, policy allows caller) |
| Example/reference integrations | Extensive but generic (many languages, shallow depth per language) | SDK-per-language, moderate depth | N/A | 3 deep, CI-verified reference integrations (Go, Rust/Actix, Next.js) matching Gaia's actual 3 client libraries — narrower but load-bearing, not decorative |

---

## Sources

- [The /llms.txt file – llms-txt](https://llmstxt.org/)
- [What is llms.txt? Breaking down the skepticism — Mintlify](https://www.mintlify.com/blog/what-is-llms-txt)
- [llms.txt: Making Your Project Discoverable to AI Agents — AgentPatterns.ai](https://www.agentpatterns.ai/standards/llms-txt/)
- [Vault product documentation | HashiCorp Developer](https://developer.hashicorp.com/vault/docs)
- [Vault HTTP API | HashiCorp Developer](https://developer.hashicorp.com/vault/api-docs)
- [Vault Tutorials | HashiCorp Developer](https://developer.hashicorp.com/vault/tutorials)
- [Infisical vs Doppler: Comparison](https://infisical.com/infisical-vs-doppler)
- [Secrets Management Tools in 2026: An S–F Tier List, Ranked by Developer Experience | Capy](https://www.capy.sc/blog/best-secrets-management-tools-for-developers-2026)
- [GitHub - lrstanley/vault-unseal: auto-unseal utility for Hashicorp Vault](https://github.com/lrstanley/vault-unseal)
- [HashiCorp Vault Auto Unseal for On-Premise Servers | Felipe](https://fespinoza.net/2019-08-16/Basic-Hashicorp-Vault-Autounseal)
- [Designing MCP for the Age of AI Agents — Harness](https://www.harness.io/blog/harness-mcp-server-redesign)
- [MCP Server Safety: Human-in-the-Loop Controls & Risk Assessment | Zeo](https://zeo.org/resources/blog/mcp-server-safety-human-in-the-loop-controls-risk-assessment)
- [Tools - Model Context Protocol specification](https://modelcontextprotocol.io/specification/2025-11-25/server/tools)
- [MCP Server Anti-Patterns: Design Mistakes 2026 Guide](https://www.digitalapplied.com/blog/mcp-server-anti-patterns-design-mistakes-2026-developer-guide)
- [Salesforce CLI doctor Commands Reference](https://developer.salesforce.com/docs/platform/salesforce-cli-reference/guide/cli_reference_doctor.html)
- [Flutter Doctor: Diagnosing Setup Problems](https://mailharshkhatri.medium.com/flutter-doctor-diagnosing-setup-problems-768bcf783ae4)
- [Laravel Doctor: Diagnose Your App With One Artisan Command](https://laravel-news.com/laravel-doctor-first-party-diagnostics-for-your-application)
- [GitHub - getsops/sops: Simple and flexible tool for managing secrets](https://github.com/getsops/sops)
- [Age | SOPS: Secrets OPerationS](https://getsops.io/docs/usage/identities/age/)
- [SOPS + Age: Modern Secrets Management for Teams | wg/all](https://wgall.com/blog/2026-03-18-sops-age-secrets-management.html)
- [Teleport Reference Guides](https://goteleport.com/docs/reference/)
- [tctl Reference | Teleport](https://goteleport.com/docs/reference/cli/tctl/)
- [tsh Reference | Teleport](https://goteleport.com/docs/reference/cli/tsh/)
- [The Definitive Guide to AGENTS.md & Documentation Routing for AI Coding Agents](https://gist.github.com/opj161/f843c6a5c9d180374e560c1229707708)
- [Make Example Code Copy Pastable | Better world by better software](https://glebbahmutov.com/blog/make-example-code-copy-pastable/)
- Internal: `/Users/miroslavmitrovic/workspace/gaia/.planning/PROJECT.md`
- Internal: `/Users/miroslavmitrovic/workspace/gaia/.claude/skills/consuming-gaia-secrets/SKILL.md`

---
*Feature research for: Gaia adoption/DX/agent-integration layer*
*Researched: 2026-08-08*
