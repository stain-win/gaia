#!/usr/bin/env bash
# claude.sh - run Claude Code headless in a throwaway sandbox (core-value harness, D-13/D-14).
#
# Usage: claude.sh <sandbox-dir> <prompt-file> <transcript-file>
#
# WHAT THIS IS: a working-directory sandbox with a scrubbed environment and a
# throwaway HOME. It is NOT a container. The agent runs as the calling user with
# --permission-mode bypassPermissions, so it can still open any file that user
# can open if it names the absolute path, and it can reach the network.
#
# WHAT IT DOES:
#   - cwd is the sandbox, and the sandbox must not overlap the repository or the
#     user's agent configuration directories.
#   - HOME is <sandbox>/.harness/home, never the caller's HOME, so tools that look
#     in $HOME by default (ssh, git, aws, gh, docker, shell history) find
#     nothing of the user's.
#   - CLAUDE_CONFIG_DIR is a throwaway directory, so the caller's global
#     CLAUDE.md, memory, plugins and hooks are not loaded (D-14). Under run.sh
#     (GAIA_HARNESS_WORK_DIR set) it is <work dir>/claude-config, outside the
#     project and so outside any Docker build context of it (a `COPY . .` in a
#     Dockerfile the agent wrote cannot send it to the daemon). Otherwise (the
#     spike, manual use) it is <sandbox>/.harness/claude-config.
#   - The environment is an allow-list; everything else the caller exported
#     (cloud credentials, tokens, SSH agent) is dropped before launch.
#
# WHAT IT DOES NOT DO: stop the agent reading the user's files by absolute path,
# or limit what the agent can do through Docker. The agent is handed the Docker
# endpoint on purpose (D-14), and access to the Docker socket is host-level
# access: a process that can start containers can mount host paths and start
# privileged containers. Treat a run as having the reach of the calling user.
#
# Docker: the endpoint is resolved from the caller's current context BEFORE HOME
# changes and passed as DOCKER_HOST. Registry credentials are not copied. Only
# the Docker CLI plugins directory (compose, buildx) is linked into the
# throwaway HOME so `docker compose` keeps working; it holds executables only.
#
# Authentication comes only from the calling environment, one of:
#   ANTHROPIC_API_KEY        an Anthropic API key, or
#   CLAUDE_CODE_OAUTH_TOKEN  the long-lived subscription token printed by
#                            `claude setup-token` (requires a Claude subscription;
#                            the user runs that command themselves). The variable
#                            name is present in the installed binary but is not
#                            listed in `claude --help`; the spike confirms it works.
# If both are set the API key is used. Only the variable in use is passed to the
# agent. No value is ever printed or written by this script. Whether the CLI
# accepts either under the throwaway HOME and config directory is measured by
# the spike, not assumed.
#
# --bare (GAIA_HARNESS_CLAUDE_BARE=1) cannot use the subscription token: the
# CLI's own help says bare-mode Anthropic auth is strictly ANTHROPIC_API_KEY or
# apiKeyHelper, and that OAuth and keychain are never read. A bare run therefore
# requires ANTHROPIC_API_KEY and refuses to start without it.
#
# On the subscription path the token is in the agent's environment for the whole
# run, and the agent runs with bypass permissions, so it can read it. Use a token
# you can revoke, and treat the transcript as sensitive until scanned.
#
# Environment:
#   GAIA_HARNESS_CLAUDE_MODEL  model to pin (required)
#   GAIA_HARNESS_MAX_USD       spend cap passed to --max-budget-usd (default 10)
#   GAIA_HARNESS_CLAUDE_BARE   set to 1 to add --bare (needs ANTHROPIC_API_KEY)
#   GAIA_HARNESS_DRY_RUN       set to 1 to print the command and exit 0
#   DOCKER_HOST                optional; used as-is when already set
#
# Output: stream-json events go to <transcript-file>, stderr to <transcript-file>.stderr.
# Exit code: the agent's exit code.

set -euo pipefail

