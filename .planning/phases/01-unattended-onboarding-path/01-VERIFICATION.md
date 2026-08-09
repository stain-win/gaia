---
phase: 01-unattended-onboarding-path
verified: 2026-08-09T10:45:00Z
status: human_needed
score: 5/5 must-haves verified
behavior_unverified: 0
overrides_applied: 0
human_verification:
  - test: "Read `gaia --help`, `gaia init --help`, `gaia setup --help`, `gaia start --help`, `gaia dev --help`, and `gaia certs create-client --help` cold, as a first-time reader with no prior context, and confirm each situation maps to exactly one obvious command."
    expected: "No ambiguity about which entry point to use for a given situation; the root table and each command's 'Use this when:'/'Use instead:' blocks read as a single obvious answer."
    why_human: "Readability/UX judgment, not a mechanical assertion. The verifier read all six help outputs directly during this pass and found them clear, consistent, and non-ambiguous (see Criterion 5 below) — recorded as supporting evidence, not a substitute for the deferred human sign-off the plan itself calls for (01-06-SUMMARY.md D11, 01-01-SUMMARY.md D4/D7 sibling deferral)."
  - test: "Confirm via `/proc/<pid>/environ` (Linux) or an equivalent that the passphrase content never appears in the daemon process's environment or argv after a `--passphrase-file` self-unlock, on the actual target deployment platform (container/systemd), not just macOS `ps eww`."
    expected: "No passphrase content anywhere in the process's visible environment or command line, on every platform this ships to."
    why_human: "The verifier confirmed this on macOS via `ps eww <pid>` (no passphrase content in argv or env — only the `--passphrase-file <path>` flag naming the file, never its contents) and via source inspection of `ReadPassphraseFile`/`selfUnlockFromPassphraseFile` (byte-slice-only, `defer secutil.WipeBytes`). Full confidence requires the Linux/container environment this daemon actually deploys to, which was not available in this verification pass. Also note: `UnlockDB` takes an immutable Go `string`, so a short-lived string copy of the passphrase exists in the daemon's own heap until GC (documented, pre-existing, out-of-scope limitation — apps/gaia/daemon/passphrase.go:74-78) — 'not recoverable from the process afterward' holds for the file mechanism's own byte buffer, not for that GC-pending string copy."
---

# Phase 1: Unattended Onboarding Path Verification Report

**Phase Goal:** A script or agent with no human at a terminal can obtain working credentials, bring up an unlocked daemon, and confirm for itself that it is ready to serve secrets
**Verified:** 2026-08-09T10:45:00Z
**Status:** human_needed
**Re-verification:** No — initial verification

## Method

This phase's premise — an unattended caller succeeds with no human — was verified by
**building the actual binary** (`GOWORK=off make build`, producing `./bin/gaia`, later
deleted) and **exercising every success criterion end-to-end** against a scratch directory
(`$SCRATCH = /private/tmp/.../scratchpad/gaia-verify`), never touching any real Gaia
installation path. All daemon instances were started with `--unsafe --dir $SCRATCH/...`
on unused ports, and killed after use. Two named Go tests were also run directly
(`TestUnsafeModeStartMatrix`, `TestEntryPointHelpSignposting` + `TestEntryPointFlagsUnchanged`)
as single-test spot checks, not a full-suite run.

## Goal Achievement

