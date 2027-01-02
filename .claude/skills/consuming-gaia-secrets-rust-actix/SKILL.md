---
name: consuming-gaia-secrets-rust-actix
description: Use when a Rust or Actix service needs to read a secret from Gaia over mTLS, when wiring the gaia-client crate into a service, or when a Rust service fails to connect to Gaia or to read its secret, for example with "the Gaia daemon is locked", "cannot reach the Gaia daemon", "transport error" or a certificate or key error.
metadata:
  version: "1.0.1"
  requires-base: "1.0.0"
---

# Consuming Gaia Secrets from Rust and Actix

## Before you start

First follow the `consuming-gaia-secrets` skill
(https://stain-win.github.io/skills/consuming-gaia-secrets) through its checks; this
skill repeats none of its steps. It leaves the client `my-service` registered and,
in `~/gaia-compose`, the file `compose.my-service.yaml`, which builds the service
from `./my-service` and gives it that client's certificate bundle and the four
`GAIA_*` variables.

Run every command yourself. None of them needs a person or a passphrase.

## Get the code

This block copies the Rust reference service into `./my-service`. It refuses to
replace a folder that is there: if `my-service` already holds your own code, do
not run it, and put the listings under [Connect](#connect) into your code. They
are excerpts; the whole files are in `examples/rust-actix` of the repository,
which the guide at https://stain-win.github.io/integrations/rust-actix downloads.
The copy's `compose.gaia.yaml` belongs to the Rust guide's own client, so do not
name it here.

```sh
cd ~/gaia-compose
# Requires: curl, tar
# step: download example/rust-actix=./my-service
(set -eu; cd ~/gaia-compose
if [ -e my-service ]; then
  echo "./my-service already exists; move it away before downloading again" >&2
  exit 1
fi
REF=main
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/gaia.tar.gz" "https://github.com/stain-win/gaia/archive/$REF.tar.gz"
tar -xzf "$tmp/gaia.tar.gz" -C "$tmp" --strip-components=1
cp -R "$tmp/examples/rust-actix" ./my-service
rm -rf "$tmp"
)
```

## Connect

The only Gaia dependency is the published crate. Pin this exact version in
`Cargo.toml` and commit `Cargo.lock`:

```toml file=examples/rust-actix/Cargo.toml
gaia-client = "=0.0.2"
```

Build the configuration from the four variables yourself.
`GaiaClientConfig::from_env` reads the address from another variable,
`GAIA_SERVER_ADDRESS`, not `GAIA_ADDRESS`:

```rust file=examples/rust-actix/src/main.rs
/// Connects over mTLS and reads the secret.
pub async fn fetch_secret(bundle: Bundle) -> Result<String, GaiaError> {
    let config = GaiaClientConfig::new(
        bundle.address,
        bundle.ca_cert,
        bundle.client_cert,
        bundle.client_key,
    );
    let mut client = GaiaClient::connect(config).await?;
    Ok(client.get_secret(NAMESPACE, SECRET_ID).await?.value)
}
```

The client sets no time limit for connecting, so one limit (10 seconds in the
example) covers connecting and reading together. The service reads
`production/database_url` once, before it listens. An empty value is a failure:

```rust file=examples/rust-actix/src/startup.rs
    let bundle = check_bundle(getenv)?;
    let value = match timeout(limit, fetch(bundle)).await {
        Ok(Ok(value)) => value,
        Ok(Err(err)) => return Err(explain(&err)),
        Err(_) => return Err(unreachable_daemon(&format!("no answer within {limit:?}"))),
    };
```

The client's file errors carry no path, and it dials with a file that is no
certificate, so `check_bundle` in `startup.rs` reads each bundle file before it
dials and names the one that fails:

```rust file=examples/rust-actix/src/startup.rs
        // A directory opens and only then fails, so the file is read, not opened.
        let content = std::fs::read(path).map_err(|err| bundle_error(name, path, &err))?;
        check_pem(name, path, &content)?;
```

A PEM block that does not load comes back as `GaiaError::TlsError`, whose text
says only "transport error", and a key of another certificate as the daemon's
`DecryptError` alert or as a closed connection. An answer of the daemon is a
boxed gRPC status. Compare its code by number, so the service needs no `tonic`
dependency whose version has to match the client's:

```rust file=examples/rust-actix/src/startup.rs
        GaiaError::StatusError(status) => {
            status_failure(status.code() as i32, &described(status.message(), &**status))
        }
```

The value lives in a type without `Debug` or `Display`, so it cannot be logged by
accident; do not add them. A route gets it as `web::Data<Secret>`:

```rust file=examples/rust-actix/src/startup.rs
pub struct Secret(pub String);
```

## Build and start

Name both Compose files on every command that concerns `my-service`. This one
builds the image, starts the service and waits for its health check; if the
service does not start, it prints the log, which names the cause and the fix.
The first build compiles the whole dependency tree and takes a few minutes.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./compose.my-service.yaml, ./my-service/Cargo.toml
(set -eu; cd ~/gaia-compose
docker compose -f compose.yaml -f compose.my-service.yaml up -d --build --wait my-service || { docker compose -f compose.yaml -f compose.my-service.yaml logs --no-log-prefix my-service; exit 1; }
docker compose -f compose.yaml -f compose.my-service.yaml logs --no-log-prefix my-service
)
```

```text
rust-actix: read production/database_url over mTLS (34 characters)
```

The example calls itself `rust-actix` in what it prints, whatever the Compose
service and the client are called.

## Check it

The service publishes no port, so call it from inside its container. It answers
with the length of the secret, never the value; 34 is the length of the base
skill's placeholder, so your own secret gives another number.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./compose.my-service.yaml
docker compose -f compose.yaml -f compose.my-service.yaml exec -T my-service wget -qO- 127.0.0.1:8080/
```

```text
secret loaded (34 characters)
```

## When it does not start

The service exits with code 1 after one line that names the cause, the fix and a
docs page. It does not retry; Compose restarts it up to three times.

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
rust-actix: cannot read production/database_url: the Gaia daemon is locked. Fix: unlock it (in the Docker Compose stack: docker compose restart daemon). See https://stain-win.github.io/troubleshooting/database.unlocked
```

**Fix:** restart the daemon, which unlocks from its passphrase file, then start
the service.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./compose.my-service.yaml
(set -eu; cd ~/gaia-compose
docker compose -f compose.yaml -f compose.my-service.yaml restart daemon
docker compose -f compose.yaml -f compose.my-service.yaml up -d --wait my-service
docker compose -f compose.yaml -f compose.my-service.yaml exec -T my-service wget -qO- 127.0.0.1:8080/
)
```

```text
secret loaded (34 characters)
```

Other failures, by what the line says. Where it names `rust-actix`, read your own
client, `my-service`. Run a `gaia clients register` command that a message
mentions only after `client is not registered`; otherwise the client is
registered already.

| The line says | Fix |
|---------------|-----|
| `is not set` or `that file does not exist` | the variables and the bundle come from `compose.my-service.yaml`; correct it as the base skill writes it; https://stain-win.github.io/troubleshooting/cert.valid |
| `permission denied` | run the service as the user that registered the client; the key stays mode 0600; https://stain-win.github.io/troubleshooting/cert.permissions |
| `is not a PEM`, `cannot set up TLS` or `rejected the client certificate and key` | point the three variables at the files of one registration, and `GAIA_ADDRESS` at host:port; https://stain-win.github.io/troubleshooting/cert.valid |
| `client has been revoked` | stop and ask the operator, who may have revoked it on purpose. Only with their agreement register a new name as the base skill does, with its policy, secret and mount; the revoked name stays revoked; https://stain-win.github.io/troubleshooting/cert.valid |
| `client is not registered` | register `my-service` as the base skill does, import its secret and mount the new bundle; https://stain-win.github.io/troubleshooting/cert.valid |
| `the policy of this client does not allow it` | the client needs read and list on `my-service/production/*`; https://stain-win.github.io/troubleshooting/policy.access |
| `no such secret` or `is empty` | add `production/database_url` for `my-service` as the base skill does |
| `the daemon closed the connection before it answered` | use the three files of one registration: the key must belong to the certificate; if they match, check that the daemon still runs; https://stain-win.github.io/troubleshooting/cert.valid |
| `cannot reach the Gaia daemon` | check that the daemon runs and that `GAIA_ADDRESS` is a name its certificate carries; https://stain-win.github.io/troubleshooting/daemon.reachable |

The Rust guide causes and fixes a missing certificate and an unreadable key:
https://stain-win.github.io/integrations/rust-actix.

## Make it your own service

- Keep `fetch_secret`, `load_secret`, `check_bundle` and `explain`. Use the value
  where `index` holds it, to open your database or call your upstream, and never
  print or return it or anything taken from it.
- Change `NAMESPACE` and `SECRET_ID` to your secret, and the `rust-actix` words in
  `main.rs` and `startup.rs` to your client's name. The `Dockerfile` copies the
  binary by the package name in `Cargo.toml`, so rename both together.
- The value is read once. After a secret changes in Gaia, restart the service.
- Your `Dockerfile` needs a health check, or `up --wait` returns before the
  service has read its secret.
- Commands and flags: https://stain-win.github.io/reference/cli. Clients, namespaces
  and policies: https://stain-win.github.io/concepts.
