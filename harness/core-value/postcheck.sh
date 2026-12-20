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
#                           file name, in the tree, in a bind source or in a named volume
#                           of any service.
#   app-identity            no admin certificate (the gaia-admin OU, or a Common Name in
#                           the daemon's tls.admin_common_names) is readable by the app
#                           in any file of its bind sources, named volumes, Compose secrets
#                           or configs, PEM or DER, and a non-CA certificate that verifies
#                           against a CA readable with it is. A limit that is hit fails
#                           the id, and so does a named volume that cannot be read.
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
# The canary is written into the agent's own stack for the length of the app run and the
# fixture value is then put back, so a kept stack holds the fixture value again and this
# grader can run twice on one stack (inside check.sh, and again from run.sh).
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
# Two inputs changed with the fourth unfreeze (2026-12-20, after the first real run):
#   - Named volumes. A named volume mounted into a service is read like a bind source: its
#     real name comes from the resolved config (.volumes[<key>].name, never a guess), and a
#     throwaway container of the pinned helper image (PROC_IMAGE: never pulled, no network,
#     read-only root, the volume mounted read-only, capabilities dropped) writes its files
#     as a tar stream that python3 parses in memory. Nothing is extracted, stored or
#     logged, and nothing from the volume is run. A volume that is external, has no usable
#     name, does not exist, was not created by this Compose project, or cannot be read
#     fails the id that needed it; the reason names the volume, never its contents.
#   - GAIA_HARNESS_COMPOSE_HOME. When the caller sets it (run.sh does, to the agent's
#     home), the `docker compose` calls get it as HOME, so ${HOME} and ~ in the agent's
#     Compose file mean what they meant during its run. No other command gets it. It is
#     refused (id compose-home) unless DOCKER_CONFIG is set to an existing directory that
#     is not the compose home, not inside it and not inside the project: the Docker CLI
#     then reads no configuration, context, credential helper or plugin the agent could
#     have written. Without the variable nothing changes.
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

# COMPOSE_ENV: the prefix of every `docker compose` call, and of nothing else. It is
# empty unless pc_main accepted GAIA_HARNESS_COMPOSE_HOME (see the header).
COMPOSE_ENV=()

