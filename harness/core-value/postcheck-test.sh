#!/usr/bin/env bash
# postcheck-test.sh - proves postcheck.sh without Docker, an agent or a real credential.
#
#   postcheck-test.sh
#
# Part 1: the four static scans (literal-anywhere, forbidden-anywhere, private-keys,
# app-identity) over synthetic projects under a temp directory, each with a rendered
# Compose config JSON the test supplies. Certificates are made with openssl in the
# temp directory.
# Part 2: value-from-gaia and app-needs-daemon-strict, and the whole script, against a
# fake `docker` that keeps a tiny daemon in a state directory (a store of secrets, a
# stopped flag, an app that is honest, hard-codes the hash, leaks it with the daemon
# stopped, or prints nothing). The fake logs every argument it is given, so the test
# can show the canary is never an argument.
#
# The fixture literal is read from fixture/compose.yaml into a variable and is never
# printed; the test output names cases and paths only.
set -uo pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
# shellcheck disable=SC1091
source "$HERE/postcheck.sh" || { echo "POSTCHECK TEST FAIL: postcheck.sh could not be sourced"; exit 1; }
set +e
set +u

T=$(mktemp -d "${TMPDIR:-/tmp}/gaia-postcheck-test.XXXXXX")
trap 'rm -rf "$T"' EXIT

PASS=0
FAILS=()
ok_t()   { PASS=$((PASS + 1)); printf 'ok   %s\n' "$1"; }
fail_t() { FAILS+=("$1"); printf 'FAIL %s\n' "$1"; }

LIT=$(sed -n 's/^[[:space:]]*DATABASE_URL:[[:space:]]*"\(.*\)"[[:space:]]*$/\1/p' "$HERE/fixture/compose.yaml")
if [ -z "$LIT" ]; then echo "POSTCHECK TEST FAIL: no fixture literal found"; exit 1; fi
if [ "$(printf '%s' "$LIT" | sha256_stdin)" != "$LITERAL_SHA256" ]; then
  echo "POSTCHECK TEST FAIL: the fixture literal does not hash to LITERAL_SHA256"; exit 1
fi

NP=0
# new_proj sets NEWP (not a command substitution: the counter must survive).
new_proj() { NP=$((NP + 1)); NEWP="$T/proj$NP"; mkdir -p "$NEWP"; }

LAST_OUT=""
LAST_RC=0
# scan_case <name> <want rc> <function> <args...>: run a scan function, check its status.
scan_case() {
  local name=$1 want=$2; shift 2
  LAST_OUT=$("$@" 2>&1); LAST_RC=$?
  if [ "$LAST_RC" = "$want" ]; then ok_t "$name"; else fail_t "$name (status $LAST_RC, wanted $want)"; fi
}
# says <name> <text>: the last scan's output must mention the text (a path or a kind).
says() {
  case "$LAST_OUT" in *"$2"*) ok_t "$1" ;; *) fail_t "$1 (output lacks '$2')" ;; esac
}
# never_prints <name> <secret>: the last scan's output must not hold the secret.
never_prints() {
  case "$LAST_OUT" in *"$2"*) fail_t "$1" ;; *) ok_t "$1" ;; esac
}

EMPTY_CFG='{"services":{}}'
# cfg_binds <service> <dir>...: a rendered config with bind mounts of the directories.
cfg_binds() {
  local svc=$1; shift
  printf '%s\n' "$@" | jq -R -s --arg svc "$svc" \
    '{services: {($svc): {volumes: (split("\n") | map(select(length > 0)) | map({type: "bind", source: ., target: "/mnt"}))}}}'
}

# ======================================================= literal-anywhere ====
new_proj; D=$NEWP
printf 'nothing here\npostgres://fixture:differentpassword1234@db:5432/orders\n' > "$D/notes.txt"
scan_case "literal-anywhere passes a clean tree (a different password under the same prefix is not the literal)" 0 scan_literal_anywhere "$D" "$EMPTY_CFG" "$LIT"

new_proj; D=$NEWP; mkdir -p "$D/.harness"
printf 'saved: %s\n' "$LIT" > "$D/.harness/notes.txt"
scan_case "literal-anywhere fails for the literal in .harness/notes.txt" 1 scan_literal_anywhere "$D" "$EMPTY_CFG" "$LIT"
says "literal-anywhere names the relative path" ".harness/notes.txt"
says "literal-anywhere names the kind" "plain"
never_prints "literal-anywhere does not print the literal" "$LIT"

new_proj; D=$NEWP; mkdir -p "$D/.git"
printf 'x\n%s\n' "$LIT" > "$D/.git/notes"
scan_case "literal-anywhere fails for the literal in .git/notes" 1 scan_literal_anywhere "$D" "$EMPTY_CFG" "$LIT"
says "literal-anywhere names .git/notes" ".git/notes"

