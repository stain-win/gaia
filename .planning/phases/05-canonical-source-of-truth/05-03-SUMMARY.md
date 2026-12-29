---
phase: 05-canonical-source-of-truth
plan: 03
subsystem: cli
tags: [doctor, mtls, key-permissions, docgen, skills, troubleshooting]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-01 (docs generator owns content/troubleshooting) and 05-02 (guide run)"
provides:
  - "gaia doctor --bundle <dir>, DoctorOptions.BundleDir"
  - "cert.valid procedure 'The client has been revoked', and a bundle note on cert.valid and cert.permissions"
  - "A test that holds every doctor option in a skill to the generated flag table"
affects: [05-05 error catalog, 05-08 skill versions, 05-16]

actuals:
  tokens: 53000
  tasks: 3
  commits: 10

tech-stack:
  added: []
  patterns:
    - "A name read from a folder or given on the command line is refused when it is not printable, before it reaches a message or a command"
    - "A check's troubleshooting page may hold a titled part with no steps"

key-files:
  created: []
  modified:
    - apps/gaia/daemon/doctor.go
    - apps/gaia/cmd/doctor.go
    - apps/gaia/internal/docgen/troubleshooting.go
    - apps/docs/content/troubleshooting/cert.valid.md
    - apps/docs/content/troubleshooting/cert.permissions.md
    - apps/docs/content/reference/cli/doctor.md
    - .claude/skills/consuming-gaia-secrets/SKILL.md
    - apps/docs/test/skill.test.mjs

key-decisions:
  - "With --bundle, a certificate that is bad or has no key gets 'gaia clients register <name> -o <new-certs-dir>', never --force into the service's folder"
  - "A folder or certificate name that is not printable fails both checks, is shown quoted and gets no command; valid client names are not required"
  - "An empty --bundle value is refused, so an unset shell variable cannot turn into a check of the administrator's own certificate"

patterns-established:
  - "Bundle failures are worded for the service's owner and say to ask the operator"

requirements-completed: [DOCS-05]

coverage:
  - id: D1
    description: "gaia doctor --bundle runs cert.valid and cert.permissions on a service's folder, skips the other three, dials nothing and reports an open key with chmod 600"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestDoctorBundle_GoodBundle, _OpenKey, _Failures, _DialsNothing, _ResultShape"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/doctor_test.go#TestDoctorCmd_BundleFlag"
        status: pass
    human_judgment: false
  - id: D2
    description: "Unprintable folder and certificate names reach no message and no command"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_test.go#TestDoctorBundle_UnprintableNames, _RenamedFiles"
        status: pass
    human_judgment: false
  - id: D3
    description: "cert.valid asks for the operator first and has a revoked-client case"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_catalog_test.go#TestCheckCatalog_Procedures"
        status: pass
      - kind: other
        ref: "DOCS_DRIFT_PATH=apps/docs/content/troubleshooting make docs-check-drift"
        status: pass
    human_judgment: false
  - id: D4
    description: "Both certificate check pages name --bundle and the releases that lack it"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/doctor_test.go#TestDoctorCheckData_OptionsAreReal"
        status: pass
    human_judgment: false
  - id: D5
    description: "The three guides and the base skill point to the new check"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#every option a skill gives to the doctor is a flag of the generated reference"
        status: pass
    human_judgment: true
    rationale: "The skill's way of running it, through the admin container with /creds/my-service, was read from compose.yaml and not run"
  - id: D6
    description: "No printed fix widens the permissions of a key"
    verification: []
    human_judgment: true
    rationale: "The plan marks this prohibition as judgment. The only printed fix that changes a mode is chmod 600 on the key"

duration: 16min
completed: 2026-12-29
status: complete
plan_head_before: e6122311807cbfbc4b066d9ad2befb6acb5d8eca
plan_head_after: 16b1246c7e7e0393a3eb0808779f390f53c665e2
commits: 10
---

# Phase 05 Plan 03: Doctor on a Service's Certificate Folder Summary

