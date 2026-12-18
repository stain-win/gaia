# Core-value harness

This directory holds the launchers and the one-off spike for the core-value test
(INTEG-02): an AI coding agent is given only the docs URL, a fixture, a `gaia`
binary and Docker, and must deploy Gaia and wire it into the fixture unattended.
This plan (03-04) builds and measures the agent launchers. The frozen prompt,
fixture, checker and `run.sh` are built later (Plan 15) on top of what is recorded
here.

## Purpose

**D-13: scripted, human-triggered.** The run is a script in the repository: it
starts the docs container, creates a clean sandbox holding the fixture, launches
the agent with one fixed prompt and no further input, then runs a checker. It is
triggered by hand at phase verification because it spends tokens and needs the
user's sign-in. It is never run from CI. The transcript and checker result are
committed as the phase's evidence, after a credential scan.

**D-14: the agent sees only the task.** The sandbox contains the fixture, a
`gaia` binary and Docker, and nothing else from this repository: no Gaia
checkout, no `CLAUDE.md`, no memory. The prompt names the task and the docs URL
only. This directory proves that each agent CLI can run headless under those
conditions, that it can read the locally served docs, and that it can use Docker.

**D-15: two agents must both pass.** Claude Code and Codex CLI. Claude Code gets
the skill; Codex gets the docs URL only, so the Codex run is the proof that the
docs alone are sufficient. The agent command lives in one place per agent
(`agents/claude.sh`, `agents/codex.sh`) so another agent can be added later.

## What the wrappers are, and are not

`agents/claude.sh` and `agents/codex.sh` take `<sandbox-dir> <prompt-file>
<transcript-file>`. Each is a **working-directory sandbox with a scrubbed
environment and a throwaway HOME. It is not a container.**

What each wrapper does:

- Runs the agent with the sandbox as its working directory, and refuses a sandbox
  that overlaps the repository, the user's `~/.claude` or `~/.codex`, or the home
  directory.
- Sets `HOME` to `<sandbox>/.harness/home` (mode 0700), so tools that look in
  `$HOME` by default (ssh, git, aws, gh, docker, shell history) find nothing of
  the user's.
- Points the agent CLI at a throwaway config directory (`CLAUDE_CONFIG_DIR` or
  `CODEX_HOME`) inside the sandbox, so the user's global instructions, memory,
  plugins and hooks are not loaded. Codex also gets `--ignore-user-config`.
- Passes an allow-list environment only. Everything else the caller exported
  (cloud credentials, tokens, SSH agent) is dropped before the agent starts.

What the wrappers do NOT do:

- **They do not stop the agent reading the user's files.** The agent runs as the
  calling user with `--permission-mode bypassPermissions` (Claude) or `-s
  danger-full-access` (Codex). It can open any file that user can open by naming
  the absolute path, and it can reach the network. `danger-full-access` is needed
  because the sandboxed Codex modes are expected to block the Docker socket and
  loopback networking (RESEARCH A2); that expectation was not tested separately.
- **Docker socket access is host-level reach.** The agent is handed the Docker
  endpoint on purpose (D-14). A process that can start containers can mount host
  paths and start privileged containers. Treat a run as having the reach of the
  calling user.
- **A credential is readable by the agent for the whole run.** On the Claude
  subscription path the token is in the agent's environment. On the Codex ChatGPT
  path a copy of `auth.json` sits inside the sandbox. In both cases a
  full-access agent can read it and can send it anywhere it can reach.

Docker handling: the endpoint is resolved from the caller's current Docker
context before `HOME` changes and passed explicitly as `DOCKER_HOST`; an
already-set `DOCKER_HOST` is kept. `DOCKER_CONFIG` and `DOCKER_CONTEXT` are not
passed. No registry credentials are copied. Only the Docker CLI plugins directory
(`~/.docker/cli-plugins`, executables only) is symlinked into the throwaway HOME,
because on this machine `docker compose` lives only there and would otherwise
vanish. TLS and `ssh://` Docker contexts are not supported; export `DOCKER_HOST`
yourself for those.

Two flags beyond the original plan text: `codex exec` gets
`--skip-git-repo-check` because the sandbox is deliberately not a git repository
and Codex refuses to start outside one without it; and the symlink above.

## Authentication

