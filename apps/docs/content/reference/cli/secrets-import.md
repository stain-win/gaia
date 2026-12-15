---
title: "gaia secrets import"
description: "Bulk import secrets from a JSON file"
---

# gaia secrets import

Bulk import secrets from a JSON file

## Usage

`gaia secrets import [json-file-path] [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--overwrite` | `false` | Overwrite existing secrets with values from the file |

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

The import is additive. By default, it will fail if any secret in the file
already exists in the database. Use the --overwrite flag to update existing
secrets with the values from the file.
```
