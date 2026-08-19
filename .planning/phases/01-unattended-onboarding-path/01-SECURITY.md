---
phase: 01
slug: unattended-onboarding-path
status: secured
# threats_open = count of OPEN threats at or above workflow.security_block_on (high)
threats_open: 0
asvs_level: 1
created: 2026-08-11
updated: 2026-08-19
---

# Phase 01 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.

**Register origin:** authored at PLAN time (`register_authored_at_plan_time: true`) —
all seven plans carried a `<threat_model>` block. The audit verified that the registered
mitigations exist in the implementation; it did not scan for new threats, except where
a documented deviation required re-assessing a registered threat.

**Result (2026-08-19 re-audit): 51 of 52 closed. 0 blocking open, 1 non-blocking open.**
Plan 01-07 was authored solely to close the two blocking threats the 2026-08-11 audit
found were *declared but not implemented*. Both are now closed against code, not against
prose. Every mitigation naming a proof-test was checked by *executing* that test, and each
proof test was additionally shown **non-vacuous** — it genuinely fails against the pre-fix
code. No implementation file was modified during either audit.

---

## Trust Boundaries

| Boundary | Description | Data Crossing |
|----------|-------------|---------------|
| filesystem → daemon process | Passphrase file read at startup; file permissions are the only local access control | Master passphrase (high) |
| process environment → child processes | `GAIA_PASSPHRASE_FILE` carries a path; inline `GAIA_PASSPHRASE` refused in safe mode | Path (low) / passphrase (high, refused) |
| operator/orchestrator → CLI | `--passphrase-file` lands in argv, visible in `ps aux` | Path only, never a secret |
| admin CLI → daemon (gRPC/mTLS) | `RegisterClient` / `GetPolicy` gated by `authorizeAdmin` on OU or CN allow-list | Credentials, policy documents |
| daemon → credential bundle on disk | New private key crosses daemon memory → mTLS → file whose mode is the only local control | Client private key (high) |
| local filesystem → doctor | Certificate and key files read/stat'ed | Certificate metadata; **private key bytes (see T-04-01)** |
| doctor stdout → agent transcript | JSON consumed by an agent, may persist into CI logs | Verdicts, paths, modes |
| `remediation.command` → operator shell | Every emitted remediation is a command a human or agent is invited to paste and run | **Command string (see T-04-02)** |
| client gRPC metadata → audit entry | `gaia-origin` header is caller-set and recorded | Attribution metadata only |
| config file on disk → daemon behavior | cwd `gaia-config.yaml` discovery can redirect a later invocation | Paths (pre-existing, now visible) |

---

## Threat Register

### Open — blocking (severity ≥ high)

**None.** `threats_open: 0`.

The two threats that blocked this phase on 2026-08-11 were closed by plan 01-07 and
re-verified against code on 2026-08-19.

| Threat ID | Category | Component | Severity | Disposition | Status |
|-----------|----------|-----------|----------|-------------|--------|
| T-04-01 | Information Disclosure | `cert.permissions` key read | high | mitigate | **closed** |
| T-04-02 | Tampering | `remediation.command` | high | mitigate | **closed** |

**T-04-01 — closed. The read was removed, not wiped.**
`certs.InspectFileMetadata` (`certs/inspect.go:55-73`) is `os.Stat` only — no `os.ReadFile`,
no `pem.Decode`, no `x509.ParseCertificate`. `checkCertPermissions` calls it at
`daemon/doctor.go:328`; a region-scoped grep over `func checkCertPermissions` yields zero
`InspectCertificate` references. A whole-repo enumeration of `InspectCertificate(` call sites
returns `cmd/setup.go:660,677,694` (ca.crt, server cert, client cert) and `daemon/doctor.go:249`
(`certPath`, a `.crt`) — **no key path reaches the reading function anywhere in the tree.**
Removing the allocation is strictly stronger than wiping it, so the CLAUDE.md wiping invariant
is satisfied by construction on this path.

*Proof test executed:* `daemon/doctor_noread_unix_test.go#TestCheckCertPermissions_DoesNotReadKeyFile` → PASS.
*Non-vacuity proven independently:* a standalone probe confirmed `os.Stat` on a FIFO returns
instantly (`mode=-rw-------`) while `os.ReadFile` on the same FIFO blocks past 3s. The pre-fix
`InspectCertificate` path would therefore have hit the test's 3-second timeout — the test
genuinely fails against pre-fix code rather than passing for a structural reason.

