#!/usr/bin/env bash
# Point every version pin at one release: the tag in apps/docs/data/release.yaml,
# the versions the guide pages state, gaia_version in the Ansible inventories, and
# the REF= line of every example download in the guides and the language skills.
#
#   make release-pins VERSION=1.2.3
#
# Run it in the commit you are about to tag: the pages then name the release they
# ship with, and download the examples of that release instead of main.
# apps/docs/test/release-pin.test.mjs fails when a pin is left behind.
#
# The downloads must all say REF=main, or all the current tag. Otherwise the
# script names them and changes nothing.
#
# Not touched: since.yaml (which release a command first shipped in) is history.
# The client versions, in examples/ and on the pages, move in a follow-up change:
# a commit cannot contain its own Go module version, and the npm and crates
# packages are published after the tag (apps/docs/README.md).
#
# Environment:
#   RELEASE_PINS_ROOT   the tree to change (default: this repository)
set -euo pipefail

version=${1:-}
if ! printf '%s\n' "$version" | grep -Eqx '[0-9]+\.[0-9]+\.[0-9]+(-[a-z]+(\.[0-9]+)?)?'; then
  echo "usage: make release-pins VERSION=x.y.z   (no leading v, for example 1.2.3 or 1.2.3-rc.1)" >&2
  exit 2
fi

root=${RELEASE_PINS_ROOT:-$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)}
cd "$root"

# edit FILE SED_EXPRESSION...: sed -i differs between GNU and BSD, so write a copy.
edit() {
  local file=$1 tmp
  shift
  tmp=$(mktemp)
  sed -E "$@" "$file" >"$tmp"
  if ! cmp -s "$tmp" "$file"; then
    cat "$tmp" >"$file"
    echo "  $file"
  fi
  rm -f "$tmp"
}

old=$(sed -n 's/^tag:[[:space:]]*v\([^[:space:]]*\)[[:space:]]*$/\1/p' apps/docs/data/release.yaml)
if [ -z "$old" ]; then
  echo "apps/docs/data/release.yaml has no 'tag: v<version>' line" >&2
  exit 1
fi
old_re=${old//./\\.}

# The pages and language skills that may download an example, one per line.
ref_sources() {
  find apps/docs/content apps/docs/test/guides -name '*.md' | sort
  find .claude/skills -path '.claude/skills/consuming-gaia-secrets*/SKILL.md' | sort
}

# download_refs FILE...: one "file<TAB>ref" line for each REF= line of a block
# that downloads an examples/<name> folder, and "file<TAB>-" for such a block
# without one. A REF= anywhere else is not a download's and is not listed.
download_refs() {
  awk '
    FNR == 1 { inside = 0 }
    /^[[:space:]]*```/ { if (inside && !found) print FILENAME "\t-"; inside = 0; next }
    /^[[:space:]]*# step: download .*example\// { inside = 1; found = 0; next }
    inside && /^[[:space:]]*REF=/ { sub(/^[[:space:]]*REF=/, ""); print FILENAME "\t" $0; found = 1 }
  ' "$@"
}

# Check the downloads before anything changes, so a refusal leaves the tree as it was.
sources=()
while IFS= read -r file; do
  sources+=("$file")
done < <(ref_sources)
refs=$(download_refs "${sources[@]}")
if [ -z "$refs" ]; then
  echo "no example download with a REF= line in the guides or the language skills" >&2
  exit 1
fi
stray=$(printf '%s\n' "$refs" | awk -F'\t' -v tag="v$old" '$2 != "main" && $2 != tag')
if [ -n "$stray" ] || [ "$(printf '%s\n' "$refs" | cut -f2 | sort -u | wc -l)" -ne 1 ]; then
  echo "the example downloads must all say REF=main, or all REF=v$old (the tag in apps/docs/data/release.yaml):" >&2
  printf '%s\n' "$refs" | awk -F'\t' '{ print "  " $1 ": " ($2 == "-" ? "no REF= line" : "REF=" $2) }' >&2
  exit 1
fi

echo "Release pins: $old -> $version"
edit apps/docs/data/release.yaml -e "s/^tag:.*/tag: v$version/"
for file in deploy/ansible/inventories/*/group_vars/all.yml; do
  edit "$file" -e "s/^gaia_version:.*/gaia_version: \"$version\"/"
done
while IFS= read -r file; do
  edit "$file" -e "s/((^|[^A-Za-z_])VERSION=|gaia_version=|^Gaia )$old_re([[:space:]]|\$)/\\1$version\\3/g"
done < <(find apps/docs/content apps/docs/test/guides -name '*.md' | sort)
# Only inside a download block, from its marker line to the closing fence.
while IFS= read -r file; do
  edit "$file" -e '/^[[:space:]]*# step: download .*example\//,/^[[:space:]]*```/ s/^([[:space:]]*)REF=.*$/\1REF=v'"$version"'/'
done < <(printf '%s\n' "$refs" | cut -f1 | sort -u)
