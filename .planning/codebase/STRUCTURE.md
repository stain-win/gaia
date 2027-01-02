# Codebase Structure

**Analysis Date:** 2026-08-08

## Directory Layout

```
gaia/
├── apps/gaia/              # Main daemon application (Go)
│   ├── main.go             # Binary entry point
│   ├── audit/              # Audit logging backends (file, internal, webhook)
│   ├── certs/              # TLS certificate generation and CA management
│   ├── cmd/                # Cobra CLI commands (daemon, secrets, clients, policy, etc.)
│   ├── config/             # Configuration loading and validation
│   ├── daemon/             # Core daemon logic, gRPC service implementations
│   ├── encrypt/            # AES-256-GCM encryption, scrypt key derivation
│   ├── internal/           # Private packages (must not be imported outside apps/gaia)
│   │   ├── errors/         # Typed error definitions
│   │   ├── grpcclient/     # gRPC dial helpers (mTLS, connection pooling)
│   │   ├── secutil/        # Memory wiping utilities (Wipe)
│   │   └── validation/     # Name/key validation (regex rules)
│   ├── log/                # slog-based structured logging with rotation
│   ├── policy/             # Authorization and access control (per-client ACLs)
│   ├── proto/              # Generated protobuf Go code (do not edit)
│   ├── tui/                # Bubbletea terminal UI (MVC)
│   └── go.mod              # Module definition
│
├── libs/                   # Client libraries for consuming Gaia
│   ├── go/                 # Go client library (crates.io compatible)
│   │   ├── client/         # Client implementation
│   │   ├── gaiatest/       # Test helpers
│   │   └── proto/          # Generated proto bindings
│   ├── js/                 # TypeScript/JavaScript client (npm package)
│   │   ├── src/            # Implementation (uses @grpc/proto-loader)
│   │   ├── examples/       # Usage examples
│   │   └── dist/           # Built output
│   └── rust/               # Rust async client (crates.io)
│       ├── src/            # Tokio + Tonic implementation
│       ├── examples/       # Usage examples
│       └── proto/          # Generated proto bindings
│
├── proto/                  # Protocol Buffer source files
│   ├── gaia.proto          # Admin + Client service definitions
│   └── gaia-client.proto   # Client-only API (for lib consumers)
│
├── deploy/                 # Deployment configurations
│   ├── docker/             # Docker Compose setup, Dockerfiles
│   ├── ansible/            # Ansible playbooks for production
│   └── systemd/            # systemd service unit files
│
├── documentation/          # Technical specifications
├── examples/               # Example configurations and policy templates
├── scripts/                # Build and utility scripts
└── .github/workflows/      # GitHub Actions CI/CD
    ├── ci.yml              # Test, lint, build pipeline
    └── release.yml         # Cross-platform builds, publish to crates.io/npm
```

## Directory Purposes

**`apps/gaia/` — Main Daemon Application**
- Purpose: Go application implementing the gRPC daemon, CLI, and TUI
- Contains: Business logic, gRPC handlers, encryption, persistence
- Key files:
  - `main.go` — entry point
  - `daemon/daemon.go` — core daemon lifecycle and state
  - `daemon/grpc_service.go` — gRPC RPC handler implementations
  - `cmd/root.go` — Cobra CLI root command

**`apps/gaia/daemon/` — Business Logic**
- Purpose: Implement secret/client/namespace/policy operations
- Files:
  - `daemon.go` — `Daemon` struct, DB initialization
  - `daemon_lifecycle.go` — Start, stop, unlock, lock flows
  - `daemon_secrets.go` — Secret CRUD operations
  - `daemon_clients.go` — Client registration and revocation
  - `admin_auth.go` — Authentication interceptor, policy enforcement
  - `daemon_crypto.go` — Internal encryption helpers
  - `revocation.go` — Certificate revocation logic

