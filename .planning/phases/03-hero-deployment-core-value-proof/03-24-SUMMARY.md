---
phase: 03-hero-deployment-core-value-proof
plan: 24
subsystem: testing
tags: [harness, core-value, bash, leak-scan, evidence, gap-closure]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-15 run.sh, runner-test.sh, agents wrappers; 03-04 spike.sh"
provides:
  - "Locale-proof, three-result leak scans (0 found, 1 clean, 2 scan failed) in run.sh and spike.sh"
  - "Evidence staged under the work directory and published by one rename"
  - "Agent config directories (claude-config, codex-home) in run.sh's work directory, outside the project"
affects: [03-30, core-value-runs]

status: complete
actuals:
  tokens: 70000
  tasks: 3
  commits: 3
plan_head_before: a17a3a7d1870c427f585f310c30b3c76a3079ff0
plan_head_after: 2e2814e837476ce70ab1c641f4e4558ce12a6579

key-files:
  created: []
  modified:
    - harness/core-value/run.sh
    - harness/core-value/spike.sh
    - harness/core-value/agents/claude.sh
    - harness/core-value/agents/codex.sh
    - harness/core-value/agents/lib-paths.sh
    - harness/core-value/runner-test.sh
    - harness/core-value/README.md

key-decisions:
  - "Scans return 0/1/2 and every caller treats only 1 as clean; a missing file stays 1 (nothing to keep, nothing to leak)"
  - "The interrupt test signals run.sh from a watcher the test starts, not from the python3 shim: pkill and pgrep never match their own ancestors on this platform, so a descendant of run.sh cannot signal it"
  - "The sandbox's .harness directory is created only when something lives in it (config dir or throwaway HOME inside the sandbox)"

requirements-completed: [INTEG-02]
completed: 2026-12-19
---

# Phase 3 Plan 24: Evidence-safety gap closure Summary

**Leak scans that no locale or unreadable file can blind, evidence published only after every scan passed, and agent config directories moved out of the Docker build context.**

## Performance

- **Tasks:** 3 of 3, each committed on its own
- **Runner test:** 161 checks on the wave base, 210 after (49 new checks), all passing
- **Freeze:** `harness/core-value/run.sh claude --verify-freeze` prints `freeze ok (frozen)`; no frozen file (check.sh, PROMPT.md, fixture/, FREEZE) changed

## Accomplishments

- **CR-01 (Task 1, `cd08e92`).** Every scan grep in run.sh (`key_leak`, `redact_survivor`) and spike.sh (`key_leak`) runs as `LC_ALL=C grep -a`. Both functions return 0 found, 1 clean, 2 scan failed (an unreadable file or any grep exit of 2 or more). `scrubbed_clean`, the post-agent transcript loop and spike.sh's call site treat only 1 as clean: status 2 removes the transcript and fails the run (`scan_failed`), with the wording extended to "could not be built or failed".
- **WR-27 (Task 2, `03eea1b`).** run.sh builds transcript, stderr, check.txt and meta.json in `$WORK/evidence-staging` (0700), scans them there, then copies them into a hidden `evidence/.partial.XXXXXX` directory and publishes it with one `mv`. `cleanup` removes only that partial directory. Evidence layout and file names are unchanged. README "Evidence" section updated.
- **WR-22 (Task 3, `2e2814e`).** New `work_dir_path` and `check_work_dir_made` in lib-paths.sh. Under run.sh, `CLAUDE_CONFIG_DIR` is `<work>/claude-config` and `CODEX_HOME` is `<work>/codex-home` (so the Codex `auth.json` copy is too); the sandbox gets no `.harness` directory at all. Under spike.sh or manual use nothing changes. A symlink planted at either path is refused. Wrapper headers, dry-run lines and the README wrapper sections updated.

## Tests that failed before the fix (RED), and after

| Task | Failing on the wave base | After |
|------|--------------------------|-------|
| 1 | 7 of 184: key_leak and redact_survivor miss a token after 0xFF under en_US.UTF-8; both return 1 not 2 for a mode-000 file; scrubbed_clean accepts it; spike.sh key_leak fails the same two | 0 failing, 184 checks |
| 2 | 2 of 192: after SIGINT between redaction and the second scan, a `transcript.jsonl` is left under evidence/ and an evidence directory has no meta.json | 0 failing, 192 checks |
| 3 | 13 of 210: both wrappers print the config dir under the sandbox's .harness (config dir, "outside the sandbox", dry-run wording, planted symlink accepted); the stub agent's config dir is inside its project and the project has `.harness` | 0 failing, 210 checks |

The 0xFF miss reproduces with BSD grep on macOS. The unreadable-file checks are skipped with a printed line when the test runs as root.

## Deviations from Plan

**1. [Rule 1 - Test design] Interrupt test signals from a watcher, not from the shim.** The plan has the python3 shim run `pkill -INT -f <run.sh path>`. pkill and pgrep exclude the caller's own ancestors here, so the shim (a descendant of run.sh) matched nothing and the run finished with HARNESS PASS. The shim now writes a request file and waits; a watcher started by runner-test.sh runs `pkill -INT -o -f <world run.sh path>` (oldest match, the main process) and acknowledges. The window under test is unchanged: after the first `python3 -I -c` redaction call once the stub agent is done.

**2. [Rule 2 - Hardening] `work_dir_path` also refuses a path that overlaps the repository or a protected agent configuration directory, or exists as a non-directory, and `check_work_dir_made` re-checks the directory after `mkdir`.** The plan names only the symlink refusal.

**3. Message wording.** run.sh's `auth_description` for the ChatGPT path said the copy sits "in the sandbox"; it now says the run's work directory. No test depends on the old text.

None of these needed a frozen file.

## Known Stubs

None.

## Threat Flags

None. Mitigations T-03-52, T-03-53 and T-03-54 are implemented as planned. The agent can still read the Codex `auth.json` copy and Claude config by absolute path (the wrappers are not containers); moving them only keeps them out of the Docker build context, and the README says so.

## Notes for later plans

- WR-26 (symlinks pre-planted in the work dir) remains out of scope; the staging directory is created by run.sh at 0700.
- `harness/core-value/README.md` still lists the Codex-login-after-run observation and model pins as open items (not touched here).

## Self-Check: PASSED

- Commits `cd08e92`, `03eea1b`, `2e2814e` exist on the branch (`git merge-base --is-ancestor`).
- `bash harness/core-value/runner-test.sh` prints `RUNNER TEST PASS (210 checks)`; `run.sh claude --verify-freeze` prints `freeze ok (frozen)`.
- `git status --porcelain -- harness/core-value/evidence` is empty; no frozen file in `git diff --name-only a17a3a7..HEAD`.
