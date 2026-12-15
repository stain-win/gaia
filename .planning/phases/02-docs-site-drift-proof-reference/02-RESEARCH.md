# Phase 2: Docs Site & Drift-Proof Reference - Research

**Researched:** 2026-12-15
**Domain:** Self-hosted static docs site (Nextra 4.6.1 / Next.js 16.1.x static export) fed by Go generators over a Cobra tree, two `.proto` files and a config struct; Caddy-served container; CI drift gate; agent-facing flat markdown + `llms.txt`
**Confidence:** MEDIUM-HIGH (stack, Caddy behaviour, parser and ldflags mechanics were all exercised empirically this session; the open items are decisions, not unknowns)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

**Hosting & final host**

- **D-01:** The deliverable is a **container image** holding the static export, served by a real web server. Not "a directory of files someone else hosts". Rationale: true 301 redirects and correct content types are required by the URL and agent-markdown decisions below.
- **D-02:** The web server is **Caddy**. Its config (redirects, content types, markdown negotiation) is generated from repo sources, not hand-edited in two places.
- **D-03:** The docs host is **one build-time configurable value** with a compiled-in default. The same value feeds (a) the site's base URL, (b) absolute links in `llms.txt` / `llms-full.txt`, and (c) the binary's `docsURLHost` in `apps/gaia/daemon/doctor.go`, injected via ldflags the same way `cmd.version` is. — **Reversibility:** costly — the value is baked into shipped binaries and into any skill that hardcodes a docs URL; changing the default later requires a redirecting host to stay alive.
- **D-04:** Phase 2 stops at **build + local run**: CI builds the export and the image and runs the checks against the running container; a documented `docker compose up` serves the site locally. Putting it on a real host is a manual step, out of scope here.

**URL scheme & redirects**

- **D-05:** URLs are **unversioned** and always describe the current release. This matches the already-shipped, version-less `/troubleshooting/<check-id>` shape. — **Reversibility:** one-way — URLs are a published contract hardcoded in the `gaia` binary and in agent skills; adding a version segment later means redirecting every existing URL forever.
- **D-06:** Reference is **one page per item**: `/reference/cli/<command-path>` (one page per Cobra command, e.g. `clients-register`), `/reference/grpc/<service>` (one page per gRPC service), `/reference/config` (one page). — **Reversibility:** one-way — same published-URL contract as D-05; regrouping pages requires a permanent redirect per moved page.
- **D-07:** The five doctor check URLs (`/troubleshooting/daemon.reachable`, `database.unlocked`, `cert.valid`, `cert.permissions`, `policy.access`) resolve in Phase 2 as **generated stub pages**, one per check id, produced from the doctor check registry: the id, what it checks, and the remediation command the binary already carries. They go through the same drift gate as the rest of the reference. Phase 5 (DOCS-05) enriches them in place; it does not move them.
- **D-08:** The path shape `/troubleshooting/<check-id>` is **locked by Phase 1** (see `01-04-SUMMARY.md` and the comment above `docsURLHost`). Only the host changes (D-03).
- **D-09:** Redirect guarantee is mechanical: a **committed URL manifest** lists every URL ever published; a **single redirects file** is the only source for Caddy's redirect config; **CI fails** if any manifest URL neither exists in the build nor has a redirect. Removing or renaming a page without a redirect cannot merge.

**Agent markdown & llms.txt**

- **D-10:** Every page has a static flat-markdown sibling at **`<url>.md`**, generated from the same source as the HTML page. In addition, Caddy serves that sibling when a request to the normal URL sends **`Accept: text/markdown`**. No User-Agent sniffing. — **Reversibility:** costly — the `.md` suffix convention is what `llms.txt` links to and what skills will hardcode.
- **D-11:** The docs root publishes **`llms.txt`** (link index: title, one-line description, link to each `.md`, grouped by section) and **`llms-full.txt`** (every page concatenated). Both come from one hand-rolled generator and one page list, regenerated on every build. No third-party llms.txt plugin (per research).
- **D-12:** Content may use only a **restricted allowlist of MDX components**, each with a defined plain-markdown rendering (e.g. callout → blockquote, tabs → labelled sections). **The build fails** on any component outside the allowlist, so nothing can silently vanish from the agent copy.
- **D-13:** The fetch-and-follow check (success criterion 5) runs in CI **against the running Caddy container** over HTTP: fetch `llms.txt`, follow every link, assert 200 + non-empty + no unclosed code fences. The same job verifies the `.md` content type, the `Accept: text/markdown` negotiation, and the redirect manifest (D-09).

**Reference generation & drift gate**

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

### Deferred Ideas (OUT OF SCOPE)

