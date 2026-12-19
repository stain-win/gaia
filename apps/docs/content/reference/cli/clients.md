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

## Details

```text
The clients command has one subcommand: 'gaia clients register <client-name>' registers a
new client with the daemon and writes its complete mTLS credential bundle (CA
certificate, client certificate and private key) to an output directory.
```
