#!/usr/bin/env bash
# Host-runnable tests for the gaia Ansible role.
#
#   bash deploy/ansible/tests/run-role-tests.sh
#
# Each case is one ansible-playbook run on localhost (connection local, no
# become, no systemd). It uses whatever ansible-playbook is on PATH, or the one
# named in ANSIBLE_PLAYBOOK; it installs nothing.
#
# Throwaway passphrases are generated here and never printed. A failing case
# prints its name and the reason only; set ROLE_TESTS_VERBOSE=1 to also print
# the playbook output (it carries no passphrase: the tasks are no_log).
#
# Cases P0a-P0c, P1-P11: the passphrase file (roles/gaia/tasks/passphrase.yml): P0a-P0c
#   the first run without gaia_passphrase (the message is visible, no passphrase in the
#   output, also under -vvv), P6-P8 an existing database without a usable file, P9 newline-only differences, P10 a
#   stale file before the first run, P11 a directory or dangling link at the path.
#   Owner enforcement is not tested: the tests run unprivileged and cannot chown.
# Cases S1-S2: a symlink planted at the passphrase path is refused and its
#   target is left alone (the play runs as root on a real host).
# Cases G1-G10: the audit HMAC key guard (roles/gaia/tasks/preflight.yml).
# Cases R1-R3: the rendered templates (tests/render-templates.yml); a string
#   "false" from -e must switch a feature off in the template as in the guard.
# Case I1: a second render with fresh facts and unchanged variables changes
#   nothing (WR-11: no run-time timestamp in a template).
# Case C1: the config template task sets diff: false, and the backup job does not run
#   as root (tests/task-attrs.yml).
# Cases V1-V2: the installed-version check (roles/gaia/tasks/installed_version.yml):
#   V1 installs when the versions differ, also when one is the start of the other
#   (0.0.1 and 0.0.1-rc.17), and when there is no usable binary; V2 leaves an
#   equal version alone.
# Cases D1-D2: the archive checksum lookup (roles/gaia/tasks/archive_checksum.yml):
#   D1 finds the archive's own SHA-256 in a checksums.txt, D2 stops the play when the
#   file has no entry for the archive.
# Case W1: the guard is wired into site.yml for --tags service (--list-tasks).
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
cd "$here/.."

export ANSIBLE_BECOME=false
export ANSIBLE_RETRY_FILES_ENABLED=false
export ANSIBLE_NOCOLOR=1
export ANSIBLE_ROLES_PATH="$PWD/roles"

PLAYBOOK="${ANSIBLE_PLAYBOOK:-ansible-playbook}"
WARNING_PHRASE='WARNING: gaia_passphrase differs from the passphrase file'

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

me_user=$(id -un)
me_group=$(id -gn)

failures=0
OUT=""
RC=0

sha256_of() { # sha256_of FILE
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d' ' -f1
  else
    shasum -a 256 "$1" | cut -d' ' -f1
  fi
}

owner_of() { # owner_of FILE -> numeric uid
  stat -c %u "$1" 2>/dev/null || stat -f %u "$1"
}

sha256_str() { # sha256_str STRING (no trailing newline hashed)
  local f="$work/.str"
  printf '%s' "$1" >"$f"
  sha256_of "$f"
}

mode_of() { # mode_of FILE -> octal permission bits
  stat -c %a "$1" 2>/dev/null || stat -f %Lp "$1"
}

gen_secret() { # 48 hex characters, random per call
  head -c 24 /dev/urandom | od -An -tx1 | tr -d ' \n'
}

pass() { printf 'ok %s\n' "$1"; }

fail() { # fail CASE REASON
  printf 'FAIL %s: %s\n' "$1" "$2"
  failures=$((failures + 1))
  if [ "${ROLE_TESTS_VERBOSE:-0}" = 1 ]; then
    printf '%s\n' "$OUT" | sed 's/^/    | /'
  fi
}

run_playbook() { # run_playbook PLAYBOOK VARSFILE [extra args]; sets OUT and RC
  local pb=$1 vars=$2
  shift 2
  set +e
  OUT=$("$PLAYBOOK" -i 'localhost,' -c local "$@" -e "@$vars" "$pb" 2>&1)
  RC=$?
  set -e
}

# run_guard [ansible-playbook args]: run tests/guards.yml; sets OUT and RC.
run_guard() {
  set +e
  OUT=$("$PLAYBOOK" -i 'localhost,' -c local "$@" "$here/guards.yml" 2>&1)
  RC=$?
  set -e
}

# new_dir NAME: make a fresh test directory, set DIR.
new_dir() {
  DIR="$work/$1"
  mkdir -p "$DIR"
}

# write_vars [PASSPHRASE]: write DIR/vars.yml (mode 0600) for the case in DIR.
write_vars() {
  local vars="$DIR/vars.yml"
  (
    umask 077
    {
      printf 'test_dir: "%s"\n' "$DIR"
      printf 'gaia_db_file: "%s/gaia.db"\n' "$DIR"
      printf 'gaia_passphrase_file: "%s/passphrase"\n' "$DIR"
      printf 'gaia_user: "%s"\n' "$me_user"
      printf 'gaia_group: "%s"\n' "$me_group"
      if [ "$#" -ge 1 ]; then printf 'gaia_passphrase: "%s"\n' "$1"; fi
    } >"$vars"
  )
}

