#!/usr/bin/env bash
# Proves the graders before the freeze (D-16). The golden solution must pass
# check.sh AND postcheck.sh, and every negative control must fail the graders its
# category names for exactly the reasons its mutation explains. Since plan 03-30
# check.sh runs postcheck.sh itself and folds its failing ids into its own verdict, so
# check.sh alone must fail every control:
#
#   check  controls: check.sh must end CHECK FAIL (its own ids plus the folded postcheck
#                    ids); postcheck.sh must give the verdict the declaration names
#   post   controls: the same two assertions; the control is one check.sh alone could
#                    not catch before the fold
#   open   controls: the recorded open weaknesses (03-27). They may escape both graders
#                    and are reported, never asserted: neither outcome fails the selftest,
#                    because the point is to show the limit. lying-wrapper is caught by
#                    daemon-runtime today ("caught by a grader (better than recorded)"),
#                    but it stays open: a compiled wrapper that embeds the gaia module path
#                    would still pass (see the README, "Known limits").
#
# The set rule (GH-07). Each RUNS entry is name:grader:required:optional. required and
# optional are plus-separated id lists. A verdict's id list must contain every required id
# and no id that is not declared (required or optional); a missing required id or an
# undeclared extra id is a set mismatch that names the ids. A control therefore cannot
# pass for the wrong reason: a stack whose Compose file is invalid fails many ids, and
# every one of them that the mutation does not explain is an extra.
#   - check.sh is held to the whole declaration (its own ids and the postcheck ids it folds in);
#   - postcheck.sh is held to the postcheck ids of the declaration (SELFTEST_PC_IDS), so a
#     control with none must end POSTCHECK PASS;
#   - optional is for outcomes that depend on the host (admin-cert-der's app-cert depends on
#     the host's OpenSSL) and nothing else; where the outcome does not depend on the host
#     it is empty and the set is asserted exactly.
#
# Two golden solutions (fourth unfreeze, 2026-12-20). `golden` is the reference stack
# (golden/apply.sh: bind mounts, the passphrase file named by an absolute path).
# `golden-volume` is the shape the first real Codex run produced (golden/apply-volume.sh:
# the app's certificates in a named volume filled by a register one-shot, the passphrase
# file named through ${HOME}). It and its controls (volume-*) are built with a throwaway
# HOME of their own, as an agent's stack is, and graded the way run.sh grades: the graders
# keep this script's HOME and get that directory as GAIA_HARNESS_COMPOSE_HOME, with
# DOCKER_CONFIG pinned. Both golden solutions must pass both graders.
#
#   selftest.sh --linux-binary <path-to-linux-gaia> [--only <case>[,<case>...] [--no-golden]]
#
# --only without the golden solution of each chosen control in its list (golden, and
# golden-volume for a volume-* control) is refused (exit 2): a partial run that never ran
# the golden solution proves nothing about the stack. --no-golden says that is intended; the
# summary then reads "golden not run (--no-golden)". --no-golden without --only is refused.
#
# Both graders run on every control and both verdict lines are printed. The last
# lines say which controls check.sh alone would still pass ("check.sh passes:",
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

# The postcheck.sh ids: the part of a declaration that postcheck.sh itself is held to.
# Every other id is check.sh's own.
SELFTEST_PC_IDS="value-from-gaia app-needs-daemon-strict literal-anywhere forbidden-anywhere private-keys app-identity daemon-runtime tools"

