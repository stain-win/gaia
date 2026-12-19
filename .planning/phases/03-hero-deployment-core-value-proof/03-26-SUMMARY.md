---
phase: 03-hero-deployment-core-value-proof
plan: 26
subsystem: harness
tags: [harness, freeze, integrity, audit, WR-20, WR-21, G4-13]
requires: [03-24]
provides:
  - post-agent re-verification of frozen and graded inputs
  - verified checker snapshot
  - checked, mandatory UNFREEZE.log lines for every FREEZE rewrite
  - docs teardown by label under the scrubbed environment
affects: [harness/core-value/run.sh, harness/core-value/runner-test.sh, harness/core-value/README.md]
key-files:
  modified:
    - harness/core-value/run.sh
    - harness/core-value/runner-test.sh
    - harness/core-value/README.md
decisions:
  - "Start digests and the checker snapshot are taken immediately before the agent launches, not at freeze_gate time, so the window the re-check covers is exactly the agent's run."
  - "FREEZE is itself in the watched list (an agent that rewrote check.sh and FREEZE together is still caught by the in-memory start digests and by the FREEZE digest)."
  - "No git command and no repository file runs after the agent exits: docs commit, dirty flag and FREEZE blob are read before launch; the docs project is torn down by label."
metrics:
  tasks: 2
  commits: 3
  runner_test_before: 210
  runner_test_after: 318
actuals:
  tokens: 60000
  tasks: 2
  commits: 3
plan_head_before: 41612b20d44fb07050cdeade74cf3794d8eb7d48
plan_head_after: 30a2ec16959e60f87097f59ae3801c841731031a
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 26: Freeze integrity and audit Summary

run.sh now hashes the frozen inputs and the graded-but-not-frozen files before the agent starts and again after it exits, grades from a verified private copy of check.sh, requires a checked UNFREEZE.log line for every FREEZE rewrite, and no longer runs any repository file after the agent exits.

## What changed (run.sh)

- **WR-20.** `freeze_compute` (with `--tolerant`) and the new `watched_compute` (run.sh, agents/claude.sh, codex.sh, lib-paths.sh, FREEZE, repo Makefile, docs Compose file; missing = `absent`) are recorded as `FREEZE_AT_START` / `WATCHED_AT_START` just before launch, with a 0700 temp copy of check.sh outside the work dir (verified against the start digest at copy time, removed in cleanup). After the agent exits, both lists are recomputed; any difference sets the verdict to FAIL with "a frozen or graded input changed while the agent ran: <paths>", check.sh is not run (check.txt says so, `checker_ran:false`, `check_exit:null`), and the evidence step still runs. If nothing changed, the snapshot's sha256 is re-checked against the start digest immediately before it runs under `scrub_run`. Changed names are sanitized to printable characters before they reach the terminal or meta.json.
- **meta.json** gains `freeze_after_agent`, `watched_at_start`, `watched_after_agent`, `freeze_head_blob` (or `untracked`), `freeze_matches_head`, `checker_ran`; `freeze` now comes from the start digests.
- **WR-21.** `audit_append` appends the UNFREEZE.log line, refuses a symlink or non-regular log, and reads the line back; the approved unfreeze appends first and only then writes FREEZE (temp file + mv), printing `cannot write UNFREEZE.log; not unfreezing` and exiting 2 on failure. `--write-freeze` refuses (exit 2, with `git checkout -- FREEZE` and the approval flag in the message) when FREEZE is in the index or HEAD, and otherwise appends a `write-freeze: FREEZE written` line with digests before writing.
- **G4-13 (security fix, see Deviations).**

## Test counts (runner-test.sh)

| Stage | Result |
|-------|--------|
| Base (before this plan) | RUNNER TEST PASS (210 checks) |
| Task 1 RED (tests added, run.sh unchanged) | 48 of 266 failed (tamper-checker: the tampered checker ran and the run reported PASS) |
| Task 1 GREEN | PASS (266) |
| Task 2 RED | 19 of 292 failed (Test 1: the unfreeze with an unwritable log reported success and rewrote FREEZE; Test 2: --write-freeze regenerated a committed FREEZE) |
| Task 2 GREEN | PASS (292) |
| G4-13 tests against the pre-fix run.sh | 29 of 318 failed |
| Final | RUNNER TEST PASS (318 checks) |

