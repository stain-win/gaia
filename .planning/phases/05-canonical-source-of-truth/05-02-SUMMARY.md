---
phase: 05-canonical-source-of-truth
plan: 02
subsystem: client-library
tags: [rust, tonic, prost, rustls, syn, api-snapshot, ci]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-04: the guide runner and the --local-libs client proof"
provides:
  - "libs/rust on tonic 0.14, with rustls-webpki 0.103.17 in its lock file"
  - "libs/rust/api.json: the crate's public API, kept current by tests/api_snapshot.rs"
  - "A CI step that runs cargo test --locked in libs/rust"
affects: [05-14, 05-16, 05-24, error-table, rust-release]

actuals:
  tokens: 36273
  basis: touched
  tasks: 3
  commits: 3

commits: 3
plan_head_before: 9f41e7b213554d101ee486e5a7b39d3a317c2e51
plan_head_after: dac8b73cee3ed44a0b4476b217616d4788b20127

tech-stack:
  added: [tonic-prost 0.14.11, tonic-prost-build 0.14.11, syn 3.0.12 (dev)]
  patterns:
    - "A library's own test writes api.json and fails when it is stale; UPDATE_API_SNAPSHOT=1 rewrites it"

key-files:
  created:
    - libs/rust/tests/api_snapshot.rs
    - libs/rust/api.json
  modified:
    - libs/rust/Cargo.toml
    - libs/rust/Cargo.lock
    - libs/rust/build.rs
    - libs/rust/src/proto.rs
    - libs/rust/src/client.rs
    - libs/rust/src/error.rs
    - libs/rust/src/lib.rs
    - .github/workflows/ci.yml
    - apps/docs/test/ci-workflow.test.mjs

key-decisions:
  - "api.json holds only what a user can name from lib.rs. gaiatest.rs is not compiled into the crate, so it is not listed"
  - "The snapshot test writes signatures from the syn tree by hand, so syn is the only new direct dev-dependency"
  - "Methods of the re-exported GaiaClientClient are listed, because a user can call them"

patterns-established:
  - "The snapshot test panics on a public item it cannot write down, and never skips it"

requirements-completed: [DOCS-09]

coverage:
  - id: D1
    description: "libs/rust builds on tonic 0.14 and its lock file holds no rustls-webpki 0.102"
    requirement: DOCS-09
    verification:
      - kind: unit
        ref: "cd libs/rust && cargo test --locked"
        status: pass
      - kind: other
        ref: "cargo tree -i rustls-webpki (0.103.17 only); Cargo.lock check of the Task 2 verify command"
        status: pass
    human_judgment: false
  - id: D2
    description: "A service built from libs/rust connects to a daemon over mTLS and reads its secret"
    requirement: DOCS-09
    verification:
      - kind: e2e
        ref: "run-guide.mjs integration-rust-actix --local-libs"
        status: pass
    human_judgment: false
  - id: D3
    description: "libs/rust/api.json records the public API, and a test fails when the two differ"
    requirement: DOCS-09
    verification:
      - kind: unit
        ref: "libs/rust/tests/api_snapshot.rs"
        status: pass
    human_judgment: true
    rationale: "The plan says the snapshot includes gaiatest. lib.rs does not declare that module, so it is left out. The user must rule, before 05-16, whether the stub becomes part of the crate"
  - id: D4
    description: "CI runs the Rust client's own tests on every push and pull request"
    requirement: DOCS-09
    verification:
      - kind: unit
        ref: "node --test apps/docs/test/ci-workflow.test.mjs"
        status: pass
    human_judgment: false

duration: 15min
completed: 2026-12-29
status: complete
---

# Phase 05 Plan 02: Rust Client on tonic 0.14 and Its API Snapshot Summary

**The Rust client moved from tonic 0.11 to 0.14, which takes rustls-webpki from 0.102.8 to 0.103.17, and its public API is now recorded in `api.json` with a test that fails when the file is stale.**

## Performance

- **Duration:** about 15 min from the first edit, not counting the reading before it
- **Started:** 2026-12-29T02:10:31Z
- **Completed:** 2026-12-29T02:23Z
- **Tasks:** 3 (Task 1 was the approval checkpoint)

## Accomplishments

- `libs/rust` is on tonic 0.14.11, tonic-prost 0.14.11 and prost 0.14.6. `tls.rs` is unchanged since 84d8b32.
- The upgraded client reads a secret over mTLS in the Rust guide. The client proof reads `gaia-client v0.0.2 (/src/.libs/gaia-client)`, a copy of `libs/rust`.
- `api.json` lists 29 symbols: 9 types, 10 hand-written methods and 10 methods of the re-exported `GaiaClientClient`.
- CI tests `libs/rust`, and the workflow test fails if the step is removed or moved.

## Task 1: Crate Approval

The user was asked on 2026-12-29, through the orchestrator, and replied **"Approved, syn 3.x"**. They were shown: tonic-prost 0.14.11 and tonic-prost-build 0.14.11 (repository grpc/grpc-rust, owner LucioFranco, none yanked) and syn 3.0.12 (repository dtolnay/syn, owner dtolnay, published 2026-12-28). They were told that recent ownership changes could not be checked.

The lock file holds exactly those versions. syn 3.0.12 is also pulled in by tonic itself (through `pin-project`). The upgrade added these transitive crate names to the lock: `atomic-waker`, `foldhash`, `http-body-util`, `hyper-util`, `pulldown-cmark`, `pulldown-cmark-to-cmark`, `unicase`.

