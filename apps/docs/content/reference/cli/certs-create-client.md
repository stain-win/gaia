---
title: "gaia certs create-client"
description: "Create a new client certificate signed by the CA"
---

# gaia certs create-client

Create a new client certificate signed by the CA

Available since: v0.0.1-alpha

## Usage

`gaia certs create-client [client-name] [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--admin` | `false` | Mark the certificate as an administrative certificate authorized for the GaiaAdmin service |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |
| `--output-dir`, `-o` |  | Override the certificates directory from config |

## Details

```text
Creates a new client certificate and private key, without contacting a
running daemon and without creating a client record in the daemon's
database. This command requires that a CA has already been created locally
(ca.crt and ca.key). It will use the CA to sign a new certificate for the
specified client name.

Use this when: the offline path — issuing a certificate from the local CA
when there is no running daemon to talk to. The resulting identity is NOT
registered with the daemon and has no policy, since registration only
happens through the daemon's RegisterClient call.

Use instead: 'gaia clients register' is the normal path — it requires a
running, unlocked daemon, but in exchange it creates the client record AND
writes the complete mTLS bundle (ca.crt, cert, key) in a single call.
```
