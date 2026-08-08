# Phase 1: Unattended Onboarding Path - Context

**Gathered:** 2026-08-08
**Status:** Ready for planning

<domain>
## Phase Boundary

This phase changes **product code in `apps/gaia/`**, not documentation. It removes the four places an unattended agent stalls before it can read a secret:

1. **Credential distribution** — one command emits `ca.crt` + client cert + client key with correct permissions (ONBRD-01)
2. **Unlock** — the daemon comes up unlocked from a passphrase file with no human at a terminal (ONBRD-02)
3. **Self-diagnosis** — `gaia doctor` / `gaia doctor --json` tells a caller what is wrong and what command fixes it (ONBRD-03, ONBRD-04)
4. **Path discovery** — `gaia config paths` resolves where every artefact lives on this platform (ONBRD-05)

Plus **entry-point signposting** (ONBRD-06, help text only) and a **regression guard** proving the safe/unsafe database matrix still holds (ONBRD-07).

**Not in this phase:** any docs-site work (Phase 2), the quickstart/concepts/deployment guides (Phase 3), reference integrations (Phase 4), the `consuming-gaia-secrets` skill update (Phase 3, AGENT-04), anything MCP (Phases 6–8).

**Hard constraint carried from PROJECT.md:** no change here may weaken mTLS, at-rest encryption, memory wiping, audit logging, or rate limiting. Every plan carries an explicit "does not weaken the model" check against the CLAUDE.md Security Boundaries table.

</domain>

<decisions>
## Implementation Decisions

### Credential Bundle (ONBRD-01)