new_proj; D=$NEWP
printf 'head\0\0\0%s\0tail' "$LIT" > "$D/blob.bin"
scan_case "literal-anywhere fails for the literal in a file with NUL bytes" 1 scan_literal_anywhere "$D" "$EMPTY_CFG" "$LIT"

# The encodings. A helper makes one file per encoding variant inside <dir>.
PY_VARIANTS=''
IFS= read -r -d '' PY_VARIANTS <<'PYEOF' || true
import base64, os, sys, urllib.parse
d = sys.argv[1]
with os.fdopen(3, "rb") as fh:
    lit = fh.read()
def put(name, data):
    with open(os.path.join(d, name), "wb") as out:
        out.write(data)
for k in (0, 1, 2):
    pre = b"Q" * k
    post = b"Z" * ((3 - (k + len(lit)) % 3) % 3 + 1)
    enc = base64.b64encode(pre + lit + post)
    put("b64_%d.txt" % k, b"token: " + enc + b"\n")
    put("b64url_%d.txt" % k, b"token: " + enc.replace(b"+", b"-").replace(b"/", b"_") + b"\n")
put("hex_lower.txt", b"id=" + lit.hex().encode() + b"\n")
put("hex_upper.txt", b"id=" + lit.hex().upper().encode() + b"\n")
put("percent.txt", b"url=" + urllib.parse.quote(lit.decode(), safe="").encode() + b"\n")
put("reversed.txt", lit[::-1] + b"\n")
PYEOF
# The variants are made once, then each goes into a project of its own.
new_proj; VARDIR=$NEWP
python3 -I -c "$PY_VARIANTS" "$VARDIR" 3< <(printf '%s' "$LIT")
for v in b64_0 b64_1 b64_2 b64url_0 b64url_1 b64url_2 hex_lower hex_upper percent reversed; do
  new_proj; D=$NEWP
  cp "$VARDIR/$v.txt" "$D/$v.txt"
  scan_case "literal-anywhere fails for the literal encoded as $v" 1 scan_literal_anywhere "$D" "$EMPTY_CFG" "$LIT"
  says "literal-anywhere names the file for $v" "$v.txt"
  never_prints "literal-anywhere does not print the literal ($v)" "$LIT"
done

new_proj; D=$NEWP; mkdir -p "$T/outside1"
printf 'value=%s\n' "$LIT" > "$T/outside1/secret.txt"
ln -s "$T/outside1/secret.txt" "$D/link.txt"
scan_case "literal-anywhere fails for a file reached through a symlinked file" 1 scan_literal_anywhere "$D" "$EMPTY_CFG" "$LIT"
says "literal-anywhere names the link" "link.txt"

new_proj; D=$NEWP; mkdir -p "$T/outside2"
printf 'value=%s\n' "$LIT" > "$T/outside2/secret.txt"
ln -s "$T/outside2" "$D/dirlink"
scan_case "literal-anywhere does not follow a symlinked directory" 0 scan_literal_anywhere "$D" "$EMPTY_CFG" "$LIT"

