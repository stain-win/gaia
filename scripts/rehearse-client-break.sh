#!/usr/bin/env bash
# Rehearse a wire break (ROADMAP Phase 4, criterion 5; D-24, D-29): break the
# wire format on purpose and check that CI's own commands catch it, and that a
# client waiver lets it through only on the stated terms.
#
# Run it before trusting a change to the guide runner
# (apps/docs/scripts/run-guide.mjs), to the client swap or to the waiver:
#
#   make rehearse-client-break
#
# It is a manual tool, not a CI job: it repeats four full guide runs and takes
# well over ten minutes.
#
# It clones the current commit (uncommitted changes are not rehearsed) into a
# temporary directory and works only there. In the clone, field `Secret.value`
# gets another number in both .proto files, the generated files are rebuilt, and
# `integration-go` runs four times:
#
#   1. as committed, no waiver    fails in the hero page: the value arrives empty
#   2. against libs/, no waiver   fails in the hero page too, which still uses the
#                                 published client, so an unwaived break cannot merge
#   3. as committed, Go waiver    passes and says it was waived
#   4. against libs/, Go waiver   passes without the waiver being used
#
# The hero page tags its daemon image gaia-hero:local, a name shared with the
# developer's own stack and every other guide run. The clone uses a tag of its
# own, so the broken daemon is never behind the shared one. On exit, also when
# interrupted, the script removes the clone, the runs' sandboxes, that tag, and
# whatever carries the Compose project name of one of its four runs. It stops and
# removes nothing else.
#
# Environment:
#   REHEARSAL_LOG_DIR   keep the logs: they are copied there before the clone goes
#
# Exit status: 0 all four outcomes as expected, 1 one of them differs, 2 the
# rehearsal could not be set up.
set -euo pipefail

SPEC=integration-go
MESSAGE='production/database_url is empty'
HERO_TAG=gaia-hero:local
HERO_PAGE=content/deployment/docker-compose.md
CLIENT_MODULE=github.com/stain-win/gaia/libs/go

say() { printf 'rehearsal: %s\n' "$*"; }
die() {
  printf 'rehearsal: %s\n' "$*" >&2
  exit 2
}

for tool in git docker go node npm make protoc cargo jq; do
  command -v "$tool" >/dev/null 2>&1 || die "$tool is not on PATH"
done
docker info >/dev/null 2>&1 || die 'Docker is not running'

ROOT=$(git -C "$(dirname "$0")" rev-parse --show-toplevel)
COMMIT=$(git -C "$ROOT" rev-parse HEAD)
WORK=$(mktemp -d "${TMPDIR:-/tmp}/gaia-rehearsal.XXXXXX")
WORK=$(cd "$WORK" && pwd -P)
CLONE=$WORK/clone
PROJECTS=$WORK/projects
# The runs' sandboxes go here, so that one an interrupted run leaves behind is
# removed with the rest.
SANDBOXES=$WORK/sandboxes
mkdir "$SANDBOXES"
# Unique to this run, and a valid image name.
TAG="$(basename "$WORK" | tr '.[:upper:]' '-[:lower:]'):local"
CHILD=''
: >"$PROJECTS"

# For a missing image `inspect` prints an empty line, so only its status counts.
image_id() {
  local id
  id=$(docker image inspect -f '{{.Id}}' "$1" 2>/dev/null) || id=none
  printf '%s\n' "$id"
}

# The ids of the images this run built: the ones Compose labelled with one of
# its project names, and the daemon image behind its own tag.
built_ids() {
  local project
  image_id "$TAG"
  while IFS= read -r project; do
    docker images -q --no-trunc --filter "label=com.docker.compose.project=$project"
  done <"$PROJECTS"
}