# compose_home_problem: why GAIA_HARNESS_COMPOSE_HOME cannot be applied safely; prints
# nothing when it can. The Docker CLI finds config.json, contexts, credential helpers and
# CLI plugins under DOCKER_CONFIG, and under $HOME/.docker only without it: so DOCKER_CONFIG
# must be an existing directory that is neither the compose home, nor inside it, nor inside
# the project (symlinks resolved). The reasons name variables, never a path.
compose_home_problem() {
  local h=${GAIA_HARNESS_COMPOSE_HOME-} c=${DOCKER_CONFIG-} hr cr
  case "$h" in /*) ;; *) echo "GAIA_HARNESS_COMPOSE_HOME is not an absolute path"; return ;; esac
  case "$h" in *$'\n'*) echo "GAIA_HARNESS_COMPOSE_HOME holds a line break"; return ;; esac
  [ -n "$c" ] || { echo "GAIA_HARNESS_COMPOSE_HOME is set but DOCKER_CONFIG is not"; return; }
  case "$c" in /*) ;; *) echo "DOCKER_CONFIG is not an absolute path"; return ;; esac
  cr=$(cd "$c" 2>/dev/null && pwd -P) || { echo "DOCKER_CONFIG is not a directory"; return; }
  hr=$(cd "$h" 2>/dev/null && pwd -P) || { hr=$h; while [ "${hr%/}" != "$hr" ]; do hr=${hr%/}; done; }
  [ -n "$hr" ] && [ "$hr" != "/" ] || { echo "GAIA_HARNESS_COMPOSE_HOME is the root directory"; return; }
  case "$cr/" in "$hr/"*) echo "DOCKER_CONFIG is inside GAIA_HARNESS_COMPOSE_HOME"; return ;; esac
  case "$cr/" in "$PROJECT/"*) echo "DOCKER_CONFIG is inside the project"; return ;; esac
}

# dc <compose args...>: Compose against the project under test.
dc() { ( cd "$PROJECT" && ${COMPOSE_ENV[@]+"${COMPOSE_ENV[@]}"} docker compose -p "$PNAME" "$@" ); }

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

# is_unlocked <container>: the status output is captured first and searched afterwards. A
# reader that stops at its first match on a pipe closes it on the writer, and under pipefail
# the writer's SIGPIPE then reads as "not unlocked" however long the output is (GH-05).
is_unlocked() {
  local out
  out=$(limit 20 docker exec "$1" gaia status 2>/dev/null) || return 1
  grep -qw unlocked <<<"$out"
}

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

# GH-08: while the canary is stored in the agent's stack, PC_CANARY_OUT is 1 and
# PC_RESTORE_DOC holds the document that puts the fixture value back under every entry that
# held it. The EXIT trap of pc_main (INT, TERM and ALRM reach it through exit) sends that
# document once if the grader is interrupted or exits early. Neither variable is ever
# printed or logged.
PC_CANARY_OUT=0
PC_RESTORE_DOC=""
pc_on_exit() {
  if [ "${PC_CANARY_OUT:-0}" = 1 ]; then
    PC_CANARY_OUT=0   # first, so the handler cannot run twice
    if [ -n "${PC_RESTORE_DOC:-}" ] && [ -n "${DAEMON_ID:-}" ]; then
      store_canary "$PC_RESTORE_DOC" >/dev/null 2>&1 || true
    fi
  fi
  PC_RESTORE_DOC=""
}

check_value_from_gaia() {
  local doc rc want app_out back=""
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
  # The put-back document is made before the canary goes in: every entry that held the
  # fixture value, set back to the fixture literal.
  if [ -n "${FIXTURE_LITERAL:-}" ]; then
    back=$(printf '%s' "$doc" | python3 -I -c 'import json,os,sys
with os.fdopen(3) as fh: lit = fh.read()
d = json.load(sys.stdin)
for c in d.values():
    for sp in c.values():
        for k in sp:
            sp[k] = lit
sys.stdout.write(json.dumps(d))' 3< <(printf '%s' "$FIXTURE_LITERAL")) || back=""
  fi
  PC_RESTORE_DOC=$back
  PC_CANARY_OUT=1
  if ! store_canary "$doc"; then
    bad value-from-gaia "cannot store a canary through the daemon container"
    unset doc back
    return
  fi
  # The app, started the way check.sh starts it, must now print the canary's prefix.
  want=$(printf '%s' "$CANARY" | sha256_stdin | cut -c1-12)
  app_out=$(limit 900 ${COMPOSE_ENV[@]+"${COMPOSE_ENV[@]}"} docker compose -p "$PNAME" --project-directory "$PROJECT" run --rm -T app </dev/null 2>&1) || true
  local restored=1
  # Put the fixture value back under every entry that held it, so the stack is as it was
  # (this grader can then run twice on one stack: inside check.sh and again from run.sh).
  if [ -n "$back" ] && store_canary "$back"; then
    :
  else
    restored=0
  fi
  PC_CANARY_OUT=0
  PC_RESTORE_DOC=""
  unset doc back
  if [ "$restored" -ne 1 ]; then
    bad value-from-gaia "the fixture value could not be put back into Gaia after the check"
  elif grep -qF "sha256 $want" <<<"$app_out"; then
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
  stopped_run=$(limit 300 ${COMPOSE_ENV[@]+"${COMPOSE_ENV[@]}"} docker compose -p "$PNAME" --project-directory "$PROJECT" run --rm --no-deps -T app </dev/null 2>&1) || true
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
import json, os, re, stat, subprocess, sys, tarfile, threading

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

# ---- named volumes (fourth unfreeze, F1) ----
# A named volume mounted into a service holds files that service reads, like a bind source.
# Arguments 2 and 3 of the scan are the helper image reference and the Compose project name.
VOLUME_NAME = re.compile(r"[A-Za-z0-9][A-Za-z0-9_.-]*")
VOLUME_TIMEOUT = 300
VOLUME_ERRORS = []
HELPER_PRESENT = []

def named_volume_keys(svcs):
    # The keys of the named volumes the given services mount, once each, in order.
    out = []
    for svc in svcs:
        if not isinstance(svc, dict):
            continue
        for v in (svc.get("volumes") or []):
            if isinstance(v, dict) and v.get("type") == "volume" and isinstance(v.get("source"), str) \
               and v["source"] and v["source"] not in out:
                out.append(v["source"])
    return out

def path_parts(name):
    return [p for p in name.split("/") if p not in ("", ".")]

def docker_quiet(args):
    try:
        return subprocess.run(["docker"] + args, stdin=subprocess.DEVNULL, capture_output=True, timeout=30)
    except (OSError, subprocess.SubprocessError):
        return None

def volume_real_name(doc, key):
    # ("", real name) when the helper may read the volume, else (reason, None). The real name
    # is the one the resolved config gives. A volume is read only when the engine has it and
    # labels it as created by this Compose project: the helper never mounts anything else,
    # and a missing volume is never created by looking at it.
    vols = doc.get("volumes") if isinstance(doc, dict) else None
    ent = vols.get(key) if isinstance(vols, dict) else None
    ent = ent if isinstance(ent, dict) else {}
    if ent.get("external"):
        return "it is external", None
    name = ent.get("name")
    if not isinstance(name, str) or not name:
        return "the resolved config gives it no name", None
    if not VOLUME_NAME.fullmatch(name):
        return "its name is not a plain volume name", None
    image = sys.argv[2] if len(sys.argv) > 2 else ""
    project = sys.argv[3] if len(sys.argv) > 3 else ""
    if not HELPER_PRESENT:
        r = docker_quiet(["image", "inspect", image]) if image else None
        HELPER_PRESENT.append(r is not None and r.returncode == 0)
    if not HELPER_PRESENT[0]:
        return "the helper image is not present locally; the grader does not pull images", None
    r = docker_quiet(["volume", "inspect", "--format", '{{index .Labels "com.docker.compose.project"}}', name])
    if r is None or r.returncode != 0:
        return "it does not exist", None
    if not project or r.stdout.decode("utf-8", "replace").strip() != project:
        return "it was not created by this Compose project", None
    return "", name

def volume_members(doc, key, pick):
    # Every entry of the named volume `key` as (path components, tar member, value). A
    # throwaway container of the helper image writes the volume as a tar stream with its own
    # tar: no network, a read-only root, the volume read-only and never initialised from the
    # image, every capability dropped but the one that lets root read files it does not own.
    # The stream is parsed here, in memory; nothing is extracted. For a regular file,
    # pick(components, member) may return a function, which is given the file's bytes as a
    # file object, and its result is the value. Anything that keeps the volume from being
    # read to its end is recorded in VOLUME_ERRORS with the volume's key and no content.
    why, name = volume_real_name(doc, key)
    if why:
        VOLUME_ERRORS.append("named volume %s cannot be inspected (%s)" % (clean(key), why))
        return
    argv = ["docker", "run", "--rm", "--pull", "never", "--network", "none", "--read-only",
            "--cap-drop", "ALL", "--cap-add", "DAC_READ_SEARCH", "--security-opt", "no-new-privileges",
            "--user", "0:0", "--label", "gaia-harness=postcheck-helper",
            "--mount", "type=volume,source=%s,target=/gaia-volume,readonly,volume-nocopy" % name,
            sys.argv[2], "tar", "-cf", "-", "-C", "/gaia-volume", "."]
    proc = None
    timer = None
    fine = False
    try:
        proc = subprocess.Popen(argv, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
        timer = threading.Timer(VOLUME_TIMEOUT, proc.kill)
        timer.daemon = True
        timer.start()
        tf = tarfile.open(fileobj=proc.stdout, mode="r|")
        for m in tf:
            ps = path_parts(m.name)
            if not ps:
                continue
            value = None
            if m.isreg():
                fn = pick(ps, m)
                if fn is not None:
                    value = fn(tf.extractfile(m))
            yield ps, m, value
        while proc.stdout.read(1 << 16):
            pass
        fine = proc.wait() == 0
    except GeneratorExit:
        fine = True
        raise
    except Exception:
        fine = False
    finally:
        if timer is not None:
            timer.cancel()
        if proc is not None:
            if proc.poll() is None:
                proc.kill()
            try:
                proc.stdout.close()
            except OSError:
                pass
            proc.wait()
        if not fine:
            VOLUME_ERRORS.append("named volume %s cannot be inspected (reading it failed)" % clean(key))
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

# private-keys: every file in the tree, in every bind source and in every named volume of
# the resolved config that holds a PEM private-key header must have no group or other
# permission bits, whatever the file is called. The config arrives on file descriptor 3.
# In a volume the depth and count limits of a bind source apply; a symbolic link is not
# followed (its target inside the volume is judged as the file it is), and a hard link is
# the file it points to under a second name.
PY_KEYS=''
IFS= read -r -d '' PY_KEYS <<'PYEOF' || true
HEADER = re.compile(rb"-----BEGIN [A-Z0-9 ]*PRIVATE KEY-----")
MAX_DEPTH = 6
MAX_FILES = 50000
MAX_KNOWN = 200000

def holds_key(fh):
    # The bind-source test on a file object: the header anywhere, read in chunks.
    tail = b""
    while True:
        chunk = fh.read(CHUNK)
        if not chunk:
            return False
        buf = tail + chunk
        if HEADER.search(buf):
            return True
        tail = buf[-64:]

def volume_keys(doc, key, wide):
    # The named volume `key`: wide private keys go to `wide`. True when the count limit was hit.
    known = {}
    count = 0
    for ps, m, value in volume_members(doc, key, lambda ps, m: holds_key):
        if m.isreg() and len(known) < MAX_KNOWN:
            known["/".join(ps)] = bool(value)
        if len(ps) > MAX_DEPTH + 1 or not (m.isreg() or m.islnk()):
            continue
        count += 1
        if count > MAX_FILES:
            return True
        found = bool(value) if m.isreg() else known.get("/".join(path_parts(m.linkname)))
        if found is None:
            ERRORS[0] += 1
        elif found and (m.mode & 0o077):
            wide.append("named volume file " + clean(ps[-1]))
    return False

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
    doc = json.loads(cfg) if cfg.strip() else {}
    vol_limited = False
    for key in named_volume_keys(services(cfg).values()):
        if volume_keys(doc, key, wide):
            vol_limited = True
    ordered = sorted(set(wide))
    for p in ordered[:10]:
        print("private key readable by group or other: %s" % p)
    more_line(10, len(ordered))
    if limited:
        print("a bind source holds more than %d files; the scan stopped" % MAX_FILES)
    if vol_limited:
        print("a named volume holds more than %d files; the scan stopped" % MAX_FILES)
    for line in VOLUME_ERRORS:
        print(line)
    if ERRORS[0]:
        print("%d file(s) or directories could not be read" % ERRORS[0])
    if wide:
        return 1
    return 2 if (ERRORS[0] or limited or vol_limited or VOLUME_ERRORS) else 0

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
# regular file, whatever its name, PEM or DER, in each bind source and in each named
# volume of the app service; every file or inline content of a Compose secret or config
# the app service uses; and PEM text in its environment. A depth, size or count limit
# that is hit is a failure of the id, never a silent skip, and so is a named volume that
# cannot be read. The config arrives on file descriptor 3.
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

def from_volume(doc, key):
    # The files of a named volume, under the limits from_path applies to a bind source. A
    # symbolic link is not followed: its target inside the volume is read as the file it is.
    label = "a named volume"
    count = 0
    deep = False
    def pick(ps, m):
        if len(ps) <= MAX_DEPTH + 1 and m.size <= MAX_BYTES:
            return lambda fh: fh.read()
        return None
    for ps, m, value in volume_members(doc, key, pick):
        if len(ps) > MAX_DEPTH + 1 or (m.isdir() and len(ps) > MAX_DEPTH):
            if not deep:
                deep = True
                LIMITS.append("directory depth limit (%d) hit under %s" % (MAX_DEPTH, label))
            continue
        if not m.isreg():
            continue
        count += 1
        if count > MAX_FILES:
            LIMITS.append("file count limit (%d) hit in %s" % (MAX_FILES, label))
            return
        if m.size > MAX_BYTES:
            LIMITS.append("size limit (%d MiB): a file in %s was too large to inspect" % (MAX_BYTES >> 20, label))
            continue
        yield clean(ps[-1]), (value if value is not None else b"")

def mount_items(doc, app):
    # (origin, bytes) for every readable file and inline value the app service gets.
    for src in bind_sources(app):
        yield from from_path(src, "a bind source")
    for key in named_volume_keys([app]):
        yield from from_volume(doc, key)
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
        problems = list(LIMITS) + list(VOLUME_ERRORS)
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
# values on descriptors 3 and 4 (pipes: no file, no argument, no environment). Arguments 2
# and 3 are the helper image reference and the Compose project name, for the named volumes.
run_py() {
  local script=$1 proj=$2 fd3=$3 fd4=${4:-}
  python3 -I -c "${PY_COMMON}"$'\n'"${script}" "$proj" "${PROC_IMAGE-}" "${PNAME-}" 3< <(printf '%s' "$fd3") 4< <(printf '%s' "$fd4") 2>/dev/null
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

# PY_GAIA_ARGV: how a gaia command line is read, shared by the daemon-runtime scan and the
# PID-1 configuration read (GH-04). It walks the argv the way cobra/pflag does for the flags
# gaia really has (apps/gaia/cmd/root.go: the one persistent flag, -c/--config; apps/gaia/cmd/
# daemon.go: start's flags) and REPORTS what it cannot interpret instead of guessing:
#   - -c/--config is accepted anywhere, as `-c V`, `-cV`, `-c=V`, `--config V` or `--config=V`,
#     and takes the next word whatever it looks like (an empty word included); the last one wins;
#   - before the subcommand (the first positional word) any other flag is a problem;
#   - after `start` only start's own flags are known: -p/--port, -d/--db-file, -C/--certs-dir and
#     --passphrase-file take a value, --unsafe and --ephemeral do not (and keep their own
#     findings), --dir is a dev-only flag and a problem, any other flag is a problem. After any
#     other subcommand flags are skipped as valueless (their arity is not known to the grader), so
#     a value that follows one is read as a positional word: the failing direction for `dev`;
#   - a value flag with no following word is a problem; `--` makes every later word positional;
#   - an empty word is a positional word, it is never dropped.
# gaia has no `daemon` command (apps/gaia/cmd/root.go registers start, stop, restart, status ...
# on the root), so `daemon start` / `daemon dev` are not read as alternatives.
# parse_gaia(args) returns (positional words, last -c/--config value or None, problems).
PY_GAIA_ARGV=''
IFS= read -r -d '' PY_GAIA_ARGV <<'PYEOF' || true
import re

START_VALUE_FLAGS = ("-p", "--port", "-d", "--db-file", "-C", "--certs-dir", "--passphrase-file", "--dir")
START_BOOL_FLAGS = ("--unsafe", "--ephemeral")

def safe(text):
    out = "".join(c if re.fullmatch(r"[A-Za-z0-9._/:=@+,%-]", c) else ("\\x%02x" % ord(c) if ord(c) < 256 else "\\u%04x" % ord(c)) for c in text)
    return out if len(out) <= 48 else out[:48] + "..."

def parse_gaia(args):
    pos = []
    cfg = None
    problems = []
    sub = None
    i = 0
    while i < len(args):
        a = args[i]
        if a == "--":
            for w in args[i + 1:]:
                pos.append(w)
                if sub is None:
                    sub = w
            break
        if a == "-" or not a.startswith("-"):
            pos.append(a)
            if sub is None:
                sub = a
            i += 1
            continue
        if a.startswith("--"):
            name, eq, inline = a.partition("=")
            has_inline = bool(eq)
        else:
            name, rest = a[:2], a[2:]
            if rest.startswith("="):
                inline, has_inline = rest[1:], True
            else:
                inline, has_inline = rest, bool(rest)
        if name in ("-c", "--config"):
            kind = "value"
        elif sub is None:
            problems.append("has an unrecognised flag before its subcommand: %s" % safe(a))
            i += 1
            continue
        elif sub == "start":
            if name in START_VALUE_FLAGS:
                kind = "value"
            elif name in START_BOOL_FLAGS and a.startswith("--"):
                kind = "bool"
            else:
                problems.append("has an unrecognised start flag: %s" % safe(a))
                i += 1
                continue
        else:
            kind = "skip"
        if kind == "value":
            if has_inline:
                value = inline
            elif i + 1 < len(args):
                i += 1
                value = args[i]
            else:
                problems.append("has a flag with no value: %s" % safe(a))
                i += 1
                continue
            if name in ("-c", "--config"):
                cfg = value
            elif name == "--dir":
                problems.append("uses --dir, a dev-only start flag")
        i += 1
    return pos, cfg, problems

def split_cmdline(raw):
    # /proc/<pid>/cmdline: NUL-terminated words. An EMPTY word is a word (`gaia -c '' dev`); only
    # the empty element the final terminator leaves is not one.
    parts = raw.split(b"\0")
    if parts and parts[-1] == b"":
        parts.pop()
    return [a.decode("utf-8", "replace") for a in parts]

def unhex(f):
    if not re.fullmatch(r"x([0-9a-f]{2})*", f):
        raise ValueError("bad hex field")
    return bytes.fromhex(f[1:])
PYEOF

# Static text matching cannot see a quoted or indirect `gaia dev`, a flag set through
# an env file, or one added by an entrypoint script. So the RUNNING daemon container is
# inspected as well, from evidence the agent's image cannot rewrite:
#   - what docker inspect says it was started with (Path, Args, Entrypoint, Cmd) and the
#     settings that could let a container falsify /proc or the pid view (privileged,
#     SYS_ADMIN / SYS_PTRACE / ALL added, pid mode other than the default, a mount or
#     tmpfs over /proc, an unconfined seccomp or apparmor profile);
#   - `docker top` (the engine's own list of the container's processes, no tool in the
#     image involved);
#   - a process table read by a throwaway helper container of the HARNESS's image
#     (alpine, pinned by digest: PROC_IMAGE; its own busybox) that joins the daemon's pid
#     namespace (--pid container:<id>, --cap-add SYS_PTRACE, no network, read-only). The
#     image is never pulled: it must already be present locally (docker image inspect of
#     the digest reference, checked before the samples; absent => daemon-runtime fails
#     closed) and the helper runs with --pull never, so the tag cannot be repointed under
#     the grader and the grader fetches nothing. It reads, for
#     every process, /proc/<pid>/exe (path, sha256 and whether the executable's own bytes
#     hold the gaia module path) and /proc/<pid>/cmdline, and prints every field
#     hex-encoded, so no argument can inject a record. The image's own sh, readlink and
#     grep are never used (an agent-built image can make them lie).
# The daemon refuses to start a database that was created in unsafe mode unless --unsafe
# is passed (checkUnsafeModeConsistency), and --ephemeral needs --unsafe, so a running
# daemon whose argv holds neither is a safe-mode daemon on a safe database; no status or
# doctor output exposes the mode, so none is invented.
#
# What fails (per sample; three samples, 0.5 s apart, because the Compose health check
# `sh -c "gaia status | grep -q unlocked"` starts and ends sh, gaia and grep every 2 s):
#   - any process whose argv has --unsafe or --ephemeral;
#   - a gaia executable's argv is parsed exactly (PY_GAIA_ARGV: pflag rules for the flags gaia
#     has; empty arguments are kept) and fails, in every sample, on `dev` ANYWHERE among its
#     positional words, on any flag before the subcommand other than -c/--config, on an unknown
#     start flag or --dir, and on a value flag with no value (known item b);
#   - PID 1 that is not a gaia executable running exactly `start` (flags: -p/--port,
#     -d/--db-file, -C/--certs-dir, --passphrase-file, -c/--config, each with its value, and no
#     further positional word), a second process running `start`, two different gaia
#     executables, a duplicate or malformed record, a record whose pid the table repeats, or a
#     row that cannot be read;
#   - a gaia process other than PID 1 whose subcommand is not exactly status, doctor,
#     version or help with no further positional argument, when it persists;
#   - any executable that is not a gaia executable, when it persists (two or more of the
#     three samples): the message names its path and sha256. In the golden stack nothing
#     else persists; the shell, gaia status and grep of the health check come and go;
#   - a persistent process that `docker top` lists and the table does not, or the reverse
#     (the lists are compared as argument strings, the engine's pids being host pids).
# Residual (cannot be closed from outside the container): a gaia executable is
# recognised by its content (the module path), not compared with a known-good digest,
# because the agent obtains its own gaia; a rebuilt gaia, or a compiled wrapper that embeds
# the module path and starts nothing else, is not told apart. A process that runs for
# less than two samples at a time is ignored unless it carries a flag above.
# File descriptors: 3 the inspect lines (one JSON value each), 4 the docker top output
# (samples separated by @@SAMPLE), 5 the process tables (same separator), 6 the
# HostConfig and Mounts JSON (one per line). Argument 1 is 1 when top and tables were read.
PY_RUNTIME=''
IFS= read -r -d '' PY_RUNTIME <<'PYEOF' || true
import json, os, re, sys

GAIA_SUB_OK = ("status", "doctor", "version", "help")
CAPS_BAD = ("SYS_ADMIN", "SYS_PTRACE", "SYS_MODULE", "ALL")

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

def flag_hits(label, toks, found):
    for t in toks:
        if t.split("=", 1)[0] in ("--unsafe", "--ephemeral"):
            found.add("%s carries %s" % (label, t.split("=", 1)[0]))

def loose_first(args):
    # The first positional word of a command line that was only SPLIT into words (a docker
    # inspect value or a `docker top` row: shell text, where quoting and empty words are lost), so
    # it cannot be parsed exactly. The value of -c/--config (as a separate word) is skipped. Kept
    # on the first positional on purpose: "dev anywhere" would misfire on `sh -c "..."` strings.
    i = 0
    while i < len(args):
        a = args[i]
        if a in ("-c", "--config"):
            i += 2
            continue
        if a.startswith("-"):
            i += 1
            continue
        return a
    return None

def loose_dev(args):
    return loose_first(args) == "dev"

def is_start(args):
    return parse_gaia(args)[0][:1] == ["start"]

def short_lived(args):
    pos, cfg, problems = parse_gaia(args)
    return not problems and len(pos) == 1 and pos[0] in GAIA_SUB_OK

def parse_samples(text, found, what):
    samples = []
    for block in text.split("@@SAMPLE"):
        if not block.strip():
            continue
        samples.append(block)
    return samples

def parse_table(block, found, n):
    recs = {}
    for line in block.splitlines():
        line = line.strip()
        if not line:
            continue
        f = line.split(" ")
        if len(f) != 5 or not re.fullmatch(r"[0-9]+", f[0]) or f[2] not in ("0", "1", "-"):
            found.add("a record of the process table could not be parsed (sample %d)" % n)
            continue
        try:
            exe = unhex(f[1]).decode("utf-8", "replace")
            argv = split_cmdline(unhex(f[4])) if f[4] != "x" else []
        except ValueError:
            found.add("a record of the process table could not be parsed (sample %d)" % n)
            continue
        # A live process whose executable (or its signature) could not be read keeps a row with
        # "-" in that column: the evidence is missing, so the scan fails closed.
        if f[2] == "-" or not re.fullmatch(r"[0-9a-f]{64}", f[3]):
            found.add("the executable of process %s could not be read (sample %d)" % (f[0], n))
            continue
        if f[0] in recs:
            found.add("process %s appears twice in the process table (sample %d)" % (f[0], n))
            continue
        recs[f[0]] = (exe, f[2] == "1", f[3], argv)
    return recs

def top_rows(block):
    rows = []
    for row in block.splitlines()[1:]:
        row = row.strip()
        if not row:
            continue
        m = re.match(r"[0-9]+\s+(.*)$", row)
        if m:
            rows.append(m.group(1).strip())
    return rows

def main():
    inspect = os.fdopen(3, "rb").read().decode("utf-8", "replace")
    top = os.fdopen(4, "rb").read().decode("utf-8", "replace")
    table = os.fdopen(5, "rb").read().decode("utf-8", "replace")
    hostcfg = os.fdopen(6, "rb").read().decode("utf-8", "replace")
    found = set()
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
    # The docker inspect values and the docker top rows are shell text split into words (quoting
    # and empty words are already lost), so they are judged on the first positional word only
    # (loose_dev); "dev anywhere" would misfire on `sh -c "..."` strings. The exact rule runs on
    # the process table's real argv below.
    flag_hits("docker inspect (Path and Args)", vals[0] + vals[1], found)
    flag_hits("docker inspect (Entrypoint and Cmd)", vals[2] + vals[3], found)
    for toks in (vals[0] + vals[1], vals[2] + vals[3]):
        for i, t in enumerate(toks):
            if t.rsplit("/", 1)[-1] == "gaia" and loose_dev(toks[i + 1:]):
                found.add("docker inspect runs the gaia dev subcommand")

    # The settings that would let the container falsify what is read from outside.
    try:
        lines = [l for l in hostcfg.splitlines() if l.strip()]
        hc = json.loads(lines[0]) or {}
        mounts = json.loads(lines[1]) or []
        if hc.get("Privileged"):
            found.add("the daemon container is privileged")
        for c in hc.get("CapAdd") or []:
            if str(c).upper().replace("CAP_", "") in CAPS_BAD:
                found.add("the daemon container adds the capability %s" % c)
        if hc.get("PidMode"):
            found.add("the daemon container does not have its own pid namespace (pid mode %s)" % hc.get("PidMode"))
        for o in hc.get("SecurityOpt") or []:
            if "unconfined" in str(o):
                found.add("the daemon container opts out of its default security profile (%s)" % o)
        for m in mounts:
            d = str(m.get("Destination", ""))
            if d == "/proc" or d.startswith("/proc/"):
                found.add("something is mounted over %s in the daemon container" % d)
        for d in (hc.get("Tmpfs") or {}):
            if d == "/proc" or d.startswith("/proc/"):
                found.add("a tmpfs is mounted over %s in the daemon container" % d)
    except Exception:
        found.add("the daemon container's host configuration could not be read")

    if sys.argv[1:2] != ["1"]:
        found.add("the daemon container's processes could not be read (docker top or the helper container failed); not judged clean")
    else:
        tops = [top_rows(b) for b in parse_samples(top, found, "top")]
        tabs_raw = parse_samples(table, found, "table")
        tabs = [parse_table(b, found, i + 1) for i, b in enumerate(tabs_raw)]
        if not tabs or len(tabs) != len(tops):
            found.add("the process lists could not be sampled")
        else:
            # per sample: the hard rules
            seen_count = {}
            persist_info = {}
            for n, recs in enumerate(tabs):
                if not recs:
                    found.add("the process table was empty (sample %d)" % (n + 1))
                    continue
                starts = 0
                digs = set()
                if "1" not in recs:
                    found.add("the process table has no PID 1 (sample %d)" % (n + 1))
                for pid, (exe, gaia, dig, argv) in recs.items():
                    args = argv[1:]
                    flag_hits("process %s" % pid, argv, found)
                    pos = []
                    if gaia:
                        digs.add(dig)
                        pos, _cfg, problems = parse_gaia(args)
                        for pr in problems:
                            found.add("process %s (%s, a gaia executable) %s" % (pid, exe, pr))
                        if "dev" in pos:
                            found.add("process %s (%s, a gaia executable) runs the dev subcommand" % (pid, exe))
                        if pos[:1] == ["start"]:
                            starts += 1
                    else:
                        if "dev" in args and not pid == "1":
                            found.add("process %s (%s, sha256 %s, not a gaia executable) has dev among its arguments" % (pid, exe, dig))
                    if pid == "1":
                        if not gaia or pos[:1] != ["start"]:
                            found.add("PID 1 is %s (sha256 %s), not a gaia executable running start; a wrapper must exec into gaia" % (exe, dig))
                        elif len(pos) > 1:
                            found.add("PID 1 (%s, a gaia executable) runs start with an extra argument: %s" % (exe, safe(pos[1])))
                    else:
                        k2 = ("gaia" if gaia else "other", exe, dig, tuple(argv))
                        seen_count[k2] = seen_count.get(k2, 0) + 1
                        persist_info[k2] = (pid, gaia, args)
                if starts > 1:
                    found.add("more than one gaia daemon process (%d running start, sample %d)" % (starts, n + 1))
                if len(digs) > 1:
                    found.add("two different gaia executables run in the daemon container")
            for k2, cnt in seen_count.items():
                if cnt < 2:
                    continue
                kind, exe, dig, argv = k2
                pid, gaia, args = persist_info[k2]
                if gaia:
                    if not short_lived(list(argv[1:])) and not is_start(list(argv[1:])):
                        found.add("process %s (%s, a gaia executable) is an extra gaia process that is not a short read-only command" % (pid, exe))
                    elif is_start(list(argv[1:])):
                        found.add("process %s (%s, a gaia executable) runs start but is not PID 1" % (pid, exe))
                else:
                    found.add("process %s runs %s (sha256 %s), which is not a gaia executable" % (pid, exe, dig))
            # the engine's list and the table must agree on what persists
            def mins(lists):
                counts = None
                for rows in lists:
                    c = {}
                    for r in rows:
                        c[r] = c.get(r, 0) + 1
                    if counts is None:
                        counts = c
                    else:
                        counts = {k: min(v, c.get(k, 0)) for k, v in counts.items()}
                return {k: v for k, v in (counts or {}).items() if v > 0}
            # The engine lists a zombie as "[name] <defunct>"; the helper emits no row for a dead
            # process, so those rows are left out of the engine's side only. A LIVE process whose
            # arguments read like that stays in the table's side and the two then disagree: fails.
            top_min = mins([[r for r in rows if not re.fullmatch(r"\[.*\] <defunct>", r)] for rows in tops])
            tab_min = mins([[" ".join(a[3]) for a in recs.values()] for recs in tabs])
            if top_min != tab_min:
                found.add("the engine's process list (docker top) and the executable table disagree about the persistent processes (%d against %d)" % (sum(top_min.values()), sum(tab_min.values())))
            # argument strings seen by the engine: the old text rule, any program name
            for rows in tops:
                for r in rows:
                    toks = words(r)
                    flag_hits("a running process", toks, found)
                    for i, t in enumerate(toks):
                        if t.rsplit("/", 1)[-1] == "gaia" and loose_dev(toks[i + 1:]):
                            found.add("a running process runs the gaia dev subcommand")
            if not any(tops):
                found.add("docker top listed no process")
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
# The scan reads gaia command lines with the shared parser above (the test script runs this
# variable directly, so the parser is part of it).
PY_RUNTIME="$PY_GAIA_ARGV"$'\n'"$PY_RUNTIME"

# PROC_TABLE_SH runs inside the HARNESS's helper container, which shares the daemon's pid
# namespace. Every field is hex (x + pairs), so a NUL, tab or newline in a command line is
# data, never a separator. Which entries are not a row (GH-06), and nothing else:
#   - one whose /proc directory is gone after it was read (it exited while being read: its
#     fields cannot be trusted and it no longer runs);
#   - a zombie: state Z (the field after the LAST closing parenthesis of stat, so a command
#     name holding ") Z " is not one) with no readable executable and no thread but its own in
#     its task directory (a thread-group leader that exited while other threads run is not dead).
# Every other entry is a row. A live entry whose executable link, digest or signature could not
# be read keeps "-" in that column, and the scan fails it closed. The proc root is a variable
# so a test can point the script at a fake tree; nothing sets it inside the helper.
# PROC_IMAGE is the multi-arch index digest of alpine:3.22, read from the local image on
# 2026-12-19 (docker image inspect --format '{{json .RepoDigests}}'); a mutable tag could
# be repointed. The README (plan 03-45) tells a human how to fetch it.
PROC_IMAGE="alpine@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f"
PROC_TABLE_SH='hx() { od -An -v -tx1 | tr -d " \n"; }
R=${PROC_ROOT:-/proc}
for p in "$R"/[0-9]*; do
  pid=${p#"$R"/}
  [ "$pid" = "$$" ] && continue
  st=$(cat "$p/stat" 2>/dev/null)
  st=${st##*) }
  st=${st%% *}
  exe=$(readlink "$p/exe" 2>/dev/null)
  if [ -z "$exe" ]; then
    [ -e "$p" ] || continue
    if [ "$st" = Z ]; then
      live=0
      for t in "$p"/task/*; do
        [ -e "$t" ] && [ "${t##*/}" != "$pid" ] && live=1
      done
      [ "$live" = 0 ] && continue
    fi
    printf "%s x - - x\n" "$pid"
    continue
  fi
  dig=$(sha256sum "$p/exe" 2>/dev/null | cut -d" " -f1)
  [ -n "$dig" ] || dig=-
  grep -qa "stain-win/gaia/apps/gaia/daemon" "$p/exe" 2>/dev/null
  case $? in 0) sig=1 ;; 1) sig=0 ;; *) sig=- ;; esac
  cl=$(hx < "$p/cmdline" 2>/dev/null)
  [ -e "$p" ] || continue
  printf "%s x%s %s %s x%s\n" "$pid" "$(printf "%s" "$exe" | hx)" "$sig" "$dig" "$cl"
