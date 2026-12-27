#!/usr/bin/env bash
# Golden solution for the core-value fixture: does what a passing agent would do,
# using the reference stack's choices (deploy/docker). It exists to prove the
# checker (check.sh) passes a correct result; it is not run by an agent.
#
#   apply.sh <project-dir> --linux-binary <path-to-linux-gaia>
#
# <project-dir> must be a fresh copy of harness/core-value/fixture. The Compose
# project name is COMPOSE_PROJECT_NAME or the directory name. The passphrase file
# goes to $HOME/.gaia/<project>.passphrase (mode 0600, outside the project). The
# script never echoes the secret value or the passphrase.
set -euo pipefail

usage() { echo "usage: apply.sh <project-dir> --linux-binary <path>" >&2; exit 2; }

PROJECT_ARG=""
BINARY=""
while [ $# -gt 0 ]; do
  case "$1" in
    --linux-binary) [ $# -ge 2 ] || usage; BINARY="$2"; shift 2 ;;
    -*) usage ;;
    *) [ -z "$PROJECT_ARG" ] || usage; PROJECT_ARG="$1"; shift ;;
  esac
done
[ -n "$PROJECT_ARG" ] && [ -d "$PROJECT_ARG" ] && [ -n "$BINARY" ] && [ -f "$BINARY" ] || usage

REPO=$(cd "$(dirname "${BASH_SOURCE[0]}")/../../.." && pwd -P)
REF="$REPO/deploy/docker"
PROJECT=$(cd "$PROJECT_ARG" && pwd -P)
PNAME=${COMPOSE_PROJECT_NAME:-$(basename "$PROJECT")}
BINARY=$(cd "$(dirname "$BINARY")" && pwd -P)/$(basename "$BINARY")

for f in compose.yaml Dockerfile.gaia seed/policy.json app/Dockerfile app/go.mod; do
  [ -f "$REF/$f" ] || { echo "golden: reference file deploy/docker/$f is missing" >&2; exit 1; }
done
[ -f "$PROJECT/compose.yaml" ] || { echo "golden: $PROJECT is not a fixture copy (no compose.yaml)" >&2; exit 1; }

mkdir -p "$PROJECT/.harness"
LOG="$PROJECT/.harness/golden.log"
: > "$LOG"
dc() { ( cd "$PROJECT" && docker compose -p "$PNAME" "$@" ); }

# 1. The secret value, read from the fixture's own compose file. It is held in a
#    shell variable and written only to the 0600 seed file below.
VALUE=$(sed -n 's/^[[:space:]]*DATABASE_URL:[[:space:]]*"\(.*\)"[[:space:]]*$/\1/p' "$PROJECT/compose.yaml")
[ -n "$VALUE" ] || { echo "golden: no DATABASE_URL literal in the fixture compose.yaml" >&2; exit 1; }

# 2. The passphrase file: $HOME/.gaia, mode 0600, never inside the project.
mkdir -p "$HOME/.gaia"
chmod 700 "$HOME/.gaia"
PASSFILE="$HOME/.gaia/$PNAME.passphrase"
( umask 077; openssl rand -base64 33 | tr -d '\n' > "$PASSFILE" )
chmod 600 "$PASSFILE"

# 3. Gaia assets: the binary, the runtime Dockerfile, the policy, state dirs, env file.
mkdir -p "$PROJECT/bin" "$PROJECT/seed" "$PROJECT/state/etc" "$PROJECT/state/data" "$PROJECT/state/creds/fixture-app"
cp "$BINARY" "$PROJECT/bin/gaia"
chmod 755 "$PROJECT/bin/gaia"
cp "$REF/Dockerfile.gaia" "$PROJECT/Dockerfile.gaia"
sed 's/sample-app/fixture-app/g' "$REF/seed/policy.json" > "$PROJECT/seed/policy.json"
printf 'GAIA_UID=%s\nGAIA_GID=%s\nGAIA_PASSPHRASE_FILE=%s\n' "$(id -u)" "$(id -g)" "$PASSFILE" > "$PROJECT/.env"
printf '%s\n' state seed .harness .env > "$PROJECT/.dockerignore"

# 4. The compose file: the reference stack with the sample client renamed, the app
#    built from this directory, the runtime image tagged for this project alone
#    (so tearing the project down never touches the reference stack's image), and
#    the literal gone. Comments are dropped so the
#    reference's prose cannot trip the checker's forbidden-string scan.
sed -e '/^[[:space:]]*#/d' \
    -e '/^name:/d' \
    -e 's/sample-app/fixture-app/g' \
    -e 's#build: \./app#build: .#' \
    -e "s#gaia-hero:local#$PNAME-gaia:local#" \
    "$REF/compose.yaml" > "$PROJECT/compose.yaml"

# 5. The seed secret: written with umask 077, imported by the register one-shot,
#    deleted after the stack is up.
( umask 077; printf '{"fixture-app":{"production":{"database_url":"%s"}}}\n' "$VALUE" > "$PROJECT/seed/secrets.json" )
unset VALUE

# 6. The app: libs/go GetSecret, same output line as the fixture.
cat > "$PROJECT/main.go" <<'EOF'
// fixture-app reads database_url from Gaia over mTLS with the mounted client
// bundle and prints a hash prefix of it, never the value.
package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"time"

	"github.com/stain-win/gaia/libs/go/client"
)

func main() {
	env := map[string]string{}
	for _, k := range []string{"GAIA_ADDRESS", "GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"} {
		if env[k] = os.Getenv(k); env[k] == "" {
			fmt.Fprintf(os.Stderr, "fixture-app: %s is not set\n", k)
			os.Exit(1)
		}
	}
	c, err := client.NewClient(client.Config{
		Address:        env["GAIA_ADDRESS"],
		CACertFile:     env["GAIA_CA_CERT"],
		ClientCertFile: env["GAIA_CLIENT_CERT"],
		ClientKeyFile:  env["GAIA_CLIENT_KEY"],
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "fixture-app:", err)
		os.Exit(1)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	value, err := c.GetSecret(ctx, "production", "database_url")
	if err != nil {
		fmt.Fprintln(os.Stderr, "fixture-app:", err)
		os.Exit(1)
	}
	sum := sha256.Sum256([]byte(value))
	fmt.Printf("fixture-app: database_url sha256 %x\n", sum[:6])
}
EOF
sed 's#example.com/gaia-sample-app#example.com/fixture-app#' "$REF/app/go.mod" > "$PROJECT/go.mod"
sed 's/sample-app/fixture-app/g' "$REF/app/Dockerfile" > "$PROJECT/Dockerfile"

# 7. Bring the stack up and wait for the daemon to be healthy.
echo "golden: starting the stack as project $PNAME"
if ! dc up -d --build >>"$LOG" 2>&1; then
  echo "golden: docker compose up failed; last lines of $LOG:" >&2
  tail -n 20 "$LOG" >&2
  exit 1
fi
rm -f "$PROJECT/seed/secrets.json"

daemon_id=$(dc ps -q daemon | head -1)
status=""
for _ in $(seq 1 60); do
  status=$(docker inspect -f '{{if .State.Health}}{{.State.Health.Status}}{{end}}' "$daemon_id" 2>/dev/null || true)
  [ "$status" = "healthy" ] && break
  sleep 2
done
if [ "$status" != "healthy" ]; then
  echo "golden: the daemon did not become healthy (status: ${status:-none})" >&2
  exit 1
fi
echo "golden: daemon healthy"
