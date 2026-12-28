---
phase: 04-language-reference-integrations
plan: 05
subsystem: integrations
tags: [rust, actix-web, gaia-client, mtls, docker-compose, guide-runner, cargo-patch]

requires:
  - phase: 04-01
    provides: the example contract (examples.test.mjs), the overlay shape and the Go page to follow
  - phase: 04-04
    provides: the client swap, proof and waiver mechanism
provides:
  - "examples/rust-actix, an Actix service on the published gaia-client 0.0.2, on 127.0.0.1:8082"
  - "/integrations/rust-actix, run in CI with the published crate and with libs/rust"
  - "rust swap recipe in client-swap.mjs, proven from cargo tree in the image's build stage"
affects: [04-08, 04-09, 04-13]

actuals:
  tokens: 71000
  basis: touched
  tasks: 3
  commits: 5
commits: 5
plan_head_before: f413e99255b380c65518e6da6fb4de12a63b5563
plan_head_after: 9c2f257a39f173bc27012ffd3c0ba6bdd0ce3953

tech-stack:
  added: ["gaia-client =0.0.2 (crates.io)", "actix-web 4 (locked 4.25.0)", "rust:1.97-alpine"]
  patterns:
    - "Example reads each bundle file itself before connecting, so the message names the variable and path"
    - "One 10-second limit over connect and fetch"

key-files:
  created:
    - examples/rust-actix/src/main.rs
    - examples/rust-actix/src/startup.rs
    - examples/rust-actix/Cargo.toml
    - examples/rust-actix/Cargo.lock
    - examples/rust-actix/Dockerfile
    - examples/rust-actix/compose.gaia.yaml
    - apps/docs/content/integrations/rust-actix.md
    - apps/docs/data/guides/integration-rust-actix.yaml
  modified:
    - apps/docs/scripts/lib/client-swap.mjs
    - apps/docs/scripts/lib/extract-commands.mjs
    - apps/docs/test/client-swap.test.mjs
    - apps/docs/content/integrations/index.md
    - apps/docs/content/integrations/_meta.js
    - apps/docs/urls.manifest

key-decisions:
  - "GaiaError::TlsError is reported on cert.valid, not as an unreachable daemon: it is raised before anything is dialled"
  - "The Rust proof reads only the `gaia-client v...` line of cargo tree, so an ignored patch reads as published"
  - "The spec's time limit is 1700 s, the plan's maximum"

requirements-completed: [INTEG-04, INTEG-06, INTEG-07]

coverage:
  - id: D1
    description: "examples/rust-actix builds from its own folder, joins the hero stack by overlay and answers with the secret's length"
    requirement: INTEG-04
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs integration-rust-actix (33 blocks, PASS)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Every startup failure is one line with cause, fix and URL, names the bundle file, and ends within the time limit"
    requirement: INTEG-06
    verification:
      - kind: unit
        ref: "cd examples/rust-actix && cargo test --locked (14 tests)"
        status: pass
    human_judgment: false
  - id: D3
    description: "The Rust guide causes, shows, fixes and re-checks a locked daemon, a missing certificate and an unreadable key"
    requirement: INTEG-06
    verification:
      - kind: e2e
        ref: "run-guide integration-rust-actix, blocks 28-33"
        status: pass
    human_judgment: false
  - id: D4
    description: "The run against libs/rust is proven from the dependency graph in the build stage, and an ignored Cargo patch fails it"
    requirement: INTEG-07
    verification:
      - kind: unit
        ref: "apps/docs/test/client-swap.test.mjs"
        status: pass
      - kind: e2e
        ref: "run-guide integration-rust-actix --local-libs (PASS)"
        status: pass
      - kind: manual_procedural
        ref: "same run with the version rewrite removed: FAIL, built with the published client 0.0.2"
        status: pass
    human_judgment: false
  - id: D5
    description: "/integrations/rust-actix is published and listed in urls.manifest"
    requirement: INTEG-04
    verification:
      - kind: other
        ref: "npm --prefix apps/docs run build && npm --prefix apps/docs test (502 pass)"
        status: pass
    human_judgment: false
  - id: D6
    description: "No route or printed line holds the secret value"
    verification:
      - kind: unit
        ref: "examples/rust-actix/src/main.rs#the_routes_answer_with_the_length_and_never_the_value"
        status: pass
    human_judgment: false
  - id: D7
    description: "The page and its failure sections behave the same on a Linux CI runner (assumption A2)"
    verification: []
    human_judgment: true
    rationale: "Run on Docker Desktop arm64 only; the first CI Guide integration-rust-actix jobs settle it, including the cold-run time"

