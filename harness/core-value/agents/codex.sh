#!/usr/bin/env bash
# codex.sh - run Codex CLI headless in a throwaway sandbox (core-value harness, D-13/D-14/D-15).
#
# Usage: codex.sh <sandbox-dir> <prompt-file> <transcript-file>
#
# WHAT THIS IS: a working-directory sandbox with a scrubbed environment and a
# throwaway HOME. It is NOT a container. The agent runs as the calling user with
# -s danger-full-access (the sandboxed modes are expected to block the Docker
# socket and loopback networking, RESEARCH A2), so it can still open any file
# that user can open if it names the absolute path, and it can reach the network.
#
# WHAT IT DOES:
#   - cwd is the sandbox (-C), and the sandbox must not overlap the repository or
#     the user's agent configuration directories.
#   - HOME is <sandbox>/.harness/home, never the caller's HOME, so tools that look
#     in $HOME by default (ssh, git, aws, gh, docker, shell history) find
#     nothing of the user's.
#   - CODEX_HOME is <sandbox>/.harness/codex-home and --ignore-user-config is
#     passed, so the caller's own Codex configuration, instructions and memory
#     are not loaded.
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
# Authentication comes only from the calling environment: CODEX_API_KEY or
# OPENAI_API_KEY. No key value is ever printed or written by this script.
# Whether the CLI accepts that key under the throwaway HOME and CODEX_HOME is
# measured by the spike (which variable works is recorded there), not assumed.
#
# Environment:
#   GAIA_HARNESS_CODEX_MODEL  model to pin (required)
#   GAIA_HARNESS_DRY_RUN      set to 1 to print the command and exit 0
#   DOCKER_HOST               optional; used as-is when already set
#
# Output: JSON events go to <transcript-file>, stderr to <transcript-file>.stderr.
# Exit code: the agent's exit code.

set -euo pipefail

usage() {
  echo "usage: codex.sh <sandbox-dir> <prompt-file> <transcript-file>" >&2
  exit 2
}

die() {
  echo "codex.sh: $*" >&2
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

# path_inside <path> <dir>: true when <path> is <dir> or lies below it.
path_inside() {
  case "$1/" in
    "$2"/*) return 0 ;;
    *) return 1 ;;
  esac
}

# The sandbox must not be (or contain) the repository, and must not be the
# user's own agent configuration. The agent runs with full access, so the
# working directory is the only boundary the harness controls (T-03-08).
HOME_REAL=$(cd "$HOME" 2>/dev/null && pwd -P || echo "$HOME")
if path_inside "$SANDBOX" "$REPO_ROOT" || path_inside "$REPO_ROOT" "$SANDBOX"; then
  die "refusing sandbox $SANDBOX: it overlaps the repository"
fi
for protected in "$HOME_REAL/.claude" "$HOME_REAL/.codex"; do
  if path_inside "$SANDBOX" "$protected"; then
    die "refusing sandbox $SANDBOX: it is inside the user's agent configuration"
  fi
done
[ "$SANDBOX" != "/" ] || die "refusing sandbox /"
[ "$SANDBOX" != "$HOME_REAL" ] || die "refusing the home directory as a sandbox"

CODEX_HOME_DIR="$SANDBOX/.harness/codex-home"
AGENT_HOME="$SANDBOX/.harness/home"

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
  MODEL="${GAIA_HARNESS_CODEX_MODEL:-<GAIA_HARNESS_CODEX_MODEL>}"
else
  MODEL="${GAIA_HARNESS_CODEX_MODEL:?GAIA_HARNESS_CODEX_MODEL must name the model to pin}"
  if [ -z "${CODEX_API_KEY:-}" ] && [ -z "${OPENAI_API_KEY:-}" ]; then
    die "set CODEX_API_KEY or OPENAI_API_KEY in the caller's environment"
  fi
fi

# --skip-git-repo-check: the throwaway sandbox is deliberately not a git
# repository, and codex exec refuses to run outside one without this flag.
CODEX_ARGS=(
  exec
  -C "$SANDBOX"
  -s danger-full-access
  --ignore-user-config
  --ephemeral
  --skip-git-repo-check
  --json
  -m "$MODEL"
  -
)

if [ "$DRY_RUN" = "1" ]; then
  echo "codex agent:"
  echo "  cwd:                 $SANDBOX"
  echo "  HOME=$AGENT_HOME"
  echo "  CODEX_HOME=$CODEX_HOME_DIR"
  if [ -n "$AGENT_DOCKER_HOST" ]; then
    echo "  DOCKER_HOST=$(redact_userinfo "$AGENT_DOCKER_HOST")"
  else
    echo "  DOCKER_HOST=<none resolved; the agent gets no Docker endpoint>"
  fi
  echo "  auth env (name only): CODEX_API_KEY or OPENAI_API_KEY"
  echo "  environment:         allow-list only (PATH USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR HTTP_PROXY HTTPS_PROXY NO_PROXY CODEX_API_KEY OPENAI_API_KEY), plus the HOME, CODEX_HOME and DOCKER_HOST above"
  printf '  command:             codex'
  printf ' %q' "${CODEX_ARGS[@]}"
  printf ' < %s\n  stdout -> %s\n  stderr -> %s.stderr\n' "$PROMPT_FILE" "$TRANSCRIPT" "$TRANSCRIPT"
  exit 0
fi

mkdir -p "$SANDBOX/.harness"
chmod 0700 "$SANDBOX/.harness"
mkdir -p "$CODEX_HOME_DIR"
chmod 0700 "$CODEX_HOME_DIR"
mkdir -p "$AGENT_HOME"
chmod 0700 "$AGENT_HOME"
# Keep `docker compose` working under the throwaway HOME: link only the CLI
# plugins directory. No config.json, contexts or registry credentials are copied.
if [ -d "$REAL_DOCKER_PLUGINS" ]; then
  mkdir -p "$AGENT_HOME/.docker"
  chmod 0700 "$AGENT_HOME/.docker"
  ln -sfn "$REAL_DOCKER_PLUGINS" "$AGENT_HOME/.docker/cli-plugins"
fi

cd "$SANDBOX"

rc=0
(
  # Drop every exported variable that is not on the allow-list.
  # HOME, DOCKER_HOST, DOCKER_CONTEXT and DOCKER_CONFIG are not on the list: the
  # first two are set explicitly below, the others would point into the real HOME.
  allowed=" PATH USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR HTTP_PROXY HTTPS_PROXY NO_PROXY http_proxy https_proxy no_proxy CODEX_API_KEY OPENAI_API_KEY "
  for name in $(compgen -e); do
    case "$allowed" in
      *" $name "*) ;;
      *) unset "$name" 2>/dev/null || true ;;
    esac
  done
  export HOME="$AGENT_HOME"
  export CODEX_HOME="$CODEX_HOME_DIR"
  if [ -n "$AGENT_DOCKER_HOST" ]; then
    export DOCKER_HOST="$AGENT_DOCKER_HOST"
  fi
  exec codex "${CODEX_ARGS[@]}" <"$PROMPT_FILE"
) >"$TRANSCRIPT" 2>"$TRANSCRIPT.stderr" || rc=$?

exit "$rc"
