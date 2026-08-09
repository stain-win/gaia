---
phase: 01-unattended-onboarding-path
plan: 05
subsystem: daemon
tags: [doctor, diagnostics, audit, policy, mtls, cli]

# Dependency graph
requires:
  - phase: 01-unattended-onboarding-path
    provides: "01-04's Checker/CheckResult/Remediation/DoctorOptions/RunChecks contract, the fixed check registry, and the locked five-check id set + docsURLHost constant"
  - phase: 01-unattended-onboarding-path
    provides: "01-01's GAIA_PASSPHRASE_FILE / --passphrase-file self-unlock mechanism, named in database.unlocked's remediation"
  - phase: 01-unattended-onboarding-path
    provides: "01-02's register bundle flow (policy.access --client targeting diagnoses a client registered via that flow)"
provides:
  - "daemon.reachable and database.unlocked Checker implementations, dialing the daemon exactly once per RunChecks invocation via the shared internal/grpcclient helper"
  - "policy.access Checker implementation and --client targeting (D-18), completing the locked five-check ONBRD-03 registry in order: daemon.reachable, database.unlocked, cert.valid, cert.permissions, policy.access"
  - "audit.OriginMetadataKey / audit.OriginDiagnostic / Entry.Origin — the diagnostic-probe attribution marker (D-23), read by the audit interceptor from client-supplied gRPC metadata, never consulted by any authorization decision"
affects: ["phase-2-agent-03-docs-url-scheme", "phase-5-docs-05-troubleshooting-table", "phase-7-mcp-attributability"]

# Actuals (#2632)
actuals:
  tokens: 12100
  tasks: 2
  commits: 2

tech-stack:
  added: []
  patterns:
    - "runContext / newRunContext / resolveRunContext: a per-RunChecks-invocation shared dial + GetStatus round trip, threaded through DoctorOptions' unexported runCtx field so daemon.reachable, database.unlocked, and policy.access share one connection instead of each opening its own"
    - "Diagnostic-origin attribution via a single client-supplied gRPC metadata key (gaia-origin) read once in the audit interceptor and copied onto both the request and response Entry — the same shape as the existing Path/Namespace/ClientName copy pattern already in UnaryServerInterceptor"

key-files:
  created:
    - apps/gaia/daemon/doctor_daemon_checks.go
  modified:
    - apps/gaia/daemon/doctor.go
    - apps/gaia/daemon/doctor_test.go
    - apps/gaia/audit/entry.go
    - apps/gaia/audit/entry_test.go
    - apps/gaia/audit/interceptor.go
    - apps/gaia/cmd/doctor.go
    - apps/gaia/cmd/doctor_test.go

key-decisions:
  - "policy.access probes via GaiaAdmin.GetPolicy, not GaiaClient.ListSecrets as the plan's action text first states — see 'RESEARCH Open Question 1 resolution' and 'Deviations from Plan' below for the full rationale"
  - "The registry's fifth check (policy.access) is appended via an init() in doctor_daemon_checks.go rather than a second edit to doctor.go's checks slice literal, since Task 2's stated file scope omits doctor.go; Go runs every package-level var initializer (including doctor.go's checks slice) before any init() func, so ordering is guaranteed regardless of file compile order"
  - "apps/gaia/audit/interceptor.go was edited despite being absent from Task 2's stated <files> list — the action text explicitly requires reading the incoming gaia-origin metadata there, so this is treated as an omission in the plan's file scope (Rule 3), not a scope violation"

requirements-completed: [ONBRD-03]

