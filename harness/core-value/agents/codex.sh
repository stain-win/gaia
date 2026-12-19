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
#   - CODEX_HOME is a throwaway directory and --ignore-user-config is passed, so
#     the caller's own Codex configuration, instructions and memory are not
#     loaded. Under run.sh (GAIA_HARNESS_WORK_DIR set) CODEX_HOME is
#     <work dir>/codex-home, outside the project and so outside any Docker build
#     context of it: a `COPY . .` in a Dockerfile the agent wrote cannot send the
#     auth.json copy to the daemon. Otherwise (the spike, manual use) it is
#     <sandbox>/.harness/codex-home.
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
# Authentication is one of two explicit choices, never a default copy:
#   API key        CODEX_API_KEY or OPENAI_API_KEY in the calling environment.
#   ChatGPT login  GAIA_HARNESS_CODEX_AUTH=chatgpt. The wrapper copies ONE file,
#                  auth.json, from the caller's real Codex home (CODEX_HOME if
#                  set, otherwise ~/.codex) into the throwaway CODEX_HOME at mode
#                  0600. Nothing else from that directory is copied (no config,
#                  history, sessions or memories). The API-key variables are not
#                  passed on this path, so the run measures the login alone.
# No credential value is ever printed. Whether the CLI accepts either under the
# throwaway HOME and CODEX_HOME is measured by the spike, not assumed.
#
# ChatGPT-login path, plainly: for the duration of the run a credential file sits
# inside a sandbox that a full-access agent can read, and can send anywhere it
# can reach. The copy is removed when this wrapper exits (success, failure, and
# on INT/TERM/HUP; a SIGKILL cannot be trapped, and the spike also deletes the
# sandbox). Codex may refresh the token and rewrite its copy. The refreshed copy
# is DISCARDED and never written back: writing back could clobber a newer login
# made elsewhere, and discarding cannot damage the real file. The cost is that
# if refresh-token rotation invalidates the original, the real login may need
# `codex login` again. The wrapper compares a checksum of the copy before and
# after the run and prints a notice when Codex rewrote it. Whether rotation
# actually invalidates the original is NOT known from here.
#
# Environment:
#   GAIA_HARNESS_CODEX_MODEL  model to pin (required)
#   GAIA_HARNESS_CODEX_AUTH   set to chatgpt to use the caller's ChatGPT login
#                             (explicit opt-in; see above). Unset: API key only.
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

# Path checks (canonicalisation, overlap tests) shared with the other wrapper.
# shellcheck source=lib-paths.sh
. "$HERE/lib-paths.sh"

# The sandbox must not be (or contain) the repository, and must not be the
# user's own agent configuration. The agent runs with full access, so the
# working directory is the only boundary the harness controls (T-03-08).
HOME_REAL=$(cd "$HOME" 2>/dev/null && pwd -P || echo "$HOME")
if path_inside "$SANDBOX" "$REPO_ROOT" || path_inside "$REPO_ROOT" "$SANDBOX"; then
  die "refusing sandbox $SANDBOX: it overlaps the repository"
fi
REAL_CODEX_HOME="${CODEX_HOME:-$HOME_REAL/.codex}"
# The user's own agent configuration, as written and as resolved (a symlinked
# ~/.codex, or a CODEX_HOME with a trailing slash, still matches).
PROTECTED_DIRS=()
add_protected "$HOME_REAL/.claude" "$HOME_REAL/.codex" "$REAL_CODEX_HOME"
for protected in "${PROTECTED_DIRS[@]}"; do
  if path_inside "$SANDBOX" "$protected"; then
    die "refusing sandbox $SANDBOX: it is inside the user's agent configuration"
  fi
done
[ "$SANDBOX" != "/" ] || die "refusing sandbox /"
[ "$SANDBOX" != "$HOME_REAL" ] || die "refusing the home directory as a sandbox"

CODEX_HOME_DIR="$SANDBOX/.harness/codex-home"
CODEX_HOME_IN_SANDBOX=1
AGENT_HOME="$SANDBOX/.harness/home"

# Optional: put the throwaway HOME outside the sandbox (run.sh does, so that a
# passphrase file under ~ is not "inside the project" for check.sh). It must be
# an absolute path with no ".." segment. It is canonicalised (trailing "/" and
# "/." dropped, symlinks resolved) before it is compared, and it is refused when
# it equals, contains or lies inside the repository, the user's real HOME, the
# user's agent configuration or the real Codex home. The one exception is a
# directory run.sh created under its own throwaway work directory
# (GAIA_HARNESS_WORK_DIR). It is created at mode 0700 below and checked again
# once it exists.
if [ -n "${GAIA_HARNESS_AGENT_HOME:-}" ]; then
  agent_home_check "$GAIA_HARNESS_AGENT_HOME"
  AGENT_HOME="$AGENT_HOME_CANON"
fi
# CODEX_HOME goes in run.sh's work directory when there is one (WR-22).
WORK_CODEX_HOME=$(work_dir_path codex-home) || exit 2
if [ -n "$WORK_CODEX_HOME" ]; then
  CODEX_HOME_DIR="$WORK_CODEX_HOME"
  CODEX_HOME_IN_SANDBOX=0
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
  MODEL="${GAIA_HARNESS_CODEX_MODEL:-<GAIA_HARNESS_CODEX_MODEL>}"
else
  MODEL="${GAIA_HARNESS_CODEX_MODEL:?GAIA_HARNESS_CODEX_MODEL must name the model to pin}"
fi

# Pick the credential. Only names are ever used in messages.
AUTH_MODE=api-key
case "${GAIA_HARNESS_CODEX_AUTH:-}" in
  "") ;;
  chatgpt) AUTH_MODE=chatgpt ;;
  *) die "GAIA_HARNESS_CODEX_AUTH must be unset or 'chatgpt'" ;;
