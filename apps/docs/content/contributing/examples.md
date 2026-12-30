---
title: "Examples"
description: "What each example in the repository shows, how to start it and which guide it belongs to."
---

# Examples

The folder [`examples`](https://github.com/stain-win/gaia/tree/main/examples) holds three reference services, three sample policies and two programs for `gaia exec`.

## Reference services

Each service reads the secret `database_url` in the namespace `production` over mTLS when it starts, before it listens, keeps it in memory and says what to fix when it cannot. No response and no log line holds the value.

| Folder | What it shows | Address on your host | Guide |
|--------|---------------|----------------------|-------|
| [`examples/go-service`](https://github.com/stain-win/gaia/tree/main/examples/go-service) | a Go HTTP service with the Go client | `127.0.0.1:8081` | [Go](/integrations/go) |
| [`examples/rust-actix`](https://github.com/stain-win/gaia/tree/main/examples/rust-actix) | a Rust and Actix Web service with the Rust client | `127.0.0.1:8082` | [Rust and Actix](/integrations/rust-actix) |
| [`examples/nextjs`](https://github.com/stain-win/gaia/tree/main/examples/nextjs) | a Next.js app that reads the secret on its server only | `127.0.0.1:8083` | [Next.js](/integrations/nextjs) |

### Start one

Each service joins the stack of [Deploy with Docker Compose](/deployment/docker-compose), so bring that up first. Then follow the service's guide: it downloads the folder, registers a client with the folder's name, imports the secret and starts the service. The folder's `compose.gaia.yaml` adds the service to the stack, and you do not edit the stack's `compose.yaml`. From the stack's folder, once the client is registered:

```bash
docker compose -f compose.yaml -f <name>/compose.gaia.yaml up -d --build --wait <name>
```

### Change one

Each example has its own tests:

```bash
(cd examples/go-service && GOWORK=off go vet ./... && GOWORK=off go test ./...)
(cd examples/rust-actix && cargo test --locked)
(cd examples/nextjs && npm ci --ignore-scripts && npm test)
```

The guides do not copy the files: a reader downloads the folder, and CI runs each guide against the commit under test. The three language skills quote lines of these files, and a docs test fails when a quoted line differs from the file. After a change, run the docs tests and, for a skill you had to touch, the [skill version check](/contributing/docs-site#skill-versions). How CI runs each example with the published client and with the one in the repository is under [Published client and `libs/`](/contributing/docs-site#published-client-and-libs).

## Sample policies

A policy file is loaded with `gaia policy set <client-name> <policy-file>`, and the `client_name` in the file must be that client name. How a path matches is under [Policies](/operations/secrets#policies) in Working with secrets.

| File | Client name | What it grants |
|------|-------------|----------------|
| [`examples/policy-example.json`](https://github.com/stain-win/gaia/blob/main/examples/policy-example.json) | `example-app` | the shared secrets and its own secrets |
| [`examples/policy-microservices.json`](https://github.com/stain-win/gaia/blob/main/examples/policy-microservices.json) | `api-gateway` | the shared secrets and its own secrets |
| [`examples/policy-readonly.json`](https://github.com/stain-win/gaia/blob/main/examples/policy-readonly.json) | `monitoring-service` | **nothing** |

> [!WARNING]
>
> `examples/policy-readonly.json` does not work. Its paths begin with `*/` and end with `*`, and such a path matches no secret. The daemon accepts the file without a message. Correcting the paths is not enough: in general no rule gives a service the secrets of another one. See [Other clients' secrets](/operations/secrets#other-clients-secrets).

The first two files also have rules for the secrets of other services, such as the `production` secrets of `shared-service`. In general such a rule grants nothing: see [Other clients' secrets](/operations/secrets#other-clients-secrets). The `write` and `delete` capabilities in these files have no effect today: the API that applications call only reads.

## Programs for gaia exec

[`examples/exec-demo.py`](https://github.com/stain-win/gaia/blob/main/examples/exec-demo.py) and [`examples/exec-demo.js`](https://github.com/stain-win/gaia/blob/main/examples/exec-demo.js) list the variables that `gaia exec` set for them. They print the beginning of each value, including the first 20 characters of a database URL and the first 10 of an API key, so run them against test secrets only:

```bash
gaia exec -- python3 examples/exec-demo.py
gaia exec -- node examples/exec-demo.js
```

They look for `production` secrets. With the admin certificate, `gaia exec` gets only the shared secrets, so give it a configuration that names a client's certificate: see [Run a command with secrets](/operations/secrets#run-a-command-with-secrets).
