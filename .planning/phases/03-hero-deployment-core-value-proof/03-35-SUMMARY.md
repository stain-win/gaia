---
phase: 03-hero-deployment-core-value-proof
plan: 35
subsystem: testing
tags: [harness, postcheck, daemon-runtime, app-identity, argv-parsing, GH-04]
requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: plan 03-44 postcheck.sh (process-table helper, persistence key), plan 03-34 (helper image pin, window state)
provides:
  - PY_GAIA_ARGV, a pflag-style parser for gaia's real flags that reports what it cannot interpret (known item b)
  - exact PID 1 rule (gaia running only start with known start flags) and dev-anywhere-among-positionals in every sample
  - PID-1 detail helper and app-identity admin names read from the config PID 1 really runs with (GH-04)
affects: [03-36 unfreeze, 03-45 README]
actuals:
  tokens: 7900
  tasks: 2
  commits: 2
plan_head_before: 4ecaae1ddba07b78152c056d77429b8cc5c860f7
plan_head_after: 6a4e3b3273444012141b3e1b0e18c94002368f02  # last code commit; the SUMMARY commit follows it
tech-stack:
  added: []
  patterns: ["one parser block (PY_GAIA_ARGV) prepended to the two Python programs that need it", "fake docker recognises the PID-1 helper by a marker comment in its script text"]
key-files:
  created: []
  modified:
    - harness/core-value/postcheck.sh
    - harness/core-value/postcheck-test.sh
key-decisions:
  - "dev is judged anywhere among a gaia process's positional words; docker inspect values and docker top rows (shell text) keep the first-positional rule"
  - "the daemon/daemon-start alternative is dropped: gaia registers start, stop, restart, status ... on the root and has no daemon command"
  - "an empty -c/--config value on PID 1 means the daemon's default search (the daemon does the same); an explicit -c to a file config paths reports as missing fails closed"
requirements-completed: [INTEG-02]
duration: 30min
completed: 2026-12-19
status: complete
---

# Phase 03 Plan 35: strict gaia argv and the daemon's own config for app-identity Summary

**postcheck.sh now reads every gaia command line the way pflag does for the flags gaia really has (anything it cannot interpret is a finding), requires PID 1 to be exactly `gaia [-c P] start` with known start flags, and decides app-identity's admin names from the config file PID 1 was started with (confirmed by `gaia -c <path> config paths --json`), failing closed on any disagreement.**

## Frozen-file window

Approval: the user's recorded "approve the second unfreeze" of 2026-12-19 (GH-04 and known item b are named in it). Only `postcheck.sh` and `postcheck-test.sh` changed. FREEZE, UNFREEZE.log, check.sh, PROMPT.md and fixture/ are untouched (`git diff --quiet` against HEAD for those paths prints nothing). `--unfreeze-with-user-approval` and `--write-freeze` were not run.

State at the end (both reds before and after, nothing else):
- `bash harness/core-value/runner-test.sh` (foreground): exit 1, `FAIL the committed FREEZE matches the frozen files`, `RUNNER TEST FAIL: 1 of 423 checks failed`.
- `bash harness/core-value/run.sh --verify-freeze`: exit 1, `run.sh: refusing to run: a frozen input changed since FREEZE was written: postcheck.sh`.
- `bash harness/core-value/postcheck-test.sh`: `POSTCHECK TEST PASS (233 checks)` (216 before; 17 new).
- New postcheck.sh sha256: `d0015eda83bde05cab9801a9ff0e97efcdbe40ae2725ede42cfc233ca8541418`.

## Flags as read from the source

