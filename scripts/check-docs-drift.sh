#!/usr/bin/env bash
# Docs drift gate (REF-04, D-16): regenerate the reference and fail when the
# result differs from what is committed.
#
# The generator rewrites files under apps/docs (CLI pages, gRPC pages, the config
# page, troubleshooting, generated/site.json). After it runs, `git status` for
# that path must be empty: no modified file (including a whitespace-only or
# trailing-newline change), no deleted file, no new untracked file. Anything else
# means a flag, RPC or config field changed without regenerating, or a generated
# page was removed by hand, and the gate fails naming each file and the fix.
#
# Used by `make docs-check-drift` and by the `docs-drift` CI job.
#
# Environment:
#   DOCS_REGEN_CMD    the regenerate command, run with bash -c (default: make docs-generate)
#   DOCS_DRIFT_PATH   the path checked for differences (default: apps/docs)
#
# Exit status: 0 no drift (and nothing is printed), 1 drift, 2 the generator or
# git could not run. The gate never stages, commits or pushes anything.
set -euo pipefail

REGEN_CMD=${DOCS_REGEN_CMD:-make docs-generate}
SCOPE=${DOCS_DRIFT_PATH:-apps/docs}
FIX_CMD='make docs-generate'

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

if ! root=$(git rev-parse --show-toplevel 2>/dev/null); then
  echo "docs drift check failed: not inside a git working tree" >&2
  exit 2
fi
cd "$root"

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The generator's own output is shown only when it fails, so a clean run is silent.
if ! bash -c "$REGEN_CMD" >"$work/generate.log" 2>&1; then
  echo "docs generation failed: '$REGEN_CMD' did not complete; the generated files cannot be compared" >&2
  sed 's/^/  | /' "$work/generate.log" >&2
  exit 2
fi

if ! git status --porcelain --untracked-files=all -z -- "$SCOPE" >"$work/status" 2>"$work/status.err"; then
  echo "docs drift check failed: git status could not read '$SCOPE'" >&2
  sed 's/^/  | /' "$work/status.err" >&2
  exit 2
fi

: >"$work/annotations"
: >"$work/human"
count=0
while IFS= read -r -d '' entry; do
  xy=${entry:0:2}
  path=${entry:3}
  case "$xy" in
    '??') state=untracked ;;
    *D*) state=deleted ;;
    *R* | *C*)
      state=renamed
      # A rename or copy carries its original path in the next field; skip it.
      IFS= read -r -d '' _original || true
      ;;
    *) state=modified ;;
  esac
  count=$((count + 1))
  printf '::error file=%s::stale generated file (%s)\n' "$(esc_prop "$path")" "$state" >>"$work/annotations"
  printf '  %-9s %q\n' "$state" "$path" >>"$work/human"
done <"$work/status"

if [ "$count" -eq 0 ]; then
  exit 0
fi

printf "::error title=Generated docs are stale::%d generated file(s) differ from the generator output. Run '%s' and commit the result.\n" "$count" "$FIX_CMD"
cat "$work/annotations"
echo
echo "Generated docs are stale: $count file(s) under $SCOPE differ from what the generator produces."
cat "$work/human"
if stat=$(git --no-pager diff --stat --no-color -- "$SCOPE" 2>/dev/null) && [ -n "$stat" ]; then
  echo
  echo "$stat"
fi
echo
echo "Fix: run '$FIX_CMD' and commit the result."
exit 1
