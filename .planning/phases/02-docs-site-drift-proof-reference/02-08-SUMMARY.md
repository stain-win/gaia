---
phase: 02-docs-site-drift-proof-reference
plan: 08
subsystem: docs
tags: [url-contract, manifest, redirects, caddy, reserved-prefixes, verify-site]
status: complete

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 10 listPages; Plan 11 Caddyfile.tmpl marker and container; Plan 07 agent surface; Plan 15 asset gate and verify-site hardening"
provides:
  - "urls.manifest: the 44 published URLs (five doctor URLs and /troubleshooting included), seeded from the built tree, sorted, append-only"
  - "scripts/check-urls.mjs: rules 1-4, reserved prefixes, sorted/unique manifest, built-HTML cross-check, --write and --base modes; build step after next build"
  - "scripts/lib/redirects.mjs: the one redirect validator (parseRedirects) and directive builder (redirectDirectives), used by check-urls, gen-caddyfile and verify-site"
  - "gen-caddyfile.mjs: renderCaddyfile(template, redirectsText) splices static redir lines (page and .md twin) at the marker"
  - "redirects.txt (empty, documented format), reserved-prefixes.txt (six prefixes)"
  - "verify-site: per-redirect checks (301, exact Location, trailing-slash form), raw requests that never follow a Location; 105 checks with no entries, 3 more per entry"
affects: [02-13, 02-09]

actuals:
  tokens: 14400
  tasks: 1
  commits: 2
plan_head_before: 8404f37b0ce52c270abbf5677704d00a5f31e198
plan_head_after: dca67dfcba332d1284ec4afa14743080d1736613

tech-stack:
  added: []
  patterns:
    - "Free text becomes server config only through one allow-list validator, and the rendered line is re-checked against a strict directive regex"
    - "Redirects are static: a literal source path and a literal target path, nothing from the request reaches a Location"
    - "Published-URL contract: manifest (append-only) + redirects + reserved prefixes, enforced on every build"

key-files:
  created:
    - apps/docs/urls.manifest
    - apps/docs/redirects.txt
    - apps/docs/reserved-prefixes.txt
    - apps/docs/scripts/check-urls.mjs
    - apps/docs/scripts/lib/redirects.mjs
    - apps/docs/test/urls.test.mjs
    - apps/docs/test/caddyfile.test.mjs
  modified:
    - apps/docs/scripts/gen-caddyfile.mjs
    - apps/docs/scripts/verify-site.mjs
    - apps/docs/package.json
    - apps/docs/README.md

key-decisions:
  - "Redirect parsing lives in scripts/lib/redirects.mjs (re-exported from check-urls.mjs) so gen-caddyfile and verify-site can import it without pulling in check-urls"
  - "A trailing slash is rejected in redirect sources and targets (the canonical form has none), so a redirect source can never meet the @trailing rule; a redirect target ending in .md is rejected as well"
  - "Manifest comments are allowed only in the header, so --write can rewrite the file losslessly"
  - "check-urls also fails on built HTML that no content file produces (other than 404.html and _not-found.html), so the manifest, listPages and out/ cannot drift apart"

patterns-established:
  - "Adding a page: build fails naming it, npm run urls:update appends it. Moving a page: redirects.txt line, keep the manifest line"

requirements-completed: [AGENT-03, DOCS-01]

duration: ~40min
completed: 2026-12-17
---

# Phase 2 Plan 08: URL manifest, redirects and reserved prefixes Summary

**Append-only published-URL manifest (44 URLs), a hardened redirects.txt-to-Caddy generator with a single allow-list validator, and reserved prefixes, all enforced on every build.**

## What was built

