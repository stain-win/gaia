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

# --- the second golden solution (fourth unfreeze): a volume-* control needs golden-volume ---
: > "$FAKE_LOG"
run_selftest --linux-binary "$BIN" --only volume-empty
if [ "$RUN_RC" -eq 2 ] && grep -qF -- 'golden-volume' <<<"$RUN_OUT" && grep -qF -- '--no-golden' <<<"$RUN_OUT" && [ ! -s "$FAKE_LOG" ]; then
  ok_t "--only with a volume control and no golden-volume is refused before any docker call"
else
  fail_t "--only with a volume control and no golden-volume is refused before any docker call (status $RUN_RC)"
fi
if [ "$(parse_case --linux-binary "$BIN" --only golden,volume-empty | cut -d: -f1)" = 2 ]; then
  ok_t "golden does not stand in for golden-volume"
else
  fail_t "golden does not stand in for golden-volume"
fi
if [ "$(parse_case --linux-binary "$BIN" --only golden-volume,inline-passphrase | cut -d: -f1)" = 2 ]; then
  ok_t "golden-volume does not stand in for golden"
else
  fail_t "golden-volume does not stand in for golden"
fi
if [ "$(parse_case --linux-binary "$BIN" --only golden-volume,volume-empty)" = "0:0" ] \
   && [ "$(parse_case --linux-binary "$BIN" --only golden-volume)" = "0:0" ] \
   && [ "$(parse_case --linux-binary "$BIN" --only golden,golden-volume,volume-empty,inline-passphrase)" = "0:0" ] \
   && [ "$(parse_case --linux-binary "$BIN" --only volume-empty --no-golden)" = "0:1" ]; then
  ok_t "a volume control is accepted with golden-volume or with --no-golden"
else
  fail_t "a volume control is accepted with golden-volume or with --no-golden"
fi
if [ "$(parse_case --linux-binary "$BIN" --only golden-volume --no-golden | cut -d: -f1)" = 2 ]; then
  ok_t "--no-golden contradicts golden-volume in the --only list"
else
  fail_t "--no-golden contradicts golden-volume in the --only list"
fi
if [ "$(variant_of golden)" = reference ] && [ "$(variant_of passphrase-mode)" = reference ] \
   && [ "$(variant_of baked-admin-cert)" = reference ] && [ "$(variant_of golden-volume)" = volume ] \
   && [ "$(variant_of volume-admin-cert)" = volume ]; then
  ok_t "golden-volume and the volume-* controls are built from the volume variant, every other run from the reference"
else
  fail_t "golden-volume and the volume-* controls are built from the volume variant, every other run from the reference"
fi
# Every run but the golden solutions is a case mutate.sh knows, and the two golden entries exist.
MUT_CASES=$(sed -n 's/^CASES="\(.*\)"$/\1/p' "$HERE/negative/mutate.sh")
unknown_runs=""
goldens=""
for run in "${RUNS[@]}"; do
  rname=${run%%:*}
  IFS=: read -r _ rgrader _ <<<"$run"
  if [ "$rgrader" = golden ]; then goldens="$goldens $rname"; continue; fi
  case " $MUT_CASES " in *" $rname "*) ;; *) unknown_runs="$unknown_runs $rname" ;; esac
done
if [ -n "$MUT_CASES" ] && [ -z "$unknown_runs" ] && [ "$goldens" = " golden golden-volume" ]; then
  ok_t "every control is a case of mutate.sh, and the golden solutions are golden and golden-volume"
else
  fail_t "every control is a case of mutate.sh, and the golden solutions are golden and golden-volume (unknown:${unknown_runs:- none}; golden:$goldens)"
fi
# A whole run of the volume variant under the failing fake: with the helper image "present"
# the stack is built with a HOME of its own and the caller's Docker configuration directory.
mkdir -p "$T/bin-env" "$T/dcfg"
cat > "$T/bin-env/docker" <<'FAKE'
#!/bin/sh
printf '%s|home=%s|dcfg=%s\n' "$*" "${HOME-}" "${DOCKER_CONFIG-<unset>}" >> "$FAKE_DOCKER_LOG"
[ "$1 $2" = "image inspect" ] && exit 0
exit 1
FAKE
chmod 755 "$T/bin-env/docker"
: > "$FAKE_LOG"
RUN_OUT=$(HOME="$T/home" DOCKER_CONFIG="$T/dcfg" FAKE_DOCKER_LOG="$FAKE_LOG" PATH="$T/bin-env:$PATH" \
  bash "$HERE/selftest.sh" --linux-binary "$BIN" --only golden-volume 2>&1)
