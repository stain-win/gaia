---
phase: 05-canonical-source-of-truth
plan: 01
subsystem: docs
tags: [pagefind, nextra, remark, go-embed, csp, chrome-devtools-protocol]

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: docgen sections, drift gate, URL manifest, served-site check
provides:
  - "Error catalog (apps/gaia/internal/errorcatalog) with one row, daemon-locked"
  - "Generated /troubleshooting/errors, generated/errors.json and the folder's _meta.js"
  - "Search on the site: Pagefind index plus matching error rows listed first"
  - "Table rows addressable by the id of their self-link"
  - "verify-search.mjs, a dependency-free headless Chrome check, and make docs-verify-search"
affects: [05-05, 05-06, 05-09, 05-27, 05-29]

actuals:
  tokens: 67000
  basis: touched
  tasks: 2
  commits: 2
plan_head_before: 4cb247e9ccb2f77b4380531b6c61b4e0c93f2a10
plan_head_after: b54fe156371f4b1fc071bbed232016ef50e60dc5

tech-stack:
  added: [pagefind 1.6.0 (exact dev dependency)]
  patterns:
    - "Hand-written YAML embedded in the Go module, rendered by a docgen section into page and JSON"
    - "window.pagefind set by a client wrapper in front of the theme's Search"
    - "Browser check over the DevTools protocol with Node's WebSocket"

key-files:
  created:
    - apps/gaia/internal/errorcatalog/errors.yaml
    - apps/gaia/internal/errorcatalog/catalog.go
    - apps/gaia/internal/errorcatalog/catalog_test.go
    - apps/gaia/internal/docgen/errors.go
    - apps/gaia/internal/docgen/errors_test.go
    - apps/docs/content/troubleshooting/errors.md
    - apps/docs/content/troubleshooting/_meta.js
    - apps/docs/generated/errors.json
    - apps/docs/components/error-search.jsx
    - apps/docs/scripts/lib/error-match.mjs
    - apps/docs/scripts/lib/row-anchors.mjs
    - apps/docs/scripts/verify-search.mjs
    - apps/docs/test/error-match.test.mjs
    - apps/docs/test/row-anchors.test.mjs
  modified:
    - apps/gaia/internal/docgen/troubleshooting.go
    - apps/gaia/internal/docgen/troubleshooting_test.go
    - apps/docs/content/troubleshooting/index.md
    - apps/docs/urls.manifest
    - apps/docs/app/layout.jsx
    - apps/docs/next.config.mjs
    - apps/docs/package.json
    - apps/docs/package-lock.json
    - apps/docs/Caddyfile.tmpl
    - apps/docs/scripts/verify-site.mjs
    - Makefile

key-decisions:
  - "Page addresses of the phase confirmed by the user on 2026-12-29 (list in the body)"
  - "Row ids are read from the self-link; the [#id] fallback marker was not needed"
  - "Search result titles stay plain text (the theme renders them as text); only excerpts are HTML-escaped"
  - "verify-search.mjs also requires a full-text result, because the matching error alone needs no index"

patterns-established:
  - "A browser check of search must assert an index-only result, not only a matching error"
  - "Go commands in a worktree nested inside the main checkout need GOWORK=off"

requirements-completed: [DOCS-05, DOCS-06]

coverage:
  - id: D1
    description: "Error catalog with validation, one daemon-locked row tied to the daemon's sentinel"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/internal/errorcatalog/catalog_test.go (go test ./internal/errorcatalog/...)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Generated error table page, its JSON, the folder's page order and the index section"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/internal/docgen/errors_test.go and troubleshooting_test.go"
        status: pass
      - kind: integration
        ref: "make docs-check-drift"
        status: pass
    human_judgment: false
  - id: D3
    description: "The table row carries the id daemon-locked in the built page"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/docs/test/row-anchors.test.mjs"
        status: pass
      - kind: e2e
        ref: "node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080#Enter opens the row"
        status: pass
    human_judgment: false
  - id: D4
    description: "Pasting a locked-daemon error lists its row first, Enter opens it, full-text results come from the index, and no request leaves the host"
    requirement: "DOCS-06"
    verification:
      - kind: unit
        ref: "apps/docs/test/error-match.test.mjs"
        status: pass
      - kind: e2e
        ref: "node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080"
        status: pass
    human_judgment: false
  - id: D5
    description: "script-src gains 'wasm-unsafe-eval' and nothing else"
    requirement: "DOCS-06"
    verification:
      - kind: integration
        ref: "make docs-verify (300 checks, 0 failed)"
        status: pass
    human_judgment: false
  - id: D6
    description: "Search works under the changed policy in Firefox and Safari"
    requirement: "DOCS-06"
    verification: []
    human_judgment: true
    rationale: "Only Chrome is driven; the plan leaves Firefox and Safari to a person at the end of the phase (research A4)"

