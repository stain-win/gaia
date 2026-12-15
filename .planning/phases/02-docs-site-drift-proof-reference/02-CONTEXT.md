# Phase 2: Docs Site & Drift-Proof Reference - Context

**Gathered:** 2026-12-15
**Status:** Ready for planning

<domain>
## Phase Boundary

A self-hosted static docs site (`apps/docs`, Nextra 4.6.x on Next.js 16.1.x) that serves CLI, gRPC and config reference **generated from source**, guarded by a CI drift gate, with a locked URL scheme plus redirects, and an agent-facing surface: a flat-markdown sibling for every page, `llms.txt`, and `llms-full.txt`.

Requirements: DOCS-01, REF-01, REF-02, REF-03, REF-04, AGENT-01, AGENT-02, AGENT-03.

**Not in this phase:** quickstart, concepts and deployment guides (Phase 3); troubleshooting prose, full-text search, `docs/` journal migration, README reductions (Phase 5). Phase 2 only reserves their URL space and builds the skeleton they land in.

</domain>

<decisions>
## Implementation Decisions

### Hosting & final host

- **D-01:** The deliverable is a **container image** holding the static export, served by a real web server. Not "a directory of files someone else hosts". Rationale: true 301 redirects and correct content types are required by the URL and agent-markdown decisions below.
- **D-02:** The web server is **Caddy**. Its config (redirects, content types, markdown negotiation) is generated from repo sources, not hand-edited in two places.
- **D-03:** The docs host is **one build-time configurable value** with a compiled-in default. The same value feeds (a) the site's base URL, (b) absolute links in `llms.txt` / `llms-full.txt`, and (c) the binary's `docsURLHost` in `apps/gaia/daemon/doctor.go`, injected via ldflags the same way `cmd.version` is. — **Reversibility:** costly — the value is baked into shipped binaries and into any skill that hardcodes a docs URL; changing the default later requires a redirecting host to stay alive.
- **D-04:** Phase 2 stops at **build + local run**: CI builds the export and the image and runs the checks against the running container; a documented `docker compose up` serves the site locally. Putting it on a real host is a manual step, out of scope here.

### URL scheme & redirects

- **D-05:** URLs are **unversioned** and always describe the current release. This matches the already-shipped, version-less `/troubleshooting/<check-id>` shape. — **Reversibility:** one-way — URLs are a published contract hardcoded in the `gaia` binary and in agent skills; adding a version segment later means redirecting every existing URL forever.
- **D-06:** Reference is **one page per item**: `/reference/cli/<command-path>` (one page per Cobra command, e.g. `clients-register`), `/reference/grpc/<service>` (one page per gRPC service), `/reference/config` (one page). — **Reversibility:** one-way — same published-URL contract as D-05; regrouping pages requires a permanent redirect per moved page.
- **D-07:** The five doctor check URLs (`/troubleshooting/daemon.reachable`, `database.unlocked`, `cert.valid`, `cert.permissions`, `policy.access`) resolve in Phase 2 as **generated stub pages**, one per check id, produced from the doctor check registry: the id, what it checks, and the remediation command the binary already carries. They go through the same drift gate as the rest of the reference. Phase 5 (DOCS-05) enriches them in place; it does not move them.
- **D-08:** The path shape `/troubleshooting/<check-id>` is **locked by Phase 1** (see `01-04-SUMMARY.md` and the comment above `docsURLHost`). Only the host changes (D-03).
- **D-09:** Redirect guarantee is mechanical: a **committed URL manifest** lists every URL ever published; a **single redirects file** is the only source for Caddy's redirect config; **CI fails** if any manifest URL neither exists in the build nor has a redirect. Removing or renaming a page without a redirect cannot merge.

### Agent markdown & llms.txt

- **D-10:** Every page has a static flat-markdown sibling at **`<url>.md`**, generated from the same source as the HTML page. In addition, Caddy serves that sibling when a request to the normal URL sends **`Accept: text/markdown`**. No User-Agent sniffing. — **Reversibility:** costly — the `.md` suffix convention is what `llms.txt` links to and what skills will hardcode.
- **D-11:** The docs root publishes **`llms.txt`** (link index: title, one-line description, link to each `.md`, grouped by section) and **`llms-full.txt`** (every page concatenated). Both come from one hand-rolled generator and one page list, regenerated on every build. No third-party llms.txt plugin (per research).
- **D-12:** Content may use only a **restricted allowlist of MDX components**, each with a defined plain-markdown rendering (e.g. callout → blockquote, tabs → labelled sections). **The build fails** on any component outside the allowlist, so nothing can silently vanish from the agent copy.
- **D-13:** The fetch-and-follow check (success criterion 5) runs in CI **against the running Caddy container** over HTTP: fetch `llms.txt`, follow every link, assert 200 + non-empty + no unclosed code fences. The same job verifies the `.md` content type, the `Accept: text/markdown` negotiation, and the redirect manifest (D-09).

