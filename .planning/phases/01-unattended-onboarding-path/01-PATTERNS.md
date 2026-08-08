# Phase 1: Unattended Onboarding Path - Pattern Map

**Mapped:** 2026-08-09
**Files analyzed:** 16 (new + modified)
**Analogs found:** 16 / 16

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match Quality |
|--------------------|------|-----------|-----------------|----------------|
| `apps/gaia/cmd/clients.go` (rewrite `register`) | controller (CLI) | request-response (gRPC call + file I/O) | itself (existing `registerClientCmd`) | exact (extend in place) |
| `proto/gaia.proto` (`ca_certificate` field) | model/schema | request-response | `RegisterClientResponse` message itself | exact (additive field) |
| `apps/gaia/daemon/grpc_service.go` (`RegisterClient` handler) | controller (gRPC handler) | request-response | itself, `RotatePassword` handler (same file) for PEM-encode-and-respond shape | exact |
| `apps/gaia/certs/disk.go` (`saveCert`/PEM encode helper) | utility | file-I/O | itself — reuse `pem.Encode` pattern | exact (reuse, no modification needed) |
| `apps/gaia/cmd/certs.go` (`create-client` Long text only) | controller (CLI) | request-response | itself | exact (text-only edit) |
| `apps/gaia/cmd/daemon.go` (`start` — `--passphrase-file` flag + wiring) | controller (CLI) | request-response | `configureUnsafeMode` in same file | exact |
| `apps/gaia/daemon/daemon_lifecycle.go` (`Start()` self-unlock hook) | service (daemon core) | event-driven (lifecycle hook) | itself — `Start()`'s ephemeral-mode auto-init/unlock branch (lines 51-66) | exact |
| `apps/gaia/daemon/daemon_crypto.go` (new `readPassphraseFile` / wipe helper, or in `daemon/` new file) | utility | file-I/O | `cmd/state.go` `unlockCmd.RunE` (env/prompt read + wipe pattern) | role-match |
| `apps/gaia/cmd/state.go` (`unlock`, reject `GAIA_PASSPHRASE` in safe mode) | controller (CLI) | request-response | itself | exact |
| `apps/gaia/cmd/init.go` (reject `GAIA_PASSPHRASE` in safe mode) | controller (CLI) | request-response | `cmd/state.go` unlockCmd (same restriction pattern) | role-match |
| `apps/gaia/cmd/rotate.go` (reject `GAIA_PASSPHRASE` in safe mode) | controller (CLI) | request-response | `cmd/state.go` unlockCmd | role-match |
| `apps/gaia/cmd/dev.go` (unchanged, reference only) | controller (CLI) | request-response | n/a — read-only reference for `resolveDevPassphrase` precedence chain | exact (source, not target) |
| `apps/gaia/daemon/doctor.go` (NEW: `Checker` interface + 5 checks) | service (daemon business logic) | request-response (probe-based) | `daemon/grpc_service.go` (`mapErrorToGRPCStatus` sentinel-error pattern) + `cmd/setup.go` (`checkCertExpiry`, `runSecurityAudit` permission/expiry checks) | role-match (compose two analogs) |
| `apps/gaia/cmd/doctor.go` (NEW: thin CLI wrapper) | controller (CLI) | request-response | `cmd/clients.go` registerClientCmd (thin RunE delegating to daemon/backend) | role-match |
| `apps/gaia/config/config.go` (export path resolvers + provenance) | config/utility | transform | itself — `getDefaultDBPath`/`getDefaultLogPath`/`getDefaultCertsDirectory`/`getDefaultConfigPath` + `loadConfigFromEnv` | exact (expose existing logic) |
| `apps/gaia/cmd/config_paths.go` (NEW: `config paths` command group) | controller (CLI) | request-response | `apps/gaia/cmd/export_stream.go` (`--json`/`--format` twin-output convention) + `clients.go` structure (Cobra command group with subcommand) | role-match |
| `apps/gaia/cmd/root.go` (`--help` situation table, `Long` text on all entry points) | controller (CLI) | request-response | itself | exact (text-only edit) |
| `apps/gaia/daemon/daemon_test.go` (ONBRD-07 table-driven matrix test) | test | batch (table-driven) | itself — `TestStart_SafeDB_RefusesUnsafeFlag` / `TestStart_UnsafeDB_RefusesSafeStart` (lines ~411, ~447) | exact (consolidate) |
| `apps/gaia/cmd/output.go` (optional NEW: shared `emitJSON` helper) | utility | transform | `cmd/export_stream.go`'s `JSONStreamEncoder` (simplified, single-shot version) | role-match |

