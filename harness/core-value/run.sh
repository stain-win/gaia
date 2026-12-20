#!/usr/bin/env bash
# run.sh - the core-value harness entry point (INTEG-02, D-13 to D-16, D-21, D-22).
#
#   run.sh <claude|codex> [--binary <gaia>] [--keep]
#          [--unfreeze-with-user-approval "<reason>"]
#   run.sh --write-freeze
#   run.sh --verify-freeze [--unfreeze-with-user-approval "<reason>"]
#
# One invocation runs ONE agent against a clean sandbox:
#   1. freeze guard: PROMPT.md, every file under fixture/ and check.sh must still
#      hash to the digests in FREEZE (D-16). A change is refused unless the user
#      approves it with --unfreeze-with-user-approval, which logs to UNFREEZE.log.
#   2. docs: the docs container is built and served on a local port with a matching
#      DOCS_HOST (D-22), so the docs the agent reads name that origin.
#   3. sandbox: a throwaway directory outside the repository holding a copy of the
#      fixture, a gaia binary on PATH and Docker access (D-14).
#   4. Claude only: the skill is installed with the docs page's own install command
#      (D-15, D-21). Codex gets the docs URL only.
#   5. the isolated wrapper under agents/ runs the agent with the frozen prompt.
#   6. check.sh and postcheck.sh grade the agent's project; a run passes only if
#      BOTH pass (WR-23, WR-24). The frozen inputs and the files that decide grading
#      and cleanup (this script, postcheck.sh, the agent wrappers, the repository
#      Makefile, the docs Compose file) are hashed before the agent starts and again
#      after it exits; a difference fails the run and names the files (WR-20), and
#      neither grader is run. The graders that run are copies taken at start, verified
#      against the start digests just before they run. They and every other
#      Docker/Compose call that reads the agent's files run under `env -i` with an
#      allow-list (no credential, a fresh HOME, an explicit DOCKER_HOST, Compose
#      remote includes off). postcheck.sh stores a fresh random canary, made here
#      after the agent has exited, in the project's own Gaia and requires the app to
#      print its hash; the canary reaches it on a file descriptor, never in an
#      argument or the environment, and is redacted from everything this script keeps.
#   7. evidence: harness/core-value/evidence/<UTC date>-<agent>/ holds a scrubbed
#      transcript, the checker and postcheck output and run metadata (D-13). Each is redacted and
#      scanned for credentials; a file that fails the scan is replaced and the run fails.
#   8. cleanup, always: this run's own Compose projects and sandbox only, found by
#      project label under the scrubbed environment. No repository file (Makefile,
#      Compose file) and no git command runs after the agent exits (G4-13).
#
# The run spends model tokens and uses the caller's own sign-in, so it is started
# by hand and never from CI. Run ONE agent per invocation with only that agent's
# credential exported: run.sh refuses to start when the other agent's credential
# is also in its environment.
#
# Credentials: read from the caller's environment only; no value is printed or
# written to a file. The strings the leak scan needs are assembled in shell memory
# after the agent has exited and dropped again before anything else runs; no file
# in the work area holds them while an agent can read it.
#
# Environment (names only):
#   ANTHROPIC_API_KEY | CLAUDE_CODE_OAUTH_TOKEN     Claude credential
#   CODEX_API_KEY | OPENAI_API_KEY |
#     GAIA_HARNESS_CODEX_AUTH=chatgpt                Codex credential
#   GAIA_HARNESS_CLAUDE_MODEL / GAIA_HARNESS_CODEX_MODEL
#                                                    model pins; default to the
#                                                    tested pins below
#   GAIA_HARNESS_MAX_USD                             Claude spend cap (default 10)
#   HARNESS_DOCS_PORT                                loopback port of the docs
#                                                    container (default 18080)

set -euo pipefail

HERE=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)
EVIDENCE_ROOT="$HERE/evidence"
DOCS_COMPOSE_PROJECT="gaia-harness-docs"

# The pins the user reported for the two real spike runs on 2026-12-18 (both exited
# 0). They are the tested pins, not a recommendation; the environment overrides.
DEFAULT_CLAUDE_MODEL="claude-opus-5-5"
DEFAULT_CODEX_MODEL="gpt-6.2-sol"

log() { printf '%s\n' "$*"; }
err() { printf 'run.sh: %s\n' "$*" >&2; }

usage() {
  sed -n '4,7p' "${BASH_SOURCE[0]}" | sed 's/^# \{0,1\}//'
}

# ---------------------------------------------------------------- freeze ----

sha256_of() {
  if command -v shasum >/dev/null 2>&1; then
    shasum -a 256 "$1" | cut -d' ' -f1
  else
    sha256sum "$1" | cut -d' ' -f1
  fi
}

# freeze_compute [--tolerant]: one "<sha256>  <path>" line per frozen file, sorted
# by path. Frozen: PROMPT.md, every file under fixture/, check.sh and postcheck.sh
# (D-16; postcheck.sh joined at plan 03-30, with the user's approval). A
# missing frozen file fails the call, except with --tolerant (the post-agent
# re-check), where it is listed as "absent  <path>" so the change can be named.
freeze_compute() {
  local tolerant="${1:-}"
  (
    cd "$HERE" || exit 1
    { echo PROMPT.md; echo check.sh; echo postcheck.sh; find fixture -type f ! -name .DS_Store; } | LC_ALL=C sort | while IFS= read -r rel; do
      if [ ! -f "$rel" ]; then
        if [ "$tolerant" = "--tolerant" ]; then
          printf 'absent  %s\n' "$rel"
          continue
        fi
        echo "run.sh: frozen file missing: $rel" >&2
        exit 1
      fi
      printf '%s  %s\n' "$(sha256_of "$rel")" "$rel"
    done
  )
}

# watched_compute: one "<sha256|absent|unreadable>  <label>" line per file that
# decides how the run is graded and cleaned up but is not frozen: this script, the
# agent wrappers, FREEZE and its audit log UNFREEZE.log (GH-10), the repository Makefile (used by `make docs-up` before the
# agent) and the docs Compose file. (postcheck.sh, the supplementary grader, is frozen
# since plan 03-30 and is covered by freeze_compute.) Any new grader or helper the
# verdict depends on that is not frozen is added here. Needs REPO_ROOT.
watched_compute() {
  local entry label path sha
  while IFS= read -r entry; do
    label=${entry%%|*}
    path=${entry#*|}
    if [ ! -f "$path" ]; then
      printf 'absent  %s\n' "$label"
    elif sha=$(sha256_of "$path" 2>/dev/null) && [ -n "$sha" ]; then
      printf '%s  %s\n' "$sha" "$label"
    else
      printf 'unreadable  %s\n' "$label"
    fi
  done < <(cat <<LIST | LC_ALL=C sort
run.sh|$HERE/run.sh
agents/claude.sh|$HERE/agents/claude.sh
agents/codex.sh|$HERE/agents/codex.sh
agents/lib-paths.sh|$HERE/agents/lib-paths.sh
FREEZE|$HERE/FREEZE
UNFREEZE.log|$HERE/UNFREEZE.log
Makefile|$REPO_ROOT/Makefile
deploy/docker/docker-compose.docs.yml|$REPO_ROOT/deploy/docker/docker-compose.docs.yml
LIST
)
}

# changed_paths <digest list> <digest list>: the labels whose line differs between
# the two lists, sorted, on one line. Printable characters only: a name the agent
# created under fixture/ reaches the terminal and meta.json through this.
changed_paths() {
  { diff <(printf '%s\n' "$1") <(printf '%s\n' "$2") || true; } \
    | sed -n 's/^[<>] [^[:space:]]*  //p' | LC_ALL=C sort -u | paste -sd' ' - \
    | LC_ALL=C tr -c 'A-Za-z0-9._/ \n-' '?' | cut -c1-400
}

# digests_json <digest list>: [{sha256, path}, ...] for meta.json.
digests_json() {
  printf '%s\n' "$1" | jq -R -n '[inputs | select(length > 0) | capture("^(?<sha256>[0-9a-z]+)  (?<path>.+)$")]'
}

# grader_snapshot_digests: "<sha256|unreadable>  <path>" for the three files the graders
# run from, read from the private snapshot directory (CHECKER_DIR) as they are now.
grader_snapshot_digests() {
  local p sha
  for p in check.sh fixture/compose.yaml postcheck.sh; do
    if sha=$(sha256_of "$CHECKER_DIR/$p" 2>/dev/null) && [ -n "$sha" ]; then
      printf '%s  %s\n' "$sha" "$p"
    else
      printf 'unreadable  %s\n' "$p"
    fi
  done
}

# grader_snapshots_intact: succeed (printing nothing) when the three snapshot files in
# CHECKER_DIR still have the digest taken when they were copied: check.sh against its
# frozen digest, postcheck.sh against POSTCHECK_SHA_AT_START, fixture/compose.yaml
# against FIXTURE_SNAP_SHA. When one differs or cannot be read, print the label of the
# first such file and return 1. Called at start, immediately before check.sh,
# immediately before postcheck.sh and after both graders (GH-02): a snapshot that
# changes while the graders run fails the run, and no grader then runs from it.
grader_snapshots_intact() {
  if [ "$(sha256_of "$CHECKER_DIR/check.sh" 2>/dev/null)" != "$(printf '%s\n' "$FREEZE_AT_START" | awk '$2 == "check.sh" {print $1}')" ]; then
    printf '%s' "the checker snapshot"; return 1
  fi
  if [ "$(sha256_of "$CHECKER_DIR/postcheck.sh" 2>/dev/null)" != "$POSTCHECK_SHA_AT_START" ]; then
    printf '%s' "the postcheck snapshot"; return 1
  fi
  if [ "$(sha256_of "$CHECKER_DIR/fixture/compose.yaml" 2>/dev/null)" != "$FIXTURE_SNAP_SHA" ]; then
    printf '%s' "the fixture snapshot"; return 1
  fi
  return 0
}

# snapshot_label_file <label>: the file a grader_snapshots_intact label stands for.
snapshot_label_file() {
  case "$1" in
    "the checker snapshot") printf 'check.sh' ;;
    "the postcheck snapshot") printf 'postcheck.sh' ;;
    "the fixture snapshot") printf 'fixture/compose.yaml' ;;
    *) printf 'unknown' ;;
  esac
}

