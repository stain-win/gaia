---
phase: 01
slug: unattended-onboarding-path
status: blocked
# threats_open = count of OPEN threats at or above workflow.security_block_on (high)
threats_open: 2
asvs_level: 1
created: 2026-08-11
---

# Phase 01 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.

**Register origin:** authored at PLAN time (`register_authored_at_plan_time: true`) —
all six plans carried a `<threat_model>` block. The audit verified that the registered
mitigations exist in the implementation; it did not scan for new threats, except where
a documented deviation required re-assessing a registered threat.

**Result: 44 of 47 closed. 2 blocking open, 1 non-blocking open.**
All 8 mitigations that named a proof-test were checked by *executing* that test, not by
reading it. No implementation file was modified during the audit.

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

| Threat ID | Category | Component | Severity | Disposition | Mitigation as registered | Status |
|-----------|----------|-----------|----------|-------------|--------------------------|--------|
| T-04-01 | Information Disclosure | doctor output | high | mitigate | "`CheckResult` has no field capable of carrying key material … **The private key is stat'ed, never read**" | **open** |
| T-04-02 | Tampering | `remediation.command` | high | mitigate | "assembled only from the check's own id and a `filepath`-derived path; **no value from a config file, a certificate subject, or a `--client` argument** is interpolated into a command string" | **open** |

**T-04-01 — the declared mechanism is false.** Two of three clauses hold: `CheckResult`
carries no byte field (`daemon/doctor.go:67-72`) and `CertificateInfo` is metadata-only
(`certs/inspect.go:21-29`). The third does not. `checkCertPermissions` calls
`certs.InspectCertificate(keyPath)` (`daemon/doctor.go:289`), and that function runs
`os.ReadFile(path)` (`certs/inspect.go:59`) — the **client private key PEM is read in
full into a heap buffer on every `gaia doctor` run**, and `certs/inspect.go` contains no
`secutil` reference at all, so the buffer is left to the GC. The code comment at
`daemon/doctor.go:285-288` states the function is reused "purely for its Exists/Mode
fields", which is precisely why the read is gratuitous: a permissions check needs only
`os.Stat`.

This violates the CLAUDE.md invariant this phase promised not to weaken — *"Always zero
secrets from memory using `secutil.Wipe(buf)` in a `defer` immediately after allocating a
sensitive byte slice."* The key bytes never reach output, so the narrow output-disclosure
vector holds; the declared control does not.

**T-04-02 — all three declared exclusions are violated.** Verified individually:

- **config file →** `certPaths` (`daemon/doctor.go:150-170`) builds paths from
  `cfg.TLS.CertsDirectory`, `cfg.GaiaClientCertFile`, `cfg.GaiaClientKeyFile`; these reach
  command strings at `doctor.go:202`, `:206`, `:297` (`gaia clients register <name> -o %s`)
  and `:309` (`chmod 600 %s`).
- **certificate subject →** `callerIdentity` returns `cert.Subject.CommonName` verbatim
  (`doctor_daemon_checks.go:345-361`), interpolated at `:295` and `:321`
  (`gaia policy set %s <policy-file>`).
- **`--client` argument →** `cmd/doctor.go:73` assigns `ClientName: clientFlag` with **no**
  `validation.ValidateClient` call — `cmd/doctor.go` contains zero `validation.` references
  — reaching the same interpolations.

Chained with the acknowledged cwd-`gaia-config.yaml` discovery surface (T-03-02), an
attacker-writable `certs_directory` value flows unescaped into a string this phase's own
trust-boundary table describes as *"a command a human or agent is being invited to paste
and run."* That is exactly *"the injected-command path an agent would otherwise execute"*
the mitigation claims to close. **This lands squarely on the milestone's core value:
`remediation.command` exists to be executed unattended by an agent.**

### Open — non-blocking (below `high` threshold)

| Threat ID | Category | Component | Severity | Disposition | Status |
|-----------|----------|-----------|----------|-------------|--------|
| T-01-06 | Spoofing | brute-force via restart loop | medium | mitigate | open — below threshold |

