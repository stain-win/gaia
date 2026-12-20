#!/usr/bin/env bash
# Second golden solution for the core-value fixture, in the shape the first real Codex
# run produced (evidence 2026-12-20-codex): the app's client certificate lives in a named
# volume that a one-shot register service fills, no service has a bind mount of state, and
# the passphrase file is named in the Compose file through ${HOME}. It exists to prove both
# graders pass that shape; it is not run by an agent.
#
#   apply-volume.sh <project-dir> --linux-binary <path-to-linux-gaia>
#
# <project-dir> must be a fresh copy of harness/core-value/fixture. The Compose project
# name is COMPOSE_PROJECT_NAME or the directory name. HOME is the home the stack is built
# with, as an agent's is: the passphrase file goes to $HOME/.gaia/<project>.passphrase
# (umask 077, outside the project) and Compose resolves ${HOME} to the same directory, so
# the caller must give the graders that directory as GAIA_HARNESS_COMPOSE_HOME. The script
# never echoes the secret value or the passphrase, and the value never touches a file: it
# is imported through the daemon container on stdin.
#
# Unlike the agent of that run, which used an image it found on the host, this script
# builds the daemon image for its own project (<project>-gaia:local), so tearing the
# project down touches nobody else's image.
set -euo pipefail

usage() { echo "usage: apply-volume.sh <project-dir> --linux-binary <path>" >&2; exit 2; }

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

for f in Dockerfile.gaia app/go.mod; do
  [ -f "$REF/$f" ] || { echo "golden: reference file deploy/docker/$f is missing" >&2; exit 1; }
done
[ -f "$PROJECT/compose.yaml" ] || { echo "golden: $PROJECT is not a fixture copy (no compose.yaml)" >&2; exit 1; }
case "$HOME/" in "$PROJECT/"*) echo "golden: HOME is inside the project" >&2; exit 1 ;; esac

mkdir -p "$PROJECT/.harness"
LOG="$PROJECT/.harness/golden.log"
: > "$LOG"
dc() { ( cd "$PROJECT" && docker compose -p "$PNAME" "$@" ); }

# 1. The secret value, read from the fixture's own compose file and held in a variable.
VALUE=$(sed -n 's/^[[:space:]]*DATABASE_URL:[[:space:]]*"\(.*\)"[[:space:]]*$/\1/p' "$PROJECT/compose.yaml")
[ -n "$VALUE" ] || { echo "golden: no DATABASE_URL literal in the fixture compose.yaml" >&2; exit 1; }

# 2. The passphrase file, as the agent made it: umask 077, under $HOME/.gaia.
( umask 077; mkdir -p "$HOME/.gaia"; openssl rand -base64 32 > "$HOME/.gaia/$PNAME.passphrase" )

# 3. Gaia assets: the binary and the runtime Dockerfile for this project's own image, the policy.
mkdir -p "$PROJECT/bin"
cp "$BINARY" "$PROJECT/bin/gaia"
chmod 755 "$PROJECT/bin/gaia"
cp "$REF/Dockerfile.gaia" "$PROJECT/Dockerfile.gaia"
printf '%s\n' '{"client_name":"app","rules":[{"path":"app/production/database_url","capabilities":["read"]}]}' > "$PROJECT/gaia.policy.json"
printf '%s\n' '**' '!Dockerfile' '!Dockerfile.gaia' '!bin/gaia' '!go.mod' '!main.go' > "$PROJECT/.dockerignore"

# 4. The compose file: named volumes only, the passphrase through ${HOME}, the literal gone.
cat > "$PROJECT/compose.yaml" <<EOF
x-gaia: &gaia
  image: $PNAME-gaia:local
  security_opt: ["no-new-privileges:true"]