- **D-01:** Fix the existing `gaia clients register <name> -o <dir>` rather than adding a new command. No new surface; every doc and skill that already says "register" becomes correct instead of stale.
- **D-02:** The bundle is three files with hardened permissions: directory `0700`, `ca.crt` `0644`, `<name>.crt` `0644`, `<name>.key` `0600`. Fixed, predictable names an agent can hardcode. Nothing to `chmod` afterward. *(Today: cert `0644`, key `0600`, directory `0755`, no `ca.crt` at all.)*
- **D-03:** Re-running against an existing bundle **refuses** with a non-zero exit naming the conflicting file; `--force` overrides. A retrying agent must never silently invalidate a running service's certificate.
- **D-04:** `ca.crt` comes from a new `ca_certificate` field on the `RegisterClient` RPC response — not from the local certs directory. This is what makes `register` work when the CLI is on a different host from the daemon, which is the containerized case agents actually hit. — **Reversibility:** costly — requires a `proto/gaia.proto` change, `make protoc`, and regeneration of the Go/JS/Rust client bindings; removing the field later breaks any client built against it.
- **D-05:** Output is a human summary (absolute paths + permissions) by default; `--json` emits `{client_name, ca_path, cert_path, key_path}`. This establishes the `--json` convention that `doctor` and `config paths` reuse. — **Reversibility:** costly — once agents and skills branch on this JSON, field names are a contract.
- **D-06:** `gaia certs create-client` keeps its current behavior; only its help text changes, signposting it as the **offline / no-daemon** path (issues a cert without creating a client record) and pointing at `clients register` as the normal path. Feeds directly into ONBRD-06.
- **D-07:** `register` gains an optional `--policy <file>` that applies a policy in the same call. Without it, behavior is unchanged, but the summary states plainly that the client has no policy yet and names the command to set one. **No implicit privilege grant** — registration never silently confers access.
- **D-08:** `-o` keeps defaulting to `./certs`, but the summary resolves and prints the absolute path so there is never ambiguity about where files landed.
- **D-09:** `register` does **not** gain an `--admin` flag. Admin-marked certs (the `gaia-admin` OU) remain issuable only via `certs create-client --admin`, which requires local CA access. Privilege escalation never travels over the gRPC surface. — **Reversibility:** one-way in spirit — this is a security-boundary decision; adding remote admin issuance later is a threat-model change, and Phase 6 inherits the question.
- **D-10:** On Windows, apply the modes best-effort (Go's `os.Chmod` is a partial no-op there) and have both the summary and `doctor` state plainly that the OS did not enforce them. No Windows ACL codepath, no false "secured" claim.

### Non-Interactive Unlock (ONBRD-02)

- **D-11:** `gaia start` **self-unlocks** when the passphrase-file env var is set. One process, no ordering problem — a Compose service or systemd unit is ready when the process is up, with no healthcheck-then-unlock dance.
- **D-12:** The passphrase file must be `0400`/`0600` and owned by the running user. Anything looser is a **hard startup failure** naming the file and the expected mode. No `--allow-insecure` escape hatch. Mirrors SSH's private-key behavior.
- **D-13:** The inline `GAIA_PASSPHRASE` env var is **restricted to `--unsafe` / dev mode**. A safe-mode daemon rejects it, because it is visible in `docker inspect`, `/proc/<pid>/environ`, and systemd `Environment=`. — **Reversibility:** one-way — this is a deliberate breaking change for anyone already scripting inline env against a safe-mode install; re-permitting it later would re-open the leak it closes.
- **D-14:** That restriction reaches **all three** commands that read the var today — `init`, `unlock`, and `rotate-password`. One rule with no exceptions: in safe mode, passphrase material comes from a file or a TTY prompt, never an inline env var. `init` and `rotate-password` accept the same passphrase-file mechanism as `start`. *(Affects `cmd/init.go:143`, `cmd/state.go:59`, `cmd/rotate.go:101`.)*
- **D-15:** "Not recoverable from the process afterward" concretely means: read the file into a `[]byte` (never a `string` — Go strings are immutable and cannot be zeroed), derive the key, `defer secutil.Wipe(buf)`, and unset the pointer env var so it does not survive into `gaia exec` subprocesses. Testable by asserting the buffer is zeroed. **No** `mlock`, **no** deleting the passphrase file.
- **D-16:** A valid, correctly-permissioned file with the **wrong passphrase** is a startup failure: log the failed unlock to audit, exit with a distinct non-zero code, do not leave a listener up. An orchestrator must see a crash-looping container, not a healthy-looking daemon that refuses every request.
- **D-17:** The mechanism is named `GAIA_PASSPHRASE_FILE` (env var) with a matching `--passphrase-file` flag; **the flag wins over the env var**. The `_FILE` suffix follows the Docker/Postgres convention. No systemd `$CREDENTIALS_DIRECTORY` discovery rule — a third resolution path is not worth the explanation cost. *(This question was asked, answered, and re-asked at the user's request; `GAIA_PASSPHRASE_FILE` alone was the rolled-back answer.)*

### `gaia doctor` (ONBRD-03, ONBRD-04)

- **D-18:** Doctor diagnoses **the caller's configured identity** by default; `--client <name>` diagnoses a named client's policy access instead. An agent that just ran `register` can point doctor at the bundle it wrote and get the answer to "will my service work?"
- **D-19:** All checks run. Three verdicts: **pass / fail / skipped**, where `skipped` carries its reason (e.g. "daemon unreachable"). Local checks — cert files present, permissions, resolved paths — still run with no daemon. An agent must never mistake "not checked" for "fine".
- **D-20:** Exit code is **0 = all pass, 1 = any fail**. Skipped alone does not fail the run. No graded exit-code table to keep true; the nuance lives in the JSON.
- **D-21:** Each check in `--json` carries an **immutable `id`** (e.g. `cert.permissions`), a `status`, a human `message`, and a `remediation` object with a **copy-exact `command`** plus a docs URL. Agents branch on ids, never prose, so wording can improve without breaking them. — **Reversibility:** one-way — the ids and the JSON shape become a published contract the moment skills and agents branch on them; renaming an id later silently breaks every consumer. The `remediation.docs_url` field is the hook Phase 2's locked URL scheme (AGENT-03) and Phase 5's troubleshooting table (DOCS-05) plug into.
- **D-22:** Doctor **works before `init`** — no database, no config, no certs. Every check reports honestly using the same ids and remediation shape ("no database at `<path>`, run `gaia init`"). Doctor is the always-safe first command, whatever state the machine is in.
- **D-23:** Doctor's policy probes **are audited**, under their own distinct diagnostic event type, so a burst of probes reads as diagnostics rather than as a client enumerating its access. Consistent with "audit logging stays fully active in every new surface"; same attributability argument Phase 7 makes for MCP.
- **D-24:** Checks register against a **small internal interface** so each is independently unit-testable and adding one is cheap — but the **shipped set is exactly the five ONBRD-03 checks** (daemon reachable, database unlocked, certificates present/valid/correctly-permissioned, policy permits the caller) and the list is generated into the docs. Extensible in code, closed as a contract. No third-party plugin API.

### Paths & Signposting (ONBRD-05, ONBRD-06)

- **D-25:** Create a `gaia config` command group containing exactly one subcommand, `paths`. The name matches ONBRD-05 verbatim and leaves an obvious home for `config show` / `config validate` later without building them now. `--json` mirrors doctor's convention.
- **D-26:** Each row shows **resolved absolute path + which layer won (default / config file / `GAIA_*` env / flag) + whether the file exists**. This answers "why is it reading *that* file?", which is the real question behind path confusion — and it is the same precedence table REF-03 must generate in Phase 2.
- **D-27:** The audit-log row reports **reality, not invented structure**: read the configured audit backend list and print the path of each `file` backend with source = config file, or "not configured" when there is none. **Do not** add a `GAIA_AUDIT_FILE` env var or a per-OS audit default — that would change audit configuration semantics inside a phase that promised not to touch the security model.
- **D-28:** `config paths` **works before `init`**, like doctor: with no config file present it prints platform defaults with source = `default` and exists = `false`. `config paths` and `doctor` are the two commands that always run whatever state the machine is in.
- **D-29:** ONBRD-06 is **text only, zero behavior change**: every entry point's Cobra `Long` help opens with when to use it and when not to, naming the alternative; `gaia --help` carries a short situation→command table. Entry points are **not** narrowed or deprecated — no making `dev` canonical, no demoting `start --unsafe`. Behavior change on that surface in the same phase that must prove the safe/unsafe matrix still holds is not a trade worth making. REF-01 generates this into the CLI reference for free, so it cannot drift.

### Regression Guard (ONBRD-07)

- **D-30:** One explicit **table-driven test in `daemon/daemon_test.go`** covering all four rows of the safe/unsafe matrix, named so a failure states which combination broke, and run in CI on every push. `cmd/` sits at 14% coverage, so this security boundary must not depend on tests that do not exist. Scoped to the unit matrix — a full CLI-level integration harness is real value but belongs to the deferred `cmd/` testing work (PRODV2-03).

### Claude's Discretion

The user did not constrain these; planning should decide them:

- Plan decomposition — whether the five surfaces ship as one plan or several, and in what order.
- How `gaia dev` and `--ephemeral` interact with the new self-unlock path (they already auto-unlock via `resolveDevPassphrase`; D-13 leaves inline env legal there).
- Whether `register --json` and `doctor --json` share a common output helper in `cmd/`.
- Exact wording of help text and remediation strings.
- Whether `doctor`'s certificate-validity check also warns on near-expiry (note: certificate expiry/renewal as a *feature* is v2 — PRODV2-04 — so keep this to a report, not a renewal path).

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Phase scope and requirements
- `.planning/ROADMAP.md` §"Phase 1: Unattended Onboarding Path" — the five success criteria this phase is judged against, and the Carried Constraints list
- `.planning/REQUIREMENTS.md` §Onboarding (ONBRD) — ONBRD-01 … ONBRD-07 verbatim
- `.planning/PROJECT.md` §Constraints, §Key Decisions — the "must not weaken the security model" constraint and the "fix onboarding friction in the product, not around it" decision

### Security boundaries that must not move
- `CLAUDE.md` §"Security Boundaries — What Must NOT Change" — the safe/unsafe table ONBRD-07 guards
- `CLAUDE.md` §"Database-Level Unsafe Flag" — the four-row start matrix, stated as a table
- `CLAUDE.md` §"Sensitive Data Handling" — the `secutil.Wipe` discipline D-15 relies on
- `.planning/codebase/CONCERNS.md` §"Unsafe Local Dev Mode", §"Ephemeral Mode", §"Memory Wiping" — existing mitigations and their known test gaps

### Code the phase modifies
- `apps/gaia/cmd/clients.go` — `register` today: `MkdirAll` 0755, cert 0644, key 0600, no `ca.crt` (D-01 … D-10)
- `apps/gaia/cmd/certs.go` — `create-client`, `--admin` flag, `create-ca`, `generate` (D-06, D-09)
- `apps/gaia/cmd/daemon.go` — `start`, the `--unsafe`/`--ephemeral` flags, the unsafe-mode warning banner (D-11, D-16, D-29)
- `apps/gaia/cmd/state.go` — `unlock`/`lock`; reads `GAIA_PASSPHRASE` and unsets it (D-13, D-14)
- `apps/gaia/cmd/init.go` — reads `GAIA_PASSPHRASE` (D-14)
- `apps/gaia/cmd/rotate.go` — warns when `GAIA_PASSPHRASE` is set (D-14)
- `apps/gaia/cmd/dev.go` — `resolveDevPassphrase`; already does auto-init + auto-unlock in unsafe mode (D-13, discretion)
- `apps/gaia/cmd/root.go` — where the `--help` decision table lands (D-29)
- `apps/gaia/config/config.go` — `getDefaultDBPath` / `getDefaultLogPath` / `getDefaultCertsDirectory` / `getDefaultConfigPath` (all unexported), and `loadConfigFromEnv` with its seven `GAIA_*` overrides (D-25 … D-28)
- `apps/gaia/daemon/daemon_lifecycle.go` — `Start()`, `UnlockDB` (D-11, D-16)
- `apps/gaia/daemon/daemon_test.go` — home of the ONBRD-07 matrix test (D-30)
- `proto/gaia.proto` — `RegisterClient` response gains `ca_certificate` (D-04)

### Downstream consumers of this phase's output
- `.claude/skills/consuming-gaia-secrets/SKILL.md` — teaches the *current* friction-laden path; Phase 3 (AGENT-04) rewrites it against these decisions. Read it to know what becomes false.
- `libs/go/`, `libs/js/`, `libs/rust/` — regenerated bindings after the D-04 proto change

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- **`internal/secutil.Wipe`** — the memory-zeroing helper D-15 depends on; already used in `defer` blocks throughout `encrypt/` and `daemon/`.
- **`cmd/dev.go:resolveDevPassphrase`** — already resolves a passphrase from flag → env → prompt. The precedence pattern D-17 needs, minus the file source.
- **`config.go` default resolvers** — `getDefaultDBPath`, `getDefaultLogPath`, `getDefaultCertsDirectory`, `getDefaultConfigPath` already contain the per-OS logic `config paths` must surface. They are unexported; the work is exposure and provenance tracking, not new resolution logic.
- **`cmd/grpc_client.go`** — shared mTLS dial helpers. `doctor` connects through these, not an ad-hoc connection.
- **`cmd/export_stream.go`** — the only existing structured-output code in `cmd/`; worth reading before designing the `--json` helper D-05/D-21 imply.
- **`audit/` backend interface + `audit/redact.go`** — where D-23's distinct diagnostic event type registers, and the redaction layer any new log field must pass.

### Established Patterns
- Cobra commands in `cmd/` are thin; business logic lives in `daemon/`. `doctor` should follow this — checks belong in a testable package, not in the command function.
- Errors wrap with `fmt.Errorf("context: %w", err)`; domain errors are sentinels in `internal/errors/` mapped to gRPC codes via `mapErrorToGRPCStatus`. Doctor's check failures should reuse these rather than inventing a parallel taxonomy.
- Name validation (`internal/validation.ValidateName`) is enforced at the gRPC handler level.
- Generated proto code in `apps/gaia/proto/` is never hand-edited — D-04 means running `make protoc`, `make protoc-client-go`, `make protoc-client-js`.

### Integration Points
- **`RegisterClient` handler in `daemon/grpc_service.go`** — must return the CA cert (D-04). The CA is already loaded for signing.
- **`Daemon.Start()` in `daemon_lifecycle.go`** — where the self-unlock in D-11 hooks, after DB open and the unsafe-matrix check, before the listener comes up.
- **`loadConfigFromEnv` in `config.go`** — where `GAIA_PASSPHRASE_FILE` joins the seven existing `GAIA_*` overrides, and where provenance tracking for D-26 has to be recorded rather than discarded.
- **`gaia --help` / each command's `Long`** — the only surface ONBRD-06 touches (D-29).
- **CI (`.github/workflows/ci.yml`)** — where the D-30 matrix test must actually gate.

### Known Friction Confirmed by Scouting
Baseline facts planning should not re-derive: `register` emits no `ca.crt` and creates its output directory `0755`; there is no `doctor` command anywhere in the tree; there is no `config` command group and the path resolvers are unexported; `GAIA_PASSPHRASE` is read inline in three commands; there is no `GAIA_AUDIT_FILE` override; `secrets export --format` is the only `--json`-adjacent flag in `cmd/`.

</code_context>

<specifics>
## Specific Ideas

- **SSH is the reference for D-12.** The user chose hard refusal on loose passphrase-file permissions specifically because it is the behavior every operator and agent has already met with `~/.ssh/id_rsa`. No escape-hatch flag — the escape hatch is what CI configs converge on.
- **Docker/Postgres `_FILE` convention for D-17.** `GAIA_PASSPHRASE_FILE` was chosen partly because an agent has seen that suffix a hundred times before.
- **`doctor` ids are for machines, prose is for humans.** The explicit intent of D-21 is that agents branch on `id`, never on `message`, so wording can be improved freely afterward.
- **The user twice chose the stricter security option over the more compatible one** — restricting inline `GAIA_PASSPHRASE` in safe mode (D-13) and extending that to all three commands (D-14) — knowing both are breaking changes. Do not soften these during planning in the name of backward compatibility.
- **The user twice chose the narrower scope over the more capable one** — no remote admin issuance (D-09), no entry-point narrowing (D-29). Treat the phase boundary as tight.

</specifics>

<deferred>
## Deferred Ideas

- **Windows ACL support for credential files** — D-10 ships best-effort `chmod` plus an honest note. Real owner-only ACLs via `golang.org/x/sys/windows` were considered and set aside as a platform-specific codepath disproportionate to a largely Linux/macOS audience.
- **`mlock` on the passphrase buffer** — considered under D-15 and rejected: it hardens one link while the derived master key already sits unlocked in memory.
- **Deleting the passphrase file after first read** — considered under D-15 and rejected: breaks restart-in-place, which systemd does by default.
- **`gaia config show`** (fully resolved effective config) — a natural sibling of `config paths` (D-25), but a second capability, and printing config risks surfacing values that should not be printed. The `config` group leaves it an obvious home.
- **`GAIA_AUDIT_FILE` env override + per-OS audit default** — would make the `config paths` table symmetric (D-27), but changes audit configuration semantics. A candidate for the Phase 2 REF-03 work or a later milestone.
- **Narrowing the entry points** (making `dev` the canonical local path, demoting `start --unsafe`) — explicitly rejected for this phase under D-29 as behavior change on the same surface ONBRD-07 must prove intact. Revisit after the matrix guard exists.
- **CLI-level integration test harness** — D-30 scopes ONBRD-07 to a unit matrix. The end-to-end `gaia start` harness is the top recommendation in `.planning/codebase/CONCERNS.md` and is already tracked as **PRODV2-03**.
- **Certificate expiry checking and renewal warnings** — adjacent to doctor's cert-validity check; already tracked as **PRODV2-04**. Doctor may *report*, but must not grow a renewal path.

</deferred>

---

*Phase: 1-Unattended Onboarding Path*
*Context gathered: 2026-08-08*
