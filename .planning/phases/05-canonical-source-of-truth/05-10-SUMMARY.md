---
phase: 05-canonical-source-of-truth
plan: 10
subsystem: docs
tags: [nextra, operations, policy, authorization, journal-ledger]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-07: the Operations section, its page order and page shape"
provides:
  - "/operations/secrets with a complete Policies section, in the sidebar, the section index, urls.manifest and llms.txt"
  - "journal-ledger/policy.md: ten of 100 ledger lines, in the format the other six batches follow"
affects: [05-11, 05-12, 05-21, 05-23]

actuals:
  tokens: 47000
  basis: touched
  tasks: 2
  commits: 3
plan_head_before: e6122311807cbfbc4b066d9ad2befb6acb5d8eca
plan_head_after: d8ed9ff6aed540f052a6f02a241dd5e742255245

tech-stack:
  added: []
  patterns:
    - "A ledger fragment is one table: File, Outcome, Page, Reason, one row per journal file, sorted by name"

key-files:
  created:
    - apps/docs/content/operations/secrets.md
    - .planning/phases/05-canonical-source-of-truth/journal-ledger/policy.md
  modified:
    - apps/docs/content/operations/index.md
    - apps/docs/content/operations/_meta.js
    - apps/docs/urls.manifest

key-decisions:
  - "The example policy is the one the integration guides use: read and list on my-app/production/*, nothing else"
  - "The page states that write and delete grant nothing today, and that a rule cannot open another client's secrets except for a namespace named like its owner"
  - "The page lists rule paths that match nothing, among them */production/* and */*, because the daemon accepts them without a message"

patterns-established: []

requirements-completed: [DOCS-07, DOCS-08]

coverage:
  - id: D1
    description: "Policies section: what a policy is, capabilities, path matching, common, other clients, set and read back, registration, testing, refused reads"
    requirement: "DOCS-08"
    verification:
      - kind: manual_procedural
        ref: "scratch daemon from this tree: the page's policy validated, set and read back, pattern matrix, capability, common, other-client, no-policy and refusal cases"
        status: pass
    human_judgment: true
    rationale: "Prose about authorization, checked against the code and live runs; no committed test keeps it in step with apps/gaia/policy, and the TUI export sentence was only read in code"
  - id: D2
    description: "Page in the Operations index and navigation, the URL manifest and llms.txt"
    requirement: "DOCS-08"
    verification:
      - kind: integration
        ref: "npm --prefix apps/docs run build (66 published URLs match urls.manifest) and npm --prefix apps/docs test (656 pass, 2 skipped)"
        status: pass
    human_judgment: false
  - id: D3
    description: "Ledger lines for the ten policy files of the journal"
    requirement: "DOCS-07"
    verification:
      - kind: other
        ref: "the plan's node check: each of the ten files has exactly one line with a valid outcome"
        status: pass
    human_judgment: true
    rationale: "Whether each outcome and reason is right is what the user approves before the journal is deleted (D-09)"

duration: about 20min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 10: Working with secrets, the Policies section Summary

**The site now has `/operations/secrets`, which shows a one-rule policy proven on a scratch daemon and states which rule paths grant nothing, and the first journal ledger fragment.**

## Performance

- **Duration:** about 20 min
- **Started:** about 2026-12-29T02:30Z (not recorded at the start; the first scratch file is from 02:33:56Z)
- **Completed:** 2026-12-29T02:48Z
- **Tasks:** 2 of 2
- **Files:** 5, plus this summary

## Accomplishments

- Policies section of Working with secrets, linked from the Operations index
- Ledger lines for the ten policy files: 4 moved, 6 dropped

## Task Commits

1. **Task 1: ten policy files of the journal** - `f2ed0c6` (docs)
2. **Task 2: Working with secrets, Policies** - `99ca75b` (docs), `d8ed9ff` (fix: how to test a policy, what a refusal logs)

## The page's policy on a scratch daemon

