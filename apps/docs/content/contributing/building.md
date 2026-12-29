---
title: "Building from source"
description: "Build and test Gaia and its client libraries, regenerate the protocol code and send a change."
---

# Building from source

This page is for changing Gaia. To run a released binary, see [Install and verify](/operations/install).

Run the commands from the root of the repository. They are written for a Unix shell.

## Tools

Install what the part you change needs. The last column says where each version comes from.

| Tool | Version | Needed for | Set in |
|------|---------|------------|--------|
| Go | 1.26 | the daemon, the CLI, the TUI and the Go library | [apps/gaia/go.mod](https://github.com/stain-win/gaia/blob/main/apps/gaia/go.mod) |
| `protoc` | 29.3 | building the binary and regenerating code | [scripts/check-proto-drift.sh](https://github.com/stain-win/gaia/blob/main/scripts/check-proto-drift.sh) |
| `protoc-gen-go` | 1.36.7 | the same | the same script |
| `protoc-gen-go-grpc` | 1.5.1 | the same | the same script |
| Rust | 1.88 or later | the Rust library | the minimum of tonic 0.14, which [libs/rust/Cargo.toml](https://github.com/stain-win/gaia/blob/main/libs/rust/Cargo.toml) names |
| Node.js | 24 | the JavaScript library | [.github/workflows/ci.yml](https://github.com/stain-win/gaia/blob/main/.github/workflows/ci.yml) |
| `golangci-lint` | 2.11.1 | linting Go | [.github/workflows/ci.yml](https://github.com/stain-win/gaia/blob/main/.github/workflows/ci.yml) |

You also need `git`, `make` and, to regenerate the Rust code, `jq`.

Download `protoc` from the [29.3 release of protocolbuffers/protobuf](https://github.com/protocolbuffers/protobuf/releases/tag/v29.3). Install the two Go plugins at the same versions:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.7
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
```

Go puts them in `$(go env GOPATH)/bin`, which must be on your `PATH`.

## Build

```bash
git clone https://github.com/stain-win/gaia.git
cd gaia
make build
./bin/gaia version
```

`make build` runs `make protoc` first, then writes the binary to `bin/gaia`. `make protoc` rewrites the committed files under `apps/gaia/proto`, so with other versions of the tools those files change.

To build for another system, set `GOOS` and `GOARCH`:

```bash
(cd apps/gaia && CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -o ../../bin/cross-build/gaia-linux-arm64 .)
```

Do not use `make cross-build` for this: in a fresh clone it stops with `no required module provides package`. Released binaries are built by GoReleaser from [.goreleaser.yaml](https://github.com/stain-win/gaia/blob/main/.goreleaser.yaml).

> [!WARNING]
>
> Do not run `make clean`. Besides the binaries, it deletes `libs/rust`, `libs/js`, `libs/go/proto` and the generated files under `apps/gaia/proto`, including source files that are not generated.

## Test

### Daemon, CLI and TUI

```bash
make test
(cd apps/gaia && go vet ./...)
(cd apps/gaia && golangci-lint run)
```

The reference generator's tests read `libs` and `apps/docs`, which are outside its Go module, so a cached result can be stale. Run them without the cache:

```bash
(cd apps/gaia && go test -count=1 ./internal/docgen/...)
```

CI also runs `govulncheck` on `apps/gaia`.

### Go library

```bash
(cd libs/go && go test -count=1 ./...)
```

### Rust library

```bash
(cd libs/rust && cargo test --locked)
```

### JavaScript library

```bash
(cd libs/js && npm ci --ignore-scripts && npm test)
(cd libs/js && npm run build)
```

### Reference services

Each service in `examples` has its own tests:

```bash
(cd examples/go-service && go vet ./... && go test ./...)
(cd examples/rust-actix && cargo test --locked)
(cd examples/nextjs && npm ci --ignore-scripts && npm test)
```

## Regenerate the protocol code

The protocol is defined twice: `proto/gaia.proto` for the daemon, with the admin service, and `proto/gaia-client.proto` for the client libraries. These files come from them and are committed:

| Files | Made from |
|-------|-----------|
| `apps/gaia/proto` | `proto/gaia.proto`, by `protoc` |
| `libs/go/proto` | `proto/gaia-client.proto`, by `protoc` |
| `libs/js/proto` | a copy of `proto/gaia-client.proto`, which the library loads when it runs |
| `libs/rust/proto/gaia-client.proto` | a copy of `proto/gaia-client.proto` |
| `libs/rust/src/proto.rs` | `proto/gaia-client.proto`, by the crate's build script |

Never edit them by hand. The next regeneration overwrites an edit, CI fails when a file differs from what the generators produce, and the guide runs build from these files without running `protoc`.

After a change to a `.proto` file, regenerate all of them and commit the result:

```bash
make proto-generate
```

This needs `protoc`, both Go plugins, `cargo` and `jq`. `make protoc` regenerates the daemon's files only.

Building the Rust crate does not run `protoc`. [scripts/regenerate-rust-proto.sh](https://github.com/stain-win/gaia/blob/main/scripts/regenerate-rust-proto.sh), which `make proto-generate` runs, turns generation on and copies the result to `libs/rust/src/proto.rs`. Do not use `make protoc-client-rust`: it is not how that file is made, and it fails with `protoc` 29.3.

## Check for drift

```bash
make proto-check-drift
make docs-check-drift
```

- `make proto-check-drift` regenerates the protocol files and fails when one differs from the Git index. It stops at once when `protoc` or a plugin has another version.
- `make docs-check-drift` regenerates the reference pages under `apps/docs` from the commands, the `.proto` files and the configuration, and fails when `apps/docs` has an uncommitted change. Commit your own page changes first.

Both leave the regenerated files in place and print nothing when they pass. CI runs both. `make docs-generate` regenerates the reference pages without checking them.

## Send a change

1. Fork the repository and make a branch for your change.
2. Format Go code with `gofmt` and follow [Effective Go](https://go.dev/doc/effective_go).
3. Add tests for what you add.
4. Update the documentation, and run `make docs-generate` after a change to a command, an RPC or a configuration key.
5. Open a pull request against `main`. [CI](https://github.com/stain-win/gaia/blob/main/.github/workflows/ci.yml) runs on it.

A new RPC also needs its handler in `apps/gaia/daemon/grpc_service.go`, a command in `apps/gaia/cmd` and, when it is in `proto/gaia-client.proto`, support in the client libraries.

Each client library records its public API in an `api.json` file, and a test fails when the two differ. After an intended change, rewrite the file and commit it:

```bash
(cd libs/go && UPDATE_API_SNAPSHOT=1 go test -count=1 ./client -run TestAPISnapshot)
(cd libs/js && UPDATE_API_SNAPSHOT=1 npm test -- api-snapshot)
(cd libs/rust && UPDATE_API_SNAPSHOT=1 cargo test --locked --test api_snapshot)
```

To report a problem, [open an issue](https://github.com/stain-win/gaia/issues) with the output of `gaia version`, your operating system, the steps to reproduce it, what you expected and what happened, and the related log lines. Remove secrets from them first.

## Where the code is

The application is in `apps/gaia`, the client libraries are in `libs` and the protocol definitions are in `proto`.

| Folder under `apps/gaia` | What is in it |
|--------------------------|---------------|
| `cmd` | the command line |
| `daemon` | the gRPC services, the database, and locking and unlocking |
| `tui` | the terminal interface |
| `config` | loading the configuration |
| `certs` | the certificate authority and the certificates |
| `encrypt` | encryption and key derivation |
| `policy` | policies and their validation |
| `audit` | the audit log backends |
| `log` | the application log |
| `internal` | code that only this module may import |

## Record the demo

The demo animation, `demo/gaia-demo.gif`, is recorded with [VHS](https://github.com/charmbracelet/vhs) from `demo/gaia-demo.tape`. Edit the tape to change what it shows, then record it again:

```bash
make build
vhs demo/gaia-demo.tape
```

The recording starts an unsafe development daemon and works in `/tmp/gaia-demo`, which it deletes first.
