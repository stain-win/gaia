---
phase: 02-docs-site-drift-proof-reference
plan: 10
subsystem: docs
tags: [nextra, nextra-4, next-16, static-export, llms-txt, mdx, content-gate, node-test]
status: complete

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 01 generated CLI pages under apps/docs/content/reference/cli and generated/site.json (defaultDocsHost)"
provides:
  - "apps/docs Nextra 4 static export (out/) from exact pins, lockfile committed"
  - "scripts/lib/pages.mjs: listPages(docsDir) the one page list, docsHost(docsDir) the one docs-host resolver"
  - "scripts/build-agent-surface.mjs: flat <url>.md sibling for every page plus llms.txt"
  - "scripts/check-content.mjs: checkContent(source, {mdx}) raw-HTML and MDX allowlist gate, file:line errors"
  - "npm scripts dev / build / test in apps/docs/package.json"
affects: [02-11, 02-12, 02-13, 02-14]

requirements-completed: [DOCS-01, AGENT-01, AGENT-02]

actuals:
  tokens: 7000
  tasks: 3
  commits: 3
plan_head_before: af496136d0ef310c9afa2538a7915d28a0f89582
plan_head_after: 46c2d93bdfcc29c50b367cfc1f9cb2c98c174b7a

tech-stack:
  added:
    - "next 16.1.7, nextra 4.6.1, nextra-theme-docs 4.6.1, react/react-dom 19.2.3 (exact pins)"
    - "zod 4.1.13 forced through overrides"
    - "unified 11.0.5, remark-parse 11.0.0, remark-mdx 3.1.1, remark-frontmatter 5.0.0, remark-stringify 11.0.0, unist-util-visit 5.2.0, yaml 2.9.1 (devDependencies)"
  patterns:
    - "One docsHost() resolver feeds both Next metadataBase (via env DOCS_SITE_HOST) and the absolute llms.txt links"
    - "One listPages() feeds .md siblings, llms.txt and the content gate"
    - "checkContent returns 'line N: message' strings; the script form rewrites them to file:line"

key-files:
  created:
    - apps/docs/package.json
    - apps/docs/package-lock.json
    - apps/docs/.gitignore
    - apps/docs/README.md
    - apps/docs/next.config.mjs
    - apps/docs/mdx-components.js
    - apps/docs/app/layout.jsx
    - apps/docs/app/[[...mdxPath]]/page.jsx
    - apps/docs/content/index.mdx
    - apps/docs/scripts/lib/pages.mjs
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/scripts/check-content.mjs
    - apps/docs/test/content-gate.test.mjs
  modified: []

key-decisions:
  - "next@16.1.7 stays one exact pin; published advisories accepted (runtime-server features a Caddy-served static export never runs) and recorded under 'Accepted advisories' in apps/docs/README.md; no npm audit gate"
  - "importable names from nextra/components are Callout and Tabs; Tabs.Tab is reached through Tabs, so it is allowed as an element but not as an import name"
  - "DOCS_HOST set to an empty string falls back to generated/site.json, so Plan 11's Dockerfile can pass it unconditionally"

patterns-established:
  - "Content gate reads the full file (frontmatter included) in script mode so reported lines match the file on disk"

duration: 25 min
completed: 2026-12-16
---

# Phase 2 Plan 10: Pinned Nextra export with agent surface and content gate Summary

**Nextra 4 / Next 16.1.7 static export of the generated CLI reference, with a flat `.md` sibling for every page, an absolute-link `llms.txt` and a build-failing raw-HTML / MDX-allowlist gate, all driven by one page list and one docs-host value.**

## Performance

- **Duration:** 25 min (continuation run, after the Task 1 approval)
- **Tasks:** 3 (Task 1 was the blocking-human package-legitimacy checkpoint, answered "approved" by the user; it edits nothing)
- **Files:** 13 created, 0 modified

## Accomplishments

- `apps/docs` builds with `npm --prefix apps/docs run build` into `out/`: 34 pages (the landing page plus 33 generated CLI pages), each with an `.html` page and a flat `.md` sibling (root is `out/index.md`, section index `/reference/cli` is `out/reference/cli.md`).
- `out/llms.txt` is generated from the same page list: `# Gaia`, a one-line summary, `## Overview` and `## Reference` sections, and 34 absolute `<docsHost><url>.md` links, all of which resolve to files under `out/`.
- The docs host is resolved once by `docsHost()`: `next.config.mjs` exposes it as `DOCS_SITE_HOST`, `app/layout.jsx` sets it as `metadataBase`, and every page carries an absolute `<link rel="canonical">` (`https://docs.gaia.dev/reference/cli/clients-register` by default). Building with `DOCS_HOST=https://example.test` moved the canonical link and the `llms.txt` links together; an empty `DOCS_HOST` falls back to the default; `DOCS_HOST=https://x.test/path` fails the build.
- Placeholders from Cobra text survive: `<name>` is literal in the `.md` sibling and rendered as `&lt;name&gt;` in the HTML.
- The content gate (`checkContent`) rejects raw HTML nodes, non-allowlisted components, body expressions and imports other than named imports of `Callout`/`Tabs` from `nextra/components`. The build runs it first; every committed page passes. Planting `Usage: gaia clients register <name>` into a scratch copy of a content file made the gate print `content/reference/cli/zz-scratch.md:20: raw HTML "<name>" ...` and exit 1.
- 17 node tests pass (`npm --prefix apps/docs test`), including a run of the gate over every page `listPages` returns and a script-mode test that plants and removes a scratch page.