## Pattern Assignments

### `apps/gaia/cmd/clients.go` — `register` rewrite (controller, request-response)

**Analog:** itself (`apps/gaia/cmd/clients.go:26-91`)

**Current imports** (lines 1-13):
```go
import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/spf13/cobra"
	"github.com/stain-win/gaia/apps/gaia/certs"
	pb "github.com/stain-win/gaia/apps/gaia/proto"
)
```
Add `encoding/json` for `--json`, keep `certs.RelaxKeyACLMask`.

**Current core pattern** (lines 40-84) — gRPC call → `MkdirAll(0755)` → write cert `0644` → write key `0600` → `RelaxKeyACLMask`. Target shape per D-01–D-10:
```go
res, err := c.RegisterClient(ctx, &pb.RegisterClientRequest{ClientName: clientName})
// ...
if err := os.MkdirAll(clientOutputDir, 0700); err != nil { ... }        // D-02: dir 0700
// refuse-unless-force check on ca.crt / <name>.crt / <name>.key before any write (D-03)
caCertPath := filepath.Join(clientOutputDir, "ca.crt")
os.WriteFile(caCertPath, []byte(res.CaCertificate), 0644)               // D-04/D-02
os.WriteFile(certPath, []byte(res.Certificate), 0644)
os.WriteFile(keyPath, []byte(res.PrivateKey), 0600)
certs.RelaxKeyACLMask(keyPath)                                          // reuse unchanged
```
**Refuse-on-conflict pattern (D-03) — no existing analog in this file; nearest precedent is the daemon's own `ErrClientExists`/`ErrDatabaseExists` sentinel-error style** in `apps/gaia/internal/errors/errors.go`:
```go
ErrClientExists   = errors.New("client already exists")
ErrDatabaseExists = errors.New("database already exists")
```
Follow this naming convention for a new CLI-local sentinel, e.g. `errBundleFileExists`, and use `--force` (`cobra.Command.Flags().BoolVar`) exactly like `unsafeMode`/`ephemeralMode` bool flags in `cmd/daemon.go:21-28,313-320`.

**`--json` twin-output pattern (D-05)** — no existing single-shot JSON precedent in `cmd/`; closest is `cmd/export_stream.go`'s `JSONStreamEncoder` (streaming, heavier than needed). Use the flat-struct approach documented in RESEARCH.md Pattern 1:
```go
type registerResult struct {
    ClientName string `json:"client_name"`
    CAPath     string `json:"ca_path"`
    CertPath   string `json:"cert_path"`
    KeyPath    string `json:"key_path"`
}
if jsonOutput {
    return json.NewEncoder(os.Stdout).Encode(registerResult{...})
}
```

**Flag registration pattern** (lines 87-91, existing):
```go
func init() {
	clientsCmd.AddCommand(registerClientCmd)
	registerClientCmd.Flags().StringVarP(&clientOutputDir, "output-dir", "o", "./certs", "...")
}
```
Add `--force bool`, `--policy string`, `--json bool` the same way.

---

### `proto/gaia.proto` + `apps/gaia/daemon/grpc_service.go` — `RegisterClient` (D-04)

**Analog:** itself, `apps/gaia/daemon/grpc_service.go:271-293` (current)

