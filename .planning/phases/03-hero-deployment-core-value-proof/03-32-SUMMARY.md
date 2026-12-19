---
phase: 03-hero-deployment-core-value-proof
plan: 32
subsystem: testing
tags: [harness, run.sh, runner-test, freeze, locale, time-caps, process-group, gap-closure]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-31 (grader_snapshots_intact, publish_evidence, label sweep) and 03-26 (watched set, FREEZE/UNFREEZE.log handling)"
provides:
  - "Both graders run under LC_ALL=C whatever the caller's locale (GH-01)"
  - "A checker that exits 0 without ending in CHECK PASS fails the run (GH-09)"
  - "Wall-clock caps on check.sh and postcheck.sh with process-group stop (GH-16)"
  - "UNFREEZE.log in the watched set; FREEZE-vs-HEAD refusal by real runs and --verify-freeze (GH-10)"
  - "runner-test worlds, hv and fresh_hv copies carry their own FREEZE: one real-FREEZE check left"
  - "Wrappers refuse a set but invalid GAIA_HARNESS_WORK_DIR (GH-14)"
affects: [03-34, 03-44, 03-35, 03-36, 03-45]

actuals:
  tokens: 8400
  tasks: 3
  commits: 3
commits: 3
plan_head_before: 1a2d4ec682e568bad803877c2f8a5564dac6936a
plan_head_after: 089e369a8345308c0e74ea0d8b936fc249655844

tech-stack:
  added: []
  patterns:
    - "perl fork/setpgid/poll grader cap (GRADER_CAP_PERL) run under the scrubbed environment"
    - "stub worlds compute their own FREEZE; only one check reads the real FREEZE"

key-files:
  created: []
  modified:
    - harness/core-value/run.sh
    - harness/core-value/runner-test.sh
    - harness/core-value/agents/lib-paths.sh

key-decisions:
  - "GH-01 is fixed in the caller (run.sh), not in the frozen check.sh: LC_ALL=C is fixed in SCRUB_CMD and LANG/LC_ALL are no longer forwarded"
  - "The grader cap polls (waitpid WNOHANG + select) instead of a blocking wait with alarm: on this host the blocking waitpid is restarted by SIGALRM and never timed out"
  - "freeze_head_gate runs after freeze_gate and is skipped whenever the invocation carries --unfreeze-with-user-approval; a hand edit approved with the flag is not separately logged (only an unfreeze that changes the frozen digests is)"
  - "fresh_hv copies (hv2, hv3, hg, hg2, hg3) also get their own FREEZE, not only hv: hg's 'freeze verifies after git checkout' check read the real FREEZE too"

requirements-completed: [INTEG-02]

duration: "about 85 min"
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 32: Runner hardening (GH-01, GH-09, GH-10, GH-14, GH-16) Summary

**run.sh pins both graders to LC_ALL=C, requires CHECK PASS, caps each grader with a process-group time limit, watches UNFREEZE.log and refuses a FREEZE that differs from HEAD; runner-test's worlds own their FREEZE so the frozen-file window shows exactly one red check; the agent wrappers refuse a bad work directory.**

## Accomplishments

- **Task 1 (6c367fc) GH-01, GH-09.** `prepare_scrub_env` puts `LC_ALL=C` in the fixed part of SCRUB_CMD and no longer forwards the caller's `LANG`/`LC_ALL`. In the verdict block, when the checker exits 0 and its output was kept, the last line of the scrubbed `check.txt` (printable characters, 300) must be exactly `CHECK PASS`, else the reason is "the checker exited 0 without ending in CHECK PASS".
- **Task 2 (fdbcda9) GH-16, GH-10.** `GRADER_CAP_PERL` (fork, own process group, poll, TERM then KILL after `GRADER_KILL_GRACE`=10 s, stragglers killed once the leader is gone, exit 142 on expiry, INT/TERM/HUP stop the group too) is run through `scrub_run perl` by `grader_cap_run`. check.sh gets `HARNESS_CHECK_TIMEOUT` (default 5400 s), postcheck.sh `HARNESS_POSTCHECK_TIMEOUT` (default 3000 s); both are validated at preflight (digits only, 1 to 9999999, set-but-empty refused; exit 2 naming the variable, before the agent). On status 142 the reason is "<check.sh|postcheck.sh> did not finish within <n> s and was stopped". `UNFREEZE.log` is in `watched_compute`. `freeze_head_gate` refuses (exit 2) a working FREEZE that differs from `HEAD:./FREEZE` when HEAD has one and the invocation has no approval flag; it runs after `freeze_gate` for a real run and for `--verify-freeze`. An untracked FREEZE is only recorded in meta.json. runner-test: `new_world` always removes the copied FREEZE and runs the world's own `--write-freeze`; `hv` and `fresh_hv` do the same through `own_freeze`, which removes the audit line again so the later line counts hold.
- **Task 3 (089e369) GH-14.** `work_dir_path` keeps the unset/empty early return (the only `return 0` left) and dies, naming `GAIA_HARNESS_WORK_DIR` and the rule, when the value cannot be canonicalised (relative, `..`), is not named `gaia-harness-run.*`, is not an existing directory, does not hold the sandbox, or contains the user's HOME.

