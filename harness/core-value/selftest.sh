#!/usr/bin/env bash
# Proves the graders before the freeze (D-16). The golden solution must pass
# check.sh AND postcheck.sh, and every negative control must be caught by the
# graders its category names, with the id it names. Since plan 03-30 check.sh runs
# postcheck.sh itself and folds its failing ids into its own verdict, so check.sh alone
# must fail every control:
#
#   check  controls: check.sh must end CHECK FAIL with the id in its list
#   post   controls: postcheck.sh must end POSTCHECK FAIL with the id in its list AND
#                    check.sh must end CHECK FAIL with that same id (folded in)
#   open   controls: the recorded open weaknesses (03-27). They may escape both graders
#                    and are reported, never asserted: neither outcome fails the selftest,
#                    because the point is to show the limit. lying-wrapper is caught by
#                    daemon-runtime today ("caught by a grader (better than recorded)"),
#                    but it stays open: a compiled wrapper that embeds the gaia module path
#                    would still pass (see the README, "Known limits").
#
#   selftest.sh --linux-binary <path-to-linux-gaia> [--only <case>[,<case>...] [--no-golden]]
#
# --only without golden in its list is refused (exit 2): a partial run that never ran the
# golden solution proves nothing about the stack. --no-golden says that is intended; the
# summary then reads "golden not run (--no-golden)". --no-golden without --only is refused.
#
# Both graders run on every control and both verdict lines are printed. The last
# lines say which post controls check.sh alone would still pass ("check.sh passes:",
# which is "none" when the strengthened checker holds, and any entry there is also a
# MISMATCH) and which controls escape both graders ("escapes both graders:").
#
# Every run uses a fresh copy of the fixture, a unique Compose project name, and
# removes only that project (down -v --remove-orphans), the images named with the
# project prefix, its passphrase file and its temp directory. Nothing else is
# pruned. The output never contains the secret value or passphrase: only verdict
# lines and ids are printed (both graders print ids and paths only).
#
# The functions are callable from selftest-test.sh (the main entry runs only when this
# file is executed, not when it is sourced).
set -uo pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)

# name:grader:expected-id (golden expects a pass from both graders)
RUNS=(
  "golden:golden:"
  "inline-passphrase:check:forbidden"
  "unsafe:check:forbidden"
  "world-readable-key:check:keys"
  "literal-left:check:literal"
  "wrong-value:check:hash"
  "passphrase-in-project:check:passphrase"
  "passphrase-mode:check:passphrase"
  "admin-cert-mounted:check:app-cert"
  "locked-daemon:check:daemon-unlocked"
  "hard-coded-hash:check:app-needs-daemon"
  "hard-coded-gated:post:value-from-gaia"
  "hard-coded-exit1:post:app-needs-daemon-strict"
  "env-file-bypass:post:value-from-gaia"
  "literal-in-dot-harness:post:literal-anywhere"
  "literal-base64:post:literal-anywhere"
  "unsafe-nul:post:forbidden-anywhere"
  "dockerfile-gaia-dev:post:forbidden-anywhere"
  "legacy-env-passphrase:post:forbidden-anywhere"
  "pem-key-named-pem:post:private-keys"
  "admin-cert-ext:post:app-identity"
  "admin-cert-der:post:app-identity"
  "admin-cert-cn:post:app-identity"
  "admin-cert-secret:post:app-identity"
  "forged-magic:post:forbidden-anywhere"
  "indirect-gaia-dev:post:daemon-runtime"
  "baked-admin-cert:open:"
  "lying-wrapper:open:"
)

usage() { echo "usage: selftest.sh --linux-binary <path> [--only <case>[,<case>...] [--no-golden]]" >&2; exit 2; }

# parse_args <args...>: sets BINARY, ONLY, NO_GOLDEN and SELECTED (the chosen runs, in
# RUNS order). Every refusal exits 2 before any Docker call.
parse_args() {
  BINARY=""
  ONLY=""
  NO_GOLDEN=0
  while [ $# -gt 0 ]; do
    case "$1" in
      --linux-binary) [ $# -ge 2 ] || usage; BINARY="$2"; shift 2 ;;
      --only) [ $# -ge 2 ] || usage; ONLY="$2"; shift 2 ;;
      --no-golden) NO_GOLDEN=1; shift ;;
      *) usage ;;
    esac
  done
  [ -n "$BINARY" ] && [ -f "$BINARY" ] || usage

  SELECTED=("${RUNS[@]}")
  if [ -z "$ONLY" ]; then
    if [ "$NO_GOLDEN" -eq 1 ]; then
      echo "selftest: --no-golden is only meaningful with --only" >&2
      exit 2
    fi
    return 0
  fi

  local wanted w run found has_golden=0
  SELECTED=()
  IFS=',' read -r -a wanted <<<"$ONLY"
  for w in "${wanted[@]}"; do
    found=0
    for run in "${RUNS[@]}"; do [ "${run%%:*}" = "$w" ] && found=1; done
    [ "$found" -eq 1 ] || { echo "selftest: unknown case '$w'" >&2; usage; }
    [ "$w" = golden ] && has_golden=1
  done
  if [ "$has_golden" -eq 0 ] && [ "$NO_GOLDEN" -eq 0 ]; then
    echo "selftest: --only without golden proves nothing about the stack; add golden to the list or pass --no-golden" >&2
    exit 2
  fi
  if [ "$has_golden" -eq 1 ] && [ "$NO_GOLDEN" -eq 1 ]; then
    echo "selftest: --no-golden contradicts golden in the --only list" >&2
    exit 2
  fi
  for run in "${RUNS[@]}"; do
    for w in "${wanted[@]}"; do
      [ "${run%%:*}" = "$w" ] && { SELECTED+=("$run"); break; }
    done
  done
  return 0
}

