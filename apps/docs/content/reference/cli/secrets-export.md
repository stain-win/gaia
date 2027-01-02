---
title: "gaia secrets export"
description: "Export secrets to JSON or YAML format"
---

# gaia secrets export

Export secrets to JSON or YAML format

Available since: v0.0.1-rc.6

## Usage

`gaia secrets export [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--client` |  | Export secrets for a specific client (if not specified, exports all clients) |
| `--format`, `-f` | `json` | Output format: json or yaml |
| `--namespace` |  | Export secrets from a specific namespace (requires --client) |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Exports secrets from Gaia to a structured JSON or YAML file.

Examples:
  # Export all secrets to JSON (default)
  gaia secrets export > backup.json

  # Export secrets for a specific client
  gaia secrets export --client myapp > myapp-secrets.json

  # Export secrets from a specific namespace
  gaia secrets export --client myapp --namespace production > prod-secrets.json

  # Export in YAML format
  gaia secrets export --format yaml > backup.yaml

The exported file structure:
{
  "client-app-a": {
    "production": {
      "database_url": "postgres://...",
      "api_key": "secret_prod_key"
    }
  }
}

The JSON output can be read back with 'gaia secrets import'. YAML cannot.
```
