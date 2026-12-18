---
phase: 03-hero-deployment-core-value-proof
plan: 06
subsystem: infra
tags: [docker-compose, mtls, secrets, go, libs-go, hero-integration]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-02 GetSecret resolves the caller's own namespace first (D-24), so GetSecret(\"production\", ...) works for a registered client"
provides:
  - "deploy/docker/compose.yaml: init, daemon, register, app services plus an admin service under profile tools"
  - "deploy/docker/Dockerfile.gaia: alpine runtime image from a prebuilt Linux binary at bin/gaia"
  - "deploy/docker/seed/policy.json: sample-app policy, read and list on sample-app/production/*"
  - "deploy/docker/app/{main.go,go.mod,Dockerfile}: 41-line Go sample consumer, module example.com/gaia-sample-app"
affects: [03-07 compose guide, 03-08 harness golden solution, 03-19 stale file removal and README rewrite, phase-04 go reference integration]

actuals:
  tokens: 1867
  tasks: 2
  commits: 2
plan_head_before: f4d43bf38d407854ee4d9c83a19026d08a535412
plan_head_after: 3ddc5adde6d13d2d3d657883df02d8441cf4a4a3

tech-stack:
  added: []
  patterns:
    - "One-shot Compose services guarded by a state check (init on gaia.db, register on the client key) so a second up is a no-op"
    - "Passphrase reaches containers only as a file-backed Compose secret; every service runs as the host UID:GID with cap_drop ALL"
    - "Server certificate issued for the dialled service name (--server-name daemon) before init"

key-files:
  created:
    - deploy/docker/compose.yaml
    - deploy/docker/Dockerfile.gaia
    - deploy/docker/seed/policy.json
    - deploy/docker/app/main.go
    - deploy/docker/app/go.mod
    - deploy/docker/app/Dockerfile
  modified: []

key-decisions:
  - "go.mod declares go 1.26.0 (the libs/go version) although a scratch go get recorded 1.26.1; the pinned pseudo-version is v0.0.0-20261217095153-298c65e4a24d (commit 298c65e, on origin/main)"
  - "No host port is published for the daemon; only containers on the Compose network reach it"
  - "The admin service is built from the same image and is reached with docker compose run --rm admin <command>"

patterns-established:
  - "Healthcheck gaia status | grep -q unlocked gates dependents on an unlocked daemon, not merely a started process"

requirements-completed: [INTEG-01]

coverage:
  - id: D1
    description: "One docker compose up -d --build from a copy of deploy/docker reaches an unlocked daemon, registers sample-app and runs the sample app"
    requirement: INTEG-01
    verification:
      - kind: e2e
        ref: "Task 2 automated verify (plan), run against a temp copy with a generated 0600 passphrase file: hero-stack-ok conditions all met"
        status: pass
    human_judgment: false
  - id: D2
    description: "App prints exactly 'sample-app: read production/database_url over mTLS (35 characters)' with verification left on"
    requirement: INTEG-01
    verification:
      - kind: e2e
        ref: "docker compose logs app after up; grep -c Insecure deploy/docker/app/main.go == 0"
        status: pass
    human_judgment: false
  - id: D3
    description: "Daemon restart re-unlocks from the passphrase file; a second up leaves init and register as no-ops"
    requirement: INTEG-01
    verification:
      - kind: e2e
        ref: "docker compose restart daemon, then docker compose run --rm app printed the proof line (rc 0, init and register exited 0 again)"
        status: pass
    human_judgment: false
  - id: D4
    description: "Passphrase never an environment value; every service non-root with all capabilities dropped"
    requirement: INTEG-01
    verification:
      - kind: other
        ref: "compose config check plus grep for GAIA_PASSPHRASE(=|:) in compose.yaml and Dockerfile.gaia (none); 5 user anchors and 5 hardening anchors"
        status: pass
    human_judgment: false

duration: 33min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 06: Hero Compose Stack Summary

**One `docker compose up -d --build` reaches an unlocked daemon from a 0600 passphrase secret file, registers sample-app into a shared bundle, and a 41-line Go service using `libs/go` reads a seeded secret over mTLS.**

## Performance

- **Duration:** 33 min
- **Completed:** 2026-12-18T20:23:11Z
- **Tasks:** 2
- **Files created:** 6

