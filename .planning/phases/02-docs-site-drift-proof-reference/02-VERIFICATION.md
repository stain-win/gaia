---
phase: 02-docs-site-drift-proof-reference
verified: 2026-12-18T14:30:00Z
status: passed
score: 5/5 must-haves verified
covered_files: [".github/workflows/ci.yml",".github/workflows/release.yml",".planning/phases/02-docs-site-drift-proof-reference/02-01-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-01-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-02-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-02-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-03-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-03-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-04-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-04-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-05-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-05-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-06-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-06-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-07-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-07-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-08-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-08-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-09-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-09-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-10-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-10-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-11-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-11-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-12-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-12-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-13-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-13-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-14-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-14-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-15-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-15-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-16-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-16-SUMMARY.md","Makefile","apps/docs/Caddyfile.tmpl","apps/docs/content/reference/config.md","apps/docs/package.json","apps/docs/redirects.txt","apps/docs/scripts/verify-site.mjs","apps/docs/urls.manifest","apps/gaia/tools/gen-docs/main.go","deploy/docker/Dockerfile.docs","deploy/docker/docker-compose.docs.yml","scripts/check-docs-drift.sh"]
covered_digest: "v4:sha256:5704a4b61a0d285058b54d61100424d52016943c2ef43415bf0a5cfbbc6bb0bb"
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: human_needed
  previous_score: 5/5
  gaps_closed: []
  gaps_remaining: []
  regressions: []
---

# Phase 2: Docs Site & Drift-Proof Reference Verification Report

**Phase Goal:** A human or an agent can fetch accurate CLI, gRPC, and config reference for Gaia from a self-hosted site, and CI blocks any change that makes that reference untrue
**Verified:** 2026-12-18
**Status:** passed
**Re-verification:** Yes. The previous report (2026-12-17, `human_needed`, 5/5) was stale: `.github/workflows/ci.yml` and `apps/docs/Caddyfile.tmpl` changed after it was written. Every must-have was re-checked against HEAD (`c2a2ca4`), not carried forward.

## What changed since the previous report

`git diff 7b58d37 HEAD` outside `.planning`:

- `ci.yml`: Go `1.25` to `1.26` in four jobs (the new `docs-drift` job included). `go.mod` is `go 1.26.0`, so CI and module agree.
- `Caddyfile.tmpl`: a `security_headers` snippet (same-site `Content-Security-Policy`, `X-Content-Type-Options: nosniff`) imported at site level and in `handle_errors`.
- `verify-site.mjs`: 35 added lines (the CSP checks that go with the header).
- `apps/gaia/certs/*`: private-key file mode fix. `release.yml`, Dockerfiles, `go.mod` / `go.sum`: Go and dependency bumps.

None of these touches the generator, the drift script, the manifest or the redirects. I re-ran the checks anyway, including the CSP-bearing Caddyfile, since a header change on the file server could have broken the markdown, redirect or 404 paths.

## Goal Achievement

### Observable Truths (ROADMAP success criteria)

