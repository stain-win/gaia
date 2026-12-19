---
phase: 03-hero-deployment-core-value-proof
plan: 30
subsystem: harness/core-value
tags: [harness, freeze, check.sh, postcheck.sh, daemon-runtime, D-16]
requires: [03-29]
provides: [strengthened-check-sh, postcheck-under-freeze, daemon-runtime-narrowed]
key-files:
  modified:
    - harness/core-value/check.sh
    - harness/core-value/FREEZE
    - harness/core-value/postcheck.sh
    - harness/core-value/postcheck-test.sh
    - harness/core-value/run.sh
    - harness/core-value/runner-test.sh
    - harness/core-value/selftest.sh
    - harness/core-value/negative/mutate.sh
    - harness/core-value/README.md
  created:
    - harness/core-value/UNFREEZE.log
key-decisions:
  - "Decision recorded: approve-full (strengthen check.sh AND put postcheck.sh under FREEZE). The user gave no reason text."
  - "Scope addition (relayed by the orchestrator, user's words 'narrow the wrapper escape too'): daemon-runtime narrowed in postcheck.sh before its digest was frozen."
  - "lying-wrapper stays category open: a compiled wrapper embedding the gaia module path is not excluded."
requirements-completed: [INTEG-02]
status: complete
commits: 4
plan_head_before: 6ba05f3ff7e1bf0062d9e397e5add66f82f981b6
plan_head_after: 4917d10e71286170edbef13ac43d41106e3649aa
actuals:
  tokens: 90000
  tasks: 3
  commits: 4
duration: about 3 h (the full selftest takes 1547 s)
completed: 2026-12-19
---

# Phase 3 Plan 30: Freeze decision and strengthened graders Summary

check.sh now fails every negative control on its own (it runs postcheck.sh and folds its ids in), postcheck.sh sits under FREEZE beside it, and daemon-runtime judges the daemon container's processes from evidence the agent's image cannot rewrite.

## Decision (Task 1, checkpoint already resolved)

The user's reply at the checkpoint was `approve-full` (strengthen check.sh and add postcheck.sh to FREEZE). The checkpoint was not returned again. The user gave no reason text. The reason argument written to UNFREEZE.log was composed by the orchestrator (and by me, from the orchestrator's two exact texts), not typed by the user.

