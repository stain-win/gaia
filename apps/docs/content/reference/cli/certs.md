---
title: "gaia certs"
description: "Manage Gaia's mTLS certificates"
---

# gaia certs

Manage Gaia's mTLS certificates

## Usage

`gaia certs [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--output-dir`, `-o` |  | Override the certificates directory from config |

## Subcommands

- [`gaia certs create-ca`](/reference/cli/certs-create-ca): Create a new self-signed Certificate Authority (CA)
- [`gaia certs create-client`](/reference/cli/certs-create-client): Create a new client certificate signed by the CA
- [`gaia certs create-server`](/reference/cli/certs-create-server): Create a new server certificate signed by the CA
- [`gaia certs generate`](/reference/cli/certs-generate): Generate all necessary mTLS certificates (CA, server, client)

## Details

```text
The certs command provides subcommands to manage the TLS certificates used by Gaia and its clients.
```
