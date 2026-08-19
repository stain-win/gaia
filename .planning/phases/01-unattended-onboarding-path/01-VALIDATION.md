---
phase: 1
slug: unattended-onboarding-path
# status lifecycle: draft (seeded by plan-phase) → validated (set by validate-phase §6)
# audit-milestone §5.5 distinguishes NOT-VALIDATED (draft) from PARTIAL (validated + nyquist_compliant: false) (#2117)
status: validated
nyquist_compliant: true
wave_0_complete: true
created: 2026-08-09
updated: 2026-08-19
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
| **Estimated runtime** | **50s** full suite cold (`go clean -testcache && go test ./...`), ~1s warm; quick run <1s. Measured 2026-08-19 — within the 120s feedback budget |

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
| 01-01/T1 | 01-01 | 1 | ONBRD-02 | T-01-01, T-01-03, T-01-05 | Loose-mode passphrase file hard-fails; buffer wiped; no listener bound on unlock failure | unit (tracer) | `cd apps/gaia && go test ./daemon/... -run 'TestSelfUnlockFromPassphraseFile\|TestReadPassphraseFile_WipesBuffer' -v` | ✅ `daemon/passphrase_test.go:139,214` | ✅ green |
| 01-01/T2 | 01-01 | 1 | ONBRD-02 | T-01-02 | Safe mode refuses inline `GAIA_PASSPHRASE`; unsafe mode keeps it | unit | `cd apps/gaia && go test ./cmd/... -run TestResolvePassphraseSource -v` | ✅ `cmd/passphrase_test.go:17` | ✅ green |
| 01-02/T1 | 01-02 | 1 | ONBRD-01 | T-02-05 | CA cert travels over the authenticated RPC, not read from local disk | unit | `make protoc && cd apps/gaia && go test ./daemon/... -run TestEncodeCACertificatePEM -v` | ✅ `daemon/register_ca_test.go:50` | ✅ green |
| 01-02/T2 | 01-02 | 1 | ONBRD-01 | T-02-01, T-02-02, T-02-03 | Real 0700/0644/0600 modes; atomic refuse-on-conflict; no `--admin` flag | unit | `cd apps/gaia && go test ./cmd/... -run 'TestWriteClientBundle\|TestRegisterResult_JSONKeys\|TestRegisterCmd_HasNoAdminFlag' -v` | ✅ `cmd/clients_test.go:14,184,216` | ✅ green |
| 01-03/T1 | 01-03 | 2 | ONBRD-05 | T-03-05 | Env surface stays at seven variables; `Load` behavior unchanged | unit | `cd apps/gaia && go test ./config/... -v` | ✅ `config/paths_test.go` | ✅ green |
| 01-03/T2 | 01-03 | 2 | ONBRD-05 | T-03-01 | Locations only, never contents; works pre-init | unit | `cd apps/gaia && go test ./cmd/... -run 'TestConfigPathsCmd_PreInit\|TestConfigPathsCmd_JSONMatchesHuman' -v` | ✅ `cmd/config_paths_test.go:30,60` | ✅ green |
| 01-04/T1 | 01-04 | 2 | ONBRD-03, ONBRD-04 | — | `checkpoint:decision` — one-way check-id and JSON contract locked before any id is written | checkpoint | n/a (blocking human decision) | n/a | ✅ resolved — check ids and JSON contract locked (D-21) |
| 01-04/T2 | 01-04 | 2 | ONBRD-03 | T-04-04, T-04-05 | No pass for an unrunnable check; deterministic order; no permission claim on Windows | unit | `cd apps/gaia && go test ./certs/... ./daemon/... -run 'TestInspectCertificate\|TestRunChecks\|TestCheckResults' -v` | ✅ `certs/inspect_test.go:14`, `daemon/doctor_test.go:34,90` | ✅ green |
| 01-04/T3 | 01-04 | 2 | ONBRD-04 | T-04-01, T-04-02 | JSON only on stdout; exit 0 only when zero fails; remediations are constant strings | unit | `cd apps/gaia && go test ./cmd/... -run 'TestDoctorExitCode\|TestRenderDoctor' -v` | ✅ `cmd/doctor_test.go:16,81` | ✅ green |
| 01-05/T1 | 01-05 | 3 | ONBRD-03 | T-05-05 | Unreachable daemon yields skipped-with-reason, never pass; real mTLS transport exercised | unit | `cd apps/gaia && go test ./daemon/... -run 'TestDaemonReachableCheck\|TestDatabaseUnlockedCheck\|TestRunChecks' -v` | ✅ `daemon/doctor_test.go:512,579` | ✅ green |
| 01-05/T2 | 01-05 | 3 | ONBRD-03 | T-05-01, T-05-02, T-05-04 | Probe attributable as diagnostic; no new RPC; interceptor unbypassed | unit | `cd apps/gaia && go test ./audit/... ./daemon/... ./cmd/... -run 'TestPolicyAccessCheck\|TestAuditEntry\|TestDoctorCmd_ClientFlagTargetsNamedClient' -v` | ✅ `audit/entry_test.go:110`, `daemon/doctor_test.go:724`, `cmd/doctor_test.go:203` | ✅ green |
| 01-06/T1 | 01-06 | 4 | ONBRD-06 | T-06-03, T-06-04 | Signposting literals present on every entry point; flag sets provably unchanged | unit + manual | `cd apps/gaia && go test ./cmd/... -run 'TestEntryPointHelpSignposting\|TestEntryPointFlagsUnchanged' -v` | ✅ `cmd/help_test.go:24,73` | ✅ green |
| 01-06/T2 | 01-06 | 4 | ONBRD-07 | T-06-01, T-06-02, T-06-06 | All four matrix rows asserted in both directions; no production code changed | unit | `cd apps/gaia && go test ./daemon/... -run 'TestUnsafeModeStartMatrix\|TestEphemeral_SkipsConsistencyCheck' -v` | ✅ `daemon/daemon_test.go:424,639` | ✅ green |
| 01-07/T1 | 01-07 | 5 | ONBRD-03, ONBRD-04 | T-04-02 | Hostile `certs_directory` cannot inject into a remediation command; ordinary paths byte-identical | unit (tracer) | `cd apps/gaia && go test ./daemon/... -run TestRemediationCommand_HostileCertsDirectory -v` | ✅ `daemon/doctor_test.go` | ✅ green |
| 01-07/T2 | 01-07 | 5 | ONBRD-03 | T-04-01 | `cert.permissions` verdict from `os.Stat` alone — the key file is never opened for reading | unit (behavioral, FIFO) | `cd apps/gaia && go test ./daemon/... ./certs/... -run 'TestCheckCertPermissions_DoesNotReadKeyFile\|TestInspectFileMetadata' -v` | ✅ `daemon/doctor_noread_unix_test.go`, `certs/inspect_test.go` | ✅ green |
| 01-07/T3 | 01-07 | 5 | ONBRD-03, ONBRD-04 | T-04-02, T-07-03 | Identities validated at the CLI boundary; every remaining path quoted; no test weakened | unit | `cd apps/gaia && go test ./daemon/... ./cmd/... -run 'TestRemediationCommand_NoInjection\|TestPolicyAccess_HostileCommonName\|TestDoctorCmd_ClientFlagRejectsInvalidName\|TestRunChecks_BareMachine' -v` | ✅ `daemon/doctor_test.go`, `cmd/doctor_test.go` | ✅ green |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

