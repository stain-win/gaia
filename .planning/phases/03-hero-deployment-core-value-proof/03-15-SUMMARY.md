---
phase: 03-hero-deployment-core-value-proof
plan: 15
subsystem: testing
tags: [harness, core-value, bash, docker-compose, freeze, evidence-scrub]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-04 isolated agent wrappers; 03-08 checker, fixture, golden solution; 03-20 docs container and one docs-host value"
provides:
  - "harness/core-value/run.sh: single entry point that runs one agent end to end and writes scrubbed evidence"
  - "PROMPT.md and FREEZE: the frozen task prompt and the sha256 freeze of prompt, fixture and checker"
  - "README Running/Rules/Passing/Evidence sections and the exact run instructions for the two real runs"
  - "03-DEFECTS.md: the D-16 defects log"
affects: [03-verification, core-value-runs]

actuals:
  tokens: 60000
  tasks: 2
  commits: 2
plan_head_before: fbbc51c2db4bd361d52ea87633339d5c7d4e5272
plan_head_after: 9575bad62fc4966a78097c51f37a1d4c5e7ecb01

tech-stack:
  added: []
  patterns:
    - "sourceable bash entry point (main guarded by BASH_SOURCE) so guards can be tested without Docker"
    - "credential literals assembled in shell memory only after the agent exits, passed to grep/python through pipes"

key-files:
  created:
    - harness/core-value/run.sh
    - harness/core-value/PROMPT.md
    - harness/core-value/FREEZE
    - harness/core-value/runner-test.sh
    - .planning/phases/03-hero-deployment-core-value-proof/03-DEFECTS.md
  modified:
    - harness/core-value/README.md
    - harness/core-value/agents/claude.sh
    - harness/core-value/agents/codex.sh

key-decisions:
  - "The agent's throwaway HOME lives beside the project, not inside it (GAIA_HARNESS_AGENT_HOME), because check.sh fails any passphrase file under the project and the docs put the passphrase under ~"
  - "COMPOSE_PROJECT_NAME joins the wrappers' env allow-list so each run's Compose project name overrides the reference stack's name: gaia-hero"
  - "run.sh refuses when the other agent's credential is exported, rather than only warning"
  - "A credential-shaped string or literal credential in a transcript removes the transcript and fails the run (as spike.sh does); fixture value, passphrases and PEM blocks are redacted, then re-scanned"
  - "Model pins default to the user-reported tested pins claude-opus-5-5 and gpt-6.2-sol"

patterns-established:
  - "Freeze guard: FREEZE digests + logged --unfreeze-with-user-approval path"
  - "Cleanup scoped by a per-run unique Compose project label; docs container stopped only if this run started it"

requirements-completed: [INTEG-02]

coverage:
  - id: D1
    description: "run.sh runs one agent end to end (docs, sandbox, skill for Claude only, wrapper, checker, evidence, cleanup)"
    requirement: INTEG-02
    verification:
      - kind: integration
        ref: "stub agent applying golden/apply.sh through run.sh main (scratch e2e): HARNESS PASS claude and HARNESS PASS codex, evidence written, no run-owned container, network or image left"
        status: pass
    human_judgment: false
  - id: D2
    description: "Freeze guard refuses a changed prompt, fixture file or checker; the approved unfreeze path is logged"
    requirement: INTEG-02
    verification:
      - kind: unit
        ref: "harness/core-value/runner-test.sh (54 checks)"
        status: pass
    human_judgment: false
  - id: D3
    description: "Evidence scrub removes the fixture value, passphrases and PEM keys, removes the transcript on a credential hit, and re-scans"
    requirement: INTEG-02
    verification:
      - kind: unit
        ref: "harness/core-value/runner-test.sh; e2e run with STUB_LEAK=1 gave HARNESS FAIL and no transcript"
        status: pass
    human_judgment: false
  - id: D4
    description: "Both real agent runs (Claude Code with the skill, Codex docs only) pass after the last fix"
    requirement: INTEG-02
    verification: []
    human_judgment: true
    rationale: "Needs the user's sign-in and spends tokens; handed to end-of-phase verification by design (D-13)"

duration: 55min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 15: Core-value harness runner Summary

