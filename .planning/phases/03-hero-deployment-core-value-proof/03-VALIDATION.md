---
phase: "03"
slug: "hero-deployment-core-value-proof"
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-12-18"
---

# Phase 03 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.
> Seeded from `03-RESEARCH.md` § Validation Architecture. Test and script names marked "TBD" there are fixed by the plans.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | Go `testing` (including the spawned-binary suite `apps/gaia/e2e`) for product fixes; Node `node:test` for docs scripts; extractor-driven CI jobs for guides; `verify-site.mjs` for the served site |
| **Config file** | none for Go; `apps/docs/package.json` (`"test": "node --test \"test/*.test.mjs\""`) |
| **Quick run command** | `cd apps/gaia && go test ./cmd/... ./daemon/... ./e2e/... -count=1` and `npm --prefix apps/docs test` |
| **Full suite command** | `make test && make docs-check-drift && npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs test && npm --prefix apps/docs run build && make docs-up && make docs-verify; make docs-down`, plus the new extractor jobs |
| **Estimated runtime** | ~30 seconds for the quick command on the touched side; the full suite and extractor jobs are not yet measured |

---

## Sampling Rate

- **After every task commit:** Run the quick command for the touched side (Go or Node)
- **After every plan wave:** Run `make test`, `make docs-check-drift`, `npm --prefix apps/docs test`, `npm --prefix apps/docs run build`; for guide waves also the matching extractor job locally via Docker
- **Before `/gsd-verify-work`:** Full suite green, all four extractor jobs green in CI, then the two agent runs (D-17)
- **Max feedback latency:** 30 seconds

---

## Per-Task Verification Map

Task IDs are assigned by the planner; rows below are keyed by requirement until plans exist.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| TBD | TBD | TBD | DOCS-02 | — | N/A | integration (extractor) | `node apps/docs/scripts/run-guide.mjs quickstart` (name TBD) | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | DOCS-02 | — | Only the download block is substituted in CI | unit | `node --test apps/docs/test/extract-commands.test.mjs` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | DOCS-03 | — | N/A | unit (Go) + content test | `go test ./daemon/... -run TestGetSecretNamespace` (name TBD) + node content test | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | DOCS-04 | — | N/A | integration (extractor + docker) | `run-guide.mjs deployment/docker-compose` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | DOCS-04 | — | N/A | integration (systemd container) | `run-guide.mjs deployment/systemd` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | DOCS-04 | — | N/A | integration | `ansible-playbook ...` job | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | DOCS-04 | TBD | No passphrase as an `environment:` value or inline unit string in any guide or asset | static | `node --test apps/docs/test/no-inline-passphrase.test.mjs` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | AGENT-04 | — | Every docs link is a manifest URL on the default host | unit + integration | `node --test apps/docs/test/skill.test.mjs`; extractor on SKILL.md | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | INTEG-01 | TBD | Non-interactive unlock via file; mounted certificates | integration | Compose extractor job | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | INTEG-01 | — | N/A | unit (Go) | `go test ./cmd -run TestHintsResolve` (name TBD) | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | INTEG-01 | TBD | Unit sets `GAIA_PASSPHRASE_FILE`, `TimeoutStopSec`, `RestartPreventExitStatus=3`; only real commands referenced | static | `go test ./e2e -run TestDeployAssets` or node test | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | INTEG-02 | — | Checker green on the golden solution, red on each negative control | harness self-test | `harness/core-value/selftest.sh` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | INTEG-02 | — | Run refused when the freeze digest mismatches | harness | `harness/core-value/run.sh` | ❌ W0 | ⬜ pending |
| TBD | TBD | TBD | URL contract | — | N/A | existing, extended | `npm --prefix apps/docs run build` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] `apps/docs/scripts/lib/extract-commands.mjs` + `run-guide.mjs` and `apps/docs/test/extract-commands.test.mjs`
- [ ] Spike: privileged systemd container on `ubuntu-latest` (A4) and the Ansible job against it
- [ ] Spike: each agent CLI authenticates under isolation and can read the local docs URL (A1, A2, A3)
- [ ] Go tests pinning `GetSecret` resolution and that CLI hint strings resolve in the Cobra tree
- [ ] `harness/core-value/` skeleton: fixture, golden solution, negative controls, `FREEZE`, selftest
- [ ] Static test for deploy assets (no `daemon start`, no inline passphrase, passphrase only via file)
- [ ] Release data file test (`release.yaml` vs pinned tags)

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Claude Code and Codex each pass the core-value run once after the last fix | INTEG-02 | Costs tokens and needs API keys (D-13); hand-triggered | Run `harness/core-value/run.sh claude` and `harness/core-value/run.sh codex`; commit the evidence |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 30s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
