---
title: "JavaScript client"
description: "Install the Gaia client library for JavaScript and look up its types, functions and methods."
---

# JavaScript client

The JavaScript client, the npm package `@stain-win/gaia-client`, reads secrets from the Gaia daemon over mTLS and ships TypeScript types. It runs in Node.js on a server, not in a browser: it reads certificate files and opens a gRPC connection. `GaiaTestServer` starts a throwaway daemon in a test.

## Install

```sh
npm install @stain-win/gaia-client
```

This installs 0.0.2, the version that npm tags as latest. This page is generated from `libs/js` in the Gaia repository, which differs from 0.0.2 in one export: its entry point also exports the type `LoadEnvOptions`. With 0.0.2, pass the options of `loadEnv` as an object literal.

It needs Node.js 16 or later.

The package is built as CommonJS, so `require('@stain-win/gaia-client')` works as well as `import`.

npm also lists a version 0.1.0. It is older than 0.0.2 and has no `listSecrets`, so do not ask for it.

## Connect

The [Next.js integration guide](/integrations/nextjs) registers a client, mounts its certificates and runs an app that reads one secret. `createClient` makes a `GaiaClient` and connects it. Give it the daemon's address as `host:port` and three files of a registered client: the CA certificate, the client certificate and the client key. The client reads no environment variable for its configuration.

### Read a secret in an Express app

Read the secret once, before the app listens, and keep it in memory. The paths and the address come from the environment variables that the [Next.js integration guide](/integrations/nextjs) sets. Change `production` and `database_url` to your namespace and secret.

```ts
import { createClient } from '@stain-win/gaia-client'
import express from 'express'

function variable(name: string): string {
  const value = process.env[name]
  if (!value) throw new Error(`${name} is not set`)
  return value
}

async function readSecret(): Promise<string> {
  const client = await createClient({
    address: variable('GAIA_ADDRESS'),
    caCertFile: variable('GAIA_CA_CERT'),
    clientCertFile: variable('GAIA_CLIENT_CERT'),
    clientKeyFile: variable('GAIA_CLIENT_KEY'),
  })
  try {
    return await client.getSecret('production', 'database_url')
  } finally {
    await client.close()
  }
}

async function main(): Promise<void> {
  const databaseUrl = await readSecret()
  const app = express()

  app.get('/health', (_request, response) => {
    // Use databaseUrl here, for example to open a connection. Never send it in a response or log it.
    response.json({ ready: databaseUrl !== '' })
  })
  app.listen(3000)
}

main().catch((error: unknown) => {
  console.error('the server did not start:', error)
  process.exit(1)
})
```

Install `express` and, for TypeScript, `@types/express` and `@types/node` beside the client. When a variable is missing, the daemon cannot be reached or the daemon is locked, the app prints the error and exits with status 1, so a container with a restart policy tries again.

## Types and methods

| Symbol | Summary |
| --- | --- |
| `GaiaClient` | High-level Gaia client for interacting with the Gaia daemon. |
| `GaiaClientConfig` | Configuration for connecting to the Gaia daemon. |
| `LoadEnvOptions` | Options for loading secrets into the environment. |
| `Namespace` | Represents a namespace containing secrets. |
| `Secret` | Represents a secret with an ID and value. |
| `SecretsMap` | Map of namespace names to their secrets (key-value pairs). |
| `createClient` | Creates and connects a Gaia client in one step. |
| `GaiaClient.close` | Closes the client's connection to the Gaia daemon. |
| `GaiaClient.connect` | Initializes the gRPC connection to the Gaia daemon. |
| `GaiaClient.constructor` | Creates a new Gaia client. |
| `GaiaClient.getSecret` | Fetches a single secret for the authenticated client from a specific namespace. |
| `GaiaClient.listSecrets` | Lists all secrets for the authenticated client. |
| `GaiaClient.loadEnv` | Fetches all accessible secrets and loads them into process.env. |
| `@stain-win/gaia-client/gaiatest.GaiaTestServer` | A temporary Gaia daemon process for use in tests. |
| `@stain-win/gaia-client/gaiatest.GaiaTestServerOptions` | Options of GaiaTestServer.start. |
| `@stain-win/gaia-client/gaiatest.GaiaTestServer.addr` | gRPC address of the running daemon, e.g. "127.0.0.1:50123". |
| `@stain-win/gaia-client/gaiatest.GaiaTestServer.certDir` | Directory containing ca.crt, gaia\_client.crt, gaia\_client.key. |
| `@stain-win/gaia-client/gaiatest.GaiaTestServer.clientConfig` | Returns what createClient needs to connect to the daemon. |
| `@stain-win/gaia-client/gaiatest.GaiaTestServer.start` | Start a temporary Gaia daemon. |
| `@stain-win/gaia-client/gaiatest.GaiaTestServer.stop` | Stop the daemon and remove its files, private keys included. |

