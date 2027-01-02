<!-- GSD:project-start source:PROJECT.md -->

## Project

**Gaia**

Gaia is a secure, self-hosted, lightweight secret management daemon written in Go — a "toy version of HashiCorp Vault" with a deliberately cherry-picked feature set, built to be easy and fun for a single developer or a small team. It solves the gap for small web projects where Docker secrets are too simple and Vault is huge overkill. The primary interface is an interactive TUI, supplemented by a powerful CLI for scripting and administration.

This milestone is not about new secret-management capabilities. The daemon is functionally mature. This milestone is about **adoption and developer experience**: making Gaia something a teammate — or an AI coding agent — can pick up and wire into a project without a guided tour from the author.

**Core Value:** **An AI coding agent can wire Gaia into a new project unattended, end to end** — register the client, place the certs, add the code — with no human hand-holding.

This is the test that decides everything. If an agent gets stuck, a human would have gotten stuck at the same place. Every deliverable in this milestone is instrumental to that one outcome.

### Constraints

- **Audience**: Author's own team + AI coding agents — Documents must serve both a narrative human path and unambiguous, addressable, copy-exact agent reference. A site that only does the first fails half the audience.
- **Hosting**: Self-hosted docs site — Consistent with Gaia's self-hosted philosophy; no dependency on a third-party docs host.
- **Tech stack**: Next.js / Nextra for the docs site (`apps/docs`) — Node tooling already present in the Nx workspace.
- **Security**: MCP server carries full admin authority — Requires an admin mTLS identity, explicit opt-in, full audit coverage, and confirmation gates on destructive operations. Not shipped enabled by default.
- **Timeline**: None — Depth over speed. No deadline pressure; do it properly.
- **Compatibility**: Must not weaken the existing security model — mTLS, at-rest encryption, memory wiping, audit logging, and rate limiting stay fully active in every new surface.

<!-- GSD:project-end -->

<!-- GSD:stack-start source:codebase/STACK.md -->

## Technology Stack

## Languages

- Go 1.26.0 — Daemon, CLI, TUI, core business logic (`apps/gaia/`)
- TypeScript/JavaScript — Client library for npm (`libs/js/`)
- Rust — Async client library for crates.io (`libs/rust/`)

## Runtime

- Go 1.26.0 with toolchain 1.26.12
- Node.js 24.x (for JavaScript client build and publishing)
- Rust (stable, via dtolnay/rust-toolchain action)
- Go: go mod + go.sum (monorepo root and per-module)
- npm: for JavaScript client library (`libs/js/package.json`)
- Cargo: for Rust client library (`libs/rust/Cargo.toml`)

## Frameworks

- gRPC 1.81.1 — RPC service framework for client-daemon communication
- Protocol Buffers 1.36.11 — Service and message definitions (`proto/gaia.proto`, `proto/gaia-client.proto`)
- Cobra 1.10.2 — CLI command framework and routing (`apps/gaia/cmd/`)
- Bubbletea 1.3.10 — Terminal UI framework (MVC message-passing model)
- Charmbracelet suite — TUI styling and components:
- Jest 29.0.0 (JavaScript) — Test runner and framework
- ts-jest 29.4.6 — TypeScript Jest preset
- Go testing (built-in) — Table-driven test patterns in `*_test.go` files
- Make — Build orchestration (`Makefile`)
- protoc — Protocol Buffers compiler
- GoReleaser — Cross-platform binary builds and GitHub Releases (`.goreleaser.yaml`)
- cosign 2.5.0 — Keyless binary signing (Sigstore OIDC)

## Key Dependencies

- go.etcd.io/bbolt 1.4.3 — Embedded key-value database (BoltDB), no external service
- golang.org/x/crypto 0.60.0 — AES-256-GCM encryption, cryptographic primitives
- google.golang.org/grpc 1.81.1 — gRPC server and client transport
- google.golang.org/protobuf 1.36.11 — Protocol Buffers runtime
- sigstore/sigstore-go 1.2.1 — Binary integrity verification via Sigstore
- wagslane/go-password-validator 0.3.0 — Passphrase entropy validation (60-bit minimum)
- golang.org/x/term 0.48.0 — Terminal I/O for secure password input
- golang.org/x/crypto 0.60.0 — scrypt key derivation (N=2^17 production, N=2^15 dev)
- gopkg.in/yaml.v3 3.0.1 — YAML parsing for `gaia-config.yaml`
- google/uuid 1.6.0 — UUID generation for clients/namespaces
- gopkg.in/natefinch/lumberjack.v2 2.2.1 — Rotating file logs with size/retention limits
- (slog built-in) — Structured logging via Go's standard library
- @grpc/grpc-js 1.9.0 — gRPC client for Node.js/browser
- @grpc/proto-loader 0.7.10 — Dynamic proto loading (no code generation at runtime)
- google-protobuf 3.21.0 — Protocol Buffers runtime
- tonic 0.14 — gRPC client with TLS support
- prost 0.14 — Protocol Buffers serialization
- tokio 1.0 — Async runtime (multi-threaded)
- thiserror 1.0 — Error type definitions
- serde 1.0 + serde_json 1.0 — JSON serialization
- golangci-lint v2.11.1 — Go static analysis (errcheck, govet, staticcheck, unused)
- eslint 8.0.0 + @typescript-eslint 6.0.0 — JavaScript/TypeScript linting
- govulncheck — Go vulnerability scanning

