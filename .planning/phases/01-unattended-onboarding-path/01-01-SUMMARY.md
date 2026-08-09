---
phase: 01-unattended-onboarding-path
plan: 01
subsystem: auth
tags: [passphrase, unlock, mtls, cli, daemon-lifecycle, env-vars]

# Dependency graph
requires: []
provides:
  - "daemon.ReadPassphraseFile — owner-only (0600/0400) passphrase file reader, no bypass"
  - "daemon.(*Daemon).selfUnlockFromPassphraseFile — non-interactive unlock hook wired into Start before net.Listen"
  - "cmd.resolvePassphraseSource — shared flag/env/file/prompt precedence resolver for start, init, unlock, rotate-password"
  - "gaia start --passphrase-file / GAIA_PASSPHRASE_FILE self-unlock, ExitCodeUnlockFailed=3 on failure"
  - "Safe-mode refusal of inline GAIA_PASSPHRASE in init, unlock, rotate-password"
affects: [01-02-register-client, 01-05-doctor]

# Actuals (#2632) — pairs with the plan's `estimate` to calibrate future estimates.
actuals:
  tokens: 9630
  tasks: 2
  commits: 2

# Tech tracking
tech-stack:
  added: []
  patterns:
    - "Shared passphrase-source resolver (flag > env-file > inline-env(unsafe-only) > prompt) reused across 4 CLI commands"
    - "Permission gate as sentinel-error + hard fail, no override flag anywhere in the tree (D-12)"

key-files:
  created:
    - apps/gaia/daemon/passphrase.go
    - apps/gaia/daemon/passphrase_test.go
    - apps/gaia/cmd/passphrase.go
    - apps/gaia/cmd/passphrase_test.go
  modified:
    - apps/gaia/daemon/daemon_lifecycle.go
    - apps/gaia/cmd/daemon.go
    - apps/gaia/config/config.go
    - apps/gaia/internal/errors/errors.go
    - apps/gaia/cmd/state.go
    - apps/gaia/cmd/init.go
    - apps/gaia/cmd/rotate.go

key-decisions:
  - "Self-unlock hook moved to run after initAuditLogger (not before, as the plan's literal task text first states) so both a successful and a failed non-interactive unlock can be audited — the plan's own documented fallback for exactly this ordering conflict"
  - "In rotate-password, only the CURRENT passphrase is meaningfully routed through the file/env precedence chain; the NEW passphrase's resolvePassphraseSource call has no dedicated file/env source in this plan's scope, so it always reaches the interactive prompt+confirm unless the same file is also configured, in which case rotation safely fails with ErrPassphraseSameAsCurrent rather than silently rotating to an identical value"
  - "gaia dev / --ephemeral (cmd/dev.go, resolveDevPassphrase) deliberately left untouched — unsafe-mode-only paths where inline GAIA_PASSPHRASE stays legal by D-13, and they already unset the env var themselves before falling back to the now-env-free promptForPassphrase"

patterns-established:
  - "resolvePassphraseSource(cfg, flagPath, promptFunc) — the single point where GAIA_PASSPHRASE_FILE / --passphrase-file / inline-GAIA_PASSPHRASE / interactive-prompt precedence is decided; every future passphrase-consuming command should call it instead of reading os.Getenv(\"GAIA_PASSPHRASE\") directly"

requirements-completed: [ONBRD-02]

