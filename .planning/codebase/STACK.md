# Technology Stack

**Analysis Date:** 2026-08-08

## Languages

**Primary:**
- Go 1.25.0 — Daemon, CLI, TUI, core business logic (`apps/gaia/`)

**Secondary:**
- TypeScript/JavaScript — Client library for npm (`libs/js/`)
- Rust — Async client library for crates.io (`libs/rust/`)

## Runtime

**Environment:**
- Go 1.25.0 with toolchain 1.25.1
- Node.js 24.x (for JavaScript client build and publishing)
- Rust (stable, via dtolnay/rust-toolchain action)

**Package Managers:**
- Go: go mod + go.sum (monorepo root and per-module)
- npm: for JavaScript client library (`libs/js/package.json`)
- Cargo: for Rust client library (`libs/rust/Cargo.toml`)

## Frameworks

**Core:**
- gRPC 1.81.1 — RPC service framework for client-daemon communication
- Protocol Buffers 1.36.11 — Service and message definitions (`proto/gaia.proto`, `proto/gaia-client.proto`)

**CLI:**
- Cobra 1.10.2 — CLI command framework and routing (`apps/gaia/cmd/`)

**TUI:**
- Bubbletea 1.3.10 — Terminal UI framework (MVC message-passing model)
- Charmbracelet suite — TUI styling and components:
  - lipgloss 1.1.0 — Terminal styling/layout
  - bubbles 1.0.0 — Reusable UI components
  - huh 0.8.0 — Interactive form inputs
  - harmonica 0.2.0 — Animation/transition helpers

**Testing:**
- Jest 29.0.0 (JavaScript) — Test runner and framework
- ts-jest 29.4.6 — TypeScript Jest preset
- Go testing (built-in) — Table-driven test patterns in `*_test.go` files

**Build/Dev:**
- Make — Build orchestration (`Makefile`)
- protoc — Protocol Buffers compiler
- GoReleaser — Cross-platform binary builds and GitHub Releases (`.goreleaser.yaml`)
- cosign 2.5.0 — Keyless binary signing (Sigstore OIDC)

## Key Dependencies

**Critical Infrastructure:**
- go.etcd.io/bbolt 1.4.3 — Embedded key-value database (BoltDB), no external service
- golang.org/x/crypto 0.52.0 — AES-256-GCM encryption, cryptographic primitives
- google.golang.org/grpc 1.81.1 — gRPC server and client transport
- google.golang.org/protobuf 1.36.11 — Protocol Buffers runtime

**Security & Authentication:**
- sigstore/sigstore-go 1.2.1 — Binary integrity verification via Sigstore
- wagslane/go-password-validator 0.3.0 — Passphrase entropy validation (60-bit minimum)
- golang.org/x/term 0.43.0 — Terminal I/O for secure password input
- golang.org/x/crypto 0.52.0 — scrypt key derivation (N=2^17 production, N=2^15 dev)

**Configuration & Serialization:**
- gopkg.in/yaml.v3 3.0.1 — YAML parsing for `gaia-config.yaml`
- google/uuid 1.6.0 — UUID generation for clients/namespaces

**Logging:**
- gopkg.in/natefinch/lumberjack.v2 2.2.1 — Rotating file logs with size/retention limits
- (slog built-in) — Structured logging via Go's standard library

**JavaScript Client:**
- @grpc/grpc-js 1.9.0 — gRPC client for Node.js/browser
- @grpc/proto-loader 0.7.10 — Dynamic proto loading (no code generation at runtime)
- google-protobuf 3.21.0 — Protocol Buffers runtime

**Rust Client:**
- tonic 0.11 — gRPC client with TLS support
- prost 0.12 — Protocol Buffers serialization
- tokio 1.0 — Async runtime (multi-threaded)
- thiserror 1.0 — Error type definitions
- serde 1.0 + serde_json 1.0 — JSON serialization

**CI/CD & Linting:**
- golangci-lint v2.11.1 — Go static analysis (errcheck, govet, staticcheck, unused)
- eslint 8.0.0 + @typescript-eslint 6.0.0 — JavaScript/TypeScript linting
- govulncheck — Go vulnerability scanning

## Configuration

**Environment:**
- Configuration via YAML file (`gaia-config.template.yaml`)
- Environment variable overrides with `GAIA_` prefix:
  - `GAIA_LISTEN_ADDR` — daemon.listen_addr
  - `GAIA_DB_FILE` — daemon.db_file
  - `GAIA_DAEMON_TIMEOUT` — daemon.timeout
  - `GAIA_LOG_FILE` — log.file_path
  - `GAIA_LOG_LEVEL` — log.level
  - `GAIA_CERTS_DIR` — tls.certs_directory
  - `GAIA_CLIENT_TIMEOUT` — grpc_client_timeout

**Build Configuration:**
- `apps/gaia/.golangci.yml` — Go linting rules (v2 format)
- `libs/js/.eslintrc.js` — JavaScript linting config
- `libs/js/jest.config.js` — Test runner config
- `libs/js/tsconfig.json` — TypeScript compiler options
- `libs/rust/Cargo.toml` — Rust build/feature configuration
- `.goreleaser.yaml` — Release binary builds, signing, and archives
- `.github/workflows/ci.yml` — Test, build, lint jobs
- `.github/workflows/release.yml` — Cross-platform builds, npm/crates.io publishing

## Platform Requirements

**Development:**
- Go 1.25+ with standard toolchain
- `protoc` (Protocol Buffers compiler)
- `protoc-gen-go` and `protoc-gen-go-grpc` Go plugins
- Node.js 24.x (for JS client builds)
- Rust toolchain (stable channel) for Rust client builds
- make or compatible shell

**Production:**
- Linux, macOS (Intel/Apple Silicon), or Windows x86-64/ARM64
- No runtime dependencies beyond the compiled binary
- BoltDB database file must be writable
- TLS certificates directory (readable/writable)
- Log file path writable (if logging to file)

**Cross-Compilation:**
- GoReleaser builds for: linux/darwin/windows × amd64/arm64
- Binaries published to GitHub Releases (`.goreleaser.yaml`)
- Platform-specific archives (zip for Windows, tar.gz for others)

---

*Stack analysis: 2026-08-08*
