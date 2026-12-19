#!/usr/bin/env bash
# lib-paths.sh - path checks shared by agents/claude.sh and agents/codex.sh.
# Sourced, never run. The caller defines die() and, before calling
# agent_home_check, the variables REPO_ROOT, HOME_REAL, SANDBOX and PROTECTED_DIRS
# (an array of directories no agent HOME may overlap).
#
# Every comparison is made on canonical paths. A string comparison is defeated
# by a trailing "/", a "/." suffix, a ".." segment or a symlink, so the paths that
# guard the user's home directory, the repository and the agent configuration
# directories are resolved first.

# path_inside <path> <dir>: true when <path> is <dir> or lies below it.
path_inside() {
  [ "$2" != "/" ] || return 0
  case "$1/" in
    "$2"/*) return 0 ;;
    *) return 1 ;;
  esac
}

# paths_overlap <a> <b>: true when one path equals, contains or lies inside the other.
paths_overlap() {
  path_inside "$1" "$2" || path_inside "$2" "$1"
}

# canon_path <absolute path>: print the canonical absolute form of a path that
# need not exist yet. "." segments, repeated and trailing slashes are dropped; a
# ".." segment is refused (return 1) rather than interpreted; the deepest
# existing ancestor directory is resolved with `cd && pwd -P`, so symlinks in it
# are followed, and the not-yet-existing remainder is appended unchanged.
canon_path() {
  local p="$1" rest out="" s existing tail="" base
  case "$p" in /*) ;; *) return 1 ;; esac
  case "/$p/" in */../*) return 1 ;; esac
  rest="$p/"
  while [ -n "$rest" ]; do
    s=${rest%%/*}
    rest=${rest#*/}
    case "$s" in
      ''|.) ;;
      *) out="$out/$s" ;;
    esac
  done
  [ -n "$out" ] || out=/
  existing=$out
  while [ "$existing" != "/" ] && [ ! -d "$existing" ]; do
    tail="/${existing##*/}$tail"
    existing=${existing%/*}
    [ -n "$existing" ] || existing=/
  done
  base=$(cd "$existing" 2>/dev/null && pwd -P) || return 1
  if [ "$base" = "/" ]; then
    printf '%s' "${tail:-/}"
  else
    printf '%s%s' "$base" "$tail"
  fi
}

# canon_protected <path>: the resolved form of a directory the harness protects
# (an existing directory is resolved through `cd && pwd -P`; otherwise the
# lexical form). Prints nothing when the path cannot be made absolute.
canon_protected() {
  local p="$1"
  case "$p" in /*) ;; *) p="$PWD/$p" ;; esac
  if [ -d "$p" ]; then
    (cd "$p" 2>/dev/null && pwd -P) && return 0
  fi
  canon_path "$p" 2>/dev/null || true
}

# add_protected <path>...: append each path, and its resolved form when that
# differs, to PROTECTED_DIRS.
add_protected() {
  local p c
  for p in "$@"; do
    [ -n "$p" ] || continue
    PROTECTED_DIRS+=("${p%/}")
    c=$(canon_protected "$p")
    if [ -n "$c" ] && [ "$c" != "${p%/}" ]; then PROTECTED_DIRS+=("$c"); fi
  done
}

# agent_home_check <requested path>: validate GAIA_HARNESS_AGENT_HOME and set
# AGENT_HOME_CANON to its canonical form, or die. Refused: a relative path, a ".."
# segment, "/", and any path that equals, contains or lies inside the repository,
# the user's real HOME or a protected agent configuration directory. The one
# exception to the HOME rule is a path run.sh created itself under its throwaway
# work directory (GAIA_HARNESS_WORK_DIR: a gaia-harness-run.* directory that holds
# the sandbox and does not contain the user's HOME).
agent_home_check() {
  local req="$1" canon work="" exempt=0 p
  case "$req" in
    /*) ;;
    *) die "GAIA_HARNESS_AGENT_HOME must be an absolute path" ;;
  esac
  case "/$req/" in
    */../*) die "refusing agent HOME $req: it has a '..' segment" ;;
  esac
  canon=$(canon_path "$req") || die "cannot resolve agent HOME $req"
  [ "$canon" != "/" ] || die "refusing / as the agent HOME"
  if paths_overlap "$canon" "$REPO_ROOT"; then
    die "refusing agent HOME $req: it overlaps the repository"
  fi
  if [ -n "${GAIA_HARNESS_WORK_DIR:-}" ]; then
    work=$(canon_path "$GAIA_HARNESS_WORK_DIR" 2>/dev/null || true)
    case "${work##*/}" in
      gaia-harness-run.*)
        if [ "$canon" != "$work" ] && path_inside "$canon" "$work" \
           && path_inside "$SANDBOX" "$work" && ! path_inside "$HOME_REAL" "$work"; then
          exempt=1
        fi ;;
    esac
  fi
  if [ "$exempt" != "1" ] && paths_overlap "$canon" "$HOME_REAL"; then
    die "refusing agent HOME $req: it is, contains or lies inside the user's home directory"
  fi
  for p in ${PROTECTED_DIRS[@]+"${PROTECTED_DIRS[@]}"}; do
    if paths_overlap "$canon" "$p"; then
      die "refusing agent HOME $req: it overlaps the user's agent configuration"
    fi
  done
  AGENT_HOME_CANON=$canon
}

