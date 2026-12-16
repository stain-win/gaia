---
title: "gaia exec"
description: "Execute a command with Gaia secrets injected as environment variables"
---

# gaia exec

Execute a command with Gaia secrets injected as environment variables

Available since: v0.0.1-rc.7

## Usage

`gaia exec -- <command> [args...] [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--address` |  | Override Gaia daemon address (host:port) |
| `--dry-run` | `false` | Preview injected variable names without running the command |
| `--namespace`, `-n` |  | Only inject secrets from this namespace |
| `--strip-prefix` | `false` | Remove the GAIA\_ prefix from variable names |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Execute a command with Gaia secrets injected as environment variables.

Secrets are formatted as GAIA_NAMESPACE_KEY and added to the process environment.

Flags:
  --address    Override Gaia daemon address (host:port)
  --namespace  Only inject secrets from a specific namespace
  --dry-run    Preview injected variable names without running the command
  --strip-prefix  Remove the GAIA_ prefix from variable names

Example:
  gaia exec -- node server.js
  gaia exec -- python app.py
  gaia exec -n production -- ./my-binary --flag value
  gaia exec --dry-run -- echo hello
  gaia exec --strip-prefix -- docker compose up

You can override the daemon address:
  gaia exec --address 10.0.0.5:50051 -- node server.js
```
