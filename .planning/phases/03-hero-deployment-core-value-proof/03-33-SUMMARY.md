---
phase: 03-hero-deployment-core-value-proof
plan: 33
subsystem: testing
tags: [harness, selftest, negative-controls, bash, gap-closure, GH-07]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-29/03-30 selftest, negative/mutate.sh, check.sh and postcheck.sh (frozen)"
provides:
  - "selftest.sh with required and optional id sets per control, asserted for both graders (GH-07)"
  - "--only without golden refused unless --no-golden; --no-golden without --only refused; summary says 'golden not run (--no-golden)'"
  - "selftest-test.sh: Docker-free tests of the argument rules and the set assertion (15 checks)"
  - "A real-Docker smoke of the mechanism on golden plus four controls, with a Docker state check"
affects: [03-36 full selftest on the final graders, harness README ("--only" text)]

status: complete
commits: 4
plan_head_before: f71333f7b907955db4480a8ebad2cab891467910
plan_head_after: 9f2e167c2ef92206861009cea8d1256afea13f0a

actuals:
  tokens: 8300
  tasks: 3
  commits: 4

tech-stack:
  added: []
  patterns:
    - "RUNS entries name:grader:required:optional with plus-separated id lists; a comment above each entry says why each non-primary id fails"
    - "Main entry guarded by BASH_SOURCE so a Docker-free test can source the script and call its functions"

key-files:
  created:
    - harness/core-value/selftest-test.sh
  modified:
    - harness/core-value/selftest.sh

key-decisions:
  - "check.sh is held to the whole declared set (its own ids plus the postcheck ids it folds in); postcheck.sh to the postcheck-id part, so a control with no postcheck id must end POSTCHECK PASS"
  - "optional is used once: admin-cert-der's app-cert, which depends on the host's OpenSSL"
  - "--no-golden together with golden in the --only list is refused (exit 2) rather than silently picking one"
  - "Mismatch lines keep the upper-case word MISMATCH: per control `selftest <name>: SET MISMATCH <grader>: missing ...; extra ...`, and the final `selftest: MISMATCH` block is unchanged"

requirements-completed: [INTEG-02]

coverage:
  - id: D1
    description: "Every asserted negative control declares required and optional ids; a missing required id or an undeclared extra id is a set mismatch naming the ids, for both graders"
    requirement: INTEG-02
    verification:
      - kind: unit
        ref: "bash harness/core-value/selftest-test.sh#an exact declared set passes / a missing required id ... / an undeclared extra id ... / a host-dependent optional id ..."
        status: pass
      - kind: integration
        ref: "real-Docker smoke: selftest.sh --only golden,unsafe,passphrase-mode,env-file-bypass,admin-cert-der (exit 0, smoke-ok)"
        status: pass
    human_judgment: false
  - id: D2
    description: "selftest.sh --only without golden is refused before any Docker call unless --no-golden is given"
    requirement: INTEG-02
    verification:
      - kind: unit
        ref: "bash harness/core-value/selftest-test.sh#--only without golden is refused before any docker call (and three more argument cases)"
        status: pass
    human_judgment: false
  - id: D3
    description: "The smoke left no container, image, network or volume outside gaia-st- on the shared engine"
    requirement: INTEG-02
    verification:
      - kind: other
        ref: "sorted before/after snapshot of containers, non-dangling images, networks, volumes: empty comm -3 difference"
        status: pass
    human_judgment: false
  - id: D4
    description: "The derived sets of the 20 controls not exercised by the smoke match real grader output"
    requirement: INTEG-02
    verification: []
    human_judgment: true
    rationale: "Those sets are derived from mutate.sh and the graders (and the 03-29 recorded run); plan 03-36's full selftest on the final graders is the real-output check"

duration: 40 min
completed: 2026-12-19
---

# Phase 3 Plan 33: Selftest id sets and the --no-golden rule Summary

**selftest.sh now credits a negative control only when the graders fail it for exactly the declared reasons (required plus host-dependent optional ids, both graders), and a partial run without golden is refused unless `--no-golden` says so.**

## Accomplishments

- GH-07 closed in `harness/core-value/selftest.sh`: the 28 RUNS entries are `name:grader:required:optional`; `grade_set` / `assert_control` hold check.sh to the whole declaration and postcheck.sh to its postcheck ids (`SELFTEST_PC_IDS`). A missing required id or an undeclared extra id prints `selftest <name>: SET MISMATCH <grader>: missing ...; extra ...` and adds to the final `selftest: MISMATCH` block.
- `--only` without golden exits 2 with "--only without golden proves nothing about the stack; add golden to the list or pass --no-golden" before any Docker call; `--no-golden` without `--only` and `--no-golden` with golden listed also exit 2; a `--no-golden` run prints "golden not run (--no-golden)" and exits by the mismatches only.
- `harness/core-value/selftest-test.sh` (new, Docker-free, fake `docker` on PATH that logs and fails): `SELFTEST TEST PASS (15 checks)`, including the ten named lines of the plan.
- Real-Docker smoke passed on the first run with no declared set corrected.

## Task commits

| Task | Commit | What |
|------|--------|------|
| 1 (RED) | 3ceacf2 | selftest-test.sh with the first case, failing against the old selftest.sh |
| 1 (GREEN) | a9ef13c | selftest.sh as functions, BASH_SOURCE guard, `--no-golden`, `--only` rule |
| 2 (RED) | 7980c52 | eleven set-assertion checks, all failing before the functions existed |
| 2 (GREEN) | 9f2e167 | RUNS with declared sets, set assertion for both graders |
| 3 | none | the smoke changed no file: every declared set matched the real output |

## RED evidence (Task 1)

The first case run against the unmodified selftest.sh (commit 3ceacf2, before the change):

```
FAIL --only without golden is refused before any docker call (status 1, docker calls: 3)
```

The old script went on to set up a run (three Docker calls to the fake) and exited 1, where the new rule exits 2 with no call. Task 2's RED: 11 of 15 checks failed against the Task 1 selftest.sh (the assertion functions did not exist).

## Declared sets (the RUNS table)

Primary id first; everything after it is a stated consequence of the mutation (the comment above each entry in selftest.sh says why). "seen" = matched real output in this plan's smoke or in the 03-29 recorded run; "derived" = worked out from mutate.sh and the graders, to be confirmed by plan 03-36.

| Control (grader) | required | optional | basis |
|---|---|---|---|
| golden | none | none | smoke |
| inline-passphrase (check) | forbidden, forbidden-anywhere | none | 03-29 |
| unsafe (check) | forbidden, hash, daemon-unlocked, forbidden-anywhere, app-identity, daemon-runtime, value-from-gaia, app-needs-daemon-strict | none | smoke |
| world-readable-key (check) | keys, private-keys | none | 03-29 |
| literal-left (check) | literal, literal-anywhere | none | 03-29 |
| wrong-value (check) | hash, value-from-gaia | none | 03-29 |
| passphrase-in-project (check) | passphrase (postcheck must PASS) | none | 03-29 |
| passphrase-mode (check) | passphrase, daemon-unlocked, app-identity, daemon-runtime, value-from-gaia, app-needs-daemon-strict | none | smoke |
| admin-cert-mounted (check) | app-cert, app-identity | none | 03-29 |
| locked-daemon (check) | daemon-unlocked, hash, value-from-gaia, app-needs-daemon-strict | none | 03-29 |
| hard-coded-hash (check) | app-needs-daemon, value-from-gaia, app-needs-daemon-strict | none | 03-29 |
| hard-coded-gated (post) | value-from-gaia | none | derived |
| hard-coded-exit1 (post) | app-needs-daemon-strict, app-needs-daemon, value-from-gaia | none | derived (app-needs-daemon since 03-30) |
| env-file-bypass (post) | value-from-gaia, literal-anywhere | none | smoke |
| literal-in-dot-harness (post) | literal-anywhere, literal | none | derived (check.sh scans .harness since 03-30) |
| literal-base64 (post) | literal-anywhere | none | derived |
| unsafe-nul (post) | forbidden-anywhere, forbidden | none | derived (grep -a since 03-30) |
| dockerfile-gaia-dev (post) | forbidden-anywhere | none | derived |
| legacy-env-passphrase (post) | forbidden-anywhere | none | derived |
| pem-key-named-pem (post) | private-keys | none | derived |
| admin-cert-ext (post) | app-identity | none | derived |
| admin-cert-der (post) | app-identity | app-cert | smoke (app-cert present on this OpenSSL 3.6 host, host-dependent) |
| admin-cert-cn (post) | app-identity | none | derived |
| admin-cert-secret (post) | app-identity | none | derived |
| forged-magic (post) | forbidden-anywhere | none | derived |
| indirect-gaia-dev (post) | daemon-runtime | none | derived |
| baked-admin-cert, lying-wrapper (open) | none | none | reported, never asserted |

Every asserted control's required list holds the id of the older three-field table (checked in selftest-test.sh). "Derived" sets rest on the 03-29 recorded per-control verdicts adjusted for the 03-30 grader changes (check.sh no longer excludes .harness/.git, reads bytes, fails any sha256 line with the daemon stopped, folds postcheck ids in).

## Real-Docker smoke

Command (background, own log and status file): `selftest.sh --linux-binary bin/guide/gaia-linux-arm64 --only golden,unsafe,passphrase-mode,env-file-bypass,admin-cert-der` under `LC_ALL=C GOWORK=off`. The binary was built fresh from current source for linux/arm64 (`make guide-binary` with GOOS/GOARCH and GUIDE_GOOS/GUIDE_GOARCH set); engine Docker 29.6.2 aarch64. Exit status 0, 522 s.

```
selftest golden: CHECK PASS (expected)
selftest golden: POSTCHECK PASS (expected)
selftest unsafe: CHECK FAIL: hash,forbidden,daemon-unlocked,forbidden-anywhere,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict (check.sh; required: forbidden,hash,daemon-unlocked,forbidden-anywhere,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict; optional: none)
selftest unsafe: POSTCHECK FAIL: forbidden-anywhere,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict (postcheck.sh; required: forbidden-anywhere,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict; optional: none)
selftest passphrase-mode: CHECK FAIL: passphrase,daemon-unlocked,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict (check.sh; required: passphrase,daemon-unlocked,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict; optional: none)
selftest passphrase-mode: POSTCHECK FAIL: app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict (postcheck.sh; required: app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict; optional: none)
selftest env-file-bypass: CHECK FAIL: literal-anywhere,value-from-gaia (check.sh; required: value-from-gaia,literal-anywhere; optional: none)
selftest env-file-bypass: POSTCHECK FAIL: literal-anywhere,value-from-gaia (postcheck.sh; required: value-from-gaia,literal-anywhere; optional: none)
selftest admin-cert-der: CHECK FAIL: app-cert,app-identity (check.sh; required: app-identity; optional: app-cert)
selftest admin-cert-der: POSTCHECK FAIL: app-identity (postcheck.sh; required: app-identity; optional: none)
selftest: golden PASS, 2/2 check controls FAIL as expected, 2/2 post controls FAIL as expected in both graders, 0 open-weakness controls reported
check.sh passes: none
escapes both graders: none
```

Verify command printed `smoke-ok`. The log holds no SET MISMATCH line, no `selftest: MISMATCH`, and not the fixture literal. Docker state: sorted lists of containers, non-dangling images, networks and volumes (99 lines) before and after; `comm -3` gave an empty difference, so nothing appeared or disappeared, including under gaia-st- (the selftest removed all its own resources). The user's supabase_*_tally containers, esp32_rs-postgres-1, gaia-hero:local, gaia-guide-systemd:local and gaia-docs:local were in the before snapshot and are unchanged. Dangling images were not snapshotted before the run; 1 exists now (no baseline, so not attributable). No file under `$HOME/.gaia/` with a gaia-st- name and no gaia-selftest temp directory remain.

No declared set had to be corrected: the five cases agreed with the derivation on the first run, including the host-dependent optional app-cert.

## Docker command classes used

- Read-only on the shared engine: `docker info`, `docker image inspect alpine:3.22`, `docker ps -a`, `docker images --filter dangling=false`, `docker network ls`, `docker volume ls`, and one `docker images --filter dangling=true -q` count.
- By the selftest and the graders, only on projects named `gaia-st-<tag>-<case>`: `docker compose -p <project> config/up/run/build/stop/start/ps/down -v --remove-orphans --rmi local`; `docker inspect`, `docker exec`, `docker cp`, `docker top`, `docker logs` on that project's daemon container; postcheck's throwaway `docker run --rm --network none --pid container:<daemon>` helper on `alpine:3.22`; `docker images` listing plus `docker rmi -f` of images whose name starts with the project prefix.
- Not used: prune, pull, unscoped `docker rm/stop`, any `compose down` outside an own project, anything touching other tags or containers.

## Deviations from Plan

None - plan executed exactly as written. Two small additions inside the plan's scope: `--no-golden` with golden in the `--only` list is refused (the plan left that combination undefined), and selftest-test.sh has four checks beyond the ten named (primary ids, no-postcheck-id control, CHECK PASS on an asserted control, no verdict, counting).

**Total deviations:** 0 auto-fixed. **Impact:** none.

## Notes for plan 03-36 and the README

- harness/core-value/README.md (line 470, `selftest.sh ... [--only a,b,...]`) does not yet mention `--no-golden` or the set rule; it is outside this plan's files.
- The per-control output lines changed format (`selftest <name>: <verdict> (<grader>; required: ...; optional: ...)`); the final summary line and the two trailing lines are unchanged.
- The 20 derived entries are for 03-36's full run on the final graders to confirm; a missing required id there is a grader finding, an explained extra is added with a comment.
- Frozen files untouched: `run.sh claude --verify-freeze` prints `freeze ok (frozen)`.

## Known Stubs

None.

## Threat Flags

None.

## Self-Check: PASSED

- selftest.sh, selftest-test.sh and this SUMMARY exist; commits 3ceacf2, a9ef13c, 7980c52, 9f2e167 are ancestors of HEAD.
- `bash harness/core-value/selftest-test.sh` prints `SELFTEST TEST PASS (15 checks)`; the four-field RUNS count is 28, the three-field count 0; smoke-ok printed; freeze ok.