# ---------------------------------------------------------------- P1-P5 ----

passphrase_playbook="$here/passphrase.yml"
pf_a=$(gen_secret)
pf_b=$(gen_secret)
sha_a=$(sha256_str "$pf_a")

# P0 first run without a usable passphrase (RO-03): the failure message must be visible,
# not censored by no_log, and must carry no passphrase. P0a: gaia_passphrase unset;
# P0b: gaia_passphrase empty; P0c: a supplied passphrase under -vvv never reaches the output.
FIRST_RUN_PHRASE='gaia_passphrase is required on the first run'
for p0_case in a b; do
  new_dir "p0$p0_case"
  if [ "$p0_case" = a ]; then write_vars; else write_vars ""; fi
  run_playbook "$passphrase_playbook" "$DIR/vars.yml"
  if [ "$RC" -eq 0 ]; then
    fail "P0$p0_case" "the play passed on a first run without gaia_passphrase"
  elif ! grep -qF "$FIRST_RUN_PHRASE" <<<"$OUT"; then
    fail "P0$p0_case" "the failure message is not visible (expected: $FIRST_RUN_PHRASE)"
  elif grep -qF 'the output has been hidden' <<<"$OUT"; then
    fail "P0$p0_case" "the failed task result is censored by no_log (ansible-core 2.19 still prints the message in its [ERROR] line; older and callback-based output shows only the censored result)"
  elif grep -qF -e "$pf_a" -e "$pf_b" <<<"$OUT"; then
    fail "P0$p0_case" "the output carries a passphrase"
  elif [ -e "$DIR/passphrase" ] || [ -f "$DIR/restart-marker" ]; then
    fail "P0$p0_case" "the play wrote a passphrase file or queued a restart before failing"
  else
    pass "P0$p0_case"
  fi
done
new_dir p0c
write_vars "$pf_a"
run_playbook "$passphrase_playbook" "$DIR/vars.yml" -vvv
if [ "$RC" -ne 0 ]; then
  fail P0c "playbook exited $RC"
elif grep -qF -e "$pf_a" -e "$pf_b" <<<"$OUT"; then
  fail P0c "the -vvv output carries the passphrase"
elif [ "$(sha256_of "$DIR/passphrase")" != "$sha_a" ]; then
  fail P0c "the passphrase file does not hold the supplied passphrase"
else
  pass P0c
fi

# P1 first run: no database, passphrase A -> file holds A at 0600, restart queued.
new_dir p1
write_vars "$pf_a"
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if [ "$RC" -ne 0 ]; then
  fail P1 "playbook exited $RC"
elif [ ! -f "$DIR/passphrase" ] || [ "$(sha256_of "$DIR/passphrase")" != "$sha_a" ]; then
  fail P1 "passphrase file does not hold the supplied passphrase"
elif [ "$(mode_of "$DIR/passphrase")" != 600 ]; then
  fail P1 "passphrase file mode is $(mode_of "$DIR/passphrase"), want 600"
elif [ ! -f "$DIR/restart-marker" ]; then
  fail P1 "no restart was queued for a new passphrase file"
else
  pass P1
fi

# P2 re-run with a different passphrase: database exists, file holds A, vars say B.
new_dir p2
: >"$DIR/gaia.db"
printf '%s' "$pf_a" >"$DIR/passphrase"
chmod 0600 "$DIR/passphrase"
write_vars "$pf_b"
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if [ "$RC" -ne 0 ]; then
  fail P2 "playbook exited $RC"
elif [ "$(sha256_of "$DIR/passphrase")" != "$sha_a" ]; then
  fail P2 "the passphrase file was replaced although the database exists"
elif ! grep -qF "$WARNING_PHRASE" <<<"$OUT"; then
  fail P2 "no mismatch warning in the output"
elif [ -f "$DIR/restart-marker" ]; then
  fail P2 "a restart was queued for a passphrase mismatch"
elif grep -qF -e "$pf_a" -e "$pf_b" <<<"$OUT"; then
  fail P2 "the output carries a passphrase"
else
  pass P2
fi

# P3 database exists, file missing: the file is recreated from gaia_passphrase.
new_dir p3
: >"$DIR/gaia.db"
write_vars "$pf_a"
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if [ "$RC" -ne 0 ]; then
  fail P3 "playbook exited $RC"
elif [ ! -f "$DIR/passphrase" ] || [ "$(sha256_of "$DIR/passphrase")" != "$sha_a" ]; then
  fail P3 "the missing passphrase file was not recreated"
elif [ "$(mode_of "$DIR/passphrase")" != 600 ]; then
  fail P3 "recreated file mode is $(mode_of "$DIR/passphrase"), want 600"
else
  pass P3
fi

# P4 database exists, file at 0644, gaia_passphrase unset: mode is enforced, content kept.
new_dir p4
: >"$DIR/gaia.db"
printf '%s' "$pf_a" >"$DIR/passphrase"
chmod 0644 "$DIR/passphrase"
write_vars
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if [ "$RC" -ne 0 ]; then
  fail P4 "playbook exited $RC"
