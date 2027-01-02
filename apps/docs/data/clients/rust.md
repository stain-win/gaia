The Rust client, the crate `gaia-client`, reads secrets from the Gaia daemon over mTLS. It is asynchronous and runs on Tokio.

## Install

```sh
cargo add gaia-client
```

While the crate's versions are 0.0.x, Cargo treats each release as incompatible with the one before. `cargo update` does not move you to a newer one, and running `cargo add gaia-client` again keeps the requirement you have. To upgrade, name the version: `cargo add gaia-client@<version>`.

Your service also needs Tokio: `cargo add tokio --features rt-multi-thread,macros`. The protobuf code ships with the crate, so a build does not need `protoc`.

`cargo add` installs 0.0.2, the newest version on crates.io. This page is generated from `libs/rust` in the Gaia repository, which is ahead of it. The public types and methods have the same names in both. 0.0.2 is built on tonic 0.11. `libs/rust` is built on tonic 0.14 and needs Rust 1.88, so the signatures below that name tonic types are those of tonic 0.14.

## Connect

The [Rust and Actix integration guide](/integrations/rust-actix) registers a client, mounts its certificates and runs a service that reads one secret. `GaiaClientConfig::new` takes the daemon's address as `host:port`, without a scheme, and three files of a registered client: the CA certificate, the client certificate and the client key. `GaiaClient::connect` takes that configuration.

## `GaiaClient`

It has no `close` method: the connection ends when the client is dropped. Its methods take `&mut self`.

## `GaiaClientClient`

This is the generated gRPC client that `GaiaClient` wraps. Use it when you build the channel yourself, for example to set a connect timeout on it. Your channel then carries all of the TLS setup, and the daemon accepts only mutual TLS.

## `GaiaClientConfig`

`domain_name` is the name that the daemon's server certificate must carry. `new` sets it to the part of the address before the first colon.

## `GaiaError`

The client returns five of these variants. `SecretNotFound`, `ConfigError`, `DaemonLocked` and `DaemonOffline` are declared but never returned: a locked daemon and a missing secret arrive as `StatusError`.

## `Secret`

`Secret` implements `Debug`, so printing or logging one prints its value.

## `GaiaClient.connect`

It opens the connection and reads no secret, so a locked daemon does not fail it. A certificate or key file that cannot be read is `GaiaError::IoError`, which does not name the file. A daemon that cannot be reached, or whose certificate does not pass, is `GaiaError::TransportError`.

The client sets no timeout, neither here nor on a call. Bound them with `tokio::time::timeout`, which needs Tokio's `time` feature.

## `GaiaClient.get_secret`

It returns the whole `Secret`, with the value in `value`. The client's policy must grant `read` on the path that the namespace resolves to. See [When a fetch fails](/concepts#when-a-fetch-fails).

## `GaiaClient.list_secrets`

`None`, or an empty name, lists every namespace, and `Some(name)` limits the result to one. The result holds the secrets of the client's own namespaces and of `common` on which the policy grants both `list` and `read`. The others are left out without an error. A namespace of another client is not listed, even when `get_secret` can read from it.

## `GaiaClient.load_env`

It sets one environment variable for each secret that `list_secrets` returns, and overwrites a variable of the same name. The name is the secret id in upper case, with hyphens replaced by underscores. `LoadEnvOptions` puts a prefix, the namespace or both in front of it. Without the namespace, two namespaces that hold the same id set the same variable, and which value stays is not defined. Processes that your service starts inherit these variables.

> [!WARNING]
>
> It calls `std::env::set_var`. On Linux and macOS that is not safe while another thread may read the environment, and a multi-threaded Tokio runtime has other threads. Prefer `get_secret`, and keep the value in your own state.

## `GaiaClientClient.connect`

This is not `GaiaClient::connect`. It takes an endpoint, and it exists only on `GaiaClientClient<tonic::transport::Channel>`. Give it an endpoint whose TLS configuration holds the CA certificate and your client certificate.

## `GaiaClientClient.get_secret`

`super::GetSecretRequest` and `super::Secret` in the signature are the crate's `GetSecretRequest` and `Secret`.

## `GaiaClientClient.list_secrets`

`super::ClientListSecretsRequest` and `super::ListSecretsResponse` in the signature are `gaia_client::proto::ClientListSecretsRequest` and `gaia_client::proto::ListSecretsResponse`.

## `GaiaClientClient.new`

It wraps a channel, or another transport, that you built.

## `GaiaClientClient.with_interceptor`

Like `new`, and it runs `interceptor` on each request before the request is sent.

## `GaiaClientClient.with_origin`

Like `new`, and it sends requests with the scheme and authority of `origin`.

## `GaiaClientConfig.from_env`

It reads these variables and takes the default for one that is not set.

| Variable | Default |
| --- | --- |
| `GAIA_SERVER_ADDRESS` | `localhost:50051` |
| `GAIA_CA_CERT` | `/etc/gaia/certs/ca.crt` |
| `GAIA_CLIENT_CERT` | `/etc/gaia/certs/client.crt` |
| `GAIA_CLIENT_KEY` | `/etc/gaia/certs/client.key` |

`gaia clients register` names the client certificate and key after the client, so set the last two. It does not read `GAIA_ADDRESS`, which the example of the integration guide uses.

## `GaiaClientConfig.new`

The three paths must have the same type.

## `GaiaClientConfig.with_domain_name`

Use it when the name in the address is not one that the daemon's server certificate carries.

## `LoadEnvOptions.with_prefix`

An empty prefix adds nothing.

## `GaiaTestServer`

It starts a throwaway daemon in a test. It is in the module `gaia_client::gaiatest`, which needs the feature `gaiatest`. Version 0.0.2 does not have it. While 0.0.2 is the newest version, start a daemon with [`gaia dev`](/reference/cli/dev) and register a client for your tests yourself. With a later version, turn the feature on for tests only:

```sh
cargo add gaia-client --dev --features gaiatest
```

The `gaia` binary must be on `PATH` or named by `GAIA_BIN`. It runs in unsafe mode, which is for tests only, on a loopback port:

```rust
use gaia_client::gaiatest::{GaiaTestServer, GaiaTestServerOptions};

let server = GaiaTestServer::start(
    GaiaTestServerOptions::default().with_secret("app", "db-password", "test"),
)
.await
.unwrap();
let mut client = GaiaClient::connect(server.client_config()).await.unwrap();
```

The certificate in `cert_dir` belongs to a registered client named `gaiatest` with the default policy, so a test reads secrets as your service does.

## `GaiaTestServer.stop`

Dropping the server does the same, also when a test fails. If the test process is killed, the daemon is ended and its files are removed too. Windows is the exception: there the daemon keeps running, and its files with the private keys stay in the temporary folder.

## Errors

`get_secret`, `list_secrets` and `load_env` report a refusal of the daemon as `GaiaError::StatusError`, which carries the `tonic::Status`. Its `code()` tells the refusals apart. To name `tonic::Code`, add `tonic` to your own `Cargo.toml` in the version that the client is built on, which is `0.11` with 0.0.2.

| `tonic::Code` | Meaning |
| --- | --- |
| `PermissionDenied` | the policy does not grant `read` on the resolved path |
| `NotFound` | the policy permits the read but the secret does not exist |
| `FailedPrecondition` | the daemon is locked |
