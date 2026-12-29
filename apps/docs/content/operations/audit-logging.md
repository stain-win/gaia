---
title: "Audit logging"
description: "What Gaia records about each call, what it leaves out of an entry, and how the file, internal and webhook backends behave."
---

# Audit logging

The daemon can record who called it, what they asked for and how it answered. Audit logging is off by default. To turn it on, set `audit.enabled` and list where the entries go:

```yaml
audit:
  enabled: true
  backends:
    - type: file
      path: /var/log/gaia/audit.log
```

With no backend listed, entries go to standard output. The [configuration reference](/reference/config) documents every `audit` key.

## What is recorded

A gRPC call produces two entries: a `request` entry when it arrives and a `response` entry when it ends. Refused calls are recorded too, such as a policy denial, a call from a revoked client, a call to a locked daemon or a wrong passphrase. When the daemon unlocks itself from a passphrase file, it writes one `response` entry with the operation `self-unlock`, whether the unlock worked or not.

`audit.log_request` and `audit.log_response` switch each kind off. Without response entries, the log holds no outcomes and no `self-unlock` entry.

A connection that fails the TLS handshake never becomes a call, so it has no entry. `gaia init` and `gaia certs` work on files without calling the daemon, so they have none either.

| Field | Holds |
|-------|-------|
| `type` | `request` or `response` |
| `time` | When the entry was made, in UTC |
| `auth.client_identity` | The Common Name of the caller's certificate |
| `auth.client_type` | The first organisational unit of that certificate: `gaia-admin` on admin certificates the daemon's CA marks as such, `unknown` when there is none, as on client certificates. `system` for the daemon itself |
| `request.id` | The same value in both entries of one call. Empty for `self-unlock` |
| `request.operation` | The gRPC method, such as `/gaia.GaiaClient/GetSecret` |
| `request.remote_addr` | The caller's network address |
| `request.data` | Names taken from the request, listed below |
| `response` | `success`, the numeric gRPC `status_code`, and for some calls `data` such as a count of clients, namespaces or policies |
| `error` | `message` and `code` of a failed call |
| `origin` | `diagnostic` on the policy probe of `gaia doctor`. The caller sets it, so it is a label, not proof |

`request.data` is in the request entry only, so match a response to its request by `request.id`.

| Call | `request.data` |
|------|----------------|
| `GetSecret` | `namespace`, `secret_id` |
| `AddSecret`, `DeleteSecret` | `client_name`, `namespace`, `secret_id` |
| `RegisterClient`, `RevokeClient`, `GetPolicy`, `DeletePolicy`, `ListNamespaces`, and `ListSecrets` from an admin | `client_name` |
| `Unlock` | `operation` |
| `ImportSecrets`, `ListSecretsStream` | Only the kind of stream |
| Any other call | Nothing |

This has limits that matter when you read the log:

- An import records that it happened and which certificate ran it, not which clients or secrets it wrote.
- A `SetPolicy` entry does not name the client whose policy changed.
- When a client lists its secrets, as `gaia exec` does, the entry does not name the secrets it received.

A request entry for one read looks like this:

```json
{
  "type": "request",
  "time": "2026-01-15T10:30:00.123456Z",
  "auth": { "client_identity": "billing-api", "client_type": "unknown" },
  "request": {
    "id": "6f1c2a9e-4b7d-4e18-9a3c-0d5e8f7b1a24",
    "operation": "/gaia.GaiaClient/GetSecret",
    "remote_addr": "10.0.1.50:45678",
    "data": { "namespace": "production", "secret_id": "database_url" }
  }
}
```

A backend writes each entry as one line.

## What is redacted

Secret values and passphrases are not written. The daemon copies only the names listed above out of a request: no value, passphrase, certificate, key or policy rule. Client names, namespaces and secret ids appear in clear text, so protect the log as you protect those names.

Error messages are recorded as the daemon returned them, and can name a client, a namespace or a secret. There is one exception. A message that contains the word `secret`, with more than 20 characters after its first colon, is cut at that colon. A missing secret is therefore recorded as `rpc error: <redacted>`, and `error.code` still says `NotFound`. In the raw line the angle brackets are escaped, so search for `redacted`.

Fields with names such as `value`, `password` or `token` are replaced by an HMAC-SHA256 hash keyed with `audit.hmac_key`. The daemon records no field with such a name today, so the key does not change any current entry.

## Backends

Each backend receives each entry as the same JSON object. Entries are written in the background, so a slow or failing backend does not slow or fail a call. Entries are not signed or chained: nothing in a log shows that an entry was edited or removed.

- A failed write is not retried. The daemon reports `audit backend error` on its standard error, not in its log file.
- One queue of 1000 entries serves all backends. A slow webhook also delays the file and internal backends, and while the queue is full, new entries are dropped for all of them, reported as `audit buffer full, entry dropped`.
- Entries can be written out of order. Sort them by `time`.
- If any backend cannot start, such as a webhook without a URL or an unknown type, the daemon runs with audit logging off. Its log then says `failed to initialize audit logger, continuing without audit`. Look for that line after you change the audit settings.

### File

Writes one JSON object per line to `path`, or to standard output when `path` is `-` or empty. A log file the daemon creates is readable by its owner only, and an existing file keeps its permissions. The file is rotated by size, rotated files are compressed, and old ones are removed by number and by age. A path that cannot be written does not stop the daemon from starting: each entry then fails with an `audit backend error`.

### Internal

Stores entries in the daemon's database file, as plain JSON that is not encrypted the way secrets are. Gaia has no command or RPC that reads them back, so use the file or webhook backend if you need to read the log.

Entries older than the retention period are deleted when the daemon starts and once a day after that. `gaia lock` closes the database: until the next unlock, up to 1000 entries wait in memory and are then written. Stopping the daemon before that unlock loses them.

### Webhook

Sends each entry in its own `POST` request to the URL in `path`, with your extra headers. Only a `2xx` answer counts as delivered, and redirects are not followed. An entry is sent once: there is no retry and no copy kept on disk. Entries over the rate limit wait in the queue.

Use an `https` URL: over `http`, the entries and your headers travel unencrypted. The server's certificate is checked against the system's trusted roots, and there is no setting for a private CA or a client certificate.