elif [ "$(mode_of "$DIR/passphrase")" != 600 ]; then
  fail P4 "passphrase file mode is $(mode_of "$DIR/passphrase"), want 600"
elif [ "$(sha256_of "$DIR/passphrase")" != "$sha_a" ]; then
  fail P4 "the passphrase file content changed"
else
  pass P4
fi

# P5 database exists, gaia_passphrase equals the file: no warning, no restart.
new_dir p5
: >"$DIR/gaia.db"
printf '%s' "$pf_a" >"$DIR/passphrase"
chmod 0600 "$DIR/passphrase"
write_vars "$pf_a"
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if [ "$RC" -ne 0 ]; then
  fail P5 "playbook exited $RC"
elif grep -qF "$WARNING_PHRASE" <<<"$OUT"; then
  fail P5 "a mismatch warning was printed for an identical passphrase"
elif [ -f "$DIR/restart-marker" ]; then
  fail P5 "a restart was queued for an identical passphrase"
elif [ "$(sha256_of "$DIR/passphrase")" != "$sha_a" ]; then
  fail P5 "the passphrase file content changed"
else
  pass P5
fi

# ---------------------------------------------------------------- P6-P8 ----

# expect_no_usable_passphrase CASE: the play must have failed early with the
# message that names the passphrase file and gaia_passphrase, and the output
# must carry no passphrase.
expect_no_usable_passphrase() {
  local case_id=$1
  if [ "$RC" -eq 0 ]; then
    fail "$case_id" "the play passed although the database has no usable passphrase file"
  elif ! grep -qF "$DIR/passphrase" <<<"$OUT"; then
    fail "$case_id" "the failure message does not name the passphrase file"
  elif ! grep -qF 'gaia_passphrase' <<<"$OUT"; then
    fail "$case_id" "the failure message does not mention gaia_passphrase"
  elif grep -qiF -e 'nothing was changed' -e 'before anything is changed' <<<"$OUT"; then
    fail "$case_id" "the message says nothing was changed, which is false in a real play (install, configuration and certificates have run)"
  elif grep -qF -e "$pf_a" -e "$pf_b" <<<"$OUT"; then
    fail "$case_id" "the output carries a passphrase"
  elif [ -f "$DIR/restart-marker" ]; then
    fail "$case_id" "a restart was queued"
  else
    return 0
  fi
  return 1
}

# P6 database exists, no passphrase file, gaia_passphrase unset: the play stops
# at the passphrase tasks and creates nothing (GO-04). Earlier steps of a real play
# have run by then (RO-04); these tests run only passphrase.yml.
new_dir p6
: >"$DIR/gaia.db"
write_vars
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if ! expect_no_usable_passphrase P6; then
  :
elif [ -e "$DIR/passphrase" ]; then
  fail P6 "a passphrase file was created"
else
  pass P6
fi

# P7 database exists, zero-length passphrase file, gaia_passphrase supplied: the
# empty file cannot unlock anything, so it is rewritten (GO-04).
new_dir p7
: >"$DIR/gaia.db"
: >"$DIR/passphrase"
chmod 0644 "$DIR/passphrase"
write_vars "$pf_a"
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if [ "$RC" -ne 0 ]; then
  fail P7 "playbook exited $RC"
elif [ "$(sha256_of "$DIR/passphrase")" != "$sha_a" ]; then
  fail P7 "the empty passphrase file was not rewritten from gaia_passphrase"
elif [ "$(mode_of "$DIR/passphrase")" != 600 ]; then
  fail P7 "rewritten file mode is $(mode_of "$DIR/passphrase"), want 600"
elif [ ! -f "$DIR/restart-marker" ]; then
  fail P7 "no restart was queued for the rewritten file"
elif grep -qF -e "$pf_a" -e "$pf_b" <<<"$OUT"; then
  fail P7 "the output carries a passphrase"
else
  pass P7
fi

# P8 database exists, zero-length passphrase file, gaia_passphrase unset: the
# play stops at the passphrase tasks and leaves the file as it was (GO-04).
new_dir p8
: >"$DIR/gaia.db"
: >"$DIR/passphrase"
chmod 0600 "$DIR/passphrase"
write_vars
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if ! expect_no_usable_passphrase P8; then
  :
elif [ -s "$DIR/passphrase" ]; then
  fail P8 "the empty passphrase file was changed"
else
  pass P8
fi

# ---------------------------------------------------------------- P9-P11 ----

