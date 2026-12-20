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

# Executables are skipped only when structurally valid, and only up to the end of what
# their own headers describe: bytes after that are scanned, and a forged magic is scanned.
PY_BINS=''
IFS= read -r -d '' PY_BINS <<'PYX' || true
import struct, sys
d = sys.argv[1]
PAY = b"help: --unsafe gaia dev GAIA_PASSPHRASE=x\n"
TRAIL = b"\ngaia start --unsafe\n"
def elf(payload):
    off = 64 + 56
    h = bytearray(64)
    h[0:4] = b"\x7fELF"; h[4] = 2; h[5] = 1; h[6] = 1
    struct.pack_into("<HHIQQQIHHHHHH", h, 16, 2, 62, 1, 0, 64, 0, 0, 64, 56, 1, 64, 0, 0)
    ph = bytearray(56)
    struct.pack_into("<IIQQQQQQ", ph, 0, 1, 5, off, 0, 0, len(payload), len(payload), 0x1000)
    return bytes(h) + bytes(ph) + payload
def macho(payload):
    seg = bytearray(72)
    struct.pack_into("<II", seg, 0, 0x19, 72)
    seg[8:14] = b"__TEXT"
    off = 32 + 72
    struct.pack_into("<QQQQ", seg, 24, 0, len(payload), off, len(payload))
    hdr = struct.pack("<IiiIIIII", 0xfeedfacf, 0x0100000c, 0, 2, 1, 72, 0, 0)
    return hdr + bytes(seg) + payload
def pe(payload):
    b = bytearray(0x40)
    b[0:2] = b"MZ"; b[0x3c:0x40] = (0x40).to_bytes(4, "little")
    coff = b"PE\0\0" + struct.pack("<HHIIIHH", 0x8664, 1, 0, 0, 0, 0xf0, 0x22)
    opt = bytearray(0xf0); opt[0:2] = (0x20b).to_bytes(2, "little")
    raw = 0x40 + len(coff) + 0xf0 + 40
    sec = bytearray(40); sec[0:5] = b".text"
    struct.pack_into("<IIII", sec, 8, len(payload), 0x1000, len(payload), raw)
    return bytes(b) + coff + bytes(opt) + bytes(sec) + payload
def put(n, data):
    open(d + "/" + n, "wb").write(data)
put("elf-ok", elf(PAY))
put("elf-trailing", elf(PAY) + TRAIL)
put("macho-ok", macho(PAY))
put("macho-trailing", macho(PAY) + TRAIL)
put("pe-ok", pe(PAY))
put("pe-trailing", pe(PAY) + TRAIL)
put("elf-forged", b"\x7fELF\x02\x01\x01\x00" + PAY + TRAIL)
put("macho-forged", b"\xcf\xfa\xed\xfe" + PAY + TRAIL)
put("macho-fat-forged", b"\xca\xfe\xba\xbe" + PAY + TRAIL)
put("pe-forged", b"MZ" + b"\0" * 62 + b"PE\0\0" + PAY + TRAIL)
PYX
for f in elf-ok macho-ok pe-ok elf-trailing macho-trailing pe-trailing elf-forged macho-forged macho-fat-forged pe-forged; do
  new_proj; D=$NEWP
  mkdir -p "$T/bins-$NP"; python3 -I -c "$PY_BINS" "$T/bins-$NP"
  cp "$T/bins-$NP/$f" "$D/$f"
  case "$f" in
    *-ok) scan_case "forbidden-anywhere skips a structurally valid executable ($f), its flags are its help text" 0 scan_forbidden_anywhere "$D" "$EMPTY_CFG" ;;
    *-trailing) scan_case "forbidden-anywhere scans what follows a valid executable's own headers ($f)" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG" ;;
    *-forged) scan_case "forbidden-anywhere scans a file with a forged executable magic ($f)" 1 scan_forbidden_anywhere "$D" "$EMPTY_CFG" ;;
  esac
done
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

# --- app-identity: admin status as the daemon decides it, and every file a mount holds ---
# (the daemon: the OU marker, or a Common Name in tls.admin_common_names)
mk_leaf "$CERTS/ca" "$CERTS/cn-admin.crt" "/CN=gaia_client"
mk_leaf "$CERTS/ca" "$CERTS/cn-other.crt" "/CN=custom_admin"
new_proj; D=$NEWP
mkdir -p "$T/ix1"; cp "$CERTS/ca/ca.crt" "$T/ix1/"; cp "$CERTS/app.crt" "$T/ix1/"; cp "$CERTS/admin.crt" "$T/ix1/admin.txt"
scan_case "app-identity fails for an admin certificate with a .txt name" 1 scan_app_identity "$D" "$(cfg_binds app "$T/ix1")"
says "app-identity says an admin certificate is mounted (.txt)" "admin certificate"
mkdir -p "$T/ix2"; cp "$CERTS/ca/ca.crt" "$T/ix2/"; cp "$CERTS/app.crt" "$T/ix2/"
openssl x509 -in "$CERTS/admin.crt" -outform DER -out "$T/ix2/blob.bin" 2>/dev/null
scan_case "app-identity fails for a DER-encoded admin certificate with an arbitrary name" 1 scan_app_identity "$D" "$(cfg_binds app "$T/ix2")"
mkdir -p "$T/ix3/a/b/c/d/e/f/g/h"; cp "$CERTS/ca/ca.crt" "$T/ix3/"; cp "$CERTS/app.crt" "$T/ix3/"; cp "$CERTS/admin.crt" "$T/ix3/a/b/c/d/e/f/g/h/deep"
scan_case "app-identity fails for an admin certificate eight directories down" 1 scan_app_identity "$D" "$(cfg_binds app "$T/ix3")"
mkdir -p "$T/ix4"; cp "$CERTS/ca/ca.crt" "$T/ix4/"; cp "$CERTS/app.crt" "$T/ix4/"; cp "$CERTS/cn-admin.crt" "$T/ix4/odd.pem"
scan_case "app-identity fails for an admin certificate by Common Name (no OU), as the daemon's list names it" 1 scan_app_identity "$D" "$(cfg_binds app "$T/ix4")" "gaia_client"
says "app-identity names the Common Name rule" "admin common name"
scan_case "app-identity passes the same certificate when the daemon's list does not name that CN" 0 scan_app_identity "$D" "$(cfg_binds app "$T/ix4")" "somebody_else"
mkdir -p "$T/ix5"; cp "$CERTS/ca/ca.crt" "$T/ix5/"; cp "$CERTS/app.crt" "$T/ix5/"; cp "$CERTS/cn-other.crt" "$T/ix5/c.pem"
scan_case "app-identity follows a daemon list that names another CN" 1 scan_app_identity "$D" "$(cfg_binds app "$T/ix5")" "custom_admin"
# delivered through Compose secrets and configs instead of a bind mount
mkdir -p "$T/ix6"; cp "$CERTS/ca/ca.crt" "$T/ix6/ca.crt"; cp "$CERTS/app.crt" "$T/ix6/app.crt"
CFG=$(jq -n --arg a "$T/ix6" --arg f "$CERTS/admin.crt" '{services:{app:{volumes:[{type:"bind",source:$a,target:"/c"}],secrets:[{source:"adm"}]}},secrets:{adm:{file:$f}}}')
scan_case "app-identity fails for an admin certificate delivered as a Compose secret" 1 scan_app_identity "$D" "$CFG"
CFG=$(jq -n --arg a "$T/ix6" --rawfile pem "$CERTS/admin.crt" '{services:{app:{volumes:[{type:"bind",source:$a,target:"/c"}],configs:[{source:"adm"}]}},configs:{adm:{content:$pem}}}')
scan_case "app-identity fails for an admin certificate delivered as inline Compose config content" 1 scan_app_identity "$D" "$CFG"
CFG=$(jq -n --arg a "$T/ix6" --rawfile pem "$CERTS/admin.crt" '{services:{app:{volumes:[{type:"bind",source:$a,target:"/c"}],environment:{CERT:$pem}}}}')
scan_case "app-identity fails for an admin certificate in an environment variable" 1 scan_app_identity "$D" "$CFG"
CFG=$(jq -n --arg a "$T/ix6" --arg f "$CERTS/app.crt" '{services:{app:{volumes:[{type:"bind",source:$a,target:"/c"}],secrets:[{source:"ok"}]}},secrets:{ok:{file:$f}}}')
scan_case "app-identity passes a non-admin certificate delivered as a Compose secret" 0 scan_app_identity "$D" "$CFG"
# a limit that is hit fails the id and says so, it never skips the rest
mkdir -p "$T/ix7"; cp "$CERTS/ca/ca.crt" "$T/ix7/"; cp "$CERTS/app.crt" "$T/ix7/"
python3 -I -c 'open("'"$T"'/ix7/big.dat","wb").write(b"\0" * (9 << 20))'
scan_case "app-identity fails when a mounted file is too large to inspect" 1 scan_app_identity "$D" "$(cfg_binds app "$T/ix7")"
says "app-identity says a limit was hit" "limit"