**Core pattern to extend:**
```go
// Source: apps/gaia/daemon/grpc_service.go:271-293
func (s *gaiaAdminServer) RegisterClient(_ context.Context, req *pb.RegisterClientRequest) (*pb.RegisterClientResponse, error) {
	if s.d.isLocked {
		return nil, status.Error(codes.FailedPrecondition, gaiaerrors.ErrDaemonLocked.Error())
	}
	if err := validation.ValidateClient(req.ClientName); err != nil {
		return nil, mapErrorToGRPCStatus(err)
	}
	certPEM, keyPEM, err := certs.GenerateClientCertificateData(req.ClientName, s.d.caCert, s.d.caKey, s.d.config.TLS.CertExpiryDays)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "failed to generate client certificate: %v", err)
	}
	if err := s.d.RegisterClient(req.ClientName); err != nil {
		return nil, mapErrorToGRPCStatus(err)
	}
	return &pb.RegisterClientResponse{
		Certificate: string(certPEM),
		PrivateKey:  string(keyPEM),
	}, nil
}
```
**PEM-encode pattern for `ca_certificate`** — follow the same `pem.Encode` idiom used for `saveCert` in `apps/gaia/certs/disk.go` (`pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}`); `s.d.caCert` is already an in-memory `*x509.Certificate` loaded at startup — no new disk read needed.

**Sentinel-error mapping convention** (reuse, do not invent): `apps/gaia/daemon/grpc_service.go:20-45` `mapErrorToGRPCStatus` — every new daemon-side error introduced by doctor/self-unlock must be added here as a `case errors.Is(err, gaiaerrors.ErrX): return status.Error(codes.Y, ...)`.

---

### `apps/gaia/daemon/daemon_lifecycle.go` — `Start()` self-unlock hook (D-11–D-17)

**Analog:** itself — the existing ephemeral-mode branch in the same function

**Core pattern** (lines 51-66, `apps/gaia/daemon/daemon_lifecycle.go`):
```go
if d.ephemeralMode {
	randBytes := make([]byte, 32)
	if _, err := rand.Read(randBytes); err != nil {
		d.status = StatusStopped
		return fmt.Errorf("ephemeral: failed to generate session key: %w", err)
	}
	ephemeralPass := base64.StdEncoding.EncodeToString(randBytes)
	if err := d.InitializeDB(ephemeralPass); err != nil {
		d.status = StatusStopped
		return fmt.Errorf("ephemeral: failed to initialize DB: %w", err)
	}
	if err := d.UnlockDB(ephemeralPass); err != nil {
		d.status = StatusStopped
		return fmt.Errorf("ephemeral: failed to unlock DB: %w", err)
	}
}
```
The self-unlock hook belongs in this same function, **after** `d.openDB()` + `d.checkUnsafeModeConsistency()` (lines 67-84) and **before** `d.status = StatusRunning` / listener start (line 111-124), matching Pitfall 2 in RESEARCH.md — a failed unlock must never let `net.Listen` run.

**Error handling pattern to follow** — every failure path in `Start()` sets `d.status = StatusStopped` and returns a wrapped error before returning; the new passphrase-file failure paths (loose permissions, wrong passphrase) must do the same, plus emit a distinct exit code at the `cmd/daemon.go` caller level (D-16).

---

### Passphrase-file read + wipe helper (D-15) — new code

**Analog:** `apps/gaia/cmd/state.go:56-96` (`unlockCmd.RunE`) for env/wipe idiom; `apps/gaia/cmd/setup.go` permission-check idiom (`perm&0077 != 0`, line ~732) for the mode check.

**Wipe idiom to copy exactly:**
```go
// Source: apps/gaia/cmd/state.go:75-76
defer secutil.WipeBytes(passphrase)
```