esac
REAL_AUTH_FILE="$REAL_CODEX_HOME/auth.json"
AUTH_COPY="$CODEX_HOME_DIR/auth.json"
if [ "$DRY_RUN" != "1" ]; then
  if [ "$AUTH_MODE" = "chatgpt" ]; then
    [ -f "$REAL_AUTH_FILE" ] && [ ! -L "$REAL_AUTH_FILE" ] || die "GAIA_HARNESS_CODEX_AUTH=chatgpt but there is no regular auth.json in the Codex home; run 'codex login' first"
  elif [ -z "${CODEX_API_KEY:-}" ] && [ -z "${OPENAI_API_KEY:-}" ]; then
    die "no Codex credential: set CODEX_API_KEY or OPENAI_API_KEY, or set GAIA_HARNESS_CODEX_AUTH=chatgpt to use your ChatGPT login"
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
  if [ "$CODEX_HOME_IN_SANDBOX" = "1" ]; then
    echo "  codex home:          inside the sandbox, under .harness (no run.sh work directory was given)"
  else
    echo "  codex home:          in run.sh's work directory, outside the project (so outside any Docker build context of it)"
  fi
  if [ -n "$AGENT_DOCKER_HOST" ]; then
    echo "  DOCKER_HOST=$(redact_userinfo "$AGENT_DOCKER_HOST")"
  else
    echo "  DOCKER_HOST=<none resolved; the agent gets no Docker endpoint>"
  fi
  if [ "$AUTH_MODE" = "chatgpt" ]; then
    echo "  auth source:         ChatGPT login: auth.json (only that file) copied from the caller's Codex home to $AUTH_COPY, mode 0600, removed on exit"
    echo "  WARNING:             on this path a credential file sits where the full-access agent can read it by its absolute path, for the whole run"
    echo "  refreshed token:     if Codex rewrites the copy it is discarded, never written back to the real login"
    echo "  environment:         allow-list only (PATH USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR HTTP_PROXY HTTPS_PROXY NO_PROXY), plus the HOME, CODEX_HOME and DOCKER_HOST above; no API key variable is passed"
  else
    echo "  auth source:         API key from the environment (CODEX_API_KEY or OPENAI_API_KEY; values never printed); no login file is copied"
    echo "  environment:         allow-list only (PATH USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR HTTP_PROXY HTTPS_PROXY NO_PROXY CODEX_API_KEY OPENAI_API_KEY), plus the HOME, CODEX_HOME and DOCKER_HOST above"
  fi
  printf '  command:             codex'
  printf ' %q' "${CODEX_ARGS[@]}"
  printf ' < %s\n  stdout -> %s\n  stderr -> %s.stderr\n' "$PROMPT_FILE" "$TRANSCRIPT" "$TRANSCRIPT"
  exit 0
fi

# The sandbox's .harness directory exists only when something lives in it.
if [ "$CODEX_HOME_IN_SANDBOX" = "1" ] || [ -z "${GAIA_HARNESS_AGENT_HOME:-}" ]; then
  mkdir -p "$SANDBOX/.harness"
  chmod 0700 "$SANDBOX/.harness"
fi
mkdir -p "$CODEX_HOME_DIR"
chmod 0700 "$CODEX_HOME_DIR"
if [ "$CODEX_HOME_IN_SANDBOX" = "0" ]; then check_work_dir_made "$CODEX_HOME_DIR"; fi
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

# Credential copy (chatgpt path only), with cleanup guaranteed by trap.
AUTH_SUM_BEFORE=""
checksum() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | cut -d' ' -f1
  elif command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  fi
}
cleanup_auth() {
  if [ "$AUTH_MODE" = "chatgpt" ] && [ -e "$AUTH_COPY" ]; then
    if [ -n "$AUTH_SUM_BEFORE" ] && [ "$(checksum "$AUTH_COPY")" != "$AUTH_SUM_BEFORE" ]; then
      echo "codex.sh: notice: Codex rewrote its copy of the login during the run (token refresh). The copy was discarded and NOT written back. If 'codex login status' now reports logged out, run 'codex login' again." >&2
    fi
    rm -f "$AUTH_COPY"
  fi
}
if [ "$AUTH_MODE" = "chatgpt" ]; then
  trap cleanup_auth EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM HUP
  if [ "$CODEX_HOME_IN_SANDBOX" = "1" ]; then
    echo "codex.sh: WARNING: a copy of your Codex login (auth.json) sits in the sandbox for this run; the agent can read it. It is removed when the run ends." >&2
  else
    echo "codex.sh: WARNING: a copy of your Codex login (auth.json) sits in run.sh's work directory, outside the project, for this run; the agent can still read it by its absolute path. It is removed when the run ends." >&2
  fi
  ( umask 077; cp "$REAL_AUTH_FILE" "$AUTH_COPY" )
  chmod 0600 "$AUTH_COPY"
  AUTH_SUM_BEFORE=$(checksum "$AUTH_COPY")
fi

cd "$SANDBOX"

if [ "$AUTH_MODE" = "chatgpt" ]; then
  AUTH_ALLOWED=""
else
  AUTH_ALLOWED="CODEX_API_KEY OPENAI_API_KEY"
fi

rc=0
(
  # Drop every exported variable that is not on the allow-list.
  # HOME, DOCKER_HOST, DOCKER_CONTEXT and DOCKER_CONFIG are not on the list: the
  # first two are set explicitly below, the others would point into the real HOME.
  allowed=" PATH USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR HTTP_PROXY HTTPS_PROXY NO_PROXY http_proxy https_proxy no_proxy COMPOSE_PROJECT_NAME $AUTH_ALLOWED "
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
