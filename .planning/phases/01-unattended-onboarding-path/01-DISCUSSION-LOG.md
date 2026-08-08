# Phase 1: Unattended Onboarding Path - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-08-08
**Phase:** 1-Unattended Onboarding Path
**Areas discussed:** Credential bundle, Non-interactive unlock, doctor verdicts, Paths + signposting

---

## Credential Bundle (ONBRD-01)

### Q1 — How should the one-command credential bundle be surfaced?

| Option | Description | Selected |
|--------|-------------|----------|
| Fix `clients register` | Make the existing command also write ca.crt and fix permissions | ✓ |
| New `clients bundle` cmd | Separate command that registers + emits all three files | |
| Flag on register | `--bundle` opts into the full emit | |

**User's choice:** Fix `clients register`
**Notes:** Every existing doc and skill that says "register" becomes correct rather than stale.

### Q2 — What lands on disk, with what permissions?

| Option | Description | Selected |
|--------|-------------|----------|
| 3 files, hardened | dir 0700, ca.crt 0644, `<name>`.crt 0644, `<name>`.key 0600 | ✓ |
| 3 files, name-neutral | ca.crt / client.crt / client.key regardless of client name | |
| 3 files + env snippet | Plus a .env or gaia-client.yaml pointing at absolute paths | |

**User's choice:** 3 files, hardened
**Notes:** Name-neutral was rejected because it prevents holding two clients' credentials in one directory. The env snippet overlaps Phase 4's integrations.

### Q3 — Re-run behavior when files already exist?

| Option | Description | Selected |
|--------|-------------|----------|
| Refuse, require `--force` | Non-zero exit naming the conflicting file | ✓ |
| Overwrite silently | Always converges to a working state | |
| Idempotent: reuse if valid | Exit 0 unchanged if the existing cert is valid | |

**User's choice:** Refuse, require `--force`
**Notes:** A retrying agent must never silently swap the certificate under a running service.

### Q4 — Where does `ca.crt` come from?

| Option | Description | Selected |
|--------|-------------|----------|
| Add `ca_certificate` to the RPC | Daemon returns it in the RegisterClient response | ✓ |
| Read from local certs dir | No proto change; only works co-located with the daemon | |
| Local dir, fall back to RPC | Covers both, two codepaths | |

**User's choice:** Add `ca_certificate` to the RPC
**Notes:** Accepted the cost of a proto change plus client-library regeneration to make the remote/containerized case work — the case an unattended agent actually hits.

### Q5 — What does `register` print?

| Option | Description | Selected |
|--------|-------------|----------|
| Human summary + `--json` | Readable by default; structured object with `--json` | ✓ |
| Human summary only | No structured mode | |
| Paths only, machine-first | Three paths on stdout, rest on stderr | |

**User's choice:** Human summary + `--json`
**Notes:** Establishes the `--json` convention doctor and `config paths` reuse.

### Q6 — What happens to `certs create-client`, which now overlaps?

| Option | Description | Selected |
|--------|-------------|----------|
| Keep, signpost as the offline path | Behavior unchanged; help text distinguishes it | ✓ |
| Converge on the same layout | Both paths produce identical directories | |
| Deprecate it | Fold into `clients register` | |

**User's choice:** Keep, signpost as the offline path
**Notes:** Deprecation would remove the only way to mint a cert against a stopped daemon, which admin bootstrap and rotation need. Convergence would blur a real distinction — one path creates a policy-bearing client record, the other does not.

### Q7 — A fresh client has no policy and will hit permission denied. What does register do?

| Option | Description | Selected |
|--------|-------------|----------|
| Optional `--policy` flag | Applies a policy in the same call; states plainly when absent | ✓ |
| Leave it — doctor's job | Register only registers | |
| Grant a default read policy | New clients get read on `common` automatically | |

**User's choice:** Optional `--policy` flag
**Notes:** The implicit grant was rejected as silently privilege-granting — the kind of quiet weakening the milestone forbids.

### Q8 — Keep `-o` defaulting to `./certs`?

| Option | Description | Selected |
|--------|-------------|----------|
| Keep `./certs`, print absolute | Project-local and self-contained | ✓ |
| Default to configured certs dir | Consistent with the CLI, but root-owned system dir | |
| Require `-o` explicitly | No default at all | |

**User's choice:** Keep `./certs`, print absolute

### Q9 — Should `register` be able to issue an admin-marked cert?