**Permission-check idiom to copy** (from `runSecurityAudit`, `apps/gaia/cmd/setup.go`):
```go
if runtime.GOOS != "windows" {
	dbInfo, err := os.Stat(cfg.Daemon.DBFile)
	if err == nil {
		perm := dbInfo.Mode().Perm()
		if perm&0077 != 0 {
			// warn/fail
		}
	}
}
```
For D-12, this must be a **hard failure**, not a warning — mirrors RESEARCH.md's target `readPassphraseFile`:
```go
func readPassphraseFile(path string) (passphrase []byte, err error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("passphrase file: %w", err)
	}
	if runtime.GOOS != "windows" {
		if perm := info.Mode().Perm(); perm&0077 != 0 {
			return nil, fmt.Errorf("passphrase file %s has mode %o; must be 0600 or stricter", path, perm)
		}
	}
	passphrase, err = os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("passphrase file: %w", err)
	}
	return passphrase, nil
}
```
**Known gap to document, not fix:** `UnlockDB(passphrase string)` takes a `string` — `apps/gaia/daemon/daemon_crypto.go:201` — every caller including this new one converts `[]byte` → `string` at the call boundary (see RESEARCH.md Pitfall 1). Wipe the `[]byte` in `defer`; do not change `UnlockDB`'s signature.

---

### `apps/gaia/cmd/state.go`, `init.go`, `rotate.go` — `GAIA_PASSPHRASE` restriction (D-13/D-14)

**Analog:** itself, `apps/gaia/cmd/state.go:59-65` (current inline-env read, to be gated)
```go
// Source: apps/gaia/cmd/state.go:59-65 (current, unrestricted)
if envPass := os.Getenv("GAIA_PASSPHRASE"); envPass != "" {
	_ = os.Unsetenv("GAIA_PASSPHRASE")
	fmt.Println("Using master passphrase from GAIA_PASSPHRASE environment variable.")
	passphrase = []byte(envPass)
} else {
	// TTY prompt
}
```
Target: gate this branch behind `!cfg.UnsafeMode` (safe-mode rejection), matching the existing `if unsafeMode { ... }` conditional structure already used in `cmd/daemon.go:69-90` for mode-gated behavior. The **same three-line restriction** must be duplicated at `cmd/init.go:143` and `cmd/rotate.go:101` per D-14's explicit line citations — do not centralize into a shared helper unless also adding the `--passphrase-file` support uniformly (discretion item, but consistency argues for one shared `resolvePassphrase(cfg, flagVal, filePathFlag) ([]byte, error)` helper reused by `start`, `unlock`, `init`, `rotate-password`, modeled directly on `cmd/dev.go:126-137`'s `resolveDevPassphrase`).

**Precedence-chain analog to copy (flag → env → prompt):**
```go
// Source: apps/gaia/cmd/dev.go:125-137 (resolveDevPassphrase)
func resolveDevPassphrase(unsafeMode bool) (string, error) {
	if devPassphrase != "" {
		gaialog.Get().Warn("Passphrase provided via CLI flag...")
		return devPassphrase, nil
	}
	if p := os.Getenv("GAIA_PASSPHRASE"); p != "" {
		_ = os.Unsetenv("GAIA_PASSPHRASE")
		return p, nil
	}
	return promptForPassphrase(unsafeMode)
}
```
Extend this shape with a `--passphrase-file`/`GAIA_PASSPHRASE_FILE` source per D-17 ("the flag wins over the env var") — insert the file-source check as the **first** branch (flag), matching D-17's precedence, ahead of the inline `GAIA_PASSPHRASE` branch which becomes unsafe-mode-gated.

---

### `apps/gaia/daemon/doctor.go` (NEW) — Check interface (D-18–D-24)

**Analog 1 (interface/status shape):** `apps/gaia/internal/errors/errors.go` sentinel + typed-error pattern (immutable identifiers, structured detail) — do not invent a parallel taxonomy.

**Analog 2 (check logic to reuse, not reimplement):** `apps/gaia/cmd/setup.go` `runSecurityAudit`'s `checkCertExpiry` closure (~lines 654-674) and the `perm&0077 != 0` permission check (~line 732). Extract these into a shared helper callable from both `setup.go` and the new `daemon/doctor.go` rather than duplicating logic (Don't Hand-Roll table in RESEARCH.md).

