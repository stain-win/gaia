---
title: "GaiaAdmin"
description: "GaiaAdmin is the privileged administration API used by the gaia CLI, the TUI and admin tooling."
---

# GaiaAdmin

GaiaAdmin is the privileged administration API used by the gaia CLI, the TUI and admin tooling.

Every method requires an admin identity: the caller's mTLS certificate must carry the "gaia-admin" Organizational Unit, or its Common Name must be listed in the daemon's tls.admin\_common\_names setting. A connection without a client certificate is rejected with UNAUTHENTICATED; any other certificate is rejected with PERMISSION\_DENIED ("caller is not authorized for admin operations"). Certificates issued by RegisterClient never carry the admin marker.

Unless a method says otherwise it requires the daemon to be unlocked and returns FAILED\_PRECONDITION while the daemon is locked. Names (client, namespace, secret id) are 1-63 characters of lowercase letters, digits, hyphens and underscores, starting and ending with a letter or digit; "common" is reserved. A domain error that a handler returns unmapped reaches the caller as UNKNOWN; one that the daemon maps without a specific code is INTERNAL ("internal server error"). Each method below lists the codes of its main failure cases.

Package: `gaia`

Source: `proto/gaia.proto`

## RPCs

| RPC | Request | Response | Description |
| --- | --- | --- | --- |
| `AddSecret` | `AddSecretRequest` | `AddSecretResponse` | AddSecret stores a secret for a client, encrypted at rest, replacing any existing secret with the same client, namespace and id. |
| `DeletePolicy` | `DeletePolicyRequest` | `DeletePolicyResponse` | DeletePolicy removes the access policy of a client. |
| `DeleteSecret` | `DeleteSecretRequest` | `DeleteSecretResponse` | DeleteSecret removes one secret of a client. |
| `GetPolicy` | `GetPolicyRequest` | `GetPolicyResponse` | GetPolicy returns the access policy of one client. |
| `GetStatus` | `GetStatusRequest` | `GetStatusResponse` | GetStatus reports the daemon's state. |
| `ImportSecrets` | `stream ImportSecretsRequest` | `ImportSecretsResponse` | ImportSecrets bulk-imports secrets in one all-or-nothing transaction. |
| `ListClients` | `ListClientsRequest` | `ListClientsResponse` | ListClients returns the registered clients. |
| `ListNamespaces` | `ListNamespacesRequest` | `ListNamespacesResponse` | ListNamespaces returns the names of the namespaces in which a client has at least one secret. |
| `ListPolicies` | `ListPoliciesRequest` | `ListPoliciesResponse` | ListPolicies returns the access policy of every client that has one. |
| `ListSecrets` | `ListSecretsRequest` | `ListSecretsResponse` | ListSecrets returns every secret of one client, grouped by namespace, with plaintext values. |
| `ListSecretsStream` | `ListSecretsRequest` | `stream ListSecretsStreamResponse` | ListSecretsStream streams every secret of one client, one message per secret. |
| `Lock` | `LockRequest` | `LockResponse` | Lock closes the secrets database and wipes the master key from memory. |
| `RegisterClient` | `RegisterClientRequest` | `RegisterClientResponse` | RegisterClient registers an application client and issues its mTLS credentials. |
| `RevokeClient` | `RevokeClientRequest` | `RevokeClientResponse` | RevokeClient marks a client as revoked. |
| `RotatePassword` | `RotatePasswordRequest` | `RotatePasswordResponse` | RotatePassword re-encrypts all secrets under a key derived from a new passphrase. |
| `SetPolicy` | `SetPolicyRequest` | `SetPolicyResponse` | SetPolicy stores the access policy of a client, replacing any existing policy of that client. |
| `Stop` | `StopRequest` | `StopResponse` | Stop asks the daemon to shut down. |
| `Unlock` | `UnlockRequest` | `UnlockResponse` | Unlock decrypts the master key with the passphrase and opens the secrets database. |

