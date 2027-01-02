---
name: consuming-gaia-secrets
description: Use when registering a service as a Gaia client, giving it a policy, importing its secret, mounting its certificate bundle, or debugging a "permission denied", "no such file or directory" or gRPC access error such as PERMISSION_DENIED when it reads that bundle or its secret; it also holds connect snippets for other stacks, while for connect code in Go, Rust/Actix or Next.js use the matching language skill together with it.
metadata:
  version: "1.0.1"
---

# Consuming Gaia Secrets

## Overview

This is the skill for the Docker Compose deployment of Gaia. It wires one
service into a deployment that is already running, and it does not deploy Gaia.
A service needs three things: a registered client identity with its own
CA-signed certificate bundle, a policy that grants it access to its own secrets,
and one of the three official client libraries pointed at the bundle.

The commands below run in the Docker Compose deployment from
https://stain-win.github.io/deployment/docker-compose, whose project directory is
`~/gaia-compose`. If your deployment lives in another directory, change the
`cd` line. On a systemd host, run the same `gaia` subcommands as the service
user (`sudo -u gaia gaia ...`) in place of `docker compose run --rm admin`; see
https://stain-win.github.io/deployment/systemd.

Run every command yourself. None of them needs a person or a passphrase.

## Before you start

Check that a daemon is reachable and unlocked. Its last line must read
`Gaia daemon status: unlocked`.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
docker compose run --rm admin status
```

```text
Gaia daemon status: unlocked
```

If the directory does not exist, the command cannot reach the daemon, or the
status is `locked`, stop here. This skill does not deploy or unlock Gaia.
Follow https://stain-win.github.io/deployment/docker-compose, then come back.

## Register the service

Write a policy that grants the service read and list on its own `production`
namespace and nothing else, then register the client with it. One command issues
the certificate, applies the policy and writes the bundle.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./seed
(set -eu; cd ~/gaia-compose
cat > seed/my-service-policy.json <<'EOF'
{
  "client_name": "my-service",
  "rules": [
    {
      "path": "my-service/production/*",
      "capabilities": ["read", "list"],
      "description": "Read my-service's own production secrets"
    }
  ]
}
EOF
docker compose run --rm admin clients register my-service -o /creds/my-service --policy /seed/my-service-policy.json --json
)
```

```text
  "client_name": "my-service",
  "ca_path": "/creds/my-service/ca.crt",
  "cert_path": "/creds/my-service/my-service.crt",
  "key_path": "/creds/my-service/my-service.key"
```

The JSON on standard output holds four keys. The bundle is complete and ready
to mount: there is nothing else to copy, locate or `chmod`.

| Key | Meaning | Mode |
|-----|---------|------|
| `ca_path` | the CA certificate that signed both sides | 0644 |
| `cert_path` | the client certificate | 0644 |
| `key_path` | the client private key | 0600 |
| `client_name` | the registered name; it is the first path segment in the policy | |

The paths are inside the admin container, where `/creds` is the host directory
`~/gaia-compose/state/creds`. On the host the bundle is
`~/gaia-compose/state/creds/my-service/`, a directory with mode 0700 owned by
your user.

`gaia clients register` refuses a registered name, with or without `--force`. If
a client's certificate or key is lost for good, the remedy is to revoke the old
client and register a new name, following
https://stain-win.github.io/troubleshooting/cert.valid. Revoking is the operator's
decision, so say what is lost and ask before anyone revokes.

## Add the secret

