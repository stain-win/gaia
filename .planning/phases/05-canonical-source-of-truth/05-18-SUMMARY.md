---
phase: 05-canonical-source-of-truth
plan: 18
subsystem: docs
tags: [docs, nextra, contributing, protobuf, journal-ledger]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-10: the ledger fragment format; 05-02: the Rust library on tonic 0.14; 05-15: the README section table"
provides:
  - "/contributing, last in the sidebar and in its own llms.txt group"
  - "/contributing/building"
  - "journal-ledger/rust-build.md: nine journal files"
  - "A test that every make target and repository path named under /contributing exists"
affects: [05-19, 05-20, 05-23, 05-25]

actuals:
  tokens: 40763
  tasks: 2
  commits: 6

commits: 6
plan_head_before: 6c23dd3e9788342536d23ab0f7c7ab87797903c4
plan_head_after: 5f2d5ff01b0f580999d52f6a4b6c488e61637f39

tech-stack:
  added: []
  patterns:
    - "Pages under /contributing are checked against the Makefile and git ls-files; build outputs are a short list in the test"

key-files:
  created:
    - apps/docs/content/contributing/index.md
    - apps/docs/content/contributing/building.md
    - apps/docs/content/contributing/_meta.js
    - .planning/phases/05-canonical-source-of-truth/journal-ledger/rust-build.md
  modified:
    - apps/docs/content/_meta.js
    - apps/docs/urls.manifest
    - apps/docs/test/pages-order.test.mjs

key-decisions:
  - "The page warns off make clean and names make cross-build and make protoc-client-rust as not to use, because all three were run and do harm or fail"
  - "Cross-building is shown as a go build line in apps/gaia, which works in a fresh clone"
  - "The package overview, the demo recording and the README's rules for a change are on the Building page, since the Contributing index is locked to one sentence and a page list"

requirements-completed: [DOCS-07, DOCS-08]

coverage:
  - id: D1
    description: "Ledger lines for the nine Rust build files of the journal"
    requirement: DOCS-07
    verification:
      - kind: other
        ref: "the plan's node check: each of the nine files has exactly one line with a valid outcome"
        status: pass
    human_judgment: true
    rationale: "The user approves outcomes and reasons before the journal is deleted"
  - id: D2
    description: "/contributing is the last section and its index points users to the quickstart"
    requirement: DOCS-08
    verification:
      - kind: unit
        ref: "apps/docs/test/pages-order.test.mjs#Contributing is the last section of the sidebar and starts with its index and Building from source"
        status: pass
    human_judgment: false
  - id: D3
    description: "/contributing/building: tools, build, tests, regeneration, drift checks, sending a change"
    requirement: DOCS-08
    verification:
      - kind: manual_procedural
        ref: "each command of the page on a clean clone, see Commands on a clean clone"
        status: pass
    human_judgment: true
    rationale: "The commands ran, but whether the prose is right and complete for a new contributor is a reading judgment"
  - id: D4
    description: "Every make target and path named under /contributing exists"
    verification:
      - kind: unit
        ref: "apps/docs/test/pages-order.test.mjs#every make target and path that a page under /contributing names exists"
        status: pass
      - kind: unit
        ref: "apps/docs/test/pages-order.test.mjs#the Contributing check reports a make target or path that does not exist"
        status: pass
    human_judgment: false

duration: about 16min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 18: Contributing and Building from source Summary

**The site has a Contributing section, last in the sidebar, whose Building from source page covers tools, build, tests, protocol regeneration and drift checks; its commands were run on a clean clone.**

## Performance

- **Duration:** about 16 min from 04:41Z to 04:57Z; the reading before 04:41Z is not counted
- **Completed:** 2026-12-29
- **Tasks:** 2 of 2

## Task Commits

1. **Task 1: nine Rust build files of the journal** - `b89bbdc` (docs)
2. **Task 2: Contributing and Building from source** - `c68ee17` (test, RED), `743e52d` (feat, GREEN), `c0abda5` and `5f2d5ff` (fix: where the Rust bindings and the minimum Rust version come from)

