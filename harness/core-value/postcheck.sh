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
#   app-identity            no admin certificate (the gaia-admin OU, or a Common Name in
#                           the daemon's tls.admin_common_names) is readable by the app
#                           in any file of its bind sources, Compose secrets or configs,
#                           PEM or DER, and a non-CA certificate that verifies against a
#                           CA readable with it is. A limit that is hit fails the id.
#   daemon-runtime          the RUNNING daemon container (docker inspect, docker top, its
#                           log) runs no gaia dev, --unsafe or --ephemeral.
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

def stream(path, overlap, start=0):
    # Buffers of the file from byte `start`, `overlap` bytes carried from one to the next.
    with open(path, "rb") as fh:
        if start:
            fh.seek(start)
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
import struct

def _elf_extent(fh, h, size):
    if len(h) < 52 or h[6] != 1 or h[4] not in (1, 2) or h[5] not in (1, 2):
        return None
    cls = h[4]
    e = "<" if h[5] == 1 else ">"
    etype, mach = struct.unpack(e + "HH", h[16:20])
    if cls == 2:
        if len(h) < 64:
            return None
        phoff, shoff = struct.unpack(e + "QQ", h[32:48])
        ehsize, phentsize, phnum, shentsize, shnum = struct.unpack(e + "HHHHH", h[52:62])
        want = (64, 56, 64)
    else:
        phoff, shoff = struct.unpack(e + "II", h[28:36])
        ehsize, phentsize, phnum, shentsize, shnum = struct.unpack(e + "HHHHH", h[40:50])
        want = (52, 32, 40)
    if etype not in (1, 2, 3, 4) or mach == 0 or ehsize != want[0]:
        return None
    if (phnum and phentsize != want[1]) or (shnum and shentsize != want[2]):
        return None
    extent = ehsize
    for off, num, ent, kind in ((phoff, phnum, phentsize, "p"), (shoff, shnum, shentsize, "s")):
        if not num:
            continue
        if off + num * ent > size:
            return None
        extent = max(extent, off + num * ent)
        fh.seek(off)
        tbl = fh.read(num * ent)
        for k in range(num):
            row = tbl[k * ent:(k + 1) * ent]
            if kind == "p":
                a, b = (struct.unpack(e + "QQ", row[8:16] + row[32:40]) if cls == 2
                        else struct.unpack(e + "II", row[4:8] + row[16:20]))
            else:
                if struct.unpack(e + "I", row[4:8])[0] == 8:
                    continue
                a, b = (struct.unpack(e + "QQ", row[24:40]) if cls == 2
                        else struct.unpack(e + "II", row[16:24]))
            extent = max(extent, a + b)
    return extent if extent <= size else None

def _macho_extent(fh, h, size):
    magic = h[:4]
    e = ">" if magic in (b"\xfe\xed\xfa\xce", b"\xfe\xed\xfa\xcf") else "<"
    is64 = magic in (b"\xfe\xed\xfa\xcf", b"\xcf\xfa\xed\xfe")
    hdr = 32 if is64 else 28
    if len(h) < 28:
        return None
    ftype, ncmds, sizeofcmds = struct.unpack(e + "III", h[12:24])
    if not 1 <= ftype <= 12 or not 1 <= ncmds <= 4096 or hdr + sizeofcmds > size:
        return None
    fh.seek(hdr)
    cmds = fh.read(sizeofcmds)
    extent = hdr + sizeofcmds
    pos = 0
    for _ in range(ncmds):
        if pos + 8 > len(cmds):
            return None
        cmd, cmdsize = struct.unpack(e + "II", cmds[pos:pos + 8])
        if cmdsize < 8 or pos + cmdsize > len(cmds):
            return None
        if cmd == 0x19 and cmdsize >= 56:
            off, fsz = struct.unpack(e + "QQ", cmds[pos + 40:pos + 56])
            extent = max(extent, off + fsz)
        elif cmd == 0x1 and cmdsize >= 40:
            off, fsz = struct.unpack(e + "II", cmds[pos + 32:pos + 40])
            extent = max(extent, off + fsz)
        pos += cmdsize
    return extent if extent <= size else None

