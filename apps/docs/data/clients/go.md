The Go client reads secrets from the Gaia daemon over mTLS. In its module, `github.com/stain-win/gaia/libs/go`, the package `client` reads secrets and the package `gaiatest` starts a throwaway daemon in a Go test.

## Install

```sh
go get github.com/stain-win/gaia/libs/go
```

After you import `github.com/stain-win/gaia/libs/go/client` in your code, run `go mod tidy`. Until then `go build` stops with `missing go.sum entry`.

## Connect

The [Go integration guide](/integrations/go) registers a client, mounts its certificates and runs a service that reads one secret. `client.NewClient` takes the daemon's address and three files of a registered client: the CA certificate, the client certificate and the client key.

## `client.Config`

`Address` must use a name that the daemon's server certificate carries. `Timeout` is 5 seconds when it is zero.

Leave `Insecure` unset. It turns TLS off, and the daemon accepts only mutual TLS, so a connection with it fails.

## `client.NewClient`

It lists the client's secrets once to prove that the connection works, so it fails when the daemon is locked, cannot be reached or refuses the client. That call gets 2 seconds, or `Timeout` when it is shorter.

## `client.Client.GetSecret`

The client's policy must grant `read` on the path that the namespace resolves to. See [Namespaces and errors](#namespaces-and-errors).

## `client.Client.ListSecrets`

The result maps a namespace to its secrets, and each secret id to its value. It holds the secrets of the client's own namespaces and of `common` on which the policy grants both `list` and `read`. The others are left out without an error. A namespace of another client is not listed, even when `GetSecret` can read from it. One namespace name as the second argument limits the result to that namespace.

```go
ctx := context.Background()

all, err := gaiaClient.ListSecrets(ctx)
if err != nil {
    log.Fatalf("list secrets: %v", err)
}
for namespace, secrets := range all {
    // Report the count, never the values.
    fmt.Printf("%s: %d secrets\n", namespace, len(secrets))
}

production, err := gaiaClient.ListSecrets(ctx, "production")
if err != nil {
    log.Fatalf("list the production secrets: %v", err)
}
fmt.Printf("production: %d secrets\n", len(production["production"]))
```

## `client.Client.LoadEnv`

It sets one environment variable for each secret that `ListSecrets` returns, and overwrites a variable of the same name. The name is the secret id in upper case, with hyphens replaced by underscores. `Prefix` and `UseNamespace` put parts in front of it. Without `UseNamespace`, two namespaces that hold the same id set the same variable, and which value stays is not defined. Processes that your service starts inherit these variables.

```go
ctx := context.Background()

// Sets DATABASE_URL from the secret database_url.
if err := gaiaClient.LoadEnv(ctx); err != nil {
    log.Fatalf("load secrets: %v", err)
}

// Sets GAIA_PRODUCTION_DATABASE_URL from production/database_url.
opts := client.LoadEnvOptions{Prefix: "GAIA", UseNamespace: true}
if err := gaiaClient.LoadEnv(ctx, opts); err != nil {
    log.Fatalf("load secrets: %v", err)
}
```

## `gaiatest.NewServer`

It needs a `gaia` binary on `PATH`, or one named by `GAIA_BIN` or `WithBin`. It starts that binary in unsafe mode, which is for tests only, on a loopback port. When the test ends, it stops the daemon and removes its files. The passphrase is `gaiatest-dev` unless `WithPassphrase` sets another.

`WithSecrets` stores the secrets your test reads:

```go
srv := gaiatest.NewServer(t, gaiatest.WithSecrets(map[string]map[string]string{
    "app": {"db-password": "test"},
}))
gaiaClient, err := client.NewClient(srv.ClientConfig())
```

If the daemon does not start, the test fails with the daemon's own output. If the test run times out or is killed, the daemon is ended and its files are removed all the same. Windows is the exception: there the daemon keeps running, and its files with the private keys stay in the temporary folder.

## `gaiatest.Server`

> [!WARNING]
>
> In version 0.0.2 a client cannot connect to this server: `CertDir` stays empty, and `WithSecrets` and `ClientConfig` do not exist. Each run leaves a folder `gaia-ephemeral-*` with private keys in the system's temporary folder. While 0.0.2 is the newest version, start a daemon with [`gaia dev`](/reference/cli/dev) and register a client for your tests yourself.

The certificate in `CertDir` belongs to a registered client named `gaiatest` with the default policy, so a test reads secrets as your service does.

## Errors

`GetSecret` and `ListSecrets` return the gRPC status error as it is. `NewClient` and `LoadEnv` wrap it with `%w`. `status.Code` reads the code in both cases.

### Namespaces and errors

A client reads its own namespaces by name. For a client registered as `my-app`, `GetSecret(ctx, "production", "database_url")` is checked against the policy path `my-app/production/database_url`, so the policy must grant `read` on it. The default policy grants `read` and `list` on `my-app/*` and `common/*`.

The daemon resolves the namespace in this order:

1. a namespace of the calling client that holds at least one secret;
2. the shared `common` namespace;
3. the legacy namespace named after another registered client, checked against `<that-client>/<namespace>/<id>`, so the policy must grant that path.

A name that is none of these is checked against the caller's own path, `<client>/<namespace>/<id>`.

| Code | Meaning |
|------|---------|
| `PERMISSION_DENIED` | the policy does not grant `read` on the resolved path |
| `NOT_FOUND` | the policy permits the read but the secret does not exist |
| `FAILED_PRECONDITION` | the daemon is locked |

```go
import (
    "context"
    "fmt"

    "google.golang.org/grpc/codes"
    "google.golang.org/grpc/status"
)

ctx := context.Background()

secret, err := gaiaClient.GetSecret(ctx, "production", "database_url")
switch status.Code(err) {
case codes.OK:
    // Report the length, never the secret itself.
    fmt.Printf("database_url has %d characters\n", len(secret))
case codes.PermissionDenied: // PERMISSION_DENIED: grant read on my-app/production/* in the policy
case codes.NotFound: // NOT_FOUND: the secret id does not exist in that namespace
case codes.FailedPrecondition: // FAILED_PRECONDITION: the daemon is locked, unlock it first
}
```
