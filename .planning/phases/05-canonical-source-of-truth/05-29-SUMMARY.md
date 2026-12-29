---
phase: 05-canonical-source-of-truth
plan: 29
subsystem: cli
tags: [errors, hints, errorcatalog, go-embed, go-ast, update, setup]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-05 (errors.yaml and its 107 rows)"
provides:
  - "errorcatalog.Hints(id, values), HintsFrom and Printable"
  - "Every CLI hint of cmd read from its row of errors.yaml"
  - "A test that checks each call site's row id and slots against the table"
affects: [05-09 captured CLI messages]

actuals:
  tokens: 80000
  basis: touched
  tasks: 2
  commits: 6
plan_head_before: 6c23dd3e9788342536d23ab0f7c7ab87797903c4
plan_head_after: 7a2e78c96bf673a8387a725f5646f552c341322f

tech-stack:
  added: []
  patterns:
    - "A call site names its row with (e *GaiaError).withRowHints(id, values), with the id and slot names as literals"
    - "A value goes into a <name> slot after the code marks are removed, and shows its control characters as escapes"
    - "A path that goes into a command is quoted by the call site with shellQuote"

key-files:
  created: []
  modified:
    - apps/gaia/internal/errorcatalog/catalog.go
    - apps/gaia/internal/errorcatalog/catalog_test.go
    - apps/gaia/internal/errorcatalog/errors.yaml
    - apps/gaia/cmd/errors.go
    - apps/gaia/cmd/errors_test.go
    - apps/gaia/cmd/hints_test.go
    - apps/gaia/cmd/setup.go
    - apps/gaia/cmd/version_check.go
    - apps/docs/content/troubleshooting/errors.md

key-decisions:
  - "One hint is one entry of a row's fix list; no sentence is split at a full stop"
  - "A failed setup step prints its own fix and cause under the wizard's message"
  - "No site needed a third hint, so no site uses WithDocs"

requirements-completed: [DOCS-05]

coverage:
  - id: D1
    description: "The CLI prints the hints of a locked and an unreachable daemon from their rows"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/errors_test.go#TestDaemonErrorsPrintTheirRows, TestChangedRowChangesThePrintedBox, TestUnreadableRowKeepsTheMessage"
        status: pass
      - kind: unit
        ref: "apps/gaia/internal/errorcatalog/catalog_test.go#TestHints, TestHintsRefusals, TestHintsReadTheEmbeddedTable"
        status: pass
    human_judgment: false
  - id: D2
    description: "Setup and the update command print the hints of their rows, with runtime values filled in"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/hints_test.go#TestHintSitesMatchTheTable, TestUpdateRefusalsPrintTheirRows, TestUpdateDownloadsPrintTheirRows, TestUpdatePermissionPrintsItsRow, TestSetupFailuresPrintTheirRows"
        status: pass
    human_judgment: false
  - id: D3
    description: "A failed setup step prints its own fix and its cause"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/hints_test.go#TestSetupWrapperKeepsTheFixAndTheCauseOfAStep"
        status: pass
    human_judgment: false
  - id: D4
    description: "The reworded rows give the right advice on the page and in the terminal"
    requirement: "DOCS-05"
    verification:
      - kind: other
        ref: "make docs-check-drift, docs build and docs tests after the last code commit"
        status: pass
    human_judgment: true
    rationale: "Tests hold that each site prints its row. Whether each reworded sentence is good advice needs a reader."

duration: 10min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 29: CLI Hints From the Error Table Summary

**The CLI now reads every hint from `errors.yaml` through `errorcatalog.Hints`, so the terminal and `/troubleshooting/errors` show the same fix**

## Performance

- **Duration:** about 10 min
- **Started:** 2026-12-29T04:43:05Z
- **Completed:** 2026-12-29
- **Tasks:** 2
- **Files modified:** 9

## Accomplishments

- `errorcatalog.Hints` gives a row's fix as hints: one per sentence, without code marks, slots filled.
- No `WithHint` call is left in `cmd` outside tests. A test fails on a new one, on an unknown row id and on a slot without a value.
- A failed setup step now shows its own fix and the underlying error.