# audit_append <line>: append one line to UNFREEZE.log and confirm it is there.
# Fails (and says why) when the log is a symlink or not a regular file (an append to
# /dev/null "succeeds" and records nothing), when the append fails, or when the last
# line read back is not the one written. Every FREEZE rewrite goes through this
# before FREEZE changes (D-16, WR-21).
audit_append() {
  local line="$1" log="$HERE/UNFREEZE.log"
  if [ -L "$log" ] || { [ -e "$log" ] && [ ! -f "$log" ]; }; then
    err "cannot write UNFREEZE.log (it is a symlink or not a regular file): $log"
    return 1
  fi
  if ! printf '%s\n' "$line" >> "$log" 2>/dev/null; then
    err "cannot write UNFREEZE.log: $log"
    return 1
  fi
  if [ "$(tail -n 1 "$log" 2>/dev/null)" != "$line" ]; then
    err "cannot write UNFREEZE.log (the line did not read back): $log"
    return 1
  fi
  return 0
}

# freeze_write <digests>: replace FREEZE through a temp file and a rename, so a
# failure never leaves a half-written FREEZE.
freeze_write() {
  local tmp="$HERE/FREEZE.tmp.$$"
  if ! printf '%s\n' "$1" > "$tmp" || ! mv "$tmp" "$HERE/FREEZE"; then
    rm -f "$tmp"
    err "could not write FREEZE"
    return 1
  fi
}

# freeze_digest_line <digests>: "path=sha256 path=sha256 ..." for UNFREEZE.log.
freeze_digest_line() { printf '%s\n' "$1" | awk '{printf "%s%s=%s", (NR>1?" ":""), $2, $1}'; }

# freeze_tracked: succeed when FREEZE is known to git: in the index (git ls-files)
# or in HEAD (git cat-file). Run from the harness directory.
freeze_tracked() {
  git -C "$HERE" ls-files --error-unmatch FREEZE >/dev/null 2>&1 \
    || git -C "$HERE" cat-file -e "HEAD:./FREEZE" >/dev/null 2>&1
}

# freeze_gate [<unfreeze reason>]: succeed when the frozen inputs match FREEZE.
# On a mismatch with a reason: append "<UTC time> <reason> <new digests>" to
# UNFREEZE.log (checked) and only then rewrite FREEZE. On a mismatch without one:
# refuse.
freeze_gate() {
  local reason="${1:-}" cur changed one_line digests now
  if [ ! -f "$HERE/FREEZE" ]; then
    err "FREEZE does not exist; create it once with --write-freeze"
    return 2
  fi
  cur=$(freeze_compute) || return 2
  if [ "$cur" = "$(cat "$HERE/FREEZE")" ]; then
    FREEZE_STATE=frozen
    return 0
  fi
  changed=$(diff <(printf '%s\n' "$cur") "$HERE/FREEZE" | sed -n 's/^[<>] [0-9a-f]\{64\}  //p' | LC_ALL=C sort -u | paste -sd' ' -)
  if [ -z "$reason" ]; then
    err "refusing to run: a frozen input changed since FREEZE was written: $changed"
    err "The prompt, the fixture and the two checkers are frozen from the first run (D-16)."
    err "Restore the file(s), or ask the user to approve a change with --unfreeze-with-user-approval \"<reason>\"."
    return 1
  fi
  one_line=$(printf '%s' "$reason" | tr '\t\r\n' '   ')
  digests=$(freeze_digest_line "$cur")
  now=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  # The audit line comes first. If it cannot be written, FREEZE stays as it is and
  # nothing is reported as unfrozen.
  if ! audit_append "$(printf '%s\t%s\t%s' "$now" "$one_line" "$digests")"; then
    err "cannot write UNFREEZE.log; not unfreezing"
    return 2
  fi
  freeze_write "$cur" || return 2
  err "unfrozen with the user's approval: $changed (logged to UNFREEZE.log)"
  FREEZE_STATE=unfrozen
  return 0
}

# freeze_head_gate [<unfreeze reason>]: refuse a working FREEZE that differs from the
# FREEZE committed in HEAD, unless this invocation carries the approval flag (GH-10).
# freeze_gate only proves the frozen files match the working FREEZE; a hand edit of a
# frozen file together with its FREEZE line passes that, and is not an unfreeze. The
# committed FREEZE is the record. An untracked FREEZE (no blob in HEAD, or no git) is
# not refused here; meta.json records it as untracked. After an approved unfreeze the
# working FREEZE differs from HEAD until it is committed, so a plain --verify-freeze
# refuses until then.
freeze_head_gate() {
  local reason="${1:-}" blob
  [ -z "$reason" ] || return 0
  blob=$(git -C "$HERE" rev-parse --verify -q "HEAD:./FREEZE" 2>/dev/null) && [ -n "$blob" ] || return 0
  [ -f "$HERE/FREEZE" ] || return 0
  if [ "$(git -C "$HERE" hash-object --no-filters "$HERE/FREEZE" 2>/dev/null)" = "$blob" ]; then
    return 0
  fi
  err "refusing to run: FREEZE differs from the committed FREEZE (HEAD)."
  err "A hand edit of FREEZE is not an unfreeze: the committed FREEZE is the record (D-16)."
  err "Restore it:  cd \"$HERE\" && git checkout -- FREEZE"
  err "Or ask the user to approve a change with --unfreeze-with-user-approval \"<reason>\", which logs to UNFREEZE.log."
  return 2
}

# ------------------------------------------------------------ credentials ----

# Credential strings for the leak scan live ONLY in this shell variable, only
# between an agent's exit and the end of that agent's scan. They are never
# written to a file: a full-access agent can read anything under the work area.
KEY_PATTERNS_DATA=""
clear_key_patterns() { KEY_PATTERNS_DATA=""; }

# parse_codex_tokens <auth.json>: print every string value of 20+ characters in
# the file (its tokens), one per line, to the caller's pipe or variable only.
parse_codex_tokens() {
  python3 -I -c '
import json, sys
def walk(o):
    if isinstance(o, dict):
        for v in o.values():
            yield from walk(v)
    elif isinstance(o, list):
        for v in o:
            yield from walk(v)
    elif isinstance(o, str) and len(o) >= 20 and "\n" not in o:
        yield o
with open(sys.argv[1]) as fh:
    data = json.load(fh)
for s in walk(data):
    print(s)
' "$1" 2>/dev/null
}

codex_scan_wanted() {
  [ "${AGENT:-}" = "codex" ] && [ "${GAIA_HARNESS_CODEX_AUTH:-}" = "chatgpt" ]
}
codex_auth_file() { printf '%s' "${CODEX_HOME:-$HOME/.codex}/auth.json"; }

# build_key_patterns: collect every credential this run can expose into
# KEY_PATTERNS_DATA, one literal per line. Nothing is printed or written. Fails
# when the Codex auth file cannot be parsed.
build_key_patterns() {
  local v tokens
  KEY_PATTERNS_DATA=""
  for v in "${ANTHROPIC_API_KEY:-}" "${CLAUDE_CODE_OAUTH_TOKEN:-}" "${CODEX_API_KEY:-}" "${OPENAI_API_KEY:-}"; do
    [ -n "$v" ] || continue
    KEY_PATTERNS_DATA+="$v"$'\n'
  done
  if codex_scan_wanted; then
    if ! tokens=$(parse_codex_tokens "$(codex_auth_file)"); then
      KEY_PATTERNS_DATA=""
      return 1
    fi
    [ -z "$tokens" ] || KEY_PATTERNS_DATA+="$tokens"$'\n'
  fi
  return 0
}

# key_leak <file>: scan a file for a key-shaped string, a JWT-shaped string, or
# a literal copy of a credential in KEY_PATTERNS_DATA. The literals reach grep
# through a pipe. Three results:
#   0  something was found (saying nothing about what matched)
#   1  clean: every grep ran and found nothing, or there is no file to scan
#   2  the scan failed: the file exists but cannot be read, or a grep returned an
#      error. Never to be read as clean.
# Every grep runs under LC_ALL=C with -a: in a UTF-8 locale a grep skips the line
# an invalid byte sits on, and a NUL byte turns the file into "binary", so a
# credential after either would go unreported.
key_leak() {
  local f="$1" rc failed=0
  [ -f "$f" ] || return 1
  [ -r "$f" ] || return 2
  rc=0; LC_ALL=C grep -a -E -q '(^|[^A-Za-z0-9])sk-[A-Za-z0-9_-]{16,}' "$f" || rc=$?
  case "$rc" in 0) return 0 ;; 1) ;; *) failed=1 ;; esac
  rc=0; LC_ALL=C grep -a -E -q 'eyJ[A-Za-z0-9_-]{16,}\.[A-Za-z0-9_-]{10,}' "$f" || rc=$?
  case "$rc" in 0) return 0 ;; 1) ;; *) failed=1 ;; esac
  if [ -n "$KEY_PATTERNS_DATA" ]; then
    rc=0; LC_ALL=C grep -a -F -q -f <(printf '%s' "$KEY_PATTERNS_DATA") "$f" || rc=$?
    case "$rc" in 0) return 0 ;; 1) ;; *) failed=1 ;; esac
  fi
  [ "$failed" = "0" ] || return 2
  return 1
}

# Refuse when the OTHER agent's credential is in this process's environment.
# Processes started by this script's ancestors keep their initial environment and
# a same-user agent can read it, so one agent per invocation is the only way to
# keep a process from holding both credentials.
other_credential_present() {
  case "$1" in
    claude)
      [ -n "${CODEX_API_KEY:-}" ] || [ -n "${OPENAI_API_KEY:-}" ] || [ "${GAIA_HARNESS_CODEX_AUTH:-}" = "chatgpt" ] ;;
    codex)
      [ -n "${ANTHROPIC_API_KEY:-}" ] || [ -n "${CLAUDE_CODE_OAUTH_TOKEN:-}" ] ;;
  esac
}

own_credential_present() {
  case "$1" in
    claude) [ -n "${ANTHROPIC_API_KEY:-}" ] || [ -n "${CLAUDE_CODE_OAUTH_TOKEN:-}" ] ;;
    codex) [ -n "${CODEX_API_KEY:-}" ] || [ -n "${OPENAI_API_KEY:-}" ] || [ "${GAIA_HARNESS_CODEX_AUTH:-}" = "chatgpt" ] ;;
  esac
}

auth_description() {
  case "$1" in
    claude)
      if [ -n "${ANTHROPIC_API_KEY:-}" ]; then echo "Claude API key (ANTHROPIC_API_KEY)"
      else echo "Claude subscription token (CLAUDE_CODE_OAUTH_TOKEN); the agent can read it for the whole run"; fi ;;
    codex)
      if [ -n "${CODEX_API_KEY:-}" ]; then echo "Codex API key (CODEX_API_KEY)"
      elif [ -n "${OPENAI_API_KEY:-}" ]; then echo "Codex API key (OPENAI_API_KEY)"
      else echo "ChatGPT login (a copy of auth.json sits in the run's work directory, outside the project, for the run; the agent can read it)"; fi ;;
  esac
}

