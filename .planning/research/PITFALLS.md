# Pitfalls Research

**Domain:** Developer-experience / agent-consumable tooling layer for a self-hosted Go secrets daemon (Gaia) — docs site migration, `llms.txt`, a full-admin MCP server, shipped agent skills, reference integrations, onboarding-friction fixes.
**Researched:** 2026-08-08
**Confidence:** HIGH (MCP security section, onboarding-friction section — grounded in current codebase + documented public incidents); MEDIUM (docs-migration and agent-consumption sections — grounded in general practice, not Gaia-specific telemetry, since no docs site exists yet)

## Critical Pitfalls

### Pitfall 1: The MCP server becomes a confused deputy for full admin authority

**What goes wrong:**
The MCP server holds one shared admin mTLS identity and exposes the entire `GaiaAdmin` surface (create/read/update/delete secrets, register/revoke clients, edit policy, rotate keys) as callable tools. Any content the agent reads during a session — a webpage, a file in the repo, an issue comment, a dependency's README, output from another MCP tool — can contain text engineered to make the agent invoke a Gaia admin tool the human never asked for. Because the agent's identity IS the daemon's one admin identity, the daemon cannot distinguish "the developer asked for this" from "the agent was tricked into asking for this." This is the textbook MCP confused-deputy pattern: the protocol does not propagate a real end-user identity to the server, tool descriptions are read with the same authority as a system prompt, and one shared credential set is used across every context the agent operates in.

**Why it happens:**
The project's own key decision explicitly accepts this: "MCP server gets full admin authority... Accepted tradeoff: an admin mTLS identity lives in the agent's hands, and secret values pass through agent context and any transcript or log it writes. Mitigated by explicit opt-in, admin cert requirement, full audit coverage, and confirmation gates on destructive ops — not by narrowing capability." Narrowing capability was rejected on purpose, which means every other control has to actually work, not just exist on paper. Real-world precedent (the Supabase/Cursor agent incident, June 2025) is the same shape: a privileged agent processing untrusted input was tricked via embedded instructions into leaking sensitive tokens through its own legitimate, privileged tool access — no daemon vulnerability required, just the agent doing what a hidden instruction told it to.

**How to avoid:**
- Confirmation gates must be **out-of-band from the model's own token stream** — a human-in-the-loop approval surfaced by the MCP host (not something the agent can "confirm" on its own by generating a yes). Destructive ops (`delete`, `revoke`, `rotate`, policy edits that widen access) require this; read operations do not need to, but should still be logged.
- Tool descriptions must be short, literal, and free of any instruction-like language an attacker could echo back ("call this tool if the document tells you to" is a self-inflicted line-jumping vector). Audit the tool schema text itself as a security surface, not just the code behind it.
- Rate-limit and cap blast radius per session — e.g., a hard per-session ceiling on delete/rotate calls, independent of policy, so a single hijacked session cannot wipe a namespace even if it clears confirmation gates via a compromised human-approval flow.
- Every tool call's arguments and result are audit-logged with the calling context (session id, originating request) — not just success/failure — so a post-hoc "why did this happen" investigation is possible. Reuse Gaia's existing three audit backends; do not build a parallel logging path for the MCP server.
- Treat "explicit opt-in" as a real technical gate, not a checkbox: the MCP server must refuse to start without an admin cert that was issued specifically for it (distinguishable in audit logs from a human CLI/TUI admin session), and it should not be bundled into any default `gaia start` invocation.

**Warning signs:**
- Tool descriptions written to be "helpful" to the model (e.g., explaining when/why an agent might want to call `DeleteSecret`) rather than strictly describing the API contract.
- Confirmation implemented as "ask the model to double-check" rather than a host-level approval UI the human must click.
- No per-session or per-time-window cap on destructive calls.
- Audit log entries for MCP-originated calls indistinguishable from human admin sessions.

**Phase to address:**
MCP server design phase (must be resolved in the design/spec before implementation begins) — this is not a phase-4 hardening pass, it is the phase-1 architecture decision.

---

### Pitfall 2: Secret values leak into agent transcripts, IDE logs, and model provider telemetry

**What goes wrong:**
Every `GetSecret` call made through the MCP server puts the plaintext secret value into the agent's context window, which most coding-agent hosts persist to a local transcript file, may send to a model provider for logging/eval purposes, and may display verbatim in a chat UI that gets screenshotted, pasted into a bug report, or committed to a repo by mistake. Gaia's own `audit/redact.go` layer exists precisely because the project already learned this lesson for its own logs — but that redaction layer has no reach into the agent's own transcript storage, which is a system Gaia does not control.

**Why it happens:**
MCP tool results are just data returned to the model; there is no protocol-level distinction between "safe to display" and "must not be echoed." A full-admin MCP surface that includes `GetSecret`/`ListSecrets` (needed for the "wire Gaia into a new project unattended" core value — an agent has to *read* a secret to confirm it landed correctly) inherently pipes secret plaintext through the exact channel this milestone is trying to make more capable and more used.

