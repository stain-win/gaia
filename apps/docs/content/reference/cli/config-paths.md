---
title: "gaia config paths"
description: "Print the resolved locations of Gaia's files and which layer chose them"
---

# gaia config paths

Print the resolved locations of Gaia's files and which layer chose them

Not yet in a tagged release — if `gaia --help` does not list this command, your installed binary predates it; compare with `gaia version`.

## Usage

`gaia config paths [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--certs-dir`, `-C` |  | Preview the resolved certs directory as if this were passed to 'gaia start' |
| `--db-file`, `-d` |  | Preview the resolved database path as if this were passed to 'gaia start' |
| `--json` | `false` | Emit machine-readable JSON output |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
paths reports where this installation keeps its database, config
file, certificates directory, log file, and audit log — for the current
platform — following the exact precedence Gaia's daemon uses (default <
config file < environment variable < CLI flag), and whether each location
currently exists.

This command reports locations only. It never prints file contents or any
configuration value that could be a secret or a credential. It is safe to
run before 'gaia init' and does not require a running daemon.

Use this when: finding out where this installation keeps its files — and
which layer (default, config file, environment variable, or flag) chose
each path. Safe before 'gaia init' and never requires a running daemon.

Use instead: 'gaia doctor' when the question is not just "where" but "is
it working" — doctor connects to the daemon and validates certificates,
lock state, and policy access.
```