### Reference generation & drift gate

- **D-14:** Reference is produced by **our own Go generators in one tool** inside the repo: walk the Cobra command tree, parse `proto/gaia.proto` and `proto/gaia-client.proto`, reflect the config struct. One house markdown format, stable slugs matching D-06. **Not** `cobra/doc` or `protoc-gen-doc` — this closes the "generator output quality unverified" research concern by removing the dependency.
- **D-15:** Config-reference facts live in **struct tags in `apps/gaia/config/config.go`** (description, `GAIA_*` env var). The generator **fails** when an exported YAML field has no doc tag, so adding a config field without documenting it breaks the build. REF-03 also requires per-OS default paths and flag-vs-config precedence on that page.
- **D-16:** Drift gate: generated markdown is **committed** under `apps/docs`; one command (`make docs-generate`) regenerates everything; **CI runs it and fails on any `git diff`**, with an error naming the changed files and the command to run. No pre-commit hook. Generated output must be deterministic (no timestamps, no commit hashes, stable ordering).
- **D-17:** Each generated CLI command page states the **release it first appeared in ("since")**, read from a small committed table that the generator requires an entry in for every command. The exact **version + commit is stamped at build time** into the site footer and `llms.txt` — outside the committed output, so it does not trip D-16.

### Claude's Discretion

The user did not constrain these; research and planning should decide them:

- Whether hidden Cobra commands appear in the reference, and how `--unsafe` / `gaia dev` surfaces are marked (they must not read as production guidance).
- Make-only vs Make + Nx targets for `apps/docs` (there is no root `package.json` today), and the package manager for the docs app.
- Site theme, branding, and the nav skeleton reserving sections for Phase 3 and Phase 5 content. (Roadmap carries a UI hint; `/gsd-ui-phase 2` is available if a design contract is wanted.)
- Exact names: the build-time host variable, the tag keys in `config.go`, the manifest/redirects file names and locations, and the default host value.
- How the config generator guarantees the `env:` tags match the real overrides, given overrides are imperative `os.Getenv` calls today (see code context).
- Plan decomposition and ordering, including where the two folded code fixes land.
- Trailing-slash policy and exact CLI slug format (e.g. `clients-register` vs `clients/register`), as long as D-06's one-page-per-command holds and the choice is locked before any URL enters the manifest.

### Folded Todos

- **`register --json` stdout is not pure JSON** (`.planning/todos/pending/register-json-stdout-not-pure-json.md`, major). `apps/gaia/cmd/clients.go:268` prints `Registering new client: <name>` to stdout ahead of the JSON, so `| jq` fails. Fix so stdout is only JSON under `--json` (the contract `gaia doctor --json` already holds). Fits here because the generated CLI reference documents `--json`, and the reference must not describe a contract the binary breaks.
- **Stale `gaia` on PATH shadows new commands** (`.planning/todos/pending/stale-gaia-binary-shadows-new-commands.md`, major). Addressed by D-17: per-command "since" plus the build-time version stamp, so a reader or agent can compare against `gaia version` and see why `dev` / `doctor` / `config` are missing.
- **Daemon has no SIGINT/SIGTERM handler** (`.planning/todos/pending/daemon-has-no-signal-handler.md`, minor). User chose to fold it in. It is a daemon-lifecycle code change unrelated to the docs surface: install a signal handler so a signal takes the graceful path (deferred wipes run, master key wiped, BoltDB closed). Plan it as its own isolated task; it must not weaken any Phase 1 guarantee (non-zero exit, no listener left bound). Supersedes the "accepted as-is" row in PROJECT.md Key Decisions once done.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Scope and requirements
- `.planning/ROADMAP.md` § "Phase 2: Docs Site & Drift-Proof Reference" — goal and the five success criteria
- `.planning/REQUIREMENTS.md` — DOCS-01, REF-01..04, AGENT-01..03 (and DOCS-02..09 to know what is *not* Phase 2)
- `.planning/PROJECT.md` — core value, audience (own team + agents), self-hosting constraint, Key Decisions table
- `.planning/STATE.md` § Blockers/Concerns — Nextra/Next pin, generator-quality concern, `--json` purity note

### Research
- `.planning/research/SUMMARY.md` — stack pin (Nextra 4.6.1 + Next.js 16.1.x, not 16.2.x), build-order tiers 1A/1B, hand-rolled llms.txt recommendation
- `.planning/research/STACK.md` — version constraints and rejected alternatives
- `.planning/research/PITFALLS.md` — the five drift mechanisms; llms.txt / flat-markdown rot
- `.planning/research/ARCHITECTURE.md` — proposed `apps/docs` layout and generator placement

