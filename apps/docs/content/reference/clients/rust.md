---
title: "Rust client"
description: "Install the Gaia client library for Rust and look up its types, functions and methods."
---

# Rust client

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

## Types and methods

| Symbol | Summary |
| --- | --- |
| `GaiaClient` | A client for interacting with the Gaia secret management daemon. |
| `GaiaClientClient` | GaiaClient is the read-only API that application clients use to fetch their secrets. |
| `GaiaClientConfig` | Configuration for the Gaia client. |
| `GaiaError` | Errors that can occur when using the Gaia client. |
| `GaiaTestServer` | A temporary Gaia daemon process for use in tests. |
| `GaiaTestServerError` | Why the test server did not start, with the output of the daemon. |
| `GaiaTestServerOptions` | Options for configuring the test server. |
| `GetSecretRequest` | GetSecretRequest selects one secret to read. |
| `LoadEnvOptions` | Options for loading secrets into the environment. |
| `Namespace` | A Namespace contains a collection of secrets. |
| `Result` | Result type alias for Gaia client operations. |
| `Secret` | Secret is one secret: its id (the key name) and its plaintext value. |
| `GaiaClient.connect` | Connects to the Gaia daemon using the provided configuration. |
| `GaiaClient.get_secret` | Retrieves a secret from the specified namespace. |
| `GaiaClient.list_secrets` | Lists all secrets for the authenticated client. |
| `GaiaClient.load_env` | Fetches all accessible secrets and loads them into the current process's environment. |
| `GaiaClientClient.accept_compressed` | Enable decompressing responses. |
| `GaiaClientClient.connect` | Attempt to create a new client by connecting to a given endpoint. |
| `GaiaClientClient.get_secret` | GetSecret returns the plaintext value of one secret. |
| `GaiaClientClient.list_secrets` | ListSecrets returns the secrets the caller's policy lets it list and read, grouped by namespace, with plaintext values. |
| `GaiaClientClient.max_decoding_message_size` | Limits the maximum size of a decoded message. |
| `GaiaClientClient.max_encoding_message_size` | Limits the maximum size of an encoded message. |
| `GaiaClientClient.new` |  |
| `GaiaClientClient.send_compressed` | Compress requests with the given encoding. |
| `GaiaClientClient.with_interceptor` |  |
| `GaiaClientClient.with_origin` |  |
| `GaiaClientConfig.from_env` | Creates a configuration from environment variables. |
| `GaiaClientConfig.new` | Creates a new Gaia client configuration. |
| `GaiaClientConfig.with_domain_name` | Sets a custom domain name for TLS verification. |
| `GaiaTestServer.client_config` | Returns what \[\`GaiaClient::connect\`\](crate::GaiaClient::connect) needs to connect to the daemon. |
| `GaiaTestServer.start` | Starts a temporary Gaia daemon. |
| `GaiaTestServer.stop` | Stops the daemon and removes its files, private keys included. |
| `GaiaTestServerOptions.with_secret` | Adds one secret to store before \`start\` returns. |
| `LoadEnvOptions.new` | Create new options with default values (key only). |
| `LoadEnvOptions.with_namespace` | Set whether to use the namespace. |
| `LoadEnvOptions.with_prefix` | Set the prefix. |

### GaiaClient

```rust
pub struct GaiaClient
```

A client for interacting with the Gaia secret management daemon.

It has no `close` method: the connection ends when the client is dropped. Its methods take `&mut self`.

### GaiaClientClient

```rust
pub struct GaiaClientClient<T>
```

GaiaClient is the read-only API that application clients use to fetch their secrets.

This is the generated gRPC client that `GaiaClient` wraps. Use it when you build the channel yourself, for example to set a connect timeout on it. Your channel then carries all of the TLS setup, and the daemon accepts only mutual TLS.

### GaiaClientConfig

```rust
pub struct GaiaClientConfig { pub server_address: String, pub ca_cert_path: PathBuf, pub client_cert_path: PathBuf, pub client_key_path: PathBuf, pub domain_name: String }
```

Configuration for the Gaia client.

`domain_name` is the name that the daemon's server certificate must carry. `new` sets it to the part of the address before the first colon.

### GaiaError

```rust
pub enum GaiaError { ConnectionError(String), TlsError(String), IoError(std::io::Error), TransportError(tonic::transport::Error), StatusError(Box<tonic::Status>), SecretNotFound(String, String), ConfigError(String), DaemonLocked, DaemonOffline }
```

Errors that can occur when using the Gaia client.

The client returns five of these variants. `SecretNotFound`, `ConfigError`, `DaemonLocked` and `DaemonOffline` are declared but never returned: a locked daemon and a missing secret arrive as `StatusError`.

### GaiaTestServer

```rust
pub struct GaiaTestServer { pub addr: String, pub cert_dir: PathBuf, .. }
```

A temporary Gaia daemon process for use in tests.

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

### GaiaTestServerError

```rust
pub struct GaiaTestServerError(_)
```

Why the test server did not start, with the output of the daemon.

### GaiaTestServerOptions

```rust
pub struct GaiaTestServerOptions { pub bin: Option<String>, pub passphrase: Option<String>, pub secrets: HashMap<String, HashMap<String, String>> }
```

Options for configuring the test server.

### GetSecretRequest

```rust
pub struct GetSecretRequest { pub namespace: ::prost::alloc::string::String, pub id: ::prost::alloc::string::String }
```

GetSecretRequest selects one secret to read.

### LoadEnvOptions

```rust
pub struct LoadEnvOptions { pub prefix: Option<String>, pub use_namespace: bool }
```

Options for loading secrets into the environment.

### Namespace

```rust
pub struct Namespace { pub name: ::prost::alloc::string::String, pub secrets: ::prost::alloc::vec::Vec<Secret> }
```

A Namespace contains a collection of secrets.

### Result

```rust
pub type Result<T> = std::result::Result<T, GaiaError>
```

Result type alias for Gaia client operations.

### Secret

```rust
pub struct Secret { pub id: ::prost::alloc::string::String, pub value: ::prost::alloc::string::String }
```

Secret is one secret: its id (the key name) and its plaintext value.

`Secret` implements `Debug`, so printing or logging one prints its value.

### GaiaClient.connect

```rust
pub async fn connect(config: GaiaClientConfig) -> Result<Self>
```

Connects to the Gaia daemon using the provided configuration.

It opens the connection and reads no secret, so a locked daemon does not fail it. A certificate or key file that cannot be read is `GaiaError::IoError`, which does not name the file. A daemon that cannot be reached, or whose certificate does not pass, is `GaiaError::TransportError`.

The client sets no timeout, neither here nor on a call. Bound them with `tokio::time::timeout`, which needs Tokio's `time` feature.

### GaiaClient.get\_secret

```rust
pub async fn get_secret(&mut self, namespace: &str, id: &str) -> Result<Secret>
```

Retrieves a secret from the specified namespace.

It returns the whole `Secret`, with the value in `value`. The client's policy must grant `read` on the path that the namespace resolves to. See [When a fetch fails](/concepts#when-a-fetch-fails).

### GaiaClient.list\_secrets

```rust
pub async fn list_secrets(&mut self, namespace: Option<String>) -> Result<Vec<Namespace>>
```

Lists all secrets for the authenticated client.

`None`, or an empty name, lists every namespace, and `Some(name)` limits the result to one. The result holds the secrets of the client's own namespaces and of `common` on which the policy grants both `list` and `read`. The others are left out without an error. A namespace of another client is not listed, even when `get_secret` can read from it.

### GaiaClient.load\_env

```rust
pub async fn load_env(&mut self, options: Option<LoadEnvOptions>) -> Result<()>
```

Fetches all accessible secrets and loads them into the current process's environment.

It sets one environment variable for each secret that `list_secrets` returns, and overwrites a variable of the same name. The name is the secret id in upper case, with hyphens replaced by underscores. `LoadEnvOptions` puts a prefix, the namespace or both in front of it. Without the namespace, two namespaces that hold the same id set the same variable, and which value stays is not defined. Processes that your service starts inherit these variables.

> [!WARNING]
>
> It calls `std::env::set_var`. On Linux and macOS that is not safe while another thread may read the environment, and a multi-threaded Tokio runtime has other threads. Prefer `get_secret`, and keep the value in your own state.

### GaiaClientClient.accept\_compressed

```rust
pub fn accept_compressed(self, encoding: CompressionEncoding) -> Self
```

Enable decompressing responses.

### GaiaClientClient.connect

```rust
pub async fn connect<D>(dst: D) -> Result<Self, tonic::transport::Error> where D: TryInto<tonic::transport::Endpoint>, D::Error: Into<StdError>
```

Attempt to create a new client by connecting to a given endpoint.

This is not `GaiaClient::connect`. It takes an endpoint, and it exists only on `GaiaClientClient<tonic::transport::Channel>`. Give it an endpoint whose TLS configuration holds the CA certificate and your client certificate.

### GaiaClientClient.get\_secret

```rust
pub async fn get_secret(&mut self, request: impl tonic::IntoRequest<super::GetSecretRequest>) -> std::result::Result<tonic::Response<super::Secret>, tonic::Status>
```

GetSecret returns the plaintext value of one secret.

`super::GetSecretRequest` and `super::Secret` in the signature are the crate's `GetSecretRequest` and `Secret`.

### GaiaClientClient.list\_secrets

```rust
pub async fn list_secrets(&mut self, request: impl tonic::IntoRequest<super::ClientListSecretsRequest>) -> std::result::Result<tonic::Response<super::ListSecretsResponse>, tonic::Status>
```

ListSecrets returns the secrets the caller's policy lets it list and read, grouped by namespace, with plaintext values.

`super::ClientListSecretsRequest` and `super::ListSecretsResponse` in the signature are `gaia_client::proto::ClientListSecretsRequest` and `gaia_client::proto::ListSecretsResponse`.

### GaiaClientClient.max\_decoding\_message\_size

```rust
pub fn max_decoding_message_size(self, limit: usize) -> Self
```

Limits the maximum size of a decoded message.

### GaiaClientClient.max\_encoding\_message\_size

```rust
pub fn max_encoding_message_size(self, limit: usize) -> Self
```

Limits the maximum size of an encoded message.

### GaiaClientClient.new

```rust
pub fn new(inner: T) -> Self
```

It wraps a channel, or another transport, that you built.

### GaiaClientClient.send\_compressed

```rust
pub fn send_compressed(self, encoding: CompressionEncoding) -> Self
```

Compress requests with the given encoding.

### GaiaClientClient.with\_interceptor

```rust
pub fn with_interceptor<F>(inner: T, interceptor: F) -> GaiaClientClient<InterceptedService<T, F>> where F: tonic::service::Interceptor, T::ResponseBody: Default, T: tonic::codegen::Service<http::Request<tonic::body::Body>, Response = http::Response<<T as tonic::client::GrpcService<tonic::body::Body>>::ResponseBody>>, <T as tonic::codegen::Service<http::Request<tonic::body::Body>>>::Error: Into<StdError> + std::marker::Send + std::marker::Sync
```

Like `new`, and it runs `interceptor` on each request before the request is sent.

### GaiaClientClient.with\_origin

```rust
pub fn with_origin(inner: T, origin: Uri) -> Self
```

Like `new`, and it sends requests with the scheme and authority of `origin`.

### GaiaClientConfig.from\_env

```rust
pub fn from_env() -> Self
```

Creates a configuration from environment variables.

It reads these variables and takes the default for one that is not set.

| Variable | Default |
| --- | --- |
| `GAIA_SERVER_ADDRESS` | `localhost:50051` |
| `GAIA_CA_CERT` | `/etc/gaia/certs/ca.crt` |
| `GAIA_CLIENT_CERT` | `/etc/gaia/certs/client.crt` |
| `GAIA_CLIENT_KEY` | `/etc/gaia/certs/client.key` |

`gaia clients register` names the client certificate and key after the client, so set the last two. It does not read `GAIA_ADDRESS`, which the example of the integration guide uses.

### GaiaClientConfig.new

```rust
pub fn new<S, P>(server_address: S, ca_cert_path: P, client_cert_path: P, client_key_path: P) -> Self where S: Into<String>, P: AsRef<Path>
```

Creates a new Gaia client configuration.

The three paths must have the same type.

### GaiaClientConfig.with\_domain\_name

```rust
pub fn with_domain_name<S: Into<String>>(self, domain_name: S) -> Self
```

Sets a custom domain name for TLS verification.

Use it when the name in the address is not one that the daemon's server certificate carries.

### GaiaTestServer.client\_config

```rust
pub fn client_config(&self) -> GaiaClientConfig
```

Returns what \[\`GaiaClient::connect\`\](crate::GaiaClient::connect) needs to connect to the daemon.

### GaiaTestServer.start

```rust
pub async fn start(opts: GaiaTestServerOptions) -> Result<Self, GaiaTestServerError>
```

Starts a temporary Gaia daemon.

### GaiaTestServer.stop

```rust
pub async fn stop(self)
```

Stops the daemon and removes its files, private keys included.

Dropping the server does the same, also when a test fails. If the test process is killed, the daemon is ended and its files are removed too. Windows is the exception: there the daemon keeps running, and its files with the private keys stay in the temporary folder.

### GaiaTestServerOptions.with\_secret

```rust
pub fn with_secret(self, namespace: impl Into<String>, id: impl Into<String>, value: impl Into<String>) -> Self
```

Adds one secret to store before \`start\` returns.

### LoadEnvOptions.new

```rust
pub fn new() -> Self
```

Create new options with default values (key only).

### LoadEnvOptions.with\_namespace

```rust
pub fn with_namespace(self, use_namespace: bool) -> Self
```

Set whether to use the namespace.

### LoadEnvOptions.with\_prefix

```rust
pub fn with_prefix(self, prefix: impl Into<String>) -> Self
```

Set the prefix.

An empty prefix adds nothing.

## Errors

For the messages and their fixes, see [Error messages](/troubleshooting/errors).

`get_secret`, `list_secrets` and `load_env` report a refusal of the daemon as `GaiaError::StatusError`, which carries the `tonic::Status`. Its `code()` tells the refusals apart. To name `tonic::Code`, add `tonic` to your own `Cargo.toml` in the version that the client is built on, which is `0.11` with 0.0.2.

| `tonic::Code` | Meaning |
| --- | --- |
| `PermissionDenied` | the policy does not grant `read` on the resolved path |
| `NotFound` | the policy permits the read but the secret does not exist |
| `FailedPrecondition` | the daemon is locked |
