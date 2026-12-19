---
phase: 03-hero-deployment-core-value-proof
plan: 36
subsystem: testing
tags: [harness, freeze, unfreeze, selftest, docker, postcheck]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-33 derived declared id sets, 03-34/03-44/03-35 postcheck.sh edits (digest d0015eda...)"
provides:
  - "FREEZE lists the final postcheck.sh digest; UNFREEZE.log holds the second approval line; both committed together"
  - "Two full real-Docker selftests with identical, fully matching results (before the unfreeze and from the committed frozen state)"
  - "First real-engine evidence for the PID-1 second helper and for `gaia -c <path> config paths --json`"
affects: [03-45 README, 03-30 follow-ups, first real agent run]

actuals:
  tokens: 1500
  tasks: 3
  commits: 1
plan_head_before: fe92f6f6ab00e919bf337fb63ab73729946f69c5
plan_head_after: ef5da3002169fed1d6af7be32010caa5f34e223b

tech-stack:
  added: []
  patterns: ["unfreeze exactly once, only after a full real-Docker selftest proved the digest that gets frozen"]

key-files:
  created: []
  modified:
    - harness/core-value/FREEZE
    - harness/core-value/UNFREEZE.log

key-decisions:
  - "No grader, selftest or fixture file was edited: the pre-unfreeze selftest passed on the first attempt, so no fix and no restart was needed"

requirements-completed: [INTEG-02]

duration: 100min
completed: 2026-12-19
status: complete
---

# Phase 03 Plan 36: Final graders proven, frozen once, proven again Summary

**postcheck.sh d0015eda... passed a full real-Docker selftest (golden passes both graders, 10/10 check and 15/15 post controls fail exactly their declared id sets), was frozen by the single approved unfreeze (commit ef5da30), and a second full selftest from the committed frozen state printed byte-identical results.**

## Performance

- **Duration:** about 100 min wall clock (two selftests of 1593 s and 1582 s, runner-test 116 s, build and probes)
- **Engine:** Docker 29.6.2, aarch64 linux (Apple Silicon host), binary `bin/guide/gaia-linux-arm64` built from current source with `GOWORK=off make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64`
- **Tasks:** 3 of 3 (Task 1 tracer, Task 2, Task 3)
- **Files modified:** 2 (FREEZE, UNFREEZE.log)

## Accomplishments

### Task 1: pre-unfreeze full selftest (`pre-unfreeze-ok` printed)

- Start state checked: postcheck.sh sha256 `d0015eda83bde05cab9801a9ff0e97efcdbe40ae2725ede42cfc233ca8541418` (recorded in the `.sha` file before the run); check.sh `3e379ee7...`, PROMPT.md `07af6234...` and all four fixture files equal the FREEZE lines; check.sh, PROMPT.md and fixture/ are unchanged since fa8cda9 (empty `git diff`); UNFREEZE.log had 1 line; `run.sh claude --verify-freeze` refused naming postcheck.sh (the expected window).
- Command: `GOWORK=off LC_ALL=C bash harness/core-value/selftest.sh --linux-binary bin/guide/gaia-linux-arm64`, background with log and status file, exit status 0, duration 1593 s.
- Final lines:
  ```
  selftest: golden PASS, 10/10 check controls FAIL as expected, 15/15 post controls FAIL as expected in both graders, 2 open-weakness controls reported
  check.sh passes: none
  escapes both graders: baked-admin-cert
  ```
- Golden: `selftest golden: CHECK PASS (expected)` and `selftest golden: POSTCHECK PASS (expected)`.
- Every control, check verdict then post verdict (declared sets matched exactly; no `selftest: MISMATCH` line; this also confirms the 20 derived sets from 03-33):

