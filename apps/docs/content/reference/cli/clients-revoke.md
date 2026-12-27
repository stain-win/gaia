---
title: "gaia clients revoke"
description: "Revoke a client so that its certificate is refused"
---

# gaia clients revoke

Revoke a client so that its certificate is refused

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
Revokes a registered client. From then on the daemon refuses the client's
certificate when it asks for secrets. This cannot be undone.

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
