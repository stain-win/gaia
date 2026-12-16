---
phase: 02-docs-site-drift-proof-reference
plan: 07
subsystem: docs
tags: [llms-txt, markdown, mdx, remark, nextra, agent-surface]
status: complete

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "02-10 page list and docsHost, 02-11 Caddy-served container, 02-03 alert-opener drop, 02-06 doctor pages and DOCS_HOST wiring"
provides:
  - "flattenMdx: allowlisted MDX components rendered as plain markdown"
  - "buildAgentSurface (exported, import-safe) and SUMMARY: one-H1 .md copies, llms.txt, llms-full.txt, build stamp"
  - "rewriteMdLinks: page links in the agent copy become absolute .md URLs"
  - "Landing page Callout and Tabs block that the real build flattens"
affects: [02-15 site chrome (imports SUMMARY, serves llms-full.txt), 02-09 end-of-phase human check]

actuals:
  tokens: 9800
  tasks: 2
  commits: 4

plan_head_before: b8fd71608947e7a30a253e9bde0bee973ae0ac81
plan_head_after: 6ee562d35dbb44ee6b3d038618de1caeaab80041
commits: 4

tech-stack:
  added: []
  patterns:
    - "Parse markdown only to find offsets, then splice the original string (md-links)"
    - "Importable build script: export the function, guard the CLI entry on import.meta.url"

key-files:
  created:
    - apps/docs/scripts/lib/flatten.mjs
    - apps/docs/scripts/lib/md-links.mjs
    - apps/docs/test/flatten.test.mjs
    - apps/docs/test/llms.test.mjs
    - apps/docs/test/md-links.test.mjs
  modified:
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/content/index.mdx

key-decisions:
  - "Final per-page transform order: dropAlertOpeners, flattenMdx (.mdx only), one-H1 layout, rewriteMdLinks, unescapeProse (last)"
  - "DOCS_VERSION and DOCS_COMMIT are validated against [A-Za-z0-9][A-Za-z0-9._+-]{0,99} before they reach llms.txt or llms-full.txt"
  - "An H1-only body (no paragraph after the heading) gets the frontmatter description so the copy is never bare"

requirements-completed: [AGENT-01, AGENT-02]

duration: 55min
completed: 2026-12-17
---

# Phase 2 Plan 07: Agent surface (flat markdown, llms-full.txt, absolute .md links) Summary

Every page now has a flat `.md` twin with one H1 and its canonical URL on line 3, `llms.txt` and `llms-full.txt` are built from the same page list with a validated version/commit stamp and the four-area summary, and page links inside the agent copy are absolute `.md` URLs.

## Accomplishments

- `flattenMdx` (`scripts/lib/flatten.mjs`): parses with unified, remark-parse, remark-gfm, remark-frontmatter and remark-mdx. `Callout` becomes `> **<Label>:** …` (default and no type: Note), `Tabs` becomes one `###` per tab in `items` order, `mdxjsEsm` and frontmatter nodes are removed. Both spellings are handled: a component on its own lines, and a component written on one line (which MDX parses as a text element inside a paragraph, including several consecutive one-line `Tabs.Tab`). Any other JSX, any expression, an item/tab count mismatch, non-literal `items`, or an unknown Callout type throws naming the file and line.
- `buildAgentSurface` (`scripts/build-agent-surface.mjs`) is exported with `SUMMARY`; the CLI entry is guarded so importing the module runs nothing. R2 layout, R3 opener drop (kept, fence-aware), R6 summary, `llms-full.txt`, `## Optional` entry, build line `Docs build: <version> (commit <commit>). Every page is available as markdown at its URL + .md.`, `no content pages found`, missing-HTML check (now a thrown error naming each file).
- `rewriteMdLinks` (`scripts/lib/md-links.mjs`): R7. Finds `link` and `definition` nodes whose destination is a root-relative path in the page set, and splices `<host><path>.md` (root becomes `<host>/index.md`) at the destination offset, keeping `#`/`?` suffixes, titles, tables and escapes byte for byte.
- `content/index.mdx`: one `Callout type="info"` and a `Browser` / `Agent` `Tabs` block, copy per the UI-SPEC contract (both mechanisms plus `/llms.txt` named; the Agent tab also names `/llms-full.txt`). The content gate passes unchanged (44 pages clean).

### Order of transforms in the final pipeline

1. `dropAlertOpeners` on the page source (fence-aware, before MDX flattening)
2. `flattenMdx` (`.mdx` pages only; `.md` bodies are copied as written)
3. One-H1 layout: H1, `> Canonical: <host><url>`, description only when needed, body
4. `rewriteMdLinks` on the still-escaped text (page links to absolute `.md` URLs)
5. `unescapeProse`, last, then the text is written to `out/<url>.md` and appended to `llms-full.txt`

## TDD Gate Compliance

Two RED/GREEN cycles, each RED evidence classified `RED_EVIDENCE_OK` by `gsd_run check tdd-red-evidence` (reason `target_test_failed`).