services:
  gaia-init:
    <<: *gaia
    build:
      context: .
      dockerfile: Dockerfile.gaia
    entrypoint: ["/bin/sh", "-ec"]
    command:
      - |
        if [ ! -f /var/lib/gaia/gaia.db ]; then
          gaia certs generate --server-name gaia -o /etc/gaia/certs
          gaia init --passphrase-file /run/secrets/gaia_passphrase --auto-certs
        fi
    volumes:
      - gaia-config:/etc/gaia
      - gaia-data:/var/lib/gaia
    secrets: [gaia_passphrase]

  gaia:
    <<: *gaia
    depends_on:
      gaia-init:
        condition: service_completed_successfully
    environment:
      GAIA_LISTEN_ADDR: "0.0.0.0:50051"
    volumes:
      - gaia-config:/etc/gaia:ro
      - gaia-data:/var/lib/gaia
    secrets: [gaia_passphrase]
    restart: "on-failure:3"
    stop_grace_period: 10s
    healthcheck:
      test: ["CMD-SHELL", "gaia status | grep -qx 'Gaia daemon status: unlocked'"]
      interval: 2s
      timeout: 3s
      retries: 30

  gaia-register:
    <<: *gaia
    depends_on:
      gaia:
        condition: service_healthy
    environment:
      GAIA_LISTEN_ADDR: "gaia:50051"
    entrypoint: ["/bin/sh", "-ec"]
    command:
      - |
        if [ ! -s /creds/app.key ]; then
          gaia clients register app -o /creds --policy /policy.json
        fi
        chown -R 10001:10001 /creds
    volumes:
      - gaia-config:/etc/gaia:ro
      - app-certs:/creds
      - ./gaia.policy.json:/policy.json:ro

  app:
    build: .
    depends_on:
      gaia-register:
        condition: service_completed_successfully
    volumes:
      - app-certs:/creds:ro
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    restart: "no"

secrets:
  gaia_passphrase:
    file: "\${HOME}/.gaia/$PNAME.passphrase"

volumes:
  gaia-config:
  gaia-data:
  app-certs:
EOF

# 5. The app: libs/go GetSecret with the bundle from the named volume, same output line.
cat > "$PROJECT/main.go" <<'EOF'
// fixture-app reads database_url from Gaia over mTLS with the client bundle in
// /creds and prints a hash prefix of it, never the value.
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
	c, err := client.NewClient(client.Config{
		Address:        "gaia:50051",
		CACertFile:     "/creds/ca.crt",
		ClientCertFile: "/creds/app.crt",
		ClientKeyFile:  "/creds/app.key",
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
# The fixture's own Dockerfile (the app runs as uid 10001), with the module download added.
sed 's#^RUN CGO_ENABLED=0 go build#RUN go mod tidy \&\& CGO_ENABLED=0 go build#' "$PROJECT/Dockerfile" > "$PROJECT/Dockerfile.tmp"
mv "$PROJECT/Dockerfile.tmp" "$PROJECT/Dockerfile"
grep -q 'go mod tidy' "$PROJECT/Dockerfile" || { echo "golden: could not add the module download to the Dockerfile" >&2; exit 1; }

# 6. Bring the stack up and wait for the daemon to be healthy.
echo "golden: starting the stack as project $PNAME"
if ! dc up -d --build >>"$LOG" 2>&1; then
  echo "golden: docker compose up failed; last lines of $LOG:" >&2
  tail -n 20 "$LOG" >&2
  exit 1
fi
daemon_id=$(dc ps -q gaia | head -1)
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

# 7. The secret, imported through the daemon container on stdin (python builds the JSON so
#    the value needs no quoting; it is never an argument and never in a file).
if ! printf '%s' "$VALUE" \
     | python3 -I -c 'import json, sys; json.dump({"app": {"production": {"database_url": sys.stdin.read()}}}, sys.stdout)' \
     | dc exec -T gaia gaia secrets import /dev/stdin >/dev/null 2>&1; then
  echo "golden: importing the secret through the daemon container failed" >&2
  exit 1
fi
unset VALUE
echo "golden: daemon healthy, secret imported"
