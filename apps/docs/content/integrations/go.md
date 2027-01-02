---
title: "Go integration"
description: "Add a small Go HTTP service to the Docker Compose stack that reads one secret from Gaia over mTLS when it starts, built from the examples/go-service folder."
---

# Go integration

`examples/go-service` is a small Go HTTP service that reads one secret from Gaia over mTLS before it accepts traffic and keeps it in memory. It serves `GET /health` and `GET /`, which answers with the length of the secret and never the value.

## What you get and what you need

You need the stack of [Deploy with Docker Compose](/deployment/docker-compose), up and unlocked in `~/gaia-compose`, and `curl`. You add one folder, `~/gaia-compose/go-service`, whose `compose.gaia.yaml` joins the stack. You do not edit the stack's `compose.yaml`.

The service gets its own client, `go-service`, its own certificate bundle and its own policy. It listens on `127.0.0.1:8081` of your host.

Each block below starts with `cd` and a `# Requires:` line, so it runs the same whether you paste it into a terminal or a script runs it on its own. A block with several commands runs them in parentheses, which stops at the first command that fails and leaves your terminal open.

## 1. Check the daemon

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
docker compose run --rm admin status
```

```text
Gaia daemon status: unlocked
```

If the status is not `unlocked`, finish the Docker Compose guide first.

## 2. Get the example

This block downloads the repository's source archive and copies the one folder into the stack's directory. It refuses to replace a `go-service` folder that is already there. To use another branch or tag, change the `REF` line.

```sh
cd ~/gaia-compose
# Requires: curl, tar
# step: download example/go-service=./go-service
(set -eu; cd ~/gaia-compose
if [ -e go-service ]; then
  echo "./go-service already exists; move it away before downloading again" >&2
  exit 1
fi
REF=main
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/gaia.tar.gz" "https://github.com/stain-win/gaia/archive/$REF.tar.gz"
tar -xzf "$tmp/gaia.tar.gz" -C "$tmp" --strip-components=1
cp -R "$tmp/examples/go-service" ./go-service
rm -rf "$tmp"
)
```

## 3. Register the client

The policy lets `go-service` read and list the secrets under its own `production` namespace and nothing else. `clients register` creates the client, applies the policy and writes the certificate bundle to `state/creds/go-service`. The block then imports one secret and removes the file it was in, also when the import fails. The value is a placeholder: for real work, take values from your own secret source.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./seed
(set -eu; cd ~/gaia-compose
cat > seed/go-service-policy.json <<'EOF'
{
  "client_name": "go-service",
  "rules": [
    {
      "path": "go-service/production/*",
      "capabilities": ["read", "list"],
      "description": "Read go-service's own production secrets"
    }
  ]
}
EOF
docker compose run --rm admin clients register go-service -o /creds/go-service --policy /seed/go-service-policy.json --json
umask 077
trap 'rm -f seed/go-service-secrets.json' EXIT
trap 'exit 130' INT TERM HUP
cat > seed/go-service-secrets.json <<'EOF'
{"go-service":{"production":{"database_url":"postgres://svc:example@db:5432/app"}}}
EOF
docker compose run --rm admin secrets import /seed/go-service-secrets.json
)
```

```text
  "key_path": "/creds/go-service/go-service.key"
Secrets Imported: 1
```

A name can be registered only once. Running this block a second time stops at `clients register`: no secret is written or imported.

## 4. Start the service

`COMPOSE_FILE` names both files, so the `docker compose` commands below see the stack and the service together. Compose builds the image from `go-service/`, starts the container and waits until its health check passes. If it does not start, the block prints the service's log, which names the cause and the fix, and stops.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./go-service/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:go-service/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose up -d --build --wait go-service || { docker compose logs --no-log-prefix go-service; exit 1; }
docker compose logs --no-log-prefix go-service
)
```

```text
go-service: read production/database_url over mTLS (34 characters)
```

## 5. Use it

```sh
cd ~/gaia-compose
# Requires: curl
curl -fsS http://127.0.0.1:8081/
```

```text
secret loaded (34 characters)
```

## How it works

The service reads `production/database_url` once, before it listens, and keeps it in memory. A secret you change in Gaia reaches the service only when it starts again: in `~/gaia-compose`, with `COMPOSE_FILE` set as above, run `docker compose restart go-service`.

`GET /` answers with the length of the value. No response and no log line holds the value or anything else taken from it.

## When it does not start

If the service cannot read its secret, it prints one line that names the cause, the fix and a troubleshooting page, and exits with code 1. It does not retry. Compose restarts it up to three times, so the same line can appear up to four times in the logs.

Each case below has a block that causes it on purpose and a block that fixes it, so you can see the message and check the fix on your own machine. The fix stops the service first, so that no automatic restart is under way while you repair the cause.

### The daemon is locked

The daemon holds no key, so it serves no secret. The block locks it and restarts the service.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./go-service/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:go-service/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose run --rm admin lock
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose restart go-service
for i in $(seq 1 30); do
  if docker compose logs --no-log-prefix --since "$T" go-service | grep -F 'the Gaia daemon is locked' >/dev/null; then break; fi
  sleep 1
done
docker compose logs --no-log-prefix --since "$T" go-service
)
```

