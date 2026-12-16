---
title: "gaia policy set"
description: "Set policy for a client from a JSON file"
---

# gaia policy set

Set policy for a client from a JSON file

Available since: v0.0.1-rc.6

## Usage

`gaia policy set <client-name> <policy-file> [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Sets or updates the authorization policy for a client.

The policy file should be a JSON file with the following structure:
{
  "client_name": "myapp",
  "rules": [
    {
      "path": "common/*",
      "capabilities": ["read"],
      "description": "Read common secrets"
    },
    {
      "path": "myapp/*",
      "capabilities": ["read", "write", "delete", "list"],
      "description": "Full access to own namespace"
    }
  ]
}

Valid capabilities: read, write, delete, list

Example:
  gaia policy set myapp policy.json
```