- `urls.manifest` was seeded with `check-urls.mjs --write` against the `out/` of a real build made before `check-urls.mjs` joined the `build` script. It holds 44 URLs, exactly `listPages` for the tree (`/`, `/reference/cli` + 33 command pages, `/reference/grpc` and its 2 services, `/reference/config`, `/troubleshooting` and the 5 doctor URLs).
- `check-urls.mjs` enforces rules 1-4, the six reserved prefixes (matched on a segment boundary), sorted/unique manifest, and a cross-check of `listPages` against the HTML under `out/` in both directions. `--write` only appends (and refuses on a damaged manifest, a missing build or a reserved-prefix page). `--base <ref>` reads `<ref>:<prefix>urls.manifest` with `git`, rejects refs that are not plain refs or not commits, and fails naming every removed URL; a base without a manifest passes with a notice.
- `gen-caddyfile.mjs` now exports a pure `renderCaddyfile`; a valid `redirects.txt` line yields `redir <from> <to> permanent` plus the `.md` twin (root target maps to `/index.md`) at the marker line. The `@trailing` matcher in `Caddyfile.tmpl` is untouched.
- `verify-site.mjs` reads `redirects.txt` and, for each entry, checks the page, the `.md` twin and the trailing-slash form with raw requests (no following, exact `Location` compared as text).
- `package.json`: `check-urls.mjs` after `next build --webpack`; `urls:update`, `urls:check-base`. README: "The URL contract", "Adding a page", "Moving or removing a page".

## Security: redirect validation (T-02-25, T-02-26)

`parseRedirects` accepts only two fields, each a literal path matching `^/[a-z0-9][a-z0-9._/-]*$` (target may be exactly `/`), with no `..`, `//`, dot-leading segment, trailing slash, `.md` suffix; duplicate sources are rejected; any control, non-ASCII or stray `\r` character in a line is rejected. `redirectDirectives` re-checks every rendered line against `^redir /path /path permanent$`, so a caller that skips the parser still cannot add a token.

Hostile lines tested (each rejected with `redirects.txt line N:`, no entry produced; `test/urls.test.mjs`): scheme source and target (`https://evil.example/x`), `//evil` as source and target, `/a/../b` as source and target, `/a/./b`, `/a b`, `/{path}`, `/{http.request.uri}`, `/A`, source ending `.md`, target ending `.md`, one field, three fields, trailing `# note` field, backslash, `/\example.com` as source and as target, `%` (`/a%2fb`, `/%5Cexample.com`), `#`, `?`, double quote, single quote, backtick, `$`, `{`, `*`, `@`, `\r` smuggling a second line, `\r` before a comment, stray `\r`, NBSP separator, U+2028, NUL, trailing-slash source, trailing-slash target, root source `/`, no leading slash, dot-first segment, leading hyphen, duplicate source. 42 table forms plus the duplicate-source case, all rejected. A 20000-case seeded fuzz over a hostile alphabet (`test/caddyfile.test.mjs`) checks that everything the parser accepts renders as exactly one line `redir <from> <to> permanent` with four tokens and that nothing else in the Caddyfile changes; a second test feeds injection payloads (`}\nrespond "pwned"`, `{http...}`, `$`, quotes) through `renderCaddyfile`.

Mutation check: removing the path validation fails 28 tests; removing only the directive re-check and the trailing-slash rule fails 4.

Generated lines for one valid redirect (`/old-test /reference/cli`), read from `/etc/caddy/Caddyfile` in the container:

```
	redir /old-test /reference/cli permanent
	redir /old-test.md /reference/cli.md permanent
```

Container probe with `redirects.txt` temporarily holding `/old-test /reference/cli` and `/old-home /` (reverted afterwards, nothing committed), raw requests with `Host: evil.example`:

| Request | Status | Location |
|---|---|---|
| `/old-test` | 301 | `/reference/cli` |
| `/old-test.md` | 301 | `/reference/cli.md` |
| `/old-test/` | 301 | `/old-test` (then the redirect above) |
| `/old-home`, `/old-home.md` | 301 | `/`, `/index.md` |
| `//old-test/` | 301 | `/old-test` |
| `/%5Cold-test/`, `/old-test/%2e%2e/x` | 404 | none |
| `/old-test?x=//evil.example` | 301 | `/reference/cli` (query ignored) |
| `Accept: text/markdown` on `/old-test` | 301 | `/reference/cli` |