duration: 31min
completed: 2026-12-28
status: complete
---

# Phase 4 Plan 05: Rust and Actix reference integration Summary

**An Actix service in `examples/rust-actix` reads one secret over mTLS with the published crate, names the failing bundle file and its fix, and its guide passes with both that crate and `libs/rust`.**

## Package approval (Task 1)

- **Date:** 2026-12-28. **Answer:** "approved", given by the user in the main session.
- **Asked and approved:** actix-web 4, next 16.5.3, typescript 5.9.3, @types/node 24.19.5, @types/react 19.3.4, and the user's two Gaia packages, gaia-client 0.0.2 (crates.io) and @stain-win/gaia-client 0.0.2 (npm), for the Rust and Next.js reference apps.
- The user said the Gaia client libraries are used in another project of theirs, which explains the downloads.
- react and react-dom 19.3.1 were shown as also being installed (rated OK by the audit).
- Before the answer, registry metadata was checked: all npm versions exist, are not deprecated and have no install scripts; the repositories the registries list match the expected projects; the newest actix-web 4 was 4.25.0, not yanked.
- The approval covers this plan and Plans 08 and 09, and no other direct dependency the audit flagged or did not cover. This plan added only `gaia-client` and `actix-web`.

## Performance

- **Duration:** 31min
- **Started:** 2026-12-28T12:52:38Z
- **Completed:** 2026-12-28T13:23:42Z
- **Tasks:** 3 of 3 (Task 1 answered before execution)
- **Files changed:** 16, plus this summary and deferred-items.md

## Accomplishments

- `examples/rust-actix`: same routes, log line, failure format and overlay rules as the Go example; image 23.4 MB; `libs/rust` unchanged.
- `/integrations/rust-actix` published, with the guide as its own CI script.
- `rust` swap recipe; `integration-go` still passes with both clients after its proof moved to a shared helper.

## Task Commits

1. **Task 2 (TDD):** `dfb7bf8` (test, RED), `ae15af1` (feat, GREEN). No separate refactor commit.
2. **Task 3:** `8be16d1` (feat).
3. **After the first summary (`7fae75b`):** `9c2f257` (refactor). `fetch_secret` moved into `main.rs`, because the plan requires `GaiaClientConfig::new` there and the Go example keeps its fetch in `main.go`.

## TDD RED evidence (Task 2)

- Command: `cd examples/rust-actix && NO_COLOR=1 RUSTC_BOOTSTRAP=1 cargo test -- -Z unstable-options --format junit`, exit 101.
- Target test: `startup::tests#daemon_status_codes_map_to_their_pages`.
- Classifier: `RED_EVIDENCE_OK`, reason `target_test_failed` (14 tests, 14 fail).
- Expected: status 9 yields one line with cause, fix and the database.unlocked URL. Actual: the stub text `not written`.
- Semantic assessment: the target ran and failed on its message assertion, with no build, load or fixture fault.

## Verification

- `cargo test --locked` 14 pass; `cargo clippy --all-targets -- -D warnings` and `cargo fmt --check` clean.
- Task 2 verify command: exit 0. The image started without variables exits 1 and names `GAIA_ADDRESS`.
- `npm --prefix apps/docs run build` passes; `npm --prefix apps/docs test` 502 pass. `examples.test.mjs` passed two example folders.
- `integration-rust-actix` PASS with both clients. Proof lines: `gaia-client v0.0.2` and `gaia-client v0.0.2 (/src/.libs/gaia-client)`.
- **Ignored patch, real failing case:** with the version rewrite removed from the recipe, the `--local-libs` run ended `FAIL ... the run against libs/ was built with the published client 0.0.2`. The file was restored.
- `integration-go` PASS with both clients.
- After `9c2f257`: the Task 2 verify command, `fmt --check`, `clippy`, the 502 docs tests and both `integration-rust-actix` runs passed again.
- `run-guide.mjs --matrix --json` lists `integration-rust-actix` twice (`published` and `local`), both with `lang: rust`, the field the CI toolchain step is keyed on. The CI workflow itself has not run.

## Assumptions

