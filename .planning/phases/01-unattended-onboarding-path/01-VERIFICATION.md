---
phase: 01-unattended-onboarding-path
verified: 2026-08-24T02:55:00Z
status: human_needed
score: 5/5 must-haves verified
behavior_unverified: 0
overrides_applied: 0
re_verification:
  previous_status: human_needed
  previous_score: 5/5
  gaps_closed:
    - "UAT gap 1 — `gaia start --unsafe --dir D` now writes `D/gaia-config.yaml` (0600), reachable via `-c` by a later invocation"
    - "UAT gap 2 — `gaia init` on a non-interactive stdin without `--auto-certs`/`--skip-certs` now fails with a named, actionable error instead of leaking a TUI library error"
    - "UAT gap 3 — `gaia start -p 50078` and `-p :50078` now resolve identically; malformed values are refused at the CLI boundary before `net.Listen`"
    - "UAT gap 4 — a policy file with an absent/blank `client_name` is now reported as a missing required field, not a mismatch against an empty value"
  gaps_remaining: []
  regressions: []
human_verification:
  - test: "UAT test 11 (01-01 D7): interrupt `gaia start` between the passphrase-file read completing and `UnlockDB` returning (e.g. SIGKILL mid-unlock under production-strength scrypt), and confirm no gRPC listener is ever bound and the passphrase buffer is provably wiped."
    expected: "Process exits non-zero (or is killed) with no listener bound at any point during the window; no residual passphrase bytes recoverable from a core dump or `/proc/<pid>/mem`."
    why_human: "Not exercised by any test and not reliably reproducible from outside the process — the window is milliseconds under unsafe-mode scrypt cost and 'the buffer was wiped' is not externally observable. `01-UAT.md` test 11 is explicitly recorded as `[pending]`, still awaiting a human answer as of 2026-08-24. The phase's own UAT tracking states it is not fully signed off until this is answered, though it is a confirmatory judgment on existing (unchanged-by-01-08) code, not a registered defect."
  - test: "Read all six `--help` outputs (`gaia --help`, `init`, `setup`, `start`, `dev`, `certs create-client`) cold as a genuinely first-time reader, confirming ONBRD-06's signposting still reads as unambiguous now that `--port`'s help text has changed (Task 4 of 01-08 edited it) and `gaia init`'s non-interactive guard message is new user-facing text."
    expected: "No ambiguity about which entry point to use for a given situation, and the two pieces of user-facing text 01-08 added or changed read as clear to a first-time reader, not just to the plan's own author."
    why_human: "Readability/UX judgment. `01-UAT.md` test 1 already confirmed this for the pre-01-08 help surface (user-confirmed 2026-08-24), but 01-08 changed the `--port` help string and added a new non-interactive-guard error message that was not part of that reading pass — the verifier's own reading of the new/changed text (both exercised live above) found it clear and consistent with the existing convention, but this is supporting evidence, not a substitute for a human sign-off on the delta."
overrides: []
gaps: []
---

# Phase 1: Unattended Onboarding Path Verification Report

**Phase Goal:** A script or agent with no human at a terminal can obtain working credentials, bring up an unlocked daemon, and confirm for itself that it is ready to serve secrets
**Verified:** 2026-08-24T02:55:00Z
**Status:** human_needed
**Re-verification:** Yes — after 01-08 gap-closure plan landed (previous 01-VERIFICATION.md dated 2026-08-09 is stale and superseded by this report)

## Method

This is a re-verification following plan 01-08, a `gap_closure: true` plan (Wave 6) that
closed four defects `01-UAT.md` found by exercising the shipped binary end to end on
2026-08-24. Plans 01-01 through 01-07 were previously verified (see the superseded
2026-08-09 report and the 2026-08-19 `01-SECURITY.md` re-audit); this pass re-confirms
those five roadmap Success Criteria still hold and independently exercises the four 01-08
fixes against a freshly **built** binary (`GOWORK=off make build` → `bin/gaia`), never
trusting `01-08-SUMMARY.md`'s claims. All daemon instances were started with
`--unsafe --dir <scratch>` on unused ports in the session scratchpad, then killed after
use — no real Gaia installation path was touched. `make test`, `go vet ./...`, and the
specific named tests the plan's own gates identify were run directly, not inferred from
the SUMMARY's reported gate output.

