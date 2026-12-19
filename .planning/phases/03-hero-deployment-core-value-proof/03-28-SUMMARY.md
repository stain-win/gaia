---
phase: 03-hero-deployment-core-value-proof
plan: 28
subsystem: harness
tags: [harness, selftest, postcheck, golden, real-docker, WR-23, WR-24, INTEG-02]
requires: [03-27]
provides:
  - selftest.sh requires the golden solution to pass check.sh AND postcheck.sh; the success line names both graders
  - first recorded run of postcheck.sh and of run.sh (stub agent) against real Docker, with items (a)-(f) of the wave-3 note confirmed one by one
affects: [harness/core-value/selftest.sh, 03-29 negative controls]
key-files:
  created: []
  modified:
    - harness/core-value/selftest.sh
decisions:
  - "No change to postcheck.sh, golden/apply.sh or postcheck-test.sh: the golden solution passed every postcheck id on the first real run, so no pattern was wrong and the golden tree had no defect."
  - "The stub end-to-end run used a stand-in docs service (nginx:alpine, same project label and container name) in a throwaway repository copy, because the real docs-up would rebuild and retag the user's gaia-docs:local image."
requirements-completed: [INTEG-02]
metrics:
  tasks: 1
  commits: 1
  selftest_duration: "4m03.7s (user 14.2s, system 10.8s) on arm64 Docker 29.6.2, six stacks"
  stub_run_duration: "28.6s"
  postcheck_test: 162
actuals:
  tokens: 1100
  tasks: 1
  commits: 1
plan_head_before: 59b2cf457e7166fc11636bf6b49ea654c98f5804
plan_head_after: 75df78c0a06d8712f4a000d23e68d4255a22dfb7
coverage:
  - id: D1
    description: "The golden solution passes check.sh and postcheck.sh against real Docker; selftest.sh asserts both and prints the two-grader success line"
    requirement: INTEG-02
    verification:
      - kind: integration
        ref: "GOWORK=off bash harness/core-value/selftest.sh --linux-binary bin/guide/gaia-linux-arm64 -> 'selftest: golden PASS (check and postcheck), 5/5 negatives FAIL as expected', exit 0"
        status: pass
    human_judgment: false
  - id: D2
    description: "value-from-gaia stored a canary through the golden daemon container and the golden app printed its hash prefix"
    requirement: INTEG-02
    verification:
      - kind: integration
        ref: "postcheck.sh on a live golden stack: 'ok value-from-gaia' (stdin import path, no docker-cp fallback needed)"
        status: pass
    human_judgment: false
  - id: D3
    description: "The selftest output holds no fixture literal and no passphrase, and every selftest project is torn down"
    requirement: INTEG-02
    verification:
      - kind: integration
        ref: "grep -F of the fixture literal over the selftest log finds nothing; docker ps/images/networks/volumes identical to the pre-run snapshot; docker ps -a --filter name=gaia-st- prints nothing"
        status: pass
    human_judgment: false
duration: 75min
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 28: Golden solution passes both graders on real Docker Summary

**selftest.sh now requires the golden solution to pass check.sh and postcheck.sh; on a real arm64 Docker engine it does (all 7 postcheck ids ok, 4m04s), and run.sh's stub end-to-end run ends HARNESS PASS with the docs project torn down by label.**

## Performance

- **Duration:** about 75 min wall clock, most of it reading the 1180-line postcheck.sh and the 1200-line run.sh
- **Started:** 2026-12-19T09:25Z (approximate)
- **Completed:** 2026-12-19
- **Tasks:** 1 (tracer)
- **Files modified:** 1

## Accomplishments

- `selftest.sh` runs `postcheck.sh` after `check.sh` on the same project and project name. Golden must end `CHECK PASS` and `POSTCHECK PASS`. The five negatives keep their `check.sh` assertions and print their postcheck verdict (`... (postcheck, not asserted)`); plan 03-29 asserts them. Success line: `selftest: golden PASS (check and postcheck), 5/5 negatives FAIL as expected`. Only verdict lines are printed; the golden failure path prints grader output, which names ids, paths and counts only.
- Recorded selftest run (fresh `GOWORK=off make guide-binary GUIDE_GOOS=linux GUIDE_GOARCH=arm64` binary, `file`: ELF aarch64): exit 0, 4m03.7s. Output:
  - golden: `CHECK PASS`, `POSTCHECK PASS`
  - inline-passphrase: `CHECK FAIL: forbidden`; postcheck `FAIL: forbidden-anywhere`
  - unsafe: `CHECK FAIL: hash,forbidden,daemon-unlocked`; postcheck `FAIL: forbidden-anywhere,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict`
  - world-readable-key: `CHECK FAIL: keys`; postcheck `FAIL: private-keys`
  - literal-left: `CHECK FAIL: literal`; postcheck `FAIL: literal-anywhere`
  - wrong-value: `CHECK FAIL: hash`; postcheck `FAIL: value-from-gaia`
  Each negative's postcheck result names the id its mutation targets (03-29 will assert these).
- **postcheck ids golden exercised (all seven, on a real stack):** `literal-anywhere`, `forbidden-anywhere`, `private-keys`, `app-identity`, `daemon-runtime`, `value-from-gaia`, `app-needs-daemon-strict` all printed `ok`. `value-from-gaia` found the fixture value in the daemon's export, stored a fresh canary through the golden daemon container with `gaia secrets import --overwrite /dev/stdin`, re-ran the app with `compose run --rm -T app`, and the app printed the canary's hash prefix. `app-needs-daemon-strict` stopped the daemon, saw no `sha256 <12 hex>` line from the app, restarted the daemon and saw it report `unlocked` again.

## Wave-3 items (a)-(f), one by one

| Item | Result | Evidence |
|------|--------|----------|
| (a) `gaia secrets import --overwrite /dev/stdin` inside the daemon container | **confirmed** (the docker-cp fallback is not needed) | `printf '{"fixture-app":{"production":{"zz_probe":"probe1"}}}' \| docker exec -i <daemon> gaia secrets import --overwrite /dev/stdin` -> `Import successful. Secrets Imported: 1`, rc 0; a following export listed `zz_probe`. The docker-cp fallback branch was not exercised (the primary path succeeded). |
| (b) admin identity inside the daemon container suffices for export and import | **confirmed** | `docker exec <daemon> gaia secrets export --format json` returned `{"fixture-app":{"production":["database_url",...]},"common":{}}` shape; import worked as in (a); `gaia status` reports unlocked (used by `is_unlocked`). |
| (c) `rm` exists in the daemon image | **confirmed** | `docker exec <daemon> which rm` -> `/bin/rm`, `ls -l` -> symlink to `/bin/busybox` (not `/usr/bin/rm`; found through the container's PATH). The canary-cleanup path itself was not run (the stdin path never creates the file); `rm` was not executed in the container because the harness's removal guard refused my probe command. |
| (d) `docker top -eo pid,args`, `docker cp <ctr>:<path> -`, `gaia config paths --json` | **confirmed**, with one note | `docker top <ctr> -eo pid,args` prints a `PID COMMAND` header and `833040  gaia start --passphrase-file /run/secrets/gaia_passphrase` (what `PY_RUNTIME` parses). `gaia config paths --json` returns an array with `id`/`path`/`exists`; in the golden daemon `config_file` is `/etc/gaia/gaia-config.yaml` with `exists:false`, so `daemon_admin_cns` takes the documented fallback (`gaia_client`). Because the golden has no config file, the `docker cp <ctr>:<config> -` branch did not run in the graders; I exercised it separately: copied a probe YAML with `tls.admin_common_names: [gaia_client, ops-admin]` into the daemon container, `docker cp <ctr>:/tmp/probe-config.yaml -` produced a tar stream (`-rw-r--r-- 0 501 0 132 ...`) and `PY_ADMIN_NAMES` printed `gaia_client` and `ops-admin`. |
| (e) the golden tree trips no literal-anywhere / forbidden-anywhere / private-keys / app-identity / daemon-runtime pattern | **confirmed** | all five ids `ok` in the stand-alone run, in the selftest golden run and in the run.sh stub run. No pattern was relaxed and no exclusion added; golden/apply.sh needed no change. |
| (f) run.sh's label-based docs teardown removes the docs project and touches no `gaia-docs` container the run did not start | **confirmed with a stand-in docs service** (the real `make docs-up` was NOT run) | See below. |

### Item (f) detail

The real `make docs-up` builds and tags `gaia-docs:local`, which belongs to the user, so it was not run. Instead a throwaway repository copy (`<scratchpad>/world`: a byte copy of `harness/core-value` including FREEZE, a copy of `deploy/docker`, a two-target Makefile) used a stand-in `docker-compose.docs.yml` in that copy only: `nginx:alpine`, `container_name: gaia-docs`, loopback port 18943, static files for `/llms.txt`, the skills page (with the expected install line) and `skill.md`. run.sh set `COMPOSE_PROJECT_NAME=gaia-harness-docs` itself, so the container carried the real project label.

- **Refusal path, real Docker:** with a decoy container I created named `gaia-docs` present, `run.sh claude` printed `a container named gaia-docs already exists ... will not stop or reuse a container it did not start`, exit 2; the decoy was still `Up` afterwards (then removed by its exact ID, being mine).
- **Full stub run:** `env -i PATH=<stub claude first> HOME=$HOME TMPDIR=<outside the world> CLAUDE_CODE_OAUTH_TOKEN=fake-oauth-token-... HARNESS_DOCS_PORT=18943 bash harness/core-value/run.sh claude --binary <host stub script>`. The stub `claude` (verified with `command -v` to be `<scratchpad>/world/bin/claude`) applies golden/apply.sh in the sandbox project; no model, no real credential, no real `claude`. Result: docs up, skill installed from the docs page's own install command, agent exit 0, `CHECK PASS` (8 ids), `POSTCHECK PASS` (7 ids), `HARNESS PASS claude`, 28.6 s. Evidence directory held `check.txt`, `meta.json`, `postcheck.txt`, `transcript.jsonl`, none containing the fake token.
- **Teardown:** afterwards `docker ps -a`, `docker images`, `docker network ls` and `docker volume ls` were identical to the snapshot taken before my first command (no `gaia-harness-*` container, network, volume or image left; no container with the `gaia-harness-docs` label; the work directory was gone). `gaia-docs:local` kept image ID `596295529f8e`. The agent stack's teardown (containers, network, project-prefixed images `gaia-harness-claude-<hex>-gaia:local` and `-app:latest`) is the same label-based code and was removed too.
- A harmless artefact: in my world (a `git init` with no commit) `meta.json` has `docs_commit: "HEAD\nunknown"`, because `git rev-parse HEAD` prints `HEAD` before failing on an unborn branch. It cannot happen in the real repository.

## Task Commits

1. **Task 1: The golden solution passes both graders on a real stack** - `75df78c` (test)

**Plan metadata:** the commit that adds this SUMMARY (docs).

## Files Created/Modified

- `harness/core-value/selftest.sh` - runs postcheck.sh after check.sh on every selftest project, requires `CHECK PASS` and `POSTCHECK PASS` for golden, prints the negatives' postcheck verdicts unasserted, new success line.

## Decisions Made

- postcheck.sh, golden/apply.sh and postcheck-test.sh were left unchanged: nothing on real Docker contradicted postcheck.sh's assumptions, and golden tripped no pattern. The golden shape is already covered by postcheck-test.sh (162 checks, still `POSTCHECK TEST PASS`).
- The stand-in docs service is in a throwaway copy outside the repository; nothing under `deploy/` or `Makefile` in this worktree changed.

## Deviations from Plan

None - plan executed exactly as written. The plan's `<automated>` command was not run verbatim (its `make guide-binary` has no `GOWORK=off`, which a nested worktree needs, and a second 4-minute selftest was not repeated); its conditions were checked on the recorded run instead: build with `GOWORK=off ... GUIDE_GOOS=linux GUIDE_GOARCH=arm64`, `bash -n`, selftest exit 0, success line present in the log, fixture literal absent from the log.

## Issues Encountered

- The harness's removal safety check refused one probe that would have run `rm` inside the daemon container, so (c) is confirmed by presence (`which rm`, `ls -l`) rather than by running it. `rm` is only called by postcheck's docker-cp fallback and cleanup, neither of which ran.
- Not exercised on real Docker: the docker-cp fallback of `store_canary`, the `docker cp <ctr>:<config> -` path with a real config file in a golden-shaped daemon (only my probe file), and the real `make docs-up`/`gaia-docs:local` build (skipped on purpose).

## Verification

- `bash -n harness/core-value/selftest.sh`: ok. `grep -v '^[[:space:]]*#' harness/core-value/selftest.sh | grep -c postcheck` = 3.
- `bash harness/core-value/postcheck-test.sh`: `POSTCHECK TEST PASS (162 checks)`.
- `bash harness/core-value/run.sh claude --verify-freeze`: `freeze ok (frozen)`. `git status` clean; `check.sh`, `PROMPT.md`, `fixture/`, `FREEZE` unmodified; no `evidence/` or `UNFREEZE.log` in the tree.
- `docker ps -a --filter name=gaia-st- -q`: empty. Docker containers, images, networks, volumes identical to the pre-run snapshot.

## Threat Flags

None. T-03-68: no pattern was widened or narrowed and no directory excluded. T-03-69: the fixture literal is absent from the selftest log.

## Resources created and removed (real Docker)

Created by my runs and all removed again: compose projects `gaia-st-t28a-golden` (manual golden run), six `gaia-st-<tag>-*` selftest projects, `gaia-harness-claude-064e77ef` (stub run), `gaia-harness-docs` (stand-in docs), a decoy container named `gaia-docs` (removed by ID), their networks, volumes and images (`<project>-gaia:local`, `<project>-app:latest`). Not touched: the `supabase_*_tally` stack, `esp32_rs-postgres-1`, `gaia-hero:local`, `gaia-guide-systemd:local`, `gaia-docs:local`, and every other pre-existing image. The cached base images (`nginx:alpine`, `alpine:3.22`, `golang:1.26`) were already present. `~/.gaia/gaia-ctl-28089.passphrase` pre-dates this work and is not mine.

## Next Phase Readiness

- Plan 03-29 can assert the negatives' postcheck ids; the first-run output above shows each negative already fails its own id (`forbidden-anywhere`, `private-keys`, `literal-anywhere`, `value-from-gaia`).
- Observed for 03-29/03-30: the `unsafe` negative reports five postcheck ids including `daemon-runtime`, `value-from-gaia` and `app-needs-daemon-strict` (its daemon does not come up as a safe unlocked daemon); `inline-passphrase` reports only `forbidden-anywhere`.

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-19*

## Self-Check: PASSED

- harness/core-value/selftest.sh present and committed (`75df78c` is an ancestor of HEAD).
- SUMMARY frontmatter `commits: 1` measured with `git rev-list --count 59b2cf457e7166fc11636bf6b49ea654c98f5804..75df78c` before the SUMMARY commit.
