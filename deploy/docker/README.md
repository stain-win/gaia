# Gaia Docker Environment Setup

This directory holds the **reference stack** (`compose.yaml`) and the **dev image** for local development.

---

## Dev image (zero-setup, local development only)

The dev image starts Gaia in unsafe mode with no manual certificate or database setup required.

```sh
# Build and run (from project root)
make docker-dev

# Or with Compose
docker compose -f deploy/docker/docker-compose.dev.yml up
```

| Environment variable | Default | Description |
|----------------------|---------|-------------|
| `GAIA_DEV_PASSPHRASE` | `devpassphrase` | Master passphrase (strength not enforced) |
| `GAIA_DEV_DIR` | `/tmp/gaia-dev` | Data directory inside the container |

> **Warning:** The dev image runs in unsafe mode. Do **not** use it in production or store real secrets in it.

---

## Docs site

The documentation site is a static build served by Caddy from its own image
(`Dockerfile.docs`), run locally with `docker-compose.docs.yml`. It is not part of
the daemon deployment below and holds no secrets.

```sh
make docs-up       # build the image and start it on 127.0.0.1:8080
make docs-verify   # fetch llms.txt, follow every link, check types and fences
make docs-down     # stop it
```

The port is published on the host loopback only. CI builds this same image and runs
`docs-verify` against it on every push and pull request. See `apps/docs/README.md`
for settings (`DOCS_HOST`, `DOCS_VERSION`, `DOCS_COMMIT`, `DOCS_PORT`) and the CI jobs.

---


## Reference stack (compose.yaml)

`compose.yaml` runs a complete Gaia deployment: it initialises the database on the first start,
starts the daemon unlocked, registers a sample client, and runs a sample Go service that reads one
secret over mTLS. It is the only production stack in this directory. The step-by-step guide is on
the docs site at `/deployment/docker-compose`.

### Prerequisites

- Docker with Compose v2 (`docker compose version`).
- A Linux `gaia` binary for the architecture Docker runs on.

### Prepare

Run these from this directory (`deploy/docker`).

1. **State directories.** The stack keeps its certificates, database and client credentials on the
   host, in directories you own:

   ```sh
   mkdir -p state/etc state/data state/creds/sample-app
   ```

   The layout changed: the sample app's bundle now lives in `state/creds/sample-app/`, and the
   `app` service mounts only that folder. A stack made with the older layout has to move its bundle
   first; see "If your stack is older than this layout" on the docs site at
   `/deployment/docker-compose`.

2. **Passphrase file.** The master passphrase is a Compose secret read from a file with mode 0600.
   Keep the file outside this directory so it is never committed or copied into an image. Create it
   empty with the right mode, then open it in an editor and write the passphrase on one line. The
   passphrase must pass Gaia's strength check, because this stack does not run in unsafe mode.

   ```sh
   mkdir -p "$HOME/.gaia-secrets"
   install -m 0600 /dev/null "$HOME/.gaia-secrets/passphrase"
   ${EDITOR:-vi} "$HOME/.gaia-secrets/passphrase"
   ```

3. **`.env` file.** Create `.env` next to `compose.yaml` with the host user and group ids (so the
   state directories stay owned by you) and the path of the passphrase file. The file names the
   path only, never the passphrase itself.

   ```sh
   printf 'GAIA_UID=%s\nGAIA_GID=%s\nGAIA_PASSPHRASE_FILE=%s\n' \
     "$(id -u)" "$(id -g)" "$HOME/.gaia-secrets/passphrase" > .env
   ```

4. **Linux binary in `bin/`.** `Dockerfile.gaia` copies a prebuilt binary from `bin/gaia`. Put the
   Linux release binary there and make it executable. From a source checkout you can build it
   instead (run from the repository root, then copy the result to `deploy/docker/bin/gaia`):

   ```sh
   make guide-binary GOOS=linux GOARCH=amd64 GUIDE_GOOS=linux GUIDE_GOARCH=amd64
   mkdir -p deploy/docker/bin
   cp bin/guide/gaia-linux-amd64 deploy/docker/bin/gaia
   ```

   Use `arm64` in all three places on an arm64 Docker host.

### Run

```sh
docker compose up -d --build
```

One command takes the stack to an unlocked daemon: `init` generates the certificates and the
database (a no-op when the database already exists), `daemon` starts and unlocks from the secret
file, `register` creates the `sample-app` client and imports the seed, and `app` reads its secret.
The gRPC port is not published on the host; only containers on the stack network reach the daemon.

```sh
docker compose ps
docker compose logs app
```

### Admin commands

Administrative commands run in a throwaway container through the `admin` service (profile
`tools`), which connects to the running daemon with the certificates under `state/`:

```sh
docker compose run --rm admin status
docker compose run --rm admin policy list
docker compose run --rm admin doctor
```

### Stop and restart

`docker compose stop` sends the daemon a signal and it exits within 5 seconds, because it forces
an exit 5 seconds after a signal. `stop_grace_period: 10s` leaves it twice that, so Compose does
not kill it first. A restart (`docker compose up -d`, or the daemon's `restart: on-failure:3`
policy) unlocks the daemon again from the same secret file, so nothing needs to be typed after a
restart. A wrong passphrase makes the daemon exit with code 3; the bounded restart count stops a
crash loop.

To remove the stack and its state, run `docker compose down` and delete `state/`. Deleting
`state/` destroys the database and the certificates.