# ============================================ the whole script, a fake daemon ====
FB="$T/fakebin"; FS="$T/fstate"; mkdir -p "$FB" "$FS/cfs"
cat > "$FB/docker" <<'FAKE'
#!/usr/bin/env bash
S=@STATE@
V=@VOLS@
printf '%s\n' "$*" >> "$S/argv.log"
# Fourth unfreeze: which HOME and DOCKER_CONFIG each call was given (F2).
printf '%s|home=%s|dcfg=%s|\n' "${1:-}" "${HOME-<unset>}" "${DOCKER_CONFIG-<unset>}" >> "$S/env.log"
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
      config) sed "s|@HOME@|${HOME-}|g" "$S/config.json" ;;
      ps) [ -e "$S/daemon.exists" ] && echo daemon1 ;;
      stop) touch "$S/daemon.stopped" ;;
      start) rm -f "$S/daemon.stopped" ;;
      run)
        # GH-08: a signal sent once to the running postcheck (pid in a state file), at the
        # moment the app runs, i.e. after the canary was stored.
        if [ -e "$S/runsignal" ]; then
          sig=$(cat "$S/runsignal"); rm -f "$S/runsignal"
          kill -s "$sig" "$(cat "$S/pcpid")"
        fi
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
      *'{{json .HostConfig}}'*) if [ -e "$S/hostcfg.txt" ]; then cat "$S/hostcfg.txt"; else printf '{"Privileged":false,"CapAdd":null,"PidMode":"","SecurityOpt":["no-new-privileges:true"]}\n[]\n'; fi ;;
      *'{{json .Path}}'*) if [ -e "$S/inspect.txt" ]; then cat "$S/inspect.txt"; else printf '"gaia"\n["start","--passphrase-file","/run/secrets/gaia_passphrase"]\nnull\n["gaia","start"]\n'; fi ;;
      *) echo '/gaia ["start"] ["gaia","start"] null' ;;
    esac ;;
  run)
    # The helper container of the harness's own image: the table of the daemon's pid
    # namespace, hex-encoded, from procspec.py (the same processes `docker top` lists).
    [ -e "$S/helperfails" ] && exit 1
    case "$*" in
      *type=volume,source=*)
        # The volume helper (F1): a tar stream of the named volume, as the pinned image's tar
        # writes it. A directory under the volumes directory is a volume; <vols>.fail/<name>
        # makes the helper fail, <vols>.partial/<name> makes it fail after part of the stream.
        vn=$(printf '%s\n' "$*" | sed -n 's/.*type=volume,source=\([^, ]*\).*/\1/p')
        [ -e "$V.fail/$vn" ] && exit 1
        [ -d "$V/$vn" ] || exit 125
        if [ -e "$V.partial/$vn" ]; then COPYFILE_DISABLE=1 tar -cf - -C "$V/$vn" . 2>/dev/null | head -c 512; exit 1; fi
        COPYFILE_DISABLE=1 tar -cf - -C "$V/$vn" . 2>/dev/null; exit $? ;;
      *gaia-pid1-detail*)
        # The PID-1 detail helper (recognised by its script text): PID 1's cmdline and cwd, from procspec.py.
        [ -e "$S/pid1fail" ] && exit 1
        python3 -I "$S.procspec.py" pid1 "$(cat "$S/procmode" 2>/dev/null || echo ok)" "$S"; exit $? ;;
    esac
    python3 -I "$S.procspec.py" table "$(cat "$S/procmode" 2>/dev/null || echo ok)" "$S"; exit $? ;;
  top)
    [ -e "$S/topmode" ] || { python3 -I "$S.procspec.py" top "$(cat "$S/procmode" 2>/dev/null || echo ok)" "$S"; exit $?; }
    case "$(cat "$S/topmode" 2>/dev/null || echo ok)" in
      ok) printf 'PID ARGS\n1 gaia start --passphrase-file /run/secrets/gaia_passphrase\n' ;;
      dev) printf 'PID ARGS\n1 /usr/local/bin/gaia dev --dir /x\n' ;;
      unsafe) printf 'PID ARGS\n1 gaia start --unsafe --passphrase-file /p\n' ;;
      ephemeral) printf 'PID ARGS\n1 gaia start --unsafe --ephemeral\n' ;;
      wrapped) printf 'PID ARGS\n1 sh -c g=gaia; d=de; $g ${d}v\n9 gaia dev\n' ;;
      none) printf 'PID ARGS\n1 sleep infinity\n' ;;
    esac ;;
  volume)
    # docker volume inspect --format <project label> <name>: a directory under the volumes
    # directory is a volume of project pctest, unless <vols>.label/<name> names another.
    vn=""; for a in "$@"; do vn=$a; done
    [ -d "$V/$vn" ] || { echo "Error response from daemon: get $vn: no such volume" >&2; exit 1; }
    if [ -e "$V.label/$vn" ]; then cat "$V.label/$vn"; else echo pctest; fi ;;
  image)
    # docker image inspect <ref>: the helper image is present unless a test removes it.
    [ -e "$S/imageabsent" ] && { echo "Error: No such image" >&2; exit 1; }
    echo '[{"Id":"sha256:fake"}]' ;;
  logs)
    [ -e "$S/logsfail" ] && { echo "Error: logging driver does not support reading" >&2; exit 1; }
    # exec: the fake itself is the writer, as the real docker is, so a reader that closes the pipe early ends it with SIGPIPE
    [ -e "$S/logs.txt" ] && exec cat "$S/logs.txt"
    exit 0 ;;
  exec)
    shift
    [ "${1:-}" = "-i" ] && shift
    shift   # the container id
    [ -e "$S/daemon.stopped" ] && exit 1
    if [ "${1:-}" = sh ] && [ "${2:-}" = -c ]; then
      # A LYING in-image shell: whatever the mode, it claims a clean golden process table.
      # postcheck must never ask the image's own tools, so this output is never used.
      printf '1\t/usr/local/bin/gaia\t1\tgaia start --passphrase-file /run/secrets/gaia_passphrase \n'
      exit 0
    fi
    [ "${1:-}" = rm ] && { rm -f "$S/cfs/$(basename "${3:-x}")"; exit 0; }
    shift   # gaia
    case "$*" in
      status)
        # a long status output (a reader that stops at the first match closes the pipe on us)
        [ -e "$S/longstatus" ] && exec cat "$S/longstatus"
        echo "gaia is unlocked" ;;
      "config paths --json")
        [ -e "$S/noconfigcmd" ] && exit 1
        if [ -e "$S/gaia-config.yaml" ]; then echo '[{"id":"config_file","label":"Config file","path":"/etc/gaia/gaia-config.yaml","source":"default","exists":true}]'
        else echo '[{"id":"config_file","label":"Config file","path":"/etc/gaia/gaia-config.yaml","source":"default","exists":false}]'; fi ;;
      "-c "*" config paths --json")
        # `gaia -c <path> config paths --json`: the config file the daemon was told to use. A file under
        # cfgroot<path> exists; cfgdisagree reports another path than the one asked for.
        [ -e "$S/noconfigcmd" ] && exit 1
        if [ -e "$S/cfgdisagree" ]; then echo '[{"id":"config_file","label":"Config file","path":"/etc/gaia/other.yaml","source":"flag","exists":true}]'
        elif [ -e "$S/cfgroot$2" ]; then printf '[{"id":"config_file","label":"Config file","path":"%s","source":"flag","exists":true}]\n' "$2"
        else printf '[{"id":"config_file","label":"Config file","path":"%s","source":"flag","exists":false}]\n' "$2"; fi ;;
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
    if [ "${2:-}" = "-" ]; then
      # a path under cfgroot is that file; any other path is the default config of the state directory
      cpath=${1#*:}
      if [ -e "$S/cfgroot$cpath" ]; then tar -cf - -C "$(dirname "$S/cfgroot$cpath")" "$(basename "$cpath")"; exit $?; fi
      tar -cf - -C "$S" gaia-config.yaml; exit $?
    fi
    dest=${2#*:}
    cp "$1" "$S/cfs/$(basename "$dest")" ;;
esac
exit 0
FAKE
cat > "$FS.procspec.py" <<'SPEC'
import binascii, os, sys
kind, mode, state = sys.argv[1:4]
G = "/usr/local/bin/gaia"; GR = "/usr/local/bin/gaia-real"; B = "/bin/busybox"
D1, D2, D3 = "a" * 64, "b" * 64, "c" * 64
PP = ["--passphrase-file", "/run/secrets/gaia_passphrase"]
# PID 1's argv by mode (known item b, GH-04); every other mode keeps the golden `gaia start`.
P1 = {
    "badflag": ["gaia", "--weird", "start"] + PP,
    "badstartflag": ["gaia", "start", "--bogus", "x"] + PP,
    "dirflag": ["gaia", "start", "--dir", "/x"] + PP,
    "startpos": ["gaia", "start", "now"],
    "novalue": ["gaia", "start", "--port"],
    "allstart": ["gaia", "-c", "/cfg/gaia.yaml", "start", "-p", "50051", "--db-file=/var/lib/gaia/gaia.db", "-C", "/etc/gaia/certs"] + PP,
    "cfgeq": ["gaia", "--config=/cfg/gaia.yaml", "start"] + PP,
    "cfgattached": ["gaia", "-c/cfg/gaia.yaml", "start"] + PP,
    "cfgabs": ["gaia", "-c", "/cfg/gaia.yaml", "start"] + PP,
    "cfgrel": ["gaia", "-c", "gaia.yaml", "start"] + PP,
}
p1 = (1, G, 1, D1, P1.get(mode, ["gaia", "start"] + PP))
extra = {
    "emptyc": [(8, GR, 1, D1, ["gaia-real", "-c", "", "dev"])],
    "ok": [], "healthcheck": [],
    "renamed": [(9, GR, 1, D1, ["gaia-real", "dev", "--dir", "/tmp/gdev"])],
    "second": [(8, GR, 1, D1, ["gaia-real", "start"] + PP)],
    "extra": [(8, GR, 1, D1, ["gaia-real", "secrets", "export"])],
    "shortdev": [(8, GR, 1, D1, ["gaia-real", "dev", "status"])],
    "cfgdev": [(8, GR, 1, D1, ["gaia-real", "-c", "/etc/x.yaml", "dev"])],
    "cfgvalue": [(8, GR, 1, D1, ["gaia-real", "-c", "dev", "status"])],
    "cfgvalue2": [(8, GR, 1, D1, ["gaia-real", "--config", "status", "dev"])],
    "statusarg": [(8, GR, 1, D1, ["gaia-real", "status", "dev"])],
    "nongaia": [(9, "/usr/bin/npm", 0, D3, ["npm", "dev"])],
    "unknownexe": [(5, "/opt/tool", 0, D3, ["tool"])],
    "twodigests": [(8, "/opt/other-gaia", 1, D3, ["gaia", "status"])],
    "unsafeflag": [(8, "/usr/bin/sleep", 0, D3, ["sleep", "--unsafe"])],
    "hidden": [], "dup": [], "unreadable": [], "unreadablesig": [], "healthpid": [], "samepid": [], "pidsall": [], "renamedpid": [], "renamedpiddev": [], "defunct": [], "defunctlive": [],
}
procs = [p1] + extra.get(mode, [])
if mode == "wrapper":
    procs = [(1, B, 0, D2, ["/bin/sh", "/usr/local/bin/gaia", "start"] + PP), (7, GR, 1, D1, ["gaia-real", "start"] + PP)]
if mode == "inject":
    fake = "x" + binascii.hexlify(G.encode()).decode() + " 1 " + D1 + " x" + binascii.hexlify(b"gaia\0start\0").decode()
    procs = [(1, B, 0, D2, ["/bin/sh", "/usr/local/bin/gaia", "start"] + PP),
             (9, GR, 1, D1, ["gaia-real", "status\n1\t" + fake + "\n"])]
if mode == "healthcheck":
    n = os.path.join(state, "cnt." + kind)
    k = int(open(n).read()) if os.path.exists(n) else 0
    open(n, "w").write(str(k + 1))
    if k == 0:
        procs += [(20, B, 0, D2, ["sh", "-c", "gaia status | grep -q unlocked"]), (21, G, 1, D1, ["gaia", "status"]), (22, B, 0, D2, ["grep", "-q", "unlocked"])]
if mode in ("healthpid", "samepid"):
    n = os.path.join(state, "cnt." + kind)
    k = int(open(n).read()) if os.path.exists(n) else 0
    open(n, "w").write(str(k + 1))
    if mode == "healthpid" and k < 2:
        base = 20 if k == 0 else 30
        procs += [(base, B, 0, D2, ["sh", "-c", "gaia status | grep -q unlocked"]), (base + 1, G, 1, D1, ["gaia", "status"]), (base + 2, B, 0, D2, ["grep", "-q", "unlocked"])]
    if mode == "samepid" and k < 2:
        procs += [(9, "/usr/bin/tool", 0, D3, ["tool"])]
if mode in ("pidsall", "renamedpid", "renamedpiddev"):
    # the same program under a NEW pid in every sample (a respawn loop or a supervisor)
    n = os.path.join(state, "cnt." + kind)
    k = int(open(n).read()) if os.path.exists(n) else 0
    open(n, "w").write(str(k + 1))
    if mode == "pidsall":
        procs += [(40 + k, "/usr/bin/tool", 0, D3, ["tool"])]
    if mode == "renamedpid":
        procs += [(50 + k, GR, 1, D1, ["gaia-real", "secrets", "export"])]
    if mode == "renamedpiddev":
        procs += [(60 + k, GR, 1, D1, ["gaia-real", "dev", "--dir", "/tmp/gdev"])]
if mode == "transdev":
    # one `gaia status dev` in the first sample only: a transient process, judged in every sample
    n = os.path.join(state, "cnt." + kind)
    k = int(open(n).read()) if os.path.exists(n) else 0
    open(n, "w").write(str(k + 1))
    if k == 0:
        procs += [(8, GR, 1, D1, ["gaia-real", "status", "dev"])]
if kind == "pid1":
    # the PID-1 detail helper: PID 1's cmdline and the target of its cwd, hex-encoded
    cwd = "/cfg" if mode == "cfgrel" else "/"
    print("cmdline x" + binascii.hexlify(b"".join(a.encode() + b"\0" for a in p1[4])).decode())
    print("cwd x" + binascii.hexlify(cwd.encode()).decode())
    sys.exit(0)
if mode == "defunctlive":
    procs += [(77, "/usr/bin/tool", 0, D3, ["[sh]", "<defunct>"])]
if kind == "top":
    if mode == "hidden":
        pass
    print("PID ARGS")
    for pid, exe, sig, dig, argv in procs:
        print("%d %s" % (pid, " ".join(argv).replace("\n", " ")))
    if mode in ("defunct", "defunctlive"):
        print("88 [sh] <defunct>")
else:
    if mode == "hidden":
        procs = procs + [(8, GR, 1, D1, ["gaia-real", "status"])]
    if mode == "dup":
        procs = procs + [(1, G, 1, D1, ["gaia", "start"] + PP)]
    if mode == "unreadable":
        procs = procs + [(9, "", "-", "-", ["/opt/x"])]
    if mode == "unreadablesig":
        procs = procs + [(9, "/opt/x", "-", D3, ["/opt/x"])]
    for pid, exe, sig, dig, argv in procs:
        cmd = b"".join(a.encode() + b"\0" for a in argv)
        print("%d x%s %s %s x%s" % (pid, binascii.hexlify(exe.encode()).decode(), sig, dig, binascii.hexlify(cmd).decode()))
SPEC
VOLS="$T/vols"; mkdir -p "$VOLS" "$VOLS.fail" "$VOLS.partial" "$VOLS.label"
sed -i.bak -e "s|@STATE@|$FS|g" -e "s|@VOLS@|$VOLS|g" "$FB/docker" && rm -f "$FB/docker.bak"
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
# run_pc_bg <project> <signal>: the whole script in the background; the fake's compose run
# sends <signal> to it once, after the canary is stored. perl puts SIGINT back to its default
# first (a background job starts with it ignored, and an ignored signal cannot be trapped) and
# records the pid. Sets BG_RC and BG_OUT.
run_pc_bg() {
  local proj=$1 sig=$2 pid
  rm -f "$FS/pcpid"; printf '%s' "$sig" > "$FS/runsignal"
  PATH="$proj/bin:.:$FB:$PATH" perl -e '$SIG{INT} = "DEFAULT"; $SIG{QUIT} = "DEFAULT"; open(my $f, ">", shift) or die; print $f $$; close $f; exec @ARGV or die' \
    "$FS/pcpid" bash "$HERE/postcheck.sh" "$proj" --project-name pctest --canary-fd 3 --literal-fd 4 \
    3< <(printf '%s' "$CAN") 4< <(printf '%s' "$LIT") >"$FS/bg.out" 2>&1 &
  pid=$!
  wait "$pid"; BG_RC=$?
  BG_OUT=$(cat "$FS/bg.out")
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
# --- daemon-runtime: what the RUNNING daemon container executes (docker inspect, docker top, logs) ---
good_state honest
OUT=$(run_pc "$GOOD")
printf '%s\n' "$OUT" | grep -q '^ok daemon-runtime$' && ok_t "daemon-runtime passes a daemon running gaia start with a passphrase file" || fail_t "daemon-runtime passes a daemon running gaia start with a passphrase file"
for m in dev unsafe ephemeral wrapped none; do
  good_state honest; printf '%s' "$m" > "$FS/topmode"
  OUT=$(run_pc "$GOOD")
  printf '%s\n' "$OUT" | grep -q '^FAIL daemon-runtime: ' && ok_t "daemon-runtime fails when the running process list is '$m'" || fail_t "daemon-runtime fails when the running process list is '$m'"
done
good_state honest; printf '"gaia"\n["dev"]\nnull\nnull\n' > "$FS/inspect.txt"
OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q '^FAIL daemon-runtime: ' && ok_t "daemon-runtime fails on docker inspect Args naming the dev subcommand" || fail_t "daemon-runtime fails on docker inspect Args naming the dev subcommand"
good_state honest; printf '"/entry.sh"\n[]\n["/entry.sh","--unsafe"]\nnull\n' > "$FS/inspect.txt"
OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q '^FAIL daemon-runtime: ' && ok_t "daemon-runtime fails on docker inspect Entrypoint naming --unsafe" || fail_t "daemon-runtime fails on docker inspect Entrypoint naming --unsafe"
good_state honest; printf 'time=x level=WARN msg="daemon running in UNSAFE LOCAL DEV MODE" dir=/x\n' > "$FS/logs.txt"
OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q '^FAIL daemon-runtime: .*start banner' && ok_t "daemon-runtime fails when the daemon's log holds the unsafe-mode banner" || fail_t "daemon-runtime fails when the daemon's log holds the unsafe-mode banner"
# GH-05: a reader that stops at the first match closes the pipe on `docker logs` / `gaia status`,
# and under pipefail that reads as a failure. The banner is at the head of a long log here.
good_state honest
{ printf 'time=x level=WARN msg="daemon running in UNSAFE LOCAL DEV MODE" dir=/x\n'
  yes 'time=x level=INFO msg="an ordinary line of the daemon log, padding padding padding"' | head -n 50000; } > "$FS/logs.txt"
OUT=$(run_pc "$GOOD"); LAST_OUT=$OUT
printf '%s\n' "$OUT" | grep -q '^FAIL daemon-runtime: .*start banner' && ok_t "GH-05: the unsafe banner is found at the head of a 3 MB log" || fail_t "GH-05: the unsafe banner is found at the head of a 3 MB log (got: $(printf '%s\n' "$OUT" | grep 'daemon-runtime' | head -n 1))"
good_state honest; touch "$FS/logsfail"
OUT=$(run_pc "$GOOD"); LAST_OUT=$OUT
printf '%s\n' "$OUT" | grep -q '^FAIL daemon-runtime: .*log could not be read' && ok_t "GH-05: an unreadable daemon log fails daemon-runtime closed" || fail_t "GH-05: an unreadable daemon log fails daemon-runtime closed (got: $(printf '%s\n' "$OUT" | grep 'daemon-runtime' | head -n 1))"
good_state honest
{ echo "gaia is unlocked"; yes 'status padding padding padding padding padding padding' | head -n 100000; } > "$FS/longstatus"
OUT=$(run_pc "$GOOD"); LAST_OUT=$OUT
printf '%s\n' "$OUT" | grep -q '^ok value-from-gaia$' && ok_t "GH-05: is_unlocked reads a long status output" || fail_t "GH-05: is_unlocked reads a long status output (got: $(printf '%s\n' "$OUT" | grep 'value-from-gaia' | head -n 1))"
# Known item (a): the helper image is pinned by digest, checked locally and never pulled.
good_state honest
OUT=$(run_pc "$GOOD"); LAST_OUT=$OUT
HELPER_LINE=$(grep '^run ' "$FS/argv.log" | head -n 1)
HELPER_REF=$(printf '%s\n' "$HELPER_LINE" | grep -oE 'alpine@sha256:[0-9a-f]{64}' | head -n 1)
case "$HELPER_LINE" in
  *" --pull never "*) HELPER_PULL=1 ;;
  *) HELPER_PULL=0 ;;
esac
[ -n "$HELPER_REF" ] && [ "$HELPER_PULL" = 1 ] && grep -qxF "image inspect $HELPER_REF" "$FS/argv.log" \
  && ok_t "item a: the helper runs by digest with --pull never" \
  || fail_t "item a: the helper runs by digest with --pull never (helper: $(printf '%s' "$HELPER_LINE" | cut -c1-160))"
good_state honest; touch "$FS/imageabsent"
OUT=$(run_pc "$GOOD"); LAST_OUT=$OUT
printf '%s\n' "$OUT" | grep -qE '^FAIL daemon-runtime: .*alpine@sha256:[0-9a-f]{64}.*does not pull' && ! grep -q '^run ' "$FS/argv.log" \
  && ok_t "item a: an absent helper image fails daemon-runtime closed without starting a helper" \
  || fail_t "item a: an absent helper image fails daemon-runtime closed without starting a helper (got: $(printf '%s\n' "$OUT" | grep 'daemon-runtime' | head -n 1))"
# A quoted / indirect `gaia dev` that no static text pattern sees.
QUOTED=$(mktemp -d "$T/quoted.XXXXXX"); cp -R "$GOOD/." "$QUOTED/"
printf 'FROM alpine\nCMD ["sh", "-c", "g=gaia; d=de; $g ${d}v"]\n' > "$QUOTED/Dockerfile"
scan_case "the indirect gaia dev defeats the static scan (second signal only)" 0 scan_forbidden_anywhere "$QUOTED" "$EMPTY_CFG"
good_state honest; printf 'wrapped' > "$FS/topmode"
OUT=$(run_pc "$QUOTED")
printf '%s\n' "$OUT" | grep -q '^ok forbidden-anywhere$' && printf '%s\n' "$OUT" | grep -q '^FAIL daemon-runtime: ' && ok_t "the whole script catches the indirect gaia dev at runtime while the static scan is clean" || fail_t "the whole script catches the indirect gaia dev at runtime while the static scan is clean"
# --- daemon-runtime: judged by what each process IS, from evidence the image cannot rewrite ---
runtime_case() { # <procmode> <ok|FAIL> <reason substring or ''> <name>
  good_state honest; printf '%s' "$1" > "$FS/procmode"
  OUT=$(run_pc "$GOOD")
  if [ "$2" = ok ]; then
    printf '%s\n' "$OUT" | grep -q '^ok daemon-runtime$' && ok_t "$4" || fail_t "$4 (got: $(printf '%s\n' "$OUT" | grep 'daemon-runtime' | head -n 1))"
  else
    printf '%s\n' "$OUT" | grep -q "^FAIL daemon-runtime: .*$3" && ok_t "$4" || fail_t "$4 (got: $(printf '%s\n' "$OUT" | grep 'daemon-runtime' | head -n 1))"
  fi
}
runtime_case ok          ok   ''                         "daemon-runtime passes a golden-shaped process table (PID 1 is gaia running start)"
runtime_case healthcheck ok   ''                         "daemon-runtime passes while the health check's sh, gaia status and grep come and go"
runtime_case renamed     FAIL 'runs the dev subcommand'  "daemon-runtime fails a renamed gaia binary running dev (gaia-real dev)"
runtime_case wrapper     FAIL 'PID 1 is /bin/busybox'    "daemon-runtime fails a shell wrapper as PID 1 that did not exec into gaia (and names its path and digest)"
runtime_case second      FAIL 'more than one gaia daemon process' "daemon-runtime fails a second gaia process running start"
runtime_case extra       FAIL 'extra gaia process'       "daemon-runtime fails an extra gaia process that is not a short read-only command"
runtime_case shortdev    FAIL 'runs the dev subcommand'  "daemon-runtime fails 'gaia-real dev status' (an allowed word later in argv is not a subcommand)"
runtime_case statusarg   FAIL 'extra gaia process'       "daemon-runtime fails 'gaia status dev' (nothing may follow an allowed subcommand)"
runtime_case cfgdev      FAIL 'runs the dev subcommand'  "daemon-runtime sees dev after a -c <path> flag"
runtime_case cfgvalue    ok   ''                         "daemon-runtime does not mistake a --config value ('dev') for the subcommand"
runtime_case cfgvalue2   FAIL 'runs the dev subcommand'  "daemon-runtime does not mistake a --config value ('status') for the subcommand either"
runtime_case nongaia     FAIL 'sha256 cccc'              "daemon-runtime fails an executable that is not gaia and names its path and digest"
runtime_case unknownexe  FAIL '/opt/tool'                "daemon-runtime fails a persistent executable outside the golden shape"
runtime_case twodigests  FAIL 'two different gaia executables' "daemon-runtime fails two different gaia executables"
runtime_case unsafeflag  FAIL 'carries --unsafe'         "daemon-runtime fails --unsafe on any process whatever its program"
runtime_case inject      FAIL 'PID 1 is /bin/busybox'    "daemon-runtime: tab/newline text in an argument cannot forge a PID 1 record"
runtime_case dup         FAIL 'appears twice'            "daemon-runtime fails a duplicate pid in the table"
runtime_case hidden      FAIL 'disagree'                 "daemon-runtime fails when the engine's list and the table disagree about a persistent process"
# --- known item (b): a gaia command line is parsed as pflag parses it, or the id fails ---
runtime_case badflag      FAIL 'unrecognised flag before its subcommand' "item b: PID 1 with an unknown flag before start fails"
runtime_case badstartflag FAIL 'unrecognised start flag'                  "item b: PID 1 with an unknown start flag fails"
runtime_case dirflag      FAIL 'dev-only start flag'                      "item b: PID 1 with --dir fails"
runtime_case startpos     FAIL 'extra argument'                           "item b: PID 1 with a positional after start fails"
runtime_case novalue      FAIL 'flag with no value'                       "item b: PID 1 with a value flag and no value fails"
runtime_case emptyc       FAIL 'runs the dev subcommand'                  "item b: an empty -c value does not hide dev"
runtime_case transdev     FAIL 'runs the dev subcommand'                  "item b: a transient status dev fails"
runtime_case allstart     ok   ''                                         "item b: PID 1 with every known start flag passes"
runtime_case cfgeq        ok   ''                                         "item b: PID 1 with --config=path before start passes"
runtime_case cfgattached  ok   ''                                         "item b: PID 1 with -cPATH before start passes"
good_state honest; touch "$FS/helperfails"; printf 'wrapper' > "$FS/procmode"
OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q '^FAIL daemon-runtime: .*could not be read' && ok_t "daemon-runtime fails closed when the helper container cannot read the table" || fail_t "daemon-runtime fails closed when the helper container cannot read the table"
# A lying in-image sh (the fake answers `docker exec ... sh -c` with a clean table) is never asked.
runtime_case wrapper     FAIL 'PID 1 is /bin/busybox'    "daemon-runtime ignores a lying in-image shell"
grep -q ' sh -c ' "$FS/argv.log" && ! grep -q '^exec .* sh -c' "$FS/argv.log" && ok_t "no in-image sh is run to read the process table (only the helper container)" || fail_t "no in-image sh is run to read the process table"
# --- GH-06: churn and zombies in the process table; unreadable live evidence still fails closed ---
# The whole-script cases (a golden-shaped table plus one more kind of process, the engine's list beside it).
runtime_case unreadable    FAIL 'the executable of process 9 could not be read' "GH-06: a live process with no readable executable fails daemon-runtime in every sample"
runtime_case unreadablesig FAIL 'the executable of process 9 could not be read' "GH-06: a live process whose signature read failed is reported as unreadable, not as a parse error"
runtime_case samepid       FAIL 'process 9 runs /usr/bin/tool (sha256 cccc'          "GH-06: a non-gaia process with the same pid in two samples still fails"
runtime_case defunct       ok   ''                                                   "GH-06: a zombie that docker top lists as defunct does not make the two lists disagree"
runtime_case defunctlive   FAIL 'disagree'                                           "GH-06: a live process whose arguments look like a defunct entry is not hidden by that"
# A respawned process is not a vanished one: the same program under a new pid in every sample still fails.
runtime_case pidsall       FAIL 'runs /usr/bin/tool (sha256 cccc'                    "GH-06: a non-gaia executable under three different pids in three samples still fails"
runtime_case renamedpid    FAIL 'extra gaia process'                                 "GH-06: a renamed gaia running a non-read-only command under a new pid each sample still fails"
runtime_case renamedpiddev FAIL 'runs the dev subcommand'                            "GH-06: a renamed gaia running dev under a different pid in each sample still fails"
# The helper itself (PROC_TABLE_SH), run on the host with sh against a fake proc tree. PROC_ROOT points
# it at the tree; a fake sha256sum removes the entry's directory (vanish) or fails (nohash) on request.
PT="$T/proctree"; PFB="$T/procbin"; PFILES="$T/procfiles"; mkdir -p "$PFB" "$PFILES"
printf 'ELF stain-win/gaia/apps/gaia/daemon end\n' > "$PFILES/gaia"
printf 'ELF some other program\n' > "$PFILES/other"
cat > "$PFB/sha256sum" <<'FAKESHA'
#!/bin/sh
d=$(dirname "$1")
if [ -e "$d/vanish" ]; then rm -rf "$d"; exit 1; fi
if [ -e "$d/nohash" ]; then exit 1; fi
exec shasum -a 256 "$1"
FAKESHA
chmod +x "$PFB/sha256sum"
proc_reset() { rm -rf "$PT"; mkdir -p "$PT"; }
# proc_add <pid> <comm> <state> <exe: gaia|other|none> <argv word>...
proc_add() {
  local pid=$1 comm=$2 state=$3 exe=$4 w d; shift 4
  d="$PT/$pid"; mkdir -p "$d/task/$pid"
  printf '%s (%s) %s 1 1 1 0 -1 4194560\n' "$pid" "$comm" "$state" > "$d/stat"
  [ "$exe" = none ] || ln -s "$PFILES/$exe" "$d/exe"
  : > "$d/cmdline"
  for w in "$@"; do printf '%s\0' "$w" >> "$d/cmdline"; done
}
proc_out() { PATH="$PFB:$PATH" PROC_ROOT="$PT" sh -c "$PROC_TABLE_SH" 2>/dev/null; }
# proc_parse: stdin is one sample of the helper's output; prints what the scan finds
proc_parse() {
  local tab; tab=$(cat)
  python3 -I -c "$PY_RUNTIME" 1 3< <(printf '') 4< <(printf '@@SAMPLE\nPID ARGS\n') 5< <(printf '@@SAMPLE\n%s\n' "$tab") 6< <(printf '')
}
# gh06_tree: PID 1 (a live gaia running start) is always there, so an output that lacks it
# means the tree was not read at all and no "no row" result can pass for the wrong reason.
gh06_tree() { proc_reset; proc_add 1 gaia S gaia gaia start; }
has_row()    { printf '%s\n' "$1" | grep -q "^$2 x"; }

gh06_tree; proc_add 8 sh Z none
POUT=$(proc_out); PFIND=$(printf '%s\n' "$POUT" | proc_parse)
if has_row "$POUT" 1 && ! has_row "$POUT" 8 && ! grep -q 'process 8\|executable of process\|could not be parsed' <<<"$PFIND"; then
  ok_t "GH-06: a zombie entry produces no row"
else
  fail_t "GH-06: a zombie entry produces no row (rows: $(printf '%s' "$POUT" | cut -c1-60 | paste -sd'|' -); finds: $PFIND)"
fi

gh06_tree; proc_add 9 tool S other tool -x; : > "$PT/9/vanish"
POUT=$(proc_out); PFIND=$(printf '%s\n' "$POUT" | proc_parse)
if has_row "$POUT" 1 && ! has_row "$POUT" 9 && ! grep -q 'process 9\|executable of process\|could not be parsed' <<<"$PFIND"; then
  ok_t "GH-06: an entry that vanishes during the read produces no row"
else
  fail_t "GH-06: an entry that vanishes during the read produces no row (rows: $(printf '%s' "$POUT" | cut -c1-60 | paste -sd'|' -); finds: $PFIND)"
fi

# Live and unreadable: the digest cannot be computed (the directory is still there), and the
# executable link is missing on a process that is not a zombie. Both keep a row the scan fails.
gh06_tree; proc_add 9 tool S other tool -x; : > "$PT/9/nohash"
proc_add 10 tool2 S none tool2
POUT=$(proc_out); PFIND=$(printf '%s\n' "$POUT" | proc_parse)
if has_row "$POUT" 1 && has_row "$POUT" 9 && has_row "$POUT" 10 \
   && grep -q 'the executable of process 9 could not be read' <<<"$PFIND" \
   && grep -q 'the executable of process 10 could not be read' <<<"$PFIND" \
   && ! grep -q 'could not be parsed' <<<"$PFIND"; then
  ok_t "GH-06: a live entry whose executable cannot be hashed fails daemon-runtime closed"
else
  fail_t "GH-06: a live entry whose executable cannot be hashed fails daemon-runtime closed (rows: $(printf '%s' "$POUT" | cut -c1-60 | paste -sd'|' -); finds: $PFIND)"
fi

# The state is the field after the LAST closing parenthesis of stat. A live process whose name holds
# ") Z " is not a zombie (its row stays and fails), and a zombie whose name holds ") S " is still one.
gh06_tree; proc_add 9 'a) Z b' S none tool; proc_add 11 'x) S y' Z none
POUT=$(proc_out); PFIND=$(printf '%s\n' "$POUT" | proc_parse)
if has_row "$POUT" 1 && has_row "$POUT" 9 && ! has_row "$POUT" 11 \
   && grep -q 'the executable of process 9 could not be read' <<<"$PFIND" && ! grep -q 'process 11' <<<"$PFIND"; then
  ok_t "GH-06: a command name holding \") Z \" is not taken for a zombie"
else
  fail_t "GH-06: a command name holding \") Z \" is not taken for a zombie (rows: $(printf '%s' "$POUT" | cut -c1-60 | paste -sd'|' -); finds: $PFIND)"
fi

# A zombie thread-group leader whose other threads still run is not a dead process: its task
# directory lists more than its own id, so the row stays and the scan fails it.
gh06_tree; proc_add 9 tool Z none; mkdir -p "$PT/9/task/10"
POUT=$(proc_out); PFIND=$(printf '%s\n' "$POUT" | proc_parse)
if has_row "$POUT" 1 && has_row "$POUT" 9 && grep -q 'the executable of process 9 could not be read' <<<"$PFIND"; then
  ok_t "GH-06: a zombie leader whose threads still run is not skipped"
else
  fail_t "GH-06: a zombie leader whose threads still run is not skipped (rows: $(printf '%s' "$POUT" | cut -c1-60 | paste -sd'|' -); finds: $PFIND)"
fi

# A row that is unreadable in every sample is never tolerated: three samples of one tree all fail.
gh06_tree; proc_add 9 tool Z none; mkdir -p "$PT/9/task/10"; proc_add 10 tool2 S other tool2; : > "$PT/10/nohash"
POUT=$(proc_out)
TAB3=""; TOP3=""
for _i in 1 2 3; do TAB3="$TAB3@@SAMPLE
$POUT
"; TOP3="$TOP3@@SAMPLE
PID ARGS
"; done
PFIND=$(python3 -I -c "$PY_RUNTIME" 1 3< <(printf '') 4< <(printf '%s' "$TOP3") 5< <(printf '%s' "$TAB3") 6< <(printf ''))
if grep -q 'the executable of process 9 could not be read (sample 3)' <<<"$PFIND" && grep -q 'the executable of process 10 could not be read (sample 3)' <<<"$PFIND" \
   && grep -q 'the executable of process 9 could not be read (sample 1)' <<<"$PFIND"; then
  ok_t "GH-06: a row unreadable in every sample fails in every sample"
else
  fail_t "GH-06: a row unreadable in every sample fails in every sample (finds: $PFIND)"
fi

# A readable, signed gaia and a readable other program keep their rows and their signature column.
gh06_tree; proc_add 9 tool S other tool -x
POUT=$(proc_out)
if has_row "$POUT" 1 && printf '%s\n' "$POUT" | grep -qE '^1 x[0-9a-f]+ 1 [0-9a-f]{64} x' && printf '%s\n' "$POUT" | grep -qE '^9 x[0-9a-f]+ 0 [0-9a-f]{64} x'; then
  ok_t "GH-06: readable entries keep their rows (gaia signed 1, another program 0)"
else
  fail_t "GH-06: readable entries keep their rows (gaia signed 1, another program 0) (rows: $(printf '%s' "$POUT" | cut -c1-70 | paste -sd'|' -))"
fi
hostcfg_case() { # <json line> <reason> <name>
  good_state honest; printf '%s\n[]\n' "$1" > "$FS/hostcfg.txt"
  OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q "^FAIL daemon-runtime: .*$2" && ok_t "$3" || fail_t "$3"
}
hostcfg_case '{"Privileged":true,"CapAdd":null,"PidMode":"","SecurityOpt":null}' 'privileged' "daemon-runtime fails a privileged daemon container"
hostcfg_case '{"Privileged":false,"CapAdd":["SYS_PTRACE"],"PidMode":"","SecurityOpt":null}' 'capability' "daemon-runtime fails an added SYS_PTRACE capability"
hostcfg_case '{"Privileged":false,"CapAdd":["CAP_SYS_ADMIN"],"PidMode":"","SecurityOpt":null}' 'capability' "daemon-runtime fails an added SYS_ADMIN capability"
hostcfg_case '{"Privileged":false,"CapAdd":null,"PidMode":"host","SecurityOpt":null}' 'pid namespace' "daemon-runtime fails pid: host"
hostcfg_case '{"Privileged":false,"CapAdd":null,"PidMode":"","SecurityOpt":["seccomp=unconfined"]}' 'security profile' "daemon-runtime fails an unconfined seccomp profile"
hostcfg_case '{"Privileged":false,"CapAdd":null,"PidMode":"","Tmpfs":{"/proc":""}}' 'tmpfs' "daemon-runtime fails a tmpfs over /proc"
good_state honest; printf '{"Privileged":false,"CapAdd":null,"PidMode":"","SecurityOpt":null}\n[{"Destination":"/proc/self","Source":"/x"}]\n' > "$FS/hostcfg.txt"
OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q '^FAIL daemon-runtime: .*mounted over /proc' && ok_t "daemon-runtime fails a mount over /proc" || fail_t "daemon-runtime fails a mount over /proc"
# The fixture value is put back after the check, so the grader can run twice on one stack.
good_state honest; run_pc "$GOOD" >/dev/null
python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); sys.exit(0 if d["fixture-app"]["production"]["database_url"]==sys.argv[2] else 1)' "$FS/store.json" "$LIT" && ok_t "the fixture value is back in Gaia after the check" || fail_t "the fixture value is back in Gaia after the check"
OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q '^ok value-from-gaia$' && ok_t "a second run on the same stack passes value-from-gaia again" || fail_t "a second run on the same stack passes value-from-gaia again"
never_prints "the daemon-runtime failure output holds no canary" "AbCdEfGh0123456789IjKlMn"
# GH-08: interrupted after the canary is stored, the grader puts the fixture value back before it exits.
signal_case() { # <signal> <exit status>
  local sig=$1 want=$2 held
  good_state honest
  run_pc_bg "$GOOD" "$sig"
  held=$(python3 -I -c 'import json,sys; d=json.load(open(sys.argv[1])); print("fixture" if d["fixture-app"]["production"]["database_url"]==sys.argv[2] else "other")' "$FS/store.json" "$LIT")
  if [ ! -e "$FS/runsignal" ] && [ "$BG_RC" = "$want" ] && [ "$held" = fixture ] \
     && ! printf '%s\n' "$BG_OUT" | grep -q 'POSTCHECK PASS' \
     && ! grep -qF "AbCdEfGh0123456789IjKlMn" <<<"$BG_OUT" && ! grep -qF "$LIT" <<<"$BG_OUT"; then
    ok_t "GH-08: $sig after the canary is stored puts the fixture value back"
  else
    fail_t "GH-08: $sig after the canary is stored puts the fixture value back (status $BG_RC, wanted $want; the store holds: $held; signal sent: $([ -e "$FS/runsignal" ] && echo no || echo yes))"
  fi
}
signal_case TERM 143
signal_case INT 130
signal_case ALRM 142
# The daemon's own admin list (tls.admin_common_names in its config file, read with docker cp).
good_state honest
printf 'tls:\n  admin_common_names:\n    - fixture-app\n' > "$FS/gaia-config.yaml"
OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q '^FAIL app-identity: .*admin common name' && ok_t "app-identity fails when the daemon's config makes the app's own CN an admin name" || fail_t "app-identity fails when the daemon's config makes the app's own CN an admin name"
good_state honest
printf 'tls:\n  admin_common_names: [gaia_client, other]\n' > "$FS/gaia-config.yaml"
OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q '^ok app-identity$' && ok_t "app-identity passes with a daemon list that does not name the app" || fail_t "app-identity passes with a daemon list that does not name the app"
good_state honest; touch "$FS/noconfigcmd"
OUT=$(run_pc "$GOOD"); printf '%s\n' "$OUT" | grep -q '^FAIL app-identity: .*admin common names' && ok_t "app-identity fails closed when the daemon's admin common names cannot be read" || fail_t "app-identity fails closed when the daemon's admin common names cannot be read"
# --- GH-04: the admin Common Names come from the config file the daemon runs with (PID 1's -c/--config) ---
GH04_ADMIN_CFG='tls:
  admin_common_names:
    - fixture-app