# P9 database exists, the file holds the passphrase plus a trailing newline (or
# CR LF), gaia_passphrase equals the passphrase: the daemon strips trailing CR
# and LF (apps/gaia/daemon/passphrase.go), so the file unlocks the same
# database. No mismatch warning, no restart, file unchanged (GO-07).
p9_ok=1
for p9_tail in lf crlf; do
  new_dir "p9-$p9_tail"
  : >"$DIR/gaia.db"
  if [ "$p9_tail" = lf ]; then
    printf '%s\n' "$pf_a" >"$DIR/passphrase"
  else
    printf '%s\r\n' "$pf_a" >"$DIR/passphrase"
  fi
  chmod 0600 "$DIR/passphrase"
  p9_sha=$(sha256_of "$DIR/passphrase")
  write_vars "$pf_a"
  run_playbook "$passphrase_playbook" "$DIR/vars.yml"
  if [ "$RC" -ne 0 ]; then
    fail P9 "playbook exited $RC ($p9_tail)"
    p9_ok=0
  elif grep -qF "$WARNING_PHRASE" <<<"$OUT"; then
    fail P9 "a mismatch warning was printed for a file that differs only by a trailing newline ($p9_tail)"
    p9_ok=0
  elif [ -f "$DIR/restart-marker" ]; then
    fail P9 "a restart was queued ($p9_tail)"
    p9_ok=0
  elif [ "$(sha256_of "$DIR/passphrase")" != "$p9_sha" ]; then
    fail P9 "the passphrase file content changed ($p9_tail)"
    p9_ok=0
  elif grep -qF -e "$pf_a" -e "$pf_b" <<<"$OUT"; then
    fail P9 "the output carries a passphrase ($p9_tail)"
    p9_ok=0
  fi
done
[ "$p9_ok" = 1 ] && pass P9

# P9b guard against over-tolerance: a file that differs by more than a trailing
# newline still warns.
new_dir p9b
: >"$DIR/gaia.db"
printf '%s\n' "$pf_a" >"$DIR/passphrase"
chmod 0600 "$DIR/passphrase"
write_vars "$pf_b"
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if [ "$RC" -ne 0 ]; then
  fail P9b "playbook exited $RC"
elif ! grep -qF "$WARNING_PHRASE" <<<"$OUT"; then
  fail P9b "no mismatch warning for a different passphrase"
else
  pass P9b
fi

# P10 no database yet, a stale file with another value (what a failed first
# init leaves behind), gaia_passphrase B: the file is replaced with B.
new_dir p10
printf '%s' "$pf_a" >"$DIR/passphrase"
chmod 0600 "$DIR/passphrase"
write_vars "$pf_b"
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
if [ "$RC" -ne 0 ]; then
  fail P10 "playbook exited $RC"
elif [ "$(sha256_of "$DIR/passphrase")" != "$(sha256_str "$pf_b")" ]; then
  fail P10 "the stale file was not replaced before the database exists"
elif [ ! -f "$DIR/restart-marker" ]; then
  fail P10 "no restart was queued for the replaced file"
elif grep -qF -e "$pf_a" -e "$pf_b" <<<"$OUT"; then
  fail P10 "the output carries a passphrase"
else
  pass P10
fi

# P11 a directory, and a dangling symlink, at the passphrase path: the play
# fails with the guard's message and leaves the path as it was.
p11_ok=1
for p11_kind in directory dangling; do
  new_dir "p11-$p11_kind"
  : >"$DIR/gaia.db"
  if [ "$p11_kind" = directory ]; then
    mkdir "$DIR/passphrase"
  else
    ln -s "$DIR/does-not-exist" "$DIR/passphrase"
  fi
  write_vars "$pf_b"
  run_playbook "$passphrase_playbook" "$DIR/vars.yml"
  if [ "$RC" -eq 0 ]; then
    fail P11 "the play accepted a $p11_kind at the passphrase path"
    p11_ok=0
  elif ! grep -qF 'is not a regular file' <<<"$OUT"; then
    fail P11 "the play failed with a $p11_kind, but not with the guard's message"
    p11_ok=0
  elif [ "$p11_kind" = directory ] && { [ ! -d "$DIR/passphrase" ] || [ -L "$DIR/passphrase" ]; }; then
    fail P11 "the directory at the passphrase path was replaced"
    p11_ok=0
  elif [ "$p11_kind" = dangling ] && { [ ! -L "$DIR/passphrase" ] || [ -e "$DIR/does-not-exist" ]; }; then
    fail P11 "the dangling link was replaced, or its target was created"
    p11_ok=0
  elif grep -qF -e "$pf_a" -e "$pf_b" <<<"$OUT"; then
    fail P11 "the output carries a passphrase ($p11_kind)"
    p11_ok=0
  fi
done
[ "$p11_ok" = 1 ] && pass P11

# ---------------------------------------------------------------- S1-S2 ----

# plant_victim: DIR/victim (mode 0644, content from a fresh secret) and a
# symlink DIR/passphrase -> DIR/victim. Records the victim's sha, mode, owner.
plant_victim() {
  printf '%s' "$(gen_secret)" >"$DIR/victim"
  chmod 0644 "$DIR/victim"
  ln -s "$DIR/victim" "$DIR/passphrase"
  victim_sha=$(sha256_of "$DIR/victim")
  victim_mode=$(mode_of "$DIR/victim")
  victim_owner=$(owner_of "$DIR/victim")
}