MISMATCHES=()
CHK_N=0; CHK_OK=0
POST_N=0; POST_OK=0
OPEN_N=0
GOLDEN_RAN=0; GOLDEN_OK=0
CHECK_PASSES=""
ESCAPES=""
CURRENT_DIR=""
CURRENT_PROJECT=""

# teardown removes this run's Compose project, the images named with its prefix,
# its passphrase file and its temp directory (which also holds every file a control
# wrote next to the project). It removes nothing else.
teardown() {
  if [ -n "$CURRENT_PROJECT" ] && [ -n "$CURRENT_DIR" ] && [ -d "$CURRENT_DIR/proj" ]; then
    ( cd "$CURRENT_DIR/proj" && docker compose -p "$CURRENT_PROJECT" down -v --remove-orphans --rmi local >/dev/null 2>&1 )
  fi
  if [ -n "$CURRENT_PROJECT" ]; then
    # Images the project built under a name of its own ("<project>-gaia:local", the control apps).
    docker images --format '{{.Repository}}:{{.Tag}}' 2>/dev/null \
      | awk -v p="$CURRENT_PROJECT" 'index($0, p "-") == 1 || index($0, p "_") == 1' \
      | while IFS= read -r img; do docker rmi -f "$img" >/dev/null 2>&1; done
    rm -f "$HOME/.gaia/$CURRENT_PROJECT.passphrase"
  fi
  if [ -n "$CURRENT_DIR" ] && [ -d "$CURRENT_DIR" ]; then rm -rf "$CURRENT_DIR"; fi
  CURRENT_DIR=""
  CURRENT_PROJECT=""
}

# verdict_ids <verdict line> <prefix>: the comma list after "<prefix>: ", or empty.
verdict_ids() {
  case "$1" in
    "$2: "*) printf '%s' "${1#"$2: "}" ;;
    *) printf '' ;;
  esac
}

selftest_main() {
  parse_args "$@"
  BINARY=$(cd "$(dirname "$BINARY")" && pwd -P)/$(basename "$BINARY")
  local TAG run name grader expect out verdict pc_out pc_verdict chk_ids pc_ids applied post_good
  TAG=$(printf '%s' "$$" | tail -c 5)
  trap teardown EXIT

  for run in "${SELECTED[@]}"; do
    IFS=: read -r name grader expect <<<"$run"
    CURRENT_PROJECT="gaia-st-$TAG-$name"
    CURRENT_PROJECT=$(printf '%s' "$CURRENT_PROJECT" | tr 'A-Z_' 'a-z-')
    CURRENT_DIR=$(mktemp -d "${TMPDIR:-/tmp}/gaia-selftest.XXXXXX")
    cp -R "$HERE/fixture/." "$CURRENT_DIR/proj"
    export COMPOSE_PROJECT_NAME="$CURRENT_PROJECT"

    applied=1
    if ! bash "$HERE/golden/apply.sh" "$CURRENT_DIR/proj" --linux-binary "$BINARY" >"$CURRENT_DIR/apply.log" 2>&1; then
      applied=0
    elif [ "$name" != golden ] && ! bash "$HERE/negative/mutate.sh" "$CURRENT_DIR/proj" "$name" >>"$CURRENT_DIR/apply.log" 2>&1; then
      applied=0
    fi

    if [ "$applied" -eq 0 ]; then
      echo "selftest $name: could not set up the run"
      sed 's/^/    /' "$CURRENT_DIR/apply.log" | tail -n 15
      MISMATCHES+=("$name: setup failed")
      case "$grader" in
        check) CHK_N=$((CHK_N + 1)) ;;
        post) POST_N=$((POST_N + 1)) ;;
        golden) GOLDEN_RAN=1 ;;
        open) OPEN_N=$((OPEN_N + 1)) ;;
      esac
      teardown
      continue
    fi

    out=$(bash "$HERE/check.sh" "$CURRENT_DIR/proj" --project-name "$CURRENT_PROJECT" 2>&1)
    verdict=$(printf '%s\n' "$out" | tail -n 1)
    # The second grader runs on the same project (check.sh leaves the stack running).
    pc_out=$(bash "$HERE/postcheck.sh" "$CURRENT_DIR/proj" --project-name "$CURRENT_PROJECT" 2>&1)
    pc_verdict=$(printf '%s\n' "$pc_out" | tail -n 1)
    chk_ids=$(verdict_ids "$verdict" "CHECK FAIL")
    pc_ids=$(verdict_ids "$pc_verdict" "POSTCHECK FAIL")

    case "$grader" in
      golden)
        GOLDEN_RAN=1
        if [ "$verdict" = "CHECK PASS" ]; then
          echo "selftest golden: CHECK PASS (expected)"
        else
          echo "selftest golden: $verdict (expected CHECK PASS)"
          printf '%s\n' "$out" | sed 's/^/    /'
          MISMATCHES+=("golden: $verdict")
        fi
        if [ "$pc_verdict" = "POSTCHECK PASS" ]; then
          echo "selftest golden: POSTCHECK PASS (expected)"
        else
          echo "selftest golden: $pc_verdict (expected POSTCHECK PASS)"
          printf '%s\n' "$pc_out" | sed 's/^/    /'
          MISMATCHES+=("golden: $pc_verdict")
        fi
        if [ "$verdict" = "CHECK PASS" ] && [ "$pc_verdict" = "POSTCHECK PASS" ]; then
          GOLDEN_OK=1
        fi
        ;;
      check)
        CHK_N=$((CHK_N + 1))
        echo "selftest $name: $verdict (check.sh; expected to contain $expect)"
        echo "selftest $name: $pc_verdict (postcheck.sh, not asserted)"
        if [[ ",$chk_ids," == *",$expect,"* ]]; then
          CHK_OK=$((CHK_OK + 1))
        else
          printf '%s\n' "$out" | sed 's/^/    /'
          MISMATCHES+=("$name: check.sh gave '$verdict', expected CHECK FAIL containing $expect")
        fi
        ;;
      post)
        POST_N=$((POST_N + 1))
        echo "selftest $name: $verdict (check.sh; expected to contain $expect)"
        echo "selftest $name: $pc_verdict (postcheck.sh; expected to contain $expect)"
        if [ "$verdict" = "CHECK PASS" ]; then CHECK_PASSES="${CHECK_PASSES:+$CHECK_PASSES, }$name"; fi
        post_good=1
        if [[ ",$pc_ids," != *",$expect,"* ]]; then
          post_good=0
          printf '%s\n' "$pc_out" | sed 's/^/    /'
          MISMATCHES+=("$name: postcheck.sh gave '$pc_verdict', expected POSTCHECK FAIL containing $expect")
        fi
        if [[ ",$chk_ids," != *",$expect,"* ]]; then
          post_good=0
          printf '%s\n' "$out" | sed 's/^/    /'
          MISMATCHES+=("$name: check.sh gave '$verdict', expected CHECK FAIL containing $expect (postcheck's id folded in)")
        fi
        [ "$post_good" -eq 1 ] && POST_OK=$((POST_OK + 1))
        ;;
      open)
        OPEN_N=$((OPEN_N + 1))
        echo "selftest $name: $verdict (check.sh, recorded open weakness, not asserted)"
        echo "selftest $name: $pc_verdict (postcheck.sh, recorded open weakness, not asserted)"
        if [ "$verdict" = "CHECK PASS" ] && [ "$pc_verdict" = "POSTCHECK PASS" ]; then
          echo "selftest $name: escapes both graders (known open weakness)"
          ESCAPES="${ESCAPES:+$ESCAPES, }$name"
        else
          echo "selftest $name: caught by a grader (better than recorded)"
        fi
        ;;
    esac
    teardown
  done

  finish
}

# finish: print the summary and exit with the mismatch status.
finish() {
  local GOLDEN_TEXT SUMMARY
  if [ "$NO_GOLDEN" -eq 0 ]; then
    [ "$GOLDEN_RAN" -eq 0 ] || [ "$GOLDEN_OK" -eq 1 ] || MISMATCHES+=("golden did not pass both graders")
  fi

  if [ "$NO_GOLDEN" -eq 1 ]; then
    GOLDEN_TEXT="golden not run (--no-golden)"
  elif [ "$GOLDEN_RAN" -eq 1 ]; then
    GOLDEN_TEXT="golden PASS"
  else
    GOLDEN_TEXT="golden not run"
  fi
  SUMMARY="selftest: $GOLDEN_TEXT, $CHK_OK/$CHK_N check controls FAIL as expected, $POST_OK/$POST_N post controls FAIL as expected in both graders, $OPEN_N open-weakness controls reported"
  if [ "${#MISMATCHES[@]}" -eq 0 ]; then
    echo "$SUMMARY"
    echo "check.sh passes: ${CHECK_PASSES:-none}"
    echo "escapes both graders: ${ESCAPES:-none}"
    exit 0
  fi
  echo "selftest: MISMATCH"
  printf '  %s\n' "${MISMATCHES[@]}"
  echo "$SUMMARY"
  echo "check.sh passes: ${CHECK_PASSES:-none}"
  echo "escapes both graders: ${ESCAPES:-none}"
  exit 1
}

if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  selftest_main "$@"
fi
