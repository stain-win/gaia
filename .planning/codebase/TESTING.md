# Testing Patterns

**Analysis Date:** 2026-08-08

## Test Framework

**Go:**
- Runner: Standard library `testing` package (no external framework)
- Config: None required; tests are co-located with source files
- Run commands:
  ```bash
  make test                          # Run all Go tests (from root)
  cd apps/gaia && go test ./...      # Run tests in current working directory
  cd apps/gaia && go test -race ./...    # Run with race detector
  cd apps/gaia && go test ./daemon/... -v  # Single package with verbose output
  ```

**JavaScript/TypeScript:**
- Runner: Jest v29
- Config: `libs/js/jest.config.js` (auto-discovered)
- Run commands:
  ```bash
  cd libs/js && npm test             # Run tests once
  cd libs/js && npm test -- --watch  # Watch mode
  cd libs/js && npm test -- --coverage  # Coverage report
  ```

## Test File Organization

**Location:**
- Go: co-located with source (`daemon.go` → `daemon_test.go` in same directory)
- JS/TS: co-located with source (`client.ts` → `client.test.ts` in same directory)

**Naming:**
- Go: `*_test.go` suffix (e.g., `daemon_test.go`, `policy_test.go`, `encrypt_test.go`)
- JS: `*.test.ts` or `*.spec.ts` (e.g., `client.test.ts`)

**Directory structure** (Go):
```
apps/gaia/
├── daemon/
│   ├── daemon.go
│   ├── daemon_test.go
│   ├── grpc_service.go
│   └── ... (other source files)
├── encrypt/
│   ├── encrypt.go
│   ├── encrypt_test.go
│   ├── utils.go
│   └── utils_test.go
└── ... (other packages)
```

## Test Structure

**Go test suite organization** (from `daemon_test.go`):
```go
package daemon

import (
    "testing"
    "path/filepath"
    
    "github.com/stain-win/gaia/apps/gaia/config"
)

// TestFunctionName_Scenario — descriptive test name with scenario
func TestUnlockDB_InvalidPassphrase(t *testing.T) {
    // Arrange: Set up test fixtures
    tmpDir := t.TempDir()
    dbPath := filepath.Join(tmpDir, "test_gaia.db")
    cfg := config.NewDefaultConfig()
    cfg.Daemon.DBFile = dbPath
    d := NewDaemon(cfg)
    
    // Act: Perform the operation
    err := d.UnlockDB("wrong-passphrase")
    
    // Assert: Check the result
    if err == nil {
        t.Fatal("Expected error when unlocking with wrong passphrase, got nil")
    }
    if err.Error() != "invalid passphrase" {
        t.Errorf("Expected 'invalid passphrase' error, got: %v", err)
    }
    if !d.isLocked {
        t.Error("Expected daemon to remain locked after failed unlock")
    }
}
```

**Patterns:**
- Arrange-Act-Assert structure (setup → execute → verify)
- Use `t.Helper()` in helper functions to mark them as test support code
- Use `t.Fatalf()` for setup failures (stops test immediately)
- Use `t.Errorf()` for assertion failures (records error but continues test)
- Use `t.Error()` for simple failure messages without formatting

**TypeScript test suite** (from `client.test.ts`):
```typescript
import { GaiaClient } from './client';
import * as grpc from '@grpc/grpc-js';
jest.mock('@grpc/grpc-js');
jest.mock('@grpc/proto-loader');

describe('GaiaClient', () => {
    let client: GaiaClient;
    let mockGrpcClient: MockGrpcClient;
    
    beforeEach(async () => {
        // Setup
        mockGrpcClient = { /* mock implementation */ };
        client = new GaiaClient({ address: 'localhost:50051', insecure: true });
        await client.connect();
    });
    
    afterEach(async () => {
        // Cleanup
        await client.close();
    });
    
    test('getSecret success', async () => {
        const mockResponse = { id: 'test-id', value: 'test-value' };
        mockGrpcClient.GetSecret.mockImplementation((_req, callback) => {
            callback(null, mockResponse);
        });
        
        const result = await client.getSecret('test-ns', 'test-id');
        expect(result).toBe('test-value');
    });
});
```

## Test Patterns

### Table-Driven Tests

**When to use:** Multiple input variants testing the same function behavior

**Pattern** (from `policy_test.go`):
```go
func TestCheckPermission(t *testing.T) {
    db, cleanup := setupTestDB(t)
    defer cleanup()
    
    store, _ := NewStore(db)
    // ... setup policies ...
    
    tests := []struct {
        name       string
        clientName string
        path       string
        capability Capability
        wantErr    bool
    }{
        {
            name:       "allowed read on common",
            clientName: "test-client",
            path:       "common/production/db_url",
            capability: CapabilityRead,
            wantErr:    false,
        },
        {
            name:       "denied write on common",
            clientName: "test-client",
            path:       "common/production/db_url",
            capability: CapabilityWrite,
            wantErr:    true,
        },
        // ... more test cases ...
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := store.CheckPermission(tt.clientName, tt.path, tt.capability)
            if (err != nil) != tt.wantErr {
                t.Errorf("CheckPermission() error = %v, wantErr %v", err, tt.wantErr)
            }
        })
    }
}
```

