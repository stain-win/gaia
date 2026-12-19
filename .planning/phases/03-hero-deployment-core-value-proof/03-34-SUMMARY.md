---
phase: 03-hero-deployment-core-value-proof
plan: 34
subsystem: testing
tags: [harness, postcheck, pipefail, docker, trap, frozen-file, gap-closure]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-27 postcheck.sh, 03-32 runner-test isolation of the FREEZE check, 03-33"
provides:
  - "GH-05: daemon log, status output and canary shape are captured, then matched; an unreadable daemon log fails daemon-runtime closed"
  - "known item (a): helper image pinned by digest, presence-checked locally, run with --pull never, absent => daemon-runtime fails closed"
  - "GH-08: the fixture value is put back when postcheck is interrupted (INT, TERM, ALRM) or exits early after the canary is stored"
affects: [03-35, 03-36, 03-44, 03-45]

actuals:
  tokens: 4697
  tasks: 2
  commits: 2

plan_head_before: 9bbb5899371b35a1d5bcd2043ace539016f6b514
plan_head_after: 7bd8f339c887a455b231d673a24f6148c838165e

tech-stack:
  added: []
  patterns:
    - "capture-then-match: no quiet grep reads a pipe under pipefail"
    - "canary-outstanding flag + put-back document built before the canary is stored; EXIT trap restores once"

key-files:
  created: []
  modified:
    - harness/core-value/postcheck.sh
    - harness/core-value/postcheck-test.sh

key-decisions:
  - "PROC_IMAGE is alpine@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f, re-read from the local alpine:3.22 RepoDigests (multi-arch index digest); docker image inspect of that digest reference succeeds locally"
  - "A failed canary store leaves the outstanding flag set, so the exit handler still tries the put-back (the flag is set immediately before store_canary, as the plan says)"
  - "The put-back is not retried by the exit handler after the normal path already attempted it (flag cleared after the normal put-back, whether it succeeded or not)"

requirements-completed: [INTEG-02]

duration: 55min
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 34: postcheck banner, helper image and interruption fixes Summary

**postcheck.sh no longer loses the unsafe banner to pipefail, runs its process-table helper only from a locally present digest-pinned alpine image (never pulled), and puts the fixture value back when interrupted, under the user's second-unfreeze approval of 2026-12-19.**

## Performance

- **Duration:** about 55 min
- **Completed:** 2026-12-19T14:43Z
- **Tasks:** 2
- **Files modified:** 2

## Accomplishments

- GH-05: `check_daemon_runtime` reads `docker logs --tail 5000` into a variable under the time cap and matches it with a byte-wise fixed-string grep on a here-string; a `docker logs` failure is the finding "the daemon's log could not be read; not judged clean". `is_unlocked` and the canary shape test use the same capture-then-match pattern, so no quiet grep reads a pipe in postcheck.sh any more (non-comment pipeline count 3 -> 0).
- Known item (a): `PROC_IMAGE` is the alpine digest reference; `docker image inspect` of it runs once before the three samples (absent => `FAIL daemon-runtime: the helper image <ref> is not present locally; the grader does not pull images`, no helper started); the helper `docker run` carries `--pull never`. The daemon-runtime comment block says so.
- GH-08: the put-back document is built before the canary is stored; `PC_CANARY_OUT` is set immediately before `store_canary` is called with the canary document and cleared after the normal put-back; `pc_main` installs `trap pc_on_exit EXIT` and INT/TERM/ALRM traps that exit 130/143/142; the handler clears the flag first, re-stores the put-back document through `store_canary` under the existing time caps, unsets the variables, prints nothing.

## RED results (new cases against the previous postcheck.sh)

Task 1 (postcheck-test.sh with the new cases and the unmodified postcheck.sh; 5 of 198 checks failed):

```
FAIL GH-05: the unsafe banner is found at the head of a 3 MB log (got: ok daemon-runtime)
FAIL GH-05: an unreadable daemon log fails daemon-runtime closed (got: ok daemon-runtime)
FAIL GH-05: is_unlocked reads a long status output (got: FAIL value-from-gaia: gaia status inside the daemon container does not report unlocked)
FAIL item a: the helper runs by digest with --pull never (helper: run --rm --network none --read-only --cap-add SYS_PTRACE --security-opt no-new-privileges --label gaia-harness=postcheck-helper --pid container:daemon1 alpine:3)
FAIL item a: an absent helper image fails daemon-runtime closed without starting a helper (got: ok daemon-runtime)
```

Task 2 (task 1 applied, no traps; 3 of 201 failed):

```
FAIL GH-08: TERM after the canary is stored puts the fixture value back (status 143, wanted 143; the store holds: other; signal sent: yes)
FAIL GH-08: INT after the canary is stored puts the fixture value back (status 130, wanted 130; the store holds: other; signal sent: yes)
FAIL GH-08: ALRM after the canary is stored puts the fixture value back (status 142, wanted 142; the store holds: other; signal sent: yes)
```

An earlier draft of the two pipe-race fakes was not RED because the fake `docker` ran `cat` as a child and then exited 0, hiding the SIGPIPE; the fake now `exec`s `cat` so it is itself the writer, like the real docker. After that all five failed as above.

## Task Commits

1. **Task 1: banner check without pipefail races; helper image pinned by digest (GH-05, item a)** - `f3ff99e` (fix)
2. **Task 2: put the fixture value back on interruption (GH-08)** - `7bd8f33` (fix)

## Verification and window state

- `bash harness/core-value/postcheck-test.sh`: `POSTCHECK TEST PASS (201 checks)` (was 193 on the wave base; +5 +3).
- `bash harness/core-value/selftest-test.sh`: `SELFTEST TEST PASS (15 checks)`.
- Window, observed after each task commit: `bash harness/core-value/runner-test.sh` exit 1 with exactly one FAIL line, `FAIL the committed FREEZE matches the frozen files` (`RUNNER TEST FAIL: 1 of 423 checks failed`); `bash harness/core-value/run.sh --verify-freeze` exit 1 with `run.sh: refusing to run: a frozen input changed since FREEZE was written: postcheck.sh`.
- `git diff 9bbb589 HEAD` touches only postcheck.sh and postcheck-test.sh: FREEZE, UNFREEZE.log, check.sh, PROMPT.md and fixture/ are unchanged. No `--unfreeze-with-user-approval` and no `--write-freeze` was run.
- postcheck.sh sha256 after this plan: `74073c1dead78a5f5fae139d883bc7e3667b02204ea2538815bcbe0aaaf30a3d`.
- Acceptance greps: non-comment `| grep -q...` pipelines 0 (was 3); `PROC_IMAGE="alpine@sha256:<64 hex>"` count 1; `trap` lines 4.
- Docker: only read-only commands (`docker image inspect alpine:3.22` and the digest reference, `docker ps -a --format`, `docker images --format`); containers and images snapshot before and after identical. No helper container was started, nothing pulled.

## Deviations from Plan

None - plan executed exactly as written. (The test fakes were changed to `exec cat` once, as described under RED results, before the first commit.)

## Issues Encountered

None.

## Known Stubs

None.

## Threat Flags

None. The change adds no network endpoint or trust boundary; it narrows the helper image and log reads (T-03-80, T-03-81, T-03-83 mitigated; T-03-84: only the listed findings changed).

## Next Phase Readiness

Plans 03-44 and 03-35 edit postcheck.sh next; 03-36 runs the single unfreeze. The window stays open until then.

## Self-Check: PASSED

- harness/core-value/postcheck.sh and postcheck-test.sh exist and are committed.
- Commits f3ff99e and 7bd8f33 are ancestors of HEAD.