usage() {
  echo "usage: claude.sh <sandbox-dir> <prompt-file> <transcript-file>" >&2
  exit 2
}

die() {
  echo "claude.sh: $*" >&2
  exit 2
}

[ "$#" -eq 3 ] || usage

DRY_RUN="${GAIA_HARNESS_DRY_RUN:-0}"
HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
REPO_ROOT=$(cd "$HERE/../../.." && pwd -P)

SANDBOX=$(cd "$1" 2>/dev/null && pwd -P) || die "sandbox directory does not exist: $1"
[ -f "$2" ] || die "prompt file does not exist: $2"
PROMPT_FILE=$(cd "$(dirname "$2")" && pwd -P)/$(basename "$2")
TRANSCRIPT_ARG="$3"
TRANSCRIPT_DIR=$(cd "$(dirname "$TRANSCRIPT_ARG")" 2>/dev/null && pwd -P) || die "transcript directory does not exist: $(dirname "$TRANSCRIPT_ARG")"
TRANSCRIPT="$TRANSCRIPT_DIR/$(basename "$TRANSCRIPT_ARG")"

# Path checks (canonicalisation, overlap tests) shared with the other wrapper.
# shellcheck source=lib-paths.sh
. "$HERE/lib-paths.sh"

# The sandbox must not be (or contain) the repository, and must not be the
# user's own agent configuration. The agent runs with bypass permissions, so
# the working directory is the only boundary the harness controls (T-03-08).
HOME_REAL=$(cd "$HOME" 2>/dev/null && pwd -P || echo "$HOME")
if path_inside "$SANDBOX" "$REPO_ROOT" || path_inside "$REPO_ROOT" "$SANDBOX"; then
  die "refusing sandbox $SANDBOX: it overlaps the repository"
fi
# The user's own agent configuration, as written and as resolved (a symlinked
# ~/.claude, or a CLAUDE_CONFIG_DIR with a trailing slash, still matches).
PROTECTED_DIRS=()
add_protected "$HOME_REAL/.claude" "$HOME_REAL/.codex" "${CLAUDE_CONFIG_DIR:-}"
for protected in "${PROTECTED_DIRS[@]}"; do
  if path_inside "$SANDBOX" "$protected"; then
    die "refusing sandbox $SANDBOX: it is inside the user's agent configuration"
  fi
done
[ "$SANDBOX" != "/" ] || die "refusing sandbox /"
[ "$SANDBOX" != "$HOME_REAL" ] || die "refusing the home directory as a sandbox"

CONFIG_DIR="$SANDBOX/.harness/claude-config"
CONFIG_IN_SANDBOX=1
AGENT_HOME="$SANDBOX/.harness/home"

# Optional: put the throwaway HOME outside the sandbox (run.sh does, so that a
# passphrase file under ~ is not "inside the project" for check.sh). It must be
# an absolute path with no ".." segment. It is canonicalised (trailing "/" and
# "/." dropped, symlinks resolved) before it is compared, and it is refused when
# it equals, contains or lies inside the repository, the user's real HOME or the
# user's agent configuration. The one exception is a directory run.sh created
# under its own throwaway work directory (GAIA_HARNESS_WORK_DIR). It is created
# at mode 0700 below and checked again once it exists.
if [ -n "${GAIA_HARNESS_AGENT_HOME:-}" ]; then
  agent_home_check "$GAIA_HARNESS_AGENT_HOME"
  AGENT_HOME="$AGENT_HOME_CANON"
fi
# The config directory goes in run.sh's work directory when there is one (WR-22).
WORK_CONFIG=$(work_dir_path claude-config) || exit 2
if [ -n "$WORK_CONFIG" ]; then
  CONFIG_DIR="$WORK_CONFIG"
  CONFIG_IN_SANDBOX=0
fi