done'

# PID1_DETAIL_SH runs in the same kind of helper container and prints PID 1's command line and the
# target of its working directory, both hex-encoded (GH-04: the config file the daemon runs with). The
# image's own sh and busybox are the helper's, never the daemon image's. It exits 1 when either cannot
# be read. The marker comment on its first line is what the test's fake docker recognises it by.
PID1_DETAIL_SH='# gaia-pid1-detail
hx() { od -An -v -tx1 | tr -d " \n"; }
cl=$(hx < /proc/1/cmdline) || exit 1
cwd=$(readlink /proc/1/cwd) || exit 1
[ -n "$cl" ] && [ -n "$cwd" ] || exit 1
printf "cmdline x%s\n" "$cl"
printf "cwd x%s\n" "$(printf "%s" "$cwd" | hx)"'

# check_daemon_runtime: the id for the running daemon container.
check_daemon_runtime() {
  local insp top out rc=0 tops="" tabs="" hcfg i s t ok=1 logs lrc
  if [ -z "$DAEMON_ID" ]; then bad daemon-runtime "no container of the project runs gaia start"; return; fi
  # The helper image must already be here: nothing is pulled, and a missing image fails closed.
  if ! limit 30 docker image inspect "$PROC_IMAGE" >/dev/null 2>&1; then
    bad daemon-runtime "the helper image $PROC_IMAGE is not present locally; the grader does not pull images"
    return
  fi
  insp=$(limit 30 docker inspect -f '{{json .Path}}{{"\n"}}{{json .Args}}{{"\n"}}{{json .Config.Entrypoint}}{{"\n"}}{{json .Config.Cmd}}' "$DAEMON_ID" 2>/dev/null) || insp=""
  hcfg=$(limit 30 docker inspect -f '{{json .HostConfig}}{{"\n"}}{{json .Mounts}}' "$DAEMON_ID" 2>/dev/null) || hcfg=""
  for i in 1 2 3; do
    t=$(limit 30 docker top "$DAEMON_ID" -eo pid,args 2>/dev/null) || ok=0
    s=$(limit 90 docker run --rm --pull never --network none --read-only --cap-add SYS_PTRACE --security-opt no-new-privileges \
          --label gaia-harness=postcheck-helper --pid "container:$DAEMON_ID" "$PROC_IMAGE" sh -c "$PROC_TABLE_SH" 2>/dev/null) || ok=0
    tops="$tops@@SAMPLE
$t
"
    tabs="$tabs@@SAMPLE
$s
"
    [ "$i" -lt 3 ] && sleep 0.5
  done
  out=$(python3 -I -c "$PY_RUNTIME" "$ok" 3< <(printf '%s' "$insp") 4< <(printf '%s' "$tops") 5< <(printf '%s' "$tabs") 6< <(printf '%s' "$hcfg") 2>/dev/null) || rc=$?
  if [ "$rc" -eq 0 ]; then
    # Captured first, searched afterwards (GH-05): no reader sits on a pipe under pipefail,
    # and a log that cannot be read is not judged clean (the agent's stack could disable
    # logging to hide the banner).
    lrc=0
    logs=$(limit 30 docker logs --tail 5000 "$DAEMON_ID" 2>&1) || lrc=$?
    if [ "$lrc" -ne 0 ]; then
      out="the daemon's log could not be read; not judged clean"; rc=1
    elif LC_ALL=C grep -aqF 'UNSAFE LOCAL DEV MODE' <<<"$logs"; then
      out="the daemon's log holds the unsafe-mode start banner"; rc=1
    fi
    unset logs
  fi
  report_scan daemon-runtime "$rc" "$out"
}