`run.sh` extracted the first `json` block of the page and ran it (`gaia dev`, own port, own directory, a Go client probe with each client's bundle):

```text
$ gaia policy validate my-app-policy.json
✔ Policy is valid
$ gaia policy set my-app my-app-policy.json
✔ Policy set successfully for client 'my-app'
  Rules: 1
$ gaia policy get my-app
  Path: my-app/production/*
  Capabilities: [read list]

GetSecret production database_url -> OK
GetSecret staging database_url    -> PermissionDenied: client my-app cannot read my-app/staging/database_url
GetSecret production nope         -> NotFound: secret not found: my-app/production/nope
GetSecret staging nope            -> PermissionDenied
GetSecret common log_level        -> PermissionDenied: client my-app cannot read common/common/log_level
ListSecrets                       -> [production/database_url]
```

Also seen live:

- **Allow** `my-app/production/database_url`: `my-app/production/*`, the exact path, `my-app/*`, `my-app/*/database_url`, `*/production/database_url`, `my-app/production/data*`, `my-app/prod*/database_url`.
- **Deny:** `my-app/production`, `my-app`, `production/*`, `*`, `*/*`, `*/production/*`, `my-app/*/*`, `*/*/*`, `my-app/prod*`, `my-app*`, `my-app/*/data*`.
- `list` alone, and `write` plus `delete`, read and list nothing. `read` alone reads, lists nothing, and fails `gaia doctor`'s `policy.access`.
- Shared secrets: only namespace `common` is reachable by `GetSecret`; others come back from a listing; an own namespace hides the shared one of the same name.
- A rule for another client's `production` grants nothing; `user-service/user-service/*` reads with `GetSecret` and is not listed.
- `policy set` accepts a name nobody registered, and registering it replaces that policy. A name mismatch and a missing `client_name` are refused.
- `clients register --policy` with a refused file exits 1 and leaves the client with the default policy.
- A refused `GetSecret` added no daemon log line; an allowed one added `secret accessed`.

Read in code, not run: the TUI's Export Policy JSON (`tui/policy.go`, `update_policy.go`), that the admin API checks no policy, and the message a `GetSecret` without any policy returns (the Go client fails earlier, at its connect listing). Taken from 05-07: refused calls are in the audit log. The Compose sentence comes from the guide and was not run.

## Journal claims the code contradicts

1. The default policy gives full access to the client's own namespace. It grants `read` and `list`.
2. A client named `gaia` bypasses policy checks. There is no such exception and the name is reserved.
3. `AddSecret` and `DeleteSecret` check `write` and `delete`. No call checks either capability.
4. Rules for other clients' namespaces give cross-service access. They grant nothing, except for a namespace named like its owner.
5. `*/production/*`, `*/monitoring/*`, `*/development/*` and `*/*` reach across clients. They match nothing.
6. A path may be `client/namespace`. Reads are checked on three parts.
7. `gaia policy set` accepts inline JSON. It takes a file.
8. Policy files may be YAML. Only JSON is read.
9. `gaia policy get` to a file, then `set`, restores a policy. `get` prints text.
10. Path format is checked before a policy is stored. It is not.
11. Clients that predate policies keep full access. A client without a policy is refused.
12. Every check is logged as a "policy check" line. No such line exists.
13. Only the `gaia` client manages policies. Any admin certificate does.
14. `gaia exec` has a `--client-cert` flag. It does not.

## Ledger format, for the six later batches

`journal-ledger/<batch>.md`: a `# Journal ledger: <batch>` heading, then one table with the header `| File | Outcome | Page | Reason |`. One row per journal file, sorted by file name, the name in a code span. Outcome is `moved`, `covered` or `dropped`; Page is a site URL, or `-` for dropped; Reason is one sentence in new words that says what the file was and why it ends there.

`POLICY_PHASE4_COMPLETE.md` is `moved` on one fact only, the TUI's JSON export, which was checked in code and not run.

## Findings outside this plan's files

Not edited, and not added to `deferred-items.md`, which parallel plans also write.

- `content/concepts.md` says `*` matches any value in its position, and suggests a policy can open another client's namespace. The new page contradicts both.
- `gaia policy validate --help` claims "Path format correctness", and `/reference/cli/policy-validate` repeats it. No path is checked.
- The `gaia policy set --help` example grants `write` and `delete`, which do nothing.
- The TUI's read-only template (`*/production/*`) grants nothing. Its microservices template grants `write` and `delete`.
- `examples/policy-readonly.json` grants nothing, and the cross-client rules in the other `examples/policy-*.json` files grant nothing.
- The README shows `production` and `staging` under `common`. `GetSecret` cannot reach them.
- The daemon stores a policy for any name and any path without a warning.

## Decisions Made

The three in the frontmatter. The page also has two points the plan did not list: other clients' secrets, and the TUI export as the way to get a stored policy back as a file.

## Deviations from Plan

None in scope or files. The first page commit lacked the testing part of the first must-have and overstated two points; `d8ed9ff` fixed this before the summary.

## Issues Encountered

- The first build fails until the new URL is in the manifest, as expected; `urls:update` added one line.
- No served-site check: the docs container and port belong to 05-06 and 05-27.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

- 05-11 adds `## Import and export` and `## Run a command with secrets` to the page. The title fits them; the opening sentence, the `description` and the index bullet speak of policies only. `gaia exec` needs `read` and `list`.
- DOCS-07 and DOCS-08 are shared with later plans and are not finished by this one. `STATE.md`, `ROADMAP.md` and `REQUIREMENTS.md` were not touched.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

The created files exist, the three commits are ancestors of HEAD, and the coverage block classifies with no errors and no missing block.
