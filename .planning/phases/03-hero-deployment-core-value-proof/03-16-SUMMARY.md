---
phase: 03-hero-deployment-core-value-proof
plan: 16
subsystem: docs
tags: [docs, guide-runner, node-test, ci, github-actions, compose, heredoc]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "Plan 01 runner (run-guide.mjs, extract-commands.mjs), quickstart spec, release.yaml, make guide-binary"
provides:
  - "Tests pinning the runner's block rules, spec schema and the DOCS-02 ordering, empty and adjacency edges"
  - "Release pin test: every guide's VERSION= and Gaia <version> equals release.yaml; guide-binary reads release.yaml"
  - "gaia-linux download key, --linux-binary, resolveLinuxBinary"
  - "Spec key assets, heredocPayloads and a byte-equality test against repository files"
  - "Per-run COMPOSE_PROJECT_NAME via guideEnv"
  - "CI guides-list and guides matrix jobs; README Runnable guides section"
affects: [03-07, 03-09, 03-10, 03-11, 03-12, 03-13]

actuals:
  tokens: 10450
  tasks: 3
  commits: 5
plan_head_before: f4d43bf38d407854ee4d9c83a19026d08a535412
plan_head_after: ad6aff214b46fe6343c72a80edd72ba8586f73f3

tech-stack:
  added: []
  patterns:
    - "Pure helper tested on good and bad input first, repo-wide assertion second (pins.test.mjs shape)"
    - "Spec name reaches CI only through an env entry quoted as a shell variable"
    - "Runner test seams are options (guidesDir, platform, linuxBinary), not mocks"

key-files:
  created:
    - apps/docs/test/extract-commands.test.mjs
    - apps/docs/test/release-pin.test.mjs
    - apps/docs/test/heredoc-assets.test.mjs
  modified:
    - apps/docs/scripts/lib/extract-commands.mjs
    - apps/docs/scripts/run-guide.mjs
    - .github/workflows/ci.yml
    - apps/docs/README.md

key-decisions:
  - "A download step demands --binary only when it carries the gaia key; a gaia-linux or ansible-only step does not"
  - "heredocPayloads throws on an unclosed heredoc rather than returning a truncated payload"
  - "parseRequires throws on none mixed with other items; validateBlock reports it as file:line"

patterns-established:
  - "assetProblems(...) lives in the test, not the runner: byte-equality is a repository check, not a run-time gate"

requirements-completed: [DOCS-02, DOCS-04]

coverage:
  - id: D1
    description: "Block rules, spec schema and the DOCS-02 ordering, empty and adjacency edges are each guarded by a test"
    requirement: DOCS-02
    verification:
      - kind: unit
        ref: "apps/docs/test/extract-commands.test.mjs (chainProblems, runnableBlocks, validateBlock, parseRequires, validateSpec, adjacency: LEAK)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Every guide's pinned version equals the release.yaml tag, and the guide-binary recipe reads release.yaml"
    requirement: DOCS-02
    verification:
      - kind: unit
        ref: "apps/docs/test/release-pin.test.mjs"
        status: pass
    human_judgment: false
  - id: D3
    description: "gaia-linux download key with --linux-binary (defaults to --binary on Linux); missing one fails naming the flag"
    requirement: DOCS-04
    verification:
      - kind: unit
        ref: "apps/docs/test/extract-commands.test.mjs#a gaia-linux download key copies the Linux binary; without one the run fails naming --linux-binary"
        status: pass
    human_judgment: false
  - id: D4
    description: "Spec assets: guide heredocs held byte-equal to repository files (unwritten, doubly written, one byte off, missing file all fail)"
    requirement: DOCS-04
    verification:
      - kind: unit
        ref: "apps/docs/test/heredoc-assets.test.mjs"
        status: pass
    human_judgment: false
  - id: D5
    description: "Every guide run sets COMPOSE_PROJECT_NAME=gaia-guide-<spec>-<hex> in the child environment"
    requirement: DOCS-04
    verification:
      - kind: unit
        ref: "apps/docs/test/extract-commands.test.mjs#every guide run sees its own COMPOSE_PROJECT_NAME, never the developer one"
        status: pass
    human_judgment: false
  - id: D6
    description: "CI runs every spec in apps/docs/data/guides as its own matrix job with a binary built from the commit under test"
    requirement: DOCS-02
    verification:
      - kind: other
        ref: "node -e (yaml parse of ci.yml: jobs guides-list and guides exist, guides has contents: read, spec name not interpolated into the script)"
        status: pass
    human_judgment: true
    rationale: "The workflow was parsed and its shape checked, but it has not run on GitHub Actions; the first push exercises the matrix for real."
  - id: D7
    description: "Runnable guides section of the docs README and the two new CI jobs documented"
    requirement: DOCS-02
    verification:
      - kind: other
        ref: "grep '^## Runnable guides' and 'gaia-linux' in apps/docs/README.md"
        status: pass
    human_judgment: true
    rationale: "Prose accuracy and completeness is a reader judgment; only the section's presence is machine-checked."

