---
title: "gaia config"
description: "Inspect Gaia's configuration"
---

# gaia config

Inspect Gaia's configuration

Not yet in a tagged release — if `gaia --help` does not list this command, your installed binary predates it; compare with `gaia version`.

## Usage

`gaia config [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Subcommands

- [`gaia config paths`](/reference/cli/config-paths): Print the resolved locations of Gaia's files and which layer chose them

## Details

```text
The config command group inspects Gaia's configuration without
connecting to a running daemon.
```