| Option | Description | Selected |
|--------|-------------|----------|
| No — admin stays offline-only | Only `certs create-client --admin`, requires local CA access | ✓ |
| Yes, behind `--admin` | Symmetric and convenient for automation | |
| Defer — decide in Phase 6 | Let the MCP threat model settle it | |

**User's choice:** No — admin stays offline-only
**Notes:** Privilege escalation never travels over the gRPC surface. Pre-empts the Phase 6 confused-deputy question rather than deferring into it.

### Q10 — Windows, where Unix modes are meaningless?

| Option | Description | Selected |
|--------|-------------|----------|
| Best-effort + honest note | Apply modes; state plainly the OS did not enforce them | ✓ |
| Real Windows ACLs | Owner-only ACL via `golang.org/x/sys/windows` | |
| Refuse on Windows | Error rather than write unguaranteed permissions | |

**User's choice:** Best-effort + honest note
**Notes:** No false "secured" claim; no platform-specific codepath for a largely Linux/macOS audience.

---

## Non-Interactive Unlock (ONBRD-02)

### Q1 — Who performs the unlock?

| Option | Description | Selected |
|--------|-------------|----------|
| `start` self-unlocks | Reads the env var at startup; one process | ✓ |
| Separate `unlock` call | Preserves locked-by-default lifecycle exactly | |
| Both | Most flexible; two passphrase-reading codepaths | |

**User's choice:** `start` self-unlocks
**Notes:** Removes the ordering problem for Compose and systemd — no healthcheck-then-unlock dance.

### Q2 — Passphrase file has loose permissions?

| Option | Description | Selected |
|--------|-------------|----------|
| Refuse to start | Requires 0400/0600 owned by the running user | ✓ |
| Warn and continue | Never blocks a deployment | |
| Refuse, with an escape hatch | `--allow-insecure-passphrase-file` override | |

**User's choice:** Refuse to start
**Notes:** SSH private-key convention. The escape hatch was explicitly rejected — it is what CI configs converge on.

### Q3 — What happens to inline `GAIA_PASSPHRASE`?

| Option | Description | Selected |
|--------|-------------|----------|
| Keep, warn, document as second-best | Nothing breaks; the default path moves | |
| Restrict to `--unsafe`/dev only | Safe-mode daemon rejects it | ✓ |
| Deprecate on a timer | Warn now, name a removal release | |

**User's choice:** Restrict to `--unsafe`/dev only
**Notes:** The user chose the stricter option over the non-breaking one, knowing it breaks existing safe-mode scripting. Rationale: the value is visible in `docker inspect`, `/proc/<pid>/environ`, and systemd `Environment=`.

### Q4 — How far does that restriction reach?

| Option | Description | Selected |
|--------|-------------|----------|
| All of them; file path everywhere | `init`, `unlock`, `rotate-password` all accept the file mechanism | ✓ |
| Daemon unlock only | Smaller blast radius on existing scripts | |
| All of them, prompt-only fallback | No file path for init/rotate | |

**User's choice:** All of them; file path everywhere
**Notes:** One rule with no exceptions. "It depends which command" is the inconsistency this phase exists to remove. Prompt-only was rejected because it makes fully-unattended first-time init impossible.

### Q5 — What does "not recoverable from the process afterward" mean concretely?

| Option | Description | Selected |
|--------|-------------|----------|
| Read as `[]byte`, wipe, unset env | `defer secutil.Wipe(buf)`; unset the pointer var | ✓ |
| Above, plus `mlock` | Prevents paging to swap | |
| Above, plus delete the file | Exists only until first unlock | |

**User's choice:** Read as `[]byte`, wipe, unset env
**Notes:** `mlock` hardens one link while the master key already sits unlocked in memory. Deleting the file breaks restart-in-place, which systemd does by default.

### Q6 — Valid file, wrong passphrase?

| Option | Description | Selected |
|--------|-------------|----------|
| Exit non-zero, don't serve | Audit the failure, crash rather than serve | ✓ |
| Start locked, log the failure | Operator can recover without restart | |
| Retry, then exit | Handles a late-mounting secret volume | |

**User's choice:** Exit non-zero, don't serve
**Notes:** An orchestrator must see a crash-looping container, not a healthy-looking daemon refusing every request. Retry was rejected for its interaction with the existing unlock rate limiter.

### Q7 — What names the passphrase file? *(asked twice — see note)*