**Target interface shape (new code, "-er" suffix convention per CLAUDE.md, matching `audit.Backend`/`AuditLogger` style in `apps/gaia/audit/backend.go:8-18`):**
```go
type Backend interface {
	Type() string
	Log(ctx context.Context, entry *Entry) error
	Close() error
}
```
becomes, for doctor:
```go
type Checker interface {
	ID() string
	Run(ctx context.Context, opts DoctorOptions) CheckResult
}

type CheckResult struct {
	ID          string       `json:"id"`
	Status      CheckStatus  `json:"status"`
	Message     string       `json:"message"`
	Remediation *Remediation `json:"remediation,omitempty"`
}
```

**gRPC dial pattern for the "daemon reachable" check** — reuse `apps/gaia/internal/grpcclient/client.go`'s `NewAdminConnection`/`NewConnection` exactly as `cmd/clients.go`'s `getClientConn` wrapper does; do not open an ad-hoc `grpc.NewClient` call.

**Audited probe pattern (D-23)** — the "policy permits caller" check must go through the same call path as `ListSecrets`/`GetSecret` (`apps/gaia/daemon/grpc_service.go:145-176`), which is already wrapped by `audit.NewInterceptor` in `daemon_lifecycle.go:107-108`. Tag the request via gRPC metadata or an audit-entry field so the resulting audit entry is distinguishable as doctor-originated — do not bypass `audit.NewInterceptor`.

---

### `apps/gaia/cmd/doctor.go` (NEW) — thin CLI wrapper

**Analog:** `apps/gaia/cmd/clients.go:26-91` (`registerClientCmd`) — thin `RunE`, dial via shared connection helper, print human summary, defer to backend logic.

**Exit-code pattern (D-20)** — no direct precedent in `cmd/` (`Execute()` in `root.go:73-78` just does `os.Exit(1)` on any error); doctor needs `os.Exit(0)`/`os.Exit(1)` explicitly inside `RunE` (or via a returned sentinel checked in `main`), since Cobra's default treats any non-nil error as exit 1 but pass/fail must be computed from aggregated check results, not a single Go `error`.

---

### `apps/gaia/config/config.go` — export resolvers + provenance (D-25–D-28)

**Analog:** itself — `getDefaultDBPath` (lines 151-169), `getDefaultLogPath` (171-189), `getDefaultCertsDirectory` (191-209), `getDefaultConfigPath` (264-286), and `loadConfigFromEnv` (369-404).

**Core pattern (per-OS switch, to be reused as-is, just exported/wrapped with provenance):**
```go
// Source: apps/gaia/config/config.go:151-169
func getDefaultDBPath() string {
	switch runtime.GOOS {
	case "windows":
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, "Gaia", "gaia.db")
		}
		return "gaia.db"
	case "darwin":
		if homeDir, err := os.UserHomeDir(); err == nil {
			return filepath.Join(homeDir, "Library", "Application Support", "Gaia", "gaia.db")
		}
		return "gaia.db"
	case "linux":
		return "/var/lib/gaia/gaia.db"
	default:
		return "gaia.db"
	}
}
```
**Env-override coverage (exact 7 vars — do not add new ones per D-27):**
```go
// Source: apps/gaia/config/config.go:371-404
GAIA_LISTEN_ADDR, GAIA_DB_FILE, GAIA_DAEMON_TIMEOUT,
GAIA_LOG_FILE, GAIA_LOG_LEVEL, GAIA_CERTS_DIR, GAIA_CLIENT_TIMEOUT
```
`GAIA_PASSPHRASE_FILE` becomes an 8th var joining this list (D-17), read in `cmd/daemon.go`/`cmd/init.go`/`cmd/rotate.go`, not inside `loadConfigFromEnv` itself (it's not a `Config` field — it's a runtime input, matching how `UnsafeMode`/`UnsafeDir` are `yaml:"-"` runtime-only fields, lines 101-107).

**Provenance struct** — no existing precedent; new type needed, e.g.:
```go
type PathInfo struct {
	Path   string `json:"path"`
	Source string `json:"source"` // "default" | "config_file" | "env" | "flag"
	Exists bool   `json:"exists"`
}
```
Track source by capturing which branch fired in `Load()`/`loadConfigFromEnv()` rather than reverse-engineering it after the fact — this likely means `Load()` needs to return provenance alongside `*Config`, or `config_paths.go` needs to independently re-derive it by checking file existence + env presence + the same precedence order `Load()` already uses (lines 239-262).