Second clause verified: `selfUnlockFromPassphraseFile` routes through the unchanged
`d.UnlockDB` (`daemon/passphrase.go:74`) into the limiter (`daemon/daemon_crypto.go:179-186`),
adding no bypass. But `unlockAttempts` is an in-memory struct field (`daemon/daemon.go:84`),
never persisted — a restart resets it, so the counter cannot survive the named vector. The
effective limiter against a restart loop is scrypt N=2^17 cost alone.

### Closed (44)

All verified with file:line or executed-test evidence. Highlights:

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

1. **`## Threat Flags` missing from 4 of 6 summaries.** Present only in `01-03` and `01-06`.
   Absent from `01-01`, `01-02`, `01-04`, `01-05` — the four plans that introduced the most new
   surface (passphrase-file ingestion, on-disk key material, the doctor subsystem, the audit-marker
   metadata path). No executor-side record that new attack surface was surveyed for those plans.

2. **`list` / `write` / `delete` capabilities are never enforced in production.**
   `policy.CheckPermission` has exactly one call site — `daemon/daemon_secrets.go:103`
   (`GetSecret`, `CapabilityRead`). Pre-existing and outside this phase's register. Consequence
   introduced *by* this phase: `gaia doctor`'s `policy.access` reports *"X is permitted to list
   secrets"* based on a document no enforcement path consults for `list`. Both `ListSecrets`
   handlers succeed regardless of that verdict — a pass here is a statement about a document, not
   about enforcement. False-assurance risk adjacent to T-05-05 but outside its declared mitigation.

3. **Private key PEM read into an unwiped heap buffer** (`certs/inspect.go:59` via
   `doctor.go:289`). Basis for T-04-01; independently relevant to the CLAUDE.md wiping invariant.

4. **`admin_common_names` CN allow-list is an unregistered admin-minting path.**
   `admin_auth.go:39-43` grants admin to any CN in the allow-list (default `gaia_client`), so
   `gaia clients register gaia_client` mints an admin-equivalent identity through ordinary client
   registration. The caller must already be admin, so this is admin→admin, **not** an elevation —
   but the doc comment at `admin_auth.go:26-27` ("never applied to certificates issued through the
   RegisterClient RPC") is true only of the OU path and is misleading about the CN path.

5. **`gaia init` / `gaia setup` help omits unsafe-mode stickiness.** `cmd/init.go:53-74` and
   `cmd/setup.go:75-88` carry no "sticky in both directions / no migration path" text. T-06-03
   stays CLOSED because `configureUnsafeMode` prints the full banner (`cmd/daemon.go:352-365`)
   from all four unsafe entry points via `:297` — but the gap sits at the entry point that
   actually *creates* the sticky flag.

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

*Accepted risks do not resurface in future audit runs.*

**Not yet accepted — requires an explicit decision:** T-01-06 (restart-loop rate-limit reset)
is open below the blocking threshold. It is tracked, not accepted.

---

## Security Audit Trail

| Audit Date | Threats Total | Closed | Open | Run By |
|------------|---------------|--------|------|--------|
| 2026-08-11 | 47 | 44 | 3 (2 blocking) | gsd-security-auditor (ASVS L1, block_on: high) |

---

## Remediation Required Before Advancement

**T-04-01** — stop reading the private key. Either `os.Stat` the key path directly in
`checkCertPermissions` instead of routing through `InspectCertificate`, or split a
metadata-only path out of `InspectCertificate`. If any read remains, `defer secutil.Wipe`
the buffer in `certs/inspect.go`.

**T-04-02** — close the interpolation path. Validate `--client` with
`validation.ValidateClient` in `cmd/doctor.go` before it reaches `DoctorOptions`, and
either shell-quote or refuse to interpolate config-derived paths and certificate CNs into
`remediation.command`.

Then re-run `/gsd-secure-phase 01`.

**Alternative:** re-draft both mitigations to describe what the code actually does and
record the residuals as accepted risks. Neither may be marked closed as currently written.

---

## Sign-Off

- [x] All threats have a disposition (mitigate / accept / transfer)
- [x] Accepted risks documented in Accepted Risks Log
- [ ] `threats_open: 0` confirmed — **BLOCKED: threats_open: 2**