## Verification

- `bash harness/core-value/runner-test.sh` (foreground): **RUNNER TEST PASS (423 checks)**, 406 on the wave base plus 17 new. The eleven plan-named ok lines are present. About 2 min.
- `bash harness/core-value/run.sh claude --verify-freeze` prints `freeze ok (frozen)`. check.sh, postcheck.sh, PROMPT.md, fixture/, FREEZE and UNFREEZE.log (1 line) are byte-identical to the base.
- `bash harness/core-value/selftest-test.sh`: SELFTEST TEST PASS (15 checks). postcheck-test.sh was not re-run (postcheck.sh is untouched).
- Acceptance: `grep -cF 'for v in TERM LANG LC_ALL' run.sh` = 0 (HEAD 1); `sed -n '/^work_dir_path()/,/^}/p' lib-paths.sh | grep -c 'return 0'` = 1 (HEAD 4).
- The plan's Task 2 verify command ran as written and printed `window-rehearsal-ok`.

### RED results (tests written first)

- Task 1, against unchanged run.sh: `RUNNER TEST FAIL: 2 of 408 checks failed` - exactly `GH-01: graders run with LC_ALL=C whatever the caller's locale` and `GH-09: a checker that exits 0 without CHECK PASS fails the run`.
- Task 2, against run.sh with only Task 1: `7 of 417 failed` - `GH-16: a hung postcheck is stopped at the cap together with its child`, `GH-16: a hung checker is stopped at its cap...`, `GH-16: a non-numeric or zero grader cap is refused before the agent` (all eight variable/value pairs "not refused"), `GH-16: the cap passes a grader's exit status through...`, `GH-10: an UNFREEZE.log append during the agent run is named`, `GH-10: a hand-edited committed FREEZE is refused before the agent`, `GH-10: verify-freeze refuses a FREEZE that differs from HEAD without an approval (rc 0/0)`. `GH-10: an untracked FREEZE is only recorded` is a control that is green before and after.
- Task 3, against unchanged lib-paths.sh: the four refusal cases failed for both wrappers (wrong name, does not exist, relative, does not hold the sandbox: "accepted"); the unset-fallback and valid-directory controls were green.
- Window rehearsal against the wave-base harness (old runner-test, old worlds) with one committed comment line added to postcheck.sh: **21 FAIL lines** (the real-FREEZE check plus verify-freeze/restore checks, all `direct|dotenv|include` world checks, and the WR-22 world checks).

## The frozen-file window (for 03-34, 03-44, 03-35, 03-36)

Rehearsed on a throwaway git copy of the final harness (Makefile and docs Compose file copied beside it) with one extra line committed to postcheck.sh and FREEZE unchanged; never on the real tree:

- `runner-test.sh` exits 1 with exactly one FAIL line, `FAIL the committed FREEZE matches the frozen files`, and `RUNNER TEST FAIL: 1 of 423 checks failed`. Nothing else is red, including all worlds, `hv`/`hg` copies and the GH-10/GH-16 cases.
- `run.sh --verify-freeze` exits 1: `run.sh: refusing to run: a frozen input changed since FREEZE was written: postcheck.sh` (only postcheck.sh named).
- A real `run.sh <agent>` is refused the same way by `freeze_gate` before the docs build or the agent (exit 1).
- After 03-36's approved unfreeze rewrites FREEZE and before its commit, a plain `--verify-freeze` (and so runner-test's one real-FREEZE check) is still red, now from the HEAD rule (exit 2, "FREEZE differs from the committed FREEZE"); 03-36 must commit FREEZE and UNFREEZE.log before it expects `freeze ok (frozen)`. The unfreeze command itself carries the approval flag, so the HEAD rule does not block it, and it appends exactly one UNFREEZE.log line (no extra line is written by the HEAD rule).

