---
quick: 2026-12-19-review-small-fixes
status: complete
plan_head_before: ab9e9d6be9db02243e687797ec6e00a51a29db8d
plan_head_after: 0ff951c1c9ec154268ee2346d50fc58728f06faa
commits: 4
---

# Quick task: the "small fix" (RH-02, RH-03, RO-03, RO-04, item 5)

Source: `.planning/phases/03-hero-deployment-core-value-proof/03-REVIEW-GAPS-2.md`. User request of
2026-12-19: "do the small fix first, then do the RO-02 fix and then compose guide run". This task is
the first step only. RO-02, RH-01 and the compose guide run were not touched.

## Commits

| Item | Commit | What |
| --- | --- | --- |
| RH-02 (+ RH-06) | cf243d2 | helper-image preflight in run.sh and selftest.sh; README |
| RH-03 | 3cbd995 | verified agent-stack sweep |
| RO-03 | fd2d4f5 | first-run passphrase assert is no longer censored |
| RO-04 | 0ff951c | wording of the stop-early claims |
| item 5 | none | no change (see below) |

## RH-02 (cf243d2)

- `harness/core-value/run.sh`: new `helper_image_ref <postcheck.sh>` reads the `PROC_IMAGE="alpine@sha256:<64 hex>"`
  line of postcheck.sh (exactly one line of that shape, else it returns 1). The preflight, placed after the credential
  checks and before the `gaia-docs` container check (so it runs before the docs build and any agent), runs
  `docker image inspect <ref>` and refuses with exit 2, naming the reference and `docker pull <ref>`, saying the
  runner never pulls. An unreadable `PROC_IMAGE` also refuses (exit 2).
- `harness/core-value/selftest.sh`: the same function plus `preflight_helper_image`, called right after `parse_args`
  (argument refusals still come first, with no docker call).
- No literal is duplicated: both scripts derive the reference from postcheck.sh (read only; the file is frozen and
  `--verify-freeze` still prints `freeze ok (frozen)`).
- runner-test: stub postchecks get the real file's `PROC_IMAGE` line appended once (`stub_with_image`, in
  `new_world`), because the preflight reads the world's own postcheck.sh. The fake docker gained switch files in the
  log directory (`image-absent`, `ps-fails`, `ps-fails-once`, `stack-stuck`). 15 new checks, 11 of them red on the old run.sh.
- selftest-test: 4 new checks (refusal with status 2 naming the pull command and making exactly one docker call, no
  pull call, derived reference equals the literal in postcheck.sh, missing/tag-only/unreadable gives no reference,
  present image passes after one inspect).
- README: "What you need" lists the helper image; RH-06's three one-line inaccuracies corrected (teardown selects
  images by repository-name prefix, not by label; the compare list is start plus three places, not five; the
  `meta.json` field list gains `grader_snapshots_after`).

RED (before the implementation, runner-test run on the unchanged run.sh; full log in the scratchpad
`rt-red-rh02.log`):

```
FAIL RH-02: run.sh reads the same reference out of postcheck.sh
FAIL RH-02: an absent helper image refuses the run with status 2
FAIL RH-02: the refusal names the image reference
FAIL RH-02: the refusal gives the exact docker pull command
FAIL RH-02: the refusal says the runner does not pull
FAIL RH-02: the refused run never started the agent
FAIL RH-02: the refused run never started the docs container
FAIL RH-02: the runner asked the engine with docker image inspect
FAIL RH-02: a refused run publishes no verdict line
FAIL RH-02: with the image present the same world runs to HARNESS PASS
FAIL RH-02: a postcheck.sh with no readable helper image reference refuses the run
```

selftest-test against the old selftest.sh: 3 of 20 failed (absent image refused, reference equals postcheck.sh's,
present image passes after one inspect).

## RH-03 (3cbd995)

- `teardown_agent_stack` now lists the project's containers a second time after its best-effort removals and returns
  1 when one is still listed or the listing fails (0 only on a successful, empty listing).
- In `main`, a failing sweep logs `HARNESS FAIL <agent>: the agent's Docker stack could not be removed (project
  <name>); no evidence was staged. List what is left with: docker ps -a --filter label=...` and exits 1 before the
  staging directory exists. `AGENT_STACK_TOUCHED` stays 1, so `cleanup()` sweeps again and prints a warning
  ("may still hold containers") if that fails too. Only a verified sweep clears the flag.
- The existing GH-03 assertion "exactly one sweep call" now expects two listings (the sweep and its read-back), both
  before staging. That is the only existing assertion changed.
- README: the order-of-events paragraph states the read-back and the failure.

RED (unchanged run.sh with the new tests; `rt-red-rh03.log`): 7 of 446 failed:

```
FAIL RH-03: a container that survives the sweep fails the run
FAIL RH-03: the verdict says the stack could not be removed and names the project
FAIL RH-03: nothing was staged or published while the stack may be up
FAIL RH-03: the cleanup at exit sweeps the stack again (not marked swept)
FAIL RH-03: the cleanup says the project may still hold containers
FAIL RH-03: a failing container listing fails the run, never HARNESS PASS
FAIL RH-03: a failing listing stages no evidence
```

A control (one transient failed listing followed by a clean read-back is still HARNESS PASS) passes before and after.

## RO-03 (fd2d4f5)

- `deploy/ansible/roles/gaia/tasks/passphrase.yml`: a `set_fact` with `no_log: true` is the only task that reads the
  value; it stores one boolean (`gaia_passphrase_supplied`). The first-run assert tests that boolean and has no
  `no_log`.
- Role tests P0a (no database, passphrase unset), P0b (empty passphrase), P0c (a supplied passphrase under `-vvv`
  never appears in the output, file still written). P0a/P0b require the message "gaia_passphrase is required on the
  first run", no passphrase in the output, no file and no restart queued.
- Note for the reader: on the host's ansible-core 2.19.2 the message text already shows in the `[ERROR]: Task failed:
  Action failed: ...` line; what is censored is the `fatal:` result (`censored: 'the output has been hidden ...'`),
  so asserting only the message phrase passes today. The test therefore also fails when the output contains
  "the output has been hidden". Older versions and result-based callbacks show only the censored result.

RED (`role-red-ro03.log`):

```
FAIL P0a: the failed task result is censored by no_log (ansible-core 2.19 still prints the message in its [ERROR] line; ...)
FAIL P0b: the failed task result is censored by no_log (...)
```

## RO-04 (0ff951c)

Reworded to what is true: the passphrase check is imported by service.yml, after install, configuration and
certificates, so the play stops at the passphrase step and those steps have already run. Task order is unchanged.

- `passphrase.yml`: header comment and the assert's `fail_msg` (no more "Nothing was changed").
- `deploy/ansible/README.md`: step 6 and the troubleshooting entry.
- `apps/docs/content/deployment/ansible.md`: step 6 prose ("before anything is changed" removed).
- `apps/docs/test/ansible-rerun.test.mjs`: the step-6 prose test keeps `stops the play` and now also requires the
  new wording and forbids the old one; a new test checks the README and the role files for the false claims.
- `run-role-tests.sh` P6/P8 fail when the message says nothing was changed.

RED (old texts, new tests): role tests `FAIL P6` and `FAIL P8` ("the message says nothing was changed"); docs
`ansible-rerun.test.mjs` 2 failing tests (10 pass, 2 fail).

## Item 5: `# Requires: python3` in apps/docs/content/deployment/ansible.md:26 - not changed

`apps/docs/scripts/run-guide.mjs` (`missingPrerequisites`) checks each `# Requires:` item with `command -v <name>` for
a bare name (parseRequires: no dot, no slash) and with `test -e` for anything else (one path, no glob). `python3-venv`
is a package, not a command, so writing it would make the runner look for a command of that name and fail every run.
The runner has no expression for "package installed". The line stays, and `ansible-rerun.test.mjs` already holds that
decision (`/^# Requires: python3$/m`, with the same reason in its message). If the guide must name the package, it
belongs in the prose, where the prerequisites paragraph is.

## Gates (all in the worktree, 2026-12-19)

| Gate | Result |
| --- | --- |
| `bash harness/core-value/runner-test.sh` (foreground) | RUNNER TEST PASS (446 checks) (423 on the wave base: +15 for RH-02, +8 for RH-03, controls included) |
| `harness/core-value/run.sh claude --verify-freeze` | `freeze ok (frozen)` |
| `harness/core-value/postcheck-test.sh` | POSTCHECK TEST PASS (233 checks) |
| `harness/core-value/selftest-test.sh` | SELFTEST TEST PASS (20 checks) |
| `deploy/ansible/tests/run-role-tests.sh` | all ok, `role-tests-ok` (35 cases incl. P0a-P0c) |
| `cd apps/docs && npm test` | 317 tests, 317 pass |
| `GOWORK=off make docs-check-drift` | exit 0 |

## Deviations / notes

- [Rule 3] The preflight reads the world's postcheck.sh, so runner-test's stub postchecks needed the real PROC_IMAGE
  line (appended after their last command by `stub_with_image`). No stub changed behaviour.
- One runner-test run (the RH-02 RED run) was started without a foreground timeout and was moved to the background by
  the tool; it still completed, and only the RH-02 lines failed. Every gate run listed above was in the foreground.
- No Docker commands were run. `docker` was only ever the fake in runner-test/selftest-test.
- Not done on purpose: RO-02, RH-01, any frozen file, STATE.md, ROADMAP.md, CLAUDE.md, README.md (root),
  deploy/docker/compose.yaml and the docker-compose and systemd guides.
