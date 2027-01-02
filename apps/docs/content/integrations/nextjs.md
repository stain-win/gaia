---
title: "Next.js integration"
description: "Add a small Next.js app to the Docker Compose stack that reads one secret from Gaia over mTLS when its server starts and keeps it on the server, built from the examples/nextjs folder."
---

# Next.js integration

`examples/nextjs` is a small [Next.js](https://nextjs.org) app (App Router, standalone output) that reads one secret from Gaia over mTLS when its server starts and keeps it on the server. It serves one page, `GET /`, which says how long the secret is and never shows the value, and `GET /api/health`.

## What you get and what you need

You need the stack of [Deploy with Docker Compose](/deployment/docker-compose), up and unlocked in `~/gaia-compose`, and `curl`. Docker builds the app, so you do not need Node.js on your host. You add one folder, `~/gaia-compose/nextjs`, whose `compose.gaia.yaml` joins the stack. You do not edit the stack's `compose.yaml`.

The app gets its own client, `nextjs`, its own certificate bundle and its own policy. It listens on `127.0.0.1:8083` of your host.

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

This block downloads the repository's source archive and copies the one folder into the stack's directory. It refuses to replace a `nextjs` folder that is already there. To use another branch or tag, change the `REF` line.

```sh
cd ~/gaia-compose
# Requires: curl, tar
# step: download example/nextjs=./nextjs
(set -eu; cd ~/gaia-compose
if [ -e nextjs ]; then
  echo "./nextjs already exists; move it away before downloading again" >&2
  exit 1
fi
REF=main
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/gaia.tar.gz" "https://github.com/stain-win/gaia/archive/$REF.tar.gz"
tar -xzf "$tmp/gaia.tar.gz" -C "$tmp" --strip-components=1
cp -R "$tmp/examples/nextjs" ./nextjs
rm -rf "$tmp"
)
```

## 3. Register the client

The policy lets `nextjs` read and list the secrets under its own `production` namespace and nothing else. `clients register` creates the client, applies the policy and writes the certificate bundle to `state/creds/nextjs`. The block then imports one secret and removes the file it was in, also when the import fails. The value is a placeholder: for real work, take values from your own secret source.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./seed
(set -eu; cd ~/gaia-compose
cat > seed/nextjs-policy.json <<'EOF'
{
  "client_name": "nextjs",
  "rules": [
    {
      "path": "nextjs/production/*",
      "capabilities": ["read", "list"],
      "description": "Read nextjs's own production secrets"
    }
  ]
}
EOF
docker compose run --rm admin clients register nextjs -o /creds/nextjs --policy /seed/nextjs-policy.json --json
umask 077
trap 'rm -f seed/nextjs-secrets.json' EXIT
trap 'exit 130' INT TERM HUP
cat > seed/nextjs-secrets.json <<'EOF'
{"nextjs":{"production":{"database_url":"postgres://svc:example@db:5432/app"}}}
EOF
docker compose run --rm admin secrets import /seed/nextjs-secrets.json
)
```

```text
  "key_path": "/creds/nextjs/nextjs.key"
Secrets Imported: 1
```

A name can be registered only once. Running this block a second time stops at `clients register`: no secret is written or imported.

## 4. Start the app

`COMPOSE_FILE` names both files, so the `docker compose` commands below see the stack and the app together. Compose builds the image from `nextjs/`, starts the container and waits until its health check passes. The first build downloads the Node.js image and the npm packages. If the app does not start, the block prints its log, which names the cause and the fix, and stops.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose up -d --build --wait nextjs || { docker compose logs --no-log-prefix nextjs; exit 1; }
docker compose logs --no-log-prefix nextjs
)
```

```text
nextjs: read production/database_url over mTLS (34 characters)
```

## 5. Use it

Open `http://127.0.0.1:8083/` in a browser: the page says `Secret loaded (34 characters)`. The block asks for the same page and for the health route.

```sh
cd ~/gaia-compose
# Requires: curl
(set -eu; cd ~/gaia-compose
curl -fsS http://127.0.0.1:8083/ | grep -o '<h1>Secret loaded ([0-9]* characters)</h1>'
curl -fsS http://127.0.0.1:8083/api/health
)
```

```text
<h1>Secret loaded (34 characters)</h1>
{"status":"ok"}
```

## How it works

**The fetch is in `instrumentation.ts`.** Next.js calls its `register()` function once when the server starts, and answers no request until it returns. `next build` does not call it, so building the image needs no daemon and no `GAIA_*` variable. The client needs Node.js, so `instrumentation.ts` loads `instrumentation-node.ts` only in the Node.js runtime.

**A failure ends the process.** If `register()` threw instead, the server would stay up and answer `500` to everything. The process exits with code 1, so Compose can restart it and the health check does not pass. Next.js prints `Ready` before the secret has arrived, so the health check asks `/api/health` over HTTP and does not read the log.

**`next.config.mjs` needs two settings.** The Gaia client reads its `.proto` file from disk, next to its own code. `serverExternalPackages` keeps Next.js from moving the client's code into a bundle, away from that file, and `outputFileTracingIncludes` puts the file into the standalone output. Without either one the build succeeds and the server then stops at start with `the client cannot read its protocol file: ENOENT: no such file or directory`.

**The value is kept on `globalThis`.** Next.js bundles the startup hook apart from the pages and routes, so a module variable set at startup would still be empty in a page. `lib/secret-store.ts` keeps the value where all of them see it.

**`server-only` does not keep the value on the server by itself.** `lib/gaia.ts` and `lib/secret-store.ts` import it, so `next build` fails if a client component imports one of them: the Gaia module cannot be bundled for the browser. It does not stop a server component from passing the value to a client component as a prop, and a prop is sent to the browser. Never do that. Use the value on the server, to query your database or call your upstream, and never put it in the markup.

**A changed secret needs a restart.** The app reads `production/database_url` once. A secret you change in Gaia reaches it only when it starts again: in `~/gaia-compose`, with `COMPOSE_FILE` set as above, run `docker compose restart nextjs`.

**The address must be a DNS name.** The daemon's server certificate carries the name `daemon`, which is what `GAIA_ADDRESS` uses. An IP address that the certificate does not carry fails to connect. One that it does carry connects, but Node.js 24 warns that a TLS server name set to an IP address is not permitted and will be ignored in a future version (`DEP0123`). Use the name.

`GET /` answers with the length of the value. No response and no log line holds the value or anything else taken from it.

Two things the code does itself, because the client does not:

- It reads and parses each of the three bundle files before it connects. The client ignores a CA file that is not a certificate and reports a connection deadline, as if the daemon were down, and its errors for the other two files name no path.
- It gives connecting and reading 10 seconds together. The client sets no time limit on reading a secret.

## When it does not start

If the app cannot read its secret, it prints one line that names the cause, the fix and a troubleshooting page, and exits with code 1. It does not retry. Compose restarts it up to three times, so the same line can appear up to four times in the logs.

Each case below has a block that causes it on purpose and a block that fixes it, so you can see the message and check the fix on your own machine. The fix stops the service first, so that no automatic restart is under way while you repair the cause.

### The daemon is locked

The daemon holds no key, so it serves no secret. The block locks it and restarts the app.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose run --rm admin lock
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose restart nextjs
for i in $(seq 1 30); do
  if docker compose logs --no-log-prefix --since "$T" nextjs | grep -F 'the Gaia daemon is locked' >/dev/null; then break; fi
  sleep 1
done
docker compose logs --no-log-prefix --since "$T" nextjs
)
```

```text
nextjs: cannot read production/database_url: the Gaia daemon is locked. Fix: unlock it (in the Docker Compose stack: docker compose restart daemon). See https://stain-win.github.io/troubleshooting/database.unlocked
```

**Fix:** restart the daemon. It unlocks from its passphrase file at start-up. Then start the app. See [database.unlocked](/troubleshooting/database.unlocked).

```sh
cd ~/gaia-compose
# Requires: docker, curl, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose stop nextjs
docker compose restart daemon
docker compose up -d --wait nextjs
curl -fsS http://127.0.0.1:8083/ | grep -o '<h1>Secret loaded ([0-9]* characters)</h1>'
)
```

```text
<h1>Secret loaded (34 characters)</h1>
```

### The client certificate is missing

The file that `GAIA_CLIENT_CERT` names is not in the mounted folder: the bundle was never written, was moved, or the variable names the wrong file. The block moves the certificate aside and restarts the app.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml, ./state/creds/nextjs/nextjs.crt
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
mv state/creds/nextjs/nextjs.crt state/creds/nextjs/nextjs.crt.aside
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose restart nextjs
for i in $(seq 1 30); do
  if docker compose logs --no-log-prefix --since "$T" nextjs | grep -F 'that file does not exist' >/dev/null; then break; fi
  sleep 1
done
docker compose logs --no-log-prefix --since "$T" nextjs
)
```

