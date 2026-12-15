---
status: diagnosed
phase: 01-unattended-onboarding-path
source: [01-VERIFICATION.md, 01-01-SUMMARY.md, 01-02-SUMMARY.md, 01-03-SUMMARY.md, 01-04-SUMMARY.md, 01-05-SUMMARY.md, 01-06-SUMMARY.md, 01-07-SUMMARY.md, 01-08-SUMMARY.md]
started: 2026-08-09T10:45:00Z
updated: 2026-12-15T00:00:00Z
---

## Current Test

[gaps closed by 01-08 — all 12 tests passed; test 11 accepted as-is by user 2026-12-15]

number: 11
name: Interrupted start between passphrase read and unlock completion (01-01 D7)
status: still awaiting user response — not answered before the session moved to gap
  diagnosis on 2026-08-24. It does not block gap closure (it is a confirmatory judgment
  on existing behavior, not a defect), but the phase is not fully UAT-signed-off until
  it is answered. Re-enter with /gsd-verify-work 1.

automation_note: |
  2026-12-11 — the externally observable half of test 11 is automated and passing
  (TestUAT11_InterruptBetweenPassphraseReadAndUnlock, apps/gaia/e2e/uat_test.go): SIGKILL,
  SIGTERM and SIGINT landed between passphrase read and unlock completion all exit non-zero
  with no listener ever bound. What remains open is only "the passphrase buffer is wiped on
  that path". Finding: the daemon installs no signal handler, so the `defer secutil.WipeBytes`
  does NOT run on SIGINT/SIGTERM — the why_human reasoning under test 11 below is incorrect on
  that point; the memory is reclaimed by the OS instead. DECIDED 2026-12-15: user accepted
  as-is; test 11 is passed.

test_12: passed — confirmed by user 2026-12-15 (see test 12 below).

gaps_closed: |
  All four gaps recorded in the Gaps section below were closed by plan 01-08 and confirmed
  by direct execution against a freshly built binary during re-verification on 2026-08-24:
  the unsafe-mode config file is now written (0600, correct listen_addr, never overwritten,
  stale-address notice on divergence), `gaia init` fails usefully off a non-TTY naming both
  flags, `-p 50078` and `-p :50078` resolve identically, and an omitted policy `client_name`
  is named as missing. The Gaps section is retained as the historical record of what was
  found and why 01-08 existed.

## Tests

### 1. Cold readability of the CLI help surface

expected: Read `gaia --help`, `gaia init --help`, `gaia setup --help`, `gaia start --help`, `gaia dev --help`, and `gaia certs create-client --help` cold, as a first-time reader with no prior context, and confirm each situation maps to exactly one obvious command. No ambiguity about which entry point to use; the root table and each command's "Use this when:" / "Use instead:" blocks read as a single obvious answer.
why_human: Readability/UX judgment, not a mechanical assertion. The verifier read all six help outputs during its pass and found them clear, consistent, and non-ambiguous — recorded as supporting evidence, not as a substitute for the human sign-off the plans themselves deferred (01-06-SUMMARY.md D11; 01-01-SUMMARY.md D4/D7 sibling deferral).
result: pass
note: |
  First attempt reported "there is no dev command". Investigated before recording:
  the user had run a stale `/usr/local/bin/gaia` (v0.0.1-rc.8-4-gdf0d564) that
  predates this phase and lacks `dev`, `doctor`, AND `config`. A fresh build from
  HEAD (v0.0.1-rc.16-48-gd53a1d7) has all three; `cmd/dev.go:206` registers
  `devCmd`. NOT a code defect — no gap recorded. Re-tested against ./bin/gaia and
  the help surface passed. Stale-binary shadowing captured separately as a todo
  (see .planning/todos/pending/) since an unattended agent could not self-diagnose it.

### 2. Passphrase absence from process environment on the real deployment target

