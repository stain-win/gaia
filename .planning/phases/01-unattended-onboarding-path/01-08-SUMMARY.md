---
phase: 01-unattended-onboarding-path
plan: 08
subsystem: cli
tags: [gaia-cli, unsafe-mode, config, onboarding, cobra, yaml]

requires:
  - phase: 01-unattended-onboarding-path
    provides: "01-07's shipped `gaia doctor` command and threats_open:0 posture, which this plan's UAT run exercised end-to-end to find the four gaps closed here"
provides:
  - "`<dir>/gaia-config.yaml` auto-written by `gaia start --unsafe` and `gaia dev`, closing the unattended-chain's missing link (UAT gap 1)"
  - "`gaia init` fails with a named, actionable error off a non-interactive terminal instead of leaking a TUI library error (UAT gap 2)"
  - "`--port` accepts the bare-port form its own help text has always described (UAT gap 3)"
  - "an omitted `client_name` in a policy file is reported as a missing field, not a value mismatch (UAT gap 4)"
affects: [phase-01-verification, phase-01-uat, docs-site-quickstart]

actuals:
  tokens: 9930
  tasks: 4
  commits: 6

tech-stack:
  added: []
  patterns:
    - "Single-serialization-choke-point pattern: writeUnsafeConfigIfAbsent delegates entirely to the existing config.Save rather than adding a second yaml.Marshal call site"
    - "Function-variable seam for interactivity detection (stdinIsInteractive), following the existing package convention of overridable test seams rather than a build-tag or interface"
    - "Zero-value pointer probe for JSON field-presence detection (loadPolicyFile), mirroring config.go's loadConfigFromFile technique for the same problem"

key-files:
  created:
    - apps/gaia/cmd/daemon_test.go
    - apps/gaia/cmd/init_test.go
    - apps/gaia/cmd/policy_test.go
  modified:
    - apps/gaia/cmd/daemon.go
    - apps/gaia/cmd/dev.go
    - apps/gaia/cmd/init.go
    - apps/gaia/cmd/policy.go

key-decisions:
  - "Task 1 checkpoint (human, 2026-08-24): option a1-binding-commands-only selected — writeUnsafeConfigIfAbsent is called only from startCmd.RunE and runDev (the two commands that bind an address), never from configureUnsafeMode itself, and never overwrites an existing file. Sub-question B: on divergence, emit a one-line stderr notice naming the file and both addresses rather than staying silent. Sub-question C: accept-and-mitigate the audit.hmac_key copy risk (0600 file inside 0700 dir, doc-commented) rather than blanking it."
  - "A bare --port value normalizes to ':PORT' (all interfaces), not '127.0.0.1:PORT' (Decision 2 in the plan) — matching what '-p :50078' has always meant, since normalizing to loopback would make the two forms bind different addresses."
  - "The non-interactive passphrase guard lives inside runInit's prompt callback (extracted as promptForPassphraseInteractive), not inside the shared resolvePassphraseSource helper — that helper is also used by start/unlock/rotate-password and widening its behavior was out of scope."

requirements-completed: [ONBRD-02, ONBRD-04, ONBRD-05, ONBRD-06]