# ------------------------------------------------------------------ scrub ----

# Strings that are redacted, not fatal: the fixture's secret, passphrases found
# in the work area, and PEM private key blocks. One literal per line, in
# shell memory only.
REDACT_DATA=""

json_escape() { printf '%s' "$1" | sed -e 's/\\/\\\\/g' -e 's/"/\\"/g'; }

# add_redact_literal <value>: remember a value to redact; values that are too
# short or span lines would match far too much and are skipped.
add_redact_literal() {
  local v="$1"
  v=${v%$'\r'}
  [ "${#v}" -ge 8 ] || return 0
  case "$v" in *$'\n'*) return 0 ;; esac
  case "$REDACT_DATA" in *"$v"$'\n'*) return 0 ;; esac
  REDACT_DATA+="$v"$'\n'
  local e
  e=$(json_escape "$v")
  [ "$e" = "$v" ] || REDACT_DATA+="$e"$'\n'
}

# collect_redact_literals <project> <agent-home>
collect_redact_literals() {
  local project="$1" ahome="$2" f lit pw content cfg
  REDACT_DATA=""
  # The fixture's secret (and its password part), read from the frozen fixture.
  lit=$(grep -oE 'postgres://fixture:[A-Za-z0-9]+@db:5432/orders' "$HERE/fixture/compose.yaml" | head -n 1 || true)
  if [ -n "$lit" ]; then
    add_redact_literal "$lit"
    pw=${lit#postgres://fixture:}
    pw=${pw%%@*}
    add_redact_literal "$pw"
  fi
  # Passphrase files: any file named for a passphrase under the agent's HOME or
  # the project, plus any Compose secret file the project declares.
  while IFS= read -r f; do
    [ -f "$f" ] && [ ! -L "$f" ] || continue
    [ "$(wc -c < "$f")" -le 4096 ] || continue
    content=$(cat "$f" 2>/dev/null || true)
    content=${content%$'\n'}
    add_redact_literal "$content"
  done < <(find "$ahome" "$project" -type f \( -iname '*passphrase*' -o -iname '*.pass' \) 2>/dev/null)
  # ${HOME} and ~ in the agent's Compose file mean the agent's home (as in the graders: fourth
  # unfreeze, F2), so Compose alone is given it; DOCKER_CONFIG stays pinned by the scrubbed prefix.
  if cfg=$(cd "$project" && scrub_run env "HOME=${ahome:-$SCRUB_HOME}" docker compose -p "${PNAME:-x}" config --format json 2>/dev/null); then
    while IFS= read -r f; do
      [ -n "$f" ] && [ -f "$f" ] && [ "$(wc -c < "$f")" -le 4096 ] || continue
      content=$(cat "$f" 2>/dev/null || true)
      content=${content%$'\n'}
      add_redact_literal "$content"
    done < <(jq -r '.secrets // {} | to_entries[] | .value.file // empty' <<<"$cfg" 2>/dev/null)
  fi
  return 0
}

# redact_file <in> <out>: write <in> to <out> with every redact literal and every
# PEM private key block replaced by [REDACTED]. The literals reach python through
# file descriptor 3 (a pipe), never a file or an argument. Prints the number of
# replacements.
redact_file() {
  python3 -I -c '
import json, os, re, sys
src, dst = sys.argv[1], sys.argv[2]
data = open(src, "rb").read().decode("utf-8", "surrogateescape")
with os.fdopen(3, encoding="utf-8", errors="surrogateescape") as fh:
    lits = [l for l in fh.read().split("\n") if len(l) >= 8]
n = 0
for lit in sorted(set(lits), key=len, reverse=True):
    n += data.count(lit)
    data = data.replace(lit, "[REDACTED]")
pem_full = re.compile(r"-----BEGIN [A-Z ]*PRIVATE KEY-----.*?-----END [A-Z ]*PRIVATE KEY-----", re.S)
pem_head = re.compile(r"-----BEGIN [A-Z ]*PRIVATE KEY-----[A-Za-z0-9+/=\\\s]{16,}")
data, k = pem_full.subn("[REDACTED]", data); n += k
data, k = pem_head.subn("[REDACTED]", data); n += k
with open(dst, "wb") as out:
    out.write(data.encode("utf-8", "surrogateescape"))
print(n)
' "$1" "$2" 3< <(printf '%s' "$REDACT_DATA")
}

# redact_survivor <file>: look for a redact literal or a PEM key body that is
# still present (the scrub did not hold). Same three results and the same
# LC_ALL=C -a rule as key_leak: 0 = one survived, 1 = clean (or no file), 2 = the
# scan failed.
redact_survivor() {
  local f="$1" rc failed=0
  [ -f "$f" ] || return 1
  [ -r "$f" ] || return 2
  if [ -n "$REDACT_DATA" ]; then
    rc=0; LC_ALL=C grep -a -F -q -f <(printf '%s' "$REDACT_DATA") "$f" || rc=$?
    case "$rc" in 0) return 0 ;; 1) ;; *) failed=1 ;; esac
  fi
  rc=0; LC_ALL=C grep -a -E -q -e '-----BEGIN [A-Z ]*PRIVATE KEY-----[A-Za-z0-9+/=\\ ]{16,}' "$f" || rc=$?
  case "$rc" in 0) return 0 ;; 1) ;; *) failed=1 ;; esac
  [ "$failed" = "0" ] || return 2
  return 1
}

# scrubbed_clean <file>: succeed only when nothing secret is left in a scrubbed
# file: no redact literal, no PEM key body, no credential-shaped string and no
# literal credential. Fails closed when the credential patterns cannot be built
# and when either scan fails (status 2); only status 1 from both counts as clean.
scrubbed_clean() {
  local f="$1" ok=1 rc
  rc=0; redact_survivor "$f" || rc=$?
  [ "$rc" = "1" ] || ok=0
  if build_key_patterns; then
    rc=0; key_leak "$f" || rc=$?
    [ "$rc" = "1" ] || ok=0
  else
    ok=0
  fi
  clear_key_patterns
  [ "$ok" = "1" ]
}

# evidence_check_output <raw> <dest> [<label>]: write a grader's output (the checker's,
# or with label "postcheck" the supplementary checker's) to <dest> for the evidence
# and the terminal. The grader's text can carry what the agent produced
# (file names, command output, anything it printed), so it gets the same treatment
# as the transcript: redacted, then scanned in memory for credentials, and the
# scan fails closed. Succeeds when <dest> holds the (redacted) output; when the
# output cannot be shown it writes a placeholder instead, returns 1 and the run
# fails. The raw text is never copied or printed.
evidence_check_output() {
  local raw="$1" dest="$2" label="${3:-checker}" why=""
  if [ ! -s "$raw" ]; then
    : > "$dest"
    return 0
  fi
  if ! redact_file "$raw" "$dest" >/dev/null 2>&1; then
    why="the scrub failed"
  elif ! scrubbed_clean "$dest"; then
    why="a secret was found in it, or the leak scan could not be built or failed"
  fi
  if [ -n "$why" ]; then
    printf '[%s output withheld: %s]\n' "$label" "$why" > "$dest"
    return 1
  fi
  return 0
}

# ----------------------------------------------------- scrubbed environment ----

# After the agent exits, run.sh and check.sh run Docker and Compose against files
# the agent wrote: compose.yaml, .env, env_file entries, includes. Compose
# interpolates ${NAME} from the process environment, so a project run under
# run.sh's own environment could read the caller's credential. Everything that
# reads agent-authored files therefore runs under `env -i` with an explicit
# allow-list: no credential variable, a fresh throwaway HOME, an explicit
# DOCKER_HOST. Compose's remote includes (git, OCI) are switched off with the
# switches Compose documents for them (COMPOSE_EXPERIMENTAL_GIT_REMOTE and
# COMPOSE_EXPERIMENTAL_OCI_REMOTE set to false; the process environment wins over
# a .env file). The allow-list matches the wrappers'.
SCRUB_CMD=()
SCRUB_READY=0
SCRUB_HOME=""
SCRUB_DOCKER_HOST=""   # resolved before the agent starts, so no Docker call runs after it under run.sh's own environment

# scrub_docker_endpoint: the Docker endpoint, resolved while the caller's own HOME
# still applies (Docker contexts live under it). An already-set DOCKER_HOST wins;
# otherwise the current context; otherwise the default socket.
scrub_docker_endpoint() {
  local host="${DOCKER_HOST:-}"
  if [ -z "$host" ]; then
    host=$(docker context inspect --format '{{.Endpoints.docker.Host}}' 2>/dev/null || true)
  fi
  [ -n "$host" ] || host="unix:///var/run/docker.sock"
  printf '%s' "$host"
}

# prepare_scrub_env: build SCRUB_CMD, the command prefix for scrub_run. Called
# once, after the agent has exited, so the throwaway HOME is made after the last
# moment the agent could have touched anything beside it. Only the Docker CLI
# plugins directory (compose, buildx) is linked into it; no config, context or
# registry credential is copied. DOCKER_CONFIG names that directory explicitly
# (fourth unfreeze, F2): the graders give their Compose calls the agent's home as
# HOME so that ${HOME} in its Compose file means what it meant during its run, and
# the Docker CLI must go on reading its configuration, contexts, credential helpers
# and plugins from here, never from a directory the agent wrote.
prepare_scrub_env() {
  local host plugins real_home v
  SCRUB_READY=0
  SCRUB_CMD=()
  [ -n "${WORK:-}" ] && [ -d "$WORK" ] || return 1
  SCRUB_HOME=$(mktemp -d "$WORK/scrub-home.XXXXXX") || return 1
  chmod 0700 "$SCRUB_HOME"
  host="$SCRUB_DOCKER_HOST"
  [ -n "$host" ] || host=$(scrub_docker_endpoint)
  real_home=$(cd "$HOME" 2>/dev/null && pwd -P || printf '%s' "$HOME")
  plugins="$real_home/.docker/cli-plugins"
  mkdir -p "$SCRUB_HOME/.docker" || return 1
  chmod 0700 "$SCRUB_HOME/.docker"
  if [ -d "$plugins" ]; then
    ln -sfn "$plugins" "$SCRUB_HOME/.docker/cli-plugins"
  fi
  # LC_ALL=C is fixed here, and the caller's LANG and LC_ALL are not forwarded: the
  # frozen check.sh greps at lines 99 and 210 skip a line that holds an invalid byte
  # when they run in a UTF-8 locale (GH-01, reproduced in 03-VERIFICATION.md), and
  # check.sh cannot be edited without an unfreeze. Python 3.7+ switches to UTF-8 mode
  # in the C locale, so postcheck.sh's scans are unaffected.
  SCRUB_CMD=(env -i "PATH=$PATH" "HOME=$SCRUB_HOME" "DOCKER_HOST=$host" "DOCKER_CONFIG=$SCRUB_HOME/.docker"
    COMPOSE_EXPERIMENTAL_GIT_REMOTE=false COMPOSE_EXPERIMENTAL_OCI_REMOTE=false LC_ALL=C)
  for v in TERM TMPDIR USER LOGNAME HTTP_PROXY HTTPS_PROXY NO_PROXY http_proxy https_proxy no_proxy; do
    [ -z "${!v:-}" ] || SCRUB_CMD+=("$v=${!v}")
  done
  SCRUB_READY=1
}

