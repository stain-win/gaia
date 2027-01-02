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
# A language skill whose REF= line moves gets its next patch version: in its
# header, on its page and on the skills index, with a changelog entry on the page.
# CI refuses a changed skill that keeps its version (check-skill-versions.mjs).
#
# Not touched: since.yaml (which release a command first shipped in) is history.
# The client versions, in examples/ and on the pages, move in a follow-up change:
# a commit cannot contain its own Go module version, and the npm and crates
# packages are published after the tag. After the release, see
# apps/docs/content/contributing/releasing.md.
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
# `edited` then says whether the file changed.
edit() {
  local file=$1 tmp
  shift
  tmp=$(mktemp)
  sed -E "$@" "$file" >"$tmp"
  edited=
  if ! cmp -s "$tmp" "$file"; then
    cat "$tmp" >"$file"
    echo "  $file"
    edited=yes
  fi
  rm -f "$tmp"
}

skills_index=apps/docs/content/skills/index.md

# The page of the skill in FILE (.claude/skills/<name>/SKILL.md).
skill_page() {
  local name=${1%/SKILL.md}
  echo "apps/docs/content/skills/${name##*/}.md"
}

# metadata.version of a skill file, from its header only.
skill_version() {
  sed -n '2,/^---$/ s/^  version: "\([0-9][0-9]*\.[0-9][0-9]*\.[0-9][0-9]*\)"$/\1/p' "$1"
}

# What bump_skill needs, checked before anything changes.
check_skill() {
  local file=$1 name page current current_re
  name=${file%/SKILL.md}
  name=${name##*/}
  page=$(skill_page "$file")
  current=$(skill_version "$file")
  if ! printf '%s\n' "$current" | grep -Eqx '[0-9]+\.[0-9]+\.[0-9]+'; then
    echo "$file: the header needs one line '  version: \"x.y.z\"'" >&2
    return 1
  fi
  current_re=${current//./\\.}
  if ! grep -qx '## Changelog' "$page" || ! grep -Eq "^Version $current_re\\." "$page"; then
    echo "$page: needs the line 'Version $current.' and a '## Changelog' section" >&2
    return 1
  fi
  if ! grep -Eq "^- \\[$name\\]\\(.* Version $current_re\\." "$skills_index"; then
    echo "$skills_index: the item of $name needs 'Version $current.'" >&2
    return 1
  fi
}

# A changed skill is a new version of it (D-18): raise the patch part in its
# header, on its page and on the index, and put a changelog entry on top.
bump_skill() {
  local file=$1 name page from from_re to tmp
  name=${file%/SKILL.md}
  name=${name##*/}
  page=$(skill_page "$file")
  from=$(skill_version "$file")
  from_re=${from//./\\.}
  to=${from%.*}.$((10#${from##*.} + 1))
  edit "$file" -e "2,/^---\$/ s/^  version: \"$from_re\"\$/  version: \"$to\"/"
  tmp=$(mktemp)
  awk -v to="$to" -v tag="v$version" '
    { print }
    $0 == "## Changelog" { printf "\n### %s\n\nThe example code is taken from %s.\n", to, tag }
  ' "$page" >"$tmp"
  cat "$tmp" >"$page"
  rm -f "$tmp"
  edit "$page" -e "s/^Version $from_re\\./Version $to./"
  edit "$skills_index" -e "/^- \\[$name\\]\\(/ s/ Version $from_re\\./ Version $to./"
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
while IFS= read -r file; do
  case $file in .claude/skills/*) check_skill "$file" || exit 1 ;; esac
done < <(printf '%s\n' "$refs" | cut -f1 | sort -u)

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
  case $file:$edited in .claude/skills/*:yes) bump_skill "$file" ;; esac
done < <(printf '%s\n' "$refs" | cut -f1 | sort -u)