**Pattern** (from `policy_test.go` — TestPathMatches):
```go
func TestPathMatches(t *testing.T) {
    tests := []struct {
        requestedPath string
        policyPath    string
        want          bool
    }{
        {"common/production/db", "common/*", true},
        {"common/production/db", "common/production/*", true},
        {"other/path", "common/*", false},
        // ... more cases ...
    }
    
    for _, tt := range tests {
        t.Run(tt.requestedPath+"_"+tt.policyPath, func(t *testing.T) {
            got := pathMatches(tt.requestedPath, tt.policyPath)
            if got != tt.want {
                t.Errorf("pathMatches(%q, %q) = %v, want %v", 
                    tt.requestedPath, tt.policyPath, got, tt.want)
            }
        })
    }
}
```

### Setup/Teardown Patterns

**Test helper functions with t.Helper()** (from `daemon_test.go`):
```go
// setupTestDaemon creates and initializes a test daemon with the given passphrase, ready for use.
func setupTestDaemon(t *testing.T, passphrase string) *Daemon {
    t.Helper() // Marks this as a helper function
    
    tmpDir := t.TempDir()
    dbPath := filepath.Join(tmpDir, "test_gaia.db")
    
    cfg := config.NewDefaultConfig()
    cfg.Daemon.DBFile = dbPath
    cfg.TLS.CertsDirectory = tmpDir
    
    d := NewDaemon(cfg)
    
    if err := d.InitializeDB(passphrase); err != nil {
        t.Fatalf("Failed to initialize database: %v", err)
    }
    
    createDummyCerts(t, tmpDir)
    
    if err := d.UnlockDB(passphrase); err != nil {
        t.Fatalf("Failed to unlock database: %v", err)
    }
    
    return d
}
```

**Cleanup with defer** (from `daemon_test.go`):
```go
func TestRotatePassword_Success(t *testing.T) {
    d := setupTestDaemon(t, "OldSecurePassphrase123!")
    defer d.LockDB()  // Cleanup is deferred immediately after setup
    
    // Test body uses 'd'
}
```

**Database setup with cleanup** (from `policy_test.go`):
```go
func setupTestDB(t *testing.T) (*bolt.DB, func()) {
    t.Helper()
    
    tmpfile, err := os.CreateTemp("", "policy-test-*.db")
    if err != nil {
        t.Fatal(err)
    }
    if err := tmpfile.Close(); err != nil {
        t.Fatalf("close temporary database file: %v", err)
    }
    
    db, err := bolt.Open(tmpfile.Name(), 0600, nil)
    if err != nil {
        t.Fatal(err)
    }
    
    cleanup := func() {
        if err := db.Close(); err != nil {
            t.Errorf("close test database: %v", err)
        }
        if err := os.Remove(tmpfile.Name()); err != nil {
            t.Errorf("remove test database: %v", err)
        }
    }
    
    return db, cleanup
}

// Usage:
db, cleanup := setupTestDB(t)
defer cleanup()
```

## Mocking

**Go:**
- No external mocking framework; use hand-written mocks or interface-based testing
- Example (from `daemon_test.go` — pass/fail tests directly):
  ```go
  // Test verifies that AddSecret works
  if err := d.AddSecret("common", "common", "key1", "secret-value-1"); err != nil {
      t.Fatalf("Failed to add secret: %v", err)
  }
  ```

**TypeScript/Jest:**
- Framework: Jest built-in mocking with `jest.mock()` and `jest.fn()`
- Example (from `client.test.ts`):
  ```typescript
  jest.mock('@grpc/grpc-js');
  jest.mock('@grpc/proto-loader');
  
  type MockGrpcClient = {
      waitForReady: jest.Mock<void, [number, (error?: Error | null) => void]>;
      GetSecret: jest.Mock<void, [unknown, UnaryCallback<GetSecretResponse>]>;
      ListSecrets: jest.Mock<void, [unknown, UnaryCallback<ListSecretsResponse>]>;
      close: jest.Mock<void, []>;
  };
  
  beforeEach(async () => {
      mockGrpcClient = {
          waitForReady: jest.fn((deadline: number, callback) => callback(null)),
          GetSecret: jest.fn(),
          ListSecrets: jest.fn(),
          close: jest.fn(),
      };
      
      (grpc.loadPackageDefinition as jest.Mock).mockReturnValue({
          gaia: {
              GaiaClient: jest.fn().mockImplementation(() => mockGrpcClient)
          }
      });
  });
  ```

**What to mock:**
- External service calls (gRPC clients, HTTP requests)
- File system operations (in unit tests; use `t.TempDir()` for integration)
- Time-dependent operations (clocks, timers)

