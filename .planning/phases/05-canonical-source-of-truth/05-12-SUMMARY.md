---
phase: 05-canonical-source-of-truth
plan: 12
subsystem: docs
tags: [nextra, operations, tui, journal-ledger]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-10: the ledger fragment form and /operations/secrets; 05-07: the Operations section and its page shape"
provides:
  - "/operations/tui, in the sidebar, the section index, urls.manifest and llms.txt"
  - "journal-ledger/tui.md: twenty more of 100 ledger lines"
  - "a list of TUI defects found while writing the page"
affects: [05-21, 05-23]

actuals:
  tokens: 117000
  basis: touched
  tasks: 2
  commits: 2
plan_head_before: 7ee00e00ebe4c6313a585926302be285cb3e9673
plan_head_after: cd3b4b97ce3d7c20b76628122d2b728c4a809405

tech-stack:
  added: []
  patterns: []

key-files:
  created:
    - apps/docs/content/operations/tui.md
    - .planning/phases/05-canonical-source-of-truth/journal-ledger/tui.md
  modified:
    - apps/docs/content/operations/index.md
    - apps/docs/content/operations/_meta.js
    - apps/docs/urls.manifest

key-decisions:
  - "The page opens with four warnings, among them that a client named ca or server overwrites the daemon's certificate files"
  - "The page calls the Read-Only Monitoring template one that grants nothing and the Default template's on-screen text wrong"
  - "Twenty screen headings, one per screen constant in tui/model.go, named as the TUI names each screen"

patterns-established: []

requirements-completed: [DOCS-07, DOCS-08]

coverage:
  - id: D1
    description: "Using the TUI: Start the TUI, one section per screen, Keys"
    requirement: "DOCS-08"
    verification:
      - kind: manual_procedural
        ref: "throwaway go test (-overlay, not committed) driving the TUI model against a scratch gaia dev daemon from this tree, and one launch of the built binary in a pseudo terminal"
        status: pass
    human_judgment: true
    rationale: "Prose checked against code and one live session; no committed test keeps it in step with apps/gaia/tui, and some statements were only read in code"
  - id: D2
    description: "Page in the Operations index and navigation, in the order of the UI-SPEC, in the URL manifest"
    requirement: "DOCS-08"
    verification:
      - kind: integration
        ref: "npm --prefix apps/docs run build (67 published URLs match urls.manifest), npm --prefix apps/docs test (692 pass, 2 skipped), the plan's node order check"
        status: pass
    human_judgment: false
  - id: D3
    description: "Ledger lines for the twenty TUI files of the journal"
    requirement: "DOCS-07"
    verification:
      - kind: other
        ref: "the plan's node check: each of the twenty files has exactly one line with a valid outcome"
        status: pass
    human_judgment: true
    rationale: "Whether each outcome and reason is right is what the user approves before the journal is deleted (D-09)"

duration: about 15min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 12: Using the TUI Summary

**The site now has `/operations/tui`, written from the TUI's code and a live session, and the Operations section lists its four topics; writing it turned up a TUI action that destroys the CA key.**

## Performance

- **Duration:** about 15 min
- **Completed:** 2026-12-29T03:23Z
- **Tasks:** 2 of 2
- **Files:** 5, plus this summary

## Accomplishments

- Using the TUI: how to start it, what each screen does and shows when the daemon is locked or offline, what each destructive action loses, and the keys
- Operations index and navigation: Overview, Install and verify, Working with secrets, Using the TUI, Audit logging
- Ledger lines for the twenty TUI files: 4 moved, 4 covered, 12 dropped

## Task Commits

1. **Task 1: twenty TUI files of the journal** - `97bdd22` (docs)
2. **Task 2: Using the TUI** - `cd3b4b9` (docs)

## Screens

The page has a heading for each of the 20 screen constants: Splash, Main Menu, Unlock Gaia, Data, Add Record, Records (`listRecords`), Access, Certificates, Create Certificates, Register Client, Registered Clients (`listClients`), Policies, Select Client, All Policies (`listPolicies`), Policy, Create Policy, Edit Policy, Delete Policy, Export Policy, Settings.

## Defects found in the TUI (not fixed)

This plan changes documentation only. The page describes each of these as it behaves today, so a fix has to change the page too.

| # | Severity | Defect | How seen |
|---|----------|--------|----------|
| 1 | critical | **Register Client** with the name `ca` overwrites `ca.crt` and `ca.key` with the client's certificate and key; the CA private key is gone and the next TUI connection fails the handshake. The name `server` overwrites `server.crt` and `server.key`; after a restart `gaia status` fails on the certificate. Both names pass validation and are not in `reservedClientNames`; `registerClientCmd` (`tui/messages.go`) writes into the certificates directory without looking | run on scratch daemons |
| 2 | high | Editing a record puts its value in a one-line input. Pressing Enter on an unchanged multi-line value saved it with line breaks and tabs as spaces | run |
| 3 | high | **Create New Policy** replaces the client's policy without a question | run |
| 4 | medium | Policy editor: Esc with a path and no capability leaves an invalid rule that cannot be removed, so the editor can never save; the only way out is Ctrl+C. There is no cancel key in the rule step | run |
| 5 | medium | Templates: **Read-Only Monitoring** writes `*/production/*`, which grants nothing; the **Default** text says full access, the rules give `read` and `list` | rules read back with `gaia policy get` |
| 6 | medium | **Registered Clients** shows revoked clients like active ones (`ListClients` sends no status) | read in code; no client was revoked |
| 7 | medium | If Register Client cannot write the files, the client is registered and its key is lost | read in code |
| 8 | low | Records: Enter while typing a filter opens the editor, although the help bar says "apply" | run |
| 9 | low | **Create Certificates** a second time in one session submits the old answers at once | run |
| 10 | low | A policy can be saved for `common`, which then cannot be opened, edited, deleted or exported | run |
| 11 | low | From **View Policy**, `b` lands on an empty policy list | run |

Whether `gaia clients register ca -o <certificates directory>` on the CLI does the same as defect 1 was **not checked**.

## Stale statements elsewhere

- The root README says record values are masked by default in the TUI. They are shown in clear (`list_records.go`, `updateDetailView`). 05-23 reduces that README.
- `CLAUDE.md` lists `gaia secrets add/get/delete/list`. The CLI has `secrets export` and `secrets import` only.

## Decisions Made

See `key-decisions`. No `deferred-items.md` entry was written: the plan does not list that file.

## Deviations from Plan

- The bullet for `/operations/secrets` in `operations/index.md` now also names import, export and `gaia exec` (asked for by the orchestrator; 05-11 writes those sections in its own worktree).
- The advisor tool answered that it was rate-limited, so no second review ran.

**Total deviations:** none under Rules 1-4.

## Issues Encountered

None in the plan's own checks. The docs build failed once, as expected, until `urls:update` added the new URL.

## Not exercised

- No record was deleted and no client revoked: the delete dialog was opened and left with Esc, and what happens on `y` is from the code.
- Saving a changed setting was not run; the Settings screen, its edit dialog and a read-only reason were.
- The terminal size limit, the splash skip and `REDUCE_MOTION` are from the code.

## User Setup Required

None.

## Next Phase Readiness

The orchestrator should log the defects above, the first one before anything else. The journal was only read.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

Both created files exist, both task commits are on this branch, and `uat.classify-coverage` reports no error.