```text
nextjs: cannot read production/database_url: GAIA_CLIENT_CERT names /creds/nextjs.crt, and that file does not exist. Fix: mount the bundle that `gaia clients register nextjs` wrote and point the variable at it. See https://stain-win.github.io/troubleshooting/cert.valid
```

**Fix:** put the certificate back where the variable points, then start the app. See [cert.valid](/troubleshooting/cert.valid).

```sh
cd ~/gaia-compose
# Requires: docker, curl, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml, ./state/creds/nextjs/nextjs.crt.aside
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose stop nextjs
mv state/creds/nextjs/nextjs.crt.aside state/creds/nextjs/nextjs.crt
docker compose up -d --wait nextjs
curl -fsS http://127.0.0.1:8083/ | grep -o '<h1>Secret loaded ([0-9]* characters)</h1>'
)
```

```text
<h1>Secret loaded (34 characters)</h1>
```

### The client key cannot be read

The bundle is mounted, but the app's user may not open the private key: its mode was changed, or the container runs as a different user from the one that registered the client. The block removes all permissions from the key and restarts the app.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml, ./state/creds/nextjs/nextjs.key
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
chmod 000 state/creds/nextjs/nextjs.key
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose restart nextjs
for i in $(seq 1 30); do
  if docker compose logs --no-log-prefix --since "$T" nextjs | grep -F 'permission denied' >/dev/null; then break; fi
  sleep 1