## Configuration

- Configuration via YAML file (`gaia-config.template.yaml`)
- Environment variable overrides with `GAIA_` prefix:
- `apps/gaia/.golangci.yml` — Go linting rules (v2 format)
- `libs/js/.eslintrc.js` — JavaScript linting config
- `libs/js/jest.config.js` — Test runner config
- `libs/js/tsconfig.json` — TypeScript compiler options
- `libs/rust/Cargo.toml` — Rust build/feature configuration
- `.goreleaser.yaml` — Release binary builds, signing, and archives
- `.github/workflows/ci.yml` — Test, build, lint jobs
- `.github/workflows/release.yml` — Cross-platform builds, npm/crates.io publishing

## Platform Requirements

- Go 1.26+ with standard toolchain
- `protoc` (Protocol Buffers compiler)
- `protoc-gen-go` and `protoc-gen-go-grpc` Go plugins
- Node.js 24.x (for JS client builds)
- Rust toolchain (stable channel) for Rust client builds
- make or compatible shell
- Linux, macOS (Intel/Apple Silicon), or Windows x86-64/ARM64
- No runtime dependencies beyond the compiled binary
- BoltDB database file must be writable
- TLS certificates directory (readable/writable)
- Log file path writable (if logging to file)
- GoReleaser builds for: linux/darwin/windows × amd64/arm64
- Binaries published to GitHub Releases (`.goreleaser.yaml`)
- Platform-specific archives (zip for Windows, tar.gz for others)

<!-- GSD:stack-end -->

<!-- GSD:conventions-start source:CONVENTIONS.md -->

## Conventions

## Naming Patterns

- Go source files: lowercase with underscores (`daemon.go`, `grpc_service.go`, `utils_test.go`)
- Test files: `*_test.go` suffix (e.g., `daemon_test.go`)
- Configuration files: descriptive lowercase with hyphens or underscores (`gaia-config.template.yaml`)
- Exported: PascalCase (`GetSecret`, `AddClient`, `UnlockDB`)
- Unexported: camelCase (`setupTestDaemon`, `createDummyCerts`, `configureUnsafeMode`)
- Test functions: `TestFunctionName_Scenario` (e.g., `TestUnlockDB_InvalidPassphrase`, `TestRotatePassword_Success`)
- Variables: camelCase (`tmpDir`, `grpcPort`, `isLocked`)
- Constants: UPPER_CASE or PascalCase (`metaPrefix`, `maxUnlockAttempts`, `StatusRunning`, `commonNamespace`)
- Package-level vars with underscore suffix for unexported globals: `nullByte := []byte{0x00}`, `logLevel = &slog.LevelVar{}`
- Exported structs: PascalCase (`Client`, `Daemon`, `Policy`, `PolicyRule`)
- Receiver variables: Short abbreviations (`d *Daemon`, `s *Store`, `cfg *config.Config`)
- Convention: end with "er" for action-oriented interfaces (`Logger`, `AuditLogger` in `audit` package)
- Import local packages with descriptive aliases for clarity:

## Code Style

- Standard Go formatting via `gofmt` (enforced; no tool config)
- Line width: idiomatic Go (~80 chars, not strict)
- Indentation: tab characters (Go standard)
- Tool: `golangci-lint` v2
- Config: `apps/gaia/.golangci.yml`
- Key rules enforced:
- Always use `fmt.Errorf("context: %w", err)` for wrapping errors, never discard errors
- Pattern example (from `cmd/daemon.go`):

## Import Organization

- Aliases are used for clarity:

## Error Handling

- Use sentinel errors (defined in `internal/errors/errors.go`) for common conditions that need `errors.Is()` checking
- Example sentinel errors: `ErrDaemonLocked`, `ErrInvalidPassphrase`, `ErrPermissionDenied`, `ErrSecretNotFound`
- Use custom error types for domain-specific errors:

