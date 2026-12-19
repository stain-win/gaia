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
# Cases P1-P5: the passphrase file (roles/gaia/tasks/passphrase.yml).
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

# ------------------------------------------------------------------ end ----

if [ "$failures" -ne 0 ]; then
  printf 'role-tests-failed (%d)\n' "$failures"
  exit 1
fi
echo role-tests-ok
