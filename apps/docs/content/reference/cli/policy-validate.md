---
title: "gaia policy validate"
description: "Validate a policy file"
---

# gaia policy validate

Validate a policy file

Available since: v0.0.1-rc.6

## Usage

`gaia policy validate <policy-file> [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Validates a policy JSON file without applying it.

Checks for:
- Valid JSON syntax
- Required fields present
- Valid capabilities
- Path format correctness

Example:
  gaia policy validate policy.json
```