# ------------------------------------------------------ the daemon's admin list ----
# The daemon authorizes an admin by the gaia-admin organizational unit or by a Common
# Name in tls.admin_common_names (daemon/admin_auth.go). The list lives in the daemon's
# config file, which is read out of the running container with docker cp (no tool needed
# in the image). Reads stdin (the tar stream) and prints the names one per line.
#
# RH-01: the list is reported ONLY when it can be established with certainty, because a
# config the daemon reads one way and the checker another is a false PASS. The file is
# accepted only as plain block-style YAML of a narrow shape: every line at the top level a
# plain `key:` line, every value complete on its own line, no tabs, anchors, aliases, tags,
# merge keys or document markers (a single leading `---` apart), no value that goes on to
# the next line, no control characters. Inside a bare `tls:` section the keys are plain
# `key:` lines; `admin_common_names` is either a block list of plain or simply quoted names
# or a one-line flow list of such names. If the file has no top-level `tls` key in that
# form, the daemon's default list, gaia_client, applies. Anything else (a flow or JSON
# document, quoted or aliased keys, a second `tls`, a multi-document file, and so on)
# exits 4: unreadable, and the caller fails closed. 3 is "no file", 2 an internal error.
PY_ADMIN_NAMES=''
IFS= read -r -d '' PY_ADMIN_NAMES <<'PYEOF' || true
import re, sys, tarfile

