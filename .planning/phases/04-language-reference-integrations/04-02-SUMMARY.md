---
phase: 04-language-reference-integrations
plan: 02
subsystem: infra
tags: [docker-compose, mtls, docs-guide, failure-states, core-value-harness, go]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: hero Compose stack, its guide and runner spec, the core-value harness
provides:
  - per-client bundle folder `state/creds/sample-app`, mounted alone and read-only by `app`
  - executed failure section (locked daemon, missing certificate, unreadable key) on the hero guide
  - executed, repeatable block that moves an older stack's bundle
  - static test of the app mount and the shared Go client pin
affects: [hero stack overlays, skill spec, language reference integrations]

actuals:
  tokens: 60337
  basis: touched
  tasks: 3
  commits: 3
commits: 3
plan_head_before: 3e679bd044af39a95846557409347738530aa218
plan_head_after: 1588fd9f1d87427bcd54a251564e4dab09c7ab9c

tech-stack:
  added: []
  patterns:
    - "Each Compose service mounts only its own `state/creds/<client>` folder, long-form bind with `create_host_path: false`"
    - "A failure block ends with `! <command>` so it fails when the command unexpectedly succeeds"

key-files:
  created:
    - apps/docs/test/hero-stack.test.mjs
  modified:
    - deploy/docker/compose.yaml
    - deploy/docker/app/main.go
    - deploy/docker/app/go.mod
    - deploy/docker/app/Dockerfile
    - deploy/docker/README.md
    - apps/docs/content/deployment/docker-compose.md
    - harness/core-value/golden/apply.sh
    - harness/core-value/negative/mutate.sh

key-decisions:
  - "The bundle-move block refuses to overwrite a key already in `state/creds/sample-app`"
  - "The move block's no-op output is an expected fence, so CI proves it changes nothing on a new stack"
  - "The Go pin comparison shows as skipped while `examples/go-service` is absent, never as a silent pass"

requirements-completed: [INTEG-06]

coverage:
  - id: D1
    description: "The sample app has its own bundle folder and can read no other client's key"
    requirement: "INTEG-06"
    verification:
      - kind: unit
        ref: "apps/docs/test/hero-stack.test.mjs#the hero stack app mounts its own bundle and no other state"
        status: pass
      - kind: e2e
        ref: "run-guide.mjs deployment-docker-compose (find inside the app container prints /creds/sample-app.key)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Owners of an older stack can move their bundle with a block that is safe to run twice"
    verification:
      - kind: manual_procedural
        ref: "kept sandbox: old compose.yaml up, replace file, run page block twice, docker compose up -d, app reads 35 characters"
        status: pass
      - kind: e2e
        ref: "run-guide.mjs deployment-docker-compose (no-op block on a new stack)"
        status: pass
    human_judgment: false
  - id: D3
    description: "The hero guide shows and proves three failure states and their fixes"
    requirement: "INTEG-06"
    verification:
      - kind: e2e
        ref: "run-guide.mjs deployment-docker-compose blocks 17-22; run-guide.mjs skill"
        status: pass
    human_judgment: true
    rationale: "Proven on Docker Desktop arm64 only. Bind-mount permissions on Linux (flagged assumption A2) are settled by the first CI job."
  - id: D4
    description: "The sample app refuses an empty value and pins the client version the Go reference uses"
    verification:
      - kind: manual_procedural
        ref: "kept sandbox: secrets import --overwrite with an empty value, app exits 1 with 'production/database_url is empty'"
        status: pass
      - kind: unit
        ref: "apps/docs/test/hero-stack.test.mjs#the sample app and the Go reference pin the same published client"
        status: unknown
    human_judgment: true
    rationale: "The pin comparison is skipped until plan 04-01's examples/go-service is in the same tree."
  - id: D5
    description: "The core-value harness accepts the golden solution and rejects the five bundle mutations on the new layout"
    verification:
      - kind: integration
        ref: "harness/core-value/selftest.sh --only golden,world-readable-key,pem-key-named-pem,admin-cert-ext,admin-cert-der,admin-cert-cn"
        status: pass
    human_judgment: false

duration: 13min
completed: 2026-12-27
status: complete
---

# Phase 4 Plan 02: Hero Stack Isolation and Failure States Summary

**The hero stack's `app` service now mounts only `state/creds/sample-app`, and the Compose guide causes, shows and fixes a locked daemon, a missing certificate and an unreadable key in executed blocks.**

## Performance

- **Duration:** about 13 min
- **Started:** 2026-12-27T20:57:29Z
- **Completed:** 2026-12-27T21:10:19Z
- **Tasks:** 3 of 3
- **Files modified:** 9