**T-04-02 — closed. Every interpolation site enumerated, zero bypasses.**
The prior audit's failure mode was accepting a *declared* exclusion, so this closure rests on an
exhaustive enumeration of every `Remediation.Command` construction in `daemon` — the only package
in which the `Remediation` type exists, and therefore the only package that can build one:

| Site | Value class | Choke point |
|------|-------------|-------------|
| `doctor_daemon_checks.go:128`, `:179`, `:304` | constant string | n/a — no interpolation |
| `doctor.go:241`, `:245` (`checkCertValid`) | path | `quotePath(filepath.Dir(certPath))` |
| `doctor.go:335`, `:347`, `:359` (`checkCertPermissions`) | path | `quotePath(...)` |
| `doctor_daemon_checks.go:222` (`policySetRemediation`) | identity | `safeIdentity(identity)` |

All 9 sites accounted for. `docsURL` (`doctor.go:51-53`) composes a constant host with a constant
check id — no caller-influenced value.

Each of the three exclusions the prior audit found violated is now enforced by a named choke point:

- **config file →** `quotePath` (`doctor.go:214-220`), guarded by `pathSafeCharset`
  (`doctor.go:196`), is the sole route a filesystem path may take into a command. Values outside
  the inert charset — and any value beginning with `-` — are POSIX single-quoted with
  close-reopen escaping.
- **certificate subject →** `safeIdentity` (`doctor_daemon_checks.go:207-212`) substitutes the
  constant placeholder `<name>` for any value failing `validation.ValidateName`.
  `policySetRemediation` (`:220-225`) is used at **both** identity sites, `:330` and `:353`.
- **`--client` argument →** `buildDoctorOptions` (`cmd/doctor.go:87-98`) calls
  `validation.ValidateClient` and returns an error before the value can reach `DoctorOptions`;
  `RunE` (`cmd/doctor.go:48-51`) propagates that error before `RunChecks` is called.

