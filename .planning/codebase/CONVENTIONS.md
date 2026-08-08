# Coding Conventions

**Analysis Date:** 2026-08-08

## Naming Patterns

**Files:**
- Go source files: lowercase with underscores (`daemon.go`, `grpc_service.go`, `utils_test.go`)
- Test files: `*_test.go` suffix (e.g., `daemon_test.go`)
- Configuration files: descriptive lowercase with hyphens or underscores (`gaia-config.template.yaml`)

**Functions:**
- Exported: PascalCase (`GetSecret`, `AddClient`, `UnlockDB`)
- Unexported: camelCase (`setupTestDaemon`, `createDummyCerts`, `configureUnsafeMode`)
- Test functions: `TestFunctionName_Scenario` (e.g., `TestUnlockDB_InvalidPassphrase`, `TestRotatePassword_Success`)

**Variables and constants:**
- Variables: camelCase (`tmpDir`, `grpcPort`, `isLocked`)
- Constants: UPPER_CASE or PascalCase (`metaPrefix`, `maxUnlockAttempts`, `StatusRunning`, `commonNamespace`)
- Package-level vars with underscore suffix for unexported globals: `nullByte := []byte{0x00}`, `logLevel = &slog.LevelVar{}`

**Types:**
- Exported structs: PascalCase (`Client`, `Daemon`, `Policy`, `PolicyRule`)
- Receiver variables: Short abbreviations (`d *Daemon`, `s *Store`, `cfg *config.Config`)

**Interfaces:**
- Convention: end with "er" for action-oriented interfaces (`Logger`, `AuditLogger` in `audit` package)

**Package aliases:**
- Import local packages with descriptive aliases for clarity:
  - `pb "github.com/stain-win/gaia/apps/gaia/proto"` (protobuf types)
  - `gaialog "github.com/stain-win/gaia/apps/gaia/log"` (logging)
  - `gaiaerrors "github.com/stain-win/gaia/apps/gaia/internal/errors"` (errors package)

## Code Style

**Formatting:**
- Standard Go formatting via `gofmt` (enforced; no tool config)
- Line width: idiomatic Go (~80 chars, not strict)
- Indentation: tab characters (Go standard)

**Linting:**
- Tool: `golangci-lint` v2
- Config: `apps/gaia/.golangci.yml`
- Key rules enforced:
  - Error checking: `errcheck` (enabled; tests are exempted per `.golangci.yml`)
  - Unused code: `unused`
  - Static analysis: `staticcheck` (real bugs only; style checks `-ST*` and quickfixes `-QF*` are disabled)
  - `go vet` checks

**Error return patterns:**
- Always use `fmt.Errorf("context: %w", err)` for wrapping errors, never discard errors
- Pattern example (from `cmd/daemon.go`):
  ```go
  if ephemeralMode && !unsafeMode {
      return fmt.Errorf("--ephemeral requires --unsafe; ephemeral mode is for local development only")
  }
  ```

## Import Organization

**Order (required):**
1. Standard library (`import ... "fmt"`, `"os"`, `"sync"`)
2. Third-party packages (`"github.com/spf13/cobra"`, `"go.etcd.io/bbolt"`)
3. Local/internal packages (`"github.com/stain-win/gaia/apps/gaia/config"`)

**Typical example (from `daemon.go`):**
```go
import (
    "bytes"
    "crypto/rsa"
    "fmt"
    "os"
    
    "github.com/spf13/cobra"
    "go.etcd.io/bbolt"
    
    "github.com/stain-win/gaia/apps/gaia/audit"
    "github.com/stain-win/gaia/apps/gaia/config"
    pb "github.com/stain-win/gaia/apps/gaia/proto"
)
```

**Path aliases:**
- Aliases are used for clarity:
  - Proto types: `pb "...proto"`
  - Internal packages with full paths for disambiguation: `gaiaerrors "...errors"`, `gaialog "...log"`

## Error Handling

**Patterns:**
- Use sentinel errors (defined in `internal/errors/errors.go`) for common conditions that need `errors.Is()` checking
- Example sentinel errors: `ErrDaemonLocked`, `ErrInvalidPassphrase`, `ErrPermissionDenied`, `ErrSecretNotFound`
- Use custom error types for domain-specific errors:
  - `ValidationError` — validation failures with field, value, message
  - `StorageError` — database operation failures with op, bucket, key, message, wrapped error
  - `AuthError` — authentication/authorization failures with client, message, wrapped error
  - `CryptoError` — encryption/decryption failures with op, message, wrapped error

**Custom error type example** (from `internal/errors/errors.go`):
```go
type ValidationError struct {
    Field   string
    Value   string
    Message string
}

func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation failed for %s: %s", e.Field, e.Message)
}
```

**Error checking in functions:**
```go
if err != nil {
    t.Fatalf("Failed to initialize database: %v", err)
}
```