- Publish the docs image to a registry (e.g. GHCR) from the release workflow.
- An Ansible role under `deploy/ansible` that deploys the docs site to a server.
- A `gaia doctor` check warning when the binary is older than the latest release (would reopen Phase 1 D-24's five-check set).
- Versioned docs trees (`/v1/...`).
- Per-section `llms-full.txt` bundles.
- A pre-commit hook that regenerates reference docs locally.

**Folded todos (in scope, from CONTEXT.md):** (1) `register --json` stdout is not pure JSON (`apps/gaia/cmd/clients.go:268`); (2) stale `gaia` on PATH shadows new commands (addressed by D-17); (3) daemon has no SIGINT/SIGTERM handler (isolated task; must not weaken any Phase 1 guarantee).

**UI note (from orchestrator):** the user chose to plan without a UI-SPEC.md. Theme, branding and nav skeleton are Claude's discretion; no design contract will be supplied.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| DOCS-01 | Docs site builds and serves from a self-hosted static export (`apps/docs`, Nextra 4.6.x on Next.js 16.1.x), with a URL/slug scheme locked before content migration | Verified working stack + mandatory `zod` pin (Standard Stack); export layout and Caddy serving rules (Architecture Patterns 1-2); URL scheme lock (Pattern 6) |
| REF-01 | CLI reference generated from the Cobra command tree | Verified command inventory (32 commands + root), exported-root accessor, slug rule, escaping rules, since-table backfill (Pattern 3, Pitfalls 4-6) |
| REF-02 | gRPC API reference generated from `proto/gaia.proto` and `proto/gaia-client.proto` | `protocompile` spike parsed both files with source info; protos carry almost no comments, so comment authoring is a required task (Pattern 4, Pitfall 7) |
| REF-03 | Config reference generated from the config struct: YAML fields, `GAIA_` env overrides, per-OS defaults, flag-vs-config precedence | Verified env-var inventory (7 in config + 2 runtime), per-OS default fact table, precedence code locations, tag + AST-guard design (Pattern 5, Pitfalls 8-9) |
| REF-04 | CI regenerates all reference docs and fails when committed output differs | Drift-gate recipe incl. untracked/orphan-file handling and a self-test (Pattern 7, Pitfall 10) |
| AGENT-01 | Every docs page has a flat-markdown sibling from the same source | Flatten + allowlist + raw-HTML-ban design, verified remark toolchain (Pattern 8) |
| AGENT-02 | `llms.txt` published at docs root, generated at build from same source | One page list feeds md siblings, `llms.txt`, `llms-full.txt`, manifest check; llmstxt.org format (Pattern 8) |
| AGENT-03 | URL scheme locked and redirects in place so hardcoded URLs keep resolving | Manifest + single redirects file + Caddy 301 generation, verified behaviours (Patterns 2, 6) |
</phase_requirements>

## Summary

The architecture in CONTEXT.md is sound and every moving part was exercised in a scratch project this session. The static export of a Nextra 4.6.1 site on Next.js 16.1.7 builds with both webpack and Turbopack, emits one `.html` per page (`out/reference/cli/clients-register.html`) plus Next RSC `.txt` payloads, and serves correctly behind Caddy 2.11.9 with 301 redirects, trailing-slash canonicalisation, `Accept: text/markdown` negotiation, and a correct `text/markdown` content type once the Caddyfile is structured with `handle` blocks (a naive `header @md` matcher silently omits the type on negotiated responses).

Three findings change how the plan should be written. (1) **The documented pin is not sufficient on its own**: `nextra@4.6.1` declares `zod ^4.1.12`; a fresh install resolves `zod@4.6.7` and **every page fails to prerender** ("Invalid input: expected nonoptional, received undefined → at children"). `zod` must be pinned with an npm `overrides` entry (verified: 4.1.13, 4.2.1, 4.3.6 build; 4.4.3, 4.5.4, 4.6.7 fail). (2) **The protos carry almost no comments**, so the gRPC reference will be signatures only unless the plan includes a task that authors leading comments in `proto/*.proto` (and regenerates the committed `*.pb.go` plus the `libs/*` proto copies). (3) **The doctor registry has no static "what it checks" or remediation text** (remediation is computed per-run from config paths), so D-07 stub pages require a small new exported catalog on the `daemon` package, not just a read of existing data.

Separately, `npm audit` reports 40+ advisories against `next@16.1.7` (including three critical RCEs), all in runtime features a Caddy-served static export never runs. This is a decision the user should see, because Nextra 4.6.1 also builds cleanly against `next@16.2.12` and `next@16.5.2` in this session's spike (see Open Question 1).

**Primary recommendation:** Build `apps/docs` as an npm project pinned to `nextra@4.6.1`, `nextra-theme-docs@4.6.1`, `next@16.1.7`, `react@19.2.3`, `zod@4.1.13` (override); put every generator in one Go tool under `apps/gaia` (`internal/docgen` + `tools/gen-docs`) using the already-present `google.golang.org/protobuf` plus `bufbuild/protocompile` for proto source info; make generated content plain `.md` (no JSX possible), ban raw HTML nodes in all content, serve with a template-generated Caddyfile in a `caddy:2.11-alpine` image, and enforce the redirect and drift guarantees with a committed manifest and a `git status --porcelain` gate.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Facts about CLI flags/commands, RPCs, config keys, check ids | Source packages (`cmd`, `proto`, `config`, `daemon`) | - | The source files are the only place a fact may live (D-14/D-15); everything else is derived |
| Rendering facts to house markdown | Go generator tool (`internal/docgen`) | - | Needs the live Cobra tree, `config` reflection and `daemon` registry; deterministic output |
| Committed-vs-fresh comparison (drift gate) | CI (`ci.yml` job + `make docs-generate`) | Makefile | D-16: regenerate and fail on any diff, naming files and command |
| Site build, nav, theme, MDX compile | Node / Nextra (`apps/docs`) | - | Nextra owns routing and page-map; static export only |
| Agent surface (`.md` siblings, `llms.txt`, `llms-full.txt`, allowlist check) | Node build scripts (`apps/docs/scripts`) | - | Must read the same page list the site builds; runs after `next build` |
| URL manifest + redirect guarantee | Node check script + committed files | Caddy | Manifest/redirects are repo data; Caddy only consumes the generated redirect block (D-09) |
| Serving, 301s, content types, `Accept` negotiation | Caddy in container | - | Static export cannot do redirects or header negotiation itself (D-01) |
| Docs host value | Go constant (`daemon`) -> generated JSON -> Node | Makefile/goreleaser ldflags | One source (Go const) so binary and site cannot disagree (D-03) |
| End-to-end acceptance (fetch-and-follow) | CI against running container | - | D-13: tests the real server, not the build directory |

## Standard Stack

### Core

| Library | Version | Purpose | Why Standard |
|---------|---------|---------|--------------|
| nextra | 4.6.1 | Docs framework on Next App Router | Locked by PROJECT.md/CONTEXT; `latest` dist-tag is still 4.6.1 `[VERIFIED: npm registry, npm view nextra dist-tags this session]` |
| nextra-theme-docs | 4.6.1 | Stock docs theme (sidebar, navbar, TOC, dark mode) | Peer-pinned to nextra 4.6.1 `[VERIFIED: npm view nextra-theme-docs@4.6.1 peerDependencies]` |
| next | 16.1.7 | Framework; latest 16.1.x patch | Locked "16.1.x" (D-pin); 16.1.7 is the last 16.1 release, published 2026-03-16 `[VERIFIED: npm view next time]` |
| react / react-dom | 19.2.3 | Runtime | Same pins as `playground/web/package.json` (`"react": "19.2.3"`) `[VERIFIED: playground/web/package.json]` |
| zod (override) | 4.1.13 | Transitive dep of nextra; **must be pinned** | `nextra` and `nextra-theme-docs` declare `"zod": "^4.1.12"`; unpinned install gets 4.6.7 and breaks every page `[VERIFIED: spike build, bisected this session]` |
| Caddy | 2.11 (image `caddy:2.11-alpine`; behaviour verified on 2.11.9) | Static file server, 301s, content negotiation | Locked by D-02; tag exists on Docker Hub `[VERIFIED: hub.docker.com tags API this session]` |
| github.com/bufbuild/protocompile | v0.14.1 | Parse `.proto` with comments in pure Go | Spike parsed both repo protos with leading/trailing comments; Buf's parser, Apache-2.0 `[CITED: github.com/bufbuild/protocompile]` |
| google.golang.org/protobuf | v1.36.11 (already in go.mod) | Descriptor types (`protoreflect`) | Already a dependency `[VERIFIED: apps/gaia/go.mod]` |
| github.com/spf13/cobra | v1.10.2 (already in go.mod) | The tree being documented | `[VERIFIED: apps/gaia/go.mod]` |

### Supporting (docs build scripts, all `devDependencies`, exact-pinned)

| Library | Version | Purpose | When to Use |
|---------|---------|---------|-------------|
| unified | 11.0.5 | Markdown/MDX AST pipeline | Allowlist check + flatten step |
| remark-parse | 11.0.0 | Parse markdown | Raw-HTML ban in `.md`, fence handling |
| remark-mdx | 3.1.1 | Parse MDX (JSX nodes) | Detect `mdxJsxFlowElement` / `mdxjsEsm` / expressions in `.mdx` |
| remark-frontmatter | 5.0.0 | YAML frontmatter node | Strip/read `title`/`description` |
| remark-stringify | 11.0.0 | AST -> markdown | Emit flat `.md` from transformed tree |
| unist-util-visit | 5.2.0 | Tree traversal | All AST checks |
| yaml | 2.9.1 | Frontmatter parse | Read `title`, `description` |

All versions above are the ones that resolved in the spike's `node_modules` (transitive to Nextra) `[VERIFIED: node -p require(...).version this session]`. Pin them explicitly in `apps/docs/package.json` instead of relying on hoisting.

### Alternatives Considered

| Instead of | Could Use | Tradeoff |
|------------|-----------|----------|
| protocompile | `protoc --include_source_info --descriptor_set_out` + `descriptorpb` | Zero new Go dependency (protoc is already a CI prerequisite) but couples the generator to a subprocess and to protoc being on PATH; protoc versions differ between CI (apt) and dev machines. Use if the human-verify checkpoint on the new Go module is refused |
| Node post-build md script | Next route handlers (`route.ts` with `force-static`) emitting `.md` | Not exercised here; a post-build script is simpler to test and reads the same page list as `llms.txt` |
| Caddy | nginx | Locked out by D-02 |
| npm | pnpm 10.18 (installed locally) | Repo already uses npm + `package-lock.json` in `playground/web` and `libs/js`; stay with npm (`npm ci --ignore-scripts` verified to build) |
| `next build` (Turbopack default in 16) | `next build --webpack` | Both built successfully with the zod pin in the spike; a third-party write-up says Nextra's own examples use `--webpack` `[CITED: cdn.jsdelivr.net/npm/@unrdf/nextra-docs@5.0.1/SOLUTION.md]`. Recommend `--webpack` for the production build as the conservative documented path |

**Installation (apps/docs):**
```bash
cd apps/docs
npm install --save-exact nextra@4.6.1 nextra-theme-docs@4.6.1 next@16.1.7 react@19.2.3 react-dom@19.2.3
npm install --save-dev --save-exact unified@11.0.5 remark-parse@11.0.0 remark-mdx@3.1.1 remark-frontmatter@5.0.0 remark-stringify@11.0.0 unist-util-visit@5.2.0 yaml@2.9.1
# then add to package.json:  "overrides": { "zod": "4.1.13" }   (verified working: 4.1.13, 4.2.1, 4.3.6)
npm ci --ignore-scripts   # verified: builds without running sharp's install script
```
```bash
# Go (apps/gaia)
cd apps/gaia && go get github.com/bufbuild/protocompile@v0.14.1
```

**Version verification:** `npm view nextra version` = 4.6.1 (modified 2025-12-04); `npm view next dist-tags` latest = 16.5.2; highest 16.1.x = 16.1.7; `go list -m -versions github.com/bufbuild/protocompile` ends at v0.14.1 (2024-08-21) `[VERIFIED: registries this session]`.

## Package Legitimacy Audit

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| nextra | npm | 4.6.1 published 2025-12-04 | ~482k/wk | github.com/shuding/nextra | OK | Approved |
| nextra-theme-docs | npm | 4.6.1 published 2025-12-04 | ~477k/wk | github.com/shuding/nextra | OK | Approved |
| next | npm | 16.1.7 published 2026-03-16 | ~95M/wk | github.com/vercel/next.js | SUS (`too-new`) | Flagged — see note |
| react, react-dom | npm | n/a | ~295M / ~280M per wk | github.com/react/react | OK | Approved |
| zod | npm | 4.x | ~492M/wk | colinhacks/zod | OK | Approved (override only) |
| unified, remark-parse, remark-mdx, remark-frontmatter, remark-stringify, unist-util-visit, yaml, mdast-util-mdx | npm | years | 10M-346M/wk | unifiedjs / mdx-js / eemeli orgs | OK | Approved |
| github.com/bufbuild/protocompile | Go proxy | v0.14.1, 2024-08-21 | n/a (Go) | github.com/bufbuild/protocompile | not covered by seam (npm/pypi/crates only) | `[ASSUMED]` name came from training; existence + Buf ownership confirmed via Go proxy and the repo page. Planner: gate `go get` behind a `checkpoint:human-verify` |

**Packages removed due to SLOP verdict:** none.
**Packages flagged as suspicious SUS:** `next` — `next` [WARNING: flagged as suspicious — verify before using.] The seam's only reason is `too-new`: the registry's *latest* publish (a new release) landed on 2026-12-15, the day of this research. The pinned version `16.1.7` was published 2026-03-16, the package is already in `playground/web` (pinned 16.1.6) and is a locked decision. Treat the checkpoint as "confirm the lockfile resolves `next@16.1.7` and nothing newer", not as a package-trust question. No postinstall scripts on any npm package audited (`postinstall: null`); `sharp` has an install script that is not needed (`images.unoptimized`) and is skipped by `npm ci --ignore-scripts`.

## Architecture Patterns

### System Architecture Diagram

```
 SOURCES OF TRUTH (committed, hand-edited)                GENERATED (committed, never hand-edited)
 ─────────────────────────────────────────                ───────────────────────────────────────
 apps/gaia/cmd/*.go (Cobra tree, Long/Short, flag usage)──┐
 proto/gaia.proto, proto/gaia-client.proto (+comments) ───┤   make docs-generate
 apps/gaia/config/config.go (yaml/env/doc/flag tags) ─────┼─> go run ./tools/gen-docs ──> apps/docs/content/reference/**.md
 apps/gaia/daemon (check catalog, DefaultDocsHost) ───────┤        (internal/docgen)      apps/docs/content/troubleshooting/<id>.md
 apps/docs/data/since.yaml (first-release table) ─────────┘                               apps/docs/generated/site.json (default host)
                                                                    │
                                          CI: regenerate + `git status --porcelain` must be empty
                                                                    │
 hand-written pages (apps/docs/content/index.mdx, section indexes) ─┤
                                                                    ▼
                                                  npm run build  (next build, output: 'export')
                                                    1. check-content: no raw-HTML nodes in .md; MDX allowlist
                                                    2. next build  ──────────────────────────> out/**/*.html (+ RSC .txt)
                                                    3. agent-surface (same page list):
                                                         out/<url>.md  (flat, frontmatter stripped, components flattened)
                                                         out/llms.txt, out/llms-full.txt   (absolute links via DOCS_HOST)
                                                    4. check-urls: urls.manifest ⊆ (built pages ∪ redirects.txt sources),
                                                                   built pages ⊆ manifest, redirect targets exist
                                                    5. gen-caddyfile: Caddyfile.tmpl + redirects.txt ──> Caddyfile
                                                                    │
                                                                    ▼
                          Docker image (caddy:2.11-alpine): /srv = out/, /etc/caddy/Caddyfile
                                                                    │
                       CI: run container ──> verify-site.mjs ──> fetch llms.txt, follow every link,
                                             assert 200 + non-empty + no unclosed fence; .md content-type;
                                             Accept: text/markdown negotiation; every manifest URL 200 or 301->200

 Browser / agent request ──> Caddy:  redir (301) ─> canonical trailing-slash 301 ─> Accept: text/markdown? ─> {path}.md
                                                                                 └> else try_files {path} {path}.html {path}/index.html
```

### Recommended Project Structure

```
apps/docs/
├── project.json                  # nx:run-commands wrappers, like libs/js/project.json
├── package.json                  # exact pins + "overrides": {"zod": "4.1.13"}; package-lock.json committed
├── .gitignore                    # node_modules, .next, out, generated Caddyfile (root .gitignore does not cover these)
├── next.config.mjs               # output:'export', images.unoptimized:true
├── mdx-components.js
├── app/layout.jsx, app/[[...mdxPath]]/page.jsx
├── content/                      # Nextra content root
│   ├── _meta.js                  # lists ONLY pages that exist (see Pitfall 3)
│   ├── index.mdx                 # hand-written landing
│   ├── reference/{index.md, cli/, grpc/, config.md}     # GENERATED except hand-written index stubs if any
│   └── troubleshooting/{index.md, daemon.reachable.md, ...}  # GENERATED stubs (D-07)
├── data/since.yaml               # D-17 first-release table (committed, required entry per command)
├── generated/site.json           # GENERATED: default docs host (from Go const)
├── urls.manifest                 # committed, append-only list of every published URL (D-09)
├── redirects.txt                 # committed, single source for redirects (D-09)
├── Caddyfile.tmpl                # template; Caddyfile is a build artifact
├── scripts/
│   ├── lib/pages.mjs             # THE page list (walks content/, reads _meta + frontmatter)
│   ├── check-content.mjs         # raw-HTML ban + MDX allowlist (D-12)
│   ├── build-agent-surface.mjs   # .md siblings, llms.txt, llms-full.txt
│   ├── check-urls.mjs            # manifest/redirect guarantee (D-09)
│   ├── gen-caddyfile.mjs
│   └── verify-site.mjs           # run against the running container (D-13)
└── test/*.test.mjs               # node --test

apps/gaia/
├── tools/gen-docs/main.go        # thin main: parse flags, call internal/docgen, write files
├── internal/docgen/              # model + renderers + escaping + golden tests (testdata/)
├── cmd/docs_export.go            # exported accessor for the unexported rootCmd (see Pattern 3)
└── config/schema.go              # exported Schema() built by reflection over tags
deploy/docker/Dockerfile.docs, docker-compose.docs.yml
```

### Pattern 1: Nextra static-export app (verified skeleton)

**What:** Minimal App Router wiring that builds with `output: 'export'`.
**When to use:** `apps/docs` bootstrap.
**Example:**
```js
// next.config.mjs   [VERIFIED: built this session]
import nextra from 'nextra'
const withNextra = nextra({})
export default withNextra({ output: 'export', images: { unoptimized: true } })
```
```jsx
// app/layout.jsx — options verified to build: search={null}, editLink={null}, feedback={{content:null}}
<Layout
  search={null}                 // Pagefind is Phase 5 (DOCS-06); default <Search/> would be dead UI
  editLink={null}               // generated pages must not offer "edit this page"
  feedback={{ content: null }}
  docsRepositoryBase="https://github.com/stain-win/gaia/tree/main/apps/docs/content"  // default points at shuding/nextra
  navbar={<Navbar logo={<b>Gaia</b>} />}
  pageMap={pageMap}
  footer={<Footer>{/* version + commit from build env, D-17 */}</Footer>}
>
  {children}
</Layout>
```
`app/[[...mdxPath]]/page.jsx` and `mdx-components.js` follow the Nextra 4 template (`generateStaticParamsFor('mdxPath')`, `importPage`, `getMDXComponents().wrapper`) `[VERIFIED: built this session]`. Build command: `next build --webpack`. Footer version/commit: read `process.env.DOCS_VERSION` / `DOCS_COMMIT` in the (server-rendered) Footer component at build time.

Nextra 4.6.1's `Layout` also ships a built-in "copy page" button (`copyPageButton` prop, default true) `[VERIFIED: nextra-theme-docs/dist/schemas.js:69]`. It copies the page client-side; it is **not** a substitute for the `.md` sibling (D-10) and should be left alone or disabled, not relied on.

### Pattern 2: Caddy configuration (verified on Caddy 2.11.9)

**What:** One Caddyfile template; redirects spliced from `redirects.txt`.
**Key behaviours, each observed by probing a running Caddy:**

- `redir` runs before `rewrite` (directive order), so redirects win.
- Negotiated markdown must live in a `handle` block that sets `Content-Type` itself; a top-level `header @md Content-Type ...` keyed on `path *.md` is evaluated **before** the rewrite and omits the type on negotiated responses.
- Dotted slugs (`/troubleshooting/daemon.reachable`) resolve via `try_files {path} {path}.html` (export emits `daemon.reachable.html`).
- `/reference/cli/clients-register/` (trailing slash) is a 404 unless redirected; canonical form is no trailing slash.
- Root `/` with `Accept: text/markdown` needs its own rewrite to `/index.md`.
- `file_server { status 404 }` inside `handle_errors` returns the export's `404.html` with a real 404.

```caddyfile
# Caddyfile.tmpl   [VERIFIED: validated + probed on Caddy v2.11.9, this session]
{
	admin off
	auto_https off
}

:8080 {
	root * /srv
	encode zstd gzip

	# {{REDIRECTS}}  <- one `redir <from> <to> 301` per redirects.txt line (and a .md twin of each)

	@trailing path_regexp trailing ^(.+)/$
	redir @trailing {re.trailing.1} 301

	header Vary Accept

	@md_ext path *.md
	header @md_ext Content-Type "text/markdown; charset=utf-8"

	@md_root {
		path /
		header Accept *text/markdown*
	}
	handle @md_root {
		rewrite * /index.md
		header Content-Type "text/markdown; charset=utf-8"
		file_server
	}

	@md_negotiated {
		header Accept *text/markdown*
		not path *.md *.txt /_next/*
	}
	handle @md_negotiated {
		rewrite * {path}.md
		header Content-Type "text/markdown; charset=utf-8"
		file_server
	}

	handle {
		try_files {path} {path}.html {path}/index.html
		file_server
	}

	handle_errors {
		@notfound expression {err.status_code} == 404
		handle @notfound {
			rewrite * /404.html
			file_server {
				status 404
			}
		}
	}
}
```
Probe results (all as intended): HTML page 200 `text/html`; same URL with `Accept: text/markdown` 200 `text/markdown; charset=utf-8`; `.md` 200 markdown; `/` + Accept md 200 markdown; `/old/x` 301 with `Location`; trailing-slash 301 to canonical; `llms.txt` 200 `text/plain; charset=utf-8`; missing page 404 HTML. Known cosmetic edge: a negotiated request for a nonexistent page returns 404 with the markdown content type and the HTML 404 body — harmless but do not assert on that body. Add `Vary: Accept` (done above) so caches keep both representations apart. Validate in CI with `caddy validate` inside the image.

Optional discoverability (llmstxt.org): advertise the sibling with `<link rel="alternate" type="text/markdown" href="...md">` through Next `metadata.alternates.types` in `generateMetadata` `[CITED: llmstxt.org]`. Not required by D-10.

### Pattern 3: Cobra reference generator

**What:** Walk the tree via an exported accessor; never `Execute()`.
**Verified facts:**
- `rootCmd` is unexported: `var rootCmd = &cobra.Command{ Use: "gaia",` `[VERIFIED: apps/gaia/cmd/root.go:25-26]`. Add `func RootCommand() *cobra.Command { return rootCmd }` in a new file (`cmd/docs_export.go`); importing `cmd` runs its `init()` registrations and nothing else needs a TTY or config.
- Command inventory (walked from a built binary's `--help` this session): `certs`, `certs create-ca`, `certs create-client`, `certs create-server`, `certs generate`, `clients`, `clients register`, `config`, `config paths`, `dev`, `doctor`, `exec`, `init`, `lock`, `policy`, `policy delete|get|list|set|validate`, `restart`, `rotate-password`, `secrets`, `secrets export|import`, `setup`, `start`, `status`, `stop`, `unlock`, `update`, `version` = **32 commands** under the root. `help` and `completion` appear only when Cobra is `Execute`d; a generator that does not execute never sees them — exclude both explicitly.
- No command is `Hidden`, `Deprecated` or has `Aliases`/`Example` fields (grep of `apps/gaia/cmd`; `help_test.go` asserts the onboarding commands are not Hidden). Rule: skip `Hidden` commands (none today), render everything else.
- Use `CommandPath()` for slugs, not `Use` (Use contains placeholders, e.g. `exec -- <command> [args...]`). Slug = path words after `gaia` joined with `-`: `clients register` -> `clients-register`, `rotate-password` -> `rotate-password`, `certs create-ca` -> `certs-create-ca`. **Fail the generator on slug collision.** Root page = `/reference/cli` (index).
- Flags: static literal defaults everywhere (`StringVarP(&clientOutputDir, "output-dir", "o", "./certs", ...)` etc.), so `DefValue` is deterministic. Sort explicitly; do not rely on map order. Include persistent/inherited flags (`--config`, `-c`, defined in `root.go` as a persistent flag) once on the root page and by reference elsewhere, or per page as a labelled "Inherited" table.
- Page body: `Short` as the summary paragraph; `Use` line in a code span; flags table; subcommand list; and `Long` **verbatim in a fenced `text` block** (it contains ASCII tables, numbered lists, `<name>.crt` placeholders); plus the "since" line (D-17).
- Dev-only marking (discretion): attach `Annotations` on the `dev` command and on the `unsafe`/`ephemeral` flags in `cmd/` (source stays the truth) and render a "Local development only - not for production" admonition from the annotation; add a Go test that fails if a flag named `unsafe` or `ephemeral` lacks the annotation. `--unsafe` flags are defined on `start`, `setup`, `init`, `rotate-password`; `--ephemeral` on `start`; `dev` is its own command `[VERIFIED: grep of Flags() definitions, apps/gaia/cmd]`.
- "Since" backfill, computed from git tags by scanning `Use:` strings per tag (first tag containing each command name): `certs, clients, init, lock, register, restart, secrets, start, status, stop, unlock, version, generate, create-*`, `import` = `v0.0.1-alpha`; `delete, export, get, list, policy, set, validate` = `v0.0.1-rc.6`; `exec` = `v0.0.1-rc.7`; `setup`, `update` = `v0.0.1-rc.9`; `rotate-password` = `v0.0.1-rc.10`; `dev` = `v0.0.1-rc.13`; `config`, `config paths`, `doctor` = **not in any tag** (HEAD only, matches the stale-binary todo). Use sentinel `unreleased` for those three and document how it is flipped at release time. The name-based scan conflates same-named subcommands (`list`, `get`, `set`, `delete`) so the planner should confirm per full path with `git grep` before committing the table.

### Pattern 4: gRPC reference generator

**What:** Parse the two `.proto` files with `protocompile` (SourceInfoStandard) and render one page per service.
**Verified:** a spike parsed `gaia.proto` and extracted both services, every RPC (with `stream` flags correctly: `ImportSecrets` client-streaming, `ListSecretsStream` server-streaming), message fields, and leading/trailing comments.
- Services `[VERIFIED: proto/gaia.proto:7,32 and proto/gaia-client.proto:9]`: `service GaiaAdmin {` (18 RPCs), `service GaiaClient {` (2 RPCs). **`GaiaClient` is defined in both files** under `package gaia`. Render `GaiaClient` from `gaia-client.proto` (the contract library consumers copy) and add a Go test asserting the `gaia.proto` copy has identical methods, request/response types and field numbers, so the duplicate cannot drift.
- Slugs (recommended, discretion): `/reference/grpc/gaia-admin`, `/reference/grpc/gaia-client`, index at `/reference/grpc`.
- **Comments are nearly absent** (8 comment lines in `gaia.proto`, 2 in `gaia-client.proto`), and the ones present can mislead: the section comment `// Policy management` attaches as the leading comment of `ListPolicies` only. A page of bare signatures does not meet "accurate reference". Include a task that rewrites comments in `proto/*.proto` (leading comment on every RPC and message, trailing on fields) and make the generator **fail on any RPC without a leading comment** (parallel to D-15). Editing a proto triggers the repo's existing regeneration flow: `make protoc`, `make protoc-client-go`, and copy `proto/gaia-client.proto` to `libs/js/proto/` and `libs/rust/proto/` (CI job `check-client-proto-sync` enforces the copies); `apps/gaia/proto/*.pb.go` and `libs/go/proto/*.pb.go` are committed `[VERIFIED: git ls-files]`, so comment-only changes still produce a diff in them.
- Per RPC page section: signature, streaming kind, request/response message tables (field, type, number, label, comment), nested message types expanded once. Authorisation (admin OU vs client mTLS identity) is already implied by which service an RPC is on; state it once per service page from a constant in the generator, not per RPC.

### Pattern 5: Config reference generator

**What:** `config.Schema()` (new, in package `config`) reflects over `Config`, reads struct tags, and returns rows; the generator renders them.
**Verified facts (quote-backed):**
- Env overrides are imperative and exactly seven `[VERIFIED: apps/gaia/config/config.go:403-438]`: `os.Getenv("GAIA_LISTEN_ADDR")`, `os.Getenv("GAIA_DB_FILE")`, `os.Getenv("GAIA_DAEMON_TIMEOUT")`, `os.Getenv("GAIA_LOG_FILE")`, `os.Getenv("GAIA_LOG_LEVEL")`, `os.Getenv("GAIA_CERTS_DIR")`, `os.Getenv("GAIA_CLIENT_TIMEOUT")`. The function comment says "no eighth variable, ever (D-27, RESEARCH Pitfall 5)".
- Two further `GAIA_` runtime inputs live outside `config` `[VERIFIED: apps/gaia/cmd/passphrase.go:34,40]`: `os.Getenv("GAIA_PASSPHRASE_FILE")` and `os.Getenv("GAIA_PASSPHRASE")` (the latter refused outside unsafe mode). They are not config fields but belong on the page. `daemon.go:157` also reads `GAIA_PASSPHRASE_FILE` and `cmd/dev.go:167` reads `GAIA_PASSPHRASE`.
- Fields: ~58 `yaml` tags today (CONTEXT); runtime-only fields use `yaml:"-"` (`UnsafeMode`, `UnsafeDir`, `EphemeralMode`, `EphemeralDir`, `PassphraseFile`) and must be skipped. A legacy flat format is still honoured through the unexported `legacyConfig` struct (`grpc_server_name`, `grpc_port`, `ca_cert_file`, ...) `[VERIFIED: config.go:331-344]`; since a config using them still works, document them in a clearly-labelled "Legacy keys (deprecated)" table, reflected from the same struct inside package `config`.
- **Tag design (discretion, recommended):** `yaml:"listen_addr" env:"GAIA_LISTEN_ADDR" flag:"start --port" doc:"..."`. Generator fails if an exported, non-`yaml:"-"` field lacks `doc` (D-15).
- **Making env tags trustworthy** (the open question in CONTEXT): do not refactor `loadConfigFromEnv` (D-27 says the set is closed). Add two tests in package `config`: (a) an AST test (`go/parser`) over `config.go` that collects every `os.Getenv("GAIA_...")` string literal inside `loadConfigFromEnv` and asserts set equality with the `env` tags; (b) a behavioural test that, for each tagged env var, `t.Setenv`s a sample value and asserts the reflected field changed after `Load`. Add a repo-wide guard (`go/parser` over `apps/gaia/**/*.go`, non-test) failing on any `Getenv("GAIA_...")` literal that is neither an `env` tag nor in a small `RuntimeEnv` registry (`GAIA_PASSPHRASE_FILE`, `GAIA_PASSPHRASE`) kept in `config`. Both of those registry entries should then be referenced by constant from `cmd/passphrase.go`.
- **Per-OS defaults — non-determinism trap.** The default-path functions read `runtime.GOOS`, `os.UserHomeDir()` and `APPDATA` and use `filepath.Join`, so calling them from the generator would make the committed output depend on the machine running it (macOS dev vs ubuntu CI) and would emit `\` or `/` depending on host. Extract a **pure** `DefaultPathsFor(goos, home, appData string)` (using `path`/explicit separators) that the existing `getDefault*` functions delegate to; add a test that it equals the live functions for the host OS; render with symbolic bases (`~`, `%APPDATA%`). Facts to reproduce `[VERIFIED: apps/gaia/config/config.go:158-215,259-280]`:

| Item | linux | darwin | windows | other |
|------|-------|--------|---------|-------|
| database | `return "/var/lib/gaia/gaia.db"` | `filepath.Join(homeDir, "Library", "Application Support", "Gaia", "gaia.db")` | `filepath.Join(appData, "Gaia", "gaia.db")` (falls back to `"gaia.db"` if `APPDATA` empty) | `"gaia.db"` |
| log | `return "/var/log/gaia/gaia.log"` | `filepath.Join(homeDir, "Library", "Logs", "Gaia", "gaia.log")` | `filepath.Join(appData, "Gaia", "gaia.log")` | `"gaia.log"` |
| certs dir | `return "/etc/gaia/certs"` | `filepath.Join(homeDir, "Library", "Application Support", "Gaia", "certs")` | `filepath.Join(appData, "Gaia", "certs")` (fallback `"./certs"`) | `"./certs"` |
| config file | `filepath.Join("/etc", "gaia", "gaia-config.yaml")` | `filepath.Join(homeDir, "Library", "Application Support", "Gaia", "gaia-config.yaml")` | `filepath.Join(appData, "Gaia", "gaia-config.yaml")` | error `unsupported operating system: %s` |

- **Precedence (REF-03).** Layering is default -> config file -> env -> flag: `LoadWithProvenance` applies `NewDefaultConfig()`, then `loadConfigFromFile`, then `loadConfigFromEnv` `[VERIFIED: config/paths.go:118-150]`; `gaia start` then overrides from flags after load: `if grpcPort != ""`, `if dbFile != ""` -> `cfg.Daemon.DBFile = dbFile`, `if certsDir != ""` -> `cfg.TLS.CertsDirectory = certsDir` `[VERIFIED: apps/gaia/cmd/daemon.go:86-97]`; `config paths` marks flag sources via `prov.SetFlag(...)` `[VERIFIED: cmd/config_paths.go:58-67]`. Provenance values are `SourceDefault PathSource = "default"`, `SourceConfigFile PathSource = "config_file"`, `SourceEnv PathSource = "env"`, `SourceFlag PathSource = "flag"`, `SourceCWD PathSource = "cwd"`, `SourceNotConfigured PathSource = "not_configured"` `[VERIFIED: config/paths.go:17-32]`. Path rows in fixed order `"database"`, `"config_file"`, `"certs_directory"`, `"log_file"`, `"audit_log"` `[VERIFIED: config/paths.go:168-175,191]`; the `PathInfo` comment says REF-03 generates from this shape. Passphrase source order is `--passphrase-file`, then `GAIA_PASSPHRASE_FILE`, then inline `GAIA_PASSPHRASE` (unsafe mode only), then prompt `[VERIFIED: cmd/passphrase.go:16-21]`.
- The flag half of the mapping cannot be derived from code. Keep it as `flag:"<command> --flag"` tags and have the generator **fail if the named command or flag does not exist in the Cobra tree** (catches renames; cannot catch a newly-added overriding flag nobody tagged — a residual, documented risk).
- Cross-check, not source: `gaia-config.template.yaml` keys currently match the struct; a test that asserts every template key exists in `Schema()` catches template rot cheaply.

### Pattern 6: Locked URL scheme and manifest

Lock before any URL enters `urls.manifest`:

| Decision | Recommendation | Why |
|----------|----------------|-----|
| Trailing slash | **None** (canonical `/reference/cli/clients-register`); Caddy 301s `…/` -> no-slash | Next export (default `trailingSlash:false`) emits `x.html`; verified; fewer URL forms for agents to hardcode |
| CLI slug | **flat, hyphen-joined `CommandPath()`**: `clients-register`, `certs-create-ca` | One flat directory, one `.md` per page, trivial manifest; collision check in generator |
| gRPC slug | `gaia-admin`, `gaia-client` | kebab of service name |
| Dotted check ids | keep as-is: `/troubleshooting/daemon.reachable` | Locked by Phase 1; file `daemon.reachable.md` builds to `daemon.reachable.html` (verified) |
| `.md` sibling | `<url>.md`; root is `/index.md` | D-10; matches llmstxt.org "append .md / index.md" convention |

Resulting page set: `/`, `/reference`, `/reference/cli`, 32 `/reference/cli/<slug>`, `/reference/grpc`, `/reference/grpc/gaia-admin`, `/reference/grpc/gaia-client`, `/reference/config`, `/troubleshooting`, five `/troubleshooting/<id>` = **45 pages**. Add `/troubleshooting` index (lists the five stubs) because Phase 5 enriches that URL in place.

`urls.manifest` (sorted, one path per line, append-only), `redirects.txt` (`/from /to`, one per line). `check-urls.mjs` (run against `out/`) must enforce: (1) every manifest URL is a built page or a redirect source; (2) every built page is in the manifest (otherwise a later deletion goes unnoticed); (3) every redirect target is a built page (no dangling or chained redirects, no loops); (4) no redirect source is also a live page. Seed the manifest with the five doctor URLs from day one (CONTEXT specifics). Reserved prefixes for later phases (`/quickstart`, `/concepts`, `/deployment`, `/integrations`, `/mcp`, `/skills`) cannot be listed in `_meta.js` until pages exist (Pitfall 3); reserve them with a committed list and a test that fails if a Phase 2 page uses one.

### Pattern 7: Drift gate

```bash
# make docs-generate  (single entrypoint, D-16)
docs-generate:
	cd apps/gaia && go run ./tools/gen-docs --out ../docs
```
CI (shape follows the existing `check-client-proto-sync` job: checkout, run, compare, `::error::` annotation):
```bash
make docs-generate
# `git diff` alone misses NEW untracked files; status --porcelain covers modified, deleted and untracked
if [ -n "$(git status --porcelain -- apps/docs)" ]; then
  echo "::error::generated docs are out of date: run 'make docs-generate' and commit"
  git status --porcelain -- apps/docs
  git diff --stat -- apps/docs
  exit 1
fi
```
The generator must **delete the directories it owns before writing** (`content/reference/cli`, `.../grpc`, `.../config`, `content/troubleshooting` generated files) so removing a command removes its page and the diff shows it. Make the gate a pure Go+git job (no Node, no protoc needed: `protocompile` parses the protos itself and the `*.pb.go` files are committed); keep the heavier site/container job separate so the drift signal stays fast.

### Pattern 8: Agent surface (flatten, allowlist, llms.txt)

- **One page list** (`scripts/lib/pages.mjs`): walk `content/`, map file -> URL (`index.*` -> parent path; `a.b.md` -> `/a.b`), read frontmatter `title` (required) and `description` (required, one line), honour `_meta.js` order via dynamic `import()`. The same list feeds `.md` siblings, `llms.txt`, `llms-full.txt` and `check-urls`. This is the "one generator, one page list" of D-11.
- **Raw HTML ban (all content):** in `.md`, `<name>` is parsed as a raw HTML tag and **swallows its text** in the rendered page (verified: `Usage: gaia clients register <name> [flags]` rendered with `<name>` consumed). remark-parse reports these as `html` nodes (verified: `<name>`, `<b>`, `</b>` flagged). Fail the build on any `html` node in any content file. This catches generator escaping bugs, doubles as an XSS guard for comment-derived text, and covers D-12 for `.md`.
- **MDX allowlist (`.mdx` only):** parse with `remark-mdx`; collect `mdxJsxFlowElement`/`mdxJsxTextElement` names and fail on any outside the allowlist; also reject `mdxFlowExpression`/`mdxTextExpression`; allow `mdxjsEsm` only as `import { <allowlisted> } from 'nextra/components'` and strip it from the flat copy. Verified: the check flags `<Bogus>` and sees `mdxjsEsm`, `mdxJsxFlowElement` nodes. Recommended allowlist: `Callout` -> blockquote with bold type label; `Tabs` + `Tabs.Tab` -> `###` labelled sections; keep it that small until a real need appears.
- **Flat `.md`:** strip frontmatter, prepend `# <title>` if the body lacks one, add a first line `> Canonical: <DOCS_HOST>/<path>`, flatten allowlisted components, write to `out/<path>.md`. `llms.txt` per llmstxt.org: H1 site name, blockquote summary, then H2 section(s) with `- [Title](absolute .md URL): description` `[CITED: llmstxt.org]`; stamp version + commit here (D-17). `llms-full.txt`: every page's flat body in list order with a clear separator.
- **Fence safety:** (a) emit generated free text in a fence whose length is `max(3, longest backtick run in the text + 1)`; (b) assert in `verify-site.mjs` and in a unit test that every fetched page passes a CommonMark-style open/close state machine (a closing fence must use the same char and be at least as long as the opener). A parser alone will not detect this: CommonMark silently closes an unterminated fence at end of document.

### Pattern 9: Docs host (D-03) end to end

- Go is the single source: in `daemon`, add `const DefaultDocsHost = "https://docs.gaia.dev"` and keep `var docsURLHost = DefaultDocsHost`. Verified that `-ldflags "-X 'pkg.docsURLHost=https://docs.example.com'"` still overrides a var initialised from a const (run in a scratch module). Current state `[VERIFIED: apps/gaia/daemon/doctor.go:47,52]`: `var docsURLHost = "https://docs.gaia.dev"` and `return docsURLHost + "/troubleshooting/" + checkID`.
- The generator writes `apps/docs/generated/site.json` `{ "defaultDocsHost": ... }` from `daemon.DefaultDocsHost` (committed, drift-gated). The Node build uses `process.env.DOCS_HOST || site.json.defaultDocsHost` for the base URL and absolute `llms.txt` links. Name the build-time variable `DOCS_HOST` (not `GAIA_*`, so it can never be mistaken for a daemon env override and cannot trip the env-var guard).
- ldflags must be added in **both** places the CONTEXT names plus one it does not: `Makefile` `LDFLAGS` (`VERSION_PKG := github.com/stain-win/gaia/apps/gaia/cmd`, lines 17-26) and `.goreleaser.yaml` ldflags (lines 28-32: `-X github.com/stain-win/gaia/apps/gaia/cmd.version={{.Version}}` …) `[VERIFIED: Makefile:17-26, .goreleaser.yaml:28-32]`. Note `make cross-build` (Makefile:113) passes **only** `-X '$(VERSION_PKG).version=...'`, and `deploy/docker/Dockerfile.{daemon,client,dev}` use bare `-ldflags="-w -s"` with no version at all `[VERIFIED: Dockerfile.daemon:18, Dockerfile.client:17, Dockerfile.dev:19]`. Because the compiled-in default is what ships when ldflags are absent, the default value is the one that matters — see Open Question 2.

### Anti-Patterns to Avoid
- **Hand-typing any flag, RPC, key, or default into a page** (Rust-README failure mode). Prose may link to generated pages; it must not restate their facts.
- **Calling `getDefault*`/`ResolvedPaths` from the generator** and committing the result: output varies by host OS, home directory and filesystem state.
- **Listing a not-yet-written section in `_meta.js`** to "reserve" nav: the build fails (verified).
- **Free text in table cells or paragraphs without escaping** (`<`, `>`, `|`, backticks, leading `#`): corrupts rendering or opens an HTML injection path.
- **`git diff --exit-code` as the only gate:** misses new untracked files.
- **Version/commit/date inside committed generated output** (D-16); stamp only build artifacts.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| `.proto` parsing incl. comments | Regex/line parser over `.proto` | `protocompile` (or `protoc --include_source_info` + `descriptorpb`) | Comments attach by source-location rules (leading/trailing/detached); streaming flags, nested types, options |
| Markdown/MDX parsing for allowlist, raw-HTML ban, flatten | Regex over `.mdx` | `unified` + `remark-parse` + `remark-mdx` + `remark-frontmatter` | Correct JSX/ESM/expression node detection (verified); regex misses nested components and fenced `<` |
| Fence handling in generated text | Fixed ```` ``` ```` fences | Computed fence length (longest backtick run + 1) | Text containing backticks closes your fence early -> unclosed-fence failures |
| Go struct introspection | Hand-listed field table | `reflect` + struct tags in `config.Schema()` | The whole point of D-15 |
| Env-var drift detection | Convention/code review | `go/parser` AST test + behavioural `t.Setenv` test | Overrides are imperative; only a test links tags to reality |
| Redirect + header serving | Node/Express server or `_redirects`-style emulation | Caddy `redir` / `handle` blocks | D-01/D-02; real 301s and content types |
| Docs search | Custom index | Phase 5 (Pagefind); **not this phase** | Hide the default `<Search/>` now |
| `llms.txt` generation | Third-party Next plugin | The ~60-line in-repo script | D-11; plugins are unvetted single-maintainer packages |

**Key insight:** every fact has exactly one authored location (a Go source file or proto), and everything downstream is a pure function of it plus committed data tables; the only hand-written docs in this phase are page shells and two index pages.

## Common Pitfalls

### Pitfall 1: Unpinned `zod` breaks every page
**What goes wrong:** `next build` fails prerendering `/`, `/_not-found` and every page with a digest-only error.
**Why it happens:** `nextra@4.6.1` and `nextra-theme-docs@4.6.1` declare `"zod": "^4.1.12"`; a clean `npm install` resolves 4.6.7. Nextra's `Layout` destructures `children` out of its props and then runs `LayoutPropsSchema.safeParse` over the remainder, where `children: reactNode` is required; zod >= 4.4 rejects that (`Invalid input: expected nonoptional, received undefined → at children`). The error only surfaces in dev mode (`next dev` prints it); `next build` hides it behind a digest `[VERIFIED: spike, theme source layout.js:26-34 and schemas.js:68]`.
**How to avoid:** `"overrides": {"zod": "4.1.13"}` in `apps/docs/package.json`, commit `package-lock.json`, install with `npm ci`. Bisect result: 4.1.13, 4.2.1, 4.3.6 build; 4.4.3, 4.5.4, 4.6.7 fail.
**Warning signs:** all pages fail at once, including `/_not-found`; digest `1872370934`.

### Pitfall 2: Raw `<name>` in markdown eats text
**What goes wrong:** `gaia clients register <name>` renders as `gaia clients register` with `<name>` an invisible unknown element. In `.mdx` the same text is a **compile error** ("Expected a closing tag for `<name>`").
**Why it happens:** Cobra `Use`/`Long`/flag usage strings and proto comments are full of angle-bracket placeholders (`<name>.crt` in the `register` flag usage and `Long`).
**How to avoid:** generated pages are `.md` (cannot contain JSX); put placeholders in code spans, free text in fenced blocks, and backslash-escape (`\<`, `\>`, `\|`) anything that must stay prose; enforce with the raw-HTML-node ban (Pattern 8). Golden-test strings containing `<`, `|`, backticks, `{`, `}`, `#`.

### Pitfall 3: `_meta.js` keys without pages fail the build
**What goes wrong:** `Validation of "_meta" file has failed` (verified with a `quickstart` entry and no page).
**How to avoid:** list only existing pages; reserve Phase 3/5 URL space through the committed reserved-prefix list, not nav entries. Do not publish placeholder pages — they would enter `llms.txt` and the manifest as inaccurate content.

### Pitfall 4: Generated output depends on the machine
**What goes wrong:** the drift job passes on the developer's Mac and fails on ubuntu CI (or vice versa).
**Causes to eliminate:** per-OS default paths (Pattern 5), absolute paths from `filepath.Abs`, map iteration order, `time`, `os.Getwd`, host `GOOS` in `filepath.Join`, locale-dependent sorting, Cobra auto-added `help`/`completion` commands appearing only when `Execute` is called, trailing whitespace/newline conventions.
**How to avoid:** run the generator twice in a unit test and compare; run it under `GOOS=linux` and `GOOS=windows` in tests and compare; pin newline to `\n`, sort everything, write files with a single helper.

### Pitfall 5: Orphan and untracked generated files
**What goes wrong:** a removed command leaves its page behind; a new command's page is created but never committed; `git diff` passes anyway.
**How to avoid:** generator wipes its owned directories first; the gate uses `git status --porcelain` (Pattern 7); `check-urls` independently fails when a manifest URL disappears without a redirect.

### Pitfall 6: Slug collisions and unstable slugs
**What goes wrong:** two commands map to one slug, or a command rename silently moves a published URL.
**How to avoid:** slug function + collision test; the manifest check turns a rename into a failing build until a redirect is added; `since.yaml` requires an entry per command path so a rename also demands a deliberate edit.

### Pitfall 7: Thin gRPC reference (no comments in the protos)
**What goes wrong:** the page is a list of names and numbers; an agent still cannot tell what `Unlock` or `RotatePassword` do. A stray section comment (`// Policy management`) is attached to a single RPC.
**How to avoid:** comment-authoring task + generator failure on missing RPC comments (Pattern 4). Remember the regeneration chain and the `libs/*` copies; treat proto edits as comment-only and review that `*.pb.go` diffs contain only comment changes.

### Pitfall 8: Doctor stubs have nothing to render
**What goes wrong:** D-07 says stubs come "from the doctor check registry", but `Checker` exposes only `ID()` and `Run()`, and remediation commands are built per run from config paths (e.g. `fmt.Sprintf("gaia clients register <name> -o %s", quotePath(filepath.Dir(certPath)))`) `[VERIFIED: apps/gaia/daemon/doctor.go:98-106,240-246; doctor_daemon_checks.go:128,179,222,304]`.
**How to avoid:** extend the registry with static metadata — for example `Summary() string` and `RemediationTemplate() string` on `Checker` (compile-checked on every implementation) and an exported `daemon.CheckCatalog() []CheckInfo` derived from the `checks` slice. The registry is assembled across files (the fifth check, `policy.access`, is appended by an `init()` in `doctor_daemon_checks.go`) so the catalog must be read at runtime, not from the slice literal. Ids `[VERIFIED: doctor.go:33-36, doctor_daemon_checks.go:229]`: `CheckIDDaemonReachable  = "daemon.reachable"`, `CheckIDDatabaseUnlocked = "database.unlocked"`, `CheckIDCertValid        = "cert.valid"`, `CheckIDCertPermissions  = "cert.permissions"`, `const CheckIDPolicyAccess = "policy.access"`. Add a test that catalog ids equal the `checks` registry ids in order and equal the manifest's five troubleshooting URLs.

### Pitfall 9: Env/flag tags rot silently
**What goes wrong:** a new `os.Getenv("GAIA_...")` or a renamed flag is not reflected in the config page.
**How to avoid:** the AST + behavioural + repo-wide guard tests (Pattern 5); generator validates `flag:` tags against the live Cobra tree.

### Pitfall 10: Gate passes because the generator cannot see the change
**What goes wrong:** success criterion 3 ("removing a flag fails CI") is claimed but never demonstrated.
**How to avoid:** a Go unit test that renders a synthetic Cobra tree, deletes a flag, re-renders, and asserts the output differs; the same for a removed RPC (fixture proto) and a removed config field (fixture struct). A one-time documented manual check (delete a flag on a branch, observe the failing job) goes in the plan's verification step. A Node test builds a throwaway git repo to prove `check-drift.sh` exits non-zero and prints both the file names and `make docs-generate`.

### Pitfall 11: Next.js security advisories on the pinned line
`npm audit` against `next@16.1.7` lists 40+ advisories (three critical RCEs: Windows-hosted servers, Image Optimization with AVIF/SVG, `use cache` typed arrays; plus Server Actions DoS/SSRF, middleware bypasses, image-optimizer SSRF/DoS). Every one concerns a **running Next server or a runtime feature** (Server Actions, `use cache`, Image Optimization, middleware/proxy, rewrites, WebSocket upgrades). This site is `output: 'export'` with `images.unoptimized`, served by Caddy; none of those code paths exist in production. Do **not** add an `npm audit` gate that will fail permanently; if one is wanted, scope it (`--omit=dev` does not help since everything is build-time) and record the accepted advisories. Same logic for `postcss`, `sharp`, `katex`, `minimatch` (build-time, trusted repo content, `sharp` skipped by `--ignore-scripts`). The `zod` advisory (memory exhaustion validating oversized collections, fixed in 4.6.6) is the reverse trade-off: the working override (4.1.13-4.3.6) sits inside the advisory range; the exposure is build-time parsing of the repo's own props, not attacker input. See Open Question 1 — this is for the user to confirm.

### Pitfall 12: `docs/` and `apps/docs` look alike
The root `docs/` is the 100-file journal slated for deletion in Phase 5, `documentation/` is a separate spec folder. Use explicit paths (`apps/docs`) in every Makefile/CI command and never glob `docs`. The root `.gitignore` has `# docs/` commented out (line 22) and does **not** ignore `node_modules`, `.next` or `out`, so `apps/docs/.gitignore` is required.

## Code Examples

### Fence-safe emission of free text (Go)
```go
// fenceFor returns a fence long enough that text cannot close it early.
func fenceFor(text string) string {
	longest, run := 0, 0
	for _, r := range text {
		if r == '`' {
			run++
			if run > longest {
				longest = run
			}
		} else {
			run = 0
		}
	}
	n := longest + 1
	if n < 3 {
		n = 3
	}
	return strings.Repeat("`", n)
}
```

### Content gate: raw HTML + component allowlist (Node) `[VERIFIED: prototype run this session]`
```js
import { unified } from 'unified'
import remarkParse from 'remark-parse'
import remarkMdx from 'remark-mdx'
import remarkFrontmatter from 'remark-frontmatter'
import { visit } from 'unist-util-visit'