## Logging

- Access via `gaialog.Get()` returns configured `*slog.Logger`
- Lazy initialization: first call auto-creates sensible defaults (console text handler, INFO level)
- Key-value pairs passed as alternating args: `logger.Info("message", "key1", value1, "key2", value2)`
- Levels: Debug, Info, Warn, Error (defined in `log/level.go`)
- Secrets are never logged; audit logging has redaction layer (see `audit/redact.go`)

## Comments

- Document exported functions, types, and package declarations with package-level comments
- Include rationale for non-obvious logic (e.g., why a value is chosen, what constraint it satisfies)
- DO NOT comment obvious code (e.g., `x := x + 1 // increment x`)
- Package documentation: `// Package <name> <description>` (starts at package line)
- Function documentation: `// <FunctionName> <verb phrase describing what it does>` (line before function)
- Example (from `daemon.go`):
- Go uses comment lines immediately preceding declarations, not block comments with special prefixes

## Function Design

- Limit to 3-4 parameters; if more needed, use a struct to bundle related params
- Example (from policy package):
- Prefer named return values for clarity when returning multiple values
- Always return error as last value when present: `(result T, err error)` not `(err error, result T)`
- Example (from daemon):
- Go uses error returns, not exceptions; always check and wrap errors with context

## Module Design

- Only export (capitalize) what is part of the public API
- Internal packages are in `internal/` and must not be imported outside their module
- Not used in this codebase; each package has discrete files for concerns
- Each package has a focused responsibility:

## TypeScript/JavaScript Conventions

- ESLint config: `libs/js/.eslintrc.js`
- Parser: `@typescript-eslint/parser`
- Base extends: `eslint:recommended` + `plugin:@typescript-eslint/recommended`
- Key rules:
- Files: lowercase with hyphens or dots (`client.ts`, `client.test.ts`, `gaiatest.ts`)
- Functions/methods: camelCase (`getSecret`, `listSecrets`, `connect`)
- Types/interfaces: PascalCase (`GaiaClient`, `GaiaClientConfig`, `Namespace`)
- Constants: UPPER_CASE or PascalCase as appropriate
- Organize same as Go: stdlib-like, third-party, local
- Example (from `client.ts`):

<!-- GSD:conventions-end -->

<!-- GSD:architecture-start source:ARCHITECTURE.md -->

## Architecture

## System Overview

```text

```

## Component Responsibilities

| Component | Responsibility | File |
|-----------|----------------|------|
| **Daemon Core** | Lifecycle, DB management, gRPC registration, lock state | `apps/gaia/daemon/daemon.go` |
| **gRPC Services** | Admin & Client RPC handler implementations | `apps/gaia/daemon/grpc_service.go` |
| **Admin Auth** | mTLS cert extraction, policy enforcement, rate limiting | `apps/gaia/daemon/admin_auth.go` |
| **Daemon Lifecycle** | Start, stop, restart, DB unlock/lock flows | `apps/gaia/daemon/daemon_lifecycle.go` |
| **Secrets** | Secret CRUD operations, validation, encryption | `apps/gaia/daemon/daemon_secrets.go` |
| **Clients** | Client registration, revocation, certificate issuing | `apps/gaia/daemon/daemon_clients.go` |
| **Crypto** | AES-256-GCM encryption/decryption, scrypt key derivation | `apps/gaia/encrypt/` |
| **Policy** | Access control rules, per-client ACLs | `apps/gaia/policy/` |
| **Audit** | File/internal/webhook logging backends | `apps/gaia/audit/` |
| **TLS/Certs** | CA initialization, certificate generation, signing | `apps/gaia/certs/` |
| **CLI** | Cobra command tree, user-facing operations | `apps/gaia/cmd/` |
| **TUI** | Bubbletea MVC UI, interactive management | `apps/gaia/tui/` |

## Pattern Overview

- **Stateful daemon** — runs as a long-lived process; CLI/TUI communicate via mTLS gRPC.
- **Locked-by-default** — starts locked; `gaia unlock <passphrase>` decrypts the master key into memory.
- **Policy-driven access** — each client (registered via daemon) has a JSON policy file controlling which secrets it can read/write/delete per namespace.
- **Audit-first** — all operations logged to file, internal BoltDB, or webhook (configurable).
- **No plaintext secrets in config** — all data encrypted at rest; configuration is YAML with paths and settings only.

## Layers

### **Layer 1: CLI/TUI (User Interface)**

