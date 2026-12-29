---
phase: 05-canonical-source-of-truth
plan: 16
subsystem: docs
tags: [javascript, rust, api-snapshot, typescript-compiler, docgen, ci]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-02 (libs/rust/api.json), 05-14 (the clients section of the generator and the prose format), 05-28 (order of ci.yml changes)"
provides:
  - "libs/js/api.json: 19 public symbols of the entry point and of dist/gaiatest, kept current by a test"
  - "/reference/clients/rust (29 symbols) and /reference/clients/javascript (19 symbols)"
  - "CI steps that test libs/js and run the docs generator tests without the Go test cache"
affects: [05-24 README stubs, JavaScript release, error table]

actuals:
  tokens: 68600
  basis: touched
  tasks: 2
  commits: 6
commits: 6
plan_head_before: a2076d72fc011e6d1202b7ff8742d4333e9a2226
plan_head_after: d28085c3b9e093a9c157cff859d4d5823fa4340e

tech-stack:
  added: []
  patterns:
    - "The JavaScript snapshot is read from the declaration files the compiler emits, so private members and bodies never reach it"
    - "A symbol that is not importable from the entry point carries its import path as parent"

key-files:
  created:
    - libs/js/api.json
    - libs/js/src/api-snapshot.test.ts
    - apps/docs/data/clients/rust.md
    - apps/docs/data/clients/javascript.md
    - apps/docs/content/reference/clients/rust.md
    - apps/docs/content/reference/clients/javascript.md
  modified:
    - libs/js/src/index.ts
    - libs/js/src/gaiatest.ts
    - apps/gaia/internal/docgen/clients.go
    - apps/gaia/internal/docgen/clients_test.go
    - apps/docs/content/reference/clients/index.md
    - apps/docs/content/reference/clients/_meta.js
    - apps/docs/content/integrations/rust-actix.md
    - apps/docs/content/integrations/nextjs.md
    - apps/docs/urls.manifest
    - .github/workflows/ci.yml
    - apps/docs/test/ci-workflow.test.mjs

key-decisions:
  - "gaiatest symbols of the JavaScript snapshot have the parent @stain-win/gaia-client/dist/gaiatest, the only path that resolves in the published package"
  - "Rust gaiatest is left off the Rust page because the crate does not compile it (orchestrator default, not a user decision); declaring the module and updating the snapshot would add it later"
  - "The pages carry no code examples beyond the install command; they link the integration guides"

requirements-completed: [DOCS-09]

coverage:
  - id: D1
    description: "libs/js/api.json records the public JavaScript API, and a test fails when it differs from the sources"
    requirement: "DOCS-09"
    verification:
      - kind: unit
        ref: "libs/js/src/api-snapshot.test.ts"
        status: pass
      - kind: other
        ref: "temporary public method on GaiaClient, and a hand-edited signature in api.json: npm test failed both times"
        status: pass
    human_judgment: false
  - id: D2
    description: "CI installs and tests libs/js, and the workflow test fails when the step is removed, skipped or moved"
    requirement: "DOCS-09"
    verification:
      - kind: unit
        ref: "node --test apps/docs/test/ci-workflow.test.mjs"
        status: pass
    human_judgment: false
  - id: D3
    description: "The Rust and JavaScript pages have one heading and signature for every symbol of their snapshot, and the index lists all three libraries"
    requirement: "DOCS-09"
    verification:
      - kind: unit
        ref: "apps/gaia/internal/docgen/clients_test.go"
        status: pass
      - kind: integration
        ref: "make docs-check-drift, npm --prefix apps/docs run build, npm --prefix apps/docs test (773 pass, 2 skipped)"
        status: pass
    human_judgment: false
  - id: D4
    description: "The prose of the two pages is correct"
    requirement: "DOCS-09"
    verification: []
    human_judgment: true
    rationale: "Sentences were checked against the sources, the published packages and, for part of the JavaScript behaviour, a probe. No test holds them"
  - id: D5
    description: "At phone width tables and signatures scroll in their own boxes, and long symbol names wrap in headings and in the table of contents"
    verification:
      - kind: automated_ui
        ref: "headless Chrome on the built export at 390 px and 1440 px, one-off script"
        status: pass
    human_judgment: true
    rationale: "Measured once with a script that is not committed; no test holds the layout"
  - id: D6
    description: "Only the JavaScript test server is marked as not implemented; the Rust one is not on the site"
    requirement: "DOCS-09"
    verification: []
    human_judgment: true
    rationale: "The plan asks for the warning on both pages. The Rust part was dropped by the orchestrator's default"
  - id: D7
    description: "CI runs the docs generator tests without the Go test cache"
    verification:
      - kind: unit
        ref: "apps/docs/test/ci-workflow.test.mjs#CI runs the docs generator tests without the test cache"
        status: pass
    human_judgment: false