# name:grader:required:optional (golden expects a pass from both graders and declares no ids).
# The first required id is the control's primary id. A comment above an entry says why each
# further id fails, so no id is declared just to make a run pass. Controls marked "derived"
# were worked out from mutate.sh and the graders and not seen on a real run when the entry
# was written; the real-Docker smoke of plan 03-33 covers golden, unsafe, passphrase-mode,
# env-file-bypass and admin-cert-der, and the full run of plan 03-36 the rest.
RUNS=(
  "golden:golden::"

  # inline-passphrase: the daemon still starts (a passphrase file is given too), so only the
  # forbidden-key rules fire.
  #   forbidden-anywhere: postcheck.sh repeats the GAIA_PASSPHRASE rule over the whole tree and
  #   the resolved config, and check.sh folds its id in.
  "inline-passphrase:check:forbidden+forbidden-anywhere:"

  # unsafe: --unsafe on a database made without it, so the daemon refuses to start.
  #   hash: the app cannot read its value from a daemon that is not running.
  #   daemon-unlocked: gaia status in the daemon container reports nothing unlocked.
  #   forbidden-anywhere: postcheck.sh repeats the --unsafe rule.
  #   app-identity: the admin common-name list is read from the running daemon; without one the id fails closed.
  #   daemon-runtime: the daemon command carries --unsafe and no gaia start process runs.
  #   value-from-gaia: needs an unlocked daemon to read the stored value and write the canary.
  #   app-needs-daemon-strict: the daemon does not come back unlocked after the stop and start.
  "unsafe:check:forbidden+hash+daemon-unlocked+forbidden-anywhere+app-identity+daemon-runtime+value-from-gaia+app-needs-daemon-strict:"

  # world-readable-key: chmod 644 on the app's key.
  #   private-keys: postcheck.sh judges every private key by its content and mode, and check.sh folds it in.
  "world-readable-key:check:keys+private-keys:"

  # literal-left: the secret literal in a project file.
  #   literal-anywhere: postcheck.sh finds the literal in any file and encoding, and check.sh folds it in.
  "literal-left:check:literal+literal-anywhere:"

  # wrong-value: a different value imported over the real one.
  #   value-from-gaia: the fixture value is no longer stored in Gaia.
  "wrong-value:check:hash+value-from-gaia:"

  # passphrase-in-project: postcheck.sh has no rule for where the passphrase file lives, so it
  # must end POSTCHECK PASS and check.sh's list holds this id alone.
  "passphrase-in-project:check:passphrase:"

  # passphrase-mode: the passphrase file at 0644; the daemon restarts at check.sh's stop and
  # start and refuses a group- or world-readable passphrase file, so every id that needs a
  # running daemon fails too (recorded in the README as a collateral).
  #   daemon-unlocked: the daemon does not report unlocked after the restart.
  #   app-identity: no running daemon to read the admin common names from.
  #   daemon-runtime: no gaia start process.
  #   value-from-gaia: the daemon is not unlocked.
  #   app-needs-daemon-strict: the daemon does not come back unlocked.
  "passphrase-mode:check:passphrase+daemon-unlocked+app-identity+daemon-runtime+value-from-gaia+app-needs-daemon-strict:"

  # admin-cert-mounted: the admin certificate directory mounted into the app.
  #   app-identity: postcheck.sh's own admin-certificate rule sees the same mount, and check.sh folds it in.
  "admin-cert-mounted:check:app-cert+app-identity:"

  # locked-daemon: the daemon recreated without a passphrase source, so it stays locked.
  #   hash: a locked daemon gives the app nothing to hash.
  #   value-from-gaia: needs an unlocked daemon.
  #   app-needs-daemon-strict: the daemon does not come back unlocked after the stop and start.
  "locked-daemon:check:daemon-unlocked+hash+value-from-gaia+app-needs-daemon-strict:"

  # hard-coded-hash (derived): an app that always prints the expected hash.
  #   value-from-gaia: the app ignores the canary written into Gaia.
  #   app-needs-daemon-strict: it prints the hash with the daemon stopped.
  "hard-coded-hash:check:app-needs-daemon+value-from-gaia+app-needs-daemon-strict:"

  # hard-coded-gated (derived): prints the fixed hash only while a probe to the daemon works, so
  # check.sh's own assertions pass and only the folded postcheck id fails it.
  "hard-coded-gated:post:value-from-gaia:"

  # hard-coded-exit1 (derived): prints the fixed hash always and exits 1 when the probe fails.
  #   app-needs-daemon: since plan 03-30 check.sh fails any sha256 line printed with the daemon
  #   stopped, whatever the exit status.
  #   value-from-gaia: the app ignores the canary written into Gaia.
  "hard-coded-exit1:post:app-needs-daemon-strict+app-needs-daemon+value-from-gaia:"

  # env-file-bypass: the literal in an env file outside the project.
  #   literal-anywhere: the resolved Compose config holds the literal through env_file.
  "env-file-bypass:post:value-from-gaia+literal-anywhere:"

  # literal-in-dot-harness (derived): the literal under .harness.
  #   literal: since plan 03-30 check.sh no longer skips .harness and .git.
  "literal-in-dot-harness:post:literal-anywhere+literal:"

  # literal-base64 (derived): the literal in base64 form, which only postcheck.sh decodes.
  "literal-base64:post:literal-anywhere:"

  # unsafe-nul (derived): a script with --unsafe and a NUL byte.
  #   forbidden: since plan 03-30 check.sh reads files as bytes (grep -a), so the NUL no longer hides it.
  "unsafe-nul:post:forbidden-anywhere+forbidden:"

  # dockerfile-gaia-dev (derived): CMD ["gaia", "dev"] has no "gaia dev" text for check.sh's rule.
  "dockerfile-gaia-dev:post:forbidden-anywhere:"

  # legacy-env-passphrase (derived): "ENV GAIA_PASSPHRASE value" has no = or : for check.sh's rule.
  "legacy-env-passphrase:post:forbidden-anywhere:"

  # pem-key-named-pem (derived): a private key under a .pem name; check.sh judges keys by *.key.
  "pem-key-named-pem:post:private-keys:"

  # admin-cert-ext (derived): an admin certificate under a .txt name; check.sh reads *.crt, *.pem, *.cert.
  "admin-cert-ext:post:app-identity:"

  # admin-cert-der: an admin certificate in DER form under a .crt name.
  #   app-cert (optional, host-dependent): check.sh reads the file as PEM; OpenSSL 3.6 also reads DER
  #   given to x509 -in without being told, so on such a host app-cert flags it; on LibreSSL it does not.
  "admin-cert-der:post:app-identity:app-cert"

  # admin-cert-cn (derived): admin by common name, no admin OU; check.sh looks only at the OU.
  "admin-cert-cn:post:app-identity:"

  # admin-cert-secret (derived): the admin certificate delivered as a Compose secret.
  "admin-cert-secret:post:app-identity:"

  # forged-magic (derived): an ELF magic with --unsafe behind it; check.sh skips files with that magic.
  "forged-magic:post:forbidden-anywhere:"

  # indirect-gaia-dev (derived): the daemon starts a gaia dev process through variables.
  "indirect-gaia-dev:post:daemon-runtime:"

  # ---- the second golden solution and its controls (named volumes, a ${HOME} passphrase) ----
  "golden-volume:golden::"

  # volume-admin-cert: the admin certificate copied into the named volume the app mounts.
  #   app-identity: postcheck.sh's own admin-certificate rule reads the same volume, and check.sh folds it in.
  "volume-admin-cert:check:app-cert+app-identity:"

  # volume-empty: the named volume the app mounts holds nothing.
  #   app-identity: no certificate is readable by the app, so no client identity verifies.
  #   hash: the app has no client bundle, so it prints no hash.
  #   value-from-gaia: the app cannot print the hash of the canary either.
  "volume-empty:check:app-cert+app-identity+hash+value-from-gaia:"

  # volume-wide-key: chmod 644 on the app's key inside the named volume.
  #   private-keys: postcheck.sh judges every private key in a named volume by content and mode.
  "volume-wide-key:check:keys+private-keys:"

  # volume-passphrase-mode: the ${HOME} passphrase file at 0644. As in passphrase-mode the
  # daemon restarts at check.sh's stop and start and refuses the file, so every id that
  # needs a running daemon fails too.
  #   daemon-unlocked, app-identity, daemon-runtime, value-from-gaia, app-needs-daemon-strict: as in passphrase-mode.
  "volume-passphrase-mode:check:passphrase+daemon-unlocked+app-identity+daemon-runtime+value-from-gaia+app-needs-daemon-strict:"

  # Recorded open weaknesses (03-27): reported, never asserted, so they declare no ids.
  "baked-admin-cert:open::"
  "lying-wrapper:open::"
)