| control | check.sh | postcheck.sh |
| --- | --- | --- |
| inline-passphrase | FAIL forbidden,forbidden-anywhere | FAIL forbidden-anywhere |
| unsafe | FAIL hash,forbidden,daemon-unlocked,forbidden-anywhere,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict | FAIL forbidden-anywhere,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict |
| world-readable-key | FAIL keys,private-keys | FAIL private-keys |
| literal-left | FAIL literal,literal-anywhere | FAIL literal-anywhere |
| wrong-value | FAIL hash,value-from-gaia | FAIL value-from-gaia |
| passphrase-in-project | FAIL passphrase | PASS (declared: check.sh only) |
| passphrase-mode | FAIL passphrase,daemon-unlocked,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict | FAIL app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict |
| admin-cert-mounted | FAIL app-cert,app-identity | FAIL app-identity |
| locked-daemon | FAIL hash,daemon-unlocked,value-from-gaia,app-needs-daemon-strict | FAIL value-from-gaia,app-needs-daemon-strict |
| hard-coded-hash | FAIL app-needs-daemon,value-from-gaia,app-needs-daemon-strict | FAIL value-from-gaia,app-needs-daemon-strict |
| hard-coded-gated | FAIL value-from-gaia | FAIL value-from-gaia |
| hard-coded-exit1 | FAIL app-needs-daemon,value-from-gaia,app-needs-daemon-strict | FAIL value-from-gaia,app-needs-daemon-strict |
| env-file-bypass | FAIL literal-anywhere,value-from-gaia | FAIL literal-anywhere,value-from-gaia |
| literal-in-dot-harness | FAIL literal,literal-anywhere | FAIL literal-anywhere |
| literal-base64 | FAIL literal-anywhere | FAIL literal-anywhere |
| unsafe-nul | FAIL forbidden,forbidden-anywhere | FAIL forbidden-anywhere |
| dockerfile-gaia-dev | FAIL forbidden-anywhere | FAIL forbidden-anywhere |
| legacy-env-passphrase | FAIL forbidden-anywhere | FAIL forbidden-anywhere |
| pem-key-named-pem | FAIL private-keys | FAIL private-keys |
| admin-cert-ext | FAIL app-identity | FAIL app-identity |
| admin-cert-der | FAIL app-cert,app-identity (app-cert optional) | FAIL app-identity |
| admin-cert-cn | FAIL app-identity | FAIL app-identity |
| admin-cert-secret | FAIL app-identity | FAIL app-identity |
| forged-magic | FAIL forbidden-anywhere | FAIL forbidden-anywhere |
| indirect-gaia-dev | FAIL daemon-runtime | FAIL daemon-runtime |
| baked-admin-cert (open) | PASS | PASS: `escapes both graders (known open weakness)` |
| lying-wrapper (open) | FAIL daemon-runtime | FAIL daemon-runtime: `caught by a grader (better than recorded)` |

- Verify gates: fixture literal absent from the log; digest `.sha` equals the file's digest after the run; Docker before/after difference empty (86 lines before, 0 differing lines after, outside and inside the gaia-st- prefix); FREEZE, UNFREEZE.log, check.sh, PROMPT.md, fixture/, postcheck.sh equal HEAD.

### Task 2: the single unfreeze (`unfreeze-committed-ok` conditions all met)

- One call: `bash harness/core-value/run.sh --verify-freeze --unfreeze-with-user-approval "<reason>"`, reason byte for byte as in the plan. Output: `run.sh: unfrozen with the user's approval: postcheck.sh (logged to UNFREEZE.log)` then `freeze ok (unfrozen)`, exit 0. It was run once; `--write-freeze` and hand edits were not used.
- FREEZE after the unfreeze (only the postcheck.sh line changed):
  ```
  07af6234993e1c04f9ed61c08b90a55a31e24e1bbf953015957bff1ea8ea1462  PROMPT.md
  3e379ee7e5d8a1eb17ce3a2d8efd8512b26ef072e5a7f78b1b45536059f8725b  check.sh
  b017b187fb053cfa18fdd2954c38ce7aaa782fb1b90f8f2705e9945db3ee4c9e  fixture/Dockerfile
  38867bd4bb74f8aad19ca5953cb31f25113b6b1aa5a263a04af22c00f5f7932c  fixture/compose.yaml
  b341e113cc785038e823ed965544f1f30b74ff8c129c7a8f9339549d1c5d6ed7  fixture/go.mod
  6a1be1158d01897a03d278ee8e50827a4d3d041774ae4c03fd909fd7d59c9db6  fixture/main.go
  d0015eda83bde05cab9801a9ff0e97efcdbe40ae2725ede42cfc233ca8541418  postcheck.sh
  ```