duration: 19min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 16: Rust and JavaScript Client Pages Summary

**`/reference/clients/rust` and `/reference/clients/javascript` are generated from each library's `api.json` and a prose file, and CI now tests `libs/js`, so a new public JavaScript symbol fails until the snapshot and the page list it.**

## Performance

- **Duration:** about 19 min
- **Started:** 2026-12-29T04:11Z
- **Completed:** 2026-12-29T04:29Z
- **Tasks:** 2 of 2
- **Files:** 17 changed, plus this summary

## Accomplishments

- `libs/js/api.json` lists 19 symbols. `LoadEnvOptions` is now exported from the entry point, because `loadEnv` uses it.
- `libs/js` is installed and tested in CI for the first time.
- The Rust and JavaScript pages are on the site, linked from their guides, with both addresses in the URL manifest.
- CI runs the docs generator tests uncached.

## Task Commits

1. **Task 1: snapshot of the JavaScript API, tested in CI** - `72ecf2d` (test), `17cb46d` (feat)
2. **Task 2: Rust and JavaScript pages** - `295a011` (test), `f4bc26b` (feat), `16ad185` (fix), `d28085c` (fix)

## Failing run for a new public method

A temporary `ping(): void` on `GaiaClient`, removed with `git checkout`:

```
libs/js/api.json does not match the public API of the package.
  Only in the sources:
    GaiaClient.ping (method): ping(): void // A probe that is not in the snapshot.
```

`close()` changed by hand to `close(force: boolean)` in `api.json` failed the same test.

## Published packages compared with `libs/`

| Library | Published | Difference from this tree |
| --- | --- | --- |
| npm `@stain-win/gaia-client` | 0.0.2 (`latest`) | built JavaScript and proto file equal before this plan; this tree also exports the type `LoadEnvOptions` |
| npm `@stain-win/gaia-client` | 0.1.0 (published 2025-11-03) | older than 0.0.2: no `listSecrets`, has `getCommonSecrets`, `getStatus`, `getNamespaces` |
| crates.io `gaia-client` | 0.0.2 | same hand-written API, message types and generated method names; tonic 0.11 instead of 0.14 |

The pages say which version each statement is about.

## Deviations from Plan

**1. [Rule 4 - decision taken by the orchestrator] The Task 2 `<verify>` command exits 1 as written**
- Every part of it passes except one clause: it requires `Not implemented: calling it returns an error.` on the Rust page too.
- The Rust page has no test server, because `lib.rs` does not declare `gaiatest`. A prose heading for it would be rejected, and the sentence was not placed elsewhere to satisfy the check.
- With that clause narrowed to the JavaScript page, the command exits 0.
- The Rust test server can be added later. That takes `mod gaiatest` in `lib.rs`, an updated `api.json`, the warning in `rust.md`, and a change to `TestClientsSection_CommittedPagesTellWhatDoesNotWork`, which refuses the word `gaiatest` on the Rust page.
- The must-have "the two test servers ... are marked" holds for one of the two.