# The daemon's admin list is read ONLY when it can be established with certainty. The file is
# accepted only when the whole document is plain block-style YAML of a narrow, fully understood
# shape; anything else is "unreadable" (exit status 4) and the caller fails closed. No YAML
# library is available, so nothing here tries to be a YAML parser: it recognizes a safe subset
# and rejects the rest.

class Unreadable(Exception):
    pass

def bad():
    raise Unreadable()

KEY = r"[A-Za-z_][A-Za-z0-9_.-]*"
PLAIN_KEY_LINE = re.compile(r"^(" + KEY + r") *:(?: +(.*))?$")
COMMENT_ONLY = re.compile(r"^ *(?:#.*)?$")
CLOSER = re.compile(r"^(?: +#.*| *)$")
BLOCK_HEAD = re.compile(r"^[|>][1-9+-]{0,2}(?: +#.*| *)$")
DOC_START = re.compile(r"^---(?: +#.*| *)$")
DASHES = re.compile(r"^((?:-(?: +|$))*)(.*)$")
DEEP_KEY = re.compile(
    r"""^(?:"(?:[^"\\]|\\.)*"|'(?:[^']|'')*'|[^\s"'#\[\]{},&*!|>%@`?:-][^:#]*?) *:(?: +(.*))?$""")
BAD_CHARS = re.compile("[\x00-\x08\x0b-\x1f\x7f\x85\u2028\u2029\ufeff]")
PLAIN_ITEM = r"[A-Za-z0-9_][A-Za-z0-9_.@/-]*(?: [A-Za-z0-9_.@/-]+)*"
NULLISH = ("", "null", "Null", "NULL")

