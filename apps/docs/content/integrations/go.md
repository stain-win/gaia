---
title: "Go integration"
description: "Add a small Go HTTP service to the Docker Compose stack that reads one secret from Gaia over mTLS when it starts, built from the examples/go-service folder."
---

# Go integration

`examples/go-service` is a small Go HTTP service that reads one secret from Gaia over mTLS before it accepts traffic and keeps it in memory. It serves `GET /health` and `GET /`, which answers with the length of the secret and never the value.

## What you get and what you need

You need the stack of [Deploy with Docker Compose](/deployment/docker-compose), up and unlocked in `~/gaia-compose`, and `curl`. You add one folder, `~/gaia-compose/go-service`, whose `compose.gaia.yaml` joins the stack. You do not edit the stack's `compose.yaml`.

The service gets its own client, `go-service`, its own certificate bundle and its own policy. It listens on `127.0.0.1:8081` of your host.

Each block below starts with `cd` and a `# Requires:` line, so it runs the same whether you paste it into a terminal or a script runs it on its own.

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
```

## 3. Register the client

The policy lets `go-service` read and list the secrets under its own `production` namespace and nothing else. `clients register` creates the client, applies the policy and writes the certificate bundle to `state/creds/go-service`. The block then imports one secret and removes the file it was in. The value is a placeholder: for real work, take values from your own secret source.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./seed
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
cat > seed/go-service-secrets.json <<'EOF'
{"go-service":{"production":{"database_url":"postgres://svc:example@db:5432/app"}}}
EOF
docker compose run --rm admin secrets import /seed/go-service-secrets.json
rm seed/go-service-secrets.json
```

```text
  "key_path": "/creds/go-service/go-service.key"
Secrets Imported: 1
```

A name can be registered only once. Running this block a second time fails at `clients register`.

## 4. Start the service

`COMPOSE_FILE` names both files, so the `docker compose` commands below see the stack and the service together. Compose builds the image from `go-service/`, starts the container and waits until its health check passes.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./go-service/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:go-service/compose.gaia.yaml
docker compose up -d --build --wait go-service
docker compose logs --no-log-prefix go-service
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
