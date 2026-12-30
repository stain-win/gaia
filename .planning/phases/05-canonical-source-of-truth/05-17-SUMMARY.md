---
phase: 05-canonical-source-of-truth
plan: 17
subsystem: docs
tags: [journal-ledger, client-libraries, integration-guides]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "the ledger format (05-10), the three client reference pages (05-14, 05-16) and the error rows (05-09)"
provides:
  - "The last ledger fragment: all 100 journal files are now listed exactly once"
  - "The three integration guides say to keep the certificate bundle out of the project folder"
affects: [journal-deletion]

actuals:
  tokens: 70806
  basis: touched
  tasks: 2
  commits: 2

commits: 2
plan_head_before: 2a82a366b3f9983166cd23ceebd54ad1a24c73e7
plan_head_after: 66e16b09964703612816d5e52990f42f7e011140

key-files:
  created:
    - .planning/phases/05-canonical-source-of-truth/journal-ledger/clients.md
  modified:
    - apps/docs/content/integrations/go.md
    - apps/docs/content/integrations/rust-actix.md
    - apps/docs/content/integrations/nextjs.md

key-decisions:
  - "One fact of the journal was missing from the site, the bundle staying out of the project; it went into all three guides, not only the Actix one, because all three examples build the same way"
  - "Retry with backoff, the lock check before a fetch and the list-then-fallback lookup were not migrated: they need removed methods or code the tested example does not have"
  - "No client page changed, so apps/docs/data/clients and the generated pages are as they were"

requirements-completed: [DOCS-07]

coverage:
  - id: D1
    description: "A ledger line for each of the eleven client files of the journal"
    requirement: "DOCS-07"
    verification:
      - kind: other
        ref: "the plan's Task 1 node check"
        status: pass
    human_judgment: true
    rationale: "Whether each outcome and reason is right is what the user approves before the journal is deleted (D-09)"
  - id: D2
    description: "The Go, Rust/Actix and Next.js guides say to keep the certificate bundle out of the project folder"
    requirement: "DOCS-07"
    verification:
      - kind: integration
        ref: "npm --prefix apps/docs run build and npm --prefix apps/docs test (785 pass, 2 skipped)"
        status: pass
    human_judgment: true
    rationale: "The build and tests hold the pages, not the sentence. It was checked by reading each example's Dockerfile, ignore files and compose.gaia.yaml"
  - id: D3
    description: "The seven ledger fragments list all 100 journal files exactly once"
    requirement: "DOCS-07"
    verification:
      - kind: other
        ref: "one-off script comparing find -type f of the journal with the rows of journal-ledger/*.md"
        status: pass
    human_judgment: false

duration: about 8min
completed: 2026-12-30
status: complete
---

# Phase 5 Plan 17: Client files of the journal Summary

**The eleven client files of the journal have ledger lines, the three integration guides now say to keep the certificate bundle out of the project folder, and all 100 journal files are listed exactly once.**

## Performance

- **Duration:** about 8 min, not counting the reading of the workflow references
- **Completed:** 2026-12-30
- **Tasks:** 2 of 2
- **Files:** 4, plus this summary

## Accomplishments

- Ledger fragment `journal-ledger/clients.md`: 1 moved, 4 covered, 6 dropped. Nine of the eleven files name removed client methods, and each of those lines says so.
- One bullet in the "Use it in your own project" section of the Go, Rust/Actix and Next.js guides.
- All journal files accounted for across the seven fragments.

## Task Commits

1. **Task 1: eleven client files of the journal** - `5aef34f` (docs)
2. **Task 2: bundle advice in the three guides** - `66e16b0` (docs)

## The whole ledger

Output of a script that compares the files of the journal (`find -type f`) with the rows of the seven fragments:

```
journal files (find -type f): 100
fragments: clients 11, config-misc 22, exec-import 12, policy 10, release-ci 16, rust-build 9, tui 20
rows: 100 unique: 100
missing: []  unknown: []  duplicate: []
outcomes: moved 25, covered 21, dropped 54
bad rows: []
```

"Bad rows" covers an unknown outcome, `-` on anything but a dropped row, and a page that is not in `apps/docs/urls.manifest`.

## Journal claims the code contradicts

1. The CLI has commands to add and list secrets. `gaia secrets` has `import` and `export` only.
2. There are admin commands to list a client's namespaces and records, and a `daemon unlock` command. The CLI reference has none of them.
3. The JavaScript package is `@stain-win/gaia`. It is `@stain-win/gaia-client`.
4. The libraries accept TLS 1.2 and later as the security model. The daemon requires TLS 1.3 (`daemon_lifecycle.go`).
5. The libraries are published on every release. The library jobs run only when `libs/` changed.

## Deviations from Plan

None. No client page lacked a fact from the journal, so `apps/docs/data/clients/` and `apps/docs/content/reference/clients/` are unchanged.

## Issues Encountered

Found and not fixed, outside this plan's files:

| Severity | Finding | How seen |
| --- | --- | --- |
| low | No example's `.gitignore` or `.dockerignore` excludes a certificate bundle, and each `Dockerfile` has `COPY . .` in its build stage. A bundle put into the folder would enter the build context. The guides now warn; the files are unchanged, since the plan forbids changing `examples/` | read the three folders |
| low | `CLAUDE.md` lists `gaia secrets add, get, delete, list` and `gaia clients list`. The generated CLI reference has none of them | `apps/docs/content/reference/cli`, `apps/gaia/cmd/secrets.go` |

No skill holds the text this plan added, and no skill was edited.

## Verification

- Task 1 `<verify>`: exit 0.
- Task 2 `<verify>`: every clause ran and exit 0, with `GOWORK=off`, before the guide commit. No generated file changed.
- Build: 74 pages clean, 74 published URLs match the manifest. Docs tests: 785 pass, 0 fail, 2 skipped.
- No code sample was added.
- Not run: the guide runs, the docs container (05-20 owns it) and CI.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

The ledger is complete, so the user can review it before the journal is archived and deleted (D-06, D-09).

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-30*

## Self-Check: PASSED

The ledger fragment exists, both commits are ancestors of HEAD, and `uat.classify-coverage` read the coverage block with no errors.