- RED 1 (`feb909b`): 32 failing tests across `flatten.test.mjs` and `llms.test.mjs`; stubs made the modules load (`flattenMdx` throwing, `buildAgentSurface` throwing, import-guarded entry). Target test "importing the module runs no build and exports the summary sentence" failed on a `strictEqual` of `SUMMARY` (old CLI-only sentence vs the four-area sentence). Semantic assessment: target ran and failed on the planned assertion for the intended reason; no load, syntax or fixture fault.
- GREEN 1 (`6262350`): all 62 tests pass.
- RED 2 (`6b0a135`): 10 failing tests (8 in `md-links.test.mjs`, 2 in `llms.test.mjs`) against a stub that returns its input. Target "a page link becomes an absolute .md URL" failed on the expected rewritten link. Semantic assessment: same, intended assertion failure.
- GREEN 2 (`6ee562d`): all 77 tests pass.
- REFACTOR: none needed. Evidence records live under the ignored `.gsd/tdd-evidence/02-07/` and are removed with the worktree; this section is the durable record.

## Verification run

- `npm --prefix apps/docs test`: 77 tests, 77 pass, 0 fail.
- `DOCS_VERSION=v0.0.0-test DOCS_COMMIT=0123456789abcdef npm --prefix apps/docs run build`: exit 0, 44 `.md` siblings. The full Task 1 verify chain and the Task 2 verify chain both pass; all acceptance greps hold (single `# ` line and `> Canonical:` on line 3 of `clients-register.md`, description once, `Docs build:` once, no `[!WARNING]` in `dev.md` or `llms-full.txt`, no `<Callout`/`import ` in `index.md`, no root-relative page link left in any built `.md` or in `llms-full.txt`, HTML `href="/reference/cli/clients-register"` still present).
- Scan of all 44 built `.md` files: exactly one H1 each (fence-aware), canonical line on line 3, blank line 2, trailing newline, no JSX.
- Determinism: a second `build-agent-surface.mjs` run with the same env produced a byte-identical `out/` (`diff -r`).
- Container: `make docs-up docs-verify docs-down` with `GOWORK=off DOCS_PORT=18087`, container removed afterwards. Result: 101 checks, 100 pass, 1 fail (see Issues).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] remark-gfm added to the flatten and link-rewrite parsers**
- **Found during:** Task 1 and Task 2 design
- **Issue:** The plan names unified + remark-parse (+ frontmatter/mdx) only. Without GFM, tables parse as paragraphs, so a stringified landing page would mangle any table and link parsing inside table cells would be unreliable (an unbalanced backtick can pair across cells). The content gate already parses with remark-gfm.
- **Fix:** Both modules use `remark-gfm`, an existing exact-pinned devDependency. No dependency or lockfile change.
- **Files modified:** `scripts/lib/flatten.mjs`, `scripts/lib/md-links.mjs`

**2. [Rule 2 - Missing critical functionality] version and commit validation**
- **Found during:** Task 1
- **Issue:** `DOCS_VERSION` and `DOCS_COMMIT` come from the build environment and are written into files agents read and act on. A newline or markdown in either would inject lines or links into `llms.txt`.
- **Fix:** `buildAgentSurface` rejects any value outside `[A-Za-z0-9][A-Za-z0-9._+-]{0,99}`, naming the variable. Empty values (Docker's default) fall back to `dev` / `unknown` in the CLI entry.
- **Files modified:** `scripts/build-agent-surface.mjs`, covered by a test

**3. [Rule 1 - Bug avoided] H1-only body gets the description**
- **Found during:** Task 1
- **Issue:** The plan says a body that opens with its own H1 gets no description, but a body that is only a heading would leave the copy with no description at all, contradicting the non-empty-copy edge.
- **Fix:** The description is added only when nothing follows the H1.

**4. [Rule 1 - Test bug] one assertion in my own R7 pipeline test**
- **Found during:** Task 2 GREEN
- **Issue:** the test asserted the absence of `](/reference/cli/alpha` while its fixture deliberately keeps that text inside a code span.
- **Fix:** narrowed to the rewritten link (`#usage`). Production code unchanged.

None of these changed a plan truth.

## Issues Encountered

**One existing container check now fails because of an intended change (not edited, per instruction).** `make docs-verify` reports `FAIL GET /llms-full.txt is well-formed markdown: content-type "text/plain; charset=utf-8", want text/markdown`. `scripts/verify-site.mjs` treats every link in `llms.txt` as a markdown page and expects `text/markdown`; the plan-required `## Optional` entry links `/llms-full.txt`, which Caddy serves as `text/plain` (the same type the existing check requires for `/llms.txt`). Total went from 99 to 101 checks (the new link adds two); the other 100 pass. Plan 15 owns `verify-site.mjs` and the Caddy side: either the loop should skip `llms-full.txt` (or accept `text/plain` for it), or Caddy should serve it as markdown. Nothing in this plan was changed to hide it.

## Known Stubs

None. The RED-step stubs were replaced in the GREEN commits.

## Threat Flags

None. T-02-23 mitigated: allowlist-only transform, any surviving JSX or expression throws, re-parse test proves no JSX node remains. Added hardening for llms output: validated version/commit, link targets limited to same-site pages from the page list, no request input involved.

## Self-Check: PASSED

- Created files exist: `flatten.mjs`, `md-links.mjs`, `flatten.test.mjs`, `llms.test.mjs`, `md-links.test.mjs`, this SUMMARY.
- Commits `feb909b`, `6262350`, `6b0a135`, `6ee562d` are ancestors of HEAD.
- STATE.md and ROADMAP.md untouched (orchestrator-owned).
