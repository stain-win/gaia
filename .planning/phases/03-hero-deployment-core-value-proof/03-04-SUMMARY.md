---
phase: 03-hero-deployment-core-value-proof
plan: 04
subsystem: testing
tags: [harness, claude-code, codex-cli, isolation, docker, bash, core-value]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: docs container (make docs-up, deploy/docker/docker-compose.docs.yml) served on 127.0.0.1
provides:
  - "Isolated headless Claude Code launcher (harness/core-value/agents/claude.sh)"
  - "Isolated headless Codex CLI launcher (harness/core-value/agents/codex.sh)"
  - "One-off spike script with --dry-run and a fail-closed credential leak scan (harness/core-value/spike.sh)"
  - "Recorded, measured spike results and consequences for the harness (harness/core-value/README.md)"
affects: [03-15 core-value harness run.sh, freeze, evidence handling]

actuals:
  tokens: 12850
  tasks: 3
  commits: 5

tech-stack:
  added: []
  patterns:
    - "Working-directory sandbox with allow-list environment and throwaway HOME (not a container)"
    - "Credential strings assembled in shell memory only after the agent exits; never on disk during a run"
    - "Credential copies are explicit opt-in, removed by trap, refreshed copies discarded"

key-files:
  created:
    - harness/core-value/agents/claude.sh
    - harness/core-value/agents/codex.sh
    - harness/core-value/spike.sh
    - harness/core-value/README.md
  modified: []

key-decisions:
  - "Agent HOME is a throwaway directory inside the sandbox; the Docker endpoint is resolved before HOME changes and passed as DOCKER_HOST; only the Docker CLI plugins directory is symlinked in"
  - "Claude accepts ANTHROPIC_API_KEY or the subscription token CLAUDE_CODE_OAUTH_TOKEN; --bare requires the API key because claude --help says bare-mode auth is API key only"
  - "Codex ChatGPT login is an explicit opt-in (GAIA_HARNESS_CODEX_AUTH=chatgpt) that copies only auth.json at 0600, removed on exit; a refreshed copy is discarded, never written back"
  - "Leak-scan credential strings live only in a shell variable, built after the agent exits and cleared before the next agent starts; an unscannable transcript is deleted and fails the run"
  - "Run one agent per invocation with only its own credential exported, because ancestor processes keep their initial environment"

patterns-established:
  - "Fail closed: refuse to run, or delete the transcript, when the credential scan cannot be built"
  - "Dry run prints the HOME, config dir, Docker endpoint and auth source each agent will get, never values"

requirements-completed: [INTEG-02]

coverage:
  - id: D1
    description: "Both agent wrappers launch headless in a throwaway sandbox with a throwaway HOME and config dir, and the dry run shows no path under the user's real .claude or .codex"
    requirement: INTEG-02
    verification:
      - kind: other
        ref: "bash harness/core-value/spike.sh --dry-run (plan Task 1 automated check prints spike-dry-run-ok)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Each agent authenticates under isolation with subscription sign-in, reads the local docs, and reaches Docker and Compose (measured by a human-run spike, results pasted by the user)"
    requirement: INTEG-02
    verification: []
    human_judgment: true
    rationale: "The spike spends model tokens and the user's sign-in, so it is run by hand (D-13); the result is the user's pasted table, not an automated test"
  - id: D3
    description: "README records purpose, spike results, unknowns and consequences for Plan 15"
    requirement: INTEG-02
    verification:
      - kind: other
        ref: "grep README for '## Spike results' and '## Consequences for the harness', no key-shaped strings under harness/core-value (plan Task 3 automated check prints readme-ok)"
        status: pass
    human_judgment: false

duration: ~2h wall-clock including human checkpoint waits (approximate; start time was not recorded)
completed: 2026-12-18
status: complete
plan_head_before: 7766db9ebd723d64f262e044650dcf4d7bbf9ec7
plan_head_after: f08ef672a432938b4afded109ad0b01ac97df769
---

# Phase 3 Plan 04: Core-value harness agent launchers and spike Summary

**Isolated headless launchers for Claude Code and Codex CLI (throwaway HOME and config dir, scrubbed environment, explicit Docker endpoint), plus a spike with a fail-closed credential leak scan, measured with subscription sign-in for both agents.**

## Performance

