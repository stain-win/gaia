---
phase: 02-docs-site-drift-proof-reference
verified: 2026-12-17T00:00:00Z
status: human_needed
score: 5/5 must-haves verified
covered_files: [".github/workflows/ci.yml",".planning/phases/02-docs-site-drift-proof-reference/02-01-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-01-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-02-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-02-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-03-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-03-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-04-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-04-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-05-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-05-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-06-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-06-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-07-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-07-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-08-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-08-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-09-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-09-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-10-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-10-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-11-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-11-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-12-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-12-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-13-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-13-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-14-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-14-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-15-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-15-SUMMARY.md",".planning/phases/02-docs-site-drift-proof-reference/02-16-PLAN.md",".planning/phases/02-docs-site-drift-proof-reference/02-16-SUMMARY.md","Makefile","apps/docs/Caddyfile.tmpl","apps/docs/content/reference/config.md","apps/docs/package.json","apps/docs/redirects.txt","apps/docs/urls.manifest","apps/gaia/tools/gen-docs/main.go","scripts/check-docs-drift.sh"]
covered_digest: "v4:sha256:47e6ebabc42e545ebe5e31ff4ab21e568b760e9ad8b92b1fa82f33b5c06e50b1"
behavior_unverified: 0
overrides_applied: 0
human_verification:
  - test: "Push the branch (or open a PR) and watch the new `Docs drift` and `Docs site` jobs in .github/workflows/ci.yml run on GitHub Actions"
    expected: "Both jobs go green on the clean tree. On a throwaway PR that changes a Cobra Short string without regenerating, `Docs drift` fails with the 'Generated docs are stale' annotation. `Docs site` runs `npm run urls:check-base -- origin/<base>` on the PR."
    why_human: "The jobs have never run on GitHub. The same commands pass locally, but runner-only differences (Go 1.25 toolchain, fetch-depth 0, `actions/setup-node@v6`, npm cache) cannot be exercised from here. Exact steps are in 02-09-SUMMARY.md."
  - test: "Open the built site (make docs-up, then http://127.0.0.1:8080) in a browser at 320px and 1280px widths"
    expected: "Layout, navigation, tables, code blocks and the search/sidebar match 02-UI-SPEC.md at both widths with no horizontal scroll at 320px"
    why_human: "Visual and responsive appearance is not checkable by HTTP fetch or grep. Exact steps are in 02-09-SUMMARY.md."
  - test: "Decide the docs host for releases and set the `DOCS_HOST` repository variable"
    expected: "A bare https origin (for example https://docs.example.test) is set as a GitHub repository variable. A tagged release then passes the 'Require a valid docs host' step in .github/workflows/release.yml. The same origin replaces the built-in default https://docs.gaia.dev in llms.txt and in `gaia doctor` remediation URLs."
    why_human: "The orchestrator chose `release-env-only` provisionally, not the user. release.yml now fails a tag build when `DOCS_HOST` is unset, so this is a release-blocking decision for the user."
---

# Phase 2: Docs Site & Drift-Proof Reference Verification Report

**Phase Goal:** A human or an agent can fetch accurate CLI, gRPC, and config reference for Gaia from a self-hosted site, and CI blocks any change that makes that reference untrue
**Verified:** 2026-12-17
**Status:** human_needed
**Re-verification:** No, initial verification

All five roadmap success criteria hold in the codebase, and I confirmed that by running things, not by reading summaries. The status is `human_needed` only because three items cannot be checked from here. See Human Verification Required.

Note: ROADMAP marks this phase `Mode: mvp`, but the goal text is not in `As a ..., I want to ..., so that ...` form (`user-story.validate` returns `false`). I used standard goal-backward verification, as the orchestrator asked. If you want MVP-mode verification, the goal needs to be rewritten as a user story first.

## Goal Achievement