### GaiaClient

```ts
class GaiaClient
```

High-level Gaia client for interacting with the Gaia daemon.

### GaiaClientConfig

```ts
interface GaiaClientConfig {
    /**
     * Address of the Gaia gRPC server (e.g., "localhost:50051").
     */
    address: string;
    /**
     * Path to the CA certificate file.
     */
    caCertFile?: string;
    /**
     * Path to the client's certificate file.
     */
    clientCertFile?: string;
    /**
     * Path to the client's private key file.
     */
    clientKeyFile?: string;
    /**
     * Timeout in milliseconds for the initial connection.
     * Default: 5000ms
     */
    timeout?: number;
    /**
     * Allow connecting without TLS. For development only.
     * Default: false
     */
    insecure?: boolean;
    /**
     * Override the path to the gaia-client.proto file.
     * Useful in environments like Next.js standalone where __dirname resolution fails.
     */
    protoPath?: string;
    /**
     * Override the expected server hostname for TLS certificate validation.
     * Useful in Docker Compose where the hostname is 'gaia' but the cert is for 'localhost'.
     */
    hostOverride?: string;
}
```

Configuration for connecting to the Gaia daemon.

`timeout` bounds only the wait for the connection in `connect`, and 0 means the default. `getSecret` and `listSecrets` have no deadline.

Leave `insecure` unset. It turns TLS off, and the daemon accepts only mutual TLS, so a connection with it fails.

Set `hostOverride` when `address` uses a name that the daemon's server certificate does not carry. The certificate is then checked against `hostOverride`.

On Node.js 26, set it also when `address` is an IP address, for example to `localhost` for a daemon on the same computer. Without it, `connect` fails with `Failed to connect before the deadline`, because that version of Node.js refuses an IP address as the name to check.

`protoPath` replaces the path of `gaia-client.proto`, which is otherwise read from the package's `proto` folder. The [Next.js integration guide](/integrations/nextjs) configures the build so that the default works there.

### LoadEnvOptions

```ts
interface LoadEnvOptions {
    /**
     * Prefix to prepend to environment variable names.
     * If undefined or empty, no prefix is added.
     */
    prefix?: string;
    /**
     * Whether to include the namespace in the environment variable name.
     * Default: false
     */
    useNamespace?: boolean;
}
```

Options for loading secrets into the environment.

### Namespace

```ts
interface Namespace {
    name: string;
    secrets: Secret[];
}
```

Represents a namespace containing secrets.

### Secret

```ts
interface Secret {
    id: string;
    value: string;
}
```

Represents a secret with an ID and value.

### SecretsMap

```ts
type SecretsMap = Record<string, Record<string, string>>
```

Map of namespace names to their secrets (key-value pairs).

### createClient

```ts
function createClient(config: GaiaClientConfig): Promise<GaiaClient>
```

Creates and connects a Gaia client in one step.

### GaiaClient.close

```ts
close(): Promise<void>
```

Closes the client's connection to the Gaia daemon.

Call it when you are done, for example in a `finally` block. It does nothing on a client that never called `connect`.

### GaiaClient.connect

```ts
connect(): Promise<void>
```

Initializes the gRPC connection to the Gaia daemon.

Call it before any other method, or `getSecret` and `listSecrets` reject with a `TypeError`. It reads the certificate files and the protocol file, then waits up to `timeout` for the connection, and rejects with `Failed to connect to Gaia daemon: ...` when there is none. It reads no secret, so a locked daemon does not fail it.

### GaiaClient.constructor

```ts
constructor(config: GaiaClientConfig)
```

Creates a new Gaia client.

It throws when a certificate or key path is missing and `insecure` is not set. It reads no file yet.

### GaiaClient.getSecret

```ts
getSecret(namespace: string, id: string): Promise<string>
```

Fetches a single secret for the authenticated client from a specific namespace.

It resolves to the value alone. The client's policy must grant `read` on the path that the namespace resolves to. See [When a fetch fails](/concepts#when-a-fetch-fails).

### GaiaClient.listSecrets

```ts
listSecrets(namespace?: string): Promise<SecretsMap>
```

