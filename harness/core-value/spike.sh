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
# key-shaped strings and removed if one is found. The credential strings used by
# that scan are assembled in shell memory only after the agent has exited and are
# dropped before the next agent starts; no file in the working area ever holds
# them while an agent can read it.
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
# Credential strings for the leak scan live ONLY in this shell variable, only
# between an agent's exit and the end of that agent's scan. They are never written
# to a file: a full-access agent can read anything under $WORK, including the
# other agent's credential, so nothing credential-bearing may be on disk while an
# agent runs.
KEY_PATTERNS_DATA=""
cleanup() {
  local rc=$?
  KEY_PATTERNS_DATA=""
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

# parse_codex_tokens <auth.json>: print every string value of 20+ characters in
# the file (its tokens), one per line. Output goes to the caller's pipe or
# variable, never to a file. Fails when the file cannot be read or parsed.
parse_codex_tokens() {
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
' "$1" 2>/dev/null
}

CODEX_SCAN_AUTH="${CODEX_HOME:-$HOME/.codex}/auth.json"
codex_scan_wanted() {
  [ "${GAIA_HARNESS_CODEX_AUTH:-}" = "chatgpt" ] && [ "$ONLY_AGENT" != "claude" ]
}

# build_key_patterns: collect every credential this run can expose into the
# shell variable KEY_PATTERNS_DATA (one literal per line): the API keys and the
# subscription token from the environment, and, on the ChatGPT-login path, every
# token string in the caller's Codex auth.json. Nothing is printed or written to
# disk. It is called AFTER an agent has exited and followed by clear_key_patterns
# as soon as that agent's transcript has been scanned. Both agents' credentials
# are included, so each transcript is checked for the other agent's too. Fails
# when the auth file cannot be parsed.
build_key_patterns() {
  local v tokens
  KEY_PATTERNS_DATA=""
  for v in "${ANTHROPIC_API_KEY:-}" "${CLAUDE_CODE_OAUTH_TOKEN:-}" "${CODEX_API_KEY:-}" "${OPENAI_API_KEY:-}"; do
    [ -n "$v" ] || continue
    KEY_PATTERNS_DATA+="$v"$'\n'
  done
  if codex_scan_wanted; then
    if ! tokens=$(parse_codex_tokens "$CODEX_SCAN_AUTH"); then
      KEY_PATTERNS_DATA=""
      return 1
    fi
    [ -z "$tokens" ] || KEY_PATTERNS_DATA+="$tokens"$'\n'
  fi
  return 0
}
clear_key_patterns() { KEY_PATTERNS_DATA=""; }

# key_leak <file>: scans a file for a key-shaped string, a JWT-shaped string, or
# a literal copy of any credential in KEY_PATTERNS_DATA. The literals reach grep
# through a pipe (process substitution) and printf is a shell builtin, so they
# appear in no file and in no command line. Three results:
#   0  something was found (saying nothing about what matched)
#   1  clean: every grep ran and found nothing, or there is no file to scan
#   2  the scan failed: the file exists but cannot be read, or a grep returned an
#      error. Never to be read as clean.
# Every grep runs under LC_ALL=C with -a: in a UTF-8 locale a grep skips the line
# an invalid byte sits on, and a NUL byte turns the file into "binary", so a
# credential after either would go unreported.
key_leak() {
  local f="$1" rc failed=0
  [ -f "$f" ] || return 1
  [ -r "$f" ] || return 2
  rc=0; LC_ALL=C grep -a -E -q '(^|[^A-Za-z0-9])sk-[A-Za-z0-9_-]{16,}' "$f" || rc=$?
  case "$rc" in 0) return 0 ;; 1) ;; *) failed=1 ;; esac
  rc=0; LC_ALL=C grep -a -E -q 'eyJ[A-Za-z0-9_-]{16,}\.[A-Za-z0-9_-]{10,}' "$f" || rc=$?
  case "$rc" in 0) return 0 ;; 1) ;; *) failed=1 ;; esac
  if [ -n "$KEY_PATTERNS_DATA" ]; then
    rc=0; LC_ALL=C grep -a -F -q -f <(printf '%s' "$KEY_PATTERNS_DATA") "$f" || rc=$?
    case "$rc" in 0) return 0 ;; 1) ;; *) failed=1 ;; esac
  fi
  [ "$failed" = "0" ] || return 2
  return 1
}

# Fail closed BEFORE any agent starts: the Codex login must parse. Only a yes/no
# comes back; the parsed strings are discarded here and re-read after the run.
if codex_scan_wanted && ! parse_codex_tokens "$CODEX_SCAN_AUTH" >/dev/null; then
  echo "spike.sh: could not read the Codex login to build the leak scan (needs python3 and a readable auth.json); refusing to run unscanned" >&2
  exit 1
fi

# Both agents' credentials in one process: warn, because processes started by the
# agents' ancestors (this script, the wrappers, your shell) keep their initial
# environment, and a same-user agent can read it (ps eww on macOS, /proc on Linux).
claude_cred=0; codex_cred=0
{ [ -n "${ANTHROPIC_API_KEY:-}" ] || [ -n "${CLAUDE_CODE_OAUTH_TOKEN:-}" ]; } && claude_cred=1
{ [ -n "${CODEX_API_KEY:-}" ] || [ -n "${OPENAI_API_KEY:-}" ] || [ "${GAIA_HARNESS_CODEX_AUTH:-}" = "chatgpt" ]; } && codex_cred=1
if [ "${#agents[@]}" -gt 1 ] && [ "$claude_cred" = 1 ] && [ "$codex_cred" = 1 ]; then
  echo "spike.sh: note: credentials for BOTH agents are in this process's environment. The wrappers scrub each agent's own environment, but a same-user agent can still read its ancestors' initial environment. For a cleaner test run one agent per invocation with only its own credential exported (--agent claude, then --agent codex)." >&2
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

  # The agent has exited: only now are the credential strings assembled, in
  # memory, scanned against, and dropped again before the next agent starts.
  leaked=0
  scan_failed=0
  if build_key_patterns; then
    for f in "$t" "$t.stderr"; do
      krc=0; key_leak "$f" || krc=$?
      case "$krc" in
        0) leaked=1; rm -f "$f" ;;
        1) ;;
        *) scan_failed=1; rm -f "$f" ;;   # the scan itself failed: never read as clean
      esac
    done
  else
    scan_failed=1
    rm -f "$t" "$t.stderr"
  fi
  clear_key_patterns
  if [ "$scan_failed" = "1" ]; then
    rows+=("$a|$rc|-|-|-|REMOVED: the leak scan could not be built or failed, so the transcript was not kept")
    status=1
    continue
  fi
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
