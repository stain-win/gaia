---
phase: 02-docs-site-drift-proof-reference
plan: 13
subsystem: docs
tags: [navigation, nextra-meta, llms-txt, manifest, verify-site, reference-overview]
status: complete

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 08 urls.manifest and check-urls; Plan 10 listPages; Plan 07 agent surface; Plan 15 verify-site; Plan 11 container"
provides:
  - "content/_meta.js and content/reference/_meta.js: one navigation order (Overview, Reference [Overview, CLI, gRPC, Configuration], Troubleshooting)"
  - "listPages returns pages in navigation order (depth first, _meta.js key order, rest by URL byte order); llms.txt and llms-full.txt follow it"
  - "/reference overview page (hand-written) and its urls.manifest line, added through npm run urls:update"
  - "verify-site: walk over every live manifest URL (HTML and .md twin), dotted-slug trailing-slash 301, llms.txt-equals-manifest check"
affects: [02-09]

actuals:
  tokens: 3500
  tasks: 1
  commits: 1
plan_head_before: 9155be8512ab0f5336ac448e90a560c93b633ebb
plan_head_after: 9d55b7a7b354dad61a6ddd8199d0f2e216a225be

tech-stack:
  added: []
  patterns:
    - "One page order: the Nextra _meta.js key order is read by listPages, so sidebar and llms.txt cannot diverge"
    - "Container check counts derive from the committed manifest and redirects file, never typed"

key-files:
  created:
    - apps/docs/content/_meta.js
    - apps/docs/content/reference/_meta.js
    - apps/docs/content/reference/index.md
    - apps/docs/test/pages-order.test.mjs
  modified:
    - apps/docs/scripts/lib/pages.mjs
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/scripts/verify-site.mjs
    - apps/docs/urls.manifest

key-decisions:
  - "llms.txt section order is the order sections first appear in the page list (was alphabetical with Overview first); without this the sidebar and llms.txt could drift apart when _meta.js is reordered"
  - "An unmatched _meta.js key is ignored by listPages (Nextra owns that error), a non-object default export is rejected"

requirements-completed: [AGENT-02, AGENT-03, DOCS-01]

duration: 1 session
completed: 2026-12-17
---

# Phase 2 Plan 13: Navigation order, /reference overview and URL walk Summary

**One navigation order shared by the sidebar and `llms.txt` (via `_meta.js` read by `listPages`), a hand-written `/reference` page added through the manifest flow, and a verify-site walk that fetches every live manifest URL as HTML and `.md` on the running container.**

## What was built

- `content/_meta.js` (`index`, `reference`, `troubleshooting`) and `content/reference/_meta.js` (`index`, `cli`, `grpc`, `config`). None inside generated directories.
- `content/reference/index.md`: one section per reference area linking `/reference/cli`, `/reference/grpc`, `/reference/config`, each naming its source (`apps/gaia/cmd`, `proto/gaia.proto` and `proto/gaia-client.proto`, `apps/gaia/config/config.go`; all verified to be what `tools/gen-docs` and `config/schema.go` read), the `.md` twin note, and a link to `/troubleshooting` for failing `gaia doctor` checks. No security property is claimed beyond what the generated pages say.
- `scripts/lib/pages.mjs`: `listPages` now returns navigation order. Per folder: `index`, then `_meta.js` keys in written order (dynamic `import()` of a `_meta.js` under `content/` only), then the rest by URL byte order, depth first. For the generated folders (no `_meta.js`) the result equals the old pure URL byte order. Frontmatter validation and `docsHost` unchanged.
- `scripts/build-agent-surface.mjs`: section order in `llms.txt` is first-appearance in the page list instead of alphabetical, so the shared order is real. For this site both give Overview, Reference, Troubleshooting.
- `scripts/verify-site.mjs`: reads `urls.manifest` (via the existing `parseManifest`) and `redirects.txt`; for each live URL (manifest minus redirect sources) checks HTML 200 `text/html` and the `.md` twin (root `/index.md`) 200 markdown with no unclosed fence; checks a dotted slug's trailing-slash 301; checks the `llms.txt` link set (host and `.md` stripped, `/llms-full.txt` aside) equals the live manifest set. The existing per-redirect loop (301, exact `Location`) and every earlier check are kept; the summary line format is unchanged.
- `test/pages-order.test.mjs`: four tests for the ordering (no meta, meta at two levels, unnamed entries after named, bad export).