const ALLOW = new Set(['Callout', 'Tabs', 'Tabs.Tab'])

export function checkContent(source, { mdx }) {
  const proc = unified().use(remarkParse).use(remarkFrontmatter, ['yaml'])
  if (mdx) proc.use(remarkMdx)
  const tree = proc.parse(source)
  const errors = []
  visit(tree, (node) => {
    if (node.type === 'html') errors.push(`raw HTML ${JSON.stringify(node.value)} at line ${node.position.start.line}`)
    if (mdx && (node.type === 'mdxJsxFlowElement' || node.type === 'mdxJsxTextElement') && !ALLOW.has(node.name))
      errors.push(`disallowed component <${node.name}> at line ${node.position.start.line}`)
    if (mdx && (node.type === 'mdxFlowExpression' || node.type === 'mdxTextExpression'))
      errors.push(`expression not allowed at line ${node.position.start.line}`)
  })
  return errors
}
```

### Unclosed-fence detector (Node)
```js
export function hasUnclosedFence(md) {
  let open = null // { ch, len }
  for (const line of md.split('\n')) {
    const m = /^ {0,3}(`{3,}|~{3,})(.*)$/.exec(line)
    if (!m) continue
    const fence = m[1]
    if (!open) { open = { ch: fence[0], len: fence.length }; continue }
    if (fence[0] === open.ch && fence.length >= open.len && m[2].trim() === '') open = null
  }
  return open !== null
}
```

### Proto parsing with comments (Go) `[VERIFIED: spike run against repo protos]`
```go
c := protocompile.Compiler{
	Resolver:       protocompile.WithStandardImports(&protocompile.SourceResolver{ImportPaths: []string{protoDir}}),
	SourceInfoMode: protocompile.SourceInfoStandard,
}
files, err := c.Compile(ctx, "gaia.proto")
// svc := fd.Services().Get(i); loc := fd.SourceLocations().ByDescriptor(method)
// loc.LeadingComments / loc.TrailingComments; method.IsStreamingClient()/IsStreamingServer()
```

### Pure default-path function shape (Go, proposed)
```go
// DefaultPathsFor is host-independent: it takes the OS and the two environment
// inputs explicitly and joins with an explicit separator per OS.
func DefaultPathsFor(goos, home, appData string) DefaultPaths
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|--------------|--------|
| Nextra 1-3 (Pages Router) | Nextra 4 (App Router only) | Nextra 4 | Use `app/[[...mdxPath]]/page.jsx` + `mdx-components.js` |
| FlexSearch | Pagefind (static) | Nextra 4 | Phase 5 concern; keep `search={null}` now |
| Next.js `next build` with webpack | Turbopack default in Next 16 | Next 16 | Both verified OK here; use `--webpack` as the documented-safe choice |
| Hand-listed `llms.txt` | llmstxt.org convention: H1 + blockquote + H2 link lists; `.md` appended to page URLs, `index.md` for roots; optional `rel="alternate" type="text/markdown"` | llmstxt.org (read this session) | Aligns with D-10/D-11 |

**Deprecated/outdated:**
- The research note "no Nextra release supports Next 16.2.x" (SUMMARY/STATE): in this session Nextra 4.6.1 produced a clean static export on `next@16.2.12` and `next@16.5.2` (webpack and Turbopack, `zod@4.3.6`) for a minimal site. Not a full-theme/dev-server regression test, but the blocker as written is not reproducible; the real breakage found was `zod`. `nextra@5.0.0-alpha.24` exists on npm but no stable 5.x.
- `protoc-gen-doc`/`cobra/doc` from earlier research: superseded by D-14.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | `https://docs.gaia.dev` is (or will be) a host the project controls | Pattern 9, Open Q 2 | A shipped default pointing at an unowned domain; costly to reverse (D-03) |
| A2 | `github.com/bufbuild/protocompile` is acceptable as a new Go dependency | Standard Stack | If refused, fall back to `protoc` + `descriptorpb` (Alternatives); small replanning |
| A3 | Pinning the docs site to `zod` 4.1.13 (inside zod's own memory-exhaustion advisory range <4.6.6) is acceptable | Pitfall 11 | Build-time exposure only; user may prefer 4.3.6 or a Nextra bump |
| A4 | Keeping Next.js on 16.1.7 despite published advisories is acceptable because only a static export is served | Pitfall 11, Open Q 1 | If the user prefers a patched line, change one pin; Nextra 4.6.1 built on 16.2.12/16.5.2 in the spike but the full theme/dev flow was not regression-tested there |
| A5 | `npm ci --ignore-scripts` is acceptable in the Dockerfile/CI | Standard Stack | Verified to build; a future dependency that needs a postinstall would fail loudly |
| A6 | Allowlist of exactly `Callout`, `Tabs`, `Tabs.Tab` is enough for Phase 2 (and Phase 3 will extend it deliberately) | Pattern 8 | Phase 3 content may need more components; each addition needs a flat rendering |
| A7 | `unreleased` sentinel plus a manual flip at release time is an acceptable "since" mechanism for `config`, `config paths`, `doctor` | Pattern 3 | A stale `unreleased` after release; mitigate with a release checklist item or a CI check at tag time |
| A8 | The `.md` sibling of a section page (e.g. `/reference/cli`) is `/reference/cli.md`, per D-10, not `/reference/cli/index.md` | Pattern 6 | llmstxt.org suggests `index.md` for filename-less URLs; D-10 wins, but an extra alias could be added later |
| A9 | Proto comment authoring (wording of every RPC/message description) is in scope for this phase | Pattern 4 | If deferred, REF-02 is signature-only and weaker against the "accurate reference" goal |

## Open Questions (RESOLVED)

1. **Next.js 16.1.x pin versus published advisories** — RESOLVED
   - What we know: `npm audit` on the exact pinned set reports `next` as critical/high (list in Pitfall 11); all are runtime-server features unused by a Caddy-served export. Nextra 4.6.1 + `zod@4.3.6` exported cleanly on `next@16.2.12` and `16.5.2`.
   - What's unclear: whether the user wants to honour the locked "16.1.x" literally or accept a patched line.
   - Recommendation: keep `next@16.1.7` as locked, make it a single exact pin, record the accepted-advisories rationale in `apps/docs/README` and the plan; surface this question to the user once. Moving the pin later is a one-line change plus a rebuild.
   - **Resolution (user decision during `/gsd-plan-phase 2`, 2026-12-15):** keep `next@16.1.7` as one exact pin with the accepted-advisories rationale; no unscoped `npm audit` gate. Implemented by Plan 02-10 (decisions block, `apps/docs/README.md` "Accepted advisories", threat T-02-05 `accept`, blocking-human legitimacy checkpoint before the first install).

2. **What is the real default docs host?** — RESOLVED
   - What we know: `docsURLHost` is the placeholder `https://docs.gaia.dev` `[VERIFIED: doctor.go:47]`; `doctor` and `config paths` are not in any tag yet, so no shipped binary carries it.
   - What's unclear: the domain the team will actually serve from (D-04 leaves hosting manual).
   - Recommendation: settle before the first release that includes `doctor`. Until then keep the placeholder as `DefaultDocsHost`, and make sure the plan's final verification prints the effective value.
   - **Resolution (user decision during `/gsd-plan-phase 2`, 2026-12-15):** keep the placeholder `https://docs.gaia.dev` as `daemon.DefaultDocsHost` (Plan 02-01) and gate the release wiring behind a `checkpoint:decision` (Plan 02-06 Task 2: keep-placeholder / real-host / release-env-only) placed before the ldflags wiring task (Plan 02-06 Task 3).

3. **Where does the `daemon.Checker` metadata live and who words it?** — RESOLVED
   - Recommendation: `Summary()` + `RemediationTemplate()` on `Checker`, wording authored in Go, rendered unchanged on the stub pages; no new check ids (D-24 stays five).
   - **Resolution (Plan 02-06 Task 1):** adopted as recommended, with the method pluralised to `Checker.RemediationTemplates() []string` because some checks emit more than one command shape; `CheckInfo` + `CheckCatalog()` expose the registry to the `troubleshooting` docgen section; the five check ids are unchanged and `TestRemediationTemplatePrefixes` ties each template to what the check really emits.

4. **Do `errors.go` `DocsURL` values (GitHub anchors) move to the docs host now?** — RESOLVED
   - What we know: they point at `https://github.com/stain-win/gaia#...`; no docs pages exist for them yet.
   - Recommendation: out of scope for Phase 2 (repointing at pages that do not exist would publish dead URLs); leave to Phase 5 when troubleshooting content lands.
   - **Resolution:** out of scope for Phase 2 as recommended — no Phase 2 plan edits `apps/gaia/internal/errors/errors.go` (Plan 02-12 only reads it to describe gRPC failure codes in proto comments). Left to Phase 5 (DOCS-05).

5. **Interaction of the folded signal handler with Phase 1 tests** — RESOLVED
   - What we know: `TestUAT11_InterruptBetweenPassphraseReadAndUnlock` currently asserts death *from the signal*; with a handler it must assert a non-zero exit (todo text). `Start` already has a `stopChannel` graceful path `[VERIFIED: daemon_lifecycle.go:159-175]`.
   - Recommendation: a self-contained task (own plan or own wave slot): `signal.NotifyContext(os.Interrupt, syscall.SIGTERM)` in `cmd/daemon.go` routed to the existing stop path; update the UAT assertions; re-run the e2e suite; keep "no listener left bound" and non-zero exit.
   - **Resolution (Plan 02-02 Task 2, wave 1, isolated from the docs work):** a signal handler in `cmd/signals.go` (`signal.Notify(ch, os.Interrupt, syscall.SIGTERM)` delegating to `watchShutdown`, rather than `NotifyContext`) routes SIGINT/SIGTERM into the existing graceful stop path in `daemon_lifecycle.go` (deferred wipes, master-key wipe, BoltDB close); `TestUAT11_InterruptBetweenPassphraseReadAndUnlock` is updated to assert a non-zero exit and that the database is intact, and the e2e suite is re-run; non-zero exit and "no listener left bound" are kept.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| Go | generators, tests | yes | 1.26.1 local (module wants 1.25 / toolchain 1.25.1; CI uses 1.25) | - |
| Node.js | docs build, scripts, `node --test` | yes | v26.7.0 local; project/CI uses 24 (`release.yml` `node-version: '24'`) | use Node 24 in CI/Docker; do not require 26 |
| npm | docs deps | yes | 11.19.0 (prints install-scripts policy warning; non-fatal) | - |
| pnpm | not used | yes | 10.18.0 | stay on npm |
| protoc | only if protocompile is refused / existing `make protoc` | yes | libprotoc 29.3 | protocompile |
| Docker | image build, D-13 container check | CLI present, **daemon not running** | 29.6.2 | start Docker Desktop for local runs; CI ubuntu runners have Docker |
| Caddy binary | local config validation | no (not installed) | - | built from source into scratch via `go install github.com/caddyserver/caddy/v2/cmd/caddy@v2.11.9` for this research; in practice use `caddy validate` inside the image |
| Network (npm registry, Go proxy, Docker Hub) | installs | yes | - | - |

**Missing dependencies with no fallback:** none.
**Missing dependencies with fallback:** Docker daemon (start it for local container runs; D-13 acceptance is CI-side), local Caddy (use the image).

## Validation Architecture

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go `testing` (existing; table-driven + golden files) for generators/config/daemon/cmd; Node built-in `node:test` (`node --test`, no new framework) for site scripts; HTTP acceptance script `verify-site.mjs` for the container |
| Config file | none for Go (existing); Node: `apps/docs/package.json` `"test": "node --test test/"` — Wave 0 |
| Quick run command | `cd apps/gaia && go test ./internal/docgen/... ./config/... ./daemon/... ./cmd/... -count=1` and `cd apps/docs && npm test` |
| Full suite command | `make test && make docs-generate && git status --porcelain -- apps/docs && cd apps/docs && npm ci --ignore-scripts && npm test && npm run build && node scripts/verify-site.mjs http://localhost:8080` (last step after `docker compose -f deploy/docker/docker-compose.docs.yml up -d`) |

### Phase Requirements -> Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| DOCS-01 | Site builds as static export; `out/index.html` and every manifest page exist | build + script | `cd apps/docs && npm run build && node scripts/check-urls.mjs out` | Wave 0 |
| DOCS-01 | zod pin present and lockfile resolves it | unit | `cd apps/docs && node --test test/pins.test.mjs` (asserts `overrides.zod`, `next` exact `16.1.x`, `nextra` `4.6.x`) | Wave 0 |
| REF-01 | Every non-hidden command renders exactly one page; flags match `DefValue`/usage; slug collisions fail | unit (golden) | `cd apps/gaia && go test ./internal/docgen -run TestCLI -count=1` | Wave 0 |
| REF-01 | Property: every flag on the live Cobra tree appears on its page and vice versa | unit | `go test ./internal/docgen -run TestCLIFlagsRoundTrip` | Wave 0 |
| REF-01 | `since.yaml` has an entry for every command path; missing entry fails | unit | `go test ./internal/docgen -run TestSinceCoverage` | Wave 0 |
| REF-01 | `unsafe`/`ephemeral` flags and `dev` carry dev-only annotation | unit | `go test ./cmd -run TestDevOnlyAnnotations` | Wave 0 |
| REF-02 | Every RPC of both services appears with correct streaming kind; missing RPC comment fails; `GaiaClient` copies equal | unit | `go test ./internal/docgen -run 'TestGRPC|TestGaiaClientParity'` | Wave 0 |
| REF-03 | Every YAML field has `doc`; `env` tags == `loadConfigFromEnv` Getenv literals; behaviour per env tag; repo-wide `GAIA_` guard | unit | `go test ./config -run 'TestSchema|TestEnvTags|TestEnvGuard'` | Wave 0 |
| REF-03 | Pure per-OS defaults equal live functions on host OS; generator output identical under `GOOS=linux/windows` | unit | `go test ./config -run TestDefaultPathsFor && go test ./internal/docgen -run TestDeterministic` | Wave 0 |
| REF-03 | `flag:` tags name real commands/flags | unit | `go test ./internal/docgen -run TestConfigFlagTags` | Wave 0 |
| REF-04 | Removing a flag / RPC / config field changes generated output (sensitivity) | unit | `go test ./internal/docgen -run TestDriftSensitivity` | Wave 0 |
| REF-04 | Gate script exits non-zero on modified, deleted and untracked generated files, message names files + `make docs-generate` | integration (temp git repo) | `cd apps/docs && node --test test/drift-gate.test.mjs` | Wave 0 |
| REF-04 | CI job runs `make docs-generate` and the gate on every PR | CI | `.github/workflows/ci.yml` job `docs-drift` (manual first-run check: delete a flag on a branch, job fails) | Wave 0 |
| D-07 / REF | Check catalog ids == registry ids == five manifest URLs; stub pages generated | unit | `go test ./daemon -run TestCheckCatalog && go test ./internal/docgen -run TestTroubleshootingStubs` | Wave 0 |
| AGENT-01 | Every built page has a `.md`; components flattened; frontmatter stripped; raw-HTML ban; allowlist violations fail | unit + build | `cd apps/docs && node --test test/flatten.test.mjs test/content-gate.test.mjs` | Wave 0 |
| AGENT-01/D-13 | `.md` served as `text/markdown`; `Accept: text/markdown` returns markdown with `Vary: Accept`; `Accept: */*` returns HTML | container | `node scripts/verify-site.mjs http://localhost:8080` | Wave 0 |
| AGENT-02 | `llms.txt` lists exactly the current page set, absolute links use `DOCS_HOST`, regenerated per build; `llms-full.txt` contains every page | unit + container | `node --test test/llms.test.mjs` + `verify-site.mjs` | Wave 0 |
| AGENT-02 | Success criterion 5: follow every `llms.txt` link -> 200, non-empty, no unclosed fence | container | `verify-site.mjs` (uses `hasUnclosedFence`, unit-tested in `test/fence.test.mjs`) | Wave 0 |
| AGENT-03 | Manifest/redirect invariants (Pattern 6 rules 1-4); renaming a page without a redirect fails | unit | `node --test test/urls.test.mjs` | Wave 0 |
| AGENT-03 | Every manifest URL answers 200 or a single 301 -> 200 on the running server; trailing-slash 301 | container | `verify-site.mjs` | Wave 0 |
| D-03 | `-X` injection overrides `docsURLHost` while compiled-in default equals `site.json` | unit | `go test ./daemon -run TestDocsHostDefault` (+ a `go build -ldflags` smoke in the Makefile target) | Wave 0 |
| Folded | `register --json` stdout parses as one JSON document | e2e (existing, un-skip) | `cd apps/gaia && go test ./e2e -run 'TestUAT04to07_UnattendedChain/UAT05'` | exists (remove the `t.Skipf`) |
| Folded | SIGINT/SIGTERM take the graceful path; non-zero exit; no listener bound | e2e (update assertions) | `go test ./e2e -run TestUAT11` | exists (assertions change) |

### Sampling Rate
- **Per task commit:** `cd apps/gaia && go test ./internal/docgen/... ./config/... -count=1` (Go tasks) or `cd apps/docs && npm test` (Node tasks); target < 30 s each.
- **Per wave merge:** `make test` plus `make docs-generate` and the porcelain check; for site waves also `npm run build`.
- **Phase gate:** full suite above green, including the container verification, before `/gsd-verify-work`.

### Wave 0 Gaps
- [ ] `apps/gaia/internal/docgen/*_test.go` + `testdata/` golden files (CLI, gRPC, config, troubleshooting, determinism, drift sensitivity)
- [ ] `apps/gaia/config/schema_test.go` (tags, AST env test, behavioural env test, repo-wide guard, `DefaultPathsFor`)
- [ ] `apps/gaia/daemon/doctor_catalog_test.go`, `docs_host_test.go`
- [ ] `apps/gaia/cmd/docs_export_test.go` (root accessor, dev-only annotations)
- [ ] `apps/docs/test/*.test.mjs` (pins, flatten, content gate, llms, fence, urls, drift gate) and `"test": "node --test test/"`
- [ ] `apps/docs/scripts/verify-site.mjs` (container acceptance)
- [ ] Framework install: `go get github.com/bufbuild/protocompile@v0.14.1`; `npm install` in `apps/docs`
- [ ] CI jobs `docs-drift` (Go + git) and `docs-site` (Node build + image + container check) in `.github/workflows/ci.yml`

## Security Domain

`security_enforcement` is not set to false in `.planning/config.json` (absent = enabled).

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | no | Public read-only static site; no auth surface |
| V3 Session Management | no | No sessions or cookies |
| V4 Access Control | no | Public content only; nothing secret may ever enter generated pages |
| V5 Input Validation | yes | Source-derived text (Cobra, proto comments, tag text) is escaped/fenced and raw-HTML nodes are rejected at build; manifest/redirect files validated by `check-urls` |
| V6 Cryptography | no | None in this phase |
| V10/V14 Config & Supply chain | yes | Exact-pinned dependencies, committed lockfile, `npm ci --ignore-scripts`, pinned base images, `caddy validate` in CI, Caddy `admin off`, non-root container |

### Known Threat Patterns for this stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| HTML/script injection via proto comments or Cobra text rendered as raw HTML in `.md` | Tampering / XSS | Escape + fence free text; fail build on any remark `html` node (verified detection) |
| Open redirect via `redirects.txt` | Tampering | Only same-origin absolute paths allowed as targets; `check-urls` rejects schemes/hosts |
| Secrets or real hostnames leaking into docs | Information disclosure | Generated from source only; unsafe-mode/`--passphrase*` text documents paths and env names, never values; tests assert no placeholder resembles a real credential |
| Dependency compromise / install scripts | Tampering | Exact pins, lockfile, `--ignore-scripts`, legitimacy audit above |
| Cache confusion between HTML and markdown representations | Tampering / Information disclosure | `Vary: Accept` on every response (verified present) |
| Documented unsafe mode read as production guidance | Spoofing of intent | Dev-only annotations rendered as an admonition; flat `.md` carries the same blockquote |
| Known advisories in build-time toolchain (`next`, `postcss`, `sharp`, `zod`) | Various | Not reachable in a static export served by Caddy; recorded as accepted risk (Pitfall 11 / Open Q 1) |
| Caddy admin API exposure | Elevation | `admin off` in the generated config |

Container hardening to include in `Dockerfile.docs`/compose, mirroring `deploy/docker/docker-compose.yml`: `cap_drop: [ALL]`, `security_opt: ["no-new-privileges:true"]`, loopback port binding, read-only root filesystem (Caddy needs a writable data dir only if TLS were on; it is off here, port 8080) `[ASSUMED: read-only FS works with auto_https off and admin off]`.

## Project Constraints (from CLAUDE.md)

- Never hand-edit `apps/gaia/proto/*` (generated). Proto changes: edit `proto/*.proto`, run `make protoc` and `make protoc-client-go`, copy `proto/gaia-client.proto` to `libs/js/proto/` and `libs/rust/proto/` (CI `check-client-proto-sync` enforces).
- Go conventions: `fmt.Errorf("context: %w", err)`, typed errors from `internal/errors`, table-driven tests alongside source (`*_test.go`), `gofmt`, `go vet`, golangci-lint v2 "standard" set with the repo's staticcheck config (errcheck is relaxed only in tests). New code under `apps/gaia` must pass `golangci-lint` (CI `lint` job, working-directory `apps/gaia`).
- Keep command files thin; business logic belongs in `daemon/` (so the doctor catalog lives in `daemon`, the accessor in `cmd` stays a one-liner).
- Do not weaken the security model: mTLS, at-rest encryption, memory wiping, audit logging, rate limiting stay active; the signal-handler task must keep deferred wipes and key wipe on the graceful path.
- Never log or document secret values; `audit/redact.go` is the redaction layer.
- Nx: prefer running tasks through `nx`; apps are registered with a hand-written `project.json` of `nx:run-commands` targets (pattern of `libs/js/project.json`), no new Nx plugin; there is no root `package.json`. Use `make` targets as the primary entry and add matching Nx targets that wrap them.
- Tech-stack constraint (PROJECT.md): Next.js/Nextra, self-hosted, no third-party docs host; audience is the author's team plus AI agents (narrative human path and copy-exact agent reference).
- GSD workflow enforcement: edits go through a GSD command; use `/gsd-quick` for the two small folded fixes if split out.
- Project skill `consuming-gaia-secrets` hardcodes no docs URL today (grep this session); AGENT-04 updates it in Phase 3, so Phase 2 only needs to keep URLs stable.

## Sources

### Primary (HIGH confidence)
- Repo files read this session: `apps/gaia/config/config.go`, `config/paths.go`, `daemon/doctor.go`, `daemon/doctor_daemon_checks.go` (grep), `cmd/root.go`, `cmd/version.go`, `cmd/passphrase.go`, `cmd/clients.go`, `cmd/daemon.go` (grep), `proto/gaia.proto`, `proto/gaia-client.proto`, `Makefile`, `.goreleaser.yaml`, `.github/workflows/ci.yml`, `deploy/docker/docker-compose.yml`, `playground/web/package.json`, `nx.json`, `libs/js/project.json`, `.planning/{REQUIREMENTS,STATE}.md`, `.planning/research/{SUMMARY,STACK,ARCHITECTURE}.md`, the three folded todos.
- Empirical spikes in the session scratchpad: Nextra 4.6.1 + Next 16.1.7/16.2.12/16.5.2 static export builds (webpack and Turbopack), zod bisect, `npm audit`, `npm ci --ignore-scripts`, `.md` vs `.mdx` escaping, dotted-slug export, `_meta` validation, remark allowlist and raw-HTML detection, `protocompile` parse of both protos, `-ldflags -X` on a const-initialised var, Caddy 2.11.9 behaviour probes, built-binary `--help` walk, per-tag `Use:` scan.
- npm registry (`npm view`) and Go proxy (`go list -m -versions`), Docker Hub tags API, nodejs.org dist index.
- `llmstxt.org` (fetched this session): file format, `.md`/`index.md` convention, `rel="alternate"` hint.
- `gsd-tools package-legitimacy check` results above.

### Secondary (MEDIUM confidence)
- github.com/bufbuild/protocompile README (fetched): pure-Go parser/linker with source info, Apache-2.0, Buf-maintained.
- Third-party write-up on Nextra 4.6.1 + Next 16 (`@unrdf/nextra-docs` SOLUTION.md) for the `--webpack` recommendation (could not be tied to a Nextra-official statement).

### Tertiary (LOW confidence)
- None relied on for a recommendation. Context7 was not used (authentication required); all library behaviour claims were exercised directly instead.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH for build/serve path (every piece built and probed this session); MEDIUM for long-term pins (Next advisories, zod range) pending the user decision in Open Question 1.
- Architecture: HIGH — one open design choice (static doctor metadata) with a clear compile-checked answer.
- Pitfalls: HIGH — zod, angle-bracket, `_meta`, Caddy header ordering, per-OS defaults were each reproduced or read in source.
- Unverified: dev-server/hydration behaviour of the full theme on Next >16.1; read-only-filesystem Caddy container; behaviour of the not-yet-written generators (all design, no code).

**Research date:** 2026-12-15
**Valid until:** 2027-01-14 (30 days; Next.js/Nextra/zod move fast and advisories appear weekly — re-run `npm view` and the zod bisect if planning slips)