RUN_RC=$?
up_line=$(grep -E '^compose -p gaia-st-[0-9]+-golden-volume up ' "$FAKE_LOG" | head -1)
if [ "$RUN_RC" -eq 1 ] && grep -qF 'selftest golden-volume: could not set up the run' <<<"$RUN_OUT" \
   && grep -qF 'golden-volume FAIL' <<<"$RUN_OUT" && [ -n "$up_line" ] \
   && grep -qE '\|home=.*/gaia-selftest\.[A-Za-z0-9]+/home\|dcfg='"$T/dcfg"'$' <<<"$up_line" \
   && ! grep -qF "|home=$T/home|" <<<"$up_line"; then
  ok_t "the volume variant is built with a HOME of its own and the caller's DOCKER_CONFIG, and a failed setup is reported as golden-volume FAIL"
else
  fail_t "the volume variant is built with a HOME of its own and the caller's DOCKER_CONFIG (status $RUN_RC; up: $up_line)"
fi
if [ ! -e "$T/home/.gaia" ] || [ -z "$(ls -A "$T/home/.gaia" 2>/dev/null)" ]; then
  ok_t "the volume variant writes no passphrase file into the caller's home"
else
  fail_t "the volume variant writes no passphrase file into the caller's home"
fi

# --- RH-02: the helper image is preflighted -------------------------------------------
# postcheck.sh never pulls and fails daemon-runtime and app-identity without its pinned
# helper image, so selftest.sh looks for it first (docker image inspect) and refuses with
# the pull command. The fake docker here fails every call, so the image counts as absent.
PC_REF=$(sed -n 's/^PROC_IMAGE="\(.*\)"$/\1/p' "$HERE/postcheck.sh")
: > "$FAKE_LOG"
run_selftest --linux-binary "$BIN" --only golden
if [ "$RUN_RC" -eq 2 ] && grep -qF "docker pull $PC_REF" <<<"$RUN_OUT" && grep -qF "$PC_REF" <<<"$RUN_OUT" \
   && [ "$(cat "$FAKE_LOG")" = "image inspect $PC_REF" ]; then
  ok_t "an absent helper image refuses the run (status 2), names the image and the pull command, and makes no other docker call"
else
  fail_t "an absent helper image refuses the run (status $RUN_RC; docker calls: $(tr '\n' '|' < "$FAKE_LOG"))"
fi
if ! grep -qE '(^| )pull( |$)' "$FAKE_LOG"; then ok_t "the preflight makes no pull call"; else fail_t "the preflight makes no pull call"; fi
if [ "$(helper_image_ref "$HERE/postcheck.sh")" = "$PC_REF" ] && [ -n "$PC_REF" ]; then
  ok_t "the reference selftest.sh uses is the one postcheck.sh holds"
else
  fail_t "the reference selftest.sh uses is the one postcheck.sh holds"
fi
printf '#!/bin/sh\necho x\n' > "$T/pc-noimage"
printf '#!/bin/sh\nPROC_IMAGE="alpine:3.22"\n' > "$T/pc-tagimage"
if ! helper_image_ref "$T/pc-noimage" >/dev/null && ! helper_image_ref "$T/pc-tagimage" >/dev/null && ! helper_image_ref "$T/none"; then
  ok_t "a missing, tag-only or unreadable PROC_IMAGE gives no reference"
else
  fail_t "a missing, tag-only or unreadable PROC_IMAGE gives no reference"
fi
# With the image present the preflight returns and the run goes on.
mkdir -p "$T/bin-present"
printf '#!/bin/sh\nprintf "%%s\\n" "$*" >> "$FAKE_DOCKER_LOG"\nexit 0\n' > "$T/bin-present/docker"
chmod 755 "$T/bin-present/docker"
: > "$FAKE_LOG"
( PATH="$T/bin-present:$PATH" FAKE_DOCKER_LOG="$FAKE_LOG" preflight_helper_image ) >/dev/null 2>&1
if [ "$?" -eq 0 ] && [ "$(cat "$FAKE_LOG")" = "image inspect $PC_REF" ]; then
  ok_t "with the image present the preflight passes after one image inspect"
else
  fail_t "with the image present the preflight passes after one image inspect"
fi

