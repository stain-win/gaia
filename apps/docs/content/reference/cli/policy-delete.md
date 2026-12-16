---
title: "gaia policy delete"
description: "Delete policy for a client"
---

# gaia policy delete

Delete policy for a client

Available since: v0.0.1-rc.6

## Usage

`gaia policy delete <client-name> [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--yes`, `-y` | `false` | Skip the confirmation prompt (for non-interactive/CI use) |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Removes the authorization policy for a client.

WARNING: After deletion, the client will be denied access to all resources
until a new policy is created. Consider updating the policy instead of deleting it.

Example:
  gaia policy delete myapp
  gaia policy delete myapp --yes   # skip confirmation (non-interactive/CI)
```