**`apps/gaia/cmd/` — CLI Commands**
- Purpose: Cobra command tree and user-facing operations
- Files (one per command group):
  - `daemon.go` — `gaia daemon start/stop/status/restart`
  - `secrets.go` — `gaia secrets add/get/delete/list/import/export`
  - `clients.go` — `gaia clients register/list/revoke`
  - `policy.go` — `gaia policy get/set/delete/list`
  - `certs.go` — `gaia certs generate/list/renew`
  - `init.go` — `gaia init` (first-run setup)
  - `setup.go` — `gaia setup` (interactive TUI setup)
  - `rotate.go` — `gaia rotate` (master password rotation)
  - `grpc_client.go` — Shared gRPC client setup (mTLS, pooling)

**`apps/gaia/tui/` — Terminal UI**
- Purpose: Bubbletea MVC-based interactive UI
- Files:
  - `model.go` — Main `Model` struct and `Update` dispatcher
  - `view.go` — View rendering
  - Feature-specific files (e.g., `policy.go`, `list_records.go`)
  - `styles.go` — lipgloss styling constants
  - `table/` — Reusable table component

**`apps/gaia/encrypt/` — Encryption & Key Derivation**
- Purpose: AES-256-GCM encryption, scrypt key derivation
- Files:
  - `encrypt.go` — `Encrypt()`, `Decrypt()` functions
  - `utils.go` — `DeriveKey()` (N=2^17, production), `DeriveKeyLegacy()` (N=2^15, unsafe dev), `ValidatePassword()` strength checking

**`apps/gaia/policy/` — Access Control**
- Purpose: Per-client JSON policy storage and enforcement
- Files:
  - `store.go` — `Store` struct, policy CRUD
  - Implements glob pattern matching for `client/namespace/secret` paths

**`apps/gaia/audit/` — Audit Logging**
- Purpose: Three audit backends: file, internal (BoltDB), webhook
- Files:
  - `logger.go` — `Logger` interface, backend selection
  - `file.go` — Append-only JSONL log file backend
  - `internal.go` — BoltDB-backed internal audit storage
  - `webhook.go` — HTTP POST to external endpoint
  - `redact.go` — Redaction helpers (mask secret values in logs)
  - `interceptor.go` — gRPC audit logging middleware

**`apps/gaia/certs/` — TLS Certificate Management**
- Purpose: CA initialization, certificate generation, renewal
- Files:
  - `ca.go` — Root CA cert/key generation
  - `server.go` — Server certificate generation
  - `client.go` — Client certificate generation and signing

**`apps/gaia/config/` — Configuration**
- Purpose: Load/parse YAML config, apply env var overrides, provide defaults
- Files:
  - `config.go` — `Config` struct, default values, OS-specific paths (Windows, macOS, Linux)

**`apps/gaia/log/` — Structured Logging**
- Purpose: slog-based logging with file rotation
- Files:
  - `log.go` — `Logger` setup, rotation configuration

**`apps/gaia/internal/` — Private Utilities**
- Must not be imported outside `apps/gaia`
- Subdirectories:
  - `errors/` — Typed error definitions (sentinel errors, error structs)
  - `grpcclient/` — gRPC dial helpers, TLS config, connection pooling
  - `secutil/` — `Wipe()` for zeroing sensitive byte slices
  - `validation/` — `ValidateName()`, `ValidateKey()` regex validators

**`libs/go/` — Go Client Library**
- Purpose: Library for Go applications to consume Gaia secrets
- Structure:
  - `client/` — Client implementation, `New()`, `GetSecret()`, `ListSecrets()`
  - `gaiatest/` — Test helpers (ephemeral in-memory Gaia for tests)
  - `proto/` — Generated proto bindings

**`libs/js/` — TypeScript/JavaScript Client**
- Purpose: npm package for Node.js/browser applications
- Structure:
  - `src/` — TypeScript implementation using `@grpc/proto-loader` (dynamic proto loading)
  - `package.json` — npm metadata
  - `examples/` — Usage examples
  - `dist/` — Built output

**`libs/rust/` — Rust Client**
- Purpose: crates.io package for Rust applications
- Structure:
  - `src/` — Tokio + Tonic async implementation
  - `Cargo.toml` — crate metadata
  - `examples/` — Usage examples

