---
title: "gaia policy get"
description: "Get policy for a specific client"
---

# gaia policy get

Get policy for a specific client

Available since: v0.0.1-rc.6

## Usage

`gaia policy get <client-name> [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Displays the complete authorization policy for a client.

Shows all rules with their paths, capabilities, and descriptions.

Example:
  gaia policy get myapp
```