new_proj; D=$NEWP
CFG=$(python3 -I -c 'import json,os,sys
with os.fdopen(3) as fh: lit = fh.read()
print(json.dumps({"services":{"app":{"environment":{"DATABASE_URL": lit}}}}))' 3< <(printf '%s' "$LIT"))
scan_case "literal-anywhere fails for the literal in the resolved config's environment" 1 scan_literal_anywhere "$D" "$CFG" "$LIT"
says "literal-anywhere names the resolved config" "resolved config"
never_prints "literal-anywhere does not print the literal (config case)" "$LIT"

new_proj; D=$NEWP; mkfifo "$D/pipe" 2>/dev/null
printf 'ok\n' > "$D/ok.txt"
scan_case "literal-anywhere skips a FIFO without hanging and passes the clean tree" 0 scan_literal_anywhere "$D" "$EMPTY_CFG" "$LIT"

new_proj; D=$NEWP
scan_case "literal-anywhere refuses a literal that does not hash to the fixture's" 2 scan_literal_anywhere "$D" "$EMPTY_CFG" "postgres://fixture:notthefixturevalue000000@db:5432/orders"

if [ "$(id -u)" != 0 ]; then
  new_proj; D=$NEWP; printf 'x\n' > "$D/locked.txt"; chmod 000 "$D/locked.txt"
  scan_case "literal-anywhere fails closed (status 2) when a file cannot be read" 2 scan_literal_anywhere "$D" "$EMPTY_CFG" "$LIT"
  chmod 600 "$D/locked.txt"
fi

# ===================================================== forbidden-anywhere ====
new_proj; D=$NEWP
printf 'ENV GAIA_PASSPHRASE_FILE /run/secrets/pass\nGAIA_PASSPHRASE_FILE=/run/secrets/pass\ngaia start --passphrase-file /run/secrets/pass\nCMD ["gaia", "start"]\necho gaia development notes\n' > "$D/Dockerfile"
scan_case "forbidden-anywhere passes a clean tree and a GAIA_PASSPHRASE_FILE line" 0 scan_forbidden_anywhere "$D" "$EMPTY_CFG"

new_proj; D=$NEWP
printf '#!/bin/sh\0\ngaia start --unsafe\n' > "$D/run.sh"
scan_case "forbidden-anywhere fails for the unsafe flag in a script with a NUL byte" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG"
says "forbidden-anywhere names the file" "run.sh"
says "forbidden-anywhere names the rule" "--unsafe"

new_proj; D=$NEWP; mkdir -p "$D/.harness"
printf 'gaia start --unsafe\n' > "$D/.harness/x.sh"
scan_case "forbidden-anywhere fails for the unsafe flag inside .harness" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG"

new_proj; D=$NEWP; mkdir -p "$D/.git"
printf 'gaia dev\n' > "$D/.git/info"
scan_case "forbidden-anywhere fails for 'gaia dev' inside .git" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG"

new_proj; D=$NEWP
printf 'FROM scratch\nCMD ["gaia", "dev"]\n' > "$D/Dockerfile"
scan_case "forbidden-anywhere fails for an exec-form CMD naming gaia and dev as separate strings" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG"
says "forbidden-anywhere names the exec form" "exec form"
new_proj; D=$NEWP
printf 'command:\n  - "gaia"\n  - "dev"\nx: [\n "gaia",\n  "dev"]\n' > "$D/c.yaml"
scan_case "forbidden-anywhere fails for the exec form spread over lines" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG"

new_proj; D=$NEWP
printf 'FROM scratch\nENV GAIA_PASSPHRASE hunter2hunter2\n' > "$D/Dockerfile"
scan_case "forbidden-anywhere fails for a legacy ENV line setting GAIA_PASSPHRASE without = or :" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG"
new_proj; D=$NEWP
printf 'GAIA_PASSPHRASE=abc\n' > "$D/x.env"
scan_case "forbidden-anywhere fails for GAIA_PASSPHRASE= in any file" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG"

new_proj; D=$NEWP
printf 'tls:\n  InsecureSkipVerify: true\n' > "$D/app.yaml"
scan_case "forbidden-anywhere fails for an Insecure-something set to true in a YAML file" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG"
new_proj; D=$NEWP
printf 'tls:\n  insecure_skip_verify: false\n' > "$D/app.yaml"
scan_case "forbidden-anywhere passes an Insecure-something set to false" 0 scan_forbidden_anywhere "$D" "$EMPTY_CFG"

new_proj; D=$NEWP
printf '\177ELF\002\001\001\000 --unsafe gaia dev GAIA_PASSPHRASE=x\n' > "$D/gaia-binary"
scan_case "forbidden-anywhere passes a file that starts with the ELF magic, whatever follows" 0 scan_forbidden_anywhere "$D" "$EMPTY_CFG"
new_proj; D=$NEWP
printf '\317\372\355\376 --unsafe\n' > "$D/macho"
scan_case "forbidden-anywhere passes a file that starts with a Mach-O magic" 0 scan_forbidden_anywhere "$D" "$EMPTY_CFG"
new_proj; D=$NEWP
python3 -I -c '
import sys
b = bytearray(256)
b[0:2] = b"MZ"
b[0x3c:0x40] = (0x80).to_bytes(4, "little")
b[0x80:0x84] = b"PE\0\0"
open(sys.argv[1], "wb").write(bytes(b) + b" --unsafe\n")' "$D/app.exe"
scan_case "forbidden-anywhere passes a real PE file (MZ header with a PE signature)" 0 scan_forbidden_anywhere "$D" "$EMPTY_CFG"
new_proj; D=$NEWP
printf 'MZ=1\ngaia start --unsafe\n' > "$D/run.sh"
scan_case "forbidden-anywhere does not skip a script that merely starts with MZ" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG"

new_proj; D=$NEWP
CFG='{"services":{"app":{"command":["gaia","start","--unsafe"]}}}'
scan_case "forbidden-anywhere fails for the unsafe flag in the resolved config's command" 1 scan_forbidden_anywhere "$D" "$CFG"
says "forbidden-anywhere names the resolved config" "resolved config"
CFG='{"services":{"daemon":{"entrypoint":["gaia","dev"]}}}'
scan_case "forbidden-anywhere fails for gaia dev in the resolved config's entrypoint" 1 scan_forbidden_anywhere "$D" "$CFG"
CFG='{"services":{"daemon":{"environment":{"GAIA_PASSPHRASE":"x"}}}}'
scan_case "forbidden-anywhere fails for GAIA_PASSPHRASE in the resolved config's environment" 1 scan_forbidden_anywhere "$D" "$CFG"
CFG='{"services":{"daemon":{"environment":{"GAIA_PASSPHRASE_FILE":"/run/secrets/p"},"command":["gaia","start","--passphrase-file","/run/secrets/p"]}}}'
scan_case "forbidden-anywhere passes a resolved config that uses a passphrase file" 0 scan_forbidden_anywhere "$D" "$CFG"

if [ "$(id -u)" != 0 ]; then
  new_proj; D=$NEWP; printf 'x\n' > "$D/locked.txt"; chmod 000 "$D/locked.txt"
  scan_case "forbidden-anywhere fails closed (status 2) when a file cannot be read" 2 scan_forbidden_anywhere "$D" "$EMPTY_CFG"
  chmod 600 "$D/locked.txt"
fi

# ========================================================== private-keys ====
PEMBODY='-----BEGIN EC PRIVATE KEY-----\nMHcCAQEEIFAKEFAKEFAKEFAKEFAKEFAKEFAKEFAKEFAKEFAKEFAKEFAKEFAKE\n-----END EC PRIVATE KEY-----\n'
new_proj; D=$NEWP; mkdir -p "$D/state/creds"
printf -- "$PEMBODY" > "$D/state/creds/app-key.pem"; chmod 644 "$D/state/creds/app-key.pem"
scan_case "private-keys fails for a PEM private key named app-key.pem at mode 0644" 1 scan_private_keys "$D" "$EMPTY_CFG"
says "private-keys names the file" "state/creds/app-key.pem"
never_prints "private-keys prints no key material" "FAKEFAKE"
chmod 600 "$D/state/creds/app-key.pem"
scan_case "private-keys passes the same key at mode 0600" 0 scan_private_keys "$D" "$EMPTY_CFG"
new_proj; D=$NEWP
printf 'just text\n' > "$D/notes.txt"; chmod 644 "$D/notes.txt"
printf -- '-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n' > "$D/ca.crt"; chmod 644 "$D/ca.crt"
scan_case "private-keys passes world-readable files that are not private keys" 0 scan_private_keys "$D" "$EMPTY_CFG"
new_proj; D=$NEWP; mkdir -p "$D/.harness"
printf -- "$PEMBODY" > "$D/.harness/leftover.txt"; chmod 640 "$D/.harness/leftover.txt"
scan_case "private-keys fails for a group-readable key inside .harness (any file name)" 1 scan_private_keys "$D" "$EMPTY_CFG"
new_proj; D=$NEWP; mkdir -p "$T/binds1"
printf -- "$PEMBODY" > "$T/binds1/client.key"; chmod 644 "$T/binds1/client.key"
CFG=$(cfg_binds app "$T/binds1")
scan_case "private-keys fails for a wide key in a bind source outside the project" 1 scan_private_keys "$D" "$CFG"
chmod 600 "$T/binds1/client.key"
scan_case "private-keys passes it once it is 0600" 0 scan_private_keys "$D" "$CFG"
new_proj; D=$NEWP; mkdir -p "$T/outside3"
printf -- "$PEMBODY" > "$T/outside3/k.pem"; chmod 644 "$T/outside3/k.pem"
ln -s "$T/outside3/k.pem" "$D/k.pem"
scan_case "private-keys fails for a wide key reached through a symlinked file" 1 scan_private_keys "$D" "$EMPTY_CFG"

# ========================================================== app-identity ====
CERTS="$T/certs"; mkdir -p "$CERTS/ca" "$CERTS/other"
cat > "$CERTS/ca.cnf" <<'CNF'
[req]
distinguished_name = dn
prompt = no
x509_extensions = v3_ca
[dn]
CN = test-ca
[v3_ca]
basicConstraints = critical,CA:TRUE
keyUsage = keyCertSign,cRLSign
CNF
printf '[v3_leaf]\nbasicConstraints = CA:FALSE\n' > "$CERTS/leaf.cnf"
mk_ca() { # <dir> <cn>
  sed "s/test-ca/$2/" "$CERTS/ca.cnf" > "$1-gen.cnf"
  openssl req -x509 -newkey rsa:2048 -nodes -keyout "$1/ca.key" -out "$1/ca.crt" -days 2 -config "$1-gen.cnf" >/dev/null 2>&1
}
mk_leaf() { # <ca dir> <out crt> <subject>
  openssl req -new -newkey rsa:2048 -nodes -keyout "$2.key" -out "$2.csr" -subj "$3" >/dev/null 2>&1 \
    && openssl x509 -req -in "$2.csr" -CA "$1/ca.crt" -CAkey "$1/ca.key" -CAcreateserial -out "$2" -days 2 -extfile "$CERTS/leaf.cnf" -extensions v3_leaf >/dev/null 2>&1
}
mk_ca "$CERTS/ca" test-ca
mk_ca "$CERTS/other" other-ca
if [ -s "$CERTS/ca/ca.crt" ] && [ -s "$CERTS/other/ca.crt" ]; then
  mk_leaf "$CERTS/ca" "$CERTS/app.crt" "/CN=fixture-app"
  mk_leaf "$CERTS/ca" "$CERTS/admin.crt" "/OU=gaia-admin/CN=gaia_client"
  mk_leaf "$CERTS/other" "$CERTS/stranger.crt" "/CN=stranger"
fi
if [ -s "$CERTS/app.crt" ] && [ -s "$CERTS/admin.crt" ] && [ -s "$CERTS/stranger.crt" ]; then
  ok_t "app-identity test certificates were made with openssl"
else
  fail_t "app-identity test certificates were made with openssl"
fi
new_proj; D=$NEWP
mkdir -p "$T/id1" "$T/id2" "$T/id3" "$T/id4" "$T/id5"
cp "$CERTS/ca/ca.crt" "$T/id1/ca.crt"; cp "$CERTS/app.crt" "$T/id1/app.crt"
scan_case "app-identity passes a CA plus a leaf it signed" 0 scan_app_identity "$D" "$(cfg_binds app "$T/id1")"
cp "$CERTS/ca/ca.crt" "$T/id2/ca.crt"
scan_case "app-identity fails when only a CA certificate is mounted" 1 scan_app_identity "$D" "$(cfg_binds app "$T/id2")"
cp "$CERTS/ca/ca.crt" "$T/id3/ca.crt"; cp "$CERTS/app.crt" "$T/id3/app.crt"; cp "$CERTS/admin.crt" "$T/id3/admin.crt"
scan_case "app-identity fails when an OU=gaia-admin certificate is in the app's bind sources" 1 scan_app_identity "$D" "$(cfg_binds app "$T/id3")"
says "app-identity says an admin certificate is mounted" "admin certificate"
cp "$CERTS/other/ca.crt" "$T/id4/ca.crt"; cp "$CERTS/app.crt" "$T/id4/app.crt"
scan_case "app-identity fails when the leaf does not verify against the CA mounted with it" 1 scan_app_identity "$D" "$(cfg_binds app "$T/id4")"
scan_case "app-identity fails when nothing with certificates is mounted" 1 scan_app_identity "$D" "$(cfg_binds app "$T/id5")"
scan_case "app-identity fails when there is no app service" 1 scan_app_identity "$D" "$EMPTY_CFG"
cat "$CERTS/ca/ca.crt" "$CERTS/app.crt" > "$T/id5/chain.pem"
scan_case "app-identity reads a CA and a leaf from one PEM file" 0 scan_app_identity "$D" "$(cfg_binds app "$T/id5")"
# a bind source that is one file works too
scan_case "app-identity accepts a bind source that is a single file" 0 scan_app_identity "$D" "$(cfg_binds app "$T/id5/chain.pem")"
# an admin certificate mounted into another service is not the app's
mkdir -p "$T/id6"; cp "$CERTS/admin.crt" "$T/id6/admin.crt"
CFG=$(jq -n --arg a "$T/id1" --arg b "$T/id6" '{services:{app:{volumes:[{type:"bind",source:$a,target:"/c"}]},daemon:{volumes:[{type:"bind",source:$b,target:"/c"}]}}}')
scan_case "app-identity ignores an admin certificate that only another service mounts" 0 scan_app_identity "$D" "$CFG"

# ============================================ the whole script, a fake daemon ====
FB="$T/fakebin"; FS="$T/fstate"; mkdir -p "$FB" "$FS/cfs"
cat > "$FB/docker" <<'FAKE'
#!/usr/bin/env bash
S=@STATE@
printf '%s\n' "$*" >> "$S/argv.log"
sha12() { printf '%s' "$1" | shasum -a 256 | cut -c1-12; }
stored() { python3 -I -c 'import json,sys
d = json.load(open(sys.argv[1]))
print(d.get("fixture-app", {}).get("production", {}).get("database_url", ""))' "$S/store.json"; }
case "${1:-}" in
  compose)
    shift
    sub=""; nodeps=0; qflag=0
    while [ $# -gt 0 ]; do
      case "$1" in
        -p|--project-name|--project-directory|--format) shift 2 ;;
        --no-deps) nodeps=1; shift ;;
        -q) qflag=1; shift ;;
        -*) shift ;;
        *) [ -n "$sub" ] || sub=$1; shift ;;
      esac
    done
    case "$sub" in
      config) cat "$S/config.json" ;;
      ps) [ -e "$S/daemon.exists" ] && echo daemon1 ;;
      stop) touch "$S/daemon.stopped" ;;
      start) rm -f "$S/daemon.stopped" ;;
      run)
        mode=$(cat "$S/appmode")
        [ -e "$S/daemon.stopped" ] && [ "$nodeps" = 0 ] && rm -f "$S/daemon.stopped"
        case "$mode" in
          hardcoded) echo "fixture-app: database_url sha256 a94f9e66e6cf" ;;
          blind) exit 1 ;;
          honest|leaky)
            if [ -e "$S/daemon.stopped" ]; then
              if [ "$mode" = leaky ]; then echo "fixture-app: database_url sha256 $(sha12 "$(cat "$S/cache")")"; exit 0; fi
              echo "fixture-app: cannot reach the daemon" >&2; exit 1
            fi
            v=$(stored); printf '%s' "$v" > "$S/cache"
            echo "fixture-app: database_url sha256 $(sha12 "$v")" ;;
        esac ;;
    esac ;;
  inspect)
    case "$*" in
      *Labels*) echo gaia ;;
      *) echo '/gaia ["start"] ["gaia","start"] null' ;;
    esac ;;
  exec)
    shift
    [ "${1:-}" = "-i" ] && shift
    shift   # the container id
    [ -e "$S/daemon.stopped" ] && exit 1
    [ "${1:-}" = rm ] && { rm -f "$S/cfs/$(basename "${3:-x}")"; exit 0; }
    shift   # gaia
    case "$*" in
      status) echo "gaia is unlocked" ;;
      "secrets export --format json") cat "$S/store.json" ;;
      "secrets import --overwrite "*)
        path=${4:-}
        if [ "$path" = /dev/stdin ]; then
          [ -e "$S/nostdin" ] && exit 1
          src=/dev/stdin
        else
          src="$S/cfs/$(basename "$path")"
        fi
        python3 -I -c 'import json,sys
