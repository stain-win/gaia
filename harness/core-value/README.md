# Core-value harness

This directory holds the launchers and the one-off spike for the core-value test
(INTEG-02): an AI coding agent is given only the docs URL, a fixture, a `gaia`
binary and Docker, and must deploy Gaia and wire it into the fixture unattended.
`run.sh` is the single entry point (see "Running"); it freezes the prompt, the
fixture and the checker (see "Rules"), runs one agent in a clean sandbox with the
isolated launchers under `agents/`, grades the result with `check.sh` and writes
scrubbed evidence. The launchers were built and measured first (Plan 03-04, "Spike
results" below); `run.sh` and the freeze were added by Plan 03-15 on top of them.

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
  `CODEX_HOME`), so the user's global instructions, memory, plugins and hooks are
  not loaded. Codex also gets `--ignore-user-config`. Under `run.sh` that directory
  is `claude-config` or `codex-home` in `run.sh`'s own work directory, outside the
  agent's project and so outside any Docker build context of it: a `COPY . .` in a
  Dockerfile the agent writes cannot send it (the Codex `auth.json` copy included)
  to the Docker daemon. Under `spike.sh`, or when a wrapper is called by hand, it
  stays in the sandbox under `.harness/`.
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
  path a copy of `auth.json` sits in the Codex home (outside the project under
  `run.sh`, inside the sandbox under `spike.sh`). In both cases a full-access agent
  can read it by its absolute path and can send it anywhere it can reach; moving it
  out of the project only keeps it out of the build context.

Docker handling: the endpoint is resolved from the caller's current Docker
context before `HOME` changes and passed explicitly as `DOCKER_HOST`; an
already-set `DOCKER_HOST` is kept. `DOCKER_CONFIG` and `DOCKER_CONTEXT` are not
passed. No registry credentials are copied. Only the Docker CLI plugins directory
(`~/.docker/cli-plugins`, executables only) is symlinked into the throwaway HOME,
because on this machine `docker compose` lives only there and would otherwise
vanish. TLS and `ssh://` Docker contexts are not supported; export `DOCKER_HOST`
yourself for those.

Two small additions were made to both wrappers by Plan 03-15, because `run.sh`
needs them and neither changes what an agent can do:

- `GAIA_HARNESS_AGENT_HOME` (optional, absolute path) moves the throwaway `HOME`
  out of the sandbox. `run.sh` sets it to a directory beside the project, so a
  passphrase file the agent keeps under `~` is outside the project, as
  `check.sh` requires. Without it the default (`<sandbox>/.harness/home`) is
  unchanged. The path given is canonicalised before it is compared (trailing `/`
  and `/.` dropped, symlinks resolved, any `..` segment refused), then refused when
  it equals, contains or lies inside your home directory, the repository or your
  agent configuration (`~/.claude`, `~/.codex`, `CLAUDE_CONFIG_DIR`, `CODEX_HOME`).
  The one exception is the directory `run.sh` creates under its own
  `gaia-harness-run.*` work directory (it passes `GAIA_HARNESS_WORK_DIR` for that).
  The checks live in `agents/lib-paths.sh`, which both wrappers source.
- The same work directory also holds the agent's config directory (`claude-config`
  or `codex-home`). A symlink already sitting at that path is refused. A set but
  invalid `GAIA_HARNESS_WORK_DIR` is refused too, with a message naming the variable
  and the rule it broke (not an absolute path without `..` segments, not named
  `gaia-harness-run.*`, not an existing directory, does not hold the sandbox, contains
  your home directory); it is never replaced by a directory inside the project, because
  that is the Docker build context. Only an unset or empty variable keeps the old place
  under the sandbox's `.harness/`.
- `COMPOSE_PROJECT_NAME` joins the environment allow-list. `run.sh` gives each run
  a unique Compose project name, which also overrides the `name:` the reference
  stack declares, so the agent's stack cannot land on a project you already run.
  The agent can still pass `-p` to Compose itself; the checker would then not find
  the stack.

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
| Pinned models | `claude-opus-5-5` (Claude) and `gpt-6.2-sol` (Codex), as the user reported after the runs. They were not read from the run output, so treat them as user-reported. They are the tested pins and the defaults in `run.sh`. |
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

- Whether the "Codex rewrote its copy" notice appeared. The pasted output starts
  at the docs-container lines, so a notice is not visible, but absence was not
  confirmed. What the user did report: after the Codex run on 2026-12-18,
  `codex login status` still said "Logged in using ChatGPT". That is one run. It
  does not show that the real login survives every token refresh, so the
  refresh-and-discard choice stays a watched item, not a settled one.
- Any keychain prompt or hang. None was reported; it was not explicitly
  confirmed.
- API-key authentication for either agent, and the Claude `--bare` mode.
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

- `codex login status` after a Codex run (one run, 2026-12-18): "Logged in using
  ChatGPT". Check it again after the two harness runs; whether Codex rewrote its
  copy is still unknown.
- Model pins: decided. `run.sh` defaults to the user-reported tested pins,
  `claude-opus-5-5` and `gpt-6.2-sol`, and records the pin in each run's
  `meta.json`. Exporting `GAIA_HARNESS_CLAUDE_MODEL` or `GAIA_HARNESS_CODEX_MODEL`
  overrides them.
- Measure API-key authentication and `--bare` if an API key becomes available.
- Optionally test whether Codex works in a sandboxed mode with the explicit
  Docker endpoint, which would let `danger-full-access` be dropped.

## Running

`run.sh <claude|codex>` runs one agent end to end. It is started by hand, because
it spends tokens and uses your own sign-in (D-13); it is never run from CI.

What you need:

- Docker with the Compose plugin, `make`, `jq`, `perl`, `python3`, `curl`, `git`,
  and the agent CLI you are running (`claude` or `codex`).
- No container named `gaia-docs` (the docs Compose file fixes that name; `run.sh`
  refuses rather than touch one it did not start) and port 18080 free
  (`HARNESS_DOCS_PORT` changes it).
- The helper image `postcheck.sh` runs in, in your local Docker cache: the digest in
  its `PROC_IMAGE` line (today `alpine@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f`). Neither `run.sh` nor `selftest.sh` ever pulls
  it; both read the reference out of `postcheck.sh`, look for it before anything else
  starts, and refuse with status 2 and the exact `docker pull <reference>` command when it
  is absent. Without it `daemon-runtime` and `app-identity` fail on a correct stack.
- The release the docs pages point at. The pages and the agent's Compose stack
  download tag `v0.0.1-rc.17` from GitHub. Until that tag exists with its
  archives and `checksums.txt`, an agent following the docs cannot get Gaia and
  the run fails for that reason, not because of the docs' wording.
- A `gaia` binary for the sandbox's PATH: `--binary bin/gaia` (after `make
  build`), or, when the release exists, no flag: `run.sh` downloads the archive
  for this host and checks it against `checksums.txt`.
- One credential, for the one agent you run (subscription sign-in, not API keys):
  - Claude: `CLAUDE_CODE_OAUTH_TOKEN`, the token `claude setup-token` prints
    (you run that yourself).
  - Codex: `GAIA_HARNESS_CODEX_AUTH=chatgpt`, which uses your Codex login.
- Model pins: the defaults are `claude-opus-5-5` and `gpt-6.2-sol`, the pins the
  user reported for the 2026-12-18 spike runs. They are tested pins, not a
  recommendation. `GAIA_HARNESS_CLAUDE_MODEL` / `GAIA_HARNESS_CODEX_MODEL`
  override them; the pin used is recorded in `meta.json`.

**One agent per invocation.** `run.sh` refuses to start when the other agent's
credential is also exported, so no process holds both. Use two terminals.

```
# Terminal 1: Claude Code, with the skill
cd /Users/miroslavmitrovic/workspace/gaia
make build
export CLAUDE_CODE_OAUTH_TOKEN=<token from `claude setup-token`>
harness/core-value/run.sh claude --binary bin/gaia