## Task Commits

1. **Task 2: Move libs/rust to tonic 0.14** - `720578c` (chore)
2. **Task 3: Snapshot the public API and test the crate in CI**
   - `f4c1223` (test, RED)
   - `dac8b73` (feat, GREEN)

## TDD Evidence

**RED.** The named target is `CI runs the Rust client’s and the reference apps’ own tests and nothing can skip them` in `ci-workflow.test.mjs`. It failed with `jobs.example-tests: does not run cargo test --locked in libs/rust` (1 of the TAP report failing). `check tdd-red-evidence` returned `RED_EVIDENCE_OK`. Semantic assessment: the test ran and failed on the assertion for the missing CI step. That verdict covers the workflow test only, because cargo's output is not a format the classifier reads. In the same commit the three cargo tests failed against the stubbed extraction, `api_json_matches_the_public_api` with the update command in its message.

**GREEN.** `cargo test --locked` passes (3 snapshot tests, 2 integration tests with 2 ignored, 7 doc tests) and `ci-workflow.test.mjs` passes 66 of 66.

**REFACTOR.** None.

**A public method that is not in the snapshot.** A temporary `pub fn ping(&self)` on `GaiaClient` (removed afterwards) gave exit 101:

```text
api.json does not match the public API of the crate.
  Only in the sources:
    {"doc":"Not in the snapshot.","kind":"method","name":"ping","parent":"GaiaClient","signature":"pub fn ping(&self)"}
  Only in api.json:
Update the file in libs/rust with:
  UPDATE_API_SNAPSHOT=1 cargo test --test api_snapshot
```

## Deviations from Plan

**1. [Rule 4 - decision left to the user] `gaiatest` is not in the snapshot**
- **Found during:** Task 3 (`dac8b73`)
- **Issue:** The plan says the snapshot includes `gaiatest`. `lib.rs` has no `mod gaiatest`, so `gaiatest.rs` is not compiled and `gaia_client::gaiatest` cannot be imported.
- **Choice:** Not listed, and the public API of the crate was not changed. A test fixture shows that a `pub mod gaiatest;` is picked up, so declaring the module and rerunning the update command adds it.
- **Needs a decision:** whether the stub should be declared at all. Plan 05-16 expects a test server marked "not implemented" on the Rust page.

**Total deviations:** 1 (a wrong assumption in the plan).

## Verification Results

| Check | Result |
|---|---|
| Task 2 `<verify>`, run again on the final state | exit 0, `PASS integration-rust-actix` |
| Task 3 `<verify>` | exit 0 |
| `scripts/regenerate-rust-proto.sh` after the one-time copy | exit 0, `src/proto.rs` unchanged by it |
| `cargo tree -i rustls-webpki` | 0.103.17 only |
| `npm --prefix apps/docs test` | 641 of 641 after Task 2, 643 of 643 after Task 3 |
| `cargo package --list` | neither `api.json` nor the snapshot test is packaged |

All `go` and `make` runs used `GOWORK=off`. The plan's verify chain for Task 2 was first run in two calls, then whole.

Not run: CI on GitHub, `release.yml`, `cargo clippy`, the published variant of the Rust guide, and `examples/rust-actix`'s own tests against the upgraded library.

## Issues Encountered

None.

## Known Stubs

None added. `libs/rust/src/gaiatest.rs` is an older stub that the crate does not compile.

## Follow-ups Outside This Plan's Files

- **`libs/rust/README.md` is now out of date** (plan 05-24 edits it, and 05-16 reads it in full): it says to add `tonic = "0.11"` to name `tonic::Code`, requires "Rust 1.70 or later" (tonic 0.14 declares 1.88), and names `tonic-build`.
- **Breaking release.** `GaiaError` exposes tonic 0.14 types and the minimum Rust version rises to 1.88. The crate version was not changed; `release.yml` sets it.
- **Status text changed.** `tonic::Status` displayed `status: …, message: "…", details: […], metadata: …` in 0.11. In 0.14 it displays `code: '…'`, then `message: "…"` and `source: …` when present. Error rows and pasted-message fixtures for the Rust client must be captured from the new build. The published 0.0.2, which `examples/rust-actix` pins, still shows the old form.
- **For 05-16**, about the page made from `api.json`:
  - Signatures of the generated client's methods are written as in `proto.rs`, so they contain `super::`, and `list_secrets` names two types that are only reachable as `gaia_client::proto::…`.
  - `GaiaClientClient`'s `new`, `with_origin` and `with_interceptor` have an empty `doc`.
  - `GaiaClientClient.connect` exists only for `GaiaClientClient<Channel>`. Signatures do not carry the bounds of their `impl` block.
  - `connect`, `get_secret`, `list_secrets` and `new` occur under more than one parent, so one heading per symbol needs the parent in it.
- The removed todo `rust-client-tonic-upgrade.md` pointed at the TLS error cause item in `04-language-reference-integrations/deferred-items.md`. That item stays open: `tls.rs` was not touched.
- `.planning/STATE.md` still lists the removed todo.

## User Setup Required

None.

## Next Phase Readiness

`api.json` is ready for plan 05-14 to copy its format and for 05-16 to render. The guide runs leave tagged `gaia-guide-*` images on this machine, as the runner does. No guide container, network or sandbox folder remains.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED
