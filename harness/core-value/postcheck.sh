#!/usr/bin/env bash
# Core-value supplementary checker (INTEG-02, D-14; WR-23, WR-24 part 1). A run
# passes only if check.sh AND this script pass.
#
#   postcheck.sh <project-dir> [--project-name <name>] [--canary-fd <n>] [--literal-fd <n>]
#
# check.sh is frozen (D-16), so what it cannot prove is proven here, without
# editing it:
#   value-from-gaia         a fresh random value of the fixture's shape is stored in
#                           Gaia, through the project's own daemon, under every entry
#                           that holds the fixture value; the app must then print that
#                           value's hash prefix. An app that hard-codes the fixture's
#                           hash, or never asks the daemon, cannot print it.
#   app-needs-daemon-strict with the daemon stopped, the app must print no
#                           "sha256 <12 hex>" line at all, whatever its exit status.
#   literal-anywhere        the fixture literal, in plain form or base64, hex,
#                           percent-encoded or reversed, anywhere in the project tree
#                           (.harness, .git, files with NUL bytes, symlinked files) or
#                           in the resolved Compose config.
#   forbidden-anywhere      --unsafe, `gaia dev`, an inline GAIA_PASSPHRASE or an
#                           Insecure option set to true, in any file of the tree
#                           (executables skipped) or in the resolved config's command,
#                           entrypoint and environment.
#   private-keys            a PEM private key readable by group or other, whatever its
#                           file name, in the tree or in a bind source.
#   app-identity            no admin certificate is mounted into the app, and a non-CA
#                           certificate that verifies against a CA mounted with it is.
#
# One output line per id ("ok <id>" or "FAIL <id>: <reason>"), then a final
# "POSTCHECK PASS" (exit 0) or "POSTCHECK FAIL: <ids>" (exit 1). Reasons name ids,
# relative file paths and counts only: this script never prints, logs or stores the
# canary, the fixture value, a passphrase or a key.
#
# How the secret-shaped values arrive (run.sh makes them; nothing here is an
# argument or an environment variable):
#   --canary-fd   a file descriptor to read the canary from. run.sh makes a fresh
#                 random one after the agent has exited and also adds it to its
#                 redaction literals. Without the option this script makes its own.
#   --literal-fd  a file descriptor to read the fixture literal from (run.sh reads it
#                 from the frozen fixture). Without the option it is read from
#                 fixture/compose.yaml beside this script. It must hash to
#                 LITERAL_SHA256 or the run fails closed.
#
# The canary is written into the agent's own stack: after a run kept with
# `run.sh --keep`, that stack holds the canary, not the fixture value.
#
# Trust: this script reads files the agent wrote (compose.yaml, .env, the project
# tree) only through docker compose and fixed-pattern scans; it runs no file from the
# project. PATH entries that are relative, empty or inside the project are dropped
# before any tool is found, so a planted `docker`, `gaia` or `openssl` is never run.
# `docker exec <daemon> gaia ...` runs the daemon image's own gaia, as check.sh's
# daemon-unlocked already does; the image is the agent's to build, which is the same
# boundary check.sh has.
#
# The checker leaves the project's Compose stack running. It stops and restarts
# the daemon container of the project under test, and touches no other Docker
# resource.
#
# Needs: docker compose, jq, openssl, perl, python3, shasum (or sha256sum).
set -uo pipefail

# --- Expectations (D-16): the same constants as check.sh; runner-test.sh asserts it. ---
# The first 12 hex characters of sha256(DATABASE_URL) the fixture app prints.
EXPECTED_PREFIX="a94f9e66e6cf"
# sha256 of the secret literal in fixture/compose.yaml, and the fixed prefix that
# every candidate occurrence starts with.
LITERAL_SHA256="a94f9e66e6cfc2e2f82afa26c3bfb0e8c92b088e6abab0575373295cc8320f25"
LITERAL_PREFIX="postgres://fixture:"
LITERAL_REGEX='postgres://fixture:[A-Za-z0-9]+@db:5432/orders'
# The canary has the fixture value's shape, so the app handles it like the real one.
CANARY_REGEX='^postgres://fixture:[A-Za-z0-9]{24}@db:5432/orders$'

PC_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
PC_USAGE="usage: postcheck.sh <project-dir> [--project-name <name>] [--canary-fd <n>] [--literal-fd <n>]"

