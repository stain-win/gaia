---
title: "gaia secrets"
description: "Manage secrets in Gaia"
---

# gaia secrets

Manage secrets in Gaia

Available since: v0.0.1-alpha

## Usage

`gaia secrets [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Subcommands

- [`gaia secrets export`](/reference/cli/secrets-export): Export secrets to JSON or YAML format
- [`gaia secrets import`](/reference/cli/secrets-import): Bulk import secrets from a JSON file

## Details

```text
The secrets command has two subcommands: 'gaia secrets import <json-file>' bulk-loads
secrets from a JSON file, and 'gaia secrets export' writes stored secrets out as
JSON or YAML.
```