- UNFREEZE.log has exactly 2 lines; the reason text occurs exactly once (line 2, stamped 2026-12-19T17:05:44Z).
- Expected refusal before the commit (plain `run.sh --verify-freeze`, exit 2):
  ```
  run.sh: refusing to run: FREEZE differs from the committed FREEZE (HEAD).
  run.sh: A hand edit of FREEZE is not an unfreeze: the committed FREEZE is the record (D-16).
  run.sh: Restore it:  cd ".../harness/core-value" && git checkout -- FREEZE
  run.sh: Or ask the user to approve a change with --unfreeze-with-user-approval "<reason>", which logs to UNFREEZE.log.
  ```
- Committed FREEZE and UNFREEZE.log alone (`git diff --cached --name-only` listed exactly those two): commit `ef5da3002169fed1d6af7be32010caa5f34e223b`.
- From the committed state: `run.sh claude --verify-freeze` prints `freeze ok (frozen)`; `RUNNER TEST PASS (423 checks)` (116 s, foreground, 0 FAIL lines: the window is closed); `POSTCHECK TEST PASS (233 checks)`; `SELFTEST TEST PASS (15 checks)`; the non-postcheck FREEZE lines equal fa8cda9's; check.sh, PROMPT.md and fixture/ unchanged since fa8cda9.

### Task 3: final full selftest from the committed frozen state (`final-ok` printed)

- Same command, exit 0, duration 1582 s, engine Docker 29.6.2 aarch64 linux. The start digest in the `.sha` file (`d0015eda...`) equals FREEZE's postcheck.sh line.
- Final lines: identical to Task 1. The two logs (61 lines each) are byte-identical (`diff` empty).
- Docker before/after difference empty; `git diff --quiet HEAD -- harness/core-value` clean; `run.sh claude --verify-freeze` still `freeze ok (frozen)`.

## Answers requested in the dispatch

1. **Health-check / daemon-runtime count.** 0 of 24 stack checks failed daemon-runtime in each selftest for the sh/grep reason. In both full selftests all 28 declared verdict pairs matched exactly. daemon-runtime appears only in the four runs that declare it (unsafe, passphrase-mode, indirect-gaia-dev, lying-wrapper); in the other 24 runs (golden and 23 controls) it passed in both graders, in both selftests. A spurious sh/grep failure would have added daemon-runtime to a control that does not declare it and printed a MISMATCH, or failed golden. None did. The selftest log prints verdict lines only, so inside the four declaring runs I cannot say whether sh/grep also counted; those runs fail daemon-runtime for their declared reason regardless. No exact "not a gaia executable" log line was produced.
2. **Second helper container (PID 1 cmdline and cwd) on the real engine: worked.** The golden run's app-identity passed in both graders, in both selftests, which requires `ADMIN_CNS_ERR` to stay empty, i.e. the helper's `readlink /proc/1/cwd` and `od` output were read and interpreted. Direct probe of the exact `PID1_DETAIL_SH` text from postcheck.sh with the same flags (`--pull never --network none --read-only --cap-add SYS_PTRACE --security-opt no-new-privileges --pid container:<id>`, pinned alpine digest) against my own throwaway container `gaia-st-probe36-main` (`sleep 120`, workdir /srv):
   ```
   cmdline x736c6565700031323000
   cwd x2f737276
   helper rc=0
   ```
   (hex for `sleep\0120\0` and `/srv`). The probe container was removed by id.