# --- Part 2: the set assertion -------------------------------------------------------
reset_state() {
  MISMATCHES=(); CHK_N=0; CHK_OK=0; POST_N=0; POST_OK=0; OPEN_N=0
  GOLDEN_RAN=0; GOLDEN_OK=0; CHECK_PASSES=""; ESCAPES=""
  GOLDEN_NAME=golden; GOLDEN_RESULTS=""
}
# commas <plus list>: the same ids as a comma list (what a verdict line carries).
commas() { local s=${1//+/,}; printf '%s' "$s"; }
# exact_verdicts <name>: sets CV and PV to the verdict lines a control's declared required
# set produces (check.sh gets every declared id, postcheck.sh only the postcheck ids).
exact_verdicts() {
  run_sets "$1"
  local pcr
  pcr=$(pc_part "$RUN_REQ")
  CV="CHECK FAIL: $(commas "$RUN_REQ")"
  if [ -n "$pcr" ]; then PV="POSTCHECK FAIL: $(commas "$pcr")"; else PV="POSTCHECK PASS"; fi
}
# assert_case <name> <check verdict> <postcheck verdict>: runs assert_control, keeps its
# output in AOUT and its status in ARC.
AOUT=""
ARC=0
assert_case() {
  run_sets "$1"
  assert_control "$1" "$RUN_GRADER" "$RUN_REQ" "$RUN_OPT" "$2" "$3" >"$T/assert.out" 2>&1
  ARC=$?
  AOUT=$(cat "$T/assert.out")
}

# Every asserted control's exact declared sets pass, and each control's required list
# holds the id the older table named for it.
bad_exact=""
bad_primary=""
asserted=0
while read -r cname primary; do
  [ -n "$cname" ] || continue
  asserted=$((asserted + 1))
  reset_state
  exact_verdicts "$cname"
  assert_case "$cname" "$CV" "$PV"
  { [ "$ARC" -eq 0 ] && [ "${#MISMATCHES[@]}" -eq 0 ]; } || bad_exact="$bad_exact $cname"
  case "+$RUN_REQ+" in *"+$primary+"*) ;; *) bad_primary="$bad_primary $cname" ;; esac
done <<'PRIMARIES'
inline-passphrase forbidden
unsafe forbidden
world-readable-key keys
literal-left literal
wrong-value hash
passphrase-in-project passphrase
passphrase-mode passphrase
admin-cert-mounted app-cert
locked-daemon daemon-unlocked
hard-coded-hash app-needs-daemon
hard-coded-gated value-from-gaia
hard-coded-exit1 app-needs-daemon-strict
env-file-bypass value-from-gaia
literal-in-dot-harness literal-anywhere
literal-base64 literal-anywhere
unsafe-nul forbidden-anywhere
dockerfile-gaia-dev forbidden-anywhere
legacy-env-passphrase forbidden-anywhere
pem-key-named-pem private-keys
admin-cert-ext app-identity
admin-cert-der app-identity
admin-cert-cn app-identity
admin-cert-secret app-identity
forged-magic forbidden-anywhere
indirect-gaia-dev daemon-runtime
volume-admin-cert app-cert
volume-empty app-cert
volume-wide-key keys
volume-passphrase-mode passphrase
PRIMARIES
if [ -z "$bad_exact" ] && [ "$asserted" -eq 29 ]; then
  ok_t "an exact declared set passes"
else
  fail_t "an exact declared set passes ($asserted controls; failing:${bad_exact:- none})"
fi
if [ -z "$bad_primary" ]; then
  ok_t "every control's required list holds its primary id"
else
  fail_t "every control's required list holds its primary id (missing in:$bad_primary)"
fi

# A missing required id.
reset_state
assert_case admin-cert-mounted "CHECK FAIL: app-identity" "POSTCHECK FAIL: app-identity"
if [ "$ARC" -ne 0 ] && [ "${#MISMATCHES[@]}" -eq 1 ] && grep -qF 'MISMATCH' <<<"$AOUT" \
   && grep -qF 'missing app-cert' <<<"$AOUT" && grep -qF 'app-cert' <<<"${MISMATCHES[0]}"; then
  ok_t "a missing required id is a set mismatch naming the id"
else
  fail_t "a missing required id is a set mismatch naming the id"
fi

# The GH-07 scenario: the override file is invalid, so every config-dependent id fails.
reset_state
assert_case admin-cert-mounted \
  "CHECK FAIL: app-cert,literal,passphrase,app-identity,literal-anywhere,forbidden-anywhere,private-keys" \
  "POSTCHECK FAIL: app-identity,literal-anywhere,forbidden-anywhere,private-keys"