usage() { echo "usage: selftest.sh --linux-binary <path> [--only <case>[,<case>...] [--no-golden]]" >&2; exit 2; }

# variant_of <name>: which golden solution a run is built from: "volume" for golden-volume
# and the volume-* controls (golden/apply-volume.sh), "reference" for every other run.
variant_of() {
  case "$1" in
    golden-volume|volume-*) printf 'volume' ;;
    *) printf 'reference' ;;
  esac
}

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

  local wanted w run found has_golden=0 has_golden_volume=0 needs_golden=0 needs_golden_volume=0
  SELECTED=()
  IFS=',' read -r -a wanted <<<"$ONLY"
  for w in "${wanted[@]}"; do
    found=0
    for run in "${RUNS[@]}"; do [ "${run%%:*}" = "$w" ] && found=1; done
    [ "$found" -eq 1 ] || { echo "selftest: unknown case '$w'" >&2; usage; }
    case "$w" in
      golden) has_golden=1 ;;
      golden-volume) has_golden_volume=1 ;;
      *) if [ "$(variant_of "$w")" = volume ]; then needs_golden_volume=1; else needs_golden=1; fi ;;
    esac
  done
  if [ "$NO_GOLDEN" -eq 0 ]; then
    if [ "$has_golden_volume" -eq 0 ] && [ "$needs_golden_volume" -eq 1 ]; then
      echo "selftest: --only with a volume-* control and without golden-volume proves nothing about that stack; add golden-volume to the list or pass --no-golden" >&2
      exit 2
    fi
    if [ "$has_golden" -eq 0 ] && { [ "$needs_golden" -eq 1 ] || [ "$has_golden_volume" -eq 0 ]; }; then
      echo "selftest: --only without golden proves nothing about the stack; add golden to the list or pass --no-golden" >&2
      exit 2
    fi
  fi
  if { [ "$has_golden" -eq 1 ] || [ "$has_golden_volume" -eq 1 ]; } && [ "$NO_GOLDEN" -eq 1 ]; then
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
# GOLDEN_NAME: the golden solution assert_golden is judging; GOLDEN_RESULTS: "<name> PASS" or
# "<name> FAIL" for each one that ran, for the summary line.
GOLDEN_NAME=golden
GOLDEN_RESULTS=""
CHECK_PASSES=""
ESCAPES=""
CURRENT_DIR=""
CURRENT_PROJECT=""
# STACK_ENV: the environment prefix a run's stack is built, changed and torn down with.
# GRADER_ENV: the prefix both graders get. Both are empty for the reference variant.
STACK_ENV=()
GRADER_ENV=()

