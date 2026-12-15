---
title: "gaia certs generate"
description: "Generate all necessary mTLS certificates (CA, server, client)"
---

# gaia certs generate

Generate all necessary mTLS certificates (CA, server, client)

## Usage

`gaia certs generate [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--ca-name` | `Gaia Root CA` | The Common Name for the Root CA |
| `--client-name` | `gaia_client` | The Common Name for the CLI client certificate |
| `--server-name` | `localhost` | The Common Name for the server certificate |

## Details

```text
Generate a new self-signed root CA, a server certificate, and a client certificate pair for Gaia.
```
