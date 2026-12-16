---
phase: 02-docs-site-drift-proof-reference
plan: 03
subsystem: docs
tags: [cobra, docgen, nextra, github-alert, dev-only-marker]

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 01 docgen section and RootCommand; Plan 10 agent-surface build script; Plan 11 docs container"
provides:
  - "internal/docmeta.AnnotationDevOnly shared by cmd and docgen"
  - "dev-only annotations on gaia dev and on start --unsafe/--ephemeral/--dir, init/setup/rotate-password --unsafe"
  - "devOnlyMarker / renderDevOnlyMarker: the one dev-only marker renderer (alert form, R3), reused by Plans 14 and 16"
  - ".md siblings without alert syntax (opener dropped in flatten)"
affects: [02-16, 02-14, 02-07]

actuals:
  tokens: 5100
  tasks: 2
  commits: 4
plan_head_before: 8fd681f02af536024d1bd6dfac6be123e518392d
plan_head_after: f768d2a7f5ff1dbdfe1dbb5ab7bf9a41b24fac09

tech-stack:
  added: []
  patterns:
    - "literal expected strings plus a committed expected-form constant (wantDevOnlyForm) so a form change takes two reviewed edits"
    - "annotation keys in a leaf package so cmd never imports the generator"

key-files:
  created:
    - apps/gaia/internal/docmeta/docmeta.go
    - apps/gaia/cmd/docs_export_test.go
    - apps/gaia/internal/docgen/cli_test.go
  modified:
    - apps/gaia/cmd/daemon.go
    - apps/gaia/cmd/init.go
    - apps/gaia/cmd/setup.go
    - apps/gaia/cmd/rotate.go
    - apps/gaia/cmd/dev.go
    - apps/gaia/internal/docgen/cli.go
    - apps/gaia/internal/docgen/docgen_test.go
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/content/reference/cli/dev.md
    - apps/docs/content/reference/cli/start.md
    - apps/docs/content/reference/cli/init.md
    - apps/docs/content/reference/cli/setup.md
    - apps/docs/content/reference/cli/rotate-password.md

key-decisions:
  - "R3 alert form shipped: the real docs build rendered the warning callout, so the fallback was not taken"
  - "mustAnnotateFlag helper in dev.go panics at init on a SetAnnotation error; each definition site is one line naming docmeta.AnnotationDevOnly"
  - "Marker sentence is generated: the command named whole when it is annotated, otherwise the annotated flags as code spans in name order"

patterns-established:
  - "Dev-only surfaces are declared where they are defined and rendered by exactly one helper"

requirements-completed: [REF-01]

duration: ~20min
completed: 2026-12-16
status: complete
---

# Phase 2 Plan 03: Dev-only marker Summary

**Dev-only CLI surfaces are annotated at their definitions in `apps/gaia/cmd` and rendered by one helper as a GitHub-alert blockquote, which a real docs build turned into the yellow warning callout; the `.md` siblings keep the same marker text with no alert syntax.**

## R3 outcome: the alert form shipped (no fallback)

`const devOnlyAlertOpener = "[!WARNING]"` in `cli.go`, and `const wantDevOnlyForm = "alert"` in `cli_test.go`.

Evidence from `make docs-generate` then `npm --prefix apps/docs run build` (exit 0, pinned `node_modules` from `npm ci --ignore-scripts`):

| Page | `<b>Warning</b>` | `nextra-callout` | `x:bg-yellow-50` |
|------|------------------|------------------|------------------|
| `out/reference/cli/dev.html` | 1 | 2 | 2 |
| `out/reference/cli/start.html` | 1 | 2 | 2 |
| `out/reference/cli/version.html` (control) | 0 | 0 | 0 |

`out/reference/cli/dev.md` and `start.md` contain 0 occurrences of `[!WARNING]` and exactly 1 line starting with `> **Local development only — not for production.** `. The committed `content/reference/cli/dev.md` and `start.md` each carry the opener line exactly once (1 and 1 against the alert declaration count of 1).

## Performance

- **Duration:** about 20 min (start time not recorded precisely)
- **Completed:** 2026-12-16T20:38Z
- **Tasks:** 2 (both TDD)
- **Files modified:** 16 (3 new)

## Accomplishments

- `internal/docmeta` leaf package with `AnnotationDevOnly`; `gaia dev` and `start --unsafe/--ephemeral/--dir`, `init --unsafe`, `setup --unsafe`, `rotate-password --unsafe` carry it. `TestDevOnlyAnnotations` fails when a new `unsafe`/`ephemeral` flag, the `start --dir` flag or the `dev` command lacks it, and its checker is itself tested on synthetic trees.
- `devOnlyMarker` / `renderDevOnlyMarker` in `cli.go` produce the marker; `renderCLIPage` places it after the summary paragraph and before `## Usage` with a blank line either side. Five pages gained it: dev, start, init, setup, rotate-password.
- `flatten(page)` in `build-agent-surface.mjs` drops the `> [!WARNING]` opener line (and the bare `>` after it) outside fenced code, so agents read the same marker text under either R3 outcome.
- `TestGenerate_NoRawMarkup` relaxed to allow a `>` that is the first byte of a line and nothing else. Checked by mutation: a mid-line unescaped `>` in the marker sentence still fails it on three pages (mutation reverted).
- Expected marker strings in `cli_test.go` are literals; `TestDevOnlyMarkerRendered` fails unless `wantDevOnlyForm` and `devOnlyAlertOpener` agree (naming both), so flipping either alone fails.