duration: 18min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 01: One error from the data file to the search box Summary

**Search is on: pasting a locked-daemon error into the box lists its row of the generated `/troubleshooting/errors` table first, and Enter lands on `#daemon-locked`, checked in headless Chrome against the running container.**

## Performance

- **Duration:** about 18 min
- **Started:** 2026-12-29T01:40:05Z
- **Completed:** 2026-12-29T01:57:55Z
- **Tasks:** 2 of 2 (Task 1 answered before this run)
- **Files modified:** 25

## Confirmed page addresses (Task 1)

On 2026-12-29 the orchestrator showed the user the full list and the user replied "Use these addresses" (option `confirm`). No plan was changed.

- `/operations`, `/operations/install`, `/operations/secrets` (one page for policies, import and export, and `gaia exec`), `/operations/tui`, `/operations/audit-logging`
- `/troubleshooting/errors`
- `/reference/clients`, `/reference/clients/go`, `/reference/clients/rust`, `/reference/clients/javascript`
- `/contributing`, `/contributing/building`, `/contributing/releasing`, `/contributing/docs-site`, `/contributing/examples`, `/contributing/core-value-harness`

## Final shapes (later plans build on these)

**`Entry`** (`apps/gaia/internal/errorcatalog`):

```go
type Entry struct {
	ID       string   `yaml:"id"`       // [a-z0-9-]+, unique, never renamed
	Surfaces []string `yaml:"surfaces"` // cli, doctor, daemon, go, rust, js
	Message  string   `yaml:"message"`  // one line, <name> for variable parts
	Cause    string   `yaml:"cause"`    // one line of markdown
	Fix      []string `yaml:"fix"`      // one or two one-line sentences
	Docs     string   `yaml:"docs,omitempty"` // site path, "/..." only
}
```

**`Load() ([]Entry, error)`** parses the embedded `errors.yaml`. It refuses an empty table, unknown keys and any entry that breaks the rules above, naming the id. The package imports only `yaml.v3` and the standard library, so `cmd` can import it. `errors.yaml` is a top-level list.

**Generator** (`internal/docgen/errors.go`): `renderErrorsPage(entries)` and `renderErrorsJSON(entries)`, called by the `troubleshooting` section, which now owns `content/troubleshooting` and `generated/errors.json`. Rows keep the order of `errors.yaml`; the UI-SPEC sort (surface, then id) is not implemented yet. Cause and fix are markdown with only `|` escaped. A `docs` path is appended to the Fix cell as `[More about this](<path>).`. `errors.json` objects hold `id`, `surfaces`, `message`, `cause`.

**`matchErrors(query, entries)`** (`scripts/lib/error-match.mjs`) returns at most 3 entries (the entry objects), longest literal match first. Both sides are lower-cased and stripped of box-drawing characters and all whitespace; the template is split at `<...>` slots and the literal parts must appear in order; under 8 literal characters nothing matches. The same module exports `ERRORS_PAGE` and `matchGroup(hits)`, which builds the theme's result group (`url` `/troubleshooting/errors#matching-errors`, title `Matching error(s)`, one `sub_results` item per hit).

**`remarkRowAnchors`** (`scripts/lib/row-anchors.mjs`, no options) gives a `tableRow` the id of a link that ends its first cell when the link is `#<id>`, its only child is the plain text `<id>` and the id is `[a-z0-9-]+`. The fallback `[#id]` marker was **not** needed: the built page holds `<tr id="daemon-locked">`.

**Search component** (`components/error-search.jsx`, default export `ErrorSearch`, passed as `<Layout search>`): on mount sets `window.pagefind = { debouncedSearch }`. `debouncedSearch` loads `/_pagefind/pagefind.js` once, returns `null` for a superseded query, resolves every result's `data()`, and with a match puts `matchGroup` first and drops the error page from the rest.

**`verify-search.mjs <http-origin>`**: five checks, `CHROME_PATH` override. Text goes in as a `paste` event followed by CDP `Input.insertText`; the system clipboard is never touched. Requests of the page and of the Pagefind worker are both recorded.

## Token-less failure (acceptance criterion 1)

Container built with search on and the policy unchanged, `verify-search.mjs` exit 1:

```
PASS the search box has its placeholder and accessible name
PASS a pasted locked-daemon error lists its row first
PASS Enter opens the row
FAIL a plain word gets full-text results from the index: gave up after 20s waiting for an indexed result for "passphrase"
PASS the index was read, and every request went to the served site
browser console:
  Failed to load the Pagefind WASM:
CompileError: WebAssembly.instantiate(): Compiling or instantiating WebAssembly module violates the following Content Security policy directive because 'unsafe-eval' is not an allowed source of script in the following Content Security Policy directive: "script-src 'self' 'unsafe-inline'".
verify-search: 5 checks, 1 failed
```