### AddSecret

AddSecret stores a secret for a client, encrypted at rest, replacing any existing secret with the same client, namespace and id.

Requires the daemon to be unlocked. The client must already be registered. The client name, namespace and id are validated against the naming rules. Failures: FAILED\_PRECONDITION when locked; INVALID\_ARGUMENT for an invalid client name, namespace or id. A storage failure or an unregistered client is not a gRPC error: the call succeeds with success=false and the reason in message.

- Request: `AddSecretRequest`
- Response: `AddSecretResponse`
- Client streaming: no
- Server streaming: no

### DeletePolicy

DeletePolicy removes the access policy of a client.

Requires the daemon to be unlocked. Deleting a policy that does not exist succeeds. A client without a policy is denied every GetSecret call. Failures: FAILED\_PRECONDITION when locked; INVALID\_ARGUMENT for an invalid or reserved ("common") client name. A storage failure is not a gRPC error: the call succeeds with success=false and the reason in message.

- Request: `DeletePolicyRequest`
- Response: `DeletePolicyResponse`
- Client streaming: no
- Server streaming: no

### DeleteSecret

DeleteSecret removes one secret of a client.

Requires the daemon to be unlocked. Deleting a secret that does not exist succeeds. Failures: FAILED\_PRECONDITION when locked; INVALID\_ARGUMENT for an invalid client name, namespace or id; UNKNOWN for an unregistered client.

- Request: `DeleteSecretRequest`
- Response: `DeleteSecretResponse`
- Client streaming: no
- Server streaming: no

### GetPolicy

GetPolicy returns the access policy of one client.

Requires the daemon to be unlocked. Failures: FAILED\_PRECONDITION when locked; INVALID\_ARGUMENT for an invalid or reserved ("common") client name; NOT\_FOUND when the client has no policy.

- Request: `GetPolicyRequest`
- Response: `GetPolicyResponse`
- Client streaming: no
- Server streaming: no

### GetStatus

GetStatus reports the daemon's state.

Works whether the daemon is locked or unlocked and never fails for state reasons.

- Request: `GetStatusRequest`
- Response: `GetStatusResponse`
- Client streaming: no
- Server streaming: no

### ImportSecrets

ImportSecrets bulk-imports secrets in one all-or-nothing transaction.

Client-streaming: the first message must carry config and every following message must carry an item. Nothing is written until the stream is closed by the caller. The import fails as a whole, writing nothing, if any item has an invalid client name, namespace or id, if any item names an unregistered client, or if an item already exists and config.overwrite is false. Failures: FAILED\_PRECONDITION when locked; INVALID\_ARGUMENT when the first message is not config, a later message is not an item, or a name breaks the naming rules (the message lists the offending secrets); UNKNOWN when the import itself fails.

- Request: `ImportSecretsRequest`
- Response: `ImportSecretsResponse`
- Client streaming: yes
- Server streaming: no

### ListClients

ListClients returns the registered clients.

Requires the daemon to be unlocked. Only name and time\_created are populated; id and status are currently left empty. Failures: FAILED\_PRECONDITION when locked.

- Request: `ListClientsRequest`
- Response: `ListClientsResponse`
- Client streaming: no
- Server streaming: no

### ListNamespaces

ListNamespaces returns the names of the namespaces in which a client has at least one secret.

Requires the daemon to be unlocked. The order is not specified. Failures: FAILED\_PRECONDITION when locked; NOT\_FOUND for an unregistered client.

- Request: `ListNamespacesRequest`
- Response: `ListNamespacesResponse`
- Client streaming: no
- Server streaming: no

### ListPolicies

ListPolicies returns the access policy of every client that has one.

Requires the daemon to be unlocked. Failures: FAILED\_PRECONDITION when locked; INTERNAL when the policies cannot be read.

- Request: `ListPoliciesRequest`
- Response: `ListPoliciesResponse`
- Client streaming: no
- Server streaming: no