def _fat_extent(fh, h, size):
    n = struct.unpack(">I", h[4:8])[0]
    if not 1 <= n <= 30:
        return None
    fh.seek(8)
    tbl = fh.read(20 * n)
    if len(tbl) != 20 * n:
        return None
    extent = 8 + 20 * n
    for k in range(n):
        off, sz = struct.unpack(">II", tbl[k * 20 + 8:k * 20 + 16])
        if off < 8 + 20 * n:
            return None
        extent = max(extent, off + sz)
    return extent if extent <= size else None

def _pe_extent(fh, h, size):
    if len(h) < 0x40:
        return None
    off = struct.unpack("<I", h[0x3c:0x40])[0]
    fh.seek(off)
    pe = fh.read(24)
    if len(pe) < 24 or pe[:4] != b"PE\0\0":
        return None
    machine, nsec, _t, _p, _n, optsize, _c = struct.unpack("<HHIIIHH", pe[4:24])
    if machine == 0 or not 1 <= nsec <= 96 or optsize < 2:
        return None
    if struct.unpack("<H", fh.read(2))[0] not in (0x10b, 0x20b):
        return None
    table = off + 24 + optsize
    fh.seek(table)
    sections = fh.read(40 * nsec)
    if len(sections) != 40 * nsec:
        return None
    extent = table + 40 * nsec
    for k in range(nsec):
        rsz, rptr = struct.unpack("<II", sections[k * 40 + 16:k * 40 + 24])
        if rsz:
            extent = max(extent, rptr + rsz)
    return extent if extent <= size else None

def exec_extent(path, size):
    # The end of what a structurally valid ELF, Mach-O or PE file's own headers describe
    # (segments, sections, load commands, the header tables), or None when the file is
    # not one. A magic number alone proves nothing: a script can start with one.
    with open(path, "rb") as fh:
        h = fh.read(64)
        try:
            if h[:4] == b"\x7fELF":
                return _elf_extent(fh, h, size)
            if h[:4] in (b"\xfe\xed\xfa\xce", b"\xfe\xed\xfa\xcf", b"\xce\xfa\xed\xfe", b"\xcf\xfa\xed\xfe"):
                return _macho_extent(fh, h, size)
            if h[:4] in (b"\xca\xfe\xba\xbe", b"\xbe\xba\xfe\xca"):
                return _fat_extent(fh, h, size)
            if h[:2] == b"MZ":
                return _pe_extent(fh, h, size)
        except (struct.error, ValueError, OverflowError):
            return None
    return None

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
    for path, st in walk_files(root):
        try:
            # A valid executable is skipped up to the end of what its headers describe
            # (gaia's own help text holds these words); whatever follows is scanned.
            start = exec_extent(path, st.st_size) or 0
            for buf in stream(path, OVERLAP, start):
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

# app-identity: what the app container can read must hold no admin certificate, and
# must hold a non-CA certificate that openssl verify accepts against a CA from the same
# places. "Admin" is decided as the daemon decides it (daemon/admin_auth.go): the
# Organizational Unit gaia-admin, or a Common Name in the daemon's
# tls.admin_common_names (file descriptor 4, one name per line). "Can read" is: every
# regular file, whatever its name, PEM or DER, in each bind source of the app service;
# every file or inline content of a Compose secret or config the app service uses; and
# PEM text in its environment. A depth, size or count limit that is hit is a failure of
# the id, never a silent skip. The config arrives on file descriptor 3.
PY_IDENTITY=''
IFS= read -r -d '' PY_IDENTITY <<'PYEOF' || true
import shutil, tempfile

PEM = re.compile(rb"-----BEGIN CERTIFICATE-----.*?-----END CERTIFICATE-----", re.S)
MAX_DEPTH = 16
MAX_FILES = 20000
MAX_BYTES = 8 << 20
LIMITS = []

def openssl(args, data=None):
    return subprocess.run(["openssl"] + args, input=data, stdin=None if data else subprocess.DEVNULL,
                          capture_output=True, timeout=30)

def one_file(path, label):
    try:
        st = os.stat(path)
    except OSError:
        if not os.path.islink(path):
            ERRORS[0] += 1
        return
    if not stat.S_ISREG(st.st_mode):
        return
    if st.st_size > MAX_BYTES:
        LIMITS.append("size limit (%d MiB): a file in %s was too large to inspect" % (MAX_BYTES >> 20, label))
        return
    try:
        with open(path, "rb") as fh:
            yield clean(os.path.basename(path)), fh.read()
    except OSError:
        ERRORS[0] += 1

