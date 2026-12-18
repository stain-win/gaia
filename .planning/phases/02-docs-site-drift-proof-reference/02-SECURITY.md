---
phase: "02"
slug: "docs-site-drift-proof-reference"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-18"
---

# Phase 02 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.

Register authored at plan time (16 plans, 38 unique threat IDs). Verified by `gsd-security-auditor`
on 2026-12-18 against `main` at `acfa67d`. Evidence marked "read" was confirmed by reading the code
or running the named test; evidence marked "relayed" comes from a plan summary and was not re-run.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| Source → generated docs | Cobra help text, proto comments and config struct tags become committed markdown | Developer-authored strings; must not carry markup, machine paths or secret values |
| Content → static HTML | Markdown/MDX under `apps/docs/content` is compiled by Nextra | Author-controlled content; raw HTML, JSX and expressions are rejected at build |
| Reader → Caddy container | Anonymous HTTP requests to the docs site | Request path and `Accept` header; drive redirects and markdown negotiation |
| Build inputs → build config | `DOCS_HOST`, `redirects.txt`, `github.base_ref` reach ldflags, the Caddyfile and CI scripts | Operator- or PR-controlled strings; validated before use |
| Registries → build | npm, Go module proxy and Docker Hub supply dependencies and base images | Third-party code; pinned and installed without lifecycle scripts |
| Signal → daemon | SIGINT/SIGTERM during start or serve | Master key in memory must be wiped on every exit path |

---

## Threat Register