### Observable Truths (ROADMAP success criteria)

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | The docs site builds as a static export and serves from a locked URL/slug scheme, with redirects so a captured URL still resolves after a page moves | VERIFIED | `npm run build` exits 0 (47 static pages). `check-urls: 45 published URLs match urls.manifest`. Container built and served by `make docs-up`. I rendered a Caddyfile with `/old/cli-page /reference/cli/secrets-import` through the real `renderCaddyfile`, ran it in a second container, and both `/old/cli-page` and `/old/cli-page.md` redirected permanently and landed on 200 at the new page and its `.md` twin. The trailing-slash 301 passes in `docs-verify`. `redirects.txt` currently holds no live entries, only the example. That is expected, since no page has moved yet. |
| 2 | CLI, gRPC and config reference pages are readable and every flag, RPC and config key traces to `apps/gaia/cmd/`, `proto/*.proto` or `config/config.go`, none hand-typed | VERIFIED | Only `index.mdx`, two `_meta.js` files, `reference/index.md` and `data/since.yaml` are hand-authored. The rest of `apps/docs/content` and `generated/site.json` come from `apps/gaia/tools/gen-docs`. I walked the real binary (`bin/gaia <cmd> --help`, 30 commands, 79 flags) and compared with the generated CLI pages: 33 CLI pages exist, and every flag appears on its page except cobra's auto `--help` and the root `-v/--version` (see Info). `secrets-import` page matches the binary text exactly. Every `rpc` in `proto/gaia.proto` has a `###` heading in `gaia-admin.md` (`GetSecret` is the GaiaClient RPC and is in `gaia-client.md`). Every `yaml:` key and `env:` tag in `config.go` is on `config.md`. Every `Getenv("GAIA_...")` in `apps/gaia` (9 variables) is documented in `apps/docs/content`. |
| 3 | Removing a Cobra flag, a proto RPC or a config field and committing without regenerating fails CI with a drift error | VERIFIED (locally; CI run is human item 1) | `make docs-check-drift` exits 0 on a clean tree (and nothing is left dirty). In a scratch `git worktree` (removed afterwards): (a) appending text to a `Short` string exits non-zero with `::error file=apps/docs/content/reference/cli/secrets-import.md::stale generated file (modified)`; (b) deleting `rpc DeleteSecret` from `proto/gaia.proto` fails naming `reference/grpc/gaia-admin.md`; (c) editing a `doc:` tag in `config.go` fails naming `reference/config.md`; (d) removing a flag, or removing a config field, makes the generator itself fail (`Long mentions --overwrite, which no command defines`; compile error `unknown field MaxAgeDays`), which also fails the gate with `docs generation failed`. Exit status is 2 under `make` for every case (make maps the script's exit 1 to 2). The `docs-drift` CI job runs `make docs-check-drift` (ci.yml:135-156). |
| 4 | Fetching any docs page as an agent returns clean flat markdown, and `llms.txt` at the docs root lists the current page set and is regenerated on every build | VERIFIED | Against the running container: `/reference/cli/secrets-import.md` is `200 text/markdown`. `Accept: text/markdown` on `/reference/cli/secrets-import` and on `/` returns `200 text/markdown` with a `> Canonical:` header and no HTML. 45 `.md` siblings are generated by `build-agent-surface.mjs`, which is part of `npm run build`. `llms.txt` is `200 text/plain`, 6091 bytes, and `llms-full.txt` is `200 text/plain`, 99504 bytes. `docs-verify`: `llms.txt link paths equal the live urls.manifest pages`. |
| 5 | Following `llms.txt` to a linked page yields a 200 with non-empty content and no unclosed code fences | VERIFIED | My own probe fetched all 46 links in `llms.txt`: 0 non-200 or empty, 0 with an odd number of fence lines, 0 containing HTML. `docs-verify` reports `200 checks, 0 failed`. |

**Score:** 5/5 truths verified, 0 present but behavior-unverified.

### Folded fixes (plan 02-02, behavior-dependent)

| Truth | Status | Evidence |
|-------|--------|----------|
| `register --json` stdout is one JSON document | VERIFIED | `go test ./e2e -run TestUAT04to07_UnattendedChain` passes, including the gating subtest "UAT05 register --json stdout is a single JSON document". The KNOWN DEFECT skip is gone. |
| SIGINT/SIGTERM take the graceful path, no listener after an interrupted start, key wiped | VERIFIED | `go test ./daemon -run 'Shutdown\|Interrupted\|RequestStop'` passes (`TestStartInterrupted_BindsNothingAndWipesKey`, `TestRequestStop_Idempotent`, `TestGracefulStop_WipesKey`). `cmd/signals_test.go` covers first signal, second signal, grace elapsed. |

### Required Artifacts

| Artifact | Status | Details |
|----------|--------|---------|
| `apps/gaia/tools/gen-docs/main.go` and `make docs-generate` | VERIFIED | Runs, deterministic: regeneration leaves `git status` clean |
| `scripts/check-docs-drift.sh` and `make docs-check-drift` | VERIFIED | Mutation-tested above |
| `apps/docs/content/reference/{cli,grpc,config}` and `troubleshooting` | VERIFIED | 47 tracked content files, all non-stub |
| `apps/docs/scripts/*` (content, URL, assets, agent surface, Caddyfile gates) | VERIFIED | All run inside `npm run build`; `npm test` is 213 pass, 0 fail |
| `apps/docs/urls.manifest`, `redirects.txt`, `Caddyfile.tmpl` | VERIFIED | Redirect path proven live (see truth 1) |
| `deploy/docker/Dockerfile.docs`, `docker-compose.docs.yml` | VERIFIED | `make docs-up` built, passed its health check on 127.0.0.1:8080, `make docs-down` removed it; no `gaia-docs` container left running |
| `.github/workflows/ci.yml` jobs `docs-drift`, `docs-site` | PRESENT, NOT RUN ON GITHUB | Content reviewed and matches the local commands; both have `timeout-minutes` |
| `.github/workflows/release.yml` DOCS_HOST gate | PRESENT | Rejects unset or non-bare-https values before GoReleaser |

### Key Link Verification

| From | To | Status | Details |
|------|----|--------|---------|
| Cobra tree / protos / `config.go` | `apps/docs/content/reference/*` | WIRED | Generator output equals committed files; drift gate proves the link |
| `urls.manifest` / `redirects.txt` | `build/Caddyfile` and `llms.txt` | WIRED | `check-urls` and `docs-verify` both assert equality with the manifest |
| `content/**/*.md` | `*.md` siblings, `llms.txt`, `llms-full.txt` | WIRED | `build-agent-surface.mjs` in `npm run build`; served by the container |
| CI jobs | `make docs-check-drift`, `npm test`, `npm run build`, `urls:check-base` | WIRED (not run on GitHub) | See human item 1 |

### Data-Flow Trace (Level 4)

| Artifact | Data | Source | Real data | Status |
|----------|------|--------|-----------|--------|
| CLI pages | flags, usage, long help | Cobra tree built in-process by the generator | Yes: matches `bin/gaia --help` | FLOWING |
| gRPC pages | RPCs, messages, comments | `protocompile` over `proto/*.proto` | Yes: all RPCs present | FLOWING |
| Config page | keys, env vars, defaults | struct tags in `config.go` plus `Getenv` set | Yes: all keys and 9 env vars present | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Binary builds | `make build` | exit 0 | PASS |
| Go suite | `make test` | exit 0 | PASS |
| Docs tests | `npm test` in `apps/docs` | 213 pass, 0 fail | PASS |
| Static build with all gates | `npm run build` in `apps/docs` | exit 0 | PASS |
| Container HTTP check | `make docs-up`, `make docs-verify` | `200 checks, 0 failed` | PASS |
| Drift gate, clean tree | `make docs-check-drift` | exit 0 | PASS |
| Drift gate, mutated | scratch worktree, 6 mutations | all exit non-zero, files named | PASS |

### Probe Execution

SKIPPED: no `scripts/*/tests/probe-*.sh` exist and no plan declares one.

### Requirements Coverage

All eight IDs in the phase are claimed by at least one plan's `requirements:` frontmatter and are marked Complete in REQUIREMENTS.md. No orphans: REQUIREMENTS.md maps no other ID to Phase 2.

| Requirement | Source plans | Status | Evidence |
|-------------|--------------|--------|----------|
| DOCS-01 | 02-01, 02-06, 02-08, 02-09, 02-10, 02-11, 02-13, 02-15 | SATISFIED | Next/Nextra static export builds and is served from a container; URL scheme locked by `urls.manifest` and `check-urls` |
| REF-01 | 02-01, 02-02, 02-03, 02-16 | SATISFIED | CLI pages match the binary |
| REF-02 | 02-04, 02-12 | SATISFIED | gRPC pages cover every RPC in both protos |
| REF-03 | 02-05, 02-14 | SATISFIED | `config.md` has YAML keys, env vars, per-OS defaults, precedence section |
| REF-04 | 02-04, 02-05, 02-09, 02-14, 02-16 | SATISFIED locally; CI run is a human item | Mutation tests above |
| AGENT-01 | 02-07, 02-10, 02-11, 02-15 | SATISFIED | `.md` twin and `Accept: text/markdown` negotiation |
| AGENT-02 | 02-07, 02-09, 02-10, 02-11, 02-13, 02-15 | SATISFIED | `llms.txt` and `llms-full.txt` generated in build |
| AGENT-03 | 02-06, 02-08, 02-09, 02-13 | SATISFIED | Manifest, redirects and live redirect test |

### Anti-Patterns Found

No unreferenced `TBD`, `FIXME` or `XXX` markers were found as blockers. Reviewed open items from `02-REVIEW-DISPOSITION.md` (13 findings, 9 open) are none of them goal-blocking:

| Item | Severity | Impact |
|------|----------|--------|
| WR-04 5 s forced exit after a signal versus the 30 s graceful stop (phase-introduced, open) | Warning | Daemon behaviour decision for the user; the shutdown tests pass |
| CR-01 `make clean` deletes tracked `libs/js` and `libs/rust` source (pre-existing, open) | Critical in the review, not in this phase's scope | Does not affect the docs goal. User decision needed; recommend fixing before anyone runs `make clean` |
| WR-06 audit initialisation fails open (pre-existing, open) | Warning | Out of scope for this phase |
| IN-01, IN-02, IN-03, IN-04 (no CSP headers), IN-05, IN-06 (open) | Info | Hardening and consistency, not correctness |
| Root `-v/--version` flag is not on the generated root CLI page | Info | Cobra adds it at execution time. The page lists `--config` only. Not a correctness error but a small omission in the CLI reference |
| `llms.txt` and `.md` headers carry the built-in `https://docs.gaia.dev` host and `dev (commit unknown)` in a local build | Info | Resolved by setting `DOCS_HOST` and the version args at release (human item 3) |

### Human Verification Required

1. **GitHub Actions run of the new jobs.** Push and watch `Docs drift` and `Docs site`. Expected: green on a clean tree, red on a deliberately stale reference. Why human: never run on GitHub; see 02-09-SUMMARY.md.
2. **Browser visual check at 320px and 1280px.** Run `make docs-up`, open http://127.0.0.1:8080, check against 02-UI-SPEC.md, then `make docs-down`. Why human: visual layout and responsiveness.
3. **Docs host decision.** The orchestrator picked `release-env-only` provisionally. Confirm it and set the `DOCS_HOST` repository variable, or the next tagged release fails at "Require a valid docs host".

### Gaps Summary

No gaps. Every roadmap success criterion is met and was exercised against running artifacts. The remaining work is the three human items above, plus a user decision on the open review findings (CR-01 and WR-04 are the ones most worth looking at).

---

_Verified: 2026-12-17_
_Verifier: Claude (gsd-verifier)_