def from_path(path, label):
    if os.path.isfile(path):
        yield from one_file(path, label)
    elif os.path.isdir(path):
        base = path.rstrip(os.sep).count(os.sep)
        count = 0
        for dp, dns, fns in os.walk(path, followlinks=False):
            if dp.count(os.sep) - base >= MAX_DEPTH:
                if dns:
                    LIMITS.append("directory depth limit (%d) hit under %s" % (MAX_DEPTH, label))
                dns[:] = []
            for fn in fns:
                count += 1
                if count > MAX_FILES:
                    LIMITS.append("file count limit (%d) hit in %s" % (MAX_FILES, label))
                    return
                yield from one_file(os.path.join(dp, fn), label)

def mount_items(doc, app):
    # (origin, bytes) for every readable file and inline value the app service gets.
    for src in bind_sources(app):
        yield from from_path(src, "a bind source")
    top = {"secrets": doc.get("secrets") or {}, "configs": doc.get("configs") or {}}
    for kind in ("secrets", "configs"):
        for ref in (app.get(kind) or []):
            name = ref.get("source") if isinstance(ref, dict) else ref
            ent = top[kind].get(name) if isinstance(name, str) else None
            if not isinstance(ent, dict):
                continue
            if isinstance(ent.get("file"), str):
                yield from from_path(ent["file"], "a Compose " + kind[:-1])
            if isinstance(ent.get("content"), str):
                yield clean("inline " + kind[:-1] + " " + str(name)), ent["content"].encode()
    env = app.get("environment")
    if isinstance(env, dict):
        for k, v in env.items():
            if isinstance(v, str) and "-----BEGIN" in v:
                yield clean("environment " + str(k)), v.encode()

def main():
    cfg = read_fd(3)
    cns = set(x.strip() for x in read_fd(4).decode("utf-8", "replace").splitlines() if x.strip())
    doc = json.loads(cfg) if cfg.strip() else {}
    app = (doc.get("services") or {}).get("app") if isinstance(doc, dict) else None
    if not isinstance(app, dict):
        print("no app service in the resolved config")
        return 1
    tmp = tempfile.mkdtemp(prefix="postcheck-id.")
    try:
        certs = []
        n = 0
        for origin, data in mount_items(doc, app):
            blocks = PEM.findall(data)
            if not blocks and data[:1] == b"\x30" and len(data) <= (1 << 20):
                r = openssl(["x509", "-inform", "DER", "-outform", "PEM"], data)
                if r.returncode == 0 and r.stdout:
                    blocks = [r.stdout]
            for block in blocks:
                n += 1
                out = os.path.join(tmp, "c%d.pem" % n)
                with open(out, "wb") as fh:
                    fh.write(block.strip() + b"\n")
                certs.append((out, origin))
        problems = list(LIMITS)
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
            ous = re.findall(r"(?:^|[,+])OU=([^,+]*)", subject)
            cn = re.findall(r"(?:^|[,+])CN=([^,+]*)", subject)
            if "gaia-admin" in [x.strip() for x in ous]:
                problems.append("an admin certificate (organizational unit gaia-admin) is readable by app (%s)" % origin)
            elif any(c.strip() in cns for c in cn):
                problems.append("an admin certificate (admin common name %s) is readable by app (%s)" % (clean(cn[0].strip()), origin))
            (cas if "CA:TRUE" in text else leaves).append(out)
        if not certs:
            problems.append("no certificate is readable by app")
        else:
            verified = False
            for leaf in leaves:
                for ca in cas:
                    if openssl(["verify", "-CAfile", ca, leaf]).returncode == 0:
                        verified = True
                        break
                if verified:
                    break
            if not verified:
                problems.append("no certificate without CA:TRUE readable by app verifies against a CA certificate readable with it (%d CA, %d other)" % (len(cas), len(leaves)))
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
scan_app_identity()       { run_py "$PY_IDENTITY" "$1" "$2" "${3-gaia_client}"; }  # <project> <config json> [admin common names, one per line]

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

