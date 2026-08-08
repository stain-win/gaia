---
phase: 1
slug: unattended-onboarding-path
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: draft
nyquist_compliant: false
wave_0_complete: false
created: 2026-08-09
---

# Phase 1 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | go test (built-in, Go 1.25) |
| **Config file** | none — `apps/gaia/go.mod` module root; table-driven `*_test.go` alongside sources |
| **Quick run command** | `cd apps/gaia && go test ./cmd/... ./daemon/... ./config/...` |
| **Full suite command** | `make test` (`cd apps/gaia && go test ./...`) |
| **Estimated runtime** | ~{N} seconds — planner to fill from a measured baseline run |

---

## Sampling Rate

- **After every task commit:** Run the quick run command scoped to the touched package
- **After every plan wave:** Run `make test`
- **Before `/gsd-verify-work`:** Full suite must be green
- **Max feedback latency:** 120 seconds

---

## Per-Task Verification Map

> Populated by gsd-planner from the PLAN.md task IDs. One row per task; every ONBRD requirement
> must appear at least once.

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 01-01/T1 | 01-01 | 1 | ONBRD-02 | T-01-01, T-01-03, T-01-05 | Loose-mode passphrase file hard-fails; buffer wiped; no listener bound on unlock failure | unit (tracer) | `cd apps/gaia && go test ./daemon/... -run 'TestSelfUnlockFromPassphraseFile\|TestReadPassphraseFile_WipesBuffer' -v` | ❌ W0 — task creates `daemon/passphrase_test.go` | ⬜ pending |
| 01-01/T2 | 01-01 | 1 | ONBRD-02 | T-01-02 | Safe mode refuses inline `GAIA_PASSPHRASE`; unsafe mode keeps it | unit | `cd apps/gaia && go test ./cmd/... -run TestResolvePassphraseSource -v` | ❌ W0 — task creates `cmd/passphrase_test.go` | ⬜ pending |
| 01-02/T1 | 01-02 | 1 | ONBRD-01 | T-02-05 | CA cert travels over the authenticated RPC, not read from local disk | unit | `make protoc && cd apps/gaia && go test ./daemon/... -run TestEncodeCACertificatePEM -v` | ❌ W0 — task creates `daemon/register_ca_test.go` | ⬜ pending |
| 01-02/T2 | 01-02 | 1 | ONBRD-01 | T-02-01, T-02-02, T-02-03 | Real 0700/0644/0600 modes; atomic refuse-on-conflict; no `--admin` flag | unit | `cd apps/gaia && go test ./cmd/... -run 'TestWriteClientBundle\|TestRegisterResult_JSONKeys\|TestRegisterCmd_HasNoAdminFlag' -v` | ❌ W0 — task creates `cmd/clients_test.go` | ⬜ pending |
| 01-03/T1 | 01-03 | 2 | ONBRD-05 | T-03-05 | Env surface stays at seven variables; `Load` behavior unchanged | unit | `cd apps/gaia && go test ./config/... -v` | ❌ W0 — task creates `config/paths_test.go` | ⬜ pending |
| 01-03/T2 | 01-03 | 2 | ONBRD-05 | T-03-01 | Locations only, never contents; works pre-init | unit | `cd apps/gaia && go test ./cmd/... -run 'TestConfigPathsCmd_PreInit\|TestConfigPathsCmd_JSONMatchesHuman' -v` | ❌ W0 — task creates `cmd/config_paths_test.go` | ⬜ pending |
| 01-04/T1 | 01-04 | 2 | ONBRD-03, ONBRD-04 | — | `checkpoint:decision` — one-way check-id and JSON contract locked before any id is written | checkpoint | n/a (blocking human decision) | n/a | ⬜ pending |
| 01-04/T2 | 01-04 | 2 | ONBRD-03 | T-04-04, T-04-05 | No pass for an unrunnable check; deterministic order; no permission claim on Windows | unit | `cd apps/gaia && go test ./certs/... ./daemon/... -run 'TestInspectCertificate\|TestRunChecks\|TestCheckResults' -v` | ❌ W0 — task creates `certs/inspect_test.go`, `daemon/doctor_test.go` | ⬜ pending |
| 01-04/T3 | 01-04 | 2 | ONBRD-04 | T-04-01, T-04-02 | JSON only on stdout; exit 0 only when zero fails; remediations are constant strings | unit | `cd apps/gaia && go test ./cmd/... -run 'TestDoctorExitCode\|TestRenderDoctor' -v` | ❌ W0 — task creates `cmd/doctor_test.go` | ⬜ pending |
| 01-05/T1 | 01-05 | 3 | ONBRD-03 | T-05-05 | Unreachable daemon yields skipped-with-reason, never pass; real mTLS transport exercised | unit | `cd apps/gaia && go test ./daemon/... -run 'TestDaemonReachableCheck\|TestDatabaseUnlockedCheck\|TestRunChecks' -v` | ✅ extends `daemon/doctor_test.go` | ⬜ pending |
| 01-05/T2 | 01-05 | 3 | ONBRD-03 | T-05-01, T-05-02, T-05-04 | Probe attributable as diagnostic; no new RPC; interceptor unbypassed | unit | `cd apps/gaia && go test ./audit/... ./daemon/... ./cmd/... -run 'TestPolicyAccessCheck\|TestAuditEntry\|TestDoctorCmd_ClientFlagTargetsNamedClient' -v` | ❌ W0 — task creates `audit/entry_test.go` | ⬜ pending |
| 01-06/T1 | 01-06 | 4 | ONBRD-06 | T-06-03, T-06-04 | Signposting literals present on every entry point; flag sets provably unchanged | unit + manual | `cd apps/gaia && go test ./cmd/... -run 'TestEntryPointHelpSignposting\|TestEntryPointFlagsUnchanged' -v` | ❌ W0 — task creates `cmd/help_test.go` | ⬜ pending |
| 01-06/T2 | 01-06 | 4 | ONBRD-07 | T-06-01, T-06-02, T-06-06 | All four matrix rows asserted in both directions; no production code changed | unit | `cd apps/gaia && go test ./daemon/... -run 'TestUnsafeModeStartMatrix\|TestEphemeral_SkipsConsistencyCheck' -v` | ✅ extends `daemon/daemon_test.go` | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

---

## Wave 0 Requirements

- [ ] Test files for any new package created by this phase (e.g. `cmd/doctor_test.go`, `cmd/config_paths_test.go`)
- [ ] Consolidated table-driven safe/unsafe start matrix test (per D-30) replacing the two existing
      single-case tests `TestStart_SafeDB_RefusesUnsafeFlag` / `TestStart_UnsafeDB_RefusesSafeStart`
- [ ] Fixture helper for passphrase-file unlock (temp file + permission modes)

*Existing infrastructure (`go test`, `daemon/daemon_test.go` in-memory BoltDB harness) covers the rest.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Passphrase not recoverable from a running process | ONBRD-02 | Requires OS-level process/memory inspection outside `go test` | Start daemon with `GAIA_PASSPHRASE_FILE`; inspect `/proc/<pid>/environ` (Linux) or `ps eww <pid>` and confirm no passphrase; confirm argv is clean |
| `--help` gives one obvious answer for init vs setup vs start vs --unsafe vs ephemeral | ONBRD-07 | Readability judgement, not a string assertion | Read `gaia --help`, `gaia init --help`, `gaia setup --help`, `gaia daemon start --help` cold and confirm the decision is unambiguous |

*Windows owner-only permission semantics (golang/go#70524) are documented as a known limitation, not tested.*

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency < 120s
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