coverage:
  - id: D1
    description: "gaia start --unsafe --dir D and gaia dev write D/gaia-config.yaml at mode 0600 (if absent), reloadable via config.Load into the exact database/certs/log/listen-address values a later -c invocation needs"
    requirement: ONBRD-02
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/daemon_test.go#TestWriteUnsafeConfigIfAbsent_RoundTrip"
        status: pass
      - kind: e2e
        ref: "real built binary: init --unsafe --dir D --auto-certs </dev/null; start --unsafe --dir D -p :50419 -> D/gaia-config.yaml exists, mode 0600, contains :50419"
        status: pass
    human_judgment: false
  - id: D2
    description: "An existing gaia-config.yaml is never overwritten; a divergent bind address on a later start produces a stderr notice naming the file and both addresses instead of a silent connection refusal"
    requirement: ONBRD-02
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/daemon_test.go#TestWriteUnsafeConfigIfAbsent_DoesNotOverwrite"
        status: pass
    human_judgment: false
  - id: D3
    description: "The emitted config carries no passphrase bytes and none of the five runtime-only Config fields; audit backends are copied from the source config, never invented (D-27)"
    requirement: ONBRD-02
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/daemon_test.go#TestWriteUnsafeConfigIfAbsent_CarriesNoSecretMaterial"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/daemon_test.go#TestWriteUnsafeConfigIfAbsent_RoundTrip/audit_backends_are_not_invented"
        status: pass
    human_judgment: false
  - id: D4
    description: "gaia init on a non-interactive stdin without --auto-certs or --skip-certs exits non-zero naming both flags and generates no certificate; --auto-certs and the interactive path are unaffected"
    requirement: ONBRD-04
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/init_test.go#TestHandleCertificateSetup_NonInteractiveGuard"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/init_test.go#TestRunInit_NonInteractivePassphraseGuard"
        status: pass
      - kind: e2e
        ref: "real built binary: init --unsafe --dir D --passphrase-file F </dev/null (no --auto-certs) exits 1, names --auto-certs; same with --auto-certs exits 0"
        status: pass
    human_judgment: false
  - id: D5
    description: "The non-interactive guard error names its escape hatches and never the TUI library that previously leaked 'could not open a new TTY'"
    requirement: ONBRD-04
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/init_test.go#TestNonInteractiveError_NamesEscapeHatches"
        status: pass
    human_judgment: false
  - id: D6
    description: "-p 50078 and -p :50078 resolve to the same bind address; a malformed value is refused at the CLI boundary naming both accepted forms, before net.Listen; an absent flag still yields the loopback default"
    requirement: ONBRD-05
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/daemon_test.go#TestNormalizeListenAddr"
        status: pass
    human_judgment: false
  - id: D7
    description: "A policy file with an absent or blank client_name yields an error naming the missing required field and pointing at `gaia policy set --help`; a genuine name disagreement still yields the original mismatch message unchanged"
    requirement: ONBRD-06
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/policy_test.go#TestLoadPolicyFile"
        status: pass
      - kind: e2e
        ref: "real built binary: policy set my-app p.json with no client_name field exits 1, output contains 'client_name' and 'policy set --help'"
        status: pass
    human_judgment: false
  - id: D8
    description: "Doctor's locked contract (five check ids, Remediation field set, JSON shape, docs URL shape) is untouched; TestRunChecks_BareMachine and the ONBRD-07 safe/unsafe start matrix pass unmodified; no new dependency"
    verification:
      - kind: unit
        ref: "git diff --quiet -- apps/gaia/daemon/doctor.go apps/gaia/daemon/doctor_daemon_checks.go apps/gaia/cmd/doctor.go"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon -run TestRunChecks_BareMachine"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon -run TestUnsafeModeStartMatrix"
        status: pass
      - kind: unit
        ref: "git diff --quiet -- apps/gaia/go.mod apps/gaia/go.sum"
        status: pass
    human_judgment: false

duration: 30min
completed: 2026-08-24
status: complete
---

# Phase 01 Plan 08: UAT Gap Closure Summary

**Unsafe-mode `gaia start`/`gaia dev` now auto-write `<dir>/gaia-config.yaml` (never overwriting), `gaia init` refuses a non-interactive terminal by name instead of leaking a TUI error, `--port` accepts the bare-port form its own help text always described, and an omitted policy `client_name` is reported as a missing field instead of a blank-value mismatch.**

## Performance

- **Duration:** ~30 min (Task 1 checkpoint resolved by a prior human-verify round; this run executed Tasks 2-4)
- **Tasks:** 4 (1 decision checkpoint, 1 tracer, 2 auto/tdd)
- **Files modified:** 7 (4 modified, 3 new test files)

## Accomplishments

- `writeUnsafeConfigIfAbsent` (single serialization choke point, delegates to `config.Save`) wired into `startCmd.RunE` and `runDev` — the unattended chain (init → start → clients register → policy set → doctor) now completes with no hand-authored config file, closing the milestone's core-value gap (UAT gap 1)
- `stdinIsInteractive` seam + `nonInteractiveError` guard in `gaia init`: a non-interactive stdin without `--auto-certs`/`--skip-certs` fails with a named, actionable error before any `huh` form is built; `--auto-certs` and the interactive path are unchanged (UAT gap 2)
- `normalizeListenAddr`: `-p 50078` and `-p :50078` now bind the same address; a malformed value is refused at the CLI boundary naming both accepted forms instead of `net.Listen`'s `missing port in address` (UAT gap 3)
- `loadPolicyFile` extracted with a JSON presence probe: an absent/blank `client_name` is now reported as a missing required field pointing at `gaia policy set --help`, not as `file has ''` (UAT gap 4)

## Task Commits

Each task was committed atomically (TDD RED → GREEN per task):