Per the task's explicit instruction, gate 1's caller-identity discrepancy and gate 9's
zero-match `-run 'TestStart'` regex (both documented as verification-*script* defects in
`01-08-SUMMARY.md`'s Deviations section, not code defects) were **not** taken on faith —
gate 1 was independently re-run with `--client my-app` and gate 9's real target,
`TestUnsafeModeStartMatrix`, was run directly by this verifier below.

## Goal Achievement

### Observable Truths (Roadmap Success Criteria)

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | One command writes `ca.crt`, the client certificate, and the client key into a chosen directory with correct permissions — no separate hunt for the CA cert, no follow-up `chmod` | ✓ VERIFIED | `gaia clients register my-app -o $D/creds --json` against a live `--unsafe` daemon produced exactly 3 files and exit 0; JSON carried only paths (`ca_path`, `cert_path`, `key_path`), no content. Unchanged by 01-08 (not in its `files_modified`). |
| 2 | A daemon started with only an env var pointing at a passphrase file comes up unlocked, and the passphrase is not recoverable from the process afterward | ✓ VERIFIED (partial — see human item) | `--passphrase-file` self-unlock exercised directly: `gaia start --unsafe --dir D --passphrase-file F` came up unlocked with no `gaia unlock` call. The "not recoverable afterward" half rests on macOS `ps eww` evidence + source inspection from the prior verification pass and `01-UAT.md` test 2 (user-confirmed pass, 2026-08-11). The narrower interrupted-unlock scenario (`01-UAT.md` test 11) remains explicitly `[pending]` — see Human Verification. |
| 3 | `gaia doctor` reports pass/fail plus a remediation hint for daemon reachability, unlock state, certificate presence/validity/permissions, and policy access — and `gaia doctor --json` returns the same verdicts as output an agent can branch on | ✓ VERIFIED | Ran `gaia -c $CFG doctor --client my-app --json` against a live daemon: 5 ids (`daemon.reachable`, `database.unlocked`, `cert.valid`, `cert.permissions`, `policy.access`), all `pass`, exit 0. Confirmed doctor's locked contract files (`daemon/doctor.go`, `daemon/doctor_daemon_checks.go`, `cmd/doctor.go`) carry no diff attributable to 01-08 (last commit on each is `19f6c57`, phase 01-07 — before 01-08). |
| 4 | `gaia config paths` prints the resolved database, config, certs, log, and audit-log locations for the current platform, so nobody has to read Go source to find a file | ✓ VERIFIED (accuracy caveat — see below) | `gaia -c $CFG config paths` printed 5 rows with correct paths and provenance. **Caveat, not a truth failure:** the printed `log_file` location (`<dir>/gaia.log`) does not match where the daemon *actually* writes logs — confirmed by direct execution below (CR-01). The command itself reports the *configured* value correctly (matching what ONBRD-05 asks for); the divergence is a separate, pre-existing defect in the logger wiring, not in this command. Flagged under Anti-Patterns, not scored as a truth failure. |
| 5 | Reading `--help` gives one obvious answer for when to use `init` vs `setup` vs `start` vs `--unsafe` vs ephemeral, and the four-row safe/unsafe database matrix still refuses every disallowed start combination | ✓ VERIFIED | `TestUnsafeModeStartMatrix` run directly (not the gate-9 `TestStart` regex, which matches zero tests — see Method): 4/4 subtests pass (`safe_db_safe_start`, `safe_db_unsafe_start`, `unsafe_db_safe_start`, `unsafe_db_unsafe_start`). Signposting text unchanged except `--port`'s help string (Task 4) and the new non-interactive-guard error text (Task 3) — both read clearly in this pass, but see Human Verification for the delta not covered by the prior human-confirmed UAT test 1. |

**Score:** 5/5 roadmap Success Criteria verified by direct execution against a freshly built binary.

### UAT Gap Closure (Plan 01-08) — Independently Re-exercised

| # | Gap (from `01-UAT.md`) | Status | Evidence |
|---|---|---|---|
| 1 | `--unsafe --dir D` never wrote `D/gaia-config.yaml`; `clients register` fell back to `127.0.0.1:50051` | ✓ CLOSED | `init --unsafe --dir D --auto-certs </dev/null` then `start --unsafe --dir D -p :50419` produced `D/gaia-config.yaml`, mode `0600`, containing `listen_addr: :50419`. `gaia -c D/gaia-config.yaml clients register my-app -o D/creds --json` succeeded (exit 0) — reached the actual running daemon, not the platform default. |
| 1b | No-overwrite + stale-address notice | ✓ CLOSED | Started once on `:50492`, killed, restarted on `:50493` against the same `--dir`: config file's md5 hash was byte-identical before and after; stderr printed `notice: .../gaia-config.yaml already records daemon.listen_addr ":50492"; this start is binding ":50493" — the on-disk config was not updated`, naming the file and both addresses. |
| 1c | No secret material in the written config | ✓ CLOSED | `grep -i -E "passphrase|devpass123|unsafe_mode|unsafe_dir|ephemeral"` against the written YAML returned no matches. |
| 2 | `gaia init` on a non-interactive stdin without `--auto-certs`/`--skip-certs` leaked `huh: could not open a new TTY: open /dev/tty: device not configured` | ✓ CLOSED | Same invocation (`init --unsafe --dir D2 --passphrase-file F </dev/null`, no `--auto-certs`) now exits 1 with `Error: no terminal is available: certificate setup requires an interactive terminal; pass --auto-certs or --skip-certs to continue non-interactively` — names both flags, never mentions `huh`. |
| 3 | `-p 50078` died in `net.Listen` with `missing port in address`; `-p :50078` worked | ✓ CLOSED | `gaia start --unsafe --dir D2 -p 50078` bound and was confirmed listening via `lsof -nP -iTCP:50078 -sTCP:LISTEN`; the written config recorded `listen_addr: :50078`. A malformed value (`garbage:::`) was refused at the CLI boundary before any listener attempt: `Error: invalid --port value "garbage:::": expected a bare port ... or a host:port pair ...`. |
| 4 | Omitted `client_name` reported as `client name mismatch: file has ''` | ✓ CLOSED | `policy set my-app <file-without-client_name>` now exits 1 with `Error: policy file ... is missing required field "client_name"; see \`gaia policy set --help\` for the expected schema`. The genuine-mismatch case is unaffected (`TestLoadPolicyFile/client_name_present_and_different` passes, preserving original wording per unit test). |

**Full unattended chain, no hand-authored config, no interactive input:** `init` →
`start` → `-c $CFG clients register` → `-c $CFG doctor --client my-app --json` all-pass
(exit 0) was run start-to-finish against the freshly built binary in this pass — the
milestone's core-value test completes with none of the four gaps present.

### Deferred Item — UAT Test 11 (not a code gap)

`01-UAT.md` records test 11 ("interrupted start between passphrase read and unlock
completion", 01-01 D7) as `[pending]` — explicitly still awaiting a human answer as of the
file's own `updated: 2026-08-24T01:05:00Z` timestamp. This is a confirmatory judgment on
pre-existing (unchanged by 01-08) code, not a registered defect, and does not touch any of
the four gaps 01-08 closed. Carried forward as a human-verification item below rather than
re-litigated here.

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `apps/gaia/cmd/daemon.go` — `writeUnsafeConfigIfAbsent`, `staleAddressNotice`, `normalizeListenAddr` | Single serialization choke point + stale-address notice + `--port` normalization | ✓ VERIFIED | Present, wired into `startCmd.RunE` after `configureUnsafeMode`/`configureEphemeralMode`; exercised end-to-end above (config written, notice printed, malformed port rejected before `net.Listen`). |
| `apps/gaia/cmd/daemon_test.go` | Table-driven coverage of round trip, no-overwrite, no-secret-material, `--port` normalization | ✓ VERIFIED | `TestWriteUnsafeConfigIfAbsent_RoundTrip` (5 subtests), `_DoesNotOverwrite`, `_CarriesNoSecretMaterial`, `TestNormalizeListenAddr` (10 subtests) all run directly — all pass. |
| `apps/gaia/cmd/dev.go` | Second `writeUnsafeConfigIfAbsent` call site | ✓ VERIFIED | `grep -c 'writeUnsafeConfigIfAbsent' cmd/dev.go` confirms the call at `runDev:73`, wired after `configureUnsafeMode`, immediately before `printDevConnectionInfo` at line 138. |
| `apps/gaia/cmd/init.go` | `stdinIsInteractive` seam + non-interactive guards | ✓ VERIFIED | Exercised via built binary (Gap 2 above); unit tests `TestHandleCertificateSetup_NonInteractiveGuard` (5 subtests), `TestRunInit_NonInteractivePassphraseGuard`, `TestNonInteractiveError_NamesEscapeHatches` (2 subtests) all pass. |
| `apps/gaia/cmd/policy.go` — `loadPolicyFile` | Extracted pre-flight distinguishing absence from mismatch | ✓ VERIFIED | `TestLoadPolicyFile` (7 subtests) passes; exercised via built binary (Gap 4 above). `awk`-scoped body confirmed to still call `ValidatePolicy`. |
| `apps/gaia/daemon/doctor.go`, `doctor_daemon_checks.go`, `cmd/doctor.go` | Untouched (locked contract, D-21/D-24) | ✓ VERIFIED | `git log -1` on each file returns commit `19f6c57` (phase 01-07) — no commit from 01-08 touches any of the three. |

### Requirements Coverage

| Requirement | Source Plan(s) | Description | Status | Evidence |
|-------------|-----------------|-------------|--------|----------|
| ONBRD-01 | 01-02 | Single command emits 3-file bundle, correct permissions | ✓ SATISFIED | Truth 1 above; unchanged by 01-08. |
| ONBRD-02 | 01-01, 01-08 | Non-interactive passphrase-file unlock; 01-08 makes the resulting daemon reachable via a written config | ✓ SATISFIED | Truth 2 + UAT gap 1 closure above. |
| ONBRD-03 | 01-04, 01-05 | `gaia doctor` 5-check pass/fail/skip + remediation | ✓ SATISFIED | Truth 3 above; doctor files confirmed untouched by 01-08. |
| ONBRD-04 | 01-04, 01-08 | `gaia doctor --json` machine-readable, matches human output; 01-08 fixes `init`'s non-interactive failure mode | ✓ SATISFIED | Truth 3 + UAT gap 2 closure above. |
| ONBRD-05 | 01-03, 01-08 | `gaia config paths` resolved locations; 01-08 fixes `--port` so the bound address matches what's reported | ✓ SATISFIED | Truth 4 + UAT gap 3 closure above (see CR-01 caveat under Anti-Patterns — a separate, pre-existing defect in what the daemon *does* with `log.file_path`, not in what `config paths` *reports*). |
| ONBRD-06 | 01-06, 01-08 | Entry-point signposting; 01-08 fixes the policy `client_name` error text | ✓ SATISFIED | Truth 5 + UAT gap 4 closure above; readability of the *changed* text flagged for human sign-off (not previously covered by the user-confirmed UAT test 1). |
| ONBRD-07 | 01-06 | Safe/unsafe matrix regression guard | ✓ SATISFIED | `TestUnsafeModeStartMatrix` run directly by this verifier — 4/4 pass. Confirmed untouched by 01-08 (`daemon_lifecycle.go` and the matrix test are both listed prohibitions in 01-08's frontmatter and were not among its `files_modified`). |

**No ORPHANED requirements** — all 7 ONBRD ids from `.planning/REQUIREMENTS.md`'s
traceability table are accounted for above, sourced from the `requirements:` frontmatter
of plans 01-01 through 01-08.

**Traceability bookkeeping gap (not a code gap, still unresolved):** `.planning/REQUIREMENTS.md`
still shows ONBRD-01, 05, 06, 07 as unchecked/"Pending" in both the checklist (lines 35, 39-41)
and the traceability table (lines 135, 139-141), while ONBRD-02/03/04 are marked complete.
This was flagged identically by the 2026-08-09 verification pass and has not been corrected
since — it is a stale documentation-tracking artifact in `REQUIREMENTS.md`, not a functional
gap; all 7 requirements are independently confirmed satisfied by direct execution above.

### Anti-Patterns Found

No TBD/FIXME/XXX debt markers in any file `01-08` modified (`cmd/daemon.go`, `cmd/dev.go`,
`cmd/init.go`, `cmd/policy.go`, and the three new `*_test.go` files) — confirmed by direct
grep. No placeholder/stub patterns found in the reviewed diff.

**Two Critical findings from `01-REVIEW.md` (2026-08-24, this run) bear on the phase goal and
were independently re-confirmed by this verifier — neither is a BLOCKER, both are real:**

- **CR-01 — CLI logger ignores `cfg.Log.FilePath`/`cfg.Log.Level` entirely** (`cmd/root.go:61`,
  unchanged by 01-08). Confirmed by direct execution: `gaia config paths` reports the log file
  will land at `<dir>/gaia.log`, but a live `--unsafe` daemon run in that same directory left
  no `gaia.log` inside `<dir>` at all — instead writing `gaia_audit.log` to the invoking
  process's cwd. **Assessment:** does not block any of the 5 roadmap Success Criteria or any
  of the 7 ONBRD requirements as tested — `gaia config paths` itself reports the *configured*
  value correctly (ONBRD-05's literal ask), and no other onboarding step (register, doctor,
  unlock) depends on log file location. It is a real, pre-existing truthfulness gap between
  what `config paths` implies and where logs actually land, which would confuse an unattended
  agent trying to tail logs for its own diagnosis. **Verdict: WARNING, not BLOCKER** — worth a
  follow-up plan, does not gate this phase's goal.
- **CR-02 — `gaia dev --seed` is broken for every namespace except `"common"`** (`cmd/dev.go:27-31,
  190-196`, unchanged by 01-08). Confirmed by direct code read: `seedSecrets` calls
  `d.AddSecret(s.Namespace, s.Namespace, s.Key, s.Value)` — passing the namespace as the
  *client name* — and `runDev` never calls `RegisterClient` before seeding. **Assessment:**
  `gaia dev --seed` is not one of the 5 roadmap Success Criteria or 7 ONBRD requirements; the
  phase's tested unattended path is `init`/`start` + `clients register` + `policy set` +
  `doctor`, all of which work correctly and were exercised end-to-end above without `dev
  --seed` in the loop. `gaia dev` itself (non-seed path) works — confirmed 01-08 wired
  `writeUnsafeConfigIfAbsent` into `runDev` correctly (artifact table above). **Verdict:
  WARNING, not BLOCKER** — a real defect in an adjacent convenience feature, tracked for
  follow-up, does not gate this phase's stated goal.

A third Critical (CR-03, `DeleteSecret` missing input validation) and five Warnings (WR-01
through WR-05 in `01-REVIEW.md`) were also reviewed; none touches the onboarding surface
this phase's Success Criteria cover, and none is newly introduced by 01-08. Not re-litigated
here — see `01-REVIEW.md` for full detail.

### Behavioral Spot-Checks / Direct Execution (this verification pass)

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Full build from source | `GOWORK=off make build` | binary produced, `bin/gaia` | ✓ PASS |
| Full test suite | `GOWORK=off go test ./...` (apps/gaia) | all packages `ok` | ✓ PASS |
| Static analysis | `GOWORK=off go vet ./...` | clean, no output | ✓ PASS |
| ONBRD-07 matrix (real test name, not gate 9's non-matching regex) | `go test ./daemon/... -run TestUnsafeModeStartMatrix -v` | 4/4 subtests pass | ✓ PASS |
| Gap 1: config written on `start --unsafe --dir D -p :50419` | live binary | `D/gaia-config.yaml`, mode 0600, `listen_addr: :50419` | ✓ PASS |
| Gap 1: `clients register` reaches the real daemon via `-c` | live binary | exit 0, JSON with correct paths | ✓ PASS |
| Gap 1b: no-overwrite + stale notice on port change | live binary, two starts | file byte-identical (md5 match); notice named file + both addresses | ✓ PASS |
| Gap 1c: no secret material in written config | `grep` on emitted YAML | no match for passphrase/runtime-only fields | ✓ PASS |
| Gap 2: `init` non-interactive, no `--auto-certs` | live binary, `</dev/null` | exit 1, names `--auto-certs`/`--skip-certs`, no `huh` mention | ✓ PASS |
| Gap 3: bare `-p 50078` binds | live binary + `lsof` | listener bound on 50078; config recorded `:50078` | ✓ PASS |
| Gap 3: malformed `-p` rejected pre-`net.Listen` | live binary | exit 1, names both accepted forms | ✓ PASS |
| Gap 4: policy file missing `client_name` | live binary | exit 1, names `client_name` + `gaia policy set --help` | ✓ PASS |
| Full unattended chain: init→start→register→(default policy)→doctor all-pass | live binary, single session | doctor `--client my-app --json` all 5 pass, exit 0, even before an explicit `policy set` (default policy from `clients register`) | ✓ PASS |
| Unit tests for all four 01-08 fixes | `go test ./cmd/... -run '...'` | `TestWriteUnsafeConfigIfAbsent*` (7 subtests), `TestNormalizeListenAddr` (10), `TestHandleCertificateSetup_NonInteractiveGuard` (5), `TestRunInit_NonInteractivePassphraseGuard`, `TestNonInteractiveError_NamesEscapeHatches` (2), `TestLoadPolicyFile` (7) | ✓ PASS (31/31 subtests) |
| CR-01 reproduction | live binary | `config paths` reports `<dir>/gaia.log`; actual daemon wrote `gaia_audit.log` to cwd instead | ⚠ CONFIRMED (Warning, pre-existing, not this plan's scope) |
| CR-02 reproduction | source read, `cmd/dev.go:190-196` | `seedSecrets` passes namespace as client name; no `RegisterClient` call in `runDev` | ⚠ CONFIRMED (Warning, pre-existing, not this plan's scope) |
| No debt markers in 01-08's `files_modified` | `grep -rn -E "TBD|FIXME|XXX"` | no matches | ✓ PASS |
| Doctor's locked contract files untouched by 01-08 | `git log -1` on each file | last commit `19f6c57` (phase 01-07) on all three | ✓ PASS |

### Human Verification Required

See frontmatter `human_verification` — both items:

1. **UAT test 11 (interrupted start, 01-01 D7)** — explicitly `[pending]` in `01-UAT.md`,
   unrelated to and unchanged by 01-08. Not exercisable programmatically; needs a human
   decision on whether to accept the code-structure argument (`defer secutil.WipeBytes`,
   synchronous single-threaded path before `net.Listen`) as sufficient, or to invest in an
   external reproduction harness.
2. **Cold readability of the two pieces of user-facing text 01-08 added or changed**
   (`--port`'s help string, and the new non-interactive-guard error message) — `01-UAT.md`
   test 1 confirmed the *pre-01-08* help surface with a real user on 2026-08-11, but that
   pass predates these two specific strings. This verifier's own reading found both clear
   and consistent with the surrounding convention, but per the phase's own deferred-human
   convention this is supporting evidence, not a substitute.

### Gaps Summary

No blocking gaps. All 5 roadmap Success Criteria and all 7 ONBRD requirements were
independently re-verified by direct execution against a freshly built binary — not by
trusting `01-08-SUMMARY.md`'s claims. All four UAT gaps 01-08 set out to close were
independently reproduced as closed, including the no-overwrite/stale-notice and
no-secret-material sub-guarantees that were not explicitly re-stated as roadmap Success
Criteria but are part of 01-08's own `must_haves`. `01-08-SUMMARY.md`'s two documented
verification-*script* discrepancies (gate 1's caller-identity target, gate 9's zero-match
`TestStart` regex) were independently confirmed to be script issues, not code defects, by
re-running the corrected invocations directly rather than trusting the SUMMARY's account.

Two Critical findings from this run's `01-REVIEW.md` (CR-01 logger, CR-02 `dev --seed`)
were independently reproduced and assessed against the phase's 5 Success Criteria and 7
ONBRD requirements — neither blocks any of them; both are pre-existing defects in adjacent
surfaces (log wiring, a `dev --seed` convenience feature), not introduced by 01-08 and not
part of what the roadmap asks this phase to prove. Recommended as follow-up work, not as a
phase-01 gap.

Two items remain for human sign-off (UAT test 11; readability of two new/changed strings)
— these are `human_needed`, not `gaps_found`. One documentation-bookkeeping discrepancy
persists in `.planning/REQUIREMENTS.md`'s traceability table (unchanged since the prior
verification pass) and should be corrected but is not a code gap.

---

*Verified: 2026-08-24T02:55:00Z*
*Verifier: Claude (gsd-verifier)*