expected: Confirm via `/proc/<pid>/environ` (Linux) or equivalent that the passphrase content never appears in the daemon process's environment or argv after a `--passphrase-file` self-unlock, on the actual target deployment platform (container/systemd) — not just macOS. No passphrase content anywhere in the process's visible environment or command line, on every platform this ships to.
why_human: The verifier confirmed this on macOS via `ps eww <pid>` (no passphrase content in argv or env — only the `--passphrase-file <path>` flag naming the file, never its contents) and by source inspection of `ReadPassphraseFile` / `selfUnlockFromPassphraseFile` (byte-slice-only, `defer secutil.WipeBytes`). Full confidence requires the Linux/container environment this daemon actually deploys to, which was not available in this pass.
note: |
  Known, documented, pre-existing limitation surfaced during verification —
  `UnlockDB` takes an immutable Go `string`, so a short-lived string copy of the
  passphrase lives in the daemon's heap until GC
  (apps/gaia/daemon/passphrase.go:74-78). "Not recoverable from the process
  afterward" holds for the file mechanism's own byte buffer, not for that
  GC-pending string copy. Out of scope for this phase; recorded so it is not
  rediscovered as a surprise later.
result: pass
confirmed_by: user (2026-08-11)

### 3. Wrong passphrase in a correctly-permissioned file (01-01 D4)

expected: Exits non-zero with distinct exit code 3, and no gRPC listener is ever bound.
result: pass
source: exercised
evidence: |
  Built HEAD binary (v0.0.1-rc.16-61-g00cf333). Initialized an unsafe dev DB, then
  started it with a 0600 file holding the wrong passphrase:
    exit code = 3 (distinct, as contracted by D-16)
    stderr    = "daemon failed to start: self-unlock from passphrase file failed: invalid passphrase"
    lsof -nP -iTCP:50077 -sTCP:LISTEN → no listener bound
  This closes the half 01-01-SUMMARY.md flagged as needing a spawned binary
  ("the os.Exit(3) call in cmd/daemon.go"); the no-listener half was already unit-tested.
confirmed_by: exercised 2026-08-24

### 4. End-to-end unattended tracer (01-05 D5)

expected: An unattended caller goes from a passphrase file → unlocked daemon → placed
  credentials → a machine-readable all-pass `gaia doctor --json` verdict.
result: pass
source: exercised
evidence: |
  Full chain run against a live daemon, no interactive input at any step:
    1. gaia init --unsafe --dir DEV --passphrase-file F --auto-certs   → exit 0
    2. gaia start --unsafe --dir DEV --passphrase-file F -p :50078     → self-unlocked, listener bound
    3. gaia clients register my-app -o CREDS --json                    → exit 0, JSON with ca/cert/key paths
    4. gaia doctor --json                                              → 4/5 pass, policy.access fail + remediation
    5. followed the emitted remediation (gaia policy set)              → exit 0
    6. gaia doctor --json                                              → ALL 5 PASS, exit 0
  Step 4→5→6 is the core value working as designed: doctor reported the gap, emitted a
  remediation, and the remediation resolved it. Friction encountered on the way is recorded
  as gaps below — the chain completes, but not without hand-holding.
confirmed_by: exercised 2026-08-24

### 5. Client credential bundle placement and permissions (01-02, ONBRD-01)

expected: A single command emits `ca.crt`, the client certificate, and the client key to a
  chosen directory with correct file permissions; JSON output carries paths only.
