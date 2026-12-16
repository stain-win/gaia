---
title: "gaia policy list"
description: "List all client policies"
---

# gaia policy list

List all client policies

Available since: v0.0.1-rc.6

## Usage

`gaia policy list [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Lists all authorization policies currently configured.

Shows a summary of each policy including:
- Client name
- Number of rules
- Brief description of access granted

Example:
  gaia policy list
```