done
docker compose logs --no-log-prefix --since "$T" nextjs
)
```

```text
nextjs: cannot read production/database_url: GAIA_CLIENT_KEY names /creds/nextjs.key, and this process cannot open it (permission denied). Fix: run the app as the user that registered the client; the key stays mode 0600, readable by that user only. See https://stain-win.github.io/troubleshooting/cert.permissions
```

**Fix:** give the key back its mode, `0600`. If the mode is already right, run the app as the user that registered the client: `compose.gaia.yaml` takes that user from `GAIA_UID` and `GAIA_GID` in `.env`. Do not make the key readable by others and do not run the app as `root`. See [cert.permissions](/troubleshooting/cert.permissions).

```sh
cd ~/gaia-compose
# Requires: docker, curl, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml, ./state/creds/nextjs/nextjs.key
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
(set -eu; cd ~/gaia-compose
docker compose stop nextjs
chmod 600 state/creds/nextjs/nextjs.key
docker compose up -d --wait nextjs
curl -fsS http://127.0.0.1:8083/ | grep -o '<h1>Secret loaded ([0-9]* characters)</h1>'
)
```

```text
<h1>Secret loaded (34 characters)</h1>
```

### Two things no message tells you

- A key that other users can read loads without any message from the client, so keep it at mode `0600`. From the release after 0.0.2 on, `gaia doctor` can check a service's certificate folder and reports such a key; the [`gaia doctor` reference](/reference/cli/doctor) has the option.
- `gaia clients register` refuses a name that is already registered, so it cannot write a lost certificate again. See [cert.valid](/troubleshooting/cert.valid).

## Use it in your own project

- Copy `instrumentation.ts`, `instrumentation-node.ts`, `lib/gaia.ts`, `lib/secret-store.ts`, `lib/startup-error.ts` and the two Gaia settings of `next.config.mjs`, and add `@stain-win/gaia-client` to your `package.json` at one exact version. You do not need a copy of the Gaia repository to build. The [JavaScript client reference](/reference/clients/javascript) lists the package's types and methods. `Dockerfile`, `.dockerignore` and `compose.gaia.yaml` show how the example is built and run; the `Dockerfile`'s health check asks `app/api/health/route.ts`. Leave `lib/startup-error.test.ts` behind: it imports with a `.ts` extension, which your type check refuses unless `tsconfig.json` allows it.
- Rename the client, the service and the `nextjs` words in the messages and in `lib/startup-error.ts` together, and set the namespace and secret name there.
- A server component or route handler reads the value from `store.secret` in `lib/secret-store.ts`. The client needs Node.js, so keep the routes that use it on the Node.js runtime, which is the default.
- `GAIA_ADDRESS` must use a name that the daemon's server certificate carries. In the Compose stack that name is `daemon`.
- Keep the certificate bundle, which holds the private key of the service, outside your project folder, and never commit it. The `Dockerfile` copies the whole folder into its build stage, and neither `.gitignore` nor `.dockerignore` of the example excludes a bundle. `compose.gaia.yaml` mounts it from outside the folder, read-only.