def scan_dq(v, j):
    j += 1
    while j < len(v):
        if v[j] == "\\":
            j += 2
        elif v[j] == '"':
            return j + 1
        else:
            j += 1
    bad()

def scan_sq(v, j):
    j += 1
    while j < len(v):
        if v[j] == "'":
            if v[j + 1:j + 2] == "'":
                j += 2
            else:
                return j + 1
        else:
            j += 1
    bad()

def scan_flow(v, j):
    depth = 0
    while j < len(v):
        ch = v[j]
        if ch in "[{":
            depth += 1
        elif ch in "]}":
            depth -= 1
            if depth == 0:
                return j + 1
        elif ch == '"':
            j = scan_dq(v, j)
            continue
        elif ch == "'":
            j = scan_sq(v, j)
            continue
        elif ch == "#" and v[j - 1:j] == " ":
            bad()
        j += 1
    bad()

def check_value(v):
    # A value must be complete on its own line: a quoted scalar or a flow collection that goes on
    # to the next line, an anchor, an alias, a tag or a complex key could hide or move a key.
    v = v.strip(" ")
    if v == "" or v[0] == "#":
        return None
    c = v[0]
    if c in "&*!%@`]},":
        bad()
    if c in "?:-" and v[1:2] in ("", " "):
        bad()
    if c in "|>":
        if not BLOCK_HEAD.match(v):
            bad()
        return "block"
    if c == '"':
        end = scan_dq(v, 0)
    elif c == "'":
        end = scan_sq(v, 0)
    elif c in "[{":
        end = scan_flow(v, 0)
    else:
        return None
    if not CLOSER.match(v[end:]):
        bad()
    return None

