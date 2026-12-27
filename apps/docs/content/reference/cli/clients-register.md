---
title: "gaia clients register"
description: "Register a new client and receive a complete mTLS credential bundle"
---

# gaia clients register

Register a new client and receive a complete mTLS credential bundle

Available since: v0.0.1-alpha

## Usage

`gaia clients register [name] [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--force` | `false` | Overwrite the bundle files on disk only; a registered name is still refused |
| `--json` | `false` | Emit machine-readable JSON output: \{client\_name, ca\_path, cert\_path, key\_path\} |
| `--output-dir`, `-o` | `./certs` | Output directory for the new client credential bundle (ca.crt, \<name\>.crt, \<name\>.key) |
| `--policy` |  | Apply this policy JSON file to the client in the same call |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Registers a new client with the Gaia daemon and writes a complete,
correctly-permissioned mTLS credential bundle to the output directory in a
single command.

This command communicates with the daemon to:
1. Create a new client certificate signed by Gaia's Certificate Authority.
2. Register the client's name in the daemon's database.

It then writes exactly three files into the output directory (created mode
0700):
  - ca.crt        the issuing CA certificate      (mode 0644)
  - <name>.crt    the client certificate           (mode 0644)
  - <name>.key    the client private key           (mode 0600)

Nothing needs to be chmod'ed afterward, and the CA certificate never needs to
be located separately — it comes from the daemon's RegisterClient response,
so this command works even when the CLI runs on a different host from the
daemon.

Running register against a directory that already holds any of the three
bundle files refuses, naming the conflicting file, and neither registers the
client nor writes anything. This protects a running service's certificate from
being silently replaced. Give each client its own directory with --output-dir.

--force overwrites files on disk only. A name can be registered once: a
registered name, including a revoked one, is refused with or without --force.
For a certificate or key that is lost, see /troubleshooting/cert.valid.

A new client gets the default policy: it can read and list its own secrets and
the common ones. Pass --policy <file> to replace that policy in the same call,
or change it later with 'gaia policy set'.

Use this when: the normal path for granting an application access — it
creates the client record AND writes the three-file bundle in one call. It
requires a running, unlocked daemon and an admin identity.

Use instead: 'gaia certs create-client' when there is no daemon to talk to
(the offline path); it issues a certificate from the local CA without
creating a client record.
```
