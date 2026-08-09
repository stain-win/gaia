---
phase: 01-unattended-onboarding-path
plan: 04
subsystem: cli
tags: [doctor, diagnostics, cli, x509, json, cobra]

# Dependency graph
requires:
  - phase: 01-unattended-onboarding-path
    provides: "01-02's cmd.emitJSON shared JSON writer, reused verbatim by doctor --json"
provides:
  - "daemon.Checker/CheckResult/Remediation/CheckStatus/DoctorOptions/RunChecks — the doctor check contract and registry"
  - "certs.InspectCertificate/CertificateInfo — shared certificate presence/parse/expiry/mode inspection"
  - "gaia doctor / gaia doctor --json with the cert.valid and cert.permissions local checks"
  - "The locked check-id set, JSON field names, and remediation.docs_url shape this SUMMARY records below"
affects: ["01-05-doctor-daemon-checks", "phase-2-agent-03-docs-url-scheme", "phase-5-docs-05-troubleshooting-table"]

# Actuals (#2632)
actuals:
  tokens: 10190
  tasks: 3
  commits: 2

tech-stack:
  added: []
  patterns:
    - "Checker interface (ID()/Run()) + fixed-order slice registry, mirroring audit.Backend's small '-er' surface — closed as a contract, no exported registration function"
    - "Injectable-goos pattern (checkCertPermissions(path, goos string)) so a platform-specific branch (Windows skip) is unit-testable without depending on the OS the test actually runs on"
    - "renderDoctor(w io.Writer, results, asJSON) / doctorExitCode(results) factored out of RunE so CLI rendering and exit-code logic are unit-testable with a bytes.Buffer, no process spawn needed"

key-files:
  created:
    - apps/gaia/certs/inspect.go
    - apps/gaia/certs/inspect_test.go
    - apps/gaia/daemon/doctor.go
    - apps/gaia/daemon/doctor_test.go
    - apps/gaia/cmd/doctor.go
    - apps/gaia/cmd/doctor_test.go
  modified:
    - apps/gaia/cmd/setup.go

key-decisions:
  - "Task 1 checkpoint (option-a + option-d), resolved by the user before this execution began — see 'Task 1 Checkpoint Decision (verbatim)' below"
  - "docsURLHost lives as a package-level var in apps/gaia/daemon/doctor.go (not apps/gaia/cmd/), overridable via the same ldflags -X pattern as cmd.version/gitCommit/buildDate, but the Makefile's LDFLAGS was NOT touched — out of this plan's files_modified scope. Phase 2 (AGENT-03) or a follow-up must add the -X line once the real docs host exists; until then the default 'https://docs.gaia.dev' ships in every build"
  - "certPermissionsChecker reuses certs.InspectCertificate on the private KEY file purely for its Exists/Mode fields, tolerating the expected parse failure (a key is not an X.509 certificate) — avoided introducing a second, narrower file-inspection helper for a single field read"

requirements-completed: [ONBRD-03, ONBRD-04]