## Task Commits

1. **Task 1: Confirm next@16.1.7 legitimacy** - no commit (checkpoint:human-verify, `gate="blocking-human"`; the user answered "approved")
2. **Task 2: Pinned Nextra static export with `.md` siblings and `llms.txt`** - `733659d` (feat)
3. **Task 3 RED: failing content gate tests** - `164e3bd` (test)
4. **Task 3 GREEN: content gate wired into the build** - `46c2d93` (feat)

## Verification

- `make docs-generate` (with `GOWORK=off`, see below), then `npm --prefix apps/docs ci --ignore-scripts` and `npm --prefix apps/docs run build`: passed.
- `clients-register.html` and `.md` exist; `.md` contains `<name>`; HTML contains `&lt;name&gt;`; `out/index.md` is non-empty: passed.
- llms.txt links: 34 links, all resolve under `out/`; canonical check `https://docs.gaia.dev/reference/cli/clients-register`: passed.
- Machine-path leak check (`grep -rlF "$HOME"` over `out/*.md` and `out/*.txt`) found nothing, and was shown to detect a planted `$HOME` line.
- Override build with `DOCS_HOST=https://example.test`: canonical `https://example.test/reference/cli/clients-register` and one matching `llms.txt` link; the follow-up default build restored `out/` on the default host.
- Installed versions: `next` 16.1.7, `nextra` 4.6.1, `zod` 4.1.13.
- Acceptance greps: `"zod": "4.1.13"` 1, canonical in HTML 1, `docsHost` in `next.config.mjs` 2, `metadataBase` in `layout.jsx` 1, `Accepted advisories` in README 1, `check-content.mjs` in `package.json` 1, default-host `.md` link in `llms.txt` 1.

## Decisions Made

- The `.md` sibling for an `.mdx` page drops the `nextra/components` import lines (the only imports the gate permits) but does not yet flatten `Callout`/`Tabs` into plain markdown. The only `.mdx` page today is the component-free landing page, so nothing is affected now; flattening is needed before a later plan uses a component in an `.mdx` page (see Next Phase Readiness).
- The landing page text avoids claiming the reference "cannot drift" because the drift gate belongs to a later plan; it says the reference pages are generated from the Gaia source.

## Deviations from Plan

None - plan executed exactly as written.

Notes that are not deviations:

- Nextra prints `Failed to get the last modified timestamp from Git` warnings during `next build`. They come from building inside a git worktree (and, for the first build, from files not yet committed); the build succeeds and no timestamps are used (`lastUpdated` is not enabled). No repository file was changed because of it.
- Go commands need `GOWORK=off` in this worktree (the main checkout has an untracked `go.work` that does not list the worktree); `make docs-generate` was run with it, and no repository file changed because of it.

## Authentication Gates

None. The Task 1 package-legitimacy checkpoint is a verification gate, not an authentication gate; it was answered "approved" before any `npm install` ran.

## Known Stubs

None. No placeholder text, hardcoded empty values or unwired data sources in the created files.

## Threat Flags

None. No new network endpoint, auth path or trust-boundary file access beyond the plan's threat model (T-02-05, T-02-31, T-02-32, T-02-SC). The mitigations were implemented as planned: exact pins, zod override, committed lockfile, `npm ci --ignore-scripts`; the content gate; `listPages` returning repo-relative `file`; the single `docsHost()` validating `^https?://[^/\s]+$`.

## Issues Encountered

None.

## Next Phase Readiness

- Plan 11 can serve `apps/docs/out/` from Caddy; the `build` script is `node scripts/check-content.mjs && next build --webpack && node scripts/build-agent-surface.mjs`, ready for its Caddyfile step to be appended, and `DOCS_HOST` may be passed empty.
- Before any plan introduces `Callout`/`Tabs` into an `.mdx` page, `build-agent-surface.mjs` `flatten()` needs to turn those components into plain markdown (RESEARCH Pattern 8); today it only strips the import line.
- Plan 13 owns site-level `_meta.js` navigation; none exists yet.

## Self-Check: PASSED

- Created files exist: all 13 `key-files.created` paths checked with `[ -f ]`.
- Commits `733659d`, `164e3bd`, `46c2d93` are ancestors of HEAD.
- `npm --prefix apps/docs test`: 17 pass, 0 fail; `npm --prefix apps/docs run build`: passes.