*All 16 rows verified green on 2026-08-19 by executing each row's own `Automated Command`, not by
reading the test files. Plan 01-07 (the security gap-closure wave) was added after this map was
first drafted; its three tasks are rows 14–16 above.*

---

## Wave 0 Requirements

- [x] Test files for any new package created by this phase — all 13 exist:
      `cmd/doctor_test.go`, `cmd/config_paths_test.go`, `cmd/passphrase_test.go`, `cmd/clients_test.go`,
      `cmd/help_test.go`, `daemon/passphrase_test.go`, `daemon/doctor_test.go`, `daemon/register_ca_test.go`,
      `daemon/doctor_noread_unix_test.go`, `certs/inspect_test.go`, `config/paths_test.go`, `audit/entry_test.go`
- [x] Consolidated table-driven safe/unsafe start matrix test (per D-30) — `TestUnsafeModeStartMatrix`
      (`daemon/daemon_test.go:424`) replaces the two single-case tests; all four matrix rows asserted
      in both directions
- [x] Fixture helper for passphrase-file unlock (temp file + permission modes) —
      `daemon/passphrase_test.go:142-163` covers 0640/0644 reject, 0600/0400 accept

*Existing infrastructure (`go test`, `daemon/daemon_test.go` in-memory BoltDB harness) covers the rest.*

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Passphrase not recoverable from a running process | ONBRD-02 | Requires OS-level process/memory inspection outside `go test` | Start daemon with `GAIA_PASSPHRASE_FILE`; inspect `/proc/<pid>/environ` (Linux) or `ps eww <pid>` and confirm no passphrase; confirm argv is clean |
| `--help` gives one obvious answer for init vs setup vs start vs --unsafe vs ephemeral | ONBRD-07 | Readability judgement, not a string assertion | Read `gaia --help`, `gaia init --help`, `gaia setup --help`, `gaia daemon start --help` cold and confirm the decision is unambiguous |