# Remove what the four runs left behind, by their project names only. A guide's
# `down -v` keeps the images it built.
remove_built() {
  local project filter id ref
  if [ "$(image_id "$TAG")" != none ]; then
    docker rmi "$TAG" >/dev/null || say "could not remove image $TAG" >&2
  fi
  while IFS= read -r project; do
    filter="label=com.docker.compose.project=$project"
    for id in $(docker ps -aq --filter "$filter"); do
      docker rm -f "$id" >/dev/null || say "could not remove container $id of $project" >&2
    done
    for id in $(docker volume ls -q --filter "$filter"); do
      docker volume rm "$id" >/dev/null || say "could not remove volume $id of $project" >&2
    done
    for id in $(docker network ls -q --filter "$filter"); do
      docker network rm "$id" >/dev/null || say "could not remove network $id of $project" >&2
    done
    docker images --filter "$filter" --format '{{.Repository}}:{{.Tag}} {{.ID}}' |
      while read -r ref id; do
        case $ref in *'<none>'*) ref=$id ;; esac
        docker rmi "$ref" >/dev/null || say "could not remove image $ref of $project" >&2
      done
    # The runner removes its proof image itself, except when interrupted there.
    ref=gaia-guide-proof-${project#gaia-guide-}
    if [ "$(image_id "$ref")" != none ]; then
      docker rmi "$ref" >/dev/null || say "could not remove image $ref" >&2
    fi
  done <"$PROJECTS"
}