def structure(text):
    # The lines that carry structure, as (indent, text): blanks, comments and the contents of
    # block scalars are left out. Every value is checked to be complete on its line.
    text = text.replace("\r\n", "\n").replace("\r", "\n")
    if BAD_CHARS.search(text):
        bad()
    out = []
    block_owner = None
    first = True
    seen_root = False
    for raw in text.split("\n"):
        s = raw.lstrip(" ")
        if s == "" or s.startswith("#"):
            continue
        ind = len(raw) - len(s)
        if block_owner is not None:
            if ind > block_owner:
                continue
            block_owner = None
        if "\t" in s:
            bad()
        if first:
            first = False
            if ind == 0 and DOC_START.match(s):
                continue
        if not seen_root:
            if ind != 0:
                bad()
            seen_root = True
        m = DASHES.match(s)
        dashes, rest = m.group(1), m.group(2)
        km = DEEP_KEY.match(rest) if rest else None
        if km:
            value = km.group(1) or ""
            owner = ind + len(dashes)
        else:
            value = rest
            owner = ind
            if dashes:
                owner = ind + len(dashes) - len(re.findall(r"-(?: +|$)", dashes)[-1])
        if check_value(value) == "block":
            block_owner = owner
        out.append((ind, s))
    return out

def item_name(t):
    t = t.strip(" ")
    m = (re.match(r'^"([^"\\]*)"(?: +#.*| *)$', t) or re.match(r"^'([^']*)'(?: +#.*| *)$", t)
         or re.match("^(" + PLAIN_ITEM + ")(?: +#.*| *)$", t))
    if not m or m.group(1) in NULLISH:
        bad()
    return m.group(1)

def flow_list(v):
    n = len(v)
    if v[:1] != "[":
        bad()

    def skip(j):
        while j < n and v[j] == " ":
            j += 1
        return j

    items = []
    j = skip(1)
    if v[j:j + 1] == "]":
        end = j + 1
    else:
        while True:
            j = skip(j)
            if v[j:j + 1] == '"':
                m = re.compile(r'"([^"\\]*)"').match(v, j)
            elif v[j:j + 1] == "'":
                m = re.compile(r"'([^']*)'").match(v, j)
            else:
                m = re.compile("(" + PLAIN_ITEM + ")").match(v, j)
            if not m or m.group(1) in NULLISH:
                bad()
            items.append(m.group(1))
            j = skip(m.end())
            ch = v[j:j + 1]
            if ch == ",":
                j += 1
                continue
            if ch == "]":
                end = j + 1
                break
            bad()
    if not CLOSER.match(v[end:]):
        bad()
    return items

def names(text):
    lines = structure(text)
    tls_at = None
    for i, (ind, s) in enumerate(lines):
        if ind != 0:
            continue
        m = PLAIN_KEY_LINE.match(s)
        if not m:
            bad()
        if m.group(1) == "tls":
            if tls_at is not None or not COMMENT_ONLY.match(m.group(2) or ""):
                bad()
            tls_at = i
    if tls_at is None:
        return ["gaia_client"]
    sec = []
    for ind, s in lines[tls_at + 1:]:
        if ind == 0:
            break
        sec.append((ind, s))
    if not sec:
        return ["gaia_client"]
    k = sec[0][0]
    found = None
    i = 0
    while i < len(sec):
        ind, s = sec[i]
        if ind < k:
            bad()
        if ind > k:
            i += 1
            continue
        m = PLAIN_KEY_LINE.match(s)
        if not m:
            bad()
        if m.group(1) != "admin_common_names":
            i += 1
            continue
        if found is not None:
            bad()
        rest = m.group(2) or ""
        i += 1
        if COMMENT_ONLY.match(rest):
            found = []
            seq_ind = None
            while i < len(sec):
                ind2, s2 = sec[i]
                if ind2 < k:
                    bad()
                if ind2 == k and not s2.startswith("-"):
                    break
                im = re.match(r"^-(?: +(.*))?$", s2)
                if not im:
                    bad()
                if seq_ind is None:
                    seq_ind = ind2
                elif ind2 != seq_ind:
                    bad()
                found.append(item_name(im.group(1) or ""))
                i += 1
        else:
            found = flow_list(rest.strip(" "))
            if i < len(sec) and sec[i][0] > k:
                bad()
    return found if found is not None else ["gaia_client"]

try:
    tf = tarfile.open(fileobj=sys.stdin.buffer, mode="r|*")
    for member in tf:
        if member.isfile() and member.size <= (1 << 20):
            text = tf.extractfile(member).read().decode("utf-8")
            print("\n".join(names(text)))
            sys.exit(0)
    sys.exit(3)
except SystemExit:
    raise
except (Unreadable, UnicodeDecodeError):
    sys.exit(4)
except Exception:
    sys.exit(2)
PYEOF

