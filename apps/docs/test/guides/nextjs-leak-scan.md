# Next.js browser leak scan (test only)

This page is not published. It is the second half of a CI chain: `scripts/run-guide.mjs integration-nextjs-leak` runs the Docker Compose guide and the whole Next.js guide (`content/integrations/nextjs.md`) first, then this page in the same sandbox, against the app those left running.

It proves two things (D-16). The reference does not send its secret to the browser: nothing the server answers holds it. The scan can see: the same app, built with a page that passes the secret to a client component, is caught. `server-only` does not stop that build.

The secret for this page is a random value made here, so finding it can mean only one thing. No block prints it.

## 1. Get the scanner and the leaking page

The runner places both in `./nextjs-leak`: `scripts/scan-browser-leak.mjs` and `test/fixtures/nextjs-leak`.

```sh
cd ~/gaia-compose
# Requires: none
# step: download nextjs-leak=./nextjs-leak
echo "this page is test only: the guide runner places ./nextjs-leak" >&2
exit 1
```

## 2. Give the app a random secret

48 hex digits, which HTML and RSC escaping leave as they are. The value goes from one file to another without appearing in a command line or in any output. The app reads its secret at start, so it is restarted.

```sh
cd ~/gaia-compose
# Requires: docker, openssl, ./compose.yaml, ./.env, ./seed, ./nextjs/compose.gaia.yaml
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
umask 077
openssl rand -hex 24 > leak-sentinel
printf '{"nextjs":{"production":{"database_url":"%s"}}}\n' "$(cat leak-sentinel)" > seed/leak-secrets.json
docker compose run --rm admin secrets import /seed/leak-secrets.json --overwrite
rm seed/leak-secrets.json
docker compose restart nextjs
docker compose up -d --wait nextjs || { docker compose logs --no-log-prefix nextjs; exit 1; }
```

```text
Secrets Imported: 1
```

## 3. Scan the reference app

The static files, and `public/` if the image has one, are copied out of the running container, so the scan reads the files this server hands out. It must exit 0.

```sh
cd ~/gaia-compose
# Requires: docker, node, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml, ./leak-sentinel, ./nextjs-leak/scan-browser-leak.mjs
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
docker compose cp nextjs:/app/.next/static ./clean-static
dirs=(--dir ./clean-static)
public=$(docker compose exec -T nextjs sh -c 'if test -d /app/public; then echo yes; fi')
if [ "$public" = yes ]; then
  docker compose cp nextjs:/app/public ./clean-public
  dirs+=(--dir ./clean-public)
fi
node nextjs-leak/scan-browser-leak.mjs http://127.0.0.1:8083 --sentinel-file leak-sentinel "${dirs[@]}"
echo "the reference app passed the scan" | tee clean-scan-passed
```

```text
scan-browser-leak: clean
the reference app passed the scan
```

## 4. Make the app leak

A server page that passes the secret to a client component, which shows only its length. It looks the same on screen.

```sh
cd ~/gaia-compose
# Requires: ./nextjs/app, ./nextjs-leak/app/page.tsx, ./nextjs-leak/app/leak-client.tsx
cp nextjs-leak/app/page.tsx nextjs-leak/app/leak-client.tsx nextjs/app/
```

## 5. Build the leaking app

The build succeeds, although the secret's modules import `server-only`.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml, ./nextjs/app/leak-client.tsx
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
docker compose up -d --build --wait nextjs || { docker compose logs --no-log-prefix nextjs; exit 1; }
```

## 6. The scan must catch it

The exit code must be exactly 1: 0 means the leak was missed, and 2 that the scan did not run properly. Both the HTML and the RSC payload must be named.

```sh
cd ~/gaia-compose
# Requires: docker, node, ./compose.yaml, ./.env, ./nextjs/compose.gaia.yaml, ./leak-sentinel, ./clean-scan-passed, ./nextjs-leak/scan-browser-leak.mjs
export COMPOSE_FILE=compose.yaml:nextjs/compose.gaia.yaml
docker compose cp nextjs:/app/.next/static ./leaking-static
dirs=(--dir ./leaking-static)
public=$(docker compose exec -T nextjs sh -c 'if test -d /app/public; then echo yes; fi')
if [ "$public" = yes ]; then
  docker compose cp nextjs:/app/public ./leaking-public
  dirs+=(--dir ./leaking-public)
fi
rc=0
node nextjs-leak/scan-browser-leak.mjs http://127.0.0.1:8083 --sentinel-file leak-sentinel "${dirs[@]}" > leak-scan.txt || rc=$?
cat leak-scan.txt
if [ "$rc" -ne 1 ]; then
  echo "expected the scan to report a leak (exit 1), got exit $rc" >&2
  exit 1
fi
grep '^LEAK HTML ' leak-scan.txt > /dev/null
grep '^LEAK RSC ' leak-scan.txt > /dev/null
rm leak-sentinel
cat clean-scan-passed
echo "the deliberate leak was caught"
```

```text
the reference app passed the scan
the deliberate leak was caught
```
