---
phase: 05-canonical-source-of-truth
plan: 05
subsystem: docs
tags: [errors, troubleshooting, docgen, go-ast, cli, drift-check]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-01 (the errorcatalog package and the errors page) and 05-03 (doctor check pages)"
provides:
  - "errorcatalog.CheckSources, DefinedErrors, Unlisted and Dead"
  - "107 error rows on /troubleshooting/errors and in generated/errors.json"
  - "A docs drift failure on an error without a row or a row without its message"
affects: [05-09 library and doctor rows, 05-29 one copy of each fix]

actuals:
  tokens: 136000
  basis: touched
  tasks: 3
  commits: 8
plan_head_before: 7ee00e00ebe4c6313a585926302be285cb3e9673
plan_head_after: 36d5fb228c4d0530926e08b4e9c7e3a1efc438af

tech-stack:
  added: []
  patterns:
    - "The sources are read with go/ast, so a new defined error fails the check without being registered anywhere"
    - "A row's cause is plain text, because the search box shows it as written"
    - "A procedure behind a fix goes in the row's docs field, because a fix is also CLI hint text"

key-files:
  created:
    - apps/gaia/internal/errorcatalog/sources.go
    - apps/gaia/internal/errorcatalog/sources_test.go
  modified:
    - apps/gaia/internal/errorcatalog/errors.yaml
    - apps/gaia/internal/errorcatalog/catalog_test.go
    - apps/gaia/internal/docgen/errors.go
    - apps/gaia/internal/docgen/errors_test.go
    - apps/gaia/internal/docgen/troubleshooting.go
    - apps/gaia/cmd/errors.go
    - apps/gaia/cmd/errors_test.go
    - apps/gaia/cmd/certs.go
    - apps/gaia/cmd/certs_test.go
    - apps/docs/content/troubleshooting/errors.md
    - apps/docs/generated/errors.json
    - apps/docs/test/shipped-surfaces.test.mjs

key-decisions:
  - "The repository root is derived from Inputs.ProtoDir, and the registered troubleshooting section refuses to render without it"
  - "Messages of internal/grpcclient count as command-line messages"
  - "Rows are sorted by their first surface, then by id"

requirements-completed: [DOCS-05]

coverage:
  - id: D1
    description: "The table and the Go sources are checked in both directions, in go test and in the docs generator"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/internal/errorcatalog/sources_test.go (TestSynthetic*) and catalog_test.go#TestTableMatchesSources"
        status: pass
      - kind: unit
        ref: "apps/gaia/internal/docgen/errors_test.go#TestTroubleshootingSection_ChecksTheTableAgainstTheSources"
        status: pass
      - kind: other
        ref: "temporary sentinel in internal/errors/errors.go: go test and make docs-check-drift both failed, then the file was restored"
        status: pass
    human_judgment: false
  - id: D2
    description: "The hint code that no caller reaches is deleted, and a plain error is shown without guessed hints"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/errors_test.go#TestFormatErrorPlainErrorHasNoHint, TestFormatErrorGaiaError"
        status: pass
    human_judgment: false
  - id: D3
    description: "One row for each defined daemon and CLI error and for the inline errors of the documented flows, with cause and fix"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/internal/errorcatalog/catalog_test.go#TestLoad, TestCausesArePlainText, TestFixesKeepTheProtectionsOn"
        status: pass
    human_judgment: true
    rationale: "Tests hold that each row exists and its message is in the source. Whether each cause and fix is right, and whether a fix weakens a protection, needs a reader."
  - id: D4
    description: "Rows are sorted by surface and id, and messages read the same on the page, in the .md copy and in the search data"
    requirement: "DOCS-05"
    verification:
      - kind: unit
        ref: "apps/gaia/internal/docgen/errors_test.go#TestRenderErrors_SortsBySurfaceThenID, TestRenderErrors_KeepsSpecialCharacters"
        status: pass
      - kind: other
        ref: "script over the built site: all 107 messages in the HTML code spans and the .md copy equal errors.json, all 107 row ids present"
        status: pass
    human_judgment: false

duration: 16min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 05: Daemon and CLI Error Table Summary

**107 daemon and CLI errors are listed with cause and fix, and a go/ast check fails `go test` and `make docs-check-drift` when the table and the sources disagree**

## Performance

- **Duration:** about 16 min
- **Started:** 2026-12-29T03:14:56Z
- **Completed:** 2026-12-29
- **Tasks:** 3
- **Files modified:** 14

## Accomplishments

- `sources.go` reads the defined errors from the Go sources and checks both directions.
- `wrapError` and three error constructors that nothing called are deleted, with the link to a README heading.
- `/troubleshooting/errors` holds 107 rows. The plan estimated about 60, and said the check gives the real number.

## Task Commits

1. **Task 1: check of table against sources** - `24f56ba` (test), `0995aa2` (feat)
2. **Task 2: delete unreachable hint code** - `71b2982` (test), `357e0b6` (fix)
3. **Task 3: rows, sort, wiring** - `3ef31c7` (test), `5e4f699` (feat), `ffb142f` and `36d5fb2` (fix)

## Proof that a missing row fails

With `var ErrAcceptanceProbe = errors.New("an acceptance probe without a row")` appended to `internal/errors/errors.go`:

`go test ./internal/errorcatalog/`

```
--- FAIL: TestTableMatchesSources (0.02s)
    catalog_test.go:40: the error table (apps/gaia/internal/errorcatalog/errors.yaml) and the sources disagree:
          apps/gaia/internal/errors/errors.go:155: the daemon error "an acceptance probe without a row" has no row
```

