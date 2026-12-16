---
title: "gRPC reference"
description: "Reference for the gRPC services the Gaia daemon exposes, generated from the proto files."
---

# gRPC reference

The Gaia daemon exposes its API as the gRPC services below. Every call uses mutual TLS (mTLS): the caller presents a client certificate issued by the daemon's built-in CA. `GaiaAdmin` additionally requires an admin identity; its page states the exact rule.

## Services

| Service | Proto file | Description |
| --- | --- | --- |
| [`GaiaAdmin`](/reference/grpc/gaia-admin) | `proto/gaia.proto` | GaiaAdmin is the privileged administration API used by the gaia CLI, the TUI and admin tooling. |
| [`GaiaClient`](/reference/grpc/gaia-client) | `proto/gaia-client.proto` | GaiaClient is the read-only API that application clients use to fetch their secrets. |

## Proto files and client library copies

The client libraries compile `proto/gaia-client.proto`, which declares `GaiaClient`. The generated Go bindings are in `libs/go/proto`, and copies of the file are in `libs/js/proto` and `libs/rust/proto`. `proto/gaia.proto` declares `GaiaAdmin` and also a `GaiaClient`; a test fails if the two `GaiaClient` declarations differ in their RPCs or message shapes.
