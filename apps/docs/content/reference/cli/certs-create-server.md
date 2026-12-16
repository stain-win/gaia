---
title: "gaia certs create-server"
description: "Create a new server certificate signed by the CA"
---

# gaia certs create-server

Create a new server certificate signed by the CA

Available since: v0.0.1-alpha

## Usage

`gaia certs create-server [hostname] [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |
| `--output-dir`, `-o` |  | Override the certificates directory from config |

## Details

```text
Creates a new server certificate and private key for the Gaia daemon.

This command requires that a CA has already been created (ca.crt and ca.key).
It will use the CA to sign a new certificate for the specified server hostname.
The hostname should be the address clients will use to connect to the daemon.
```
