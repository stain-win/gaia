---
title: "Rust and Actix integration"
description: "Add a small Actix HTTP service to the Docker Compose stack that reads one secret from Gaia over mTLS when it starts, built from the examples/rust-actix folder."
---

# Rust and Actix integration

`examples/rust-actix` is a small [Actix Web](https://actix.rs) service in Rust that reads one secret from Gaia over mTLS before it accepts traffic and keeps it in memory. It serves `GET /health` and `GET /`, which answers with the length of the secret and never the value.

## What you get and what you need

You need the stack of [Deploy with Docker Compose](/deployment/docker-compose), up and unlocked in `~/gaia-compose`, and `curl`. Docker compiles the service, so you do not need Rust on your host. You add one folder, `~/gaia-compose/rust-actix`, whose `compose.gaia.yaml` joins the stack. You do not edit the stack's `compose.yaml`.

The service gets its own client, `rust-actix`, its own certificate bundle and its own policy. It listens on `127.0.0.1:8082` of your host.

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

This block downloads the repository's source archive and copies the one folder into the stack's directory. It refuses to replace a `rust-actix` folder that is already there. To use another branch or tag, change the `REF` line.

```sh
cd ~/gaia-compose
# Requires: curl, tar
# step: download example/rust-actix=./rust-actix
(set -eu; cd ~/gaia-compose
if [ -e rust-actix ]; then
  echo "./rust-actix already exists; move it away before downloading again" >&2
  exit 1
fi
REF=main
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/gaia.tar.gz" "https://github.com/stain-win/gaia/archive/$REF.tar.gz"
tar -xzf "$tmp/gaia.tar.gz" -C "$tmp" --strip-components=1
cp -R "$tmp/examples/rust-actix" ./rust-actix
rm -rf "$tmp"
)
```

## 3. Register the client

The policy lets `rust-actix` read and list the secrets under its own `production` namespace and nothing else. `clients register` creates the client, applies the policy and writes the certificate bundle to `state/creds/rust-actix`. The block then imports one secret and removes the file it was in, also when the import fails. The value is a placeholder: for real work, take values from your own secret source.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./seed
(set -eu; cd ~/gaia-compose
cat > seed/rust-actix-policy.json <<'EOF'
{
  "client_name": "rust-actix",
  "rules": [
    {
      "path": "rust-actix/production/*",
      "capabilities": ["read", "list"],
      "description": "Read rust-actix's own production secrets"
    }
  ]
}
EOF
docker compose run --rm admin clients register rust-actix -o /creds/rust-actix --policy /seed/rust-actix-policy.json --json
umask 077
trap 'rm -f seed/rust-actix-secrets.json' EXIT
trap 'exit 130' INT TERM HUP
cat > seed/rust-actix-secrets.json <<'EOF'
{"rust-actix":{"production":{"database_url":"postgres://svc:example@db:5432/app"}}}
EOF
docker compose run --rm admin secrets import /seed/rust-actix-secrets.json
)
```

```text
  "key_path": "/creds/rust-actix/rust-actix.key"
Secrets Imported: 1
```

A name can be registered only once. Running this block a second time stops at `clients register`: no secret is written or imported.

## 4. Start the service

`COMPOSE_FILE` names both files, so the `docker compose` commands below see the stack and the service together. Compose builds the image from `rust-actix/`, starts the container and waits until its health check passes. The first build compiles the whole dependency tree and takes a few minutes. If the service does not start, the block prints its log, which names the cause and the fix, and stops.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./rust-actix/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:rust-actix/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose up -d --build --wait rust-actix || { docker compose logs --no-log-prefix rust-actix; exit 1; }
docker compose logs --no-log-prefix rust-actix
)
```

```text
rust-actix: read production/database_url over mTLS (34 characters)
```

## 5. Use it

```sh
cd ~/gaia-compose
# Requires: curl
curl -fsS http://127.0.0.1:8082/
```

```text
secret loaded (34 characters)
```

## How it works

The service reads `production/database_url` once, before it listens, and keeps it in memory. A secret you change in Gaia reaches the service only when it starts again: in `~/gaia-compose`, with `COMPOSE_FILE` set as above, run `docker compose restart rust-actix`.

`GET /` answers with the length of the value. No response and no log line holds the value or anything else taken from it.

Three things the code does itself, because the client does not:

- It builds the configuration with `GaiaClientConfig::new` from `GAIA_ADDRESS`, `GAIA_CA_CERT`, `GAIA_CLIENT_CERT` and `GAIA_CLIENT_KEY`. `GaiaClientConfig::from_env` reads the address from another variable, `GAIA_SERVER_ADDRESS`, so the example does not use it.
- It reads each of the three bundle files before it connects and checks that each holds a PEM certificate or key. The client's own file errors carry no path, and it connects even with a file that is no certificate, so its errors cannot say which file is wrong.
- It gives connecting and reading 10 seconds together. The client sets no time limit for connecting, and a daemon that never answers would otherwise hold the start for as long as the operating system waits.

## When it does not start

If the service cannot read its secret, it prints one line that names the cause, the fix and a troubleshooting page, and exits with code 1. It does not retry. Compose restarts it up to three times, so the same line can appear up to four times in the logs.

Each case below has a block that causes it on purpose and a block that fixes it, so you can see the message and check the fix on your own machine. The fix stops the service first, so that no automatic restart is under way while you repair the cause.

### The daemon is locked

The daemon holds no key, so it serves no secret. The block locks it and restarts the service.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./rust-actix/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:rust-actix/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose run --rm admin lock
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose restart rust-actix
for i in $(seq 1 30); do
  if docker compose logs --no-log-prefix --since "$T" rust-actix | grep -F 'the Gaia daemon is locked' >/dev/null; then break; fi
  sleep 1
done
docker compose logs --no-log-prefix --since "$T" rust-actix
)
```

```text
rust-actix: cannot read production/database_url: the Gaia daemon is locked. Fix: unlock it (in the Docker Compose stack: docker compose restart daemon). See https://stain-win.github.io/troubleshooting/database.unlocked
```

**Fix:** restart the daemon. It unlocks from its passphrase file at start-up. Then start the service. See [database.unlocked](/troubleshooting/database.unlocked).

```sh
cd ~/gaia-compose
# Requires: docker, curl, ./compose.yaml, ./.env, ./rust-actix/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:rust-actix/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose stop rust-actix
docker compose restart daemon
docker compose up -d --wait rust-actix
curl -fsS http://127.0.0.1:8082/
)
```

```text
secret loaded (34 characters)
```

### The client certificate is missing

The file that `GAIA_CLIENT_CERT` names is not in the mounted folder: the bundle was never written, was moved, or the variable names the wrong file. The block moves the certificate aside and restarts the service.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./rust-actix/compose.gaia.yaml, ./state/creds/rust-actix/rust-actix.crt
export COMPOSE_FILE=compose.yaml:rust-actix/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
mv state/creds/rust-actix/rust-actix.crt state/creds/rust-actix/rust-actix.crt.aside
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose restart rust-actix
for i in $(seq 1 30); do
  if docker compose logs --no-log-prefix --since "$T" rust-actix | grep -F 'that file does not exist' >/dev/null; then break; fi
  sleep 1
done
docker compose logs --no-log-prefix --since "$T" rust-actix
)
```

