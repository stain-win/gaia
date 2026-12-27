#!/usr/bin/env bash
# Proto drift gate (INTEG-07, D-05): regenerate every file that comes from a
# .proto and fail when the result differs from what is committed.
#
# The generated Go, Rust and copied .proto files are committed, and the guide
# runs build from them without running protoc. A .proto edited without
# regenerating would leave every integration run green while testing the old
# wire format.
#
# The generators rewrite the files in place. Each path is then compared with the
# index: a modified, deleted or untracked file is drift. The one difference
# ignored is a generator or protoc version line in the header of a generated Go
# file. Like the docs drift gate it leaves the regenerated files where they are,
# so that a developer can commit them.
#
# Used by `make proto-check-drift` and by the `proto-drift` CI job.
#
# Environment:
#   PROTO_REGEN_CMD     the regenerate command, run with bash -c (default: make proto-generate)
#   PROTO_DRIFT_PATHS   the paths checked, space separated
#
# Exit status: 0 no drift (and nothing is printed), 1 drift, 2 a tool has the
# wrong version, or a generator or git could not run. The gate never stages,
# commits or pushes anything.
set -euo pipefail

# The versions the committed headers name. The CI job installs the same ones;
# apps/docs/test/ci-workflow.test.mjs reads these lines and compares.
PROTOC_VERSION=29.3
PROTOC_GEN_GO_VERSION=v1.36.7
PROTOC_GEN_GO_GRPC_VERSION=1.5.1

REGEN_CMD=${PROTO_REGEN_CMD:-make proto-generate}
SCOPE=${PROTO_DRIFT_PATHS:-apps/gaia/proto libs/go/proto libs/js/proto libs/rust/proto libs/rust/src/proto.rs}
FIX_CMD='make proto-generate'

# GitHub workflow commands: a file name is data from the working tree, so it is
# escaped before it reaches a `::error` line and cannot start a command of its own.
esc_data() {
  local s=$1
  s=${s//\%/%25}
  s=${s//$'\r'/%0D}
  s=${s//$'\n'/%0A}
  printf '%s' "$s"
}
esc_prop() {
  local s
  s=$(esc_data "$1")
  s=${s//:/%3A}
  s=${s//,/%2C}
  printf '%s' "$s"
}

# The last word of the first line of `<tool> --version`, or "none".
require_version() {
  local tool=$1 wanted=$2 found
  found=$("$tool" --version 2>/dev/null | awk 'NR == 1 { print $NF }') || found=''
  if [ "$found" != "$wanted" ]; then
    echo "proto drift check failed: $tool: wanted $wanted, found ${found:-none}" >&2
    exit 2
  fi
}

require_version protoc "$PROTOC_VERSION"
require_version protoc-gen-go "$PROTOC_GEN_GO_VERSION"
require_version protoc-gen-go-grpc "$PROTOC_GEN_GO_GRPC_VERSION"

if ! root=$(git rev-parse --show-toplevel 2>/dev/null); then
  echo "proto drift check failed: not inside a git working tree" >&2
  exit 2
fi
cd "$root"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The generators' own output is shown only when they fail, so a clean run is silent.
if ! bash -c "$REGEN_CMD" >"$work/generate.log" 2>&1; then
  echo "proto generation failed: '$REGEN_CMD' did not complete; the generated files cannot be compared" >&2
  sed 's/^/  | /' "$work/generate.log" >&2
  exit 2
fi

# The paths are a space separated list, never glob patterns.
set -f
# shellcheck disable=SC2086
if ! git diff --no-renames --name-status -z -- $SCOPE >"$work/changed" 2>"$work/git.err" ||
  ! git ls-files --others --exclude-standard -z -- $SCOPE >"$work/untracked" 2>>"$work/git.err"; then
  echo "proto drift check failed: git could not compare '$SCOPE'" >&2
  sed 's/^/  | /' "$work/git.err" >&2
  exit 2
fi
set +f

# A generated Go file without the version lines of its header (the comment block
# above the first blank line). The added last line keeps a changed trailing
# newline visible, which awk would otherwise hide.
without_versions() {
  { cat; printf '\nEND\n'; } | awk '
    BEGIN { header = 1 }
    /^$/ || /^package / { header = 0 }
    header && /^\/\/[ \t]+(- )?protoc(-gen-go(-grpc)?)?[ \t]+(v[0-9]+\.[0-9]+\.[0-9]+|\(unknown\))$/ { next }
    { print }'
}

only_versions_differ() {
  case $1 in
    *.go) ;;
    *) return 1 ;;
  esac
  git cat-file blob ":$1" | without_versions >"$work/indexed" || return 1
  without_versions <"$1" >"$work/generated" || return 1
  cmp -s "$work/indexed" "$work/generated"
}

: >"$work/annotations"
: >"$work/human"
count=0
report() {
  count=$((count + 1))
  printf '::error file=%s::stale generated file (%s)\n' "$(esc_prop "$2")" "$1" >>"$work/annotations"
  printf '  %-9s %q\n' "$1" "$2" >>"$work/human"
}

while IFS= read -r -d '' status && IFS= read -r -d '' path; do
  case $status in
    D) report deleted "$path" ;;
    M) only_versions_differ "$path" || report modified "$path" ;;
    *) report modified "$path" ;;
  esac
done <"$work/changed"
while IFS= read -r -d '' path; do
  report untracked "$path"
done <"$work/untracked"

if [ "$count" -eq 0 ]; then
  exit 0
fi

printf "::error title=Generated proto files are stale::%d generated file(s) differ from the generator output. Run '%s' and commit the result.\n" "$count" "$FIX_CMD"
cat "$work/annotations"
echo
echo "Generated proto files are stale: $count file(s) differ from what the generators produce."
cat "$work/human"
echo
echo "Fix: run '$FIX_CMD' and commit the result."
exit 1
