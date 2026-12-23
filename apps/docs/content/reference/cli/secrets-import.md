---
title: "gaia secrets import"
description: "Bulk import secrets from a JSON file"
---

# gaia secrets import

Bulk import secrets from a JSON file

Available since: v0.0.1-alpha

## Usage

`gaia secrets import [json-file-path] [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--overwrite` | `false` | Overwrite existing secrets with values from the file |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Imports secrets from a structured JSON file into Gaia.

The JSON file should be structured with client names as top-level keys,
followed by namespaces, and then key-value pairs for the secrets.

Example JSON structure:
{
  "client-app-a": {
    "production": {
      "database_url": "postgres://...",
      "api_key": "secret_prod_key"
    }
  },
  "common": {
    "shared": {
      "global_key": "common_value"
    }
  }
}

Client names, namespaces and secret keys must be 1-63 lowercase letters, digits,
hyphens or underscores, starting and ending with a letter or digit. If one name
breaks the rule, the import lists it and writes nothing.

The import is additive. By default, it will fail if any secret in the file
already exists in the database. Use the --overwrite flag to update existing
secrets with the values from the file.
```
