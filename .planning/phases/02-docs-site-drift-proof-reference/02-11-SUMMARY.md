---
phase: 02-docs-site-drift-proof-reference
plan: 11
subsystem: docs
tags: [caddy, docker, docker-compose, content-negotiation, llms-txt, verify-site, tracer]
status: complete

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 01 Cobra-tree generator and `make docs-generate`; Plan 10 Nextra static export, .md siblings, llms.txt, lib/pages.mjs (docsHost, listPages)"
provides:
  - "apps/docs/Caddyfile.tmpl and scripts/gen-caddyfile.mjs: build/Caddyfile generated as the last `npm run build` step"
  - "deploy/docker/Dockerfile.docs (+ Dockerfile.docs.dockerignore) and docker-compose.docs.yml: hardened, loopback-only Caddy container serving the export"
  - "apps/docs/scripts/verify-site.mjs and lib/fence.mjs: HTTP acceptance check (73 link/negotiation checks plus 6 redirect-safety checks, 79 total)"
  - "Make targets docs-site, docs-image, docs-up, docs-down, docs-verify and the README Run locally section"
affects: [02-03, 02-04, 02-05, 02-06, 02-07, 02-08, 02-14, 02-15]

actuals:
  tokens: 4500
  tasks: 2
  commits: 4
plan_head_before: f081f7c8acdf55da19ff3286a0fda51272d60de5
plan_head_after: 6699a8a9361a27a888b24452ee838a1aa03ce43b

tech-stack:
  added: []
  patterns:
    - "Caddyfile generated from a repo template with a marker line; Caddy `handle` blocks keyed on the Accept header only"
    - "Served-site acceptance check that follows every llms.txt link"
    - "Build-arg values passed through the environment, never pasted into recipe text"

key-files:
  created:
    - apps/docs/Caddyfile.tmpl
    - apps/docs/scripts/gen-caddyfile.mjs
    - apps/docs/scripts/lib/fence.mjs
    - apps/docs/scripts/verify-site.mjs
    - deploy/docker/Dockerfile.docs
    - deploy/docker/Dockerfile.docs.dockerignore
    - deploy/docker/docker-compose.docs.yml
  modified:
    - apps/docs/package.json
    - Makefile
    - apps/docs/README.md

key-decisions:
  - "Container runs unchanged under cap_drop ALL, no-new-privileges, read_only (tmpfs /tmp) and a non-root user; the upstream binary's file capability (cap_net_bind_service=p) did not need stripping"
  - "A Dockerfile-specific .dockerignore keeps host node_modules/out/build out of the repo-root build context"
  - "Trailing-slash redirect only matches plain segment characters; everything else falls through to the 404 page"

patterns-established:
  - "Raw-path HTTP checks via node:http request (no URL normalisation) for any redirect that echoes request input"

requirements-completed: [DOCS-01, AGENT-01, AGENT-02]

coverage:
  - id: D1
    description: "Container serves a CLI page as HTML, as `.md`, and as negotiated markdown (`Accept: text/markdown`, `Vary: Accept`, charset=utf-8)"
    requirement: "DOCS-01"
    verification:
      - kind: integration
        ref: "node apps/docs/scripts/verify-site.mjs http://127.0.0.1:8080 (verify-site: 79 checks, 0 failed)"
        status: pass
    human_judgment: false
  - id: D2
    description: "llms.txt lists every built page as an absolute docs-host .md link; every link returns 200, non-empty markdown, no unclosed fence"
    requirement: "AGENT-02"
    verification:
      - kind: integration
        ref: "node apps/docs/scripts/verify-site.mjs http://127.0.0.1:8080"
        status: pass
    human_judgment: false
  - id: D3
    description: "One chain make docs-generate / docs-site / docs-up / docs-verify / docs-down from the Cobra tree to a verified served site"
    requirement: "AGENT-01"
    verification:
      - kind: integration
        ref: "make docs-site && make docs-up && make docs-verify && make docs-down"
        status: pass
    human_judgment: false
  - id: D4
    description: "Container hardening: non-root, read-only rootfs, cap_drop ALL, no-new-privileges, admin API off, loopback-only port"
    verification:
      - kind: other
        ref: "docker inspect gaia-docs: ReadonlyRootfs true, CapDrop [ALL], SecurityOpt no-new-privileges, PortBindings 127.0.0.1:8080; docker exec id -> uid=100(docs)"
        status: pass
    human_judgment: false

duration: 70min
completed: 2026-12-16
---

# Phase 2 Plan 11: Caddy docs container and HTTP verification (tracer, segment 3) Summary