**Error wrapping with context:**
```go
if name == "common" {
    return fmt.Errorf("%w: 'common' is a reserved client name", gaiaerrors.ErrReservedName)
}
```

## Logging

**Framework:** `log/slog` (Go standard library) with JSON output for production

**Logger acquisition:**
- Access via `gaialog.Get()` returns configured `*slog.Logger`
- Lazy initialization: first call auto-creates sensible defaults (console text handler, INFO level)

**Logging patterns** (from `cmd/daemon.go`):
```go
gaialog.Get().Warn("daemon running in UNSAFE LOCAL DEV MODE",
    "dir", cfg.UnsafeDir,
    "mode", "unsafe",
)
gaialog.Get().Info("initialization complete", "version", version, "commit", gitCommit)
```

**Structured logging:**
- Key-value pairs passed as alternating args: `logger.Info("message", "key1", value1, "key2", value2)`
- Levels: Debug, Info, Warn, Error (defined in `log/level.go`)

**Redaction:**
- Secrets are never logged; audit logging has redaction layer (see `audit/redact.go`)

## Comments

**When to comment:**
- Document exported functions, types, and package declarations with package-level comments
- Include rationale for non-obvious logic (e.g., why a value is chosen, what constraint it satisfies)
- DO NOT comment obvious code (e.g., `x := x + 1 // increment x`)

**Format:**
- Package documentation: `// Package <name> <description>` (starts at package line)
- Function documentation: `// <FunctionName> <verb phrase describing what it does>` (line before function)
- Example (from `daemon.go`):
  ```go
  // Package daemon implements the core Gaia daemon server.
  // It manages the gRPC server, BoltDB database, encryption state, and provides
  // the main API for secret management, client registration, and daemon lifecycle.
  package daemon
  
  // Daemon represents the state of the Gaia daemon.
  type Daemon struct { ... }
  
  // setupTestDaemon creates and initializes a test daemon with the given passphrase, ready for use.
  func setupTestDaemon(t *testing.T, passphrase string) *Daemon { ... }
  ```

**No JSDoc-style comments:**
- Go uses comment lines immediately preceding declarations, not block comments with special prefixes

## Function Design

**Size:** Prefer small, focused functions (~20-40 lines typical); larger functions should be broken into helper functions

**Parameters:**
- Limit to 3-4 parameters; if more needed, use a struct to bundle related params
- Example (from policy package):
  ```go
  func CheckPermission(tt.clientName string, tt.path string, tt.capability Capability) error { ... }
  ```

**Return values:**
- Prefer named return values for clarity when returning multiple values
- Always return error as last value when present: `(result T, err error)` not `(err error, result T)`
- Example (from daemon):
  ```go
  func (d *Daemon) RotatePassword(oldPass, newPass string) (rotated int, backupPath string, err error) { ... }
  ```

**Error returns:**
- Go uses error returns, not exceptions; always check and wrap errors with context

## Module Design

**Exports:**
- Only export (capitalize) what is part of the public API
- Internal packages are in `internal/` and must not be imported outside their module

**Barrel files:**
- Not used in this codebase; each package has discrete files for concerns

**Package organization:**
- Each package has a focused responsibility:
  - `daemon/` — core daemon lifecycle and CRUD
  - `cmd/` — Cobra CLI commands
  - `tui/` — Bubbletea terminal UI
  - `encrypt/` — encryption/key derivation
  - `policy/` — authorization rules
  - `internal/errors/` — typed error definitions
  - `internal/validation/` — input validation rules

## TypeScript/JavaScript Conventions

**Formatting and linting:**
- ESLint config: `libs/js/.eslintrc.js`
- Parser: `@typescript-eslint/parser`
- Base extends: `eslint:recommended` + `plugin:@typescript-eslint/recommended`
- Key rules:
  - `@typescript-eslint/no-explicit-any`: warn (discourage `any` types)
  - `@typescript-eslint/no-unused-vars`: error (with `argsIgnorePattern: '^_'` for intentionally unused params)
  - `@typescript-eslint/explicit-function-return-type`: off (allow inference)

**Naming:**
- Files: lowercase with hyphens or dots (`client.ts`, `client.test.ts`, `gaiatest.ts`)
- Functions/methods: camelCase (`getSecret`, `listSecrets`, `connect`)
- Types/interfaces: PascalCase (`GaiaClient`, `GaiaClientConfig`, `Namespace`)
- Constants: UPPER_CASE or PascalCase as appropriate

**Imports:**
- Organize same as Go: stdlib-like, third-party, local
- Example (from `client.ts`):
  ```typescript
  import * as grpc from "@grpc/grpc-js";
  import * as protoLoader from "@grpc/proto-loader";
  import * as fs from "fs";
  import * as path from "path";
  ```

---

*Convention analysis: 2026-08-08*