### ListSecrets

ListSecrets returns every secret of one client, grouped by namespace, with plaintext values.

Requires the daemon to be unlocked. The order of namespaces and secrets is not specified. Use ListSecretsStream for large sets. Failures: FAILED\_PRECONDITION when locked; INVALID\_ARGUMENT for an invalid client name; UNKNOWN for an unregistered client.

- Request: `ListSecretsRequest`
- Response: `ListSecretsResponse`
- Client streaming: no
- Server streaming: no

### ListSecretsStream

ListSecretsStream streams every secret of one client, one message per secret.

Requires the daemon to be unlocked. Values are sent exactly as stored. A secret that the daemon cannot decrypt is left out, unless the request sets report\_unreadable. The client name is not validated. Failures end the stream with an error whose code is UNKNOWN, including when the daemon is locked or the client is not registered.

- Request: `ListSecretsRequest`
- Response: `ListSecretsStreamResponse`
- Client streaming: no
- Server streaming: yes

### Lock

Lock closes the secrets database and wipes the master key from memory.

It has no precondition and returns success=true. While locked, secret and client operations return FAILED\_PRECONDITION until Unlock succeeds.

- Request: `LockRequest`
- Response: `LockResponse`
- Client streaming: no
- Server streaming: no

### RegisterClient

RegisterClient registers an application client and issues its mTLS credentials.

Requires the daemon to be unlocked. The daemon signs a new client certificate whose Common Name is the client name, using its built-in CA, and creates a default policy that allows read and list on "common/\*" and on "\<client name\>/\*". The certificate, its private key and the CA certificate are returned once, in this response; the daemon does not store the private key. "common", "gaia", "gaia\_client" and every name in the daemon's tls.admin\_common\_names are reserved. Failures: FAILED\_PRECONDITION when locked; INVALID\_ARGUMENT for an invalid or reserved client name; ALREADY\_EXISTS when the name is registered.

- Request: `RegisterClientRequest`
- Response: `RegisterClientResponse`
- Client streaming: no
- Server streaming: no

### RevokeClient

RevokeClient marks a client as revoked.

Requires the daemon to be unlocked. The client's certificate stays valid at the TLS layer, but every later GaiaClient call with it fails with PERMISSION\_DENIED ("client has been revoked"). Secrets and policy of the client are kept. Failures: FAILED\_PRECONDITION when locked; INVALID\_ARGUMENT for an invalid or reserved ("common") client name; NOT\_FOUND for an unregistered client; INTERNAL when the client is already revoked.

- Request: `RevokeClientRequest`
- Response: `RevokeClientResponse`
- Client streaming: no
- Server streaming: no

### RotatePassword

RotatePassword re-encrypts all secrets under a key derived from a new passphrase.

Requires the daemon to be unlocked. The current passphrase is verified first. A backup of the database is written before any change, and the re-encryption runs in one transaction: if it fails the database is unchanged. The new passphrase must differ from the current one and, unless the daemon runs in unsafe dev mode, must pass the passphrase strength check. On failure the call returns an error status and no response body. Failures: FAILED\_PRECONDITION when locked; UNAUTHENTICATED when the current passphrase is wrong; INVALID\_ARGUMENT when the new passphrase equals the current one; INTERNAL for a too-weak new passphrase or a storage or crypto failure.

- Request: `RotatePasswordRequest`
- Response: `RotatePasswordResponse`
- Client streaming: no
- Server streaming: no

### SetPolicy

SetPolicy stores the access policy of a client, replacing any existing policy of that client.

Requires the daemon to be unlocked. The policy must name a client, hold at least one rule, and every rule must have a path and at least one capability. The client is not checked for registration. A rejected or unstorable policy is not a gRPC error: the call succeeds with success=false and the reason in message. Failures: FAILED\_PRECONDITION when locked.

- Request: `SetPolicyRequest`
- Response: `SetPolicyResponse`
- Client streaming: no
- Server streaming: no