duration: 70min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 16: Runner tests, Linux binary, heredoc assets and the CI matrix Summary

**The guide runner now has tests that fail on regression of its block rules and DOCS-02 edges, a release-tag pin, a `gaia-linux` download key, spec `assets` held byte-equal to repository files, a per-run `COMPOSE_PROJECT_NAME`, and a CI matrix that runs every spec in `apps/docs/data/guides/` on its own job.**

## Performance

- **Duration:** about 70 min
- **Tasks:** 3 (Tasks 1 and 2 followed RED then GREEN; Task 3 is a plain auto task)
- **Files modified:** 7 (3 created, 4 modified); 931 insertions, 27 deletions
- **Docs test suite:** 258 tests, all passing (`npm --prefix apps/docs test`)

## Accomplishments

- `extract-commands.test.mjs` pins Plan 01's rules (`cd` and `# Requires:` lines, download marker keys, spec schema) and the three DOCS-02 edges. Ordering: source-line order through a nested list, a `text` block separated by prose not bound, `.mdx` rejected. Empty: `chainProblems` names the file for a page with no `sh` block or a last block with no expected output. Adjacency: a fixture page whose block 1 runs `export LEAK=1` and block 2 prints `${LEAK:-unset}` ends `PASS adjacency-fixture` through the real runner with `--specs-dir`.
- `release-pin.test.mjs` enumerates specs through `loadSpecs` (no second list of pages) and compares every `VERSION=` assignment in a download block and every `Gaia <version>` expected line with the `release.yaml` tag without its `v`. It also checks the tag shape and that the `guide-binary` recipe still reads `apps/docs/data/release.yaml`.
- `gaia-linux` is an accepted download key. `--linux-binary` feeds `resolveLinuxBinary` (explicit value, else `--binary` on a Linux host, else none); a page that needs it with none fails `page needs a Linux binary; pass --linux-binary`.
- Specs may carry `assets`. `heredocPayloads(block)` returns each `cat > <target> <<'EOF'` payload byte-exact with the target resolved against the `cd` line; `heredoc-assets.test.mjs` fails for a target never written, written twice, one byte off, or backed by a missing file. The repo-wide assertion passes today on zero specs and reports `checked 0 of 1 specs that declare assets`.
- `guideEnv` gives every run `COMPOSE_PROJECT_NAME=gaia-guide-<spec>-<8 hex>`, overriding any developer value, so a spec's teardown can reach only the run's own Compose project.
- CI: `guides-list` (`--list --json` into the job output `specs`) and `guides` (matrix, `fail-fast: false`, 30 min, `contents: read`, no persisted credentials, spec name only via `env: GUIDE`).
- README: a "Runnable guides" section (block rules, download keys, expected-output rule, spec keys, heredoc byte-equality, release pin, per-run Compose project, commands) and the two jobs in the CI section.

## Task Commits

1. **Task 1 RED:** `1209fa0` (test) failing tests for block rules, DOCS-02 edges and release pin
2. **Task 1 GREEN:** `48cd53f` (feat) `chainProblems`, `loadSpecs`, `--specs-dir`
3. **Task 2 RED:** `0da8e6e` (test) failing tests for `gaia-linux`, heredoc assets and per-run Compose project
4. **Task 2 GREEN:** `1466644` (feat) `gaia-linux`, `assets`, `heredocPayloads`, `guideEnv`, `resolveLinuxBinary`, `--linux-binary`
5. **Task 3:** `ad6aff2` (ci) guides matrix and README

**Plan metadata:** the commit that adds this file (docs: complete plan).

## TDD Gate Compliance

Both TDD tasks ran RED, then GREEN; no REFACTOR commit was needed.