## Accomplishments

- `register` writes `state/creds/sample-app`; `app` mounts that folder alone, read-only. On a fresh sandbox run it was owned by the host user with mode 0700, the key 0600.
- The guide proves the isolation inside the app container and carries a block that moves an older bundle. The move was tried by hand in a kept sandbox with the three files moved back up: the old stack came up, the block moved them, a second run said there was nothing to move, and the stack came up with the app printing `(35 characters)`.
- Six new executed blocks: three causes, three recoveries. All `ok` in one run, ending with the app reading its secret.
- The sample app exits 1 on an empty value and pins `libs/go` at `v0.0.0-20261223150011-ac493a6bf89c`.
- The harness self-test passes on the new layout; the frozen files are unchanged against `7a08ebd`.

## Task Commits

1. **Task 1: own bundle folder** - `bb10a34` (feat)
2. **Task 2: failure states** - `64d88f8` (docs)
3. **Task 3: harness** - `1588fd9` (test)

## Verification Results

| Check | Result |
|-------|--------|
| `npm --prefix apps/docs test` | 328 tests, 327 pass, 1 skipped (Go reference pin), 0 fail |
| `npm --prefix apps/docs run build` | passes; both new anchors resolve |
| `run-guide.mjs deployment-docker-compose` | PASS, 22 blocks, 15 s with cached images |
| `run-guide.mjs skill` | PASS, 26 blocks, 15 s with cached images |
| Harness self-test (golden and five cases) | exit 0, 234 s |
| `grep -c 'state/creds:/creds:ro' deploy/docker/compose.yaml` | 0 |
| Harness self-test `--only golden,admin-cert-mounted` (the case that overrides the app volumes) | exit 0, 73 s |

`timeout_seconds` is unchanged. The times above are warm-cache; a cold image build was not measured.

## Decisions Made

See `key-decisions` in the frontmatter.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] The plan's verify command builds the wrong binary on macOS**
- **Found during:** Task 1
- **Issue:** With GNU Make 3.81, `make guide-binary GOOS=linux GOARCH=arm64` writes a Linux binary to `bin/guide/gaia-darwin-arm64` and no `gaia-linux-arm64`, because `GUIDE_GOOS := $(shell go env GOOS)` does not see command-line variables. The guide run failed with `--linux-binary ... does not exist`.
- **Fix:** Passed `GUIDE_GOOS=linux GUIDE_GOARCH=arm64` as well, the form `deploy/docker/README.md` documents. The `Makefile` is outside this plan and unchanged.
- **Verification:** `file` shows one Mach-O and one ELF binary; the guide passes.

**2. [Rule 2 - Missing safeguard] The move block does not overwrite an existing key**
- **Found during:** Task 1
- **Issue:** With old files still in `state/creds` and a newer bundle already in the folder, a plain move would replace a key that cannot be registered again.
- **Fix:** An `elif` branch leaves both in place and says so. The branch was run on stand-in files: it printed its message, exited 0 and left both keys as they were.
- **Committed in:** `bb10a34`

### Small additions

- A comment on the `app` volume in `compose.yaml`, a link from the page introduction to the move section, and an expected-output fence for the no-op.
- `npm ci` in `apps/docs` from the committed lockfile, because the worktree had no `node_modules`.

**Total deviations:** 2 auto-fixed (1 blocking, 1 missing safeguard).

## Issues Encountered

For the owner to decide; neither is changed here.

- `Makefile` `guide-binary` ignores `GOOS`/`GOARCH` in the output name on macOS (deviation 1). Other plans in this phase that use the same verify command will meet it.
- `/troubleshooting/cert.valid`, which the new section links, lists `gaia clients register <name> -o <certs-dir> --force`. Research (04-RESEARCH.md, line 160) found that `register` returns `AlreadyExists` for a registered name with or without `--force`. The same research found that `gaia certs create-client <name>` does issue a new certificate from the CA directory. The guide states only that `register` cannot reissue, and names no other route, as the plan asks.

## User Setup Required

None. An existing hero stack has to move its bundle once; the guide has the block.

## Next Phase Readiness

- Overlays that join the hero stack should mount their own `state/creds/<client>` folder.
- `hero-stack.test.mjs` limits mounts under `./state` to `init`, `daemon`, `register`, `admin` and the app's own folder. It reads `deploy/docker/compose.yaml` only, not overlay files.
- Open: the Linux behaviour of the three failures (A2) until CI runs.
- `INTEG-06` is shared with other plans, so `REQUIREMENTS.md` was not marked here.

## Self-Check: PASSED