Write the secret to a file only the current user can read, import it, and remove
the file in the same block, also when the import fails. The value shown is a placeholder: take real values
from your own secret source and never put them in a file you keep.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./seed
(set -eu; cd ~/gaia-compose
umask 077
trap 'rm -f seed/my-service-secrets.json' EXIT
trap 'exit 130' INT TERM HUP
cat > seed/my-service-secrets.json <<'EOF'
{"my-service":{"production":{"database_url":"postgres://svc:example@db:5432/app"}}}
EOF
docker compose run --rm admin secrets import /seed/my-service-secrets.json
)
```

```text
Secrets Imported: 1
```

The shape is `{"<client>":{"<namespace>":{"<key>":"<value>"}}}`. The client name
must match the registered client and the policy path.

## Mount the bundle

Give the service the bundle read-only and tell it where everything is through
four environment variables. The service must run as the same user and group that
registered it (the compose project's `.env` holds them as `GAIA_UID` and
`GAIA_GID`): the bundle directory is mode 0700 and the key is mode 0600, so a
different user cannot read it, and the right fix is to run as the right user, not
to loosen the modes. The address is the daemon's Compose service name and port,
which is also the name its server certificate carries.

This block writes those settings to `compose.my-service.yaml`, a second Compose
file beside `compose.yaml`, and has Compose check the two together. The
`compose.yaml` file is not edited.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
(set -eu; cd ~/gaia-compose
cat > compose.my-service.yaml <<'EOF'
services:
  my-service:
    build: ./my-service
    user: "${GAIA_UID}:${GAIA_GID}"
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    environment:
      GAIA_ADDRESS: "daemon:50051"
      GAIA_CA_CERT: /creds/ca.crt
      GAIA_CLIENT_CERT: /creds/my-service.crt
      GAIA_CLIENT_KEY: /creds/my-service.key
    volumes:
      # Only this client's own bundle, read-only. Compose must not create a
      # missing directory: it would belong to root and block registration.
      - type: bind
        source: ./state/creds/my-service
        target: /creds
        read_only: true
        bind: { create_host_path: false }
    depends_on:
      daemon:
        condition: service_healthy
    restart: on-failure:3
EOF
docker compose -f compose.yaml -f compose.my-service.yaml config --quiet
echo "compose.my-service.yaml is valid"
)
```

```text
compose.my-service.yaml is valid
```

Put the application code and its `Dockerfile` in `~/gaia-compose/my-service`.
Name both files on every later command that concerns `my-service`, for example
to build and start it:
`docker compose -f compose.yaml -f compose.my-service.yaml up -d --build --wait my-service`.
Once it runs, a command that names only `compose.yaml` warns about an orphan
container. That is expected: do not add `--remove-orphans`, which removes the
service's container. The service publishes no port. If the host needs one, add a
`ports` entry bound to loopback, such as `"127.0.0.1:8080:8080"`.

Outside Compose, mount the same three files wherever the process can read them
and point the same four variables at them.

## Connect

For a Go, Rust/Actix or Next.js service, use the matching skill together with
this one. Each builds a tested reference service into `./my-service`, checks the
bundle files before it connects and names the fix for each startup failure:

- Go: `consuming-gaia-secrets-go`,
  https://stain-win.github.io/skills/consuming-gaia-secrets-go
- Rust and Actix: `consuming-gaia-secrets-rust-actix`,
  https://stain-win.github.io/skills/consuming-gaia-secrets-rust-actix
- Next.js: `consuming-gaia-secrets-nextjs`,
  https://stain-win.github.io/skills/consuming-gaia-secrets-nextjs

For any other framework, install the client library for your language: `go get
github.com/stain-win/gaia/libs/go/client`, `npm install @stain-win/gaia-client`
or `cargo add gaia-client`. Read the four variables, create the client once per
process, and fetch your secret by namespace and key.

Go:

```go
c, err := client.NewClient(client.Config{
    Address:        os.Getenv("GAIA_ADDRESS"),
    CACertFile:     os.Getenv("GAIA_CA_CERT"),
    ClientCertFile: os.Getenv("GAIA_CLIENT_CERT"),
    ClientKeyFile:  os.Getenv("GAIA_CLIENT_KEY"),
    Timeout:        5 * time.Second,
})
if err != nil { log.Fatal(err) }
defer c.Close()

value, err := c.GetSecret(ctx, "production", "database_url")
```

