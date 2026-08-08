# Phase 1: Unattended Onboarding Path - Research

**Researched:** 2026-08-09
**Domain:** Go CLI/daemon internals — credential distribution, non-interactive secret unlock, self-diagnosis tooling, config introspection, regression testing (Cobra + gRPC + BoltDB + mTLS, no new external dependencies)
**Confidence:** HIGH

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

D-01 through D-30, verbatim from `.planning/phases/01-unattended-onboarding-path/01-CONTEXT.md` `<decisions>`:

- **D-01:** Fix the existing `gaia clients register <name> -o <dir>` rather than adding a new command. No new surface; every doc and skill that already says "register" becomes correct instead of stale.
- **D-02:** The bundle is three files with hardened permissions: directory `0700`, `ca.crt` `0644`, `<name>.crt` `0644`, `<name>.key` `0600`. Fixed, predictable names an agent can hardcode. Nothing to `chmod` afterward. *(Today: cert `0644`, key `0600`, directory `0755`, no `ca.crt` at all.)*
- **D-03:** Re-running against an existing bundle **refuses** with a non-zero exit naming the conflicting file; `--force` overrides. A retrying agent must never silently invalidate a running service's certificate.
- **D-04:** `ca.crt` comes from a new `ca_certificate` field on the `RegisterClient` RPC response — not from the local certs directory. This is what makes `register` work when the CLI is on a different host from the daemon, which is the containerized case agents actually hit. — Reversibility: costly (proto change + regen + Go/JS/Rust client bindings).
- **D-05:** Output is a human summary (absolute paths + permissions) by default; `--json` emits `{client_name, ca_path, cert_path, key_path}`. Establishes the `--json` convention `doctor`/`config paths` reuse. — Reversibility: costly (field names become a contract).
- **D-06:** `gaia certs create-client` keeps its current behavior; only its help text changes, signposting it as the offline / no-daemon path, pointing at `clients register` as the normal path.
- **D-07:** `register` gains an optional `--policy <file>` that applies a policy in the same call. Without it, the summary states plainly that the client has no policy yet. No implicit privilege grant.
- **D-08:** `-o` keeps defaulting to `./certs`, but the summary resolves and prints the absolute path.
- **D-09:** `register` does **not** gain an `--admin` flag. Admin-marked certs remain issuable only via `certs create-client --admin`, which requires local CA access. — Reversibility: one-way in spirit (security-boundary decision).
- **D-10:** On Windows, apply modes best-effort (`os.Chmod` is a partial no-op there); summary and `doctor` state plainly that the OS did not enforce them. No Windows ACL codepath, no false "secured" claim.
- **D-11:** `gaia start` **self-unlocks** when the passphrase-file env var is set. One process, no ordering problem.
- **D-12:** The passphrase file must be `0400`/`0600` and owned by the running user. Anything looser is a hard startup failure. No `--allow-insecure` escape hatch. Mirrors SSH's private-key behavior.
- **D-13:** The inline `GAIA_PASSPHRASE` env var is **restricted to `--unsafe` / dev mode**. A safe-mode daemon rejects it (visible in `docker inspect`, `/proc/<pid>/environ`, systemd `Environment=`). — Reversibility: one-way (deliberate breaking change).
- **D-14:** That restriction reaches **all three** commands that read the var today — `init`, `unlock`, and `rotate-password`. `init` and `rotate-password` accept the same passphrase-file mechanism as `start`. *(Affects `cmd/init.go:143`, `cmd/state.go:59`, `cmd/rotate.go:101`.)*
- **D-15:** "Not recoverable from the process afterward" means: read the file into a `[]byte` (never a `string`), derive the key, `defer secutil.Wipe(buf)`, and unset the pointer env var. Testable by asserting the buffer is zeroed. **No** `mlock`, **no** deleting the passphrase file.
- **D-16:** A valid, correctly-permissioned file with the **wrong passphrase** is a startup failure: log to audit, exit with a distinct non-zero code, do not leave a listener up.
- **D-17:** The mechanism is named `GAIA_PASSPHRASE_FILE` (env var) with a matching `--passphrase-file` flag; **the flag wins over the env var**. `_FILE` suffix follows Docker/Postgres convention. No systemd `$CREDENTIALS_DIRECTORY` discovery rule.
- **D-18:** Doctor diagnoses the caller's configured identity by default; `--client <name>` diagnoses a named client's policy access instead.
- **D-19:** All checks run. Three verdicts: pass / fail / skipped, where `skipped` carries its reason. Local checks still run with no daemon.
- **D-20:** Exit code is 0 = all pass, 1 = any fail. Skipped alone does not fail the run.
- **D-21:** Each check in `--json` carries an immutable `id`, a `status`, a human `message`, and a `remediation` object with a copy-exact `command` plus a docs URL. — Reversibility: one-way (published contract).
- **D-22:** Doctor works before `init` — no database, no config, no certs. Every check reports honestly using the same ids and remediation shape.
- **D-23:** Doctor's policy probes are audited, under their own distinct diagnostic event type.
- **D-24:** Checks register against a small internal interface; the shipped set is exactly the five ONBRD-03 checks (daemon reachable, database unlocked, certificates present/valid/correctly-permissioned, policy permits the caller). Extensible in code, closed as a contract. No third-party plugin API.
- **D-25:** Create a `gaia config` command group containing exactly one subcommand, `paths`. `--json` mirrors doctor's convention.
- **D-26:** Each row shows resolved absolute path + which layer won (default / config file / `GAIA_*` env / flag) + whether the file exists.
- **D-27:** The audit-log row reports reality, not invented structure — read the configured audit backend list. **Do not** add a `GAIA_AUDIT_FILE` env var or a per-OS audit default.
- **D-28:** `config paths` works before `init`, like doctor: prints platform defaults with source = `default` and exists = `false`.
- **D-29:** ONBRD-06 is text only, zero behavior change: every entry point's Cobra `Long` help opens with when to use it and when not to; `gaia --help` carries a short situation→command table. Entry points are **not** narrowed or deprecated.
- **D-30:** One explicit table-driven test in `daemon/daemon_test.go` covering all four rows of the safe/unsafe matrix, named so a failure states which combination broke, run in CI on every push. Scoped to the unit matrix.

### Claude's Discretion

- Plan decomposition — whether the five surfaces ship as one plan or several, and in what order.
- How `gaia dev` and `--ephemeral` interact with the new self-unlock path (they already auto-unlock via `resolveDevPassphrase`; D-13 leaves inline env legal there).
- Whether `register --json` and `doctor --json` share a common output helper in `cmd/`.
- Exact wording of help text and remediation strings.
- Whether `doctor`'s certificate-validity check also warns on near-expiry (note: certificate expiry/renewal as a *feature* is v2 — PRODV2-04 — so keep this to a report, not a renewal path).

### Deferred Ideas (OUT OF SCOPE)

