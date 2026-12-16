---
title: "gaia update"
description: "Check for Gaia updates"
---

# gaia update

Check for Gaia updates

Available since: v0.0.1-rc.9

## Usage

`gaia update [flags]`

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--force` | `false` | allow reinstalling or replacing dev/newer builds |
| `--install` | `false` | download, verify, and install the latest release |
| `--skip-signature` | `false` | skip sigstore signature verification of the release (NOT recommended) |
| `--yes` | `false` | skip confirmation prompts |

## Inherited flags

| Flag | Default | Description |
| --- | --- | --- |
| `--config`, `-c` |  | config file path (default: searches standard locations) |

## Details

```text
Check if a newer version of Gaia is available and show update instructions.

This command queries the GitHub releases API to compare your installed
version with the latest release. By default it does not change your installation.
Use --install to download, verify, and install the matching GitHub release asset.

Releases are verified in two steps before installation: the archive's SHA-256
is checked against the release's checksums.txt, and checksums.txt itself is
authenticated against its sigstore signature (cosign keyless, pinned to this
repository's GitHub Actions identity). Releases published before signing was
introduced fall back to checksum-only verification with a warning.
```