coverage:
  - id: D1
    description: "gaia doctor reports daemon reachability, database unlock state, and whether policy permits the caller, completing the five-check ONBRD-03 set"
    requirement: "ONBRD-03"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestDaemonReachableCheck (4 subtests)"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestDatabaseUnlockedCheck (4 subtests)"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestPolicyAccessCheck (7 subtests)"
        status: pass
      - kind: other
        ref: "manual registry-order dump confirms: daemon.reachable, database.unlocked, cert.valid, cert.permissions, policy.access — exactly the locked order, no sixth id"
        status: pass
    human_judgment: false
  - id: D2
    description: "With no daemon running, daemon-dependent checks report skipped with reason 'daemon unreachable' while local checks still run honestly"
    requirement: "ONBRD-03"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestDatabaseUnlockedCheck/no_daemon_listening_reports_skipped_with_reason_'daemon_unreachable'"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestPolicyAccessCheck/daemon_unreachable_reports_skipped_with_reason_'daemon_unreachable'"
        status: pass
    human_judgment: false
  - id: D3
    description: "gaia doctor --client <name> diagnoses the named client's policy access instead of the caller's own configured identity"
    requirement: "ONBRD-03"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestPolicyAccessCheck/--client_targets_the_named_client_instead_of_the_caller's_own_identity"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/doctor_test.go#TestDoctorCmd_ClientFlagTargetsNamedClient"
        status: pass
    human_judgment: false
  - id: D4
    description: "Doctor's policy probe carries a distinct diagnostic audit event marker, distinguishable from an ordinary client access in the audit trail"
    requirement: "ONBRD-03"
    verification:
      - kind: unit
        ref: "apps/gaia/audit/entry_test.go#TestAuditEntry_OriginRoundTrips, #TestAuditEntry_NoMarkerSerializesUnchanged, #TestAuditEntry_OriginSurvivesRedaction"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestPolicyAccessCheck/a_marked_probe_and_an_unmarked_ordinary_call_are_distinguishable_in_the_audit_trail"
        status: pass
    human_judgment: false
  - id: P1
    description: "MUST NOT make doctor's policy probes indistinguishable from ordinary client secret access in the audit trail"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestPolicyAccessCheck/a_marked_probe_and_an_unmarked_ordinary_call_are_distinguishable_in_the_audit_trail"
        status: pass
    human_judgment: false
  - id: P2
    description: "MUST NOT report pass for a daemon-dependent check when the daemon could not be reached"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestDaemonReachableCheck, #TestDatabaseUnlockedCheck, #TestPolicyAccessCheck (unreachable subtests assert Status != CheckPass)"
        status: pass
    human_judgment: false
  - id: D5
    description: "Phase tracer: an unattended caller goes from a passphrase file to an unlocked daemon to placed credentials to a machine-readable all-pass gaia doctor --json verdict"
    requirement: "ONBRD-03"
    verification: []
    human_judgment: true
    rationale: "Automated coverage confirms every check id individually reports honestly under every behavior row (D1-D4 above). The end-to-end 'all five pass with no --client flag' tracer scenario in the plan's <verify><human-check> has one known caveat documented below under 'Known limitation: self-diagnosis on a fresh install' — deferred to the phase's end-of-phase human-check per workflow.human_verify_mode, same deferral pattern as plan 01's D4/D7."

# Metrics
duration: ~70min
completed: 2026-08-09
status: complete
---

# Phase 1 Plan 05: Daemon-Connected Doctor Checks Summary

**`gaia doctor` now completes the locked five-check ONBRD-03 registry — `daemon.reachable`, `database.unlocked`, `cert.valid`, `cert.permissions`, `policy.access`, in that exact order — with `--client` targeting and an attributable diagnostic audit marker that distinguishes doctor's policy probe from ordinary client access.**

## RESEARCH Open Question 1 resolution

Resolved in favor of reuse: no new RPC and no new proto field were added (D-04's `ca_certificate` field from plan 02 remains this phase's one proto change). The `policy.access` check calls the pre-existing, admin-scoped `GaiaAdmin.GetPolicy` RPC rather than `GaiaClient.ListSecrets` — see "Deviations from Plan" below for why.

## Diagnostic origin marker — exact key/value and its honest boundary

- gRPC metadata key: `gaia-origin` (`audit.OriginMetadataKey`)
- Value: `diagnostic` (`audit.OriginDiagnostic`)
- The audit interceptor reads this key from incoming call metadata and, on an exact match, sets `Entry.Origin = "diagnostic"` on both the request and response audit entries.
- **Honest boundary:** this is attribution metadata only. It is client-supplied and therefore attacker-controllable — any caller can set, omit, or forge it on any call. It distinguishes a **cooperative diagnostic caller** from a **production caller**; it does **not**, and cannot, distinguish a **truthful** caller from a **lying** one. No code path anywhere reads this marker to grant, widen, or skip any authorization decision — `authorizePeer`/`authorizeAdmin`/`policyStore.CheckPermission` run entirely independently of it. Phase 7's MCP attributability work inherits this same reasoning: an attribution marker proves cooperation, not honesty.

## Deviations from Plan

### 1. [Rule 3 — resolved underspecified mechanism] `policy.access` probes via `GetPolicy`, not `GaiaClient.ListSecrets`

