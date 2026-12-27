---
title: "gaia clients"
description: "Manage Gaia clients and their certificates"
---

# gaia clients

Manage Gaia clients and their certificates

Available since: v0.0.1-alpha

## Usage

`gaia clients [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Subcommands

- [`gaia clients register`](/reference/cli/clients-register): Register a new client and receive a complete mTLS credential bundle
- [`gaia clients revoke`](/reference/cli/clients-revoke): Revoke a client so that the client API refuses its certificate

## Details

```text
The clients command has two subcommands: 'gaia clients register <client-name>'
registers a new client with the daemon and writes its complete mTLS credential
bundle (CA certificate, client certificate and private key) to an output
directory, and 'gaia clients revoke <client-name>' makes the daemon's client API
refuse a client's certificate from then on.
```
