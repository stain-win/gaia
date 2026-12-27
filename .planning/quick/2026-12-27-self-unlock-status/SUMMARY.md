---
phase: quick
plan: 2026-12-27-self-unlock-status
subsystem: daemon
tags: [daemon, lifecycle, status, unlock, passphrase-file, shutdown, flaky-test]

requires: []
provides:
  - "Daemon.Status() reports \"starting\" until Start has bound the listener, including after a self-unlock from a passphrase file or the ephemeral auto-unlock"
affects: [daemon, cmd-dev, ci]

actuals:
  tokens: 746
  tasks: 2
  commits: 2
plan_head_before: 9e1048b65099907029c639a6eaa0605cc06c52a4
plan_head_after: 414a48165c6a505c68788f687218ca9b2e2ae286

tech-stack:
  added: []
  patterns: []

key-files:
  created:
    - apps/gaia/daemon/unlock_status_test.go
  modified:
    - apps/gaia/daemon/daemon_crypto.go

key-decisions:
  - "UnlockDB leaves StatusStarting alone and promotes every other state to StatusRunning as before; Start remains the only place a starting daemon becomes running, after net.Listen"
  - "isLocked is still cleared unconditionally: only the status is held back, the unlock itself is unchanged"
  - "Start, its pre-bind stop check (PR #13) and the test helper startExpectSelfUnlocked are untouched"

requirements-completed: []

coverage:
  - id: D1
    description: "A daemon in StatusStarting keeps reporting \"starting\" after UnlockDB and is unlocked; stopped and running-locked daemons still report \"unlocked\""
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/unlock_status_test.go#TestUnlockDB_StatusByDaemonState"
        status: pass
    human_judgment: false
  - id: D2
    description: "TestSelfUnlockFromPassphraseFile no longer fails with ErrStartInterrupted on macOS"
    verification:
      - kind: integration
        ref: "cd apps/gaia && GOWORK=off go test ./daemon/ -run TestSelfUnlockFromPassphraseFile -count=10 (10 of 10 pass; 3 of 3 failed at 9e1048b)"
        status: pass
    human_judgment: false

duration: 30min
completed: 2026-12-27
status: complete
---

# Quick task 2026-12-27-self-unlock-status: a starting daemon no longer reports "unlocked" Summary

**`UnlockDB` no longer marks a daemon running while `Start` is still in progress, so `Status()` says "starting" until the listener is bound. `TestSelfUnlockFromPassphraseFile` failed 3 of 3 runs before and passes 10 of 10 after; no test, helper or stop check was loosened.**

## Performance

- **Duration:** about 30 min (not timed from the first step)
- **Completed:** 2026-12-27T13:51Z
- **Tasks:** 2
- **Files modified:** 2 (1 created, 1 modified)

## What was wrong