| Option | Description | Selected |
|--------|-------------|----------|
| `GAIA_PASSPHRASE_FILE` + `--passphrase-file` | Env var plus flag; flag wins | ✓ |
| `GAIA_PASSPHRASE_FILE` only | One mechanism, one thing to test | |
| Also honor systemd `LoadCredential` | Third discovery rule via `$CREDENTIALS_DIRECTORY` | |

**User's choice:** `GAIA_PASSPHRASE_FILE` + `--passphrase-file`
**Notes:** The user first selected "env var only", then asked to roll that answer back and re-decide. The re-ask landed on env var plus flag. The systemd `LoadCredential` discovery rule was rejected both times as a third resolution path not worth the explanation cost — Phase 3's systemd guide can point `LoadCredential`'s output at the env var instead.

---

## `gaia doctor` (ONBRD-03 / ONBRD-04)

### Q1 — Whose readiness is doctor reporting on?

| Option | Description | Selected |
|--------|-------------|----------|
| Caller's identity, `--client` to impersonate | Diagnoses the configured cert; `--client` checks a named client | ✓ |
| Operator view only | Daemon plus local admin cert | |
| Explicit `--certs-dir` target | Diagnoses a credential directory end to end | |

**User's choice:** Caller's identity, `--client` to impersonate
**Notes:** Operator-only can report all-green while the just-registered client still cannot read anything.

### Q2 — How are unreachable checks reported?

| Option | Description | Selected |
|--------|-------------|----------|
| Run all, mark unreachable ones "skipped" | pass / fail / skipped, skipped carries its reason | ✓ |
| Stop at the first failure | Unambiguous next step, but fix-and-rerun loops | |
| Fail the dependents too | Only two states, but reports phantom failures | |

**User's choice:** Run all, mark unreachable ones "skipped"
**Notes:** An agent must never mistake "not checked" for "fine".

### Q3 — Exit code semantics?

| Option | Description | Selected |
|--------|-------------|----------|
| 0 = all pass, 1 = any fail | Two states; nuance lives in the JSON | ✓ |
| Graded codes | 0/1/2 separating unhealthy from mis-invoked | |
| Always 0, verdict in output | Never breaks a `set -e` pipeline | |

**User's choice:** 0 = all pass, 1 = any fail
**Notes:** Graded codes would need a documented table REF-01 must keep true.

### Q4 — `--json` shape and how binding it is?

| Option | Description | Selected |
|--------|-------------|----------|
| Stable ids + structured remediation | Immutable `id`, `status`, `message`, `remediation{command, docs_url}` | ✓ |
| Stable ids, prose remediation | Same ids, one human sentence | |
| Flat pass/fail map | `{"daemon_reachable": true, ...}` | |

**User's choice:** Stable ids + structured remediation
**Notes:** Agents branch on ids, never prose. The `docs_url` field is the hook Phase 2's locked URL scheme (AGENT-03) and Phase 5's troubleshooting table (DOCS-05) plug into.

### Q5 — Doctor before `init`?

| Option | Description | Selected |
|--------|-------------|----------|
| Run and report the bootstrap state | Honest verdicts with the same ids and remediation shape | ✓ |
| Error out with an init hint | Detect and exit early | |
| Require an initialized install | Health check only | |

**User's choice:** Run and report the bootstrap state
**Notes:** Doctor must be useful exactly when the caller is most lost.

### Q6 — Should doctor's policy probes be audited?

| Option | Description | Selected |
|--------|-------------|----------|
| Audit as a distinct diagnostic event | Own event type; probe bursts read as diagnostics | ✓ |
| Audit as ordinary operations | Nothing new to build | |
| Read-only, no audit | Keeps the log clean of noise | |

**User's choice:** Audit as a distinct diagnostic event
**Notes:** No-audit was rejected as a precedent — a path touching authorization without leaving a trace. Same attributability argument Phase 7 makes for MCP.

### Q7 — Fixed or extensible check set?

| Option | Description | Selected |
|--------|-------------|----------|
| Internal registry, fixed public list | Extensible in code, closed as a contract | ✓ |
| Hardcoded sequence | One function, five checks | |
| Registry with user plugins | Third-party checks | |

**User's choice:** Internal registry, fixed public list
**Notes:** Shipped set is exactly the five ONBRD-03 checks, generated into the docs. Plugins would turn an internal interface into a public API.

---

## Paths + Signposting (ONBRD-05 / ONBRD-06) and the ONBRD-07 Guard

