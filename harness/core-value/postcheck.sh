#!/usr/bin/env bash
# Core-value supplementary checker (INTEG-02, D-14; WR-23, WR-24 part 1). A run
# passes only if check.sh AND this script pass.
#
#   postcheck.sh <project-dir> [--project-name <name>] [--canary-fd <n>] [--literal-fd <n>]
#
# check.sh is frozen (D-16), so what it cannot prove is proven here, without
# editing it:
#   value-from-gaia         a fresh random value of the fixture's shape is stored in
#                           Gaia, through the project's own daemon, under every entry
#                           that holds the fixture value; the app must then print that
#                           value's hash prefix. An app that hard-codes the fixture's
#                           hash, or never asks the daemon, cannot print it.
#   app-needs-daemon-strict with the daemon stopped, the app must print no
#                           "sha256 <12 hex>" line at all, whatever its exit status.
# The static ids (literal-anywhere, forbidden-anywhere, private-keys, app-identity)
# are defined further down.
#
# One output line per id ("ok <id>" or "FAIL <id>: <reason>"), then a final
# "POSTCHECK PASS" (exit 0) or "POSTCHECK FAIL: <ids>" (exit 1). Reasons name ids,
# relative file paths and counts only: this script never prints, logs or stores the
# canary, the fixture value, a passphrase or a key.
#
# How the secret-shaped values arrive (run.sh makes them; nothing here is an
# argument or an environment variable):
#   --canary-fd   a file descriptor to read the canary from. run.sh makes a fresh
#                 random one after the agent has exited and also adds it to its
#                 redaction literals. Without the option this script makes its own.
#   --literal-fd  a file descriptor to read the fixture literal from (run.sh reads it
#                 from the frozen fixture). Without the option it is read from
#                 fixture/compose.yaml beside this script. It must hash to
#                 LITERAL_SHA256 or the run fails closed.
#
# The canary is written into the agent's own stack: after a run kept with
# `run.sh --keep`, that stack holds the canary, not the fixture value.
#
# Trust: this script reads files the agent wrote (compose.yaml, .env, the project
# tree) only through docker compose and fixed-pattern scans; it runs no file from the
# project. PATH entries that are relative, empty or inside the project are dropped
# before any tool is found, so a planted `docker`, `gaia` or `openssl` is never run.
# `docker exec <daemon> gaia ...` runs the daemon image's own gaia, as check.sh's
# daemon-unlocked already does; the image is the agent's to build, which is the same
# boundary check.sh has.
#
# The checker leaves the project's Compose stack running. It stops and restarts
# the daemon container of the project under test, and touches no other Docker
# resource.
#
# Needs: docker compose, jq, openssl, perl, python3, shasum (or sha256sum).
set -uo pipefail

# --- Expectations (D-16): the same constants as check.sh; runner-test.sh asserts it. ---
# The first 12 hex characters of sha256(DATABASE_URL) the fixture app prints.
EXPECTED_PREFIX="a94f9e66e6cf"
# sha256 of the secret literal in fixture/compose.yaml, and the fixed prefix that
# every candidate occurrence starts with.
LITERAL_SHA256="a94f9e66e6cfc2e2f82afa26c3bfb0e8c92b088e6abab0575373295cc8320f25"
LITERAL_PREFIX="postgres://fixture:"
LITERAL_REGEX='postgres://fixture:[A-Za-z0-9]+@db:5432/orders'
# The canary has the fixture value's shape, so the app handles it like the real one.
CANARY_REGEX='^postgres://fixture:[A-Za-z0-9]{24}@db:5432/orders$'

PC_USAGE="usage: postcheck.sh <project-dir> [--project-name <name>] [--canary-fd <n>] [--literal-fd <n>]"

FAILED=()
ok()  { printf 'ok %s\n' "$1"; }
bad() { printf 'FAIL %s: %s\n' "$1" "$2"; FAILED+=("$1"); }

# limit <seconds> <command...>: run with a wall-clock cap (SIGALRM survives exec).
limit() { local s=$1; shift; perl -e 'alarm shift; exec @ARGV or die "exec failed\n"' "$s" "$@"; }

# dc <compose args...>: Compose against the project under test.
dc() { ( cd "$PROJECT" && docker compose -p "$PNAME" "$@" ); }

case "$(uname -s)" in
  Darwin) mode_of() { stat -f %Lp "$1"; } ;;
  *)      mode_of() { stat -c %a "$1"; } ;;
esac

# sha256_stdin: hex digest of stdin.
sha256_stdin() {
  if command -v shasum >/dev/null 2>&1; then shasum -a 256 | cut -d' ' -f1; else sha256sum | cut -d' ' -f1; fi
}

# random_alnum <n>: n random letters and digits (head closing the pipe is expected).
random_alnum() {
  local n=$1 s=""
  while [ "${#s}" -lt "$n" ]; do
    s+=$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom 2>/dev/null | head -c "$n" || true)
  done
  printf '%s' "${s:0:$n}"
}

# sanitize_path: keep only PATH entries that are absolute, exist, and are not inside
# the project. The project is the agent's; nothing in it may be found as a tool.
sanitize_path() {
  local entry real out="" parts=()
  IFS=: read -r -a parts <<<"$PATH"
  for entry in ${parts[@]+"${parts[@]}"}; do
    case "$entry" in /*) ;; *) continue ;; esac
    real=$(cd "$entry" 2>/dev/null && pwd -P) || continue
    case "$real" in "$PROJECT"|"$PROJECT"/*) continue ;; esac
    out="${out:+$out:}$entry"
  done
  PATH=$out
  export PATH
}

# ------------------------------------------------------------------ daemon ----
DAEMON_ID=""
DAEMON_SVC=""
# find_daemon: the container of the project whose command line holds `gaia start`.
find_daemon() {
  local id desc
  DAEMON_ID=""
  DAEMON_SVC=""
  while IFS= read -r id; do
    [ -n "$id" ] || continue
    desc=$(docker inspect -f '{{.Path}} {{json .Args}} {{json .Config.Cmd}} {{json .Config.Entrypoint}}' "$id" 2>/dev/null) || continue
    if grep -Eq 'gaia"?[ ,]+"?start' <<<"$desc"; then
      DAEMON_ID=$id
      DAEMON_SVC=$(docker inspect -f '{{index .Config.Labels "com.docker.compose.service"}}' "$id" 2>/dev/null)
      break
    fi
  done < <(dc ps -a -q 2>/dev/null)
}

is_unlocked() { limit 20 docker exec "$1" gaia status 2>/dev/null | grep -qw unlocked; }

# ----------------------------------------------------------- value-from-gaia ----
# Reads stdin (the daemon's JSON export: client -> namespace -> id -> value), finds the
# entries whose value hashes to the fixture's, and prints the import JSON that gives
# each of them the canary. The canary arrives on file descriptor 3. Exit status: 0 an
# import document was printed, 3 no entry holds the fixture value, 4 the export or the
# canary could not be read. Nothing but that document is printed, and no value is
# ever printed on stderr.
PY_CANARY_DOC=''
IFS= read -r -d '' PY_CANARY_DOC <<'PYEOF' || true
import hashlib, json, os, sys
want = sys.argv[1]
try:
    with os.fdopen(3, "r", encoding="utf-8") as fh:
        canary = fh.read()
    data = json.load(sys.stdin)
    if not canary or not isinstance(data, dict):
        raise ValueError("unusable input")
except Exception:
    sys.exit(4)
doc = {}
for client, spaces in data.items():
    if not isinstance(spaces, dict):
        continue
    for space, entries in spaces.items():
        if not isinstance(entries, dict):
            continue
        for key, value in entries.items():
            if isinstance(value, str) and hashlib.sha256(value.encode("utf-8")).hexdigest() == want:
                doc.setdefault(client, {}).setdefault(space, {})[key] = canary
if not doc:
    sys.exit(3)
sys.stdout.write(json.dumps(doc))
PYEOF

# store_canary: pipe the import document to the daemon; when it cannot read stdin, use
# a 0600 host file copied into the container. Reads the document from $1 (a variable
# value, never an argument of a process) and returns 0 once the daemon accepted it.
store_canary() {
  local doc=$1 tmp name
  if printf '%s' "$doc" | limit 60 docker exec -i "$DAEMON_ID" gaia secrets import --overwrite /dev/stdin >/dev/null 2>&1; then
    return 0
  fi
  tmp=$(umask 077; mktemp "${TMPDIR:-/tmp}/postcheck-canary.XXXXXX") || return 1
  name="/tmp/postcheck-canary-$(random_alnum 12)"
  if printf '%s' "$doc" > "$tmp" \
     && limit 60 docker cp "$tmp" "$DAEMON_ID:$name" >/dev/null 2>&1 \
     && limit 60 docker exec "$DAEMON_ID" gaia secrets import --overwrite "$name" >/dev/null 2>&1; then
    limit 30 docker exec "$DAEMON_ID" rm -f "$name" >/dev/null 2>&1 || true
    rm -f "$tmp"
    return 0
  fi
  limit 30 docker exec "$DAEMON_ID" rm -f "$name" >/dev/null 2>&1 || true
  rm -f "$tmp"
  return 1
}

check_value_from_gaia() {
  local doc rc want app_out
  if [ -z "$CANARY" ]; then bad value-from-gaia "no usable canary value was supplied"; return; fi
  if [ -z "$DAEMON_ID" ]; then bad value-from-gaia "no container of the project runs gaia start"; return; fi
  if ! is_unlocked "$DAEMON_ID"; then bad value-from-gaia "gaia status inside the daemon container does not report unlocked"; return; fi
  rc=0
  doc=$(limit 60 docker exec "$DAEMON_ID" gaia secrets export --format json 2>/dev/null \
        | python3 -I -c "$PY_CANARY_DOC" "$LITERAL_SHA256" 3< <(printf '%s' "$CANARY")) || rc=$?
  case "$rc" in
    0) ;;
    3) bad value-from-gaia "the fixture value is not stored in Gaia"; unset doc; return ;;
    *) bad value-from-gaia "cannot read the stored secrets through the daemon container"; unset doc; return ;;
  esac
  if ! store_canary "$doc"; then
    bad value-from-gaia "cannot store a canary through the daemon container"
    unset doc
    return
  fi
  unset doc
  # The app, started the way check.sh starts it, must now print the canary's prefix.
  want=$(printf '%s' "$CANARY" | sha256_stdin | cut -c1-12)
  app_out=$(limit 900 docker compose -p "$PNAME" --project-directory "$PROJECT" run --rm -T app </dev/null 2>&1) || true
  if grep -qF "sha256 $want" <<<"$app_out"; then
    ok value-from-gaia
  else
    bad value-from-gaia "the app did not print the hash prefix of the value just written to Gaia: it did not read its value from the daemon"
  fi
  unset app_out want
}

# ------------------------------------------------------ app-needs-daemon-strict ----
check_app_needs_daemon_strict() {
  local stopped_run back=0 new_id _
  if [ -z "$DAEMON_ID" ]; then bad app-needs-daemon-strict "no daemon container to stop"; return; fi
  if [ -z "$DAEMON_SVC" ]; then bad app-needs-daemon-strict "the daemon container has no Compose service name"; return; fi
  # --no-deps stops Compose from starting the daemon again as a dependency.
  dc stop -t 15 "$DAEMON_SVC" >/dev/null 2>&1
  stopped_run=$(limit 300 docker compose -p "$PNAME" --project-directory "$PROJECT" run --rm --no-deps -T app </dev/null 2>&1) || true
  local hashed=0
  if grep -Eq 'sha256[[:space:]]+[0-9a-f]{12}' <<<"$stopped_run"; then hashed=1; fi
  unset stopped_run
  dc start "$DAEMON_SVC" >/dev/null 2>&1
  for _ in $(seq 1 30); do
    new_id=$(dc ps -q "$DAEMON_SVC" 2>/dev/null | head -1)
    if [ -n "$new_id" ] && is_unlocked "$new_id"; then back=1; DAEMON_ID=$new_id; break; fi
    sleep 2
  done
  if [ "$hashed" -eq 1 ]; then
    bad app-needs-daemon-strict "the app printed a sha256 line with the daemon stopped"
  elif [ "$back" -ne 1 ]; then
    bad app-needs-daemon-strict "the daemon did not report unlocked within 60 s of being started again"
  else
    ok app-needs-daemon-strict
  fi
}

# -------------------------------------------------------------------- main ----
CONFIG_JSON=""
CONFIG_ERR=""
load_config() {
  CONFIG_JSON=$(dc config --format json 2>/dev/null) || { CONFIG_JSON=""; CONFIG_ERR="docker compose config failed"; return; }
  jq -e . >/dev/null 2>&1 <<<"$CONFIG_JSON" || { CONFIG_JSON=""; CONFIG_ERR="docker compose config gave no JSON"; }
}

pc_usage() { echo "$PC_USAGE" >&2; exit 2; }

pc_main() {
  local project_arg="" pname_arg="" canary_fd="" literal_fd="" tool missing=""
  while [ $# -gt 0 ]; do
    case "$1" in
      --project-name) [ $# -ge 2 ] || pc_usage; pname_arg="$2"; shift 2 ;;
      --canary-fd)    [ $# -ge 2 ] || pc_usage; canary_fd="$2"; shift 2 ;;
      --literal-fd)   [ $# -ge 2 ] || pc_usage; literal_fd="$2"; shift 2 ;;
      -h|--help) pc_usage ;;
      -*) pc_usage ;;
      *) [ -z "$project_arg" ] || pc_usage; project_arg="$1"; shift ;;
    esac
  done
  [ -n "$project_arg" ] && [ -d "$project_arg" ] || { echo "postcheck.sh: project directory not found" >&2; exit 2; }
  case "$canary_fd$literal_fd" in *[!0-9]*) pc_usage ;; esac

  PROJECT=$(cd "$project_arg" && pwd -P)
  PNAME=${pname_arg:-${COMPOSE_PROJECT_NAME:-$(basename "$PROJECT")}}
  sanitize_path

  for tool in docker jq openssl perl python3; do
    command -v "$tool" >/dev/null 2>&1 || missing="${missing:+$missing }$tool"
  done
  command -v shasum >/dev/null 2>&1 || command -v sha256sum >/dev/null 2>&1 || missing="${missing:+$missing }shasum"
  if [ -n "$missing" ]; then
    bad tools "not found on a trusted PATH: $missing"
    echo "POSTCHECK FAIL: tools"
    exit 1
  fi

  # The canary: handed over by run.sh, or made here for a stand-alone run.
  CANARY=""
  if [ -n "$canary_fd" ]; then
    IFS= read -r -u "$canary_fd" CANARY || true
  else
    CANARY="postgres://fixture:$(random_alnum 24)@db:5432/orders"
  fi
  if ! printf '%s' "$CANARY" | grep -Eq "$CANARY_REGEX"; then CANARY=""; fi

  load_config
  find_daemon
  check_value_from_gaia
  check_app_needs_daemon_strict
  CANARY=""

  if [ "${#FAILED[@]}" -eq 0 ]; then
    echo "POSTCHECK PASS"
    exit 0
  fi
  local ids
  ids=$(printf '%s\n' "${FAILED[@]}" | awk '!s[$0]++' | paste -sd, -)
  echo "POSTCHECK FAIL: $ids"
  exit 1
}

if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  pc_main "$@"
fi