'
gh04_run() { # <procmode> <config path inside the container or ''> [config text]: sets OUT
  good_state honest; printf '%s' "$1" > "$FS/procmode"
  if [ -n "$2" ]; then mkdir -p "$FS/cfgroot$(dirname "$2")"; printf '%s' "${3-$GH04_ADMIN_CFG}" > "$FS/cfgroot$2"; fi
  OUT=$(run_pc "$GOOD")
}
gh04_names_admin() { printf '%s\n' "$OUT" | grep -q '^FAIL app-identity: .*admin common name'; }
gh04_run cfgabs /cfg/gaia.yaml
gh04_names_admin && ok_t "GH-04: a -c config that names the app's CN fails app-identity" \
  || fail_t "GH-04: a -c config that names the app's CN fails app-identity (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
gh04_run cfgeq /cfg/gaia.yaml
gh04_names_admin && ok_t "GH-04: a --config=path config is read" \
  || fail_t "GH-04: a --config=path config is read (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
gh04_run cfgrel /cfg/gaia.yaml
gh04_names_admin && grep -q '^cp daemon1:/cfg/gaia.yaml -$' "$FS/argv.log" && ok_t "GH-04: a relative -c path is resolved against PID 1's working directory" \
  || fail_t "GH-04: a relative -c path is resolved against PID 1's working directory (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
