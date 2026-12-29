---
title: "Concepts"
description: "How Gaia organizes secrets, when the daemon is locked, how mTLS identifies a client, and what each status code means when a fetch fails."
---

# Concepts

Three ideas explain almost every failed secret fetch: how secrets are organized, whether the daemon is unlocked, and which certificate the caller presents. This page states each one as the daemon behaves today. If you are debugging a failure, go straight to [When a fetch fails](#when-a-fetch-fails).

## Clients, namespaces and records

A client is a registered application identity. Secrets are stored under a client, then a namespace, then a record. A record is one secret: an id, which is its key name, and a value.

```text
my-app                      client
├── production              namespace
│   ├── database_url        record
│   └── api_token           record
└── staging                 namespace
    └── database_url        record

common                      shared namespace
└── log_level               record
```

Namespace names and record ids use lowercase letters, digits, hyphens and underscores. Each is 1 to 63 characters long and starts and ends with a letter or a digit. You choose the namespaces of your own client: `production` and `staging` above are names the application picked, not names Gaia defines.

The `common` namespace is the one exception. It is reserved and shared: it holds secrets that every client may be allowed to read, and `common` cannot be used as a client name. Neither can `gaia`, `gaia_client` and the names in `tls.admin_common_names`, which belong to administrators.

### Policy paths

A policy is a list of rules stored for one client. Each rule names a path and the capabilities it grants. A path has the form `client/namespace/id`. A `*` at the end of a path, after a `/`, covers everything below that point, so `my-app/*` is every secret of `my-app`. In a path that ends in `*`, that last `*` is the only wildcard, so `*/production/*` matches nothing. [How a path matches](/operations/secrets#how-a-path-matches) lists the other forms. The capabilities are `read`, `list`, `write` and `delete`; applications can only read, so `write` and `delete` grant nothing today.

Registering a client creates the default policy for it: `read` and `list` on `common/*` and on its own `my-app/*`. Changing the policy does not open another client's secrets: a rule for another client's path grants nothing. The one exception is a namespace named like the client that owns it, the third step of the order under [When a fetch fails](#when-a-fetch-fails). See [Secrets](/operations/secrets#other-clients-secrets) for the details and [`gaia policy`](/reference/cli/policy) to change a policy.

## Locked and unlocked

The daemon encrypts every secret at rest with AES-256-GCM. It derives the key from the master passphrase with scrypt (N=2^17, r=8, p=1), and the key exists only in the memory of a running, unlocked daemon. The database keeps a SHA-256 hash of that key, not the key, and checks a passphrase against the hash in constant time.

- The daemon starts locked. While it is locked, every secret call from every client returns `FAILED_PRECONDITION`.
- It unlocks when `gaia start` is given a passphrase file with `--passphrase-file` or `GAIA_PASSPHRASE_FILE`, which unlocks it before it begins listening. Every guide on this site starts the daemon this way. An operator can instead run `gaia unlock` against a running, locked daemon.
- A restart locks it again. After a restart the daemon is unlocked only if the passphrase file is read again, so a supervised deployment keeps the passphrase file mounted where the daemon starts.
- The passphrase file must be readable by its owner only (mode `0600`). A wrong passphrase, a file that other users can read, or a missing file makes `gaia start` exit with code 3. That code is separate from a general startup failure so that a supervisor such as systemd or Docker can tell that the daemon will not unlock. The deployment guides, starting at [Deployment](/deployment), bound the restarts so that a daemon that cannot unlock does not loop forever.
- [`gaia init`](/reference/cli/init) and [`gaia unlock`](/reference/cli/unlock) read the same two file settings, or ask for the passphrase at a prompt that does not show what you type. A file or a prompt keeps the passphrase out of the shell history and the process list. Outside unsafe mode, which is not for production, `gaia init`, `gaia unlock` and `gaia rotate-password` refuse a passphrase given inline in `GAIA_PASSPHRASE`.
- A new passphrase, set by `gaia init` or by [`gaia rotate-password`](/reference/cli/rotate-password), has to reach at least 60 bits of estimated entropy, or Gaia refuses it.
- After five wrong passphrases, a running daemon refuses every `gaia unlock` for five minutes. The count is held in memory, so a restart clears it.
- `gaia lock` closes the database and overwrites the key the daemon holds with zeros. Stopping the daemon does the same.

You can check the state at any time with [`gaia status`](/reference/cli/status). A locked daemon is reachable and healthy: connection checks succeed and only the secret calls fail.

## Identity and mTLS

Every connection to the daemon uses mutual TLS, and the daemon accepts TLS 1.3 only. The daemon proves who it is to the client, and the client proves who it is to the daemon.

- **The certificate authority.** The daemon has a built-in certificate authority. [`gaia certs generate`](/reference/cli/certs-generate) creates the authority, the server certificate and an admin client certificate. [`gaia clients register`](/reference/cli/clients-register) issues a certificate for one application.
- **The server certificate.** It is valid for the names `localhost` and `127.0.0.1`, plus one more name or address: the value of `--server-name`. A client checks the name it dials against that list. If your application reaches the daemon as `daemon` (a Compose service name, for example) or as `secrets.example.com`, generate the server certificate with `--server-name daemon` or `--server-name secrets.example.com`. A mismatch fails the TLS handshake before any status code exists, and most TLS libraries report the names the certificate is valid for. Fix the name; do not turn verification off. Certificate verification must stay on in every client, because it is what stops another host from impersonating the daemon and collecting your application's requests.
- **Keys and lifetimes.** The certificate authority uses an RSA-4096 key, the server certificate an RSA-2048 key, and every client certificate, the admin ones included, an ECDSA P-256 key. By default the server and client certificates are valid for 365 days and the certificate authority for 3650 days. The [configuration reference](/reference/config) has the settings for the two lifetimes, `tls.cert_expiry_days` and `tls.ca_expiry_days`, and says where Gaia looks for its configuration file.
- **A client's identity.** The daemon identifies a client by the common name of the certificate it presents, which is the name given to `gaia clients register`. Policy, namespaces and the audit log all key on that name.
- **Admin certificates.** A certificate with the `gaia-admin` organizational unit is an admin identity. It can manage clients, secrets and policies through the admin API. Application clients never receive it, and the application-facing API cannot create, change or delete anything.
- **The bundle.** `gaia clients register -o DIR` writes three files into a directory with mode `0700`: `ca.crt` (mode `0644`), `NAME.crt` (mode `0644`) and `NAME.key` (mode `0600`). The private key is the only file that must stay private. Whoever holds `NAME.key` is that client.
- **Revocation.** An admin revokes a client with [`gaia clients revoke`](/reference/cli/clients-revoke), which calls `RevokeClient` of the [admin API](/reference/grpc/gaia-admin). The client's certificate is still valid at the TLS layer, but the daemon rejects every later client API (`GaiaClient`) call from it with `PERMISSION_DENIED` before any handler runs. The client's secrets and policy are kept, and its name stays taken: it cannot be registered again. Revocation does not remove admin access: a name that is also in `tls.admin_common_names` keeps its admin access until it is taken out of that list and the daemon is restarted. `gaia_client` is in that list by default.

`gaia dev` and `--unsafe` start a local development mode that is not for production, so no deployment on this site uses them.

## When a fetch fails

`GetSecret` takes a namespace and an id. The daemon resolves the namespace to an owner in this order:

1. the caller's own namespace of that name;
2. the shared `common` namespace;
3. a registered client whose name equals the namespace (the legacy rule);
4. none of these, and the namespace is read as the caller's own.

It then checks the caller's policy for `read` on the path `owner/namespace/id`. For example, `my-app` reading `database_url` in its namespace `production` is checked as `my-app/production/database_url`. Resolution only selects the path that is checked; it never skips the check.

The status code of a failure says which step stopped the call:

| Code | Meaning | What to check |
| --- | --- | --- |
| `FAILED_PRECONDITION` | The daemon is locked. | Unlock it with the passphrase file or `gaia unlock`: [database.unlocked](/troubleshooting/database.unlocked). |
| `PERMISSION_DENIED` | The policy does not allow the read, the namespace has no owner the caller can read, or the caller is not an active client (message "client is not registered" or "client has been revoked"). | Compare the path above with the client's rules: [policy.access](/troubleshooting/policy.access). Register an unknown client with [`gaia clients register`](/reference/cli/clients-register); the certificate common name must be the registered name. |
| `NOT_FOUND` | The policy allows the path, but no secret exists there. | Check the namespace and id for typos, and that the secret was imported for this client: [`gaia secrets`](/reference/cli/secrets). |
| `UNAUTHENTICATED` | No usable client certificate was presented. | Check that the application loads `ca.crt`, `NAME.crt` and `NAME.key`, and that it can read them: [cert.valid](/troubleshooting/cert.valid) and [cert.permissions](/troubleshooting/cert.permissions). |

A failure with no status code at all, such as a refused connection or a TLS handshake error, never reached the secret call. Start with [daemon.reachable](/troubleshooting/daemon.reachable) and the server-name rule above.

`ListSecrets`, which `gaia exec` uses, is policy checked too. It returns the caller's own secrets and the `common` secrets that the policy grants both `list` and `read` on, and leaves out the rest without an error, so a policy that grants only `read` lists nothing. The daemon log counts what was left out. A client without a policy gets `PERMISSION_DENIED`. `GetSecret` needs only `read`. [`gaia exec`](/reference/cli/exec) exports each record as an environment variable named `GAIA_NAMESPACE_ID` in uppercase.

## What is stored, and what it protects

The database is one file. The secret values in it are encrypted. Client names, namespaces, secret names and policies are not, so whoever copies the file can read what you keep there, but not the values. The private keys in the certificate directory are not encrypted either: only their file mode protects them.

Gaia protects against these:

- A caller without a certificate from its certificate authority. Every connection needs one, and by default the daemon listens on the loopback address only.
- A copy of the database file. The values cannot be read without the passphrase.
- One application reading the secrets of another. A rule for the path of another client grants nothing, with the one exception described under [Policy paths](#policy-paths).
- An application certificate used for administration. The admin API refuses it.

It does not protect against these:

- An administrator of the host, or anyone else who can read the memory of the daemon.
- Someone who has both the database and the passphrase. An unattended unlock keeps the passphrase file on the host, so whoever copies the whole disk has both. Encrypt the disk.
- Someone who reads `ca.key`, who can issue a certificate for any identity, an administrator included, or who reads the key of an administrator.
