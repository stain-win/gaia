---
name: consuming-gaia-secrets-go
description: Use when a Go service needs to read a secret from Gaia over mTLS, when wiring the Gaia Go client into a service, or when a Go service fails to connect to Gaia or to read its secret, for example with "the Gaia daemon is locked", "cannot reach the Gaia daemon" or a certificate or key error.
metadata:
  version: "1.0.1"
  requires-base: "1.0.0"
---

# Consuming Gaia Secrets from Go

## Before you start

First follow the `consuming-gaia-secrets` skill
(https://stain-win.github.io/skills/consuming-gaia-secrets) through its checks; this
skill repeats none of its steps. It leaves the client `my-service` registered and,
in `~/gaia-compose`, the file `compose.my-service.yaml`, which builds the service
from `./my-service` and gives it that client's certificate bundle and the four
`GAIA_*` variables.

Run every command yourself. None of them needs a person or a passphrase.

## Get the code

This block copies the Go reference service into `./my-service`. It refuses to
replace a folder that is there: if `my-service` already holds your own code, do
not run it, and put the listings under [Connect](#connect) into your code.
The copy's `compose.gaia.yaml` belongs to the Go guide's own client, so do not
name it here.

```sh
cd ~/gaia-compose
# Requires: curl, tar
# step: download example/go-service=./my-service
(set -eu; cd ~/gaia-compose
if [ -e my-service ]; then
  echo "./my-service already exists; move it away before downloading again" >&2
  exit 1
fi
REF=main
tmp=$(mktemp -d)
curl -fsSL -o "$tmp/gaia.tar.gz" "https://github.com/stain-win/gaia/archive/$REF.tar.gz"
tar -xzf "$tmp/gaia.tar.gz" -C "$tmp" --strip-components=1
cp -R "$tmp/examples/go-service" ./my-service
rm -rf "$tmp"
)
```

## Connect

The only Gaia dependency is the published client. Require this exact version in
`go.mod` and commit `go.sum`:

```gomod file=examples/go-service/go.mod
github.com/stain-win/gaia/libs/go v0.0.0-20261223150011-ac493a6bf89c
```

The package is `github.com/stain-win/gaia/libs/go/client`. Connect, read one
secret by namespace and key, and close:

```go file=examples/go-service/main.go
// fetchSecret connects over mTLS and reads the secret.
func fetchSecret(cfg client.Config) (string, error) {
	c, err := client.NewClient(cfg)
	if err != nil {
		return "", err
	}
	defer c.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return c.GetSecret(ctx, namespace, secretID)
}
```

The service reads `production/database_url` once, before it listens, and keeps it
in memory. An empty value is a failure. `explain` in `startup.go` turns every
error into one line with its cause, fix and docs page:

```go file=examples/go-service/main.go
func loadSecret(getenv func(string) string, fetch func(client.Config) (string, error)) (string, error) {
	cfg, err := checkBundle(getenv)
	if err != nil {
		return "", err
	}
	value, err := fetch(cfg)
	if err != nil {
		return "", explain(err)
	}
	if value == "" {
		return "", &startupError{
			cause: namespace + "/" + secretID + " is empty",
			fix:   "import a value for the client go-service that is not empty",
			url:   urlGuide,
		}
	}
	return value, nil
}
```

Before it dials, the service checks that the four variables are set, that each
bundle file opens and that the three load as a certificate bundle, so a mount
mistake is not reported as a network error:

```go file=examples/go-service/startup.go
func checkBundle(getenv func(string) string) (client.Config, error) {
	names := []string{"GAIA_ADDRESS", "GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"}
	env := map[string]string{}
	for _, name := range names {
		if env[name] = getenv(name); env[name] == "" {
			return client.Config{}, &startupError{
				cause: name + " is not set",
				fix:   "set the four GAIA_* variables, as compose.gaia.yaml does",
				url:   urlGuide,
			}
		}
	}
	for _, name := range names[1:] {
		f, err := os.Open(env[name])
		if err != nil {
			return client.Config{}, bundleError(name, err)
		}
		f.Close()
	}
	if err := parseBundle(env); err != nil {
		return client.Config{}, err
	}
	return client.Config{
		Address:        env["GAIA_ADDRESS"],
		CACertFile:     env["GAIA_CA_CERT"],
		ClientCertFile: env["GAIA_CLIENT_CERT"],
		ClientKeyFile:  env["GAIA_CLIENT_KEY"],
	}, nil
}
```

## Build and start

Name both Compose files on every command that concerns `my-service`. This one
builds the image, starts the service and waits for its health check; if the
service does not start, it prints the log, which names the cause and the fix.

```sh
cd ~/gaia-compose
# Requires: docker, ./compose.yaml, ./.env, ./compose.my-service.yaml, ./my-service/go.mod
(set -eu; cd ~/gaia-compose
docker compose -f compose.yaml -f compose.my-service.yaml up -d --build --wait my-service || { docker compose -f compose.yaml -f compose.my-service.yaml logs --no-log-prefix my-service; exit 1; }
docker compose -f compose.yaml -f compose.my-service.yaml logs --no-log-prefix my-service
)
```

```text
go-service: read production/database_url over mTLS (34 characters)
```

The example calls itself `go-service` in what it prints, whatever the Compose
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
go-service: cannot read production/database_url: the Gaia daemon is locked. Fix: unlock it (in the Docker Compose stack: docker compose restart daemon). See https://stain-win.github.io/troubleshooting/database.unlocked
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

Other failures, by what the line says. Where it names `go-service`, read your own
client, `my-service`. Run a `gaia clients register` command that a message
mentions only after `client is not registered`; otherwise the client is
registered already.

| The line says | Fix |
|---------------|-----|
| `is not set` or `that file does not exist` | the variables and the bundle come from `compose.my-service.yaml`; correct it as the base skill writes it; https://stain-win.github.io/troubleshooting/cert.valid |
| `permission denied` | run the service as the user that registered the client; the key stays mode 0600; https://stain-win.github.io/troubleshooting/cert.permissions |
| `is not a PEM certificate` or `do not load` | point the three variables at the files of one registration; https://stain-win.github.io/troubleshooting/cert.valid |
| `client has been revoked` | stop and ask the operator, who may have revoked it on purpose. Only with their agreement register a new name as the base skill does, with its policy, secret and mount; the revoked name stays revoked; https://stain-win.github.io/troubleshooting/cert.valid |
| `client is not registered` | register `my-service` as the base skill does, import its secret and mount the new bundle; https://stain-win.github.io/troubleshooting/cert.valid |
| `the policy of this client does not allow it` | the client needs read and list on `my-service/production/*`; https://stain-win.github.io/troubleshooting/policy.access |
| `no such secret` or `is empty` | add `production/database_url` for `my-service` as the base skill does |
| `cannot reach the Gaia daemon` | check that the daemon runs and that `GAIA_ADDRESS` is a name its certificate carries; https://stain-win.github.io/troubleshooting/daemon.reachable |

The Go guide causes and fixes a missing certificate and an unreadable key:
https://stain-win.github.io/integrations/go.

## Make it your own service

- Keep `fetchSecret`, `loadSecret`, `checkBundle` and `explain`. Use the value
  where `server` holds it, to open your database or call your upstream, and never
  print or return it or anything taken from it.
- Change `namespace` and `secretID` to your secret, and the `go-service` words in
  `main.go` and `startup.go` to your client's name.
- The value is read once. After a secret changes in Gaia, restart the service.
- Your `Dockerfile` needs a health check, or `up --wait` returns before the
  service has read its secret.
- Commands and flags: https://stain-win.github.io/reference/cli. Clients, namespaces
  and policies: https://stain-win.github.io/concepts.