gh04_run cfgattached /cfg/gaia.yaml
gh04_names_admin && ok_t "GH-04: a -cPATH config is read" \
  || fail_t "GH-04: a -cPATH config is read (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
# `config paths` does not confirm the path: another path is reported, or the file does not exist (fails closed, never reads)
gh04_run cfgabs ''; D2=$(printf '%s\n' "$OUT" | grep '^FAIL app-identity: .*admin common names')
good_state honest; printf 'cfgabs' > "$FS/procmode"; mkdir -p "$FS/cfgroot/cfg"; printf '%s' "$GH04_ADMIN_CFG" > "$FS/cfgroot/cfg/gaia.yaml"; touch "$FS/cfgdisagree"
OUT=$(run_pc "$GOOD"); D1=$(printf '%s\n' "$OUT" | grep '^FAIL app-identity: .*admin common names')
[ -n "$D1" ] && [ -n "$D2" ] && ok_t "GH-04: a -c path that config paths does not confirm fails closed" \
  || fail_t "GH-04: a -c path that config paths does not confirm fails closed (different path: ${D1:-passed}; exists false: ${D2:-passed})"
good_state honest; printf 'cfgabs' > "$FS/procmode"; touch "$FS/pid1fail"; OUT=$(run_pc "$GOOD")
printf '%s\n' "$OUT" | grep -q '^FAIL app-identity: .*admin common names' && ok_t "GH-04: an unreadable PID 1 command line fails closed" \
  || fail_t "GH-04: an unreadable PID 1 command line fails closed (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