TypeScript (server-side code only; a secret fetched in client-bundled code ships
to the browser). The address must be a DNS name that the server certificate
carries, never an IP address:

```ts
import { createClient } from "@stain-win/gaia-client";

const client = await createClient({
  address: process.env.GAIA_ADDRESS!,
  caCertFile: process.env.GAIA_CA_CERT,
  clientCertFile: process.env.GAIA_CLIENT_CERT,
  clientKeyFile: process.env.GAIA_CLIENT_KEY,
});
const value = await client.getSecret("production", "database_url");
```

Rust (pass the variables explicitly; `GaiaClientConfig::from_env` reads
`GAIA_SERVER_ADDRESS`, not `GAIA_ADDRESS`):

```rust
use gaia_client::{GaiaClient, GaiaClientConfig};

let config = GaiaClientConfig::new(
    std::env::var("GAIA_ADDRESS")?,
    std::env::var("GAIA_CA_CERT")?,
    std::env::var("GAIA_CLIENT_CERT")?,
    std::env::var("GAIA_CLIENT_KEY")?,
);
let mut client = GaiaClient::connect(config).await?;
let secret = client.get_secret("production", "database_url").await?;
let value = secret.value;
```

Read your own namespace by its plain name: for client `my-service`,
`GetSecret("production", "database_url")` is checked against the policy path
`my-service/production/database_url`. The daemon resolves the namespace in this
order: a namespace the caller owns, then the shared `common` namespace, then the
legacy namespace named after another registered client; a name that matches none
is checked against the caller's own path.

A refused call comes back as a gRPC status code. A bundle file that the client
cannot open fails at startup, with the error of the operating system.