**2. [Rule 3 - Blocking] Two comment changes in `libs/js/src/gaiatest.ts`** (not in the plan's list)
- `GaiaTestServerOptions` had no comment, so the file header would have become its description.
- "Path to the gaia binary" was quoted in a signature block, where the site's command check read it as the command `gaia binary`.
- **Committed in:** `17cb46d`, `16ad185`

**3. [Rule 2 - Missing critical] Uncached docs generator tests in CI**
- The page tests read `libs/` and `apps/docs`, outside the `apps/gaia` module. Seen locally: after `get_status` was added to `rust.md` by hand, `go test ./internal/docgen/...` printed `ok (cached)`, and with `-count=1` it failed.
- **Fix:** a step in the `test` job and a workflow test for it. `make test` itself still uses the cache.
- **Committed in:** `d28085c`

**4. Workflow mutation cases select the Next.js steps by folder**
- With two `npm test` steps, the old cases picked the JavaScript one. `the wrong folder` now moves the Next.js step to `proto`.

**Total deviations:** 4 (1 decision, 1 blocking, 1 missing functionality, 1 test adjustment).

## Issues Encountered

Found and not fixed, outside this plan:

| Severity | Finding | How seen |
| --- | --- | --- |
| medium | `GaiaTestServer.start` rejects with a message that sends the reader to the Go `gaiatest` package, which 05-14 found unusable; the header of `gaiatest.ts` shows the import `@stain-win/gaia-client/gaiatest`, which does not resolve | read the source; `require.resolve` on the published 0.0.2 |
| medium | Rust `load_env` calls `std::env::set_var` inside a runtime that has several threads by default. The page warns | `libs/rust/src/client.rs` |
| low | Neither client puts a deadline on a secret call, and the Rust client sets no connect timeout either. The pages say so | sources |
| low | `GaiaError` declares `SecretNotFound`, `ConfigError`, `DaemonLocked` and `DaemonOffline`, which the crate never returns; `libs/rust/README.md` matches on `DaemonOffline` | search of `libs/rust/src` |
| low | `libs/js/package.json` says version 0.1.0, a number npm already holds | `npm view` |

`libs/rust/README.md` and `libs/js/README.md` were not changed (05-24).

## TDD Gate Compliance

Each task has a `test` commit before its `feat` commit, and `check tdd-red-evidence` returned `RED_EVIDENCE_OK` for both. No REFACTOR commit.

| Task | Target test | Why it failed before the change |
| --- | --- | --- |
| 1 | CI runs the client libraries' and the reference apps' own tests and nothing can skip them | the job did not install or test `libs/js` |
| 2 | TestClientsSection_CommittedPagesShareTheirShape | only Go was a live language |

For Task 1 the classifier read the workflow test. The five Jest tests failed in the same commit against the stubbed extraction; Jest output is not a format it reads.

## Known Stubs

None added. `GaiaTestServer` in `libs/js` is an older stub, and its page says so.

## User Setup Required

None.

## Verification

- Task 1 `<verify>`: exit 0 on the final state.
- Task 2 `<verify>`: exit 1 as written (deviation 1); exit 0 with the last check narrowed.
- `libs/js` `npm run lint`, `go vet` and `golangci-lint run ./internal/docgen/...` (0 issues) passed.
- `cargo test --locked` in `libs/rust` passed (2 integration tests are ignored), as did the 13 tests of `examples/nextjs`.
- `urls:check-base -- a2076d7`: 71 URLs match the manifest and none was removed.
- A throwaway test, removed afterwards, confirmed that `{:?}` of a `Secret` prints its value.
- Not run: CI on GitHub (local Node is 26.7, CI uses 24), `make test` for all of `apps/gaia`, the guide runs, and the docs container.

Stale results in CI: Jest failed on a hand-edited `api.json` without any flag. This plan adds no Rust test; the Rust page is held by the docgen tests, now uncached in CI, and by the drift check.

## Self-Check: PASSED

The six created files exist, the six commits are ancestors of HEAD, and `uat.classify-coverage` read the coverage block.