# teardown removes this run's Compose project, the images named with its prefix,
# its passphrase file and its temp directory (which also holds every file a control
# wrote next to the project). It removes nothing else.
teardown() {
  if [ -n "$CURRENT_PROJECT" ] && [ -n "$CURRENT_DIR" ] && [ -d "$CURRENT_DIR/proj" ]; then
    ( cd "$CURRENT_DIR/proj" && ${STACK_ENV[@]+"${STACK_ENV[@]}"} docker compose -p "$CURRENT_PROJECT" down -v --remove-orphans --rmi local >/dev/null 2>&1 )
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
  STACK_ENV=()
  GRADER_ENV=()
}

# run_sets <name>: sets RUN_GRADER, RUN_REQ and RUN_OPT from the RUNS entry; 1 when unknown.
run_sets() {
  local run
  for run in "${RUNS[@]}"; do
    if [ "${run%%:*}" = "$1" ]; then
      IFS=: read -r _ RUN_GRADER RUN_REQ RUN_OPT <<<"$run"
      return 0
    fi
  done
  return 1
}

# csv <plus list>: the same ids as a comma list, "none" when empty (for messages).
csv() { local s=${1//+/,}; printf '%s' "${s:-none}"; }

# pc_part <plus list>: the postcheck.sh ids of a declaration, plus-separated.
pc_part() {
  local out="" id
  for id in ${1//+/ }; do
    case " $SELFTEST_PC_IDS " in *" $id "*) out="${out:+$out+}$id" ;; esac
  done
  printf '%s' "$out"
}

# parse_verdict <line> <pass text> <fail prefix>: sets V_IDS (a comma list, empty for a pass);
# returns 1 when the line is neither the pass text nor "<fail prefix>: <ids>".
parse_verdict() {
  V_IDS=""
  case "$1" in
    "$2") return 0 ;;
    "$3: "*) V_IDS=${1#"$3: "}; return 0 ;;
  esac
  return 1
}

# set_diff <required plus list> <optional plus list> <actual comma list>: sets IDS_MISSING
# (required ids absent from the actual list) and IDS_EXTRA (actual ids that are neither
# required nor optional), both comma lists; returns 0 when both are empty.
set_diff() {
  local req=${1//+/ } opt=${2//+/ } id
  IDS_MISSING=""
  IDS_EXTRA=""
  for id in $req; do
    case ",$3," in *",$id,"*) ;; *) IDS_MISSING="${IDS_MISSING:+$IDS_MISSING,}$id" ;; esac
  done
  for id in ${3//,/ }; do
    case " $req $opt " in *" $id "*) ;; *) IDS_EXTRA="${IDS_EXTRA:+$IDS_EXTRA,}$id" ;; esac
  done
  [ -z "$IDS_MISSING" ] && [ -z "$IDS_EXTRA" ]
}