## Manifest diff

`git diff dca67df..HEAD -- apps/docs/urls.manifest` (dca67df is the last Plan 08 commit):

```
+/reference
```

Exactly one added line, no removed line, placed in sorted position by `npm run urls:update`. The flow was followed: the first build stopped at `check-urls: rule 2: built page /reference (content/reference/index.md) is not in urls.manifest`, `urls:update` added the one line, the rebuild passed. `redirects.txt` is unchanged (empty).

## Verification

- `npm --prefix apps/docs run build`: check-content, next build, check-urls (45 published URLs match the manifest), build-agent-surface (45 `.md` siblings), check-assets, gen-caddyfile all pass.
- `npm test` in `apps/docs`: 198 pass, 0 fail (194 at base plus the four ordering tests).
- Container (`GOWORK=off`, `DOCS_PORT=18083`): `make docs-image`, `make docs-up` (healthy), `make docs-verify`: `verify-site: 200 checks, 0 failed` (105 at base). Floor is 2 x 45 live URLs = 90; 200 passed it. PASS lines present for `/troubleshooting/daemon.reachable` and `/troubleshooting/daemon.reachable.md`, for `/reference` and `/reference.md`, for the dotted trailing-slash 301, and for `llms.txt link paths equal the live urls.manifest pages`. `make docs-down` removed the container (none left); the `gaia-docs:local` image remains.
- The custom 404 page links `/reference`; on the running container that link now returns 200 `text/html`, which resolves the accepted transient from Plan 08.
- The plan's single-line automated command was not run verbatim (it fixes port 8080 and calls `docker compose` directly); the same steps were run through the Make targets with a free port, and the check floor was compared by hand.

## Sidebar order as built (from `out/reference.html`)

Overview, Reference (Overview, CLI, gRPC, Configuration), Troubleshooting (its index, then `cert.permissions`, `cert.valid`, `daemon.reachable`, `database.unlocked`, `policy.access`). `llms.txt` sections: Overview, Reference, Troubleshooting; inside Reference: `/reference`, `/reference/cli` and its commands, `/reference/grpc` and its services, `/reference/config`.

Note: the CLI and gRPC folders show the `_meta.js` labels "CLI" and "gRPC"; their own index entries inside the folder keep the generated page titles ("gaia", "gRPC reference"), because generated directories may not hold a `_meta.js`.

## Deviations from Plan

### Auto-fixed / additions

**1. [Rule 3 - Blocking/consistency] llms.txt section order made follow the page list**
- **Issue:** `build-agent-surface.mjs` sorted section names alphabetically, so the "one order" claim held only by coincidence.
- **Fix:** sections now appear in first-appearance order of the page list; not in the plan's `files_modified`, one-line change; existing tests pass.
- **Commit:** 9d55b7a

**2. [Addition] test/pages-order.test.mjs** covers the new ordering code (not listed in the plan's files).

Otherwise the plan was executed as written.

## Known Stubs

None.

## Threat Flags

None. The only new code-execution surface is the planned dynamic `import()` of `content/**/_meta.js` (T-02-34, accepted); the path is derived from the content tree, never from env or network.

## Self-Check: PASSED

- Files exist: `_meta.js` (both), `reference/index.md`, `pages-order.test.mjs`, edited scripts and manifest.
- Task commit 9d55b7a is an ancestor of HEAD.