- **Duration:** about 2 h wall-clock, including waits at the human checkpoint (approximate; the start time was not recorded)
- **Completed:** 2026-12-18
- **Tasks:** 3 (Task 2 was the human-run spike)
- **Files:** 4 created, 0 modified (only this plan's files)
- **Commits on this plan's branch:** 5, measured from `plan_head_before` (SUMMARY commit excluded)

## Accomplishments

- `agents/claude.sh` and `agents/codex.sh` run each agent headless in a throwaway sandbox. The sandbox may not overlap the repository, `~/.claude`, `~/.codex` or the home directory. Each agent gets a throwaway `HOME` and config directory, and an allow-list environment.
- `spike.sh` probes the three RESEARCH assumptions (A1 isolation and authentication, A2 Docker access under full access, A3 docs reachability) with a read-only prompt. `--dry-run` prints the exact commands and the HOME, config dir, Docker endpoint and auth source each agent will get, without values.
- The user ran the spike (two invocations, one agent each, subscription sign-in). Both agents authenticated under isolation, read the local `llms.txt`, and reached Docker and Compose. Both reported `PROBE_C=NONE` and a HOME under the sandbox. No transcript was removed by the leak scan.
- `README.md` records what the wrappers are and are not, the authentication paths, the measured results, what was not measured, and what Plan 15 must do.

## Task Commits

1. **Task 1: Isolated agent wrappers and the spike script with a dry-run mode** - `f7fe731` (feat)
   - Follow-ups to the same files, each requested by the coordinator after review: `1a63e60` (fix, throwaway HOME), `0e5a4b3` (feat, subscription sign-in), `c32b5eb` (fix, leak-scan patterns)
2. **Task 2: The user runs the spike** - no commit (human action; results pasted by the user)
3. **Task 3: Record the spike results and settle the wrapper flags** - `f08ef67` (docs)

**Plan metadata:** the commit that adds this SUMMARY (docs: complete plan).

## Files Created/Modified

- `harness/core-value/agents/claude.sh` - isolated headless Claude Code launcher
- `harness/core-value/agents/codex.sh` - isolated headless Codex CLI launcher
- `harness/core-value/spike.sh` - one-off probe with `--dry-run`, docs container start/stop, and credential leak scan
- `harness/core-value/README.md` - purpose, authentication, measured results, unknowns, consequences for Plan 15

## Decisions Made

- The wrappers are a working-directory sandbox, not a container. The agent can still read any user-readable file by absolute path, and Docker socket access is host-level reach. The README and wrapper headers say so and make no credential-isolation claim beyond what holds.
- Claude's subscription token is `CLAUDE_CODE_OAUTH_TOKEN`. The name was confirmed by searching the installed binary (it is not in `claude --help`) and then by the user's successful run.
- Codex refresh handling is discard, never write back. It cannot damage the real file, but it may invalidate the original login if refresh-token rotation does that. This is unverified (see Issues).
- No wrapper default needed changing in Task 3: the non-bare Claude subscription path and the Codex ChatGPT opt-in are what worked, and `--bare` stays opt-in and API-key-only.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `codex exec` needs `--skip-git-repo-check`**
- **Found during:** Task 1
- **Issue:** the sandbox is deliberately not a git repository and `codex exec` refuses to run outside one without this flag.
- **Fix:** added the flag to the Codex command (confirmed in `codex exec --help`).
- **Files modified:** `harness/core-value/agents/codex.sh`
- **Committed in:** `f7fe731`

**2. [Rule 2 - Missing critical] Environment allow-list and transcript key scan**
- **Found during:** Task 1 (threat model T-03-08, T-03-09)
- **Issue:** inheriting the caller's whole environment would hand cloud credentials and tokens to an agent running with bypass or full access.
- **Fix:** both wrappers drop every exported variable not on an allow-list; the spike scans transcripts for key-shaped strings and deletes the transcript on a hit.
- **Files modified:** `agents/claude.sh`, `agents/codex.sh`, `spike.sh`
- **Committed in:** `f7fe731`

**3. [Rule 1 - Bug] BSD grep repetition limit in the spike**
- **Found during:** an end-to-end run of the spike against stub binaries, after `0e5a4b3`
- **Issue:** `grep -E 'PROBE_C=[^"]{0,400}'` fails on macOS grep ("maximum repetition exceeds 255"), so the probe (c) answer was never printed.
- **Fix:** limit lowered to 250.
- **Files modified:** `spike.sh`
- **Committed in:** `0e5a4b3`

### Coordinator-requested changes after Task 1 (security review and user decisions)

These were added to Task 1's files before the user ran the spike. They are changes to the plan's design, made at the coordinator's instruction.

**4. `1a63e60` - throwaway HOME and explicit Docker endpoint (medium finding: sandbox escape and credential exposure)**
- **Issue:** the allow-list passed the caller's real `HOME`, so a bypass-permissions agent defaulted to `~/.ssh`, `~/.aws`, Docker credentials and other tools' configuration.
- **Fix:** `HOME=<sandbox>/.harness/home` (0700); the Docker endpoint is resolved from the current context before HOME changes and passed as `DOCKER_HOST`; `DOCKER_CONFIG` and `DOCKER_CONTEXT` are dropped; no registry credentials are copied; comments rewritten to say what is and is not isolated. The spike probe also gained a `docker compose version` step and a `HOME=` report.
- **My addition:** the Docker CLI plugins directory is symlinked into the throwaway HOME. On this machine `docker compose` lives only in `~/.docker/cli-plugins`, so without it `docker compose` would have disappeared for the agent.

**5. `0e5a4b3` - subscription sign-in for both agents (plan assumed API keys)**
- **Issue:** the plan assumed `ANTHROPIC_API_KEY` and a Codex API key. The user has neither (subscription accounts only).
- **Fix:** Claude accepts `ANTHROPIC_API_KEY` or `CLAUDE_CODE_OAUTH_TOKEN` (from `claude setup-token`); `--bare` requires the API key because `claude --help` says bare-mode auth is API key only, and the spike prints a `skipped` row instead of failing. Codex gains the opt-in `GAIA_HARNESS_CODEX_AUTH=chatgpt`, which copies only `auth.json` into the throwaway `CODEX_HOME` at 0600, removed by trap; a refreshed copy is discarded and never written back. The leak scan now covers the subscription token and the Codex token strings, and fails closed if the login file cannot be parsed.

**6. `c32b5eb` - leak-scan patterns no longer on disk during a run (medium finding: credential exposure)**
- **Issue:** the scan's pattern file held every credential in the working area for the whole run, readable by a full-access agent, including the other agent's credential.
- **Fix:** the strings are assembled in shell memory only after an agent exits and cleared before the next agent starts; they reach `grep` through a pipe. A stub test reproduced the problem against `0e5a4b3` and passed against the fix. A post-run parse failure deletes the transcript and fails the run. The spike now warns when one invocation holds both agents' credentials.

---

**Total deviations:** 3 auto-fixed (1 Rule 1, 1 Rule 2, 1 Rule 3) plus 3 coordinator-requested design changes (4 to 6).
**Impact on plan:** the security and authentication changes were necessary for the spike to run safely with the user's actual accounts. The plan's files are unchanged in scope; Task 3 needed no wrapper edits because the defaults already matched what worked.

## Residual risks and limits

- **Ancestor environments.** The agent's ancestors (the wrapper, `spike.sh`, the user's shell) keep their initial environment, and a same-user agent can read it (`ps eww` on macOS, `/proc/<pid>/environ` on Linux). The wrapper's scrubbing cannot reach that. Mitigation: run one agent per invocation with only its own credential; the spike warns otherwise. Not eliminated.
- **User files.** A full-access agent can read any user-readable file by absolute path, including the real `~/.codex/auth.json`.
- **First agent's transcript** stays in the work area, readable by the second agent. It holds no credential after the scan.