## Task Commits

1. **Task 1: hints of a locked and an unreachable daemon** - `9ba047d` (test), `dcd7cef` (feat)
2. **Task 2: hints of setup and the update command** - `59056a3` (test), `acd0cd6` (feat), `7a2e78c` (fix)

## Hints left out

No hint moved behind a link. These are no longer printed:

| Site | Left out | Why | Where the page says it |
| --- | --- | --- | --- |
| Unsigned release | `If you have independently verified this release, re-run with --skip-signature` | A hint must never recommend it | `/operations/install` warns against the flag; `/reference/cli/update` lists it |
| Failed signature check | the same sentence | the same | the same |
| Certificate generation | `Ensure OpenSSL or crypto libraries are available` | Wrong: Gaia creates certificates with Go's own libraries | nowhere |
| Release without `checksums.txt` | `Use a manual update from <releases page>` | The row says to wait for a complete release instead of installing unverified | row `cli-update-no-checksums`; the manual steps with verification are on `/operations/install` |
| Failed setup step | `For manual setup, see: gaia init --help` | It is now the second sentence of `cli-setup-failed`, which no step prints today (see below) | row `cli-setup-failed` |

## Changed hints

| Row | Before | Now |
| --- | --- | --- |
| cli-daemon-offline | `Start the daemon: gaia start` / `Check status: gaia status` | `Start the daemon with gaia start.` / `Check its state with gaia status.` |
| cli-daemon-locked | `Unlock with: gaia unlock` / `Or use the TUI: gaia → select 'Unlock Gaia'` | `Unlock it with gaia unlock.` / `Choose Unlock Gaia in the TUI that gaia opens.` |
| cli-setup-failed | `Check the error message above for details` / `You can retry the setup with: gaia setup` | `Fix what that text names, then run gaia setup again.` |
| cli-setup-directory | `Check that you have write permissions to the parent directory` / `Try: mkdir -p <dir>` | `Give your user write access to the parent folder, then run gaia setup again.` / `See why the folder cannot be created with mkdir -p '<dir>'.` |
| cli-setup-certificates | `Check that you have write permissions to: <dir>` | `Check that your user can write to <dir>.` / `Fix what the error under the message names, then run gaia setup again.` |
| cli-setup-database | `Check that you have write permissions to: <dir>` / `Ensure there is enough disk space available` | `Check that your user can write to <dir> and that the disk has free space.` / `Fix what the error under the message names, then run gaia setup again.` |
| cli-update-check | `Check your internet connection` / `You can manually check: <releases page>` | `Check that this host can reach GitHub, ...` / `Look on <releases page> for the latest version if the check keeps failing.` |
| cli-update-dev-build | `Run 'gaia update --install --force' if you intentionally ...` / `For server installs, prefer: ansible-playbook ...` | `Install a released binary, and on a server update it with ansible-playbook ...` / `Replace this development build, only if you mean to, with gaia update --install --force.` |
| cli-update-downgrade | `Use --force to install the latest GitHub release anyway` / `Manual release page: <url>` | `Keep the version you have, or pass --force if you mean to go back to the release.` / `Find that release at <url>.` |
| the three download rows | `Manual download: <url>` | `Check the network and run the command again.` / `Verify a manual download from <url> before you install it.` |
| cli-update-permission | `Run with elevated permissions: sudo '<exe>' ...` / `For Ansible-managed servers: ...` | `Update with the tool that installed the binary, or with elevated permissions: sudo '<exe>' update --install --yes.` / `Use Ansible instead on a server that it manages: ansible-playbook ... --extra-vars "gaia_version=<v>".` |
| cli-update-unsigned | `Every Gaia release carries <file>; a release without it may have been tampered with` | `Do not install it, and report the release to the project.` / `Wait for a release that carries <file>, and verify it before you install it.` |
| cli-update-signature-failed | `The release may have been tampered with, or Sigstore infrastructure is unreachable` | `Do not install the downloaded files.` / `Run the update again later, in case Sigstore was unreachable, and report a failure that repeats to the project.` |
| cli-update-no-asset | `Use a manual update from <releases page>` / `Expected asset: <name>` | `Check which platforms have a release build on <releases page> and update by hand from there.` / `Look for the file <name>, which the update expected.` |
| cli-update-unsupported | `Please use a manual update from <releases page>` | `Get the build for your platform from <releases page> and update the binary by hand.` |