- **Task 1 RED:** `node --test` over `extract-commands.test.mjs` and `release-pin.test.mjs`: 29 tests, 21 pass, 8 fail (`chainProblems` x4, contradictory `Requires` line, `parseRequires none, curl`, adjacency, release pin through `loadSpecs`). Target test `chainProblems: a valid chain yields no problems` failed with `TypeError: lib.chainProblems is not a function`. `gsd_run check tdd-red-evidence` returned `RED_EVIDENCE_OK`. Semantic assessment: the target ran and failed on the planned call; nothing was failing for a load or syntax reason (tests import the library as a namespace so a missing export is an assertion-time failure, not a load failure).
- **Task 2 RED:** 40 tests, 26 pass, 14 fail (`gaia-linux` key, `assets` accept, `resolveLinuxBinary`, `guideEnv`, the two runner fixtures, all `heredocPayloads` and asset tests). Target `heredocPayloads returns each quoted-delimiter heredoc ...` failed with `TypeError: lib.heredocPayloads is not a function`. `RED_EVIDENCE_OK`. Same semantic assessment.
- Gate order: `test(03-16)` `1209fa0` precedes `feat(03-16)` `48cd53f`; `test(03-16)` `0da8e6e` precedes `feat(03-16)` `1466644`.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] CI builds with environment GOOS/GOARCH, not make variables**
- **Found during:** Task 3
- **Issue:** The plan writes `make guide-binary GOOS=linux GOARCH=amd64`, but the Makefile derives `GUIDE_GOOS` from `$(shell go env GOOS)`. A make command-line variable reaches a `$(shell)` call only on newer GNU make versions, so the binary name could silently differ from `bin/guide/gaia-linux-amd64`.
- **Fix:** The step runs `GOOS=linux GOARCH=amd64 make guide-binary`; an environment variable is seen by both the `$(shell)` call and the recipe. `make -n` confirms `bin/guide/gaia-linux-amd64`.
- **Files modified:** `.github/workflows/ci.yml`
- **Commit:** `ad6aff2`

**2. [Rule 1 - Bug] A download step demanded `--binary` even when it carried no `gaia` key**
- **Found during:** Task 2
- **Issue:** Plan 01 required `--binary` whenever any block had a download step. A page with only `gaia-linux` or `ansible` markers (Plan 12's shape) would have been refused for a binary it never copies.
- **Fix:** `--binary` is required only when a marker carries `gaia`; `gaia-linux` is checked against `resolveLinuxBinary`. The quickstart still ends `PASS quickstart`.
- **Files modified:** `apps/docs/scripts/run-guide.mjs`
- **Commit:** `1466644`

**3. [Rule 2 - Missing critical] `validateBlock` reports a contradictory `# Requires:` line**
- **Found during:** Task 1
- **Issue:** Making `parseRequires` throw on `none, curl` (per the plan) would otherwise surface as a runner crash mid-run instead of a pre-flight `file:line` error.
- **Fix:** `validateBlock` catches the error and reports it with the block's `file:line`.
- **Files modified:** `apps/docs/scripts/lib/extract-commands.mjs`
- **Commit:** `48cd53f`

**4. [Rule 2 - Missing critical] An unclosed heredoc throws**
- **Found during:** Task 2
- **Issue:** The plan specifies the payload of every closed heredoc; an unclosed one would yield a payload that silently ends at the block's end and could equal a truncated repository file.
- **Fix:** `heredocPayloads` throws naming `file:line` and the missing delimiter; a test covers it.
- **Commit:** `1466644`

**Total deviations:** 4 auto-fixed (1 blocking, 1 bug, 2 missing-critical). **Impact:** none on scope; each tightens a behavior the plan already required.

## Authentication Gates

None.

## Issues Encountered

- The `Read` tool and shell output in this environment were intermittently condensed by the context-mode layer, so large files were read in line-range slices. No effect on the work.
- A scripted edit replaced a comment anchor that also occurred in the test file's header, corrupting the Task 2 test file before it was committed. It was caught on inspection, the file was restored from the RED commit, and the additions were reapplied against a unique anchor. The committed history is unaffected.

## Known Stubs

None. The heredoc-assets repo-wide assertion passing on zero specs is intended: Plan 07's Compose spec is the first spec with `assets`.

## Threat Flags

None. The `guides` job executes committed page content on a runner (T-03-01); it is covered by the plan's threat model and mitigated as written: `contents: read`, `persist-credentials: false`, no secrets, spec name only through `env: GUIDE`. T-03-17 is mitigated by `guideEnv`; the runner issues no prune or removal command of its own.

## Verification Run

- `node --test` over the three new test files: 45 tests, 45 pass.
- `npm --prefix apps/docs test`: 258 pass, 0 fail.
- `make guide-binary` then `node apps/docs/scripts/run-guide.mjs quickstart --binary bin/guide/gaia-darwin-arm64` ended `PASS quickstart`.
- The workflow parses with `guides-list` and `guides` alongside the existing eight jobs; the `guides` job has `contents: read` and no `${{` in any `run-guide.mjs` script line.
- Not run here: the matrix on GitHub Actions itself.

## Next Phase Readiness

Plan 07's Compose guide can use `gaia-linux`, `assets` and the per-run Compose project name immediately. Plan 11 adds the `tee` heredoc form to `heredocPayloads`. Any spec added under `apps/docs/data/guides/` enters CI with no workflow edit.

## Self-Check: PASSED
