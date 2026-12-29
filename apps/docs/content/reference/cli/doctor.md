---
title: "gaia doctor"
description: "Diagnose whether Gaia is correctly set up and reachable"
---

# gaia doctor

Diagnose whether Gaia is correctly set up and reachable

Available since: v0.0.1-rc.17

## Usage

`gaia doctor [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--bundle` |  | Check a service's certificate folder, the one 'gaia clients register -o' wrote, instead of this machine's own certificate; the daemon is not contacted |
| `--client` |  | Diagnose this client's policy access instead of the caller's own configured identity |
| `--json` | `false` | Emit machine-readable JSON output: \{results: \[\{id, status, message, remediation: \{command, docs\_url\}\}\]\} |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
doctor runs every registered diagnostic check and reports each one as
exactly one of pass, fail, or skipped, where skipped carries the reason it
could not run. Non-passing checks carry a copy-exact remediation command and
a docs link.

doctor is safe to run at any time, including before 'gaia init' — it never
modifies state. With no database, no config file, and no certificates at
all, it still reports every check id with an honest verdict.

Use --client <name> to diagnose a named client's policy access instead of
the caller's own configured identity.

Use --bundle <dir> to check the certificate folder of a service, the one
'gaia clients register -o' wrote. cert.valid and cert.permissions read that
folder and the other three checks are skipped, so the run needs no daemon and
no admin certificate. Releases up to 0.0.2 do not have --bundle.

Use this when: diagnosing why something is not working, or confirming a
fresh install is healthy. Safe to run at any time, including before 'gaia
init' — it never modifies state.

Use instead: 'gaia config paths' when only the resolved file locations are
needed, with no live checks against a running daemon.
```
