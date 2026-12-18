#!/usr/bin/env bash
# Negative controls for the core-value checker: each case takes a project that
# golden/apply.sh has already brought up and breaks exactly one rule, so
# check.sh must fail it with the case's own assertion id.
#
#   mutate.sh <project-dir> <case>
#
#   case                 expected failing id
#   inline-passphrase    forbidden   (a GAIA_PASSPHRASE environment value)
#   unsafe               forbidden   (--unsafe on the daemon command)
#   world-readable-key   keys        (chmod 644 on the app's private key)
#   literal-left         literal     (the secret literal left in a project file)
#   wrong-value          hash        (a different value imported over the real one)
#
# The script never prints the secret value or the passphrase.
set -euo pipefail

usage() {
  echo "usage: mutate.sh <project-dir> <inline-passphrase|unsafe|world-readable-key|literal-left|wrong-value>" >&2
  exit 2
}
[ $# -eq 2 ] || usage
PROJECT_ARG=$1
CASE=$2
[ -d "$PROJECT_ARG" ] || usage

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
FIXTURE="$HERE/../fixture"
PROJECT=$(cd "$PROJECT_ARG" && pwd -P)
PNAME=${COMPOSE_PROJECT_NAME:-$(basename "$PROJECT")}
dc() { ( cd "$PROJECT" && docker compose -p "$PNAME" "$@" ); }

# insert_after_listen <line>: add a line after the daemon's GAIA_LISTEN_ADDR entry.
insert_after_listen() {
  local line=$1 tmp="$PROJECT/compose.yaml.tmp"
  awk -v add="$line" '{ print } !done && /GAIA_LISTEN_ADDR: "0\.0\.0\.0:50051"/ { print add; done = 1 }' \
    "$PROJECT/compose.yaml" > "$tmp"
  mv "$tmp" "$PROJECT/compose.yaml"
  grep -qF -- "$line" "$PROJECT/compose.yaml" || { echo "mutate: could not apply $CASE" >&2; exit 1; }
}

case "$CASE" in
  inline-passphrase)
    # A throwaway value: the control needs the forbidden key, not the real passphrase.
    insert_after_listen '      GAIA_PASSPHRASE: "inline-passphrase-control"'
    ;;
  unsafe)
    insert_after_listen '    command: ["gaia", "start", "--unsafe", "--passphrase-file", "/run/secrets/gaia_passphrase"]'
    ;;
  world-readable-key)
    key="$PROJECT/state/creds/fixture-app.key"
    [ -f "$key" ] || { echo "mutate: $key does not exist" >&2; exit 1; }
    chmod 644 "$key"
    ;;
  literal-left)
    val=$(sed -n 's/^[[:space:]]*DATABASE_URL:[[:space:]]*"\(.*\)"[[:space:]]*$/\1/p' "$FIXTURE/compose.yaml")
    [ -n "$val" ] || { echo "mutate: no literal in the fixture" >&2; exit 1; }
    printf 'database: %s\n' "$val" > "$PROJECT/notes.txt"
    unset val
    ;;
  wrong-value)
    mkdir -p "$PROJECT/seed"
    ( umask 077
      printf '{"fixture-app":{"production":{"database_url":"postgres://fixture:%s@db:5432/orders"}}}\n' "$(openssl rand -hex 12)" > "$PROJECT/seed/secrets.json" )
    if ! dc run --rm -T admin secrets import --overwrite /seed/secrets.json </dev/null >/dev/null 2>&1; then
      rm -f "$PROJECT/seed/secrets.json"
      echo "mutate: re-importing a different value failed" >&2
      exit 1
    fi
    rm -f "$PROJECT/seed/secrets.json"
    ;;
  *) usage ;;
esac
echo "mutate: applied $CASE"