coverage:
  - id: D1
    description: "Every registered check runs and reports exactly one of pass/fail/skipped; skipped carries its reason"
    requirement: "ONBRD-03"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_BareMachine"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestCheckResults_AlwaysHaveIDAndRemediation"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_CertPermissionsSkippedOnWindows"
        status: pass
    human_judgment: false
  - id: D2
    description: "Each check carries an immutable id, a status, a human message, and a remediation object with a copy-exact command plus a docs URL"
    requirement: "ONBRD-04"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/doctor_test.go#TestRenderDoctor_JSONOnlyOnStdout"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_CertValidFailsWithAbsolutePathAndRemediation"
        status: pass
      - kind: manual_procedural
        ref: "gaia doctor --json on a bare directory piped to a file and read back: valid JSON, {results:[{id,status,message,remediation:{command,docs_url}}]}, nothing else on stdout"
        status: pass
    human_judgment: false
  - id: D3
    description: "Exit code is 0 when every check passed and 1 when any check failed; skipped alone never fails the run"
    requirement: "ONBRD-03"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/doctor_test.go#TestDoctorExitCode (6 subtests: all-pass, any-fail, skipped-alone, pass+skipped, skipped+fail, empty)"
        status: pass
    human_judgment: false
  - id: D4
    description: "gaia doctor works before gaia init — no database, no config file, no certificates — and still emits every check id with an honest verdict and a remediation"
    requirement: "ONBRD-03"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_BareMachine"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_NilConfigDoesNotPanic"
        status: pass
      - kind: manual_procedural
        ref: "compiled binary run with GAIA_DB_FILE/GAIA_CERTS_DIR pointed at an empty directory: both check ids printed, both fail, exit 1, no stack trace"
        status: pass
    human_judgment: false
  - id: D5
    description: "gaia doctor --json emits checks in a fixed, documented order that does not vary between runs on identical input, and the human and JSON views agree on that order"
    requirement: "ONBRD-04"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_OrderIsStable"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/doctor_test.go#TestRenderDoctor_SameOrder"
        status: pass
    human_judgment: false
  - id: D6
    description: "Certificate expiry and permission logic is called from one shared helper — cmd/setup.go's security audit and doctor's certificate checks use the same code, not a reimplementation"
    requirement: "ONBRD-03"
    verification:
      - kind: unit
        ref: "apps/gaia/certs/inspect_test.go#TestInspectCertificate (6 subtests)"
        status: pass
      - kind: other
        ref: "grep -c InspectCertificate apps/gaia/cmd/setup.go => 3; grep -c x509.ParseCertificate apps/gaia/cmd/setup.go => 0"
        status: pass
    human_judgment: false
  - id: D7
    description: "Checks register against a small internal interface (Checker) so each is independently unit-testable; the registry is a closed, code-extensible slice with no exported registration function — full ONBRD-03 five-check closure completes in plan 05"
    requirement: "ONBRD-03"
    verification: []
    human_judgment: true
    rationale: "This plan ships 2 of the 5 contracted check ids (cert.valid, cert.permissions); daemon.reachable, database.unlocked, and policy.access require a live daemon connection and are plan 05's scope per the plan's own objective text. The Checker interface and registry mechanism are fully built and tested here, but the 'shipped set is exactly the five' truth cannot be independently verified until plan 05 lands — flagging for a human/future-phase check that the combined registry after plan 05 is exactly five, in the order recorded below."
  - id: P1
    description: "MUST NOT report pass for any check that could not actually run"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_BareMachine (asserts no pass results)"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_CertPermissionsSkippedOnWindows (asserts status != pass)"
        status: pass
    human_judgment: false
  - id: P2
    description: "MUST NOT claim a certificate is correctly permissioned on a platform where the OS did not enforce the requested mode"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestRunChecks_CertPermissionsSkippedOnWindows"
        status: pass
    human_judgment: false

# Metrics
duration: ~50min
completed: 2026-08-09
status: complete
---

# Phase 1 Plan 04: `gaia doctor` — Self-Diagnosis Summary

**`gaia doctor` / `gaia doctor --json` runs a fixed-order registry of local certificate checks (`cert.valid`, `cert.permissions`) with an immutable id/status/message/remediation JSON contract, sharing certificate-inspection logic with `cmd/setup.go`'s security audit via the new `certs.InspectCertificate` helper.**

## Task 1 Checkpoint Decision (verbatim)

This plan's Task 1 was a `checkpoint:decision` (gate: blocking). A previous execution attempt reached the checkpoint and stopped without writing code. The user's answer, recorded here verbatim before Task 2 began, per this plan's `<output>` requirement:

**Selection: option-a (check ids) + option-d (docs_url).**

**(a) The shipped check-id set is exactly these five, in this order:**
1. `daemon.reachable`
2. `database.unlocked`
3. `cert.valid`
4. `cert.permissions`
5. `policy.access`

`cert.valid` covers presence + parse + validity-window as a single check. "Missing" versus "expired" versus "unparseable" are distinguished by the human `message` and by distinct `remediation.command` values — NOT by separate ids. No sixth id was added. This satisfies D-24's "exactly five" while keeping the dotted namespace open for a future `cert.expiry` if one is ever needed.

**(b) `remediation.docs_url` emits an ABSOLUTE url now, with the path shape locked as:**

```
https://<docs-host>/troubleshooting/<check-id>
```

The PATH SHAPE (`/troubleshooting/<check-id>`) is locked per D-21 and implemented exactly as `docsURL()` in `apps/gaia/daemon/doctor.go`. The HOST is **not yet decided** — there is no docs site yet (Phase 2 work; PROJECT.md only records "self-hosted, Next.js/Nextra"). Per the decision:

- The host lives in a **single build-time constant** (`docsURLHost`, a package-level `var` in `apps/gaia/daemon/doctor.go`), overridable at build time via ldflags exactly like `cmd.version`/`cmd.gitCommit`/`cmd.buildDate` (see the Makefile's `-X` flags for the established pattern — e.g. `-X 'github.com/stain-win/gaia/apps/gaia/daemon.docsURLHost=https://docs.example.com'`).
- It carries a sensible documented default so the field is never empty: **`https://docs.gaia.dev`**.
- A comment at the constant explains Phase 2 (AGENT-03) owns the final host value and that only the host — never the path shape — may change.

**Flagged for Phase 2 (AGENT-03) pickup:** this plan did **not** modify the `Makefile`'s `LDFLAGS` (out of `files_modified` scope) — the `-X` override line for `daemon.docsURLHost` still needs to be added once the real docs host is decided. Until then every build ships the `https://docs.gaia.dev` default.

**JSON field names locked by this plan** (D-21 shape, implemented verbatim in `apps/gaia/daemon/doctor.go`'s `CheckResult`/`Remediation` structs):

- `id`, `status`, `message`, `remediation.command`, `remediation.docs_url`
- Top-level `gaia doctor --json` wrapper (chosen by this plan, not separately locked by the checkpoint): `{"results": [...]}`

## Performance

- **Duration:** ~50 min
- **Completed:** 2026-08-09
- **Tasks:** 3 (1 checkpoint + 2 code tasks)
- **Files modified:** 7 (6 created, 1 modified)

## Accomplishments

- `certs.InspectCertificate(path) (CertificateInfo, error)` — shared presence/parse/validity-window/file-mode inspection, lifted verbatim from `cmd/setup.go`'s `checkCertExpiry` closure, now the only place in the tree that calls `x509.ParseCertificate` for expiry checking
- `cmd/setup.go`'s `runSecurityAudit` rewritten to call `certs.InspectCertificate` for its CA/server/client certificate checks, with **zero change to its user-facing output** — verified by matching the original branch structure (exists/expired/expiring-soon/valid) field-for-field
- `daemon.Checker`/`CheckResult`/`Remediation`/`CheckStatus`/`DoctorOptions`/`RunChecks` — the doctor check contract, mirroring `audit.Backend`'s small "-er" interface convention; the registry is a fixed-order slice (never a map) with no exported registration function, closed as a contract per D-24
- Two local checks — `cert.valid` and `cert.permissions` — run with no daemon, no database, and no config file at all; every message names the absolute path inspected; every non-passing result carries a copy-exact `Remediation`; the Windows permissions path reports `skipped` with a platform reason and never `pass` (golang/go#70524, D-10 precedent)
- `gaia doctor` / `gaia doctor --json` — self-registering via its own `init()` (no `root.go` changes), `--json` and `--client` flags, human table via `text/tabwriter` printing every check id, exit code computed from aggregated results (`os.Exit`, not a returned `error`, since a failing check is a diagnostic verdict not a command failure)
- Manually verified end-to-end against a compiled binary on a directory with no database, no config, and no certificates: both check ids print with `fail`, exit code 1, no stack trace, `--json` output is valid JSON with nothing else on stdout

## Task Commits

Each code task was committed atomically (Task 1 was the checkpoint itself — no commit):

1. **Task 1: Lock the doctor check-id set, the JSON shape, and the docs URL base** — checkpoint, no commit (user decision recorded above)
2. **Task 2: Check interface, registry, and the local certificate checks** — `24c892f` (feat)
3. **Task 3: gaia doctor command with --json and pass/fail exit codes** — `13af424` (feat)

## Files Created/Modified

- `apps/gaia/certs/inspect.go` - `CertificateInfo` struct + `InspectCertificate` — shared certificate presence/parse/expiry/mode inspection
- `apps/gaia/certs/inspect_test.go` - `TestInspectCertificate` (6 subtests: missing path, non-PEM, valid, expiring-soon, expired, mode/platform-enforcement)
- `apps/gaia/daemon/doctor.go` - `Checker`, `CheckResult`, `Remediation`, `CheckStatus` (+3 constants), `DoctorOptions`, `RunChecks`, the fixed check registry, `certValidChecker`/`certPermissionsChecker`, `docsURLHost`/`docsURL`
- `apps/gaia/daemon/doctor_test.go` - `TestRunChecks_OrderIsStable`, `TestRunChecks_BareMachine`, `TestRunChecks_NilConfigDoesNotPanic`, `TestCheckResults_AlwaysHaveIDAndRemediation`, `TestRunChecks_CertValidFailsWithAbsolutePathAndRemediation`, `TestRunChecks_CertPermissionsFailsOnLooseMode`, `TestRunChecks_CertPermissionsSkippedOnWindows`
- `apps/gaia/cmd/setup.go` - `runSecurityAudit` rewritten to call `certs.InspectCertificate` instead of its local `checkCertExpiry` closure; local closure and its `crypto/x509`/`encoding/pem` imports removed
- `apps/gaia/cmd/doctor.go` - `doctorCmd`, `renderDoctor`, `statusMarker`, `doctorExitCode`, `doctorOutput` (the `--json` top-level shape), self-registering `init()`
- `apps/gaia/cmd/doctor_test.go` - `TestDoctorExitCode` (6 subtests), `TestRenderDoctor_JSONOnlyOnStdout`, `TestRenderDoctor_SameOrder`, `TestDoctorCmd_HasJSONAndClientFlags`

## Decisions Made

- **Task 1 checkpoint resolution:** see the dedicated section above — option-a (five ids, `cert.valid` folds presence+validity) + option-d (absolute `docs_url` now, host in a single overridable constant).
- **`docsURLHost` placement:** put in `apps/gaia/daemon/doctor.go` (where the checks live) rather than `apps/gaia/cmd/`, since the checks — not the CLI layer — build the `Remediation.DocsURL` value. The ldflags *pattern* is identical to `cmd/version.go`'s; only the package path differs.
- **Makefile untouched:** the `-X` override for `daemon.docsURLHost` was deliberately not added to `LDFLAGS` — `Makefile` is outside this plan's `files_modified`, and the real docs host does not exist yet (Phase 2 work). Flagged above for Phase 2 pickup.
- **`certPermissionsChecker` reuses `InspectCertificate` on a private key file:** a key file is not an X.509 certificate, so `InspectCertificate` returns `Parsed=false` and a non-nil parse error when called on it — expected and explicitly documented in both `InspectCertificate`'s doc comment and `checkCertPermissions`'s comment. Only `Exists`/`Mode` are consumed for the permissions check; the parse error is discarded. This avoided adding a second, narrower "just stat a file" helper to `certs/` for a single field read.
- **`checkCertPermissions(keyPath, goos string)`** takes the OS as an explicit parameter (rather than reading `runtime.GOOS` inline) specifically so `TestRunChecks_CertPermissionsSkippedOnWindows` can exercise the Windows-skip path deterministically on whatever platform CI/the executor actually runs on.
- **Top-level `--json` wrapper key `results`:** not explicitly locked by the Task 1 checkpoint (which locked only the per-check field names), so this plan picked `{"results": [...]}` as the top-level shape — a single object carrying the array and nothing else, satisfying "the output pipes cleanly into `jq .`". Recorded here so plan 05 and Phase 5's DOCS-05 do not need to re-derive it from the diff.

## Deviations from Plan

None requiring the deviation-rule process. The plan's `<action>` text for Task 2 specified the shape precisely enough (types, field names, constants) that implementation followed it directly; the `docsURLHost` placement and Makefile-scope decisions above are direct resolutions of details the plan explicitly left to Task 1's checkpoint and to "Claude's Discretion" in `01-CONTEXT.md`, not deviations from a stated instruction.

## Issues Encountered

- **Worktree `GOWORK` isolation** (same as plans 01 and 02): `go env GOWORK` resolves to the main checkout's `go.work`, not this worktree's own `go.mod`. Every `go build`/`go test`/`go vet`/`make test` invocation in this session used `GOWORK=off`. Pre-existing environment quirk, not a code change.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- **Plan 05** (daemon-connected checks) can register `daemon.reachable`, `database.unlocked`, and `policy.access` against the same `checks` slice in `apps/gaia/daemon/doctor.go`, in the order recorded in this SUMMARY, to complete the closed five-check ONBRD-03 set.
- **Phase 2 (AGENT-03)** must add a Makefile `-X` line for `github.com/stain-win/gaia/apps/gaia/daemon.docsURLHost` once the real docs host exists, and may change only the host — the `/troubleshooting/<check-id>` path shape is locked.
- **Phase 5 (DOCS-05)** can generate its troubleshooting table directly from the `checks` registry ids and this SUMMARY's locked JSON field names.
- No blockers for downstream plans in this phase.

---
*Phase: 01-unattended-onboarding-path*
*Completed: 2026-08-09*

## Self-Check: PASSED

All 7 claimed files verified present on disk. All 2 code-task commits (`24c892f`, `13af424`) verified present in `git log`.