### Q1 — How far does the `config` command group go?

| Option | Description | Selected |
|--------|-------------|----------|
| `config` group, `paths` only | One subcommand; obvious home for more later | ✓ |
| Top-level `gaia paths` | One less level, but the requirement says `config paths` | |
| Group with `paths` + `show` | Also print the resolved effective config | |

**User's choice:** `config` group, `paths` only
**Notes:** `config show` risks surfacing values that should not be printed.

### Q2 — Resolved location only, or provenance too?

| Option | Description | Selected |
|--------|-------------|----------|
| Path + source + exists | Which layer won, and whether the file is there | ✓ |
| Resolved paths only | Exactly what ONBRD-05 asks for | |
| Path + source, no existence check | Pure and fast, drops the most useful signal | |

**User's choice:** Path + source + exists
**Notes:** Answers "why is it reading *that* file?" — the real question behind path confusion. Same precedence table REF-03 must generate in Phase 2.

### Q3 — ONBRD-06 signposting approach?

| Option | Description | Selected |
|--------|-------------|----------|
| Rewrite help + decision table in root | Text only; zero behavior change | ✓ |
| Above, plus narrow the entry points | Make `dev` canonical, demote `start --unsafe` | |
| Above, plus a `gaia onboarding` topic | Dedicated help topic | |

**User's choice:** Rewrite help + decision table in root
**Notes:** Narrowing was rejected as behavior change on a load-bearing surface in the same phase that must prove the safe/unsafe matrix intact. A help topic would duplicate what Phase 2's docs site is about to own.

### Q4 — How is ONBRD-07 proven?

| Option | Description | Selected |
|--------|-------------|----------|
| Table-driven matrix test + CI gate | All four rows in `daemon_test.go`, run on every push | ✓ |
| Matrix test plus CLI-level integration test | Adds an end-to-end `gaia start` harness | |
| Extend the existing daemon tests | Least effort, guard stays implicit | |

**User's choice:** Table-driven matrix test + CI gate
**Notes:** `cmd/` sits at 14% coverage; the security boundary must not depend on tests that do not exist. The CLI integration harness is real value but belongs to PRODV2-03.

### Q5 — The audit-log row, which has no `GAIA_*` override and no per-OS default?

| Option | Description | Selected |
|--------|-------------|----------|
| Show configured file backends as-is | Report reality; "not configured" when absent | ✓ |
| Add `GAIA_AUDIT_FILE` + per-OS default | Symmetric table, cleaner REF-03 output | |
| Show all backend types, not just file | Include internal and webhook rows | |

**User's choice:** Show configured file backends as-is
**Notes:** Adding the env var and default would change audit configuration semantics inside a phase that promised not to touch the security model.

### Q6 — Should `config paths` work before `init`?

| Option | Description | Selected |
|--------|-------------|----------|
| Yes — it's the pre-init question | Platform defaults, source = default, exists = false | ✓ |
| Require a config file | Never prints a path that isn't real | |

**User's choice:** Yes — it's the pre-init question
**Notes:** `config paths` and `doctor` become the two commands that always run, whatever state the machine is in.

---

## Claude's Discretion

The user did not constrain these; planning decides them:

- Plan decomposition — one plan or several across the five surfaces, and in what order.
- How `gaia dev` and `--ephemeral` interact with the new self-unlock path.
- Whether `register --json` and `doctor --json` share a common output helper in `cmd/`.
- Exact wording of help text and remediation strings.
- Whether doctor's cert-validity check also warns on near-expiry (report only — renewal is PRODV2-04).

## Deferred Ideas

- Windows ACL support for credential files (considered under bundle Q10)
- `mlock` on the passphrase buffer (considered under unlock Q5)
- Deleting the passphrase file after first read (considered under unlock Q5)
- `gaia config show` — fully resolved effective config (considered under paths Q1)
- `GAIA_AUDIT_FILE` env override + per-OS audit default (considered under paths Q5)
- Narrowing the entry points: `dev` as canonical, demoting `start --unsafe` (considered under paths Q3)
- CLI-level integration test harness — already tracked as PRODV2-03 (considered under paths Q4)
- Certificate expiry checking and renewal — already tracked as PRODV2-04

## Process Notes

- One answer was rolled back at the user's request and re-decided: the passphrase-file naming question (unlock Q7).
- No scope creep was raised during discussion; all deferred items above are alternatives considered and set aside, not new capabilities proposed.
