---
title: Reference
description: Reference for the Gaia CLI, gRPC services and configuration file, generated from the Gaia source.
---

# Reference

The reference pages are generated from the Gaia source, not written by hand, so they match the binary. Every page also has a plain-markdown twin: add `.md` to its URL.

## CLI

The [CLI reference](/reference/cli) documents every `gaia` command with its usage, flags and defaults. It is generated from the command tree in `apps/gaia/cmd`.

## gRPC

The [gRPC reference](/reference/grpc) documents the services the daemon exposes: `GaiaAdmin` for administration and `GaiaClient` for applications. It is generated from `proto/gaia.proto` and `proto/gaia-client.proto`.

## Configuration

The [configuration reference](/reference/config) lists every key the configuration file accepts, with its type, default, environment variable and flag. It is generated from the configuration types in `apps/gaia/config/config.go`.

## Client libraries

The [client library reference](/reference/clients) lists the public types, functions and methods of each client library, with their signatures. It is generated from the library's own record of its public API.

## Troubleshooting

When a `gaia doctor` check fails, [Troubleshooting](/troubleshooting) has a page for each check with the command that fixes it.