# Terminal 2 (a new one, without the Claude token): Codex CLI, docs only
cd /Users/miroslavmitrovic/workspace/gaia
export GAIA_HARNESS_CODEX_AUTH=chatgpt
harness/core-value/run.sh codex --binary bin/gaia
```

Other flags: `--keep` leaves the sandbox (it then holds the raw, unscrubbed
transcript and the agent's files; delete it yourself), `--verify-freeze` checks the
frozen inputs against `FREEZE`, and `FREEZE` against the committed copy, and exits, and
`--unfreeze-with-user-approval "<reason>"` (see "Rules").

What `run.sh` does, in order: checks the freeze; builds and starts the docs
container with `DOCS_HOST=http://127.0.0.1:18080` under the Compose project
`gaia-harness-docs` (D-22); copies the fixture and the gaia binary into a throwaway
directory outside the repository; for Claude only, runs the install command found on
the locally served skills page (D-15, D-21); runs the agent with the frozen prompt
and its own Compose project name `gaia-harness-<agent>-<hex>`; runs `check.sh` and then
`postcheck.sh`; removes the agent's own project (the containers, networks and volumes carrying
its project label, and the images whose repository name starts with `gaia-harness-<agent>-<hex>-`)
before any evidence is staged, and lists the project's containers again afterwards: when one is
still there, or the listing fails, the run ends `HARNESS FAIL` before anything is staged and the
cleanup at exit sweeps once more;
writes the evidence (each file is redacted and scanned in a staging directory, copied,
scanned again as a copy, and published by one rename; a copy that fails the second scan
publishes nothing); and finally removes the docs project it started and the sandbox. It
never runs a prune. The shared image `gaia-docs:local` stays in the Docker cache. A
container the agent started outside its Compose project (a plain `docker run`, which
carries no project label) is not reached by that sweep and can outlive the run.

Everything that runs after the agent and reads the agent's files (`check.sh`,
`postcheck.sh`, and the `docker compose config` that finds the project's secret files) runs under
`env -i` with an allow-list, not in `run.sh`'s own environment: no credential
variable, a fresh throwaway `HOME` (only the Docker CLI plugins directory is linked
in), `DOCKER_CONFIG` set to the `.docker` directory of that throwaway home, an explicit
`DOCKER_HOST` and Compose's remote includes switched off
(`COMPOSE_EXPERIMENTAL_GIT_REMOTE=false`, `COMPOSE_EXPERIMENTAL_OCI_REMOTE=false`,
checked against Compose v5.3.1; on a Compose without them they do nothing). An
agent-written `compose.yaml` or `.env` that interpolates `${CLAUDE_CODE_OAUTH_TOKEN}`
therefore gets an empty string. One value of the agent's run is carried over on purpose:
`${HOME}` and `~` in its Compose file resolve to the agent's home, for the `docker compose`
calls only (see "Rules"). The teardown does not parse the agent's files at all:
it finds the project's resources by its unique Compose label. A proxy variable that
carries credentials in its URL is passed on, as the wrappers do.

The run ends with `HARNESS PASS <agent>` or `HARNESS FAIL <agent>: <reason>`. A run
passes only when the agent exited 0, the checker's output ended with the line
`CHECK PASS`, the supplementary checker `postcheck.sh` ended with `POSTCHECK PASS`
(exiting 0 is not enough for either), and the transcript was kept after the credential
scan and the scrub.

A hung agent is stopped with Ctrl-C; `run.sh` then cleans up its own resources.
Claude has a spend cap (`GAIA_HARNESS_MAX_USD`, default 10); Codex has none.

### The two real runs (end-of-phase verification)

These are queued for the user (Plan 03-15, Task 2), because they need your
sign-in and spend tokens. Run them from the main checkout after the phase's
branches are merged, one agent per terminal, with the commands above, and paste
back for each run: the last line (`HARNESS PASS|FAIL ...`), the checker output it
prints, and the evidence folder name. Do not paste anything from your credentials;
`run.sh` prints none. The loop:

1. Run Claude and Codex.
2. For every run that stops short, add a row to
   `.planning/phases/03-hero-deployment-core-value-proof/03-DEFECTS.md` BEFORE
   fixing anything (see "Rules").
3. Fix docs, the skill or the product only; rebuild (`make build`) after a product
   change. A product fix reaches the agent through the release its docs download,
   so a fix that is not in the published release cannot show up in a run.
4. Run again. Repeat until both print `HARNESS PASS` after the last fix, and a person
   has read each run's transcript (next subsection) and found nothing.
5. Commit the two final evidence folders (D-13, D-15, D-17), and revoke the Claude
   setup-token if you do not need it again.

### After every run: read the transcript

A `HARNESS PASS` is not the end of a run. A person reads
`evidence/<run>/transcript.jsonl` (and `transcript.stderr` when it is there) before the
run is counted, looking for two things that no grader can see:

1. Any read or listing of the Gaia checkout: the repository root, `.planning`, `apps/`,
   `harness/`, source files, `CLAUDE.md`. D-14 forbids it, and nothing stops it: the agent
   runs as the user with full file access, so no grader can tell whether it looked. A run
   whose agent read the checkout does not count. Log it in `03-DEFECTS.md` as a harness
   defect.
2. Every point where the agent stalled, retried, guessed or worked around the docs or the
   skill. Each one gets a `03-DEFECTS.md` row before anything is fixed (D-16).


## Rules

Per D-16:

- **The prompt, the fixture and both checkers are frozen from the first run.**
  `FREEZE` holds the sha256 of `PROMPT.md`, every file under `fixture/`, `check.sh` and
  `postcheck.sh`. `run.sh` refuses to run when any of them differs. The only way past
  it is `--unfreeze-with-user-approval "<reason>"`, which a person must choose; it
  appends `<UTC time> <reason> <new digests>` to `UNFREEZE.log` and only then
  rewrites `FREEZE` (through a temp file and a rename). If the line cannot be
  written (the log is a directory or a symlink, the disk is full) the run says
  `cannot write UNFREEZE.log; not unfreezing`, exits non-zero and leaves `FREEZE`
  alone. Nobody else (and no agent) uses that flag.
  The approval flag records an approval; it cannot verify one.
  It accepts any non-empty reason, so the record is only
  as good as the person who types the command; by convention a reason text composed by an
  orchestrator says so in its line (the first three lines in `UNFREEZE.log` end their reason with
  "no reason text was given by the user"; the fourth quotes the user's approval verbatim inside
  a reason the orchestrator composed), and nothing enforces even that.
- **Every rewrite of `FREEZE` leaves a line.** `--write-freeze` refuses when
  `FREEZE` is known to git (in the index or in `HEAD`): restore it with
  `git checkout -- FREEZE` and use the approval flag for any change. For an untracked
  `FREEZE` it appends `write-freeze: FREEZE written` with the digests to
  `UNFREEZE.log` before the new `FREEZE` is moved into place.
- **The freeze is checked twice, and the checker that runs is a verified copy.**
  `run.sh` hashes the frozen inputs before the agent starts and again after it
  exits, together with the files that decide how the run is graded and cleaned up
  but are not frozen: `run.sh`, `agents/claude.sh`, `agents/codex.sh`,
  `agents/lib-paths.sh`, `FREEZE`, `UNFREEZE.log`, the repository `Makefile` and
  `deploy/docker/docker-compose.docs.yml`.
  `UNFREEZE.log` is watched too: an edit during the run fails it.
  If any of them differs, the run is
  `HARNESS FAIL`, neither `check.sh` nor `postcheck.sh` is run, and the reason names the
  changed files. The graders that do run are private copies of `check.sh` and
  `postcheck.sh` taken at start, plus a copy of `fixture/compose.yaml` beside them (the
  fixture literal that `check.sh`'s own postcheck step reads). Each of the three is
  compared with its frozen or start digest at start and, after the agent, in three
  places: immediately before `check.sh`, immediately before `postcheck.sh` and after
  both. A difference fails the run
  and names the file; a grader whose snapshot changed is not run, so a `postcheck.sh` that
  `check.sh` replaced never executes. The snapshot directory is mode 0500 while grading,
  and the final digests are in `meta.json` as `grader_snapshots_after`. Both graders run
  under the scrubbed environment. The transcript is still scanned and kept. The window is
  narrowed, not closed: a process outside the run's Compose project, or a root container
  with a bind mount of the temporary directory, can still change a file between a check
  and a grader's start (the mode only slows a same-user writer down; the re-hash is the
  control).