**`proto/` — Protobuf Definitions**
- Purpose: gRPC service and message definitions (source of truth)
- Files:
  - `gaia.proto` — Full Admin + Client services
  - `gaia-client.proto` — Client-only API (for external lib consumers)
- Do not edit generated files in `apps/gaia/proto/` or `libs/*/proto/` — regenerate via `make protoc`

**`deploy/docker/` — Docker Deployment**
- Purpose: Docker Compose setup and Containerfiles
- Contents:
  - `docker-compose.yml` — Multi-container stack
  - `Dockerfile*` — Container images (base, daemon, devtools)
  - README with certificate volume setup

**`deploy/ansible/` — Ansible Playbooks**
- Purpose: Production deployment automation
- Structure:
  - `playbooks/` — Main playbook files
  - `roles/gaia/` — Gaia-specific role (tasks, templates, vars)
  - `inventories/staging/` and `/production/` — Environment-specific inventories

**`deploy/systemd/` — systemd Integration**
- Purpose: systemd service unit files
- Files:
  - `gaia.service` — systemd unit definition (start/stop behavior, logging)

## Key File Locations

**Entry Points:**
- `apps/gaia/main.go` — Binary entry point (delegates to `cmd.Execute()`)
- `apps/gaia/cmd/root.go` — Cobra root command (flag parsing, subcommand dispatch)

**Configuration:**
- `gaia-config.template.yaml` — Configuration template with all options documented

**Core Logic:**
- `apps/gaia/daemon/daemon.go` — `Daemon` struct definition and initialization
- `apps/gaia/daemon/daemon_lifecycle.go` — `Start()`, `Stop()`, unlock/lock flows
- `apps/gaia/daemon/daemon_secrets.go` — Secret operations (add, get, delete, list)
- `apps/gaia/daemon/grpc_service.go` — gRPC RPC handler implementations

**Authentication & Authorization:**
- `apps/gaia/daemon/admin_auth.go` — Auth interceptor, policy enforcement

**Encryption:**
- `apps/gaia/encrypt/encrypt.go` — AES-256-GCM encrypt/decrypt
- `apps/gaia/encrypt/utils.go` — scrypt key derivation, passphrase validation

**Protocols:**
- `proto/gaia.proto` — Service definitions (Admin, Client)

**Testing:**
- `apps/gaia/daemon/daemon_test.go` — Daemon unit tests (in-memory BoltDB)
- `apps/gaia/encrypt/encrypt_test.go` — Encryption tests
- `libs/go/client/client_test.go` — Go client tests
- `libs/js/src/*.test.ts` — TypeScript/JavaScript tests

## Naming Conventions

**Files:**
- Go source: `snake_case.go` (e.g., `daemon_lifecycle.go`, `grpc_service.go`)
- Test files: `*_test.go` (e.g., `daemon_test.go`)
- Proto: `*.proto` (e.g., `gaia.proto`)
- Config: `*.yaml` or `*.yml` (e.g., `gaia-config.template.yaml`)
- Dockerfiles: `Dockerfile*` (e.g., `Dockerfile.daemon`)
- Ansible: `*.yml` (playbooks, roles)

**Directories:**
- Package names (Go): `lowercase`, no hyphens (e.g., `daemon`, `encrypt`, `internal`)
- Command groups: lowercase (e.g., `cmd/daemon.go` for daemon-related commands)
- Deployed artifacts: lowercase with hyphens where appropriate (e.g., `gaia-daemon`, `gaia-client`)

**Go Packages:**
- Private packages in `internal/` (e.g., `github.com/stain-win/gaia/apps/gaia/internal/errors`)
- Public packages in root (e.g., `github.com/stain-win/gaia/apps/gaia/daemon`)

**Protobuf Messages:**
- PascalCase (e.g., `AddSecretRequest`, `GetSecretResponse`)

**gRPC RPC Methods:**
- PascalCase (e.g., `AddSecret`, `GetSecret`, `ListSecrets`)

## Where to Add New Code

**New CLI Command (e.g., `gaia new-thing`):**
- Create or extend file in `apps/gaia/cmd/new_thing.go`
- Define Cobra `Command` with `RunE` function
- Call daemon via gRPC using `grpc_client.go` helpers
- Register command in parent command's `init()` or `AddCommand()` call
- Pattern: `cmd/secrets.go` for reference