# victim_intact CASE: the play must have failed and left the link and its
# target alone; prints ok or FAIL.
victim_intact() {
  local case_id=$1
  if [ "$RC" -eq 0 ]; then
    fail "$case_id" "the play accepted a symlink at the passphrase path"
  elif ! grep -qF 'is not a regular file' <<<"$OUT"; then
    fail "$case_id" "the play failed, but not with the guard's message"
  elif [ ! -L "$DIR/passphrase" ]; then
    fail "$case_id" "the symlink was replaced"
  elif [ "$(sha256_of "$DIR/victim")" != "$victim_sha" ]; then
    fail "$case_id" "the link target's content changed"
  elif [ "$(mode_of "$DIR/victim")" != "$victim_mode" ]; then
    fail "$case_id" "the link target's mode changed to $(mode_of "$DIR/victim")"
  elif [ "$(owner_of "$DIR/victim")" != "$victim_owner" ]; then
    fail "$case_id" "the link target's owner changed"
  elif grep -qF -e "$pf_a" -e "$pf_b" <<<"$OUT"; then
    fail "$case_id" "the output carries a passphrase"
  else
    pass "$case_id"
  fi
}

# S1 database exists, a symlink sits at the passphrase path, gaia_passphrase set.
new_dir s1
: >"$DIR/gaia.db"
plant_victim
write_vars "$pf_b"
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
victim_intact S1

# S2 first run (no database), a symlink sits at the passphrase path.
new_dir s2
plant_victim
write_vars "$pf_a"
run_playbook "$passphrase_playbook" "$DIR/vars.yml"
victim_intact S2

# ---------------------------------------------------------------- G1-G6 ----

guard_msg='openssl rand -hex 32'
hex31=$(gen_secret | cut -c1-31)
hex64="$(gen_secret)$(gen_secret | cut -c1-16)"

# expect_refused CASE KEY...: the last run must exit non-zero with the guard's
# own message (not some unrelated failure) and must not echo any KEY.
expect_refused() {
  local case_id=$1 key
  shift
  if [ "$RC" -eq 0 ]; then
    fail "$case_id" "the guard let the play through"
    return
  fi
  if ! grep -qF "$guard_msg" <<<"$OUT"; then
    fail "$case_id" "the play failed, but not with the guard's message"
    return
  fi
  for key in "$@"; do
    if grep -qF -e "$key" <<<"$OUT"; then
      fail "$case_id" "the output carries the key"
      return
    fi
  done
  pass "$case_id"
}

# G1 role defaults only.
run_guard
expect_refused G1 'change-me-in-production-use-random-64-char-string'

# G2 the production inventory placeholder.
run_guard -e "@$PWD/inventories/production/group_vars/all.yml"
expect_refused G2 'CHANGE_THIS_TO_A_RANDOM_64_CHAR_STRING'

# G3 the staging inventory placeholder.
run_guard -e "@$PWD/inventories/staging/group_vars/all.yml"
expect_refused G3 'staging-test-key-change-for-production'

# G4 a random key one character short of 32.
mkdir -p "$work/g"
(
  umask 077
  printf 'gaia_audit_hmac_key: "%s"\n' "$hex31" >"$work/g/short.yml"
  printf 'gaia_audit_hmac_key: "%s"\n' "$hex64" >"$work/g/good.yml"
)
run_guard -e "@$work/g/short.yml"
expect_refused G4 "$hex31"

# G7 a mixed-case placeholder-shaped key that is long enough.
mixed="Please-ChAnGe-this-key-$(gen_secret | cut -c1-12)"
printf 'gaia_audit_hmac_key: "%s"\n' "$mixed" >"$work/g/mixed.yml"
run_guard -e "@$work/g/mixed.yml"
expect_refused G7 "$mixed"

# G8 other placeholder words ("placeholder", "example", "test-key"), mixed case.
for word in PlaceHolder EXAMPLE Test-Key; do
  wkey="$(gen_secret | cut -c1-14)-$word-$(gen_secret | cut -c1-14)"
  printf 'gaia_audit_hmac_key: "%s"\n' "$wkey" >"$work/g/word.yml"
  run_guard -e "@$work/g/word.yml"
  expect_refused "G8-$word" "$wkey"
done

# G9 a short mixed-case key (guards the length rule on its own).
short="Ab$(gen_secret | cut -c1-20)"
printf 'gaia_audit_hmac_key: "%s"\n' "$short" >"$work/g/short2.yml"
run_guard -e "@$work/g/short2.yml"
expect_refused G9 "$short"

# G10 long enough but built from too few distinct characters (the keys are
# built here and never printed).
zeros=$(printf '0%.0s' $(seq 1 32))
abcd=$(printf 'abcd%.0s' $(seq 1 8))
seven=$(printf 'k3Zq9Xw%.0s' $(seq 1 6) | cut -c1-40)
g10_bad=""
n=0
for lowkey in "$zeros" "$abcd" "$seven"; do
  n=$((n + 1))
  printf 'gaia_audit_hmac_key: "%s"\n' "$lowkey" >"$work/g/low$n.yml"
  run_guard -e "@$work/g/low$n.yml"
  if [ "$RC" -eq 0 ]; then
    g10_bad="$g10_bad low-variety key $n was let through;"
  elif ! grep -qF "$guard_msg" <<<"$OUT"; then
    g10_bad="$g10_bad key $n failed, but not with the guard's message;"
  elif grep -qF -e "$lowkey" <<<"$OUT"; then
    g10_bad="$g10_bad the output carries key $n;"
  fi