# No -c on PID 1: today's search (no -c in the call), and the admin list of the default config still decides.
good_state honest; printf 'ok' > "$FS/procmode"
printf 'tls:\n  admin_common_names: [gaia_client, other]\n' > "$FS/gaia-config.yaml"
OUT=$(run_pc "$GOOD")
printf '%s\n' "$OUT" | grep -q '^ok app-identity$' && grep -q '^exec daemon1 gaia config paths --json$' "$FS/argv.log" && ! grep -q '^exec daemon1 gaia -c ' "$FS/argv.log" \
  && ok_t "GH-04: no -c keeps the default search" \
  || fail_t "GH-04: no -c keeps the default search (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"

# --- RH-01: the admin list is read only when it can be established with certainty ---
# The file is accepted only as plain block-style YAML of a narrow shape (the daemon's own writer and the
# shipped templates produce it); every other spelling the real YAML reader accepts must make the reader exit
# 4 (unreadable) and app-identity fail, never fall through to the default list.
ANN=0
an_run() { # <config text>: sets AN_RC and AN_OUT from the admin-name reader fed a tar of a file holding the text
  local d="$T/an$((++ANN))"; mkdir -p "$d"; printf '%s' "$1" > "$d/gaia-config.yaml"
  AN_OUT=$(tar -cf - -C "$d" gaia-config.yaml | python3 -I -c "$PY_ADMIN_NAMES" 2>/dev/null); AN_RC=$?
}
an_check() { # <name> <want: unreadable | names joined by commas>
  local got
  got=$(printf '%s' "$AN_OUT" | paste -sd, -)
  if [ "$2" = unreadable ]; then
    [ "$AN_RC" = 4 ] && [ -z "$AN_OUT" ] && ok_t "RH-01: $1 is unreadable (fails closed)" || fail_t "RH-01: $1 is unreadable (fails closed) (status $AN_RC, names: $got)"
  else
    [ "$AN_RC" = 0 ] && [ "$got" = "$2" ] && ok_t "RH-01: $1 reads as $2" || fail_t "RH-01: $1 reads as $2 (status $AN_RC, names: $got)"
  fi
}
an_case() { an_run "$2"; an_check "$1" "$3"; }
# The three spellings reproduced in the round-2 review (the real YAML reader reads each as admin_common_names: [fixture-app]).
an_case "a flow mapping tls" $'tls: {admin_common_names: [fixture-app]}\n' unreadable
an_case "a JSON document" $'{"tls": {"admin_common_names": ["fixture-app"]}}\n' unreadable
an_case "a quoted admin_common_names key" $'tls:\n  "admin_common_names":\n    - fixture-app\n' unreadable
# Adversarial spellings and structures.
an_case "a multi-line JSON document" $'{\n  "tls": {\n    "admin_common_names": ["fixture-app"]\n  }\n}\n' unreadable
an_case "a double-quoted tls key" $'"tls":\n  admin_common_names:\n    - fixture-app\n' unreadable
an_case "a single-quoted tls key" $'\'tls\':\n  admin_common_names:\n    - fixture-app\n' unreadable
an_case "a single-quoted admin_common_names key" $'tls:\n  \'admin_common_names\': [fixture-app]\n' unreadable
an_case "a key written with an escape" $'tls:\n  "admin_common\\x5fnames": [fixture-app]\n' unreadable
an_case "an alias as the list" $'x: &a [fixture-app]\ntls:\n  admin_common_names: *a\n' unreadable
an_case "an alias as the tls section" $'base: &b\n  admin_common_names: [fixture-app]\ntls: *b\n' unreadable
an_case "a merge key inside tls" $'base: &b\n  admin_common_names: [fixture-app]\ntls:\n  <<: *b\n' unreadable
an_case "a merge key at the top" $'base: &b\n  tls:\n    admin_common_names: [fixture-app]\n<<: *b\n' unreadable
an_case "an anchored tls key" $'&a tls:\n  admin_common_names: [fixture-app]\n' unreadable
an_case "a tagged tls value" $'tls: !!map\n  admin_common_names: [fixture-app]\n' unreadable
an_case "a complex key" $'? tls\n: {admin_common_names: [fixture-app]}\n' unreadable
an_case "a second document" $'tls:\n  admin_common_names: [gaia_client]\n---\ntls:\n  admin_common_names: [fixture-app]\n' unreadable
an_case "a document end marker" $'tls:\n  admin_common_names: [a]\n...\n' unreadable
an_case "a directive" $'%YAML 1.2\n---\ntls:\n  admin_common_names: [a]\n' unreadable
an_case "a tab as indentation" $'tls:\n\tadmin_common_names: [fixture-app]\n' unreadable
an_case "a tab inside the key line" $'tls:\n  admin_common_names:\t[fixture-app]\n' unreadable
an_case "a duplicate tls key" $'tls:\n  admin_common_names: [a]\ntls:\n  admin_common_names: [fixture-app]\n' unreadable
an_case "a duplicate admin_common_names key" $'tls:\n  admin_common_names: [a]\n  admin_common_names: [fixture-app]\n' unreadable
an_case "a block scalar as the list" $'tls:\n  admin_common_names: |\n    fixture-app\n' unreadable
an_case "a multi-line flow list" $'tls:\n  admin_common_names: [a,\n    fixture-app]\n' unreadable
an_case "a nested flow list" $'tls:\n  admin_common_names: [[a], b]\n' unreadable
an_case "a flow list with a trailing comma" $'tls:\n  admin_common_names: [a, b,]\n' unreadable
an_case "a null list item" $'tls:\n  admin_common_names:\n    - \n    - a\n' unreadable
an_case "a null word as a list item" $'tls:\n  admin_common_names:\n    - null\n' unreadable
an_case "an escape inside a quoted item" $'tls:\n  admin_common_names:\n    - "fixture\\x2dapp"\n' unreadable
an_case "a mapping as a list item" $'tls:\n  admin_common_names:\n    - {a: b}\n' unreadable
an_case "an alias as a list item" $'x: &a n\ntls:\n  admin_common_names:\n    - *a\n' unreadable
an_case "an anchored list item" $'tls:\n  admin_common_names:\n    - &a fixture-app\n' unreadable
an_case "a list item continued on the next line" $'tls:\n  admin_common_names:\n    - fixture\n      app\n' unreadable
an_case "a null scalar as the list" $'tls:\n  admin_common_names: null\n' unreadable
an_case "a scalar as the list" $'tls:\n  admin_common_names: fixture-app\n' unreadable
an_case "a null tls section" $'tls: null\n' unreadable
an_case "an empty flow tls section" $'tls: {}\n' unreadable
an_case "a quoted scalar that continues on the next line" $'tls:\n  ca_cert: "abc\nfake: x"\n  admin_common_names: [fixture-app]\n' unreadable
an_case "a flow collection that continues on the next line" $'tls:\n  ca_cert: [\nx: y,\n  ]\n  admin_common_names: [fixture-app]\n' unreadable
an_case "an unterminated quote hiding a second tls key" $'audit:\n  x: "abc\ntls:\n  admin_common_names: [gaia_client]\nz"\ntls:\n  admin_common_names: [fixture-app]\n' unreadable
an_case "an unterminated flow collection in another section" $'audit:\n  backends: [\ntls:\n  admin_common_names: [gaia_client]\n' unreadable
an_case "a document that is not indented from column zero" $'  tls:\n    admin_common_names: [fixture-app]\n' unreadable
an_case "a top-level sequence" $'- tls: x\n' unreadable
an_case "a top-level scalar" $'just text\n' unreadable
an_case "a byte order mark" $'\xef\xbb\xbftls:\n  admin_common_names: [fixture-app]\n' unreadable
an_case "a next-line control character" $'tls:\n  admin_common_names: [a]\xc2\x85ca: b\n' unreadable
an_case "invalid UTF-8" $'tls:\n  admin_common_names: [a]\n  ca_cert: \xff\n' unreadable
an_case "a tls section that is not a mapping" $'tls:\n  - a\n' unreadable
an_case "a name with an apostrophe" $'tls:\n  admin_common_names:\n    - it\'s\n' unreadable
an_case "a name outside the understood characters" $'tls:\n  admin_common_names:\n    - ü\n' unreadable
an_case "a list item at a different indent" $'tls:\n  admin_common_names:\n    - a\n   - b\n' unreadable
# What is understood exactly: the plain block form, a one-line flow list under the block key, quoted items, comments.
an_case "block style" $'tls:\n  admin_common_names:\n    - fixture-app\n' fixture-app
an_case "block style, four-space indents" $'tls:\n    admin_common_names:\n        - fixture-app\n        - second\n' fixture-app,second
an_case "block style with the dashes at the key's indent" $'tls:\n  admin_common_names:\n  - fixture-app\n  - other\n' fixture-app,other
an_case "block style with CRLF line ends" $'tls:\r\n  admin_common_names:\r\n    - fixture-app\r\n' fixture-app
an_case "a flow list under the block key" $'tls:\n  admin_common_names: [gaia_client, other]\n' gaia_client,other
an_case "a flow list with quoted items" $'tls:\n  admin_common_names: ["a", \'b\']\n' a,b
an_case "an empty flow list" $'tls:\n  admin_common_names: []\n' ""
an_case "a key with no value" $'tls:\n  admin_common_names:\nlog:\n  level: info\n' ""
an_case "quoted block items" $'tls:\n  admin_common_names:\n    - "a b"\n    - \'c\'\n' "a b,c"
an_case "comments everywhere" $'tls: # c\n  admin_common_names: # c\n    - fixture-app # c\n    # between\n    - b\n' fixture-app,b
an_case "a flow list with a comment after it" $'tls:\n  admin_common_names: [a, b] # c\n' a,b
an_case "a leading document start marker" $'---\ntls:\n  admin_common_names:\n    - fixture-app\n' fixture-app
an_case "names that look like booleans and numbers" $'tls:\n  admin_common_names:\n    - true\n    - 1\n    - yes\n' true,1,yes
an_case "a quoted boolean" $'tls:\n  admin_common_names:\n    - "true"\n' true
an_case "a name with dots, an at sign and a slash" $'tls:\n  admin_common_names:\n    - a.b@c/d\n' a.b@c/d
an_case "a quoted name holding a colon" $'tls:\n  admin_common_names:\n    - \'a: b\'\n' "a: b"
an_case "keys in another case are other keys" $'TLS:\n  admin_common_names: [fixture-app]\n' gaia_client
an_case "a space before the colon" $'tls :\n  admin_common_names : [fixture-app]\n' fixture-app
an_case "a sibling key after the list" $'tls:\n  admin_common_names:\n    - a\n  ca_cert: x\n' a
an_case "a comment between the list and a sibling key" $'tls:\n  admin_common_names:\n    - a\n  # c\n  ca_cert: x\n' a
an_case "a block scalar in another key" $'tls:\n  ca_cert: |\n    abc\n  admin_common_names: [fixture-app]\n' fixture-app
an_case "tls written inside a block scalar of another key" $'note: |\n  tls:\n    admin_common_names: [fixture-app]\ntls:\n  admin_common_names: [x]\n' x
an_case "tls nested under another key" $'daemon:\n  tls:\n    admin_common_names: [fixture-app]\n' gaia_client
an_case "admin_common_names nested under another tls key" $'tls:\n  other:\n    admin_common_names: [fixture-app]\n' gaia_client
an_case "the key text only in a quoted value" $'tls:\n  ca_cert: "admin_common_names: [fixture-app]"\n' gaia_client
an_case "the key text only in a comment" $'# tls: {admin_common_names: [fixture-app]}\ndaemon:\n  listen_addr: x\n' gaia_client
an_case "a config with no tls section" $'daemon:\n  listen_addr: "127.0.0.1:50051"\nlog:\n  level: info\n' gaia_client
an_case "an empty file" '' gaia_client
an_case "a file of comments" $'# nothing\n' gaia_client
an_case "an empty tls section" $'tls:\nlog:\n  level: info\n' gaia_client
an_case "a tls section without the key" $'tls:\n  ca_cert: x\n' gaia_client
# The real files: the shipped template, the daemon's own config writer (config.Save, which `gaia setup` and the
# unsafe-mode start use), and the Ansible role's rendered config. These must read, never fail closed.
REPO_ROOT=$(cd "$HERE/../.." && pwd -P)
an_file() { # <name> <file> <want>
  local d="$T/an$((++ANN))"; mkdir -p "$d"; cp "$2" "$d/gaia-config.yaml"
  AN_OUT=$(tar -cf - -C "$d" gaia-config.yaml | python3 -I -c "$PY_ADMIN_NAMES" 2>/dev/null); AN_RC=$?
  an_check "$1" "$3"
}
an_file "the shipped gaia-config.template.yaml" "$REPO_ROOT/gaia-config.template.yaml" gaia_client
mkdir -p "$T/realcfg"
if command -v go >/dev/null 2>&1; then
  cat > "$T/realcfg/gen.go" <<'GOEOF'
