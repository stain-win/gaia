---
phase: 03-hero-deployment-core-value-proof
plan: 46
subsystem: cli-certificates
tags: [go, certs, mtls, error-hints, tui, init]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-38 certs generate / create-ca refusal over an existing CA (CA_EXISTS); 03-37 hint argument validation (hints_test.go); 03-25 certsOnDisk states"
provides:
  - "State-appropriate certificate hints in cmd/errors.go (wrapError, ErrCertificateNotFound)"
  - "Per-state missing-certificate message in grpcclient.NewAdminConnection"
  - "certs.InspectCAFiles: one shared check of which CA files a directory holds"
  - "gaia init and the TUI access form never replace an existing CA silently"
affects: [phase-03 gap round 2, docs reference (no CLI help text changed)]

actuals:
  tokens: 10200
  tasks: 3
  commits: 3

plan_head_before: 9bbb5899371b35a1d5bcd2043ace539016f6b514
plan_head_after: 7ef97de3b4697bfa096eb793af73a2816c12aaed

tech-stack:
  added: []
  patterns:
    - "Hints are chosen by the state found on disk; every hinted command is resolved by a test through the 03-37 scanner (scanGaiaInvocations, resolveGaiaCommand, validateGaiaArgs)"
    - "A CA is never written without first asking certs.InspectCAFiles; a stat error other than not-exist blocks"

key-files:
  created:
    - apps/gaia/cmd/errors_test.go
    - apps/gaia/internal/grpcclient/client_test.go
    - apps/gaia/certs/existing.go
    - apps/gaia/certs/existing_test.go
    - apps/gaia/tui/update_access_test.go
  modified:
    - apps/gaia/cmd/errors.go
    - apps/gaia/internal/grpcclient/client.go
    - apps/gaia/certs/certs.go
    - apps/gaia/cmd/certs.go
    - apps/gaia/cmd/init.go
    - apps/gaia/cmd/init_test.go
    - apps/gaia/tui/update_access.go

key-decisions:
  - "Hints name create-server / create-client --admin (reissue from the existing CA) and offer gaia setup only as first-setup advice; no hint in errors.go names certs generate"
  - "NewAdminConnection distinguishes four states by which of ca.crt / ca.key exist; a path that cannot be inspected counts as present, so a replace-the-CA remedy is only offered when the CA files are known to be absent"
  - "The shared CA check lives in the certs package (InspectCAFiles); 03-38's messages and tests are untouched, cmd/certs.go only delegates the file inspection"
  - "gaia init: the refusal covers a CA with no server certificate (CAOnly / CAIncomplete) as well as an uninspectable directory, except when the operator answered no to 'Use existing certificates?' (the one explicit decision to replace)"

requirements-completed: [INTEG-01]

duration: 7min
completed: 2026-12-19
status: complete
---

# Phase 03 Plan 46: Certificate hints that suit the state, and no silent CA replacement Summary

**Every certificate hint now names a command that exists and works in the state that produced it, and the two in-process callers of certs.GenerateCA (gaia init, the TUI access form) refuse to replace an existing CA.**

## Performance

- **Duration:** about 7 min of wall clock
- **Started:** 2026-12-19T14:25:13Z
- **Completed:** 2026-12-19T14:32:10Z (task commits; SUMMARY follows)
- **Tasks:** 3 (2 planned, 1 orchestrator scope addition)
- **Files modified:** 12 (5 created, 7 modified)

## Accomplishments

- errors.go: an expired certificate is reissued from the existing CA (`gaia certs create-server <hostname>`, `gaia certs create-client <client-name> --admin`); an x509 error that is not an expiry (unknown authority, verify failure) keeps the CERT_INVALID label; the missing-certificate hints issue from the existing CA and offer `gaia setup` only as first setup; ErrCertificateNotFound picks its hint by certificate type (server, client, CA/other) and states that a new CA invalidates every certificate issued from the old one. `grep -v '^\s*//' cmd/errors.go | grep -c 'gaia certs generate'` is 0.
- NewAdminConnection names the one fix for the files actually present: nothing present -> `gaia setup` / `gaia certs generate`; CA present, admin files missing -> `gaia certs create-client gaia_client --admin` (name derived from gaia_client_cert_file / gaia_client_key_file, else `<client-name>` plus the two config keys); ca.key without ca.crt -> restore ca.crt from a backup, `gaia certs generate --force` only as the stated last resort; ca.crt without ca.key -> copy the admin certificate and key from the host that holds ca.key. File paths only, no key material.
- Scope addition (below): init and the TUI no longer replace an existing CA silently.

