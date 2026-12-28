---
phase: "05"
slug: "canonical-source-of-truth"
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-12-28"
---

# Phase 05 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution. Source: 05-RESEARCH.md § Validation Architecture.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | `node --test` (apps/docs), `go test`, Jest (libs/js), `cargo test` (libs/rust) |
| **Config file** | existing: `apps/docs/package.json`, `apps/gaia/go.mod`, `libs/js/jest.config.js`, `libs/rust/Cargo.toml` |
| **Quick run command** | `npm exec nx test docs` and `cd apps/gaia && go test ./internal/docgen/... ./daemon/... ./cmd/...` |
| **Full suite command** | `make test && npm exec nx check-drift docs && npm exec nx test docs && make docs-up && make docs-verify`, plus `node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080` once it exists |
| **Estimated runtime** | not measured |

---

## Sampling Rate

- **After every task commit:** quick run command
- **After every plan wave:** full suite command
- **Before `/gsd-verify-work`:** full suite must be green
- **Max feedback latency:** not measured; set it from the first quick run

---

## Per-Requirement Verification Map

The planner adds one row per task in the table below this one.

| Requirement | Behaviour | Test Type | Automated Command | File Exists |
|-------------|-----------|-----------|-------------------|-------------|
| DOCS-05 | Every defined error has a row and every row a source | unit | `go test ./internal/errorcatalog/... ./internal/docgen/...` | ❌ W0 |
| DOCS-05, DOCS-06 | Pasted messages match the right id | unit | `npm --prefix apps/docs test` (`error-match.test.mjs`) | ❌ W0 |
| DOCS-06 | Search box returns the right entry first; no request to another host | e2e | `node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080` | ❌ W0 |
| DOCS-06 | CSP is exactly the expected list | integration | `make docs-verify` | ✅ edit the expected value |
| DOCS-07 | Archive complete, ledger has 100 lines | local script, manual approval | runs before the approval checkpoint | ❌ W0 |
| DOCS-07 | Nothing tracked outside `.planning/` names a journal file | unit | `npm --prefix apps/docs test` | ❌ W0 |
| DOCS-08, DOCS-09 | READMEs short, no usage code, every link in the manifest | unit | `npm --prefix apps/docs test` | ❌ W0 |
| DOCS-09 | API pages match the libraries | unit | each library's tests plus the drift check | ❌ W0 |
| AGENT-07 | Version present; bump rules enforced | unit, CI | `node apps/docs/scripts/check-skill-versions.mjs --base origin/main` | ❌ W0 |
| D-21 | Doctor bundle checks | unit | `go test ./daemon/... ./cmd/...` | ✅ extend |
| D-26 | New transport, real handshake | integration | `cargo test --locked` plus a `--local-libs` guide run | partly |

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

"Wave 0" means the test is written with, or before, the task it checks.

- [ ] `apps/docs/test/error-match.test.mjs` and paste fixtures captured from real runs — DOCS-05, DOCS-06
- [ ] `apps/docs/scripts/verify-search.mjs` — DOCS-06
- [ ] `apps/docs/scripts/check-skill-versions.mjs` and its test — AGENT-07
- [ ] `apps/gaia/internal/errorcatalog` tests — DOCS-05
- [ ] README-pointer test — DOCS-08, DOCS-09
- [ ] CI steps for `libs/js` tests and `cargo test --locked` in `libs/rust` — DOCS-09, D-26

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Journal ledger approved before deletion | DOCS-07 (D-09) | The user decides | Review the ledger, then approve |
| Archive folder chosen | DOCS-07 (D-06) | The user names it | Name a folder outside the repo |
| Docs host live before the README cutover | DOCS-08, DOCS-09 (D-01) | User's own infrastructure | Open the host in a browser; it serves the site |
| Search in Firefox and Safari | DOCS-06 | Only Chrome was tested in research | Paste an error message; the right entry comes first |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency measured and recorded
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
