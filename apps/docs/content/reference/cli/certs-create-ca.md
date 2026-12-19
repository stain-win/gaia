---
title: "gaia certs create-ca"
description: "Create a new self-signed Certificate Authority (CA)"
---

# gaia certs create-ca

Create a new self-signed Certificate Authority (CA)

Available since: v0.0.1-alpha

## Usage

`gaia certs create-ca [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--ca-name` | `Gaia Root CA` | The Common Name for the Root CA |
| `--force` | `false` | Replace an existing CA; every certificate issued from the old CA stops working |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |
| `--output-dir`, `-o` |  | Override the certificates directory from config |

## Details

```text
Creates a new root Certificate Authority for Gaia.

This command generates two files:
- ca.crt: The public root certificate.
- ca.key: The private key for the CA (keep this secure).

This is the first step in setting up Gaia's mTLS security. The generated CA
will be used to sign all server and client certificates.
```