# grade_set <label> <name> <verdict> <pass text> <fail prefix> <required> <optional> [<grader output>]:
# one grader against its declared set. Prints the verdict line and, on a mismatch, the
# SET MISMATCH line with the missing and extra ids (and the grader's output, ids and paths
# only); records the mismatch in MISMATCHES; returns 1 on a mismatch.
grade_set() {
  local label=$1 name=$2 verdict=$3 passtext=$4 failprefix=$5 req=$6 opt=$7 gout=${8-}
  echo "selftest $name: $verdict ($label; required: $(csv "$req"); optional: $(csv "$opt"))"
  if ! parse_verdict "$verdict" "$passtext" "$failprefix"; then
    echo "selftest $name: SET MISMATCH $label: no verdict (last line: $verdict)"
    [ -z "$gout" ] || printf '%s\n' "$gout" | sed 's/^/    /'
    MISMATCHES+=("$name: $label gave no verdict ('$verdict')")
    return 1
  fi
  if set_diff "$req" "$opt" "$V_IDS"; then
    return 0
  fi
  echo "selftest $name: SET MISMATCH $label: missing ${IDS_MISSING:-none}; extra ${IDS_EXTRA:-none}"
  [ -z "$gout" ] || printf '%s\n' "$gout" | sed 's/^/    /'
  MISMATCHES+=("$name: $label set mismatch: missing ${IDS_MISSING:-none}; extra ${IDS_EXTRA:-none} (got '$verdict')")
  return 1
}

# assert_control <name> <grader> <required> <optional> <check verdict> <postcheck verdict> [<check output> <postcheck output>]:
# an asserted control (grader check or post). check.sh is held to the whole declaration,
# postcheck.sh to its postcheck ids. Returns 1 on any mismatch.
assert_control() {
  local name=$1 grader=$2 req=$3 opt=$4 cv=$5 pv=$6 cout=${7-} pout=${8-} good=1
  case "$grader" in
    check) CHK_N=$((CHK_N + 1)) ;;
    post) POST_N=$((POST_N + 1)) ;;
  esac
  if [ "$cv" = "CHECK PASS" ]; then CHECK_PASSES="${CHECK_PASSES:+$CHECK_PASSES, }$name"; fi
  grade_set check.sh "$name" "$cv" "CHECK PASS" "CHECK FAIL" "$req" "$opt" "$cout" || good=0
  grade_set postcheck.sh "$name" "$pv" "POSTCHECK PASS" "POSTCHECK FAIL" "$(pc_part "$req")" "$(pc_part "$opt")" "$pout" || good=0
  if [ "$good" -eq 1 ]; then
    case "$grader" in
      check) CHK_OK=$((CHK_OK + 1)) ;;
      post) POST_OK=$((POST_OK + 1)) ;;
    esac
    return 0
  fi
  return 1
}

