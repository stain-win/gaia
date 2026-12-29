---
phase: 05-canonical-source-of-truth
plan: 11
subsystem: docs
tags: [nextra, operations, secrets, import-export, gaia-exec, journal-ledger]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-10: /operations/secrets with the Policies section, and the ledger format"
provides:
  - "/operations/secrets complete: Policies, Import and export, Run a command with secrets"
  - "journal-ledger/exec-import.md: twelve more of 100 ledger lines (3 moved, 3 covered, 6 dropped)"
affects: [05-12, 05-21, 05-23]

actuals:
  tokens: 38500
  tasks: 2
  commits: 4

plan_head_before: 7ee00e00ebe4c6313a585926302be285cb3e9673
plan_head_after: 45a974d93325b484cdeec3ed4a5aa2f8d3187eda

tech-stack:
  added: []
  patterns: []

key-files:
  created:
    - .planning/phases/05-canonical-source-of-truth/journal-ledger/exec-import.md
  modified:
    - apps/docs/content/operations/secrets.md

key-decisions:
  - "The page states which secrets gaia exec gets with each certificate: the admin certificate reaches only the shared secrets of common"
  - "The export goes to a file made by mktemp, because a umask does not tighten a file that already exists"
  - "The page does not recommend gaia exec where a service manager or container must stop the program cleanly, because it passes no signals on"
  - "YAML export is described as read-only: import reads JSON"

requirements-completed: [DOCS-07, DOCS-08]

coverage:
  - id: D1
    description: "Import and export: file shape, all-or-nothing import, overwrite, export selection, warnings, round trip"
    requirement: "DOCS-08"
    verification:
      - kind: manual_procedural
        ref: "the page's sh, json and yaml blocks run in page order on a fresh scratch daemon; import and export edge cases run separately"
        status: pass
      - kind: integration
        ref: "the plan's verify command: docs build (66 published URLs match urls.manifest), npm test (692 pass, 2 skipped), section order and warning check"
        status: pass
    human_judgment: true
    rationale: "Prose about where secrets end up in the clear; no committed test keeps it in step with apps/gaia/cmd"
  - id: D2
    description: "Run a command with secrets: certificates, variable names, exit status, stopping, who can read the environment"
    requirement: "DOCS-08"
    verification:
      - kind: manual_procedural
        ref: "scratch daemon: exec with the admin and a client certificate, exit codes, name clashes, signals to gaia alone and to the process group, locked and unreachable daemon, ps of the child from another process"
        status: pass
    human_judgment: true
    rationale: "Behaviour was run on macOS only; Linux, Windows and containers were not run"
  - id: D3
    description: "Ledger lines for the twelve exec and import files of the journal"
    requirement: "DOCS-07"
    verification:
      - kind: other
        ref: "the plan's node check: each of the twelve files has exactly one line with a valid outcome"
        status: pass
    human_judgment: true
    rationale: "Whether each outcome and reason is right is what the user approves before the journal is deleted (D-09)"

duration: about 8min after the required reading (the reading was not timed)
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 11: Working with secrets, import, export and gaia exec Summary

**`/operations/secrets` now covers all three topics: moving secrets through a JSON file that is deleted afterwards, and running a program with `gaia exec`, including that the admin certificate reaches only shared secrets and that signals are not passed on.**

## Performance

- **Completed:** 2026-12-29
- **Tasks:** 2 of 2
- **Files:** 2, plus this summary

## Accomplishments

- Import and export section, with a warning and owner-only permissions at both steps that write secrets to disk, and deletion as a step
- Run a command with secrets section, with the certificate to use, variable names, exit status, stopping and visibility of the environment
- Twelve ledger lines: 3 moved, 3 covered, 6 dropped

## Task Commits

1. **Task 1: twelve exec and import files of the journal** - `5cc6850` (docs)
2. **Task 2: Import and export, Run a command with secrets** - `2312447` (docs)

After them: `dac37f3` (this summary) and `45a974d` (fix: one ledger outcome, one wording, the link to the import reference; the verify command passed again with it).

## The page's commands on a scratch daemon