With the token: `verify-search: 5 checks, 0 failed`.

## Accomplishments

- One hand-written error row drives the generated table, the search data and the sidebar order
- Search is on, with matching error rows ahead of full-text results
- The policy differs by one token, and a browser check fails without it

## Task Commits

1. **Task 1: The user confirms the addresses** - no commit (decision recorded above)
2. **Task 2 (tracer, TDD)**
   - `d9bde66` (test) failing tests, the browser check and empty stubs
   - `b54fe15` (feat) data file, generator, row ids, search, policy token

## TDD Gate Compliance

- **RED** (`d9bde66`): four records classified `RED_EVIDENCE_OK` by `check tdd-red-evidence`: `TestLoad` and `TestRenderErrorsPage` (go text), "the bare message finds its row" and "a row gets the id of the self-link that ends its first cell" (TAP). Semantic assessment: each target ran and failed on its own assertion because the stub returns nothing; no build, load or fixture fault. `verify-search.mjs` was also run against the container without search: exit 1, 5 of 5 checks failed (no search box).
- **GREEN** (`b54fe15`): all of the above pass.
- **REFACTOR:** none.

## Verification

The plan's Task 2 command exited 0 (with `GOWORK=off`): Go tests of both packages, both scoped drift checks, `npm ci --ignore-scripts`, build, 629 of 629 docs tests, `make docs-up`, `docs-verify` 300/300, `verify-search` 5/5. The unscoped `make docs-check-drift` also exited 0, and `go test ./...` over the whole `apps/gaia` module passed. The tracer gate (automated only, end-of-phase mode) is that run.

Also tried once by hand, outside the committed checks: a box-drawn multi-line paste with a file path listed the row first, with no browser console error or warning. `make docs-down` ran afterwards. The image tag `gaia-docs:local` now holds this build.

## Decisions Made

- Search result titles are not HTML-escaped. The theme renders `title` as a React text node and `excerpt` through `dangerouslySetInnerHTML`, so T-05-01's "escape every synthetic title and excerpt" would show entities once messages with `<name>` slots arrive. Excerpts are escaped, and a test feeds markup through both.
- `daemon-locked` links `/troubleshooting/database.unlocked` through `docs`.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Go picks up the main checkout's go.work**
- **Found during:** Task 2
- **Issue:** this worktree lies inside the main checkout, whose untracked `go.work` does not list it, so `go -C apps/gaia test` fails with "directory prefix ... does not contain modules listed in go.work".
- **Fix:** ran every `go` and `make docs-*` command with `GOWORK=off`. No file changed. The other plans of this phase need the same when run in a worktree.

**2. [Rule 2 - Missing critical check] The browser check asserts more than the plan's sentence**
- **Found during:** Task 2
- **Issue:** the matching error needs no index, so a paste-only check passes with the policy token removed.
- **Fix:** added a full-text case, a check that `#daemon-locked` is a table row, and a check that index requests were seen.
- **Files modified:** apps/docs/scripts/verify-search.mjs
- **Committed in:** d9bde66

**3. [Rule 2 - Error handling] A failing index no longer leaves the box loading**
- **Found during:** Task 2
- **Fix:** the wrapper catches load and search errors, logs them and still returns matching errors.
- **Committed in:** b54fe15

**4. [Rule 2 - Input validation] Stricter catalog rules**
- Unknown YAML keys, multi-line fields, more than two fixes and a `docs` value that is not a site path are refused; a doctor check id `errors` is refused because it would overwrite the table page.
- **Committed in:** b54fe15

**5. Where `errorcatalog.Load()` is called**
- The plan's first `key_links` entry names `internal/docgen/errors.go` as the caller. The call is in `internal/docgen/troubleshooting.go`, where the section renders its files; `errors.go` holds the two render functions and uses `errorcatalog.Entry`. The link from `errors.yaml` to the page and the JSON is as planned.

**Total deviations:** 5 (1 blocking, 3 missing critical, 1 placement). No scope added beyond the plan.

## Issues Encountered

- **Until plan 05-06:** if the index fails and nothing matches, the theme shows "No results found.", which is misleading. 05-06 adds the "Search unavailable" state, the 10-second limit, `errorText` and the result ordering.
- `npm` reports 15 audit findings both before and after adding `pagefind`; not examined.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

- 05-27 can add the row highlight: the row id is in the page and a client-side navigation reaches it.
- 05-05 adds the sort order and the two-way source check; `TestLoad` expects exactly one entry and must change with the first new row.
- `REQUIREMENTS.md`, `STATE.md` and `ROADMAP.md` were not touched. DOCS-05 and DOCS-06 are shared with later plans and are not finished by this one.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

The created files listed under key-files exist, both task commits are ancestors of HEAD, and the coverage block classifies without errors (6 entries).