# ----------------------------------------------------------- daemon-runtime ----
# Static text matching cannot see a quoted or indirect `gaia dev`, a flag set through
# an env file, or one added by an entrypoint script. So the RUNNING daemon container is
# inspected as well: what docker inspect says it was started with (Path, Args,
# Entrypoint, Cmd), every process in it (docker top: a host-side ps over the container's
# pids, which needs no tool inside the image), and its log for the unsafe-mode banner
# the daemon writes at start. The daemon refuses to start a database that was created
# in unsafe mode unless --unsafe is passed (checkUnsafeModeConsistency), and --ephemeral
# needs --unsafe, so a running daemon whose argv holds neither is a safe-mode daemon on a
# safe database; no status or doctor output exposes the mode, so none is invented.
# Fails when a gaia process runs the dev subcommand or any process carries --unsafe or
# --ephemeral, and when no gaia start process is found at all. File descriptor 3 holds
# the inspect lines (one JSON value each), 4 the docker top output, 5 the process table
# read from inside the container (below).
#
# A renamed binary or a shell wrapper must not hide a dev daemon (WR-23 limit narrowed at
# plan 03-30), so the processes are judged by what they ARE, not by their program name:
#   1. every process is examined. A process whose executable carries the gaia module path
#      (found by content, with grep on /proc/<pid>/exe) fails when `dev` is among its
#      arguments; any other process fails when `dev` is its first non-flag argument, and
#      the reason says the executable was not identified as gaia.
#   2. PID 1 must BE a gaia executable running `start`: a shell wrapper as the daemon's
#      entrypoint fails, unless it exec'd into the real binary.
#   3. a second `start`, or any other gaia process that is not a short read-only command
#      (status, doctor, version, help), fails: a listener started by a gaia binary.
# The table comes from `docker exec <daemon> sh -c ...` (readlink, grep and tr from the
# image's busybox or coreutils), because the host cannot read /proc of the container's
# pid namespace and docker top lists neither the executable nor in-container pids. If
# that table cannot be read, the id fails closed and says so: unreadable is never clean.
PY_RUNTIME=''
IFS= read -r -d '' PY_RUNTIME <<'PYEOF' || true
import json, os, re, sys

def words(text):
    return [w for w in re.split(r"[\s\"';&|()]+", text) if w]

def flat(value):
    if isinstance(value, list):
        out = []
        for v in value:
            out += words(str(v))
        return out
    if isinstance(value, str):
        return words(value)
    return []

def check(label, toks, found):
    for i, t in enumerate(toks):
        base = t.rsplit("/", 1)[-1]
        name = t.split("=", 1)[0]
        if name in ("--unsafe", "--ephemeral"):
            found.add("%s carries %s" % (label, name))
        if base == "gaia":
            rest = toks[i + 1:]
            if "dev" in rest:
                found.add("%s runs the gaia dev subcommand" % label)

SHORT_LIVED = ("status", "doctor", "version", "help")

def first_non_flag(args):
    for a in args:
        if not a.startswith("-"):
            return a
    return ""

def process_table(table, readable, found):
    # One row per process: pid TAB exe TAB signature TAB command line. The signature is 1
    # when the executable's own bytes hold the gaia module path.
    if not readable:
        found.add("the daemon container's processes could not be read from inside it (docker exec with sh, readlink and grep); not judged clean")
        return
    rows = []
    for line in table.splitlines():
        parts = line.split("\t", 3)
        if len(parts) < 4:
            continue
        pid, exe, sig, cmd = parts
        rows.append((pid.strip(), exe.strip(), sig.strip(), cmd.split()))
    if not rows:
        found.add("the daemon container's process table was empty")
        return
    starts = 0
    pid1 = None
    for pid, exe, sig, words in rows:
        if exe == "?" or sig == "?":
            found.add("the executable of process %s could not be read" % pid)
            continue
        if pid == "1":
            pid1 = (exe, sig, words)
        args = words[1:]
        name = exe.rsplit("/", 1)[-1] or exe
        if sig == "1":
            if "dev" in args:
                found.add("process %s (%s, a gaia binary) runs the dev subcommand" % (pid, name))
            if "start" in args:
                starts += 1
            elif pid != "1" and not any(a in SHORT_LIVED for a in args if not a.startswith("-")):
                found.add("process %s (%s, a gaia binary) is an extra gaia process running '%s'" % (pid, name, first_non_flag(args) or "no subcommand"))
        elif first_non_flag(args) == "dev":
            found.add("process %s (%s, not identified as a gaia binary) has dev as its first argument" % (pid, name))
    if pid1 is None:
        found.add("process table has no PID 1")
    else:
        exe, sig, words = pid1
        if sig != "1" or "start" not in words[1:]:
            found.add("PID 1 is %s, not a gaia binary running start (a wrapper must exec into gaia)" % exe)
    if starts > 1:
        found.add("more than one gaia daemon process (%d running start)" % starts)