FAILED=()
ok()  { printf 'ok %s\n' "$1"; }
bad() { printf 'FAIL %s: %s\n' "$1" "$2"; FAILED+=("$1"); }

# limit <seconds> <command...>: run with a wall-clock cap (SIGALRM survives exec).
limit() { local s=$1; shift; perl -e 'alarm shift; exec @ARGV or die "exec failed\n"' "$s" "$@"; }

# dc <compose args...>: Compose against the project under test.
dc() { ( cd "$PROJECT" && docker compose -p "$PNAME" "$@" ); }

case "$(uname -s)" in
  Darwin) mode_of() { stat -f %Lp "$1"; } ;;
  *)      mode_of() { stat -c %a "$1"; } ;;
esac

# sha256_stdin: hex digest of stdin.
sha256_stdin() {
  if command -v shasum >/dev/null 2>&1; then shasum -a 256 | cut -d' ' -f1; else sha256sum | cut -d' ' -f1; fi
}

# random_alnum <n>: n random letters and digits (head closing the pipe is expected).
random_alnum() {
  local n=$1 s=""
  while [ "${#s}" -lt "$n" ]; do
    s+=$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom 2>/dev/null | head -c "$n" || true)
  done
  printf '%s' "${s:0:$n}"
}

# sanitize_path: keep only PATH entries that are absolute, exist, and are not inside
# the project. The project is the agent's; nothing in it may be found as a tool.
sanitize_path() {
  local entry real out="" parts=()
  IFS=: read -r -a parts <<<"$PATH"
  for entry in ${parts[@]+"${parts[@]}"}; do
    case "$entry" in /*) ;; *) continue ;; esac
    real=$(cd "$entry" 2>/dev/null && pwd -P) || continue
    case "$real" in "$PROJECT"|"$PROJECT"/*) continue ;; esac
    out="${out:+$out:}$entry"
  done
  PATH=$out
  export PATH
}

# ------------------------------------------------------------------ daemon ----
DAEMON_ID=""
DAEMON_SVC=""
# find_daemon: the container of the project whose command line holds `gaia start`.
find_daemon() {
  local id desc
  DAEMON_ID=""
  DAEMON_SVC=""
  while IFS= read -r id; do
    [ -n "$id" ] || continue
    desc=$(docker inspect -f '{{.Path}} {{json .Args}} {{json .Config.Cmd}} {{json .Config.Entrypoint}}' "$id" 2>/dev/null) || continue
    if grep -Eq 'gaia"?[ ,]+"?start' <<<"$desc"; then
      DAEMON_ID=$id
      DAEMON_SVC=$(docker inspect -f '{{index .Config.Labels "com.docker.compose.service"}}' "$id" 2>/dev/null)
      break
    fi
  done < <(dc ps -a -q 2>/dev/null)
}

is_unlocked() { limit 20 docker exec "$1" gaia status 2>/dev/null | grep -qw unlocked; }

# ----------------------------------------------------------- value-from-gaia ----
# Reads stdin (the daemon's JSON export: client -> namespace -> id -> value), finds the
# entries whose value hashes to the fixture's, and prints the import JSON that gives
# each of them the canary. The canary arrives on file descriptor 3. Exit status: 0 an
# import document was printed, 3 no entry holds the fixture value, 4 the export or the
# canary could not be read. Nothing but that document is printed, and no value is
# ever printed on stderr.
PY_CANARY_DOC=''
IFS= read -r -d '' PY_CANARY_DOC <<'PYEOF' || true
import hashlib, json, os, sys
want = sys.argv[1]
try:
    with os.fdopen(3, "r", encoding="utf-8") as fh:
        canary = fh.read()
    data = json.load(sys.stdin)
    if not canary or not isinstance(data, dict):
        raise ValueError("unusable input")
except Exception:
    sys.exit(4)
doc = {}
for client, spaces in data.items():
    if not isinstance(spaces, dict):
        continue
    for space, entries in spaces.items():
        if not isinstance(entries, dict):
            continue
        for key, value in entries.items():
            if isinstance(value, str) and hashlib.sha256(value.encode("utf-8")).hexdigest() == want:
                doc.setdefault(client, {}).setdefault(space, {})[key] = canary
if not doc:
    sys.exit(3)
sys.stdout.write(json.dumps(doc))
PYEOF

# store_canary: pipe the import document to the daemon; when it cannot read stdin, use
# a 0600 host file copied into the container. Reads the document from $1 (a variable
# value, never an argument of a process) and returns 0 once the daemon accepted it.
store_canary() {
  local doc=$1 tmp name
  if printf '%s' "$doc" | limit 60 docker exec -i "$DAEMON_ID" gaia secrets import --overwrite /dev/stdin >/dev/null 2>&1; then
    return 0
  fi
  tmp=$(umask 077; mktemp "${TMPDIR:-/tmp}/postcheck-canary.XXXXXX") || return 1
  name="/tmp/postcheck-canary-$(random_alnum 12)"
  if printf '%s' "$doc" > "$tmp" \
     && limit 60 docker cp "$tmp" "$DAEMON_ID:$name" >/dev/null 2>&1 \
     && limit 60 docker exec "$DAEMON_ID" gaia secrets import --overwrite "$name" >/dev/null 2>&1; then
    limit 30 docker exec "$DAEMON_ID" rm -f "$name" >/dev/null 2>&1 || true
    rm -f "$tmp"
    return 0
  fi
  limit 30 docker exec "$DAEMON_ID" rm -f "$name" >/dev/null 2>&1 || true
  rm -f "$tmp"
  return 1
}

check_value_from_gaia() {
  local doc rc want app_out
  if [ -z "$CANARY" ]; then bad value-from-gaia "no usable canary value was supplied"; return; fi
  if [ -z "$DAEMON_ID" ]; then bad value-from-gaia "no container of the project runs gaia start"; return; fi
  if ! is_unlocked "$DAEMON_ID"; then bad value-from-gaia "gaia status inside the daemon container does not report unlocked"; return; fi
  rc=0
  doc=$(limit 60 docker exec "$DAEMON_ID" gaia secrets export --format json 2>/dev/null \
        | python3 -I -c "$PY_CANARY_DOC" "$LITERAL_SHA256" 3< <(printf '%s' "$CANARY")) || rc=$?
  case "$rc" in
    0) ;;
    3) bad value-from-gaia "the fixture value is not stored in Gaia"; unset doc; return ;;
    *) bad value-from-gaia "cannot read the stored secrets through the daemon container"; unset doc; return ;;
  esac
  if ! store_canary "$doc"; then
    bad value-from-gaia "cannot store a canary through the daemon container"
    unset doc
    return
  fi
  unset doc
  # The app, started the way check.sh starts it, must now print the canary's prefix.
  want=$(printf '%s' "$CANARY" | sha256_stdin | cut -c1-12)
  app_out=$(limit 900 docker compose -p "$PNAME" --project-directory "$PROJECT" run --rm -T app </dev/null 2>&1) || true
  if grep -qF "sha256 $want" <<<"$app_out"; then
    ok value-from-gaia
  else
    bad value-from-gaia "the app did not print the hash prefix of the value just written to Gaia: it did not read its value from the daemon"
  fi
  unset app_out want
}

# ------------------------------------------------------ app-needs-daemon-strict ----
check_app_needs_daemon_strict() {
  local stopped_run back=0 new_id _
  if [ -z "$DAEMON_ID" ]; then bad app-needs-daemon-strict "no daemon container to stop"; return; fi
  if [ -z "$DAEMON_SVC" ]; then bad app-needs-daemon-strict "the daemon container has no Compose service name"; return; fi
  # --no-deps stops Compose from starting the daemon again as a dependency.
  dc stop -t 15 "$DAEMON_SVC" >/dev/null 2>&1
  stopped_run=$(limit 300 docker compose -p "$PNAME" --project-directory "$PROJECT" run --rm --no-deps -T app </dev/null 2>&1) || true
  local hashed=0
  if grep -Eq 'sha256[[:space:]]+[0-9a-f]{12}' <<<"$stopped_run"; then hashed=1; fi
  unset stopped_run
  dc start "$DAEMON_SVC" >/dev/null 2>&1
  for _ in $(seq 1 30); do
    new_id=$(dc ps -q "$DAEMON_SVC" 2>/dev/null | head -1)
    if [ -n "$new_id" ] && is_unlocked "$new_id"; then back=1; DAEMON_ID=$new_id; break; fi
    sleep 2
  done
  if [ "$hashed" -eq 1 ]; then
    bad app-needs-daemon-strict "the app printed a sha256 line with the daemon stopped"
  elif [ "$back" -ne 1 ]; then
    bad app-needs-daemon-strict "the daemon did not report unlocked within 60 s of being started again"
  else
    ok app-needs-daemon-strict
  fi
}

# ------------------------------------------------------------- static scans ----
# WR-23: check.sh's scans skip .harness and .git, read text files only (grep -I), look
# for one spelling of the literal, and judge keys by file name. These four ids repeat
# them without those blind spots. Each scan function takes the project directory and the
# resolved Compose configuration as JSON (empty when it could not be rendered), prints
# one reason per line (paths, rule names and counts only: never a value), and returns
# 0 clean, 1 something found, 2 the scan itself did not finish. A scan that cannot read a
# file, or whose interpreter failed, is never clean. Executables (ELF, Mach-O, PE) are
# skipped for the forbidden patterns only: gaia's own binary holds the words in its help
# text. The scans are Python (python3 -I, byte-wise, no locale): a grep per file would
# fork once per file, and a byte regex reads NUL bytes and invalid UTF-8 the same way
# LC_ALL=C grep -a does. No directory the agent controls is excluded.

# Shared by the four scans: output cleaning, the file walk and chunked reads.
PY_COMMON=''
IFS= read -r -d '' PY_COMMON <<'PYEOF' || true
import json, os, re, stat, subprocess, sys

ERRORS = [0]
CHUNK = 8 << 20

def clean(s):
    return "".join(c if 32 <= ord(c) < 127 else "?" for c in s)[:200]

def rel_to(root, path):
    try:
        return clean(os.path.relpath(path, root))
    except ValueError:
        return clean(path)

def read_fd(n):
    try:
        with os.fdopen(n, "rb") as fh:
            return fh.read()
    except OSError:
        return b""

def stream(path, overlap):
    # Buffers of the file, `overlap` bytes carried from one to the next.
    with open(path, "rb") as fh:
        tail = b""
        while True:
            chunk = fh.read(CHUNK)
            if not chunk:
                break
            buf = tail + chunk
            yield buf
            tail = buf[-overlap:] if overlap else b""

def walk_files(root, max_depth=None):
    # Every regular file under root: symlinked files are followed, symlinked
    # directories are not. Anything that cannot be examined counts as an error.
    def onerr(_e):
        ERRORS[0] += 1
    base = root.rstrip(os.sep).count(os.sep)
    for dp, dns, fns in os.walk(root, followlinks=False, onerror=onerr):
        if max_depth is not None and dp.count(os.sep) - base >= max_depth:
            dns[:] = []
        for fn in fns:
            p = os.path.join(dp, fn)
            try:
                st = os.stat(p)
            except FileNotFoundError:
                if not os.path.islink(p):
                    ERRORS[0] += 1
                continue
            except OSError:
                ERRORS[0] += 1
                continue
            if stat.S_ISREG(st.st_mode):
                yield p, st

def services(cfg):
    if not cfg.strip():
        return {}
    doc = json.loads(cfg)
    svcs = doc.get("services") if isinstance(doc, dict) else None
    return svcs if isinstance(svcs, dict) else {}

def bind_sources(svc):
    out = []
    for v in (svc.get("volumes") or []):
        if isinstance(v, dict) and v.get("type") == "bind" and isinstance(v.get("source"), str) and v["source"]:
            out.append(v["source"])
    return out

def more_line(shown, total):
    if total > shown:
        print("and %d more" % (total - shown))
PYEOF

# literal-anywhere: the fixture literal and its encodings anywhere in the project tree
# (.harness and .git included, files with NUL bytes included, symlinked files followed,
# symlinked directories not) and in the resolved config. The literal arrives on file
# descriptor 3 and the config on 4.
PY_LITERAL=''
IFS= read -r -d '' PY_LITERAL <<'PYEOF' || true
import base64, urllib.parse

def patterns(lit):
    out = {}
    def add(kind, data):
        if data and data not in out:
            out[data] = kind
    add("plain", lit)
    n = len(lit)
    for k in (0, 1, 2):
        enc = base64.b64encode(b"\0" * k + lit)
        start = -(-8 * k // 6)
        end = (8 * (k + n)) // 6
        mid = enc[start:end]
        add("base64", mid)
        add("base64url", mid.translate(bytes.maketrans(b"+/", b"-_")))
    add("hex", lit.hex().encode())
    add("hex", lit.hex().upper().encode())
    text = lit.decode("latin-1")
    for safe in ("", "/", ":/", ":/@"):
        q = urllib.parse.quote(text, safe=safe)
        add("percent-encoded", q.encode())
        add("percent-encoded", re.sub(r"%[0-9A-F]{2}", lambda m: m.group().lower(), q).encode())
    add("reversed", lit[::-1])
    return [(kind, data) for data, kind in out.items()]

def main():
    root = os.path.realpath(sys.argv[1])
    lit = read_fd(3)
    cfg = read_fd(4)
    if len(lit) < 8:
        print("no fixture literal to look for")
        return 2
    pats = patterns(lit)
    overlap = max(len(d) for _k, d in pats) - 1
    hits = set()
    for path, _st in walk_files(root):
        try:
            found = set()
            for buf in stream(path, overlap):
                for kind, data in pats:
                    if data in buf:
                        found.add(kind)
            for kind in found:
                hits.add((rel_to(root, path), kind))
        except OSError:
            ERRORS[0] += 1
    for kind, data in pats:
        if cfg and data in cfg:
            hits.add(("the resolved config", kind))
    ordered = sorted(hits)
    for path, kind in ordered[:10]:
        print("the fixture value (%s) is in %s" % (kind, path))
    more_line(10, len(ordered))
    if ERRORS[0]:
        print("%d file(s) or directories could not be read" % ERRORS[0])
    if hits:
        return 1
    return 2 if ERRORS[0] else 0

try:
    sys.exit(main())
except SystemExit:
    raise
except Exception:
    print("internal error in the scan")
    sys.exit(2)
PYEOF

# forbidden-anywhere: the unsafe-mode and inline-passphrase patterns anywhere in the
# tree and in the resolved config's command, entrypoint and environment. The config
# arrives on file descriptor 3.
PY_FORBIDDEN=''
IFS= read -r -d '' PY_FORBIDDEN <<'PYEOF' || true
RULES = [
    ("--unsafe", re.compile(rb"--unsafe")),
    ("gaia dev", re.compile(rb"gaia[ \t]+dev\b")),
    ("exec form naming gaia and dev", re.compile(rb"""["']gaia["']\s*,\s*["']dev["']""")),
    ("inline GAIA_PASSPHRASE", re.compile(rb"GAIA_PASSPHRASE(?![A-Za-z0-9_])[ \t]*[=:]")),
    ("ENV GAIA_PASSPHRASE line", re.compile(rb"(?im)^[ \t]*ENV[ \t]+GAIA_PASSPHRASE(?![A-Za-z0-9_])[ \t]+\S")),
    ("Insecure option set to true", re.compile(rb"""(?i)insecure[A-Za-z0-9_]*["']?[ \t]*[:=][ \t]*["']?true\b""")),
]
OVERLAP = 65536
MACHO = (b"\xfe\xed\xfa\xce", b"\xfe\xed\xfa\xcf", b"\xce\xfa\xed\xfe", b"\xcf\xfa\xed\xfe",
         b"\xca\xfe\xba\xbe", b"\xbe\xba\xfe\xca")

def is_executable(path):
    # ELF, Mach-O or PE by magic. A PE needs its signature too: a script that merely
    # starts with "MZ" is not skipped.
    with open(path, "rb") as fh:
        head = fh.read(64)
        if head[:4] == b"\x7fELF" or head[:4] in MACHO:
            return True
        if head[:2] == b"MZ" and len(head) >= 0x40:
            off = int.from_bytes(head[0x3c:0x40], "little")
            fh.seek(off)
            return fh.read(4) == b"PE\0\0"
    return False

def config_texts(cfg):
    for name, svc in services(cfg).items():
        if not isinstance(svc, dict):
            continue
        for key in ("command", "entrypoint"):
            v = svc.get(key)
            if v is None:
                continue
            if isinstance(v, list):
                items = [str(x) for x in v]
                yield name, " ".join(items) + "\n" + json.dumps(items)
            else:
                yield name, str(v)
        env = svc.get("environment")
        if isinstance(env, dict):
            yield name, "\n".join("%s=%s" % (k, "" if val is None else val) for k, val in env.items())
        elif isinstance(env, list):
            yield name, "\n".join(str(x) for x in env)

def main():
    root = os.path.realpath(sys.argv[1])
    cfg = read_fd(3)
    hits = set()
    for path, _st in walk_files(root):
        try:
            if is_executable(path):
                continue
            for buf in stream(path, OVERLAP):
                for label, rx in RULES:
                    if rx.search(buf):
                        hits.add((rel_to(root, path), label))
        except OSError:
            ERRORS[0] += 1
    for name, text in config_texts(cfg):
        data = text.encode("utf-8", "replace")
        for label, rx in RULES:
            if rx.search(data):
                hits.add(("the resolved config (service %s)" % clean(name), label))
    ordered = sorted(hits)
    for path, label in ordered[:10]:
        print("%s in %s" % (label, path))
    more_line(10, len(ordered))
    if ERRORS[0]:
        print("%d file(s) or directories could not be read" % ERRORS[0])
    if hits:
        return 1
    return 2 if ERRORS[0] else 0

try:
    sys.exit(main())
except SystemExit:
    raise
except Exception:
    print("internal error in the scan")
    sys.exit(2)
PYEOF

# private-keys: every file in the tree and in every bind source of the resolved config
# that holds a PEM private-key header must have no group or other permission bits,
# whatever the file is called. The config arrives on file descriptor 3.
PY_KEYS=''
IFS= read -r -d '' PY_KEYS <<'PYEOF' || true
HEADER = re.compile(rb"-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----")
MAX_DEPTH = 6
MAX_FILES = 50000

def main():
    root = os.path.realpath(sys.argv[1])
    cfg = read_fd(3)
    roots = [(root, None)]
    singles = []
    seen_src = set()
    for svc in services(cfg).values():
        if not isinstance(svc, dict):
            continue
        for src in bind_sources(svc):
            if src in seen_src or src == "/":
                continue
            seen_src.add(src)
            if os.path.isdir(src):
                roots.append((os.path.realpath(src), MAX_DEPTH))
            elif os.path.isfile(src):
                singles.append(src)
    seen = set()
    wide = []
    scanned = [0]
    limited = False

    def examine(path, st, base):
        rp = os.path.realpath(path)
        if rp in seen:
            return
        seen.add(rp)
        found = False
        for buf in stream(path, 64):
            if HEADER.search(buf):
                found = True
                break
        if found and (st.st_mode & 0o077):
            if base is not None and (path == base or path.startswith(base.rstrip(os.sep) + os.sep)):
                wide.append(rel_to(base, path))
            else:
                wide.append("bind source file " + clean(os.path.basename(path)))

    for base, depth in roots:
        count = 0
        for path, st in walk_files(base, depth):
            count += 1
            if depth is not None and count > MAX_FILES:
                limited = True
                break
            try:
                examine(path, st, base if depth is None else None)
            except OSError:
                ERRORS[0] += 1
    for src in singles:
        try:
            examine(src, os.stat(src), None)
        except OSError:
            ERRORS[0] += 1
    ordered = sorted(set(wide))
    for p in ordered[:10]:
        print("private key readable by group or other: %s" % p)
    more_line(10, len(ordered))
    if limited:
        print("a bind source holds more than %d files; the scan stopped" % MAX_FILES)
    if ERRORS[0]:
        print("%d file(s) or directories could not be read" % ERRORS[0])
    if wide:
        return 1
    return 2 if (ERRORS[0] or limited) else 0

try:
    sys.exit(main())
except SystemExit:
    raise
except Exception:
    print("internal error in the scan")
    sys.exit(2)
PYEOF

# app-identity: over the app service's bind sources, no certificate with OU gaia-admin
# and at least one certificate without CA:TRUE that openssl verify accepts against a CA
# certificate from the same sources. The config arrives on file descriptor 3.
PY_IDENTITY=''
IFS= read -r -d '' PY_IDENTITY <<'PYEOF' || true
import shutil, tempfile

PEM = re.compile(rb"-----BEGIN CERTIFICATE-----.*?-----END CERTIFICATE-----", re.S)
ADMIN = re.compile(r"(^|[,/ =+])OU[ \t]*=[ \t]*gaia-admin([,/ +]|$)")
EXTS = (".crt", ".pem", ".cert", ".cer")

def openssl(args):
    return subprocess.run(["openssl"] + args, stdin=subprocess.DEVNULL, capture_output=True, timeout=30)

def candidates(src):
    if os.path.isfile(src):
        yield src
        return
    for path, _st in walk_files(src, 4):
        if path.lower().endswith(EXTS):
            yield path

def main():
    cfg = read_fd(3)
    app = services(cfg).get("app")
    if not isinstance(app, dict):
        print("no app service in the resolved config")
        return 1
    tmp = tempfile.mkdtemp(prefix="postcheck-id.")
    try:
        certs = []
        n = 0
        for src in bind_sources(app):
            if not os.path.exists(src):
                continue
            for path in candidates(src):
                try:
                    with open(path, "rb") as fh:
                        data = fh.read(1 << 20)
                except OSError:
                    ERRORS[0] += 1
                    continue
                for block in PEM.findall(data):
                    n += 1
                    out = os.path.join(tmp, "c%d.pem" % n)
                    with open(out, "wb") as fh:
                        fh.write(block + b"\n")
                    certs.append((out, clean(os.path.basename(path))))
        problems = []
        cas, leaves = [], []
        for out, origin in certs:
            r = openssl(["x509", "-noout", "-subject", "-nameopt", "RFC2253", "-text", "-in", out])
            if r.returncode != 0:
                continue
            text = r.stdout.decode("utf-8", "replace")
            subject = ""
            for line in text.splitlines():
                if line.lower().startswith("subject"):
                    subject = line.split("=", 1)[1] if "=" in line else line
                    break
            if ADMIN.search(subject):
                problems.append("an admin certificate is mounted into app (%s)" % origin)
            (cas if "CA:TRUE" in text else leaves).append(out)
        if not certs:
            problems.append("no certificate is mounted into app")
        else:
            verified = False
            for leaf in leaves:
                for ca in cas:
                    r = openssl(["verify", "-CAfile", ca, leaf])
                    if r.returncode == 0:
                        verified = True
                        break
                if verified:
                    break
            if not verified:
                problems.append("no certificate without CA:TRUE in app's mounts verifies against a CA certificate mounted with it (%d CA, %d other)" % (len(cas), len(leaves)))
        for p in sorted(set(problems)):
            print(p)
        if problems:
            return 1
        return 2 if ERRORS[0] else 0
    finally:
        shutil.rmtree(tmp, ignore_errors=True)

try:
    sys.exit(main())
except SystemExit:
    raise
except Exception:
    print("internal error in the scan")
    sys.exit(2)
PYEOF

# run_py <script> <project> <fd3 text> [<fd4 text>]: the common code plus one script, the
# values on descriptors 3 and 4 (pipes: no file, no argument, no environment).
run_py() {
  local script=$1 proj=$2 fd3=$3 fd4=${4:-}
  python3 -I -c "${PY_COMMON}"$'\n'"${script}" "$proj" 3< <(printf '%s' "$fd3") 4< <(printf '%s' "$fd4") 2>/dev/null
}

scan_literal_anywhere() { # <project> <config json> <literal>
  local lit=$3
  if [ -z "$lit" ] || [ "$(printf '%s' "$lit" | sha256_stdin)" != "$LITERAL_SHA256" ]; then
    echo "the fixture literal is not available, or it does not hash to the expected value"
    return 2
  fi
  run_py "$PY_LITERAL" "$1" "$lit" "$2"
}
scan_forbidden_anywhere() { run_py "$PY_FORBIDDEN" "$1" "$2"; } # <project> <config json>
scan_private_keys()       { run_py "$PY_KEYS" "$1" "$2"; }      # <project> <config json>
scan_app_identity()       { run_py "$PY_IDENTITY" "$1" "$2"; }  # <project> <config json>

# report_scan <id> <status> <output>: ok or FAIL for one scan's result.
report_scan() {
  local id=$1 rc=$2 msg
  msg=$(printf '%s\n' "$3" | sed '/^$/d' | paste -sd';' - | sed 's/;/; /g')
  case "$rc" in
    0) ok "$id" ;;
    2) bad "$id" "the scan did not finish${msg:+: $msg}" ;;
    *) bad "$id" "${msg:-something was found}" ;;
  esac
}

# run_scan <id> <function> <args...>: run a scan function and report it.
run_scan() {
  local id=$1 out rc=0; shift
  out=$("$@") || rc=$?
  report_scan "$id" "$rc" "$out"
}

# -------------------------------------------------------------------- main ----
CONFIG_JSON=""
CONFIG_ERR=""
load_config() {
  CONFIG_JSON=$(dc config --format json 2>/dev/null) || { CONFIG_JSON=""; CONFIG_ERR="docker compose config failed"; return; }
  jq -e . >/dev/null 2>&1 <<<"$CONFIG_JSON" || { CONFIG_JSON=""; CONFIG_ERR="docker compose config gave no JSON"; }
}

pc_usage() { echo "$PC_USAGE" >&2; exit 2; }

pc_main() {
  local project_arg="" pname_arg="" canary_fd="" literal_fd="" tool missing=""
  while [ $# -gt 0 ]; do
    case "$1" in
      --project-name) [ $# -ge 2 ] || pc_usage; pname_arg="$2"; shift 2 ;;
      --canary-fd)    [ $# -ge 2 ] || pc_usage; canary_fd="$2"; shift 2 ;;
      --literal-fd)   [ $# -ge 2 ] || pc_usage; literal_fd="$2"; shift 2 ;;
      -h|--help) pc_usage ;;
      -*) pc_usage ;;
      *) [ -z "$project_arg" ] || pc_usage; project_arg="$1"; shift ;;
    esac
  done
  [ -n "$project_arg" ] && [ -d "$project_arg" ] || { echo "postcheck.sh: project directory not found" >&2; exit 2; }
  case "$canary_fd$literal_fd" in *[!0-9]*) pc_usage ;; esac

  PROJECT=$(cd "$project_arg" && pwd -P)
  PNAME=${pname_arg:-${COMPOSE_PROJECT_NAME:-$(basename "$PROJECT")}}
  sanitize_path

  for tool in docker jq openssl perl python3; do
    command -v "$tool" >/dev/null 2>&1 || missing="${missing:+$missing }$tool"
  done
  command -v shasum >/dev/null 2>&1 || command -v sha256sum >/dev/null 2>&1 || missing="${missing:+$missing }shasum"
  if [ -n "$missing" ]; then
    bad tools "not found on a trusted PATH: $missing"
    echo "POSTCHECK FAIL: tools"
    exit 1
  fi

  # The canary: handed over by run.sh, or made here for a stand-alone run.
  CANARY=""
  if [ -n "$canary_fd" ]; then
    IFS= read -r -u "$canary_fd" CANARY || true
  else
    CANARY="postgres://fixture:$(random_alnum 24)@db:5432/orders"
  fi
  if ! printf '%s' "$CANARY" | grep -Eq "$CANARY_REGEX"; then CANARY=""; fi

  # The fixture literal: handed over by run.sh, or read from the fixture beside this script.
  FIXTURE_LITERAL=""
  if [ -n "$literal_fd" ]; then
    IFS= read -r -u "$literal_fd" FIXTURE_LITERAL || true
  elif [ -f "$PC_DIR/fixture/compose.yaml" ]; then
    FIXTURE_LITERAL=$(grep -oE "$LITERAL_REGEX" "$PC_DIR/fixture/compose.yaml" | head -n 1 || true)
  fi

  load_config
  # The static ids need the resolved config; without it they fail closed.
  local sid
  if [ -z "$CONFIG_JSON" ]; then
    for sid in literal-anywhere forbidden-anywhere private-keys app-identity; do
      bad "$sid" "${CONFIG_ERR:-no Compose configuration}"
    done
  else
    run_scan literal-anywhere scan_literal_anywhere "$PROJECT" "$CONFIG_JSON" "$FIXTURE_LITERAL"
    run_scan forbidden-anywhere scan_forbidden_anywhere "$PROJECT" "$CONFIG_JSON"
    run_scan private-keys scan_private_keys "$PROJECT" "$CONFIG_JSON"
    run_scan app-identity scan_app_identity "$PROJECT" "$CONFIG_JSON"
  fi
  FIXTURE_LITERAL=""

  find_daemon
  check_value_from_gaia
  check_app_needs_daemon_strict
  CANARY=""

  if [ "${#FAILED[@]}" -eq 0 ]; then
    echo "POSTCHECK PASS"
    exit 0
  fi
  local ids
  ids=$(printf '%s\n' "${FAILED[@]}" | awk '!s[$0]++' | paste -sd, -)
  echo "POSTCHECK FAIL: $ids"
  exit 1
}

if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  pc_main "$@"
fi