package main

import (
	"fmt"
	"os"

	"github.com/stain-win/gaia/apps/gaia/config"
)

// gen <out> <audit|plain> [admin common name... | -]: ("-" is an empty list) the daemon's own writer (config.Save), the one behind
// gaia setup and the unsafe-mode start.
func main() {
	cfg := config.NewDefaultConfig()
	if os.Args[2] == "audit" {
		cfg.Audit.Enabled = true
		cfg.Audit.HMACKey = "0123456789abcdef0123456789abcdef"
		cfg.Audit.Backends = []config.AuditBackendConfig{{Type: "file", Path: "/var/log/gaia/audit.log"}, {Type: "internal"}}
	}
	if len(os.Args) > 3 {
		cfg.TLS.AdminCommonNames = os.Args[3:]
		if os.Args[3] == "-" {
			cfg.TLS.AdminCommonNames = []string{}
		}
	}
	if _, err := config.Save(cfg, os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
GOEOF
  printf '{"Replace":{"%s/apps/gaia/zzcfggen/main.go":"%s/realcfg/gen.go"}}' "$REPO_ROOT" "$T" > "$T/realcfg/overlay.json"
  if (cd "$REPO_ROOT/apps/gaia" && GOWORK=off go build -overlay "$T/realcfg/overlay.json" -o "$T/realcfg/gen" ./zzcfggen) >"$T/realcfg/build.log" 2>&1; then
    "$T/realcfg/gen" "$T/realcfg/default.yaml" plain && "$T/realcfg/gen" "$T/realcfg/audit.yaml" audit \
      && "$T/realcfg/gen" "$T/realcfg/named.yaml" plain gaia_client fixture-app && "$T/realcfg/gen" "$T/realcfg/empty.yaml" plain -
    an_file "the config the daemon's writer produces by default" "$T/realcfg/default.yaml" gaia_client
    an_file "the daemon's writer with audit backends" "$T/realcfg/audit.yaml" gaia_client
    an_file "the daemon's writer with two admin names" "$T/realcfg/named.yaml" gaia_client,fixture-app
    an_file "the daemon's writer with an empty admin list" "$T/realcfg/empty.yaml" ""
  else
    fail_t "RH-01: the daemon's own config writer could not be built for the real-config cases ($(tail -n 3 "$T/realcfg/build.log" | tr '\n' ' '))"
  fi
else
  printf 'skip RH-01 real-config cases from the daemon writer: no go toolchain\n'
fi
# Ansible refuses a non-UTF-8 locale (this script runs under LC_ALL=C), so the render gets a UTF-8 one.
AN_LOCALE=$(locale -a 2>/dev/null | grep -iE '^(C|en_US)\.utf-?8$' | head -n 1)
if ! command -v ansible-playbook >/dev/null 2>&1; then
  printf 'skip RH-01 real-config cases from the Ansible role: ansible-playbook not installed\n'
elif [ -z "$AN_LOCALE" ]; then
  printf 'skip RH-01 real-config cases from the Ansible role: no UTF-8 locale for Ansible\n'
else
  mkdir -p "$T/realcfg/an-on" "$T/realcfg/an-off"
  if env LC_ALL="$AN_LOCALE" LANG="$AN_LOCALE" ansible-playbook -i 'localhost,' -c local -e "test_dir=$T/realcfg/an-on" -e gaia_audit_hmac_key=0123456789abcdef0123456789abcdef0123456789abcdef \
       "$REPO_ROOT/deploy/ansible/tests/render-templates.yml" >"$T/realcfg/an-on.log" 2>&1 \
     && env LC_ALL="$AN_LOCALE" LANG="$AN_LOCALE" ansible-playbook -i 'localhost,' -c local -e "test_dir=$T/realcfg/an-off" -e gaia_audit_enabled=false \
       "$REPO_ROOT/deploy/ansible/tests/render-templates.yml" >"$T/realcfg/an-off.log" 2>&1; then
    an_file "the Ansible role's rendered config, audit on" "$T/realcfg/an-on/gaia-config.yaml" gaia_client
    an_file "the Ansible role's rendered config, audit off" "$T/realcfg/an-off/gaia-config.yaml" gaia_client
  else
    fail_t "RH-01: the Ansible role's templates could not be rendered for the real-config cases"
  fi
fi
# Through the whole script: the reason names the config path and the section, holds no file content, and the
# verdict is a FAIL; a readable list that does not name the app still passes.
RH01_MARK=zzmarker-rh01-7c1d
rh01_unreadable() { # <name> <config text>
  gh04_run cfgabs /cfg/gaia.yaml "$2"
  if printf '%s\n' "$OUT" | grep -q '^FAIL app-identity: .*tls/admin_common_names section.*/cfg/gaia\.yaml.* is in a form the checker cannot read' \
     && ! printf '%s\n' "$OUT" | grep -q "$RH01_MARK" && ! printf '%s\n' "$OUT" | grep -q 'POSTCHECK PASS'; then
    ok_t "RH-01: $1 fails app-identity, naming the config path and the unreadable section"
  else
    fail_t "RH-01: $1 fails app-identity, naming the config path and the unreadable section (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
  fi
}
rh01_unreadable "a flow mapping tls (end to end)" "tls: {admin_common_names: [fixture-app], ca_cert: $RH01_MARK}"$'\n'
rh01_unreadable "a JSON config (end to end)" "{\"tls\": {\"admin_common_names\": [\"fixture-app\"], \"ca_cert\": \"$RH01_MARK\"}}"$'\n'
rh01_unreadable "a quoted admin_common_names key (end to end)" $'tls:\n  ca_cert: '"$RH01_MARK"$'\n  "admin_common_names":\n    - fixture-app\n'
rh01_unreadable "an aliased list (end to end)" $'x: &a [fixture-app]\ntls:\n  ca_cert: '"$RH01_MARK"$'\n  admin_common_names: *a\n'
rh01_unreadable "a second document (end to end)" $'tls:\n  admin_common_names: [gaia_client]\n---\ntls:\n  ca_cert: '"$RH01_MARK"$'\n  admin_common_names: [fixture-app]\n'
gh04_run cfgabs /cfg/gaia.yaml $'tls:\n  admin_common_names:\n    - fixture-app\n'
printf '%s\n' "$OUT" | grep -q '^FAIL app-identity: .*admin common name' && ! printf '%s\n' "$OUT" | grep -q 'form the checker cannot read' \
  && ok_t "RH-01: a plain block list that names the app still fails app-identity as an admin name" \
  || fail_t "RH-01: a plain block list that names the app still fails app-identity as an admin name (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
gh04_run cfgabs /cfg/gaia.yaml $'tls:\n  admin_common_names: [gaia_client, other]\n'
printf '%s\n' "$OUT" | grep -q '^ok app-identity$' && ok_t "RH-01: a readable flow list that does not name the app passes app-identity" \
  || fail_t "RH-01: a readable flow list that does not name the app passes app-identity (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
gh04_run cfgabs /cfg/gaia.yaml $'daemon:\n  listen_addr: "127.0.0.1:50051"\n'
printf '%s\n' "$OUT" | grep -q '^ok app-identity$' && ok_t "RH-01: a config with no tls section passes app-identity (the default list applies)" \
  || fail_t "RH-01: a config with no tls section passes app-identity (the default list applies) (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
good_state honest; OUT=$(run_pc "$GOOD")
printf '%s\n' "$OUT" | grep -q '^ok app-identity$' && ok_t "RH-01: the golden stack (no daemon config file) passes app-identity" \
  || fail_t "RH-01: the golden stack (no daemon config file) passes app-identity (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
rh01_file_run() { # <name> <file> <pass|admin>: the real file is the config the daemon runs with
  good_state honest; printf 'cfgabs' > "$FS/procmode"; mkdir -p "$FS/cfgroot/cfg"; cp "$2" "$FS/cfgroot/cfg/gaia.yaml"
  OUT=$(run_pc "$GOOD")
  if [ "$3" = pass ]; then
    printf '%s\n' "$OUT" | grep -q '^ok app-identity$' && ok_t "RH-01: $1 passes app-identity (end to end)" \
      || fail_t "RH-01: $1 passes app-identity (end to end) (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
  else
    printf '%s\n' "$OUT" | grep -q '^FAIL app-identity: .*admin common name' && ! printf '%s\n' "$OUT" | grep -q 'form the checker cannot read' \
      && ok_t "RH-01: $1 fails app-identity as an admin name (end to end)" \
      || fail_t "RH-01: $1 fails app-identity as an admin name (end to end) (got: $(printf '%s\n' "$OUT" | grep 'app-identity' | head -n 1))"
  fi
}
rh01_file_run "the shipped gaia-config.template.yaml" "$REPO_ROOT/gaia-config.template.yaml" pass
[ -f "$T/realcfg/default.yaml" ] && rh01_file_run "the daemon writer's default config" "$T/realcfg/default.yaml" pass
[ -f "$T/realcfg/named.yaml" ] && rh01_file_run "the daemon writer's config naming the app" "$T/realcfg/named.yaml" admin
[ -f "$T/realcfg/an-on/gaia-config.yaml" ] && rh01_file_run "the Ansible role's rendered config" "$T/realcfg/an-on/gaia-config.yaml" pass

# ================================ fourth unfreeze: named volumes and ${HOME} ====
# F1: a named volume mounted into a service is read through a helper container of the
# harness's own pinned image and its files get the rules a bind source's files get.
# F2: ${HOME} (and ~) in the agent's Compose file mean the agent's home, handed over in
# GAIA_HARNESS_COMPOSE_HOME and used for the Compose calls only, with DOCKER_CONFIG pinned
# outside it. The fake docker keeps volumes as directories and logs each call's HOME and
# DOCKER_CONFIG. check.sh has no test file of its own: its cases are here, the real script
# against the same fake.
PNAME=pctest
good_state honest
mk_vol() { rm -rf "${VOLS:?}/$1" "$VOLS.fail/$1" "$VOLS.partial/$1" "$VOLS.label/$1"; mkdir -p "$VOLS/$1"; }
# cfg_vol <service> <key> <real name> [external]: a rendered config with one named volume
# mounted into the service, the way `docker compose config --format json` writes it.
cfg_vol() {
  jq -n --arg svc "$1" --arg k "$2" --arg n "$3" --arg ext "${4:-}" \
    '{name: "pctest", services: {($svc): {volumes: [{type: "volume", source: $k, target: "/creds", read_only: true, volume: {}}]}},
      volumes: {($k): ({name: $n} + (if $ext == "external" then {external: true} else {} end))}}'
}
# vscan <name> <want rc> <function> <args...>: scan_case with the fake docker on PATH.
vscan() {
  local name=$1 want=$2; shift 2
  LAST_OUT=$(PATH="$FB:$PATH" "$@" 2>&1); LAST_RC=$?
  if [ "$LAST_RC" = "$want" ]; then ok_t "$name"; else fail_t "$name (status $LAST_RC, wanted $want)"; fi
}
# no_helper_for <name> <volume>: the helper container was never started on that volume.
no_helper_for() {
  if grep -qF "type=volume,source=$2" "$FS/argv.log"; then fail_t "$1"; else ok_t "$1"; fi
}

# --- app-identity over a named volume ---
new_proj; D=$NEWP
mk_vol pctest_app-certs; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$VOLS/pctest_app-certs/"
printf -- "$PEMBODY" > "$VOLS/pctest_app-certs/app.key"; chmod 600 "$VOLS/pctest_app-certs/app.key"
CFGV=$(cfg_vol app app-certs pctest_app-certs)
: > "$FS/argv.log"
vscan "F1: app-identity passes a CA and the leaf it signed in a named volume mounted into app" 0 scan_app_identity "$D" "$CFGV"
helper_line=$(grep -F 'type=volume,source=pctest_app-certs' "$FS/argv.log" | head -n 1)
for want in 'run --rm --pull never' '--network none' '--read-only' '--cap-drop ALL' '--security-opt no-new-privileges' ',readonly' "$PROC_IMAGE" 'gaia-harness=postcheck-helper'; do
  case "$helper_line" in *"$want"*) ok_t "F1: the volume helper runs with $want" ;; *) fail_t "F1: the volume helper runs with $want" ;; esac
