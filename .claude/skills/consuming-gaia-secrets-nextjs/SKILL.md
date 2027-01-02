---
name: consuming-gaia-secrets-nextjs
description: Use when a Next.js app needs to read a secret from Gaia over mTLS on its server, when wiring the @stain-win/gaia-client package into Next.js, or when a Next.js server fails to start, to connect to Gaia or to read its secret, for example with "the Gaia daemon is locked", "cannot reach the Gaia daemon" or "cannot read its protocol file".
metadata:
  version: "1.0.1"
  requires-base: "1.0.0"
---

# Consuming Gaia Secrets from Next.js

## Before you start

First follow the `consuming-gaia-secrets` skill
(https://stain-win.github.io/skills/consuming-gaia-secrets) through its checks; this
skill repeats none of its steps. It leaves the client `my-service` registered and,
in `~/gaia-compose`, the file `compose.my-service.yaml`, which builds the app
from `./my-service` and gives it that client's certificate bundle and the four
`GAIA_*` variables.

Run every command yourself. None of them needs a person or a passphrase.

**The one rule that no tool enforces for you:** never pass the secret, or anything
taken from it, to a client component. Its props are sent to the browser.

## Get the code

This block copies the Next.js reference app into `./my-service`. It refuses to
replace a folder that is there: if `my-service` already holds your own code, do
not run it, and put the listings under [Connect](#connect) into your code. They
are excerpts; the whole files are in `examples/nextjs` of the repository, which
the guide at https://stain-win.github.io/integrations/nextjs downloads.
The copy's `compose.gaia.yaml` belongs to the Next.js guide's own client, so do
not name it here.

```sh
cd ~/gaia-compose
# Requires: curl, tar
# step: download example/nextjs=./my-service
(set -eu; cd ~/gaia-compose
if [ -e my-service ]; then
  echo "./my-service already exists; move it away before downloading again" >&2
  exit 1
fi
REF=main
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/gaia.tar.gz" "https://github.com/stain-win/gaia/archive/$REF.tar.gz"
tar -xzf "$tmp/gaia.tar.gz" -C "$tmp" --strip-components=1
cp -R "$tmp/examples/nextjs" ./my-service
rm -rf "$tmp"
)
```

## Connect

The only Gaia dependency is the published client. Write this exact version in
`package.json`, with no `^` or `~`, commit `package-lock.json` and install with
`npm ci --ignore-scripts`, as the `Dockerfile` does. npm also holds `0.1.0`, an
older release with a higher number, which a range such as `>=0.0.2` admits:

```json file=examples/nextjs/package.json
    "@stain-win/gaia-client": "0.0.2",
```

**Settings.** The client reads its `.proto` file from disk, next to its own code,
so `next.config.mjs` needs both of these. Without either one the build succeeds
and the server then stops with `cannot read its protocol file`:

```js file=examples/nextjs/next.config.mjs
  serverExternalPackages: ['@stain-win/gaia-client'],
  outputFileTracingIncludes: {
    '/*': ['./node_modules/@stain-win/gaia-client/proto/**/*']
  },
```

**Fetch once, at server start.** Next.js calls `register()` in
`instrumentation.ts` once and answers no request until it returns. `next build`
does not call it, so a build needs no daemon. The client needs Node.js:

```ts file=examples/nextjs/instrumentation.ts
export async function register() {
  // The client needs Node.js; this is not loaded for the Edge runtime.
  if (process.env.NEXT_RUNTIME === 'nodejs') {
    await import('./instrumentation-node')
  }
}
```

On a failure, end the process. A thrown error would leave a server that stays up
and answers 500 to everything, and nothing would restart it:

```ts file=examples/nextjs/instrumentation-node.ts
try {
  await loadSecret()
  console.log(`nextjs: read ${NAMESPACE}/${SECRET_ID} over mTLS (${secretLength()} characters)`)
} catch (err) {
  // A thrown error would leave a server that stays up and answers 500 to
  // everything. There is no retry loop: restarting is left to whatever runs the app.
  console.error(`nextjs: ${explain(err).message}`)
  process.exit(1)
}
```

**The client call.** `lib/gaia.ts` is the only module that talks to Gaia. The
client sets no time limit on reading a secret, so one limit covers connecting and
reading. `GAIA_ADDRESS` must be a DNS name that the server certificate carries
(here `daemon`), never an IP address:

```ts file=examples/nextjs/lib/gaia.ts
/** Connects over mTLS and reads the secret. */
async function fetchSecret(bundle: Bundle): Promise<string> {
  const client = await createClient(bundle)
  try {
    return await client.getSecret(NAMESPACE, SECRET_ID)
  } finally {
    await client.close()
  }
}
```

Before it dials, `checkBundle` in `lib/startup-error.ts` parses each bundle file,
because the client ignores a CA file that is not a certificate and then reports a
deadline, as if the daemon were down.

**Keep the value on `globalThis`.** Next.js bundles the startup hook apart from
the pages and routes, so a module variable set at startup is still empty in a
page:

```ts file=examples/nextjs/lib/secret-store.ts
import 'server-only'

const shared = globalThis as typeof globalThis & { __gaia?: { secret?: string } }

export const store = (shared.__gaia ??= {})
```

**What `server-only` does not do.** It makes `next build` fail when a client
component imports `lib/gaia.ts` or `lib/secret-store.ts`. It does not stop a
server component from passing the value to a client component as a prop. Never do
that, and never put the value in the markup.

## Build and start

Name both Compose files on every command that concerns `my-service`. This one
builds the image, starts the app and waits for its health check; if the app does
not start, it prints the log, which names the cause and the fix.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./compose.my-service.yaml, ./my-service/package.json
(set -eu; cd ~/gaia-compose
docker compose -f compose.yaml -f compose.my-service.yaml up -d --build --wait my-service || { docker compose -f compose.yaml -f compose.my-service.yaml logs --no-log-prefix my-service; exit 1; }
docker compose -f compose.yaml -f compose.my-service.yaml logs --no-log-prefix my-service
)
```

```text
nextjs: read production/database_url over mTLS (34 characters)
```

The example calls itself `nextjs` in what it prints, whatever the Compose service
and the client are called.

## Check it

The app publishes no port, so ask it from inside its container, for the page and
for the health route. The page shows the length of the secret, never the value;
34 is the length of the base skill's placeholder, so your own secret gives
another number.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./compose.my-service.yaml
(set -eu; cd ~/gaia-compose
docker compose -f compose.yaml -f compose.my-service.yaml exec -T my-service wget -qO- 127.0.0.1:8080/ | grep -o '<h1>Secret loaded ([0-9]* characters)</h1>'
docker compose -f compose.yaml -f compose.my-service.yaml exec -T my-service wget -qO- 127.0.0.1:8080/api/health
)
```

```text
<h1>Secret loaded (34 characters)</h1>
{"status":"ok"}
```

## When it does not start

The app exits with code 1 after one line that names the cause, the fix and a docs
page. It does not retry; Compose restarts it up to three times.

The next two blocks try the most common case, a locked daemon. Locking makes the
daemon refuse every client until the second block restarts it, so on a deployment
that others use, ask before you run them.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./compose.my-service.yaml
(set -eu; cd ~/gaia-compose
docker compose -f compose.yaml -f compose.my-service.yaml run --rm admin lock
T=$(date -u +%Y-%m-%dT%H:%M:%SZ)
docker compose -f compose.yaml -f compose.my-service.yaml restart my-service
for i in $(seq 1 30); do
  if docker compose -f compose.yaml -f compose.my-service.yaml logs --no-log-prefix --since "$T" my-service | grep -F 'the Gaia daemon is locked' >/dev/null; then break; fi
  sleep 1
done
docker compose -f compose.yaml -f compose.my-service.yaml logs --no-log-prefix --since "$T" my-service
)
```

```text
nextjs: cannot read production/database_url: the Gaia daemon is locked. Fix: unlock it (in the Docker Compose stack: docker compose restart daemon). See https://stain-win.github.io/troubleshooting/database.unlocked
```

**Fix:** restart the daemon, which unlocks from its passphrase file, then start
the app.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./compose.my-service.yaml
(set -eu; cd ~/gaia-compose
docker compose -f compose.yaml -f compose.my-service.yaml restart daemon
docker compose -f compose.yaml -f compose.my-service.yaml up -d --wait my-service
docker compose -f compose.yaml -f compose.my-service.yaml exec -T my-service wget -qO- 127.0.0.1:8080/api/health
)
```

```text
{"status":"ok"}
```

Other failures, by what the line says. Where it names `nextjs`, read your own
client, `my-service`. Run a `gaia clients register` command that a message
mentions only after `client is not registered`; otherwise the client is
registered already.

| The line says | Fix |
|---------------|-----|
| `is not set` or `that file does not exist` | the variables and the bundle come from `compose.my-service.yaml`; correct it as the base skill writes it; https://stain-win.github.io/troubleshooting/cert.valid |
| `permission denied` | run the app as the user that registered the client; the key stays mode 0600; https://stain-win.github.io/troubleshooting/cert.permissions |
| `is not a PEM` or `cannot set up TLS` | point the three variables at the files of one registration; https://stain-win.github.io/troubleshooting/cert.valid |
| `client has been revoked` | stop and ask the operator, who may have revoked it on purpose. Only with their agreement register a new name as the base skill does, with its policy, secret and mount; the revoked name stays revoked; https://stain-win.github.io/troubleshooting/cert.valid |
| `client is not registered` | register `my-service` as the base skill does, import its secret and mount the new bundle; https://stain-win.github.io/troubleshooting/cert.valid |
| `the policy of this client does not allow it` | the client needs read and list on `my-service/production/*`; https://stain-win.github.io/troubleshooting/policy.access |
| `no such secret` or `is empty` | add `production/database_url` for `my-service` as the base skill does |
| `cannot read its protocol file` | keep both settings of `next.config.mjs`, then build again |
| `cannot reach the Gaia daemon` | check that the daemon runs and that `GAIA_ADDRESS` is a DNS name its certificate carries; https://stain-win.github.io/troubleshooting/daemon.reachable |

The Next.js guide causes and fixes a missing certificate and an unreadable key:
https://stain-win.github.io/integrations/nextjs.

## Make it your own app

- For an app you already have, take `instrumentation.ts`,
  `instrumentation-node.ts`, `lib/gaia.ts`, `lib/secret-store.ts`,
  `lib/startup-error.ts` and the two settings, and keep a health route like
  `app/api/health/route.ts`. Leave `lib/startup-error.test.ts` behind: it
  imports with a `.ts` extension, which your type check refuses.
- A server component or route handler reads `store.secret`. Use it there, to
  query your database or call your upstream.
- Change `NAMESPACE` and `SECRET_ID` in `lib/startup-error.ts` to your secret,
  and the `nextjs` words in the messages to your client's name.
- The value is read once. After a secret changes in Gaia, restart the app.
- Your `Dockerfile` needs a health check that asks the app over HTTP, because
  Next.js prints `Ready` before the secret has arrived.
- Commands and flags: https://stain-win.github.io/reference/cli. Clients, namespaces
  and policies: https://stain-win.github.io/concepts.