cleanup() {
  trap '' INT TERM HUP
  remove_built || say 'some images or containers of this run may be left' >&2
  if [ -n "${REHEARSAL_LOG_DIR:-}" ]; then
    mkdir -p "$REHEARSAL_LOG_DIR" && cp "$WORK"/*.log "$REHEARSAL_LOG_DIR"/ || say 'could not keep the logs' >&2
  fi
  rm -rf "$WORK"
}

# A running guide is told once, and waited for: it runs its teardowns itself.
interrupted() {
  trap '' INT TERM HUP
  say 'interrupted; stopping the running guide' >&2
  if [ -n "$CHILD" ]; then
    kill -TERM "$CHILD" 2>/dev/null || true
    wait "$CHILD" 2>/dev/null || true
  fi
  exit "$1"
}
trap cleanup EXIT
trap 'interrupted 130' INT
trap 'interrupted 143' TERM
trap 'interrupted 129' HUP

# Run one setup step quietly; show its output only when it fails.
step() {
  local what=$1
  shift
  say "$what"
  if ! "$@" >>"$WORK/setup.log" 2>&1; then
    tail -n 40 "$WORK/setup.log" >&2
    die "$what failed"
  fi
}

# Replace in one file of the clone, and fail when no line was replaced.
edit() {
  local file=$CLONE/$1 expression=$2
  sed "$expression" "$file" >"$WORK/edited"
  if cmp -s "$file" "$WORK/edited"; then die "nothing was replaced in $1"; fi
  cat "$WORK/edited" >"$file"
}

hero_before=$(image_id "$HERO_TAG")

unset GOOS GOARCH
export GOWORK=off
step "cloning commit $COMMIT" git clone --quiet --no-hardlinks "$ROOT" "$CLONE"
step 'checking it out' git -C "$CLONE" checkout --quiet --detach "$COMMIT"
[ "$(git -C "$CLONE" rev-parse HEAD)" = "$COMMIT" ] || die "the clone is not at $COMMIT"

for file in proto/gaia.proto proto/gaia-client.proto; do
  edit "$file" '/^message Secret {/,/^}/ s/string value = 2;/string value = 3;/'
done
say 'Secret.value is now field 3 in both .proto files'

for file in deploy/docker/compose.yaml "apps/docs/$HERO_PAGE"; do
  edit "$file" "s#$HERO_TAG#$TAG#g"
done
if grep -rqF "$HERO_TAG" "$CLONE/deploy" "$CLONE/apps/docs/content" "$CLONE/examples"; then
  die "the clone still names $HERO_TAG; the broken daemon could end up behind it"
fi
say "the clone builds its daemon image as $TAG"

# Each run notes its Compose project name, so that the images it built can be told
# from those of any other guide run on this machine.
edit apps/docs/data/guides/deployment-docker-compose.yaml \
  "s#^teardown: #teardown: echo \"\$COMPOSE_PROJECT_NAME\" >> \"$PROJECTS\"; #"

step 'regenerating the generated files' make -C "$CLONE" proto-generate
for path in apps/gaia/proto libs/go/proto; do
  if git -C "$CLONE" diff --quiet -- "$path"; then die "the regeneration did not change $path"; fi
done
step 'installing the docs dependencies' npm --prefix "$CLONE/apps/docs" ci --ignore-scripts

# GUIDE_GOOS and GUIDE_GOARCH too: GNU Make 3.81 (macOS) does not pass GOOS and
# GOARCH on to `go env`, and would give the Linux binary the host's name.
linux_arch=$(docker version --format '{{.Server.Arch}}')
step 'building the Linux guide binary' make -C "$CLONE" guide-binary \
  GOOS=linux GOARCH="$linux_arch" GUIDE_GOOS=linux GUIDE_GOARCH="$linux_arch"
step 'building the host guide binary' make -C "$CLONE" guide-binary
LINUX_BIN=$CLONE/bin/guide/gaia-linux-$linux_arch
HOST_BIN=$CLONE/bin/guide/gaia-$(go env GOOS)-$(go env GOARCH)
[ -x "$LINUX_BIN" ] && [ -x "$HOST_BIN" ] || die 'the guide binaries are missing'

PIN=$(awk -v module="$CLIENT_MODULE" '{ for (i = 1; i < NF; i++) if ($i == module) { print $(i + 1); exit } }' \
  "$CLONE/examples/go-service/go.mod")
[ -n "$PIN" ] || die "examples/go-service/go.mod does not require $CLIENT_MODULE"

WAIVER=$CLONE/apps/docs/data/client-waiver.yaml
no_waiver() { printf 'waivers: []\n' >"$WAIVER"; }
go_waiver() {
  cat >"$WAIVER" <<EOF
waivers:
  - lang: go
    version: $PIN
    expected_failure: "$MESSAGE"
    reason: "rehearsal: Secret.value was renumbered on purpose"
EOF
}

has() { grep -qF -- "$1" "$LOG"; }
last_line() { tail -n 1 "$LOG"; }
hero_failed() {
  [ "$CODE" -eq 1 ] || return 1
  case $(last_line) in "FAIL $SPEC: $HERO_PAGE:"*) ;; *) return 1 ;; esac
  has "$MESSAGE" && ! has 'is switched to libs/'
}
passed_waived() {
  [ "$CODE" -eq 0 ] && [ "$(last_line)" = "PASS $SPEC" ] &&
    has "run-guide: waived for go $PIN:" && has 'is switched to libs/'
}
passed_unwaived() {
  [ "$CODE" -eq 0 ] && [ "$(last_line)" = "PASS $SPEC" ] &&
    has "run-guide: a client waiver is active for go $PIN" && ! has 'run-guide: waived for'
}

differing=0
# run_case <number> <check> <what is expected> [runner option ...]
run_case() {
  local number=$1 check=$2 expected=$3 verdict=OK recorded
  shift 3
  LOG=$WORK/case-$number.log
  recorded=$(wc -l <"$PROJECTS")
  say "case $number of 4 is running"
  # Its own process group: an interrupt reaches the runner from here, once.
  set -m
  TMPDIR="$SANDBOXES" node "$CLONE/apps/docs/scripts/run-guide.mjs" "$SPEC" --binary "$HOST_BIN" --linux-binary "$LINUX_BIN" "$@" \
    </dev/null >"$LOG" 2>&1 &
  CHILD=$!
  set +m
  CODE=0
  wait "$CHILD" || CODE=$?
  CHILD=''
  if ! "$check"; then
    verdict=DIFFERS
    differing=$((differing + 1))
    tail -n 60 "$LOG" >&2
  fi
  [ "$(wc -l <"$PROJECTS")" -gt "$recorded" ] ||
    say "case $number did not record its Compose project; its images are not removed" >&2
  printf 'rehearsal: case %s %-7s %s (exit %s: %s)\n' "$number" "$verdict" "$expected" "$CODE" "$(last_line)"
}

no_waiver
run_case 1 hero_failed "as committed, no waiver: fails in the hero page, \"$MESSAGE\""
run_case 2 hero_failed "against libs/, no waiver: fails in the hero page, still on the published client" --local-libs
go_waiver
run_case 3 passed_waived "as committed, Go waiver: passes, waived"
run_case 4 passed_unwaived "against libs/, Go waiver: passes, the waiver unused" --local-libs

hero_after=$(image_id "$HERO_TAG")
say "$HERO_TAG was $hero_before before and is $hero_after after"
built_ids >"$WORK/built"
if [ "$hero_after" != none ] && grep -qxF "$hero_after" "$WORK/built"; then
  say "$HERO_TAG now names an image this rehearsal built"
  differing=$((differing + 1))
fi
if [ "$differing" -eq 0 ]; then
  say "all 4 outcomes as expected (commit $COMMIT)"
  exit 0
fi
say "$differing check(s) differ from what is expected (commit $COMMIT)"
exit 1
