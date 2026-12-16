---
title: "gaia restart"
description: "Restart the Gaia daemon"
---

# gaia restart

Restart the Gaia daemon

Available since: v0.0.1-alpha

## Usage

`gaia restart [flags]`

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
The restart command stops the running Gaia daemon.

Since the daemon runs in the foreground, you will need to start it again
manually after it stops. This is equivalent to running 'gaia stop' followed
by 'gaia start'.
```