- **Windows ACL support for credential files** — D-10 ships best-effort `chmod` plus an honest note. Real owner-only ACLs via `golang.org/x/sys/windows` were considered and set aside.
- **`mlock` on the passphrase buffer** — considered under D-15 and rejected: it hardens one link while the derived master key already sits unlocked in memory.
- **Deleting the passphrase file after first read** — considered under D-15 and rejected: breaks restart-in-place, which systemd does by default.
- **`gaia config show`** (fully resolved effective config) — a natural sibling of `config paths`, but a second capability; printing config risks surfacing values that should not be printed.
- **`GAIA_AUDIT_FILE` env override + per-OS audit default** — would make the `config paths` table symmetric, but changes audit configuration semantics. Candidate for Phase 2 REF-03 or a later milestone.
- **Narrowing the entry points** (making `dev` canonical, demoting `start --unsafe`) — explicitly rejected under D-29.
- **CLI-level integration test harness** — D-30 scopes ONBRD-07 to a unit matrix; the end-to-end `gaia start` harness is tracked as **PRODV2-03**.
- **Certificate expiry checking and renewal warnings** — already tracked as **PRODV2-04**. Doctor may *report*, but must not grow a renewal path.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description | Research Support |
|----|-------------|------------------|
| ONBRD-01 | A single command emits `ca.crt`, the client certificate, and the client key to a chosen directory with correct file permissions | D-01–D-10 mapped to `cmd/clients.go` rewrite + `proto/gaia.proto` `ca_certificate` field (D-04); see Architecture Patterns Pattern 1, Code Examples "RegisterClient handler", Common Pitfalls #3, Runtime State Inventory (existing-bundle refusal behavior) |
| ONBRD-02 | Daemon can unlock non-interactively from a passphrase file referenced by an env var, reading it once at startup and wiping it from memory afterward | D-11–D-17 mapped to `daemon.Start()` hook (not `cmd/`-only); see System Architecture Diagram, Pattern 3 (passphrase-file read + wipe), Common Pitfalls #1–#2, Security Domain threat table |
| ONBRD-03 | `gaia doctor` reports each precondition — daemon reachable, database unlocked, certificates present/valid/correctly-permissioned, policy permits the caller — with pass/fail and a remediation hint per check | D-18–D-24 mapped to new `daemon/doctor.go` `Checker` interface; see Architecture Patterns Pattern 2, Don't Hand-Roll (reuse `setup.go`'s cert-expiry/permission-check logic), Validation Architecture requirement map |
| ONBRD-04 | `gaia doctor --json` emits machine-readable output an agent can parse to decide its next action | D-21 mapped to `CheckResult` struct with immutable `id`/`remediation.command`/`remediation.docs_url`; see Pattern 2 code example |
| ONBRD-05 | `gaia config paths` shows the resolved locations of database, config, certs, log, and audit log for the current platform | D-25–D-28 mapped to exporting `getDefault*Path` resolvers with provenance; see Common Pitfalls #5 (env-var coverage gaps), Recommended Project Structure (`cmd/config_paths.go`) |
| ONBRD-06 | Command help signposts which entry point to use, so `init` vs `setup` vs `start` vs `--unsafe` vs ephemeral has one obvious answer per situation | D-29 mapped to `root.go` + each command's `Long` field, text-only; see Validation Architecture (manual-only test type) |
| ONBRD-07 | The four-row safe/unsafe database matrix still holds after the onboarding changes (regression guard on a load-bearing security boundary) | D-30 mapped to consolidating existing partial tests (`TestStart_SafeDB_RefusesUnsafeFlag`, `TestStart_UnsafeDB_RefusesSafeStart`) into one named table-driven test; see Code Examples "existing four-row matrix logic", Validation Architecture requirement map |
</phase_requirements>

## Summary

This phase is pure modification of an existing, well-factored Go codebase — there is no new framework or library to learn, only new commands and one proto field layered onto patterns the codebase already uses five times over (Cobra command + `RunE`, gRPC admin handler behind `isLocked`/`authorizeAdmin`, `os.MkdirAll`/`os.WriteFile` with explicit modes, `huh` prompts, `NewGaiaError`/hint chains). Every one of the seven ONBRD requirements has a close analog already in the tree: `register` already writes cert+key (just missing `ca.crt` and correct permissions); `resolveDevPassphrase` in `cmd/dev.go` already implements a flag→env→prompt precedence chain (missing only the file source); `config.go`'s four `getDefault*Path` functions already contain every path `config paths` must expose (they're just unexported); `checkUnsafeModeConsistency` already enforces three of the four safe/unsafe matrix rows and is unit-tested for two of them. The work is expansion and exposure, not invention.

The two decisions with real design weight are D-04 (CA cert must travel over the `RegisterClient` RPC response, not be read from local disk, because the containerized case has CLI and daemon on different hosts) and D-11 (self-unlock happens inside `Daemon.Start()`, not as a second CLI-driven `Unlock` RPC call, because `gaia start` today opens the DB but never calls `UnlockDB` — it hands control to `select { case <-d.stopChannel: ... }` while still locked). Both require touching the daemon's core lifecycle path, not just `cmd/`. Everything else (doctor, config paths, help text, the regression test) is additive and low-risk.

**Primary recommendation:** Implement in five vertical slices ordered by dependency: (1) proto change (`ca_certificate` field) + regenerate + `register` rewrite, since libs/go/js/rust regeneration is the slowest feedback loop and should start first; (2) passphrase-file self-unlock in `Daemon.Start()` + the three `GAIA_PASSPHRASE` restriction sites; (3) `gaia doctor` as a new internally-testable check package; (4) `gaia config paths` by exporting the existing resolvers with provenance tracking; (5) help-text signposting + the ONBRD-07 matrix test, which touch the surfaces from (1)-(4) and should land last so their wording reflects the finished behavior.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary Tier | Rationale |
|------------|-------------|----------------|-----------|
| Credential bundle emission (`clients register`) | API / Backend (daemon `RegisterClient` RPC + cert signing) | CLI (`cmd/clients.go` writes files) | CA cert and client cert are daemon-signed artifacts; CLI is a thin writer of what the RPC returns (D-04 makes this explicit — no local-disk CA read) |
| Non-interactive unlock (`GAIA_PASSPHRASE_FILE`) | API / Backend (`daemon.Start()` / `UnlockDB`) | CLI (`cmd/daemon.go` reads the flag/env, passes the path down) | Unlock is a daemon lifecycle operation; the file read must happen in the same process that holds `d.key` in memory — a separate CLI process cannot wipe the daemon's key |
| `gaia doctor` | CLI (new `cmd/doctor.go`, thin) | API / Backend (checks dial the daemon via `grpcclient`, and probe policy access via `GaiaClient` RPCs) | Checks are business logic and must be independently unit-testable per D-24 — belongs in a `daemon`-adjacent package, not inline in `cmd/`, mirroring the existing CLI-thin/daemon-thick split |
| `gaia config paths` | Config / Backend (`config` package, exporting existing resolvers) | CLI (`cmd/config.go` new group, formats table/JSON) | Path resolution logic already lives in `config.go`; this is exposure, not new logic |
| Entry-point help signposting | CLI (Cobra `Long` fields, `root.go`) | — | Text-only; no other tier involved |
| Safe/unsafe matrix regression test | API / Backend (`daemon/daemon_test.go`) | — | Tests the daemon's own state-machine invariant, not CLI wiring |

## Package Legitimacy Audit

