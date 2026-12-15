---
phase: 02-docs-site-drift-proof-reference
plan: 02
subsystem: cli-daemon
tags: [go, cobra, grpc, signals, graceful-shutdown, json-output]

requires:
  - phase: 01
    provides: "passphrase-file self-unlock, UAT 11 interrupt harness, doctor --json stdout contract"
provides:
  - "gaia clients register --json writes exactly one JSON document to stdout; progress line goes to stderr"
  - "Daemon.RequestStop and ErrStartInterrupted"
  - "SIGINT/SIGTERM handler (cmd/signals.go) wired into gaia start and gaia dev"
  - "Master key zeroed on every Start exit path"
affects: [02-09 (rewrites the UAT 11 'accepted as-is' row in PROJECT.md Key Decisions), 02-01 generated CLI reference]

actuals:
  tokens: 4550
  tasks: 2
  commits: 2

plan_head_before: e11a547969b482b0dc3be5694794287b05dc3417
plan_head_after: 8619b819ba8d101c5b7289990411b46eeb52afb6
commits: 2

tech-stack:
  added: []
  patterns:
    - "Signal handler as a small injectable goroutine (watchShutdown) with fake stopper and exit func for tests"
    - "Pre-listen non-blocking stop check so no listener can bind after a stop request"

key-files:
  created:
    - apps/gaia/cmd/signals.go
    - apps/gaia/cmd/signals_test.go
    - apps/gaia/daemon/shutdown_test.go
  modified:
    - apps/gaia/cmd/clients.go
    - apps/gaia/cmd/clients_test.go
    - apps/gaia/cmd/daemon.go
    - apps/gaia/cmd/dev.go
    - apps/gaia/daemon/daemon_lifecycle.go
    - apps/gaia/e2e/uat_test.go

key-decisions:
  - "Progress line goes to stderr in every mode (not gated on --json), so human output text is unchanged and scripts see a clean stdout"
  - "Signal grace period is 5s (shutdownGrace) per the plan; a graceful GracefulStop that outlasts it is force-exited with 128+signal"
  - "gaia dev exits 128+signal on an interrupted start the same way gaia start does"

requirements-completed: [REF-01]

coverage:
  - id: D1
    description: "register --json stdout parses as a single JSON document; progress line on stderr"
    requirement: REF-01
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/clients_test.go#TestRegisterProgress_WritesToStderrOnly"
        status: pass
      - kind: e2e
        ref: "apps/gaia/e2e/uat_test.go#TestUAT04to07_UnattendedChain/UAT05 register --json stdout is a single JSON document"
        status: pass
  - id: D2
    description: "SIGTERM/SIGINT take the graceful path; interrupted start exits 143/130 with no listener and key wiped"
    requirement: REF-01
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/shutdown_test.go (TestStartInterrupted_BindsNothingAndWipesKey, TestRequestStop_Idempotent, TestGracefulStop_WipesKey)"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/signals_test.go (TestWatchShutdown_*, TestExitCodeForSignal)"
        status: pass
      - kind: e2e
        ref: "apps/gaia/e2e/uat_test.go#TestUAT11_InterruptBetweenPassphraseReadAndUnlock"
        status: pass

status: complete
---

# Phase 2 Plan 02: register --json purity and signal-driven graceful shutdown Summary

`gaia clients register --json | jq .` now works, and SIGINT/SIGTERM to `gaia start` (and `gaia dev`) take the same graceful path as `gaia stop`, with the master key zeroed on every Start exit path.

## Accomplishments

