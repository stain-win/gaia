---
title: "GaiaClient"
description: "GaiaClient is the read-only API that application clients use to fetch their secrets."
---

# GaiaClient

GaiaClient is the read-only API that application clients use to fetch their secrets.

A caller authenticates with the mTLS client certificate issued by the daemon when the client was registered. The daemon identifies the client by the certificate's Common Name, which is the registered client name. A connection without a client certificate is rejected with UNAUTHENTICATED. A client that is not registered or that was revoked is rejected before the handler runs with PERMISSION\_DENIED ("client is not registered", "client has been revoked"). While the daemon is locked, every method returns FAILED\_PRECONDITION. This service cannot create, change or delete secrets, clients or policies.

Package: `gaia`

Source: `proto/gaia-client.proto`

## RPCs

| RPC | Request | Response | Description |
| --- | --- | --- | --- |
| `GetSecret` | `GetSecretRequest` | `Secret` | GetSecret returns the plaintext value of one secret. |
| `ListSecrets` | `ClientListSecretsRequest` | `ListSecretsResponse` | ListSecrets returns the secrets the caller's policy lets it list and read, grouped by namespace, with plaintext values. |

### GetSecret

GetSecret returns the plaintext value of one secret.

Requires the daemon to be unlocked. The request names the secret by namespace and id. The daemon resolves the namespace to its owner in this order: the caller's own namespace of that name, then the reserved "common" namespace, then the legacy rule of a registered client whose name equals the namespace; when none of these matches, the namespace is read as the caller's own path. It then checks the caller's policy for read access on the path "\<owner\>/\<namespace\>/\<id\>". For example, the client "my-app" reading the secret "database\_url" in its namespace "production" is checked as "my-app/production/database\_url". A client created with the default policy can read "common/\*" and "\<client name\>/\*".

Failures: FAILED\_PRECONDITION when the daemon is locked; PERMISSION\_DENIED when the policy does not allow the read, including for a namespace that has no owner; NOT\_FOUND when the caller is permitted to read the path but the secret does not exist; UNAUTHENTICATED when no usable client certificate is presented.

- Request: `GetSecretRequest`
- Response: `Secret`
- Client streaming: no
- Server streaming: no

### ListSecrets

ListSecrets returns the secrets the caller's policy lets it list and read, grouped by namespace, with plaintext values.

Requires the daemon to be unlocked. The caller is identified from its mTLS certificate. When the request namespace is empty, the response holds every namespace of the caller plus the "common" secrets. When it is "common", the response holds just the "common" namespace. When it names any other namespace, only that namespace of the caller is returned. If a namespace exists for both the caller and "common", the caller's version is returned. An unknown namespace yields an empty response, not an error.

Each secret is checked against the caller's policy on the path "\<owner\>/\<namespace\>/\<id\>", which must grant both list and read. A secret the policy does not grant is left out of the response, without an error. An admin certificate that is not a registered client receives the "common" secrets.

Failures: FAILED\_PRECONDITION when the daemon is locked; PERMISSION\_DENIED when the caller has no policy; UNAUTHENTICATED when no usable client certificate is presented.

- Request: `ClientListSecretsRequest`
- Response: `ListSecretsResponse`
- Client streaming: no
- Server streaming: no

## Messages

### ClientListSecretsRequest

ClientListSecretsRequest optionally narrows a client listing to one namespace.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `namespace` | 1 | `string` | Optional namespace filter. Empty returns every namespace of the caller plus "common". A name returns only that namespace. |

### GetSecretRequest

GetSecretRequest selects one secret to read.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `namespace` | 1 | `string` | Namespace that holds the secret, which also identifies the owner of the secret: a registered client name, or "common" for secrets shared with every client. |
| `id` | 2 | `string` | Id of the secret within the namespace. |

### ListSecretsResponse

ListSecretsResponse is a set of secrets grouped by namespace.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `namespaces` | 1 | `repeated Namespace` | Namespaces with their secrets. The order of namespaces is not specified. Empty when nothing matches. |

### Namespace

A Namespace contains a collection of secrets.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `name` | 1 | `string` | Name of the namespace. 1-63 characters: lowercase letters, digits, hyphens and underscores, starting and ending with a letter or digit. |
| `secrets` | 2 | `repeated Secret` | Secrets stored in this namespace. The order is not specified. |

### Secret

Secret is one secret: its id (the key name) and its plaintext value. The value is protected in transit by mTLS and encrypted at rest by the daemon; never log it.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `id` | 1 | `string` | Name of the secret within its namespace. 1-63 characters: lowercase letters, digits, hyphens and underscores, starting and ending with a letter or digit. |
| `value` | 2 | `string` | Plaintext value of the secret, as it was stored. |