No new external packages are introduced by this phase. All required functionality (`os.Chmod`, `filepath`, `crypto/x509`/`encoding/pem` for cert inspection, `encoding/json` for `--json` output, `net` for reachability checks) is Go standard library, and all daemon/gRPC/Cobra/BoltDB work reuses dependencies already in `apps/gaia/go.mod` (`github.com/spf13/cobra`, `google.golang.org/grpc`, `google.golang.org/protobuf`, `go.etcd.io/bbolt`, `golang.org/x/crypto`, `golang.org/x/term`) `[VERIFIED: apps/gaia/go.mod:16-23]`:
```
16	github.com/spf13/cobra v1.10.2
18	go.etcd.io/bbolt v1.4.3
19	golang.org/x/crypto v0.52.0
22	google.golang.org/grpc v1.81.1
23	google.golang.org/protobuf v1.36.11
```

| Package | Registry | Age | Downloads | Source Repo | Verdict | Disposition |
|---------|----------|-----|-----------|-------------|---------|-------------|
| *(none — no new packages)* | — | — | — | — | — | N/A |

**Packages removed due to `[SLOP]` verdict:** none
**Packages flagged as suspicious `[SUS]`:** none

The proto regeneration step (`make protoc`, `make protoc-client-go`, `make protoc-client-js`) uses the same `protoc-gen-go`/`protoc-gen-go-grpc` toolchain already pinned in `.github/workflows/ci.yml` `[VERIFIED: .github/workflows/ci.yml:35-40]` — no new tool to install.

## Architecture Patterns

### System Architecture Diagram

```
Unattended agent / script
        │
        ├─▶ gaia clients register <name> [--policy <file>] [--json] ──────────┐
        │        │                                                             │
        │        ▼                                                             │
        │   cmd/clients.go: RunE                                               │
        │        │ gRPC RegisterClient(ClientName)                             │
        │        ▼                                                             │
        │   daemon: gaiaAdminServer.RegisterClient                             │
        │        │  ├─ isLocked check → FailedPrecondition                     │
        │        │  ├─ certs.GenerateClientCertificateData(caCert, caKey)      │
        │        │  ├─ d.RegisterClient(name) → BoltDB clients bucket          │
        │        │  └─ [NEW] PEM-encode d.caCert → ca_certificate field        │
        │        ▼                                                             │
        │   RegisterClientResponse{certificate, private_key, ca_certificate}   │
        │        │                                                             │
        │        ▼                                                             │
        │   cmd/clients.go writes: dir 0700, ca.crt 0644, <name>.crt 0644,     │
        │                          <name>.key 0600 (refuse-unless---force)     │
        │        │                                                             │
        │        ▼                                                             │
        │   Agent now has ca.crt + cert + key ─────────────────────────────────┘
        │
        ├─▶ GAIA_PASSPHRASE_FILE=/run/secrets/gaia-pass gaia start
        │        │
        │        ▼
        │   cmd/daemon.go: startCmd.RunE
        │        │ resolves --passphrase-file / GAIA_PASSPHRASE_FILE (flag wins)
        │        ▼
        │   daemon.Start(cfg)
        │        │  ├─ openDB() + checkUnsafeModeConsistency() [existing]
        │        │  ├─ [NEW] if passphrase-file path set:
        │        │  │     read file (perm check → hard fail if loose)
        │        │  │     UnlockDB(passphraseBytes)  [wipe immediately after]
        │        │  │     wrong passphrase → distinct exit code, audit event, no listener
        │        │  ├─ start gRPC listener
        │        │  └─ d.isLocked = false (was: always true in safe/unsafe mode)
        │        ▼
        │   Orchestrator sees: process up AND unlocked, no second "unlock" step
        │
        └─▶ gaia doctor [--client <name>] [--json]
                 │
                 ▼
            cmd/doctor.go: RunE
                 │  runs registered Checks (daemon package, independently testable)
                 │  ┌─ daemon.reachable   (dial via grpcclient)
                 │  ├─ database.unlocked (GetStatus RPC or local DB inspection)
                 │  ├─ cert.present/valid/permissions (local file + x509 parse, works pre-init)
                 │  └─ policy.access     (GaiaClient.ListSecrets probe, audited under its own event)
                 ▼
            pass/fail/skipped per check, id + message + remediation{command, docs_url}
                 │
                 ▼
            exit 0 (all pass) / 1 (any fail); --json mirrors human output 1:1
```

### Recommended Project Structure
```
apps/gaia/
├── cmd/
│   ├── clients.go         # MODIFIED: register — ca.crt, permissions, refuse/--force, --policy, --json
│   ├── certs.go           # MODIFIED: create-client Long text only (D-06)
│   ├── daemon.go          # MODIFIED: start — --passphrase-file flag, self-unlock wiring
│   ├── state.go           # MODIFIED: unlock — reject GAIA_PASSPHRASE in safe mode (D-13/D-14)
│   ├── init.go             # MODIFIED: promptForPassphrase — same env restriction + file source
│   ├── rotate.go           # MODIFIED: same env restriction
│   ├── dev.go              # UNCHANGED behavior; resolveDevPassphrase stays unsafe-mode-only
│   ├── root.go             # MODIFIED: --help situation→command table (D-29)
│   ├── doctor.go           # NEW: `gaia doctor` command, thin — delegates to daemon/doctor package
│   └── config_paths.go     # NEW: `gaia config paths` command group
├── daemon/
│   ├── doctor.go           # NEW: Check interface, registered checks, run/report logic (D-24)
│   ├── daemon_lifecycle.go # MODIFIED: Start() — passphrase-file self-unlock hook
│   ├── daemon_crypto.go    # UNCHANGED (UnlockDB/InitializeDB signatures already fit)
│   └── daemon_test.go      # MODIFIED: ONBRD-07 table-driven 4-row matrix test (D-30)
├── config/
│   └── config.go           # MODIFIED: export path resolvers + provenance (default/config/env/flag)
└── proto/                  # generated — do not hand-edit
proto/
└── gaia.proto               # MODIFIED: RegisterClientResponse.ca_certificate (D-04)
```