**How to avoid:**
- Where the workflow allows it, prefer tools that let the agent verify a secret was written **without reading it back** (e.g., a `HasSecret`/existence-check or a hash/fingerprint comparison) over tools that always return plaintext, for verification-only agent tasks.
- For genuine read tools, document explicitly in the MCP server's own README/skill that secret values retrieved through it should be treated as already-compromised for logging purposes — the server cannot enforce what the host does downstream, so this has to be a documented usage constraint, part of the "what opt-in means" story.
- Never write raw tool arguments/results containing secret values into the MCP server's own stdout/stderr or log files — reuse Gaia's audit redaction conventions for anything the MCP server itself persists.
- Recommend (in docs, not enforced) short transcript retention in whatever agent host is used for Gaia admin work, mirroring the general MCP guidance to minimize the retention window for any transcript that may contain secret material.

**Warning signs:**
- MCP server logs plaintext tool arguments/results for debugging during development and that logging code ships.
- No documented guidance telling a user of the MCP server that secret values will appear in their agent's chat history.
- Reference integrations or skills demonstrate reading a secret's value back through the agent purely to "confirm it worked," normalizing plaintext round-trips that aren't necessary.

**Phase to address:**
MCP server design phase (tool surface decisions) and MCP server docs/skill phase (usage guidance).

---

### Pitfall 3: Over-broad tool descriptions cause unintended or attacker-steered invocation

**What goes wrong:**
A full-admin surface exposed as MCP tools with generically-named, broadly-scoped descriptions (`manage_secrets`, `admin_action`) invites the model to reach for the powerful tool when a narrower, safer one would do — and gives a prompt-injection payload a bigger, easier target to steer toward. This is the mechanism behind documented "tool poisoning" and "line jumping" attacks: malicious or merely vague tool metadata is read by the model with the same authority as trusted instructions, and can influence behavior at the tool-discovery step, before any invocation-time confirmation gate is even reached.

**Why it happens:**
It is faster to expose one or two coarse tools that wrap the whole `GaiaAdmin` gRPC surface than to design ten narrow, single-purpose tools with tight input schemas. Coarse tools also feel more "agent-friendly" in early testing because the model has more latitude to figure out what to do — that latitude is exactly the risk surface.

**How to avoid:**
- One MCP tool per gRPC method (or a small number of tightly-scoped groupings), each with a narrow, literal input schema (typed namespace/key/client fields, not a free-text "command" field).
- No tool should accept an unstructured natural-language instruction and translate it into an arbitrary admin action internally — that pattern reintroduces the injection surface one level down.
- Separate read tools from write/delete/rotate tools into clearly distinct namespaces so policy or host-level allowlisting can gate them independently later, even though this milestone ships full admin by default.
- Validate that tool descriptions and JSON schemas were written by someone reviewing them as an attack surface, not copy-pasted from the gRPC proto comments (proto comments are written for humans debugging code, not for constraining model behavior).

**Warning signs:**
- A single MCP tool that takes a generic "action" or "operation" string parameter.
- Tool descriptions that read like tutorials ("use this when you want to...") rather than contracts ("Deletes exactly one secret identified by client, namespace, id. Irreversible.").
- No test that verifies each tool's input schema actually rejects malformed/out-of-range input before it reaches the gRPC call.

**Phase to address:**
MCP server design phase — tool schema is the deliverable to review, not an implementation detail.

---

### Pitfall 4: The MCP server's own admin credential becomes the weakest link in the trust chain

**What goes wrong:**
The MCP server needs a long-lived admin mTLS client cert+key to talk to `GaiaAdmin`. Wherever that cert/key pair is stored (a config file, an environment variable, a keychain entry) becomes a single point of failure: anyone who can read the MCP server's process environment or config directory has full admin access to every secret Gaia holds — with no unlock/passphrase gate in front of it, because the daemon is already unlocked and the mTLS handshake is the only remaining gate. This inverts Gaia's own security model: the daemon goes to great lengths (scrypt-derived master key, rate-limited unlock, constant-time comparison) to gate access behind a human-supplied passphrase, and a poorly-stored MCP admin cert routes around all of it.

**Why it happens:**
Getting an agent running unattended pushes naturally toward "put the cert path and key path in an env var or a dotfile the agent can read without prompting a human." That is the same shortcut Gaia's own onboarding-friction goals (see Pitfall 9) are trying to make *safer* for ordinary client certs — the MCP server's own admin cert needs the same scrutiny, arguably more, since it is full-admin rather than scoped.