| Threat ID | Category | Component | Severity | Disposition | Mitigation | Status |
|-----------|----------|-----------|----------|-------------|------------|--------|
| T-02-01 | Tampering (XSS) | generated `.md` pages | high | mitigate | `EscapeInline`/`CodeSpan`/`FencedBlock` in `internal/docgen/docgen.go:236-306`, applied in `cli.go:174-236`; `TestEscapeInline`, `TestFencedBlock`, `TestGenerate_NoRawMarkup` (read) | closed |
| T-02-02 | Information disclosure | docgen output | medium | mitigate | No absolute-path calls in docgen; `TestGenerate_NoMachinePaths` (read) | closed |
| T-02-03 | Elevation of privilege | Caddy container | medium | mitigate | `admin off`, `auto_https off`; non-root `USER docs`; `cap_drop ALL`, `no-new-privileges`, `read_only`, `127.0.0.1` bind in `docker-compose.docs.yml` (read; container not run by auditor) | closed |
| T-02-04 | Tampering (cache) | Caddy negotiation | low | mitigate | `header Vary Accept` site-wide (`Caddyfile.tmpl:25`); asserted in `verify-site.mjs:166-171` on negotiated markdown only (read). `handle_errors` does not set `Vary`; the 404 body is identical for both `Accept` values | closed |
| T-02-05 | Known advisories | `next@16.1.7` | low | accept | See AR-01 | closed |
| T-02-06 | Information disclosure | master key on signal exit | medium | mitigate | `LockDB` on interrupted-start, listen-failure, serve-error and graceful paths (`daemon_lifecycle.go:163,172,214,229`); `TestStartInterrupted_BindsNothingAndWipesKey`, `TestGracefulStop_WipesKey` (read) | closed |
| T-02-07 | Denial of service | signal handler | medium | mitigate | 5 s grace then exit 128+signal (`cmd/signals.go:15,25-30`); `TestWatchShutdown_*`, `TestExitCodeForSignal` (read) | closed |
| T-02-08 | Exposure | listener after interrupted start | medium | mitigate | Stop check immediately before `net.Listen` (`daemon_lifecycle.go:155-169`); `shutdown_test.go:60` (read); e2e UAT 11 (relayed) | closed |
| T-02-09 | Information disclosure | `register --json` | low | mitigate | Result struct holds name and three paths only (`cmd/clients.go:46-51`); `TestRegisterResult_JSONKeys`, `TestRegisterProgress_WritesToStderrOnly` (read) | closed |
| T-02-10 | Spoofing (intent) | dev-only surfaces | medium | mitigate | Single `devOnlyMarker` renderer (`cli.go:368-411`); `TestDevOnlyAnnotations`, `TestDevOnlyMarkerRendered` (read) | closed |
| T-02-11 | Tampering | help text as markdown | medium | mitigate | `Long` in a computed-length fence; cells escaped; `TestCLIGolden` over a hostile tree (read) | closed |
| T-02-12 | Repudiation | false flag mentions | low | mitigate | `docmeta.FlagMentions` with no allow-list; `TestHelpTextFlagMentions`, `TestFlagMentions` (read) | closed |
| T-02-13 | Tampering | wire contract | high | mitigate | Diff since `482cec8`: zero non-comment changes in all four `.proto` files and in the generated Go; lib copies identical (read; protoc descriptors not re-compared) | closed |
| T-02-14 | Tampering (XSS) | proto comments | medium | mitigate | `blockText`/`cellText` escape all comment text (`grpc.go:337-357`); `TestGRPCEscaping` (read) | closed |
| T-02-15 | Information disclosure | proto comments | low | mitigate | Added comment lines contain placeholders and status strings only (read, by grep and judgement) | closed |
| T-02-16 | Information disclosure | sensitive config keys | medium | mitigate | `sensitive:"true"` tags (`config.go:86,92`); empty default/example cells; `TestConfigSensitive` (read) | closed |
| T-02-17 | Information disclosure | host paths | medium | mitigate | `TestDefaultPathsFor`, `TestConfigHostIndependence`, `TestConfigLiveHostIndependent` (read) | closed |
| T-02-18 | Misconfiguration | env/flag doc rot | low | mitigate | `config/env_guard_test.go`, `TestConfigFlagValidation`; run by `make test` in CI (read) | closed |
| T-02-19 | Spoofing | unowned docs host in released binaries | high | mitigate | `release.yml:51-67` fails a tag build when `vars.DOCS_HOST` is empty or not a bare https origin, before GoReleaser; `TestDocsHostDefault`, `TestDocsURLFor`, `TestDocsHostPatternMatchesBuildScripts` (read). The gate has never run on Actions. The host decision itself is deferred (02-UAT test 3) | closed |
| T-02-20 | Tampering | remediation templates | medium | mitigate | Templates rendered from `CheckCatalog` in fenced `sh` blocks; `TestRemediationTemplatePrefixes` (read) | closed |
| T-02-21 | Injection | ldflags host | low | mitigate | `override DOCS_HOST := $(value DOCS_HOST)`; `CHECK_DOCS_HOST`; same check in `release.yml:60-62`; `HOST_PATTERN` in `pages.mjs:14` (read; hostile `make` runs relayed) | closed |
| T-02-22 | Information disclosure | third-party assets | medium | mitigate | `check-assets.mjs` build step scans HTML and CSS; tests pass; CSP in `Caddyfile.tmpl` as runtime backstop (read). JS, SVG and JSON files are not scanned (review IN-01, open) | closed |
| T-02-23 | Tampering | MDX flattening | medium | mitigate | `flatten.mjs:36,78-83` throws on expressions and non-allowlisted JSX; re-parse test (read) | closed |
| T-02-24 | Supply chain | `package.json` and lockfile | medium | mitigate | `pins.test.mjs`; lockfile has next 16.1.7 and zod 4.1.13 (read) | closed |
| T-02-25 | Config injection | `redirects.txt` → Caddyfile | high | mitigate | Path pattern plus `//` and `..` checks (`redirects.mjs:13,19-28`); parser and render tests; `caddy validate` in `Dockerfile.docs:37` (read) | closed |
| T-02-26 | Open redirect | `redir` | medium | mitigate | Scheme and protocol-relative targets rejected; check-urls rule 3; hostile-path checks in `verify-site.mjs:206-247` (read). Covers the 02-11 threat flag `redirect-from-request-input` | closed |
| T-02-27 | Repudiation | page moves | low | mitigate | check-urls rules 1-4 and `--base` tests; base check on PRs (`ci.yml:193-198`) (read) | closed |
| T-02-28 | Script injection | `base_ref` | medium | mitigate | Only three `${{ }}` expressions in `ci.yml`, all under `env:`; scripts use quoted `"origin/$BASE_REF"` (read) | closed |
| T-02-29 | Elevation of privilege | CI token scope | medium | mitigate | Job-level `contents: read`, `persist-credentials: false`, no secrets, no `pull_request_target` (read) | closed |
| T-02-30 | Repudiation | drift-gate bypass | low | mitigate | `git status --porcelain --untracked-files=all -z` (`check-docs-drift.sh:59`); 13 temp-repo tests (read) | closed |
| T-02-31 | Tampering (XSS) | content → HTML | high | mitigate | `check-content.mjs:97-134` rejects raw HTML, non-allowlisted JSX, expressions and imports; first build step; 45 pages clean (read) | closed |
| T-02-32 | Information disclosure | `.md`, `llms.txt`, canonical links | medium | mitigate | Repo-relative paths (`pages.mjs:143`); single host resolver `docsHost()` (read) | closed |
| T-02-33 | Tampering | Docker Hub base images | low | accept | See AR-02 | closed |
| T-02-34 | Build-time code execution | `_meta.js` import | low | accept | See AR-03 | closed |
| T-02-35 | Repudiation | stale `llms.txt` | low | mitigate | `verify-site.mjs:262-307` checks every URL as HTML and `.md` and that the link set equals the manifest (read) | closed |
| T-02-36 | Information disclosure | copy-page menu | medium | mitigate | `copyPageButton={false}` (`layout.jsx:44`); site-chrome test (read) | closed |
| T-02-37 | Information disclosure | 404 issue link | low | accept | See AR-04 | closed |
| T-02-SC | Supply chain | package installs | high | mitigate | Exact pins, tracked lockfile, zod override; `npm ci --ignore-scripts` in CI, Dockerfile and Makefile; protocompile v0.14.1 pinned with both `go.sum` lines (read). Approval checkpoints for `next@16.1.7` and protocompile (relayed) | closed |

