# Stack Research

**Domain:** DX/adoption tooling layer for a self-hosted Go secrets daemon — docs site, agent-readable docs, MCP server, reference integrations
**Researched:** 2026-08-08
**Confidence:** MEDIUM (individual items range HIGH → LOW; see per-row notes and Confidence Assessment)

This file covers only the five milestone deliverables: docs site, agent-readable doc artifacts, MCP server, versioned skills, and reference integrations. It builds on the existing stack in `.planning/codebase/STACK.md` (Go 1.25, gRPC 1.81.1, Cobra, Bubbletea) and does not re-litigate it.

## Recommended Stack

### Core Technologies

| Technology | Version | Purpose | Why Recommended |
|------------|---------|---------|-----------------|
| Nextra | 4.6.1 (latest npm) | Docs site generator on top of Next.js | Already the project's stated stack choice (PROJECT.md constraint); Nextra 4 is App-Router-only, which matches the Next.js 16.1.6 / React 19.2.3 already running in `playground/web`. Confidence: MEDIUM — verified current version via Context7-indexed official docs, but no released Nextra version yet confirms compatibility with Next.js 16.2.x, so pin Next.js to the 16.0–16.1 line for the docs site until Nextra publishes a 16.2 fix. |
| Next.js | 16.1.x (match playground) | App Router framework Nextra sits on | Reuses a version already proven in this monorepo (`playground/web/package.json` pins `next@16.1.6`, `react@19.2.3`) — do not introduce a second Next.js major version for the docs site. Confidence: HIGH (verified directly from repo `package.json`, not inference). |
| Pagefind | latest (installed as a build dependency, not an npm package import) | Static, zero-server full-text search for the docs site | Nextra 4 migrated its recommended static-search story from FlexSearch to Pagefind — it indexes HTML at build time and searches client-side with no backend, which is the only option consistent with "self-hosted, no third-party doc host" and a static (`output: 'export'`) deployment. Confidence: MEDIUM (community + official-docs corroboration, not a pinned version number). |
| `modelcontextprotocol/go-sdk` | v1.0.0 (stable, Aug 2025+) | Official Go SDK for the MCP server | Gaia's admin logic, gRPC client, and mTLS identity are all Go — building the MCP server in the same language and process family avoids a second language runtime, a second TLS/cert-loading implementation, and a second audit-logging integration. The official SDK is spec-complete for MCP revision 2025-11-25 and supports both stdio and Streamable HTTP transports server-side. Confidence: MEDIUM (GitHub release notes + official blog corroborate; SDK is young — under 12 months old at v1.0 — so treat minor-version API churn as a residual risk). |
| MCP transport: stdio (default) + Streamable HTTP (optional) | MCP spec 2025-11-25 | Wire protocol between agent host and Gaia's MCP server | stdio is correct for the primary use case (an agent host like Claude Code spawns the MCP server as a local subprocess with the operator's own admin cert available on disk — no network exposure, trust boundary = local OS process). Streamable HTTP is the only other spec-sanctioned transport (replaced the deprecated HTTP+SSE transport as of spec 2025-03-26) and should be offered later, behind explicit opt-in, only if a remote/shared-agent use case emerges. Confidence: LOW-MEDIUM (websearch-sourced spec summary, not read directly against the spec text — flag for verification before implementation). |