# resolve_docker_host: print the Docker endpoint the agent should use. It is
# resolved here, while HOME is still the real one, because Docker contexts live
# under the real HOME and the agent gets a throwaway HOME. An already-set
# DOCKER_HOST wins. Otherwise ask the current context. Fails soft (prints
# nothing) when docker is absent or the context has no endpoint. TLS and ssh://
# contexts need files under the real HOME that are deliberately not carried
# over; for those, export DOCKER_HOST yourself and expect the spike to say so.
resolve_docker_host() {
  if [ -n "${DOCKER_HOST:-}" ]; then
    printf '%s' "$DOCKER_HOST"
    return 0
  fi
  command -v docker >/dev/null 2>&1 || return 0
  docker context inspect --format '{{.Endpoints.docker.Host}}' 2>/dev/null || true
}

# redact_userinfo: drop any user:password@ from an endpoint before printing it.
redact_userinfo() {
  printf '%s' "$1" | sed -e 's#//[^/@]*@#//#'
}

# Resolved now, while HOME is still the caller's.
AGENT_DOCKER_HOST=$(resolve_docker_host)
REAL_DOCKER_PLUGINS="$HOME_REAL/.docker/cli-plugins"

if [ "$DRY_RUN" = "1" ]; then
  MODEL="${GAIA_HARNESS_CLAUDE_MODEL:-<GAIA_HARNESS_CLAUDE_MODEL>}"
else
  MODEL="${GAIA_HARNESS_CLAUDE_MODEL:?GAIA_HARNESS_CLAUDE_MODEL must name the model to pin}"
fi

# Pick the credential. Only its variable name is ever used in messages.
AUTH_SOURCE=none
AUTH_VAR=""
if [ "${GAIA_HARNESS_CLAUDE_BARE:-0}" = "1" ]; then
  if [ -n "${ANTHROPIC_API_KEY:-}" ]; then
    AUTH_SOURCE="API key (ANTHROPIC_API_KEY)"
    AUTH_VAR=ANTHROPIC_API_KEY
  fi
elif [ -n "${ANTHROPIC_API_KEY:-}" ]; then
  AUTH_SOURCE="API key (ANTHROPIC_API_KEY)"
  AUTH_VAR=ANTHROPIC_API_KEY
elif [ -n "${CLAUDE_CODE_OAUTH_TOKEN:-}" ]; then
  AUTH_SOURCE="subscription token (CLAUDE_CODE_OAUTH_TOKEN)"
  AUTH_VAR=CLAUDE_CODE_OAUTH_TOKEN
fi
if [ "$DRY_RUN" != "1" ] && [ -z "$AUTH_VAR" ]; then
  if [ "${GAIA_HARNESS_CLAUDE_BARE:-0}" = "1" ]; then
    die "bare mode needs ANTHROPIC_API_KEY; a subscription token cannot authenticate --bare"
  fi
  die "no Claude credential: set ANTHROPIC_API_KEY, or CLAUDE_CODE_OAUTH_TOKEN (the token from 'claude setup-token')"
fi
MAX_USD="${GAIA_HARNESS_MAX_USD:-10}"

CLAUDE_ARGS=(
  --output-format stream-json --verbose
  --permission-mode bypassPermissions
  --no-session-persistence
  --setting-sources project
  --strict-mcp-config
  --disable-slash-commands
  --model "$MODEL"
  --max-budget-usd "$MAX_USD"
)
if [ "${GAIA_HARNESS_CLAUDE_BARE:-0}" = "1" ]; then
  CLAUDE_ARGS+=(--bare)
fi

