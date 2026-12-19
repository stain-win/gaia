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
  - persistence keyed by pid
affects: [03-36 unfreeze, 03-45 README]
actuals:
  tokens: 14000
  tasks: 2
  commits: 2
plan_head_before: 49c813d7ea2e0261ddc1083ec1cd32d621f19daf
plan_head_after: 206cc2ec928f0abb773b2642bb01d028bfc90bcc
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

**The daemon-runtime process-table helper now skips zombies and entries that vanish while read, keeps a failing row for any live entry it cannot read, and counts a process as persistent only when the same pid is seen in two samples.**

## Tolerance rule

An entry produces no row only when (a) its /proc directory is gone after it was read, or (b) its stat state is Z (field after the LAST closing parenthesis), its exe link is unreadable and its task directory holds no thread other than its own. Every other entry is a row; a live entry whose exe link, digest or signature could not be read keeps "-" in that column and parse_table reports "the executable of process N could not be read", so it fails daemon-runtime in the first sample it appears in (unreadable in every sample therefore fails). Persistence: (pid, kind, exe, digest, argv) seen in 2+ samples.

## Deviations from Plan

**1. [Rule 1 - Bug] defunct rows in the engine/table agreement check.** With the zombie skipped, `docker top` still lists it as `[name] <defunct>`, so the persistent-process agreement check would fail on every zombie and GH-06 would not be fixed end to end. Those rows are now dropped from the engine side only; a live process whose arguments read `[x] <defunct>` stays in the table side and still makes the lists disagree (tested). The `docker top` defunct format is the procps one and is NOT proven on real Docker (no Docker used).

**2. [Rule 2 - hiding place] zombie rule narrowed.** A thread-group leader that exited while other threads run shows state Z and no exe, so state Z alone would hide a live process. The task-directory check closes it (tested). Linux behaviour of /proc/<pid>/task for such a leader is reasoned, not probed (host is macOS, no container probe was asked for).

**3. Residual (documented rule):** a non-gaia process chain that respawns with a new pid at every sample no longer counts as persistent; previously the same exe+argv in two samples did. This is the plan's rule ("runs for less than two samples at a time is ignored"); the chain's parent, or PID 1 not being gaia, is still caught.

## RED first (against the unchanged 03-34 postcheck.sh, 10 of 213 failed)

FAIL GH-06: a zombie entry produces no row; an entry that vanishes during the read produces no row; a live entry whose executable cannot be hashed fails daemon-runtime closed; a command name holding ") Z " is not taken for a zombie; health-check processes with different pids in two samples pass; a live process with no readable executable fails daemon-runtime in every sample; a live process whose signature read failed is reported as unreadable, not as a parse error; a zombie that docker top lists as defunct does not make the two lists disagree; a zombie leader whose threads still run is not skipped; readable entries keep their rows. Already passing (regression guards): same non-gaia pid in two samples still fails; a live process that looks defunct is not hidden. Every helper-level case carries a live PID 1 row so an unread tree cannot pass vacuously.

## Results

postcheck-test.sh: POSTCHECK TEST PASS (213 checks). runner-test.sh (foreground): exactly `FAIL the committed FREEZE matches the frozen files`, `RUNNER TEST FAIL: 1 of 423 checks failed`. `run.sh --verify-freeze`: exit 1, line ends `a frozen input changed since FREEZE was written: postcheck.sh`. FREEZE, UNFREEZE.log, check.sh, PROMPT.md, fixture/ untouched. New postcheck.sh sha256 77848daabdfad585b9ffb8f6eb7d18faddec2e4c15d606ab4d0ac5fb279d19ae (was 74073c1d...). No Docker used.

## Known Stubs

None.

## Self-Check: PASSED