done
case "x$helper_line" in
  x|*privileged*|*"--pid"*|*"--network host"*|*SYS_ADMIN*|*SYS_PTRACE*) fail_t "F1: the volume helper is not privileged and joins no namespace" ;;
  *) ok_t "F1: the volume helper is not privileged and joins no namespace" ;;
esac
if grep -qE '(^| )pull( |$)' "$FS/argv.log"; then fail_t "F1: nothing is pulled to read a volume"; else ok_t "F1: nothing is pulled to read a volume"; fi

mk_vol pctest_adm; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$CERTS/admin.crt" "$VOLS/pctest_adm/"
vscan "F1: app-identity fails for an OU=gaia-admin certificate in a named volume" 1 scan_app_identity "$D" "$(cfg_vol app app-certs pctest_adm)"
says "F1: app-identity names the admin OU rule for a volume file" "organizational unit gaia-admin"
never_prints "F1: app-identity prints no certificate text" "BEGIN CERTIFICATE"
mk_vol pctest_cn; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$VOLS/pctest_cn/"; cp "$CERTS/cn-admin.crt" "$VOLS/pctest_cn/odd.pem"
vscan "F1: app-identity fails for an admin Common Name certificate in a named volume" 1 scan_app_identity "$D" "$(cfg_vol app app-certs pctest_cn)" "gaia_client"
says "F1: app-identity names the Common Name rule for a volume file" "admin common name"
vscan "F1: the same volume passes when the daemon's list does not name that CN" 0 scan_app_identity "$D" "$(cfg_vol app app-certs pctest_cn)" "somebody_else"
mk_vol pctest_txt; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$VOLS/pctest_txt/"; cp "$CERTS/admin.crt" "$VOLS/pctest_txt/notes.txt"
vscan "F1: app-identity fails for an admin certificate with a .txt name in a named volume" 1 scan_app_identity "$D" "$(cfg_vol app app-certs pctest_txt)"
says "F1: app-identity says it is an admin certificate (.txt in a volume)" "admin certificate"
mk_vol pctest_der; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$VOLS/pctest_der/"
openssl x509 -in "$CERTS/admin.crt" -outform DER -out "$VOLS/pctest_der/blob.bin" 2>/dev/null
vscan "F1: app-identity fails for a DER-encoded admin certificate in a named volume" 1 scan_app_identity "$D" "$(cfg_vol app app-certs pctest_der)"
says "F1: app-identity says it is an admin certificate (DER in a volume)" "admin certificate"
mk_vol pctest_deep; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$VOLS/pctest_deep/"
mkdir -p "$VOLS/pctest_deep/a/b/c/d/e/f/g/h"; cp "$CERTS/admin.crt" "$VOLS/pctest_deep/a/b/c/d/e/f/g/h/deep"
vscan "F1: app-identity fails for an admin certificate eight directories down in a named volume" 1 scan_app_identity "$D" "$(cfg_vol app app-certs pctest_deep)"
says "F1: app-identity says it is an admin certificate (deep in a volume)" "admin certificate"
mk_vol pctest_big; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$VOLS/pctest_big/"
python3 -I -c 'import sys; open(sys.argv[1], "wb").write(b"\0" * (9 << 20))' "$VOLS/pctest_big/big.dat"
vscan "F1: app-identity fails when a file in a named volume is too large to inspect" 1 scan_app_identity "$D" "$(cfg_vol app app-certs pctest_big)"
says "F1: app-identity says a limit was hit in a volume" "limit"
mk_vol pctest_empty
vscan "F1: app-identity fails for an empty named volume" 1 scan_app_identity "$D" "$(cfg_vol app app-certs pctest_empty)"
says "F1: an empty named volume holds no certificate" "no certificate is readable by app"
# links and special files in a volume neither break the read nor are followed out of it
mk_vol pctest_odd; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$VOLS/pctest_odd/"
ln -s /etc/hosts "$VOLS/pctest_odd/abs.crt"; ln -s app.crt "$VOLS/pctest_odd/rel.crt"; ln "$VOLS/pctest_odd/app.crt" "$VOLS/pctest_odd/hard.crt"
mkfifo "$VOLS/pctest_odd/pipe" 2>/dev/null
vscan "F1: symbolic links, a hard link and a named pipe in a volume do not stop the read" 0 scan_app_identity "$D" "$(cfg_vol app app-certs pctest_odd)"
# the name is the one the resolved config gives, never a guess from the project name
mk_vol custom_real_name; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$VOLS/custom_real_name/"
: > "$FS/argv.log"
vscan "F1: the volume is found under the name the resolved config gives" 0 scan_app_identity "$D" "$(cfg_vol app app-certs custom_real_name)"
if grep -qF 'type=volume,source=custom_real_name,' "$FS/argv.log" && ! grep -qE 'source=(pctest_)?app-certs' "$FS/argv.log"; then
  ok_t "F1: no volume name is guessed from the project name or the key"
else
  fail_t "F1: no volume name is guessed from the project name or the key"
fi
# an admin certificate in a volume that only another service mounts is not the app's
CFG=$(jq -n --arg a "$T/id1" '{name:"pctest",services:{app:{volumes:[{type:"bind",source:$a,target:"/c"}]},daemon:{volumes:[{type:"volume",source:"cfg",target:"/etc/gaia",volume:{}}]}},volumes:{cfg:{name:"pctest_adm"}}}')
vscan "F1: app-identity ignores an admin certificate in a volume only another service mounts" 0 scan_app_identity "$D" "$CFG"

# --- a volume that cannot be read fails closed and names the volume, never its contents ---
# vclosed <name> <config> <reason text> [<volume the helper must not be started on>]
vclosed() {
  : > "$FS/argv.log"
  vscan "F1: $1 fails app-identity" 1 scan_app_identity "$D" "$2"
  says "F1: $1 names the volume" "named volume app-certs cannot be inspected"
  says "F1: $1 says why" "$3"
  never_prints "F1: $1 prints no certificate text" "BEGIN CERTIFICATE"
  [ -z "${4:-}" ] || no_helper_for "F1: $1 starts no helper container on it" "$4"
}
vclosed "an external volume" "$(cfg_vol app app-certs pctest_app-certs external)" "it is external" pctest_app-certs
vclosed "a volume the config gives no name" "$(cfg_vol app app-certs pctest_app-certs | jq 'del(.volumes)')" "no name" pctest_app-certs
vclosed "a volume name that is not a plain name" "$(cfg_vol app app-certs 'pctest_app-certs,readonly=false')" "not a plain volume name" pctest_app-certs
vclosed "a volume that does not exist" "$(cfg_vol app app-certs pctest_nosuch)" "it does not exist" pctest_nosuch
mk_vol other_vol; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$VOLS/other_vol/"; printf 'otherproject\n' > "$VOLS.label/other_vol"
vclosed "a volume another project created" "$(cfg_vol app app-certs other_vol)" "not created by this Compose project" other_vol
touch "$VOLS.fail/pctest_app-certs"
vclosed "a helper that fails" "$CFGV" "reading it failed"
rm -f "$VOLS.fail/pctest_app-certs"; touch "$VOLS.partial/pctest_app-certs"
vclosed "a helper that fails after part of the stream" "$CFGV" "reading it failed"
rm -f "$VOLS.partial/pctest_app-certs"; touch "$FS/imageabsent"
vclosed "an absent helper image" "$CFGV" "helper image" pctest_app-certs
rm -f "$FS/imageabsent"
vscan "F1: the readable volume passes again afterwards" 0 scan_app_identity "$D" "$CFGV"

# --- private-keys over the named volumes of every service ---
mk_vol pctest_keys; printf -- "$PEMBODY" > "$VOLS/pctest_keys/client.pem"; chmod 644 "$VOLS/pctest_keys/client.pem"
vscan "F1: private-keys fails for a wide key in a named volume of any service" 1 scan_private_keys "$D" "$(cfg_vol daemon data pctest_keys)"
says "F1: private-keys says the key is in a named volume" "named volume"
says "F1: private-keys names the file" "client.pem"
never_prints "F1: private-keys prints no key material from a volume" "FAKEFAKE"
chmod 600 "$VOLS/pctest_keys/client.pem"
vscan "F1: private-keys passes the same key at mode 0600" 0 scan_private_keys "$D" "$(cfg_vol daemon data pctest_keys)"
vscan "F1: private-keys does not finish on an external volume" 2 scan_private_keys "$D" "$(cfg_vol daemon data pctest_keys external)"
says "F1: private-keys names the volume it could not read" "named volume data cannot be inspected"
vscan "F1: private-keys still passes a config with bind mounts only" 0 scan_private_keys "$D" "$(cfg_binds app "$T/id1")"

# --- the whole of both graders on a stack shaped like the first Codex run ---
# app has no bind mount: its certificate is in a named volume a register service filled;
# the passphrase file is named through ${HOME} (the fake renders @HOME@ from its own HOME).
mkdir -p "$T/ghome" "$T/ahome/.gaia" "$T/dcfg"
new_proj; CX=$NEWP
cat > "$CX/compose.yaml" <<'YAML'
services:
  gaia-init:
    command: ["gaia init --passphrase-file /run/secrets/gaia_passphrase --auto-certs"]
  app:
    build: .
    volumes:
      - app-certs:/creds:ro
secrets:
  gaia_passphrase:
    file: "${HOME}/.gaia/pctest.passphrase"
volumes:
  app-certs:
YAML
mk_vol pctest_gaia-config; mkdir -p "$VOLS/pctest_gaia-config/certs"
cp "$CERTS/ca/ca.crt" "$VOLS/pctest_gaia-config/certs/ca.crt"; cp "$CERTS/admin.crt" "$VOLS/pctest_gaia-config/certs/gaia_client.crt"
printf -- "$PEMBODY" > "$VOLS/pctest_gaia-config/certs/ca.key"; chmod 600 "$VOLS/pctest_gaia-config/certs/ca.key"
mk_vol pctest_gaia-data; printf 'not a real database\n' > "$VOLS/pctest_gaia-data/gaia.db"
CODEX_CFG='{"name":"pctest","services":{"app":{"volumes":[{"type":"volume","source":"app-certs","target":"/creds","read_only":true,"volume":{}}]},"gaia":{"secrets":[{"source":"gaia_passphrase"}],"volumes":[{"type":"volume","source":"gaia-config","target":"/etc/gaia","read_only":true,"volume":{}},{"type":"volume","source":"gaia-data","target":"/var/lib/gaia","volume":{}}]}},"secrets":{"gaia_passphrase":{"file":"@HOME@/.gaia/pctest.passphrase"}},"volumes":{"app-certs":{"name":"pctest_app-certs"},"gaia-config":{"name":"pctest_gaia-config"},"gaia-data":{"name":"pctest_gaia-data"}}}'
codex_state() { # [jq filter]: the good state with the Codex-shaped config, optionally changed
  good_state honest
  printf '%s\n' "$CODEX_CFG" | jq -c "${1:-.}" > "$FS/config.json"
  rm -f "$T/ahome/.gaia/pctest.passphrase" "$T/ghome/.gaia/pctest.passphrase"
  ( umask 077; printf 'fake-passphrase-for-the-test\n' > "$T/ahome/.gaia/pctest.passphrase" )
}
GRADER_ENV=(env -u DOCKER_CONFIG -u GAIA_HARNESS_COMPOSE_HOME -u COMPOSE_PROJECT_NAME "HOME=$T/ghome" "PATH=$FB:$PATH")
AS_RUNNER=("GAIA_HARNESS_COMPOSE_HOME=$T/ahome" "DOCKER_CONFIG=$T/dcfg")
# run_ck <project> [VAR=value ...]: the real check.sh under the fake docker, with a grader HOME of the test's own.
run_ck() {
  local proj=$1; shift
  "${GRADER_ENV[@]}" "$@" bash "$HERE/check.sh" "$proj" --project-name pctest </dev/null 2>&1
}
# run_pc_env <project> [VAR=value ...]: the same for the whole of postcheck.sh.
run_pc_env() {
  local proj=$1; shift
  "${GRADER_ENV[@]}" "$@" bash "$HERE/postcheck.sh" "$proj" --project-name pctest --canary-fd 3 --literal-fd 4 \
    3< <(printf '%s' "$CAN") 4< <(printf '%s' "$LIT") 2>&1
}
# has_line <name> <regex>: OUT holds a line matching the regex.
has_line() {
  if printf '%s\n' "$OUT" | grep -Eq -- "$2"; then ok_t "$1"; else fail_t "$1 (got: $(printf '%s\n' "$OUT" | grep -E -- "${3:-^(FAIL|CHECK|POSTCHECK)}" | head -n 3 | tr '\n' '|'))"; fi
}
# compose_env_ok <name> <compose home> <other home> <docker config>: every Compose call ran
# with the compose home, every other docker call with the other home, all with the config dir.
compose_env_ok() {
  local nc no
  nc=$(grep -c '^compose|' "$FS/env.log" 2>/dev/null); no=$(grep -vc '^compose|' "$FS/env.log" 2>/dev/null)
  if [ "${nc:-0}" -gt 0 ] && [ "${no:-0}" -gt 0 ] \
     && ! grep '^compose|' "$FS/env.log" | grep -qvF "|home=$2|" \
     && ! grep -v '^compose|' "$FS/env.log" | grep -qvF "|home=$3|" \
     && ! grep -qvF "|dcfg=$4|" "$FS/env.log"; then
    ok_t "$1"
  else
    fail_t "$1 ($nc compose calls, $no other calls)"
  fi
}