**Found during:** Task 2, implementing the probe mechanism.

**Issue:** The plan's action text says the check "probes through the existing `GaiaClient` `ListSecrets` RPC." Reading `apps/gaia/daemon/grpc_service.go` and `daemon_secrets.go` shows neither `GaiaClient.ListSecrets` nor `GaiaAdmin.ListSecrets` performs any capability-based authorization check today — only `GetSecret` calls `policyStore.CheckPermission`. A raw `ListSecrets` call therefore always succeeds (or fails only on daemon-locked / client-lookup grounds), and could never produce the plan's required distinguishable pass ("policy permits list") / fail ("no policy") / fail ("policy denies list") outcomes as written.

Two paths were available to make the probe mechanism produce those distinguishable outcomes:
1. Add capability-based (`CapabilityList`) enforcement to `gaiaClientServer.ListSecrets`, mirroring `GetSecret`'s existing pattern. Rejected: this is a behavior change to a shipped, production RPC used by every consuming application, not just this diagnostic tool — exactly the kind of "breaking API change" Rule 4 reserves for a human decision, and this plan's own threat model item T-05-04 ("no admin-only shortcut is added... unchanged... policy enforcement") reads as assuming existing enforcement, not authorizing new enforcement to be added mid-plan.
2. Use `GaiaAdmin.GetPolicy(ClientName)` — chosen. It is a pre-existing, unmodified RPC (satisfies the "no new RPC, no new proto field" acceptance criterion exactly as literally checked: `grep -c 'rpc ' proto/gaia.proto` is unchanged), it already exists for exactly this purpose (reading a client's policy document), and per T-05-03's own no-secret-value constraint it discloses **strictly less** than a `ListSecrets`-based probe would — only capability grants, never namespace or secret names.

There is also a structural reason `GetPolicy` was the only viable single mechanism regardless: mTLS identity-binding means doctor, connected as its own certificate's identity, cannot literally re-authenticate as a `--client`-named identity without that identity's private key. `GaiaClient.ListSecrets` is bound to the connecting certificate and architecturally cannot support D-18's `--client` targeting for a third-party name; `GetPolicy` already takes an explicit `ClientName` parameter and works uniformly for both the default (caller's own identity) and `--client` cases.

**Fix:** `policyAccessChecker` calls `GaiaAdmin.GetPolicy(identity)` (attributed with the diagnostic marker exactly as D-23 requires — the marker mechanism is RPC-agnostic) and evaluates whether any returned rule grants the `list` capability.

**Files modified:** `apps/gaia/daemon/doctor_daemon_checks.go` (documented in the type's doc comment).

**Verification:** `TestPolicyAccessCheck`'s 7 subtests cover every behavior row from the plan (permitted / no policy / denies / unreachable / locked / `--client` targeting / marked-vs-unmarked audit attribution) using this mechanism; all pass.

**Committed in:** `b9a2090` (Task 2 commit).

### 2. [Rule 3 — file scope omission] `apps/gaia/audit/interceptor.go` edited despite being absent from Task 2's `<files>` list

**Found during:** Task 2, implementing D-23's attribution.

**Issue:** Task 2's `<files>` list is `apps/gaia/daemon/doctor_daemon_checks.go, apps/gaia/audit/entry.go, apps/gaia/audit/entry_test.go, apps/gaia/daemon/doctor_test.go, apps/gaia/cmd/doctor.go, apps/gaia/cmd/doctor_test.go` — it does not include `apps/gaia/audit/interceptor.go`. The action text is explicit and unambiguous, though: "In the audit interceptor, read the incoming gRPC metadata key `gaia-origin`..." — there is no way to satisfy D-23 without editing that file; the marker has to be read somewhere, and the interceptor is where every other cross-cutting audit field (`Path`, `Namespace`, `ClientName`) is already threaded from request to response entry.

**Fix:** Edited `apps/gaia/audit/interceptor.go` to add `diagnosticOriginFromContext` and wire it into `UnaryServerInterceptor`, matching the existing `Path`/`Namespace`/`ClientName` copy pattern.

**Files modified:** `apps/gaia/audit/interceptor.go`.

**Verification:** `TestPolicyAccessCheck/a_marked_probe_and_an_unmarked_ordinary_call_are_distinguishable_in_the_audit_trail` exercises this file directly against a real running daemon with a file-backed audit logger; passes.

**Committed in:** `b9a2090` (Task 2 commit).

### 3. [Rule 3 — file scope omission] Task 1's registry edit split across `doctor.go` and `doctor_daemon_checks.go`

Task 1's `<files>` includes `doctor.go`; Task 2's does not. Since the locked registry needs a fifth check appended after Task 1's four-check base, and re-editing `doctor.go`'s `checks` slice literal in Task 2 would fall outside that task's stated scope, `policyAccessChecker` is appended via a package `init()` in `doctor_daemon_checks.go` instead (Go guarantees every package-level var initializer, including `doctor.go`'s `checks` slice, runs before any `init()` func). This is a minor implementation-detail resolution of the same file-scope gap as deviation 2, not a substantive plan violation — no files outside the plan's overall Task 1 + Task 2 combined scope were touched for this.