## Issues Encountered

- Task 3's verification checks pass, but several things the plan wanted recorded were not reported by the user and are written down as not measured, not inferred: the `codex login status` output after the run, whether the Codex "rewrote its copy" notice appeared, any keychain prompt or hang, the exact model strings used, the `--bare` run, API-key authentication for either agent, and how each agent read the docs URL.
- The effect of the refresh-and-discard decision on the user's real Codex login is unverified.

## Known Stubs

None. Stub scan of `harness/core-value` found no TODO, FIXME or placeholder text.

## Threat Flags

None beyond the plan's threat model. The ancestor-environment exposure above is a residual limit of T-03-08 and T-03-09 and is documented in the README.

## User Setup Required

None - no external service configuration is committed. The harness itself needs the user's sign-in each time it is run by hand (documented in the README).

## Next Phase Readiness

- Plan 15 can build `run.sh`, the frozen prompt, fixture and checker on these wrappers. The README lists what it must carry over: one agent per invocation, the memory-only leak scan, opt-in credentials, explicit model pins, and the Docker host-level warning.
- Open items for Plan 15 (also in the README): model pins to decide, confirm the real Codex login survived, and optionally measure API-key authentication, `--bare`, and a sandboxed Codex mode.

## Self-Check: PASSED

- Files found: `harness/core-value/agents/claude.sh`, `harness/core-value/agents/codex.sh`, `harness/core-value/spike.sh`, `harness/core-value/README.md`.
- Commits found as ancestors of HEAD: `f7fe731`, `1a63e60`, `0e5a4b3`, `c32b5eb`, `f08ef67`.
- Plan Task 1 automated check prints `spike-dry-run-ok`; Task 3 check prints `readme-ok`; no key-shaped strings under `harness/core-value`.

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-18*