result: pass
source: exercised
evidence: |
  gaia clients register my-app -o CREDS --json →
    CREDS/          drwx------  (0700)
    ca.crt          -rw-r--r--  (0644)
    my-app.crt      -rw-r--r--  (0644)
    my-app.key      -rw-------  (0600)
  JSON emitted client_name, ca_path, cert_path, key_path — no certificate or key content
  (confirms T-02-08's registered mitigation at runtime).
confirmed_by: exercised 2026-08-24

### 6. doctor human table and hostile --client rejection (01-07 D5)

expected: `gaia doctor` on a normal machine still prints the same human table and
  copy-pasteable commands; `gaia doctor --client 'not a name'` prints a validation error.
result: pass
source: exercised
evidence: |
  gaia doctor            → 5-row table, [pass]/[fail]/[skip] verdicts, remediation indented
                           under the failing row; exit 1 with one fail, exit 0 all-pass.
  gaia doctor --json     → valid JSON, {results:[{id,status,message,remediation:{command,docs_url}}]}
  gaia doctor --client 'not a name' →
    "Error: invalid --client flag \"not a name\": invalid client name: validation failed for
     name: must be 1-63 characters, start/end with a letter/number, and contain only
     lowercase letters, numbers, '-', or '_'"
    exit 1 — rejected at the CLI boundary before reaching DoctorOptions (T-04-02 closure,
    confirmed at runtime rather than only by unit test).
confirmed_by: exercised 2026-08-24

### 7. config paths resolution and source attribution (01-03, ONBRD-05)

expected: `gaia config paths` shows resolved locations for database, config, certs, log, and
  audit log, with an honest source column and no invented defaults.
result: pass
source: exercised
evidence: |
  Default invocation → 5 rows; sources config_file / default / not_configured; audit_log
  correctly "-" / not_configured rather than an invented per-OS default.
  With -c pointing at a dev config → config_file row reports source "flag" and every path
  re-resolves under the dev dir. Works pre-daemon-start (locations only, never contents).
confirmed_by: exercised 2026-08-24

### 8. Env surface and no-invented-defaults (01-03 D3, D6)

expected: The seven existing GAIA_ variables are the complete env surface; no row claims an
  env source for a field with no corresponding os.Getenv call.
result: pass
source: mechanical
evidence: |
  grep -c 'os.Getenv("GAIA_' apps/gaia/config/config.go → 7 (matches the acceptance criterion).
  NOTE: classified as a human checkpoint only because these entries carry `kind: automated`,
  which is outside the allowed enum — a schema typo, not a real judgment call. See Gaps.
confirmed_by: mechanical 2026-08-24

### 9. Entry points unchanged; superseded tests removed; CI gates the matrix (01-06 D3, D6, D8, D9)

expected: No entry point narrowed/hidden/deprecated; the two superseded single-case tests are
  removed; no production code changed to make the matrix test pass; CI gates it on every push.
result: pass
source: mechanical
evidence: |
  D3 — no `Hidden:` in any cmd/*.go; TestEntryPointFlagsUnchanged (8 subtests) passes.
  D6 — grep TestStart_SafeDB_RefusesUnsafeFlag → 0; TestStart_UnsafeDB_RefusesSafeStart → 0.
  D8 — commit 2523d65 ("consolidate the safe/unsafe start matrix") touched exactly one file:
       apps/gaia/daemon/daemon_test.go (102+/71-). No production file in the commit.
  D9 — grep -c 'make test' .github/workflows/ci.yml → 1 (existing, unmodified step).
  Same `kind: automated` schema typo as test 8.
confirmed_by: mechanical 2026-08-24

### 10. Design-shape checkpoints (01-04 D7, 01-06 D10)

expected: Checks register against a small internal Checker interface with a closed,
  code-extensible registry and no exported registration function; and the safe/unsafe start
  decision introduces no numeric threshold, rounding, truncation, or tie-break.
result: pass
source: mechanical
evidence: |
  01-04 D7 — `type Checker interface` at daemon/doctor.go:103; registry is a closed
    `var checks = []Checker{` at :118; no exported Register/AddCheck function exists.
    Each checker is its own type with ID()/Run(), so each is independently unit-testable.
  01-06 D10 — the decision is daemon_lifecycle.go:270-272, two cases over two booleans
    (`!dbIsUnsafe && d.unsafeMode`, `dbIsUnsafe && !d.unsafeMode`). No numeric surface exists
    to threshold, round, truncate, or tie-break.
confirmed_by: mechanical 2026-08-24

### 11. Interrupted start between passphrase read and unlock completion (01-01 D7)

expected: A `gaia start` interrupted between reading the passphrase file and completing unlock
  exits non-zero with no gRPC listener bound, and the passphrase buffer is wiped on that path.
result: pass
confirmed_by: user (2026-12-15) — accepted as-is.
acceptance_note: |
  Exit-non-zero / no-listener half is automated and passing
  (TestUAT11_InterruptBetweenPassphraseReadAndUnlock, apps/gaia/e2e/uat_test.go, commit 3b7608f).
  The "buffer is wiped" half is accepted with a known deviation: the daemon has no signal
  handler, so the deferred wipe does not run on SIGINT/SIGTERM (the why_human reasoning below is
  incorrect on that point); the OS reclaims the process memory instead. Adding a signal handler
  is a possible follow-up, not a Phase 01 requirement.
why_human: |
  Not exercised by any test, and not reliably reproducible from outside the process: the
  window between ReadPassphraseFile returning and UnlockDB completing is milliseconds under
  the unsafe-mode scrypt cost, and "the buffer was wiped" is not externally observable.
  The claim rests on code structure: ReadPassphraseFile and selfUnlockFromPassphraseFile run
  synchronously and single-threaded before net.Listen, with `defer secutil.WipeBytes` on the
  buffer — so any interrupt on that path unwinds the defer and exits before a listener exists.
  Supporting evidence gathered: the listener is provably bound only after unlock succeeds
  (test 3 above showed a failed unlock leaves no listener at all).

### 12. Cold readability of the two user-facing strings 01-08 changed (ONBRD-06 delta)

expected: Read `gaia start --help` and trigger `gaia init` on a non-interactive stdin without
  `--auto-certs`/`--skip-certs`. The `--port` help text (reworded by 01-08 Task 4) and the new
  non-interactive-guard error message both read as unambiguous to a genuinely first-time
  reader, and remain consistent with the signposting test 1 already signed off.
result: pass
confirmed_by: user (2026-12-15) — also re-confirmed test 1 against the post-01-08 help surface.
  Content pinned by TestUAT01_HelpSurfaceSignposting and TestUAT12_PortHelpAndNonInteractiveGuard
  (apps/gaia/e2e/uat_test.go, commit 3b7608f).
why_human: |
  Readability/UX judgment, and a scoped delta rather than a fresh pass. Test 1 above confirmed
  the help surface with a real user on 2026-08-11, but that predates both of these strings:
  01-08 Task 4 reworded `--port`'s help to cover the bare-port form (`-p 50078` and
  `-p :50078` now resolve identically), and Task 3 introduced an entirely new error message
  naming `--auto-certs` and `--skip-certs` where the `huh` TUI library's `/dev/tty` device
  error used to surface.
  Supporting evidence gathered: the verifier exercised both strings live against a freshly
  built binary and found them clear and consistent with the surrounding convention — the
  guard message names both flags and never mentions the TUI library. That is supporting
  evidence, not a substitute, under this phase's own deferred-human convention.

## Summary

total: 12
passed: 12
issues: 0
pending: 0
skipped: 0
blocked: 0

*Coverage classification across the seven SUMMARY files: 49 deliverables, 36 auto-covered by
passing tests, 13 human checkpoints. Tests 1-2 were confirmed by the user on 2026-08-11; tests
3-10 were resolved this session by exercising the built binary or by mechanical check; test 11
remains open.*

## Gaps

# Findings from exercising the unattended path end to end (2026-08-24).
# None of these failed a registered checkpoint — the tracer completes. They are friction
# discovered on the way, and they bear directly on the milestone's core value:
# "an AI coding agent can wire Gaia into a new project unattended, end to end."

- truth: "gaia start --unsafe --dir <dir> writes <dir>/gaia-config.yaml so later CLI calls can find the daemon"
  status: failed
  reason: "Exercised: after `gaia init --unsafe --dir DEV` and `gaia start --unsafe --dir DEV`, DEV contained only certs/ and gaia.db — no gaia-config.yaml. Subsequent `gaia clients register` fell back to the platform default and dialed 127.0.0.1:50051 (connection refused) instead of the running daemon. CLAUDE.md's unsafe-mode spec states Config should be `<dir>/gaia-config.yaml` (auto-generated if absent). Completing the tracer required hand-writing the config file."
  severity: major
  test: 4
  root_cause: "configureUnsafeMode (apps/gaia/cmd/daemon.go:260-295) resolves every unsafe-mode path in memory — cfg.Daemon.DBFile (:281), cfg.TLS.CertsDirectory (:282), cfg.Log.FilePath (:286), audit backends (:291-293) — and MkdirAll's both <dir> (:272) and <dir>/certs (:276), but never serializes cfg to disk. There is no gaia-config.yaml write anywhere in cmd/daemon.go. CLAUDE.md's unsafe-mode directory-layout table specifies Config → <dir>/gaia-config.yaml (auto-generated if absent); that row was never implemented. Every other row in that table was."
  artifacts:
    - path: "apps/gaia/cmd/daemon.go"
      issue: "configureUnsafeMode mutates cfg in memory only; the spec's config-file row is unimplemented"
  missing:
    - "Serialize the resolved cfg to <dir>/gaia-config.yaml at the end of configureUnsafeMode when absent, mode 0600"
    - "Do not overwrite an existing gaia-config.yaml (the spec says 'if absent')"
    - "Test: after gaia start --unsafe --dir DEV, DEV/gaia-config.yaml exists and a subsequent CLI call with -c that file reaches the running daemon"
  debug_session: ""

- truth: "gaia init works unattended in a non-TTY environment"
  status: failed
  reason: "Exercised: `gaia init --unsafe --dir DEV --passphrase-file F` without --auto-certs exits 1 in a non-TTY with `huh: could not open a new TTY: open /dev/tty: device not configured`. The error names the TUI library, not the fix. An unattended agent cannot infer that --auto-certs (or --skip-certs) is the way out. Adding --auto-certs succeeds."
  severity: major
  test: 4
  root_cause: "cmd/init.go gates certificate generation on `if !skipCerts` (:133) and then calls huh forms unconditionally — huh.NewForm(...).Run() at :257/:266 (the reuse-existing-certs confirm) and :282+ (the cert form). Neither branch tests whether stdin is a terminal, so in a non-TTY huh fails at its own layer and its raw error surfaces verbatim: 'huh: could not open a new TTY: open /dev/tty: device not configured'. --auto-certs is the escape hatch and works, but nothing in the error names it. The passphrase form (:199-228) is correctly bypassed by --passphrase-file, so the flag design is right — only the cert branch lacks the equivalent non-interactive path detection."
  artifacts:
    - path: "apps/gaia/cmd/init.go"
      issue: "huh forms in the cert branch run without a TTY check; huh's internal error is surfaced unmapped"
  missing:
    - "Detect a non-interactive stdin (term.IsTerminal(int(os.Stdin.Fd()))) before running any huh form in init"
    - "On non-TTY, fail with an actionable error naming --auto-certs and --skip-certs instead of leaking huh's TTY error"
    - "Test: init in a non-TTY without --auto-certs exits non-zero with an error mentioning --auto-certs"
  debug_session: ""

- truth: "--port accepts what its help text describes"
  status: failed
  reason: "Exercised: `gaia start -p 50078` fails at runtime with `failed to listen: listen tcp: address 50078: missing port in address`. The flag help reads 'The port to run the gRPC server on', but the value must be a host:port fragment (`:50078`). The error text does not name the expected format."
  severity: minor
  test: 4
  root_cause: "cmd/daemon.go:85 assigns the --port flag value straight to cfg.Daemon.ListenAddr with no normalization or validation. The flag is registered at :368 as \"The port to run the gRPC server on\", so 'a port' is exactly what a reader supplies — but ListenAddr is a host:port string handed to net.Listen, which rejects a bare number with 'missing port in address'. The mismatch is between the flag's documented contract and the field it writes."
  artifacts:
    - path: "apps/gaia/cmd/daemon.go"
      issue: "line 85 assigns a bare port to a host:port field; line 368 help text promises port semantics"
  missing:
    - "Normalize in cmd/daemon.go: if the --port value contains no colon, treat it as a bare port and prefix ':'"
    - "Reject a malformed value at the CLI boundary with a message naming the accepted forms, rather than at net.Listen"
    - "Test: -p 50078 and -p :50078 both bind successfully; -p garbage fails with an actionable CLI error"
  debug_session: ""

- truth: "The policy.access remediation is executable as emitted"
  status: failed
  reason: "Exercised: doctor emits `gaia policy set gaia_client <policy-file>` but nothing states the policy file schema. A reasonable first attempt ({rules:[...]}) is rejected with `client name mismatch: file has '', command specified 'gaia_client'` — the file must also carry a client_name field. Schema is discoverable in examples/policy-*.json, but the remediation does not point there. Once corrected, the command succeeds and doctor goes all-pass."
  severity: minor
  test: 4
  root_cause: "NARROWER THAN FIRST REPORTED. The schema is in fact documented — `gaia policy set --help` carries a full worked example including client_name (cmd/policy.go:125-142), and examples/policy-*.json all show it. The real defect is the error text: cmd/policy.go:164 reports `client name mismatch: file has '%s', command specified '%s'`, which renders as \"file has ''\" when client_name is absent entirely. A missing required field is reported as a mismatch against an empty string, pointing the reader at a value conflict rather than at an omission. Secondary: doctor's remediation string (daemon/doctor_daemon_checks.go:222) offers no pointer to the documented schema."
  artifacts:
    - path: "apps/gaia/cmd/policy.go"
      issue: "line 164 reports an absent client_name as a mismatch against '' instead of a missing-field error"
  missing:
    - "Distinguish absent client_name from a genuine mismatch at cmd/policy.go:164 and name the required field"
    - "Consider pointing the error (or the doctor remediation) at `gaia policy set --help` where the schema already lives"
    - "Test: a policy file with no client_name yields an error naming the missing field, not a mismatch against ''"
  debug_session: ""

- truth: "SUMMARY coverage blocks use verification kinds from the allowed enum"
  status: failed
  reason: "6 coverage entries across 01-03 and 01-06 use `kind: automated`, which is outside the allowed set (unit, integration, e2e, automated_ui, manual_procedural, other). uat.classify-coverage fail-safes them to human checkpoints (validation_failed), inflating the manual surface. All six were verified green mechanically this session (tests 8 and 9). Fix is a one-word retag to `other` in the SUMMARY files."
  severity: minor
  test: 0
  status_note: "OUT OF SCOPE for this gap-closure round (user decision 2026-08-24). Doc-only retag of 6 `kind: automated` values to `other` in 01-03-SUMMARY.md and 01-06-SUMMARY.md; no code change. Route via /gsd-quick."
  root_cause: "uat.classify-coverage validates verification[].kind against the enum (unit, integration, e2e, automated_ui, manual_procedural, other); `automated` is not a member, so entries fail-safe to human checkpoints rather than being dropped. Correct fail-safe behavior; the defect is in the SUMMARY files, not the classifier."
  artifacts:
    - path: ".planning/phases/01-unattended-onboarding-path/01-03-SUMMARY.md"
      issue: "2 coverage entries use kind: automated"
    - path: ".planning/phases/01-unattended-onboarding-path/01-06-SUMMARY.md"
      issue: "4 coverage entries use kind: automated"
  missing:
    - "Retag the 6 entries from `automated` to `other`"
  debug_session: ""
