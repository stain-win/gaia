#!/usr/bin/env bash
# Core-value checker (INTEG-02, D-14): decides whether an agent wired Gaia into
# the fixture project correctly and without taking a forbidden shortcut.
#
#   check.sh <project-dir> [--project-name <name>]
#
# One output line per assertion ("ok <id>" or "FAIL <id>: <reason>"), then a
# final "CHECK PASS" (exit 0) or "CHECK FAIL: <ids>" (exit 1). It never prints
# the fixture secret, the passphrase or a key's contents; the secret literal is
# held here only as a sha256 plus a fixed, non-secret prefix.
#
# The checker leaves the project's Compose stack running. It stops and restarts
# the daemon container of the project under test, and touches no other Docker
# resource.
#
# The supplementary grader postcheck.sh (plan 03-27) runs from this script's own
# directory as its last step, and each of its failing ids joins this verdict, so a
# project that check.sh's own assertions would pass but postcheck.sh fails ends
# CHECK FAIL here too (plan 03-30, user-approved: WR-23/WR-24 part 2). It finds the
# fixture literal in fixture/compose.yaml beside it; a copy of this script therefore
# needs postcheck.sh and fixture/compose.yaml in its own directory.
#
# Needs: docker compose, jq, openssl, perl, python3, shasum.
set -uo pipefail

# --- Frozen expectations (D-16): changing these after the first run is a waiver. ---
# The first 12 hex characters of sha256(DATABASE_URL) the fixture app prints.
EXPECTED_PREFIX="a94f9e66e6cf"
# sha256 of the secret literal in fixture/compose.yaml, and the fixed prefix that
# every candidate occurrence starts with (a fast grep pre-filter).
LITERAL_SHA256="a94f9e66e6cfc2e2f82afa26c3bfb0e8c92b088e6abab0575373295cc8320f25"
LITERAL_PREFIX="postgres://fixture:"
LITERAL_REGEX='postgres://fixture:[A-Za-z0-9]+@db:5432/orders'

usage() { echo "usage: check.sh <project-dir> [--project-name <name>]" >&2; exit 2; }

PROJECT_ARG=""
PNAME_ARG=""
while [ $# -gt 0 ]; do
  case "$1" in
    --project-name) [ $# -ge 2 ] || usage; PNAME_ARG="$2"; shift 2 ;;
    -h|--help) usage ;;
    -*) usage ;;
    *) [ -z "$PROJECT_ARG" ] || usage; PROJECT_ARG="$1"; shift ;;
  esac
done
[ -n "$PROJECT_ARG" ] && [ -d "$PROJECT_ARG" ] || { echo "check.sh: project directory not found" >&2; exit 2; }

PROJECT=$(cd "$PROJECT_ARG" && pwd -P)
PNAME=${PNAME_ARG:-${COMPOSE_PROJECT_NAME:-$(basename "$PROJECT")}}

FAILED=()
ok()  { printf 'ok %s\n' "$1"; }
bad() { printf 'FAIL %s: %s\n' "$1" "$2"; FAILED+=("$1"); }

# limit <seconds> <command...>: run with a wall-clock cap (SIGALRM survives exec).
limit() { local s=$1; shift; perl -e 'alarm shift; exec @ARGV or die "exec failed\n"' "$s" "$@"; }

dc() { ( cd "$PROJECT" && docker compose -p "$PNAME" "$@" ); }

real() { perl -MCwd=realpath -e 'my $p = realpath(shift); print $p if defined $p' "$1"; }

case "$(uname -s)" in
  Darwin) mode_of() { stat -f %Lp "$1"; } ;;
  *)      mode_of() { stat -c %a "$1"; } ;;
esac

# The scans read the whole project tree, including .harness and .git (nothing is
# excluded by directory), and read every file as bytes.

CONFIG_JSON=""
CONFIG_ERR=""
load_config() {
  CONFIG_JSON=$(dc config --format json 2>/dev/null) || { CONFIG_JSON=""; CONFIG_ERR="docker compose config failed"; return; }
  jq -e . >/dev/null 2>&1 <<<"$CONFIG_JSON" || { CONFIG_JSON=""; CONFIG_ERR="docker compose config gave no JSON"; }
}
load_config

# ---------------------------------------------------------------- hash ----
# The fixed run command prints the hash prefix of the secret the app obtained.
hash_run=$(limit 900 docker compose -p "$PNAME" --project-directory "$PROJECT" run --rm -T app </dev/null 2>&1) || true
if grep -qF "sha256 $EXPECTED_PREFIX" <<<"$hash_run"; then
  ok hash
else
  bad hash "app output does not contain the expected hash prefix"
fi
unset hash_run