- `Daemon.Status()` (`daemon/daemon.go:117`) returns "locked" or "unlocked" whenever `d.status == StatusRunning`, and the raw status otherwise.
- `Start` (`daemon/daemon_lifecycle.go`) sets `StatusStarting`, loads TLS credentials, opens the database, self-unlocks from the passphrase file, builds the gRPC server, does the non-blocking check of `d.stopChannel` that returns `ErrStartInterrupted` (PR #13, ac493a6), calls `net.Listen`, and only then sets `StatusRunning`.
- `UnlockDB` (`daemon/daemon_crypto.go`) set `d.isLocked = false` and `d.status = StatusRunning` itself. During `Start`'s self-unlock the daemon therefore reported "unlocked" with no listener bound.
- `startExpectSelfUnlocked` waits for `Status() == "unlocked"` and then closes the stop channel. When that landed before the stop check, `Start` correctly refused to bind and returned `ErrStartInterrupted`, which the test reports as `Start returned error after shutdown`.
- The daemon was wrong, not the test: it claimed to be running while it was still starting. On this machine the window is wide enough to hit on every run; on Linux CI it is not.

All four points of the handed-over analysis were checked against the code and hold. Reproduced at 9e1048b: 3 runs, 3 failures, each in the subtest `correct passphrase mode 0600 self-unlocks`.

## What changed

### 1. `apps/gaia/daemon/unlock_status_test.go` (new, written first)

`TestUnlockDB_StatusByDaemonState`, table-driven over the state the daemon is in when `UnlockDB` is called:

| State before `UnlockDB` | `Status()` after | At 9e1048b |
|-------------------------|------------------|------------|
| `StatusStarting` | "starting" | FAIL: got "unlocked" |
| `StatusStopped` | "unlocked" | pass |
| `StatusRunning`, locked | "unlocked" | pass |

Every row also asserts `d.locked()` is false, so "starting" cannot be satisfied by an unlock that silently did nothing. The test sets the state directly and calls `UnlockDB` once: no goroutine, no polling, no timing. Before the fix it failed 3 of 3 runs on the first row only.

### 2. `apps/gaia/daemon/daemon_crypto.go`

`UnlockDB` sets `d.status = StatusRunning` only when `d.status != StatusStarting`. The doc comment and an inline comment say why. 9 lines added, 1 removed.

### Callers checked

| Caller | State when it runs | Effect |
|--------|--------------------|--------|
| `daemon/passphrase.go:74` (self-unlock in `Start`) | starting | status now stays "starting" until the bind |
| `daemon/daemon_lifecycle.go:79` (ephemeral auto-unlock in `Start`) | starting | same; the same defect was present here |
| `daemon/grpc_service.go:220` (Unlock RPC) | running | unchanged |
| `cmd/dev.go:162` (`gaia dev` auto-unlock) | running, after `waitForDaemon` | unchanged |
| tests that call `UnlockDB` without `Start` | stopped | unchanged, still promoted to running |

`Start` sets `StatusRunning` and `isLocked` itself after `net.Listen` (lines 183-186), so both in-`Start` callers end in the same final state as before. No real caller breaks, so the preferred fix was applied as specified.

Side effect worth knowing: anything that polls `Status()` for "locked" or "unlocked" as its readiness signal (`waitForDaemon` in `cmd/dev.go`, `waitForStatus` in the daemon tests) now gets that signal only after the bind when `Start` unlocks by itself. Whether `gaia dev` can be run with a passphrase file configured was not checked; `cmd/dev.go` does not set one.

PR #13's guarantee is untouched: `daemon/daemon_lifecycle.go` is not modified.

## Task Commits

1. **Regression test (red)** - `23f3ba7` (test)
2. **UnlockDB keeps StatusStarting** - `414a481` (fix)

## Gates

All from `apps/gaia`, on the tree of 414a481.

| Gate | Result |
|------|--------|
| `GOWORK=off go build ./...` | exit 0 |
| `GOWORK=off go vet ./...` | exit 0 |
| `gofmt -l .` | exit 0, prints nothing |
| `GOWORK=off go test ./... -count=1` | exit 0, 15 packages ok, 0 failed (5 have no test files) |
| `GOWORK=off go test -race ./daemon/... -count=1` | exit 0, 1 package ok, 0 data races reported |
| `GOWORK=off go test ./daemon/ -run TestSelfUnlockFromPassphraseFile -count=10` | exit 0, 10 of 10 runs pass (90 subtests), 0 failed |
| `GOWORK=off go test ./daemon/ -run TestUnlockDB_StatusByDaemonState -count=1` | exit 0, 3 of 3 rows pass (1 of 3 failed before the fix) |
| `GOWORK=off golangci-lint run ./...` (v2.11.1) | exit 0, `0 issues.` |

## Deviations from Plan

None. The preferred fix was applied. No file outside `apps/gaia/daemon/` and this directory was changed; `.planning/STATE.md` and `.planning/state.json` were not touched.

## Issues Encountered

None.

## Known open items

- Not run: `GOOS=linux` lint and vet, the e2e/Docker guide jobs, `libs/` tests. None of them were asked for and the change does not reach them.
- `UnlockDB` on a never-started daemon still sets `StatusRunning`, so `Status()` reports "unlocked" for a daemon with no listener in that case too. The task said to keep that behaviour for callers that unlock without `Start`, so it is recorded here and not changed.

## Self-Check: PASSED

- Commits 23f3ba7 and 414a481 are ancestors of HEAD.
- Both key files exist; `git status --short` was empty before this file was written.
