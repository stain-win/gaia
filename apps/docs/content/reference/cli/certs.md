---
title: "gaia certs"
description: "Manage Gaia's mTLS certificates"
---

# gaia certs

Manage Gaia's mTLS certificates

Available since: v0.0.1-alpha

## Usage

`gaia certs [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--output-dir`, `-o` |  | Override the certificates directory from config |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Subcommands

- [`gaia certs create-ca`](/reference/cli/certs-create-ca): Create a new self-signed Certificate Authority (CA)
- [`gaia certs create-client`](/reference/cli/certs-create-client): Create a new client certificate signed by the CA
- [`gaia certs create-server`](/reference/cli/certs-create-server): Create a new server certificate signed by the CA
- [`gaia certs generate`](/reference/cli/certs-generate): Generate all necessary mTLS certificates (CA, server, client)

## Details

```text
The certs command provides subcommands to manage the TLS certificates used by Gaia and its clients.
```
