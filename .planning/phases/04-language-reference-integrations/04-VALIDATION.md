---
phase: "4"
slug: "language-reference-integrations"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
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
| **Estimated runtime** | Not measured; record it once the Wave 0 specs exist |

---

## Sampling Rate

- **After every task commit:** the quick run; for example code also a `docker build` of that folder; for Go changes `go test` on the touched package
- **After every plan wave:** the affected integration spec, both client runs
- **Before `/gsd-verify-work`:** full suite green, then the by-hand run below
- **Max feedback latency:** not measured; set from the first Wave 0 run

---

## Per-Requirement Verification Map

Task IDs are assigned by the plans; each plan's `<verify>` blocks are the per-task source.

| Requirement | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|-------------|-----------------|-----------|-------------------|-------------|--------|
| INTEG-03, INTEG-04, INTEG-05 | cold build, fetch over mTLS, expected secret length asserted, empty value rejected | integration | runner `integration-<lang>`, with and without `--local-libs` | ❌ W0 | ⬜ pending |
| INTEG-05 | secret absent from everything the browser receives; deliberate leak is caught | integration | leak scan, both directions | ❌ W0 | ⬜ pending |
| INTEG-06 | locked, missing certificate, unreadable key, and recovery | integration | failure blocks in the same specs and the hero spec | ❌ W0 (hero spec exists, blocks do not) | ⬜ pending |
| INTEG-06 (D-25) | hero app cannot read another client's key | integration | hero spec | ❌ W0 | ⬜ pending |
| INTEG-06 (D-26) | revoke needs confirmation; revoked client is denied | unit + integration | `cd apps/gaia && go test ./cmd/... ./daemon/...` | ❌ W0 (daemon revocation tests exist, command tests do not) | ⬜ pending |
| INTEG-07 | client swap proven to take effect; generated-code drift caught; waiver inverts only on the stated message and expires on a pin change; no path filter | unit + CI | `npm --prefix apps/docs test`; drift job | ❌ W0 | ⬜ pending |
| AGENT-05 | skills published and listed, commands run, code matches `examples/` | unit + integration | `skill.test.mjs`; `skill-<lang>` specs | ❌ W0 (partly) | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] Runner support for example placement and `--local-libs`, with tests in `apps/docs/test/`
- [ ] Client swap scripts with proofs and known-bad tests
- [ ] Leak scan plus a leaking fixture
- [ ] Skill-list generalisation and code-excerpt test
- [ ] Generated-code drift job (and the one-time `proto.rs` regeneration)
- [ ] Waiver check with tests: correct message, wrong message, unexpected success, stale version

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| The right skill loads and the app fetches its secret in one headless Claude Code run per language | AGENT-05 (D-23) | Costs tokens and needs an API key | After the last plan, start one run per language by hand and record the transcript result |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency measured and recorded
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