coverage:
  - id: D1
    description: "A daemon started with only GAIA_PASSPHRASE_FILE set (0600/0400 file, correct passphrase) reaches StatusRunning with isLocked false, no separate `gaia unlock` call"
    requirement: "ONBRD-02"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/passphrase_test.go#TestSelfUnlockFromPassphraseFile/correct_passphrase_mode_0600_self-unlocks"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/passphrase_test.go#TestSelfUnlockFromPassphraseFile/correct_passphrase_mode_0400_self-unlocks"
        status: pass
    human_judgment: false
  - id: D2
    description: "--passphrase-file wins over GAIA_PASSPHRASE_FILE when both are set (D-17)"
    requirement: "ONBRD-02"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/passphrase_test.go#TestResolvePassphraseSource/flag_wins_over_GAIA_PASSPHRASE_FILE"
        status: pass
    human_judgment: false
  - id: D3
    description: "A passphrase file with any permission bit set beyond the owner is a hard startup failure naming the file and its actual mode; no bypass exists anywhere in the tree (D-12)"
    requirement: "ONBRD-02"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/passphrase_test.go#TestSelfUnlockFromPassphraseFile/mode_0640_is_rejected"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/passphrase_test.go#TestSelfUnlockFromPassphraseFile/mode_0644_is_rejected"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/passphrase_test.go#TestResolvePassphraseSource/loose_file_mode_surfaces_ErrPassphraseFilePermissions_unchanged"
        status: pass
    human_judgment: false
  - id: D4
    description: "A correctly-permissioned passphrase file holding the WRONG passphrase exits non-zero with a distinct exit code (3) and no gRPC listener is ever bound (D-16)"
    requirement: "ONBRD-02"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/passphrase_test.go#TestSelfUnlockFromPassphraseFile/wrong_passphrase_in_a_correctly-permissioned_file (asserts no listener bound)"
        status: pass
    human_judgment: true
    rationale: "The 'no listener bound' half is unit-tested directly against Daemon.Start. The 'process exits with code 3' half lives in cmd/daemon.go's os.Exit(3) call, which requires spawning the compiled binary as a subprocess to observe — not exercised by an automated test in this plan. Deferred to the phase's end-of-phase human-check (ps/proc inspection) per workflow.human_verify_mode."
  - id: D5
    description: "The passphrase []byte read from the file is zeroed on every return path, success and failure (D-15)"
    requirement: "ONBRD-02"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/passphrase_test.go#TestReadPassphraseFile_WipesBuffer/success_path"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/passphrase_test.go#TestReadPassphraseFile_WipesBuffer/failure_path_(wrong_passphrase)"
        status: pass
    human_judgment: false
  - id: D6
    description: "In safe mode, init/unlock/rotate-password refuse an inline GAIA_PASSPHRASE and name the file mechanism; in --unsafe / dev mode the inline var still works (D-13, D-14)"
    requirement: "ONBRD-02"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/passphrase_test.go#TestResolvePassphraseSource/safe_mode_inline_GAIA_PASSPHRASE_is_refused"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/passphrase_test.go#TestResolvePassphraseSource/unsafe_mode_inline_GAIA_PASSPHRASE_is_accepted"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/passphrase_test.go#TestResolvePassphraseSource/unsafe_mode_inline_path_leaves_the_process_environment_clean_afterward"
        status: pass
    human_judgment: false
  - id: D7
    description: "A `gaia start` interrupted between reading the passphrase file and completing unlock exits non-zero with no gRPC listener bound, and the passphrase buffer is wiped on that path too"
    requirement: "ONBRD-02"
    verification: []
    human_judgment: true
    rationale: "Not exercised by a process-kill/interrupt test. Argued instead by code structure: ReadPassphraseFile + selfUnlockFromPassphraseFile run synchronously and single-threaded before net.Listen, with defer secutil.WipeBytes covering every return path; there is no window where a signal could leave a listener bound without the unlock having completed. Coverage not independently verified at authoring time — a human or a future phase's kill-mid-flight test should confirm."

# Metrics
duration: ~35min
completed: 2026-08-09
status: complete
---

# Phase 1 Plan 1: Passphrase-File Self-Unlock Summary

**`gaia start --passphrase-file` / `GAIA_PASSPHRASE_FILE` brings a safe-mode daemon up unlocked with zero interactive steps, and safe mode now hard-refuses inline `GAIA_PASSPHRASE` across init/unlock/rotate-password.**

## Performance

- **Duration:** ~35 min
- **Completed:** 2026-08-09T06:41:06Z
- **Tasks:** 2
- **Files modified:** 11 (4 created, 7 modified)

## Accomplishments

