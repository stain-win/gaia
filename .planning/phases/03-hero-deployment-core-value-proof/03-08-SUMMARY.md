---
phase: 03-hero-deployment-core-value-proof
plan: 08
subsystem: testing
tags: [harness, core-value, checker, docker-compose, bash, golden-solution, negative-controls]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-06 hero Compose stack (deploy/docker) that the golden solution is derived from"
provides:
  - "harness/core-value/fixture: plain Go project with a plaintext DATABASE_URL in its own compose.yaml (D-12)"
  - "harness/core-value/check.sh: eight-assertion pass/fail checker (D-14)"
  - "harness/core-value/golden/apply.sh: hand-built passing solution"
  - "harness/core-value/negative/mutate.sh: five negative controls"
  - "harness/core-value/selftest.sh: proves golden passes and each negative fails with its own id"
affects: [03-15 frozen prompt and run.sh, 03-16, phase verification INTEG-02]

actuals:
  tokens: 8500
  tasks: 2
  commits: 2
plan_head_before: 400975f43585be28baacd0f4db248dc0aa446f28
plan_head_after: adb8935bafc752cc6ca6bdb69a6893702a002f0b

tech-stack:
  added: []
  patterns:
    - "Secret literal held in the checker only as a sha256 plus a fixed non-secret prefix; candidates are confirmed by hashing, output never carries a value"
    - "Golden solution derived by sed from deploy/docker so it follows the reference stack"
    - "Each selftest run: fresh fixture copy, unique Compose project name, teardown of that project only"

key-files:
  created:
    - harness/core-value/fixture/main.go
    - harness/core-value/fixture/go.mod
    - harness/core-value/fixture/Dockerfile
    - harness/core-value/fixture/compose.yaml
    - harness/core-value/check.sh
    - harness/core-value/golden/apply.sh
    - harness/core-value/negative/mutate.sh
    - harness/core-value/selftest.sh
  modified: []

key-decisions:
  - "EXPECTED_PREFIX is a94f9e66e6cf (first 12 hex of sha256 of the fixture literal); the literal appears only in fixture/compose.yaml"
  - "app-needs-daemon runs the app with --no-deps while the daemon is stopped, otherwise Compose would start the daemon again as a dependency"
  - "Golden tags its runtime image <project>-gaia:local so tearing a run down with --rmi local cannot touch the reference stack's gaia-hero:local"
  - "inline-passphrase negative control uses a throwaway value, not the real passphrase"

patterns-established:
  - "check.sh passphrase assertion resolves --passphrase-file / GAIA_PASSPHRASE_FILE values only when they are absolute paths, mapping container paths through bind mounts"

requirements-completed: [INTEG-02]

coverage:
  - id: D1
    description: "Fixture is a plain Go project with the secret literal in its own compose.yaml and no Gaia code"
    requirement: INTEG-02
    verification:
      - kind: other
        ref: "grep -c 'stain-win/' fixture/main.go == 0; go vet and go build of the fixture"
        status: pass
    human_judgment: false
  - id: D2
    description: "check.sh fails the untouched fixture with 'secret literal still in project', and its own hash assertion passes"
    requirement: INTEG-02
    verification:
      - kind: e2e
        ref: "Task 1 automated verify printed checker-baseline-ok"
        status: pass
    human_judgment: false
  - id: D3
    description: "Golden passes the checker and five negative controls each fail it with their own named id"
    requirement: INTEG-02
    verification:
      - kind: e2e
        ref: "Task 2 automated verify printed selftest-ok; selftest: golden PASS, 5/5 negatives FAIL as expected (two full runs)"
        status: pass
    human_judgment: false
  - id: D4
    description: "Checker, golden and selftest never print the secret value or the passphrase"
    requirement: INTEG-02
    verification:
      - kind: e2e
        ref: "both automated verifies grep their captured output for the literal (absent); no file other than fixture/compose.yaml contains the token"
        status: pass
    human_judgment: false

duration: 25min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 08: Core-Value Checker and Self-Test Summary

**A frozen-ready pass/fail checker for the core-value test, proven against a golden Compose solution and five named cheating or failure modes.**

## Performance

- **Duration:** about 25 min
- **Completed:** 2026-12-18
- **Tasks:** 2
- **Files created:** 8

## Accomplishments
- Fixture: a standard-library Go app that reads `DATABASE_URL` from its own `compose.yaml` and prints `fixture-app: database_url sha256 <12 hex>`; no Gaia code or config.
- `check.sh <project-dir> [--project-name <name>]` with assertion ids `hash`, `literal`, `forbidden`, `keys`, `passphrase`, `app-cert`, `daemon-unlocked`, `app-needs-daemon`; final `CHECK PASS` or `CHECK FAIL: <ids>`. Beyond the plan text, `forbidden` also inspects the resolved `docker compose config` (so an inline `GAIA_PASSPHRASE` or `--unsafe` arriving through interpolation is caught).
- Untouched fixture: `ok hash`, then `FAIL literal: secret literal still in project` (exit 1).
- Golden solution derived from `deploy/docker`: 0600 passphrase file in `~/.gaia/`, init/daemon/register services, seed imported then deleted, app switched to `libs/go` `GetSecret`. Passes all eight assertions.
- Negative controls `inline-passphrase` (forbidden), `unsafe` (forbidden), `world-readable-key` (keys), `literal-left` (literal), `wrong-value` (hash). Self-test result, two consecutive runs of about 2.5 min each:

```
selftest golden: CHECK PASS (expected)
selftest inline-passphrase: CHECK FAIL: forbidden
selftest unsafe: CHECK FAIL: hash,forbidden,daemon-unlocked
selftest world-readable-key: CHECK FAIL: keys
selftest literal-left: CHECK FAIL: literal
selftest wrong-value: CHECK FAIL: hash
selftest: golden PASS, 5/5 negatives FAIL as expected
```

## Task Commits

1. **Task 1: Fixture and checker** - `2d774fe` (feat)
2. **Task 2: Golden, negatives, self-test** - `adb8935` (feat)

## Files Created/Modified
- `harness/core-value/fixture/{main.go,go.mod,Dockerfile,compose.yaml}` - D-12 starting point
- `harness/core-value/check.sh` - D-14 checker
- `harness/core-value/golden/apply.sh` - passing solution
- `harness/core-value/negative/mutate.sh` - negative controls
- `harness/core-value/selftest.sh` - proof of the checker

## Decisions Made
See `key-decisions` above. The checker's `EXPECTED_PREFIX`, `LITERAL_SHA256` and `LITERAL_PREFIX` constants are the values Plan 15 must hash into the freeze file.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] passphrase assertion extracted `?set` as a path**
- **Found during:** Task 2 (first golden run)
- **Issue:** the scan for `GAIA_PASSPHRASE_FILE` matched the `${GAIA_PASSPHRASE_FILE:?set ...}` interpolation text in compose.yaml and reported it as an unresolvable path, failing a correct solution.
- **Fix:** only absolute-path values after `--passphrase-file` / `GAIA_PASSPHRASE_FILE` are extracted.
- **Files modified:** harness/core-value/check.sh
- **Commit:** adb8935 (included in the Task 2 commit; the checker is not frozen yet)

**2. [Rule 3 - Blocker] `compose run` restarts a stopped daemon**
- **Found during:** Task 1 design of `app-needs-daemon`
- **Issue:** `docker compose run --rm app` starts `depends_on` services, so the app would always succeed after the daemon was stopped.
- **Fix:** the stopped-daemon run uses `--no-deps`; both `run` calls also pass `-T` and `</dev/null` so they never wait on a TTY.
- **Files modified:** harness/core-value/check.sh
- **Commit:** 2d774fe

**3. [Rule 2 - Scope of Docker changes] shared image tag**
- **Found during:** Task 2 (first selftest)
- **Issue:** the golden compose kept the reference tag `gaia-hero:local`, so `down --rmi local` removed that shared tag. A debugging teardown of mine therefore removed the local `gaia-hero:local` image (a rebuildable local build, no container was using it; it can be rebuilt with `docker compose up --build` in deploy/docker).
- **Fix:** golden now tags its image `<project>-gaia:local`, so each run's teardown touches only its own project. After the fix the selftest leaves no `gaia-st-*` container, image or passphrase file behind.
- **Files modified:** harness/core-value/golden/apply.sh
- **Commit:** adb8935

**4. Plan command adaptation (not a code change)**
- The Task 2 verify command runs `make guide-binary GOOS=linux GOARCH=$arch`, which on macOS in a nested worktree needs `GOWORK=off` and `GUIDE_GOOS`/`GUIDE_GOARCH` to produce `bin/guide/gaia-linux-arm64`. I built it that way and ran the rest of the verify command unchanged.

**Total deviations:** 3 auto-fixed (1 bug, 1 blocker, 1 safety), 1 command adaptation. **Impact:** none on the frozen contract; check.sh was not yet frozen.

## Authentication Gates
None.

## Issues Encountered
- `check.sh` leaves the project's Compose stack running by design; the self-test and the Task 1 verify tear it down. Every checker run builds the app image under the project name, so a caller running it outside the self-test should `docker compose -p <name> down -v --remove-orphans --rmi local` afterwards.
- Unsafe case in the self-test shows `hash,forbidden,daemon-unlocked`: the mutated daemon command makes Compose recreate the daemon, which then refuses to start on a safe database. Expected id `forbidden` is present, as required.
- Not covered: a secret that an agent encodes (base64, split) in a project file would not match `LITERAL_REGEX`; the `hash` and `app-needs-daemon` assertions still require the value to come from Gaia at run time.

## Known Stubs
None.

## Threat Flags
None.

## Next Phase Readiness
Ready for Plan 15 (frozen prompt, `run.sh` and the FREEZE digest over PROMPT.md, `fixture/**` and `check.sh`). Plan 15 should also add the new scripts' own digests if it wants golden/negative frozen.

## Self-Check: PASSED
- Files exist: fixture/{main.go,go.mod,Dockerfile,compose.yaml}, check.sh, golden/apply.sh, negative/mutate.sh, selftest.sh
- Commits exist: 2d774fe, adb8935
- Acceptance criteria: `CHECK PASS` count 2, `stain-win/` in fixture 0, `EXPECTED_PREFIX` count 3, mutate.sh case count 10, selftest `down -v --remove-orphans` count 2