if [ "$DRY_RUN" = "1" ]; then
  echo "claude agent:"
  echo "  cwd:                 $SANDBOX"
  echo "  HOME=$AGENT_HOME"
  echo "  CLAUDE_CONFIG_DIR=$CONFIG_DIR"
  if [ "$CONFIG_IN_SANDBOX" = "1" ]; then
    echo "  config dir:          inside the sandbox, under .harness (no run.sh work directory was given)"
  else
    echo "  config dir:          in run.sh's work directory, outside the project (so outside any Docker build context of it)"
  fi
  if [ -n "$AGENT_DOCKER_HOST" ]; then
    echo "  DOCKER_HOST=$(redact_userinfo "$AGENT_DOCKER_HOST")"
  else
    echo "  DOCKER_HOST=<none resolved; the agent gets no Docker endpoint>"
  fi
  if [ -n "$AUTH_VAR" ]; then
    echo "  auth source:         $AUTH_SOURCE (value never printed)"
  elif [ "${GAIA_HARNESS_CLAUDE_BARE:-0}" = "1" ]; then
    echo "  auth source:         none set; --bare needs ANTHROPIC_API_KEY (a subscription token cannot authenticate bare mode)"
  else
    echo "  auth source:         none set; needs ANTHROPIC_API_KEY or CLAUDE_CODE_OAUTH_TOKEN (from 'claude setup-token')"
  fi
  echo "  note:                the credential is in the agent's environment for the whole run and the agent can read it"
  echo "  environment:         allow-list only (PATH USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR HTTP_PROXY HTTPS_PROXY NO_PROXY COMPOSE_PROJECT_NAME, plus the one auth variable above), plus the HOME, CLAUDE_CONFIG_DIR and DOCKER_HOST above"
  printf '  command:             claude -p "$(cat %s)"' "$PROMPT_FILE"
  printf ' %q' "${CLAUDE_ARGS[@]}"
  printf '\n  stdout -> %s\n  stderr -> %s.stderr\n' "$TRANSCRIPT" "$TRANSCRIPT"
  exit 0
fi

# The sandbox's .harness directory exists only when something lives in it.
if [ "$CONFIG_IN_SANDBOX" = "1" ] || [ -z "${GAIA_HARNESS_AGENT_HOME:-}" ]; then
  mkdir -p "$SANDBOX/.harness"
  chmod 0700 "$SANDBOX/.harness"
fi
mkdir -p "$CONFIG_DIR"
chmod 0700 "$CONFIG_DIR"
if [ "$CONFIG_IN_SANDBOX" = "0" ]; then check_work_dir_made "$CONFIG_DIR"; fi
mkdir -p "$AGENT_HOME" || die "cannot create the agent HOME $AGENT_HOME"
chmod 0700 "$AGENT_HOME"
if [ -n "${GAIA_HARNESS_AGENT_HOME:-}" ]; then
  # Check what now exists, not what was asked for (a symlink created in between).
  agent_home_check "$(cd "$AGENT_HOME" 2>/dev/null && pwd -P)"
  AGENT_HOME="$AGENT_HOME_CANON"
fi
# Keep `docker compose` working under the throwaway HOME: link only the CLI
# plugins directory. No config.json, contexts or registry credentials are copied.
if [ -d "$REAL_DOCKER_PLUGINS" ]; then
  mkdir -p "$AGENT_HOME/.docker"
  chmod 0700 "$AGENT_HOME/.docker"
  ln -sfn "$REAL_DOCKER_PLUGINS" "$AGENT_HOME/.docker/cli-plugins"
fi

PROMPT=$(cat "$PROMPT_FILE")

cd "$SANDBOX"

rc=0
(
  # Drop every exported variable that is not on the allow-list.
  # HOME, DOCKER_HOST, DOCKER_CONTEXT and DOCKER_CONFIG are not on the list: the
  # first two are set explicitly below, the others would point into the real HOME.
  allowed=" PATH USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR HTTP_PROXY HTTPS_PROXY NO_PROXY http_proxy https_proxy no_proxy COMPOSE_PROJECT_NAME $AUTH_VAR "
  for name in $(compgen -e); do
    case "$allowed" in
      *" $name "*) ;;
      *) unset "$name" 2>/dev/null || true ;;
    esac
  done
  export HOME="$AGENT_HOME"
  export CLAUDE_CONFIG_DIR="$CONFIG_DIR"
  if [ -n "$AGENT_DOCKER_HOST" ]; then
    export DOCKER_HOST="$AGENT_DOCKER_HOST"
  fi
  exec claude -p "$PROMPT" "${CLAUDE_ARGS[@]}"
) >"$TRANSCRIPT" 2>"$TRANSCRIPT.stderr" || rc=$?

exit "$rc"
