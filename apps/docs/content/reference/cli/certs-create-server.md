---
title: "gaia certs create-server"
description: "Create a new server certificate signed by the CA"
---

# gaia certs create-server

Create a new server certificate signed by the CA

## Usage

`gaia certs create-server [hostname] [flags]`

## Details

```text
Creates a new server certificate and private key for the Gaia daemon.

This command requires that a CA has already been created (ca.crt and ca.key).
It will use the CA to sign a new certificate for the specified server hostname.
The hostname should be the address clients will use to connect to the daemon.
```