## Task Commits

1. **Task 1: dev-only annotations at the source** - RED `20c1e08` (test), GREEN `b98e902` (feat)
2. **Task 2: marker renderer, R3 confirmation, alert kept out of the agent copy** - RED `e1e8fb9` (test), GREEN `f768d2a` (feat)

## TDD Gate Compliance

Both tasks have a `test(02-03)` commit followed by a `feat(02-03)` commit.

- **RED, task 1:** `TestDevOnlyAnnotations` ran and failed in its two live-tree subtests (annotations absent); the eight synthetic-tree subtests passed. `gsd_run check tdd-red-evidence` returned `RED_EVIDENCE_OK` (`target_test_failed`, format `go-test`). Semantic assessment: the failure is the missing annotations, not a test defect. The RED commit also contains `docmeta.go` (one constant) because the test cannot compile without it; a compile failure is `build_failure`, not RED.
- **RED, task 2:** `TestDevOnlyMarker` (4 subtests) and `TestDevOnlyMarkerRendered` (5 page subtests) failed on their literal assertions against an empty-string `renderDevOnlyMarker` scaffold committed in `cli.go` with the real `devOnlyAlertOpener` constant (needed to compile); the control-page subtest passed. `RED_EVIDENCE_OK`.
- Evidence files live under the gitignored `.gsd/tdd-evidence/02-03/` and go away with the worktree; this section is the durable record.
- No refactor commits.

## Decisions Made

- Alert form shipped, see above.
- Marker sentences (asserted as literals in `cli_test.go`): `` `gaia dev` is for unsafe local development mode only; do not use it against a production daemon. `` for the command; `The flag(s) ... is/are for unsafe local development mode only; do not use it/them against a production daemon.` for flags, flags as code spans in name order.
- The flag annotation is applied through `mustAnnotateFlag` (in `dev.go`) rather than five open-coded `if err != nil { panic }` blocks; `daemon.go` still names `docmeta.AnnotationDevOnly` three times and `dev.go` once, matching the acceptance counts.
- `init`, `setup` and `rotate-password` also define a `--dir` flag described as "Working directory for unsafe mode". The plan annotates only `start --dir`, and `TestDevOnlyAnnotations` encodes that, so those three `--dir` flags are not annotated and their pages name only `--unsafe`. Left as the plan wrote it; flagging for Plan 16 or the author in case they should be marked too.

## Deviations from Plan

### Auto-fixed Issues

None for correctness. Two process notes:

**1. [Process] RED commits carry compile scaffolding**
- **Found during:** Task 1 and Task 2 RED
- **Issue:** a Go test naming a missing symbol is a build failure, which the RED classifier rejects as INVALID_RED.
- **Fix:** the Task 1 RED commit includes the one-constant `docmeta.go`; the Task 2 RED commit includes `devOnlyAlertOpener` and an empty `renderDevOnlyMarker` scaffold in `cli.go`.
- **Committed in:** `20c1e08`, `e1e8fb9`

**Total deviations:** 0 auto-fixed. **Impact:** none on scope.

## Verification

- Plan automated verify for Task 2 (generate twice with `diff -r`, `npm run build`, opener and marker counts keyed to the constant, callout markup on `dev.html`, none on `version.html`): exit 0.
- Task 1 verify (`TestDevOnlyAnnotations`, `TestEntryPointHelpSignposting`, `TestEntryPointFlagsUnchanged`, `go build ./...`): pass, the two existing tests unmodified.
- `go vet ./...` clean; `go test ./...` in `apps/gaia` all packages ok; `npm test` in `apps/docs` 24 of 24 pass.
- After the final commit `GOWORK=off make docs-generate && git status --porcelain` prints nothing.
- Pre-existing and untouched: `gofmt -l` lists `apps/gaia/cmd/certs.go` and `policy_test.go` (not edited here).

## Issues Encountered

None. `GOWORK=off` was needed for every Go and `make` invocation because the main checkout's untracked `go.work` does not list the worktree; no repository file was changed for that. `npm ci --ignore-scripts` was run once; `package.json` and the lockfile are unchanged.

## Known Stubs

None.

## Threat Flags

None. No new network, auth or file-access surface; T-02-10 is mitigated by the annotations, the single renderer and the literal-string tests.

## Next Phase Readiness

Plan 16 can insert its since line between the summary paragraph and the marker block (the marker is a self-contained block ending in a blank line) and adds its golden tests to `cli_test.go`; it inherits the alert form through `devOnlyMarker`. Plan 14 can call `devOnlyMarker(sentence)` for dev-only environment variables.

## Self-Check: PASSED

- Created files exist: `docmeta.go`, `docs_export_test.go`, `cli_test.go`.
- Commits `20c1e08`, `b98e902`, `e1e8fb9`, `f768d2a` are ancestors of HEAD.
- `git rev-list --count 8fd681f..HEAD` = 4 (measured from the on-disk ledger).