- **Task 1 (4a839fc):** Extracted `printRegisterProgress(io.Writer, name)` and call it with `cmd.ErrOrStderr()`. The text is unchanged. No other stdout writes exist in the `--json` branch. The UAT05 "single JSON document" subtest is now gating: the KNOWN DEFECT skip is gone, it `t.Fatalf`s with the first stdout line on an unmarshal failure, and it also asserts `client_name` and that stderr carries the progress line.
- **Task 2 (8619b81):**
  - `Daemon.RequestStop()` closes `stopChannel` through `stopOnce`; the gRPC `Stop` handler uses it.
  - `ErrStartInterrupted` is returned when a stop was requested before the listener bound. The non-blocking check sits immediately before `net.Listen`, closes the audit logger, calls `LockDB()`, and sets status stopped.
  - `LockDB()` now runs on the graceful exit, the `errChan` exit and the listen-error exit, so the key is zeroed and the DB closed on every path.
  - `cmd/signals.go` adds `watchShutdown`, `notifyShutdown`, `exitCodeForSignal` and `shutdownGrace` (5s). A second signal or grace expiry forces exit 128+signal; `release()` is idempotent and guarantees exit is never called afterwards.
  - Wired into `startCmd` (before `Start`, released right after it returns, before ephemeral cleanup) and `devCmd`. An `ErrStartInterrupted` prints `daemon start interrupted by <signal>; no listener was bound` to stderr and exits 128+signal.
  - UAT 11 now asserts exit codes 143 (SIGTERM) and 130 (SIGINT), keeps `Signaled` for SIGKILL, keeps the no-listener and no-passphrase assertions, and asserts exit 0 for the control run's SIGTERM. The doc comment describes the handler.

## Verification

- `go test ./...` (apps/gaia, `GOWORK=off`): all packages pass, including e2e. UAT 11 passed 4 consecutive runs.
- `go vet ./...` clean; `GOOS=windows GOARCH=amd64|arm64 go build ./...` and native `go build ./...` succeed.
- No `Use:`/`Short:`/`Long:` or flag usage line changed in `git diff -- apps/gaia/cmd`.
- Acceptance greps: `signal.Notify` only in `cmd/signals.go`; `RequestStop` x1; `ErrStartInterrupted` in `cmd/daemon.go`; `notifyShutdown` in `cmd/dev.go`; the old `fmt.Printf("Registering new client` and the `KNOWN DEFECT: register --json` text are gone.

## Deviations from Plan

### Auto-fixed Issues

None to code behaviour. Two environment/scope notes:

**1. [Rule 3 - Blocking] `GOWORK=off` needed to run go commands in the worktree**
- **Found during:** Task 1 verify
- **Issue:** An ancestor `go.work` (outside this worktree's checkout) excludes the worktree path, so `go test ./cmd/...` fails with "directory prefix cmd does not contain modules listed in go.work".
- **Fix:** Ran all go commands with `GOWORK=off`. No repository file changed. `make test` itself was not used for the same reason; the equivalent `go test ./...` in `apps/gaia` was run.

**2. [Scope] `gaia dev` interrupted-start exit**
- The plan said only to install the handler in `devCmd`. I also made `devCmd` map `ErrStartInterrupted` (surfaced via `waitForDaemon`'s `%w`) to the same 128+signal exit, so the two commands behave identically. Small addition; no help text affected.

## Deferred Issues / Notes

- `go test -race` on the daemon package reports data races that predate this plan: the `d.status` field is read unsynchronized by `waitForStatus`/`Status()` in the existing test helpers. Verified with `TestSelfUnlockFromPassphraseFile` (15 race reports, untouched by this plan). The new `cmd` tests are race-clean. Not fixed (out of scope).
- `gofmt -l` lists `cmd/certs.go` and `cmd/policy_test.go`, neither modified here (pre-existing).
- The 5s grace also bounds a graceful drain of in-flight RPCs on a running daemon (the gRPC GracefulStop timeout is 30s). This follows the plan as written; a drain longer than 5s after the first signal is force-exited with 128+signal.
- CLAUDE.md says daemon tests use an in-memory BoltDB; none exists, so `shutdown_test.go` uses `t.TempDir()` like the other Start-capable daemon tests (justified in the plan).
- Plan 09 Task 2 should rewrite the PROJECT.md UAT 11 Key Decisions row; not touched here (code-only plan).

## Known Stubs

None.

## Threat Flags

None. The only new surface is OS signal handling, covered by T-02-06 through T-02-08 in the plan's threat model.

## Self-Check: PASSED

- apps/gaia/cmd/signals.go, signals_test.go, daemon/shutdown_test.go: present.
- Commits 4a839fc and 8619b81 are in HEAD history.