## Task Commits

1. **Task 1: State-appropriate certificate hints in errors.go** - `70365af` (fix)
2. **Task 2: NewAdminConnection names the remedy for the files actually present** - `727cf16` (fix)
3. **Scope addition: in-process CA writers never replace an existing CA silently** - `7ef97de` (fix)

## RED results

- Task 1 (before the change): `TestWrapErrorExpiredCertHints`, `TestWrapErrorUnknownAuthorityIsNotExpired`, `TestWrapErrorCertNotFoundHints`, `TestErrCertificateNotFoundHintsByType` (and its four subtests) FAILED; `TestCertHintCommandsResolve` and `TestHintsResolve` passed (the old hints resolved, they just were the wrong advice).
- Task 2 (before the change): `TestAdminConnectionCAPresentSuggestsCreateClient`, `TestAdminConnectionCustomClientFileNames`, `TestAdminConnectionCAKeyWithoutCertSuggestsRestore` and the extra `TestAdminConnectionCACertWithoutKeySuggestsCopy` FAILED; `TestAdminConnectionNothingPresentSuggestsFirstSetup` passed (old text already named both commands). `TestAdminConnectionHintsResolve` passed before and after: it guards against a hinted command that does not exist, which neither the old nor the new text has.
- Scope addition: `TestHandleCertificateSetup_UninspectableCertsDirIsAFailure` and the three `TestHandleCertificateSetup_AutoCertsNeverReplacesExistingCA` cases FAILED before the init change. For the TUI the guard was written before its test; I confirmed RED afterwards by disabling the guard (`TestGenerateCertsRefusesExistingCA` and `TestGenerateCertsRefusesUninspectableDirectory` failed, i.e. the CA was replaced) and restoring it.

## Which hint sites are live paths

- `grpcclient.NewAdminConnection`: LIVE. The TUI (tui/grpc_client.go), the daemon doctor (daemon/doctor_daemon_checks.go) and cmd's NewConnection reach it.
- `wrapError` (cmd/errors.go): reachable API only. It runs from FormatError for a non-*GaiaError, and PrintError is called today only with ErrDaemonOffline / ErrDaemonLocked.
- `ErrCertificateNotFound`: reachable API only; it has no caller today.

## Scope addition by the orchestrator (not a user instruction)

The orchestrator announced to the user, who had not objected, that two in-process callers of certs.GenerateCA would be added to this plan. Done as follows:

1. **apps/gaia/cmd/init.go, handleCertificateSetup.** The certsExist block read any stat error as "absent", so `init --auto-certs` on an uninspectable certs directory would have generated. It now takes its state from `certsOnDisk` (the same function whose `Unreadable` state 03-25 added) and returns `cannot tell whether certificates already exist in <dir>: inspect <path>: <err>. Nothing was written. ...` wrapping the stat error. Test: `TestHandleCertificateSetup_UninspectableCertsDirIsAFailure` (chmod 000 directory; skipped on Windows and as root).
   **Beyond the literal ask, same guard:** a CA already on disk with no server certificate (`certsStateCAOnly`, `certsStateCAIncomplete`) previously also fell through to `GenerateCA` and replaced the CA silently under `--auto-certs`. It is now refused with the existing `certsDeclineHint` remedy for that state (`gaia certs create-server localhost`, or restore the missing CA file) and "Nothing was written". The one exception is the interactive operator who answered no to "Use existing certificates?", which counts as the explicit decision to replace. Test: `TestHandleCertificateSetup_AutoCertsNeverReplacesExistingCA` (three states, file bytes unchanged, nothing generated beside the CA). No new confirmation flow.
2. **apps/gaia/tui/update_access.go.** The generation moved into `(*model).generateCerts` (called from the same place in `updateCreateCerts`; it was already synchronous there, no new blocking) and, before writing anything, calls `existingCAMessage`, which refuses when ca.crt or ca.key exists in the chosen directory or the directory cannot be inspected. The message goes through the existing `setError` status line and names the directory and the remedy (choose another directory, `gaia certs create-server <hostname>`, or `gaia certs generate --force` from the command line). Tests: `TestGenerateCertsRefusesExistingCA` (3 states), `TestGenerateCertsRefusesUninspectableDirectory`, `TestGenerateCertsFreshDirectoryStillGenerates`. The TUI form is not the only way to regenerate a CA (the CLI has `--force`), so no stop-and-report condition applied.
3. **Shared helper.** `certs.InspectCAFiles(cfg) CAFiles` (certs/existing.go) is the one check; the TUI uses it, and cmd/certs.go's `inspectExistingCA` now delegates the file inspection to it. 03-38's messages and tests are untouched and still pass. A `certs.CAKeyFile` constant ("ca.key") was added; existing literals were left alone.