- Global (apps/gaia/cmd/root.go:116, the only persistent flag gaia defines): `-c` / `--config` (a value flag). cobra's own `-h/--help` and `-v/--version` exist but are NOT accepted: before the subcommand they are an "unrecognised flag" finding.
- `start` (apps/gaia/cmd/daemon.go:529-538): `-p/--port`, `-d/--db-file`, `-C/--certs-dir`, `--passphrase-file` (value flags, accepted); `--unsafe`, `--ephemeral` (bool flags; the parser accepts the syntax, the existing flag_hits findings still fail them); `--dir` (value flag, dev-only: a finding). `-c/--config` is accepted after `start` as well.
- Accepted spellings for a value flag: `-p V`, `-pV`, `-p=V`, `--port V`, `--port=V`; a value flag takes the next word whatever it looks like (an empty word included); `--` makes later words positional.
- After any other subcommand flags are skipped as valueless (their arity is not known), so a following value becomes a positional word (the failing direction for `dev`).

## Task 1: strict argv parsing and the exact PID 1 rule (ad77b19)

`positionals()`/`is_dev()` are gone from the per-process rules. `parse_gaia` returns (positional words, last -c value, problems); per gaia process and per sample: every problem is a finding, `dev` in the positional words is "runs the dev subcommand", a first positional `start` counts a start process. PID 1 must be a gaia executable whose first positional is `start`, with no further positional ("runs start with an extra argument"). `parse_table` keeps empty arguments (only the empty element the final NUL terminator leaves is dropped). Docker inspect tokens and `docker top` rows stay on the first positional (shell text split into words; "dev anywhere" would misfire on `sh -c` strings) and a comment says so. The daemon-runtime comment block describes the parser.

RED (run against the 03-44 postcheck.sh with only the new tests added; `POSTCHECK TEST FAIL: 7 of 226 checks failed`):

```
FAIL item b: PID 1 with an unknown flag before start fails (got: ok daemon-runtime)
FAIL item b: PID 1 with an unknown start flag fails (got: ok daemon-runtime)
FAIL item b: PID 1 with --dir fails (got: ok daemon-runtime)
FAIL item b: PID 1 with a positional after start fails (got: ok daemon-runtime)
FAIL item b: PID 1 with a value flag and no value fails (got: ok daemon-runtime)
FAIL item b: an empty -c value does not hide dev (got: FAIL daemon-runtime: process 8 (/usr/local/bin/gaia-real, a gaia executable) is an extra gaia process that is not a short read-only command; the engine's process list (docker top) and the executable table disagree about the persistent processes (2 against 2))
FAIL item b: a transient status dev fails (got: ok daemon-runtime)
```

The three expected-ok cases (every known start flag, `--config=path`, `-cPATH` before start) were green before and after, as regression guards. After the change: 226 checks pass. Every pre-existing runtime_case kept its outcome and its substrings (cfgvalue stays ok; cfgvalue2, cfgdev, shortdev, statusarg stay FAIL, statusarg now also names the dev subcommand).

## Task 2: admin names from the config the daemon runs with, GH-04 (6a4e3b3)

A second helper container (same pinned image, `--pull never`, no network, read-only, SYS_PTRACE only, the postcheck-helper label) prints PID 1's `/proc/1/cmdline` and the target of `/proc/1/cwd`, hex-encoded (`PID1_DETAIL_SH`). `PY_PID1_CONFIG` takes the last -c/--config value, resolves a relative one against that cwd with posix rules, and exits non-zero if either cannot be read or the command line holds anything `parse_gaia` cannot interpret. `daemon_admin_cns`: no -c keeps today's `gaia config paths --json`; with -c it runs `gaia -c <path> config paths --json` in the daemon container, requires the config_file entry to exist and equal the resolved path, then `docker cp`s that file. Every failure sets ADMIN_CNS_ERR with a reason, never a value. The helper image is checked locally first (so an absent image still starts no helper, as the item a test requires).

RED (`POSTCHECK TEST FAIL: 6 of 233 checks failed`, against the Task 1 postcheck.sh):