### Stop

Stop asks the daemon to shut down.

Works whether the daemon is locked or unlocked. It only signals the shutdown and returns success=true; calling it again is harmless.

- Request: `StopRequest`
- Response: `StopResponse`
- Client streaming: no
- Server streaming: no

### Unlock

Unlock decrypts the master key with the passphrase and opens the secrets database.

Unlock attempts are rate limited: after 5 failed attempts the daemon refuses further unlock attempts for 5 minutes, and a successful unlock resets the counter. Failures: UNAUTHENTICATED ("invalid passphrase") for a wrong passphrase; RESOURCE\_EXHAUSTED while rate limited. On failure the call returns an error status and no response body.

- Request: `UnlockRequest`
- Response: `UnlockResponse`
- Client streaming: no
- Server streaming: no

## Messages

### AddSecretRequest

AddSecretRequest carries one secret to store with the client and namespace it belongs to.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `namespace` | 1 | `string` | Namespace to store the secret in. Follows the naming rules. |
| `id` | 2 | `string` | Id of the secret within the namespace. Follows the naming rules. An existing secret with the same client, namespace and id is replaced. |
| `value` | 3 | `string` | Plaintext value to encrypt and store. Never logged by the daemon. |
| `client_name` | 4 | `string` | Name of the registered client that owns the secret. Follows the naming rules. |

### AddSecretResponse

AddSecretResponse reports the outcome of AddSecret.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `success` | 1 | `bool` | True when the secret was stored. False when storing failed; see message. |
| `message` | 2 | `string` | "secret added successfully" on success, otherwise the reason storing failed. |

### Client

Client is a registered application client.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `id` | 1 | `string` | Unique id of the client. Currently left empty by ListClients. |
| `name` | 2 | `string` | Name of the client, as given at registration. |
| `status` | 3 | `string` | Registration state: "active" or "revoked". Currently left empty by ListClients. |
| `time_created` | 4 | `string` | Registration time as an RFC 3339 UTC timestamp. |

### DeletePolicyRequest

DeletePolicyRequest names the client whose policy is removed.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `client_name` | 1 | `string` | Name of the client. Follows the naming rules and must not be "common". |

### DeletePolicyResponse

DeletePolicyResponse reports the outcome of DeletePolicy.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `success` | 1 | `bool` | True when the policy was removed or did not exist. False when removal failed. |
| `message` | 2 | `string` | "policy deleted successfully" on success, otherwise the reason removal failed. |

### DeleteSecretRequest

DeleteSecretRequest selects the secret to delete.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `client_name` | 1 | `string` | Name of the client that owns the secret. Follows the naming rules. |
| `namespace` | 2 | `string` | Namespace of the secret. Follows the naming rules. |
| `id` | 3 | `string` | Id of the secret within the namespace. Follows the naming rules. |

### DeleteSecretResponse

DeleteSecretResponse acknowledges a deletion.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `success` | 1 | `bool` | Always true on an OK response, including when the secret did not exist. |

### GetPolicyRequest

GetPolicyRequest names the client whose policy is read.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `client_name` | 1 | `string` | Name of the client. Follows the naming rules and must not be "common". |

### GetPolicyResponse

GetPolicyResponse carries one policy.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `policy` | 1 | `Policy` | The client's policy. |

### GetStatusRequest

GetStatusRequest takes no parameters.

This message has no fields.

### GetStatusResponse

GetStatusResponse carries the daemon's state.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `status` | 1 | `string` | One of "locked" or "unlocked" while the daemon is running, otherwise the daemon's own state: "starting" or "stopped". |

### ImportSecretItem

ImportSecretItem is one secret to import.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `client_name` | 1 | `string` | Name of the registered client that owns the secret. Follows the naming rules. |
| `namespace` | 2 | `string` | Namespace to import the secret into. Follows the naming rules. |
| `id` | 3 | `string` | Id of the secret within the namespace. Follows the naming rules. |
| `value` | 4 | `string` | Plaintext value to encrypt and store. Never logged by the daemon. |