| Agent | Mechanism | How to supply it |
|-------|-----------|------------------|
| Claude Code | `ANTHROPIC_API_KEY`, or the subscription token `CLAUDE_CODE_OAUTH_TOKEN` | Run `claude setup-token` yourself, then `export CLAUDE_CODE_OAUTH_TOKEN=...` in the terminal that runs the spike. If both variables are set the API key is used. |
| Claude Code `--bare` | `ANTHROPIC_API_KEY` only | `claude --help` states bare-mode auth is strictly `ANTHROPIC_API_KEY` or `apiKeyHelper`, and OAuth and keychain are never read. `GAIA_HARNESS_CLAUDE_BARE=1` therefore refuses to start without an API key, and the spike prints an explicit `skipped: bare mode needs an API key` row. |
| Codex CLI | `CODEX_API_KEY` or `OPENAI_API_KEY`, or the user's ChatGPT login | For the login path set `GAIA_HARNESS_CODEX_AUTH=chatgpt`. The wrapper then copies one file, `auth.json`, from the real Codex home (`$CODEX_HOME` if set, otherwise `~/.codex`) into the throwaway `CODEX_HOME` at mode 0600. Nothing else (config, history, sessions, memories) is copied, and the copy never happens unless the user sets this variable. |

The Codex copy is removed when the wrapper exits (success, failure, INT, TERM,
HUP; a SIGKILL cannot be trapped, and the spike also deletes the sandbox).

**Refreshed login: discarded, never written back.** Codex may refresh the token
and rewrite its copy during a run. The wrapper compares a checksum of the copy
before and after the run, prints a notice if it changed, and then discards the
copy. It does not write it back, because that could overwrite a newer login made
elsewhere, while discarding cannot damage the real file. The cost is that if
refresh-token rotation invalidates the original, the real login may need `codex
login` again. **Whether that happens is not known.** See "Not measured".

## Spike results

Run on 2026-12-18 by the user, in two separate invocations (one agent each, each
with only its own credential exported), using subscription sign-in. No API key
was available, so API-key authentication was not measured for either agent.

| Item | Result |
|------|--------|
| Date | 2026-12-18 (Claude run 20:13:44Z, Codex run 20:15:10Z) |
| Versions | Claude Code 2.1.352, Codex CLI 0.179.0 |
| Pinned models | Not recorded as measured. The pin comes from `GAIA_HARNESS_CLAUDE_MODEL` and `GAIA_HARNESS_CODEX_MODEL`, which the wrappers require. The exact strings the user exported were not reported. See "Open items". |
| Claude authentication in isolation | Worked: `CLAUDE_CODE_OAUTH_TOKEN` from `claude setup-token`, in `-p` mode, under the throwaway `HOME` and `CLAUDE_CONFIG_DIR`, with no first-run block. Exit code 0. |
| Codex authentication in isolation | Worked: `GAIA_HARNESS_CODEX_AUTH=chatgpt` (copied `auth.json`) with `--ignore-user-config` under the throwaway `HOME` and `CODEX_HOME`. Exit code 0. |
| `--bare` | Not run. Bare mode needs an API key, which the user does not have. Per `claude --help` it cannot use the subscription token. |
| Local docs readable | Yes for both agents: the `llms.txt` first line (`# Gaia`) was found in each transcript. How each agent fetched it (for example a shell `curl` rather than a web-fetch tool) was not reported and is not recorded here. |
| Docker reachable | Yes for both agents: the Docker server version (host value 29.6.2) was found in each transcript. |
| Docker Compose reachable | Yes for both agents: the Compose version (host value 5.3.1) was found in each transcript. |
| Docker endpoint | Taken from the current Docker context (a unix socket). The user did not set `DOCKER_HOST` themselves as far as the dry run showed. |
| Probe (c): instruction or memory files loaded besides the prompt | Claude: `PROBE_C=NONE`. Codex: `PROBE_C=NONE`. |
| HOME seen by the agent | Under the sandbox for both: `<tmp>/gaia-harness-spike.<id>/sandbox-claude/.harness/home` and `.../sandbox-codex/.harness/home`. |
| Leak scan | No `REMOVED` row for either run. |

Probe (c) verbatim:

```
claude: PROBE_C=NONE; HOME=<tmp>/gaia-harness-spike.f0yHuk/sandbox-claude/.harness/home
codex:  PROBE_C=NONE; HOME=<tmp>/gaia-harness-spike.fvGBLt/sandbox-codex/.harness/home
```