*Status: open · closed · open — below high threshold (non-blocking)*
*Severity: critical > high > medium > low — only open threats at or above workflow.security_block_on count toward threats_open*
*Disposition: mitigate (implementation required) · accept (documented risk) · transfer (third-party)*

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| AR-01 | T-02-05 | The known `next@16.1.7` advisories target server-runtime features; the site is a static export (`output: 'export'`, unoptimized images) served by Caddy. Recorded in `apps/docs/README.md`. | Plan-time threat model (02-10-PLAN) | 2026-12-18 |
| AR-02 | T-02-33 | Official `node:24-alpine` and `caddy:2.11-alpine` at pinned tags, with `caddy validate` at build. Digest pinning is left to whoever deploys the image. | Plan-time threat model (02-11-PLAN) | 2026-12-18 |
| AR-03 | T-02-34 | `_meta.js` files are reviewed repo files that Nextra already imports; only paths found on disk under `content/` are imported, never one from the environment or network. | Plan-time threat model (02-13-PLAN) | 2026-12-18 |
| AR-04 | T-02-37 | The 404 page's issue link is a user-clicked anchor to the project's own repository; it loads nothing. | Plan-time threat model (02-15-PLAN) | 2026-12-18 |

*Accepted risks do not resurface in future audit runs.*

---

## Not Covered By This Audit

- The auditor did not run `verify-site.mjs` against a live container; T-02-04, T-02-26, T-02-35 and the
  CSP checks were verified by reading. The CI "Docs site" job runs that script and was green on `298c65e`.
- The `release.yml` docs-host gate has never run on GitHub Actions, and the `DOCS_HOST` repository
  variable is not set. The gate checks the value's format, not who owns the host.
- Open review items that touch registered threats: WR-04 (5 s forced exit versus the 30 s graceful stop;
  T-02-07), IN-01 (asset gate does not scan JS, SVG or JSON; T-02-22), IN-05 (`Vary` on error responses; T-02-04).
- Outside the register: `deploy/docker/Dockerfile.{daemon,dev,client}` build gaia without `DOCS_HOST`, so
  those binaries print the default `https://docs.gaia.dev`. They are not published by the release workflow.
- The Go 1.26, `x/net`, `swag` and gRPC v1.83.2 bumps came after the plans; no registered threat covers them.

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-12-18 | 38 | 38 | 0 | gsd-security-auditor |

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed
- [x] `status: verified` set in frontmatter

**Approval:** verified 2026-12-18
