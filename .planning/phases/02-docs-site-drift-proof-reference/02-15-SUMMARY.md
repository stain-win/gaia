---
phase: 02-docs-site-drift-proof-reference
plan: 15
subsystem: docs
tags: [nextra, footer-stamp, meta-description, custom-404, asset-gate, pins, verify-site]
status: complete

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 07 SUMMARY constant, buildAgentSurface, llms-full.txt; Plan 10 layout, theme wiring, lockfile; Plan 11 Caddyfile, container, verify-site"
provides:
  - "app/layout.jsx: stamp-only footer (D-17, R5), copyPageButton={false} (R1), metadata.description equal to the llms.txt SUMMARY (R6)"
  - "app/not-found.jsx: custom 404 on the theme NotFoundPage with the UI-SPEC copy and no styling (R4)"
  - "scripts/lib/stamp.mjs: the one DOCS_VERSION/DOCS_COMMIT rule (checkStamp) and footerText, shared by llms.txt and the HTML footer"
  - "scripts/check-assets.mjs: build step that fails on any external script, stylesheet, font, image, media or frame reference (T-02-22)"
  - "test/site-chrome.test.mjs, test/check-assets.test.mjs, test/pins.test.mjs"
  - "verify-site: 4 new checks (105 total)"
affects: [02-08, 02-13, 02-09]

actuals:
  tokens: 7500
  tasks: 2
  commits: 4
plan_head_before: 999b25c0f06cda484615909c3edf0dda2e44c9de
plan_head_after: 4b94f7cfe3dbbfb9f34ffe3bb4d31945f02d1e6c

tech-stack:
  added: []
  patterns:
    - "One validation rule for the build stamp, imported by the build script and by the layout"
    - "Chrome facts that live in JSX are asserted by reading the source as text; the build output is checked separately"
    - "Asset gate scans parsed tags, not raw text: script bodies are data, anchors and describe-only links are not loads"

key-files:
  created:
    - apps/docs/app/not-found.jsx
    - apps/docs/scripts/lib/stamp.mjs
    - apps/docs/scripts/check-assets.mjs
    - apps/docs/test/site-chrome.test.mjs
    - apps/docs/test/check-assets.test.mjs
    - apps/docs/test/pins.test.mjs
  modified:
    - apps/docs/app/layout.jsx
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/scripts/verify-site.mjs
    - apps/docs/package.json

key-decisions:
  - "Stamp validation moved to scripts/lib/stamp.mjs and imported by both build-agent-surface.mjs and layout.jsx, instead of a second rule in the layout; a bad DOCS_VERSION/DOCS_COMMIT now fails the Next build (verified with `<b>x`)"
  - "check-assets treats only fetching <link> rels as loads; canonical/alternate/prev/next/bookmark/author/license/help are describe-only, because every built page carries <link rel=canonical> to the docs host"
  - "No Caddyfile change: the negotiated-markdown matcher already has `not path *.md *.txt /_next/*`; the new adjacency checks prove it"
  - "No dependency, lockfile or pin changed"

requirements-completed: [AGENT-01, AGENT-02, DOCS-01]

duration: 40min
completed: 2026-12-16
---

# Phase 2 Plan 15: Site chrome and hardening gates Summary