- Cobra command definitions (daemon, secrets, clients, policy, certs, rotate, etc.)
- gRPC client setup (`cmd/grpc_client.go`)
- TUI views, models, and message types
- gRPC generated protobuf bindings (`proto/*.pb.go`)
- Daemon via mTLS (not direct library import)
- Config loader for defaults
- End user invoking `gaia` CLI or interactive setup (`gaia setup`)

### **Layer 2: gRPC API & Authentication**

- `gaiaAdminServer` struct implementing `GaiaAdmin` service
- `gaiaClientServer` struct implementing `GaiaClient` service
- Unary and stream interceptors for audit + auth
- Error mapping to gRPC status codes
- TLS credential loading and server setup
- Daemon (has access to db, secrets, clients, policies)
- Protobuf service definitions (`proto/gaia.proto`)
- Audit logger, policy store
- CLI/TUI clients connecting over TCP
- External application clients (Go, Rust, JavaScript libraries)

### **Layer 3: Daemon Business Logic**

- `daemon.go` — `Daemon` struct, initialization, status tracking, DB lifecycle
- `daemon_lifecycle.go` — `Start()`, `Stop()`, `Restart()`, unlocking, locking
- `daemon_secrets.go` — `AddSecret()`, `GetSecret()`, `DeleteSecret()`, `ListSecrets()`
- `daemon_clients.go` — `RegisterClient()`, `RevokeClient()`, `ListClients()`, cert generation
- `admin_auth.go` — auth interceptor, policy enforcement, rate limiting, client cert extraction
- `daemon_crypto.go` — internal encryption helpers
- BoltDB for persistence
- Encryption layer (scrypt + AES-256-GCM)
- Policy store for access control
- Audit logger for recording events
- Certificate CA for issuing client certs
- gRPC service handlers (call daemon methods directly)
- Lifecycle commands (daemon start/stop)

### **Layer 4: Encryption & Key Management**

- `encrypt.go` — `Encrypt()`, `Decrypt()` using AES-256-GCM
- `utils.go` — `DeriveKey()` (N=2^17, production), `DeriveKeyLegacy()` (N=2^15, unsafe dev mode), passphrase validation
- `internal/secutil` for memory wiping
- `internal/validation` for passphrase strength checks
- Daemon during initialization and unlock
- Secret CRUD operations

### **Layer 5: Persistent Storage**

- `secrets` bucket — encrypted key-value pairs (composite keys: `clientID\x00namespace\x00secretID`)
- `clients` bucket — registered client metadata (ID, name, status, timestamp)
- `policies` bucket — per-client JSON policies
- `audit` bucket (optional) — audit log entries (internal backend only)
- Metadata keys (`gaia:internal:...`) for salt, key hash, unsafe mode flag, derivation version
- `daemon.go` methods (AddSecret, GetSecret, etc.) via `bbolt.DB`

## Data Flow

### **Primary Request Path: Client Gets a Secret**

- Master key (`d.key`) lives in daemon process memory after unlock
- All other state read from DB on each request (secrets, clients, policies)
- `dbLock` (sync.RWMutex) protects concurrent DB access
- `isLocked` flag checked at start of every secret operation

### **Secondary Flow: Admin Adds a Secret**

### **Unlock Flow**

## Key Abstractions

- **Namespace** — logical grouping of secrets (e.g., "prod", "staging", "common")
- **Record (secret)** — single key-value pair identified by `clientName + namespace + secretID`
- **Composite key** — `clientID\x00namespace\x00secretID` (null-byte delimited for DB storage)
- Extracted from mTLS certificate Common Name (`TLSInfo.State.PeerCertificates[0].Subject.CommonName`)
- Used to look up client record in `clients` bucket
- Serves as the basis for policy lookups
- JSON file stored in `policies` bucket under client name
- Paths are glob patterns: `namespace/secretID` or `*/secretID` or `namespace/*`
- Capabilities: `read`, `write`, `delete`, `list`
- `"starting"` — initializing gRPC server
- `"running"` — listening for connections
- `"stopped"` — not running
- Combined with lock state: `daemon.Status()` returns `"locked"` or `"unlocked"` when running

## Entry Points

