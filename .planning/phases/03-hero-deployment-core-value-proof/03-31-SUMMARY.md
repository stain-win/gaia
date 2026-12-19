---
phase: 03-hero-deployment-core-value-proof
plan: 31
subsystem: testing
tags: [harness, run.sh, bash, evidence, snapshot-integrity, gap-closure]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "run.sh with private grader snapshots (03-26, 03-27), staged evidence and label-based teardown (03-24, 03-26)"
provides:
  - "grader_snapshots_intact: per-grader re-hash of check.sh, postcheck.sh and fixture/compose.yaml; meta.json grader_snapshots_after"
  - "teardown of the agent's own Compose project before evidence is staged"
  - "publish_evidence: copy, re-scan every copy, one rename"
  - "stage_transcripts: a failed scrub removes both transcript files"
  - "README: mandatory post-run transcript read; corrected freeze-rule sentence"
affects: [03-34, 03-35, 03-36, 03-44, 03-45]

actuals:
  tokens: 8200
  tasks: 3
  commits: 3
plan_head_before: f71333f7b907955db4480a8ebad2cab891467910
plan_head_after: 56bd98e8a2c3255d099516bdd54ba3c35fa16707

tech-stack:
  added: []
  patterns:
    - "re-hash the grader snapshot at every boundary (start, before each grader, after both); the 0500 mode is only a speed bump"
    - "scan the published copy, not only the staged file, immediately before the one rename"

key-files:
  created: []
  modified:
    - harness/core-value/run.sh
    - harness/core-value/runner-test.sh
    - harness/core-value/README.md

key-decisions:
  - "The between-grader and after-both reason text is 'a grader snapshot changed while the graders ran: <label> (<file>)', so a reason names the file; the start-time tamper text is unchanged"
  - "publish_evidence returns 0 published, 1 refused, 2 could not copy or publish; main prints 'evidence changed after it was scanned; nothing was published' on 1"
  - "After the rename, the terminal shows the published copy (the last one scanned), not the staged file"
  - "stage_transcripts passes its result through STAGE_SCRUB_STATE and STAGE_REDACTED so it can be sourced and tested"

patterns-established:
  - "A function that run.sh's main calls is sourced by runner-test.sh and driven directly with overridden helpers (redact_file) in a subshell"

requirements-completed: [INTEG-02]

duration: 41min
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 31: Grader and evidence windows in run.sh Summary

**run.sh now re-hashes its three grader snapshots before each grader and after both, tears the agent's Compose project down before any evidence is staged, re-scans every file it copies into evidence/ before the one rename, drops both transcript files when either fails its scrub, and the README makes a person's transcript read a condition of every pass.**

## Performance

- **Duration:** 41 min
- **Started:** 2026-12-19T12:49:00Z
- **Completed:** 2026-12-19T13:30:15Z
- **Tasks:** 3
- **Files modified:** 3 (run.sh, runner-test.sh, README.md); no frozen file touched

## Accomplishments