| Failure | Meaning | Fix |
|---------|---------|-----|
| `PERMISSION_DENIED` | the policy does not grant `read` on the resolved path | grant `read` on `my-service/production/*` in `seed/my-service-policy.json`, then `docker compose run --rm admin policy set my-service /seed/my-service-policy.json` |
| `PERMISSION_DENIED` with `client has been revoked` or `client is not registered` | no policy changes this: the daemon refuses the client itself | revoked: stop and ask the operator, who may have revoked it on purpose, and only with their agreement register a new name, because the revoked one stays revoked. Not registered: register the name. Then import the secret and mount the new bundle; https://stain-win.github.io/troubleshooting/cert.valid |
| `NOT_FOUND` | the policy permits the read, but the secret does not exist | import that namespace and key with the block under [Add the secret](#add-the-secret) |
| `FAILED_PRECONDITION` | the daemon is locked; this is not a client bug | `docker compose restart daemon`, which unlocks again from the passphrase file; when `docker compose up -d --wait daemon` returns, restart the service with `docker compose -f compose.yaml -f compose.my-service.yaml restart my-service`; https://stain-win.github.io/troubleshooting/database.unlocked |
| `no such file or directory` or `ENOENT` for a bundle file, `that file does not exist` from a reference service, or `bind source path does not exist` from Compose | a wrong mount or variable, or the file, or for the Compose message the whole bundle folder, is gone | correct the mount or the `GAIA_*` path in `compose.my-service.yaml`; if the client was never registered, run the block under [Register the service](#register-the-service); if it was, put the bundle back in `state/creds/my-service/`; https://stain-win.github.io/troubleshooting/cert.valid |
| `permission denied` or `EACCES` for a bundle file | the process runs as a user that cannot read the key | run the service as the user that registered the client (`user: "${GAIA_UID}:${GAIA_GID}"`); the key stays 0600; https://stain-win.github.io/troubleshooting/cert.permissions |

An empty value means that the client and the daemon do not match, or that the
secret was imported empty, so treat it as a failure. The JavaScript client
reports every connection problem as a deadline, so check the address, the CA and
the daemon, in that order.

The concepts page explains clients, namespaces and policies:
https://stain-win.github.io/concepts.

## Check it

Run the doctor for the new client. It checks five things and prints each as
`pass`, `fail` or `skipped`. It exits non-zero when any check fails.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env
docker compose run --rm admin doctor --client my-service --json
```

```text
      "id": "policy.access",
      "status": "pass",
      "message": "my-service is permitted to list secrets"
```

The JSON is `{"results": [{"id", "status", "message", "remediation"}]}`. Branch
on `results[].id`. For every result whose `status` is `fail`, run its
`remediation.command` exactly as printed, replacing only a `<policy-file>`
placeholder with your policy file (inside the admin container, `/seed/my-service-policy.json`),
then run the doctor again until nothing fails. The `remediation.docs_url` field
and the table link the page for each id.

There is one exception: never run a printed `gaia clients register` command, with
or without `--force`. The certificate checks here look at the administrator's own
certificate, and a registered name is refused, so the loop would never end. Read
the result's `message`, which names the `cert.valid` page for both certificate
checks, and follow https://stain-win.github.io/troubleshooting/cert.valid instead. A
printed `chmod` is run as before.

| Check id | What it proves | If it fails |
|----------|----------------|-------------|
| `daemon.reachable` | the daemon answers at the configured address | run its `remediation.command`; https://stain-win.github.io/troubleshooting/daemon.reachable |
| `database.unlocked` | the daemon is unlocked | run its `remediation.command`; https://stain-win.github.io/troubleshooting/database.unlocked |
| `cert.valid` | the certificate the command authenticates with exists and has not expired | do not run a printed `gaia clients register`; read `message` and follow https://stain-win.github.io/troubleshooting/cert.valid |
| `cert.permissions` | that certificate's private key is owner-only | run a printed `chmod`; do not run a printed `gaia clients register`, follow https://stain-win.github.io/troubleshooting/cert.valid instead; this check: https://stain-win.github.io/troubleshooting/cert.permissions |
| `policy.access` | the client's policy grants it access | run its `remediation.command` (replace only `<policy-file>`); https://stain-win.github.io/troubleshooting/policy.access |

The run above does not check your service's certificate files: `cert.valid` and
`cert.permissions` look at the certificate the command itself uses, so a service
bundle that other users can read still passes.
`gaia doctor --bundle <dir>` runs those two checks on a service's certificate
folder instead. Here it runs in the admin container, like the command above, and
`<dir>` is `/creds/my-service`. A `chmod` printed by that run names the path
inside the container, so run `chmod 600` on the host instead, on
`~/gaia-compose/state/creds/my-service/my-service.key`. Releases up to 0.0.2 do
not have the option. On those releases, check the mode with
`ls -l ~/gaia-compose/state/creds/my-service/`: `my-service.key` must show
`-rw-------`, and if it does not, run `chmod 600` on it.

When every check passes, the service can read its secret. Done.

## Common mistakes

- Putting a passphrase on a command line or in an environment variable. The
  passphrase belongs in a file, which this skill never touches; if a command asks
  for one, the deployment is not ready, so stop and return to the deployment
  guide.
- Running the daemon in a development or unsafe mode to make a failure go away.
  That mode cannot be promoted to a real database. Fix the failing check instead.
- Widening key permissions (a broader `chmod`, an access-control entry, a shared
  group) so another user can read the key. Keys stay owner-only: run the service
  as the user that owns the bundle.
- Turning off server-certificate verification. Verification stays on, and the
  server certificate must carry the name clients dial (the address host, here
  `daemon`); a wrong name is fixed when the certificate is generated with
  `--server-name`, never by skipping the check.
- Reading another client's namespace, or a namespace that is not yours, and
  expecting it to work. Read your own namespace by its plain name and grant it in
  your policy.
- Pointing a service at an admin certificate. Register one client per service so
  each has its own identity and its own policy.
- Keeping the seed file after the import. The block above removes it; real
  secrets must live only in Gaia.
- Forgetting that the client library is read-only. Writing or deleting secrets
  is an admin operation done with `gaia secrets` commands, not from the service.