```text
rust-actix: cannot read production/database_url: GAIA_CLIENT_CERT names /creds/rust-actix.crt, and that file does not exist. Fix: mount the bundle that `gaia clients register rust-actix` wrote and point the variable at it. See https://stain-win.github.io/troubleshooting/cert.valid
```

**Fix:** put the certificate back where the variable points, then start the service. See [cert.valid](/troubleshooting/cert.valid).

```sh
cd ~/gaia-compose
# Requires: docker, curl, ./compose.yaml, ./.env, ./rust-actix/compose.gaia.yaml, ./state/creds/rust-actix/rust-actix.crt.aside
export COMPOSE_FILE=compose.yaml:rust-actix/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose stop rust-actix
mv state/creds/rust-actix/rust-actix.crt.aside state/creds/rust-actix/rust-actix.crt
docker compose up -d --wait rust-actix
curl -fsS http://127.0.0.1:8082/
)
```

```text
secret loaded (34 characters)
```

### The client key cannot be read

The bundle is mounted, but the service's user may not open the private key: its mode was changed, or the container runs as a different user from the one that registered the client. The block removes all permissions from the key and restarts the service.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./rust-actix/compose.gaia.yaml, ./state/creds/rust-actix/rust-actix.key
export COMPOSE_FILE=compose.yaml:rust-actix/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
chmod 000 state/creds/rust-actix/rust-actix.key
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose restart rust-actix
for i in $(seq 1 30); do
  if docker compose logs --no-log-prefix --since "$T" rust-actix | grep -F 'permission denied' >/dev/null; then break; fi
  sleep 1