### ImportSecretsConfig

ImportSecretsConfig is the first message of an ImportSecrets stream and sets import options.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `overwrite` | 1 | `bool` | When true, an imported secret replaces an existing one with the same client, namespace and id. When false, an existing secret makes the whole import fail. |

### ImportSecretsRequest

Wrapper message for the stream to handle config and items. The first message of the stream must set config and every following message must set item.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `config` | 1 | `ImportSecretsConfig` (oneof `payload`) | Import options. Valid only as the first message of the stream. |
| `item` | 2 | `ImportSecretItem` (oneof `payload`) | One secret to import. Valid only after the config message. |

Oneof `payload`: Exactly one of config or item is set.

### ImportSecretsResponse

ImportSecretsResponse reports the outcome of a completed import.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `secrets_imported` | 1 | `int32` | Number of secrets written. |
| `message` | 2 | `string` | "secrets imported successfully" on success. |

### ListClientsRequest

ListClientsRequest takes no parameters.

This message has no fields.

### ListClientsResponse

ListClientsResponse carries the registered clients.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `clients` | 1 | `repeated Client` | The registered clients. The order is not specified. |

### ListNamespacesRequest

ListNamespacesRequest names the client whose namespaces are listed.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `client_name` | 1 | `string` | Name of a registered client. |

### ListNamespacesResponse

ListNamespacesResponse carries namespace names.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `namespaces` | 1 | `repeated string` | Names of the namespaces in which the client has at least one secret. The order is not specified. |

### ListPoliciesRequest

ListPoliciesRequest takes no parameters.

This message has no fields.

### ListPoliciesResponse

ListPoliciesResponse carries every stored policy.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `policies` | 1 | `repeated Policy` | The policies, one per client that has one. |

### ListSecretsRequest

ListSecretsRequest names the client whose secrets are listed.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `client_name` | 1 | `string` | Name of a registered client. ListSecrets validates it against the naming rules; ListSecretsStream does not. |
| `report_unreadable` | 2 | `bool` | Only for ListSecretsStream: also name the secrets the daemon cannot decrypt, in messages with unreadable set. Without it they are left out, and only the daemon's log tells of them. |

### ListSecretsResponse

ListSecretsResponse is a set of secrets grouped by namespace.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `namespaces` | 1 | `repeated Namespace` | Namespaces with their secrets. The order of namespaces is not specified. Empty when nothing matches. |

### ListSecretsStreamResponse

ListSecretsStreamResponse is one secret of a ListSecretsStream.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `namespace` | 1 | `string` | Namespace the secret belongs to. |
| `secret` | 2 | `Secret` | The secret, with its plaintext value. |
| `unreadable` | 3 | `bool` | The daemon could not decrypt this secret, so its value is empty. Sent only when the request sets report\_unreadable. |

### LockRequest

LockRequest takes no parameters.

This message has no fields.

### LockResponse

LockResponse acknowledges that the daemon is locked.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `success` | 1 | `bool` | Always true on an OK response: the master key was wiped and the database closed. |

### Namespace

A Namespace contains a collection of secrets.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `name` | 1 | `string` | Name of the namespace. 1-63 characters: lowercase letters, digits, hyphens and underscores, starting and ending with a letter or digit. |
| `secrets` | 2 | `repeated Secret` | Secrets stored in this namespace. The order is not specified. |

### Policy

Policy is the access policy of one client: a list of path rules. A GetSecret call is allowed when any rule matches the requested path and grants the read capability; a client without a policy is denied.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `client_name` | 1 | `string` | Name of the client the policy applies to. |
| `rules` | 2 | `repeated PolicyRule` | The rules. A policy needs at least one. |

### PolicyRule

