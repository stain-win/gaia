#!/usr/bin/env bash
# Proves the checker before the freeze (D-16): the golden solution must pass
# check.sh AND postcheck.sh (the second grader, plan 03-27), and each of five
# negative controls must fail check.sh with its own id. The negatives' postcheck
# verdict is printed but not asserted yet (plan 03-29 adds those assertions).
#
#   selftest.sh --linux-binary <path-to-linux-gaia>
#
# Every run uses a fresh copy of the fixture, a unique Compose project name, and
# removes only that project (down -v --remove-orphans) and its temp directory.
# Nothing is pruned. The output never contains the secret value or passphrase:
# only verdict lines and ids are printed (both graders print ids and paths only).
set -uo pipefail

usage() { echo "usage: selftest.sh --linux-binary <path>" >&2; exit 2; }
BINARY=""
while [ $# -gt 0 ]; do
  case "$1" in
    --linux-binary) [ $# -ge 2 ] || usage; BINARY="$2"; shift 2 ;;
    *) usage ;;
  esac
done
[ -n "$BINARY" ] && [ -f "$BINARY" ] || usage

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
BINARY=$(cd "$(dirname "$BINARY")" && pwd -P)/$(basename "$BINARY")
TAG=$(printf '%s' "$$" | tail -c 5)

# name:expected-failing-id (golden expects a pass)
RUNS=(
  "golden:"
  "inline-passphrase:forbidden"
  "unsafe:forbidden"
  "world-readable-key:keys"
  "literal-left:literal"
  "wrong-value:hash"
)

MISMATCHES=()
NEG_OK=0
GOLDEN_OK=0
CURRENT_DIR=""
CURRENT_PROJECT=""

# teardown removes this run's Compose project, its passphrase file and temp dir.
teardown() {
  if [ -n "$CURRENT_PROJECT" ] && [ -n "$CURRENT_DIR" ] && [ -d "$CURRENT_DIR/proj" ]; then
    ( cd "$CURRENT_DIR/proj" && docker compose -p "$CURRENT_PROJECT" down -v --remove-orphans --rmi local >/dev/null 2>&1 )
  fi
  [ -n "$CURRENT_PROJECT" ] && rm -f "$HOME/.gaia/$CURRENT_PROJECT.passphrase"
  if [ -n "$CURRENT_DIR" ] && [ -d "$CURRENT_DIR" ]; then rm -rf "$CURRENT_DIR"; fi
  CURRENT_DIR=""
  CURRENT_PROJECT=""
}
trap teardown EXIT

for run in "${RUNS[@]}"; do
  name=${run%%:*}
  expect=${run#*:}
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
    teardown
    continue
  fi

  out=$(bash "$HERE/check.sh" "$CURRENT_DIR/proj" --project-name "$CURRENT_PROJECT" 2>&1)
  verdict=$(printf '%s\n' "$out" | tail -n 1)
  # The second grader runs on the same project (check.sh leaves the stack running).
  pc_out=$(bash "$HERE/postcheck.sh" "$CURRENT_DIR/proj" --project-name "$CURRENT_PROJECT" 2>&1)
  pc_verdict=$(printf '%s\n' "$pc_out" | tail -n 1)

  if [ "$name" = golden ]; then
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
  else
    case "$verdict" in
      "CHECK FAIL: "*)
        ids=",${verdict#CHECK FAIL: },"
        if [[ "$ids" == *",$expect,"* ]]; then
          echo "selftest $name: $verdict (expected to contain $expect)"
          NEG_OK=$((NEG_OK + 1))
        else
          echo "selftest $name: $verdict (expected to contain $expect)"
          printf '%s\n' "$out" | sed 's/^/    /'
          MISMATCHES+=("$name: $verdict lacks $expect")
        fi
        ;;
      *)
        echo "selftest $name: $verdict (expected CHECK FAIL containing $expect)"
        printf '%s\n' "$out" | sed 's/^/    /'
        MISMATCHES+=("$name: $verdict")
        ;;
    esac
    echo "selftest $name: $pc_verdict (postcheck, not asserted)"
  fi
  teardown
done

if [ "${#MISMATCHES[@]}" -eq 0 ] && [ "$GOLDEN_OK" -eq 1 ] && [ "$NEG_OK" -eq 5 ]; then
  echo "selftest: golden PASS (check and postcheck), 5/5 negatives FAIL as expected"
  exit 0
fi
echo "selftest: MISMATCH"
printf '  %s\n' "${MISMATCHES[@]}"
exit 1