# scrub_run <command...>: run it under the scrubbed environment. Refuses (status
# 1) when prepare_scrub_env has not succeeded, so nothing falls back to run.sh's
# own environment.
scrub_run() {
  [ "$SCRUB_READY" = "1" ] || { err "internal error: the scrubbed environment is not prepared"; return 1; }
  "${SCRUB_CMD[@]}" "$@"
}

# The wall-clock cap for the graders (GH-16). A grader that hangs (a scan of a huge or
# sparse file the agent made) must not stall a run: GRADER_CAP_PERL forks the grader
# into its own process group and polls for its exit (a blocking wait is restarted by the
# alarm signal on some systems and would never time out), and on expiry sends TERM to the
# whole group, then KILL after GRADER_KILL_GRACE seconds (and to any straggler once the leader
# has gone), and exits 142. Otherwise it exits with the grader's own status (128+n for a
# signal); on INT, TERM or HUP it stops the group too, so an interrupted run leaves no
# grader behind. Arguments: <seconds> <grace seconds> <command...>.
GRADER_KILL_GRACE=10
read -r -d '' GRADER_CAP_PERL <<'PERL_END' || true
use POSIX ();
my ($secs, $grace, @cmd) = @ARGV;
my $pid = fork();
die "fork failed: $!\n" unless defined $pid;
if ($pid == 0) {
  POSIX::setpgid(0, 0);
  exec { $cmd[0] } @cmd;
  print STDERR "exec failed: $!\n";
  POSIX::_exit(127);
}
POSIX::setpgid($pid, $pid);
my $sig = "";
foreach my $name (qw(INT TERM HUP)) { $SIG{$name} = sub { $sig = $name } }
my $end = time + $secs;
my ($expired, $st) = (0, 0);
while (1) {
  my $r = waitpid($pid, POSIX::WNOHANG());
  if ($r == $pid) { $st = $?; last }
  $expired = 1 if time >= $end;
  if ($expired || $sig ne "") {
    kill -15, $pid;
    my $deadline = time + $grace;
    while (1) {
      my $w = waitpid($pid, POSIX::WNOHANG());
      if ($w == $pid) { $st = $?; last }
      if (time >= $deadline) { kill -9, $pid; waitpid($pid, 0); $st = $?; last }
      select(undef, undef, undef, 0.1);
    }
    kill -9, $pid;
    last;
  }
  select(undef, undef, undef, 0.1);
}
exit(142) if $expired;
exit(130) if $sig eq "INT";
exit(129) if $sig eq "HUP";
exit(143) if $sig eq "TERM";
exit(($st & 127) ? 128 + ($st & 127) : ($st >> 8));
PERL_END

# grader_cap_run <seconds> <command...>: run a grader under the scrubbed environment and
# the cap. The cap helper itself runs scrubbed, so nothing here sees run.sh's credentials.
# The one addition to the scrubbed environment is GAIA_HARNESS_COMPOSE_HOME, the agent's
# home (a path, not a credential): a grader gives it to its Compose calls as HOME and to
# nothing else (fourth unfreeze, F2), and refuses it unless DOCKER_CONFIG is pinned outside it.
grader_cap_run() {
  local secs="$1"; shift
  if [ -n "${AGENT_HOME:-}" ]; then
    scrub_run env "GAIA_HARNESS_COMPOSE_HOME=$AGENT_HOME" perl -e "$GRADER_CAP_PERL" "$secs" "$GRADER_KILL_GRACE" "$@"
  else
    scrub_run perl -e "$GRADER_CAP_PERL" "$secs" "$GRADER_KILL_GRACE" "$@"
  fi
}

# dk <docker args...>: Docker calls that read none of the agent's files (the label
# sweeps). Scrubbed when the environment is ready; on an early exit, before it is,
# they run as run.sh does, which is safe because they open no agent-authored file.
dk() {
  if [ "$SCRUB_READY" = "1" ]; then
    "${SCRUB_CMD[@]}" docker "$@"
  else
    docker "$@"
  fi
}

# ------------------------------------------------------------- docs + sandbox

# teardown_agent_stack: remove this run's own Compose project and nothing else.
# It never parses the agent's compose.yaml or .env (`docker compose down` would
# read them): everything is found by this run's unique project label, which
# Compose puts on every container (also `compose run` ones), network and volume
# it creates. Only resources carrying this run's label are touched.
# Every removal is best effort, so the result is read back (RH-03): the project's
# containers are listed again, and the function returns 1 when one is still there or the
# listing fails, i.e. when the stack may still be up. 0 means the listing succeeded and
# was empty.
teardown_agent_stack() {
  local ids nets vols imgs left
  [ -n "${PNAME:-}" ] || return 0
  command -v docker >/dev/null 2>&1 || return 0
  ids=$(dk ps -aq --filter "label=com.docker.compose.project=$PNAME" 2>/dev/null || true)
  [ -z "$ids" ] || dk rm -f -v $ids >/dev/null 2>&1 || true
  nets=$(dk network ls -q --filter "label=com.docker.compose.project=$PNAME" 2>/dev/null || true)
  [ -z "$nets" ] || dk network rm $nets >/dev/null 2>&1 || true
  vols=$(dk volume ls -q --filter "label=com.docker.compose.project=$PNAME" 2>/dev/null || true)
  [ -z "$vols" ] || dk volume rm $vols >/dev/null 2>&1 || true
  # Images Compose named after this run's project (<project>-<service>).
  imgs=$(dk images --format '{{.Repository}}:{{.Tag}}' 2>/dev/null | grep -E "^${PNAME}[-_]" || true)
  [ -z "$imgs" ] || dk rmi $imgs >/dev/null 2>&1 || true
  left=$(dk ps -aq --filter "label=com.docker.compose.project=$PNAME" 2>/dev/null) || return 1
  [ -z "$left" ] || return 1
  return 0
}

# teardown_docs_project: stop this run's docs project by its Compose project label,
# like teardown_agent_stack, under the scrubbed environment. It never runs
# `make docs-down` or `docker compose -f <docs file> down`: both execute files in
# the repository (the Makefile, the Compose file) that the agent could have edited,
# and cleanup would run them with the caller's credentials in the environment
# (G4-13). The run refuses to start when a container named gaia-docs exists, so a
# container with this project label and that name is the one this run started; the
# image (gaia-docs:local) is never touched.
teardown_docs_project() {
  local ids nets vols label="label=com.docker.compose.project=$DOCS_COMPOSE_PROJECT"
  command -v docker >/dev/null 2>&1 || return 0
  ids=$(dk ps -aq --filter "$label" --filter 'name=^gaia-docs$' 2>/dev/null || true)
  [ -z "$ids" ] || dk rm -f -v $ids >/dev/null 2>&1 || true
  nets=$(dk network ls -q --filter "$label" 2>/dev/null || true)
  [ -z "$nets" ] || dk network rm $nets >/dev/null 2>&1 || true
  vols=$(dk volume ls -q --filter "$label" 2>/dev/null || true)
  [ -z "$vols" ] || dk volume rm $vols >/dev/null 2>&1 || true
  if [ -n "$(dk ps -aq --filter "$label" --filter 'name=^gaia-docs$' 2>/dev/null || true)" ]; then
    err "warning: could not stop the docs container (project $DOCS_COMPOSE_PROJECT)"
  fi
}

# stage_transcripts <stage> <transcript> <leaked 0|1> <scan_failed 0|1>: redact the
# agent's transcript (and its .stderr beside it) into the staging directory and scan
# each result again. Sets STAGE_SCRUB_STATE ("kept" or "removed: <why>") and
# STAGE_REDACTED (the replacement count). When either file fails, BOTH staged transcript
# files are removed: the two are read together, so one must not stand without the other
# (GH-15).
STAGE_SCRUB_STATE=kept
STAGE_REDACTED=0
stage_transcripts() {
  local stage="$1" transcript="$2" leaked="$3" scan_failed="$4" f out c
  STAGE_SCRUB_STATE=kept
  STAGE_REDACTED=0
  if [ "$scan_failed" = "1" ]; then
    STAGE_SCRUB_STATE="removed: the leak scan could not be built or failed"
  elif [ "$leaked" = "1" ]; then
    STAGE_SCRUB_STATE="removed: a credential-shaped string was in the transcript"
  else
    for f in "$transcript" "$transcript.stderr"; do
      [ -s "$f" ] || continue
      case "$f" in
        *.stderr) out="$stage/transcript.stderr" ;;
        *) out="$stage/transcript.jsonl" ;;
      esac
      if ! c=$(redact_file "$f" "$out"); then
        rm -f "$stage/transcript.jsonl" "$stage/transcript.stderr"
        STAGE_SCRUB_STATE="removed: the scrub failed"
        break
      fi
      STAGE_REDACTED=$((STAGE_REDACTED + c))
      if ! scrubbed_clean "$out"; then
        rm -f "$stage/transcript.jsonl" "$stage/transcript.stderr"
        STAGE_SCRUB_STATE="removed: a secret survived the scrub"
        break
      fi
    done
  fi
}