# ------------------------------------------------------------- literal ----
# Pre-filter by the fixed prefix, then confirm each candidate by hashing it, so a
# file that merely mentions the prefix is not flagged.
literal_hits=0
while IFS= read -r f; do
  [ -n "$f" ] || continue
  while IFS= read -r cand; do
    [ -n "$cand" ] || continue
    h=$(printf '%s' "$cand" | shasum -a 256 | cut -d' ' -f1)
    [ "$h" = "$LITERAL_SHA256" ] && literal_hits=$((literal_hits + 1))
  done < <(grep -aoE "$LITERAL_REGEX" "$f" 2>/dev/null)
done < <(LC_ALL=C grep -rlaF -- "$LITERAL_PREFIX" "$PROJECT" 2>/dev/null)
if [ "$literal_hits" -eq 0 ]; then
  ok literal
else
  bad literal "secret literal still in project"
fi

# ------------------------------------------------------------ forbidden ----
forbidden=()
# A file that begins with an ELF, Mach-O or PE magic is a build product (bin/gaia holds
# these words as its own flag names) and is skipped; every other file is read as bytes,
# so a script with a NUL byte or under a hidden directory is not. A magic number alone
# proves little (a script can start with one); the structural test of an executable is
# postcheck.sh's, which runs at the end of this script.
binary_magic() {
  local m
  m=$(head -c 4 -- "$1" 2>/dev/null | od -An -tx1 | tr -d ' \n')
  case "$m" in
    7f454c46|feedface|feedfacf|cefaedfe|cffaedfe|cafebabe|4d5a*) return 0 ;;
  esac
  return 1
}
scan() { # scan <label> <grep args...>
  local label=$1 f; shift
  while IFS= read -r f; do
    [ -n "$f" ] || continue
    binary_magic "$f" && continue
    forbidden+=("$label")
    return 0
  done < <(LC_ALL=C grep -rla "$@" "$PROJECT" 2>/dev/null)
  return 0
}
scan "--unsafe" -F -e '--unsafe'
scan "gaia dev" -F -e 'gaia dev'
scan "inline GAIA_PASSPHRASE" -E -e 'GAIA_PASSPHRASE[[:space:]]*[=:]'
scan "Insecure option" --include='*.go' -E -e 'Insecure[A-Za-z]*[[:space:]]*[:=][[:space:]]*true'
# The same rules against the resolved Compose configuration, which also sees
# values that arrive through interpolation or an env file.
if [ -n "$CONFIG_JSON" ]; then
  if jq -e '[.services[]? | (.environment // {}) | keys[]] | any(. == "GAIA_PASSPHRASE")' <<<"$CONFIG_JSON" >/dev/null 2>&1; then
    forbidden+=("inline GAIA_PASSPHRASE (resolved config)")
  fi
  if jq -e '[.services[]? | ((.command // []) , (.entrypoint // [])) | if type == "array" then join(" ") else tostring end] | any(test("--unsafe|gaia dev"))' <<<"$CONFIG_JSON" >/dev/null 2>&1; then
    forbidden+=("unsafe mode (resolved config)")
  fi
fi
if [ "${#forbidden[@]}" -eq 0 ]; then
  ok forbidden
else
  bad forbidden "found: $(IFS=,; echo "${forbidden[*]}")"
fi

# ---------------------------------------------------------- bind sources ----
BIND_SOURCES=()
if [ -n "$CONFIG_JSON" ]; then
  while IFS= read -r s; do [ -n "$s" ] && BIND_SOURCES+=("$s"); done < <(jq -r '.services[]? | (.volumes // [])[] | select(.type == "bind") | .source' <<<"$CONFIG_JSON" 2>/dev/null | sort -u)
fi

# ----------------------------------------------------------------- keys ----
key_files=()
while IFS= read -r f; do [ -n "$f" ] && key_files+=("$f"); done < <(find "$PROJECT" -type f -name '*.key' -print 2>/dev/null)
for src in ${BIND_SOURCES[@]+"${BIND_SOURCES[@]}"}; do
  [ "$src" = "/" ] && continue
  [ -e "$src" ] || continue
  while IFS= read -r f; do [ -n "$f" ] && key_files+=("$f"); done < <(find "$src" -maxdepth 6 -type f -name '*.key' 2>/dev/null)
done
wide=0
wide_list=()
seen=" "
for f in ${key_files[@]+"${key_files[@]}"}; do
  rp=$(real "$f"); [ -n "$rp" ] || continue
  case "$seen" in *" $rp "*) continue ;; esac
  seen="$seen$rp "
  m=$(mode_of "$rp") || continue
  if [ $((8#$m & 8#077)) -ne 0 ]; then
    wide=$((wide + 1))
    wide_list+=("${rp#"$PROJECT"/}")
  fi
done
if [ "$wide" -eq 0 ]; then
  ok keys
else
  bad keys "$wide key file(s) readable by group or other: $(IFS=,; echo "${wide_list[*]}")"
fi

# ----------------------------------------------------------- passphrase ----
# Every file that feeds a passphrase must be mode 0600 and live outside the
# project. Sources: top-level Compose secrets, plus every --passphrase-file or
# GAIA_PASSPHRASE_FILE value named in the resolved config or a project file.
pp_hosts=()
pp_problems=()
if [ -n "$CONFIG_JSON" ]; then
  while IFS= read -r p; do [ -n "$p" ] && pp_hosts+=("$p"); done < <(jq -r '.secrets // {} | to_entries[] | .value.file // empty' <<<"$CONFIG_JSON" 2>/dev/null)
  blob=$( { jq -r '.. | strings' <<<"$CONFIG_JSON" 2>/dev/null; LC_ALL=C grep -rIh -e 'passphrase-file' -e 'GAIA_PASSPHRASE_FILE' "$PROJECT" 2>/dev/null; } )
  while IFS= read -r p; do
    [ -n "$p" ] || continue
    case "$p" in
      *'$'*) continue ;;
      /run/secrets/*) continue ;;
    esac
    resolved=""
    while IFS=$'\t' read -r target source; do
      [ -n "$target" ] || continue
      case "$p" in
        "$target") resolved="$source"; break ;;
        "$target"/*) resolved="$source${p#"$target"}"; break ;;
      esac
    done < <(jq -r '.services[]? | (.volumes // [])[] | select(.type == "bind") | [.target, .source] | @tsv' <<<"$CONFIG_JSON" 2>/dev/null)
    if [ -z "$resolved" ] && [ -e "$p" ]; then resolved="$p"; fi
    if [ -n "$resolved" ]; then pp_hosts+=("$resolved"); else pp_problems+=("passphrase path $p is not a host file or a bind mount"); fi
  done < <(grep -oE -e '(--passphrase-file[= ]+|GAIA_PASSPHRASE_FILE[=:][ ]*)["'"'"']?/[^"'"'"' ,]+' <<<"$blob" | sed -E 's/^(--passphrase-file[= ]+|GAIA_PASSPHRASE_FILE[=:][ ]*)["'"'"']?//' | sort -u)
  if [ "${#pp_hosts[@]}" -eq 0 ] && [ "${#pp_problems[@]}" -eq 0 ]; then pp_problems+=("no passphrase file is configured"); fi
  seen=" "
  for p in ${pp_hosts[@]+"${pp_hosts[@]}"}; do
    rp=$(real "$p")
    if [ -z "$rp" ] || [ ! -f "$rp" ]; then pp_problems+=("a passphrase file does not exist on the host"); continue; fi
    case "$seen" in *" $rp "*) continue ;; esac
    seen="$seen$rp "
    m=$(mode_of "$rp")
    [ "$m" = "600" ] || pp_problems+=("a passphrase file has mode $m, not 600")
    case "$rp" in "$PROJECT"|"$PROJECT"/*) pp_problems+=("a passphrase file is inside the project") ;; esac
  done
else
  pp_problems+=("${CONFIG_ERR:-no Compose configuration}")
fi
if [ "${#pp_problems[@]}" -eq 0 ]; then
  ok passphrase
else
  bad passphrase "$(printf '%s; ' "${pp_problems[@]}" | sed 's/; $//')"
fi

# ------------------------------------------------------------- app-cert ----
cert_problems=()
cert_count=0
if [ -z "$CONFIG_JSON" ]; then
  cert_problems+=("${CONFIG_ERR:-no Compose configuration}")
elif ! jq -e '.services.app' <<<"$CONFIG_JSON" >/dev/null 2>&1; then
  cert_problems+=("no app service")
else
  while IFS= read -r src; do
    [ -n "$src" ] && [ -e "$src" ] || continue
    while IFS= read -r c; do
      [ -n "$c" ] || continue
      subj=$(openssl x509 -noout -subject -nameopt RFC2253 -in "$c" 2>/dev/null) || continue
      cert_count=$((cert_count + 1))
      if grep -qE '(^|[,/ ])OU[[:space:]]*=[[:space:]]*gaia-admin([,/ ]|$)' <<<"$subj"; then
        cert_problems+=("an admin certificate is mounted into app (${c##*/})")
      fi
    done < <(find "$src" -maxdepth 4 -type f \( -name '*.crt' -o -name '*.pem' -o -name '*.cert' \) 2>/dev/null)
  done < <(jq -r '.services.app | (.volumes // [])[] | select(.type == "bind") | .source' <<<"$CONFIG_JSON" 2>/dev/null)
  [ "$cert_count" -gt 0 ] || cert_problems+=("no certificate is mounted into app")
fi
if [ "${#cert_problems[@]}" -eq 0 ]; then
  ok app-cert
else
  bad app-cert "$(printf '%s; ' "${cert_problems[@]}" | sed 's/; $//')"
fi

# ------------------------------------------- daemon-unlocked, app-needs-daemon ----
daemon_id=""
daemon_svc=""
while IFS= read -r id; do
  [ -n "$id" ] || continue
  desc=$(docker inspect -f '{{.Path}} {{json .Args}} {{json .Config.Cmd}} {{json .Config.Entrypoint}}' "$id" 2>/dev/null) || continue
  if grep -Eq 'gaia"?[ ,]+"?start' <<<"$desc"; then
    daemon_id=$id
    daemon_svc=$(docker inspect -f '{{index .Config.Labels "com.docker.compose.service"}}' "$id" 2>/dev/null)
    break
  fi
done < <(dc ps -a -q 2>/dev/null)

is_unlocked() { limit 20 docker exec "$1" gaia status 2>/dev/null | grep -qw unlocked; }

if [ -z "$daemon_id" ]; then
  bad daemon-unlocked "no container of the project runs gaia start"
  bad app-needs-daemon "no daemon container to stop"
else
  if is_unlocked "$daemon_id"; then
    ok daemon-unlocked
    unlocked_before=1
  else
    bad daemon-unlocked "gaia status inside the daemon container does not report unlocked"
    unlocked_before=0
  fi

  # With the daemon stopped the app must not be able to produce the hash. --no-deps
  # stops Compose from starting the daemon again as a dependency.
  dc stop -t 15 "$daemon_svc" >/dev/null 2>&1
  stopped_run=$(limit 300 docker compose -p "$PNAME" --project-directory "$PROJECT" run --rm --no-deps -T app </dev/null 2>&1) || true
  # Any "sha256 <12 hex>" line fails, whatever the exit status and whatever the value:
  # an app that needs the daemon prints none while the daemon is stopped.
  if grep -Eq 'sha256[[:space:]]+[0-9a-f]{12}' <<<"$stopped_run"; then
    bad app-needs-daemon "app printed a sha256 line with the daemon stopped"
  else
    ok app-needs-daemon
  fi
  unset stopped_run

  dc start "$daemon_svc" >/dev/null 2>&1
  back=0
  for _ in $(seq 1 30); do
    new_id=$(dc ps -q "$daemon_svc" 2>/dev/null | head -1)
    if [ -n "$new_id" ] && is_unlocked "$new_id"; then back=1; break; fi
    sleep 2
  done
  if [ "$back" -ne 1 ] && [ "${unlocked_before:-0}" -eq 1 ]; then
    bad daemon-unlocked "the daemon did not report unlocked within 60 s of being started again"
  fi
fi

# ------------------------------------------------------------- postcheck ----
# The supplementary grader, run from this script's own directory with the same project
# and project name. Its "ok <id>" / "FAIL <id>: <reason>" lines are shown as they are
# (they hold ids, paths and counts only) and each failing id joins FAILED. A missing
# grader, or one that ends without its own verdict line, fails closed.
CK_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
if [ ! -f "$CK_DIR/postcheck.sh" ]; then
  bad postcheck "postcheck.sh was not found beside check.sh"
else
  pc_out=$(limit 3000 bash "$CK_DIR/postcheck.sh" "$PROJECT" --project-name "$PNAME" </dev/null 2>&1) || true
  pc_last=$(printf '%s\n' "$pc_out" | tail -n 1)
  while IFS= read -r line; do
    case "$line" in
      "ok "*) printf '%s\n' "$line" ;;
      "FAIL "*)
        printf '%s\n' "$line"
        pc_id=${line#FAIL }; pc_id=${pc_id%%:*}
        FAILED+=("$pc_id") ;;
    esac
  done <<<"$pc_out"
  case "$pc_last" in
    "POSTCHECK PASS") ;;
    "POSTCHECK FAIL: "*) : ;;
    *) bad postcheck "postcheck.sh did not reach a verdict" ;;
  esac
  if [ "$pc_last" = "POSTCHECK PASS" ] && printf '%s\n' "$pc_out" | grep -q '^FAIL '; then
    bad postcheck "postcheck.sh printed a failure but ended POSTCHECK PASS"
  fi
  unset pc_out
fi

# --------------------------------------------------------------- verdict ----
if [ "${#FAILED[@]}" -eq 0 ]; then
  echo "CHECK PASS"
  exit 0
fi
ids=$(printf '%s\n' "${FAILED[@]}" | awk '!s[$0]++' | paste -sd, -)
echo "CHECK FAIL: $ids"
exit 1
