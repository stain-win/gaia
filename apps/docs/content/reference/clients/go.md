---
title: "Go client"
description: "Install the Gaia client library for Go and look up its types, functions and methods."
---

# Go client

The Go client reads secrets from the Gaia daemon over mTLS. In its module, `github.com/stain-win/gaia/libs/go`, the package `client` reads secrets and the package `gaiatest` starts a throwaway daemon in a Go test.

## Install

```sh
go get github.com/stain-win/gaia/libs/go
```

After you import `github.com/stain-win/gaia/libs/go/client` in your code, run `go mod tidy`. Until then `go build` stops with `missing go.sum entry`.

## Connect

The [Go integration guide](/integrations/go) registers a client, mounts its certificates and runs a service that reads one secret. `client.NewClient` takes the daemon's address and three files of a registered client: the CA certificate, the client certificate and the client key.

## Types and methods

| Symbol | Summary |
| --- | --- |
| `client.Client` | Client is a high-level Gaia client for interacting with the Gaia daemon. |
| `client.Config` | Config holds the configuration required to connect to the Gaia daemon. |
| `client.LoadEnvOptions` | LoadEnvOptions allows to configure how secrets are loaded into the environment. |
| `client.NewClient` | NewClient creates a new Gaia client with the provided configuration. |
| `client.Client.Close` | Close closes the client's connection to the Gaia daemon. |
| `client.Client.GetSecret` | GetSecret fetches a single secret for the authenticated client from a specific namespace. |
| `client.Client.ListSecrets` | ListSecrets fetches all secrets for the authenticated client. |
| `client.Client.LoadEnv` | LoadEnv fetches all secrets available to the client and loads them into the current process's environment. |
| `gaiatest.NewServer` | NewServer starts a temporary Gaia daemon and registers t.Cleanup to stop it. |
| `gaiatest.Option` | Option configures a Server before startup. |
| `gaiatest.Server` | Server is a temporary Gaia daemon started for testing. |
| `gaiatest.WithBin` | WithBin sets the path to the gaia binary explicitly. |
| `gaiatest.WithPassphrase` | WithPassphrase sets the master passphrase for the temporary daemon. |
| `gaiatest.WithSecrets` | WithSecrets stores secrets, as namespace, name and value, before NewServer returns. |
| `gaiatest.Server.Cleanup` | Cleanup stops the daemon process and removes its files, private keys included. |
| `gaiatest.Server.ClientConfig` | ClientConfig returns what client.NewClient needs to connect to the daemon. |

### client.Client

```go
type Client struct {
	// contains filtered or unexported fields
}
```

Client is a high-level Gaia client for interacting with the Gaia daemon.

### client.Config

```go
type Config struct {
	// Address of the Gaia gRPC server (e.g., "localhost:50051").
	Address string
	// CACertFile is the path to the CA certificate file.
	CACertFile string
	// ClientCertFile is the path to the client's certificate file.
	ClientCertFile string
	// ClientKeyFile is the path to the client's private key file.
	ClientKeyFile string
	// Timeout is the timeout for the initial connection.
	Timeout time.Duration
	// Insecure allows connecting without TLS. For development only.
	Insecure bool
}
```

Config holds the configuration required to connect to the Gaia daemon.

`Address` must use a name that the daemon's server certificate carries. `Timeout` is 5 seconds when it is zero.

Leave `Insecure` unset. It turns TLS off, and the daemon accepts only mutual TLS, so a connection with it fails.

### client.LoadEnvOptions

```go
type LoadEnvOptions struct {
	// Prefix is a string to prepend to the environment variable name.
	// E.g., "GAIA". If empty, no prefix is added.
	Prefix string

	// UseNamespace determines if the namespace should be included in the env var name.
	// If true, it will be included (e.g., PREFIX_NAMESPACE_KEY).
	UseNamespace bool
}
```

LoadEnvOptions allows to configure how secrets are loaded into the environment.

### client.NewClient

```go
func NewClient(cfg Config) (*Client, error)
```