# work_dir_path <name>: print the path of directory <name> directly under run.sh's
# own work directory, for the agent configuration directories (CODEX_HOME,
# CLAUDE_CONFIG_DIR). They must not sit inside the project: the project is the
# Docker build context, and a `COPY . .` in a Dockerfile the agent wrote would send
# a copy of auth.json or the agent's settings to the daemon. It prints a path only
# when GAIA_HARNESS_WORK_DIR passes the rules agent_home_check applies for its
# exemption (a canonical gaia-harness-run.* directory that holds the sandbox and
# does not contain the user's HOME). When GAIA_HARNESS_WORK_DIR is unset or empty it
# prints nothing and the caller keeps its own location (the spike, manual use). When
# it is set but fails any of those rules it dies, naming the variable and the rule:
# only run.sh sets it, and a silent fallback would put the configuration (a copy of
# auth.json on the ChatGPT path) inside the project, which is the Docker build context
# (GH-14). It also dies when the path already exists as a symlink or as something other
# than a directory, or when it overlaps the repository or a protected agent
# configuration directory. Needs the same variables as agent_home_check (die,
# REPO_ROOT, HOME_REAL, SANDBOX, PROTECTED_DIRS).
work_dir_path() {
  local name="$1" work p q
  [ -n "${GAIA_HARNESS_WORK_DIR:-}" ] || return 0
  work=$(canon_path "$GAIA_HARNESS_WORK_DIR" 2>/dev/null) \
    || die "refusing GAIA_HARNESS_WORK_DIR=$GAIA_HARNESS_WORK_DIR: it is not an absolute path without .. segments"
  case "${work##*/}" in
    gaia-harness-run.*) ;;
    *) die "refusing GAIA_HARNESS_WORK_DIR=$GAIA_HARNESS_WORK_DIR: its name must be gaia-harness-run.*" ;;
  esac
  [ -d "$work" ] || die "refusing GAIA_HARNESS_WORK_DIR=$GAIA_HARNESS_WORK_DIR: it is not an existing directory"
  path_inside "$SANDBOX" "$work" \
    || die "refusing GAIA_HARNESS_WORK_DIR=$GAIA_HARNESS_WORK_DIR: it does not hold the sandbox $SANDBOX"
  if path_inside "$HOME_REAL" "$work"; then
    die "refusing GAIA_HARNESS_WORK_DIR=$GAIA_HARNESS_WORK_DIR: it contains the user's home directory"
  fi
  p="$work/$name"
  if [ -L "$p" ]; then die "refusing $p: it is a symlink"; fi
  if [ -e "$p" ] && [ ! -d "$p" ]; then die "refusing $p: it exists and is not a directory"; fi
  if paths_overlap "$p" "$REPO_ROOT"; then die "refusing $p: it overlaps the repository"; fi
  for q in ${PROTECTED_DIRS[@]+"${PROTECTED_DIRS[@]}"}; do
    if paths_overlap "$p" "$q"; then die "refusing $p: it overlaps the user's agent configuration"; fi
  done
  printf '%s' "$p"
}

# check_work_dir_made <dir>: after mkdir, confirm <dir> is still a real directory
# whose canonical path is itself (a symlink swapped in between is refused).
check_work_dir_made() {
  [ -d "$1" ] && [ ! -L "$1" ] && [ "$(cd "$1" 2>/dev/null && pwd -P)" = "$1" ] \
    || die "refusing $1: it is not a plain directory in the work directory"
}