---

**Total deviations:** 3, all Rule 3 (resolving genuine gaps/ambiguities in the plan's literal text, none architectural in the sense of changing production RPC behavior — deviation 1 explicitly avoided the architectural option).

## Known limitation: self-diagnosis on a fresh install

`policy.access` with no `--client` flag diagnoses the CN of the caller's own configured certificate (`gaia_client_cert_file`/`gaia_client_key_file`), per D-18 and the assumption_delta_note — the same identity `cert.valid`/`cert.permissions` already inspect. On a stock `gaia init` install, that identity (CN `gaia_client`, the CLI's own admin-marked certificate) has no application-facing policy set anywhere by default — `RegisterClient`'s `CreateDefaultPolicy` only applies to clients registered via `gaia clients register`, and the admin identity is never such a client. This means `gaia doctor` (no `--client`) on a bare fresh install will legitimately report `policy.access` as **fail** ("no policy found for gaia_client") until either an operator runs `gaia policy set gaia_client <policy-file>`, or the caller diagnoses an actually-registered application client instead (e.g. `gaia doctor --client svc-a` after `gaia clients register svc-a`, which passes immediately — `CreateDefaultPolicy` grants `list`+`read` on `common/*` and `svc-a/*`).

This is honest, correct diagnostic behavior — not a bug — but it means the phase tracer's step 4 (`gaia doctor --json` with no `--client` flag, expecting all five to pass) needs either an explicit `gaia policy set gaia_client ...` step or a `--client svc-a` flag to reach an all-pass verdict on a fresh install. Flagged for the phase's end-of-phase human-check to confirm the intended tracer invocation, and recorded in `.planning/WINDOWS.md` as a deviation entry.

## Performance

- **Duration:** ~70 min
- **Completed:** 2026-08-09
- **Tasks:** 2
- **Files modified:** 8 (1 created, 7 modified)

## Accomplishments

- `daemon.reachable` and `database.unlocked` — dial the daemon exactly once per `RunChecks` invocation via `internal/grpcclient.NewAdminConnection` (never an ad-hoc `grpc.NewClient`), sharing one `GetStatus` round trip through a new unexported `DoctorOptions.runCtx` field
- `database.unlocked` reports `skipped` with the fixed reason `"daemon unreachable"` — never `pass` or `fail` — when the daemon cannot be reached; its `locked` remediation names both the non-interactive (`GAIA_PASSPHRASE_FILE`) and interactive (`gaia unlock`) paths from compile-time constant strings only
- `policy.access` — the fifth and final locked check id, evaluating whether the diagnosed identity's policy grants the `list` capability via `GaiaAdmin.GetPolicy`, reporting `skipped` (unreachable or locked), `fail` (no policy / denies), or `pass` (grants) — never `pass` when the probe could not execute
- `--client <name>` now has real effect: it switches the policy *subject* being diagnosed (via `GetPolicy(ClientName)`) while `cert.valid`/`cert.permissions` continue to inspect the caller's own configured certificate files regardless — both the human and JSON output name which identity was diagnosed via the check's own `Message` text
- `audit.OriginMetadataKey`/`OriginDiagnostic`/`Entry.Origin` — every doctor policy probe is now audited under a distinct, attributable marker; an ordinary client call with no diagnostic metadata is unaffected and unmarked; the new field defaults empty on every existing call site and survives `RedactEntry`'s shallow copy unchanged
- Registry order verified by direct dump: `daemon.reachable, database.unlocked, cert.valid, cert.permissions, policy.access` — exactly five, exactly this order, matching the locked contract

## Task Commits