- Location: `apps/gaia/main.go:1-9`
- Triggers: User runs `gaia` binary
- Responsibilities: Single-line entry; delegates to `cmd.Execute()`
- Location: Cobra command tree initialization
- Triggers: Each CLI invocation
- Responsibilities: Parse flags, dispatch to subcommand (daemon, secrets, clients, etc.)
- Location: `apps/gaia/cmd/daemon.go:30-100+`
- Triggers: `gaia daemon start`, `gaia daemon stop`, etc.
- Responsibilities: Handle --unsafe, --dir, --ephemeral flags; create Daemon instance; call `Daemon.Start()`
- Location: `apps/gaia/daemon/daemon_lifecycle.go:29-179`
- Triggers: Daemon startup
- Responsibilities: Load TLS creds, open/init DB, register gRPC services, listen for connections
- `secrets.go` — `gaia secrets add/get/delete/list/import/export`
- `clients.go` — `gaia clients register/list/revoke`
- `policy.go` — `gaia policy get/set/delete/list`
- `certs.go` — `gaia certs generate/list/renew`
- `init.go` — `gaia init` (first-run setup)
- `rotate.go` — `gaia rotate` (password rotation)

## Architectural Constraints

- **Threading:** Single gRPC server goroutine per daemon (no worker pools). Concurrent requests handled by gRPC's built-in goroutine-per-request model.
- **Global state:** `Daemon` struct holds mutable state: `key` (master key in memory), `isLocked`, `db` connection, `server`. All guarded by `dbLock` (RWMutex) for DB access.
- **Circular imports:** None detected. Clear dependency hierarchy: CLI → gRPC → Daemon → Crypto/Storage.
- **Memory of secrets:** Master key wiped after stop; individual secret operations use `secutil.WipeBytes()` to zero sensitive buffers immediately after use.
- **Database locks:** `dbLock` is held during DB operations; generally brief. No deadlock patterns observed due to single-threaded daemon model.
- **Timeout enforcement:** gRPC keepalive policy at server layer; individual operation timeouts configurable via `config.Daemon.Timeout`.

## Anti-Patterns

### **Direct Secret Storage in Memory**

### **Skipping Validation on Admin Calls**

### **Logging Plaintext Secret Values**

## Error Handling

- Domain errors (e.g., `ErrSecretNotFound`, `ErrDaemonLocked`, `ErrInvalidPassphrase`) defined as sentinel values in `internal/errors/errors.go`
- Handler layer catches errors and calls `mapErrorToGRPCStatus(err)` to convert to gRPC status code before response
- CLI layer parses status code and prints user-friendly message
- Audit layer logs the error condition (without exposing internals)
- `ErrSecretNotFound` → `codes.NotFound`
- `ErrDaemonLocked` → `codes.FailedPrecondition`
- `ErrInvalidPassphrase` → `codes.Unauthenticated` (rate-limited unlock attempts)
- `ErrPermissionDenied` (from policy check) → `codes.PermissionDenied`

## Cross-Cutting Concerns

- All daemon startup/shutdown, errors, and warnings logged
- Accessed globally via `gaialog.Get()`
- Enforces lowercase letters, digits, hyphens, underscores only
- Applied to: client names, namespaces, secret IDs
- `getClientIdentity(ctx)` extracts CN from peer cert
- Checked at handler entry point for client calls
- Admin detection via OU marker or CN in config list
- Path-based glob matching (e.g., `staging/*` → all secrets in staging namespace)
- Capability-based: `read`, `write`, `delete`, `list`
- Checked before secret operations in `admin_auth.go`

<!-- GSD:architecture-end -->

<!-- GSD:skills-start source:skills/ -->

## Project Skills

| Skill | Description | Path |
|-------|-------------|------|
| consuming-gaia-secrets | Use when registering a service as a Gaia client, giving it a policy, importing its secret, mounting its certificate bundle, or debugging a "permission denied", "no such file or directory" or gRPC access error such as PERMISSION_DENIED when it reads that bundle or its secret; it also holds connect snippets for other stacks, while for connect code in Go, Rust/Actix or Next.js use the matching language skill together with it. | `.claude/skills/consuming-gaia-secrets/SKILL.md` |
<!-- GSD:skills-end -->

<!-- GSD:workflow-start source:GSD defaults -->

## GSD Workflow Enforcement

Before using Edit, Write, or other file-changing tools, start work through a GSD command so planning artifacts and execution context stay in sync.

Use these entry points:

- `/gsd-quick` for small fixes, doc updates, and ad-hoc tasks
- `/gsd-debug` for investigation and bug fixing
- `/gsd-execute-phase` for planned phase work

Do not make direct repo edits outside a GSD workflow unless the user explicitly asks to bypass it.
<!-- GSD:workflow-end -->

<!-- GSD:profile-start -->

## Developer Profile

> Profile not yet configured. Run `/gsd-profile-user` to generate your developer profile.
> This section is managed by `generate-claude-profile` -- do not edit manually.
<!-- GSD:profile-end -->