*Proof tests executed:* `TestRemediationCommand_NoInjection`, `TestRemediationCommand_HostileCertsDirectory`,
`TestPolicyAccess_HostileCommonName`, `TestDoctorCmd_ClientFlagRejectsInvalidName` → all PASS.
*Non-vacuity proven independently:* `assertNoUnquotedMetachars` was replicated against pre-fix-style
unquoted `Sprintf` output and correctly flags `;`, `|`, `$`/`(`/`)`, backtick, `\n`, and `&`;
against post-`quotePath` output it flags none. Additionally confirmed by direct probe: no
trailing-newline regex-anchor bypass (Go's `$` means end-of-text, not end-of-line), a leading `-`
is quoted (`'-rf'`), empty input yields `''`, and an embedded `'` produces correct POSIX
close-reopen (`'/a'\''b;id'`). The `hostileKeyDir` helper (`doctor_test.go:235-249`) writes a
**real** 0644 key inside the hostile-named directory, so the `chmod` failure branch is actually
reached rather than short-circuiting on a missing file.

### Open — non-blocking (below `high` threshold)

| Threat ID | Category | Component | Severity | Disposition | Status |
|-----------|----------|-----------|----------|-------------|--------|
| T-01-06 | Spoofing | brute-force via restart loop | medium | mitigate | open — below threshold |

Re-confirmed 2026-08-19, description still accurate. `selfUnlockFromPassphraseFile` routes through
the unchanged `d.UnlockDB` (`daemon/passphrase.go:74`) into the limiter
(`daemon/daemon_crypto.go:179-186`), adding no bypass. But `unlockAttempts` is an in-memory struct
field (`daemon/daemon.go:84`), reset at `daemon_crypto.go:158,163,195` and never persisted — a
restart resets it, so the counter cannot survive the named vector. The effective limiter against a
restart loop remains scrypt N=2^17 cost alone.

### Closed (51)

All verified with file:line or executed-test evidence. Highlights (44 from the 2026-08-11 run,
plus T-04-01, T-04-02, T-07-03, T-07-SC closed and T-07-01, T-07-02, T-07-04 accepted on 2026-08-19):

| Threat ID | Severity | Evidence |
|-----------|----------|----------|
| T-01-01 | high | `daemon/passphrase.go:34-40` `perm&0077` gate, no override; `passphrase_test.go:142-163` rejects 0640/0644, accepts 0600/0400 — PASS |
| T-01-03 | medium | `daemon/passphrase.go:67` `defer secutil.WipeBytes`; `passphrase_test.go:214` — PASS |
| T-01-05 | high | `daemon_lifecycle.go:102-108` returns before `net.Listen` (`:136`); `passphrase_test.go:71` asserts `d.server == nil` — PASS |
| T-02-01 | high | `cmd/clients.go:142` `tmp.Chmod(0600)` **before** `:145` write, rename `:154`; dir 0700 `:79`; `clients_test.go:24,128` real `os.Stat` — PASS |
| T-02-02 | high | `certs/generate.go:179-188` sets CN only, no OU; `grpc_service.go:312,320` returns public CA only; `clients_test.go:216` — PASS |
| T-04-04 | high | `daemon/doctor.go:278-282` structural `CheckSkipped`; `doctor_test.go:52-68` asserts **zero** passes on a bare machine — PASS (non-vacuous) |
| T-05-01 | high | Probe marker `doctor_daemon_checks.go:285`; `audit/interceptor.go:52-53,87,174-181`; `doctor_test.go:591` against a real daemon — PASS |
| T-05-05 | high | `doctor_daemon_checks.go:243-256` skipped-with-reason; subtests `doctor_test.go:466,486,319,339,355` — PASS |
| T-06-01 | high | `daemon_test.go:424-510` — all four matrix rows, exact refusal strings, both directions — PASS |
| T-06-02 | high | `git show --stat 2523d65` → **only** `daemon_test.go` (102+/71−); `daemon_lifecycle.go`, `daemon.go`, `daemon_crypto.go` untouched — confirmed |
| T-06-04 | high | `cmd/help_test.go:73-114` 8-command flag snapshot + Hidden/Deprecated assertions — PASS |
| T-01-SC … T-06-SC | high | `git diff --stat eda4c614b0..HEAD` over `go.mod`/`go.sum`/`package*.json`/`Cargo.*` → **empty**. No new packages |
| T-07-03 | medium | `doctor_test.go:53-69` unmodified — still asserts **zero** passes on a bare machine (`:64-67`) and one result per check (`:61-63`), so T-04-04's false-pass guard is intact. Executed → PASS. Diff gate `174126f..HEAD` over the three touched test files: **0** deleted assertion lines. Exactly 5 `CheckID*` constants. `go vet ./daemon/... ./certs/... ./cmd/...` clean |
| T-07-SC | high | `git diff --stat 174126f..HEAD -- apps/gaia/go.mod apps/gaia/go.sum` → **empty**; `cmd/setup.go` → **empty**. Plan 01-07 added no dependency |

*Status: open · closed · open — below high threshold (non-blocking)*
*Only open threats at or above `workflow.security_block_on` (high) count toward `threats_open`.*

---

## Deviation Analysis — Plan 01-05 (`ListSecrets` → `GetPolicy`)

Plan 01-05 deviated from its own plan text, invalidating the *premises* of two registered
mitigations. Both were re-verified against code rather than against the executor's rationale.

**T-05-04 — CLOSED. Mechanism substituted; threat independently verified.**
The probe uses `GaiaAdmin.GetPolicy` (`doctor_daemon_checks.go:287`), not
`GaiaClient.ListSecrets`. Verified: `proto/gaia.proto` holds 20 `rpc` declarations and the
phase diff against it is **one line** (`string ca_certificate = 3;`, plan 02's D-04) — no RPC
added. `GetPolicy` is gated by the unchanged `authorizeAdmin` on the `/gaia.GaiaAdmin/`
prefix (`admin_auth.go:20,53-56`); the handler (`grpc_service.go:467-482`) is unmodified and
retains its `isLocked` precondition and `validation.ValidateClient`.

**Does it widen the privilege surface? No — it narrows it.** The planned `ListSecrets` probe
would have been runnable by any registered client; the shipped probe requires an admin
identity. `--client` targeting only lets an admin read what `gaia policy get <name>` already
exposed to them.

Two register assertions the code does **not** support, recorded as residual rather than blocking:
1. *"asserted by the unchanged-RPC-count acceptance criterion"* is a weak proxy — an unchanged
   RPC count would pass for reuse of **any** existing RPC, including a privilege-widening one.
   The criterion did not verify the property it was cited for.
2. *"behind the unchanged auth interceptor **and policy enforcement**"* — policy enforcement is
   not exercised on this path at all (see Unregistered Flag 2).

**T-05-03 — CLOSED. Registered premise dead, conclusion survives.**
"ListSecrets returns names" no longer applies; `GetPolicy` returns the full policy document
into the doctor process. What doctor *renders* is only a boolean verdict plus the identity
name (`doctor_daemon_checks.go:293`, `:319`, `:334`). The rule loop (`:307-314`) reads
capabilities but emits none — no namespace, secret name, policy path, or capability list
reaches output. `GetPolicy` discloses **less** at the output boundary than the planned probe.

---

## Code-Review Cross-Check — does any Warning *invalidate* a mitigation?

| Warning | Bears on | Verdict |
|---------|----------|---------|
| WR-01 — `writeClientBundle` conflict check not atomic with writes (`cmd/clients.go:87-108`) | T-02-03 | **Does not invalidate.** Registered component is *"existing bundle of a running service"*; a file present at check time deterministically fails `os.Stat` in every ordering. The race is confined to create-create. **However, the word "atomic" in both the register and the `cmd/clients.go:88-89` doc comment overstates the code and should be corrected.** |
| WR-02 — `ReadPassphraseFile` stat/read TOCTOU (`daemon/passphrase.go:26` vs `:42`) | T-01-01 | **Does not invalidate.** Declared control is present and enforced. The race needs an attacker who already holds write access to the passphrase path — a tampering precondition, not T-01-01's disclosure vector. Residual only. |
| WR-03 — `--force` does not reset existing cert modes (`cmd/clients.go:99-104`) | T-02-01 | **Does not invalidate.** T-02-01's component is `<name>.key`, written via `writeKeyAtomically` — `os.Rename` (`:154`) installs a **fresh inode** already at 0600. WR-03 touches only public certificates. |

---

## Unregistered Flags (no threat mapping — warnings, not blockers)

1. **`## Threat Flags` missing from 4 of 7 summaries.** *(still stands 2026-08-19; `01-07` does
   carry one.)* Present only in `01-03`, `01-06`, and `01-07`.
   Absent from `01-01`, `01-02`, `01-04`, `01-05` — the four plans that introduced the most new
   surface (passphrase-file ingestion, on-disk key material, the doctor subsystem, the audit-marker
   metadata path). No executor-side record that new attack surface was surveyed for those plans.

2. **`list` / `write` / `delete` capabilities are never enforced in production.** *(still stands
   2026-08-19 — `policy.CheckPermission` still has exactly one call site)*
   `policy.CheckPermission` has exactly one call site — `daemon/daemon_secrets.go:103`
   (`GetSecret`, `CapabilityRead`). Pre-existing and outside this phase's register. Consequence
   introduced *by* this phase: `gaia doctor`'s `policy.access` reports *"X is permitted to list
   secrets"* based on a document no enforcement path consults for `list`. Both `ListSecrets`
   handlers succeed regardless of that verdict — a pass here is a statement about a document, not
   about enforcement. False-assurance risk adjacent to T-05-05 but outside its declared mitigation.

3. ~~**Private key PEM read into an unwiped heap buffer**~~ — **RESOLVED 2026-08-19.** The
   `cert.permissions` path now stats only (`certs/inspect.go:55-73` via `doctor.go:328`); no key
   buffer is allocated. The remaining read is the mTLS dial's, now honestly registered as T-07-01
   and accepted as R-11. The CLAUDE.md wiping invariant is satisfied on the doctor path by
   *removing* the allocation rather than wiping it.

4. **`admin_common_names` CN allow-list is an unregistered admin-minting path.** *(still stands
   2026-08-19, unchanged — `daemon/admin_auth.go:71`)*
   `admin_auth.go:39-43` grants admin to any CN in the allow-list (default `gaia_client`), so
   `gaia clients register gaia_client` mints an admin-equivalent identity through ordinary client
   registration. The caller must already be admin, so this is admin→admin, **not** an elevation —
   but the doc comment at `admin_auth.go:26-27` ("never applied to certificates issued through the
   RegisterClient RPC") is true only of the OU path and is misleading about the CN path.

5. **`gaia init` / `gaia setup` help omits unsafe-mode stickiness.** *(still stands 2026-08-19 —
   zero `sticky` / `no migration path` matches in `cmd/init.go`, `cmd/setup.go`)* `cmd/init.go:53-74` and
   `cmd/setup.go:75-88` carry no "sticky in both directions / no migration path" text. T-06-03
   stays CLOSED because `configureUnsafeMode` prints the full banner (`cmd/daemon.go:352-365`)
   from all four unsafe entry points via `:297` — but the gap sits at the entry point that
   actually *creates* the sticky flag.

6. **NEW 2026-08-19 — pre-existing data race in `daemon/daemon.go` + `daemon/daemon_lifecycle.go`.**
   Carried as `threat_flag: pre-existing-race` in `01-07-SUMMARY.md` with no threat mapping.
   Confirmed still present: `go test -race ./daemon/... -run TestSelfUnlockFromPassphraseFile`
   → `WARNING: DATA RACE`. Out of scope for this phase per `.planning/WINDOWS.md`, and it did not
   interfere with verification — `go test -race` over all 01-07 tests plus `./certs/...` and
   `./cmd/...` is clean. Not a blocker; tracked for the phase-01 ship gate.

7. **Register-count correction.** `01-07-PLAN.md`'s `<threat_model>` carries a 7th row, `T-07-SC`
   (supply chain, high, mitigate), missed in the initial register build. It was verified and is
   recorded CLOSED above. Phase total is **52**, not 51.

---

## Accepted Risks Log

| Risk ID | Threat Ref | Rationale | Accepted By | Date |
|---------|------------|-----------|-------------|------|
| R-01 | T-01-04 | Go strings are immutable and cannot be wiped; changing `UnlockDB`'s signature ripples into the `UnlockRequest` proto and `cmd/dev.go`'s shipped auto-unlock. Copy is short-lived and GC'd; documented at `daemon/passphrase.go:69-73` | Plan 01-01 (author) | 2026-08-09 |
| R-02 | T-01-08 | `--passphrase-file` carries a path, not a secret; `ps aux` exposure of a path is not disclosure | Plan 01-01 (author) | 2026-08-09 |
| R-03 | T-02-07 | `os.Chmod` cannot express owner-only on Windows (golang/go#70524); mitigated by honest reporting via `bundlePaths.ModesEnforced` rather than a false security claim | Plan 01-02 (author) | 2026-08-09 |
| R-04 | T-02-08 | `registerResult` has no field for certificate or key content — paths only | Plan 01-02 (author) | 2026-08-09 |
| R-05 | T-03-03 | `GAIA_DB_FILE` redirection is pre-existing and intentional; the `env` source column makes it observable rather than silent | Plan 01-03 (author) | 2026-08-09 |
| R-06 | T-03-04 | Audit-log *path* is operational metadata; contents protected by file permissions and `audit/redact.go`, both untouched | Plan 01-03 (author) | 2026-08-09 |
| R-07 | T-04-06 | Doctor is read-only and invocation-scoped; pointing it at a device node harms only that invocation | Plan 01-04 (author) | 2026-08-09 |
| R-08 | T-04-07 | Plan-04 checks touch only the local filesystem; the audited-probe requirement (D-23) lands in plan 05 | Plan 01-04 (author) | 2026-08-09 |
| R-09 | T-05-06 | Doctor is a read-only, manually/agent-invoked command; the diagnostic marker makes a probe burst legible | Plan 01-05 (author) | 2026-08-09 |
| R-10 | T-06-05 | Help text names flags, env vars, and file names — public interface; no example passphrase or author-machine path present (verified: no `/Users/` or `/home/` literals in `cmd/*.go`) | Plan 01-06 (author) | 2026-08-09 |
| R-11 | T-07-01 | Doctor's daemon-dependent checks dial over mTLS via `tls.LoadX509KeyPair` (`internal/grpcclient/client.go:64`, reached from `doctor_daemon_checks.go:72`), which necessarily reads the client private key. The buffer is owned by `crypto/tls` internals and cannot be wiped without changing the shared dial helper every `gaia` CLI command uses. Pre-existing, identical to every other CLI command, required for mTLS to function. **Rationale verified against code — the claim matches.** Recorded so the register no longer asserts doctor never reads the key | Plan 01-07 (author) | 2026-08-19 |
| R-12 | T-07-02 | POSIX single-quoting renders a value inert in `sh`/`bash`/`zsh` and in PowerShell, but `cmd.exe` treats `'` as an ordinary character. Verified inert in practice: `doctor.go:311-322` returns `CheckSkipped` with **no** `Remediation` on Windows, so the `chmod` command is never emitted under `cmd.exe` at all. Residual is a quoting nuisance on `gaia clients register … -o '<path>'`, not an injection | Plan 01-07 (author) | 2026-08-19 |
| R-13 | T-07-04 | The `<name>` / `<dir>` / `<policy-file>` placeholder convention locked by D-21 emits literal `<` and `>` (`doctor.go:241,245,335,347`; `doctor_daemon_checks.go:222,304`), which a POSIX shell reads as redirection if pasted unedited. Pre-existing, not caller-influenced, and the intended signal that a value must be supplied. `assertNoUnquotedMetachars` (`doctor_test.go:196-199`) deliberately omits `<`/`>` from its switch rather than silently passing them | Plan 01-07 (author) | 2026-08-19 |

*Accepted risks do not resurface in future audit runs.*

**Not yet accepted — requires an explicit decision:** T-01-06 (restart-loop rate-limit reset)
is open below the blocking threshold. It is tracked, not accepted.

*R-11 through R-13 were added on 2026-08-19: plan 01-07 registered T-07-01/02/04 as `accept` in its
`<threat_model>`, but no Accepted Risks Log entry existed. Per the `accept` verification rule an
accepted threat is not closed until it is logged here. Each rationale was checked against code
before being recorded; none affects `threats_open`.*

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-08-11 | 47 | 44 | 3 (2 blocking) | gsd-security-auditor (ASVS L1, block_on: high) |
| 2026-08-19 | 52 | 51 | 1 (0 blocking) | gsd-security-auditor (ASVS L1, block_on: high) |

### Security Audit 2026-08-19

| Metric | Count |
|--------|-------|
| Threats found | 52 |
| Closed | 51 |
| Open | 1 (non-blocking, below `high`) |
| **Blocking open (`threats_open`)** | **0** |

Re-audit after plan 01-07, which existed solely to close T-04-01 and T-04-02. Newly closed this
run: T-04-01, T-04-02, T-07-03, T-07-SC. Newly accepted and logged: T-07-01 (R-11), T-07-02 (R-12),
T-07-04 (R-13). Still open, non-blocking: T-01-06.

Verification depth: every mitigation naming a proof test had that test **executed**, and each proof
test was additionally shown **non-vacuous** by an independent probe against pre-fix behaviour.
T-04-02 was closed only after an **exhaustive enumeration of all 9 `Remediation.Command`
construction sites** in the `daemon` package — the prior audit failed precisely by accepting a
declared exclusion without enumerating. No implementation file was modified.

---

## Remediation — Resolved

Both items the 2026-08-11 audit required before advancement were addressed by plan 01-07 and
verified closed on 2026-08-19:

- **T-04-01** — required: stop reading the private key. *Delivered:* `certs.InspectFileMetadata`,
  a stat-only function, split out of `InspectCertificate`; `checkCertPermissions` routed to it.
  The read was removed rather than wiped.
- **T-04-02** — required: close the interpolation path. *Delivered:* `validation.ValidateClient`
  at the CLI boundary in `buildDoctorOptions`, `quotePath` for all six path interpolations, and
  `safeIdentity` / `policySetRemediation` for both identity interpolations.

The audit's stated alternative — re-drafting the mitigations to describe what the code already did
and recording the residuals as accepted risks — was **not** taken for the blocking threats; the
code was changed to meet the register. The alternative *was* applied, correctly, to the genuine
residuals that remained after the fix (T-07-01, T-07-02, T-07-04 → R-11, R-12, R-13).

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [x] `threats_open: 0` confirmed — no blocking threats remain
- [x] All mitigations naming a proof test verified by **executing** it, not reading it
- [x] Every proof test shown non-vacuous against pre-fix behaviour
- [x] All 9 `Remediation.Command` construction sites enumerated — zero choke-point bypasses