### Pattern 1: Cobra command with `--json` twin output
**What:** Every new/changed command that emits machine-readable output (`register`, `doctor`, `config paths`) follows the same shape: human summary to stdout by default, `--json` flag switches to a single `json.Marshal` of a typed struct with stable field names.
**When to use:** Any command an agent branches on (D-05, D-21, D-26 all specify this).
**Example (existing precedent, `cmd/export_stream.go`'s streaming encoder is the closest analog — but for a single-shot struct, the pattern is simpler):**
```go
// Source: apps/gaia/cmd/clients.go (existing, to be extended) — pattern for the *shape*,
// not the exact code (register today has no --json branch; this is the target pattern).
type registerResult struct {
    ClientName string `json:"client_name"`
    CAPath     string `json:"ca_path"`
    CertPath   string `json:"cert_path"`
    KeyPath    string `json:"key_path"`
}

if jsonOutput {
    return json.NewEncoder(os.Stdout).Encode(registerResult{...})
}
fmt.Printf("  ✓ CA certificate saved to: %s\n", absCAPath)
```
Discretion item from CONTEXT.md: whether `register --json` and `doctor --json` share a common output helper in `cmd/` is left to planning — given both need only a single flat struct marshal, a shared `emitJSON(w io.Writer, v any) error` helper in a new `cmd/output.go` is the minimal-footprint choice; a heavier shared "encoder" abstraction (like `StreamEncoder` in `export_stream.go`) is unwarranted for single-object output.

### Pattern 2: Check interface for `doctor` (D-24)
**What:** A small internal interface so each of the five ONBRD-03 checks is independently unit-testable, with a closed, generated-into-docs list.
**When to use:** `daemon/doctor.go` (new file).
**Example (new code, following the existing `AuditLogger`-interface convention in `audit/backend.go` — "-er" suffix for action-oriented interfaces per CLAUDE.md conventions):**
```go
// Package daemon (new file: doctor.go)
type CheckStatus string

const (
    CheckPass    CheckStatus = "pass"
    CheckFail    CheckStatus = "fail"
    CheckSkipped CheckStatus = "skipped"
)

type CheckResult struct {
    ID          string      `json:"id"`          // immutable, e.g. "cert.permissions"
    Status      CheckStatus `json:"status"`
    Message     string      `json:"message"`
    Remediation *Remediation `json:"remediation,omitempty"`
}

type Remediation struct {
    Command string `json:"command"`
    DocsURL string `json:"docs_url"`
}

// Checker is implemented by each of the five ONBRD-03 checks.
type Checker interface {
    ID() string
    Run(ctx context.Context, opts DoctorOptions) CheckResult
}
```
This mirrors the existing sentinel-error-plus-typed-error pattern in `internal/errors/errors.go` (immutable identifiers, structured detail) rather than inventing a new taxonomy — consistent with the "reuse these rather than inventing a parallel taxonomy" instruction in CONTEXT.md's Established Patterns.

### Pattern 3: Passphrase-file read with correct memory hygiene (D-15)
**What:** Read into `[]byte` (never `string`), derive key, wipe, unset the *file-path* env var pointer (not the passphrase itself, since the passphrase never enters the env in this path).
**When to use:** New self-unlock code path in `daemon.Start()` or a small helper it calls.
**Example (new code, following the existing `secutil.WipeBytes` deferred-wipe convention seen in `cmd/state.go` and `cmd/rotate.go`):**
```go
// Source: pattern established in apps/gaia/cmd/state.go:56-76 (unlockCmd.RunE),
// adapted for file-based, in-process (not gRPC-relayed) reading.
func readPassphraseFile(path string) (passphrase []byte, err error) {
    info, err := os.Stat(path)
    if err != nil {
        return nil, fmt.Errorf("passphrase file: %w", err)
    }
    if runtime.GOOS != "windows" {
        if perm := info.Mode().Perm(); perm&0077 != 0 {
            return nil, fmt.Errorf(
                "passphrase file %s has mode %o; must be 0600 or stricter (like an SSH private key)",
                path, perm)
        }
    }
    passphrase, err = os.ReadFile(path)
    if err != nil {
        return nil, fmt.Errorf("passphrase file: %w", err)
    }
    return passphrase, nil
}

// caller:
passphrase, err := readPassphraseFile(passphraseFilePath)
if err != nil { return err }
defer secutil.WipeBytes(passphrase)
if err := d.UnlockDB(string(passphrase)); err != nil { // see Pitfall 1 below re: string conversion
    // distinct exit code + audit event, no listener started
}
```
**Important existing-code caveat:** `UnlockDB(passphrase string)` `[VERIFIED: apps/gaia/daemon/daemon_crypto.go:201]` takes a `string`, not `[]byte` — every existing caller (`cmd/state.go:89`, `cmd/dev.go:105`) already converts to `string` before calling it, which defeats byte-level wiping at that boundary (Go strings are immutable and outlive any wipe on the source `[]byte`). D-15 constrains this codebase's *new* code to read into `[]byte` and wipe that buffer, but the `string(passphrase)` conversion at the `UnlockDB` call site is pre-existing and outside this phase's stated scope — flag it in the plan as a residual gap (the string copy is short-lived and garbage-collected, not a new regression) rather than silently "fixing" `UnlockDB`'s signature, which would ripple into `cmd/dev.go`'s already-shipped auto-unlock path.

### Anti-Patterns to Avoid
- **Reading the CA cert from local disk for `register`'s `ca.crt` output:** Breaks the containerized case (CLI on a different host from the daemon) that D-04 exists to fix. Must come from the RPC response.
- **Adding a fourth passphrase-resolution path (systemd `$CREDENTIALS_DIRECTORY`):** Explicitly rejected by D-17 as "not worth the explanation cost." Two sources only: `--passphrase-file` flag (wins) and `GAIA_PASSPHRASE_FILE` env var.
- **`mlock`, deleting the passphrase file after read, or any codepath dependent on it:** Explicitly deferred (see Deferred section of CONTEXT.md) — do not build these thinking they are "more secure"; they were considered and rejected.
- **Doctor checks that silently return "pass" when the daemon is unreachable:** D-19 requires `skipped` with a reason. A check that can't run must never report `pass`.
- **Doctor policy probes going through an unaudited backdoor RPC:** D-23 requires the probe itself to be an audited call under a distinct diagnostic event type — do not add a policy-check codepath that bypasses `audit.NewInterceptor`.

## Don't Hand-Roll

| Problem | Don't Build | Use Instead | Why |
|---------|-------------|-------------|-----|
| Passphrase-file permission checking | Custom cross-platform ACL library | `os.Stat(...).Mode().Perm()` bitmask check (`perm&0077 != 0`), Unix-only, matching the pattern already used in `cmd/setup.go`'s `runSecurityAudit` (`perm&0077 != 0` check on the DB file) `[VERIFIED: apps/gaia/cmd/setup.go:732]` | The codebase already has this exact check inline; reuse the idiom rather than inventing ACL-aware logic. Windows enforcement is explicitly out of scope (D-10 precedent: best-effort + honest reporting, no ACL codepath) |
| Certificate validity/expiry parsing for `doctor`'s cert check | Custom X.509 parser | `crypto/x509.ParseCertificate` + `cert.NotAfter`, exactly as already implemented in `cmd/setup.go`'s `checkCertExpiry` closure `[VERIFIED: apps/gaia/cmd/setup.go:654-674]` | Working code already exists in-tree for this; doctor's cert-validity check should call the same logic (extract into a shared helper if `setup.go`'s `runSecurityAudit` and the new doctor check would otherwise duplicate it) |
| JSON/structured CLI output | Ad-hoc `fmt.Printf` string building parsed downstream by agents | `encoding/json` (stdlib) marshal of a typed struct | `secrets export --format json` uses a hand-rolled streaming encoder for a genuinely streaming use case; register/doctor/config-paths are single-shot structs and don't need that complexity — plain `json.Marshal` is correct here |
| Passphrase strength validation | Custom entropy checker | `wagslane/go-password-validator` via `encrypt.ValidatePassword`, already wired into `init.go`, `setup.go`, `rotate.go` | Already the standard library-of-choice in this codebase (documented in CLAUDE.md Key Dependencies); do not add a second validator for the file-based init/rotate-password paths |

**Key insight:** Nearly every "new" capability in this phase (permission checks, cert parsing, passphrase precedence, JSON output) has a working reference implementation already committed somewhere in `apps/gaia/`. The main risk is duplicating logic instead of extracting/reusing it — e.g., certificate expiry parsing exists once in `setup.go` and must not be reimplemented a second time in `doctor.go`.