### Locked by Phase 1
- `.planning/phases/01-unattended-onboarding-path/01-CONTEXT.md` — D-05 (`--json` convention), D-21 (check ids + `docs_url` in remediation), D-24 (doctor set is exactly five checks)
- `.planning/phases/01-unattended-onboarding-path/01-04-SUMMARY.md` — checkpoint decision locking the `/troubleshooting/<check-id>` path shape
- `apps/gaia/daemon/doctor.go` (lines ~33-53) — check id constants, `docsURLHost`, `docsURL()`

### Sources of truth for generation
- `apps/gaia/cmd/` — Cobra command tree (REF-01)
- `proto/gaia.proto`, `proto/gaia-client.proto` — gRPC services (REF-02)
- `apps/gaia/config/config.go` — config struct and `GAIA_*` overrides (REF-03)
- `gaia-config.template.yaml` — existing human-facing config template (cross-check only; not a source)

### Folded todos
- `.planning/todos/pending/register-json-stdout-not-pure-json.md`
- `.planning/todos/pending/stale-gaia-binary-shadows-new-commands.md`
- `.planning/todos/pending/daemon-has-no-signal-handler.md`

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `playground/web` — standalone npm project already on Next.js 16.1.6 / React 19.2.3; confirms the pinned Next line builds in this repo and is the nearest example of a Node app here.
- `Makefile` LDFLAGS block (lines ~24-26) and `.goreleaser.yaml` ldflags — the existing `-X ...cmd.version=` injection is the pattern for the build-time docs host (D-03). Both places must be updated together.
- `.github/workflows/ci.yml` job `check-client-proto-sync` — an existing "regenerate and compare" gate; the docs drift job (D-16) should follow its shape.
- `deploy/docker/` — existing Dockerfiles and compose files; the docs image and its compose entry belong alongside.
- Doctor check registry in `apps/gaia/daemon/doctor*.go` — ids `daemon.reachable`, `database.unlocked`, `cert.valid`, `cert.permissions`, `policy.access`, each with a remediation; this is the source for the D-07 stub pages.

### Established Patterns
- No doc generation exists anywhere in `apps/gaia` today (no `cobra/doc`, no `protoc-gen-doc`); the generator tool is new.
- Nx runs from `.nx/installation` with only the `@nx-go/nx-go` plugin; there is **no root `package.json`**, no `project.json` for `apps/gaia` or `playground/web`. An `apps/docs` Node project is a first for the workspace.
- `config.go` has ~58 `yaml:"..."` fields and applies env overrides imperatively (`os.Getenv("GAIA_LISTEN_ADDR")` etc., around line 403 onward). Nothing ties a field to its env var declaratively, so D-15's tags must be made the source or be mechanically cross-checked against those calls.
- CI is `ci.yml` with jobs `check-client-proto-sync`, `test`, `build`, `lint`, on push/PR to `main` and `develop`.

### Integration Points
- `apps/gaia/daemon/doctor.go` `docsURLHost` — currently a `var` set to the placeholder `https://docs.gaia.dev`; becomes the ldflags-injected value (D-03).
- `apps/gaia/cmd/clients.go:268` — the stray stdout line for the `--json` fix.
- `apps/gaia/cmd/daemon.go` / `daemon/daemon_lifecycle.go` — where a signal handler would hook into the existing graceful stop path.
- `apps/gaia/cmd/errors.go` — also carries `DocsURL` values pointing at `https://github.com/stain-win/gaia#...`; candidates to repoint at the docs host once pages exist (planner to judge whether in scope now or Phase 5).

</code_context>

<specifics>
## Specific Ideas

- The drift-gate failure message must be actionable on its own: name the files that differ and the exact command to run.
- Doctor's emitted URLs are treated as already-published: they go into the URL manifest from day one.
- An agent that only knows the HTML URL (from `gaia doctor` output) must be able to get markdown by asking for it; an agent that knows nothing about headers must be able to append `.md`.

</specifics>

<deferred>
## Deferred Ideas

- Publish the docs image to a registry (e.g. GHCR) from the release workflow.
- An Ansible role under `deploy/ansible` that deploys the docs site to a server.
- A `gaia doctor` check warning when the binary is older than the latest release (would reopen Phase 1 D-24's five-check set).
- Versioned docs trees (`/v1/...`).
- Per-section `llms-full.txt` bundles.
- A pre-commit hook that regenerates reference docs locally.

</deferred>

---

*Phase: 2-Docs Site & Drift-Proof Reference*
*Context gathered: 2026-12-15*