The code blocks of the two new sections ran in page order on a fresh `gaia dev` daemon (own directory, port 50611, made-up data, `my-app` registered with the page's policy). The only changes were the daemon port and a `sed` standing in for the reader's edit.

```text
chmod 600 secrets.json; gaia secrets import secrets.json     Secrets Imported: 3
gaia secrets import --overwrite secrets.json                 Secrets Imported: 3
rm secrets.json
export_file=$(mktemp); gaia secrets export --client my-app   mode -rw-------
gaia secrets import --overwrite "$export_file"               Secrets Imported: 2
rm "$export_file"                                            the edited value is stored
gaia -c my-app-client.yaml exec --dry-run                    two GAIA_PRODUCTION_ names, exit 0
gaia -c my-app-client.yaml exec -n production ... -- sh -c   DATABASE_URL has 47 characters, exit 0
```

The daemon was stopped by its process id; no process from the scratch directory was left. A Windows build of the binary compiled; nothing was run on Windows.

## Journal claims that the code contradicts

`gaia exec`:

- It replaces its own process with the command. It starts a child process and waits.
- It reads only the `common` secrets, through the admin API. It uses the application API with the configured certificate and also returns that client's own secrets.
- With the admin certificate a namespace filter finds shared secrets. Only `-n common` does.
- Filtering by `common` also returns all the client's own namespaces. It returns only namespaces named `common`.
- A `--client-cert` or `--client-key` flag selects the certificate. Neither flag exists; the configuration names the files.
- `gaia secrets add`, `list`, `get` and `delete`, `gaia policy create`, `gaia state` and `gaia daemon start` set things up. None of these commands exists; `gaia secrets` has only `import` and `export`.
- Without `--`, all arguments belong to the command. `gaia` parses the command's flags as its own.
- Ctrl+C and other signals work as expected, or are forwarded. No signal is passed on.
- Changes to secrets reach the program at once. Values are read once, at the start.
- Secrets are visible only to the child. Other processes of the same user can read them.
- All secret access is logged. Calls are audited when audit logging is on (seen with it on; off was not run).
- The certificate alone decides what `exec` returns. The client's policy must also grant `read` and `list`.
- The release page offers a bare `gaia-linux-amd64` binary. The release assets are archives with other names.

Import and export:

- `import` accepts YAML, and both export formats round-trip. It reads JSON only.
- Exporting an unknown client gives `{}`. It exits 1 and leaves a partial file with the error message in it.
- An export can be imported into a new instance right after `gaia init`. Every client in the file must be registered first.
- A `umask 077` subshell protects the exported file. Not when the file already exists.
- A per-client backup loop uses `gaia clients list`. No such command exists; `gaia clients` has `register` and `revoke`.
- A filter that matches nothing gives `{}`. It gives the client name with an empty object.
- The namespace filter and `ListSecrets` feed the export. Export uses a streaming call, and the namespace is filtered in the CLI.

## Read in code, not run

- That YAML export leaves values such as `true` or `0123` unquoted (`cmd/export_stream.go`).
- That `gaia exec` reads the values once, before the command starts (`cmd/exec.go`).
- Linux, Windows and containers: the behaviour was run on macOS only.

## Decisions Made

See `key-decisions`. The bullet for this page in `operations/index.md` was left to plan 05-12, as instructed.

## Deviations from Plan

None in scope. Two warnings were put where the plan asked for one: the file to import also holds secrets in the clear.

**Total deviations:** 0 auto-fixed.

## Issues Encountered

The first run of the page's commands and the first verify run passed before the import warning was added. Both were run again on the final page and passed.

## Found in the code, not changed

These are outside this plan's files. The page describes the behaviour as it is.

- `gaia exec -n production` with the admin certificate injects nothing, and for a client certificate `-n <namespace>` leaves out the shared secrets of that namespace, which are listed without `-n`. The command's own help uses `-n production` as an example.
- `gaia exec` passes no signals to the command (`cmd/exec.go`). SIGTERM to `gaia` alone left the child running.
- `gaia exec` without `--no-namespace` silently picks one of two secrets that get the same variable name, not always the same one (12 runs: 11 and 1).
- A failed `gaia secrets export` writes a partial result and the error text to standard output, so into the backup file (`reportError` prints ordinary errors to stdout).
- The `secrets export` help says the output is compatible with `import` without limiting that to JSON, and the YAML encoder leaves values such as `true` or `0123` unquoted.
- The export stream skips a secret that cannot be decrypted, with a warning in the daemon log only (read in `daemon_secrets.go`, not run).
- The root README says `gaia exec` replaces the current process.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

The page is complete for the "working with secrets" topic of D-02. It does not link `/operations/tui`, which plan 05-12 creates.

## Self-Check: PASSED

Both commits and both files exist, and the coverage block is accepted.