### Supporting Libraries

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| Pagefind CLI (`pagefind` npm/binary) | latest | Build-time search index generation | Add a `postbuild` script: `pagefind --site .next/server/app --output-path out/_pagefind`, only needed if the docs site is statically exported (`output: 'export'`). |
| A hand-rolled llms.txt generator script (Node, run at docs build time) | n/a — bespoke | Emit `/llms.txt` (index) and `/llms-full.txt` or per-page flat markdown mirrors | No llms.txt tool has first-party Nextra support as of this research. Third-party Next.js plugins exist (`@turbodocx/next-plugin-llms`, `next-llms-txt`) but are unverified single-maintainer community packages with no confirmed track record — do not adopt sight-unseen for a security product's docs. Prefer a small internal script that walks Nextra's own MDX content directory (Nextra already exposes page metadata via `generateStaticParamsFor`/`importPage`) and emits the llms.txt convention directly — this keeps drift-detection and content ownership entirely in Gaia's own repo. Confidence: LOW (this is a recommendation, not a discovered standard tool). |
| `mark3labs/mcp-go` | — | Alternative/fallback Go MCP SDK | Only if the official SDK's stdio+HTTP support proves insufficient in practice (e.g. missing a transport feature). It predates and influenced the official SDK's design and remains actively maintained, but is not the default choice here — see Alternatives Considered. |
| `awc` (Actix's bundled HTTP client) | ships with actix-web 4.11.0 | Outbound HTTP calls from the Rust/Actix reference integration, if needed alongside the Gaia Rust gRPC client | Only relevant if the reference integration needs to call other HTTP services in addition to consuming Gaia via `libs/rust` (tonic-based gRPC) — not needed for the Gaia connection itself. |

### Development Tools

| Tool | Purpose | Notes |
|------|---------|-------|
| `next.config.mjs` with `output: 'export'`, `images.unoptimized: true` | Static export for self-hosted, no-Node-runtime docs deployment | Mandatory pairing — omitting `images.unoptimized` breaks the export. Deployable behind nginx, GitHub Pages-style static hosting, or any file server; matches "self-hosted, no SaaS docs host" constraint from PROJECT.md better than Nextra's Node-server mode, which would add an always-on process to operate. |
| `claude mcp add` (Claude Code) / `.mcp.json` project file | Registers the Gaia MCP server with the primary target agent host | Claude Code supports both global registration (`~/.claude.json` via `claude mcp add`) and project-scoped registration (`.mcp.json` in repo root, or `claude mcp add --scope project`). Ship a project-scoped `.mcp.json` template in the reference integrations so an agent can register the server with zero manual host configuration. The stdio JSON registration format is reported as consistent across Claude Code, Claude Desktop, and Cursor (`.cursor/mcp.json`) as of early 2026 — one config shape, multiple host-specific file locations. Confidence: MEDIUM (websearch, cross-referenced across 3+ independent articles plus the official `code.claude.com/docs/mcp-quickstart` result). |

## Installation

```bash
# Docs site (new package, e.g. apps/docs or docs/site — Nx-managed)
npm install nextra@4.6.1 nextra-theme-docs@4.6.1 next@16.1.6 react@19.2.3 react-dom@19.2.3

# Static search (dev/build dependency only, invoked via postbuild, not imported)
npm install -D pagefind

# MCP server (new Go module, e.g. apps/gaia-mcp or a subcommand of the existing daemon module)
go get github.com/modelcontextprotocol/go-sdk/mcp@v1.0.0
# Reuses existing apps/gaia internal/grpcclient mTLS dial helpers — no new gRPC/TLS deps needed.
```

## Alternatives Considered

| Recommended | Alternative | When to Use Alternative |
|-------------|-------------|--------------------------|
| Nextra 4 (App Router) | Fumadocs | Fumadocs has more mature, first-class "AI-readability"/markdown-export primitives out of the box (confirmed via its own `/docs/integrations/llms` page) and would arguably serve the agent-readable-docs requirement better. Not recommended here only because PROJECT.md already fixes Nextra as a hard constraint ("Matches the existing `playground/web` stack") — if that constraint is ever revisited, Fumadocs is the strongest alternative to re-evaluate. |
| `modelcontextprotocol/go-sdk` (official) | `mark3labs/mcp-go` (community) | If the official SDK is missing a specific capability Gaia needs (e.g. a transport nuance or helper the official SDK hasn't caught up on yet, since it is <12 months past v1.0). mcp-go has a longer track record in production MCP servers. |
| MCP server co-located in Go, in the Gaia repo | MCP server in TypeScript (`@modelcontextprotocol/sdk` for TS) calling Gaia over gRPC-web or a REST shim | TypeScript would only make sense if the MCP server needed to be distributed as an npm package independent of the Gaia binary, or if the team's primary MCP-authoring experience were in TS. Here it actively works against the design: it would require either a second gRPC client implementation (duplicating `libs/js` client logic, which is currently read-only `GaiaClient`, not `GaiaAdmin`) or a new REST/gRPC-gateway layer in front of the admin service purely to serve the MCP server — extra attack surface for a full-admin-authority tool that PROJECT.md explicitly treats as high-risk. Go keeps the MCP server a thin wrapper directly over the existing `GaiaAdmin` gRPC stubs and the existing mTLS client-dial helpers in `internal/grpcclient`. |
| Static export (`output: 'export'`) + Pagefind | Nextra Node server mode + Algolia DocSearch | Only if search needs grow beyond static full-text (e.g. faceted/analytics-backed search) or if the docs site needs server-rendered dynamic content. Algolia is a third-party SaaS dependency and conflicts with the "self-hosted" constraint; Node server mode means running and patching a long-lived Node process instead of serving static files. |
| Hand-rolled llms.txt generator script | `@turbodocx/next-plugin-llms` / `next-llms-txt` (community npm packages) | If team bandwidth is the binding constraint and the security/drift risk of a third-party single-maintainer package generating public-facing docs artifacts is judged acceptable. Re-evaluate if either package gains significant adoption/maturity signals (multiple maintainers, semantic versioning history, security disclosures process) between now and implementation. |

## What NOT to Use

| Avoid | Why | Use Instead |
|-------|-----|--------------|
| Nextra 1/2/3 (Pages Router) | Nextra 4 dropped Pages Router support entirely and is the only actively developed major version; starting a new docs site on a legacy major would be immediately behind. | Nextra 4.x on the App Router. |
| The deprecated HTTP+SSE MCP transport (two-endpoint SSE from spec 2024-11-05) | Officially deprecated as of spec revision 2025-03-26 and fully replaced by the single-endpoint Streamable HTTP transport in 2025-11-25; any SDK/tutorial still describing the old two-endpoint SSE pattern is stale. | Streamable HTTP (if a network transport is ever needed) or stdio (default, recommended here). |
| Building the MCP server as a bare stdio tool with no audit hook into Gaia's existing `audit` package | PROJECT.md explicitly requires "every action audited" for the MCP server given it carries full admin authority — an MCP tool call that bypasses the daemon's own audit logger (e.g. by calling `GaiaAdmin` RPCs a way that skips the handler-level audit hooks) would silently violate that constraint. | Route every MCP tool invocation through the same `GaiaAdmin` gRPC stubs the CLI/TUI use, so the daemon's existing per-RPC audit logging fires unconditionally regardless of caller. |
| Algolia DocSearch or any hosted third-party search/index SaaS for the docs site | Directly contradicts the PROJECT.md "self-hosted docs site... no dependency on a third-party docs host" constraint. | Pagefind (static, self-hosted, no external service). |
| Treating llms.txt as a ratified, stable spec with one canonical schema | It is a community proposal (llmstxt.org), not an IETF/W3C standard; format details and adoption are still evolving as of this research. Building brittle tooling that assumes a frozen spec risks rework. | Treat llms.txt as "best current practice, verify against llmstxt.org at implementation time" and pair it with flat markdown mirrors + stable anchors (format-agnostic, always useful to agents regardless of llms.txt's future). |

## Stack Patterns by Variant

**If the docs site must ever include a versioned API reference generated from `proto/gaia.proto`:**
- Generate a machine-readable reference (e.g. a JSON/markdown table of RPCs, request/response fields, generated by a small script from the existing `.proto` files) and check it into the docs content directory at build time.
- Because protobuf is already the single source of truth for the API surface in this repo — regenerating docs from `.proto` instead of hand-writing them eliminates the exact kind of drift PROJECT.md flags as the core problem (stale Rust README documenting removed methods).

**If the MCP server needs to run both as a Claude-Code-launched stdio subprocess AND as a long-lived local daemon add-on:**
- Ship it as a new subcommand on the existing `gaia` binary (e.g. `gaia mcp serve`) rather than a separate binary/module.
- Because it can then reuse the daemon's existing Cobra command wiring, config loading, and `internal/grpcclient` mTLS dial helpers with zero duplication, and stays inside the single cross-compiled/signed release artifact GoReleaser already produces.

**If reference integrations need environment-specific unlock automation (Docker/systemd) beyond what already exists:**
- Prefer systemd's `LoadCredential=` (available since systemd 247, present on Ubuntu 22.04+/Debian 11+/RHEL 9) to inject the unlock passphrase into the Gaia daemon's runtime environment via `$CREDENTIALS_DIRECTORY`, instead of plaintext environment variables or unit-file `Environment=` lines.
- Because this is the current systemd-native best practice for daemon secrets (encrypted at rest, decrypted only at service runtime, auto-cleaned on stop) and directly serves the PROJECT.md active requirement "reduce friction in the unlock lifecycle... in unattended contexts (Docker, systemd)." Confidence: MEDIUM (cross-referenced across multiple 2026 articles, matches systemd's own documented credential model).

## Version Compatibility

| Package A | Compatible With | Notes |
|-----------|-----------------|-------|
| `nextra@4.6.1` | `next@16.1.x` | Verified: 4.6.1 fixes Next.js 16 compatibility, but as of this research no Nextra release yet supports Next.js 16.2.x — pin the docs site's Next.js version to match `playground/web`'s `16.1.6`, do not independently bump to 16.2 without re-checking Nextra's changelog first. |
| `nextra@4.x` | Next.js App Router only | Nextra 4 cannot be used with the Pages Router at all (breaking change from Nextra 1-3). |
| `modelcontextprotocol/go-sdk@v1.0.0` | Go 1.24+ (project already on 1.25.0) | No known incompatibility; SDK is new (v1.0 within the last year per release notes), so re-verify against the SDK's own `go.mod` minimum Go version at implementation time. |
| Pagefind | Nextra's static export (`output: 'export'`) | There is a known/tracked GitHub issue on Pagefind + Nextra static-export edge cases (`shuding/nextra#3987`) — re-check open/closed status before committing to the exact postbuild command shown above. |

## Sources

- `/websites/nextra_site` (Context7, Source Reputation: High) — static export config, Pagefind postbuild wiring, App-Router-only FAQ, dynamic MDX routing pattern. Confidence: MEDIUM (Context7-mediated, not a direct fetch of nextra.site).
- `/websites/rs_actix-web_4_11_0` (Context7, Source Reputation: High) — Actix Web 4.11.0 confirmed as the current stable line, `awc` HTTP client integration, stable Rust 1.54+ minimum. Confidence: MEDIUM.
- npm registry search results (`nextra` package page) — Nextra 4.6.1 as latest published version. Confidence: LOW-MEDIUM (websearch-mediated, not a direct `npm view` call — recommend running `npm view nextra version` directly before pinning in a lockfile).
- `github.com/modelcontextprotocol/go-sdk` releases page (v1.0.0 tag) and `blog.modelcontextprotocol.io` (2025-12-19 transports post, 2026-07-28 SDK betas post) — official Go SDK status, stdio/Streamable HTTP support, spec version alignment. Confidence: MEDIUM (websearch-summarized, recommend a direct read of the v1.0.0 release notes before implementation).
- `llmstxt.org` and `blog.modelcontextprotocol.io` search-result summaries — llms.txt convention shape and MCP transport spec history. Confidence: LOW (proposal-stage convention, and transport-history claims not verified against the primary spec document directly — flag for direct verification in a phase-specific research pass).
- `code.claude.com/docs/mcp-quickstart` and cross-referenced third-party 2026 guides — Claude Code MCP registration (`claude mcp add`, `.mcp.json`, global `~/.claude.json`) and cross-host config-format consistency claim (Claude Desktop, Claude Code, Cursor). Confidence: MEDIUM.
- Direct repo inspection (`playground/web/package.json`) — Next.js 16.1.6, React 19.2.3 already pinned in this monorepo. Confidence: HIGH (primary source, not research-mediated).
- Websearch summaries on systemd `LoadCredential` (introduced systemd 247; Ubuntu 22.04+/Debian 11+/RHEL 9 support) for the Docker/systemd reference-integration unlock pattern. Confidence: MEDIUM.

---
*Stack research for: Gaia adoption/DX layer — docs site, agent-readable docs, MCP server, reference integrations*
*Researched: 2026-08-08*