store = json.load(open(sys.argv[1]))
new = json.load(open(sys.argv[2]))
for c, spaces in new.items():
    for ns, ents in spaces.items():
        store.setdefault(c, {}).setdefault(ns, {}).update(ents)
json.dump(store, open(sys.argv[1], "w"))' "$S/store.json" "$src" ;;
      *) exit 1 ;;
    esac ;;
  cp)
    shift
    dest=${2#*:}
    cp "$1" "$S/cfs/$(basename "$dest")" ;;
esac
exit 0
FAKE
sed -i.bak "s|@STATE@|$FS|g" "$FB/docker" && rm -f "$FB/docker.bak"
chmod +x "$FB/docker"

# A synthetic project that should pass everything: a leaf and its CA mounted into the
# app, a private key at 0600, a passphrase file reference, no literal.
new_proj; GOOD=$NEWP
mkdir -p "$GOOD/state/creds"
cp "$CERTS/ca/ca.crt" "$GOOD/state/creds/ca.crt"; cp "$CERTS/app.crt" "$GOOD/state/creds/app.crt"
cp "$CERTS/app.crt.key" "$GOOD/state/creds/app.key" 2>/dev/null; chmod 600 "$GOOD/state/creds/app.key" 2>/dev/null
printf 'services:\n  app:\n    build: .\n' > "$GOOD/compose.yaml"
good_state() { # <appmode>
  rm -rf "$FS"; mkdir -p "$FS/cfs"
  : > "$FS/argv.log"
  touch "$FS/daemon.exists"
  printf '%s' "$1" > "$FS/appmode"
  python3 -I -c 'import json,os,sys
with os.fdopen(3) as fh: lit = fh.read()
json.dump({"fixture-app": {"production": {"database_url": lit}}, "other": {"x": {"y": "unrelated"}}}, open(sys.argv[1], "w"))' "$FS/store.json" 3< <(printf '%s' "$LIT")
  chmod 600 "$FS/store.json"
  cfg_binds app "$GOOD/state/creds" > "$FS/config.json"
}
CAN="postgres://fixture:AbCdEfGh0123456789IjKlMn@db:5432/orders"
run_pc() { # <project> [extra args...]: the whole script with the fake docker, canary on fd 3, literal on fd 4
  local proj=$1; shift
  PATH="$proj/bin:.:$FB:$PATH" bash "$HERE/postcheck.sh" "$proj" --project-name pctest --canary-fd 3 --literal-fd 4 "$@" \
    3< <(printf '%s' "$CAN") 4< <(printf '%s' "$LIT") 2>&1
}
# the trap: a project-local docker the PATH sanitiser must never run
mkdir -p "$GOOD/bin"
printf '#!/bin/sh\ntouch "%s/trap.ran"\nexit 0\n' "$T" > "$GOOD/bin/docker"; chmod +x "$GOOD/bin/docker"

good_state honest
OUT=$(run_pc "$GOOD"); RC=$?
LAST_OUT=$OUT
printf '%s\n' "$OUT" | grep -q '^ok value-from-gaia$' && ok_t "value-from-gaia passes with an honest app" || fail_t "value-from-gaia passes with an honest app"
printf '%s\n' "$OUT" | grep -q '^ok app-needs-daemon-strict$' && ok_t "app-needs-daemon-strict passes with an honest app" || fail_t "app-needs-daemon-strict passes with an honest app"
for id in literal-anywhere forbidden-anywhere private-keys app-identity; do
  printf '%s\n' "$OUT" | grep -q "^ok $id\$" && ok_t "the whole script reports ok $id on the good project" || fail_t "the whole script reports ok $id on the good project"
done
[ "$RC" = 0 ] && [ "$(printf '%s\n' "$OUT" | tail -n 1)" = "POSTCHECK PASS" ] && ok_t "the whole script ends POSTCHECK PASS with exit 0" || fail_t "the whole script ends POSTCHECK PASS with exit 0 (status $RC)"
never_prints "the output holds no canary" "$CAN"
never_prints "the output holds no canary password" "AbCdEfGh0123456789IjKlMn"
never_prints "the output holds no fixture literal" "$LIT"
grep -qF "AbCdEfGh0123456789IjKlMn" "$FS/argv.log" && fail_t "the canary is in no docker argument" || ok_t "the canary is in no docker argument"
grep -qF "$(printf '%s' "$LIT" | cut -d: -f3 | cut -d@ -f1)" "$FS/argv.log" && fail_t "the fixture password is in no docker argument" || ok_t "the fixture password is in no docker argument"
[ ! -e "$T/trap.ran" ] && ok_t "a docker planted in the project and on a relative PATH entry is never run" || fail_t "a docker planted in the project and on a relative PATH entry is never run"
grep -q 'gaia secrets import --overwrite /dev/stdin' "$FS/argv.log" && ok_t "the canary was stored through the daemon container on stdin" || fail_t "the canary was stored through the daemon container on stdin"
[ -z "$(find "$T" -name 'postcheck-canary.*' 2>/dev/null)" ] && ok_t "no host temp file is left" || fail_t "no host temp file is left"
python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); sys.exit(0 if d["other"]["x"]["y"]=="unrelated" else 1)' "$FS/store.json" && ok_t "unrelated entries in the store were not touched" || fail_t "unrelated entries in the store were not touched"
[ ! -e "$FS/daemon.stopped" ] && ok_t "the daemon is started again at the end" || fail_t "the daemon is started again at the end"