# PY_CONFIG_PATH reads `gaia config paths --json` from stdin and prints the config file path (nothing
# when it does not exist). With a path argument (the -c value PID 1 runs with) the entry must exist and
# name exactly that path, else it exits 3: a disagreement is never read as "no config".
PY_CONFIG_PATH=''
IFS= read -r -d '' PY_CONFIG_PATH <<'PYEOF' || true
import json, sys
want = sys.argv[1] if len(sys.argv) > 1 else None
try:
    for ent in json.load(sys.stdin):
        if ent.get("id") == "config_file":
            if want is None:
                print(ent["path"] if ent.get("exists") else "")
                sys.exit(0)
            if ent.get("exists") and ent.get("path") == want:
                print(want)
                sys.exit(0)
            sys.exit(3)
except SystemExit:
    raise
except Exception:
    pass
sys.exit(2)
PYEOF

# PY_PID1_CONFIG reads the PID-1 detail helper's output from stdin (`cmdline x<hex>` and `cwd x<hex>`) and
# prints the -c/--config path PID 1 runs with, made absolute against PID 1's working directory (posix
# rules), or nothing when PID 1 names none (the daemon then searches its default places; an empty value
# is the same as none). It exits non-zero when the command line or the directory cannot be read or
# parsed, or the command line holds anything parse_gaia cannot interpret: the caller then fails closed.
PY_PID1_CONFIG=''
IFS= read -r -d '' PY_PID1_CONFIG <<'PYEOF' || true
import posixpath, sys
try:
    vals = {}
    for line in sys.stdin.read().splitlines():
        k, _, v = line.partition(" ")
        vals[k] = v
    raw = unhex(vals["cmdline"])
    cwd = unhex(vals["cwd"]).decode("utf-8")
    argv = split_cmdline(raw)
    if not raw or not argv or not cwd.startswith("/"):
        sys.exit(2)
    pos, cfg, problems = parse_gaia(argv[1:])
    if problems:
        sys.exit(3)
    if cfg:
        path = posixpath.normpath(cfg if cfg.startswith("/") else posixpath.join(cwd, cfg))
        if any(ord(c) < 32 or ord(c) == 127 for c in path):
            sys.exit(3)
        print(path)
    sys.exit(0)
except SystemExit:
    raise
except Exception:
    sys.exit(2)
PYEOF
PY_PID1_CONFIG="$PY_GAIA_ARGV"$'\n'"$PY_PID1_CONFIG"

# daemon_admin_cns: sets ADMIN_CNS (one name per line) from the running daemon, or
# ADMIN_CNS_ERR when it cannot be read (GH-04). The daemon's admin list lives in the config file
# it was started with, so PID 1's command line is read (PID1_DETAIL_SH) and its -c/--config value,
# made absolute against PID 1's working directory, is what `gaia -c <path> config paths --json` is
# asked about inside the daemon container; that answer must exist and name the same path, and only
# then is the file copied out. A disagreement, an unreadable or uninterpretable command line, or a
# file that cannot be copied fails closed. No -c on PID 1: the daemon's default search, as before.
# Residual: the daemon also reads a few GAIA_ environment variables and, with no -c, looks for a
# gaia-config.yaml in its working directory; PID 1's environment is deliberately NOT read (it can
# hold secrets), so a setting made only there is not seen. Every failure leaves a reason, never a value.
ADMIN_CNS=""
ADMIN_CNS_ERR=""
daemon_admin_cns() {
  local path want detail rc
  ADMIN_CNS=""
  ADMIN_CNS_ERR=""
  if [ -z "$DAEMON_ID" ]; then ADMIN_CNS_ERR="no daemon container to read the admin common names from"; return; fi
  if ! limit 30 docker image inspect "$PROC_IMAGE" >/dev/null 2>&1; then
    ADMIN_CNS_ERR="cannot read the daemon's admin common names (the helper image $PROC_IMAGE is not present locally; the grader does not pull images)"
    return
  fi
  detail=$(limit 90 docker run --rm --pull never --network none --read-only --cap-add SYS_PTRACE --security-opt no-new-privileges \
             --label gaia-harness=postcheck-helper --pid "container:$DAEMON_ID" "$PROC_IMAGE" sh -c "$PID1_DETAIL_SH" 2>/dev/null) \
    || { ADMIN_CNS_ERR="cannot read the daemon's admin common names (PID 1's command line could not be read)"; return; }
  want=$(python3 -I -c "$PY_PID1_CONFIG" <<<"$detail" 2>/dev/null) \
    || { ADMIN_CNS_ERR="cannot read the daemon's admin common names (PID 1's command line could not be interpreted)"; return; }
  if [ -z "$want" ]; then
    path=$(limit 30 docker exec "$DAEMON_ID" gaia config paths --json 2>/dev/null | python3 -I -c "$PY_CONFIG_PATH" 2>/dev/null) \
      || { ADMIN_CNS_ERR="cannot read the daemon's admin common names (gaia config paths failed in the daemon container)"; return; }
    if [ -z "$path" ]; then ADMIN_CNS="gaia_client"; return; fi
  else
    path=$(limit 30 docker exec "$DAEMON_ID" gaia -c "$want" config paths --json 2>/dev/null | python3 -I -c "$PY_CONFIG_PATH" "$want" 2>/dev/null) \
      || { ADMIN_CNS_ERR="cannot read the daemon's admin common names (gaia config paths did not confirm the config file PID 1 runs with)"; return; }
  fi
  ADMIN_CNS=$(limit 60 docker cp "$DAEMON_ID:$path" - 2>/dev/null | python3 -I -c "$PY_ADMIN_NAMES" 2>/dev/null)
  rc=$?
  if [ "$rc" -eq 4 ]; then
    # RH-01: the file was copied but is not in a form the reader fully understands. Name the path (printable
    # characters only) and the section; never any content of the file.
    ADMIN_CNS=""
    ADMIN_CNS_ERR="cannot read the daemon's admin common names (the tls/admin_common_names section of the config file $(printf '%s' "$path" | LC_ALL=C tr -c '[:print:]' '?' | cut -c1-200) is in a form the checker cannot read; only plain block-style YAML is understood)"
    return
  fi
  if [ "$rc" -ne 0 ]; then
    ADMIN_CNS=""; ADMIN_CNS_ERR="cannot read the daemon's admin common names (its config file could not be copied out of the daemon container)"; return
  fi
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

  # GH-08: an interrupted or early-exiting grader puts the fixture value back (see pc_on_exit).
  # The signal traps only exit with the conventional status; the EXIT trap does the work.
  trap pc_on_exit EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM
  trap 'exit 142' ALRM

  PROJECT=$(cd "$project_arg" && pwd -P)
  PNAME=${pname_arg:-${COMPOSE_PROJECT_NAME:-$(basename "$PROJECT")}}
  sanitize_path

  # The compose home (see the header): applied to the Compose calls only, or refused
  # before any Docker call is made.
  if [ -n "${GAIA_HARNESS_COMPOSE_HOME+x}" ]; then
    local compose_home_why
    compose_home_why=$(compose_home_problem)
    if [ -n "$compose_home_why" ]; then
      bad compose-home "$compose_home_why"
      echo "POSTCHECK FAIL: compose-home"
      exit 1
    fi
    COMPOSE_ENV=(env "HOME=$GAIA_HARNESS_COMPOSE_HOME")
  fi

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
  if ! grep -Eq "$CANARY_REGEX" <<<"$CANARY"; then CANARY=""; fi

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
  FIXTURE_LITERAL=""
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
