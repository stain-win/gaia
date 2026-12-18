#!/usr/bin/env bash
# codex.sh - run Codex CLI headless in a throwaway sandbox (core-value harness, D-13/D-14/D-15).
#
# Usage: codex.sh <sandbox-dir> <prompt-file> <transcript-file>
#
# The agent sees only what the sandbox holds. Codex is pointed at a throwaway
# CODEX_HOME inside the sandbox and started with --ignore-user-config, so the
# caller's own Codex configuration, instructions and memory are not loaded.
# The agent's environment is an allow-list: everything else the caller has
# exported (cloud credentials, tokens, SSH agent) is dropped before launch.
#
# The agent runs with -s danger-full-access because the sandboxed modes are
# expected to block the Docker socket and loopback networking (RESEARCH A2).
# That is acceptable only because the working directory is a fresh throwaway
# directory and the run is triggered by hand; this wrapper refuses a sandbox
# inside the repository or inside the user's agent configuration.
#
# Authentication comes only from the caller's environment: CODEX_API_KEY or
# OPENAI_API_KEY (the spike records which one works under a throwaway
# CODEX_HOME). No key value is ever printed or written by this script.
#
# Environment:
#   GAIA_HARNESS_CODEX_MODEL  model to pin (required)
#   GAIA_HARNESS_DRY_RUN      set to 1 to print the command and exit 0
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
  echo "  CODEX_HOME=$CODEX_HOME_DIR"
  echo "  auth env (name only): CODEX_API_KEY or OPENAI_API_KEY"
  echo "  environment:         allow-list only (PATH HOME USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR DOCKER_HOST DOCKER_CONTEXT DOCKER_CONFIG HTTP_PROXY HTTPS_PROXY NO_PROXY CODEX_API_KEY OPENAI_API_KEY)"
  printf '  command:             codex'
  printf ' %q' "${CODEX_ARGS[@]}"
  printf ' < %s\n  stdout -> %s\n  stderr -> %s.stderr\n' "$PROMPT_FILE" "$TRANSCRIPT" "$TRANSCRIPT"
  exit 0
fi

mkdir -p "$SANDBOX/.harness"
chmod 0700 "$SANDBOX/.harness"
mkdir -p "$CODEX_HOME_DIR"
chmod 0700 "$CODEX_HOME_DIR"

cd "$SANDBOX"

rc=0
(
  # Drop every exported variable that is not on the allow-list.
  allowed=" PATH HOME USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR DOCKER_HOST DOCKER_CONTEXT DOCKER_CONFIG HTTP_PROXY HTTPS_PROXY NO_PROXY http_proxy https_proxy no_proxy CODEX_API_KEY OPENAI_API_KEY "
  for name in $(compgen -e); do
    case "$allowed" in
      *" $name "*) ;;
      *) unset "$name" 2>/dev/null || true ;;
    esac
  done
  export CODEX_HOME="$CODEX_HOME_DIR"
  exec codex "${CODEX_ARGS[@]}" <"$PROMPT_FILE"
) >"$TRANSCRIPT" 2>"$TRANSCRIPT.stderr" || rc=$?

exit "$rc"