PolicyRule grants capabilities on the secret paths that match its pattern.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `path` | 1 | `string` | Path pattern over "\<owner\>/\<namespace\>/\<id\>". "prefix/\*" matches everything under the prefix; a trailing "\*" without a slash completes only the current path segment; other patterns use glob matching. Required. |
| `capabilities` | 2 | `repeated string` | Allowed actions, from "read", "write", "delete" and "list". At least one is required; any other value is rejected. |
| `description` | 3 | `string` | Optional human-readable note about the rule. |

### RegisterClientRequest

RegisterClientRequest names the client to register.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `client_name` | 1 | `string` | Name of the new client; it becomes the Common Name of the issued certificate and the name by which the client is identified. Follows the naming rules and must not be a reserved name. |

### RegisterClientResponse

RegisterClientResponse carries the newly issued mTLS credentials. They are returned only once.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `certificate` | 1 | `string` | PEM-encoded client certificate, signed by the daemon's CA. Its Common Name is the client name. |
| `private_key` | 2 | `string` | PEM-encoded private key of the client certificate. Secret: the daemon does not keep a copy, so store it with restrictive permissions and never log it. |
| `ca_certificate` | 3 | `string` | PEM-encoded certificate of the CA that issued the client certificate. The client uses it to verify the daemon's server certificate. |

### RevokeClientRequest

RevokeClientRequest names the client to revoke.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `client_name` | 1 | `string` | Name of a registered client. Follows the naming rules and must not be "common". |

### RevokeClientResponse

RevokeClientResponse acknowledges a revocation.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `success` | 1 | `bool` | Always true on an OK response: the client is now revoked. |

### RotatePasswordRequest

RotatePasswordRequest carries the current and the new passphrase.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `current_passphrase` | 1 | `string` | The current daemon passphrase. Sensitive: never log it. |
| `new_passphrase` | 2 | `string` | The new daemon passphrase. Must differ from the current one and, outside unsafe dev mode, pass the passphrase strength check. Sensitive: never log it. |

### RotatePasswordResponse

RotatePasswordResponse reports a completed rotation.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `success` | 1 | `bool` | True on an OK response: all secrets were re-encrypted under the new passphrase. |
| `message` | 2 | `string` | Human-readable summary, including how many secrets were re-encrypted. |
| `secrets_rotated` | 3 | `int32` | Number of secrets that were re-encrypted. |
| `backup_path` | 4 | `string` | Filesystem path, on the daemon host, of the database backup written before the rotation. |

### Secret

Secret is one secret: its id (the key name) and its plaintext value. The value is protected in transit by mTLS and encrypted at rest by the daemon; never log it.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `id` | 1 | `string` | Name of the secret within its namespace. 1-63 characters: lowercase letters, digits, hyphens and underscores, starting and ending with a letter or digit. |
| `value` | 2 | `string` | Plaintext value of the secret, as it was stored. |

### SetPolicyRequest

SetPolicyRequest carries the policy to store.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `policy` | 1 | `Policy` | The policy to store. Its client\_name selects whose policy is replaced. |

### SetPolicyResponse

SetPolicyResponse reports the outcome of SetPolicy.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `success` | 1 | `bool` | True when the policy was stored. False when it was rejected or could not be stored. |
| `message` | 2 | `string` | "policy set successfully" on success, otherwise the reason it was rejected. |

### StopRequest

StopRequest takes no parameters.

This message has no fields.

### StopResponse

StopResponse acknowledges a shutdown request.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `success` | 1 | `bool` | Always true on an OK response: the shutdown signal was sent. |

### UnlockRequest

UnlockRequest carries the passphrase that protects the master key.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `passphrase` | 1 | `string` | The daemon passphrase. Sensitive: never log it and wipe it from memory after use. |

### UnlockResponse

UnlockResponse reports the outcome of Unlock.

| Field | Number | Type | Description |
| --- | --- | --- | --- |
| `success` | 1 | `bool` | True on an OK response. A failed unlock is reported as an error status instead. |