## Runtime State Inventory

**Trigger check:** This phase changes credential file formats/permissions (D-02), removes an unlock path from safe mode (D-13/D-14), and changes proto wire format (D-04). It is not a pure rename, but it does change on-disk and over-the-wire contracts, so the equivalent audit applies.

| Category | Items Found | Action Required |
|----------|-------------|------------------|
| Stored data | No BoltDB schema change. `unsafeModeKey`/`derivationVersionKey` metadata keys `[VERIFIED: apps/gaia/daemon/daemon.go:28-32]` (`metaPrefix = "gaia:internal:cmfk1rbd000000m74bic9evy3"`, `saltKey`, `keyHashKey`, `unsafeModeKey`, `derivationVersionKey`) are read-only inputs to this phase's doctor/matrix-test work, not modified. | None — no migration. |
| Live service config | None. No n8n/Datadog/webhook-style external services in this codebase; `audit.backends[].type == "webhook"` config is user-supplied and untouched by this phase. | None. |
| OS-registered state | None. No systemd units, launchd plists, or Task Scheduler entries are created or modified by this phase (deploy/systemd unit files are out of this phase's scope — Phase 3). | None. |
| Secrets/env vars | `GAIA_PASSPHRASE` inline env var becomes **rejected** in safe mode at three call sites (`cmd/init.go:143`, `cmd/state.go:59`, `cmd/rotate.go:101` per D-14's own line citations) `[VERIFIED: apps/gaia/cmd/init.go:143, apps/gaia/cmd/state.go:59, apps/gaia/cmd/rotate.go:101]`. This is a **breaking behavior change**, not a rename — any operator or CI script currently exporting `GAIA_PASSPHRASE` against a safe-mode daemon will start failing after this phase ships. Document as a breaking change in the plan; no data migration possible (it's a runtime input, not stored state). | Code edit only; no data to migrate. Must be called out prominently since it changes existing operational behavior for any current safe-mode user. |
| Build artifacts | Regenerating `proto/gaia.proto` requires `make protoc && make protoc-client-go && make protoc-client-js` and touches `apps/gaia/proto/*.pb.go` (generated, never hand-edited). `RegisterClient`/`RegisterClientResponse` is defined **only** in `proto/gaia.proto` under `service GaiaAdmin`; `proto/gaia-client.proto` declares only `service GaiaClient { GetSecret, ListSecrets }` with no `RegisterClient` `[VERIFIED: proto/gaia-client.proto:9-13]` — so the `ca_certificate` field does **not** need mirroring into `gaia-client.proto`, and the CI proto-sync check (which only diffs `gaia-client.proto` copies) is unaffected by this change. | Run `make protoc` (regenerates `apps/gaia/proto/*.pb.go` from `gaia.proto` only) — `make protoc-client-go`/`make protoc-client-js` are not required for this specific field since it's admin-only. |

**Existing credential files already on disk (pre-phase):** Any directory previously populated by `gaia clients register` has certs at `0644`/keys at `0600` in a `0755` directory with **no** `ca.crt`. D-03's "refuse unless `--force`" behavior means re-running `register` against such a directory today will hit the new refusal logic on the first run after this phase ships (no `ca.crt` present is not itself a conflict, but the existing `.crt`/`.key` files are) — this is expected and matches D-03's intent, but the plan should note that *existing* deployments upgrading past this phase will see their first post-upgrade `register` fail without `--force` unless they're registering a genuinely new client name.

## Common Pitfalls

### Pitfall 1: `UnlockDB` takes a `string`, not `[]byte`
**What goes wrong:** `daemon.UnlockDB(passphrase string) error` `[VERIFIED: apps/gaia/daemon/daemon_crypto.go:201]` forces every caller — including the new self-unlock path — to convert the wiped `[]byte` into an immutable Go `string` before calling it, which creates a second, unwipeable copy of the passphrase in memory for the (short) lifetime of that string.
**Why it happens:** `UnlockDB`'s signature predates D-15's memory-hygiene requirement and is shared by the gRPC `Unlock` RPC handler (which receives a `string` from `UnlockRequest.Passphrase` — protobuf strings, not bytes) and `cmd/dev.go`'s existing auto-unlock call.
**How to avoid:** Accept this as a known, bounded gap for this phase — do not attempt to change `UnlockDB`'s signature (that ripples into the proto `UnlockRequest` message and `cmd/dev.go`), but do wipe the `[]byte` you read from the file immediately in a `defer` so the *file-sourced* copy is minimized, and note in the plan that the derived `string` is a pre-existing, out-of-scope limitation rather than a regression introduced by this phase.
**Warning signs:** A code reviewer or `gsd-verify-work` flags "passphrase isn't wiped" — check whether the flag is about the *new* `[]byte` (must be wiped, testable) or the *pre-existing* `string` conversion at the `UnlockDB` boundary (out of scope, already present in `cmd/dev.go`).

### Pitfall 2: `daemon.Start()` never calls `UnlockDB` today — self-unlock is new control flow, not a flag check
**What goes wrong:** Assuming `Start()` "just needs a flag added" and missing that the entire unlock step is currently absent from the safe-mode startup path. `[VERIFIED: apps/gaia/daemon/daemon_lifecycle.go:67-84]` shows `Start()` opens the DB (`openDB()`), checks unsafe-mode consistency, and falls through to starting the gRPC listener with `d.isLocked = !d.ephemeralMode` — i.e., `true` for a normal safe-mode start, with no unlock call at all outside ephemeral mode.
**Why it happens:** Today, unlocking is *always* a separate, explicit step — either a human running `gaia unlock` after `gaia start`, or the daemon starting pre-unlocked only in ephemeral mode (which auto-generates a random session passphrase and unlocks immediately, lines 51-66).
**How to avoid:** The self-unlock hook belongs between `checkUnsafeModeConsistency()` (line 76-82) and setting `d.status = StatusRunning` (line 124) — before the listener starts serving, so a failed unlock never lets a request through. On unlock failure (D-16), the daemon must exit non-zero without ever reaching `net.Listen`.
**Warning signs:** A plan that only touches `cmd/daemon.go` and never touches `daemon/daemon_lifecycle.go` has not actually implemented D-11 — the unlock has to happen daemon-side (same process holding `d.key`), and `cmd/` is a thin wrapper per CLAUDE.md conventions.

### Pitfall 3: `RegisterClient`'s admin gate and the daemon-locked precondition both apply
**What goes wrong:** Forgetting that `register` requires the daemon to be **both** running and **unlocked**, and the caller must present an **admin** certificate. `[VERIFIED: apps/gaia/daemon/grpc_service.go:271-273]` shows `RegisterClient` returns `FailedPrecondition` if `s.d.isLocked`; separately, `admin_auth.go`'s `authorizeAdmin` (lines 53-83) rejects any non-admin-OU/non-allow-listed CN caller before the handler even runs, for any method under `/gaia.GaiaAdmin/`.
**Why it happens:** Both checks are transparent to a human running `gaia clients register` interactively after `gaia unlock`, but an agent scripting the full unattended path (register → get certs → connect) needs the daemon unlocked *before* calling register — meaning the self-unlock work (ONBRD-02) is a hard prerequisite for the credential-bundle flow (ONBRD-01) to be usable unattended, even though they're separate requirements.
**How to avoid:** Sequence the plan so passphrase-file self-unlock lands before or alongside the `register` changes if any planned verification step tries to exercise the full unattended flow end-to-end; document the dependency explicitly if plans are split.
**Warning signs:** An integration/verification step that calls `gaia clients register` against a freshly-`gaia start`'d (but not unlocked) daemon and gets a confusing `FailedPrecondition` instead of the intended "credentials work" proof.

### Pitfall 4: Windows `os.Chmod` is a near-total no-op for the "0700 directory, 0644/0600 files" model
**What goes wrong:** Assuming `os.Chmod(path, 0600)` on Windows actually restricts access to the owner. It does not.
**Why it happens:** Go's `os` package on Windows only maps the read-only *file attribute* (all-or-nothing `0444` vs `0666`); it does not distinguish user/group/other bits and cannot express "owner-only" `[CITED: github.com/golang/go/issues/70524 — "the os package does not attempt to distinguish between the user/group/other bits, and it is not possible to create a file readable only by the current user"]`. A real fix requires Windows ACL manipulation (e.g., via `golang.org/x/sys/windows` or a helper library like `github.com/hectane/go-acl`), which D-10 and the Deferred section explicitly reject for this phase.
**How to avoid:** Match D-10 exactly: call `os.Chmod` best-effort (it will not error, it just won't do what the Unix mental model expects), and have both the `register` summary and `doctor`'s `cert.permissions` check state plainly on Windows that the OS did not enforce the requested mode — never print "secured" on Windows.
**Warning signs:** A `doctor` check or `register` summary that reports "permissions: 0600 ✓" on Windows without a caveat is asserting something Go cannot actually guarantee there.

### Pitfall 5: `loadConfigFromEnv` covers 7 vars today, but `certs_directory`'s file-level names (`ca_cert`, `server_cert`, `server_key`) have **no** env override
**What goes wrong:** Assuming `config paths` can report an env-var source for every row (D-26 wants "which layer won"). `[VERIFIED: apps/gaia/config/config.go:371-404]` — `loadConfigFromEnv` only reads `GAIA_LISTEN_ADDR`, `GAIA_DB_FILE`, `GAIA_DAEMON_TIMEOUT`, `GAIA_LOG_FILE`, `GAIA_LOG_LEVEL`, `GAIA_CERTS_DIR`, `GAIA_CLIENT_TIMEOUT` — seven variables total, none of which cover the individual cert filenames (`ca.crt`/`server.crt`/`server.key` are config-file-only, defaulted in `NewDefaultConfig()`).
**Why it happens:** The cert *directory* has an env override; the cert *filenames within it* do not.
**How to avoid:** `config paths`' rows for `ca_cert`/`server_cert`/`server_key` (if surfaced as individual rows at all — D-26 lists database/config/certs/log/audit-log as the five categories, so cert *filenames* may not need their own rows, only the certs *directory*) should report source as `default` or `config file`, never `env`, since no such env var exists. Do not invent a `GAIA_CA_CERT_FILE`-style var to fill the gap — out of scope, matches the same "do not add a `GAIA_AUDIT_FILE` env var" restraint in D-27.
**Warning signs:** A `config paths` implementation that claims an env-var source for a field with no corresponding `os.Getenv` call in `loadConfigFromEnv`.

## Code Examples

### Existing `--unsafe` config rewrite pattern to follow for `--passphrase-file`
```go
// Source: apps/gaia/cmd/daemon.go:206-245 (configureUnsafeMode) — the established
// pattern for "resolve a flag, validate, mutate cfg, return error on failure"
// that --passphrase-file / GAIA_PASSPHRASE_FILE resolution should follow.
func configureUnsafeMode(cfg *config.Config) error {
    dir := unsafeDir
    if dir == "" {
        dir = "gaia-dev"
    }
    absDir, err := filepath.Abs(dir)
    if err != nil {
        return fmt.Errorf("failed to resolve unsafe dir path: %w", err)
    }
    // ... creates dirs, mutates cfg fields, returns error — no side-channel state
}
```

### Existing four-row matrix logic under test today (extend, don't replace)
```go
// Source: apps/gaia/daemon/daemon_lifecycle.go:228-254 (checkUnsafeModeConsistency)
// Already covers 2 of 4 rows in daemon_test.go (TestStart_SafeDB_RefusesUnsafeFlag,
// TestStart_UnsafeDB_RefusesSafeStart at lines 411/447). D-30 wants ONE table-driven
// test naming all four rows explicitly, in this same file.
switch {
case !dbIsUnsafe && d.unsafeMode:
    return fmt.Errorf("database was created without --unsafe and cannot be started in unsafe mode")
case dbIsUnsafe && !d.unsafeMode:
    return fmt.Errorf("database was created in unsafe mode; you must pass --unsafe to start it")
}
return nil
```

### RegisterClient handler — where `ca_certificate` gets added (D-04)
```go
// Source: apps/gaia/daemon/grpc_service.go:271-293 (current) — target shape after D-04:
func (s *gaiaAdminServer) RegisterClient(_ context.Context, req *pb.RegisterClientRequest) (*pb.RegisterClientResponse, error) {
    if s.d.isLocked {
        return nil, status.Error(codes.FailedPrecondition, gaiaerrors.ErrDaemonLocked.Error())
    }
    if err := validation.ValidateClient(req.ClientName); err != nil {
        return nil, mapErrorToGRPCStatus(err)
    }
    certPEM, keyPEM, err := certs.GenerateClientCertificateData(req.ClientName, s.d.caCert, s.d.caKey, s.d.config.TLS.CertExpiryDays)
    if err != nil {
        return nil, status.Errorf(codes.Internal, "failed to generate client certificate: %v", err)
    }
    if err := s.d.RegisterClient(req.ClientName); err != nil {
        return nil, mapErrorToGRPCStatus(err)
    }
    // NEW: PEM-encode the already-loaded CA cert (s.d.caCert is *x509.Certificate,
    // loaded once at startup — see apps/gaia/daemon/daemon.go:72 field, populated via
    // certs.loadCA in daemon startup). Follow the same pem.Encode pattern as
    // apps/gaia/certs/disk.go:15-26 (saveCert).
    var caCertBuf bytes.Buffer
    if err := pem.Encode(&caCertBuf, &pem.Block{Type: "CERTIFICATE", Bytes: s.d.caCert.Raw}); err != nil {
        return nil, status.Errorf(codes.Internal, "failed to encode CA certificate: %v", err)
    }
    return &pb.RegisterClientResponse{
        Certificate:   string(certPEM),
        PrivateKey:    string(keyPEM),
        CaCertificate: caCertBuf.String(), // new proto field
    }, nil
}
```

## State of the Art

| Old Approach | Current Approach | When Changed | Impact |
|--------------|------------------|---------------|--------|
| `register` writes cert+key only; CA cert hunted separately from local `certs/` dir | `register` returns `ca_certificate` in the RPC response; CLI writes all three files | This phase (D-04) | Makes `register` work when CLI and daemon are on different hosts (the containerized case) |
| Passphrase supplied only via TTY prompt or (unrestricted) `GAIA_PASSPHRASE` env var | `GAIA_PASSPHRASE_FILE` / `--passphrase-file`; inline `GAIA_PASSPHRASE` restricted to `--unsafe`/dev mode | This phase (D-11 through D-17) | Closes the `docker inspect`/`/proc/<pid>/environ`/systemd `Environment=` leak vector for safe-mode daemons; breaking change for any existing safe-mode script using inline `GAIA_PASSPHRASE` |
| No self-diagnosis command; failures surface as raw gRPC errors or file-not-found | `gaia doctor` / `gaia doctor --json` with stable check ids and remediation commands | This phase (D-18 through D-24) | Agents can branch on structured verdicts instead of parsing error strings |
| Path resolution logic is correct but unexported and undocumented (`getDefaultDBPath` etc.) | `gaia config paths` exposes resolved paths + provenance | This phase (D-25 through D-28) | Removes the "read Go source to find a file" failure mode named in the phase's success criteria |

**Deprecated/outdated:**
- Nothing in the existing codebase is being deprecated by this phase — `certs create-client`, `--unsafe`, `--ephemeral`, and `dev` all keep their current behavior (D-06, D-29). Only `GAIA_PASSPHRASE` inline usage in **safe mode specifically** is being removed (D-13), and only for `init`/`unlock`/`rotate-password` (D-14) — it remains legal in `--unsafe`/`dev` mode.

## Assumptions Log

| # | Claim | Section | Risk if Wrong |
|---|-------|---------|---------------|
| A1 | Docker/Postgres `_FILE` convention naming (`GAIA_PASSPHRASE_FILE`) is a widely-recognized pattern an agent has "seen a hundred times" per CONTEXT.md's Specific Ideas section | Standard Stack / naming | Low — this is a documentation/naming claim, not a functional one; confirmed via web search against the official Postgres Docker Hub docs `[CITED: hub.docker.com/_/postgres]`, not from training data alone |
| A2 | `gaia doctor`'s "policy permits the caller" check should probe via the existing `GaiaClient.ListSecrets`/`GetSecret` RPCs (there is no dedicated "check my access" RPC today) `[VERIFIED: apps/gaia/daemon/grpc_service.go:145-176]` | Architecture Patterns / Pattern 2, System Diagram | If planning instead wants a new dedicated read-only "check access" RPC to avoid the side effect of actually listing secrets, that's an additional proto change beyond D-04's `ca_certificate` — worth an explicit planning decision rather than assuming reuse of `ListSecrets` |

**If this table is empty:** N/A — see entries above; both are moderate/low risk to the overall phase shape and should be confirmed during planning, not blocking research.

## Open Questions

1. **Should `gaia doctor`'s policy-access check use a new lightweight RPC, or reuse `ListSecrets`?**
   - What we know: D-24 says checks register against "a small internal interface" and the shipped set is exactly five checks; D-23 says the probe must be audited under its own distinct diagnostic event type.
   - What's unclear: Whether "distinct diagnostic event type" means tagging the *existing* `ListSecrets` call with different audit metadata when invoked from doctor, or introducing a new no-op RPC purpose-built for the check.
   - Recommendation: Reusing `ListSecrets` (with an audit-entry field or gRPC metadata marking it as doctor-originated) avoids a proto change; a dedicated RPC is cleaner semantically but is an additional wire-format change stacked on top of D-04's `ca_certificate` field. Given D-04 is already the phase's one proto change, planning should default to reuse unless a dedicated RPC is trivially cheap.

## Environment Availability

| Dependency | Required By | Available | Version | Fallback |
|------------|------------|-----------|---------|----------|
| `protoc` + `protoc-gen-go` + `protoc-gen-go-grpc` | D-04 proto regeneration | Assumed available in dev/CI (pinned in `.github/workflows/ci.yml` and `CLAUDE.md` prerequisites) `[VERIFIED: .github/workflows/ci.yml:35-40]` | protoc via `apt-get install protobuf-compiler`; plugins via `go install ...@latest` | None needed — required, already documented as a prerequisite in CLAUDE.md |
| `setfacl` (Linux) | Not required by this phase — `certs.RelaxKeyACLMask` is pre-existing, unrelated to permission-hardening in D-02 | N/A | N/A | Already has its own graceful no-op fallback `[VERIFIED: apps/gaia/certs/disk.go:93-101]` |
| Windows ACL tooling (`golang.org/x/sys/windows` or `go-acl`) | Explicitly NOT required — D-10 rejects real Windows ACL support this phase | N/A | N/A | `os.Chmod` best-effort + honest "not enforced" reporting (see Pitfall 4) |

**Missing dependencies with no fallback:** none — this phase has no new external tool/service dependency beyond what's already required to build Gaia.

**Missing dependencies with fallback:** none applicable beyond the pre-existing `setfacl` no-op, which this phase does not touch.

## Validation Architecture

> `.planning/config.json` was not present/read as part of this pass; `workflow.nyquist_validation` defaults to enabled per the governing instructions (absent key = enabled). Section included accordingly.

### Test Framework
| Property | Value |
|----------|-------|
| Framework | Go `testing` (stdlib), table-driven convention per CLAUDE.md |
| Config file | none — `go test ./...` via `make test` |
| Quick run command | `cd apps/gaia && go test ./daemon/... -run TestONBRD07 -v` (once named) |
| Full suite command | `make test` (== `cd apps/gaia && go test ./...`) |

### Phase Requirements → Test Map
| Req ID | Behavior | Test Type | Automated Command | File Exists? |
|--------|----------|-----------|-------------------|-------------|
| ONBRD-01 | `register` writes ca.crt+cert+key with correct permissions, refuses on conflict, `--force` overrides | unit + integration | `go test ./cmd/... -run TestRegisterClient -v` | ❌ Wave 0 — no `cmd/clients_test.go` exists today (only `cmd/certs_test.go`) |
| ONBRD-02 | Passphrase-file self-unlock: correct pass unlocks, wrong pass fails distinctly, loose perms refuse, wipe verified | unit | `go test ./daemon/... -run TestSelfUnlock -v` and `go test ./cmd/... -run TestPassphraseFile -v` | ❌ Wave 0 — new test files needed in both `daemon/` and `cmd/` |
| ONBRD-03/04 | Each doctor check reports pass/fail/skipped + remediation; `--json` mirrors human output | unit | `go test ./daemon/... -run TestDoctorChecks -v` | ❌ Wave 0 — `daemon/doctor.go` and its test are both new |
| ONBRD-05 | `config paths` resolves + reports provenance correctly, including pre-init | unit | `go test ./config/... -run TestPaths -v` | ❌ Wave 0 — new test file |
| ONBRD-06 | Help text signposting — largely non-automatable content assertions | manual-only (spot check `--help` output) | n/a | manual — text review |
| ONBRD-07 | Four-row safe/unsafe matrix holds | unit | `go test ./daemon/... -run TestUnsafeMatrix -v` | ❌ Wave 0 — extend/consolidate existing `TestStart_SafeDB_RefusesUnsafeFlag`/`TestStart_UnsafeDB_RefusesSafeStart` `[VERIFIED: apps/gaia/daemon/daemon_test.go:411,447]` into one named table-driven test per D-30 |

### Sampling Rate
- **Per task commit:** targeted `go test ./<changed-package>/... -run <TestName> -v`
- **Per wave merge:** `make test` (full suite)
- **Phase gate:** Full suite green before `/gsd-verify-work`; note `cmd/` sits at 14% coverage today `[CITED: .planning/codebase/CONCERNS.md:8]` so most new `cmd/` behavior in this phase (register's file-writing, doctor's CLI wiring, config-paths formatting) will be the first tests in those files — expect Wave 0 to be substantial for `cmd/`.

### Wave 0 Gaps
- [ ] `apps/gaia/cmd/clients_test.go` — does not exist; needed for ONBRD-01 (register file-writing, permissions, refuse/--force)
- [ ] `apps/gaia/daemon/doctor_test.go` — new, for ONBRD-03/04 checks
- [ ] `apps/gaia/cmd/doctor_test.go` — new, for CLI wiring/exit codes/`--json`
- [ ] `apps/gaia/config/config_test.go` — check if this exists; if not, new, for ONBRD-05 path/provenance resolution (not found in the file listing read this session — `apps/gaia/config/` shows only `config.go`, no test file)
- [ ] Consolidated `TestONBRD07Matrix` (or similarly named) table-driven test in `apps/gaia/daemon/daemon_test.go`, replacing/supplementing the two existing partial tests

*(No framework install needed — Go stdlib `testing` is already fully wired via `make test`.)*

## Security Domain

> `security_enforcement` not found disabled in any read config this session; treated as enabled per default.

### Applicable ASVS Categories

| ASVS Category | Applies | Standard Control |
|---------------|---------|-----------------|
| V2 Authentication | yes | mTLS client cert (unchanged) is the authentication primitive; passphrase is a *second factor gating decryption*, not primary auth — self-unlock (D-11) must not weaken cert-based auth for any RPC |
| V3 Session Management | no (n/a) | Gaia has no session tokens; gRPC calls are authenticated per-request via the mTLS handshake |
| V4 Access Control | yes | `authorizeAdmin` OU/CN check (unchanged) gates `RegisterClient`; D-09 explicitly keeps admin cert issuance off the gRPC surface |
| V5 Input Validation | yes | `internal/validation.ValidateClient`/`ValidateName` (unchanged) at gRPC handler entry; new `--passphrase-file` path input must be validated (path traversal is low-risk here since it's operator-supplied CLI/env input, not attacker-controlled, but the file-permission check itself is the security-relevant validation) |
| V6 Cryptography | yes | AES-256-GCM + scrypt (`DeriveKey`/`DeriveKeyLegacy`, unchanged) — self-unlock must call the *existing* `UnlockDB`/derivation-version-selection logic, never a new derivation path |

### Known Threat Patterns for this stack

| Pattern | STRIDE | Standard Mitigation |
|---------|--------|---------------------|
| Passphrase leakage via process environment (`/proc/<pid>/environ`, `docker inspect`, systemd `Environment=`) | Information Disclosure | File-based passphrase delivery (D-12/D-17), inline env restricted to unsafe mode only (D-13) |
| Passphrase file with loose permissions readable by other local users | Information Disclosure | Hard startup failure on any file with a permission bit set beyond owner (`perm&0077 != 0`), no override flag (D-12) — matches the SSH private-key precedent |
| Passphrase remaining resident in daemon memory after read | Information Disclosure | `secutil.WipeBytes` deferred wipe of the file-sourced `[]byte` (D-15); accepted residual gap at the pre-existing `string(passphrase)` boundary into `UnlockDB` (see Pitfall 1) |
| Doctor's policy probes read as unattributed reconnaissance in the audit log | Repudiation / audit-evasion | Distinct diagnostic event type/tag for doctor-originated probes so a burst reads as diagnostics, not enumeration (D-23) |
| Credential bundle files world- or group-readable after `register` | Information Disclosure | Explicit mode assignment per file type — `0700` dir, `0644` public certs, `0600` private key (D-02); no silent widening via ACL default masks beyond the existing `RelaxKeyACLMask` best-effort fixup |
| Remote admin cert issuance via a compromised or spoofed `register` caller | Elevation of Privilege | `register` never gains `--admin`; admin OU stamping stays local-CA-only via `certs create-client --admin` (D-09) — RegisterClient's response never includes an admin-authorized cert |

## Sources

### Primary (HIGH confidence — read this session)
- `apps/gaia/cmd/clients.go`, `certs.go`, `daemon.go`, `state.go`, `init.go`, `rotate.go`, `dev.go`, `root.go`, `setup.go`, `errors.go`, `export_stream.go`, `grpc_client.go` — full reads
- `apps/gaia/config/config.go` — full read
- `apps/gaia/daemon/daemon_lifecycle.go`, `daemon_crypto.go` (partial: InitializeDB, UnlockDB), `grpc_service.go` (partial: RegisterClient, RotatePassword, ListClients, mapErrorToGRPCStatus, getClientIdentity/GetSecret/ListSecrets), `daemon_clients.go`, `admin_auth.go` — full/targeted reads
- `apps/gaia/certs/disk.go` (full), `certs/certs.go`/`generate.go` (grep-targeted for AdminOU, GenerateClientCertificateData)
- `apps/gaia/internal/secutil/wipe.go`, `internal/errors/errors.go`, `internal/grpcclient/client.go` — full/partial reads
- `apps/gaia/audit/entry.go` — partial read (EntryType, no separate event-type enum)
- `proto/gaia.proto` — full read
- `.github/workflows/ci.yml` — partial read (proto-sync check, test job)
- `.planning/codebase/CONCERNS.md` — grep-targeted (unsafe mode, ephemeral mode, coverage numbers)
- `.planning/phases/01-unattended-onboarding-path/01-CONTEXT.md`, `.planning/REQUIREMENTS.md`, `.planning/STATE.md` — full reads

### Secondary (MEDIUM confidence)
- [golang/go issue #70524 — os package Windows ACL limitations](https://github.com/golang/go/issues/70524)
- [Postgres official Docker Hub image — `_FILE` env var convention](https://hub.docker.com/_/postgres)

### Tertiary (LOW confidence)
- None used as load-bearing claims in this research.

## Metadata

**Confidence breakdown:**
- Standard stack: HIGH — no new dependencies; every pattern traced to an existing file in this session
- Architecture: HIGH — daemon lifecycle, gRPC handler, and Cobra command structure all directly read; the two non-trivial hooks (self-unlock location, CA-cert-over-RPC) are verified against actual current code, not inferred
- Pitfalls: HIGH — all five pitfalls are grounded in specific line-cited code (`UnlockDB` signature, `Start()`'s missing unlock call, `authorizeAdmin`/`isLocked` gating, Windows `os.Chmod` behavior per official Go issue tracker, `loadConfigFromEnv`'s exact seven variables)

**Research date:** 2026-08-09
**Valid until:** Stable — this is an internal-only, no-new-dependency phase; re-verify only if `proto/gaia-client.proto` contents (Open Question 1) or the daemon's core files change before planning executes (30-day nominal validity, but the codebase itself is the "external" source here, so re-check line numbers if significant time passes before execution)