done
if [ -n "$g10_bad" ]; then
  fail G10 "${g10_bad# }"
else
  pass G10
fi

# G5 a random 64-hex key.
run_guard -e "@$work/g/good.yml"
if [ "$RC" -ne 0 ]; then
  fail G5 "the guard refused a random 64-hex key"
elif grep -qF "$hex64" <<<"$OUT"; then
  fail G5 "the output carries the key"
else
  pass G5
fi

# G6 audit off: the default key is fine.
run_guard -e gaia_audit_enabled=false
if [ "$RC" -ne 0 ]; then
  fail G6 "the guard refused a play with audit logging off"
else
  pass G6
fi

# ---------------------------------------------------------------- R1-R3 ----

# run_render [ansible-playbook args]: render the templates into DIR; sets OUT
# and RC. The config render is no_log, so the output never carries the key.
run_render() {
  set +e
  OUT=$("$PLAYBOOK" -i 'localhost,' -c local -e "test_dir=$DIR" "$@" \
    "$here/render-templates.yml" 2>&1)
  RC=$?
  set -e
}

# count_in FILE PATTERN: number of lines in FILE matching the regex (0 if none).
count_in() {
  local n
  n=$(grep -c -e "$2" "$1" || true)
  printf '%s' "${n:-0}"
}

count_fixed() { # count_fixed FILE STRING
  local n
  n=$(grep -c -F -e "$2" "$1" || true)
  printf '%s' "${n:-0}"
}

default_key='change-me-in-production-use-random-64-char-string'

# R1 audit logging off by a STRING "false" (what -e passes): the rendered config
# has no audit mapping, no hmac_key line and not the default placeholder key.
new_dir r1
run_render -e gaia_audit_enabled=false
if [ "$RC" -ne 0 ] || [ ! -f "$DIR/gaia-config.yaml" ]; then
  fail R1 "the render play failed (exit $RC)"
elif [ "$(count_in "$DIR/gaia-config.yaml" '^audit:')" -ne 0 ]; then
  fail R1 "audit off still renders an audit: block"
elif [ "$(count_in "$DIR/gaia-config.yaml" 'hmac_key')" -ne 0 ]; then
  fail R1 "audit off still renders an hmac_key line"
elif [ "$(count_fixed "$DIR/gaia-config.yaml" "$default_key")" -ne 0 ]; then
  fail R1 "audit off still renders the default placeholder key"
else
  pass R1
fi

# R2 audit on (the default) with a real key: the block carries that key, the
# file is 0600, and the play output does not echo the key.
new_dir r2
r2_key="$hex64"
printf 'gaia_audit_hmac_key: "%s"\n' "$r2_key" >"$work/g/r2.yml"
run_render -e "@$work/g/r2.yml"
if [ "$RC" -ne 0 ] || [ ! -f "$DIR/gaia-config.yaml" ]; then
  fail R2 "the render play failed (exit $RC)"
elif [ "$(count_in "$DIR/gaia-config.yaml" '^audit:')" -ne 1 ]; then
  fail R2 "audit on does not render the audit: block"
elif [ "$(count_fixed "$DIR/gaia-config.yaml" "hmac_key: \"$r2_key\"")" -ne 1 ]; then
  fail R2 "the rendered hmac_key is not the supplied key"
elif [ "$(mode_of "$DIR/gaia-config.yaml")" != 600 ]; then
  fail R2 "the rendered config is not mode 0600"
elif grep -qF -e "$r2_key" <<<"$OUT"; then
  fail R2 "the output carries the key"
else
  pass R2
fi

# R3 log compression off by a STRING "false": no compress directive. A control
# render with the default must still carry it, so the case can fail.
new_dir r3
run_render -e gaia_logrotate_compress=false
r3_off=""
if [ "$RC" -ne 0 ] || [ ! -f "$DIR/logrotate.conf" ]; then
  fail R3 "the render play failed (exit $RC)"
else
  r3_off=$(count_in "$DIR/logrotate.conf" '^[[:space:]]*compress')
  new_dir r3-default
  run_render
  if [ "$RC" -ne 0 ] || [ ! -f "$DIR/logrotate.conf" ]; then
    fail R3 "the control render play failed (exit $RC)"
  elif [ "$(count_in "$DIR/logrotate.conf" '^[[:space:]]*compress')" -ne 1 ]; then
    fail R3 "the default render has no compress directive (control)"
  elif [ "$r3_off" -ne 0 ]; then
    fail R3 "compress false still renders a compress directive"
  else
    pass R3
  fi
fi

# ------------------------------------------------------------------- I1 ----

