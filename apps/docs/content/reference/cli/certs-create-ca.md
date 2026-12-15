---
title: "gaia certs create-ca"
description: "Create a new self-signed Certificate Authority (CA)"
---

# gaia certs create-ca

Create a new self-signed Certificate Authority (CA)

## Usage

`gaia certs create-ca [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--ca-name` | `Gaia Root CA` | The Common Name for the Root CA |

## Details

```text
Creates a new root Certificate Authority for Gaia.

This command generates two files:
- ca.crt: The public root certificate.
- ca.key: The private key for the CA (keep this secure).

This is the first step in setting up Gaia's mTLS security. The generated CA
will be used to sign all server and client certificates.
```