### Observable Truths (Success Criteria)

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | One command writes `ca.crt`, client cert, and client key with correct permissions, no follow-up chmod | ✓ VERIFIED | `gaia clients register svc-a -o $SCRATCH/bundle-a --json` produced exactly 3 files. `stat` confirmed dir `0700`, `ca.crt`/`svc-a.crt` `0644`, `svc-a.key` `0600`. `diff` confirmed the written `ca.crt` is byte-identical to the daemon's own CA (RPC-sourced, D-04, not a disk read). See caveat below (WR-03). |
| 2 | Daemon started with only an env-var-pointed passphrase file comes up unlocked; passphrase not recoverable from the process afterward | ✓ VERIFIED | `gaia init --unsafe --passphrase-file ...` then `gaia start --unsafe --passphrase-file ... -p :54399` (backgrounded) — `gaia status` immediately reported `unlocked`, no `gaia unlock` call. Wrong passphrase → exit code **3**, no listener bound. Loose file mode (0644) → hard failure naming file + mode (0644), exit 3. `ps eww <pid>` on the running daemon showed no passphrase content in argv or environment (only the `--passphrase-file <path>` flag, naming the file, not its contents). Caveat noted in human-verification section re: the GC-pending string copy inside `UnlockDB`. |
| 3 | `gaia doctor` reports pass/fail + remediation for 5 named preconditions; `--json` matches human output | ✓ VERIFIED | Ran `gaia doctor` / `gaia doctor --json` against (a) a bare, uninitialized directory — all 5 ids present, zero false-pass, exit 1, honest `skipped`/`fail` verdicts with remediation; (b) a running unlocked daemon with an unregistered admin identity — 4 pass + 1 fail (`policy.access`), exit 1; (c) the same daemon with `--client svc-a` (a registered client) — **all 5 pass**, exit 0. JSON and human table showed identical ids, statuses, and order in every run. Remediation objects carry copy-exact commands and `https://docs.gaia.dev/troubleshooting/<check-id>` URLs, present only on non-passing checks by design (`Remediation *Remediation json:"remediation,omitempty"`, doc comment: "the copy-exact fix for a **non-passing** check"). |
| 4 | `gaia config paths` prints resolved db/config/certs/log/audit-log locations for the current platform | ✓ VERIFIED | Ran against (a) a fully initialized scratch install — 5 rows, correct absolute paths, correct `source` per layer (`config_file`, `flag`, `default`, `not_configured`), correct `exists` booleans; (b) a synthetic empty `$HOME` before any `init` — 5 rows, all `source: default`, all `exists: false`, platform-correct macOS paths (`~/Library/Application Support/Gaia/...`, `~/Library/Logs/Gaia/...`). `--json` output matched the human table row-for-row. |
| 5 | `--help` gives one obvious answer per entry point; the 4-row safe/unsafe matrix still refuses every disallowed combination | ✓ VERIFIED | `gaia --help` shows a 5-row situation→command table. `init`/`setup`/`start`/`dev --help` each open with `Use this when:`/`Use instead:` blocks naming the alternative. All 4 matrix rows exercised directly: safe-db+safe-start permitted (ran until timeout, no error); safe-db+`--unsafe` refused (`"database was created without --unsafe and cannot be started in unsafe mode"`); unsafe-db+safe-start refused (`"database was created in unsafe mode; you must pass --unsafe to start it"`); unsafe-db+`--unsafe` permitted (daemon1 ran and self-unlocked, see Truth 2). `TestUnsafeModeStartMatrix` (4 named subtests) and `TestEntryPointHelpSignposting`/`TestEntryPointFlagsUnchanged` (18 named subtests) all pass when run directly. |

**Score:** 5/5 success criteria verified by direct execution.

### Known-Context Findings — Confirmed Accurate

Per the task's `<known_context>`, these were checked for accuracy rather than re-litigated as new gaps:

- **WR-01/WR-02/WR-03 (01-REVIEW.md):** Confirmed accurately represented. WR-02 (TOCTOU in `ReadPassphraseFile`) confirmed by direct source read (`os.Stat` then a separate `os.ReadFile` by path, apps/gaia/daemon/passphrase.go:26-42). **WR-03 was independently reproduced by execution**: registering a fresh client into a directory containing a stale `ca.crt` at a loose mode (0640) via `--force` left that file's *content* updated but its *mode* unchanged at 0640 (`svc-b.crt`/`svc-b.key` correctly landed at 0644/0600; `ca.crt` did not). **Assessment:** this does not undermine Criterion 1 for the primary unattended path — a fresh `register` into an empty/nonexistent directory (the case exercised for `svc-a` and `svc-b` above) always lands at correct modes with zero follow-up chmod. WR-03 only manifests in the narrower "retry over a directory with a pre-existing, wrong-mode `ca.crt`" repair scenario, which additionally requires the daemon-side `AlreadyExists` gate to not fire (i.e., the client identity itself doesn't yet exist server-side) — a real but narrow gap, correctly scoped as Warning, not Critical.
- **Doctor's 5-check id set (`daemon.reachable`, `database.unlocked`, `cert.valid`, `cert.permissions`, `policy.access`):** confirmed exactly this set, in exactly this order, in both human and JSON output, in every run. Matches the locked 01-04 checkpoint decision. Criterion 3's "certificate presence/validity/permissions" is confirmed folded into `cert.valid` (presence+validity) + `cert.permissions`, per the documented design — not a gap.
- **Fresh-install `policy.access` self-diagnosis limitation (01-05-SUMMARY.md):** confirmed by execution — bare `gaia doctor` (no `--client`) against a running, unlocked daemon reported `policy.access: fail` ("no policy found for gaia_client") because the CLI's own admin identity has no policy by default. `gaia doctor --client svc-a` (after `gaia clients register svc-a`) reached an all-pass verdict immediately. **Assessment:** this is honest, correct diagnostic behavior, not a bug, and does not block the phase goal — the realistic unattended flow (register a client, then diagnose that client) reaches all-pass with no manual intervention. It is a minor UX rough edge for the "run doctor immediately after start with no client yet" case, whose remediation hint (`gaia policy set gaia_client <policy-file>`) is technically correct but not the most intuitive next step for that specific caller. Not scored as a gap.
- **Breaking change — safe mode refuses inline `GAIA_PASSPHRASE` for init/unlock/rotate-password (D-13/D-14):** confirmed intentional and consistent with Criterion 2; unsafe/dev mode is unaffected (confirmed — `gaia init --unsafe`/`gaia start --unsafe` both accepted `--passphrase-file` normally, and this is orthogonal to the inline-env restriction which only applies to `GAIA_PASSPHRASE`, not `--passphrase-file`/`GAIA_PASSPHRASE_FILE`).
- **`ListSecrets` has no per-path capability check (pre-existing, not this phase):** noted only, not scored — matches the task's instruction.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `apps/gaia/daemon/passphrase.go` | `ReadPassphraseFile` + self-unlock hook | ✓ VERIFIED | Present, wired into `Start()`, exercised by execution (exit 3 on bad passphrase/loose mode, unlocked status on success) |
| `apps/gaia/cmd/clients.go` (`register`) | 3-file hardened bundle writer | ✓ VERIFIED | Present, wired, exercised — correct modes on fresh registration |
| `apps/gaia/daemon/grpc_service.go` (`RegisterClient`) | `ca_certificate` field sourced from in-memory CA | ✓ VERIFIED | `grep` confirms only `s.d.caCert` (never `s.d.caKey`) is encoded; execution confirmed byte-identical `ca.crt` |
| `apps/gaia/config/paths.go`, `apps/gaia/cmd/config_paths.go` | Path provenance resolution + CLI | ✓ VERIFIED | Exercised pre-init and post-init, human + JSON both correct |
| `apps/gaia/daemon/doctor.go`, `doctor_daemon_checks.go`, `apps/gaia/cmd/doctor.go` | 5-check registry, CLI, JSON | ✓ VERIFIED | Exercised bare-machine, unlocked-no-policy, and `--client` all-pass scenarios |
| `apps/gaia/cmd/help_test.go` | Signposting + flags-unchanged regression tests | ✓ VERIFIED | Ran directly: 10 + 8 subtests pass |
| `apps/gaia/daemon/daemon_test.go` (`TestUnsafeModeStartMatrix`) | 4-row matrix regression test | ✓ VERIFIED | Ran directly: 4 subtests pass; matrix also independently reproduced via live binary execution |

### Requirements Coverage

| Requirement | Source Plan | Description | Status | Evidence |
|-------------|-------------|-------------|--------|----------|
| ONBRD-01 | 01-02 | Single command emits 3-file bundle, correct permissions | ✓ SATISFIED | Criterion 1 execution above |
| ONBRD-02 | 01-01 | Non-interactive passphrase-file unlock | ✓ SATISFIED | Criterion 2 execution above |
| ONBRD-03 | 01-04, 01-05 | `gaia doctor` 5-check pass/fail/skip + remediation | ✓ SATISFIED | Criterion 3 execution above |
| ONBRD-04 | 01-04 | `gaia doctor --json` machine-readable, matches human output | ✓ SATISFIED | Criterion 3 execution above (JSON/human parity confirmed in every run) |
| ONBRD-05 | 01-03 | `gaia config paths` resolved locations | ✓ SATISFIED | Criterion 4 execution above |
| ONBRD-06 | 01-06 | Entry-point signposting | ✓ SATISFIED | Criterion 5 execution above; readability itself flagged for human sign-off |
| ONBRD-07 | 01-06 | Safe/unsafe matrix regression guard | ✓ SATISFIED | Criterion 5 execution above; matrix test + live 4-row execution |

**No ORPHANED requirements** — all 7 ONBRD ids declared across the 6 plans' frontmatter are accounted for above.