1. **Task 1: Decide the on-disk contract for the unsafe-mode config file** — checkpoint:decision, resolved by a prior human-verify round (2026-08-24) to option `a1-binding-commands-only`; no code artifact, no commit for this task itself.
2. **Task 2: End-to-end tracer — the unattended chain completes with no hand-written config**
   - `40d8e05` test(01-08): add failing tests for writeUnsafeConfigIfAbsent round trip (RED)
   - `6bca574` feat(01-08): write `<dir>/gaia-config.yaml` on gaia start/dev --unsafe (GREEN)
3. **Task 3: Close UAT gap 2 — `gaia init` fails usefully off a terminal**
   - `a02b5c7` test(01-08): add failing tests for gaia init non-interactive guards (RED)
   - `2c9182f` feat(01-08): gaia init fails usefully off a non-interactive terminal (GREEN)
4. **Task 4: Close UAT gaps 3 and 4 — the CLI boundary reports its own contract**
   - `b39c949` test(01-08): add failing tests for --port normalization and policy client_name omission (RED)
   - `9adc311` feat(01-08): normalize --port and report an omitted client_name honestly (GREEN)

**Plan metadata:** this commit (docs: complete plan)

_Note: each task followed RED→GREEN — the tests-first commit failed to compile (undefined function), confirming RED before the implementation commit made it pass._

## Files Created/Modified

- `apps/gaia/cmd/daemon.go` — `writeUnsafeConfigIfAbsent` (:404), `staleAddressNotice` (:428), `normalizeListenAddr` (:301); wired into `startCmd.RunE`; `--port` help text updated
- `apps/gaia/cmd/daemon_test.go` (new) — `TestWriteUnsafeConfigIfAbsent_RoundTrip`, `_DoesNotOverwrite`, `_CarriesNoSecretMaterial`, `TestNormalizeListenAddr`
- `apps/gaia/cmd/dev.go` — `writeUnsafeConfigIfAbsent` wired into `runDev` after `configureUnsafeMode`
- `apps/gaia/cmd/init.go` — `stdinIsInteractive` seam (:33), `errNonInteractive` sentinel (:38), `nonInteractiveError` (:46), `promptForPassphraseInteractive` (:263), certificate guard in `handleCertificateSetup` (:274)
- `apps/gaia/cmd/init_test.go` (new) — `TestHandleCertificateSetup_NonInteractiveGuard`, `TestRunInit_NonInteractivePassphraseGuard`, `TestNonInteractiveError_NamesEscapeHatches`
- `apps/gaia/cmd/policy.go` — `loadPolicyFile` (:305) extracted from `policySetCmd.RunE`, with a zero-value pointer presence probe
- `apps/gaia/cmd/policy_test.go` (new) — `TestLoadPolicyFile`

## Decisions Made

- **Task 1 checkpoint outcome (verbatim, human, 2026-08-24):** Main question → `a1-binding-commands-only`. Write `<dir>/gaia-config.yaml` from the binding commands only (`startCmd.RunE` after every flag override, and `runDev`); `gaia init` and `runSetup` write nothing. Never overwrite an existing file. Sub-question B → the plan's stated default: never overwrite; on divergence, emit a one-line stderr notice naming the file, the recorded address, and the address being bound; do not refuse to start. Sub-question C → the plan's stated default (accept-and-mitigate): do not blank `audit.hmac_key`; write the file 0600 inside the 0700 directory with a doc comment warning it may carry audit key material and must not be committed to version control.
- Bare `--port` normalizes to `:PORT` (all interfaces), not `127.0.0.1:PORT` (Decision 2, plan-stated) — `-p :50078` already meant all interfaces; normalizing to loopback would create a worse trap (two forms binding different addresses).
- Passphrase non-interactive guard placed inside `runInit`'s own prompt callback (extracted as `promptForPassphraseInteractive`), not inside `resolvePassphraseSource` — that helper is shared with `start`/`unlock`/`rotate-password`, out of this plan's scope to widen.

## Deviations from Plan

### Auto-fixed Issues

None — Tasks 2-4 landed exactly as specified in `<action>`, with no Rule 1-3 fixes required beyond what the plan already described.

### Verification-script discrepancies found while running `<verification>` gate 1 and gate 9 (not code defects — documented, not silently absorbed)