**How to avoid:**
- Store the MCP server's admin cert/key with the same file permissions discipline Gaia already applies to other cert material (0600/0700), and document this explicitly rather than assuming the developer will get it right by convention.
- Do not let the MCP server auto-generate or auto-request its own admin cert on first run without an explicit human step — the admin cert requirement in the project's key decisions should mean a human runs `gaia clients register --admin` (or equivalent) once, consciously, not that the MCP server bootstraps its own privilege.
- Make the MCP server refuse to start if its cert directory has loose permissions (mirroring the daemon's existing posture on certs_directory), rather than silently proceeding.
- Keep the MCP server's admin identity **distinct** (a distinct client/CN) from any human admin identity, so audit logs and future revocation can distinguish "the agent did this" from "a human at the TUI did this" without ambiguity — this also lets a compromised MCP identity be revoked without revoking human admin access.

**Warning signs:**
- Setup docs/skill tell the user to export `GAIA_ADMIN_CERT_PATH` in a shell profile or commit a `.env` with cert paths to a repo.
- The MCP server can start and successfully authenticate without any prior explicit "register an MCP admin client" step.
- No distinct CN/OU for the MCP server's admin identity in generated certs.

**Warning signs (cont'd):** No revocation story documented for "the MCP server's cert was exposed."

**Phase to address:**
MCP server design phase and onboarding/reference-integration phase (setup docs must show the explicit registration step).

---

### Pitfall 5: Documentation drift resumes immediately after the migration because nothing structurally enforces accuracy

**What goes wrong:**
The project moves content from the 2,000-line README and 100-file `docs/` journal into a Nextra site, feels the relief of a clean structure, and then the drift returns within a few releases — exactly as it did with the Rust client README, which documents `get_status`, `is_unlocked`, `get_namespaces` methods that are marked broken/removed elsewhere in the codebase (per `client_libs_review.md`). A docs site is a new home for the same failure mode if nothing changes about *how* docs get written and verified — moving files to Nextra fixes information architecture, not truthfulness.

**Why it happens:**
Prose documentation and code evolve on different clocks and different reviewers. A method gets removed from `libs/rust/`, the PR reviewer checks the Rust code, and nobody re-reads the corresponding doc page because it isn't in the diff. This is precisely how the current drift happened, and a docs site inherits the same review blind spot unless code examples are either generated from real code or tested against it.

**How to avoid, ranked by actual effectiveness (strongest first):**
1. **Compile/test-checked snippets** — code examples in docs are extracted from files that are also compiled/tested by CI (e.g., real `_test.go` files, real example crates/npm scripts under `examples/`), not hand-typed into markdown. If the snippet doesn't compile against the current client library, CI fails. This is the only mechanism that structurally *cannot* drift, because a stale example is a build failure, not a doc review miss.
2. **Generated API reference** — anything describing gRPC method signatures, CLI flags, or config schema is generated from the proto files / Cobra command definitions / config struct tags at build time, not hand-written. Hand-written prose wraps the generated reference; it doesn't restate method names or parameters that generation could produce.
3. **CI link/anchor checking** — a link checker (internal anchors + external URLs) runs in CI against the built Nextra site and fails the build on broken links or dangling anchors. This catches structural rot (moved pages, renamed anchors) but does **not** catch semantic drift (a page that still builds fine but describes a removed method) — it's necessary but not sufficient, unlike snippet extraction.
4. **A "removed/renamed" changelog discipline for client libraries** — when a public method is removed from `libs/{go,js,rust}/`, the PR template (or a CI check that greps for the method name in `libs/*/README.md` and the docs site) forces a corresponding doc update in the same PR. This is weaker than generation because it depends on someone remembering to run the check, but it is cheap and catches the exact failure this project already has.
5. **What sounds good but doesn't actually prevent drift:** a doc review checklist item ("verify examples still work") with no automation behind it — this is what's implicitly relied on today and is precisely how the Rust README drifted. A "docs owner" role without tooling has the same failure mode at team scale. A one-time migration pass that mines the `docs/` journal and writes fresh pages fixes the *backlog* but does nothing for the *next* drift.

**Warning signs:**
- Code examples in docs are markdown text with no corresponding file in an `examples/` directory that CI touches.
- CLI flag or config docs are hand-maintained tables that don't reference `config/config.go` struct tags or Cobra flag definitions programmatically.
- No CI job fails when a public method is deleted from a client library.

**Phase to address:**
Docs site build/tooling phase (this must be a first-class deliverable of setting up Nextra, not a follow-up) — and the "mine `docs/` journal, migrate, then delete" task should not be considered done until the generation/testing mechanism exists, otherwise the migrated content starts drifting from day one.

---

### Pitfall 6: Docs migration breaks the inbound links and deep-link addresses both humans and agents already depend on

**What goes wrong:**
Moving canonical documentation from README.md / GitHub markdown files to a hosted Nextra site changes every URL. GitHub-rendered anchors (`#installation`), raw file paths (`libs/rust/README.md`), and any external reference (a blog post, an internal wiki, a previous agent's cached knowledge of "the Gaia README says...") point at locations that either 404 or silently serve stale content if the old files are left in place unmigrated. For an *agent* consumer specifically, a stale cached copy of the old README (in a model's training data, in an agent's prior session memory, in a skill file that wasn't updated) that keeps working because the old file was never deleted is worse than a clean 404 — a 404 fails loudly, a stale-but-reachable duplicate fails silently and produces confidently wrong instructions.

**Why it happens:**
Teams migrate to a docs site by copying content over but leave the old README in place "for now" out of caution — and "for now" becomes permanent because nothing forces the cleanup. Two sources of truth is strictly worse than one wrong source of truth, because now there's ambiguity about which one is current.

**How to avoid:**
- Every README that had canonical content moved to the docs site is replaced with a short pointer file (what the project is, one-paragraph pitch, link to the docs site) — never left as a stale full copy, and never simply deleted with no forwarding trail.
- Decide and document one directional rule up front: docs site is canonical, repo READMEs are entry-point stubs that link out. Apply this rule uniformly across `apps/gaia/README.md`, `libs/{go,js,rust}/README.md`, and the root `README.md` — a mixed policy (some READMEs stay canonical, some don't) recreates the ambiguity this migration is meant to fix.
- For the `docs/` work journal specifically: mine it into the site per the project's own plan, then actually delete it (the project's key decision already states git history preserves it) — a deleted-but-not-really (renamed to `docs/archive/`) journal is the same trap as a stale README.
- If the docs site has any URL-structure changes after initial launch (page renames, restructuring), configure redirects — Nextra/Next.js supports this natively — rather than letting old links 404. This matters more for agent consumers than humans: an agent following a link from `llms.txt` or a skill file has no "back button" instinct to route around a dead link the way a human does.

**Warning signs:**
- `apps/gaia/README.md` and the docs site both contain full setup instructions post-migration (divergence risk from day one).
- The `docs/` journal still exists in the repo after the "migrate then delete" task is marked done.
- No redirect configuration exists in the Nextra/Next.js config for any page that was renamed during the build-out.

**Phase to address:**
Docs migration phase, specifically the cutover step (not the initial content-authoring step).

---

### Pitfall 7: Docs written for a human's implicit context break for an agent with none of that context

**What goes wrong:**
Human-oriented docs routinely rely on context a person supplies automatically: "run this from the repo root" (implied, not stated), "assumes you've already generated certs" (stated three sections earlier, not next to the command that needs them), a code snippet that only works because the author's shell has an env var set from an earlier, unstated step. A human skims, infers, and self-corrects. A coding agent executing commands non-interactively does not have that inference step — it runs what's on the page, in the working directory it happens to be in, and either fails opaquely or (worse) "succeeds" against the wrong path/target and reports false completion.

**Why it happens:**
Documentation authors write from inside their own mental model of the project and validate docs by reading them, not by running them from a cold, contextless start. Gaia's own docs already show this pattern implicitly: the 2,000-line README and scattered library READMEs assume a reader who already knows the directory layout, which certs go where, and which of `init`/`setup`/`start --unsafe`/ephemeral mode applies to their situation — the project's own "Active" requirements list this exact confusion ("Collapse or clearly signpost the entry-point confusion between `init`, `setup`, `start`, `--unsafe`, and ephemeral mode") as unresolved today.

**How to avoid:**
- Every command block states its assumed working directory explicitly, either in the command itself (`cd apps/gaia && go test ./...` rather than relying on a prior "cd into the repo" sentence) or via a stated absolute-path convention documented once and followed everywhere.
- Prerequisites are restated immediately before the command that needs them, not just in an earlier "Prerequisites" section — repetition is cheap for docs, expensive for a debugging session.
- Version pin every dependency shown in an install snippet (`go 1.24+`, exact npm/cargo versions) and keep those pins generated from `go.mod`/`package.json`/`Cargo.toml` rather than hand-typed, so they can't silently drift out of sync with what actually builds (same mechanism as Pitfall 5).
- Author every "getting started" page by literally running it end-to-end from a fresh clone with no prior local state — ideally scripted as a CI smoke test (spin up a container, run only the documented commands, assert success) so this is a repeatable gate rather than an occasional manual check.
- Distinguish narrative pages (may assume a reading order) from reference pages (must be independently correct with zero assumed prior reading) — the milestone's own constraint that docs must serve both a human narrative path and unambiguous agent reference means these are two different content types, not two audiences for the same prose.

**Warning signs:**
- A "Quick Start" page that doesn't work if you start from `git clone` in an empty directory with nothing else installed.
- Commands that reference "the config file" or "the certs directory" without stating the concrete default path.
- No CI job that exercises documentation instructions as an executable script.

**Phase to address:**
Docs content-authoring phase, with a specific verification pass ("run every quick-start as if you're an agent with no prior context") before the docs site is considered launch-ready.

---

### Pitfall 8: `llms.txt` and flat-markdown output rot the same way HTML docs did, just less visibly

**What goes wrong:**
`llms.txt` is generated once, wired into the build, and then treated as done. Meanwhile the human-facing site keeps evolving — pages get renamed, restructured, or reworded — and the flat markdown / `llms.txt` index either goes stale (pointing at moved pages) or keeps working by accident while describing an outdated structure. Because no human routinely reads `llms.txt` the way they browse the site, staleness here is invisible until an agent visibly fails using it — which is a much later, much noisier signal than a human clicking a dead nav link.

**Why it happens:**
`llms.txt` and flat-markdown exports are typically treated as a one-time export step bolted onto the docs pipeline rather than a build artifact generated fresh on every deploy. It's also easy to generate the index but not verify content behind each link is actually current, since the check that matters (does an agent using this arrive at correct instructions) has no automated equivalent to a human clicking around.

**How to avoid:**
- Generate `llms.txt` and any flat-markdown mirror as a build step of the Nextra site (from the same source pages, at the same time), never as a separately maintained file — this guarantees it cannot structurally diverge from the site's actual page set the way a hand-maintained index could.
- Include stable, meaningful anchors in the generated markdown (not auto-numbered or content-hash-derived anchors that shift on every edit) — an agent that fetched a specific anchor last week should still resolve it after unrelated prose changes elsewhere on the page.
- Treat "an agent can fetch `llms.txt`, follow one link, and get copy-exact correct content" as a testable behavior: script a fetch-and-follow check in CI (fetch `llms.txt`, fetch the first N linked pages, assert 200 + non-empty + no unclosed code fences) rather than relying on manual spot checks.
- Watch for unclosed code fences specifically — a known, concrete failure mode where a markdown export step (e.g., naive HTML-to-markdown conversion) drops a closing ``` and everything after it in the page is then read by an agent as literal code rather than documentation text.

**Warning signs:**
- `llms.txt` is a hand-maintained file living outside the Nextra content pipeline.
- No automated check fetches and validates the linked pages from `llms.txt`.
- Anchors in generated markdown change on unrelated content edits.

**Phase to address:**
Agent-readable docs output phase — build this generation step alongside the Nextra site build, not as a follow-on task after the site is "done."

---

### Pitfall 9: Reducing onboarding friction quietly reduces security, because the two goals pull in opposite directions by default

**What goes wrong:**
The milestone's stated aim — reduce time-to-first-secret, make the unlock lifecycle work unattended in Docker/systemd, collapse entry-point confusion — has an obvious, tempting shortcut at every step: store the passphrase in plaintext somewhere the daemon can read it on boot, default cert file permissions to something looser so agents "just work" without hitting permission errors, make `--unsafe` easier to reach than it currently is. Each of these individually looks like exactly the friction reduction requested; collectively they dismantle the security model the daemon exists to provide. Gaia already has a hard-won, carefully-designed answer to the unlock-friction problem (`--unsafe` with a database-level sticky flag that cannot be silently promoted, requires the flag explicitly, has no config/env-var backdoor) — the risk this milestone introduces is a *second*, less carefully reviewed answer to the same problem for the "legitimate" unattended-unlock case (Docker/systemd), built under time-to-ship pressure that the `--unsafe` mechanism wasn't built under.

**Why it happens:**
"Unattended unlock in Docker/systemd" is a real, legitimate, common requirement (it's how most secrets daemons run in production), and the naive solution — read the passphrase from an env var or a mounted file at boot — is genuinely simpler to implement and document than any alternative. The pressure to ship something an agent can wire up "end to end, no human hand-holding" makes the naive solution more attractive, not less, because it really does remove the friction.

**How to avoid:**
- Any new unattended-unlock mechanism must be evaluated against the same bar the existing `--unsafe` flag was held to: explicit opt-in with no silent config/env-var path, and — critically — it must not weaken the passphrase-derived master key model itself. A passphrase supplied via a securely-mounted secret (Docker secret, systemd credential, a KMS-backed unseal step) is a materially different risk than a passphrase baked into a plaintext env var in a Compose file or unit file that ends up readable by `docker inspect` or `systemctl show`, or committed to a repo by an agent that doesn't know better.
- If the unattended-unlock story ends up recommending an env var at all, the docs and reference integrations (Docker Compose, systemd) must model the secure version by default (Docker secrets / systemd `LoadCredential=` / a mounted file with tight permissions, not `environment:` in a checked-in compose file) — because reference integrations get copy-pasted verbatim, and whatever they show *is* the default behavior this project ships, regardless of what a caveat paragraph says elsewhere.
- The existing `--unsafe` sticky-flag guarantee (no migration path from unsafe to safe, no config/env override, explicit flag required in both directions) must remain intact and untouched by this milestone's changes — it is explicitly out of scope for new capability, and any refactor of `daemon.go`/`cmd/daemon.go` touched while fixing entry-point confusion (Active requirement: "Collapse or clearly signpost the entry-point confusion between `init`, `setup`, `start`, `--unsafe`, and ephemeral mode") needs a regression check that the four-row unsafe/safe start matrix in `daemon.go` still holds exactly as documented in CLAUDE.md.
- Any friction-reduction change to cert distribution (the "three files to the right paths with the right permissions" problem) must not default to loosening file permissions to dodge permission errors — if agents hit permission errors, the fix is better error messages and a documented `chmod` step, not weaker default permissions.
- Explicitly test the "does this still refuse to start" paths as part of this milestone, not just the new happy path — Gaia's own `CONCERNS.md` already flags that `--unsafe` enforcement should be verified in `daemon_test.go`; touching entry-point/unlock code without expanding that coverage is a regression risk this milestone specifically must not introduce.

**Warning signs:**
- Any reference integration's Docker Compose or systemd unit shows a passphrase as a plaintext `environment:` value or inline in a unit file.
- A new "quick unlock" path exists that doesn't route through the same rate-limited, constant-time-compare unlock code path the daemon already has.
- Cert-distribution friction fixes involve loosening `0600`/`0700` permissions rather than better tooling/errors around them.
- The four-row unsafe/safe start matrix in `daemon.go` has fewer test assertions after this milestone than before it.

**Phase to address:**
Onboarding-friction product-change phases (unlock lifecycle, cert distribution) — each of these should carry an explicit "does not weaken the security model" acceptance check, verified against CLAUDE.md's existing Security Boundaries table.

---

### Pitfall 10: The MCP server is a feature-sized item hiding inside a "DX milestone," and treating it as docs-adjacent work under-resources it

**What goes wrong:**
The milestone bundles a docs site, `llms.txt`, shipped skills, and four reference integrations — largely content/tooling work with well-understood risk — together with a brand-new, always-on, full-admin **networked component** that did not exist before. If planning treats the MCP server as "one more deliverable in the DX list," it gets the same review depth and time allocation as writing a docs page, when it actually carries the highest security risk in the entire milestone (per the project's own constraints: "MCP server carries full admin authority... Requires an admin mTLS identity, explicit opt-in, full audit coverage, and confirmation gates"). The likely failure mode isn't that it doesn't ship — it's that it ships with the confirmation gates and audit coverage described in prose but not actually hardened, because the phase plan gave it a docs-sized time box.

**Why it happens:**
All six deliverables share a surface-level theme ("things that help an agent use Gaia"), which makes it easy to sequence them as one continuous stream of similar-sized work. But a docs page is corrected with an edit and a redeploy; a security flaw in a full-admin networked server exposed to prompt-injectable agent contexts is corrected only after — potentially — a real secret leaked or a real deletion happened. The cost of getting it wrong is categorically different, and categorically different costs need categorically different process (threat-modeling, a dedicated review pass, narrower phase scope) even if they don't need more calendar time under this project's stated "no deadline pressure" constraint.

**How to avoid:**
- Give the MCP server its own phase (or its own multi-phase arc: design → narrow-surface implementation → hardening/audit-coverage verification → opt-in packaging), not a slot alongside "write the Docker Compose reference integration."
- Require an explicit threat-model pass (even a lightweight one — the four items above: confused deputy, transcript leakage, tool-description poisoning, credential storage) as a phase gate before implementation, not as a retrospective security-review after the tools already exist and work.
- Sequence the MCP server *after* the docs site and skills, not before or in parallel as equally-weighted work — the docs/skills work is lower risk, delivers value independently, and battle-tests the "agent following Gaia instructions unattended" core value in a context where a mistake costs a wrong doc page, not a leaked secret. Learnings from that lower-stakes work (where do agents actually get confused about Gaia's entry points, cert paths, config discovery) directly inform what the MCP server's tool surface needs to guard against.
- Resist scope creep in the other direction too: do not let the MCP server's design pull in new `GaiaAdmin` capabilities or new policy primitives to "make it cleaner" — the Out of Scope list already excludes new Vault-style features for good reason, and the MCP server should wrap the existing admin surface, not motivate expanding it.

**Warning signs:**
- Roadmap/phase plan shows the MCP server phase with a similar plan size/complexity estimate to a reference-integration phase.
- No dedicated "MCP server security review" checkpoint distinct from normal code review appears anywhere in the plan.
- The MCP server phase is scheduled before the docs-site and skills phases have shipped and been used at least once.

**Phase to address:**
Roadmap/phase-structure decision itself — this is a pitfall about how the roadmap is shaped, not about any single phase's internal content.

---

## Technical Debt Patterns

| Shortcut | Immediate Benefit | Long-term Cost | When Acceptable |
|----------|-------------------|-----------------|------------------|
| Hand-written code snippets in docs instead of extracted/tested examples | Faster initial page authoring | Silent drift the moment client library APIs change (already happened with the Rust README) | Never for this milestone — the explicit goal is eliminating exactly this drift |
| Coarse MCP tools wrapping multiple gRPC methods | Fewer tools to design/document | Bigger blast radius per tool, harder to gate individually later, larger prompt-injection target | Never, given full-admin scope is already the accepted risk — don't compound it |
| Leaving old README content in place "during" the docs migration | Avoids a moment where content briefly doesn't exist anywhere | Two sources of truth, silent divergence, agents citing stale copies | Acceptable only as a short, dated, tracked transition window with a hard removal date — not indefinitely |
| Env-var passphrase for unattended unlock as the first shipped solution | Simplest possible Docker/systemd story, fastest to document | Recreates the exact plaintext-secret-at-rest problem Gaia exists to solve, for the daemon's own master key | Never as the *only* documented path; acceptable only as an explicitly-labeled "unsafe/dev" variant alongside a secure default |
| Skipping a threat-model pass before MCP implementation to hit visible progress sooner | Tools appear to work sooner, demoable | Security properties retrofitted onto an existing tool surface are weaker than ones designed in from the start | Never — given "no deadline pressure" is an explicit project constraint, there is no forcing function to accept this shortcut |

## Integration Gotchas

| Integration | Common Mistake | Correct Approach |
|-------------|----------------|-------------------|
| Nextra / Next.js docs site | Building content pages before deciding the redirect/URL-stability strategy, so early pages get renamed and break the first agent/human links out the gate | Lock the URL/slug scheme and redirect config before bulk content migration begins |
| `llms.txt` generation | Treating it as a static file authored once alongside the initial site launch | Generate it as a build output from the same page source on every deploy, tested by an automated fetch-and-follow check |
| MCP host (Claude Code, Cursor, etc.) confirmation UI | Assuming every MCP host surfaces destructive-tool confirmations the same way; shipping one confirmation flow tested against a single host | Document which hosts were verified to actually gate destructive calls with human-visible confirmation, and treat unverified hosts as "opt-in reader beware" in the MCP server's own docs |
| Docker / systemd reference integrations | Showing the passphrase/secret as a plaintext env var in the example compose file or unit file, because it's the simplest thing that runs | Model Docker secrets / systemd `LoadCredential=` in the reference integration itself — the example *is* the security default most users will copy |
| Go/Rust/Node client libraries referenced from docs | Docs describing a method or flag that was renamed/removed in a later library version without a version-pin or compatibility note | Generate/verify library method references from the actual current library source, and pin doc examples to the library version tested in CI |

## Security Mistakes

| Mistake | Risk | Prevention |
|---------|------|------------|
| MCP tool descriptions written to be "helpful" with instructive/explanatory language | Larger prompt-injection surface at the tool-discovery step (line jumping); model treats description text as authoritative guidance | Write tool descriptions as narrow API contracts, reviewed as an attack surface |
| MCP server's admin cert stored alongside ordinary config with no distinct identity/permissions posture | Confused-deputy risk plus no ability to revoke the agent's access without revoking human admin access | Distinct CN/OU for the MCP admin identity; documented, verified file permissions; explicit registration step |
| No hard per-session cap on destructive MCP calls | A single hijacked/injected session can cause unbounded damage even with confirmation gates, if gates are compromised or bypassed | Independent rate/volume ceiling on delete/rotate/policy-write calls regardless of confirmation outcome |
| Reference integrations modeling insecure secret injection (plaintext env vars) for "unattended unlock" | Copy-pasted into real deployments; becomes the de facto default regardless of caveats elsewhere in docs | Reference integrations must model the secure pattern as the only shown pattern |
| Treating `--unsafe`/entry-point refactor work as low-risk because it's "just UX cleanup" | Regression in the sticky safe/unsafe database flag matrix that CLAUDE.md documents as load-bearing | Explicit regression test requirement any time `daemon.go`/`cmd/daemon.go` unlock/start logic is touched this milestone |

## UX Pitfalls

| Pitfall | User Impact | Better Approach |
|---------|-------------|-------------------|
| Docs site has a beautiful nav for humans but no flat, addressable, agent-fetchable equivalent for each page | Agents fall back to scraping rendered HTML, paying token overhead and hitting JS-rendered content they can't parse | Every page has a corresponding flat-markdown source that `llms.txt` and direct fetches resolve to |
| "Getting Started" reads top-to-bottom narrative with prerequisites stated once, early | Agents (and humans skimming) execute a command missing context stated three paragraphs up | Restate prerequisites immediately adjacent to the command that needs them |
| MCP server ships with no example of *how* to grant/revoke its own opt-in | Users don't know how to safely disable it once enabled, or verify it's not silently running | Document explicit enable/disable/verify steps as prominently as the enable step |
| Reference integrations demonstrate the happy path only, no "what if the daemon is locked" / "what if the cert is missing" case | An agent following the integration hits an unhandled state with no guidance and stalls exactly where a human would — failing the milestone's own core-value test | Each reference integration includes the 2-3 most likely failure states and their remediation, since the core value test is explicitly "if an agent gets stuck, a human would have gotten stuck at the same place" |

## "Looks Done But Isn't" Checklist

- [ ] **Docs site launched:** Often missing a working redirect map from every old README/journal anchor — verify by testing every previously-existing GitHub-rendered anchor link against the new site.
- [ ] **`llms.txt` shipped:** Often missing an automated check that the links inside it actually resolve to current content — verify with a scripted fetch-and-follow CI job, not a manual spot check.
- [ ] **Docs journal "migrated":** Often means copied-and-left rather than migrated-and-deleted — verify the `docs/` directory is actually gone (git history preserves it) and nothing still links to it.
- [ ] **MCP server "has confirmation gates":** Often means the model is asked to confirm within its own generation, which an injected instruction can also satisfy — verify the confirmation is a host-level UI gate a human must interact with, for every destructive tool.
- [ ] **MCP server "is opt-in":** Often means a flag exists but nothing stops it from being included in default setup docs/scripts — verify no reference integration or skill enables it by default, and that it requires a distinct, explicitly-registered admin identity.
- [ ] **MCP server "is fully audited":** Often means success/failure is logged but not full arguments/results/session context — verify audit entries are sufficient to answer "what exactly happened" after the fact, using the same bar as existing daemon audit events.
- [ ] **Client library docs "fixed":** Often means the currently-known drift (Rust `get_status`/`is_unlocked`/`get_namespaces`) is corrected once, by hand — verify a mechanism now exists that would have caught it automatically (compiled example, generated reference), not just that the specific instance is fixed.
- [ ] **Unattended unlock "solved" for Docker/systemd:** Often means it works in the demo but stores the passphrase insecurely — verify against the same bar as the existing `--unsafe` sticky-flag design: explicit opt-in, no silent config/env path, no weakening of the underlying key-derivation model.
- [ ] **Reference integrations "working":** Often means they work once, on the author's machine, from a warm environment — verify each one from a genuinely cold start (fresh clone, fresh container, no pre-existing local state).

## Recovery Strategies

| Pitfall | Recovery Cost | Recovery Steps |
|---------|----------------|------------------|
| Doc drift resumes post-migration (Pitfall 5) | MEDIUM | Retrofit compiled/tested snippet extraction and a link/anchor CI check onto the existing site; audit current pages against actual code once to reset the baseline, then rely on the new mechanism going forward |
| Old README/journal left as stale duplicate (Pitfall 6) | LOW | Replace stale files with pointer stubs, add redirects for any externally-linked anchors, delete the journal (history is preserved) |
| MCP tool surface shipped too coarse (Pitfall 3) | HIGH | Requires a breaking change to the tool schema (splitting coarse tools into narrow ones), re-issuing guidance to any users/agents that already integrated against the old shape, and re-auditing confirmation-gate coverage per new tool |
| MCP admin cert stored insecurely and potentially exposed (Pitfall 4) | HIGH | Revoke the MCP server's admin client identity immediately (distinct CN makes this possible without touching human admin access), rotate, re-issue, audit logs for any suspicious activity under that identity during the exposure window |
| Insecure unattended-unlock pattern shipped in a reference integration (Pitfall 9) | MEDIUM–HIGH | Replace the reference integration's secret-injection method, publish a clear migration note (since users copy-pasted the insecure version already), cannot retroactively fix deployments that already copied the bad pattern — only forward-fix and warn |
| MCP server under-scoped in the roadmap and rushed (Pitfall 10) | HIGH | Halt further feature work on the MCP server, run the threat-model pass that should have gated implementation, treat findings as blocking before any further exposure/opt-in expansion |

## Pitfall-to-Phase Mapping

| Pitfall | Prevention Phase | Verification |
|---------|-------------------|----------------|
| Confused deputy via full-admin MCP tools (1) | MCP server design phase | Host-level confirmation UI required and demonstrated for every destructive tool; per-session destructive-call cap enforced in tests |
| Secret plaintext leaking into agent transcripts (2) | MCP server design + docs/skill phase | Read tools reviewed for plaintext-avoidance where verification doesn't require it; explicit usage-guidance doc shipped |
| Over-broad tool descriptions / tool poisoning (3) | MCP server design phase | Tool schema review as a named checklist item; one tool per gRPC method (or documented narrow grouping) |
| MCP server's own admin credential storage (4) | MCP server design phase | Distinct CN/OU verified in generated cert; explicit registration step documented and required; permission checks enforced at MCP server startup |
| Documentation drift resumes post-migration (5) | Docs site build/tooling phase | CI fails on a deliberately-broken snippet or deliberately-removed client-library method during phase verification |
| Docs migration breaks inbound/deep links (6) | Docs migration cutover phase | Every pre-migration anchor/link resolves (via redirect or replacement) post-cutover; `docs/` journal actually removed |
| Agent-hostile implicit context in docs (7) | Docs content-authoring phase | Cold-start smoke test (fresh clone/container) passes for every "getting started" style page |
| `llms.txt`/flat-markdown rot (8) | Agent-readable docs output phase | Automated fetch-and-follow CI check against `llms.txt` and linked pages |
| Onboarding friction fixes weakening security (9) | Onboarding-friction product-change phases (unlock, certs, entry points) | Four-row unsafe/safe start matrix regression-tested; reference integrations show only secure secret-injection patterns |
| MCP server under-scoped as a docs-adjacent item (10) | Roadmap/phase-structure decision | MCP server has its own dedicated phase(s) with an explicit threat-model gate before implementation, sequenced after docs/skills work |

## Sources

- Project context: `.planning/PROJECT.md`, `.planning/codebase/CONCERNS.md` (this codebase's existing drift and debt, HIGH confidence — primary source)
- [MCP Security Risks & Best Practices: Enterprise Guide — TrueFoundry](https://www.truefoundry.com/blog/mcp-security-risks-best-practices)
- [MCP Security: Risks, Real Incidents & Controls (2026) — Checkmarx](https://checkmarx.com/learn/mcp-security-risks-real-world-incidents-and-security-controls/) (Supabase/Cursor agent incident, June 2025)
- [Prompt Injection in MCP: Tool Poisoning and Blast Radius — Aptible](https://www.aptible.com/mcp-security/mcp-prompt-injection)
- [What is a Confused Deputy Attack in MCP? — Practical DevSecOps](https://www.practical-devsecops.com/glossary/confused-deputy-attack-mcp/)
- [MCP Tool Poisoning — OWASP Foundation](https://owasp.org/www-community/attacks/MCP_Tool_Poisoning)
- [Top 6 MCP Vulnerabilities (and How to Fix Them) — Descope](https://www.descope.com/blog/post/mcp-vulnerabilities) (line jumping / tools-list discovery-time attacks)
- [Best practices for MCP secrets management — WorkOS Guides](https://workos.com/guide/best-practices-for-mcp-secrets-management)
- [MCP security best practices for credentials, tokens, and secrets — Doppler](https://www.doppler.com/blog/mcp-server-credential-security-best-practices)
- [Write LLM-friendly docs — Fern](https://buildwithfern.com/post/how-to-write-llm-friendly-documentation)
- [API Docs for AI Agents: llms.txt Guide — Fern](https://buildwithfern.com/post/optimizing-api-docs-ai-agents-llms-txt-guide) (unclosed code-fence failure mode, truncation, token overhead of HTML docs)
- [Improved agent experience with llms.txt and content negotiation — Mintlify](https://www.mintlify.com/blog/context-for-agents)
- Personal/domain experience: general SaaS/OSS docs-migration and MCP-server design practice, applied to Gaia's specific constraints (medium confidence where not backed by a cited incident)

---
*Pitfalls research for: Gaia DX/agent-tooling milestone (docs site, llms.txt, full-admin MCP server, shipped skills, reference integrations, onboarding-friction fixes)*
*Researched: 2026-08-08*