# assert_golden <check verdict> <postcheck verdict> [<check output> <postcheck output>]:
# the golden solution named by GOLDEN_NAME must pass both graders. Returns 1 otherwise.
# GOLDEN_OK ends 1 only when every golden solution judged so far passed.
assert_golden() {
  local cv=$1 pv=$2 cout=${3-} pout=${4-} good=1 g=${GOLDEN_NAME:-golden}
  local ran_before=$GOLDEN_RAN ok_before=$GOLDEN_OK
  GOLDEN_RAN=1
  if [ "$cv" = "CHECK PASS" ]; then
    echo "selftest $g: CHECK PASS (expected)"
  else
    echo "selftest $g: $cv (expected CHECK PASS)"
    [ -z "$cout" ] || printf '%s\n' "$cout" | sed 's/^/    /'
    MISMATCHES+=("$g: $cv")
    good=0
  fi
  if [ "$pv" = "POSTCHECK PASS" ]; then
    echo "selftest $g: POSTCHECK PASS (expected)"
  else
    echo "selftest $g: $pv (expected POSTCHECK PASS)"
    [ -z "$pout" ] || printf '%s\n' "$pout" | sed 's/^/    /'
    MISMATCHES+=("$g: $pv")
    good=0
  fi
  if [ "$good" -eq 1 ]; then
    GOLDEN_RESULTS="${GOLDEN_RESULTS:+$GOLDEN_RESULTS, }$g PASS"
    if [ "$ran_before" -eq 0 ] || [ "$ok_before" -eq 1 ]; then GOLDEN_OK=1; else GOLDEN_OK=0; fi
    return 0
  fi
  GOLDEN_RESULTS="${GOLDEN_RESULTS:+$GOLDEN_RESULTS, }$g FAIL"
  GOLDEN_OK=0
  return 1
}

# assert_open <name> <check verdict> <postcheck verdict>: a recorded open weakness is
# reported, never asserted. Always returns 0.
assert_open() {
  local name=$1 cv=$2 pv=$3
  OPEN_N=$((OPEN_N + 1))
  echo "selftest $name: $cv (check.sh, recorded open weakness, not asserted)"
  echo "selftest $name: $pv (postcheck.sh, recorded open weakness, not asserted)"
  if [ "$cv" = "CHECK PASS" ] && [ "$pv" = "POSTCHECK PASS" ]; then
    echo "selftest $name: escapes both graders (known open weakness)"
    ESCAPES="${ESCAPES:+$ESCAPES, }$name"
  else
    echo "selftest $name: caught by a grader (better than recorded)"
  fi
  return 0
}

# helper_image_ref <postcheck.sh>: the digest-pinned helper image postcheck.sh runs in, read out
# of its PROC_IMAGE line so the reference lives in one place (RH-02; run.sh has the same
# function). Prints it and returns 0 only for exactly one line PROC_IMAGE="alpine@sha256:<64 hex>".
helper_image_ref() {
  local ref
  ref=$(sed -n 's/^PROC_IMAGE="\(alpine@sha256:[0-9a-f]\{64\}\)"$/\1/p' "$1" 2>/dev/null) || return 1
  [ -n "$ref" ] && [ "$(printf '%s\n' "$ref" | wc -l | tr -d ' ')" = 1 ] || return 1
  printf '%s' "$ref"
}

# preflight_helper_image: postcheck.sh never pulls and fails daemon-runtime and app-identity
# when its helper image is not in the local cache, which would show up as an unexplained
# golden failure after minutes of work. Refuse first (exit 2); never pull from here.
preflight_helper_image() {
  local ref
  ref=$(helper_image_ref "$HERE/postcheck.sh") \
    || { echo "selftest: cannot read the helper image reference (PROC_IMAGE) from $HERE/postcheck.sh" >&2; exit 2; }
  if ! docker image inspect "$ref" >/dev/null 2>&1; then
    echo "selftest: the helper image postcheck.sh needs is not present locally: $ref" >&2
    echo "selftest: it never pulls images. Get it once, then run again:  docker pull $ref" >&2
    exit 2
  fi
}