| # | Truth | Status | Evidence (re-run at HEAD) |
|---|-------|--------|---------------------------|
| 1 | The docs site builds as a static export and serves from a locked URL/slug scheme, with redirects so a captured URL still resolves after a page moves | VERIFIED | `npm run build` exit 0; `check-urls: 45 published URLs match urls.manifest`. `make docs-up` built and went Healthy. `make docs-verify`: `verify-site: 206 checks, 0 failed`. Redirect proof with the new CSP Caddyfile: I rendered the template through `renderCaddyfile` with `/old/cli-page /reference/cli/secrets-import`, ran it in a second Caddy 2.11 container, and got `301 /old/cli-page -> /reference/cli/secrets-import` and `301 /old/cli-page.md -> /reference/cli/secrets-import.md`. Both landed on 200 (117689 and 1157 bytes). Both containers were removed afterwards. `redirects.txt` still holds only the example entry, because no page has moved. |
| 2 | CLI, gRPC and config reference pages are readable and every flag, RPC and config key traces to `apps/gaia/cmd/`, `proto/*.proto` or `config/config.go`, none hand-typed | VERIFIED | Rebuilt `bin/gaia`, then walked `--help` recursively: 30 commands, 82 flags (excluding cobra's `--help` and root `--version`); every flag appears in the 33 generated CLI pages, 0 missing. All 20 `rpc` entries in `proto/gaia.proto` have a heading in the gRPC pages; the 2 in `gaia-client.proto` are covered too. Every `yaml:` tag in `config.go` appears in `config.md`. All 9 `Getenv("GAIA_...")` variables in `apps/gaia` are documented under `apps/docs/content`. |
| 3 | Removing a Cobra flag, a proto RPC or a config field and committing without regenerating fails CI with a drift error | VERIFIED | `make docs-check-drift` exits 0 on the clean tree and leaves nothing dirty. Mutation in a scratch `git worktree` (removed afterwards): renaming `rpc DeleteSecret` in `proto/gaia.proto` makes the gate exit non-zero with `::error title=Generated docs are stale` and `::error file=apps/docs/content/reference/grpc/gaia-admin.md::stale generated file (modified)`. The `docs-drift` job in `ci.yml` (line 135, `timeout-minutes: 10`) runs this gate. Independent GitHub evidence: on `main` at `298c65e` the `Docs drift` and `Docs site` jobs concluded `success`; on the `throwaway/docs-drift-check` pull request `Docs drift` concluded `failure` while `Docs site` succeeded. |
| 4 | Fetching any docs page as an agent returns clean flat markdown, and `llms.txt` at the docs root lists the current page set and is regenerated on every build | VERIFIED | Against the running container: `GET /reference/cli/secrets-import.md` is `200 text/markdown; charset=utf-8`; `GET /reference/cli/secrets-import` with `Accept: text/markdown` is `200 text/markdown` (1157 bytes, same body as the `.md` twin); the same path without the header is `200 text/html`. `/llms.txt` is `200 text/plain` (6091 bytes). `llms-full.txt` is generated into `out/` by `build-agent-surface.mjs` (99602 bytes) inside `npm run build`. `docs-verify` asserts that `llms.txt` link paths equal the live `urls.manifest` pages. The CSP and `nosniff` headers are present on every one of these responses and on the 404 page. They did not break content negotiation or the 404 rewrite. |
| 5 | Following `llms.txt` to a linked page yields a 200 with non-empty content and no unclosed code fences | VERIFIED | My own probe read all 46 `llms.txt` links from `out/`: every `.md` target exists, is non-empty, has an even number of fence lines and no HTML. The one link without a `.md` twin is `llms-full.txt`, which is a plain text file that exists. `docs-verify` reports 206 checks, 0 failed. |

**Score:** 5/5 truths verified, 0 present but behavior-unverified.

### Folded fixes (plan 02-02, behavior-dependent)

| Truth | Status | Evidence |
|-------|--------|----------|
| `register --json` stdout is one JSON document | VERIFIED | `go test ./e2e -run TestUAT04to07_UnattendedChain` exit 0 at HEAD |
| SIGINT/SIGTERM take the graceful path, no listener after an interrupted start, key wiped | VERIFIED | `go test ./daemon -run 'Shutdown\|Interrupted\|RequestStop'` and `go test ./cmd -run Signal` both exit 0 at HEAD |

### Required Artifacts

| Artifact | Status | Details |
|----------|--------|---------|
| `apps/gaia/tools/gen-docs/main.go`, `make docs-generate` | VERIFIED | Deterministic: regeneration leaves `git status` clean for tracked files |
| `scripts/check-docs-drift.sh`, `make docs-check-drift` | VERIFIED | Clean pass and mutation fail re-run at HEAD |
| `apps/docs/content/reference/{cli,grpc,config}`, `troubleshooting` | VERIFIED | Non-stub, matches binary, protos and `config.go` (truth 2) |
| `apps/docs/scripts/*` | VERIFIED | `npm test`: 213 tests, 213 pass, 0 fail. All gates run inside `npm run build` |
| `apps/docs/urls.manifest`, `redirects.txt`, `Caddyfile.tmpl` | VERIFIED | Redirect path proven live with the CSP-bearing template; `caddy validate` runs in the Dockerfile and the image built |
| `deploy/docker/Dockerfile.docs`, `docker-compose.docs.yml` | VERIFIED | `make docs-up` Healthy on 127.0.0.1:8080; `make docs-down` run; no `gaia-docs` container left |
| `.github/workflows/ci.yml` jobs `docs-drift`, `docs-site` | VERIFIED | Now also observed running on GitHub, green on `main`, red on a deliberately stale branch |
| `.github/workflows/release.yml` `DOCS_HOST` gate | PRESENT | Rejects unset or non-bare-https values before GoReleaser; see Deferred follow-ups |

### Key Link Verification

| From | To | Status | Details |
|------|----|--------|---------|
| Cobra tree / protos / `config.go` | `apps/docs/content/reference/*` | WIRED | Generator output equals committed files; drift gate and mutation prove it |
| `urls.manifest` / `redirects.txt` | `build/Caddyfile` and `llms.txt` | WIRED | `check-urls` and `docs-verify` assert equality; live redirect proven |
| `content/**/*.md` | `*.md` siblings, `llms.txt`, `llms-full.txt` | WIRED | `build-agent-surface.mjs` is in `npm run build`; served by the container |
| CI jobs | `make docs-check-drift`, `npm test`, `npm run build`, `urls:check-base` | WIRED | Confirmed by GitHub run results |

### Data-Flow Trace (Level 4)

| Artifact | Data | Source | Real data | Status |
|----------|------|--------|-----------|--------|
| CLI pages | flags, usage, long help | Cobra tree built in-process by the generator | Yes: every flag of the rebuilt binary is on a page | FLOWING |
| gRPC pages | RPCs, messages, comments | `protocompile` over `proto/*.proto` | Yes: 22 of 22 RPCs present | FLOWING |
| Config page | keys, env vars, defaults | struct tags plus `Getenv` set | Yes: all yaml keys and 9 env vars | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Binary builds | `make build` | exit 0 | PASS |
| Go suite | `make test` (run by the orchestrator at HEAD) | exit 0, all packages ok | PASS |
| Docs tests | `npm test` in `apps/docs` | 213 pass, 0 fail | PASS |
| Static build with all gates | `npm run build` in `apps/docs` | exit 0 | PASS |
| Container HTTP check | `make docs-up`, `make docs-verify` | `206 checks, 0 failed` | PASS |
| Drift gate, clean tree | `make docs-check-drift` | exit 0 | PASS |
| Drift gate, mutated | scratch worktree, renamed RPC | exit non-zero, file named | PASS |
| CSP and nosniff on all response types | fetch of `/`, page, `.md`, `Accept: text/markdown`, `llms.txt`, 404 | present on all six | PASS |

### Probe Execution

SKIPPED: no `scripts/*/tests/probe-*.sh` exist and no plan declares one.

### Requirements Coverage

Requirement IDs claimed in PLAN `requirements:` frontmatter: DOCS-01, REF-01, REF-02, REF-03, REF-04, AGENT-01, AGENT-02, AGENT-03. These are exactly the eight IDs REQUIREMENTS.md maps to Phase 2 (traceability table lines 122-144). No orphans, none unaccounted for.

| Requirement | Source plans | Status | Evidence |
|-------------|--------------|--------|----------|
| DOCS-01 | 02-01, 02-06, 02-08, 02-09, 02-10, 02-11, 02-13, 02-15 | SATISFIED | Static export builds and serves from a container; URL scheme locked by `urls.manifest` and `check-urls` |
| REF-01 | 02-01, 02-02, 02-03, 02-16 | SATISFIED | All flags of the rebuilt binary are on the generated CLI pages |
| REF-02 | 02-04, 02-12 | SATISFIED | All RPCs in both protos are on the gRPC pages |
| REF-03 | 02-05, 02-14 | SATISFIED | `config.md` has every yaml key and env var, per-OS defaults and a precedence section |
| REF-04 | 02-04, 02-05, 02-09, 02-14, 02-16 | SATISFIED | Mutation gate locally; `Docs drift` red on the throwaway PR and green on `main` on GitHub |
| AGENT-01 | 02-07, 02-10, 02-11, 02-15 | SATISFIED | `.md` twin and `Accept: text/markdown` negotiation, still intact under the CSP header |
| AGENT-02 | 02-07, 02-09, 02-10, 02-11, 02-13, 02-15 | SATISFIED | `llms.txt` and `llms-full.txt` generated in the build and served |
| AGENT-03 | 02-06, 02-08, 02-09, 02-13 | SATISFIED | Manifest, redirects and live redirect test |

### Anti-Patterns Found

No `TBD`, `FIXME` or `XXX` markers in the changed docs, generator, drift script, Caddyfile, or `certs/disk*.go` files. `02-SECURITY.md` records `threats_open: 0`. Open items from `02-REVIEW-DISPOSITION.md` are not goal-blocking:

| Item | Severity | Impact |
|------|----------|--------|
| CR-01 `make clean` deletes tracked `libs/js` and `libs/rust` source (pre-existing) | Critical in the review, outside this phase's goal | User decision outstanding; fix before anyone runs `make clean` |
| WR-04 5 s forced exit after a signal versus the 30 s graceful stop | Warning | Daemon behaviour decision; the shutdown tests pass |
| WR-06 audit initialisation fails open (pre-existing) | Warning | Out of scope |
| IN-04 (no CSP headers) | Info | Now addressed by `df001f2`; the header is present on every response type |
| Root `-v/--version` flag is not on the generated root CLI page | Info | Cobra adds it at execution time; the page lists `--config` |
| `llms.txt` and `.md` headers carry the built-in `https://docs.gaia.dev` host in a local build | Info | Resolved when `DOCS_HOST` is set at release |

### Human Verification

The three items from the previous report were put to a human in `02-UAT.md` (status complete, left unedited). I did not re-execute the visual check; I weighed the recorded results against what I could corroborate.

| # | Item | UAT result | Corroboration |
|---|------|------------|---------------|
| 1 | `Docs drift` and `Docs site` CI jobs on GitHub | pass | `gh run` shows both green on `main` and `Docs drift` red on the throwaway drift PR |
| 2 | Browser check at 320px and 1280px | pass | Visual only; the site builds, serves and passes 206 HTTP checks. The human result stands |
| 3 | Docs host decision and `DOCS_HOST` variable | skipped, deferred | Not applicable: this is a decision, not a check |

No verification item remains open, so `human_verification` is empty.

### Deferred follow-ups (not verification items)

**Docs host for releases.** The user deferred setting the `DOCS_HOST` repository variable because no public URL exists yet. This does not affect any of the five goal truths: the goal is a self-hosted site and CI drift protection, and both hold. It does have one consequence: `release.yml` fails a tag build until `DOCS_HOST` is set to a bare https origin, and until then `llms.txt` and `gaia doctor` remediation URLs use the built-in default `https://docs.gaia.dev`. This is deliberate and fails closed. Set the variable before cutting the next release tag. I classed it as a deferred decision, not an open verification item. If you would rather block `passed` on it, change this report to `human_needed`.

### Gaps Summary

No gaps. All five roadmap success criteria hold at HEAD and were exercised against running artifacts, including after the CSP, Go 1.26 and dependency changes. The drift gate was shown red and green locally and on GitHub.

---

_Verified: 2026-12-18_
_Verifier: Claude (gsd-verifier)_