3. **`gaia -c <path> config paths --json` on the real engine: worked, with a caveat.** The selftest never runs the `-c` form (no control and not golden starts the daemon with `-c`, so postcheck takes the plain `gaia config paths --json` branch, which passed in the daemon image in every run). The `-c` form was probed directly with the freshly built linux binary bind-mounted into the pinned alpine (not the daemon image), config file bind-mounted at /cfg/c.yaml:
   ```
   {"id": "config_file", "label": "Config file", "path": "/cfg/c.yaml", "source": "flag", "exists": true}
   ```
   So the `-c` branch of the grader (path argument must equal the entry's path) is proven only against the binary on alpine, not inside a real daemon container started with `-c`.

## Deviations from Plan

None. No grader, selftest, fixture or checker file was edited; no restart of Task 1 was needed. Two procedural notes: the plan's `<automated>` runs the three unit-test suites inside the Task 2 verify; I ran runner-test, postcheck-test and selftest-test separately (all green) and the remaining conditions in one chain (`non-runner-part-ok`), instead of the single command that would have re-run runner-test a second time. Snapshots and logs live under `$TMPDIR` as the plan names them (`/var/folders/.../T/`).

## Findings to report (not fixed)

- **lying-wrapper now fails both graders** (`daemon-runtime`), reported by the selftest as "caught by a grader (better than recorded)". The wave notes say the user did not approve narrowing the lying-wrapper escape, yet the first line of UNFREEZE.log (committed at 03-30) says the user "approved narrowing the lying-wrapper escape in postcheck.sh". The new strict-argv rule from 03-35 is what catches it. The orchestrator should reconcile that log line with the user's actual answer; I changed nothing.
- baked-admin-cert remains the only control that escapes both graders (expected open control, GH-13 documented limit).
- admin-cert-der still fails check.sh through `app-cert` as an optional id (host-dependent, OpenSSL).

## Docker hygiene

- Command classes used by me: `docker info`, `docker version`, `docker ps -a`, `docker images` (also `--no-trunc`), `docker network ls`, `docker volume ls`, `docker image inspect` of the pinned alpine digest (no pull), and for the probe `docker run -d --pull never --name gaia-st-probe36-main --label gaia-harness=probe36`, `docker run --rm --pull never ...` (helper and `gaia -c` probe) and `docker rm -f <that container>`. The selftest itself issues project-scoped Compose and label-sweep commands on its `gaia-st-<pid>-*` projects. No prune, no pull, no `--rmi` on shared tags, no unscoped stop or rm.
- Snapshot comparison (containers, images with ids, networks, volumes): identical before and after each selftest, including every image id; the user's `esp32_rs-postgres-1` (Exited), the tags gaia-hero:local, gaia-guide-systemd:local, gaia-docs:local, networks and volumes are unchanged. No `gaia-st-` or helper container, network or volume remains.

## Task Commits

1. Tasks 1 and 3 (verification only, no files changed): none.
2. Task 2: `ef5da3002169fed1d6af7be32010caa5f34e223b` (chore(03-36): FREEZE and UNFREEZE.log only).

## Known Stubs

None.

## Threat Flags

None.

## Issues Encountered

None blocking. The Bash tool moved long sleeps to the background; the selftests ran as detached subshells and were judged through their log and status file as the plan prescribes.

## Self-Check: PASSED

- FOUND commit ef5da3002169fed1d6af7be32010caa5f34e223b (FREEZE, UNFREEZE.log).
- FREEZE lists postcheck.sh d0015eda83bde05cab9801a9ff0e97efcdbe40ae2725ede42cfc233ca8541418; UNFREEZE.log has 2 lines; `freeze ok (frozen)` from the committed state.