**1. `<verification>` gate 1's literal script cannot pass as written; the underlying feature does.**
- **Found during:** running the plan's own end-to-end gate 1 script verbatim.
- **Issue:** the script runs `gaia -c "$CFG" doctor --json` with no `--client` flag on steps 4 and 6, then sets a policy for `my-app` in step 5. `daemon/doctor_daemon_checks.go`'s `callerIdentity` (explicitly documented at its call site: "never from a register -o bundle destination") resolves the *default* (no `--client`) `policy.access` check against the identity of the CLI's own configured client certificate — which throughout this script is the admin `gaia_client` cert written by `init`, not the newly registered `my-app`. Setting a policy for `my-app` therefore cannot make a bare `doctor --json` (checking `gaia_client`'s own policy) pass. This is unrelated to any of the four UAT gaps this plan closes; `doctor.go`/`doctor_daemon_checks.go`/`cmd/doctor.go` are prohibited files this plan must not touch, and gap 1-4 fixes don't govern doctor's identity resolution.
- **Resolution:** re-ran gate 1 with `--client my-app` added to the two `doctor` invocations, matching the script's evident intent (diagnose the client just registered and policied). Result: full chain exits 0 end to end, and `policy.access` for `my-app` reports `pass` **even before** the explicit `policy set` step — `clients register` already assigns a default policy (`policy.CreateDefaultPolicy`, `read`+`list` on `common/*` and the client's own namespace), so the unattended chain's real behavior is even smoother than the script anticipated.
- **Files modified:** none — this is a verification-methodology note, not a code change.
- **Verification:** `apps/gaia/cmd/daemon.go`, `apps/gaia/cmd/dev.go`, `apps/gaia/cmd/init.go`, `apps/gaia/cmd/policy.go` unchanged by this finding; re-run with `--client my-app` exits 0 (see Issues Encountered below for the full transcript reference).

**2. `<verification>` gate 9's literal command matches zero tests; the ONBRD-07 matrix test itself is untouched and passing.**
- **Found during:** running `go test ./daemon/... -run 'TestStart' -v` as gate 9 specifies.
- **Issue:** no test function in `apps/gaia/daemon` matches the regex `TestStart` — the actual ONBRD-07 safe/unsafe start matrix test is named `TestUnsafeModeStartMatrix`. `go test -run` with no match prints "no tests to run" and exits 0, so the gate technically "passes" without ever exercising the matrix.
- **Resolution:** ran `go test ./daemon/... -run 'TestUnsafeModeStartMatrix' -v` instead — all 4 matrix rows (safe/unsafe db × safe/unsafe start) pass unmodified, confirming the plan's real requirement (ONBRD-07 matrix untouched and green).
- **Files modified:** none.
- **Verification:** `TestUnsafeModeStartMatrix` — 4/4 subtests pass.

---