Lists all secrets for the authenticated client.

Without a namespace, or with an empty one, it lists every namespace. The result holds the secrets of the client's own namespaces and of `common` on which the policy grants both `list` and `read`. The others are left out without an error. A namespace of another client is not listed, even when `getSecret` can read from it.

### GaiaClient.loadEnv

```ts
loadEnv(options?: LoadEnvOptions): Promise<void>
```

Fetches all accessible secrets and loads them into process.env.

It sets one variable in `process.env` for each secret that `listSecrets` returns, and overwrites a variable of the same name. The name is the secret id in upper case, with hyphens replaced by underscores. `prefix` and `useNamespace` put parts in front of it. Without `useNamespace`, two namespaces that hold the same id set the same variable, and which value stays is not defined. Processes that your service starts inherit these variables.

### @stain-win/gaia-client/gaiatest.GaiaTestServer

```ts
class GaiaTestServer
```

A temporary Gaia daemon process for use in tests.

> [!WARNING]
>
> In version 0.0.2 it is a placeholder: `start` rejects with an error that says so, and the import path `@stain-win/gaia-client/gaiatest` does not resolve. While 0.0.2 is the newest version, start a daemon with [`gaia dev`](/reference/cli/dev) and register a client for your tests yourself.

It runs a real daemon in unsafe mode, which is for tests only, on a loopback port:

```ts
import { createClient } from '@stain-win/gaia-client'
import { GaiaTestServer } from '@stain-win/gaia-client/gaiatest'

const server = await GaiaTestServer.start({ secrets: { app: { 'db-password': 'test' } } })
const client = await createClient(server.clientConfig())
await client.getSecret('app', 'db-password') // 'test'
await client.close()
await server.stop()
```

The certificate in `certDir` belongs to a registered client named `gaiatest` with the default policy, so a test reads secrets as your service does.

### @stain-win/gaia-client/gaiatest.GaiaTestServerOptions

```ts
interface GaiaTestServerOptions {
    /** Path of the Gaia executable. Defaults to GAIA_BIN env var or PATH lookup. */
    bin?: string;
    /** Master passphrase for the temporary daemon. Defaults to 'gaiatest-dev'. */
    passphrase?: string;
    /**
     * Secrets to store before start returns, as namespace, name and value.
     * The namespace 'common' holds the secrets shared by all clients.
     */
    secrets?: SecretsMap;
}
```

Options of GaiaTestServer.start.

Without `bin`, the `gaia` binary is the one named by `GAIA_BIN`, or else the one on `PATH`.

### @stain-win/gaia-client/gaiatest.GaiaTestServer.addr

```ts
readonly addr: string
```

gRPC address of the running daemon, e.g. "127.0.0.1:50123".

### @stain-win/gaia-client/gaiatest.GaiaTestServer.certDir

```ts
readonly certDir: string
```

Directory containing ca.crt, gaia\_client.crt, gaia\_client.key.

### @stain-win/gaia-client/gaiatest.GaiaTestServer.clientConfig

```ts
clientConfig(): GaiaClientConfig
```

Returns what createClient needs to connect to the daemon.

### @stain-win/gaia-client/gaiatest.GaiaTestServer.start

```ts
static start(options?: GaiaTestServerOptions): Promise<GaiaTestServer>
```

Start a temporary Gaia daemon.

If the daemon does not start, or a secret cannot be stored, the promise rejects with an `Error` that holds the output of `gaia`.

### @stain-win/gaia-client/gaiatest.GaiaTestServer.stop

```ts
stop(): Promise<void>
```

Stop the daemon and remove its files, private keys included.

If a test run ends or is killed without calling it, the daemon is ended and its files are removed all the same.

## Errors

For the messages and their fixes, see [Error messages](/troubleshooting/errors).

`getSecret`, `listSecrets` and `loadEnv` reject with the gRPC error of `@grpc/grpc-js`, whose numeric `code` you compare with `grpc.status`. To import `grpc`, add `@grpc/grpc-js` to your own `package.json`. The errors of the constructor and of `connect` carry no gRPC code. When the daemon can no longer be reached after `connect`, a call rejects with `UNAVAILABLE`.

| `grpc.status` | Meaning |
| --- | --- |
| `PERMISSION_DENIED` | the policy does not grant `read` on the resolved path |
| `NOT_FOUND` | the policy permits the read but the secret does not exist |
| `FAILED_PRECONDITION` | the daemon is locked |
