---
phase: 02-docs-site-drift-proof-reference
plan: 16
subsystem: docs
status: complete
tags: [cobra, docgen, since, inherited-flags, flag-mentions, golden-tests]

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 01 docgen cli section; Plan 03 docmeta leaf package and the dev-only marker; Plan 10 content gate"
provides:
  - "docmeta.FlagMentions: the one flag-mention scanner, with the argument-separator rule, shared by the cmd test and the generator"
  - "apps/docs/data/since.yaml: first-release table for all 33 command pages, backfilled from the real tag history"
  - "cli section: since line, Inherited flags table, flag-mention validator, since validation"
  - "golden, since, since-position, inherited, flag-mention, ordering, sensitivity, round-trip and page-set tests"
affects: [02-04, 02-14, 02-06]

actuals:
  tokens: 9300
  tasks: 2
  commits: 4
plan_head_before: c8169b1dc4457f718ecdfaf2deec680bc4b87764
plan_head_after: 98597b736bfdb413f8a4237a1035ac894e193eb8

tech-stack:
  added: []
  patterns:
    - "one scanner function in a leaf package so a cmd test and the generator cannot apply different rules"
    - "committed data table (since.yaml) the generator requires an entry in, both directions"
    - "golden files over a synthetic tree with hostile strings, rewritten only by -update"

key-files:
  created:
    - apps/gaia/internal/docmeta/docmeta_test.go
    - apps/docs/data/since.yaml
    - apps/gaia/internal/docgen/testdata/cli/ (7 golden pages)
  modified:
    - apps/gaia/internal/docmeta/docmeta.go
    - apps/gaia/cmd/daemon.go
    - apps/gaia/cmd/docs_export_test.go
    - apps/gaia/internal/docgen/cli.go
    - apps/gaia/internal/docgen/cli_test.go
    - apps/gaia/internal/docgen/docgen_test.go
    - apps/docs/content/reference/cli/ (all 33 pages regenerated)

key-decisions:
  - "Only the first bare -- on a line can be the separator: 'run it -- gaia exec -- --nope' still reports nope"
  - "An entry in since.yaml for a hidden command is rejected the same as one for a removed command (it has no page)"
  - "The flag-mention validator walks every command including hidden ones, the same set the cmd test walks, so the two checks stay identical"

requirements-completed: [REF-01, REF-04]

duration: ~45min
completed: 2026-12-16
---

# Phase 2 Plan 16: CLI reference completion Summary

**Every CLI page now states the release it first shipped in and lists inherited flags, and generation refuses any help text that cites a `--flag` no command defines, through one shared scanner.**

## What was built

- **Task 1 (TDD).** `docmeta.FlagMentions(text)` scans each line's fields for `--[A-Za-z][A-Za-z0-9-]*`. The only exemption is the argument separator: on a line where a field exactly `gaia` precedes the first field exactly `--`, what follows is child-program arguments and is skipped. No allow-list. `TestFlagMentions` (15 cases, including the four that must still report `nope`) and `TestHelpTextFlagMentions` (walks the live tree through that function) cover it. The `start` help example and the comment that quoted it now use `--port`. `cmd/exec.go` is unchanged; its `gaia exec -n production -- ./my-binary --flag value` example passes because of the separator rule.
- **Task 2 (TDD).** `cli.go` loads `<DocsDir>/data/since.yaml`, validates it against the non-hidden tree (missing entry, entry for a nonexistent or hidden command, value that is neither a tag nor `unreleased`, a missing file, a duplicate key), and renders the since line after the summary paragraph and before the dev-only marker and `## Usage`. `## Inherited flags` follows `## Flags` and is omitted when empty. `validateFlagMentions` runs before rendering and names the command path and token.
- Regenerated all 33 pages; a second `make docs-generate` is byte-identical.

## since.yaml backfill

