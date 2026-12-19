---
phase: 03-hero-deployment-core-value-proof
plan: 45
subsystem: testing
tags: [harness, readme, documentation, freeze, selftest]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-32 runner hardening, 03-33 declared id sets, 03-34/03-44/03-35 postcheck.sh changes, 03-36 frozen digest and recorded selftest"
provides:
  - "harness/core-value/README.md matches the frozen graders and the runner as they are after plans 03-31 to 03-36"
affects: [first real agent run, 03-30 follow-ups]

actuals:
  tokens: 14000
  tasks: 3
  commits: 3
plan_head_before: e23ab03c61df3cab1b02a6d474f2cf5fedc39c54
plan_head_after: 383ae67f9c124062875131fe71772bf50852be94

tech-stack:
  added: []
  patterns: ["README statements checked against the code and the SUMMARYs, not against the plan's memory"]

key-files:
  created: []
  modified:
    - harness/core-value/README.md

key-decisions:
  - "The README states the persistence rule of the code as it is (kind, executable, digest and argument list seen at least twice across three samples, any pid), not the pid-keyed rule the plan text names: 03-44 reverted that rule"

requirements-completed: [INTEG-02]

duration: 40min
completed: 2026-12-19
status: complete
---

# Phase 03 Plan 45: Harness README matches the final graders Summary

**harness/core-value/README.md now describes the frozen graders and run.sh as they are after the second unfreeze, records the plan 03-36 selftest, and states every unfixed limit plainly; only README.md changed.**

## Accomplishments

- **Task 1 (954be3a, Rules and Files):** the sentence "The approval flag records an approval; it cannot verify one." plus the any-reason caveat; both approvals listed in order (plan 03-30 approve-full and the wrapper narrowing; plan 03-36 "approve the second unfreeze" with the six fixes, GH-13 kept as a limit, reason text composed by the orchestrator); `UNFREEZE.log` watched; the committed-FREEZE rule (refusal exit 2, commit FREEZE and UNFREEZE.log after an approved unfreeze, the approval-flag residual); grader behaviour (`LC_ALL=C`, CHECK PASS and POSTCHECK PASS last-line rules, `HARNESS_CHECK_TIMEOUT` 5400 s and `HARNESS_POSTCHECK_TIMEOUT` 3000 s, TERM then KILL, status 142); the wrappers refuse a set but invalid `GAIA_HARNESS_WORK_DIR`; Files table: postcheck.sh row says frozen (the stale "Not frozen" wording is gone), `selftest-test.sh` row added, selftest.sh described as asserting declared sets, FREEZE and UNFREEZE.log rows updated.
- **Task 2 (be23209, Passing and Known limits):** value-from-gaia put-back (also on INT, TERM, ALRM; the interrupt path tested against a fake Docker only; passed on a real stack in every full selftest since 03-30); app-identity reads admin names from PID 1's config, confirmed by `gaia -c <path> config paths --json`; daemon-runtime rules rewritten (helper image `alpine@sha256:4934...e898f` copied from postcheck.sh's PROC_IMAGE, `--pull never`, absent image fails, exact strict argv rules, PID 1 exactly `gaia [-c <path>] start`, process-churn rules); the two GH-13 limits with the dictated sentences; the `.git` statement corrected.
- **Task 3 (383ae67, Negative controls):** the set rule, optional ids, `--no-golden` rules, controls table with the declared ids, the 03-36 run (2026-12-19, linux/arm64 engine, Docker 29.6.2, 1582 s) with its summary lines copied from the final log, the 03-30 run kept as "Earlier recorded run" with the "accidental" sentence replaced.

## Known limits now stated in the README as unfixed

Compose health-check persistence collision (0 of 24 per selftest, what the failure line looks like, re-read the transcript before counting it as an agent defect); GH-13 prose false positive and compressed `.git` objects; `baked-admin-cert` (the only escape of both graders); PID 1's environment not read; the `-c` form not proven inside a real daemon container; zombie handling (`docker top` defunct format, `/proc/<pid>/task` of a zombie leader) not exercised on a real engine; a persistent true zombie tolerated; the approval flag accepts any text; known item d (gaia recognised by module path).

## Deviations from Plan

**1. [Rule 1 - plan text out of date] Persistence rule.** The plan tells the README to say "a process is persistent only when the same pid appears in two samples". Plan 03-44 reverted the pid-keyed rule (a respawn loop escaped it); postcheck.sh persists on (kind, executable, digest, argument list), seen at least twice, any pid. The README states that and says the pid-keyed variant was tried and reverted.

**2. [Rule 1 - plan text out of date] Wrapper escape.** The plan pairs lying-wrapper with the old "narrowed, not closed" wording; the README states what 03-36 measured (both graders fail it on `daemon-runtime`, still an open-category control, `baked-admin-cert` the only escape).

**3. [Scope note]** The Running section (verdict sentence, `--verify-freeze` description) and the wrappers section also changed, because they contradicted the final runner; no other file was touched.

## Verification

- Task verifies printed `task1-ok`, `task2-ok`, `task3-ok` (run as written; the third reads `$TMPDIR/gaia-selftest-36-final.log`, which still existed).
- `bash harness/core-value/runner-test.sh` (foreground): `RUNNER TEST PASS (423 checks)`. `postcheck-test.sh`: `POSTCHECK TEST PASS (233 checks)`. `selftest-test.sh`: `SELFTEST TEST PASS (15 checks)`. `run.sh claude --verify-freeze`: `freeze ok (frozen)`.
- `git diff --stat e23ab03 HEAD`: README.md only. FREEZE, UNFREEZE.log, check.sh, postcheck.sh, PROMPT.md and fixture/ are unchanged.
- Docs test suite not run: no test under apps/docs references harness/core-value (grep), so the README is not scanned. No Docker was used. No credential, token or fixture literal is in the README (grep).

## Known Stubs

None.

## Threat Flags

None.

## Self-Check: PASSED

- harness/core-value/README.md exists; commits 954be3a, be23209, 383ae67 are ancestors of HEAD.