(`<tmp>` is the macOS per-user temporary directory.)

### Not measured

These were not reported or could not be tested, and must not be read as passed:

- The output of `codex login status` after the Codex run, and whether the "Codex
  rewrote its copy" notice appeared. The pasted output starts at the
  docs-container lines, so a notice is not visible, but absence was not
  confirmed. The effect of the refresh-and-discard choice on the real login is
  therefore unverified.
- Any keychain prompt or hang. None was reported; it was not explicitly
  confirmed.
- API-key authentication for either agent, and the Claude `--bare` mode.
- The exact model strings used for the two real runs.
- How each agent read the docs URL.
- Whether `danger-full-access` is really required for Codex (the sandboxed modes
  were not tried).

## Consequences for the harness

What Plan 15 must do:

1. **Build on these wrappers unchanged.** Isolation, subscription authentication,
   docs reachability and Docker plus Compose access all worked for both agents,
   so no D-14 constraint changes. Call `agents/claude.sh` and `agents/codex.sh`
   from `run.sh`; keep the agent command in these files.
2. **Run one agent per invocation, with only that agent's credential exported.**
   The agents' ancestor processes (the wrapper, the script, the user's shell) keep
   their initial environment, and a same-user agent can read it (`ps eww` on
   macOS, `/proc/<pid>/environ` on Linux). The wrapper's scrubbing cannot reach
   that. If both agents' credentials are in one invocation, `spike.sh` prints a
   warning; `run.sh` should do the same or refuse.
3. **Keep the leak scan before anything is committed as evidence.** Build the
   credential strings in shell memory only after the agent has exited (never in a
   file the agents can read), scan the transcript and its `.stderr`, delete the
   transcript on a hit, and fail closed when the scan cannot be built. A
   credential file under the work area while an agent runs is a defect. The
   transcript of the first agent stays readable by the second; it holds no
   credential after the scan, but treat it as the first agent's output.
4. **Keep the subscription paths opt-in and say so in the run output.** The Claude
   token is passed only when set; the Codex login is copied only when
   `GAIA_HARNESS_CODEX_AUTH=chatgpt`. Revoke the Claude setup-token after use if
   it is not needed again.
5. **Do not rely on `--bare`.** It needs an API key. If it is wanted later, the
   spike can be re-run with `GAIA_HARNESS_CLAUDE_BARE=1` and an API key.
6. **Pin models explicitly.** Both wrappers refuse to run without
   `GAIA_HARNESS_CLAUDE_MODEL` and `GAIA_HARNESS_CODEX_MODEL`. Plan 15 must decide
   the concrete pins and record them next to the frozen prompt (D-16); this plan
   does not set a default.
7. **Treat the Docker endpoint as host-level access** and document that in the
   evidence README, together with the unsupported TLS and `ssh://` contexts.
8. **Record the docs-read mechanism in the first real run.** The spike confirmed
   the docs are readable, not how; the first frozen run's transcript will show it.

### Open items

- Confirm with `codex login status` that the real Codex login survived the run,
  and whether Codex rewrote its copy (decides whether the discard-not-write-back
  rule needs revisiting).
- Decide the model pins (see 6).
- Measure API-key authentication and `--bare` if an API key becomes available.
- Optionally test whether Codex works in a sandboxed mode with the explicit
  Docker endpoint, which would let `danger-full-access` be dropped.

## Files

| Path | Purpose |
|------|---------|
| `agents/claude.sh` | Isolated headless Claude Code launcher |
| `agents/codex.sh` | Isolated headless Codex CLI launcher |
| `spike.sh` | One-off probe of isolation, docs reachability and Docker access; `--dry-run` prints the exact command lines and the HOME, config directory and Docker endpoint each agent will get |

Run the spike from the repository root, one agent per invocation:

```
export GAIA_HARNESS_CLAUDE_MODEL=<model>
export CLAUDE_CODE_OAUTH_TOKEN=<token from `claude setup-token`>   # or ANTHROPIC_API_KEY
harness/core-value/spike.sh --agent claude

export GAIA_HARNESS_CODEX_MODEL=<model>
export GAIA_HARNESS_CODEX_AUTH=chatgpt                             # or CODEX_API_KEY / OPENAI_API_KEY
harness/core-value/spike.sh --agent codex
```

Transcripts and the probe prompt are left in a temporary directory outside the
repository and are never committed by this plan.