*Windows owner-only permission semantics (golang/go#70524) are documented as a known limitation, not tested.*

---

## Known Limitations of This Validation

**`go test -race ./daemon/...` fails — 9 data-race warnings.** Measured 2026-08-19 on
`TestSelfUnlockFromPassphraseFile`. This is the pre-existing race in the daemon startup helpers
(`daemon.go` `Status()`/`Start()`, `daemon_lifecycle.go`, `daemon_crypto.go`), confirmed present at
base commit `174126f` *before* plan 01-07's changes and logged as an open deviation in
`.planning/WINDOWS.md` (row 1). It is **not** introduced by this phase and is out of scope for it.

Its bearing on this document, stated plainly: every `Automated Command` in the map above runs
**without** `-race` and all sixteen pass. The race therefore does not invalidate any row, but this
phase's validation contract does not extend to race-freedom in the `daemon` package, and no row
above should be read as asserting it. All other packages — `certs`, `cmd`, `config`, `audit`,
`policy`, `encrypt` — are race-clean (verified individually 2026-08-19).

**Coverage percentage is not tracked.** Verification here is behavior-mapped (requirement → named
test → executed command), not line-coverage-gated. A green row means the named behavior is asserted,
not that the touched file is fully covered.

---

## Validation Audit 2026-08-19

| Metric | Count |
|--------|-------|
| Requirements in scope | 7 (ONBRD-01 … ONBRD-07) |
| Tasks mapped | 16 (13 original + 3 from plan 01-07) |
| Gaps found | 0 test gaps · 1 documentation gap |
| Resolved | 1 (plan 01-07's three tasks had no map rows — added) |
| Escalated | 0 |
| **COVERED / PARTIAL / MISSING** | **7 / 0 / 0** |

State A audit. The map was the pre-execution draft: every row read `⬜ pending` with its test file
marked `❌ W0 — task creates`, and plan 01-07 did not exist when it was written. Reconciled against
the executed phase.

Method: all 23 named test functions were located by symbol (`func Test…`), then each row's own
`Automated Command` was **executed** rather than read. All sixteen pass. Full suite measured cold
after `go clean -testcache` at 50s, inside the 120s budget. No test file was generated or modified
by this audit — none was needed; the gap was documentary, not behavioral.

No `gsd-nyquist-auditor` was spawned: with zero MISSING and zero PARTIAL requirements there was no
test for it to write.

---

## Validation Sign-Off

- [x] All tasks have `<automated>` verify or Wave 0 dependencies — 15 of 16 automated; 01-04/T1 is a
      resolved human decision checkpoint (D-21), correctly `n/a`
- [x] Sampling continuity: no 3 consecutive tasks without automated verify
- [x] Wave 0 covers all MISSING references — all 13 test files exist
- [x] No watch-mode flags — every command is a one-shot `go test`
- [x] Feedback latency < 120s — 50s cold, ~1s warm
- [x] `nyquist_compliant: true` set in frontmatter
- [x] Every requirement COVERED by a green, executed test (7/7)

**Approval:** validated 2026-08-19 — `nyquist_compliant: true`