**What NOT to mock:**
- Core business logic (encrypt/decrypt, validation)
- Database operations in integration tests (use in-memory DBs via `t.TempDir()`)
- Domain objects and structures

## Fixtures and Factories

**Test data patterns:**
- Create test data directly in setup functions for simple cases
- Use constants for repeated values (from `daemon_test.go`):
  ```go
  const (
      correctPassphrase = "correct-test-passphrase-12345"
      wrongPassphrase   = "wrong-passphrase"
  )
  ```

**In-memory databases:**
- Use `t.TempDir()` for ephemeral test databases (automatically cleaned up)
- Example (from `daemon_test.go`):
  ```go
  tmpDir := t.TempDir()  // Auto-cleaned after test
  dbPath := filepath.Join(tmpDir, "test_gaia.db")
  cfg.Daemon.DBFile = dbPath
  ```

**No separate fixture files:**
- Fixtures are defined inline or in setup functions; no external data files

## Coverage

**Requirements:** Not enforced (no CI gate); but encouraged for critical paths

**View coverage:**
```bash
# Generate coverage report
cd apps/gaia && go test ./... -cover

# Show coverage per function
cd apps/gaia && go test ./... -coverprofile=coverage.out && go tool cover -html=coverage.out
```

**For JavaScript:**
```bash
cd libs/js && npm test -- --coverage
```

**Coverage targets (informal guideline):**
- Core daemon operations: 80%+
- Encryption/key derivation: 95%+ (security-sensitive)
- Policy/authorization: 90%+
- CLI command parsing: Lower priority

## Test Types

**Unit Tests:**
- Scope: Single function or method
- Example: `TestEncryptDecrypt_Roundtrip` tests `Encrypt()` and `Decrypt()` in isolation with known keys
- Approach: Fast, deterministic; use fixtures and mocks for dependencies
- Location: `*_test.go` in same package as source

**Integration Tests:**
- Scope: Multiple components working together (e.g., daemon with DB, gRPC service)
- Example: `TestRotatePassword_Success` spins up a full daemon, adds secrets, rotates the passphrase, verifies decryption still works
- Approach: Use in-memory databases (`t.TempDir()` + BoltDB); avoid external services
- Location: Same `*_test.go` files; distinguish by complexity and setup

**E2E Tests:**
- Status: Not present in this codebase
- Could be added: Docker Compose tests that start daemon + client + verify gRPC communication

## Common Patterns

### Async Testing (Go)

Not typically needed; Go uses goroutines, not Promises/async-await. If needed:
```go
// Simple goroutine test — wait for completion
done := make(chan bool)
go func() {
    // Do work
    done <- true
}()
<-done
```

### Async Testing (TypeScript)

**Pattern:**
```typescript
test('async operation succeeds', async () => {
    const result = await client.getSecret('ns', 'key');
    expect(result).toBe('value');
});

beforeEach(async () => {
    client = new GaiaClient({ /* config */ });
    await client.connect();
});

afterEach(async () => {
    await client.close();
});
```

### Error Testing

**Pattern (Go)**:
```go
func TestDecrypt_WrongKey(t *testing.T) {
    key1, _ := DeriveKey([]byte("password"), []byte("salt"))
    key2, _ := DeriveKey([]byte("wrongpassword"), []byte("salt"))
    plaintext := []byte("hello world")
    
    ciphertext, _ := Encrypt(key1, plaintext)
    
    _, err := Decrypt(key2, ciphertext)
    if err == nil {
        t.Error("Decrypt() with wrong key should have failed, but it did not")
    }
}

// With message checking:
func TestUnlockDB_InvalidPassphrase(t *testing.T) {
    // ... setup ...
    err := d.UnlockDB("wrong-passphrase")
    if err == nil {
        t.Fatal("Expected error, got nil")
    }
    if err.Error() != "invalid passphrase" {
        t.Errorf("Expected 'invalid passphrase', got: %v", err)
    }
}
```

**Pattern (TypeScript)**:
```typescript
test('invalid input throws error', async () => {
    await expect(client.getSecret('', 'key')).rejects.toThrow();
});
```

### Determinism and Flakiness

**Rules:**
- Tests must be deterministic (same input → same output)
- No reliance on timestamps, random numbers, or wall-clock time
- Use fixed random seeds if needed (not observed in this codebase)
- Avoid sleep/delays; use channels or callbacks for synchronization

**Example of good pattern (from test code):**
```go
func TestDeriveKey_Deterministic(t *testing.T) {
    passphrase := []byte("password")
    salt := []byte("salt")
    key1, _ := DeriveKey(passphrase, salt)
    key2, _ := DeriveKey(passphrase, salt)
    if !bytes.Equal(key1, key2) {
        t.Error("DeriveKey() produced different keys for the same input")
    }
}
```

---

*Testing analysis: 2026-08-08*