Derived by building each of the 20 tags from `git tag --sort=v:refname` (including `v0.0.1-alpha1`..`alpha3`) with `git archive`, then walking each binary's command tree through `--help`. The earliest tag containing each command path is recorded, with no gaps after first appearance. The result matches the plan's backfill exactly (alpha: certs and its four subcommands, clients, clients register, init, lock, restart, secrets, secrets import, start, status, stop, unlock, version, and the root `gaia`; rc.6: policy and its five subcommands, secrets export; rc.7: exec; rc.9: setup, update; rc.10: rotate-password; rc.13: dev; `unreleased`: config, config paths, doctor). **Corrections against the backfill: none.** The root entry `gaia: v0.0.1-alpha` was not listed in the plan's backfill and was added because the plan requires one entry per page and the root has a page (`index`).

## Verification run

- `go test ./cmd/... ./internal/docgen/... ./internal/docmeta/... -count=1`: pass. `go vet ./...` and `go build ./...`: clean. The plan's pattern including `TestDevOnlyMarker`/`TestDevOnlyMarkerRendered` passes after the goldens were regenerated; those tests and the 02-03 literals (`devOnlyAlertOpener = "[!WARNING]"`, `wantDevOnlyForm = "alert"`) are unchanged.
- Both `awk` order checks (clients-register, dev) exit 0. `make docs-generate` twice then `diff -r` of `apps/docs/content`: identical. `git status --porcelain -- apps/docs` empty after the commit.
- `npm --prefix apps/docs ci --ignore-scripts`, `npm --prefix apps/docs run build` (34 `.md` siblings), and `npm --prefix apps/docs test` (24 pass): pass. `go.mod`, `go.sum`, `package.json` and the lockfile are unchanged.
- Go commands were run with `GOWORK=off` (the main checkout's untracked `go.work` does not list this worktree). No repository file was changed for that.

## Help-text tokens flagged by the shared scanner

Only the one the plan anticipated: `--grpc-port` in `start`'s `Long` and in the comment block (fixed to `--port`). Exec's `--flag` after the `gaia ... --` separator is exempt by rule. No unanticipated token was flagged.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Existing generate tests needed a since table**
- **Found during:** Task 2
- **Issue:** `docgen_test.go` renders the live tree and three synthetic trees with a temp or empty `DocsDir`; the new required table made them fail.
- **Fix:** `liveInputs` now takes `t` and copies the committed table into the temp docs dir; the three synthetic `TestCLISection_*` tests write a matching table. Assertions unchanged. `docgen_test.go` is not in the plan's `files_modified`.
- **Files modified:** `apps/gaia/internal/docgen/docgen_test.go`
- **Commit:** e9dcbda

**2. [Rule 1 - Bug, in my own test] Sensitivity test dropped a flag its own Long cited**
- **Found during:** Task 2
- **Issue:** dropping `--count` made the validator (correctly) reject the synthetic Long that cites it.
- **Fix:** the synthetic tree gained an uncited `--quiet` flag and the test drops that one.
- **Commit:** 98597b7

**3. [Scanner tightening] Only the first bare `--` decides**
- The plan's wording ("the first field that is exactly `--`") was implemented literally; a later `--` after a prose `--` does not become a separator. Added a test case.

None of the above changes behaviour the plan specified.

## Notes

- 02-03's executor flagged that `init`, `setup` and `rotate-password` define `--dir` described as "Working directory for unsafe mode" without a dev-only annotation. This plan does not touch it; it still stands.
- A coordinator background line asked for "the same pattern in the build and cross-build targets too". It was context copied into this agent, not part of this plan, and nothing in the plan maps to it; no Makefile build target was changed.
- Flagged assumption RESEARCH A7 stands: the `unreleased` flip at release time is manual and nothing enforces it.

## Known Stubs

None.

## Threat Flags

None. No new endpoint, auth path or file access beyond reading the committed `since.yaml`.

## Self-Check: PASSED

- Files exist: `apps/docs/data/since.yaml`, `apps/gaia/internal/docmeta/docmeta_test.go`, `apps/gaia/internal/docgen/testdata/cli/index.md`, `apps/gaia/internal/docgen/cli.go`.
- Commits exist: 70d46da, 74ba4ce, e9dcbda, 98597b7.