---

### `apps/gaia/cmd/config_paths.go` (NEW) — `config paths` command group (D-25)

**Analog:** `apps/gaia/cmd/clients.go` (Cobra parent command + subcommand structure, lines 19-24, 87-91) for the `config` → `paths` group shape; `cmd/export_stream.go`'s `--format`/twin-output convention for `--json`.

```go
// Source: apps/gaia/cmd/clients.go:19-24 (structure to mirror)
var clientsCmd = &cobra.Command{
	Use:   "clients",
	Short: "Manage Gaia clients and their certificates",
	Long:  `...`,
}
func init() {
	clientsCmd.AddCommand(registerClientCmd)
}
```
becomes:
```go
var configCmd = &cobra.Command{ Use: "config", Short: "..." }
var configPathsCmd = &cobra.Command{ Use: "paths", Short: "...", RunE: ... }
func init() {
	configCmd.AddCommand(configPathsCmd)
	rootCmd.AddCommand(configCmd)
}
```

---

### `apps/gaia/cmd/root.go` — `--help` situation table (D-29)

**Analog:** itself — `rootCmd.Long` (lines 28-29) and each command's existing `Long` field (e.g. `startCmd.Long`, `apps/gaia/cmd/daemon.go:34-48`, already has multi-paragraph guidance text in this exact style — copy that formatting convention, not a new one).

---

### `apps/gaia/daemon/daemon_test.go` — ONBRD-07 matrix test (D-30)

**Analog:** itself — `TestStart_SafeDB_RefusesUnsafeFlag` and `TestStart_UnsafeDB_RefusesSafeStart` (approx. lines 411-470+).

**Pattern to consolidate (setup/assert shape to copy exactly, table-driven):**
```go
// Source: apps/gaia/daemon/daemon_test.go:411-437 (one of the two rows to fold into the table)
tmpDir := t.TempDir()
dbPath := filepath.Join(tmpDir, "test_gaia.db")
cfg := config.NewDefaultConfig()
cfg.Daemon.DBFile = dbPath
cfg.TLS.CertsDirectory = tmpDir

d := NewDaemon(cfg)
if err := d.InitializeDB("StrongPassphrase123!"); err != nil {
	t.Fatalf("InitializeDB failed: %v", err)
}

cfg.UnsafeMode = true
d2 := NewDaemon(cfg)
if err := d2.openDB(); err != nil { t.Fatalf(...) }
t.Cleanup(func() { d2.db.Close() })

err := d2.checkUnsafeModeConsistency()
if err == nil { t.Fatal("Expected error...") }
```
Wrap this exact setup/assert flow in a `[]struct{ name string; dbUnsafe bool; startUnsafe bool; wantErr bool }` table per D-30, naming each of the 4 rows explicitly (e.g. `"safe_db_safe_start"`, `"safe_db_unsafe_start"`, `"unsafe_db_safe_start"`, `"unsafe_db_unsafe_start"`) so a failure states which combination broke.

## Shared Patterns

### Error wrapping
**Source:** used throughout `apps/gaia/daemon/*.go`, `apps/gaia/cmd/*.go`
**Apply to:** all new/modified files
```go
fmt.Errorf("context: %w", err)
```

### Sentinel + typed errors
**Source:** `apps/gaia/internal/errors/errors.go` (full file read — `ErrDaemonLocked`, `ErrClientExists`, `ValidationError`, `StorageError`, `AuthError`, `CryptoError`)
**Apply to:** any new domain error in `daemon/doctor.go`, the self-unlock path, and `register`'s refuse-on-conflict logic — add new sentinels here (e.g. `ErrBundleFileExists`, `ErrPassphraseFilePermissions`) and route them through `mapErrorToGRPCStatus` in `grpc_service.go` if they cross the gRPC boundary; CLI-local errors (register's local file conflict) can stay as local `fmt.Errorf` since they never cross gRPC.