The footer is exactly `Gaia docs · <version> (<7-char commit>)`, no page renders the copy-page menu, the default meta description is the `llms.txt` summary (checked against Plan 07's `SUMMARY` on every `npm test`), an unknown URL serves a custom 404 page with status 404, and the build now fails on any third-party asset reference.

## Task Commits

| Task | Commit | What |
|------|--------|------|
| 1 RED | af818d2 | `site-chrome.test.mjs` (R1, R4, R5, R6) |
| 1 GREEN | 55021fa | layout footer/copy-page/description, `app/not-found.jsx`, `lib/stamp.mjs` |
| 2 RED | f4e217f | `pins.test.mjs`, `check-assets.test.mjs` |
| 2 GREEN | 4b94f7c | `check-assets.mjs` in the build, verify-site checks |

## Results

- `npm test`: 103 tests, 0 failed (77 at base).
- Build with `DOCS_VERSION=v0.0.0-test DOCS_COMMIT=0123456789abcdef`: footer `Gaia docs · v0.0.0-test (0123456)` is one text node in `out/index.html`; `Copy page` count is 0 in `index.html` and `reference/cli/clients-register.html`; first `> ` line of `llms.txt` equals the `404.html` meta description; `404.html` has `404: Page not found`, `href="/llms.txt">agent index</a>`, `href="/reference">reference</a>`, `Report a broken link on GitHub`, and no `This page could not be found`.
- Container (`docker compose ... up -d --build --wait` on DOCS_PORT=18480, then `down`; container confirmed removed): `verify-site: 105 checks, 0 failed` (101 at base, +4). Live page also showed the stamp and no `Copy page`.
- `check-assets` over the real build: 47 HTML/CSS files scanned, 0 external references. Seeded violations (a CDN script and a protocol-relative stylesheet injected into a copy of the real `index.html`) exit 1 and print `index.html: https://cdn.example/x.js` and `index.html: //fonts.example/a.css`.
- Pins test passes on the base lockfile; mutating `next` to `^16.1.7` makes 3 cases fail (mutation reverted).
- Bad stamp: `DOCS_VERSION='<b>x'` makes the Next build fail with the `DOCS_VERSION must be 1-100 characters...` message.

## Third-party host strings found by the asset gate

- Before this change (raw scan of the base build for every src/href/srcset/poster/data and CSS `url()`/`@import` that is absolute or protocol-relative): none loaded. The only absolute value was `<link rel="canonical" href="https://docs.gaia.dev...">` on all 44 pages, which is the site's own canonical address and not a load.
- After: none. The gate reports 0.
- Not scanned by design (plan): JS chunks. The theme's shared bundle still contains the `chatgpt.com`/`claude.ai` strings; the menu is off through `copyPageButton={false}` and absent from page HTML.

## Checks whose expected pattern was adjusted to real markup

- None of the built-output greps/regexes needed adjusting: every Task 1 `grep` and the `s`/`m` meta comparison matched the real theme markup as written.
- Adjusted rule, not a regex: the plan's check-assets text says to flag `href` on `link`. Real markup has 44 canonical links to the docs host, so describe-only rels (canonical, alternate, prev, next, bookmark, author, license, help) are exempt and every other `<link>` is checked. Intent kept: nothing is fetched from another host. Covered by tests both ways.
- The plan's separate `/llms-full.txt` check was not duplicated: the existing walk check `GET /llms-full.txt is well-formed markdown served as text/plain` (200, non-empty, no unclosed fence, `text/plain`) satisfies the acceptance line. Added `llms.txt links /llms-full.txt` so that check cannot vanish silently if its link is dropped.

## New verify-site checks

1. `llms.txt links /llms-full.txt`
2. `GET /reference/cli/clients-register.md with Accept: text/markdown is that page's markdown` (200, markdown, first line `# gaia clients register`)
3. `GET /reference/cli/clients-register with Accept: text/markdown and GET ....md return the same body` (the two served responses compared with each other, not with the source)
4. `GET /no-such-page is the custom 404 page with status 404` (404, `text/html`, body has `404: Page not found`)

The Caddyfile redirect matcher and its raw-request checks are untouched; `Caddyfile.tmpl` is unchanged.

## Deviations from Plan

**1. [Rule 2 - Missing critical functionality] Shared stamp rule instead of a second one**
- Found during: Task 1. Plan 07's `checkStamp` was private to `build-agent-surface.mjs`; the footer needed the same validation so version and commit never reach HTML unvalidated.
- Fix: moved `STAMP`/`checkStamp` to `scripts/lib/stamp.mjs`, added `footerText`, imported from both. Behaviour of the build script is unchanged (its error text is the same).
- Files: `scripts/lib/stamp.mjs`, `scripts/build-agent-surface.mjs`, `app/layout.jsx`. Commit: 55021fa.

**2. [Plan wording] Task 1 test file adds footer, stylesheet-count and not-found source assertions** beyond the plan's behavior list, to cover the R5, R4 and "no custom CSS" acceptance greps on every `npm test`.

**3. [Plan wording] check-assets also covers `srcset`, `poster`, `object data`, `base href`, SVG `image`/`use`, inline `<style>` blocks and `style=` attributes**, and exits 1 when no `.html` file is found, so a wrong directory cannot pass vacuously.

## Accepted transients and observations

- The 404 page's `/reference` link lands on the 404 page until Plan 13 adds `/reference` (accepted in the plan; no redirect or page added). No check here follows it.
- Observation, not changed: an unknown path requested with `Accept: text/markdown` is rewritten to `<path>.md`, so it answers 404 with `Content-Type: text/markdown`. That is Plan 11 behaviour outside this plan's scope.
- Lockfile and `package.json` pins: no change; the new pins test passes against them as they were at base.

## Known Stubs

None.

## Threat Flags

None. The 404 issue link is the accepted T-02-37 (a user-clicked anchor to the project's repository).

## Self-Check: PASSED

- Files present: `apps/docs/app/not-found.jsx`, `apps/docs/scripts/lib/stamp.mjs`, `apps/docs/scripts/check-assets.mjs`, `apps/docs/test/site-chrome.test.mjs`, `apps/docs/test/check-assets.test.mjs`, `apps/docs/test/pins.test.mjs`.
- Commits reachable from HEAD: af818d2, 55021fa, f4e217f, 4b94f7c.
