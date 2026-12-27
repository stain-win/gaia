# Lost certificate proof (test only)

This page is not published. It follows the procedure "The client is registered and its certificate or key is lost" on [`/troubleshooting/cert.valid`](../../content/troubleshooting/cert.valid.md) on the hero stack: `scripts/run-guide.mjs clients-revoke` runs the whole Docker Compose guide first, then every `sh` block here in the same sandbox. It proves that a client that could read its secret is denied after `gaia clients revoke`, that its name stays taken, and that a new name reads the same value.

CI runs it (the `Guide clients-revoke` job). A coding agent must not run it, or any block of it, from its own shell: it revokes a client, and that command is the user's to give. `test/clients-revoke.test.mjs` checks the page without Docker.

## 1. A client that can read its secret

The setup registers `lost-app` with a policy for its own `production` namespace and imports one secret. The value is a placeholder.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./seed
cat > seed/lost-app-policy.json <<'EOF'
{
  "client_name": "lost-app",
  "rules": [
    {
      "path": "lost-app/production/*",
      "capabilities": ["read", "list"],
      "description": "Read lost-app's own production secrets"
    }
  ]
}
EOF
docker compose run --rm -T admin clients register lost-app -o /creds/lost-app --policy /seed/lost-app-policy.json --json </dev/null
umask 077
cat > seed/lost-app-secrets.json <<'EOF'
{"lost-app":{"production":{"database_url":"postgres://svc:example@db:5432/app"}}}
EOF
docker compose run --rm -T admin secrets import /seed/lost-app-secrets.json </dev/null
rm seed/lost-app-secrets.json
```

```text
"client_name": "lost-app"
Secrets Imported: 1
```

The hero stack's sample app reads `production/database_url` with whatever bundle it is given. Here it gets the `lost-app` bundle.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./state/creds/lost-app/lost-app.key
docker compose run --rm --no-deps -T -v "$PWD/state/creds/lost-app:/lost:ro" -e GAIA_CA_CERT=/lost/ca.crt -e GAIA_CLIENT_CERT=/lost/lost-app.crt -e GAIA_CLIENT_KEY=/lost/lost-app.key app </dev/null
```

```text
sample-app: read production/database_url over mTLS (34 characters)
```

## 2. Without a terminal and without `--yes`, nothing is revoked

The block fails if the command succeeds, and the client must still read its secret afterwards.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./state/creds/lost-app/lost-app.key
if out=$(docker compose run --rm -T admin clients revoke lost-app </dev/null 2>&1); then
  printf '%s\n' "$out"
  echo "unexpected: the client was revoked without --yes"
  exit 1
fi
printf '%s\n' "$out"
docker compose run --rm --no-deps -T -v "$PWD/state/creds/lost-app:/lost:ro" -e GAIA_CA_CERT=/lost/ca.crt -e GAIA_CLIENT_CERT=/lost/lost-app.crt -e GAIA_CLIENT_KEY=/lost/lost-app.key app </dev/null
```

```text
pass --yes to continue non-interactively
sample-app: read production/database_url over mTLS (34 characters)
```

## 3. Revoke the old client

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
docker compose run --rm -T admin clients revoke lost-app --yes </dev/null
```

```text
Client "lost-app" is revoked. The client API now refuses its certificate.
A name that is also in tls.admin_common_names (by default: gaia_client) keeps its admin access
until it is taken out of that list and the daemon is restarted.
Its secrets and policy are kept. Its name stays taken and cannot be registered again.
```

The same bundle is now denied. The block fails if the read succeeds.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./state/creds/lost-app/lost-app.key
if out=$(docker compose run --rm --no-deps -T -v "$PWD/state/creds/lost-app:/lost:ro" -e GAIA_CA_CERT=/lost/ca.crt -e GAIA_CLIENT_CERT=/lost/lost-app.crt -e GAIA_CLIENT_KEY=/lost/lost-app.key app </dev/null 2>&1); then
  printf '%s\n' "$out"
  echo "unexpected: the revoked client read its secret"
  exit 1
fi
printf '%s\n' "$out"
```

```text
code = PermissionDenied desc = client has been revoked
```

The name stays taken: registering it again is refused, `--force` included. The block fails if the registration succeeds.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./state/creds/lost-app/lost-app.key
if out=$(docker compose run --rm -T admin clients register lost-app -o /creds/lost-app --force </dev/null 2>&1); then
  printf '%s\n' "$out"
  echo "unexpected: a revoked name was registered again"
  exit 1
fi
printf '%s\n' "$out"
```

```text
code = AlreadyExists
```

## 4. Register a new name and import the secret under it

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./seed
cat > seed/lost-app-2-policy.json <<'EOF'
{
  "client_name": "lost-app-2",
  "rules": [
    {
      "path": "lost-app-2/production/*",
      "capabilities": ["read", "list"],
      "description": "Read lost-app-2's own production secrets"
    }
  ]
}
EOF
docker compose run --rm -T admin clients register lost-app-2 -o /creds/lost-app-2 --policy /seed/lost-app-2-policy.json --json </dev/null
umask 077
cat > seed/lost-app-2-secrets.json <<'EOF'
{"lost-app-2":{"production":{"database_url":"postgres://svc:example@db:5432/app"}}}
EOF
docker compose run --rm -T admin secrets import /seed/lost-app-2-secrets.json </dev/null
rm seed/lost-app-2-secrets.json
```

```text
"client_name": "lost-app-2"
Secrets Imported: 1
```

## 5. Point the service at the new bundle

The mount and the certificate and key variables now name the new bundle, and the service reads the same value.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./state/creds/lost-app-2/lost-app-2.key
docker compose run --rm --no-deps -T -v "$PWD/state/creds/lost-app-2:/lost:ro" -e GAIA_CA_CERT=/lost/ca.crt -e GAIA_CLIENT_CERT=/lost/lost-app-2.crt -e GAIA_CLIENT_KEY=/lost/lost-app-2.key app </dev/null
```

```text
sample-app: read production/database_url over mTLS (34 characters)
```
