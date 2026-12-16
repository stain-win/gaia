---
title: "gaia policy"
description: "Manage client authorization policies"
---

# gaia policy

Manage client authorization policies

Available since: v0.0.1-rc.6

## Usage

`gaia policy [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Subcommands

- [`gaia policy delete`](/reference/cli/policy-delete): Delete policy for a client
- [`gaia policy get`](/reference/cli/policy-get): Get policy for a specific client
- [`gaia policy list`](/reference/cli/policy-list): List all client policies
- [`gaia policy set`](/reference/cli/policy-set): Set policy for a client from a JSON file
- [`gaia policy validate`](/reference/cli/policy-validate): Validate a policy file

## Details

```text
Manage authorization policies that control what clients can do.

Policies define fine-grained access control rules using:
- Paths: Resource patterns (e.g., "common/*", "myapp/production/*")
- Capabilities: Actions allowed (read, write, delete, list)

Examples:
  gaia policy list                    # List all policies
  gaia policy get myapp               # Show policy for myapp
  gaia policy set myapp policy.json   # Set policy from file
  gaia policy delete myapp            # Remove policy
  gaia policy validate policy.json    # Validate policy file
```