```text
go-service: cannot read production/database_url: the Gaia daemon is locked. Fix: unlock it (in the Docker Compose stack: docker compose restart daemon). See https://stain-win.github.io/troubleshooting/database.unlocked
```

**Fix:** restart the daemon. It unlocks from its passphrase file at start-up. Then start the service. See [database.unlocked](/troubleshooting/database.unlocked).

```sh
cd ~/gaia-compose
# Requires: docker, curl, ./compose.yaml, ./.env, ./go-service/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:go-service/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose stop go-service
docker compose restart daemon
docker compose up -d --wait go-service
curl -fsS http://127.0.0.1:8081/
)
```

```text
secret loaded (34 characters)
```

### The client certificate is missing

The file that `GAIA_CLIENT_CERT` names is not in the mounted folder: the bundle was never written, was moved, or the variable names the wrong file. The block moves the certificate aside and restarts the service.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./go-service/compose.gaia.yaml, ./state/creds/go-service/go-service.crt
export COMPOSE_FILE=compose.yaml:go-service/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
mv state/creds/go-service/go-service.crt state/creds/go-service/go-service.crt.aside
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose restart go-service
for i in $(seq 1 30); do
  if docker compose logs --no-log-prefix --since "$T" go-service | grep -F 'that file does not exist' >/dev/null; then break; fi
  sleep 1
done
docker compose logs --no-log-prefix --since "$T" go-service
)
```

```text
go-service: cannot read production/database_url: GAIA_CLIENT_CERT names /creds/go-service.crt, and that file does not exist. Fix: mount the bundle that `gaia clients register go-service` wrote and point the variable at it. See https://stain-win.github.io/troubleshooting/cert.valid
```

**Fix:** put the certificate back where the variable points, then start the service. See [cert.valid](/troubleshooting/cert.valid).

```sh
cd ~/gaia-compose
# Requires: docker, curl, ./compose.yaml, ./.env, ./go-service/compose.gaia.yaml, ./state/creds/go-service/go-service.crt.aside
export COMPOSE_FILE=compose.yaml:go-service/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose stop go-service
mv state/creds/go-service/go-service.crt.aside state/creds/go-service/go-service.crt
docker compose up -d --wait go-service
curl -fsS http://127.0.0.1:8081/
)
```

```text
secret loaded (34 characters)
```

### The client key cannot be read

The bundle is mounted, but the service's user may not open the private key: its mode was changed, or the container runs as a different user from the one that registered the client. The block removes all permissions from the key and restarts the service.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./go-service/compose.gaia.yaml, ./state/creds/go-service/go-service.key
export COMPOSE_FILE=compose.yaml:go-service/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
chmod 000 state/creds/go-service/go-service.key
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose restart go-service
for i in $(seq 1 30); do
  if docker compose logs --no-log-prefix --since "$T" go-service | grep -F 'permission denied' >/dev/null; then break; fi
  sleep 1
done
docker compose logs --no-log-prefix --since "$T" go-service
)
```

```text
go-service: cannot read production/database_url: GAIA_CLIENT_KEY names /creds/go-service.key, and this process cannot open it (permission denied). Fix: run the service as the user that registered the client; the key stays mode 0600, readable by that user only. See https://stain-win.github.io/troubleshooting/cert.permissions
```

**Fix:** give the key back its mode, `0600`. If the mode is already right, run the service as the user that registered the client: `compose.gaia.yaml` takes that user from `GAIA_UID` and `GAIA_GID` in `.env`. Do not make the key readable by others and do not run the service as `root`. See [cert.permissions](/troubleshooting/cert.permissions).

```sh
cd ~/gaia-compose
# Requires: docker, curl, ./compose.yaml, ./.env, ./go-service/compose.gaia.yaml, ./state/creds/go-service/go-service.key
export COMPOSE_FILE=compose.yaml:go-service/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose stop go-service
chmod 600 state/creds/go-service/go-service.key
docker compose up -d --wait go-service
curl -fsS http://127.0.0.1:8081/
)
```

```text
secret loaded (34 characters)
```

### Two things no message tells you

- A key that other users can read loads without any message from the client, so keep it at mode `0600`. From the release after 0.0.2 on, `gaia doctor` can check a service's certificate folder and reports such a key; the [`gaia doctor` reference](/reference/cli/doctor) has the option.
- `gaia clients register` refuses a name that is already registered, so it cannot write a lost certificate again. See [cert.valid](/troubleshooting/cert.valid).

## Use it in your own project

- Copy `main.go`, `startup.go`, `go.mod`, `go.sum`, `Dockerfile`, `.dockerignore` and `compose.gaia.yaml` from `examples/go-service`. Rename the service, the client and the `go-service` words in the messages together.
- The only Gaia dependency is the published client, `github.com/stain-win/gaia/libs/go`, pinned in `go.mod`. You do not need a copy of the Gaia repository to build. The [Go client reference](/reference/clients/go) lists its types and methods.
- `GAIA_ADDRESS` must use a name that the daemon's server certificate carries. In the Compose stack that name is `daemon`.
- Keep the certificate bundle, which holds the private key of the service, outside your project folder, and never commit it. The `Dockerfile` copies the whole folder into its build stage, and neither `.gitignore` nor `.dockerignore` of the example excludes a bundle. `compose.gaia.yaml` mounts it from outside the folder, read-only.