**`run.sh <claude|codex>` runs one agent end to end against a frozen prompt, fixture and checker, writes scrubbed evidence and cleans up only its own Docker resources; the two real runs are handed to the user.**

## Performance

- **Duration:** about 55 min
- **Tasks:** 2
- **Files modified:** 8 (5 created, 3 modified)

## Accomplishments

- `run.sh` with `--binary`, `--keep`, `--write-freeze`, `--verify-freeze` and `--unfreeze-with-user-approval "<reason>"`. A stub agent that applies the golden solution made it print `HARNESS PASS` for both the Claude path (skill installed from the locally served page's own install command) and the Codex path (no `.claude` directory), and `HARNESS FAIL` when the agent did nothing (checker failed) or when the transcript held a credential-shaped string. After every run no `gaia-harness-*` container, network, volume or image and no `gaia-docs` container remained; the shared image `gaia-docs:local` stays.
- `PROMPT.md` names only the task, the one fixed run command and `{{DOCS_URL}}`. `FREEZE` holds six digests (prompt, checker, four fixture files). Changing the prompt, the checker, a fixture file, adding one or deleting one is refused; the approved unfreeze writes `<UTC time>\t<reason>\t<path=sha256 ...>` to `UNFREEZE.log` and rewrites `FREEZE`.
- Evidence under `harness/core-value/evidence/<UTC date>-<agent>[-N]/`: `transcript.jsonl` (+ `transcript.stderr`), `check.txt`, `meta.json` (versions, model, docs commit, gaia version and binary source, FREEZE digests, times, exits, verdict). The scrub redacts the fixture value, its password part, passphrase-file contents (raw and JSON-escaped) and PEM key blocks, then re-scans; credential patterns are built in memory after the agent exits and cleared afterwards, as in `spike.sh`.
- README: Running, Rules, Passing, Evidence, the exact commands for the two real runs, the user-measured `codex login status` line (one run, 2026-12-18: "Logged in using ChatGPT"; not proof for every refresh) and the user-reported model pins `claude-opus-5-5` and `gpt-6.2-sol` (used as the defaults).
- `runner-test.sh`: 54 checks of the guards with fake credentials, no agent and no Docker.

## Task Commits

1. **Task 1: run.sh, the frozen prompt and the freeze guard** - `e3040a9` (feat)
2. **Task 2: harness rules, defects log, and the real runs handed to end-of-phase verification** - `9575bad` (docs)

**Plan metadata:** the summary commit that follows this file.

## Files Created/Modified

- `harness/core-value/run.sh` - the entry point
- `harness/core-value/PROMPT.md`, `harness/core-value/FREEZE` - frozen prompt and digests
- `harness/core-value/runner-test.sh` - tests of the runner's own guards
- `harness/core-value/README.md` - usage, rules, passing criteria, evidence, run instructions
- `harness/core-value/agents/claude.sh`, `agents/codex.sh` - two small env additions (below)
- `.planning/phases/03-hero-deployment-core-value-proof/03-DEFECTS.md` - the defects log

## Decisions Made

See `key-decisions`. The two that change a Plan 04 assumption are the agent HOME location and the `COMPOSE_PROJECT_NAME` allow-list entry; both are documented in the README's wrapper section.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Wrappers: agent HOME outside the project, and COMPOSE_PROJECT_NAME allowed through**
- **Found during:** Task 1 (reading `check.sh` and the wrappers)
- **Issue:** The plan calls the wrappers with `project/` unchanged. That puts the agent's `HOME` at `project/.harness/home`, so a passphrase file kept under `~/.gaia/` (what the docs and the golden solution do) is "inside the project" and `check.sh` fails every such run. The wrappers also drop `COMPOSE_PROJECT_NAME`, so the plan's per-run project name never reached the agent, and a stack copied from the docs (`name: gaia-hero`) could land on a project the user already runs.
- **Fix:** Optional `GAIA_HARNESS_AGENT_HOME` (absolute, same overlap refusals) and `COMPOSE_PROJECT_NAME` on the allow-list, in both wrappers. Defaults are unchanged for `spike.sh`. The project directory's basename is also the project name, as a second guard.
- **Files modified:** `harness/core-value/agents/claude.sh`, `harness/core-value/agents/codex.sh`
- **Verification:** dry runs of both wrappers; the stub end-to-end runs pass `check.sh` with the passphrase under the agent HOME.
- **Committed in:** `e3040a9`

**2. [Rule 2 - Missing critical] Extra file `runner-test.sh`**
- **Found during:** Task 1
- **Issue:** The plan's guards (freeze, refusals, scrub, leak scan) had no repeatable proof beyond one inline command.
- **Fix:** Added `harness/core-value/runner-test.sh` (not in the plan's file list, not frozen).
- **Committed in:** `e3040a9`

**3. [Rule 2 - Missing critical] Stricter than the plan on credentials and Docker**
- **Issue:** The plan did not say what happens when both agents' credentials are present, when a container named `gaia-docs` already exists (the docs Compose file fixes that name), or when a credential appears in a transcript.
- **Fix:** `run.sh` refuses the first two with a message and removes the transcript in the third; it never stops a `gaia-docs` container it did not start.
- **Committed in:** `e3040a9`

---

**Total deviations:** 3 auto-fixed (1 blocking, 2 missing critical). **Impact on plan:** all three are needed for a correct or safe run; no scope change.

## Issues Encountered

- The run instructions depend on the release tag `v0.0.1-rc.17` existing on GitHub (Plan 14 owns the release flip). Until it does, an agent following the docs cannot download Gaia and a real run fails for that reason. Recorded in the README and the hand-off below.
- A `TERM` sent to `run.sh` while the agent is running takes effect when the agent process ends (bash defers traps behind a foreground child). Ctrl-C in the terminal reaches the whole process group. Checked: after the deferred exit the docs container and the work directory were gone.
- `docs_worktree_dirty` in `meta.json` is `true` when the checkout has uncommitted changes; run from a clean checkout for the real runs.

## Authentication Gates

None during execution. No login command was run, no real credential, token or `~/.codex/auth.json` was read; all tests used fake credentials and a fake Codex home. No real agent was started.

## Known Stubs

None.

## Threat Flags

None. `run.sh` adds no network listener beyond the docs container the plan prescribes (127.0.0.1 only, from the existing Compose file).

## User Setup Required

The two real agent runs, queued for end-of-phase verification (run from the main checkout `/Users/miroslavmitrovic/workspace/gaia` after the merge, one agent per terminal):

```
# Terminal 1 - Claude Code, with the skill
cd /Users/miroslavmitrovic/workspace/gaia
make build
export CLAUDE_CODE_OAUTH_TOKEN=<token from `claude setup-token`>
harness/core-value/run.sh claude --binary bin/gaia

# Terminal 2 - a new terminal without the Claude token - Codex CLI, docs only
cd /Users/miroslavmitrovic/workspace/gaia
export GAIA_HARNESS_CODEX_AUTH=chatgpt
harness/core-value/run.sh codex --binary bin/gaia
```

Needs: the release tag `v0.0.1-rc.17` published (or the docs pages' tag otherwise reachable), no container named `gaia-docs`, port 18080 free. Paste back per run: the last line (`HARNESS PASS|FAIL ...`), the checker output and the evidence folder name. Log every stop in `03-DEFECTS.md` before fixing; fix only docs, skill or product; re-run until both pass after the last fix; commit the two final evidence folders.

## Next Phase Readiness

The harness is ready and frozen (`FREEZE`). Success criterion 5 is decided by the two real runs, which are not done: INTEG-02 is listed in this plan's frontmatter but is only satisfied once both runs print `HARNESS PASS` after the last fix.

## Self-Check: PASSED

- Files exist: run.sh, PROMPT.md, FREEZE, runner-test.sh, README.md, 03-DEFECTS.md, both wrappers.
- Commits `e3040a9` and `9575bad` are ancestors of HEAD.
- `bash harness/core-value/runner-test.sh`: RUNNER TEST PASS (54 checks); `run.sh --verify-freeze`: freeze ok; plan verify commands printed `harness-runner-ok` and `harness-docs-ok`; acceptance greps: `unfreeze-with-user-approval` 7 (>=1), `FREEZE` non-empty, `docker system prune` 0, `## Rules` present, `03-DEFECTS.md` present.

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-18*
