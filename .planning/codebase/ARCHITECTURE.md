<!-- refreshed: 2026-08-08 -->
# Architecture

**Analysis Date:** 2026-08-08

## System Overview

Gaia follows a **client-daemon** architecture with three layers: CLI/TUI clients, a gRPC daemon, and a persistent encrypted database.

```text
┌──────────────────────────────────────────────────────────────┐
│                 CLI / TUI Clients                             │
│    `apps/gaia/cmd/` `apps/gaia/tui/`                         │
│         (Cobra commands, Bubbletea MVC)                       │
└────────────────────┬─────────────────────────────────────────┘
                     │ mTLS gRPC
                     ▼
┌──────────────────────────────────────────────────────────────┐
│              Daemon (gRPC Server)                             │
│  `apps/gaia/daemon/daemon.go` + `grpc_service.go`            │
│  ├─ GaiaAdmin service (admin-only, full CRUD)                │
│  └─ GaiaClient service (application clients, read-only)      │
│                                                              │
│  Authentication & Authorization Layer                        │
│  `daemon/admin_auth.go` — interceptor chains, policy check   │
└────────────────────┬─────────────────────────────────────────┘
                     │ Encryption + Storage
                     ▼
┌──────────────────────────────────────────────────────────────┐
│    Encrypted Persistent Store                                │
│  BoltDB + AES-256-GCM (`apps/gaia/encrypt/`)                │
│  Audit logging backends (`apps/gaia/audit/`)                │
│  Certificate CA (`apps/gaia/certs/`)                        │
└──────────────────────────────────────────────────────────────┘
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

**Overall:** Layered monolithic daemon with clear separation between CLI/TUI frontends, gRPC RPC handlers, daemon business logic, and encrypted storage.

**Key Characteristics:**
- **Stateful daemon** — runs as a long-lived process; CLI/TUI communicate via mTLS gRPC.
- **Locked-by-default** — starts locked; `gaia unlock <passphrase>` decrypts the master key into memory.
- **Policy-driven access** — each client (registered via daemon) has a JSON policy file controlling which secrets it can read/write/delete per namespace.
- **Audit-first** — all operations logged to file, internal BoltDB, or webhook (configurable).
- **No plaintext secrets in config** — all data encrypted at rest; configuration is YAML with paths and settings only.

## Layers

### **Layer 1: CLI/TUI (User Interface)**

**Purpose:** Present user-facing commands and interactive UI for daemon management.

**Location:** `apps/gaia/cmd/` (Cobra), `apps/gaia/tui/` (Bubbletea)

**Contains:**
- Cobra command definitions (daemon, secrets, clients, policy, certs, rotate, etc.)
- gRPC client setup (`cmd/grpc_client.go`)
- TUI views, models, and message types

**Depends on:**
- gRPC generated protobuf bindings (`proto/*.pb.go`)
- Daemon via mTLS (not direct library import)
- Config loader for defaults

**Used by:**
- End user invoking `gaia` CLI or interactive setup (`gaia setup`)

### **Layer 2: gRPC API & Authentication**

**Purpose:** Expose RPC endpoints with mTLS authentication and policy authorization.

**Location:** `apps/gaia/daemon/grpc_service.go`, `daemon/admin_auth.go`

**Contains:**
- `gaiaAdminServer` struct implementing `GaiaAdmin` service
- `gaiaClientServer` struct implementing `GaiaClient` service
- Unary and stream interceptors for audit + auth
- Error mapping to gRPC status codes
- TLS credential loading and server setup

**Depends on:**
- Daemon (has access to db, secrets, clients, policies)
- Protobuf service definitions (`proto/gaia.proto`)
- Audit logger, policy store

**Used by:**
- CLI/TUI clients connecting over TCP
- External application clients (Go, Rust, JavaScript libraries)

### **Layer 3: Daemon Business Logic**

**Purpose:** Implement secret, client, namespace, and policy operations; manage encryption state.

**Location:** `apps/gaia/daemon/`

**Files & Their Roles:**
- `daemon.go` — `Daemon` struct, initialization, status tracking, DB lifecycle
- `daemon_lifecycle.go` — `Start()`, `Stop()`, `Restart()`, unlocking, locking
- `daemon_secrets.go` — `AddSecret()`, `GetSecret()`, `DeleteSecret()`, `ListSecrets()`
- `daemon_clients.go` — `RegisterClient()`, `RevokeClient()`, `ListClients()`, cert generation
- `admin_auth.go` — auth interceptor, policy enforcement, rate limiting, client cert extraction
- `daemon_crypto.go` — internal encryption helpers

**Depends on:**
- BoltDB for persistence
- Encryption layer (scrypt + AES-256-GCM)
- Policy store for access control
- Audit logger for recording events
- Certificate CA for issuing client certs

**Used by:**
- gRPC service handlers (call daemon methods directly)
- Lifecycle commands (daemon start/stop)

### **Layer 4: Encryption & Key Management**

**Purpose:** Encrypt/decrypt secrets at rest; derive keys from passphrases; manage master key lifecycle.

**Location:** `apps/gaia/encrypt/`

**Contains:**
- `encrypt.go` — `Encrypt()`, `Decrypt()` using AES-256-GCM
- `utils.go` — `DeriveKey()` (N=2^17, production), `DeriveKeyLegacy()` (N=2^15, unsafe dev mode), passphrase validation

**Depends on:**
- `internal/secutil` for memory wiping
- `internal/validation` for passphrase strength checks

**Used by:**
- Daemon during initialization and unlock
- Secret CRUD operations

**Data Flow:**
1. User provides passphrase to `gaia unlock`
2. Daemon reads salt from DB metadata
3. `DeriveKey(passphrase, salt)` → 32-byte master key
4. Master key compared against stored hash (via argon2 or HMAC); if match, stored in memory
5. All subsequent secret operations use in-memory key

### **Layer 5: Persistent Storage**

**Purpose:** Store encrypted secrets, clients, policies, audit logs.

**Location:** BoltDB file at `Daemon.config.Daemon.DBFile`

**Contains:**
- `secrets` bucket — encrypted key-value pairs (composite keys: `clientID\x00namespace\x00secretID`)
- `clients` bucket — registered client metadata (ID, name, status, timestamp)
- `policies` bucket — per-client JSON policies
- `audit` bucket (optional) — audit log entries (internal backend only)
- Metadata keys (`gaia:internal:...`) for salt, key hash, unsafe mode flag, derivation version

**Accessed by:**
- `daemon.go` methods (AddSecret, GetSecret, etc.) via `bbolt.DB`

## Data Flow

### **Primary Request Path: Client Gets a Secret**

1. **Client mTLS connection** — application connects with cert issued by Gaia CA
   - Daemon extracts client CN from cert (`getClientIdentity()` in `grpc_service.go`)
   
2. **Audit interceptor** — logs the incoming call before any other processing
   - `audit.NewInterceptor().UnaryServerInterceptor()` at `daemon_lifecycle.go:107`

3. **Auth interceptor** — validates client is not revoked, optionally checks policy
   - `d.authUnaryInterceptor()` in `admin_auth.go`
   - Extracts `clientName` from mTLS cert; looks up client record in DB
   - Calls `d.policyStore.Allows(clientName, "read", "namespace/secret")` if policy is set
   
4. **Handler execution** — `gaiaClientServer.GetSecret(ctx, req)` in `grpc_service.go:145`
   - Calls `d.GetSecret(namespace, key)` in `daemon_secrets.go`
   - Looks up encrypted secret in BoltDB
   - Calls `encrypt.Decrypt(ciphertext, d.key)` using in-memory master key
   - Returns plaintext secret in response
   
5. **Response & audit** — secret returned to client; audit logger records response

**State Management:**
- Master key (`d.key`) lives in daemon process memory after unlock
- All other state read from DB on each request (secrets, clients, policies)
- `dbLock` (sync.RWMutex) protects concurrent DB access
- `isLocked` flag checked at start of every secret operation

### **Secondary Flow: Admin Adds a Secret**

1. **Admin mTLS cert** — CLI/TUI connects with admin cert (marked with OU "gaia-admin" or CN in config list)
2. **Auth interceptor** — checks admin marker; admin calls bypass policy checks
3. **Handler** — `gaiaAdminServer.AddSecret(ctx, req)` in `grpc_service.go:103`
4. **Validation** — `validation.ValidateName(clientName, namespace)`, `validation.ValidateKey(id)` in `internal/validation`
5. **Storage** — `d.AddSecret()` in `daemon_secrets.go` encrypts and stores
6. **Audit** — operation logged with client name, namespace, key ID (value redacted)

### **Unlock Flow**

1. User runs `gaia unlock <passphrase>` (CLI) or enters passphrase in TUI
2. CLI calls `daemon.Unlock(UnlockRequest{Passphrase: "..."})`
3. Daemon handler checks rate limit (`unlockLock`, `maxUnlockAttempts`, `unlockLockoutTime`)
4. Reads salt from DB metadata bucket
5. `encrypt.DeriveKey(passphrase, salt)` → candidate key
6. Compares derived key against stored hash; if match:
   - Stores key in `d.key` (memory)
   - Sets `d.isLocked = false`
   - Audit logs successful unlock
7. If mismatch, increments attempt counter; logs failed attempt; may block for lockout duration

## Key Abstractions

**Secret Storage Model:**
- **Namespace** — logical grouping of secrets (e.g., "prod", "staging", "common")
- **Record (secret)** — single key-value pair identified by `clientName + namespace + secretID`
- **Composite key** — `clientID\x00namespace\x00secretID` (null-byte delimited for DB storage)

**Client Identity:**
- Extracted from mTLS certificate Common Name (`TLSInfo.State.PeerCertificates[0].Subject.CommonName`)
- Used to look up client record in `clients` bucket
- Serves as the basis for policy lookups

**Policy (per-client ACL):**
- JSON file stored in `policies` bucket under client name
- Paths are glob patterns: `namespace/secretID` or `*/secretID` or `namespace/*`
- Capabilities: `read`, `write`, `delete`, `list`

**Daemon Status:**
- `"starting"` — initializing gRPC server
- `"running"` — listening for connections
- `"stopped"` — not running
- Combined with lock state: `daemon.Status()` returns `"locked"` or `"unlocked"` when running

## Entry Points

**`apps/gaia/main.go`**
- Location: `apps/gaia/main.go:1-9`
- Triggers: User runs `gaia` binary
- Responsibilities: Single-line entry; delegates to `cmd.Execute()`

**`apps/gaia/cmd/root.go` (Cobra root command)**
- Location: Cobra command tree initialization
- Triggers: Each CLI invocation
- Responsibilities: Parse flags, dispatch to subcommand (daemon, secrets, clients, etc.)

**`apps/gaia/cmd/daemon.go` (daemon command group)**
- Location: `apps/gaia/cmd/daemon.go:30-100+`
- Triggers: `gaia daemon start`, `gaia daemon stop`, etc.
- Responsibilities: Handle --unsafe, --dir, --ephemeral flags; create Daemon instance; call `Daemon.Start()`

**`apps/gaia/daemon/daemon_lifecycle.go` (Daemon.Start)**
- Location: `apps/gaia/daemon/daemon_lifecycle.go:29-179`
- Triggers: Daemon startup
- Responsibilities: Load TLS creds, open/init DB, register gRPC services, listen for connections

**Client CLI entry points** (in `cmd/`)
- `secrets.go` — `gaia secrets add/get/delete/list/import/export`
- `clients.go` — `gaia clients register/list/revoke`
- `policy.go` — `gaia policy get/set/delete/list`
- `certs.go` — `gaia certs generate/list/renew`
- `init.go` — `gaia init` (first-run setup)
- `rotate.go` — `gaia rotate` (password rotation)

Each command file:
1. Defines Cobra `Command` structs with `RunE` functions
2. Calls `grpc_client.go` helpers to connect to daemon
3. Invokes gRPC RPC methods
4. Formats and prints results

## Architectural Constraints

- **Threading:** Single gRPC server goroutine per daemon (no worker pools). Concurrent requests handled by gRPC's built-in goroutine-per-request model.
- **Global state:** `Daemon` struct holds mutable state: `key` (master key in memory), `isLocked`, `db` connection, `server`. All guarded by `dbLock` (RWMutex) for DB access.
- **Circular imports:** None detected. Clear dependency hierarchy: CLI → gRPC → Daemon → Crypto/Storage.
- **Memory of secrets:** Master key wiped after stop; individual secret operations use `secutil.WipeBytes()` to zero sensitive buffers immediately after use.
- **Database locks:** `dbLock` is held during DB operations; generally brief. No deadlock patterns observed due to single-threaded daemon model.
- **Timeout enforcement:** gRPC keepalive policy at server layer; individual operation timeouts configurable via `config.Daemon.Timeout`.

## Anti-Patterns

### **Direct Secret Storage in Memory**

**What happens:** Secrets are encrypted/decrypted on demand but never cached in daemon memory.

**Why it's wrong:** Even though the master key is in memory (necessary for performance), storing plaintext secrets in memory increases the attack surface if the daemon process is compromised.

**Do this instead:** Always encrypt at rest in DB; decrypt only in the handler's local scope; `defer secutil.WipeBytes()` the plaintext immediately (`daemon/daemon_secrets.go:GetSecret` pattern).

### **Skipping Validation on Admin Calls**

**What happens:** Some admin handlers skip per-secret validation to speed up processing.

**Why it's wrong:** Could allow malformed or reserved secret IDs to be stored, breaking client assumptions about what secrets are accessible.

**Do this instead:** All secret IDs, namespaces, and client names validated at the gRPC handler entry point (`grpc_service.go:108-116`), before any daemon method is called.

### **Logging Plaintext Secret Values**

**What happens:** Audit logs could accidentally include secret contents in error messages or debug output.

**Why it's wrong:** Breaks the security guarantee that plaintext secrets never reach disk (even the audit log is encrypted or restricted).

**Do this instead:** Use audit redaction helpers (`audit/redact.go`) to mask secret values in all logged output. When returning errors, never include the secret value itself.

## Error Handling

**Strategy:** Typed errors (defined in `internal/errors/`) mapped to gRPC status codes at the handler layer.

**Patterns:**
- Domain errors (e.g., `ErrSecretNotFound`, `ErrDaemonLocked`, `ErrInvalidPassphrase`) defined as sentinel values in `internal/errors/errors.go`
- Handler layer catches errors and calls `mapErrorToGRPCStatus(err)` to convert to gRPC status code before response
- CLI layer parses status code and prints user-friendly message
- Audit layer logs the error condition (without exposing internals)

**Examples:**
- `ErrSecretNotFound` → `codes.NotFound`
- `ErrDaemonLocked` → `codes.FailedPrecondition`
- `ErrInvalidPassphrase` → `codes.Unauthenticated` (rate-limited unlock attempts)
- `ErrPermissionDenied` (from policy check) → `codes.PermissionDenied`

## Cross-Cutting Concerns

**Logging:** slog-based structured logging via `log/log.go` with rotation.
- All daemon startup/shutdown, errors, and warnings logged
- Accessed globally via `gaialog.Get()`

**Validation:** Regex-based name/key validation in `internal/validation/`.
- Enforces lowercase letters, digits, hyphens, underscores only
- Applied to: client names, namespaces, secret IDs

**Authentication:** mTLS certificate extraction in gRPC context.
- `getClientIdentity(ctx)` extracts CN from peer cert
- Checked at handler entry point for client calls
- Admin detection via OU marker or CN in config list

**Authorization (Policy):** `policy.Store` reads/enforces per-client rules.
- Path-based glob matching (e.g., `staging/*` → all secrets in staging namespace)
- Capability-based: `read`, `write`, `delete`, `list`
- Checked before secret operations in `admin_auth.go`

---

*Architecture analysis: 2026-08-08*