# I1 idempotency (WR-11): render the templates twice into the same directory
# with the same variables (a random 64-hex key), at least two seconds apart,
# gathering facts fresh each time. The second run must report changed=0: a
# template that embeds the run time changes on every run, which on a real host
# notifies "restart gaia" and leaves another key-bearing config backup behind.
# Fresh facts are forced for these two runs only (implicit gathering, memory
# fact cache), so the case cannot pass because run 2 reused run 1's clock fact.
# A control keeps the case honest: run 1 into the empty directory must report
# changes, and a real variable change in run 3 must report a change again.
recap_changed() { # recap_changed OUTPUT -> the changed= count of the localhost recap
  sed -n 's/^localhost[[:space:]]*:.*[[:space:]]changed=\([0-9][0-9]*\).*/\1/p' <<<"$1" | tail -n 1
}

new_dir i1
i1_key="$(gen_secret)$(gen_secret | cut -c1-16)"
printf 'gaia_audit_hmac_key: "%s"\n' "$i1_key" >"$work/g/i1.yml"
fresh_facts() { # fresh_facts: run_render with a fresh clock fact each time
  ANSIBLE_GATHERING=implicit ANSIBLE_CACHE_PLUGIN=memory run_render "$@"
}
fresh_facts -e "@$work/g/i1.yml"
i1_rc1=$RC
i1_ch1=$(recap_changed "$OUT")
sleep 2
fresh_facts -e "@$work/g/i1.yml"
i1_rc2=$RC
i1_ch2=$(recap_changed "$OUT")
i1_out2=$OUT
i1_dates=0
for f in gaia-config.yaml gaia.service gaia-backup.sh logrotate.conf; do
  if [ -f "$DIR/$f" ] && grep -Eq '[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}|Generated by Ansible on' "$DIR/$f"; then
    i1_dates=$((i1_dates + 1))
  fi
done
# A real change must still be reported (and so still notify the restart).
printf 'gaia_audit_hmac_key: "%s"\n' "$(gen_secret)$(gen_secret | cut -c1-16)" >"$work/g/i1b.yml"
fresh_facts -e "@$work/g/i1b.yml"
i1_rc3=$RC
i1_ch3=$(recap_changed "$OUT")
if [ "$i1_rc1" -ne 0 ] || [ "$i1_rc2" -ne 0 ] || [ "$i1_rc3" -ne 0 ]; then
  fail I1 "a render play failed (exits $i1_rc1 $i1_rc2 $i1_rc3)"
elif [ -z "$i1_ch1" ] || [ -z "$i1_ch2" ] || [ -z "$i1_ch3" ]; then
  fail I1 "could not read the changed= count from a play recap"
elif [ "$i1_ch1" -lt 1 ]; then
  fail I1 "the first render into an empty directory reported no change (control)"
elif [ "$i1_ch2" -ne 0 ]; then
  fail I1 "the second render with fresh facts and unchanged variables reported changed=$i1_ch2"
elif [ "$i1_dates" -ne 0 ]; then
  fail I1 "$i1_dates rendered file(s) carry a date-like header"
elif [ "$i1_ch3" -lt 1 ]; then
  fail I1 "a real variable change reported no change (control)"
elif grep -qF -e "$i1_key" <<<"$i1_out2"; then
  fail I1 "the output carries the key"
else
  pass I1
fi

# ------------------------------------------------------------------- C1 ----

# C1 the config template task sets diff: false (WR-11): the file holds the
# audit HMAC key, so a --diff run must not print it. The task writes under /etc
# as root, which these non-root tests cannot run, so the attribute is checked as
# data (tests/task-attrs.yml loads configure.yml). This proves the attribute,
# not a real --diff run as root.
new_dir c1
printf 'c1_unused: true\n' >"$DIR/vars.yml"
run_playbook "$here/task-attrs.yml" "$DIR/vars.yml"
if [ "$RC" -ne 0 ]; then
  c1_reason=$(grep -m1 -oE 'task "[^"]*" (must set diff: false|must run as the service user|was not found exactly once)[^"]*' <<<"$OUT" || true)
  fail C1 "${c1_reason:-the task-attrs play failed (exit $RC)}"
else
  pass C1
fi

# ---------------------------------------------------------------- V1-V2 ----

# version_case INSTALLED REQUESTED WANT: a stub binary reports INSTALLED the way
# `gaia version` does ("none": no binary, "broken": it exits 1 and prints nothing).
# Sets OUT and RC; RC is 0 when the role decides WANT (true: install).
version_case() {
  new_dir "v-$1-$2"
  local stub="$DIR/gaia"
  case "$1" in
    none) ;;
    broken) printf '#!/bin/sh\nexit 1\n' >"$stub" ;;
    *) printf '#!/bin/sh\nprintf "Gaia %%s\\n  Commit:  abc\\n  Go:      go1.26.12\\n" "%s"\n' "$1" >"$stub" ;;
  esac
  if [ -f "$stub" ]; then chmod 0755 "$stub"; fi
  {
    printf 'gaia_binary_path: "%s"\n' "$stub"
    printf 'gaia_file_version: "%s"\n' "$2"
    printf 'want_install: %s\n' "$3"
  } >"$DIR/vars.yml"
  run_playbook "$here/installed-version.yml" "$DIR/vars.yml"
}