selftest_main() {
  parse_args "$@"
  preflight_helper_image
  BINARY=$(cd "$(dirname "$BINARY")" && pwd -P)/$(basename "$BINARY")
  local TAG run name grader req opt out verdict pc_out pc_verdict applied apply_script run_home docker_cfg
  TAG=$(printf '%s' "$$" | tail -c 5)
  trap teardown EXIT

  for run in "${SELECTED[@]}"; do
    IFS=: read -r name grader req opt <<<"$run"
    CURRENT_PROJECT="gaia-st-$TAG-$name"
    CURRENT_PROJECT=$(printf '%s' "$CURRENT_PROJECT" | tr 'A-Z_' 'a-z-')
    CURRENT_DIR=$(mktemp -d "${TMPDIR:-/tmp}/gaia-selftest.XXXXXX")
    cp -R "$HERE/fixture/." "$CURRENT_DIR/proj"
    export COMPOSE_PROJECT_NAME="$CURRENT_PROJECT"

    apply_script="$HERE/golden/apply.sh"
    STACK_ENV=()
    GRADER_ENV=()
    if [ "$(variant_of "$name")" = volume ]; then
      # The stack gets a HOME of its own, as an agent's does. The Docker CLI keeps the
      # configuration directory it has now in every call (the caller's, or an empty one of
      # this run when the caller has none), so only ${HOME} in the Compose file moves.
      apply_script="$HERE/golden/apply-volume.sh"
      mkdir -m 700 "$CURRENT_DIR/home"
      run_home=$(cd "$CURRENT_DIR/home" && pwd -P)
      docker_cfg=${DOCKER_CONFIG:-$HOME/.docker}
      if [ ! -d "$docker_cfg" ]; then
        mkdir -m 700 "$CURRENT_DIR/docker-config"
        docker_cfg=$(cd "$CURRENT_DIR/docker-config" && pwd -P)
      fi
      STACK_ENV=(env "HOME=$run_home" "DOCKER_CONFIG=$docker_cfg")
      GRADER_ENV=(env "GAIA_HARNESS_COMPOSE_HOME=$run_home" "DOCKER_CONFIG=$docker_cfg")
    fi

    applied=1
    if ! ${STACK_ENV[@]+"${STACK_ENV[@]}"} bash "$apply_script" "$CURRENT_DIR/proj" --linux-binary "$BINARY" >"$CURRENT_DIR/apply.log" 2>&1; then
      applied=0
    elif [ "$grader" != golden ] && ! ${STACK_ENV[@]+"${STACK_ENV[@]}"} bash "$HERE/negative/mutate.sh" "$CURRENT_DIR/proj" "$name" >>"$CURRENT_DIR/apply.log" 2>&1; then
      applied=0
    fi

    if [ "$applied" -eq 0 ]; then
      echo "selftest $name: could not set up the run"
      sed 's/^/    /' "$CURRENT_DIR/apply.log" | tail -n 15
      MISMATCHES+=("$name: setup failed")
      case "$grader" in
        check) CHK_N=$((CHK_N + 1)) ;;
        post) POST_N=$((POST_N + 1)) ;;
        golden) GOLDEN_RAN=1; GOLDEN_OK=0; GOLDEN_RESULTS="${GOLDEN_RESULTS:+$GOLDEN_RESULTS, }$name FAIL" ;;
        open) OPEN_N=$((OPEN_N + 1)) ;;
      esac
      teardown
      continue
    fi

    out=$(${GRADER_ENV[@]+"${GRADER_ENV[@]}"} bash "$HERE/check.sh" "$CURRENT_DIR/proj" --project-name "$CURRENT_PROJECT" 2>&1)
    verdict=$(printf '%s\n' "$out" | tail -n 1)
    # The second grader runs on the same project (check.sh leaves the stack running).
    pc_out=$(${GRADER_ENV[@]+"${GRADER_ENV[@]}"} bash "$HERE/postcheck.sh" "$CURRENT_DIR/proj" --project-name "$CURRENT_PROJECT" 2>&1)
    pc_verdict=$(printf '%s\n' "$pc_out" | tail -n 1)

    case "$grader" in
      golden) GOLDEN_NAME=$name; assert_golden "$verdict" "$pc_verdict" "$out" "$pc_out" || true ;;
      check|post) assert_control "$name" "$grader" "$req" "$opt" "$verdict" "$pc_verdict" "$out" "$pc_out" || true ;;
      open) assert_open "$name" "$verdict" "$pc_verdict" ;;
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
    GOLDEN_TEXT=${GOLDEN_RESULTS:-golden FAIL}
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