Later the orchestrator relayed a scope change (the user's words, as quoted to me: "narrow the wrapper escape too"), reversing the earlier instruction that postcheck.sh's behaviour must not change. I could not verify that relay beyond the orchestrator's message, and I said so in the hand-back. The narrowing happened before the postcheck digest was frozen, so there is one audit line, not two.

## What changed

- check.sh (frozen, digest `d9869a25d48cec00804ab71a7985443e3c257ebb1c3fdd55cbdca617ad8ff217` -> `3e379ee7e5d8a1eb17ce3a2d8efd8512b26ef072e5a7f78b1b45536059f8725b`):
  `app-needs-daemon` fails on any `sha256 <12 hex>` line with the daemon stopped whatever the exit status; no directory exclusions (`.harness`, `.git` are scanned); the forbidden scan runs `LC_ALL=C grep -a` and skips only files starting with an ELF, Mach-O or PE magic; the last step runs postcheck.sh from check.sh's own directory and adds each failing postcheck id to FAILED (a missing postcheck or one without a verdict line fails closed).
- FREEZE lists postcheck.sh (new digest `bbfd7fd980f1535dbcaa4a2497b743b0655dca87729db362321c564441e16186`). run.sh: freeze_compute lists it, watched_compute drops it, the private checker directory holds postcheck.sh and a copy of fixture/compose.yaml (both digest-checked at start and before running).
- UNFREEZE.log has one line (2026-12-19T11:34:28Z) with the reason text and all new digests. `run.sh claude --verify-freeze` prints `freeze ok (frozen)` for the new digests.
- postcheck.sh daemon-runtime (user-approved scope addition; postcheck.sh, postcheck-test.sh, negative/mutate.sh listed as touched under it): the process table comes from a throwaway helper container of the harness's own image (alpine:3.22, `--pid container:<id>`, SYS_PTRACE, no network, read-only), hex-encoded, cross-checked with `docker top`; settings that could falsify /proc (privileged, SYS_ADMIN/SYS_PTRACE/ALL, pid mode, /proc mounts, unconfined profile) fail; per-sample rules for PID 1, `dev` by first non-flag argument (`-c/--config <path>` skipped), duplicates, non-gaia persistent executables. postcheck.sh also puts the fixture value back after value-from-gaia, so it can run twice on one stack (needed once check.sh runs it).
- selftest.sh: post controls must fail BOTH graders with the same id; `check.sh passes:` non-empty is a mismatch.

## Verification

- `bash harness/core-value/runner-test.sh`: `RUNNER TEST PASS (391 checks)` (includes: FREEZE lists postcheck.sh; a changed or deleted postcheck.sh in a temp copy is refused by --verify-freeze; stub-world FREEZE recomputed after stub postcheck).
- `bash harness/core-value/postcheck-test.sh`: `POSTCHECK TEST PASS (193 checks)`; 26 of the new checks fail on the earlier postcheck.sh.
- Full selftest on real Docker (linux/arm64, 1547 s, exit 0), final lines quoted exactly:

```
selftest: golden PASS, 10/10 check controls FAIL as expected, 15/15 post controls FAIL as expected in both graders, 2 open-weakness controls reported
check.sh passes: none
escapes both graders: baked-admin-cert
```

  `lying-wrapper` failed both graders (daemon-runtime) and printed "caught by a grader (better than recorded)".
- Docker `ps -a`, images, networks and volumes before and after are identical (sorted). No evidence/ directory left behind.

## Review findings on the daemon-runtime narrowing

1. Trust boundary: fixed in the way described above, with one deviation: instead of `docker cp` of a static Go helper, the helper is a throwaway container of the harness's own image (alpine:3.22) sharing the daemon's pid namespace (no Go toolchain is needed under the scrubbed environment). Partly fixed: pids from docker top are host pids, so the cross-check compares argument strings, not numbers.
2. Row injection: fixed (hex fields, strict 5-field parse, duplicate pid fails, test with a forged pid 1).
3. Allowlist semantics: fixed (first positional only, `-c/--config` value skipped, nothing may follow `status|doctor|version|help`).
4. Unidentified binaries: partly fixed. A non-gaia executable that persists in two of three samples fails with its path and sha256. Gaia is identified by the module path in the executable's bytes, not by a digest of a supplied binary (the agent obtains its own gaia).

Residual that cannot be closed from outside: a rebuilt gaia, or a compiled wrapper that embeds the module path and is the only process, passes; a process present in fewer than two of three samples is ignored unless it carries --unsafe/--ephemeral/dev; the helper image is pulled by tag. Hence `lying-wrapper` stays `open`, and the README "Known limits" says this.

## Deviations from Plan

**[Rule 3 - Blocking] check.sh's embedded postcheck run broke the second grader run** — a second postcheck on the same stack failed value-from-gaia because the first left the canary in Gaia. Fix: postcheck restores the fixture value after the app run (test added). Commit c40825f.

**[Scope] The plan expected the decision to be taken before any work; the scope addition to postcheck.sh arrived mid-task** and is listed above as user-approved (relayed).

**Total deviations:** 1 auto-fixed, 1 scope addition.

## Docker command classes used (my own projects only)

Read-only listings (`ps -a`, `images`, `network ls`, `volume ls`, `info`); `docker compose -p gaia-e30-golden` and `-p gaia-st-<tag>-<case>` build/up/exec/stop/start/run/down (`-v --remove-orphans --rmi local`) via golden/apply.sh, mutate.sh, check.sh, postcheck.sh and selftest.sh; `docker exec`, `top`, `inspect`, `logs`, `cp` against those projects' containers; `docker run --rm` of alpine:3.22 (the helper and two manual probes); `docker rmi -f` of images prefixed with the selftest project names. No prune, no unscoped rm/stop. I sent SIGTERM to my own first (superseded) selftest run; its teardown left nothing behind. The user's containers and tags were not touched.

## Known Stubs

None.

## Self-Check: PASSED

check.sh, FREEZE, UNFREEZE.log, postcheck.sh and the commits 0c97bdc, c40825f, 232b7bc, 4917d10 exist; `run.sh claude --verify-freeze` prints `freeze ok (frozen)`.