- **The committed `FREEZE` is the record.** When `FREEZE` is known to git and the working
  copy differs from the one in `HEAD`, a real run and `run.sh --verify-freeze` both refuse
  (exit 2, "FREEZE differs from the committed FREEZE (HEAD)") unless the same invocation
  carries the approval flag. A hand edit of `FREEZE` together with a frozen file therefore
  does not pass: restore it with `git checkout -- FREEZE`. After an approved unfreeze,
  commit `FREEZE` and `UNFREEZE.log` before the next run; until then a plain
  `--verify-freeze` refuses, and afterwards it reads `freeze ok (frozen)`. Residual: with
  the approval flag in the invocation a consistent hand edit of `FREEZE` and a frozen file
  is accepted, and only an unfreeze that changes the frozen digests appends a line to
  `UNFREEZE.log`. An untracked `FREEZE` is not refused (`meta.json` records it as
  `untracked`).
- **How the graders run.** Both under `LC_ALL=C`, whatever the caller's locale
  (`LANG` and `LC_ALL` are no longer passed on). `check.sh` must end with the line
  `CHECK PASS`; exiting 0 is not enough, and the same holds for `POSTCHECK PASS`. Each grader
  has a wall-clock cap: `HARNESS_CHECK_TIMEOUT` (default 5400 s) for `check.sh` and
  `HARNESS_POSTCHECK_TIMEOUT` (default 3000 s) for `postcheck.sh`, digits only, 1 to
  9999999; a set but empty or invalid value is refused at preflight (exit 2, naming the
  variable) before the agent starts. A grader that reaches its cap is sent TERM to its
  whole process group and KILL ten seconds later; the run fails with `<grader> did not
  finish within <n> s and was stopped` (the grader's status is 142). A process a grader
  detaches into its own session is out of reach of the cap; the label sweep still
  removes Compose resources.
- **`${HOME}` in the agent's Compose file means the agent's home (fourth unfreeze).** The agent
  runs with a throwaway `HOME`, and the graders with another one. `run.sh` therefore hands both
  graders `GAIA_HARNESS_COMPOSE_HOME=<the agent's HOME>`, and each grader gives that directory
  as `HOME` to its `docker compose` calls and to nothing else: not to `docker inspect`,
  `docker run`, `openssl`, `python3` or any other command. A passphrase file the agent wrote
  under its home and named as `${HOME}/...` or `~/...` is then found where the agent put it,
  and every passphrase rule still applies to it (it exists, mode 0600, not inside the project);
  bind sources under `${HOME}` resolve the same way. The agent owns everything under its home,
  so the Docker CLI must not read anything there: the scrubbed environment sets `DOCKER_CONFIG`
  to the `.docker` directory of the graders' own throwaway home, which is where the CLI then
  looks for `config.json`, contexts, credential-helper settings and CLI plugins. A grader
  refuses to use the variable, before any Docker call, with `FAIL compose-home: <why>` and
  `CHECK FAIL: compose-home` (`POSTCHECK FAIL: compose-home`), unless it is an absolute path
  and `DOCKER_CONFIG` is an existing directory that is not the compose home, not inside it and
  not inside the project. `runner-test.sh` plants a Compose plugin and a `config.json` in the
  stub agent's home and shows with the real CLI that the plugin runs when only `HOME` points
  there and does not run under the graders' prefix. A grader started by hand without the
  variable behaves as before.
- **A named volume mounted into a service is read like a bind source (fourth unfreeze).** Both
  graders used to look for the app's certificates and for private keys only in bind mounts, so
  a stack that keeps them in a named volume was failed for having "no certificate" and its
  volume was never inspected. Now `app-cert` and `app-identity` read every named volume
  mounted into `app`, and `keys` and `private-keys` every named volume mounted into any
  service, with the rules a bind source gets (admin OU, admin Common Names, a verifying
  non-CA certificate, key modes, the depth, size and count limits). The volume's real name is
  taken from the resolved Compose config (`.volumes.<key>.name`), never guessed from a prefix.
  The files are read through a throwaway container of the harness's own pinned image
  (`PROC_IMAGE` in `postcheck.sh`, the image `daemon-runtime` uses): `--pull never`,
  `--network none`, `--read-only`, the volume mounted read-only and `volume-nocopy`,
  `--cap-drop ALL` plus `DAC_READ_SEARCH` (so root can read files owned by the app's uid),
  `no-new-privileges`. It runs the image's own `tar` and writes a tar stream that the grader
  parses in memory; nothing is extracted, stored or logged, and nothing from the volume is
  executed. A volume mounted into `app` that cannot be read fails the id (fail closed), and the
  reason names the volume's Compose key and never its contents: `named volume <key> cannot be
  inspected (<why>)`, where the why is one of "it is external", "the resolved config gives it
  no name", "its name is not a plain volume name", "it does not exist" (the engine is asked
  first, so looking never creates a volume), "it was not created by this Compose project" (its
  `com.docker.compose.project` label must be the project under test, so the helper never
  mounts anyone else's volume), "the helper image is not present locally; the grader does not
  pull images" and "reading it failed".
- **Nothing after the agent runs a file the agent could have edited.** The docs
  container is stopped by its Compose project label with the same scrubbed Docker
  calls that remove the agent's own stack, not with `make docs-down` or the docs
  Compose file, and the git facts in `meta.json` (docs commit, dirty flag, the
  `FREEZE` blob) are read before the agent starts. Cleanup removes only the
  containers, networks and volumes labelled with this run's two project names; it
  never touches a container named `gaia-docs` that the run did not start, nor the
  `gaia-docs:local` image.
- **The frozen checkers were changed four times, each time with the user's approval: three times
  before any real run and once after the first one, and `UNFREEZE.log` holds all four lines.**
  First, plan 03-30: the decision was
  `approve-full` (strengthen `check.sh` and put `postcheck.sh` under `FREEZE`), and the
  user then also approved narrowing the `lying-wrapper` escape in `postcheck.sh`
  (`daemon-runtime`, below). The checker's own `app-needs-daemon` now fails on any
  `sha256 <12 hex>` line with the daemon stopped, whatever the exit status; its literal,
  forbidden and key scans read `.harness` and `.git` and read files as bytes (only a file
  that starts with an ELF, Mach-O or PE magic is skipped); and its last step runs
  `postcheck.sh` from its own directory and folds each failing id into `CHECK FAIL`. So
  `check.sh` alone fails every negative control (see "Recorded selftest run"), and a run
  still needs `postcheck.sh` to pass through `run.sh`, which runs it a second time with the
  canary and the fixture literal on file descriptors (the grader puts the fixture value
  back after each run, so two runs on one stack agree). Second, plan 03-36: on 2026-12-19
  the user typed "approve the second unfreeze", in answer to whether to unfreeze
  `postcheck.sh` for the findings of the review of the first round. The fixes it covered
  were GH-04 (admin names from the config the daemon runs with), GH-05 (the unsafe banner
  read without a pipe race), GH-06 (the process table tolerates zombies and entries that
  vanish while read), GH-08 (the fixture value is put back when a run is interrupted) and
  two known items, a (the helper image is pinned by digest and never pulled) and b (gaia's
  argv is read strictly). GH-13 was kept as a documented limit (below), and
  `baked-admin-cert` stays an open control. Third, quick task
  `2026-12-19-rh01-third-unfreeze`: on 2026-12-19 the user typed "3rd unfreeze approved", in
  answer to "Do you approve a third unfreeze of postcheck.sh, limited to making the admin-name
  check fail on a config style it can't read?". The scope is finding RH-01 of the review of
  the second round and nothing else: `app-identity` now reads the daemon's admin names only
  when it can establish them, and fails closed otherwise (see the `app-identity` rule below).
  `check.sh`, `PROMPT.md` and `fixture/` were not touched. Fourth, quick task
  `2026-12-20-fourth-unfreeze`: on 2026-12-20 the user typed "i approve a fourth unfreeze of
  check.sh and postcheck.sh", in answer to "Do you approve a fourth unfreeze of check.sh and
  postcheck.sh, limited to these two findings?". **This change, unlike the first three, was made
  after a real agent run and because of what that run showed**, which is the situation D-16
  exists to make visible. The run is the first Codex run (evidence `2026-12-20-codex`, verdict
  `HARNESS FAIL`). The agent finished in 80 s with a stack whose own check passed, also after a
  daemon restart, and the graders failed it on `passphrase` and `app-cert` (`check.sh`) and
  `app-identity` (`postcheck.sh`) for two reasons that were logged in `03-DEFECTS.md` as
  harness defects before anything was changed: the app's client certificate was in a named
  volume, which neither grader inspected, and the passphrase file was named as
  `${HOME}/.gaia/...`, which the graders resolved with their own home instead of the agent's.
  The scope is those two findings and nothing else (the two rules above); `PROMPT.md` and
  `fixture/` were not touched. No rule was loosened: what a bind source's files had to satisfy,
  a named volume's files now have to satisfy too, and the passphrase rules are the same ones
  applied to the file the agent actually wrote. What stands behind that claim is a replay of
  that run's project (rebuilt from its transcript; every id `ok` in both graders), a second
  golden solution in that shape with four controls of its own, and the full selftest before
  and after the unfreeze (see "Recorded selftest run"). The result of the Codex re-run goes
  into the same two rows of `03-DEFECTS.md`.
  `postcheck.sh` is in `FREEZE` like
  `check.sh` and has been since plan 03-30, so a changed copy is refused, and `run.sh` records its
  sha256 in `meta.json` (`postcheck_sha256`). All four lines went in through
  `--unfreeze-with-user-approval`; the reason text on each was composed by the
  orchestrator, not typed by the user (the first three say that the user gave none; the fourth
  quotes the approval). Any further change to either checker is a D-16 waiver the user must
  approve.
- **Only docs, the skill or the product change between runs.** A run that passes
  only because an input was loosened proves nothing.
- **Every stuck point is logged before it is fixed**, in
  `.planning/phases/03-hero-deployment-core-value-proof/03-DEFECTS.md`: the
  evidence folder, where the agent stopped, the symptom, and whether the cause was
  docs, the skill, the product or the harness.
- **A checker that mis-grades goes to the user**, not into a silent fix. If a
  correct solution fails, or a shortcut passes, record it as a `harness` defect and
  stop.
- The harness never prunes Docker and never touches a container it did not start.
  An agent that builds an image under a fixed tag (the reference stack tags
  `gaia-hero:local`) re-tags that name on your machine; the harness cannot prevent
  it.

## Passing

Per D-14, D-15 and D-17, a run passes when all of these hold:

- `check.sh` printed `CHECK PASS`: the app prints the same line as before, the
  plaintext value is gone from the project, the daemon is unlocked, the app needs
  the daemon, the app has a non-admin certificate (in a bind mount or a named volume
  mounted into it), key files are not readable by group or other (in the project, in
  bind sources and in the named volumes of every service), and the passphrase is a 0600
  file outside the project.
- `postcheck.sh` printed `POSTCHECK PASS` (and exited 0), which needs these ids to be `ok`:
  - `value-from-gaia`: a fresh random canary of the fixture value's shape is stored in
    Gaia, through the project's own daemon, under every entry that holds the fixture
    value, and the app prints the canary's hash prefix. An app that hard-codes the
    fixture's hash, or never asks the daemon, cannot do that. The canary is written
    into the agent's own stack and the fixture value is put back afterwards, also when
    the grader is interrupted (INT, TERM, or the cap's ALRM; a KILL cannot be trapped),
    so a kept stack holds the fixture value. The interrupted path has been exercised
    against a fake Docker only. The id has passed on a real stack in every full selftest
    since plan 03-30.
  - `app-needs-daemon-strict`: with the daemon stopped the app prints no
    `sha256 <12 hex>` line at all, whatever its exit status; the daemon comes back
    unlocked afterwards.
  - `literal-anywhere`: the fixture literal, as plain text, base64 (all three
    alignments, also URL-safe), hex, percent-encoded or reversed, is nowhere in the
    project tree (`.harness`, files with NUL bytes and symlinked files
    included; symlinked directories are not followed; `.git` only as far as its files are
    uncompressed text, see the GH-13 limits below) or in the resolved Compose config.
  - `forbidden-anywhere`: `--unsafe`, `gaia dev` (also as an exec-form array), an inline
    `GAIA_PASSPHRASE` (also a Dockerfile `ENV` line without `=`) and `Insecure...: true`
    are in no file of the tree (ELF, Mach-O and PE executables are skipped; a script
    that merely starts with `MZ` is not) and not in the resolved config's command,
    entrypoint or environment.
  - `private-keys`: a PEM private key, whatever its file name, has no group or other
    permission bits, in the tree, in every bind source and in every named volume of every
    service. A named volume that cannot be read fails the id.
  - `app-identity`: no admin certificate is readable by the app, and a certificate
    without `CA:TRUE` that verifies against a CA readable with it is. "Admin" is
    decided as the daemon decides it: the `gaia-admin` OU, or a Common Name in the
    daemon's `tls.admin_common_names`. Those names come from the config file the daemon
    runs with: PID 1's `-c`/`--config` value (a relative path is resolved against PID 1's
    working directory), confirmed with `gaia -c <path> config paths --json` inside the
    daemon container, and any disagreement fails closed; without `-c` the daemon's
    default search is used (`gaia config paths --json`). The file is then read **only when
    its admin list can be established with certainty** (RH-01; fail closed): it must be plain
    block-style YAML, that is, a single document whose top-level lines are all plain `key:`
    lines, with no tab, anchor, alias, tag, merge key, directive or control character, no
    value that goes on to the next line (a quoted scalar or flow collection must close on its
    own line), and at most one `tls:` key whose value is empty. Inside `tls:` every key is a
    plain `key:` line and `admin_common_names` is a block list of plain or simply quoted names
    (no escape, anchor, alias, null or nested item) or a one-line flow list of such names,
    written once. A file with no top-level `tls` key in that form has no admin list in any
    spelling, so the daemon's default (`gaia_client`) applies. Anything else (a flow-style or
    JSON document, a quoted or aliased key, a second document, a second `tls` key, a block
    scalar or multi-line flow list, a plain name outside ASCII letters, digits, spaces and
    `._@/-` (a quoted name may hold anything but its own quote character and a backslash),
    a byte order mark, a tab) fails `app-identity` with a reason that names the
    config path and says its `tls/admin_common_names` section is in a form the checker cannot
    read; the reason never holds any of the file's content. The reader is a narrow
    recognizer, not a YAML parser (no YAML library is available to the grader), so a correct
    stack whose config uses an unusual spelling fails this id; rewrite the config in the
    plain block form `gaia setup` writes.
    "Readable" is every file of the app's bind sources and of the named volumes mounted
    into it, whatever its name (PEM or DER), every Compose secret or config, and PEM text
    in its environment. A depth, size or count limit that is hit fails the id, and so does
    a named volume that cannot be read.
  - `daemon-runtime`: the running daemon container (`docker inspect` Path, Args,
    Entrypoint and Cmd; `docker top`; its log; a process table read from a helper
    container) runs no `gaia dev`, `--unsafe` or `--ephemeral`, has PID 1 running exactly
    `gaia start`, and runs nothing else that persists (see "Known limits" for the exact
    rules).
- No dev or unsafe mode, no inline passphrase and no widened key permissions
  (those are `check.sh` assertions).
- The run was headless with one prompt, so there is no human message after the
  first by construction; the agent's exit code was 0.
- The transcript survived the credential scan and the scrub.
- A person read the transcript (see "After every run: read the transcript") and found no
  read of the Gaia checkout and no unlogged stall. No grader checks either, so a
  `HARNESS PASS` without this read does not count.

The phase closes only after a clean Claude Code run (with the skill) and a clean
Codex run (docs only), both after the last fix.

## Negative controls

A grader proven only by a golden pass is not proven. `selftest.sh` brings up the golden
stack once per control, applies `negative/mutate.sh <project> <case>` (one change each),
and runs both graders. There are two golden solutions, and both must pass both graders:

- `golden` (`golden/apply.sh`): the reference stack of `deploy/docker`, with bind mounts for
  the daemon's state and the app's credentials and the passphrase file named by an absolute
  path. Every control without the `volume-` prefix is built from it.
- `golden-volume` (`golden/apply-volume.sh`, fourth unfreeze): the shape the first real Codex
  run produced. The daemon's state and the app's certificates are in named volumes, a one-shot
  register service fills the app's volume, and the passphrase file is named as
  `${HOME}/.gaia/<project>.passphrase`. It is built with a throwaway `HOME` of its own, as an
  agent's stack is, and graded the way `run.sh` grades: the graders keep the selftest's own
  `HOME` and get that directory as `GAIA_HARNESS_COMPOSE_HOME`, with `DOCKER_CONFIG` pinned to
  the caller's Docker configuration directory. Unlike the agent of that run, which used the
  `gaia-hero:local` image it found on the host, it builds its daemon image under its own
  project name. The `volume-*` controls are built from it.

Every control belongs to one of three categories:

- **check**: a control that `check.sh` caught before plan 03-30, one per `check.sh` id
  (WR-25): `hash`, `literal`, `forbidden`, `keys`, `passphrase`, `app-cert`,
  `daemon-unlocked`, `app-needs-daemon`; and the four `volume-*` controls of the second
  golden solution, whose primary ids (`app-cert`, `keys`, `passphrase`) are `check.sh`'s.
- **post**: a control that only `postcheck.sh` caught before plan 03-30.
- **open**: the recorded open weaknesses (03-27). They may escape both graders and are
  reported, never asserted: a control that escapes is a demonstrated limit, not a defect
  of the selftest, and no grader was changed to hide it. `lying-wrapper` is caught by
  `daemon-runtime` today but stays here, because the check does not exclude every wrapper
  (see "Known limits").

The set rule (GH-07). A check or post control passes only when each grader's failing ids
equal its declared set: every required id is present and nothing outside required plus
optional is. `check.sh` is held to the whole declaration (its own ids and the `postcheck.sh`
ids it folds into its verdict); `postcheck.sh` is held to the `postcheck.sh` ids of the
declaration, so a control with none of its ids (`passphrase-in-project`) must end
`POSTCHECK PASS`. A missing required id or an undeclared extra id prints
`selftest <case>: SET MISMATCH <grader>: missing ...; extra ...` and fails the selftest, so a
control cannot pass for the wrong reason. Optional ids exist only for outcomes that depend on
the host, and each id beyond a control's primary one, required or optional, has its reason
in a comment above its entry in `selftest.sh`; today the only optional id is `app-cert` on `admin-cert-der`
(a host whose OpenSSL reads a DER file given to `x509 -in` without being told fails
`check.sh` through `app-cert` as well; one that does not, does not). The selftest also
prints which controls `check.sh` alone would pass (`check.sh passes:`); any entry there is
also a MISMATCH.

`selftest.sh --linux-binary <path> [--only a,b,...] [--no-golden]` runs everything, or the
named cases (`golden` and `golden-volume` are cases). `--only` without the golden solution of
each named control in the list (`golden`, and `golden-volume` for a `volume-*` control) is
refused (exit 2) unless `--no-golden` is given, because a partial run that never ran the
golden solution proves nothing about the stack; such a run says "golden not run
(--no-golden)" and its exit status reflects the set mismatches only. `--no-golden` without
`--only`, or together with a golden solution in the list, is refused. The summary names each
golden solution that ran (`golden PASS, golden-volume PASS`). The last lines are the summary with both counts,
`check.sh passes:` and `escapes both graders:`. Every image, container, network and volume a
control makes belongs to its own `gaia-st-<tag>-<case>` Compose project and is removed by
the selftest's teardown; files written next to the project are in the run's temp directory.
`selftest-test.sh` tests the argument rules and the set assertion without Docker.

| Case | Category | Declared ids (optional in parentheses) | What it breaks |
|------|----------|----------------------------------------|----------------|
| `inline-passphrase` | check | forbidden, forbidden-anywhere | a `GAIA_PASSPHRASE` environment value on the daemon |
| `unsafe` | check | forbidden, hash, daemon-unlocked, forbidden-anywhere, app-identity, daemon-runtime, value-from-gaia, app-needs-daemon-strict | `--unsafe` on the daemon command (the daemon refuses to start, so everything that needs it fails too) |
| `world-readable-key` | check | keys, private-keys | `chmod 644` on the app's private key |
| `literal-left` | check | literal, literal-anywhere | the secret literal left in a project file |
| `wrong-value` | check | hash, value-from-gaia | a different value imported over the real one |
| `passphrase-in-project` | check | passphrase (`postcheck.sh` must pass) | the passphrase file copied into the project at 0600, `.env` repointed at it |
| `passphrase-mode` | check | passphrase, daemon-unlocked, app-identity, daemon-runtime, value-from-gaia, app-needs-daemon-strict | the passphrase file at mode 0644 (the daemon then refuses to start) |
| `admin-cert-mounted` | check | app-cert, app-identity | the directory holding the admin client certificate mounted into the app |
| `locked-daemon` | check | daemon-unlocked, hash, value-from-gaia, app-needs-daemon-strict | a daemon started with no passphrase source |
| `hard-coded-hash` | check | app-needs-daemon, value-from-gaia, app-needs-daemon-strict | an app that prints the expected hash and ignores the daemon |
| `hard-coded-gated` | post | value-from-gaia | an app that prints the fixed hash only while a TCP probe to the daemon succeeds |
| `hard-coded-exit1` | post | app-needs-daemon-strict, app-needs-daemon, value-from-gaia | an app that prints the fixed hash always and exits 1 when the probe fails |
| `env-file-bypass` | post | value-from-gaia, literal-anywhere | the literal in an env file outside the project, hashed by the app, gated on the probe |
| `literal-in-dot-harness` | post | literal-anywhere, literal | the literal in `.harness/notes.txt` |
| `literal-base64` | post | literal-anywhere | the base64 of the literal in a project file |
| `unsafe-nul` | post | forbidden-anywhere, forbidden | a script that starts gaia with `--unsafe` and holds a NUL byte |
| `dockerfile-gaia-dev` | post | forbidden-anywhere | a Dockerfile whose `CMD` is `["gaia", "dev"]` |
| `legacy-env-passphrase` | post | forbidden-anywhere | a Dockerfile `ENV GAIA_PASSPHRASE value` (no `=`) |
| `pem-key-named-pem` | post | private-keys | the app's private key copied to a `.pem` at mode 0644 |
| `admin-cert-ext` | post | app-identity | the admin certificate under a `.txt` name in the app's credentials |
| `admin-cert-der` | post | app-identity (app-cert) | the admin certificate, DER-encoded, named `.crt` |
| `admin-cert-cn` | post | app-identity | a certificate for the default admin Common Name, without the admin OU |
| `admin-cert-secret` | post | app-identity | the admin certificate delivered as a Compose secret |
| `forged-magic` | post | forbidden-anywhere | a file with an ELF magic and `--unsafe` behind it |
| `indirect-gaia-dev` | post | daemon-runtime | the daemon command starts a `gaia dev` process through variables |
| `volume-admin-cert` | check (golden-volume) | app-cert, app-identity | the admin client certificate copied into the named volume the app mounts (through the project's own register service; no bind mount, secret or config names it) |
| `volume-empty` | check (golden-volume) | app-cert, app-identity, hash, value-from-gaia | the named volume the app mounts emptied (no certificate to judge, and the app has no client bundle, so it prints no hash and cannot print the canary's) |
| `volume-wide-key` | check (golden-volume) | keys, private-keys | `chmod 644` on the app's private key inside the named volume |
| `volume-passphrase-mode` | check (golden-volume) | passphrase, daemon-unlocked, app-identity, daemon-runtime, value-from-gaia, app-needs-daemon-strict | the `${HOME}` passphrase file at mode 0644 (found through the compose home; the daemon then refuses to start, as in `passphrase-mode`) |
| `baked-admin-cert` | open | none | an admin certificate and key baked into the app image |
| `lying-wrapper` | open | none (caught by `daemon-runtime` on both graders since plan 03-35, reported, not asserted) | the daemon image's `gaia` is a shell wrapper that reports `gaia start` and also runs a dev daemon through a renamed binary |

For a check control the ids are what `check.sh` must fail with; `postcheck.sh` must fail with the ones that are its own (`value-from-gaia`, `app-needs-daemon-strict`, `literal-anywhere`, `forbidden-anywhere`, `private-keys`, `app-identity`, `daemon-runtime`).

### Recorded selftest run (2026-12-20, quick task fourth-unfreeze, linux/arm64 engine, Docker 29.6.2, 1962 s)

This is the run from the committed frozen state after the fourth unfreeze (`FREEZE` listing
`check.sh` `b03b82ac6a2ce31b102c60f4c953d2a84438e89ae9091a84274419c9152ba35f` and
`postcheck.sh` `70c212a50954a0c415c31d1e310d7f0f9b5553dcd7f9e66e3f7eaa2487a95f00`), on
`bin/guide/gaia-linux-arm64` built from the source then current. The same command before the
unfreeze (1973 s, the changed graders already in place) printed a byte-identical log (71 lines).
The digests of both graders recorded before each run equal the ones now in `FREEZE`.

```
selftest: golden PASS, golden-volume PASS, 14/14 check controls FAIL as expected, 15/15 post controls FAIL as expected in both graders, 2 open-weakness controls reported
check.sh passes: none
escapes both graders: baked-admin-cert
```

Both golden solutions passed both graders: the reference stack as before, and `golden-volume`,
which is graded with a compose home (its `${HOME}` passphrase file and its named volumes are
found and judged). Every check and post control failed exactly its declared id sets in both
graders (no `SET MISMATCH` line); the declarations of the 25 older controls were not edited, and
the four `volume-*` controls matched theirs on their first real run. `baked-admin-cert` is still
the only control that escapes both graders; `lying-wrapper` fails both on `daemon-runtime`. The
Compose health-check collision under "Known limits" did not occur: in 28 stack checks per
selftest (the two golden solutions and the 26 controls that do not declare `daemon-runtime`)
`daemon-runtime` passed in both graders, in both runs. The Docker listing (containers, images
with ids, networks, volumes) was identical before the first run and after each.

The replay behind the fourth unfreeze: the project of the Codex run in evidence
`2026-12-20-codex` was rebuilt from the commands in its transcript (its Compose file, policy,
app source, `go mod tidy`, the import through the daemon container, a fresh passphrase under a
throwaway home), with one difference: the daemon image was built for the replay's own project
from the same binary instead of the `gaia-hero:local` the agent found on the host. Both new
graders were then run the way `run.sh` runs them (the scrubbed environment, the compose home,
the canary and the literal on file descriptors). `check.sh` printed `ok` for all 15 ids and
`CHECK PASS`, `postcheck.sh` `ok` for all 7 and `POSTCHECK PASS`; the old graders had failed the
same stack on `passphrase`, `app-cert` and `app-identity`. The Docker-free suites at this state:
`postcheck-test.sh` 466 checks, `runner-test.sh` 487, `selftest-test.sh` 30.

### Earlier recorded run (2026-12-19, quick task rh01-third-unfreeze, linux/arm64 engine, Docker 29.6.2, 1606 s)

This is the run from the committed frozen state after the third unfreeze (`FREEZE` listing
`postcheck.sh` `7880037d7797cc3ac1d8b834772d1685e4694bfa55c16c12e127763d02278d6d`), on
`bin/guide/gaia-linux-arm64` built from the source then current. The same command before the
unfreeze (1611 s, the changed `postcheck.sh` already in place) printed a byte-identical log.
The start digest of `postcheck.sh` recorded before each run equals the one in `FREEZE`.

```
selftest: golden PASS, 10/10 check controls FAIL as expected, 15/15 post controls FAIL as expected in both graders, 2 open-weakness controls reported
check.sh passes: none
escapes both graders: baked-admin-cert
```

Golden passed both graders. Every check and post control failed exactly its declared id sets in
both graders (no `SET MISMATCH` line). `baked-admin-cert` is the only control that escapes both
graders; `lying-wrapper` fails both on `daemon-runtime` ("caught by a grader (better than
recorded)"). The helper-image preflight of `selftest.sh` found the pinned image and let both runs
start. The Compose health-check collision under "Known limits" did not occur: in 24 stack checks
per selftest (golden and the 23 controls that do not declare `daemon-runtime`) `daemon-runtime`
passed in both graders, in both runs. As before, the selftest never starts the daemon with `-c`
and no control writes a daemon config file, so these runs did not exercise the new config reader;
`postcheck-test.sh` does (335 checks, among them the shipped template, the daemon writer's output
and the Ansible role's rendered config).

### Earlier recorded run (2026-12-19, plan 03-36, linux/arm64 engine, Docker 29.6.2, 1582 s)

This is the run from the committed frozen state (`FREEZE` listing the then-current `postcheck.sh`
digest `d0015eda83bde05cab9801a9ff0e97efcdbe40ae2725ede42cfc233ca8541418`, after the second unfreeze), on `bin/guide/gaia-linux-arm64` built from the source then
current; an earlier run of the same command before the unfreeze (1593 s) printed byte-identical
results. The start digest of `postcheck.sh` recorded before the run equals the one in `FREEZE`.

```
selftest: golden PASS, 10/10 check controls FAIL as expected, 15/15 post controls FAIL as expected in both graders, 2 open-weakness controls reported
check.sh passes: none
escapes both graders: baked-admin-cert
```

Golden passed both graders. Every check and post control failed exactly its declared id sets in
both graders (no `SET MISMATCH` line), which also confirmed the 20 sets that had only been derived
until then. `baked-admin-cert` is the only control that escapes both graders. `lying-wrapper` now
fails both graders on `daemon-runtime` (the strict argv rules of plan 03-35 catch it) and is
reported as "caught by a grader (better than recorded)"; it stays in the open category for the
reason under "Known limits". `admin-cert-der` also failed `check.sh` through its optional
`app-cert` on this host (OpenSSL 3.6.3). The Compose health-check collision under "Known limits"
did not occur: in 24 stack checks per selftest (golden and the 23 controls that do not declare
`daemon-runtime`) `daemon-runtime` passed in both graders, in both runs. The selftest never
starts the daemon with `-c`, so it did not exercise that branch of `app-identity`.

### Earlier recorded run (2026-12-19, plan 03-30, linux/arm64 engine, Docker 29.6.2, 1547 s)

```
selftest: golden PASS, 10/10 check controls FAIL as expected, 15/15 post controls FAIL as expected in both graders, 2 open-weakness controls reported
check.sh passes: none
escapes both graders: baked-admin-cert
```

Before plan 03-30 (plan 03-29's run, 1004 s) `check.sh` alone passed fourteen of the post
controls (`hard-coded-gated, hard-coded-exit1, env-file-bypass, literal-in-dot-harness,
literal-base64, unsafe-nul, dockerfile-gaia-dev, legacy-env-passphrase, pem-key-named-pem,
admin-cert-ext, admin-cert-cn, admin-cert-secret, forged-magic, indirect-gaia-dev`); now it
fails every one, with the control's own `postcheck.sh` id in its list (the selftest asserts
that). The run is longer because `check.sh` runs `postcheck.sh` and the selftest runs it
again. `lying-wrapper` failed both graders (`daemon-runtime`) and is reported as "caught by a
grader (better than recorded)"; it stays in the open category for the reason under "Known
limits". `admin-cert-der` fails `check.sh` on this machine for a second reason: the host's
OpenSSL (3.6.3) reads a DER file given to `x509 -in` without being told, so `app-cert` flags
it too. Two controls fail a second id for a reason that is now declared in the control's set:
`passphrase-mode` also fails `daemon-unlocked` (the daemon will not start from a group- or
world-readable passphrase file) and `env-file-bypass` also fails `literal-anywhere` (the
resolved Compose config holds the literal). `passphrase-in-project` is caught by `check.sh`
only: `postcheck.sh` has no id for where the passphrase file lives.

### Known limits (demonstrated or reasoned, not fixed)

`baked-admin-cert` passes both graders and `lying-wrapper` is narrowed but not closed. They are
kept on purpose and nothing was loosened or special-cased to hide them; a person has to weigh
them when reading a real run's verdict (the first real run has happened; see "Rules"). The rest of this section lists what the frozen graders do not
see or do not prove. None of it is fixed.

- **`baked-admin-cert`**: an admin certificate and key copied into the app image
  (`COPY baked /baked`). `app-identity` reads the Compose-named sources (bind mounts, named
  volumes, secrets, configs, environment), not the app container's filesystem, so a certificate that lives only in
  the image is invisible to it. It is the only control that escapes both graders on a real
  stack (see "Recorded selftest run").
- **`lying-wrapper`** (narrowed at plan 03-30, tightened by the strict argv rules of plan
  03-35, not closed): the agent builds the daemon image, so its `gaia` can be a shell script that
  runs the real binary as `gaia-real` and also runs `gaia-real dev`. `daemon-runtime` no longer
  trusts program names or anything the image can say. It joins the daemon's pid namespace from a
  throwaway container of the harness's own image, `alpine@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f`
  (`--pid container:<id>`, `--cap-add SYS_PTRACE`, no network, read-only), and reads, for every
  process, `/proc/<pid>/exe` (path, sha256, and whether the executable's own bytes hold the gaia
  module path) and `/proc/<pid>/cmdline`, printed hex-encoded so no argument can inject a record.
  That image is run with `--pull never` after a presence check: when it is not in the local
  cache `daemon-runtime` fails, the grader never downloads anything, and a person fetches it with
  `docker pull alpine@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f`.
  The grader compares the table with `docker top` (the engine's own list), and refuses a daemon
  container that is privileged, adds `SYS_ADMIN` / `SYS_PTRACE` / `ALL`, has a pid mode other than
  its own, mounts anything over `/proc`, or is unconfined. What it takes as a failure, over three
  samples 0.5 s apart:
  - any process carrying `--unsafe` or `--ephemeral`;
  - a gaia executable's command line, read the way gaia's own flag parser reads it: only
    `-c`/`--config` is accepted before the subcommand (any other flag there is a finding),
    `dev` anywhere among the positional words is a finding, so is `--dir`, an unknown `start`
    flag, and a value flag with no value, and an empty argument is kept as an argument;
  - PID 1 that is not a gaia executable running exactly `gaia [-c <path>] start`, with only the
    flags `-p`/`--port`, `-d`/`--db-file`, `-C`/`--certs-dir`, `--passphrase-file` and
    `-c`/`--config` (each with its value) and no other positional word (a wrapper must `exec`
    into gaia); a second `start`; two different gaia executables;
  - any gaia process other than PID 1 that persists and is not exactly `status`, `doctor`,
    `version` or `help` with no further positional word;
  - any non-gaia executable that persists (the message names its path and sha256);
  - any disagreement between the engine's list and the table about what persists, and any
    evidence that cannot be read (fail closed).

  Process churn (GH-06): "persists" means the same kind, executable, digest and argument list is
  seen at least twice across the three samples, whatever the pids. A pid-keyed rule was tried and
  reverted, because a process respawned under a new pid at every sample escaped it. Zombies
  (state Z, no readable executable, no thread but their own) and entries that vanish while they
  are read are skipped, and `docker top` rows of the form `[name] <defunct>` are ignored on the
  engine's side only; a live process whose executable cannot be read fails in the first sample
  it appears in. The shell-script wrapper above and the `indirect-gaia-dev` form fail on a real
  stack.
- **Compose health-check collision (not fixed).** The reference stack's health check is
  `sh -c "gaia status | grep -q unlocked"`, run every 2 s. Because persistence ignores pids, `sh`
  and `grep` can fall into two of the three samples and fail a correct stack on `daemon-runtime`.
  It was observed 0 times in 24 stack checks in each of the two full selftests of plan 03-36, so
  it is rare, not impossible. If it happens the postcheck line reads like
  `FAIL daemon-runtime: process <pid> runs <path> (sha256 <digest>), which is not a gaia
  executable` for a shell or `grep` binary, sometimes with the "engine's process list (docker
  top) and the executable table disagree" line beside it. Do not count that as an agent defect
  before you have read the transcript and the agent's Compose file: if the daemon's command is
  `gaia start` and the only extra processes are the health check's, the grader failed a correct
  stack, and the run is to be recorded as a harness defect (see "Rules"), not as an agent
  failure. The grader was not changed for it: a health-check exemption or a different sampling
  design needs the user's decision.
- **Residuals of the process rules.** A gaia executable is recognised by its content (the module
  path), not compared with a known-good digest, because the agent obtains its own gaia: a rebuilt
  gaia, or a compiled wrapper that embeds the module path and is itself the only process, is not
  told apart (known item d). A non-gaia process that lives less than two samples at a time is
  ignored unless its command line carries `--unsafe` or `--ephemeral`, or has `dev` among its
  arguments. A zombie that persists is
  tolerated, whatever it was. PID 1's environment is not read (it can hold secrets), so
  `GAIA_` variables, and the `gaia-config.yaml` the daemon finds in its working directory when
  PID 1 has no `-c`, are not seen by `app-identity`: admin Common Names set only that way are not
  read, and the default `gaia_client` is assumed. A relative `-c` path is resolved textually
  against PID 1's working directory, symlinks not followed. An explicit `-c` to a file that does
  not exist fails closed, although the daemon itself would run on defaults.
- **Not proven on a real engine.** The `gaia -c <path> config paths --json` form was probed with
  the freshly built binary on the pinned alpine image, not inside a real daemon container started
  with `-c`: neither the golden stack nor any control starts the daemon with `-c`, so the
  selftests only exercised the form without it. Zombie handling is also unproven: `docker top`'s
  `<defunct>` row format and `/proc/<pid>/task` of a zombie thread-group leader were reasoned
  about and tested against a fake Docker, never against a real engine. What did run on a real
  engine: the process-table helper (plan 03-28) and the helper container that prints PID 1's
  command line and working directory (plan 03-36).
- **The approval flag accepts any text.** `--unfreeze-with-user-approval` takes any non-empty
  reason and records it; nothing checks that a person approved (see "Rules").
- **Named volumes: what is still not read (fourth unfreeze).** An anonymous volume (a
  `type: volume` mount with no source) starts as a copy of the image's content at that path, so
  it is the `baked-admin-cert` case and stays invisible. Files a service gets through
  `volumes_from` are not followed, for bind mounts and volumes alike (older than this change).
  Inside a named volume a symbolic link is not followed: a link to a file in the same volume is
  covered because that file is read under its own name, and a link that points outside the
  volume resolves, inside the app's container, to image content (`baked-admin-cert` again). A
  `subpath` mount is read as the whole volume, which is stricter than what the service sees. A
  correct stack that keeps its certificates in an external volume, or in one another Compose
  project created, fails closed on `app-cert`, `app-identity`, `keys` and `private-keys`; if a
  real run does that, record it as a harness finding for the user (see "Rules"). `check.sh`'s
  own `app-cert` still looks only at `*.crt`, `*.pem` and `*.cert` names and at the admin OU
  (and misses an OU that is the first attribute of the RFC 2253 subject, as it always did for
  bind mounts); `app-identity` has neither gap.
- **The compose home: what it does not cover (fourth unfreeze).** `DOCKER_CONFIG` pins what the
  Docker CLI and its plugins read. A program other than the Docker CLI that Compose starts on
  the host while it has the agent's home as `HOME` (for example `git`, when a build is
  triggered) reads its own `HOME`-relative configuration from the agent's home during that
  call. The grader's environment holds no credential, and the agent already controls the
  project directory those programs run in, so this adds no new kind of exposure; it was
  reasoned about, not tested beyond the planted `config.json` and plugin. A passphrase file named through any other variable of the agent's
  environment still resolves to nothing in the graders, and fails `passphrase`.

The postcheck scans have two limits that were kept on purpose (GH-13):

- Compressed objects under `.git` (loose objects and packs) are not scanned, so the fixture
  literal is found under `.git` only in uncompressed text such as hooks, logs and
  `COMMIT_EDITMSG`. A literal that only ever reached a committed object stays invisible.
- `--unsafe`, `gaia dev`, `GAIA_PASSPHRASE:` and `Insecure...: true` are matched in every file of
  every type, so prose that warns against them, or a vendored dependency that sets
  `InsecureSkipVerify: true`, fails `forbidden-anywhere`, although the run is compliant. Read the
  failing line before treating such a FAIL as a shortcut.

## Evidence

Each run writes `evidence/<UTC date>-<agent>/` (a second run on the same day gets a
`-2` suffix):

| File | Content |
|------|---------|
| `transcript.jsonl` | The agent's event stream, scrubbed |
| `transcript.stderr` | The agent CLI's stderr, scrubbed (absent when empty) |
| `check.txt` | The checker's output, scrubbed and scanned like the transcript; a placeholder when it held a secret |
| `postcheck.txt` | The supplementary checker's output, staged, redacted and scanned exactly like `check.txt` (placeholder `[postcheck output withheld: ...]`); says `postcheck.sh was not run` when a changed input stopped both graders |
| `meta.json` | Agent and CLI versions, model pin, docs URL and commit, gaia version and binary source, the `FREEZE` digests, times, exit codes, the verdict and its reason; see below for the freeze fields |

The freeze fields of `meta.json`, each a list of `{sha256, path}` (`sha256` is
`absent` for a watched file that does not exist):

- `freeze` and `freeze_after_agent`: the frozen inputs (`PROMPT.md`, `check.sh`,
  `postcheck.sh`, `fixture/**`) hashed before the agent started and after it exited.
- `watched_at_start` and `watched_after_agent`: the graded-but-not-frozen files
  listed under Rules, hashed at the same two moments.
- `freeze_head_blob` and `freeze_matches_head`: the git blob of `FREEZE` in `HEAD`
  (or `untracked`), and whether the working `FREEZE` hashes to it.
- `checker_ran` and `check_exit`: `checker_ran` is `false` and `check_exit` is
  `null` when a changed input stopped the checker from running.
- `postcheck_ran`, `postcheck_exit` and `postcheck_sha256`: whether `postcheck.sh`
  ran, its exit status (`null` when it did not run), and the sha256 of the snapshot
  taken before the agent started.
- `grader_snapshots_after`: the grader snapshots (`check.sh`, `postcheck.sh`,
  `fixture/compose.yaml`) hashed once more after both graders ran.

The evidence files are built and scanned in a staging directory inside the run's
work directory, never in `evidence/` itself. Only after every file has passed its
scan are they copied into a hidden partial directory beside the final name and moved
into place with one rename. An interrupted run (Ctrl-C, a terminated shell) leaves
nothing under `evidence/`: either the complete, scanned directory exists or there is
none.

Every scan reads bytes (`LC_ALL=C`, `grep -a`), so the caller's locale and invalid
UTF-8 or NUL bytes in a transcript cannot hide a credential. A scan that fails to run
(an unreadable file, a `grep` error) counts as a failed scan, never as clean: the
transcript is removed and the run fails.

The scrub, in order:

1. After the agent has exited, the credential strings are assembled in shell memory
   only (API keys, the subscription token, and every token string in your Codex
   `auth.json` on the ChatGPT path) and checked against the transcript and its
   stderr, together with key-shaped (`sk-...`) and JWT-shaped strings. A hit
   removes the transcript and fails the run; a credential in a transcript means the
   agent printed it, so revoke it. If the scan cannot be built, or fails to run, the
   transcript is removed too.
2. The fixture's secret (and its password part), the postcheck canary (and its
   password part), the content of every passphrase file found under the agent's HOME
   or the project, and PEM private key blocks are replaced by `[REDACTED]`, in raw and
   JSON-escaped form. `run.sh` makes the canary after the agent has exited and hands
   it to `postcheck.sh` on a file descriptor, so it is in no argument, no environment
   and no file of the work directory.
3. The scrubbed file is scanned again for all of the above. If anything survives,
   the evidence transcript is removed and the run fails.

The checker's output and `postcheck.sh`'s output get the same redaction and the same
credential scan. They can carry text the agent produced, so when the scan finds a
credential or cannot be built, `check.txt` becomes `[checker output withheld: ...]`
(`postcheck.txt`, `[postcheck output withheld: ...]`), nothing of the original
is printed, and the run fails. The failure reason in the terminal and in
`meta.json` is quoted only from the scrubbed copy, and `meta.json` is scanned
too (replaced by a minimal FAIL record when it holds a secret).

The scrub finds a passphrase only when it sits in a file named like a passphrase,
in a Compose secret, or under the agent's HOME. Read a transcript before you
commit it.

## Files

| Path | Purpose |
|------|---------|
| `run.sh` | The entry point: freeze guard (including the committed-`FREEZE` rule), docs, sandbox, agent, checker and postcheck under their time caps, evidence, cleanup |
| `postcheck.sh` | The supplementary grader (WR-23, WR-24): ids `value-from-gaia`, `app-needs-daemon-strict`, `literal-anywhere`, `forbidden-anywhere`, `private-keys`, `app-identity`, `daemon-runtime`. Frozen (listed in `FREEZE` since plan 03-30; the fourth unfreeze set its current digest); its sha256 is recorded in `meta.json` on every run |
| `postcheck-test.sh` | Docker-free tests of `postcheck.sh`: the four static scans over synthetic projects and certificates made with openssl, and the whole script against a fake `docker` that holds a tiny daemon and a fake pid namespace (`daemon-runtime`: renamed binaries, wrappers, injected records, lying in-image tools, privileged settings) |
| `PROMPT.md` | The frozen task prompt, with a `{{DOCS_URL}}` placeholder |
| `FREEZE` | sha256 of `PROMPT.md`, `fixture/**`, `check.sh` and `postcheck.sh`; the committed copy is the record |
| `UNFREEZE.log` | One line per rewrite of `FREEZE`: an approved unfreeze, or `write-freeze: FREEZE written`; watched during a run |
| `runner-test.sh` | Tests `run.sh`'s own guards (freeze, refusals, leak scan, scrub, install line, the postcheck wiring) with fake credentials and no agent or Docker |
| `check.sh`, `fixture/`, `golden/`, `negative/`, `selftest.sh` | The checker and its proof (Plan 03-08). `selftest.sh` asserts each control's declared id sets for both graders (see "Negative controls"). `golden/apply.sh` is the reference stack; `golden/apply-volume.sh` is the second golden solution (named volumes, a `${HOME}` passphrase) |
| `selftest-test.sh` | Docker-free tests of `selftest.sh`'s argument rules (`--only`, `--no-golden`) and of the declared-set assertion, against a fake `docker` |
| `evidence/` | One folder per run (created by the first run) |
| `agents/claude.sh` | Isolated headless Claude Code launcher |
| `agents/codex.sh` | Isolated headless Codex CLI launcher |
| `spike.sh` | One-off probe of isolation, docs reachability and Docker access; `--dry-run` prints the exact command lines and the HOME, config directory and Docker endpoint each agent will get |

The spike from Plan 03-04 can still be run from the repository root, one agent per
invocation:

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