NewClient creates a new Gaia client with the provided configuration.

It lists the client's secrets once to prove that the connection works, so it fails when the daemon is locked, cannot be reached or refuses the client. That call gets 2 seconds, or `Timeout` when it is shorter.

### client.Client.Close

```go
func (c *Client) Close() error
```

Close closes the client's connection to the Gaia daemon.

### client.Client.GetSecret

```go
func (c *Client) GetSecret(ctx context.Context, namespace, id string) (string, error)
```

GetSecret fetches a single secret for the authenticated client from a specific namespace.

The client's policy must grant `read` on the path that the namespace resolves to. See [Namespaces and errors](#namespaces-and-errors).

### client.Client.ListSecrets

```go
func (c *Client) ListSecrets(ctx context.Context, namespace ...string) (map[string]map[string]string, error)
```

ListSecrets fetches all secrets for the authenticated client.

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

### client.Client.LoadEnv

```go
func (c *Client) LoadEnv(ctx context.Context, opts ...LoadEnvOptions) error
```

LoadEnv fetches all secrets available to the client and loads them into the current process's environment.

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

### gaiatest.NewServer

```go
func NewServer(t testing.TB, opts ...Option) *Server
```

NewServer starts a temporary Gaia daemon and registers t.Cleanup to stop it.

It needs a `gaia` binary on `PATH`, or one named by `GAIA_BIN` or `WithBin`. It starts that binary in unsafe mode, which is for tests only, on a loopback port. When the test ends, it stops the daemon and removes its files. The passphrase is `gaiatest-dev` unless `WithPassphrase` sets another.

`WithSecrets` stores the secrets your test reads:

```go
srv := gaiatest.NewServer(t, gaiatest.WithSecrets(map[string]map[string]string{
    "app": {"db-password": "test"},
}))
gaiaClient, err := client.NewClient(srv.ClientConfig())
```

If the daemon does not start, the test fails with the daemon's own output. If the test run times out or is killed, the daemon is ended and its files are removed all the same. Windows is the exception: there the daemon keeps running, and its files with the private keys stay in the temporary folder.

### gaiatest.Option

```go
type Option func(*serverConfig)
```

Option configures a Server before startup.

### gaiatest.Server

```go
type Server struct {
	// Addr is the gRPC listen address, e.g. "127.0.0.1:50123".
	Addr string
	// CertDir is the directory holding ca.crt, gaia_client.crt, gaia_client.key.
	// They belong to a registered client, not to an administrator.
	CertDir string
	// contains filtered or unexported fields
}
```

Server is a temporary Gaia daemon started for testing.

> [!WARNING]
>
> In version 0.0.2 a client cannot connect to this server: `CertDir` stays empty, and `WithSecrets` and `ClientConfig` do not exist. Each run leaves a folder `gaia-ephemeral-*` with private keys in the system's temporary folder. While 0.0.2 is the newest version, start a daemon with [`gaia dev`](/reference/cli/dev) and register a client for your tests yourself.

The certificate in `CertDir` belongs to a registered client named `gaiatest` with the default policy, so a test reads secrets as your service does.

### gaiatest.WithBin

```go
func WithBin(path string) Option
```

WithBin sets the path to the gaia binary explicitly.

### gaiatest.WithPassphrase

```go
func WithPassphrase(p string) Option
```

WithPassphrase sets the master passphrase for the temporary daemon.

### gaiatest.WithSecrets

```go
func WithSecrets(secrets map[string]map[string]string) Option
```

WithSecrets stores secrets, as namespace, name and value, before NewServer returns.

### gaiatest.Server.Cleanup

```go
func (s *Server) Cleanup()
```

Cleanup stops the daemon process and removes its files, private keys included.

### gaiatest.Server.ClientConfig

```go
func (s *Server) ClientConfig() client.Config
```

ClientConfig returns what client.NewClient needs to connect to the daemon.

## Errors

For the messages and their fixes, see [Error messages](/troubleshooting/errors).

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