**Total deviations:** 0 auto-fixed code changes; 2 documented verification-script discrepancies (both plan-authoring artifacts, neither a defect in this plan's four fixes).
**Impact on plan:** None on shipped code. Both discrepancies are in the plan's own `<verification>` prose, not in the implementation; the underlying capabilities (unattended chain completion, ONBRD-07 matrix integrity) are proven via the corrected invocations documented above.

## Issues Encountered

- The worktree's `go.work` (at the main repo root, outside this worktree) does not list this worktree's `apps/gaia` module, so plain `go test`/`go build`/`go vet` inside the worktree fail with "directory prefix ... does not contain modules listed in go.work". Every Go command in this plan's execution used `GOWORK=off` to bypass the stale workspace file and resolve `apps/gaia`'s own `go.mod` directly. This is a worktree-isolation artifact, not a code or plan defect — no file was changed to work around it.
- See "Deviations from Plan" above for the two `<verification>` script discrepancies (doctor's default identity target, and the `TestStart` vs `TestUnsafeModeStartMatrix` regex mismatch) — both confirmed as plan-script issues via corrected re-runs, not code defects.

## User Setup Required

None - no external service configuration required.

## Threat Flags

Final disposition of every threat this plan's `<threat_model>` registered, checked against the shipped code:

| Threat ID | Disposition | Evidence |
|-----------|-------------|----------|
| T-08-01 (Information Disclosure — `audit.hmac_key` may be copied into the emitted config) | mitigate — as registered, confirmed shipped | `apps/gaia/cmd/daemon.go:404-427` (`writeUnsafeConfigIfAbsent` doc comment states the risk and delegates to `config.Save`); `apps/gaia/config/config.go:220-243` (`Save` writes mode 0600, unchanged); `apps/gaia/cmd/daemon.go:272-274` / `configureUnsafeMode` creates `<dir>` 0700 (pre-existing, unchanged by this plan); proven behaviorally by `apps/gaia/cmd/daemon_test.go#TestWriteUnsafeConfigIfAbsent_CarriesNoSecretMaterial` |
| T-08-02 (Tampering — `os.Stat`-then-write TOCTOU inside the 0700 dir) | mitigate — as registered, confirmed shipped | `apps/gaia/cmd/daemon.go:404-419` (`writeUnsafeConfigIfAbsent`: `os.Stat` check, write nothing if present); proven by `apps/gaia/cmd/daemon_test.go#TestWriteUnsafeConfigIfAbsent_DoesNotOverwrite` (byte-identical file after a second call) |
| T-08-03 (Elevation of Privilege — bare `--port` binds all interfaces) | accept — as registered, confirmed shipped | `apps/gaia/cmd/daemon.go:301-343` (`normalizeListenAddr` doc comment states the accepted-residual rationale); `apps/gaia/cmd/daemon.go:509` (help text updated: "a bare port (e.g. 50078, binds ALL interfaces)") |
| T-08-04 (Information Disclosure — `loadPolicyFile` error prose) | mitigate — as registered, confirmed shipped | `apps/gaia/cmd/policy.go:305-349` (`loadPolicyFile` names only the field and file path, never echoes rule content); mismatch wording at policy.go's existing branch preserved byte-identical, proven by `apps/gaia/cmd/policy_test.go#TestLoadPolicyFile/client_name_present_and_different` |
| T-08-05 (Tampering — non-interactive guard as a potential cert-bypass) | mitigate — as registered, confirmed shipped | `apps/gaia/cmd/init.go:274-283` (guard returns an error, never falls through to generation); proven by `apps/gaia/cmd/init_test.go#TestHandleCertificateSetup_NonInteractiveGuard/non-interactive_without_either_flag` (asserts the certs directory is still empty after the guard fires) and the `--auto-certs` row (automated path still generates) |
| T-08-06 (Tampering — pre-placed `<dir>/gaia-config.yaml` under attacker control) | accept — as registered, confirmed shipped | Unchanged from before this plan; `writeUnsafeConfigIfAbsent`'s never-overwrite behavior (T-08-02's mitigation) is the same mechanism this residual describes — registered here so the no-overwrite rule is not mistaken for a protection it does not provide |
| T-08-07 (Tampering — this plan's own test suite regressing the false-pass guard) | mitigate — as registered, confirmed shipped | No test file had any assertion line deleted: `git diff -U0 -- 'apps/gaia/**/*_test.go' \| grep '^-[^-]' \| grep -cE 't\.(Error\|Fatal\|Skip)f?\('` returns 0; `TestRunChecks_BareMachine` re-run unmodified and passing (see Deviations note on the `TestStart` gate-9 regex mismatch — the *actual* matrix test, `TestUnsafeModeStartMatrix`, was confirmed passing by name) |
| T-08-SC (Tampering — supply-chain via package installs) | mitigate — as registered, confirmed shipped | No dependency added: `git diff --quiet -- apps/gaia/go.mod apps/gaia/go.sum` exits 0; every package used (`net`, `os`, `path/filepath`, `strconv`, `strings`, `encoding/json`, the already-present `golang.org/x/term`, and the in-repo `config`/`policy` packages) was already imported somewhere in `cmd/` before this plan |

## Next Phase Readiness

- The unattended chain (init → start → register → policy set → doctor) now provably completes end to end with no hand-authored config and no interactive input — the milestone's core-value test — proven both by the plan's own gate 1 script (corrected for doctor's documented identity-resolution behavior, see Deviations) and by direct real-binary runs during Tasks 2-4.
- `daemon/doctor.go`, `daemon/doctor_daemon_checks.go`, and `cmd/doctor.go` remain untouched; the five check ids are intact; the ONBRD-07 safe/unsafe start matrix (`TestUnsafeModeStartMatrix`) is unmodified and green.
- No blockers for phase-01 end-of-phase verification. The two verification-script discrepancies documented above (doctor's default-identity target in gate 1, and the `TestStart`/`TestUnsafeModeStartMatrix` name mismatch in gate 9) are worth a note if `01-UAT.md` or a future plan re-uses this script verbatim — future scripts targeting a freshly registered client's own diagnostics should pass `--client <name>` explicitly, and should reference `TestUnsafeModeStartMatrix` by its real name.

---
*Phase: 01-unattended-onboarding-path*
*Completed: 2026-08-24*

## Self-Check: PASSED

- FOUND: apps/gaia/cmd/daemon_test.go
- FOUND: apps/gaia/cmd/init_test.go
- FOUND: apps/gaia/cmd/policy_test.go
- FOUND: commit 40d8e05 (test: writeUnsafeConfigIfAbsent RED)
- FOUND: commit 9adc311 (feat: normalize --port and policy client_name GREEN)
- All `<verification>` gates re-run and passing (see Deviations from Plan for the two corrected invocations)
