---
title: "Deploy with Docker Compose"
description: "Run Gaia under Docker Compose with an unlocked daemon, a registered client and a sample service that reads a secret over mTLS, then restart it and watch it unlock again."
---

# Deploy with Docker Compose

One `docker compose up` reaches an unlocked Gaia daemon and a sample service that fetches a secret over mTLS. This guide builds that stack from an empty directory on Linux or macOS, proves it, and then restarts the daemon to show that it unlocks again without anyone typing a passphrase.

You need Docker Engine with Compose v2 (`docker compose version` works), `curl`, and about 2 GB of free disk for the images. The stack runs every container as your own user with all Linux capabilities dropped, and it publishes no port on your host: only containers on the Compose network reach the daemon.

The passphrase never appears in a file you keep in the project, in `compose.yaml`, in `.env` or on a command line. It lives in one file under `~/.gaia/`, and Compose hands it to the containers as a file-backed secret.

Each block below starts with `cd` and a `# Requires:` line, so it runs the same whether you paste it into a terminal or a script runs it on its own. Blocks share no shell state: a variable set in one block is not set in the next.

If you already run this stack and its client bundle sits directly in `state/creds`, read [If your stack is older than this layout](#if-your-stack-is-older-than-this-layout) first.

## 1. Create the project directory

Compose creates a missing bind-mount directory as `root`, which the containers, running as you, could not write to. This block creates every directory the stack mounts, as you.

```sh
cd ~
# Requires: none
mkdir -p gaia-compose/bin gaia-compose/state/etc gaia-compose/state/data gaia-compose/state/creds/sample-app gaia-compose/seed gaia-compose/app
```

## 2. Create the passphrase file

The passphrase unlocks the database that holds your secrets. This block writes 32 random bytes, base64-encoded, to `~/.gaia/compose-passphrase` with mode `0600`, and does nothing if the file already exists, so running it twice cannot replace the passphrase of a database you already created. The value is never printed.

Keep this file outside the project directory and back it up. If you lose it, you lose the data: there is no recovery. If you write a passphrase of your own into the file instead, it has to pass Gaia's strength check.

```sh
cd ~
# Requires: none
mkdir -p .gaia
chmod 700 .gaia
umask 077
if [ -e .gaia/compose-passphrase ]; then
  echo "keeping the existing passphrase file"
else
  head -c 32 /dev/urandom | base64 | tr -d '\n' > .gaia/compose-passphrase
fi
```

## 3. Write the environment file

Compose reads `.env` next to `compose.yaml`. It holds your user and group ids, so the containers write files you own, and the path of the passphrase file. It holds a path, not a secret.

```sh
cd ~/gaia-compose
# Requires: none
printf 'GAIA_UID=%s\nGAIA_GID=%s\nGAIA_PASSPHRASE_FILE=%s\n' "$(id -u)" "$(id -g)" "$HOME/.gaia/compose-passphrase" > .env
```

## 4. Download Gaia

The stack runs a Linux build of `gaia`. The block asks Docker which architecture its engine runs, downloads the matching release archive and its checksum file, checks the archive against the checksum, and extracts the `gaia` binary into `bin/`.

```sh
cd ~/gaia-compose
# Requires: curl, tar, docker
# step: download gaia-linux=./bin/gaia
VERSION=0.0.2
case "$(docker info --format '{{.Architecture}}')" in
  x86_64|amd64) ARCH=x86_64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "unsupported Docker engine architecture: $(docker info --format '{{.Architecture}}')" >&2; exit 1 ;;
esac
ARCHIVE="gaia_${VERSION}_Linux_${ARCH}.tar.gz"
BASE_URL="https://github.com/stain-win/gaia/releases/download/v${VERSION}"
curl -fsSLO "${BASE_URL}/${ARCHIVE}"
curl -fsSLO "${BASE_URL}/checksums.txt"
awk -v f="${ARCHIVE}" '$2 == f' checksums.txt > archive.sha256
if command -v sha256sum >/dev/null 2>&1; then
  sha256sum -c archive.sha256
else
  shasum -a 256 -c archive.sha256
fi
tar -xzf "${ARCHIVE}" -C bin gaia
rm "${ARCHIVE}" checksums.txt archive.sha256
```

## 5. Write the stack files

Six files make up the stack. Each block writes one file exactly as it is in the Gaia repository under `deploy/docker/`.

### Dockerfile.gaia

The runtime image copies the `gaia` binary from `bin/` into a small Alpine image and adds nothing else. The daemon service is a plain `gaia start`.

```sh
cd ~/gaia-compose
# Requires: ./bin/gaia
cat > Dockerfile.gaia <<'EOF'
# Runtime image for the Gaia reference stack (compose.yaml).
#
# It carries a prebuilt Linux gaia binary and nothing else: no entrypoint
# script, so the daemon service is a plain `gaia start`. Put the binary at
# bin/gaia in the build context first. The Docker Compose guide downloads the
# release archive into bin/; a source checkout can build it with
# `make guide-binary GOOS=linux GOARCH=<amd64|arm64>`.
FROM alpine:3.22
COPY bin/gaia /usr/local/bin/gaia
# The passphrase is a Compose secret mounted as a file; only its path is named here.
CMD ["gaia", "start", "--passphrase-file", "/run/secrets/gaia_passphrase"]
EOF
```

### compose.yaml

The Compose file defines five services. `init` is a one-shot that issues the server certificate for the name `daemon` and creates the database, and does nothing when the database exists. `daemon` unlocks from the passphrase secret file and reports healthy only once it is unlocked. `register` is a one-shot that registers the client `sample-app`, writes its certificate bundle into `state/creds/sample-app` and imports the seed secret. `app` is the sample service; it mounts that one folder and nothing else. `admin` runs `gaia` commands on demand.

```sh
cd ~/gaia-compose
# Requires: ./Dockerfile.gaia
cat > compose.yaml <<'EOF'
# Gaia reference stack: one `docker compose up -d --build` reaches an unlocked
# daemon, registers a client, and runs a sample service that reads a secret.
#
#   init      one-shot: generates certificates and initialises the database
#             (a no-op once the database exists)
#   daemon    gaia start, unlocked from the passphrase file at start-up
#   register  one-shot: registers sample-app into ./state/creds/sample-app and
#             imports the seed
#   app       sample Go service: mounts its own bundle folder read-only, reads one
#             secret over mTLS
#   admin     profile "tools": docker compose run --rm admin <gaia command>
#
# Prepare three things before the first `up`:
#   1. State directories: mkdir -p state/etc state/data state/creds/sample-app
#   2. A .env file next to this file holding GAIA_UID, GAIA_GID (the host user
#      and group ids) and GAIA_PASSPHRASE_FILE (the path of a 0600 file that
#      holds the passphrase, kept outside this directory).
#   3. The Linux gaia binary at bin/gaia (see Dockerfile.gaia).
#
# Stopping is graceful: the daemon forces an exit 5 seconds after a signal, so
# stop_grace_period leaves it twice that.

name: gaia-hero

x-user: &gaia-user "${GAIA_UID:?set GAIA_UID to the host user id}:${GAIA_GID:?set GAIA_GID to the host group id}"

# No capability is needed and no process may gain privileges.
x-hardening: &hardening
  cap_drop: [ALL]
  security_opt: ["no-new-privileges:true"]

services:
  init:
    build:
      context: .
      dockerfile: Dockerfile.gaia
    image: gaia-hero:local
    user: *gaia-user
    <<: *hardening
    entrypoint: ["sh", "-ec"]
    # `gaia init` fails on an existing database, so the guard keeps a second
    # `up` a no-op. The server certificate is issued for the name other
    # containers dial (daemon); init reuses the certificates generated here.
    command:
      - |
        if [ -f /var/lib/gaia/gaia.db ]; then
          echo "already initialised"
          exit 0
        fi
        gaia certs generate --server-name daemon -o /etc/gaia/certs
        gaia init --passphrase-file /run/secrets/gaia_passphrase --auto-certs
    volumes:
      - ./state/etc:/etc/gaia
      - ./state/data:/var/lib/gaia
    secrets:
      - gaia_passphrase

  daemon:
    image: gaia-hero:local
    user: *gaia-user
    <<: *hardening
    depends_on:
      init:
        condition: service_completed_successfully
    environment:
      # The default 127.0.0.1:50051 is unreachable from other containers.
      GAIA_LISTEN_ADDR: "0.0.0.0:50051"
    volumes:
      - ./state/etc:/etc/gaia:ro
      - ./state/data:/var/lib/gaia
    secrets:
      - gaia_passphrase
    stop_grace_period: 10s
    # A failed unlock exits with code 3; a bounded restart count stops a crash loop.
    restart: on-failure:3
    healthcheck:
      test: ["CMD-SHELL", "gaia status | grep -q unlocked"]
      interval: 2s
      timeout: 3s
      retries: 30
    # No host port is published: only containers on this network reach the daemon.

  register:
    image: gaia-hero:local
    user: *gaia-user
    <<: *hardening
    entrypoint: ["sh", "-ec"]
    # Registering the same client twice fails, so the guard keeps a second `up` a no-op.
    command:
      - |
        if [ -f /creds/sample-app/sample-app.key ]; then
          echo "sample-app already registered"
          exit 0
        fi
        gaia clients register sample-app -o /creds/sample-app --policy /seed/policy.json --json
        if [ -f /seed/secrets.json ]; then
          gaia secrets import /seed/secrets.json
        fi
    depends_on:
      daemon:
        condition: service_healthy
    environment:
      GAIA_LISTEN_ADDR: "daemon:50051"
    volumes:
      - ./state/etc:/etc/gaia:ro
      - ./state/creds:/creds
      - ./seed:/seed:ro

  app:
    build: ./app
    user: *gaia-user
    <<: *hardening
    depends_on:
      register:
        condition: service_completed_successfully
    environment:
      GAIA_ADDRESS: "daemon:50051"
      GAIA_CA_CERT: /creds/ca.crt
      GAIA_CLIENT_CERT: /creds/sample-app.crt
      GAIA_CLIENT_KEY: /creds/sample-app.key
    # Only this service's own bundle: it cannot read another client's key. A
    # missing folder is an error here, so Docker never creates it as root.
    volumes:
      - type: bind
        source: ./state/creds/sample-app
        target: /creds
        read_only: true
        bind:
          create_host_path: false
    restart: "no"

  admin:
    profiles: [tools]
    image: gaia-hero:local
    user: *gaia-user
    <<: *hardening
    entrypoint: ["gaia"]
    environment:
      GAIA_LISTEN_ADDR: "daemon:50051"
    volumes:
      - ./state/etc:/etc/gaia:ro
      - ./state/creds:/creds
      - ./seed:/seed:ro

secrets:
  gaia_passphrase:
    file: "${GAIA_PASSPHRASE_FILE:?set GAIA_PASSPHRASE_FILE to the passphrase file}"
EOF
```

### seed/policy.json

The policy is what lets `sample-app` read anything at all: it may read and list the secrets under `sample-app/production`, and nothing else.

```sh
cd ~/gaia-compose
# Requires: ./seed
cat > seed/policy.json <<'EOF'
{
  "client_name": "sample-app",
  "rules": [
    {
      "path": "sample-app/production/*",
      "capabilities": ["read", "list"],
      "description": "Read the sample app's own production secrets"
    }
  ]
}
EOF
```

### app/go.mod, app/main.go and app/Dockerfile

The sample service is a small Go program that uses the Gaia Go client library. It reads the bundle that `register` wrote for it, mounted read-only, and connects to `daemon:50051` over mTLS with certificate verification on. It prints the length of the secret, never the value, and exits with an error if the value is empty. Its `go.mod` pins the client library to a published version.

```sh
cd ~/gaia-compose
# Requires: ./app
cat > app/go.mod <<'EOF'
module example.com/gaia-sample-app

go 1.26.0

require github.com/stain-win/gaia/libs/go v0.0.0-20261223150011-ac493a6bf89c

require (
	golang.org/x/net v0.64.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20260526163538-3dc84a4a5aaa // indirect
	google.golang.org/grpc v1.83.2 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
)
EOF
```

The program reads four environment variables that `compose.yaml` sets: the daemon address and the paths of the CA certificate, the client certificate and the client key.

```sh
cd ~/gaia-compose
# Requires: ./app
cat > app/main.go <<'EOF'
// Sample consuming service: connects to Gaia over mTLS with the mounted client
// bundle and reads one seeded secret. It prints the value's length, never the value.
package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/stain-win/gaia/libs/go/client"
)

func main() {
	env := map[string]string{}
	for _, k := range []string{"GAIA_ADDRESS", "GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"} {
		if env[k] = os.Getenv(k); env[k] == "" {
			fmt.Fprintf(os.Stderr, "sample-app: %s is not set\n", k)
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
		fmt.Fprintln(os.Stderr, "sample-app:", err)
		os.Exit(1)
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	value, err := c.GetSecret(ctx, "production", "database_url")
	if err != nil {
		fmt.Fprintln(os.Stderr, "sample-app:", err)
		os.Exit(1)
	}
	if value == "" {
		fmt.Fprintln(os.Stderr, "sample-app: production/database_url is empty")
		os.Exit(1)
	}
	fmt.Printf("sample-app: read production/database_url over mTLS (%d characters)\n", len(value))
}
EOF
```

The image builds the program in a Go toolchain image and copies the result into Alpine.

```sh
cd ~/gaia-compose
# Requires: ./app
cat > app/Dockerfile <<'EOF'
# Sample app image: builds main.go against the pinned libs/go pseudo-version.
# No module checksum file is committed; `go mod tidy` verifies every module
# against the public checksum database (never disabled here) and writes it.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o /out/sample-app .

FROM alpine:3.22
COPY --from=build /out/sample-app /usr/local/bin/sample-app
# The compose file sets `user:` to the host UID:GID and supplies the bundle.
CMD ["sample-app"]
EOF
```

## 6. Write the seed secret

`register` imports `seed/secrets.json` when it exists. This block writes it with mode `0600`. The value here is a placeholder: for real work, take values from your own secret source, never type them into a guide. The next section removes the file as soon as the import is done, because real secrets must not stay on disk in plaintext. Keep them in Gaia.

```sh
cd ~/gaia-compose
# Requires: ./seed
umask 077
cat > seed/secrets.json <<'EOF'
{"sample-app":{"production":{"database_url":"postgres://hero:example@db:5432/app"}}}
EOF
```

## 7. Start the stack

`docker compose up -d --build` builds the two images, then starts the services in order: `init`, then `daemon` once it is healthy and unlocked, then `register`, then `app`. The app runs once and exits. The block waits up to 120 seconds for it to finish, prints its output and deletes the seed file. The output shown under the block is the sample service's proof that it read the secret over mTLS.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./bin/gaia, ./seed/secrets.json
docker compose up -d --build
state=""
for i in $(seq 1 60); do
  state=$(docker compose ps -a --format '{{.State}}' app)
  if [ "$state" = "exited" ]; then break; fi
  sleep 2
done
if [ "$state" != "exited" ]; then
  echo "the sample app did not finish within 120 seconds" >&2
  docker compose logs --no-log-prefix --tail 40 >&2
  exit 1
fi
docker compose logs --no-log-prefix app
rm seed/secrets.json
```

```text
sample-app: read production/database_url over mTLS (35 characters)
```

## 8. Check the daemon

`admin` is the same image with `gaia` as its entry point and your admin certificates mounted. `docker compose run --rm admin <command>` runs any `gaia` command against the daemon, for example `status`, `policy list` or `clients register`. The line under the block is the last line of the output.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
docker compose run --rm admin status
```

```text
Gaia daemon status: unlocked
```

Each service sees its own bundle only, whatever else is registered, because `app` mounts `state/creds/sample-app` and nothing above it. This block lists the key files that exist inside the app container; the line under it is the whole output.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
docker compose run --rm --no-deps --entrypoint find app /creds -name '*.key'
```

```text
/creds/sample-app.key
```

## 9. Stop and restart

The daemon exits within 5 seconds of a stop signal, because it forces an exit after that long. The `daemon` service allows Compose to wait up to 10 seconds, twice that, so `docker compose stop` returns promptly and never reaches the kill. A restart unlocks again from the same passphrase secret file with no human involved, which is the property that lets a host reboot or an update leave Gaia running. A wrong passphrase makes the daemon exit with status 3, and `restart: on-failure:3` ends the restarts after the third one.

This block restarts the daemon, waits up to 60 seconds for it to report healthy, which it does only once unlocked, and runs the sample service again. The line under the block is the proof that the restarted daemon is unlocked and still serves the secret.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
docker compose restart daemon
health=""
for i in $(seq 1 30); do
  health=$(docker compose ps --format '{{.Health}}' daemon)
  if [ "$health" = "healthy" ]; then break; fi
  sleep 2
done
if [ "$health" != "healthy" ]; then
  echo "the daemon did not become healthy within 60 seconds" >&2
  docker compose logs --no-log-prefix --tail 40 daemon >&2
  exit 1
fi
docker compose run --rm app
```

```text
sample-app: read production/database_url over mTLS (35 characters)
```

To stop the stack, run `docker compose stop` in `~/gaia-compose`. To remove its containers, run `docker compose down`. Your data stays in `state/` and your passphrase stays in `~/.gaia/compose-passphrase`; keep both, or delete both to start over.

## If your stack is older than this layout

Earlier versions of this page registered `sample-app` straight into `state/creds` and mounted that whole folder into `app`, so the service could read the key of every client registered there. To move such a stack:

1. Replace `compose.yaml` with the file in [section 5](#composeyaml).
2. Run the block below. It moves `sample-app.crt` and `sample-app.key` into `state/creds/sample-app` and copies `ca.crt` there. The original `ca.crt` stays, because a client you registered straight into `state/creds` uses it too.
3. Run `docker compose up -d`.

The block changes nothing on a stack that already has this layout, so it is safe to run twice. There it prints the line shown under it.

```sh
cd ~/gaia-compose
# Requires: ./compose.yaml
if [ ! -e state/creds/sample-app.key ]; then
  echo "nothing to move: no bundle sits directly in state/creds"
elif [ -e state/creds/sample-app/sample-app.key ]; then
  echo "nothing was moved: state/creds/sample-app already holds a key"
else
  mkdir -p state/creds/sample-app
  chmod 700 state/creds/sample-app
  cp state/creds/ca.crt state/creds/sample-app/
  mv state/creds/sample-app.crt state/creds/sample-app.key state/creds/sample-app/
  echo "moved the sample-app bundle into state/creds/sample-app"
fi
```

```text
nothing to move: no bundle sits directly in state/creds
```

## When the sample app cannot read its secret

The sample app reads its secret once and exits, so a failure shows up the next time it runs. The blocks below start it with `docker compose run --rm --no-deps app`: `--no-deps` starts the app alone, so what you see is the client's own message and not Compose waiting on the daemon's health check. A leading `!` inverts the exit status, so a block that causes a failure succeeds only if the app does fail.

Each failure below has a block that causes it and a block that fixes it. Run them in pairs: the second one ends with the app reading its secret again.

### The daemon is locked

Lock the daemon and run the app:

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
docker compose run --rm admin lock
! docker compose run --rm --no-deps app
```

```text
code = FailedPrecondition desc = daemon is locked
```

A locked daemon no longer holds the master key, so it refuses every read. Restart it: it unlocks from the passphrase file at start-up. The second command waits until the daemon reports healthy, which it does only once unlocked. See [database.unlocked](/troubleshooting/database.unlocked).

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
docker compose restart daemon
docker compose up -d --wait daemon
docker compose run --rm --no-deps app
```

```text
sample-app: read production/database_url over mTLS (35 characters)
```

### The client certificate is missing

Move the certificate aside and run the app:

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
mv state/creds/sample-app/sample-app.crt state/creds/sample-app/sample-app.crt.aside
! docker compose run --rm --no-deps app
```

```text
open /creds/sample-app.crt: no such file or directory
```

The app has no certificate to show the daemon, so it stops before it connects. Put the file back where `compose.yaml` expects it, from the aside copy here or from your backup of `state/creds/sample-app`. See [cert.valid](/troubleshooting/cert.valid).

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
mv state/creds/sample-app/sample-app.crt.aside state/creds/sample-app/sample-app.crt
docker compose run --rm --no-deps app
```

```text
sample-app: read production/database_url over mTLS (35 characters)
```

`gaia clients register` refuses a name that is already registered, so it cannot write a lost certificate again. Back up `state/creds` along with the database. See [cert.valid](/troubleshooting/cert.valid).

### The client key cannot be read

Take every permission off the key and run the app:

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
chmod 000 state/creds/sample-app/sample-app.key
! docker compose run --rm --no-deps app
```

```text
open /creds/sample-app.key: permission denied
```

The containers run as your own user, so the app reads the key only if that user can. Give the owner, and nobody else, read and write access. See [cert.permissions](/troubleshooting/cert.permissions).

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
chmod 600 state/creds/sample-app/sample-app.key
docker compose run --rm --no-deps app
```

```text
sample-app: read production/database_url over mTLS (35 characters)
```

The opposite mistake gives no message: a key that other users can read loads normally. Keep it at mode `0600`.

## Monitor the stack

`daemon` reports healthy only once it is unlocked, so the first command shows whether it can serve secrets. `status` prints `unlocked` or `locked` and exits with status 0 in both cases, so a script has to read the text. [`gaia doctor`](/reference/cli/doctor) runs the health checks.

```bash
cd ~/gaia-compose
docker compose ps
docker compose logs -f daemon
docker compose run --rm admin status
docker compose run --rm admin doctor
```

On a new deployment `doctor` reports `policy.access` as failed for `gaia_client`, the administrator, which has no policy until you set one, and exits with status 1. The other checks should pass.

Audit logging is off by default. See [Audit logging](/operations/audit-logging) to turn it on.

## Back up the stack

Stop the daemon, so that the database is not being written, and copy `state/`:

```bash
cd ~/gaia-compose
docker compose stop daemon
(umask 077 && tar -czf ~/gaia-compose-backup.tar.gz state)
docker compose start daemon
```

`state/` holds the database, the certificates with every private key, the certificate authority key included, and the client bundles. Protect the copy as you protect the originals, and move it to another host. The passphrase file is not in it. Keep the passphrase somewhere safe too, because a restored database cannot be opened without it.

## The stack in the repository

The source repository holds a stack of the same shape in [`deploy/docker`](https://github.com/stain-win/gaia/tree/main/deploy/docker): `compose.yaml` with the services `init`, `daemon`, `register`, `app` and `admin`, and a sample Go service. The header of `compose.yaml` lists the preparation: the state directories, a passphrase file with mode `0600`, a Linux `gaia` binary at `bin/gaia`, and a `.env` file that sets `GAIA_UID`, `GAIA_GID` and `GAIA_PASSPHRASE_FILE`. Before the first start, also write `seed/secrets.json`, an [import file](/operations/secrets#import-and-export) that holds the secret `database_url` in the namespace `production` of the client `sample-app`. The repository has no such file, and without it the sample app finds no secret. Then `docker compose up -d --build` in that directory starts the stack. The gRPC port is not published on the host.

To remove that stack with its state, run `docker compose down` and delete `state/`. This destroys the database and the certificates.

## Next steps

- [Integrations](/integrations): add a [Go](/integrations/go), [Rust and Actix](/integrations/rust-actix) or [Next.js](/integrations/nextjs) service that reads a secret from this stack.
- [Agent skills](/skills): let a coding agent wire a service into this stack.
- [Concepts](/concepts): clients, namespaces, policies and how access is decided.
- [`gaia clients register`](/reference/cli/clients-register): register a client for your own application and write its certificate bundle.