Every Location is a literal path from the file or the slashless form of the request's own plain-character path; none carries request input off-site.

## Proof that the guard fires (on the real built tree, scratch copy)

| Scenario | Result |
|---|---|
| untouched copy | PASS |
| `/reference/config` line removed from the manifest copy | `rule 2: built page /reference/config (content/reference/config.md) is not in urls.manifest; run npm run urls:update` |
| page renamed (`config.md` to `config-renamed.md`, built HTML renamed) | `rule 1: /reference/config is in urls.manifest but is neither a built page nor a redirect source ...` and `rule 2: built page /reference/config-renamed ...` |
| + redirect `/reference/config /reference/config-renamed` and the new manifest line | PASS |
| redirect to a missing page | `rule 3: redirects.txt line 1: target /reference/nope is not a built page (dangling redirect)` |
| `check-urls.mjs --base HEAD` on the real repo with the `/reference/config` line deleted | exit 1: `rule 2 ...` and `base: /reference/config was in urls.manifest at HEAD and has been removed; the manifest is append-only (D-09) ...` (file restored with `git checkout -- urls.manifest`) |
| `--base HEAD~1` (commit without the manifest) | notice, exit 0 |

## Verification results

- `npm test`: 191 tests, 191 pass, 0 fail (was 108 before this plan; 83 new in `urls.test.mjs` and `caddyfile.test.mjs`).
- `npm run build`: exit 0; `check-urls: 44 published URLs match urls.manifest`; agent surface 44 `.md` siblings; asset gate clean.
- Plan `<verify>` manifest gate: `manifest ok 44 urls = listPages`; `grep -c '^/troubleshooting/'` = 5, `'^/troubleshooting$'` = 1, `check-urls.mjs` in package.json = 3 lines.
- Container (Docker 29.6.2, `DOCS_PORT=18083`, `GOWORK=off`): `make docs-image docs-up docs-verify docs-down`.
  - committed state (empty `redirects.txt`): `verify-site: 105 checks, 0 failed` (final count).
  - with the two scratch entries: `verify-site: 111 checks, 0 failed` (3 new checks per entry), then reverted.
  - image build ran `caddy validate` on the generated config both times; container removed afterwards (`docker ps -a --filter name=gaia-docs` empty).

## Deviations from Plan

**1. [Rule 3 - File layout] Redirect parser placed in `scripts/lib/redirects.mjs`**
- The plan says `parseRedirects` is "shared by check-urls and gen-caddyfile" without naming a file. A lib module avoids `gen-caddyfile` and `verify-site` importing `check-urls.mjs`; `check-urls.mjs` re-exports it, so the plan's export contract holds. File not in `files_modified`.

**2. [Rule 2 - Hardening, environment notes] Stricter parser than the plan's minimum**
- Added: trailing slash rejected, `.md` target rejected, dot-leading segment, duplicate source, any control/non-ASCII/stray `\r`, directive re-check at render time.

**3. [Rule 2 - Environment notes] `verify-site.mjs` modified**
- The prompt required redirect checks in verify-site (raw, status and exact Location, never followed). Not in `files_modified`. No change to the existing 105 checks.

**4. [Process] TDD order.** Implementation and tests were written together, then committed as `test` then `feat`. The RED state was not run on its own; instead two mutation runs (above) show the tests fail when the guards are removed.

No auth gates. No package installs beyond `npm ci --ignore-scripts` from the lockfile. No Rule 4 items.

## Known Stubs

None. `redirects.txt` ships with no entries by design (no page has moved); the redirect path is proven by unit tests and by the container probe above.

## Threat Flags

None new: redirects are static and validated; the generated config still passes `caddy validate` in the image build.

## Commits

- a743e81 test(02-08): URL manifest, redirect parsing and Caddyfile rendering tests
- dca67df feat(02-08): lock the URL contract with a manifest, validated redirects and reserved prefixes

## Self-Check: PASSED