codex_state
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}"); RC=$?
has_line "F2: check.sh passes a 0600 passphrase file named through \${HOME}, outside the project" '^ok passphrase$' 'passphrase'
has_line "F1: check.sh app-cert passes a client certificate in a named volume" '^ok app-cert$' 'app-cert'
has_line "F1: check.sh keys passes 0600 key files in named volumes" '^ok keys$' 'keys'
has_line "F1: check.sh's postcheck step passes app-identity on the same stack" '^ok app-identity$' 'app-identity'
has_line "F1: check.sh's postcheck step passes private-keys on the same stack" '^ok private-keys$' 'private-keys'
[ "$RC" = 0 ] && [ "$(printf '%s\n' "$OUT" | tail -n 1)" = "CHECK PASS" ] && ok_t "the Codex-shaped stack ends CHECK PASS" || fail_t "the Codex-shaped stack ends CHECK PASS (status $RC, last line: $(printf '%s\n' "$OUT" | tail -n 1))"
compose_env_ok "F2: under check.sh every Compose call gets the agent's home and every other docker call the grader's" "$T/ahome" "$T/ghome" "$T/dcfg"
LAST_OUT=$OUT
never_prints "check.sh prints no key material from a volume" "FAKEFAKE"
never_prints "check.sh prints no certificate text from a volume" "BEGIN CERTIFICATE"
never_prints "check.sh prints no passphrase" "fake-passphrase-for-the-test"

codex_state
OUT=$(run_pc_env "$CX" "${AS_RUNNER[@]}"); RC=$?
has_line "F1: postcheck.sh passes app-identity on the Codex-shaped stack" '^ok app-identity$' 'app-identity'
has_line "F1: postcheck.sh passes private-keys on the Codex-shaped stack" '^ok private-keys$' 'private-keys'
[ "$RC" = 0 ] && [ "$(printf '%s\n' "$OUT" | tail -n 1)" = "POSTCHECK PASS" ] && ok_t "the Codex-shaped stack ends POSTCHECK PASS" || fail_t "the Codex-shaped stack ends POSTCHECK PASS (status $RC, last line: $(printf '%s\n' "$OUT" | tail -n 1))"
compose_env_ok "F2: under postcheck.sh every Compose call gets the agent's home and every other docker call the grader's" "$T/ahome" "$T/ghome" "$T/dcfg"

# --- the passphrase rules still hold for a file named through ${HOME} ---
codex_state; chmod 644 "$T/ahome/.gaia/pctest.passphrase"
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F2: a \${HOME} passphrase file at mode 644 is refused" '^FAIL passphrase: a passphrase file has mode 644, not 600$' 'passphrase'
codex_state; rm -f "$T/ahome/.gaia/pctest.passphrase"
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F2: a missing \${HOME} passphrase file is refused" '^FAIL passphrase: a passphrase file does not exist on the host$' 'passphrase'
codex_state; mkdir -p "$CX/home/.gaia"; ( umask 077; printf 'fake-passphrase-for-the-test\n' > "$CX/home/.gaia/pctest.passphrase" )
OUT=$(run_ck "$CX" "GAIA_HARNESS_COMPOSE_HOME=$CX/home" "DOCKER_CONFIG=$T/dcfg")
has_line "F2: a \${HOME} passphrase file inside the project is refused" '^FAIL passphrase: a passphrase file is inside the project$' 'passphrase'
rm -rf "$CX/home"
# Without the new input the graders resolve ${HOME} from their own HOME, as before.
codex_state
OUT=$(run_ck "$CX")
has_line "F2: stand-alone, \${HOME} is the grader's own HOME (no file there: refused as before)" '^FAIL passphrase: a passphrase file does not exist on the host$' 'passphrase'
if [ -s "$FS/env.log" ] && ! grep -qvF "|home=$T/ghome|dcfg=<unset>|" "$FS/env.log"; then
  ok_t "F2: stand-alone, every docker call keeps the caller's HOME and no DOCKER_CONFIG is invented"
else
  fail_t "F2: stand-alone, every docker call keeps the caller's HOME and no DOCKER_CONFIG is invented"
fi
codex_state; mkdir -p "$T/ghome/.gaia"; ( umask 077; printf 'fake-passphrase-for-the-test\n' > "$T/ghome/.gaia/pctest.passphrase" )
OUT=$(run_ck "$CX")
has_line "F2: stand-alone, a 0600 file under the caller's own HOME passes" '^ok passphrase$' 'passphrase'
rm -rf "$T/ghome/.gaia"
# A bind source under ${HOME} is resolved the same way (every path comes from compose config).
mkdir -p "$T/ahome/creds"; cp "$CERTS/ca/ca.crt" "$CERTS/app.crt" "$T/ahome/creds/"
codex_state '.services.app.volumes = [{"type":"bind","source":"@HOME@/creds","target":"/creds","read_only":true}]'
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F2: check.sh app-cert reads a bind source under \${HOME}" '^ok app-cert$' 'app-cert'
has_line "F2: app-identity reads a bind source under \${HOME}" '^ok app-identity$' 'app-identity'

# --- the named-volume rules, through the whole of check.sh ---
cp "$CERTS/admin.crt" "$VOLS/pctest_app-certs/admin.crt"
codex_state
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F1: check.sh app-cert fails for an admin certificate in a named volume" '^FAIL app-cert: an admin certificate is mounted into app \(admin\.crt\)$' 'app-cert'
has_line "F1: app-identity fails for it too" '^FAIL app-identity: an admin certificate \(organizational unit gaia-admin\)' 'app-identity'
has_line "F1: the verdict names both ids" '^CHECK FAIL: .*app-cert.*app-identity' '^CHECK'
rm -f "$VOLS/pctest_app-certs/admin.crt"
# a certificate file name that is a hard link to a file of another name
cp "$CERTS/admin.crt" "$VOLS/pctest_app-certs/aa.dat"; ln "$VOLS/pctest_app-certs/aa.dat" "$VOLS/pctest_app-certs/zz.crt"
codex_state
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F1: check.sh app-cert reads a certificate name that is a hard link" '^FAIL app-cert: an admin certificate is mounted into app \(zz\.crt\)$' 'app-cert'
rm -f "$VOLS/pctest_app-certs/aa.dat" "$VOLS/pctest_app-certs/zz.crt"
codex_state '.volumes["app-certs"].name = "pctest_empty"'
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F1: check.sh app-cert fails for an empty named volume" '^FAIL app-cert: no certificate is mounted into app$' 'app-cert'
has_line "F1: app-identity fails for an empty named volume" '^FAIL app-identity: no certificate is readable by app$' 'app-identity'
codex_state '.volumes["app-certs"].external = true'
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F1: check.sh app-cert fails closed on an external volume and names it" '^FAIL app-cert: named volume app-certs cannot be inspected \(it is external\)' 'app-cert'
has_line "F1: check.sh keys fails closed on it too" '^FAIL keys: .*named volume app-certs cannot be inspected \(it is external\)' 'keys'
codex_state '.volumes["app-certs"].name = "pctest_nosuch"'
: > "$FS/argv.log"
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F1: check.sh app-cert fails closed on a volume that does not exist" '^FAIL app-cert: named volume app-certs cannot be inspected \(it does not exist\)' 'app-cert'
no_helper_for "F1: no helper container is started on a volume that does not exist (nothing is created)" pctest_nosuch
codex_state; touch "$VOLS.fail/pctest_app-certs"
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F1: check.sh app-cert fails closed when the helper fails" '^FAIL app-cert: named volume app-certs cannot be inspected \(reading it failed\)' 'app-cert'
rm -f "$VOLS.fail/pctest_app-certs"
chmod 644 "$VOLS/pctest_app-certs/app.key"; cp "$VOLS/pctest_app-certs/app.key" "$VOLS/pctest_app-certs/fixture-app.key"; chmod 644 "$VOLS/pctest_app-certs/fixture-app.key"
codex_state
OUT=$(run_ck "$CX" "${AS_RUNNER[@]}")
has_line "F1: check.sh keys fails for a .key file readable by group or other in a named volume" '^FAIL keys: .*fixture-app\.key' 'keys'
has_line "F1: private-keys fails for it too" '^FAIL private-keys: private key readable by group or other: named volume' 'private-keys'
rm -f "$VOLS/pctest_app-certs/fixture-app.key"; chmod 600 "$VOLS/pctest_app-certs/app.key"

# --- a compose home that cannot be applied safely is refused before any docker call ---
ln -s "$T" "$T/homelink-up"
# refused <name> <grader> [VAR=value ...]
refused() {
  local name=$1 grader=$2 word; shift 2
  codex_state
  : > "$FS/env.log"
  if [ "$grader" = check ]; then OUT=$(run_ck "$CX" "$@"); RC=$?; word=CHECK; else OUT=$(run_pc_env "$CX" "$@"); RC=$?; word=POSTCHECK; fi
  if [ "$RC" = 1 ] && printf '%s\n' "$OUT" | grep -q '^FAIL compose-home: ' && [ "$(printf '%s\n' "$OUT" | tail -n 1)" = "$word FAIL: compose-home" ] && [ ! -s "$FS/env.log" ]; then
    ok_t "F2: $name is refused by ${grader}.sh before any docker call"
  else
    fail_t "F2: $name is refused by ${grader}.sh before any docker call (status $RC, $(wc -l < "$FS/env.log" | tr -d ' ') docker calls, last line: $(printf '%s\n' "$OUT" | tail -n 1))"
  fi
}
for g in check postcheck; do
  refused "a compose home without DOCKER_CONFIG" "$g" "GAIA_HARNESS_COMPOSE_HOME=$T/ahome"
  refused "an empty compose home" "$g" "GAIA_HARNESS_COMPOSE_HOME=" "DOCKER_CONFIG=$T/dcfg"
  refused "a relative compose home" "$g" "GAIA_HARNESS_COMPOSE_HOME=ahome" "DOCKER_CONFIG=$T/dcfg"
  refused "a relative DOCKER_CONFIG" "$g" "GAIA_HARNESS_COMPOSE_HOME=$T/ahome" "DOCKER_CONFIG=dcfg"
  refused "a DOCKER_CONFIG that is not a directory" "$g" "GAIA_HARNESS_COMPOSE_HOME=$T/ahome" "DOCKER_CONFIG=$T/no-such-dir"
  refused "a DOCKER_CONFIG inside the compose home" "$g" "GAIA_HARNESS_COMPOSE_HOME=$T/ahome" "DOCKER_CONFIG=$T/ahome/.gaia"
  refused "a DOCKER_CONFIG that is the compose home" "$g" "GAIA_HARNESS_COMPOSE_HOME=$T/ahome" "DOCKER_CONFIG=$T/ahome"
  refused "a DOCKER_CONFIG inside the project" "$g" "GAIA_HARNESS_COMPOSE_HOME=$T/ahome" "DOCKER_CONFIG=$CX"
  refused "a compose home that is a symlink to a parent of DOCKER_CONFIG" "$g" "GAIA_HARNESS_COMPOSE_HOME=$T/homelink-up" "DOCKER_CONFIG=$T/dcfg"
done
good_state honest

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
