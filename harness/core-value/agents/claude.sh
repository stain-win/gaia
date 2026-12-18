#!/usr/bin/env bash
# claude.sh - run Claude Code headless in a throwaway sandbox (core-value harness, D-13/D-14).
#
# Usage: claude.sh <sandbox-dir> <prompt-file> <transcript-file>
#
# The agent sees only what the sandbox holds. Claude Code is pointed at a
# throwaway config directory (CLAUDE_CONFIG_DIR) inside the sandbox, so the
# caller's global CLAUDE.md, memory, plugins and hooks are not loaded (D-14).
# The agent's environment is an allow-list: everything else the caller has
# exported (cloud credentials, tokens, SSH agent) is dropped before launch.
#
# Authentication comes only from ANTHROPIC_API_KEY in the caller's environment.
# No key value is ever printed or written by this script.
#
# Environment:
#   GAIA_HARNESS_CLAUDE_MODEL  model to pin (required)
#   GAIA_HARNESS_MAX_USD       spend cap passed to --max-budget-usd (default 10)
#   GAIA_HARNESS_CLAUDE_BARE   set to 1 to add --bare (the spike decides)
#   GAIA_HARNESS_DRY_RUN       set to 1 to print the command and exit 0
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

# path_inside <path> <dir>: true when <path> is <dir> or lies below it.
path_inside() {
  case "$1/" in
    "$2"/*) return 0 ;;
    *) return 1 ;;
  esac
}

# The sandbox must not be (or contain) the repository, and must not be the
# user's own agent configuration. The agent runs with bypass permissions, so
# the working directory is the only boundary the harness controls (T-03-08).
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

CONFIG_DIR="$SANDBOX/.harness/claude-config"

if [ "$DRY_RUN" = "1" ]; then
  MODEL="${GAIA_HARNESS_CLAUDE_MODEL:-<GAIA_HARNESS_CLAUDE_MODEL>}"
else
  MODEL="${GAIA_HARNESS_CLAUDE_MODEL:?GAIA_HARNESS_CLAUDE_MODEL must name the model to pin}"
  : "${ANTHROPIC_API_KEY:?ANTHROPIC_API_KEY must be set in the calling environment}"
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
  echo "  CLAUDE_CONFIG_DIR=$CONFIG_DIR"
  echo "  auth env (name only): ANTHROPIC_API_KEY"
  echo "  environment:         allow-list only (PATH HOME USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR DOCKER_HOST DOCKER_CONTEXT DOCKER_CONFIG HTTP_PROXY HTTPS_PROXY NO_PROXY ANTHROPIC_API_KEY)"
  printf '  command:             claude -p "$(cat %s)"' "$PROMPT_FILE"
  printf ' %q' "${CLAUDE_ARGS[@]}"
  printf '\n  stdout -> %s\n  stderr -> %s.stderr\n' "$TRANSCRIPT" "$TRANSCRIPT"
  exit 0
fi

mkdir -p "$SANDBOX/.harness"
chmod 0700 "$SANDBOX/.harness"
mkdir -p "$CONFIG_DIR"
chmod 0700 "$CONFIG_DIR"

PROMPT=$(cat "$PROMPT_FILE")

cd "$SANDBOX"

rc=0
(
  # Drop every exported variable that is not on the allow-list.
  allowed=" PATH HOME USER LOGNAME SHELL TERM LANG LC_ALL TMPDIR DOCKER_HOST DOCKER_CONTEXT DOCKER_CONFIG HTTP_PROXY HTTPS_PROXY NO_PROXY http_proxy https_proxy no_proxy ANTHROPIC_API_KEY "
  for name in $(compgen -e); do
    case "$allowed" in
      *" $name "*) ;;
      *) unset "$name" 2>/dev/null || true ;;
    esac
  done
  export CLAUDE_CONFIG_DIR="$CONFIG_DIR"
  exec claude -p "$PROMPT" "${CLAUDE_ARGS[@]}"
) >"$TRANSCRIPT" 2>"$TRANSCRIPT.stderr" || rc=$?

exit "$rc"