done
docker compose logs --no-log-prefix --since "$T" rust-actix
)
```

```text
rust-actix: cannot read production/database_url: GAIA_CLIENT_KEY names /creds/rust-actix.key, and this process cannot open it (permission denied). Fix: run the service as the user that registered the client; the key stays mode 0600, readable by that user only. See https://stain-win.github.io/troubleshooting/cert.permissions
```

**Fix:** give the key back its mode, `0600`. If the mode is already right, run the service as the user that registered the client: `compose.gaia.yaml` takes that user from `GAIA_UID` and `GAIA_GID` in `.env`. Do not make the key readable by others and do not run the service as `root`. See [cert.permissions](/troubleshooting/cert.permissions).

```sh
cd ~/gaia-compose
# Requires: docker, curl, ./compose.yaml, ./.env, ./rust-actix/compose.gaia.yaml, ./state/creds/rust-actix/rust-actix.key
export COMPOSE_FILE=compose.yaml:rust-actix/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose stop rust-actix
chmod 600 state/creds/rust-actix/rust-actix.key
docker compose up -d --wait rust-actix
curl -fsS http://127.0.0.1:8082/
)
```

```text
secret loaded (34 characters)
```

### Two things no message tells you

- A key that other users can read loads without any message from the client, so keep it at mode `0600`. From the release after 0.0.2 on, `gaia doctor` can check a service's certificate folder and reports such a key; the [`gaia doctor` reference](/reference/cli/doctor) has the option.
- `gaia clients register` refuses a name that is already registered, so it cannot write a lost certificate again. See [cert.valid](/troubleshooting/cert.valid).

## Use it in your own project

- Copy `Cargo.toml`, `Cargo.lock`, `src/`, `Dockerfile`, `.dockerignore`, `.gitignore` and `compose.gaia.yaml` from `examples/rust-actix`. Rename the package, the service, the client and the `rust-actix` words in the messages together.
- The only Gaia dependency is the published crate, `gaia-client`, pinned to one exact version in `Cargo.toml`. You do not need a copy of the Gaia repository to build. The [Rust client reference](/reference/clients/rust) lists its types and methods.
- A route gets the secret as `web::Data<Secret>`. Its type has no `Debug` or `Display`, so it cannot be logged by accident; do not add them.
- `GAIA_ADDRESS` must use a name that the daemon's server certificate carries. In the Compose stack that name is `daemon`.
- Keep the certificate bundle, which holds the private key of the service, outside your project folder, and never commit it. The `Dockerfile` copies the whole folder into its build stage, and neither `.gitignore` nor `.dockerignore` of the example excludes a bundle. `compose.gaia.yaml` mounts it from outside the folder, read-only.