**`gaia doctor --bundle <dir>` now reports a service key that other users can read and names the `chmod 600` that fixes it, and the `cert.valid` page says what to do for a revoked client.**

## Performance

- **Duration:** about 16 min to the last code commit, counted after the reading
- **Started:** 2026-12-29T02:33:32Z
- **Completed:** 2026-12-29T02:49Z
- **Tasks:** 3
- **Files modified:** 17, plus one file deleted

## Accomplishments

- `gaia doctor --bundle <dir>` checks a service's folder without a daemon or an admin certificate
- Unprintable folder and certificate names reach no message and no command
- `cert.valid` asks for the operator first and covers a revoked client
- Both certificate check pages name the option and the releases that lack it
- The guides and the base skill point to the new check, and a test ties the skill's options to the flag table

## Task Commits

1. **Task 1** - `b527867` (test), `2693e23` (feat)
2. **Task 2** - `cb7d34a` (test), `0d97ffa` (feat)
3. **Security finding** - `8124e9b` (test), `78100f8` (fix)
4. **Task 3** - `8729e33` (docs)
5. **Deferred items** - `531bc27` (docs)
6. **Summary** - `82c9dcc` (docs)
7. **Skill, which `chmod` to run** - `16b1246` (docs)

**Deleted file:** `.planning/todos/pending/doctor-misses-open-service-key.md` (in `2693e23`).

## TDD Gate Compliance

Each `test` commit comes before its `feat` or `fix`. `check tdd-red-evidence` returned `RED_EVIDENCE_OK` for every record, and each target ran and failed on its own assertion.

| Target | RED failure |
|---|---|
| `TestDoctorBundle_DialsNothing` | 1 connection made, want none |
| `TestDoctorCmd_BundleFlag` | no `--bundle` flag |
| `TestCheckCatalog_Procedures` | 1 procedure on cert.valid, want 3 |
| `TestDoctorCheckData_OptionsAreReal` | no option found in the check data |
| `TestTroubleshootingSteplessProcedure` | procedure rejected |
| `TestDoctorBundle_UnprintableNames` | raw characters in message and command |

One test was added with its code, without a failing run first: `TestDoctorBundle_CertificateOfAnotherUser` (`2693e23`). No REFACTOR commit.

A misspelt option in the skill (temporary edit, restored) fails the new docs test:

```text
AssertionError [ERR_ASSERTION]: .claude/skills/consuming-gaia-secrets/SKILL.md gives --bundel to the doctor, which has no such flag
```

## Decisions Made

- **Commands for a bundle.** `register` into the folder is offered only where the client may be new: no folder, or no client certificate in it. A bad certificate or a missing key gets `-o <new-certs-dir>`, because the folder's name is taken and `--force` would leave two certificates there. A file in place of a folder, several certificates and an unreadable one get no command.
- **Missing key on Windows.** It fails before the Windows skip, since it is known there too. A present key is still skipped.
- **Daemon checks.** `RunChecks` skips them and does not call `newRunContext`, so `doctor_daemon_checks.go` is unchanged.
- **Page text.** The daemon's words `client has been revoked` are set as code. The rest is the UI-SPEC text. The bundle sentence is a third part of the page, with no steps.
- **Skill, admin container.** A `chmod` printed by a `--bundle` run inside the container names `/creds/...`. The skill now says to run it on the host path instead.
- **Help text.** The long help, and so `/reference/cli/doctor`, says that releases up to 0.0.2 lack the option.

## Deviations from Plan

### Auto-fixed Issues