## TDD Gate Compliance

- **RED:** `every make target and path that a page under /contributing names exists` failed on `the section has pages (found 0)`, and the section-order test failed beside it. `check tdd-red-evidence` returned `RED_EVIDENCE_OK`. The test ran and failed on the planned assertion. The third new test, on a fixture, passed at RED: it tests the checker, which is part of the test file.
- **GREEN:** `npm --prefix apps/docs test`: 778 tests, 776 pass, 2 skipped.
- **Probe:** a fake target and a fake path added to the real page for one run were both reported.
- **REFACTOR:** none.

## Commands on a clean clone

All rows but the `git clone` one ran in a local clone of `6c23dd3` in the session scratchpad, where `go env GOWORK` was empty, on macOS arm64 with Go 1.26.12, cargo 1.97.0, protoc 29.3, golangci-lint 2.11.1 and Node 26.7.0. The `git clone` row was a separate clone of public `main` (`92d404a`), in which nothing else ran.

| Command | Exit |
|---|---|
| `go install .../protoc-gen-go@v1.36.7` (into a scratch `GOBIN`) | 0 |
| `go install .../protoc-gen-go-grpc@v1.5.1` (the same) | 0 |
| `git clone https://github.com/stain-win/gaia.git` | 0 |
| `make build` | 0 |
| `./bin/gaia version` | 0 |
| `(cd apps/gaia && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o ../../bin/cross-build/gaia-linux-arm64 .)` | 0 |
| `make protoc` | 0 |
| `make test` | 0 |
| `(cd apps/gaia && go vet ./...)` | 0 |
| `(cd apps/gaia && golangci-lint run)` | 0 |
| `(cd apps/gaia && go test -count=1 ./internal/docgen/...)` | 0 |
| `(cd libs/go && go test -count=1 ./...)` | 0 |
| `(cd libs/rust && cargo test --locked)` | 0 |
| `(cd libs/js && npm ci --ignore-scripts && npm test)` | 0 |
| `(cd libs/js && npm run build)` | 0 |
| `(cd examples/go-service && go vet ./... && go test ./...)` | 0 |
| `(cd examples/rust-actix && cargo test --locked)` | 0 |
| `(cd examples/nextjs && npm ci --ignore-scripts && npm test)` | 0 |
| `make proto-generate` | 0 |
| `make proto-check-drift` | 0, silent |
| `make docs-check-drift` | 0, silent |
| `make docs-generate` | 0 |
| `(cd libs/go && UPDATE_API_SNAPSHOT=1 go test -count=1 ./client -run TestAPISnapshot)` | 0 |
| `(cd libs/js && UPDATE_API_SNAPSHOT=1 npm test -- api-snapshot)` | 0 |
| `(cd libs/rust && UPDATE_API_SNAPSHOT=1 cargo test --locked --test api_snapshot)` | 0 |
| `vhs demo/gaia-demo.tape` (with a scratch `HOME`) | 0 |

No tracked file changed after any of these except the GIF that `vhs` rewrote. `bin/` showed as untracked.

Commands the page names as not to use:

| Command | Seen |
|---|---|
| `make cross-build` | exit 2, `no required module provides package` |
| `make protoc-client-rust` | exit 2, `--rust_out` needs an experimental opt-in |
| `make clean` | exit 0, 43 tracked files deleted or changed in the clone, among them `libs/js/src` |

## Notes for the releasing page (05-19)

For `RUST_CRATE_PUBLISHING_SETUP.md` and `RUST_RELEASE_CHECKLIST.md`. Read from `.github/workflows/release.yml`, not run.