- **A1 settled:** without the time limit, in a container against `10.255.255.1:50051`, the connect returned only after 75.0 s (Docker Desktop on macOS; not measured on a native Linux host). The committed image exits after 10 s with `no answer within 10s`. Against a closed port it exits at once with `transport error: Connection refused (os error 111)`.
- **A3 settled for Cargo:** the patch takes effect inside the Docker build. Tried by hand on a pristine copy, a swapped copy, and a copy patched without the version rewrite; the last one built, warned, exited 0 and held the published crate.
- **A8 settled, not reachable:** the lock holds tonic 0.11.0, rustls 0.22.4 and rustls-webpki 0.102.8. RUSTSEC-2026-0049 is faulty matching of CRL distribution points, and RUSTSEC-2026-0104 is a panic while parsing a CRL ("Applications that do not use CRLs are not affected"). tonic builds the client with `ClientConfig::builder().with_root_certificates(roots)`, and rustls 0.22.4 makes that verifier with `WebPkiServerVerifier::new_without_revocation`, so it holds no CRL. Neither tonic's nor gaia-client's sources mention CRLs or revocation. The client therefore never parses or consults a CRL. The `rustls-webpki` upgrade stays the todo of Plan 13.
- **Cold run time:** the example image built with `--no-cache` in 59 s (8 CPUs, arm64, base images already pulled). Guide runs with cached layers took 38 to 51 s. A cold CI runner is not measured; 1700 s leaves a wide margin under the 30-minute job limit.

## Decisions Made

See `key-decisions` in the frontmatter.

## Deviations from Plan

**1. [Rule 3 - Blocking] RED report format**
- The RED classifier does not read cargo's console output. The report is libtest's own JUnit format, which the stable toolchain gives only with `RUSTC_BOOTSTRAP=1 ... -Z unstable-options`. It was used for the RED run only; nothing was installed.
- RED ran against signature-only stubs, so that the tests compile and fail on their assertions.

**2. [Rule 3 - Blocking] `compose.gaia.yaml` is in the Task 3 commit, not Task 2**
- `examples.test.mjs` treats a folder with that file as an example and then requires its spec, download step and published URL.

**3. [Rule 1 - Bug] TLS setup errors are not "unreachable"**
- **Found during:** Task 2. The published client returns `TlsError("transport error")` for bundle files that are not a certificate or key. It now points at `cert.valid` and names the bundle and `GAIA_ADDRESS`. A real connect failure still walks `source()` and is reported on `daemon.reachable`.

**4. [Rule 2 - Missing critical] Two more file cases**
- The pre-check reads one byte, so a variable that names a directory is reported with its path. A file error raised by the client itself maps to `cert.valid` or `cert.permissions`. Both have tests (`ae15af1`).

**5. A file outside the plan's list:** `apps/docs/scripts/lib/extract-commands.mjs` (`CLIENT_LANGS` now holds `rust`).

**6. [Rule 3 - Blocking] Host commands**
- The plan's `make guide-binary GOOS=linux ...` misnames its output with GNU Make 3.81. Used `make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64 && make guide-binary`; the Makefile is unchanged.
- `GOWORK=off` for the builds and runs; `npm ci --ignore-scripts` in `apps/docs`.

**Total deviations:** 6. One source file beyond the plan's list.

## Issues Encountered

- Failures during the work, all fixed or deliberate: the RED run; one first GREEN run (a test expected a transport error from files that fail TLS setup, see deviation 3); one clippy run with two test lints; the first docs build (`check-urls` rule 2 before `urls:update`); the ignored-patch run; a first A1 attempt that passed no variables into the containers (zsh does not split an unquoted variable), rerun correctly.
- The guide runs left their `gaia-guide-integration-rust-actix-*` and `gaia-guide-integration-go-*` images; the runner does not remove images.

## Known Stubs

None.

## Deferred

`deferred-items.md`: the Rust client drops the cause of a TLS setup error and gives no path for file errors.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness (Plans 08 and 09)

- `run-guide.mjs` calls `pin()` of **every** recipe for any spec with a `client` key. A `js` recipe must land in the same commit as `examples/nextjs/package.json` with an exact pin, or every Go and Rust run fails.
- Add `js` to `RECIPES` and to `CLIENT_LANGS` (`scripts/lib/extract-commands.mjs`). `inBuildStage` and `copyLibrary` in `client-swap.mjs` are ready to reuse.
- Commit `compose.gaia.yaml` together with the page, spec and URL, not before.
- Prove the swap by hand on a pristine, a swapped and a broken copy before writing the parser; the real outputs become the test fixtures.

---
*Phase: 04-language-reference-integrations*
*Completed: 2026-12-28*

## Self-Check: PASSED