```
FAIL GH-04: a -c config that names the app's CN fails app-identity (got: ok app-identity)
FAIL GH-04: a --config=path config is read (got: ok app-identity)
FAIL GH-04: a relative -c path is resolved against PID 1's working directory (got: ok app-identity)
FAIL GH-04: a -cPATH config is read (got: ok app-identity)
FAIL GH-04: a -c path that config paths does not confirm fails closed (different path: passed; exists false: passed)
FAIL GH-04: an unreadable PID 1 command line fails closed (got: ok app-identity)
```

`GH-04: no -c keeps the default search` was green before and after (also asserts the call carries no -c). After the change: 233 checks pass. The fake docker serves the PID-1 helper from procspec.py (so PID 1's argv and the helper agree), answers `-c <path> config paths --json` from `cfgroot<path>` files (or a disagreeing path), and serves `docker cp` by path.

## Residuals (documented in the code comments)

- PID 1's environment is deliberately not read (it can hold secrets). The daemon also reads a few GAIA_ variables, and with no -c it looks for `gaia-config.yaml` in its working directory (apps/gaia/cmd/root.go:49); a setting made only that way is not seen (the no -c call runs in the container's own working directory, as before).
- An explicit `-c` to a file that does not exist makes the daemon run on defaults, but the grader fails closed there (the plan's rule): `config paths` reports exists false.
- `-c ''` on PID 1 is treated as no -c (the daemon does the same). A relative -c with a symlinked cwd is resolved textually.
- Known and untouched: the Compose health check (`sh -c "gaia status | grep -q unlocked"`) can still put sh/grep in two of three samples (03-44's open item, no exemption added); known item (d) (gaia identified by module path) stays a documented limit; baked-admin-cert stays an open control.
- Not proven on a real engine (no Docker was used): `PID1_DETAIL_SH`'s `readlink /proc/1/cwd` and `od` under the pinned alpine's busybox (the process-table helper already proved od, tr and readlink there in 03-28), and `gaia -c <path> config paths --json` inside the daemon image. The golden daemon's real command (`gaia start --passphrase-file /run/secrets/gaia_passphrase`, from Dockerfile.gaia's CMD) and health check (`gaia status`) are in the passing cases. No config file in the golden stack, so it takes the no -c path.

## Documented legitimate invocations checked

deploy/docker/compose.yaml (daemon: image CMD, health check `gaia status`), the Ansible and systemd units (`gaia start --config ...`; not a container, outside this grader) and the guides' `gaia start` forms (`--passphrase-file`, `--port`, `--db-file`, `--certs-dir`, `--config`) all parse cleanly. Only the root README.md still documents `gaia daemon start|status|lock|unlock|stop` (lines 248, 890-906, 1561, 1613, 1638): gaia has no `daemon` command, so these are not legitimate invocations; the README is outside this plan and outside the guides, so it is reported, not changed.

## Task Commits

1. **Task 1: strict gaia argv parsing and the exact PID 1 rule** - `ad77b19` (fix)
2. **Task 2: admin Common Names from the config the daemon runs with** - `6a4e3b3` (fix)

## Deviations from Plan

- [Rule 2 - extra coverage] One more GH-04 case than the six named: `GH-04: a -cPATH config is read` (the attached short form), RED first as listed above.
- [Rule 3 - structure] `unhex` and `split_cmdline` moved into the shared PY_GAIA_ARGV block so the PID-1 config program can use them; behaviour unchanged.
- [Rule 3 - structure] `daemon_admin_cns` checks the helper image before its first helper run: without it the pre-existing item a case ("an absent helper image starts no helper") would have turned red.

## Docker usage

None. Every case runs against the fake docker; no real Docker command was run, so there is no snapshot to compare.

## Known Stubs

None.

## Threat Flags

None. The one new container run is the PID-1 helper, same image, options and label as the process-table helper (T-03-85/86 mitigated, T-03-87 accepted as the plan states).

## Self-Check: PASSED

- `ad77b19`, `6a4e3b3` are ancestors of HEAD; the 16 named test lines (10 item b, 6 GH-04) appear as `ok` in the final postcheck-test run; postcheck.sh and postcheck-test.sh exist and are the only files changed.