**Caddy 2.11 container serving the Nextra export as HTML, flat `.md` and `Accept: text/markdown`-negotiated markdown plus llms.txt, with `verify-site.mjs` checking 79 things over HTTP after a single `make` chain from the Cobra tree.**

## Performance

- **Duration:** about 70 min
- **Tasks:** 2 plan tasks, plus 2 deviation fixes (own commits)
- **Files:** 7 created, 3 modified

## Accomplishments

- Tracer path closed end to end: `make docs-generate` (no diff against the committed pages), `npm ci --ignore-scripts`, `npm run build` (check-content, `next build --webpack`, agent surface, generated Caddyfile), image build, `docker compose up --wait` (healthy), `verify-site.mjs` (0 failed), `down`.
- `Caddyfile.tmpl` is RESEARCH Pattern 2 with the `# {{REDIRECTS}}` marker; negotiation keys on `Accept` only (zero non-comment `user-agent` occurrences). `gen-caddyfile.mjs` replaces the marker line with nothing when `redirects.txt` is absent and fails loudly if `redirects.txt` exists, because parsing is Plan 08's job (a silent ignore would drop redirects).
- `verify-site.mjs`: llms.txt (200, text/plain, non-empty), every link starts with `docsHost()` and returns 200 / `text/markdown` / `charset=utf-8` / non-empty / no unclosed fence (34 pages), HTML for `Accept: text/html`, negotiated markdown with `Vary: Accept`, `/` negotiated markdown. Exit 0/1/2 as specified; also exits 1 with five failures against a dead port.
- Make targets and README "Run locally" section written; `make help` lists them.

## Task Commits

1. Task 1 (tracer): `c4689b7` feat(02-11): serve the docs export from Caddy and verify it over HTTP
2. Task 2: `5481ec6` feat(02-11): one-word Make targets and README for the docs container
3. Deviation fix: `f18dd72` fix(02-11): stop the trailing-slash redirect from emitting off-site Locations
4. Deviation fix: `6699a8a` fix(02-11): pass docs image version and commit through the environment

## Tracer gate

Task 1's `<verify>` is automated-only, so it was re-run end to end after the commit: `verify-site: 73 checks, 0 failed` (79 after the redirect fix). Tracer verified end-to-end, expansion unblocked.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing critical functionality] Open redirect in the trailing-slash rule**
- **Found during:** coordinator relay of an automated security review of `c4689b7`; reproduced here.
- **Issue:** `@trailing path_regexp ^(.+)/$` with `redir {re.trailing.1}` echoed request input as `Location`. Reproduced on the pinned Caddy 2.11.9 with raw requests: `/%5Cexample.com/` gave `Location: /\example.com` and `/%09/example.com/` gave `Location: /<TAB>/example.com`, both readable as another host by browsers. `//example.com/` and `///example.com/` were already collapsed by Caddy to `Location: /example.com` (Caddy merges slashes before matching; observed, not relied on).
- **Fix:** the matcher is now `^(/[A-Za-z0-9_-][A-Za-z0-9._~-]*(?:/[A-Za-z0-9._~-]+)*)/$`: one leading slash, first character not a dot, no empty segment, no backslash, no control character. Anything else falls through to the 404 page. Checked against real paths: `/reference/cli/certs-create-ca/` and `/troubleshooting/daemon.reachable/` still 301 to the slashless URL; `/` is still 200 (not redirected); `/.example.com/`, `/%5Cexample.com/`, `/%09/example.com/` now 404.
- **Checks added to `verify-site.mjs`:** one positive check (`/reference/cli/certs-create-ca/` -> 301 with Location `/reference/cli/certs-create-ca`) and five hostile paths (`//example.com/`, `///example.com/`, `/%5Cexample.com/`, `/%09/example.com/`, `/%0d%0a/example.com/`) asserting that any 3xx response has a `Location` of one leading slash followed by a character that is not `/`, `\` or a control character. **How sent:** raw `node:http` `request({ path })` with the path exactly as written, not `fetch`/`URL`, which rewrite `//host/`, `\` and dot segments before they reach the wire. Docker was available and the checks ran against the real container (79 checks, 0 failed).
- **Other redirects in the template:** there is no other `redir` today. The `# {{REDIRECTS}}` marker is empty until Plan 08, and `gen-caddyfile.mjs` refuses to run if `redirects.txt` exists. Plan 08's redirects will be static `redir <from> <to> 301` lines taken from the repo file, not built from request input; that plan should keep it that way (and must not interpolate `{path}`/`{uri}` into a `Location`). The `rewrite` directives are internal and emit no `Location`.
- **Files modified:** `apps/docs/Caddyfile.tmpl`, `apps/docs/scripts/verify-site.mjs`
- **Commit:** `f18dd72`

