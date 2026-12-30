---
title: "Core-value harness"
description: "What the core-value harness is and how to run it."
---

# Core-value harness

## What it is

An AI coding agent gets the docs URL, a fixture project, a `gaia` binary and Docker, and must deploy Gaia and wire it into the project unattended. Claude Code and Codex CLI are run separately. A person starts each run; it spends tokens and is never run from CI.

## Run it

> [!WARNING]
>
> A run gives the agent full access as your user, including your files and Docker. Run it only where you accept that.

You need Docker with the Compose plugin, `make`, `git`, `curl`, `jq`, `perl`, `python3`, `tar`, `awk` and the CLI of the agent you run, `claude` or `codex`. The commands build the `gaia` binary first, so you also need the tools that [Building from source](/contributing/building) lists for it.

Each agent needs one credential. Export only the one of the agent you run, and use a new terminal for the other agent.

| Agent | Credential |
|-------|------------|
| Claude Code | `CLAUDE_CODE_OAUTH_TOKEN`, the token that `claude setup-token` prints |
| Codex CLI | `GAIA_HARNESS_CODEX_AUTH=chatgpt`, which uses your Codex login |

Run the commands from the root of the repository. For Claude Code:

```bash
make build
export CLAUDE_CODE_OAUTH_TOKEN=<token>
harness/core-value/run.sh claude --binary bin/gaia
```

For Codex CLI, after `make build`, in a new terminal:

```bash
export GAIA_HARNESS_CODEX_AUTH=chatgpt
harness/core-value/run.sh codex --binary bin/gaia
```

The script stops and says what to do when something it needs is missing. The last line reports the result.
