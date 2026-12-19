---
title: "gaia certs generate"
description: "Generate all necessary mTLS certificates (CA, server, client)"
---

# gaia certs generate

Generate all necessary mTLS certificates (CA, server, client)

Available since: v0.0.1-alpha

## Usage

`gaia certs generate [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--ca-name` | `Gaia Root CA` | The Common Name for the Root CA |
| `--client-name` | `gaia_client` | The Common Name for the CLI client certificate |
| `--force` | `false` | Replace an existing CA; every certificate issued from the old CA stops working |
| `--server-name` | `localhost` | The Common Name for the server certificate |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |
| `--output-dir`, `-o` |  | Override the certificates directory from config |

## Details

```text
Generate a new self-signed root CA, a server certificate, and a client certificate pair for Gaia.
```