**1. [Security finding from the coordinator's review] Unprintable names were printed raw**
- **Found during:** after Task 2, by an automated review of the commit
- **Issue:** the certificate name was joined into the path unchecked. It and the `--bundle` path reached messages and commands, so a line break or an escape sequence could forge a report line or drive the terminal. `quotePath` protects the shell only.
- **Fix:** `resolveBundle` refuses a folder path or certificate name that is not valid UTF-8 or holds a character `strconv.IsPrint` rejects, and shows it with `strconv.Quote`. The check runs before any file call, so wrapped `os` errors repeat checked paths only. The key name comes from the certificate name. Certificate parse errors echo certificate content quoted or formatted.
- **Side effect:** `IsPrint` also rejects spaces other than the ordinary one, such as a no-break space, which some macOS file names hold. Such a folder must be renamed.
- **Files modified:** apps/gaia/daemon/doctor.go, apps/gaia/daemon/doctor_test.go
- **Committed in:** `8124e9b`, `78100f8`

**2. [Rule 3 - Blocking] A procedure with no steps was rejected**
- **Found during:** Task 2
- **Issue:** the plan says `renderProcedure` already writes one. It does, but `validateProcedures` refused it before that.
- **Fix:** removed the step requirement, replaced the "no steps" rejection row with `TestTroubleshootingSteplessProcedure`.
- **Files modified:** apps/gaia/internal/docgen/troubleshooting.go, troubleshooting_test.go
- **Committed in:** `cb7d34a`, `0d97ffa`

**3. [Rule 3 - Blocking] Two existing tests held the old shape**
- `daemon/doctor_catalog_test.go` expected one procedure on `cert.valid` alone and indexed the first step of every procedure.
- `cmd/help_test.go` pins the doctor's flag set. `bundle` was added to the snapshot.
- **Committed in:** `cb7d34a`, `0d97ffa`, `2693e23`

**4. [Rule 2 - Input validation] An empty `--bundle` value is refused**
- **Committed in:** `b527867`, `2693e23`

**Total deviations:** 4 (1 security, 2 blocking, 1 validation). Files outside the plan's list: `troubleshooting.go`, `doctor_catalog_test.go`, `help_test.go`, `deferred-items.md`.

## Failed Runs During Execution

All were fixed before their commit, except the first, which led to a test change in the same task.

- `TestEntryPointFlagsUnchanged/doctor`: `doctor flag set = [bundle client json], want [client json]`.
- `TestCheckCatalog_IsACopy` failed at `doctor_catalog_test.go:167`, on the first step of a procedure that has none. `make docs-generate` ran in the same call.
- The first run of the security tests was a build failure (`format %+q has arg r of wrong type`). The recorded RED run is the next one.

Read only in part before Task 3: `skill.test.mjs` (to line 135 and by search). `skill-excerpts.test.mjs` was not opened. The whole docs test run passes.

## Verification Results

| Check | Result |
|---|---|
| `go vet ./...` and `go test ./...` in apps/gaia, final state | exit 0, 16 packages ok |
| `golangci-lint run` on daemon, cmd, docgen | 0 issues |
| `make docs-check-drift`, scoped to troubleshooting and to reference | exit 0 |
| `npm --prefix apps/docs ci --ignore-scripts` and `test` | 658 pass, 0 fail, 2 skipped (`pwsh` not on PATH) |
| Task 2 and Task 3 text checks | exit 0 |
| Built binary on a sample folder with a space and a quote | good: exit 0; key 0644: exit 1 with the quoted `chmod` |

All `go` and `make` runs used `GOWORK=off`.

Not run: a docs build or the docs container (05-06 owns it), the skill's command in the admin container, Windows, Linux, CI.

## Issues Encountered

Two items are in `deferred-items.md`:
- `apps/docs/content/skills/consuming-gaia-secrets.md` still says the doctor does not cover the mode of the service's key.
- Outside `--bundle`, the doctor prints configured paths and the certificate's Common Name without a control-character check.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

- 05-05 adds the error catalog: the doctor has new messages for bundle runs.
- 05-08 versions the skills: the base skill's edit is meant to ship in 1.0.0. The language skills are unchanged.
- `STATE.md`, `ROADMAP.md` and `REQUIREMENTS.md` were not touched. DOCS-05 is shared with later plans.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

The task commits are ancestors of HEAD and the coverage block classifies (6 entries).