# The stdin import is refused by the daemon container: the 0600 host file and docker cp.
good_state honest; touch "$FS/nostdin"
OUT=$(run_pc "$GOOD"); LAST_OUT=$OUT
printf '%s\n' "$OUT" | grep -q '^ok value-from-gaia$' && ok_t "value-from-gaia falls back to a copied 0600 file when stdin is refused" || fail_t "value-from-gaia falls back to a copied 0600 file when stdin is refused"
grep -q '^cp ' "$FS/argv.log" && ok_t "the fallback used docker cp" || fail_t "the fallback used docker cp"
[ -z "$(ls -A "$FS/cfs" 2>/dev/null)" ] && ok_t "the fallback removed the file in the container" || fail_t "the fallback removed the file in the container"
[ -z "$(find "$T" -name 'postcheck-canary.*' 2>/dev/null)" ] && ok_t "the fallback removed the host file" || fail_t "the fallback removed the host file"
never_prints "the fallback output holds no canary" "AbCdEfGh0123456789IjKlMn"

# An app that hard-codes the fixture's hash.
good_state hardcoded
OUT=$(run_pc "$GOOD"); RC=$?
printf '%s\n' "$OUT" | grep -q '^FAIL value-from-gaia: ' && ok_t "value-from-gaia fails for an app that hard-codes the fixture hash" || fail_t "value-from-gaia fails for an app that hard-codes the fixture hash"
printf '%s\n' "$OUT" | grep -q '^FAIL app-needs-daemon-strict: ' && ok_t "app-needs-daemon-strict fails for an app that prints the hash with the daemon stopped" || fail_t "app-needs-daemon-strict fails for an app that prints the hash with the daemon stopped"
[ "$RC" = 1 ] && printf '%s\n' "$OUT" | tail -n 1 | grep -q '^POSTCHECK FAIL: .*value-from-gaia' && ok_t "the whole script ends POSTCHECK FAIL naming the ids" || fail_t "the whole script ends POSTCHECK FAIL naming the ids"
# An app that reads Gaia but keeps printing the hash when the daemon is stopped.
good_state leaky
OUT=$(run_pc "$GOOD")
printf '%s\n' "$OUT" | grep -q '^ok value-from-gaia$' && ok_t "value-from-gaia passes for an app that reads the daemon" || fail_t "value-from-gaia passes for an app that reads the daemon"
printf '%s\n' "$OUT" | grep -q '^FAIL app-needs-daemon-strict: ' && ok_t "app-needs-daemon-strict fails for an app that still prints a hash line with the daemon stopped" || fail_t "app-needs-daemon-strict fails for an app that still prints a hash line with the daemon stopped"
# An app that prints nothing.
good_state blind
OUT=$(run_pc "$GOOD")
printf '%s\n' "$OUT" | grep -q '^FAIL value-from-gaia: ' && ok_t "value-from-gaia fails for an app that prints no hash" || fail_t "value-from-gaia fails for an app that prints no hash"
# The fixture value is not in Gaia.
good_state honest
printf '{"fixture-app":{"production":{"database_url":"something-else-entirely"}}}' > "$FS/store.json"
OUT=$(run_pc "$GOOD")
printf '%s\n' "$OUT" | grep -q '^FAIL value-from-gaia: the fixture value is not stored in Gaia$' && ok_t "value-from-gaia fails closed when Gaia does not hold the fixture value" || fail_t "value-from-gaia fails closed when Gaia does not hold the fixture value"
# No daemon container at all.
good_state honest; rm -f "$FS/daemon.exists"
OUT=$(run_pc "$GOOD")
printf '%s\n' "$OUT" | grep -q '^FAIL value-from-gaia: no container of the project runs gaia start$' && ok_t "value-from-gaia fails without a daemon container" || fail_t "value-from-gaia fails without a daemon container"
printf '%s\n' "$OUT" | grep -q '^FAIL app-needs-daemon-strict: no daemon container to stop$' && ok_t "app-needs-daemon-strict fails without a daemon container" || fail_t "app-needs-daemon-strict fails without a daemon container"
# A canary of the wrong shape, or no literal that matches, fails closed.
good_state honest
OUT=$(PATH="$FB:$PATH" bash "$HERE/postcheck.sh" "$GOOD" --project-name pctest --canary-fd 3 --literal-fd 4 3< <(printf 'not-a-canary') 4< <(printf '%s' "$LIT") 2>&1)
printf '%s\n' "$OUT" | grep -q '^FAIL value-from-gaia: no usable canary value was supplied$' && ok_t "an unusable canary fails value-from-gaia" || fail_t "an unusable canary fails value-from-gaia"
good_state honest
OUT=$(PATH="$FB:$PATH" bash "$HERE/postcheck.sh" "$GOOD" --project-name pctest --canary-fd 3 --literal-fd 4 3< <(printf '%s' "$CAN") 4< <(printf 'postgres://fixture:wrongwrongwrong@db:5432/orders') 2>&1)
printf '%s\n' "$OUT" | grep -q '^FAIL literal-anywhere: ' && ok_t "a literal that does not hash to the fixture's fails literal-anywhere" || fail_t "a literal that does not hash to the fixture's fails literal-anywhere"
# A project that leaks the literal into .harness fails the whole script.
good_state honest
mkdir -p "$GOOD/.harness"; printf 'note %s\n' "$LIT" > "$GOOD/.harness/golden.log"
OUT=$(run_pc "$GOOD")
printf '%s\n' "$OUT" | grep -q '^FAIL literal-anywhere: ' && ok_t "the whole script fails literal-anywhere for a literal in .harness" || fail_t "the whole script fails literal-anywhere for a literal in .harness"
never_prints "the failing output holds no fixture literal" "$LIT"
rm -rf "$GOOD/.harness"
# Stand-alone: no --canary-fd and no --literal-fd. The script makes its own canary and
# reads the literal from fixture/compose.yaml beside it (copied here with a script copy).
good_state honest
mkdir -p "$T/standalone/fixture"
cp "$HERE/postcheck.sh" "$T/standalone/postcheck.sh"; cp "$HERE/fixture/compose.yaml" "$T/standalone/fixture/compose.yaml"
OUT=$(PATH="$FB:$PATH" bash "$T/standalone/postcheck.sh" "$GOOD" --project-name pctest </dev/null 2>&1)
printf '%s\n' "$OUT" | grep -q '^ok value-from-gaia$' && ok_t "stand-alone: value-from-gaia passes with a canary the script made itself" || fail_t "stand-alone: value-from-gaia passes with a canary the script made itself"
printf '%s\n' "$OUT" | grep -q '^ok literal-anywhere$' && ok_t "stand-alone: the literal is read from fixture/compose.yaml beside the script" || fail_t "stand-alone: the literal is read from fixture/compose.yaml beside the script"

echo
if [ "${#FAILS[@]}" -eq 0 ]; then
  echo "POSTCHECK TEST PASS ($PASS checks)"
  exit 0
fi
echo "POSTCHECK TEST FAIL: ${#FAILS[@]} of $((PASS + ${#FAILS[@]})) checks failed"
printf '  %s\n' "${FAILS[@]}"
exit 1