def main():
    inspect = os.fdopen(3, "rb").read().decode("utf-8", "replace")
    top = os.fdopen(4, "rb").read().decode("utf-8", "replace")
    table = os.fdopen(5, "rb").read().decode("utf-8", "replace")
    found = set()
    process_table(table, sys.argv[1:2] == ["1"], found)
    vals = []
    for line in inspect.splitlines():
        line = line.strip()
        if not line:
            continue
        try:
            vals.append(flat(json.loads(line)))
        except ValueError:
            found.add("docker inspect output could not be read")
    vals += [[]] * (4 - len(vals))
    check("docker inspect (Path and Args)", vals[0] + vals[1], found)
    check("docker inspect (Entrypoint and Cmd)", vals[2] + vals[3], found)
    started = False
    rows = top.splitlines()[1:]
    for row in rows:
        toks = words(row.strip())
        toks = toks[1:] if toks and toks[0].isdigit() else toks
        check("a running process", toks, found)
        for i, t in enumerate(toks):
            if t.rsplit("/", 1)[-1] == "gaia" and "start" in toks[i + 1:]:
                started = True
    if not rows:
        found.add("docker top listed no process")
    elif not started:
        found.add("no gaia start process is running in the daemon container")
    for f in sorted(found):
        print(f)
    return 1 if found else 0

try:
    sys.exit(main())
except SystemExit:
    raise
except Exception:
    print("internal error in the scan")
    sys.exit(2)
PYEOF