**Traceability bookkeeping gap (not a code gap):** `.planning/REQUIREMENTS.md` §Onboarding and its §Traceability table still show ONBRD-01, 03, 04, 05, 06, 07 as unchecked/"Pending" — only ONBRD-02 is marked complete. This directly contradicts the coverage this verification independently confirmed by execution for all seven. This is a documentation-tracking discrepancy in `REQUIREMENTS.md` (stale, not updated after the phase's 6 plans completed), not a functional gap in the code — flagged so it gets corrected, not re-verified.

### Anti-Patterns Found

No TBD/FIXME/XXX debt markers found in phase-modified files. No placeholder/stub patterns found in the reviewed code (`doctor.go`, `passphrase.go`, `clients.go`, `paths.go`). The 01-REVIEW.md's 3 Warning findings (WR-01/WR-02/WR-03) are TOCTOU/non-atomicity gaps, independently confirmed above — Warning-level, not Blocker, consistent with the review's own severity call (local-attacker-only, or narrow retry-scenario preconditions).

### Behavioral Spot-Checks / Direct Execution

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Fresh register → 3-file bundle, correct modes | `gaia clients register svc-a -o <dir> --json` | dir 0700, ca.crt/cert 0644, key 0600, ca.crt byte-identical to daemon CA | ✓ PASS |
| `--force` over stale-mode `ca.crt` | `gaia clients register svc-b -o <dir> --force` (pre-populated `ca.crt` at 0640) | content updated, mode stayed 0640 (WR-03 reproduced) | ⚠ CONFIRMED GAP (Warning, pre-existing finding) |
| Self-unlock via passphrase file | `gaia start --unsafe --passphrase-file <file>` | `gaia status` → `unlocked`, no `gaia unlock` call | ✓ PASS |
| Wrong passphrase | same, wrong content in file | exit code 3, no listener bound | ✓ PASS |
| Loose passphrase file mode (0644) | same, 0644 mode | hard failure naming file + mode, exit 3 | ✓ PASS |
| Passphrase not in process argv/env | `ps eww <pid>` on running daemon | no passphrase content found | ✓ PASS (macOS only — see human-verification) |
| `doctor` on bare/uninitialized machine | `gaia doctor --json` (no db, no certs) | 5 ids, zero pass, exit 1, honest remediation | ✓ PASS |
| `doctor` no-`--client` on unlocked daemon, no policy | `gaia doctor --json` | 4 pass + 1 fail (`policy.access`), exit 1 | ✓ PASS (matches documented limitation) |
| `doctor --client svc-a` after registration | `gaia doctor --client svc-a --json` | all 5 pass, exit 0 | ✓ PASS |
| `config paths` pre-init | `env -i HOME=<empty> gaia config paths` | 5 rows, all default/false, correct macOS paths | ✓ PASS |
| `config paths` post-init | `gaia config paths --json` | 5 rows, correct source/exists per layer, JSON=human | ✓ PASS |
| Safe/unsafe matrix, all 4 rows | direct `gaia start`/`init` invocations | all 4 rows behave exactly per CLAUDE.md's table | ✓ PASS |
| `TestUnsafeModeStartMatrix` | `go test ./daemon/... -run TestUnsafeModeStartMatrix -v` | 4/4 subtests pass | ✓ PASS |
| `TestEntryPointHelpSignposting` + `TestEntryPointFlagsUnchanged` | `go test ./cmd/... -run ... -v` | 18/18 subtests pass | ✓ PASS |

### Human Verification Required

See frontmatter `human_verification` — both items are explicitly deferred-to-human items already flagged by the phase's own plans (01-01 D4/D7, 01-06 D11), for which this verification pass supplied its own supporting evidence (macOS `ps eww`, direct reading of all `--help` output) but cannot fully substitute for:

1. **Cold readability of `--help` text** — the verifier's own read of all six entry points found them clear and unambiguous; a second, genuinely first-time human reader should confirm.
2. **Passphrase-not-in-environment on the real deployment platform (Linux/container)** — confirmed on macOS via `ps eww`; the `/proc/<pid>/environ` check on the actual target platform, and awareness of the documented GC-pending string-copy caveat in `UnlockDB`, remain outstanding.

### Gaps Summary

No blocking gaps. All 5 ROADMAP success criteria and all 7 ONBRD requirements were independently verified by direct binary execution against a scratch environment, not by trusting SUMMARY.md claims. Three pre-existing/already-reviewed Warning-level findings (WR-01/02/03) were confirmed accurate by direct reproduction or source inspection; none blocks the phase goal. Two items remain for human sign-off per the phase's own deferred-verification convention (readability, and platform-specific process-environment confirmation) — these are `human_needed`, not `gaps_found`. One documentation-bookkeeping discrepancy was found in `.planning/REQUIREMENTS.md`'s traceability table (stale Pending checkboxes) and should be corrected but is not a code gap.

---

*Verified: 2026-08-09T10:45:00Z*
*Verifier: Claude (gsd-verifier)*