## Files Created/Modified

- `apps/gaia/cmd/errors.go`, `errors_test.go` - state-appropriate hints; named tests and the resolve-every-command tests
- `apps/gaia/internal/grpcclient/client.go`, `client_test.go` - per-state missing-certificate remedy and its tests
- `apps/gaia/certs/existing.go`, `existing_test.go`, `certs.go` - shared CA check and the key-file constant
- `apps/gaia/cmd/certs.go` - delegates file inspection to the shared check (messages unchanged)
- `apps/gaia/cmd/init.go`, `init_test.go` - uninspectable directory fails; existing CA is not replaced
- `apps/gaia/tui/update_access.go`, `update_access_test.go` - the access form refuses over an existing CA

## Decisions Made

See key-decisions. Two judgement calls worth the reader's eye: (a) `ErrCertificateNotFound("client", ...)` hints `create-client <client-name> --admin` as the plan says, which issues an ADMIN certificate; the wording says "existing CA" but does not say it is an admin cert, and an application's own certificate is not offered (flagged assumption: whether `gaia clients register` can reissue for an existing client was not established or tested); (b) an expired-CA hint was added (`gaia certs create-ca --force` replaces the CA and invalidates every certificate), because reissuing from an expired CA cannot work.

## Deviations from Plan

### Auto-fixed / additions

**1. [Scope addition from the orchestrator] init and TUI CA-replacement guards** - described above; commit `7ef97de`.

**2. [Rule 2 - Missing critical functionality] gaia init also refuses a CA with no server certificate**
- **Found during:** scope addition 1
- **Issue:** the same silent-replacement path as the stat error: `certsExist` required ca.crt AND server.crt, so a CA-only directory generated a new CA under `--auto-certs`.
- **Fix:** refuse with the state's existing remedy text unless the operator explicitly declined reuse.
- **Files modified:** apps/gaia/cmd/init.go, apps/gaia/cmd/init_test.go
- **Commit:** `7ef97de`

**3. [Extra test] `TestAdminConnectionCACertWithoutKeySuggestsCopy`, `TestAdminConnectionNamesNoSecretMaterial`** cover state 4 and the "file paths only" rule, which the plan listed in prose but did not name a grpcclient test for.

Otherwise the plan was executed as written. The plan's task 1 is `type="tracer"`; the tracer gate was satisfied by the task's own verify (named tests green, whole cmd package green) before task 2.

## Issues Encountered / Known Stubs

None blocking. No stubs.

## Findings reported, not changed (out of scope)

- `apps/gaia/cmd/setup.go` `generateCertificatesWithProgress` (line ~389) guards only on `ca.crt` stat success: a stat error (not "does not exist") or `ca.key` present without `ca.crt` still reaches `certs.GenerateCA`. Same defect class as the init finding; not in this plan's files.
- `apps/gaia/cmd/dev.go` (line ~121) calls GenerateCA when the dev database file is absent, with no existing-CA check (dev directory only).
- `apps/gaia/tui` `certForm` is built once in `initialModel` and never reset, and an empty "Output Directory" value (the "./certs" is only a placeholder) targets the current directory. Pre-existing; with the new guard re-entering the completed form after a success now yields the refusal instead of a silent regeneration.
- `cmd/policy_test.go` is not gofmt-clean at the wave base (pre-existing).

## Verification

- `GOWORK=off make test`: all packages ok (audit, certs, cmd, config, daemon, e2e, encrypt, internal/*, log, policy, tui).
- `GOWORK=off go vet ./...`: clean.
- All named tests of both tasks print `--- PASS:`; `TestHintsResolve` stays green.
- Docker: none used. No STATE.md, ROADMAP.md or CLAUDE.md edits; nothing pushed or tagged.

## Threat Flags

None. The change adds refusals and message text; no new endpoint, auth path or file access beyond a stat of ca.crt / ca.key in the directory the caller already writes to.

## Self-Check: PASSED

Created files exist; commits `70365af`, `727cf16`, `7ef97de` are ancestors of HEAD.