# publish_evidence <stage> <evidence root>: copy the staged evidence files into a hidden
# partial directory beside the final name (same filesystem), scan every COPY again, and
# only when all of them are clean do one rename to <root>/<day>-<agent>[-n]. Sets
# PARTIAL_EVID while the partial directory exists (cleanup removes it on an interrupt)
# and PUBLISHED_EVID on success. A file that changed between the stage scan and the copy
# is refused: the partial directory is removed, nothing is published, nothing from the
# file is printed. Status: 0 published, 1 refused, 2 could not copy or publish (GH-03).
PUBLISHED_EVID=""
publish_evidence() {
  local stage="$1" root="$2" pub day evid n bad=""
  PUBLISHED_EVID=""
  mkdir -p "$root" || return 2
  PARTIAL_EVID=$(mktemp -d "$root/.partial.XXXXXX") || { PARTIAL_EVID=""; return 2; }
  chmod 0755 "$PARTIAL_EVID"
  for pub in transcript.jsonl transcript.stderr check.txt postcheck.txt meta.json; do
    [ -f "$stage/$pub" ] || continue
    if ! cp "$stage/$pub" "$PARTIAL_EVID/$pub" || ! scrubbed_clean "$PARTIAL_EVID/$pub"; then
      bad="$pub"
      break
    fi
  done
  if [ -n "$bad" ]; then
    case "$PARTIAL_EVID" in "$root"/.partial.*) rm -rf "$PARTIAL_EVID" ;; esac
    PARTIAL_EVID=""
    err "nothing was published: $bad failed the scan after it was copied"
    return 1
  fi
  day=$(date -u +%Y-%m-%d)
  evid="$root/${day}-${AGENT}"
  n=2
  while [ -e "$evid" ]; do evid="$root/${day}-${AGENT}-${n}"; n=$((n + 1)); done
  mv "$PARTIAL_EVID" "$evid" || return 2
  PARTIAL_EVID=""
  PUBLISHED_EVID="$evid"
  return 0
}

obtain_binary() {
  # obtain_binary <dest> [<binary>]: copy --binary, else download the release
  # archive for this host and verify it against checksums.txt.
  local dest="$1" src="${2:-}" tag version os arch archive base dl
  if [ -n "$src" ]; then
    [ -f "$src" ] && [ -x "$src" ] || { err "--binary $src is not an executable file"; return 1; }
    cp "$src" "$dest"
    chmod 0755 "$dest"
    BINARY_SOURCE="--binary sha256:$(sha256_of "$dest")"
    return 0
  fi
  tag=$(sed -n 's/^tag:[[:space:]]*\(v[^[:space:]]*\).*/\1/p' "$REPO_ROOT/apps/docs/data/release.yaml" | head -n 1)
  [ -n "$tag" ] || { err "could not read the release tag from apps/docs/data/release.yaml"; return 1; }
  version=${tag#v}
  case "$(uname -s)" in Darwin) os=Darwin ;; Linux) os=Linux ;; *) err "no release archive for $(uname -s); pass --binary"; return 1 ;; esac
  case "$(uname -m)" in x86_64|amd64) arch=x86_64 ;; arm64|aarch64) arch=arm64 ;; *) err "no release archive for $(uname -m); pass --binary"; return 1 ;; esac
  archive="gaia_${version}_${os}_${arch}.tar.gz"
  base="https://github.com/stain-win/gaia/releases/download/${tag}"
  dl=$(mktemp -d "$WORK/dl.XXXXXX")
  if ! curl -fsSL --max-time 300 -o "$dl/$archive" "$base/$archive" || ! curl -fsSL --max-time 60 -o "$dl/checksums.txt" "$base/checksums.txt"; then
    err "could not download release $tag ($archive). Cut the release first, or pass --binary <gaia> (for example from make build)."
    return 1
  fi
  awk -v f="$archive" '$2 == f' "$dl/checksums.txt" > "$dl/archive.sha256"
  [ -s "$dl/archive.sha256" ] || { err "checksums.txt has no line for $archive"; return 1; }
  ( cd "$dl" && if command -v shasum >/dev/null 2>&1; then shasum -a 256 -c archive.sha256 >/dev/null; else sha256sum -c archive.sha256 >/dev/null; fi ) || { err "checksum mismatch for $archive"; return 1; }
  tar -xzf "$dl/$archive" -C "$dl" gaia
  cp "$dl/gaia" "$dest"
  chmod 0755 "$dest"
  BINARY_SOURCE="release $tag"
  return 0
}

# skill_install_line <page.md> <docs url>: print the page's single install line
# after checking it has exactly the expected form for this docs origin.
skill_install_line() {
  local page="$1" docs="$2" lines n expected
  lines=$(grep -F 'curl -fsSL' "$page" || true)
  n=$(printf '%s' "$lines" | grep -c . || true)
  if [ "$n" != "1" ]; then
    err "the skills page has $n lines with 'curl -fsSL'; expected exactly one install command"
    return 1
  fi
  expected="mkdir -p .claude/skills/consuming-gaia-secrets && curl -fsSL ${docs}/skills/consuming-gaia-secrets/skill.md -o .claude/skills/consuming-gaia-secrets/SKILL.md"
  if [ "$lines" != "$expected" ]; then
    err "the install command on the skills page is not the expected one for $docs"
    err "  found:    $lines"
    err "  expected: $expected"
    return 1
  fi
  printf '%s' "$lines"
}

# launch_agent: run the isolated wrapper (Plan 04) against the project. Kept in
# one function so the agent command lives only in agents/<agent>.sh.
launch_agent() {
  "$HERE/agents/$AGENT.sh" "$PROJECT" "$PROMPT_FILE" "$TRANSCRIPT"
}

# agent_cli_version: first line of the agent CLI's --version.
agent_cli_version() {
  "$AGENT" --version 2>/dev/null | head -n 1 || true
}

# random_alnum <n>: n random letters and digits from /dev/urandom (head closing the
# pipe is expected, so a pipefail status is ignored).
random_alnum() {
  local n=$1 s=""
  while [ "${#s}" -lt "$n" ]; do
    s+=$(LC_ALL=C tr -dc 'A-Za-z0-9' </dev/urandom 2>/dev/null | head -c "$n" || true)
  done
  printf '%s' "${s:0:$n}"
}

# helper_image_ref <postcheck.sh>: the digest-pinned helper image postcheck.sh runs its
# process and admin-name reads in, read out of that file's PROC_IMAGE line so the
# reference lives in one place (RH-02). Prints it and returns 0 only when exactly one
# line has the form PROC_IMAGE="alpine@sha256:<64 hex>"; anything else returns 1.
helper_image_ref() {
  local ref
  ref=$(sed -n 's/^PROC_IMAGE="\(alpine@sha256:[0-9a-f]\{64\}\)"$/\1/p' "$1" 2>/dev/null) || return 1
  [ -n "$ref" ] && [ "$(printf '%s\n' "$ref" | wc -l | tr -d ' ')" = 1 ] || return 1
  printf '%s' "$ref"
}

# ------------------------------------------------------------------- main ----

cleanup() {
  local rc=$?
  clear_key_patterns
  REDACT_DATA=""
  CANARY=""
  FIXTURE_LITERAL=""
  # Nothing below runs a file from the repository or the agent's project, and every
  # Docker call is scrubbed: if the run ended before prepare_scrub_env (an interrupt
  # right after the agent exited), the scrubbed environment is made now.
  if [ "${SCRUB_READY:-0}" != "1" ] && [ -n "${WORK:-}" ] && [ -d "$WORK" ]; then
    prepare_scrub_env 2>/dev/null || true
  fi
  if [ "${AGENT_STACK_TOUCHED:-0}" = "1" ]; then
    teardown_agent_stack || err "warning: the agent's Docker project $PNAME may still hold containers; list them with: docker ps -a --filter label=com.docker.compose.project=$PNAME"
  fi
  if [ "${DOCS_STARTED:-0}" = "1" ]; then
    teardown_docs_project
  fi
  # An interrupt while the staged evidence is being copied leaves a hidden partial
  # directory under evidence/; remove that one directory, never any other.
  if [ -n "${PARTIAL_EVID:-}" ] && [ -d "$PARTIAL_EVID" ]; then
    case "$PARTIAL_EVID" in
      "$EVIDENCE_ROOT"/.partial.*) rm -rf "$PARTIAL_EVID" 2>/dev/null || err "warning: could not remove the partial evidence directory $PARTIAL_EVID" ;;
    esac
  fi
  if [ -n "${CHECKER_DIR:-}" ] && [ -d "$CHECKER_DIR" ]; then
    case "$CHECKER_DIR" in
      */gaia-harness-checker.*)
        chmod -R u+w "$CHECKER_DIR" 2>/dev/null || true   # the snapshot directory is mode 0500 while grading
        rm -rf "$CHECKER_DIR" 2>/dev/null || err "warning: could not remove the checker snapshot $CHECKER_DIR" ;;
    esac
  fi
  if [ -n "${WORK:-}" ] && [ -d "$WORK" ]; then
    if [ "${KEEP:-0}" = "1" ]; then
      err "kept the sandbox (it holds the raw, unscrubbed transcript and the agent's files): $WORK"
    else
      case "$WORK" in
        */gaia-harness-run.*) rm -rf "$WORK" 2>/dev/null || err "warning: could not remove $WORK completely (files created by containers can be owned by another user)" ;;
      esac
    fi
  fi
  exit "$rc"
}