`DOCS_DRIFT_PATH=apps/docs/content/troubleshooting make docs-check-drift`

```
docs generation failed: 'make docs-generate' did not complete; the generated files cannot be compared
  | gen-docs: docgen troubleshooting: the error table (apps/gaia/internal/errorcatalog/errors.yaml) and the sources disagree:
  |   apps/gaia/internal/errors/errors.go:155: the daemon error "an acceptance probe without a row" has no row
make: *** [docs-check-drift] Error 2
```

The file was restored with `git checkout`, and the tree was clean afterwards.

## Caller search before the deletion

`git grep -nwE 'wrapError|ErrCertificateNotFound|ErrDatabaseNotInitialized|ErrInvalidPassphrase' -- apps/gaia` found one production use, `wrapError` in the branch of `FormatError` for a plain error. The three constructors had no production caller. The other hits were tests and two comments, which are reworded. `gaiaerrors.ErrInvalidPassphrase` is a different symbol and stays.

## Which rows a pasted message finds

Measured with `matchErrors` over `generated/errors.json`. Each of the 107 rows is the first hit for its own message. Four of them give more than one hit. Real pastes with several hits:

| Pasted text | Hits, in order |
| --- | --- |
| `gRPC Unlock failed: ... invalid passphrase` | cli-unlock-failed, invalid-passphrase |
| `gRPC RegisterClient failed: ... client already exists` | cli-register-failed, client-exists |
| `Gaia daemon is locked - secrets are not accessible` | cli-daemon-locked, daemon-locked |
| `... PermissionDenied desc = client has been revoked` | client-revoked, permission-denied |
| `could not connect to daemon: required certificate file(s) not found:` | cli-admin-certificates-missing, cli-connect-failed |
| `... a client certificate is required for admin operations` | admin-certificate-required, client-certificate-missing, permission-denied |

In the first two, the wrapper row ranks above the row that names the real cause, because its literal text is longer. Both pastes are common, so the search behaviour that 05-06 noted (the active option returns to the first hit) is likely to show there.

## Decisions Made

- The wrapper rows (`gRPC Unlock failed`, `gRPC RegisterClient failed`, `import failed`, `failed to fetch secrets`) stay, because they are the only row when the daemon is down or the text after the colon is not Gaia's.
- `daemon failed to start: <error>` has no row. It would rank above the specific start errors.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `Inputs.Root` is not the repository root**
- **Found during:** Task 3
- **Issue:** The plan says to check the sources at `Inputs.Root`. That field is the Cobra command.
- **Fix:** The root is the parent of `Inputs.ProtoDir`. The check is a field of the section, set on the registered one, which errors without a `ProtoDir`.
- **Files modified:** apps/gaia/internal/docgen/troubleshooting.go, errors_test.go
- **Committed in:** `5e4f699`

**2. [Rule 2 - Missing critical] The admin client's errors were outside the corpus**
- **Found during:** Task 3
- **Issue:** "required certificate file(s) not found" comes from `internal/grpcclient`, so its row would have been reported dead.
- **Fix:** Added the package to the command-line corpus and to the synthetic test tree.
- **Files modified:** sources.go, sources_test.go
- **Committed in:** `5e4f699`

**3. [Rule 3 - Blocking] The docs command check read a quoted message as a command**
- **Found during:** Task 3 verification
- **Issue:** The code span `policy not found for client ...` was read as `gaia policy not found`.
- **Fix:** One exact-phrase entry in the `PROSE` list of the test. This file is not in the plan's list.
- **Files modified:** apps/docs/test/shipped-surfaces.test.mjs
- **Committed in:** `ffb142f`

**4. [Rule 1 - Bug] Markdown links inside update fixes**
- **Found during:** review against plan 05-29, which prints fix sentences as terminal hints
- **Fix:** The update rows link `/operations/install` through `docs:`.
- **Committed in:** `36d5fb2`

`catalog.go` is in the plan's file list and needed no change.

**Total deviations:** 4 auto-fixed (2 blocking, 1 missing functionality, 1 bug).

## Issues Encountered

None open. The two skipped docs tests need `pwsh`, which is not on PATH.

## For later plans

- **05-09:** a row with surface `rust` or `js` is reported dead until `surfaceDirs` in `sources.go` covers those sources. A new directory must also go into `syntheticTree` and into the tree of `TestTroubleshootingSection_ChecksTheTableAgainstTheSources`.
- **05-29:** the fix sentences of rows with live hints differ from today's hint strings, so `errors.yaml` may need wording changes there. Rows for import streams and import parsing still hold a markdown link in the fix; they have no live hint site.

## TDD Gate Compliance

Each task has a `test` commit before its `feat` or `fix` commit. `gsd-tools check tdd-red-evidence` returned `RED_EVIDENCE_OK` for all three.

| Task | Target test | Why it failed before the change |
| --- | --- | --- |
| 1 | TestSyntheticMissingRow | the checker did not exist beyond stubs |
| 2 | TestFormatErrorPlainErrorHasNoHint | a plain error got guessed hints |
| 3 | TestRenderErrors_SortsBySurfaceThenID | rows kept the input order |

## Verification

Verification run after the last commit: `npm --prefix apps/docs ci --ignore-scripts`, the two Go packages, the `client-revoked` probe, both drift checks, the docs build and the docs tests (694 tests, 692 pass, 0 fail, 2 skipped), `make test` and `golangci-lint run ./...` (0 issues). All exited 0, with `GOWORK=off`.

## Self-Check: PASSED

The two created files exist, the eight commits are ancestors of HEAD, and `uat.classify-coverage` read the coverage block.