## Accomplishments
- Compose stack `gaia-hero` with `init`, `daemon`, `register`, `app` and an `admin` service under profile `tools`. `init` generates a certificate for the name `daemon` and initialises once; `daemon` is a plain `gaia start --passphrase-file`; `register` writes the `sample-app` bundle and imports an optional seed.
- Passphrase only as a file-backed `secrets:` entry mounted at `/run/secrets/gaia_passphrase`; `.env` carries the path, never the value.
- Hardening on all five services: `user: ${GAIA_UID}:${GAIA_GID}`, `cap_drop: [ALL]`, `no-new-privileges`. The daemon has `stop_grace_period: 10s` (over the 5 s forced exit) and `restart: on-failure:3`; no host port is published.
- Sample app proven end to end on an arm64 engine: proof line `sample-app: read production/database_url over mTLS (35 characters)`, then `restart daemon` followed by `run --rm app` printed it again (the daemon re-unlocked, init and register were no-ops).
- Bundle modes from `register -o`: directory 0700, `ca.crt` and `.crt` 0644, `.key` 0600.

## Task Commits

1. **Task 1: Compose stack** - `2e5900c` (feat)
2. **Task 2: Sample Go service and app service** - `3ddc5ad` (feat)

## Files Created/Modified
- `deploy/docker/compose.yaml` - the hero stack
- `deploy/docker/Dockerfile.gaia` - runtime image copying `bin/gaia`
- `deploy/docker/seed/policy.json` - read and list on `sample-app/production/*`
- `deploy/docker/app/main.go` - sample consumer (reads `GAIA_ADDRESS`, `GAIA_CA_CERT`, `GAIA_CLIENT_CERT`, `GAIA_CLIENT_KEY`; prints only the length)
- `deploy/docker/app/go.mod` - pins `libs/go` to a pushed pseudo-version plus the indirect requirements; no checksum file committed
- `deploy/docker/app/Dockerfile` - `golang:1.26-alpine` build running `go mod tidy`, then `alpine:3.22`

## Decisions Made
- `go.mod` states `go 1.26.0` to match `libs/go/go.mod`, not the `1.26.1` that a scratch `go get` wrote.
- Seed values are not committed: `seed/secrets.json` is optional in `register`, supplied by the reader (the guide, Plan 07) or the harness; the verify wrote its own throwaway seed.

## Deviations from Plan

### Auto-fixed Issues

None to code. One verification-environment adjustment:

**1. [Rule 3 - Blocking] `make guide-binary GOOS=linux` names the output after the host OS under GNU Make 3.81**
- **Found during:** Task 2 verify
- **Issue:** The Makefile derives the output name from `$(shell go env GOOS)`; macOS ships Make 3.81, which does not pass command-line variables to `$(shell)`. The build was a correct Linux ELF but was named `gaia-darwin-arm64`, so the verify's `cp bin/guide/gaia-linux-$arch` would fail.
- **Fix:** Re-ran as `make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64`, then ran the rest of the plan's verify unchanged. No file in the repo was changed.
- **Follow-up for the owner of the Makefile target:** Plan 07's guide and Plan 08's harness should pass `GUIDE_GOOS`/`GUIDE_GOARCH` too, or the target should read `GOOS`/`GOARCH` from the environment.

**Total deviations:** 1 environment workaround (Rule 3), no code changes.

## Issues Encountered
- Compose warns `Found multiple config files with supported names: compose.yaml, docker-compose.yml` while the stale `docker-compose.yml` is beside the new file; it uses `compose.yaml`, so nothing breaks. Plan 19 removes the stale files and the warning goes with them.
- A `rm -rf` of the verify's temp directory built with `$(cat ...)` was blocked by a safety check; the run's `docker compose down -v` had already finished, and the directory was removed afterwards by literal path.

## User Setup Required

None - no external service configuration required.

## Known Stubs

None. `seed/secrets.json` is intentionally absent: `register` imports it only when present (the guide writes it).

## Threat Flags

None. No new network endpoints beyond the planned in-network `daemon:50051`; no host port is published.

## Next Phase Readiness
- Plan 07 can deliver these files through heredocs and Plan 08 can use them as the golden solution; the byte-for-byte drift test should compare against these paths.
- The proof line and bundle paths (`/creds/ca.crt`, `/creds/sample-app.{crt,key}`) are the contract the guide's last step asserts.

## Self-Check: PASSED

- All six created files exist on disk (compose.yaml, Dockerfile.gaia, seed/policy.json, app/main.go, app/go.mod, app/Dockerfile).
- Commits `2e5900c` and `3ddc5ad` are ancestors of HEAD.
- Acceptance: stop_grace_period count 1, service_completed_successfully 1, `--server-name daemon` 1, cap_drop 1; `Insecure` in main.go 0; `GetSecret(ctx, "production", "database_url")` 1; main.go 41 lines (limit 45); committed go.sum files 0.

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-18*