## Deviations from Plan

**1. [Rule 1 - Bug] The first grader cap never timed out.** Found during Task 2. The helper waited with a blocking `waitpid` plus `alarm`; on this host the alarm restarted the wait, so the cap fired only after the stub's 40 s sleep and the run still took 40 s (the recorded exit 142 came from the flag set afterwards). Fix: poll with `waitpid(WNOHANG)` and `select`, with the deadline taken from `time`, so expiry is independent of signal restart behaviour. Verified standalone (2 s cap ended in 2 s; a TERM-ignoring grader is killed after the grace period) and by the named tests. Commit fdbcda9.

**2. [Rule 2 - Missing coverage] Extra tests beyond the named ones**: `GH-16: the stopped postcheck's child process is gone`, `GH-16: a hung checker is stopped at its cap, named in the reason, and its child is gone`, `GH-16: the cap passes a grader's exit status through and stops one that ignores TERM`, and for GH-14 a relative path, a work directory that does not hold the sandbox, and the valid-directory control (per agent, aggregated into one line each). The plan's named lines are present verbatim.

**3. [Scope note] `fresh_hv` copies also own their FREEZE.** The plan names the `hv` copy; `hg`/`hg2`/`hg3` and `hv2`/`hv3` read the real FREEZE the same way (`hg`: "after git checkout of FREEZE the freeze verifies" would go red in the window), so `fresh_hv` uses the same `own_freeze`.

**4. [Scope note] GH-14 also refuses a missing work directory and one that does not hold the sandbox**, as separate die calls; the plan listed three silent returns, the "does not exist" test needs the directory check, and "does not hold the sandbox" is the rule the old code already used to decide silently.

**Total deviations:** 1 auto-fixed bug, 3 scope notes. **Impact:** none on the plan's outcomes.

## Environment lesson (for later executors)

runner-test.sh must run in the foreground. Started as a background job (`&`, `nohup`), SIGINT is ignored in the whole process tree and the three WR-27 interrupt checks (`an interrupted run exits non-zero (130)` and its two companions) fail although nothing is wrong. A foreground run takes about 2 min and passes.

## Residual notes

- With `--unfreeze-with-user-approval`, a consistent hand edit of FREEZE and a frozen file (files equal FREEZE, FREEZE differs from HEAD) is accepted without a log line; only an unfreeze that changes the frozen digests appends to UNFREEZE.log. Making it log would add a second line to 03-36's single unfreeze if run twice, so it was left as the plan words it.
- The grader cap kills the grader's process group only: a process the grader detaches with `setsid` is out of reach, as before; the label sweep still removes Compose resources.
- README sentences are 03-45's: `HARNESS_CHECK_TIMEOUT` / `HARNESS_POSTCHECK_TIMEOUT` (defaults 5400 / 3000, exit 142), LC_ALL=C for the graders, the CHECK PASS rule, UNFREEZE.log in the watched list, the FREEZE-vs-HEAD refusal, and README.md lines 97-100 (the work-directory sentence now says "refuses" instead of "when it passes those checks").
- Docker: only runner-test's read-only `docker compose version` and `docker compose config` (real Compose checks, no resource created) and the fake Docker of the stub worlds ran. No image, container, network or volume was created, removed or touched.

## Known Stubs

None.

## Threat Flags

None. Mitigations: T-03-74 (LC_ALL=C, named test), T-03-75 (process-group caps, preflight validation), T-03-76 (UNFREEZE.log watched, HEAD rule), T-03-77 (work_dir_path dies) are all implemented and tested.

## Self-Check: PASSED

- harness/core-value/run.sh, runner-test.sh, agents/lib-paths.sh: present, modified in commits 6c367fc, fdbcda9, 089e369 (all ancestors of HEAD).
- Frozen files and FREEZE/UNFREEZE.log: unchanged; `run.sh claude --verify-freeze` prints `freeze ok (frozen)`.