v1_bad=""
for pair in 0.0.1-rc.17:0.0.1 0.0.1:0.0.1-rc.17 0.0.10:0.0.1 0.0.1:0.0.10 0.0.1:0.0.2 1.26.1:1.26.12 none:0.0.1 broken:0.0.1; do
  version_case "${pair%%:*}" "${pair##*:}" true
  if [ "$RC" -ne 0 ]; then v1_bad="$v1_bad installed ${pair%%:*}, requested ${pair##*:};"; fi
done
if [ -n "$v1_bad" ]; then
  fail V1 "no install for:$v1_bad"
else
  pass V1
fi

v2_bad=""
for pair in 0.0.1:0.0.1 v0.0.1:0.0.1 0.0.1-rc.17:0.0.1-rc.17; do
  version_case "${pair%%:*}" "${pair##*:}" false
  if [ "$RC" -ne 0 ]; then v2_bad="$v2_bad installed ${pair%%:*}, requested ${pair##*:};"; fi
done
if [ -n "$v2_bad" ]; then
  fail V2 "an equal version is installed again for:$v2_bad"
else
  pass V2
fi

# ---------------------------------------------------------------- D1-D2 ----

sum_linux="$(gen_secret)$(gen_secret | cut -c1-16)"
sum_other="$(gen_secret)$(gen_secret | cut -c1-16)"
checksum_case() { # checksum_case ARCHIVE; sets OUT and RC
  {
    printf 'checksums: |\n'
    printf '  %s  gaia_1.2.3_Darwin_arm64.tar.gz\n' "$sum_other"
    printf '  %s  gaia_1.2.3_Linux_x86_64.tar.gz\n' "$sum_linux"
    printf '  %s  gaia_1.2.3_Linux_x86_64.tar.gz.sbom\n' "$sum_other"
    printf 'gaia_download_url: "https://example.test/v1.2.3/%s"\n' "$1"
    printf 'want_checksum: "%s"\n' "$sum_linux"
  } >"$DIR/vars.yml"
  run_playbook "$here/archive-checksum.yml" "$DIR/vars.yml"
}

new_dir d1
checksum_case gaia_1.2.3_Linux_x86_64.tar.gz
if [ "$RC" -ne 0 ]; then
  fail D1 "the archive's checksum was not found (exit $RC)"
else
  pass D1
fi

new_dir d2
checksum_case gaia_1.2.3_Linux_arm64.tar.gz
if [ "$RC" -eq 0 ]; then
  fail D2 "an archive with no checksum was accepted"
elif ! grep -qF 'refusing to install an unverified binary' <<<"$OUT"; then
  fail D2 "the play failed, but not with the checksum message"
else
  pass D2
fi

# ------------------------------------------------------------------- W1 ----

# W1 the guard is wired into site.yml for --tags service: the preflight task is
# listed with --list-tasks (no host is contacted). The negative half runs the
# same listing against a copy of this tree whose main.yml has the preflight
# import removed, so the case is shown to fail when the wiring is gone.
guard_task='Refuse to deploy with a placeholder or short audit HMAC key'
inv="$PWD/inventories/production/hosts.yml"

list_tasks() { # list_tasks ROOT: --tags service listing of ROOT/site.yml; sets OUT and RC
  set +e
  OUT=$(cd "$1" && ANSIBLE_ROLES_PATH="$1/roles" "$PLAYBOOK" -i "$inv" \
    --list-tasks --tags service site.yml 2>&1)
  RC=$?
  set -e
}

list_tasks "$PWD"
w1_real_rc=$RC
w1_real=$(grep -cF "$guard_task" <<<"$OUT" || true)

w1copy="$work/w1copy"
mkdir -p "$w1copy"
cp -R "$PWD/." "$w1copy/"
# Drop the three-line preflight import (name, import_tasks, tags) from the COPY.
awk '
  /^- name: Check the audit HMAC key before changing anything/ { skip = 3 }
  skip > 0 { skip--; next }
  { print }
' "$w1copy/roles/gaia/tasks/main.yml" >"$w1copy/roles/gaia/tasks/main.yml.new"
mv "$w1copy/roles/gaia/tasks/main.yml.new" "$w1copy/roles/gaia/tasks/main.yml"
list_tasks "$w1copy"
w1_cut_rc=$RC
w1_cut=$(grep -cF "$guard_task" <<<"$OUT" || true)
w1_removed=$(grep -c 'preflight' "$w1copy/roles/gaia/tasks/main.yml" || true)

if [ "$w1_real_rc" -ne 0 ]; then
  fail W1 "--list-tasks failed on site.yml (exit $w1_real_rc)"
elif [ "$w1_real" -lt 1 ]; then
  fail W1 "--tags service does not list the HMAC guard task"
elif [ "$w1_cut_rc" -ne 0 ] || [ "$w1_removed" -ne 0 ]; then
  fail W1 "the negative half could not remove the import (exit $w1_cut_rc)"
elif [ "$w1_cut" -ne 0 ]; then
  fail W1 "the guard is still listed with the import removed: the case cannot fail"
else
  pass W1
fi

# ------------------------------------------------------------------ end ----

if [ "$failures" -ne 0 ]; then
  printf 'role-tests-failed (%d)\n' "$failures"
  exit 1
fi
echo role-tests-ok
