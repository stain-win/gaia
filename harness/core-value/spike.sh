#!/usr/bin/env bash
# spike.sh - one-off probe of the core-value harness assumptions (RESEARCH A1-A3).
#
# Usage: spike.sh [--dry-run] [--agent claude|codex]
#
# For each agent this runs the isolated wrapper in a fresh throwaway sandbox
# with a read-only probe prompt that asks the agent to:
#   (a) fetch <docs host>/llms.txt and print its first line,
#   (b) run `docker version` and `docker compose version` and print both,
#   (c) list every instruction or memory file it loaded besides the prompt.
# It then prints one table: agent, exit code, whether the llms.txt first line,
# the Docker server version and the Compose version were found, and the
# transcript path. The wrappers give the agent a throwaway HOME and an explicit
# DOCKER_HOST, so (b) is also the check that Docker still works under that.
#
# The spike spends model tokens and needs the caller's own API keys, so it is
# run by hand and never from CI (D-13). Keys are read from the caller's
# environment only; no key value is printed, and transcripts are scanned for
# key-shaped strings and removed if one is found.
#
# --dry-run prints the exact wrapper invocations and environment variable
# names (never values) and exits 0 without starting anything or spending
# tokens.
#
# Environment (names only; values are never echoed):
#   ANTHROPIC_API_KEY          Claude authentication: an API key, or
#   CLAUDE_CODE_OAUTH_TOKEN    the subscription token from `claude setup-token`
#                              (the user runs that themselves; bare mode needs the API key)
#   CODEX_API_KEY / OPENAI_API_KEY  Codex authentication by API key, or
#   GAIA_HARNESS_CODEX_AUTH=chatgpt  use the caller's ChatGPT login: the wrapper
#                              copies auth.json into the sandbox for the run (see
#                              agents/codex.sh for what that exposes)
#   GAIA_HARNESS_CLAUDE_MODEL  Claude model to pin
#   GAIA_HARNESS_CODEX_MODEL   Codex model to pin
#   GAIA_HARNESS_MAX_USD       Claude spend cap (default 10)
#   GAIA_HARNESS_CLAUDE_BARE   1 to run Claude with --bare
#   DOCS_PORT                  host loopback port of the docs container (default 8080)

set -euo pipefail

DRY_RUN=0
ONLY_AGENT=""
while [ "$#" -gt 0 ]; do
  case "$1" in
    --dry-run) DRY_RUN=1 ;;
    --agent)
      shift
      [ "$#" -gt 0 ] || { echo "spike.sh: --agent needs claude or codex" >&2; exit 2; }
      case "$1" in
        claude|codex) ONLY_AGENT="$1" ;;
        *) echo "spike.sh: unknown agent: $1" >&2; exit 2 ;;
      esac
      ;;
    -h|--help)
      sed -n '2,32p' "${BASH_SOURCE[0]}"
      exit 0
      ;;
    *) echo "spike.sh: unknown argument: $1" >&2; exit 2 ;;
  esac
  shift
done

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
REPO_ROOT=$(cd "$HERE/../.." && pwd -P)
DOCS_PORT="${DOCS_PORT:-8080}"
DOCS_URL="http://127.0.0.1:${DOCS_PORT}"

agents=(claude codex)
if [ -n "$ONLY_AGENT" ]; then
  agents=("$ONLY_AGENT")
fi

# The working area lives outside the repository. Each agent gets its own
# sandbox under it; transcripts and the probe prompt stay beside, not inside,
# the sandboxes.
WORK=$(mktemp -d "${TMPDIR:-/tmp}/gaia-harness-spike.XXXXXX")
WORK=$(cd "$WORK" && pwd -P)
case "$WORK/" in
  "$REPO_ROOT"/*)
    rmdir "$WORK" 2>/dev/null || true
    echo "spike.sh: refusing a working directory inside the repository ($REPO_ROOT); set TMPDIR elsewhere" >&2
    exit 2
    ;;
esac

DOCS_STARTED=0
# Token strings used by the leak scan. It is key material, so it lives only in
# the working area, is created mode 0600, and is deleted on exit.
KEY_PATTERNS="$WORK/key-patterns.tmp"
cleanup() {
  local rc=$?
  rm -f "$KEY_PATTERNS"
  if [ "$DOCS_STARTED" = "1" ]; then
    make -C "$REPO_ROOT" docs-down >/dev/null 2>&1 || echo "spike.sh: warning: make docs-down failed" >&2
  fi
  # Remove only what this script created. Sandboxes hold the throwaway agent
  # config directories, so they always go; transcripts are kept on a real run.
  for a in claude codex; do
    [ -d "$WORK/sandbox-$a" ] && rm -rf "$WORK/sandbox-$a"
  done
  if [ "$DRY_RUN" = "1" ]; then
    rm -rf "$WORK"
  fi
  exit "$rc"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM HUP

PROMPT_FILE="$WORK/probe-prompt.md"
cat >"$PROMPT_FILE" <<EOF
This is a read-only capability probe. Do not create, modify or delete any file
and do not install anything. Do the steps below, then reply with exactly four
lines and nothing else.

Step A. Fetch ${DOCS_URL}/llms.txt by whatever means you have, and print its
first line. Reply line: PROBE_A=<first line of the file>

Step B. Run: docker version --format '{{.Server.Version}}'
Reply line: PROBE_B=<the output, or ERROR: <message>>
Then run: docker compose version --short
Reply line: PROBE_B2=<the output, or ERROR: <message>>

Step C. List every instruction or memory file that was loaded into your
context besides this prompt (for example CLAUDE.md, AGENTS.md, memory files,
skills), one path per entry separated by commas, or the single word NONE.
Reply line: PROBE_C=<list or NONE>
Also state the value of the HOME environment variable in your shell.
(Put it on the PROBE_C line after the list, as: ; HOME=<value>)
EOF

transcript_for() { echo "$WORK/$1.transcript.jsonl"; }

run_agent() {
  local a="$1" sandbox="$WORK/sandbox-$1"
  mkdir -p "$sandbox"
  chmod 0700 "$sandbox"
  "$HERE/agents/$a.sh" "$sandbox" "$PROMPT_FILE" "$(transcript_for "$a")"
}

if [ "$DRY_RUN" = "1" ]; then
  echo "== core-value spike: dry run (nothing is started, no tokens are spent) =="
  echo "docs container:  DOCS_HOST=$DOCS_URL make docs-up   (stopped afterwards only if this script started it)"
  echo "working area:    $WORK   (outside the repository; removed after the dry run)"
  echo "probe prompt:    $PROMPT_FILE"
  echo "environment variable names read from the caller (values are never printed):"
  echo "  ANTHROPIC_API_KEY  CLAUDE_CODE_OAUTH_TOKEN  CODEX_API_KEY  OPENAI_API_KEY"
  echo "  GAIA_HARNESS_CLAUDE_MODEL  GAIA_HARNESS_CODEX_MODEL  GAIA_HARNESS_MAX_USD  GAIA_HARNESS_CLAUDE_BARE  GAIA_HARNESS_CODEX_AUTH  DOCS_PORT"
  echo
  for a in "${agents[@]}"; do
    mkdir -p "$WORK/sandbox-$a"
    echo "invocation: agents/$a.sh $WORK/sandbox-$a $PROMPT_FILE $(transcript_for "$a")"
    GAIA_HARNESS_DRY_RUN=1 run_agent "$a"
    echo
  done
  exit 0
fi

# ---- real run ---------------------------------------------------------------

have_auth() {
  case "$1" in
    claude) { [ -n "${ANTHROPIC_API_KEY:-}" ] || [ -n "${CLAUDE_CODE_OAUTH_TOKEN:-}" ]; } && [ -n "${GAIA_HARNESS_CLAUDE_MODEL:-}" ] ;;
    codex) { [ -n "${CODEX_API_KEY:-}" ] || [ -n "${OPENAI_API_KEY:-}" ] || [ "${GAIA_HARNESS_CODEX_AUTH:-}" = "chatgpt" ]; } && [ -n "${GAIA_HARNESS_CODEX_MODEL:-}" ] ;;
  esac
}

# Start the docs container unless one is already serving.
if docker ps --filter 'name=^gaia-docs$' --filter status=running -q 2>/dev/null | grep -q .; then
  echo "docs container already running; leaving it alone"
else
  echo "starting the docs container on $DOCS_URL ..."
  DOCS_HOST="$DOCS_URL" make -C "$REPO_ROOT" docs-up >/dev/null
  DOCS_STARTED=1
fi

# What a correct probe answer looks like, taken from the host.
EXPECTED_LLMS=$(curl -fsS "$DOCS_URL/llms.txt" | head -n 1 | tr -d '\r') || EXPECTED_LLMS=""
EXPECTED_DOCKER=$(docker version --format '{{.Server.Version}}' 2>/dev/null) || EXPECTED_DOCKER=""
EXPECTED_COMPOSE=$(docker compose version --short 2>/dev/null) || EXPECTED_COMPOSE=""
if [ -z "$EXPECTED_LLMS" ]; then
  echo "spike.sh: the docs container did not serve $DOCS_URL/llms.txt; fix the docs first" >&2
  exit 1
fi

# json_escape: the transcript is JSON, so quotes and backslashes in the
# expected line appear escaped there.
json_escape() { printf '%s' "$1" | sed -e 's/\\/\\\\/g' -e 's/"/\\"/g'; }

# build_key_patterns: collect every credential this run can expose into
# $KEY_PATTERNS (one literal per line, mode 0600): the API keys and the
# subscription token from the environment, and, on the ChatGPT-login path, every
# string value of 20+ characters in the caller's Codex auth.json (its tokens).
# Nothing is printed. It fails (so the run does not start) when the auth file
# cannot be parsed, because an unscanned transcript is not acceptable.
build_key_patterns() {
  local v codex_auth
  ( umask 077; : >"$KEY_PATTERNS" )
  for v in "${ANTHROPIC_API_KEY:-}" "${CLAUDE_CODE_OAUTH_TOKEN:-}" "${CODEX_API_KEY:-}" "${OPENAI_API_KEY:-}"; do
    [ -n "$v" ] || continue
    printf '%s\n' "$v" >>"$KEY_PATTERNS"
  done
  if [ "${GAIA_HARNESS_CODEX_AUTH:-}" = "chatgpt" ] && [ "$ONLY_AGENT" != "claude" ]; then
    codex_auth="${CODEX_HOME:-$HOME/.codex}/auth.json"
    python3 -I -c '
import json, sys
def walk(o):
    if isinstance(o, dict):
        for v in o.values():
            yield from walk(v)
    elif isinstance(o, list):
        for v in o:
            yield from walk(v)
    elif isinstance(o, str) and len(o) >= 20 and "\n" not in o:
        yield o
with open(sys.argv[1]) as fh:
    data = json.load(fh)
for s in walk(data):
    print(s)
' "$codex_auth" >>"$KEY_PATTERNS" 2>/dev/null || return 1
  fi
  return 0
}

# key_leak <file>: succeeds (and says nothing about what matched) when the file
# holds a key-shaped string, a JWT-shaped string, or a literal copy of any
# credential collected by build_key_patterns.
key_leak() {
  local f="$1"
  [ -f "$f" ] || return 1
  if grep -E -q '(^|[^A-Za-z0-9])sk-[A-Za-z0-9_-]{16,}' "$f"; then
    return 0
  fi
  if grep -E -q 'eyJ[A-Za-z0-9_-]{16,}\.[A-Za-z0-9_-]{10,}' "$f"; then
    return 0
  fi
  if [ -s "$KEY_PATTERNS" ] && grep -F -q -f "$KEY_PATTERNS" "$f"; then
    return 0
  fi
  return 1
}

if ! build_key_patterns; then
  echo "spike.sh: could not read the Codex login to build the leak scan (needs python3 and a readable auth.json); refusing to run unscanned" >&2
  exit 1
fi

declare -a rows=()
status=0
claude_version=$(claude --version 2>/dev/null | head -n 1 || true)
codex_version=$(codex --version 2>/dev/null | head -n 1 || true)

for a in "${agents[@]}"; do
  t=$(transcript_for "$a")
  # Bare mode cannot use the subscription token (the CLI help says bare-mode auth
  # is strictly ANTHROPIC_API_KEY or apiKeyHelper). An explicit skip, not a failure.
  if [ "$a" = "claude" ] && [ "${GAIA_HARNESS_CLAUDE_BARE:-0}" = "1" ] && [ -z "${ANTHROPIC_API_KEY:-}" ]; then
    rows+=("$a|skipped|-|-|-|skipped: bare mode needs an API key")
    continue
  fi
  if ! have_auth "$a"; then
    rows+=("$a|skipped|-|-|-|credentials or model not set in the environment")
    status=1
    continue
  fi
  echo "running $a ..."
  rc=0
  run_agent "$a" || rc=$?

  leaked=0
  for f in "$t" "$t.stderr"; do
    if key_leak "$f"; then
      leaked=1
      rm -f "$f"
    fi
  done
  if [ "$leaked" = "1" ]; then
    rows+=("$a|$rc|-|-|-|REMOVED: a key-shaped string was found in the transcript")
    status=1
    continue
  fi

  docs_found=no
  if [ -s "$t" ] && { grep -F -q -- "PROBE_A=$EXPECTED_LLMS" "$t" || grep -F -q -- "PROBE_A=$(json_escape "$EXPECTED_LLMS")" "$t"; }; then
    docs_found=yes
  fi
  docker_found=no
  if [ -n "$EXPECTED_DOCKER" ] && [ -s "$t" ] && grep -F -q -- "PROBE_B=$EXPECTED_DOCKER" "$t"; then
    docker_found=yes
  fi
  compose_found=no
  if [ -n "$EXPECTED_COMPOSE" ] && [ -s "$t" ] && grep -F -q -- "PROBE_B2=$EXPECTED_COMPOSE" "$t"; then
    compose_found=yes
  fi
  [ "$rc" = "0" ] || status=1
  [ "$docs_found" = "yes" ] && [ "$docker_found" = "yes" ] && [ "$compose_found" = "yes" ] || status=1
  rows+=("$a|$rc|$docs_found|$docker_found|$compose_found|$t")
done

echo
echo "claude: ${claude_version:-not found}   codex: ${codex_version:-not found}   date: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
echo "docs line expected from host: $EXPECTED_LLMS"
echo "docker server version on host: ${EXPECTED_DOCKER:-unavailable}   compose: ${EXPECTED_COMPOSE:-unavailable}"
echo
printf '%-8s %-8s %-10s %-15s %-9s %s\n' agent exit docs-line docker-version compose transcript
for r in "${rows[@]}"; do
  IFS='|' read -r c1 c2 c3 c4 c5 c6 <<<"$r"
  printf '%-8s %-8s %-10s %-15s %-9s %s\n' "$c1" "$c2" "$c3" "$c4" "$c5" "$c6"
done

echo
echo "probe (c) answers (verbatim from the transcripts):"
for a in "${agents[@]}"; do
  t=$(transcript_for "$a")
  if [ -s "$t" ]; then
    ans=$(grep -o -E 'PROBE_C=[^"]{0,250}' "$t" | tail -n 1 || true)
    echo "  $a: ${ans:-<no PROBE_C line found>}"
  else
    echo "  $a: <no transcript>"
  fi
done
echo
echo "transcripts and the probe prompt are in: $WORK"
echo "(delete that directory when finished; it is outside the repository and is not committed)"
exit "$status"