`cli-update-permission` no longer says "the hint under the error shows". A hint that gives a command now ends on it, followed by the full stop only.

**`cli-setup-failed` prints no hint today.** All three wizard steps carry their own hints, so the message `Setup failed during <step>` shows with the hints of the step's row. The hints of `cli-setup-failed` print only for a step that has none. Its row on the page is still what a search for the message finds.

## How a site reaches the table

The plan's key links name `errorcatalog.Hints` at each site. The sites call `(*GaiaError).withRowHints(id, values)` in `cmd/errors.go`, which calls the package variable `rowHints`, which is `errorcatalog.Hints`. A test forbids naming `errorcatalog.Hints` anywhere else in `cmd`, so that no site escapes the id and slot check.

## Decisions Made

- One hint is one entry of a row's `fix` list, so nothing splits at a full stop in a command, a path or a version.
- Sites that had no hint (`certs.go`, the CA refusal of `setup`, the executable path of `update`) still have none.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] The hints of the setup steps never reached the terminal**
- **Found during:** Task 2
- **Issue:** The wizard wraps each step's error in `Setup failed during <step>`. `FormatError` prints only the message of the wrapped error, so the step's hints were lost, and so was the underlying OS error.
- **Fix:** `wrapSetupError` carries the step's hints and cause up. A step without hints gets the hints of `cli-setup-failed`.
- **Files modified:** apps/gaia/cmd/errors.go
- **Committed in:** `acd0cd6`

**2. [Rule 2 - Missing critical] Control characters in error text**
- **Found during:** Task 1
- **Issue:** Messages, causes and release addresses reached the terminal as they came.
- **Fix:** `GaiaError.Error` and `FormatError` show control characters as escapes. Slot values are escaped in `Hints`.
- **Files modified:** apps/gaia/cmd/errors.go, apps/gaia/internal/errorcatalog/catalog.go
- **Committed in:** `dcd7cef`

**3. [Rule 2 - Missing critical] The `mkdir -p` hint did not quote its path**
- **Issue:** A folder with a space made a different command.
- **Fix:** The site passes `shellQuote(dir)`.
- **Committed in:** `acd0cd6`

**Total deviations:** 3 auto-fixed (1 bug, 2 missing functionality). No file outside the plan's list changed. `apps/docs/generated/errors.json` did not change, because no message, cause or surface did.

## Issues Encountered

None open. The two skipped docs tests need `pwsh`, as in 05-05.

## For the orchestrator

- `reportError` in `cmd/root.go` still prints an error that is not a `GaiaError` as it comes. That was so before this plan.
- `GaiaError.WithHint` now has only a test as its caller.

## TDD Gate Compliance

Each task has a `test` commit before its `feat` commit, and `check tdd-red-evidence` returned `RED_EVIDENCE_OK` for both.

| Task | Target test | Why it failed before the change |
| --- | --- | --- |
| 1 | TestChangedRowChangesThePrintedBox | the constructor held its own hint strings; `Hints` was a stub |
| 2 | TestHintSitesMatchTheTable | `setup.go` and `version_check.go` passed literals to `WithHint` |

## Verification

All with `GOWORK=off`, all exit 0:

- Task 1: `go test` of `errorcatalog` and `cmd`, `go vet`, `git grep 'func Hints'`
- Task 2: `go test` of `cmd`, `tui`, `errorcatalog` (and `docgen`), `go vet ./...`, both drift checks, `npm ci`, docs build, docs tests (775 tests, 773 pass, 0 fail, 2 skipped)
- `make test`, `golangci-lint run ./...` (0 issues), `go vet` of `cmd` for windows and linux

The update and setup boxes were checked by tests, not by a run of the binary.

## Self-Check: PASSED

The four commits are ancestors of HEAD, and `uat.classify-coverage` read the coverage block.
