---
phase: 03-hero-deployment-core-value-proof
plan: 44
subsystem: testing
tags: [harness, postcheck, proc, daemon-runtime, GH-06]
requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: plan 03-34 postcheck.sh (helper image pin, window state)
provides:
  - process-table helper that skips zombies and vanished entries and fails live unreadable ones closed
  - guards that a respawned process (new pid per sample) still fails; persistence key unchanged (pid-independent)
affects: [03-36 unfreeze, 03-45 README]
actuals:
  tokens: 16000
  tasks: 2
  commits: 5
plan_head_before: 49c813d7ea2e0261ddc1083ec1cd32d621f19daf
plan_head_after: dc91efbac6888eb826e7ab06b371408fd8af1fb0  # last code commit; the SUMMARY frontmatter fix-up commit follows it
tech-stack:
  added: []
  patterns: ["fake /proc tree + fake sha256sum run on the host through PROC_ROOT"]
key-files:
  created: []
  modified:
    - harness/core-value/postcheck.sh
    - harness/core-value/postcheck-test.sh
key-decisions:
  - "A zombie is skipped only with state Z, no readable exe and no thread but its own; a Z leader with live threads keeps a failing row"
  - "docker top's '[name] <defunct>' rows are dropped from the engine side of the agreement check only"
requirements-completed: [INTEG-02]
duration: 50min
completed: 2026-12-19
status: complete
---

# Phase 03 Plan 44: GH-06 process-table tolerance Summary

**The daemon-runtime process-table helper now skips zombies and entries that vanish while read and keeps a failing row for any live entry it cannot read; the persistence rule is deliberately left at its pre-03-44 pid-independent key.**

## Tolerance rule

An entry produces no row only when (a) its /proc directory is gone after it was read, or (b) its stat state is Z (field after the LAST closing parenthesis), its exe link is unreadable and its task directory holds no thread other than its own. Every other entry is a row; a live entry whose exe link, digest or signature could not be read keeps "-" in that column and parse_table reports "the executable of process N could not be read", so it fails daemon-runtime in the first sample it appears in (unreadable in every sample therefore fails). Persistence is NOT changed: (kind, exe, digest, argv) seen in 2+ samples, any pids, exactly as before 03-44.

## Deviations from Plan

**1. [Rule 1 - Bug] defunct rows in the engine/table agreement check.** With the zombie skipped, `docker top` still lists it as `[name] <defunct>`, so the persistent-process agreement check would fail on every zombie and GH-06 would not be fixed end to end. Those rows are now dropped from the engine side only; a live process whose arguments read `[x] <defunct>` stays in the table side and still makes the lists disagree (tested). The `docker top` defunct format is the procps one and is NOT proven on real Docker (no Docker used).

**2. [Rule 2 - hiding place] zombie rule narrowed.** A thread-group leader that exited while other threads run shows state Z and no exe, so state Z alone would hide a live process. The task-directory check closes it (tested). Linux behaviour of /proc/<pid>/task for such a leader is reasoned, not probed (host is macOS, no container probe was asked for).

**3. [Coordinator direction, scope] Task 2 (persistence by pid) is reverted.** Commit 206cc2e keyed persistence by pid; the security review found that this lets a process respawned under a new pid each sample (a loop restarting a renamed gaia or any other program, or a supervisor) escape the 2-of-3 count, which is a detection regression outside the approved GH-06 scope. The coordinator then asked for a health-check-specific exemption read from `docker inspect` .Config.Healthcheck.Test with a shell-pipeline splitter, or else a revert. I did not build the exemption: it is a new grader rule (reads a new engine field, parses shell, adds a judged-health-check rule), keyed to a health check the agent itself declares in Compose, in a frozen grader whose approval covers tolerance of vanished/zombie rows only. Persistence is therefore back to the pre-03-44 pid-independent key (postcheck.sh persistence code is byte-identical to the wave base).

**Residual (accepted, to be measured by 03-36's real run):** the GH-06 "related flake" is NOT fixed. The golden health check (`sh -c "gaia status | grep -q unlocked"`, 2 s) can show `sh` and `grep` (non-gaia) in two of three samples under different pids and fail daemon-runtime as "not a gaia executable". The plan's Task 2 must-have ("a process counts as persistent only when the same pid is seen in two samples") is NOT delivered. A real fix needs a user decision on a health-check exemption rule or a different sampling design.

## RED first (against the unchanged 03-34 postcheck.sh, 10 of 213 failed)

FAIL GH-06: a zombie entry produces no row; an entry that vanishes during the read produces no row; a live entry whose executable cannot be hashed fails daemon-runtime closed; a command name holding ") Z " is not taken for a zombie; a live process with no readable executable fails daemon-runtime in every sample; a live process whose signature read failed is reported as unreadable, not as a parse error; a zombie that docker top lists as defunct does not make the two lists disagree; a zombie leader whose threads still run is not skipped; readable entries keep their rows. Added after the security review (RED against 206cc2e, 2 of 217 failed): a non-gaia executable under three different pids in three samples still fails; a renamed gaia running a non-read-only command under a new pid each sample still fails. Guards that already passed: same non-gaia pid in two samples still fails; a renamed gaia running dev under a different pid per sample still fails; a live process that looks defunct is not hidden; a row unreadable in every sample fails in every sample. Every helper-level case carries a live PID 1 row so an unread tree cannot pass vacuously.

## Results

postcheck-test.sh: POSTCHECK TEST PASS (216 checks). runner-test.sh (foreground): exactly `FAIL the committed FREEZE matches the frozen files`, `RUNNER TEST FAIL: 1 of 423 checks failed`. `run.sh --verify-freeze`: exit 1, line ends `a frozen input changed since FREEZE was written: postcheck.sh`. FREEZE, UNFREEZE.log, check.sh, PROMPT.md, fixture/ untouched. New postcheck.sh sha256 4a090492a1cccc6d984c260cafd449971a83a6b341b2146c2f52e2d0878bed7d (was 74073c1d...). No Docker used.

## Known Stubs

None.

## Self-Check: PASSED
