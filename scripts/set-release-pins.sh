#!/usr/bin/env bash
# Point every version pin at one release: the tag in apps/docs/data/release.yaml,
# the versions the guide pages state, and gaia_version in the Ansible inventories.
#
#   make release-pins VERSION=1.2.3
#
# Run it in the commit you are about to tag: the pages then name the release they
# ship with. apps/docs/test/release-pin.test.mjs fails when a pin is left behind.
# since.yaml (which release a command first shipped in) is history and is not
# touched.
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

echo "Release pins: $old -> $version"
edit apps/docs/data/release.yaml -e "s/^tag:.*/tag: v$version/"
for file in deploy/ansible/inventories/*/group_vars/all.yml; do
  edit "$file" -e "s/^gaia_version:.*/gaia_version: \"$version\"/"
done
while IFS= read -r file; do
  edit "$file" -e "s/((^|[^A-Za-z_])VERSION=|gaia_version=|^Gaia )$old_re([[:space:]]|\$)/\\1$version\\3/g"
done < <(find apps/docs/content apps/docs/test/guides -name '*.md' | sort)