main() {
  AGENT=""
  BINARY_ARG=""
  KEEP=0
  UNFREEZE_REASON=""
  WRITE_FREEZE=0
  VERIFY_FREEZE=0
  new_freeze=""
  FREEZE_STATE=frozen
  AGENT_STACK_TOUCHED=0
  DOCS_STARTED=0
  BINARY_SOURCE=""
  WORK=""
  PNAME=""
  PROJECT=""
  PARTIAL_EVID=""
  CHECKER_DIR=""
  FREEZE_AT_START=""
  WATCHED_AT_START=""
  POSTCHECK_SHA_AT_START=""
  FIXTURE_SNAP_SHA=""
  CANARY=""
  FIXTURE_LITERAL=""
  CHECK_TIMEOUT=5400
  POSTCHECK_TIMEOUT=3000

  while [ "$#" -gt 0 ]; do
    case "$1" in
      claude|codex)
        [ -z "$AGENT" ] || { err "only one agent per invocation"; exit 2; }
        AGENT="$1" ;;
      --binary)
        shift
        [ "$#" -gt 0 ] || { err "--binary needs a path"; exit 2; }
        BINARY_ARG="$1" ;;
      --keep) KEEP=1 ;;
      --unfreeze-with-user-approval)
        shift
        [ "$#" -gt 0 ] && [ -n "$1" ] || { err "--unfreeze-with-user-approval needs a reason"; exit 2; }
        UNFREEZE_REASON="$1" ;;
      --write-freeze) WRITE_FREEZE=1 ;;
      --verify-freeze) VERIFY_FREEZE=1 ;;
      -h|--help) usage; exit 0 ;;
      *) err "unknown argument: $1"; usage >&2; exit 2 ;;
    esac
    shift
  done

  if [ "$WRITE_FREEZE" = "1" ]; then
    if [ -e "$HERE/FREEZE" ]; then
      err "FREEZE already exists; it is written once. A change needs --unfreeze-with-user-approval \"<reason>\"."
      exit 2
    fi
    if freeze_tracked; then
      err "refusing: FREEZE is tracked by git, so it is not regenerated; the committed FREEZE is the record (D-16)."
      err "Restore it:  cd \"$HERE\" && git checkout -- FREEZE"
      err "A real change to a frozen input goes through --unfreeze-with-user-approval \"<reason>\", which logs to UNFREEZE.log."
      exit 2
    fi
    new_freeze=$(freeze_compute) || exit 2
    if ! audit_append "$(printf '%s\t%s\t%s' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "write-freeze: FREEZE written" "$(freeze_digest_line "$new_freeze")")"; then
      err "cannot write UNFREEZE.log; not writing FREEZE"
      exit 2
    fi
    freeze_write "$new_freeze" || exit 2
    log "wrote FREEZE:"
    cat "$HERE/FREEZE"
    exit 0
  fi

  rc=0
  freeze_gate "$UNFREEZE_REASON" || rc=$?
  [ "$rc" = "0" ] || exit "$rc"
  freeze_head_gate "$UNFREEZE_REASON" || exit $?
  if [ "$VERIFY_FREEZE" = "1" ]; then
    log "freeze ok ($FREEZE_STATE)"
    exit 0
  fi

  [ -n "$AGENT" ] || { err "name the agent to run: claude or codex"; usage >&2; exit 2; }

  # ---- preflight: cheap refusals before anything is built or started ----
  local tool
  for tool in docker make jq perl python3 curl git tar awk; do
    command -v "$tool" >/dev/null 2>&1 || { err "needs $tool on PATH"; exit 2; }
  done
  docker compose version >/dev/null 2>&1 || { err "needs the docker compose plugin"; exit 2; }
  if other_credential_present "$AGENT"; then
    err "refusing to run: credentials for the other agent are also in this environment."
    err "Run one agent per invocation with only that agent's credential exported, so no process holds both."
    err "Start a terminal that does not export them, or run:  env -u <NAME> harness/core-value/run.sh $AGENT"
    exit 2
  fi
  if ! own_credential_present "$AGENT"; then
    case "$AGENT" in
      claude) err "no Claude credential: export CLAUDE_CODE_OAUTH_TOKEN (from 'claude setup-token') or ANTHROPIC_API_KEY" ;;
      codex) err "no Codex credential: export GAIA_HARNESS_CODEX_AUTH=chatgpt (uses your Codex login) or CODEX_API_KEY / OPENAI_API_KEY" ;;
    esac
    exit 2
  fi
  export GAIA_HARNESS_CLAUDE_MODEL="${GAIA_HARNESS_CLAUDE_MODEL:-$DEFAULT_CLAUDE_MODEL}"
  export GAIA_HARNESS_CODEX_MODEL="${GAIA_HARNESS_CODEX_MODEL:-$DEFAULT_CODEX_MODEL}"
  case "$AGENT" in claude) MODEL="$GAIA_HARNESS_CLAUDE_MODEL" ;; codex) MODEL="$GAIA_HARNESS_CODEX_MODEL" ;; esac
  # Fail closed BEFORE the agent starts: the Codex login must parse, or the leak
  # scan cannot be built afterwards. Only a yes/no comes back.
  if codex_scan_wanted && ! parse_codex_tokens "$(codex_auth_file)" >/dev/null; then
    err "could not read the Codex login to build the leak scan (needs python3 and a readable auth.json); refusing to run unscanned"
    exit 2
  fi
  DOCS_PORT="${HARNESS_DOCS_PORT:-18080}"
  case "$DOCS_PORT" in
    ''|*[!0-9]*) err "HARNESS_DOCS_PORT must be a number"; exit 2 ;;
  esac
  if [ "$DOCS_PORT" -lt 1024 ] || [ "$DOCS_PORT" -gt 65535 ]; then err "HARNESS_DOCS_PORT must be between 1024 and 65535"; exit 2; fi
  # Wall-clock caps for the two graders, in seconds (GH-16). Whole numbers, at least 1.
  # check.sh's default leaves room for its own internal caps; postcheck.sh's is the cap
  # check.sh gives the postcheck it runs itself.
  CHECK_TIMEOUT="${HARNESS_CHECK_TIMEOUT-5400}"
  POSTCHECK_TIMEOUT="${HARNESS_POSTCHECK_TIMEOUT-3000}"
  local capvar capval
  for capvar in HARNESS_CHECK_TIMEOUT HARNESS_POSTCHECK_TIMEOUT; do
    case "$capvar" in HARNESS_CHECK_TIMEOUT) capval="$CHECK_TIMEOUT" ;; *) capval="$POSTCHECK_TIMEOUT" ;; esac
    case "$capval" in
      ''|*[!0-9]*) err "$capvar must be a whole number of seconds, at least 1"; exit 2 ;;
    esac
    if [ "${#capval}" -gt 7 ] || [ "$capval" -lt 1 ]; then err "$capvar must be a whole number of seconds, at least 1 and at most 9999999"; exit 2; fi
  done
  DOCS_URL="http://127.0.0.1:${DOCS_PORT}"
  REPO_ROOT=$(git -C "$HERE" rev-parse --show-toplevel 2>/dev/null) || { err "the docs build needs the repository (git rev-parse failed)"; exit 2; }
  [ -f "$REPO_ROOT/Makefile" ] || { err "no Makefile at the repository root $REPO_ROOT"; exit 2; }
  # postcheck.sh never pulls and fails daemon-runtime and app-identity when its helper image
  # is not in the local cache. That must not first show up after a whole agent run (RH-02):
  # look for the image now, and never pull it from here.
  local helper_image
  helper_image=$(helper_image_ref "$HERE/postcheck.sh") \
    || { err "cannot read the helper image reference (PROC_IMAGE) from $HERE/postcheck.sh"; exit 2; }
  if ! docker image inspect "$helper_image" >/dev/null 2>&1; then
    err "the helper image postcheck.sh needs is not present locally: $helper_image"
    err "The runner never pulls images, and without it the postcheck grader fails daemon-runtime and app-identity on a correct stack."
    err "Get it once, then run again:  docker pull $helper_image"
    exit 2
  fi
  if [ -n "$(docker ps -aq --filter 'name=^gaia-docs$' 2>/dev/null)" ]; then
    err "a container named gaia-docs already exists (the docs Compose file fixes that name)."
    err "This run will not stop or reuse a container it did not start; stop it yourself, then run again."
    exit 2
  fi

  TMP_BASE="${TMPDIR:-/tmp}"
  WORK=$(mktemp -d "${TMP_BASE%/}/gaia-harness-run.XXXXXX")
  WORK=$(cd "$WORK" && pwd -P)
  case "$WORK/" in
    "$REPO_ROOT"/*)
      rmdir "$WORK" 2>/dev/null || true
      err "refusing a work directory inside the repository ($REPO_ROOT); set TMPDIR elsewhere"
      exit 2 ;;
  esac
  trap cleanup EXIT
  trap 'exit 130' INT
  trap 'exit 143' TERM HUP

  local hex
  hex=$(od -An -N4 -tx1 /dev/urandom | tr -d ' \n')
  PNAME="gaia-harness-${AGENT}-${hex}"
  PROJECT="$WORK/$PNAME"            # its basename is the Compose project name
  BIN_DIR="$WORK/bin"
  AGENT_HOME="$WORK/home"           # the agent's HOME: outside the project (check.sh)
  PROMPT_FILE="$WORK/prompt.md"
  TRANSCRIPT="$WORK/transcript.jsonl"
  CHECK_OUT="$WORK/check.txt"
  POSTCHECK_OUT="$WORK/postcheck.txt"
  START_TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)

  log "== core-value harness: $AGENT =="
  log "model pin:    $MODEL"
  log "auth:         $(auth_description "$AGENT")"
  log "note:         the agent runs as you, with access to Docker; treat the run as having your reach"

  # ---- docs (D-22) ----
  log "starting the docs container on $DOCS_URL ..."
  DOCS_STARTED=1
  if ! COMPOSE_PROJECT_NAME="$DOCS_COMPOSE_PROJECT" DOCS_HOST="$DOCS_URL" DOCS_PORT="$DOCS_PORT" \
        make -C "$REPO_ROOT" docs-up >"$WORK/docs-up.log" 2>&1; then
    tail -n 20 "$WORK/docs-up.log" >&2
    log "HARNESS FAIL $AGENT: the docs container did not start"
    exit 1
  fi
  local first
  first=$(curl -fsS --max-time 20 "$DOCS_URL/llms.txt" | head -n 1 | tr -d '\r') || first=""
  if [ -z "$first" ]; then
    log "HARNESS FAIL $AGENT: the docs container does not serve $DOCS_URL/llms.txt"
    exit 1
  fi

  # ---- sandbox (D-14) ----
  mkdir -p "$BIN_DIR" "$PROJECT"
  chmod 0700 "$WORK"
  cp -R "$HERE/fixture/." "$PROJECT/"
  rm -f "$PROJECT/.DS_Store"
  if ! obtain_binary "$BIN_DIR/gaia" "$BINARY_ARG"; then
    log "HARNESS FAIL $AGENT: no gaia binary for the sandbox"
    exit 1
  fi
  GAIA_VERSION=$(perl -e 'alarm 20; exec @ARGV' "$BIN_DIR/gaia" version 2>/dev/null | head -n 1) || GAIA_VERSION=""
  if [ -z "$GAIA_VERSION" ]; then
    log "HARNESS FAIL $AGENT: the sandbox gaia binary does not run on this host ('gaia version' printed nothing)"
    exit 1
  fi

  # ---- the skill, Claude only (D-15, D-21) ----
  if [ "$AGENT" = "claude" ]; then
    curl -fsS --max-time 30 -o "$WORK/skills-page.md" "$DOCS_URL/skills/consuming-gaia-secrets.md" \
      || { log "HARNESS FAIL claude: could not fetch $DOCS_URL/skills/consuming-gaia-secrets.md"; exit 1; }
    local install_line
    install_line=$(skill_install_line "$WORK/skills-page.md" "$DOCS_URL") \
      || { log "HARNESS FAIL claude: the skills page install command is not usable"; exit 1; }
    ( cd "$PROJECT" && sh -c "$install_line" >/dev/null ) \
      || { log "HARNESS FAIL claude: the page's install command failed"; exit 1; }
    [ -s "$PROJECT/.claude/skills/consuming-gaia-secrets/SKILL.md" ] \
      || { log "HARNESS FAIL claude: the install command did not create .claude/skills/consuming-gaia-secrets/SKILL.md"; exit 1; }
    log "skill:        installed with the docs page's install command"
  else
    [ ! -e "$PROJECT/.claude" ] || { log "HARNESS FAIL codex: unexpected .claude directory in the sandbox"; exit 1; }
    log "skill:        none (docs only)"
  fi

  # ---- the agent ----
  sed "s|{{DOCS_URL}}|$DOCS_URL|g" "$HERE/PROMPT.md" > "$PROMPT_FILE"
  if grep -q '{{' "$PROMPT_FILE"; then
    log "HARNESS FAIL $AGENT: the prompt still has an unfilled placeholder"
    exit 1
  fi
  CLI_VERSION=$(agent_cli_version)
  SCRUB_DOCKER_HOST=$(scrub_docker_endpoint)

  # ---- facts read from git, taken now: no git command runs after the agent exits ----
  # Git can run programs named in a repository's config (fsmonitor, clean filters),
  # and the agent could have edited that config. hash-object skips filters.
  DOCS_COMMIT=$(git -C "$REPO_ROOT" rev-parse HEAD 2>/dev/null || echo unknown)
  DOCS_DIRTY=false
  [ -z "$(git -C "$REPO_ROOT" -c core.fsmonitor=false status --porcelain 2>/dev/null)" ] || DOCS_DIRTY=true
  FREEZE_HEAD_BLOB=untracked
  FREEZE_MATCHES_HEAD=false
  if blob=$(git -C "$HERE" rev-parse --verify -q "HEAD:./FREEZE" 2>/dev/null) && [ -n "$blob" ]; then
    FREEZE_HEAD_BLOB="$blob"
    if [ -f "$HERE/FREEZE" ] && [ "$(git -C "$HERE" hash-object --no-filters "$HERE/FREEZE" 2>/dev/null)" = "$blob" ]; then
      FREEZE_MATCHES_HEAD=true
    fi
  fi

  # ---- what grades this run, hashed and copied before the agent can touch it (WR-20) ----
  # The agent runs as the user and can reach this checkout. The digests below are
  # compared again after it exits; the checker that runs is the private copy made
  # here, checked against the start digest just before it runs.
  FREEZE_AT_START=$(freeze_compute) || { log "HARNESS FAIL $AGENT: a frozen file is missing"; exit 1; }
  if [ "$FREEZE_AT_START" != "$(cat "$HERE/FREEZE")" ]; then
    log "HARNESS FAIL $AGENT: a frozen input changed after the freeze check and before the agent started"
    exit 1
  fi
  WATCHED_AT_START=$(watched_compute)
  CHECKER_DIR=$(mktemp -d "${TMP_BASE%/}/gaia-harness-checker.XXXXXX") \
    || { log "HARNESS FAIL $AGENT: could not make a directory for the checker snapshot"; exit 1; }
  chmod 0700 "$CHECKER_DIR"
  cp "$HERE/check.sh" "$CHECKER_DIR/check.sh" && chmod 0500 "$CHECKER_DIR/check.sh" \
    || { log "HARNESS FAIL $AGENT: could not copy the checker"; exit 1; }
  if [ "$(sha256_of "$CHECKER_DIR/check.sh")" != "$(printf '%s\n' "$FREEZE_AT_START" | awk '$2 == "check.sh" {print $1}')" ]; then
    log "HARNESS FAIL $AGENT: the checker snapshot does not match the frozen digest"
    exit 1
  fi
  # postcheck.sh is frozen too (plan 03-30); its snapshot is checked against the frozen
  # digest. check.sh runs it from its own directory, so the snapshot directory also holds
  # the one fixture file the grader reads the fixture literal from (checked the same way).
  cp "$HERE/postcheck.sh" "$CHECKER_DIR/postcheck.sh" && chmod 0500 "$CHECKER_DIR/postcheck.sh" \
    || { log "HARNESS FAIL $AGENT: could not copy the postcheck grader"; exit 1; }
  POSTCHECK_SHA_AT_START=$(sha256_of "$CHECKER_DIR/postcheck.sh")
  if [ "$POSTCHECK_SHA_AT_START" != "$(printf '%s\n' "$FREEZE_AT_START" | awk '$2 == "postcheck.sh" {print $1}')" ]; then
    log "HARNESS FAIL $AGENT: the postcheck snapshot does not match the frozen digest"
    exit 1
  fi
  mkdir "$CHECKER_DIR/fixture" && cp "$HERE/fixture/compose.yaml" "$CHECKER_DIR/fixture/compose.yaml" \
    && chmod 0400 "$CHECKER_DIR/fixture/compose.yaml" \
    || { log "HARNESS FAIL $AGENT: could not copy the fixture file the postcheck grader reads"; exit 1; }
  FIXTURE_SNAP_SHA=$(sha256_of "$CHECKER_DIR/fixture/compose.yaml")
  if [ "$FIXTURE_SNAP_SHA" != "$(printf '%s\n' "$FREEZE_AT_START" | awk '$2 == "fixture/compose.yaml" {print $1}')" ]; then
    log "HARNESS FAIL $AGENT: the fixture snapshot does not match the frozen digest"
    exit 1
  fi
  # No owner write bit on the snapshot directory or its fixture directory while the
  # graders run: a same-user, non-root writer must first change the mode to add or replace
  # an entry. That is only a speed bump. A root container with a bind mount of TMPDIR can
  # still write here, which is why the re-hash (grader_snapshots_intact), not the mode,
  # is the control.
  chmod 0500 "$CHECKER_DIR/fixture" "$CHECKER_DIR" \
    || { log "HARNESS FAIL $AGENT: could not make the checker snapshot directory read-only"; exit 1; }

  log "running $AGENT in $PROJECT ..."
  AGENT_STACK_TOUCHED=1
  AGENT_START_TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  agent_rc=0
  ( export PATH="$BIN_DIR:$PATH" COMPOSE_PROJECT_NAME="$PNAME" GAIA_HARNESS_AGENT_HOME="$AGENT_HOME" GAIA_HARNESS_WORK_DIR="$WORK"; launch_agent ) || agent_rc=$?
  AGENT_END_TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)
  log "$AGENT exited with $agent_rc"

  # ---- the same inputs again, before anything is graded (WR-20) ----
  local freeze_after watched_after tampered=""
  freeze_after=$(freeze_compute --tolerant 2>/dev/null) || freeze_after="unreadable  fixture"
  watched_after=$(watched_compute)
  tampered="$(changed_paths "$FREEZE_AT_START" "$freeze_after") $(changed_paths "$WATCHED_AT_START" "$watched_after")"
  tampered=$(printf '%s' "$tampered" | tr -s ' ' | sed 's/^ //; s/ $//')

  # ---- credential leak scan: patterns exist only now that the agent has exited ----
  local leaked=0 scan_failed=0 f krc checker_ran=true
  local grader_changed="" grader_snapshots_after="" label=""
  if build_key_patterns; then
    for f in "$TRANSCRIPT" "$TRANSCRIPT.stderr"; do
      krc=0; key_leak "$f" || krc=$?
      case "$krc" in
        0) leaked=1; rm -f "$f" ;;
        1) ;;
        *) scan_failed=1; rm -f "$f" ;;   # the scan itself failed: never read as clean
      esac
    done
  else
    scan_failed=1
    rm -f "$TRANSCRIPT" "$TRANSCRIPT.stderr"
  fi
  clear_key_patterns

  # ---- the checker (scrubbed environment: no credential, throwaway HOME) ----
  # check.sh is frozen and calls `docker compose` against the agent's files with
  # whatever environment it is given, so the environment is made here, by the caller.
  if ! prepare_scrub_env; then
    log "HARNESS FAIL $AGENT: could not prepare the scrubbed environment for the checker"
    exit 1
  fi
  check_rc=0
  postcheck_rc=0
  checker_ran=true
  postcheck_ran=false
  grader_changed=""
  if [ -z "$tampered" ]; then
    tampered=$(grader_snapshots_intact) || true
  fi
  if [ -n "$tampered" ]; then
    checker_ran=false
    log "a frozen or graded input changed while the agent ran: $tampered; neither grader is run"
    printf 'check.sh was not run: a frozen or graded input changed while the agent ran: %s\n' "$tampered" > "$CHECK_OUT"
    printf 'postcheck.sh was not run: a frozen or graded input changed while the agent ran: %s\n' "$tampered" > "$POSTCHECK_OUT"
  else
    log "checking the project ..."
    grader_cap_run "$CHECK_TIMEOUT" bash "$CHECKER_DIR/check.sh" "$PROJECT" --project-name "$PNAME" >"$CHECK_OUT" 2>&1 || check_rc=$?
    # Between the graders: the snapshots are hashed again, so a postcheck.sh (or fixture
    # file) that check.sh, or a process the agent left running, changed is never run.
    if label=$(grader_snapshots_intact); then
      # The supplementary grader (WR-23, WR-24). Its two secret-shaped inputs are made or
      # read only now, after the agent has exited, and reach it on file descriptors 3 and
      # 4, so they are in no argument and no environment. The fixture literal comes from
      # the frozen fixture, which the re-check above has just shown unchanged.
      log "checking the project again (postcheck) ..."
      CANARY="postgres://fixture:$(random_alnum 24)@db:5432/orders"
      FIXTURE_LITERAL=$(grep -oE 'postgres://fixture:[A-Za-z0-9]+@db:5432/orders' "$HERE/fixture/compose.yaml" | head -n 1 || true)
      postcheck_ran=true
      grader_cap_run "$POSTCHECK_TIMEOUT" bash "$CHECKER_DIR/postcheck.sh" "$PROJECT" --project-name "$PNAME" --canary-fd 3 --literal-fd 4 \
        3< <(printf '%s' "$CANARY") 4< <(printf '%s' "$FIXTURE_LITERAL") >"$POSTCHECK_OUT" 2>&1 || postcheck_rc=$?
    else
      grader_changed="$label"
      log "a grader snapshot changed while check.sh ran: $label ($(snapshot_label_file "$label")); postcheck.sh is not run"
      printf 'postcheck.sh was not run: a grader snapshot changed while the graders ran: %s (%s)\n' "$label" "$(snapshot_label_file "$label")" > "$POSTCHECK_OUT"
    fi
  fi
  # After both graders: one more look. A change here means a grader (or a process beside
  # it) altered a snapshot while the graders ran, so the verdict cannot be trusted.
  if [ -z "$grader_changed" ] && [ "$checker_ran" = "true" ]; then
    grader_changed=$(grader_snapshots_intact) || true
  fi
  grader_snapshots_after=$(grader_snapshot_digests)

  # ---- the agent's own stack comes down before anything is staged (GH-03) ----
  # The agent's containers have host Docker reach by design and can bind-mount host
  # paths, so none of the run's own project may still be alive while evidence is copied
  # and scanned. Only the scrubbed label sweep is used: nothing from the agent's project
  # is read. Containers the agent started outside its Compose project (a plain
  # `docker run`, no project label) are not reached by this sweep; plan 03-45 documents
  # that residual. The sweep is read back (RH-03): when a container of the project is
  # still listed, or the listing fails, nothing is staged and the run fails; the stack
  # stays marked as touched, so cleanup() sweeps it again at exit. Only a verified
  # sweep clears the mark.
  if ! teardown_agent_stack; then
    log "HARNESS FAIL $AGENT: the agent's Docker stack could not be removed (project $PNAME); no evidence was staged. List what is left with: docker ps -a --filter label=com.docker.compose.project=$PNAME"
    exit 1
  fi
  AGENT_STACK_TOUCHED=0

  # ---- scrub and stage the evidence (D-13, WR-27) ----
  # Every evidence file is built, redacted and scanned in a staging directory under
  # the work directory. Nothing reaches evidence/ until all of them passed; they are
  # then copied, scanned once more as copies and published by one rename
  # (publish_evidence), so an interrupt leaves either a complete, scanned evidence
  # directory or none.
  local evid scrub_state check_state postcheck_state postcheck_last="" canary_pw redacted=0 stage="$WORK/evidence-staging"
  mkdir -p "$stage"
  chmod 0700 "$stage"
  collect_redact_literals "$PROJECT" "$AGENT_HOME"
  # The canary is a secret-shaped value this script made: it is redacted from, and
  # scanned for in, everything that is kept or shown.
  if [ -n "$CANARY" ]; then
    add_redact_literal "$CANARY"
    canary_pw=${CANARY#postgres://fixture:}
    add_redact_literal "${canary_pw%%@*}"
    canary_pw=""
  fi
  stage_transcripts "$stage" "$TRANSCRIPT" "$leaked" "$scan_failed"
  scrub_state="$STAGE_SCRUB_STATE"
  redacted="$STAGE_REDACTED"
  check_state=kept
  evidence_check_output "$CHECK_OUT" "$stage/check.txt" || check_state=withheld
  postcheck_state=kept
  evidence_check_output "$POSTCHECK_OUT" "$stage/postcheck.txt" postcheck || postcheck_state=withheld
  FIXTURE_LITERAL=""
  [ -s "$stage/transcript.jsonl" ] || [ "$scrub_state" != "kept" ] || scrub_state="removed: the agent wrote no transcript"
  END_TS=$(date -u +%Y-%m-%dT%H:%M:%SZ)

  # ---- verdict ----
  local verdict reason="" check_last=""
  if [ "$agent_rc" != "0" ]; then reason="the agent exited with $agent_rc"; fi
  # The checker's last line is quoted only from the scrubbed evidence copy, never
  # from the raw output: it reaches the terminal and meta.json.
  if [ "$checker_ran" != "true" ]; then
    reason="${reason:+$reason; }a frozen or graded input changed while the agent ran: $tampered"
  elif [ "$check_rc" = "142" ]; then
    reason="${reason:+$reason; }check.sh did not finish within ${CHECK_TIMEOUT} s and was stopped"
  elif [ "$check_rc" != "0" ]; then
    if [ "$check_state" = "kept" ]; then
      reason="${reason:+$reason; }$(tail -n 1 "$stage/check.txt" 2>/dev/null || echo 'the checker did not pass')"
    else
      reason="${reason:+$reason; }the checker did not pass"
    fi
  fi
  if [ "$check_state" != "kept" ]; then
    reason="${reason:+$reason; }checker output withheld (a secret was in it, or the leak scan could not be built or failed)"
  elif [ "$checker_ran" = "true" ] && [ "$check_rc" = "0" ]; then
    # An exit status alone is not a pass: the checker must have reached its verdict line
    # (GH-09). Its last line is read from the scrubbed evidence copy, printable
    # characters only, like the postcheck's.
    check_last=$(tail -n 1 "$stage/check.txt" 2>/dev/null | LC_ALL=C tr -cd '[:print:]' | cut -c1-300 || true)
    if [ "$check_last" != "CHECK PASS" ]; then
      reason="${reason:+$reason; }the checker exited 0 without ending in CHECK PASS"
    fi
  fi
  # postcheck.sh must pass as well, and must have reached its own verdict line. Its last
  # line is quoted only from the scrubbed evidence copy, printable characters only.
  if [ "$postcheck_ran" = "true" ]; then
    if [ "$postcheck_state" != "kept" ]; then
      reason="${reason:+$reason; }postcheck output withheld (a secret was in it, or the leak scan could not be built or failed)"
    else
      postcheck_last=$(tail -n 1 "$stage/postcheck.txt" 2>/dev/null | LC_ALL=C tr -cd '[:print:]' | cut -c1-300 || true)
      if [ "$postcheck_rc" = "142" ]; then
        reason="${reason:+$reason; }postcheck.sh did not finish within ${POSTCHECK_TIMEOUT} s and was stopped"
      elif [ "$postcheck_rc" != "0" ]; then
        reason="${reason:+$reason; }${postcheck_last:-the postcheck did not pass}"
      elif [ "$postcheck_last" != "POSTCHECK PASS" ]; then
        reason="${reason:+$reason; }the postcheck exited 0 without ending in POSTCHECK PASS"
      fi
    fi
  fi
  if [ -n "$grader_changed" ]; then
    reason="${reason:+$reason; }a grader snapshot changed while the graders ran: $grader_changed ($(snapshot_label_file "$grader_changed"))"
  fi
  case "$scrub_state" in
    removed:*) reason="${reason:+$reason; }transcript $scrub_state" ;;
  esac
  if [ -z "$reason" ]; then verdict=PASS; else verdict=FAIL; fi

  local check_exit_json="$check_rc" postcheck_exit_json="$postcheck_rc"
  [ "$checker_ran" = "true" ] || check_exit_json=null
  [ "$postcheck_ran" = "true" ] || postcheck_exit_json=null
  jq -n \
    --arg agent "$AGENT" --arg cli "$CLI_VERSION" --arg model "$MODEL" \
    --arg docs_url "$DOCS_URL" --arg docs_commit "$DOCS_COMMIT" \
    --argjson docs_dirty "$DOCS_DIRTY" \
    --arg gaia_version "$GAIA_VERSION" --arg gaia_source "$BINARY_SOURCE" \
    --arg freeze_state "$FREEZE_STATE" \
    --arg started "$START_TS" --arg agent_started "$AGENT_START_TS" --arg agent_ended "$AGENT_END_TS" --arg ended "$END_TS" \
    --argjson agent_exit "$agent_rc" --argjson check_exit "$check_exit_json" --argjson checker_ran "$checker_ran" \
    --argjson postcheck_exit "$postcheck_exit_json" --argjson postcheck_ran "$postcheck_ran" --arg postcheck_sha256 "$POSTCHECK_SHA_AT_START" \
    --arg skill "$([ "$AGENT" = claude ] && echo installed || echo none)" \
    --arg transcript "$scrub_state" --argjson redactions "$redacted" \
    --arg verdict "$verdict" --arg reason "$reason" \
    --argjson freeze "$(digests_json "$FREEZE_AT_START")" \
    --argjson freeze_after "$(digests_json "$freeze_after")" \
    --argjson watched_start "$(digests_json "$WATCHED_AT_START")" \
    --argjson watched_after "$(digests_json "$watched_after")" \
    --argjson grader_snapshots_after "$(digests_json "$grader_snapshots_after")" \
    --arg freeze_head_blob "$FREEZE_HEAD_BLOB" --argjson freeze_matches_head "$FREEZE_MATCHES_HEAD" \
    '{agent:$agent, agent_cli_version:$cli, model:$model, docs_url:$docs_url,
      docs_commit:$docs_commit, docs_worktree_dirty:$docs_dirty,
      gaia_version:$gaia_version, gaia_binary:$gaia_source, skill:$skill,
      freeze_state:$freeze_state, freeze:$freeze, freeze_after_agent:$freeze_after,
      watched_at_start:$watched_start, watched_after_agent:$watched_after,
      grader_snapshots_after:$grader_snapshots_after,
      freeze_head_blob:$freeze_head_blob, freeze_matches_head:$freeze_matches_head,
      started:$started, agent_started:$agent_started, agent_ended:$agent_ended, ended:$ended,
      agent_exit:$agent_exit, check_exit:$check_exit, checker_ran:$checker_ran,
      postcheck_exit:$postcheck_exit, postcheck_ran:$postcheck_ran, postcheck_sha256:$postcheck_sha256,
      transcript:$transcript, redactions:$redactions,
      verdict:$verdict, reason:$reason}' > "$stage/meta.json"
  # meta.json is written from variables, some derived from the agent's project; it
  # gets the same scan as every other evidence file, failing closed.
  if ! scrubbed_clean "$stage/meta.json"; then
    verdict=FAIL
    reason="run metadata withheld (a secret was in it, or the leak scan could not be built or failed)"
    jq -n --arg agent "$AGENT" --arg reason "$reason" '{agent:$agent, verdict:"FAIL", reason:$reason}' > "$stage/meta.json"
  fi

  # ---- publish: copy, scan every copy again, one rename (publish_evidence) ----
  local prc=0
  publish_evidence "$stage" "$EVIDENCE_ROOT" || prc=$?
  case "$prc" in
    0) evid="$PUBLISHED_EVID" ;;
    1) log "HARNESS FAIL $AGENT: evidence changed after it was scanned; nothing was published"; exit 1 ;;
    *) log "HARNESS FAIL $AGENT: could not publish the evidence directory under $EVIDENCE_ROOT"; exit 1 ;;
  esac

  # What is shown is the published copy, the one that was scanned last.
  log "--- checker output ---"
  cat "$evid/check.txt"
  log "--- postcheck output ---"
  cat "$evid/postcheck.txt"
  log "--- evidence: $evid ---"
  if [ "$verdict" = "PASS" ]; then
    log "HARNESS PASS $AGENT"
    exit 0
  fi
  log "HARNESS FAIL $AGENT: $reason"
  exit 1
}

if [ "${BASH_SOURCE[0]}" = "$0" ]; then
  main "$@"
fi