# PROC_TABLE_SH runs inside the daemon container. It skips its own shell, and a process
# that vanished between listing and reading (a transient health check) is not a row.
PROC_TABLE_SH='for p in /proc/[0-9]*; do
  pid=${p#/proc/}
  [ "$pid" = "$$" ] && continue
  exe=$(readlink "$p/exe" 2>/dev/null)
  if [ -z "$exe" ]; then
    [ -e "$p" ] && printf "%s\t?\t?\t\n" "$pid"
    continue
  fi
  if grep -qa "stain-win/gaia/apps/gaia/daemon" "$p/exe" 2>/dev/null; then sig=1; else sig=0; fi
  printf "%s\t%s\t%s\t%s\n" "$pid" "$exe" "$sig" "$(tr "\000" " " < "$p/cmdline" 2>/dev/null)"
done'

# check_daemon_runtime: the id for the running daemon container.
check_daemon_runtime() {
  local insp top out rc=0
  if [ -z "$DAEMON_ID" ]; then bad daemon-runtime "no container of the project runs gaia start"; return; fi
  insp=$(limit 30 docker inspect -f '{{json .Path}}{{"\n"}}{{json .Args}}{{"\n"}}{{json .Config.Entrypoint}}{{"\n"}}{{json .Config.Cmd}}' "$DAEMON_ID" 2>/dev/null) || insp=""
  top=$(limit 30 docker top "$DAEMON_ID" -eo pid,args 2>/dev/null) || top=""
  local ptab="" pok=0
  ptab=$(limit 60 docker exec "$DAEMON_ID" sh -c "$PROC_TABLE_SH" 2>/dev/null) && [ -n "$ptab" ] && pok=1
  out=$(python3 -I -c "$PY_RUNTIME" "$pok" 3< <(printf '%s' "$insp") 4< <(printf '%s' "$top") 5< <(printf '%s' "$ptab") 2>/dev/null) || rc=$?
  if [ "$rc" -eq 0 ] && limit 30 docker logs --tail 5000 "$DAEMON_ID" 2>&1 | LC_ALL=C grep -aqF 'UNSAFE LOCAL DEV MODE'; then
    out="the daemon's log holds the unsafe-mode start banner"; rc=1
  fi
  report_scan daemon-runtime "$rc" "$out"
}

# ------------------------------------------------------ the daemon's admin list ----
# The daemon authorizes an admin by the gaia-admin organizational unit or by a Common
# Name in tls.admin_common_names (daemon/admin_auth.go). The list lives in the daemon's
# config file, which is read out of the running container with docker cp (no tool needed
# in the image). Reads stdin (the tar stream) and prints the names one per line; a key
# that is absent leaves the daemon's default list, gaia_client.
PY_ADMIN_NAMES=''
IFS= read -r -d '' PY_ADMIN_NAMES <<'PYEOF' || true
import re, sys, tarfile

def names(text):
    lines = text.splitlines()
    in_tls = False
    for i, line in enumerate(lines):
        if re.match(r"^tls\s*:", line):
            in_tls = True
            continue
        if in_tls and re.match(r"^[^\s#]", line):
            in_tls = False
        if not in_tls:
            continue
        m = re.match(r"^\s+admin_common_names\s*:\s*(.*)$", line)
        if not m:
            continue
        rest = m.group(1).split("#")[0].strip()
        if rest.startswith("["):
            return [x.strip().strip("'\"") for x in rest.strip("[]").split(",") if x.strip()]
        out = []
        for nxt in lines[i + 1:]:
            mm = re.match(r"^\s*-\s*(.+?)\s*(#.*)?$", nxt)
            if mm:
                out.append(mm.group(1).strip("'\""))
            elif nxt.strip() and not nxt.strip().startswith("#"):
                break
        return out
    return ["gaia_client"]

try:
    tf = tarfile.open(fileobj=sys.stdin.buffer, mode="r|*")
    for member in tf:
        if member.isfile() and member.size <= (1 << 20):
            text = tf.extractfile(member).read().decode("utf-8", "replace")
            print("\n".join(names(text)))
            sys.exit(0)
    sys.exit(3)
except SystemExit:
    raise
except Exception:
    sys.exit(2)
PYEOF

PY_CONFIG_PATH=''
IFS= read -r -d '' PY_CONFIG_PATH <<'PYEOF' || true
import json, sys
try:
    for ent in json.load(sys.stdin):
        if ent.get("id") == "config_file":
            print(ent["path"] if ent.get("exists") else "")
            sys.exit(0)
except SystemExit:
    raise
except Exception:
    pass
sys.exit(2)
PYEOF

# daemon_admin_cns: sets ADMIN_CNS (one name per line) from the running daemon, or
# ADMIN_CNS_ERR when it cannot be read. No config file: the daemon's default list.
ADMIN_CNS=""
ADMIN_CNS_ERR=""
daemon_admin_cns() {
  local path
  ADMIN_CNS=""
  ADMIN_CNS_ERR=""
  if [ -z "$DAEMON_ID" ]; then ADMIN_CNS_ERR="no daemon container to read the admin common names from"; return; fi
  path=$(limit 30 docker exec "$DAEMON_ID" gaia config paths --json 2>/dev/null | python3 -I -c "$PY_CONFIG_PATH" 2>/dev/null) \
    || { ADMIN_CNS_ERR="cannot read the daemon's admin common names (gaia config paths failed in the daemon container)"; return; }
  if [ -z "$path" ]; then ADMIN_CNS="gaia_client"; return; fi
  ADMIN_CNS=$(limit 60 docker cp "$DAEMON_ID:$path" - 2>/dev/null | python3 -I -c "$PY_ADMIN_NAMES" 2>/dev/null) \
    || { ADMIN_CNS=""; ADMIN_CNS_ERR="cannot read the daemon's admin common names (its config file could not be copied out of the daemon container)"; return; }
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
  fi
  FIXTURE_LITERAL=""

  find_daemon
  if [ -n "$CONFIG_JSON" ]; then
    # app-identity decides "admin" as the daemon does, so it needs the daemon's own list.
    daemon_admin_cns
    if [ -n "$ADMIN_CNS_ERR" ]; then
      bad app-identity "$ADMIN_CNS_ERR"
    else
      run_scan app-identity scan_app_identity "$PROJECT" "$CONFIG_JSON" "$ADMIN_CNS"
    fi
  fi
  check_daemon_runtime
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