- A pushed `v*` tag starts the workflow. Job `release` runs GoReleaser and signs with cosign 2.5.0; it fails without a valid repository variable `DOCS_HOST`.
- `publish-npm` and `publish-crates` need `release` and `check-libs-changes`. They run only when `libs/` changed since the previous tag, or when there is no previous tag. The journal says the crate is published on every release.
- Versions come from the tag. Nobody edits `Cargo.toml` or `package.json` by hand, although the journal's checklists say to.
- npm uses trusted publishing (OIDC). The journal lists an `NPM_TOKEN` as configured; the workflow does not use one. crates.io uses the secret `CARGO_TOKEN`.
- `publish-crates` regenerates `src/proto.rs` with the runner's packaged `protoc`, not 29.3, builds and tests without `--locked`, commits locally and runs `cargo publish`.
- Before tagging, `make release-pins VERSION=x.y.z` moves the version pins of guides, inventories and skills.
- crates.io versions cannot be overwritten; `cargo yank` withdraws one.

## README parts meant for /contributing

| Part | Where it went |
|---|---|
| `README.md`, From Source | Building, `Build`; its copy to `/usr/local/bin` is left to `/operations/install` |
| Building from Source: Prerequisites, Build Steps | Building, `Tools` and `Build`; `go mod download` at the root dropped (no dependencies there) |
| Build All Platforms | Building, as a `go build` line; `make cross-build` fails |
| Build Client Libraries | Building, `Test` and `Regenerate`; `make protoc-client-rust` fails, `make build-js-client` not listed (`npm run build` instead) |
| Development | Building, `Test`; root `go fmt ./...` matches no package and `go run -race apps/gaia/main.go` fails, both dropped |
| Regenerating the Demo GIF | Building, `Record the demo` |
| Contributing: Development Setup, Code Style | Building, `Send a change` |
| Contributing: Areas for Contribution | dropped: a wish list that still asks for a Rust library |
| Contributing: Reporting Issues | Building, `Send a change` |
| `documentation/technical_documentation.md`, Package Overview | Building, `Where the code is` |
| `apps/gaia/README.md`, Prerequisites, Build from source, Make targets | Building; `make docker-dev` is not on the page (a deployment image, not run here) and `make all` is not listed |

## Deviations from Plan

**1. [Rule 1 - Bug] Two false positives in the new check.** `$(go env GOPATH)/bin` and `cd gaia` after `git clone` were reported as missing paths. A `cd` into a missing folder without a slash was not reported. All three are fixed and in the fixture test. In `743e52d`.

**2. Page statements the plan did not ask for.** The warnings on `make clean`, `make cross-build` and `make protoc-client-rust`.

No file outside the plan's list was changed.

## Findings outside this plan's files

Not fixed and not added to `deferred-items.md`.

- **High:** `make clean` runs `rm -rf libs/rust` and `rm -rf libs/js`, which deletes hand-written sources and any uncommitted work there. `make help`, `CLAUDE.md` and `apps/gaia/README.md` call it a removal of build artifacts.
- **Medium:** `make cross-build` fails in a fresh clone: it builds `apps/gaia/main.go` from the root, which is another module. A local `go.work` hides this.
- `make protoc-client-rust` fails, and `make debug_build` fails with `cd: build: No such file or directory`.
- `bin/` is not in `.gitignore`.
- `libs/rust/proto/README.md` says the Rust code is generated at build time. Plan 05-25 lists the file.
- CI's `test`, `build` and `lint` jobs and the release job install the Go plugins with `@latest`, against the pins of the drift job.
- The public `main` on GitHub was at `92d404a`, behind this branch. The linked files exist there.

## Known Stubs

None.

## Threat Flags

None. No package was added to any manifest.

## User Setup Required

None.

## Next Phase Readiness

- 05-19 and 05-20 add their pages to `content/contributing/_meta.js` and to the list on the index. The new test covers their pages too: a path that is not in the repository (a build output, or a name like `owner/action`) has to go into the test's short list or be written another way.
- DOCS-07 and DOCS-08 are shared with later plans. `STATE.md`, `ROADMAP.md` and `REQUIREMENTS.md` were not touched.
- Not checked: the served site and phone width (no docs container was started), CI on GitHub, and the commands on Linux or with Node 24.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED
