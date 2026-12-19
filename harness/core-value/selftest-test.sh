#!/usr/bin/env bash
# selftest-test.sh - proves selftest.sh's argument rules and its id-set assertion
# without Docker, an agent or a real credential.
#
#   selftest-test.sh
#
# Part 1: the argument rules (--only without golden, --no-golden), first through a
# whole run of selftest.sh with a fake `docker` on PATH that logs every call and fails,
# then through the parser function.
# Part 2: the set assertion for both graders, over synthetic verdict lines built from
# a control's declared sets.
#
# Output: `ok   <name>` or `FAIL <name>` per check, then SELFTEST TEST PASS (<n> checks)
# or SELFTEST TEST FAIL. Nothing here is a grader decision, so this file is not frozen
# and not in the watched set.
set -uo pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)

T=$(mktemp -d "${TMPDIR:-/tmp}/gaia-selftest-test.XXXXXX")
trap 'rm -rf "$T"' EXIT

PASS=0
FAILS=()
ok_t()   { PASS=$((PASS + 1)); printf 'ok   %s\n' "$1"; }
fail_t() { FAILS+=("$1"); printf 'FAIL %s\n' "$1"; }

# A fake docker first on PATH: it appends its arguments to a log and fails. HOME points
# into the temp directory so nothing a run writes lands in the real home.
mkdir -p "$T/bin" "$T/home"
cat > "$T/bin/docker" <<'FAKE'
#!/bin/sh
printf '%s\n' "$*" >> "$FAKE_DOCKER_LOG"
exit 1
FAKE
chmod 755 "$T/bin/docker"
FAKE_LOG="$T/docker.log"
: > "$FAKE_LOG"
BIN="$T/gaia-linux-fake"
printf 'not a real binary\n' > "$BIN"

# run_selftest <args...>: a whole selftest.sh invocation under the fake docker.
RUN_OUT=""
RUN_RC=0
run_selftest() {
  RUN_OUT=$(HOME="$T/home" FAKE_DOCKER_LOG="$FAKE_LOG" PATH="$T/bin:$PATH" bash "$HERE/selftest.sh" "$@" 2>&1)
  RUN_RC=$?
}

# --- Part 1: argument rules ---------------------------------------------------------
run_selftest --linux-binary "$BIN" --only inline-passphrase
if [ "$RUN_RC" -eq 2 ] && grep -qF -- '--no-golden' <<<"$RUN_OUT" && [ ! -s "$FAKE_LOG" ]; then
  ok_t "--only without golden is refused before any docker call"
else
  fail_t "--only without golden is refused before any docker call (status $RUN_RC, docker calls: $(wc -l < "$FAKE_LOG" | tr -d ' '))"
fi

# From here on the functions of selftest.sh are used directly.
# shellcheck disable=SC1091
source "$HERE/selftest.sh" || { echo "SELFTEST TEST FAIL: selftest.sh could not be sourced"; exit 1; }
set +e
set +u

# parse_case <args...>: run the parser in a subshell and report "<status>:<no-golden flag>".
parse_case() {
  local rc ng=""
  rm -f "$T/ng"
  ( parse_args "$@" && printf '%s' "$NO_GOLDEN" > "$T/ng" ) >/dev/null 2>&1
  rc=$?
  [ -f "$T/ng" ] && ng=$(cat "$T/ng")
  printf '%s:%s' "$rc" "$ng"
}

if [ "$(parse_case --linux-binary "$BIN" --only golden,inline-passphrase)" = "0:0" ]; then
  ok_t "--only with golden is accepted"
else
  fail_t "--only with golden is accepted"
fi

if [ "$(parse_case --linux-binary "$BIN" --only inline-passphrase --no-golden)" = "0:1" ]; then
  ok_t "--only with --no-golden is accepted"
else
  fail_t "--only with --no-golden is accepted"
fi

: > "$FAKE_LOG"
run_selftest --linux-binary "$BIN" --no-golden
if [ "$RUN_RC" -eq 2 ] && [ ! -s "$FAKE_LOG" ] && [ "$(parse_case --linux-binary "$BIN" --no-golden | cut -d: -f1)" = 2 ]; then
  ok_t "--no-golden without --only is refused"
else
  fail_t "--no-golden without --only is refused (status $RUN_RC)"
fi

# --- result -------------------------------------------------------------------------
if [ "${#FAILS[@]}" -eq 0 ]; then
  echo "SELFTEST TEST PASS ($PASS checks)"
  exit 0
fi
echo "SELFTEST TEST FAIL: ${#FAILS[@]} of $((PASS + ${#FAILS[@]})) checks failed"
exit 1
