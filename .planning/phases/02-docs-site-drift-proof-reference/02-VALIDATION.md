---
phase: "2"
slug: "docs-site-drift-proof-reference"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-12-15"
---

# Phase 2 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
> Seeded from `02-RESEARCH.md` § Validation Architecture. Task IDs are filled in once plans exist.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go `testing` (table-driven + golden files) for generators/config/daemon/cmd; Node built-in `node:test` for site scripts; `verify-site.mjs` HTTP acceptance script for the container |
| **Config file** | none for Go (existing); Node: `apps/docs/package.json` `"test": "node --test test/"` — Wave 0 installs |
| **Quick run command** | `cd apps/gaia && go test ./internal/docgen/... ./config/... ./daemon/... ./cmd/... -count=1` (Go tasks) · `cd apps/docs && npm test` (Node tasks) |
| **Full suite command** | `make test && make docs-generate && git status --porcelain -- apps/docs && cd apps/docs && npm ci --ignore-scripts && npm test && npm run build && node scripts/verify-site.mjs http://localhost:8080` (last step after `docker compose -f deploy/docker/docker-compose.docs.yml up -d`) |
| **Estimated runtime** | ~30 seconds quick; several minutes full (site build + container) |

---

## Sampling Rate

- **After every task commit:** Run the quick run command for the task's side (Go or Node)
- **After every plan wave:** Run `make test` plus `make docs-generate` and the porcelain check; for site waves also `npm run build`
- **Before `/gsd-verify-work`:** Full suite must be green, including the container verification
- **Max feedback latency:** 30 seconds

---

## Per-Task Verification Map

Task IDs are assigned by the planner; rows below are keyed by requirement until plans exist.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| TBD | TBD | TBD | DOCS-01 | — | N/A | build + script | `cd apps/docs && npm run build && node scripts/check-urls.mjs out` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | DOCS-01 | — | Pinned `next`/`nextra`/`zod` resolve from the committed lockfile | unit | `cd apps/docs && node --test test/pins.test.mjs` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | REF-01 | — | N/A | unit (golden) | `cd apps/gaia && go test ./internal/docgen -run 'TestCLI\|TestCLIFlagsRoundTrip\|TestSinceCoverage' -count=1` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | REF-01 | — | `unsafe`/`ephemeral`/`dev` carry the dev-only annotation | unit | `cd apps/gaia && go test ./cmd -run TestDevOnlyAnnotations` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | REF-02 | — | N/A | unit | `cd apps/gaia && go test ./internal/docgen -run 'TestGRPC\|TestGaiaClientParity'` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | REF-03 | — | Env overrides documented match the ones the code reads | unit | `cd apps/gaia && go test ./config -run 'TestSchema\|TestEnvTags\|TestEnvGuard\|TestDefaultPathsFor'` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | REF-03 | — | N/A | unit | `cd apps/gaia && go test ./internal/docgen -run 'TestDeterministic\|TestConfigFlagTags'` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | REF-04 | — | N/A | unit | `cd apps/gaia && go test ./internal/docgen -run TestDriftSensitivity` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | REF-04 | — | Gate fails on modified, deleted and untracked generated files | integration | `cd apps/docs && node --test test/drift-gate.test.mjs` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | AGENT-01 | — | Raw-HTML ban and component allowlist enforced at build | unit + build | `cd apps/docs && node --test test/flatten.test.mjs test/content-gate.test.mjs` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | AGENT-01 | — | N/A | container | `node scripts/verify-site.mjs http://localhost:8080` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | AGENT-02 | — | N/A | unit + container | `cd apps/docs && node --test test/llms.test.mjs test/fence.test.mjs` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | AGENT-03 | — | N/A | unit | `cd apps/docs && node --test test/urls.test.mjs` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | D-07 | — | N/A | unit | `cd apps/gaia && go test ./daemon -run TestCheckCatalog && go test ./internal/docgen -run TestTroubleshootingStubs` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | D-03 | — | N/A | unit | `cd apps/gaia && go test ./daemon -run TestDocsHostDefault` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | Folded fix | — | `register --json` stdout is one JSON document | e2e | `cd apps/gaia && go test ./e2e -run 'TestUAT04to07_UnattendedChain/UAT05'` | ✅ (un-skip) | ⬜ pending |
| TBD | TBD | TBD | Folded fix | — | SIGINT/SIGTERM take the graceful path | e2e | `cd apps/gaia && go test ./e2e -run TestUAT11` | ✅ (assertions change) | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `apps/gaia/internal/docgen/*_test.go` + `testdata/` golden files — CLI, gRPC, config, troubleshooting, determinism, drift sensitivity
- [ ] `apps/gaia/config/schema_test.go` — tags, AST env test, behavioural env test, repo-wide `GAIA_` guard, `DefaultPathsFor`
- [ ] `apps/gaia/daemon/doctor_catalog_test.go`, `apps/gaia/daemon/docs_host_test.go`
- [ ] `apps/gaia/cmd/docs_export_test.go` — root accessor, dev-only annotations
- [ ] `apps/docs/test/*.test.mjs` — pins, flatten, content gate, llms, fence, urls, drift gate; `"test": "node --test test/"`
- [ ] `apps/docs/scripts/verify-site.mjs` — container acceptance
- [ ] Framework install: `go get github.com/bufbuild/protocompile@v0.14.1` (behind a human-verify checkpoint); `npm install` in `apps/docs`
- [ ] CI jobs `docs-drift` and `docs-site` in `.github/workflows/ci.yml`

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| CI `docs-drift` job fails on a real PR | REF-04 | Needs a GitHub Actions run | On a branch, delete a Cobra flag without regenerating, push, confirm the job fails with a drift error naming the file and `make docs-generate` |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
