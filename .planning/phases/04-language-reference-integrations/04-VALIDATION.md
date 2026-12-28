---
phase: "4"
slug: "language-reference-integrations"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: validated
nyquist_compliant: true
wave_0_complete: true
created: "2026-12-27"
---

# Phase 4 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
> Source: 04-RESEARCH.md § Validation Architecture, plus D-24..D-27 in 04-CONTEXT.md.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | `node:test` (apps/docs), guide runner (integrations), `go test` (apps/gaia) |
| **Config file** | `apps/docs/package.json` |
| **Quick run command** | `npm --prefix apps/docs test` |
| **Integration run** | `GOOS=linux GOARCH=<arch> make guide-binary && node apps/docs/scripts/run-guide.mjs integration-<lang> --binary bin/guide/gaia-linux-<arch>` |
| **Full suite command** | `make test && npm --prefix apps/docs test && npm --prefix apps/docs run build`, plus every integration spec with the published client and with `--local-libs` |
| **Estimated runtime** | Docs tests and Go tests: about a minute together. Each guide or skill spec: 15 to 107 s (Docker Desktop arm64, warm build cache) |

---

## Sampling Rate

- **After every task commit:** the quick run; for example code also a `docker build` of that folder; for Go changes `go test` on the touched package
- **After every plan wave:** the affected integration spec, both client runs
- **Before `/gsd-verify-work`:** full suite green, then the by-hand run below
- **Max feedback latency:** under 2 minutes for the slowest single spec (`integration-nextjs --local-libs`, 107 s, warm build cache)

---

## Per-Requirement Verification Map

Task IDs are assigned by the plans; each plan's `<verify>` blocks are the per-task source.

| Requirement | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|-------------|-----------------|-----------|-------------------|-------------|--------|
| INTEG-03, INTEG-04, INTEG-05 | cold build, fetch over mTLS, expected secret length asserted, empty value rejected | integration | runner `integration-<lang>`, with and without `--local-libs` | ✅ `apps/docs/data/guides/`, `examples/*` tests | ✅ green |
| INTEG-05 | secret absent from everything the browser receives; deliberate leak is caught | integration | leak scan, both directions | ✅ `scan-browser-leak.test.mjs`, spec `integration-nextjs-leak` | ✅ green |
| INTEG-06 | locked, missing certificate, unreadable key, and recovery | integration | failure blocks in the same specs and the hero spec | ✅ failure blocks in the integration specs and the hero spec | ✅ green |
| INTEG-06 (D-25) | hero app cannot read another client's key | integration | hero spec | ✅ `deployment-docker-compose`, `hero-stack.test.mjs` | ✅ green |
| INTEG-06 (D-26) | revoke needs confirmation; revoked client is denied | unit + integration | `cd apps/gaia && go test ./cmd/... ./daemon/...` | ✅ `cmd/clients_test.go`, `daemon/revocation_test.go`, `daemon/client_access_test.go`; the live spec `clients-revoke` runs only in CI | ✅ green (spec not run yet) |
| INTEG-07 | client swap proven to take effect; generated-code drift caught; waiver inverts only on the stated message and expires on a pin change; no path filter | unit + CI | `npm --prefix apps/docs test`; drift job | ✅ `client-swap`, `client-waiver`, `proto-drift`, `ci-workflow` tests | ✅ green (CI jobs not run yet) |
| AGENT-05 | skills published and listed, commands run, code matches `examples/` | unit + integration | `skill.test.mjs`; `skill-<lang>` specs | ✅ `skill.test.mjs`, `skill-excerpts.test.mjs`, `skill` and `skill-<lang>` specs | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [x] Runner support for example placement and `--local-libs`, with tests in `apps/docs/test/`
- [x] Client swap scripts with proofs and known-bad tests
- [x] Leak scan plus a leaking fixture
- [x] Skill-list generalisation and code-excerpt test
- [x] Generated-code drift job (and the one-time `proto.rs` regeneration)
- [x] Waiver check with tests: correct message, wrong message, unexpected success, stale version

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| The right skill loads and the app fetches its secret in one headless Claude Code run per language | AGENT-05 (D-23) | Costs tokens and needs an API key | After the last plan, start one run per language by hand and record the transcript result |
| The CI jobs added or changed in this phase pass on GitHub: `proto-drift`, `example-tests`, `docs-site`, and every guide job with both client builds | INTEG-07 | Nothing has been pushed, so they have never run there | Push, then read the first workflow run |
| A revoked client is refused by a running daemon, end to end (`clients-revoke` spec) | INTEG-06 (D-26) | The local settings block `gaia clients revoke`, so the spec has never run | Read its job in the first workflow run |

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references
- [x] No watch-mode flags
- [x] Feedback latency measured and recorded
- [x] `nyquist_compliant: true` set in frontmatter

**Approval:** pending

## Validation Audit 2026-12-28

| Metric | Count |
|---|---|
| Gaps found | 0 |
| Resolved | 0 |
| Escalated | 0 |