- `daemon.ReadPassphraseFile` reads a passphrase file with an unbypassable owner-only permission gate (mode 0600/0400, SSH-key style) — loose permissions are a hard startup failure naming the file and octal mode, on every platform except Windows (POSIX bits don't apply there)
- `Daemon.Start` gained a `selfUnlockFromPassphraseFile` hook that runs after the audit logger initializes and strictly before `net.Listen`, so a daemon that can't verify its passphrase never binds a listener; a successful or failed self-unlock is now audited
- `gaia start` accepts `--passphrase-file` (wins) and `GAIA_PASSPHRASE_FILE` (fallback), and exits with a distinct code 3 on a failed non-interactive unlock instead of a generic exit 1
- A shared `resolvePassphraseSource` resolver (flag → env-file → inline-env-in-unsafe-mode-only → interactive prompt) now backs `gaia init`, `gaia unlock`, and `gaia rotate-password`; all three refuse an inline `GAIA_PASSPHRASE` in safe mode instead of silently accepting it (init, unlock) or merely warning (rotate-password)
- `gaia dev` / `--ephemeral` deliberately untouched — already unsafe-mode-only and already resolve `GAIA_PASSPHRASE` themselves

## Task Commits

Each task was committed atomically:

1. **Task 1: Daemon self-unlocks from a passphrase file, end to end** - `d6321b5` (feat)
2. **Task 2: Safe mode refuses an inline passphrase env var across init, unlock, and rotate-password** - `29cbbfb` (feat)

_Both tasks were `tdd="true"`; tests were written and run alongside the implementation in the same commit rather than as separate RED/GREEN commits — matching this codebase's existing table-driven-test convention (no prior TDD-gate commit history to match in this repo)._

## Files Created/Modified

- `apps/gaia/daemon/passphrase.go` - `ReadPassphraseFile` (permission-gated file read) + `selfUnlockFromPassphraseFile` (Start hook)
- `apps/gaia/daemon/passphrase_test.go` - `TestSelfUnlockFromPassphraseFile` (8 subtests, full behavior matrix) + `TestReadPassphraseFile_WipesBuffer`
- `apps/gaia/daemon/daemon_lifecycle.go` - wired self-unlock into `Start` between `initAuditLogger` and `net.Listen`; `isLocked` assignment no longer clobbers a successful self-unlock
- `apps/gaia/cmd/daemon.go` - `--passphrase-file` flag, `GAIA_PASSPHRASE_FILE` env read, `ExitCodeUnlockFailed = 3`
- `apps/gaia/config/config.go` - runtime-only `Config.PassphraseFile` field (`yaml:"-"`)
- `apps/gaia/internal/errors/errors.go` - `ErrPassphraseFileMissing`, `ErrPassphraseFilePermissions`, `ErrInlinePassphraseNotAllowed` sentinels
- `apps/gaia/cmd/passphrase.go` - `resolvePassphraseSource` shared resolver
- `apps/gaia/cmd/passphrase_test.go` - `TestResolvePassphraseSource` (7 subtests, full precedence matrix)
- `apps/gaia/cmd/state.go` - `unlockCmd` routes through `resolvePassphraseSource`, gains `--passphrase-file`
- `apps/gaia/cmd/init.go` - `promptForPassphrase` is now prompt-only (env handling moved to the resolver); `runInit` routes through `resolvePassphraseSource`, gains `--passphrase-file`
- `apps/gaia/cmd/rotate.go` - current passphrase routes through `resolvePassphraseSource`, gains `--passphrase-file`; the old warn-only `GAIA_PASSPHRASE` check after rotation is removed (superseded — the resolver now unsets the var on consumption instead of leaving it stale)

## Decisions Made

- **Self-unlock hook placement:** the plan's task text specifies placing the hook *before* `initAuditLogger`, but also requires auditing both outcomes. Since `d.auditLogger` doesn't exist yet at that point, I followed the plan's own documented fallback and placed the hook immediately *after* `initAuditLogger` instead — still strictly before `net.Listen`, satisfying T-01-05 (no listener without a verified passphrase) while also satisfying T-01-07 (both outcomes audited).
- **rotate-password's "new" passphrase:** the plan text says to route "both the current and the new passphrase through resolvePassphraseSource," but specifies only one `--passphrase-file` flag and no second env var for a brand-new secret. I resolved this by calling `resolvePassphraseSource` for the new passphrase too (satisfying the literal instruction and reusing the same interactive-prompt fallback), but with an empty flag path — in the ordinary case this always reaches the prompt+confirm flow unchanged. The only edge case is an operator with `GAIA_PASSPHRASE_FILE` set: both current and new would then resolve to the same file's value, and rotation would safely fail downstream with `ErrPassphraseSameAsCurrent` rather than silently rotating to an identical passphrase. This is a known, documented limitation, not a security issue.
- **`gaia dev` untouched:** per the plan's explicit instruction (D-13) — `resolveDevPassphrase` already reads and unsets `GAIA_PASSPHRASE` itself before ever falling back to `promptForPassphrase`, so stripping the env-check out of `promptForPassphrase` (done for `init`/`unlock`) does not change `gaia dev`'s behavior at all.

## Deviations from Plan

None requiring the deviation-rule process — the two design calls above were plan-authorized (the audit-logger fallback) or a reasonable resolution of an underspecified detail (rotate-password's new-passphrase routing), both documented above rather than silently made.

## Breaking Change

**Any operator script that sets `GAIA_PASSPHRASE` inline against a safe-mode `gaia init`, `gaia unlock`, or `gaia rotate-password` today will now fail** with an error naming `GAIA_PASSPHRASE_FILE` / `--passphrase-file` as the replacement. This is deliberate (D-13, D-14, CONTEXT.md) — the inline variable is visible in `docker inspect`, `/proc/<pid>/environ`, and systemd `Environment=`. `--unsafe` / `gaia dev` installations are unaffected; the inline variable still works there. Phase 3's Docker Compose, systemd, and Ansible deployment guides must be written against `GAIA_PASSPHRASE_FILE` from the start, not the old inline variable.

## Issues Encountered

None — `GOWORK=off` was required for all `go build`/`go test`/`go vet` invocations in this worktree because the machine's `GOWORK` environment variable points at the main repo's `go.work`, which doesn't resolve against this worktree's own module paths. This is a pre-existing environment quirk, not something introduced by this plan.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- `01-02-register-client` and `01-05-doctor` (both depend on an *unlocked* daemon) can now reach that state non-interactively via `GAIA_PASSPHRASE_FILE`, unblocking their own automation.
- The end-of-phase human-check from this plan's `<verify>` block (confirming via `/proc/<pid>/environ` and `ps eww` that the passphrase never reaches argv or the environment) is deferred per `workflow.human_verify_mode: end-of-phase` and still outstanding — flagged as coverage item D4/D7's `human_judgment: true` above.
- No blockers for downstream plans in this phase.

---
*Phase: 01-unattended-onboarding-path*
*Completed: 2026-08-09*