**2. [Rule 2 - Missing critical functionality] Shell injection through GIT_VERSION in `make docs-image`**
- **Found during:** coordinator relay of an automated security review of `5481ec6`.
- **Issue:** `--build-arg DOCS_VERSION=$(GIT_VERSION)` pasted the output of `git describe --tags` into a shell line; a tag name may contain `;`, `$(...)` or backticks.
- **Fix:** target-specific `docs-image: export DOCS_VERSION := $(GIT_VERSION)` and `export DOCS_COMMIT := $(GIT_COMMIT)`, with valueless `--build-arg DOCS_VERSION --build-arg DOCS_COMMIT` so Docker reads them from the environment. `make -n docs-image` prints no value. Verified with a hostile `GIT_VERSION='v1;touch <file>;$(touch <file>)'`: the real build succeeded and the file was not created. The other new targets (`docs-site`, `docs-up`, `docs-down`, `docs-verify`) interpolate no GIT values.
- **Files modified:** `Makefile`
- **Commit:** `6699a8a`
- **Pre-existing, for the orchestrator (not changed):** the `build` target's `LDFLAGS` (Makefile line ~24) and `cross-build` (line ~145) paste `$(GIT_VERSION)`/`$(GIT_COMMIT)` into the shell command the same way. Outside this plan.

**3. [Rule 3 - Blocking] Repo-root build context would copy host node_modules and build output**
- **Found during:** Task 1. The Dockerfile copies `apps/docs/` wholesale from a repo-root context with no `.dockerignore` present, which would overlay host-native `node_modules`, `.next`, `out` and `build` onto the clean `npm ci` result.
- **Fix:** added `deploy/docker/Dockerfile.docs.dockerignore` (BuildKit's per-Dockerfile ignore file): exclude everything, re-include `apps/docs`, exclude `**/node_modules`, `.next`, `out`, `build`. Not in the plan's `files_modified`; it affects only this image's context.
- **Commit:** `c4689b7`

### Plan notes (no deviation)

- The plan allowed for Caddy failing under read-only; it did not. `read_only: true` with `tmpfs: /tmp` works as specified, so no tmpfs widening was needed.
- The upstream `caddy:2.11-alpine` binary carries `cap_net_bind_service=p`; it starts fine as non-root under `cap_drop: [ALL]` and `no-new-privileges`, so no capability-stripping step was added (an initial `setcap -r` step was removed after testing).

**Total deviations:** 3 (2 security fixes requested by the coordinator and recorded under Rule 2, 1 blocking-issue addition). **Impact:** none on scope; the redirect fix adds 6 checks (73 -> 79).

## Verification run

All run for real; Docker was available.

- `make docs-generate` (with `GOWORK=off`; produces no diff), `npm --prefix apps/docs ci --ignore-scripts`, `npm --prefix apps/docs run build`, `test -f apps/docs/build/Caddyfile`, `docker compose ... up -d --build --wait` (Healthy), `verify-site.mjs` -> `verify-site: 79 checks, 0 failed`, `down`.
- Task 2 chain `make docs-site && make docs-up && make docs-verify && make docs-down`: `verify-site: 79 checks, 0 failed`; `make docs-image` builds.
- Acceptance greps: `gen-caddyfile.mjs` in package.json 1; `caddy:2.11-alpine` in Dockerfile.docs 1; `127.0.0.1:` in compose 2; non-comment `user-agent` in Caddyfile.tmpl 0; Makefile docs-(site|image|up|down|verify) targets 5; `make docs-up` in README 3; checks count 79 > 5.
- `npm --prefix apps/docs test`: 24 tests, all pass.
- 404 for an unknown path returns the export's 404 page with status 404; trailing-slash positive case 301; dead-port run exits 1; no argument exits 2.
- Not run: nothing skipped.

## Known Stubs

None.

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| threat_flag: redirect-from-request-input | apps/docs/Caddyfile.tmpl | The trailing-slash `redir` builds `Location` from the request path. Mitigated by the strict path character class and the raw-path checks in verify-site.mjs; any future `redir` must stay static or be constrained the same way. |

## Self-Check: PASSED

- Created files exist: Caddyfile.tmpl, gen-caddyfile.mjs, fence.mjs, verify-site.mjs, Dockerfile.docs, Dockerfile.docs.dockerignore, docker-compose.docs.yml (all verified present when committed).
- Commits `c4689b7`, `5481ec6`, `f18dd72`, `6699a8a` are ancestors of HEAD.