**New Daemon Operation (e.g., `Daemon.DoSomething()`):**
- Add method to `apps/gaia/daemon/daemon.go` or create new file `daemon_something.go`
- Follow existing error handling with typed errors from `internal/errors/`
- Add corresponding gRPC handler in `daemon/grpc_service.go`
- Validate inputs at handler level using `internal/validation`
- Example: `daemon_secrets.go:AddSecret()` → `grpc_service.go:gaiaAdminServer.AddSecret()`

**New gRPC Service:**
1. Edit `proto/gaia.proto` (or `proto/gaia-client.proto` for client-facing changes)
2. Run `make protoc` to regenerate `apps/gaia/proto/*.pb.go`
3. Implement RPC methods in new server struct in `daemon/grpc_service.go`
4. Register server in `daemon_lifecycle.go:Start()` where other servers are registered
5. Optionally add CLI command in `cmd/` to expose the functionality

**New TUI Screen:**
- Create file under `apps/gaia/tui/` (e.g., `tui/my_feature.go`)
- Define message types and sub-model struct
- Add message handling in `tui/model.go:Update()` switch statement
- Render via `tui/view.go` or dedicated `View()` method
- Style with lipgloss constants from `tui/styles.go`
- Example: `tui/policy.go` for reference

**New Audit Backend:**
- Create file in `apps/gaia/audit/` (e.g., `audit/new_backend.go`)
- Implement `AuditLogger` interface methods
- Register in `daemon_lifecycle.go:initAuditLogger()` by type string
- Configuration added to `config/config.go:AuditBackendConfig`

**New Encryption/Key Derivation Feature:**
- Add to `apps/gaia/encrypt/encrypt.go` or `encrypt/utils.go`
- Always provide both encrypt and decrypt functions
- Always call `secutil.WipeBytes()` on sensitive buffers in a deferred statement
- Add unit tests in `encrypt/*_test.go`
- Example: `encrypt/encrypt.go:Encrypt()` and `Decrypt()` pattern

**New Validation Rule:**
- Add regex pattern and function to `apps/gaia/internal/validation/validation.go`
- Call validators at gRPC handler entry point (e.g., `grpc_service.go:AddSecret()`)
- Example: `ValidateName()`, `ValidateKey()` patterns

**New Error Type:**
- Define sentinel errors or error struct in `apps/gaia/internal/errors/errors.go`
- Map to gRPC status code in `grpc_service.go:mapErrorToGRPCStatus()`
- Example: `ErrSecretNotFound`, `ErrDaemonLocked` patterns

**Utilities (Shared across packages):**
- If private to daemon: `apps/gaia/internal/`
- If exported (for client libs): `apps/gaia/` root or dedicated package
- Example: `grpcclient/` helpers for mTLS setup

## Special Directories

**`apps/gaia/proto/` — Generated Protobuf**
- Purpose: Generated Go code from `proto/*.proto` files
- Generated: Yes (via `make protoc` → `protoc` compiler)
- Committed: Yes (to git, so builds don't require protoc)
- Do NOT edit: Files are auto-generated; edit `proto/*.proto` instead

**`apps/gaia/gaia-dev/` — Unsafe Dev Mode Directory**
- Purpose: Local development data store (database, certs, logs)
- Generated: Yes (created by `gaia start --unsafe --dir ./gaia-dev`)
- Committed: No (ignored in `.gitignore`)
- Special: This directory is for local development only and contains unencrypted configuration and database files

**`bin/` — Build Artifacts**
- Purpose: Compiled binaries and cross-build outputs
- Generated: Yes (via `make build` or `make cross-build`)
- Committed: No (ignored in `.gitignore`)

**`libs/*/node_modules/`, `libs/*/target/`, `apps/gaia/build/`**
- Purpose: Dependency and build outputs
- Generated: Yes (via package manager: `npm install`, `cargo build`)
- Committed: No (ignored in `.gitignore`)

---

*Structure analysis: 2026-08-08*