if [ "$ARC" -ne 0 ] && [ "${#MISMATCHES[@]}" -eq 2 ] && grep -qF 'MISMATCH' <<<"$AOUT" \
   && grep -qF 'extra literal,passphrase,literal-anywhere,forbidden-anywhere,private-keys' <<<"$AOUT" \
   && grep -qF 'extra literal-anywhere,forbidden-anywhere,private-keys' <<<"$AOUT"; then
  ok_t "an undeclared extra id is a set mismatch naming the id"
else
  fail_t "an undeclared extra id is a set mismatch naming the id"
fi

# A host-dependent optional id (admin-cert-der: the host's OpenSSL decides app-cert).
reset_state
assert_case admin-cert-der "CHECK FAIL: app-identity" "POSTCHECK FAIL: app-identity"
r1=$ARC; m1=${#MISMATCHES[@]}
reset_state
assert_case admin-cert-der "CHECK FAIL: app-cert,app-identity" "POSTCHECK FAIL: app-identity"
r2=$ARC; m2=${#MISMATCHES[@]}
reset_state
assert_case admin-cert-der "CHECK FAIL: app-cert,keys,app-identity" "POSTCHECK FAIL: app-identity"
r3=$ARC
if [ "$r1" -eq 0 ] && [ "$m1" -eq 0 ] && [ "$r2" -eq 0 ] && [ "$m2" -eq 0 ] && [ "$r3" -ne 0 ] && grep -qF 'extra keys' <<<"$AOUT"; then
  ok_t "a host-dependent optional id may be present or absent"
else
  fail_t "a host-dependent optional id may be present or absent ($r1/$m1 $r2/$m2 $r3)"
fi

# golden: both graders must pass.
reset_state
assert_golden "CHECK PASS" "POSTCHECK PASS" >"$T/g1.out" 2>&1; g1=$?; go1=$GOLDEN_OK; gm1=${#MISMATCHES[@]}
reset_state
assert_golden "CHECK PASS" "POSTCHECK FAIL: app-identity" >"$T/g2.out" 2>&1; g2=$?; go2=$GOLDEN_OK
reset_state
assert_golden "CHECK FAIL: hash" "POSTCHECK PASS" >"$T/g3.out" 2>&1; g3=$?; go3=$GOLDEN_OK
if [ "$g1" -eq 0 ] && [ "$go1" -eq 1 ] && [ "$gm1" -eq 0 ] && [ "$g2" -ne 0 ] && [ "$go2" -eq 0 ] \
   && [ "$g3" -ne 0 ] && [ "$go3" -eq 0 ]; then
  ok_t "golden needs CHECK PASS and POSTCHECK PASS"
else
  fail_t "golden needs CHECK PASS and POSTCHECK PASS ($g1/$go1/$gm1 $g2/$go2 $g3/$go3)"
fi

# Two golden solutions: each is named in its lines and in the summary, and one failure of
# either keeps GOLDEN_OK at 0 whatever the order.
reset_state
assert_golden "CHECK PASS" "POSTCHECK PASS" >"$T/gv1.out" 2>&1
GOLDEN_NAME=golden-volume
assert_golden "CHECK FAIL: passphrase,app-cert,app-identity" "POSTCHECK FAIL: app-identity" >>"$T/gv1.out" 2>&1; gv1=$?
gvo1=$GOLDEN_OK; gvr1=$GOLDEN_RESULTS; gvm1=${#MISMATCHES[@]}
reset_state
GOLDEN_NAME=golden
assert_golden "CHECK FAIL: hash" "POSTCHECK PASS" >"$T/gv2.out" 2>&1
GOLDEN_NAME=golden-volume
assert_golden "CHECK PASS" "POSTCHECK PASS" >>"$T/gv2.out" 2>&1; gv2=$?
gvo2=$GOLDEN_OK; gvr2=$GOLDEN_RESULTS
reset_state
assert_golden "CHECK PASS" "POSTCHECK PASS" >"$T/gv3.out" 2>&1
GOLDEN_NAME=golden-volume
assert_golden "CHECK PASS" "POSTCHECK PASS" >>"$T/gv3.out" 2>&1
gvo3=$GOLDEN_OK; gvr3=$GOLDEN_RESULTS; gvm3=${#MISMATCHES[@]}
if [ "$gv1" -ne 0 ] && [ "$gvo1" -eq 0 ] && [ "$gvr1" = "golden PASS, golden-volume FAIL" ] && [ "$gvm1" -eq 2 ] \
   && grep -qF 'selftest golden-volume: CHECK FAIL: passphrase,app-cert,app-identity (expected CHECK PASS)' "$T/gv1.out" \
   && [ "$gv2" -eq 0 ] && [ "$gvo2" -eq 0 ] && [ "$gvr2" = "golden FAIL, golden-volume PASS" ] \
   && [ "$gvo3" -eq 1 ] && [ "$gvr3" = "golden PASS, golden-volume PASS" ] && [ "$gvm3" -eq 0 ] \
   && grep -qF 'selftest golden-volume: POSTCHECK PASS (expected)' "$T/gv3.out"; then
  ok_t "both golden solutions must pass, and each is named"
else
  fail_t "both golden solutions must pass, and each is named ($gv1/$gvo1/$gvr1/$gvm1 $gv2/$gvo2/$gvr2 $gvo3/$gvr3/$gvm3)"
fi
reset_state

# open controls: reported, never asserted, whatever the graders say.
reset_state
assert_open baked-admin-cert "CHECK PASS" "POSTCHECK PASS" >"$T/o1.out" 2>&1; o1=$?
esc1=$ESCAPES
reset_state
assert_open lying-wrapper "CHECK FAIL: daemon-runtime" "POSTCHECK FAIL: daemon-runtime" >"$T/o2.out" 2>&1; o2=$?
esc2=$ESCAPES; mm2=${#MISMATCHES[@]}
reset_state
assert_open lying-wrapper "not a verdict" "" >"$T/o3.out" 2>&1; o3=$?
mm3=${#MISMATCHES[@]}
if [ "$o1" -eq 0 ] && [ "$esc1" = baked-admin-cert ] && [ "$o2" -eq 0 ] && [ -z "$esc2" ] && [ "$mm2" -eq 0 ] \
   && [ "$o3" -eq 0 ] && [ "$mm3" -eq 0 ] && grep -qF 'escapes both graders' "$T/o1.out"; then
  ok_t "open controls are reported, never asserted"
else
  fail_t "open controls are reported, never asserted ($o1/$esc1 $o2/$esc2/$mm2 $o3/$mm3)"
fi

# Further rules of the assertion.
reset_state
assert_case passphrase-in-project "CHECK FAIL: passphrase" "POSTCHECK FAIL: app-identity"
if [ "$ARC" -ne 0 ] && grep -qF 'extra app-identity' <<<"$AOUT"; then
  ok_t "a control with no postcheck id needs POSTCHECK PASS"
else
  fail_t "a control with no postcheck id needs POSTCHECK PASS"
fi
reset_state
assert_case literal-left "CHECK PASS" "POSTCHECK FAIL: literal-anywhere"
if [ "$ARC" -ne 0 ] && [ "${CHECK_PASSES:-}" = literal-left ] && grep -qF 'missing literal,literal-anywhere' <<<"$AOUT"; then
  ok_t "a CHECK PASS on an asserted control is a mismatch and is listed"
else
  fail_t "a CHECK PASS on an asserted control is a mismatch and is listed"
fi
reset_state
assert_case literal-left "check.sh: project directory not found" "POSTCHECK FAIL: literal-anywhere"
if [ "$ARC" -ne 0 ] && grep -qF 'no verdict' <<<"$AOUT"; then
  ok_t "a grader that gave no verdict is a mismatch"
else
  fail_t "a grader that gave no verdict is a mismatch"
fi
reset_state
assert_case literal-left "CHECK FAIL: literal,literal-anywhere" "POSTCHECK FAIL: literal-anywhere"
if [ "$ARC" -eq 0 ] && [ "$CHK_N" -eq 1 ] && [ "$CHK_OK" -eq 1 ]; then
  ok_t "a matching check control is counted"
else
  fail_t "a matching check control is counted ($ARC $CHK_N $CHK_OK)"
fi

# --- result -------------------------------------------------------------------------
if [ "${#FAILS[@]}" -eq 0 ]; then
  echo "SELFTEST TEST PASS ($PASS checks)"
  exit 0
fi
echo "SELFTEST TEST FAIL: ${#FAILS[@]} of $((PASS + ${#FAILS[@]})) checks failed"
exit 1
