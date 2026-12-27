---
title: "gaia clients revoke"
description: "Revoke a client so that the client API refuses its certificate"
---

# gaia clients revoke

Revoke a client so that the client API refuses its certificate

Not yet in a tagged release — if `gaia --help` does not list this command, your installed binary predates it; compare with `gaia version`.

## Usage

`gaia clients revoke <client-name> [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--yes`, `-y` | `false` | Revoke without asking; required when there is no terminal |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Revokes a registered client. From then on the daemon's client API (the
GaiaClient service) refuses the client's certificate. This cannot be undone.

Revocation does not remove admin access. A name that is also in
tls.admin_common_names keeps its admin access until it is taken out of that list
and the daemon is restarted. gaia_client is in that list by default, also when
the config file does not set it; a list without it, such as [], removes it. An
administrator certificate issued before the admin marker depends on the list, so
replace it with 'gaia certs create-client <name> --admin' first.

The client's secrets and policy stay in the database, and its name stays taken:
it cannot be registered again. To give the application access again, register a
new name and import its secrets under it.

The command asks you to type yes. Any other answer revokes nothing and exits
with an error. Without a terminal the command is refused unless --yes is given.

Use this when: a client's certificate or key is exposed or lost, or the
application is retired. The steps that follow a lost certificate are on
/troubleshooting/cert.valid. It requires a running, unlocked daemon and an
admin identity.
```