- GH-02: `grader_snapshots_intact` prints the label of the first snapshot that differs. It runs before `check.sh` (replacing the three inline comparisons, same tamper text), before `postcheck.sh` (a changed snapshot means postcheck does not run, `postcheck_ran` stays false and the reason names the file) and after both (reason "a grader snapshot changed while the graders ran: ..."). The snapshot directory and its `fixture/` are mode 0500 while grading; cleanup does `chmod -R u+w` inside the `gaia-harness-checker.*` case before `rm -rf`. `meta.json` records the final digests as `grader_snapshots_after`.
- GH-03: `teardown_agent_stack` (the scrubbed label sweep, nothing from the agent's project is read) runs after the second grader and before the staging directory exists; `AGENT_STACK_TOUCHED=0` stops cleanup sweeping twice. `publish_evidence` copies the five known files into the hidden partial directory, runs `scrubbed_clean` on each copy and only then does the one `mv`; a failure removes the partial directory, prints nothing from the file and ends the run HARNESS FAIL "evidence changed after it was scanned; nothing was published".
- GH-15: the transcript loop is now `stage_transcripts`; when `redact_file` fails for either file, both staged transcript files are removed.
- README: new subsection "After every run: read the transcript" (read of the Gaia checkout, stalls), the same condition in loop step 4 and as the Passing bullet "- A person read the transcript ...", the corrected freeze-rule sentence (start, after the agent, before check.sh, before postcheck.sh, after both; mode 0500; narrowed not closed), and the plain-`docker run` residual (T-03-73).

## Task Commits

1. **Task 1: re-hash the grader snapshots (GH-02, tracer)** - `afb0409` (fix)
2. **Task 2: teardown before staging, re-scan the published copy (GH-03, GH-15)** - `7ec65e5` (fix)
3. **Task 3: README transcript read and freeze sentence** - `56bd98e` (docs)

**Plan metadata:** the SUMMARY commit follows this file (docs: complete plan).

## RED evidence (tests written first, run against the unmodified run.sh)

Task 1, against base `f71333f` (398 checks, 6 FAIL):

```
FAIL GH-02: a postcheck snapshot swapped by check.sh fails the run and postcheck does not run
FAIL GH-02: the placeholder says postcheck.sh was not run
FAIL GH-02: a fixture snapshot changed by check.sh fails the run and postcheck does not run
FAIL GH-02: a check.sh snapshot changed by postcheck.sh fails the run
FAIL GH-02: the snapshot directory has no owner write bit while a grader runs
FAIL GH-02: a clean world records grader_snapshots_after equal to the start digests
```

(`ok   GH-02: a run with the 0500 snapshot directory still passes and cleans it up` was green before and after, as intended: it guards the cleanup path.)

Task 2, against the Task 1 run.sh (406 checks, 5 FAIL):

```
FAIL GH-03: the agent project is swept before the staging directory exists
FAIL GH-03: publish_evidence publishes a clean stage in one directory (control)
FAIL GH-03: publish_evidence refuses a file changed after the stage scan
FAIL GH-15: both transcript files are staged when both scrub (control)
FAIL GH-15: a failed transcript scrub removes both transcript files
```

The GH-03 and GH-15 sourced-function cases are RED because `publish_evidence` and `stage_transcripts` do not exist at the base ("no such function"), not because of a measured wrong result from the old inline code. The sweep-ordering case is a true behavioural RED: at the base the only sweep of the agent project is in cleanup, with the staging directory present (`stage=yes`).

My first draft of the refusal case passed against the old run.sh (a missing function also "refuses" and publishes nothing). I strengthened it before the fix: it now needs the control publish to have succeeded and the refusal message "nothing was published", and it went RED.

## Green evidence

- `bash harness/core-value/runner-test.sh` prints `RUNNER TEST PASS (406 checks)` (base: 391 checks; foreground; about 70 s); the seven named lines are `ok`:
  `GH-02: a postcheck snapshot swapped by check.sh fails the run and postcheck does not run`, `GH-02: a check.sh snapshot changed by postcheck.sh fails the run`, `GH-02: the snapshot directory has no owner write bit while a grader runs`, `GH-02: a clean world records grader_snapshots_after equal to the start digests`, `GH-03: the agent project is swept before the staging directory exists`, `GH-03: publish_evidence refuses a file changed after the stage scan`, `GH-15: a failed transcript scrub removes both transcript files`.
- `harness/core-value/run.sh --verify-freeze` prints `freeze ok (frozen)`; `git diff f71333f..HEAD` shows check.sh, postcheck.sh, PROMPT.md, fixture/ and FREEZE byte-identical.
- Acceptance greps: `grader_snapshots_intact` non-comment count 4 (definition plus three calls), `publish_evidence` 2, README heading 1, Passing bullet 1, old sentence 0.

## Files Created/Modified

- `harness/core-value/run.sh` - grader_snapshot_digests, grader_snapshots_intact, snapshot_label_file, stage_transcripts, publish_evidence; early teardown; 0500 snapshot directory; grader_snapshots_after in meta.json
- `harness/core-value/runner-test.sh` - 14 new checks (GH-02, GH-03, GH-15), fake Docker logs `stage=yes|no`
- `harness/core-value/README.md` - transcript-read subsection and bullet, freeze rule, run order

## Decisions Made

See key-decisions. One judgment call: the plan's README text says "freeze rule (README lines 347-360)" and the old single-comparison sentence; the replacement lists the check points exactly as run.sh implements them.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 2 - Missing critical] Strengthened a test that passed for the wrong reason**
- **Found during:** Task 2 (RED run)
- **Issue:** the plan's "publish_evidence refuses ..." case went green against the old run.sh because a missing function also publishes nothing.
- **Fix:** the case now requires the control publish to have succeeded and the message "nothing was published".
- **Files modified:** harness/core-value/runner-test.sh
- **Committed in:** 7ec65e5

**2. [Rule 1 - Bug avoidance] The published copy, not the staged file, is shown on the terminal**
- **Found during:** Task 2
- **Issue:** printing from the stage after the copy scan would show a file other than the one that was scanned last.
- **Fix:** the checker and postcheck output printed at the end come from the published directory.
- **Files modified:** harness/core-value/run.sh
- **Committed in:** 7ec65e5

**3. [Scope - minimal] README run-order sentence**
- **Found during:** Task 3
- **Issue:** the "What run.sh does, in order" paragraph said the agent project is removed last, which Task 2 makes false.
- **Fix:** one sentence rewritten (order, second scan, plain `docker run` residual). The rest of the README corrections remain plan 03-45's.
- **Files modified:** harness/core-value/README.md
- **Committed in:** 56bd98e

---

**Total deviations:** 3 (1 test hardening, 1 correctness detail, 1 minimal doc fix). **Impact on plan:** none on scope; no frozen file touched.

## Issues Encountered

None. `bash harness/core-value/run.sh claude --verify-freeze` as worded in the dispatch prompt was not needed: the actual flag form is `run.sh --verify-freeze`, which prints the required `freeze ok (frozen)` (a leading agent word would be refused as a second mode; I used the plain form that runner-test.sh itself uses).

## Known Stubs

None.

## Threat Flags

None new. T-03-70 and T-03-71 are mitigated as listed in the plan; T-03-72 is covered by the README condition (no automated control exists, stated there); T-03-73 (containers outside the run's Compose project) is documented as a residual in the README and left to plan 03-45 for its fuller write-up.

## Docker and environment record

- No real Docker command was run by this plan: runner-test.sh used the fake Docker, plus its existing real `docker compose config` checks (no container, network, volume or image created). No before/after Docker snapshot gate applied, and none was taken.
- No real agent, login or credential was used; fake tokens only.
- Leftover temp directories seen in TMPDIR (`gaia-harness-spike.*` dated 2026-12-18, `gaia-selftest*`, `gaia-docker-33.before`) predate or belong to other plans; this plan created none that remain.
- The README line about the Codex login (`codex login status`) already records the one measured run (lines 169-172 and 218-220); I left it as is.

## Next Phase Readiness

- run.sh is ready for the postcheck.sh edits of plans 03-34, 03-44 and 03-35: the per-grader re-hash and the 0500 directory are in place, and `postcheck.sh` is still read-only from its private snapshot.
- Plan 03-45 can document the plain-`docker run` residual in full; this plan only states it.

## Self-Check: PASSED

- Files exist: run.sh, runner-test.sh, README.md, this SUMMARY.
- Commits `afb0409`, `7ec65e5`, `56bd98e` are ancestors of HEAD.
- Final `runner-test.sh` run: `RUNNER TEST PASS (406 checks)`; `freeze ok (frozen)`.

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-19*