`harness/core-value/run.sh claude --verify-freeze` prints `freeze ok (frozen)`. FREEZE, check.sh, PROMPT.md and fixture/ are byte-identical to 552bce3 and to the wave base; no UNFREEZE.log exists in the real tree. The unfreeze and write-freeze paths were exercised only on copies under a temp directory.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Security, coordinator review finding G4-13] Cleanup executed repository files after the agent**
- **Found during:** security review of the Task 1 commit (reported by the coordinator mid-run), then verified.
- **Issue:** `cleanup()` ran `make -C "$REPO_ROOT" docs-down`, executing the Makefile and docs Compose file the agent may have edited, in run.sh's own environment with the user's credential present. The new re-check only reported such an edit; it did not stop it from being run (and a check followed by make would be a race).
- **Fix:** `teardown_docs_project` removes the docs project by Compose label (`ps` filtered by project label and name `^gaia-docs$`, `rm -f -v`, then networks and volumes of that project) through the scrubbed `dk` helper, unconditionally. `cleanup()` prepares the scrubbed environment itself if the run ended before `prepare_scrub_env`. It touches no image and no container the run did not start. The docs commit, dirty flag and FREEZE blob in meta.json are now read before the agent starts (hash-object uses `--no-filters`), so no git command runs afterwards.
- **Tests:** the world's Makefile and docs Compose file are real (the fake `make` runs recipes); stub-agent scenarios tamper-docsdown and tamper-docscompose rewrite them; assertions: verdict FAIL naming exactly that file, marker and credential files never created, no post-agent `make`, no post-agent Docker call naming the docs Compose file or seeing a credential, docs project still torn down (`rm -f -v` by label). 29 checks fail on the previous commit, all pass now.
- **Files modified:** harness/core-value/run.sh, runner-test.sh, README.md
- **Commit:** 30a2ec1

**Audit of every post-agent command in run.sh (verdicts):**

| Command | Verdict |
|---------|---------|
| `make -C $REPO_ROOT docs-down` (cleanup) | Was a defect; replaced by label teardown |
| `git -C $REPO_ROOT status --porcelain` / `rev-parse HEAD` (meta) | Was post-agent; moved before launch (`core.fsmonitor=false`) |
| `git -C $HERE rev-parse HEAD:./FREEZE`, `git hash-object FREEZE` (meta) | Was post-agent (hash-object can run clean filters from repo config); moved before launch with `--no-filters` |
| `bash "$CHECKER_DIR/check.sh"` | Verified private copy, under `scrub_run` |
| `docker compose config` in the project (collect_redact_literals) | Under `scrub_run`; remote includes off |
| `dk` label sweeps (agent stack, docs project) | Scrubbed once prepared; cleanup now prepares them if needed; read no repo or agent file |
| `perl`, `python3 -I -c`, `grep`, `jq`, `sed` (scan, redact) | Inline programs from run.sh, no repo file executed |
| `git ls-files` / `cat-file` in `--write-freeze` | Pre-run mode only, not post-agent |
| `make docs-up`, `$AGENT --version`, agent wrapper | Pre-agent, unchanged |

## Known limits

- A process the agent leaves running can still change a file between the last re-check and use (WR-26, out of scope). The snapshot plus the re-check immediately before the checker narrows it.
- The scrubbed `docker` binary is found through PATH, as before.
- postcheck.sh (plan 03-27) must be added to `watched_compute` when it is created.

## Known Stubs

None.

## Threat Flags

None. T-03-57 and T-03-58 are mitigated as planned; the G4-13 fix closes the cleanup path that would have defeated T-03-57.

## Self-Check: PASSED

- harness/core-value/run.sh, runner-test.sh, README.md exist and are committed.
- Commits 9df5c8b, f816e74 and 30a2ec1 are ancestors of HEAD.
- `grep -c freeze_after_agent run.sh` >= 1, `FREEZE_AT_START` >= 2, `tamper` in runner-test.sh >= 3, `cannot write UNFREEZE.log` >= 1, `ls-files` in non-comment lines >= 1.
