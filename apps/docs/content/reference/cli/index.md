---
title: "gaia"
description: "Gaia is a secure runtime context daemon for web applications."
---

# gaia

Gaia is a secure runtime context daemon for web applications.

Available since: v0.0.1-alpha

## Usage

`gaia [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Subcommands

- [`gaia certs`](/reference/cli/certs): Manage Gaia's mTLS certificates
- [`gaia clients`](/reference/cli/clients): Manage Gaia clients and their certificates
- [`gaia config`](/reference/cli/config): Inspect Gaia's configuration
- [`gaia dev`](/reference/cli/dev): Start Gaia in unsafe dev mode (auto-init + auto-unlock)
- [`gaia doctor`](/reference/cli/doctor): Diagnose whether Gaia is correctly set up and reachable
- [`gaia exec`](/reference/cli/exec): Execute a command with Gaia secrets injected as environment variables
- [`gaia init`](/reference/cli/init): Initialize Gaia secure storage
- [`gaia lock`](/reference/cli/lock): Lock the Gaia daemon
- [`gaia policy`](/reference/cli/policy): Manage client authorization policies
- [`gaia restart`](/reference/cli/restart): Restart the Gaia daemon
- [`gaia rotate-password`](/reference/cli/rotate-password): Rotate the master passphrase
- [`gaia secrets`](/reference/cli/secrets): Manage secrets in Gaia
- [`gaia setup`](/reference/cli/setup): Interactive setup wizard for Gaia
- [`gaia start`](/reference/cli/start): Start the Gaia daemon
- [`gaia status`](/reference/cli/status): Show the status of the Gaia daemon
- [`gaia stop`](/reference/cli/stop): Stop the Gaia daemon
- [`gaia unlock`](/reference/cli/unlock): Unlock the Gaia daemon with the master passphrase
- [`gaia update`](/reference/cli/update): Check for Gaia updates
- [`gaia version`](/reference/cli/version): Print the version of Gaia

## Details

```text
Gaia is a daemon that securely stores and provides runtime context and
credentials to web applications running on the same server.

Use this when: you are not sure which gaia subcommand fits your situation.
Match your situation to a row below — each command's own --help expands on
the details.

  Situation                                           Command
  ---------------------------------------------------  --------------------------------
  Setting up a real installation for the first time    gaia init
  Running Gaia locally while developing                 gaia dev
  Starting Gaia unattended in a container or systemd    gaia start --passphrase-file
  Being walked through setup interactively              gaia setup
  Diagnosing a broken installation                      gaia doctor

Use instead: any subcommand's own --help (e.g. "gaia init --help") for that
command's full "Use this when:" / "Use instead:" guidance.
```