### Memory wiping
**Source:** `apps/gaia/internal/secutil/wipe.go` (full file)
```go
func WipeBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
```
**Apply to:** every new passphrase-file read (`daemon.Start()`'s self-unlock hook, `init`/`rotate-password`'s file-source path) — always `defer secutil.WipeBytes(buf)` immediately after reading into a `[]byte`, never after converting to `string`.

### mTLS gRPC dial
**Source:** `apps/gaia/internal/grpcclient/client.go` (`NewAdminConnection`/`NewConnection`, full file)
**Apply to:** `gaia doctor`'s "daemon reachable" check — dial through this helper, not an ad-hoc `grpc.NewClient` call; it already gives precise "certificate file(s) not found" errors that double as a data source for doctor's own cert-presence check.

### Cobra command group structure
**Source:** `apps/gaia/cmd/clients.go` (parent `clientsCmd` + subcommand `registerClientCmd`, `init()` wiring)
**Apply to:** new `configCmd`/`configPathsCmd` in `cmd/config_paths.go`.

### `--json` twin output (flat struct, single-shot)
**Source:** pattern described in RESEARCH.md Pattern 1, no exact precedent — nearest is `cmd/export_stream.go`'s `JSONStreamEncoder` (streaming, heavier)
**Apply to:** `register --json`, `doctor --json`, `config paths --json` — a shared `cmd/output.go` helper (`emitJSON(w io.Writer, v any) error` via `encoding/json`) is the minimal-footprint choice per RESEARCH.md discretion note.

### Permission-check idiom (Unix `perm&0077 != 0`)
**Source:** `apps/gaia/cmd/setup.go` `runSecurityAudit` (~line 732, DB file check)
**Apply to:** passphrase-file mode check (D-12, hard fail not warning) and `doctor`'s `cert.permissions` check.

### Certificate expiry/validity parsing
**Source:** `apps/gaia/cmd/setup.go` `checkCertExpiry` closure (~lines 654-674): `pem.Decode` → `x509.ParseCertificate` → compare `cert.NotAfter`
**Apply to:** `doctor`'s cert-validity check — extract into a shared helper (e.g. `certs` package or a new small `daemon` helper) rather than reimplementing; `setup.go` should ideally call the same extracted helper afterward, though changing `setup.go` itself is optional/out of strict scope.

## No Analog Found

| File | Role | Data Flow | Reason |
|------|------|-----------|--------|
| `apps/gaia/daemon/doctor.go` `Checker`/`CheckResult`/`Remediation` types | model | request-response | No existing "diagnostic result" taxonomy in the codebase; closest is the sentinel-error convention (reused for naming style only, not structurally) |
| Provenance tracking (`source: default/config_file/env/flag`) in `config` package | model | transform | No existing precedent tracks *which layer won* for a resolved config value — `Load()` currently only produces the final merged `Config`, not a per-field trace |
| Refuse-unless-`--force` file-conflict check in `register` | validation | request-response | No existing CLI command in `cmd/` refuses on pre-existing output files; closest conceptual analog is DB-level `ErrDatabaseExists`/`ErrClientExists` sentinels, reused for naming convention only |

## Metadata

**Analog search scope:** `apps/gaia/cmd/`, `apps/gaia/daemon/`, `apps/gaia/config/`, `apps/gaia/certs/`, `apps/gaia/internal/`, `apps/gaia/audit/`, `proto/`
**Files scanned:** `cmd/clients.go`, `cmd/daemon.go`, `cmd/state.go`, `cmd/dev.go`, `cmd/root.go`, `cmd/setup.go` (partial), `cmd/export_stream.go` (partial), `config/config.go`, `daemon/daemon_lifecycle.go`, `daemon/grpc_service.go` (partial), `daemon/daemon_test.go` (partial), `internal/secutil/wipe.go`, `internal/errors/errors.go`, `internal/grpcclient/client.go`, `audit/backend.go` (partial)
**Pattern extraction date:** 2026-08-09