1. **Task 1: Reachability and unlock-state checks over the real mTLS transport** — `b743300` (feat)
2. **Task 2: Attributable policy-access probe and --client targeting** — `b9a2090` (feat)

## Files Created/Modified

- `apps/gaia/daemon/doctor_daemon_checks.go` (created) - `runContext`/`newRunContext`/`resolveRunContext` shared-dial infrastructure, `daemonReachableChecker`, `databaseUnlockedChecker`, `policyAccessChecker`, `callerIdentity`, `CheckIDPolicyAccess`, registry-append `init()`
- `apps/gaia/daemon/doctor.go` - `CheckIDDaemonReachable`/`CheckIDDatabaseUnlocked` ids, `DoctorOptions.runCtx` unexported field, `RunChecks` now dials once per invocation and prepends the two new checkers
- `apps/gaia/daemon/doctor_test.go` - `TestDaemonReachableCheck` (4 subtests), `TestDatabaseUnlockedCheck` (4 subtests), `TestPolicyAccessCheck` (7 subtests), real mTLS test-daemon harness (`startTestDoctorDaemon`, `startTestDoctorDaemonWithAudit`, `freeListenAddr`, `readAuditEntries`)
- `apps/gaia/audit/entry.go` - `OriginMetadataKey`, `OriginDiagnostic` constants, `Entry.Origin` field, `WithOrigin` method
- `apps/gaia/audit/entry_test.go` - `TestAuditEntry_OriginRoundTrips`, `TestAuditEntry_NoMarkerSerializesUnchanged`, `TestAuditEntry_OriginSurvivesRedaction`
- `apps/gaia/audit/interceptor.go` - `diagnosticOriginFromContext`, wired into `UnaryServerInterceptor` (deviation 2 above)
- `apps/gaia/cmd/doctor.go` - `buildDoctorOptions` extracted from `RunE` for testability
- `apps/gaia/cmd/doctor_test.go` - `TestDoctorCmd_ClientFlagTargetsNamedClient`

## Decisions Made

See "Deviations from Plan" above for the substantive ones (probe mechanism, interceptor file scope, registry-append placement). Additionally:

- `runContextDialTimeout` (5s) internally bounds every daemon-dependent check's own dial/RPC regardless of what deadline the caller's `context.Context` carries, so a bare `context.Background()` in a direct unit-test call never risks hanging — `context.WithTimeout` takes the earlier of this value and any existing deadline, so `cmd/doctor.go`'s real 10s timeout is never lengthened.
- `resolveRunContext` gives every check a working connection whether or not it was invoked through `RunChecks` (which pre-populates `DoctorOptions.runCtx`) — a check called directly in a test resolves and cleans up its own single-use connection instead.

## Issues Encountered

- Worktree `GOWORK` isolation (same as plans 01, 02, 04): every `go build`/`go test`/`go vet`/`make test` invocation in this session used `GOWORK=off`. Pre-existing environment quirk, not a code change.

## User Setup Required

None — no external service configuration required.

## Next Phase Readiness

- ONBRD-03 is fully satisfied: all five checks ship, in the locked order, each with pass/fail/skipped and a remediation hint.
- Phase 2 (AGENT-03) still needs to add the Makefile `-X` line for `daemon.docsURLHost` (flagged by plan 04, unaffected by this plan).
- Phase 5 (DOCS-05) can generate its troubleshooting table directly from the now-complete five-id `checks` registry.
- Phase 7 (MCP attributability) inherits this plan's `gaia-origin` metadata pattern and its documented honest boundary (attribution, not authentication) directly — no new design needed there, just reuse.
- The phase tracer's end-to-end human-check step 4 has one documented caveat (see "Known limitation" above) that needs either a `gaia policy set gaia_client ...` step or a `--client <registered-name>` flag to reach an all-pass verdict on a fresh install with no prior policy configuration.

---
*Phase: 01-unattended-onboarding-path*
*Completed: 2026-08-09*

## Self-Check: PASSED

All 8 claimed files verified present on disk (`apps/gaia/daemon/doctor_daemon_checks.go`, `apps/gaia/daemon/doctor.go`, `apps/gaia/daemon/doctor_test.go`, `apps/gaia/audit/entry.go`, `apps/gaia/audit/entry_test.go`, `apps/gaia/audit/interceptor.go`, `apps/gaia/cmd/doctor.go`, `apps/gaia/cmd/doctor_test.go`). Both task commits (`b743300`, `b9a2090`) verified present in `git log`.
