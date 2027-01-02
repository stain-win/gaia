# Codebase Concerns

**Analysis Date:** 2026-08-08

## Test Coverage Gaps

**CLI Command Package (cmd/):**
- What's not tested: 21 source files with only 3 test files (14% test coverage)
- Files: `apps/gaia/cmd/`
- Risk: Command implementations (secrets, clients, policy, certs, rotate, etc.) lack automated test coverage. Changes to CLI commands risk breaking user workflows without detection.
- Priority: **High**
- Recommendation: Add integration tests for major commands; at minimum cover `secrets add/get/delete`, `clients register/revoke`, `policy get/set`.

**Terminal UI Package (tui/):**
- What's not tested: 18 source files with only 1 test file (5% test coverage)
- Files: `apps/gaia/tui/` 
- Risk: The interactive TUI is untested. The `update.go` message handler alone has 103 case branches with high cyclomatic complexity. Screen transitions, state changes, and user interactions can break silently.
- Priority: **High**
- Recommendation: Add unit tests for message dispatch; mock the daemon client and test screen transitions. Test error states and async operations (Cmd handlers).

**Overall Test Ratio:**
- 17 test files out of 85 total Go files = 20% coverage
- Files: `apps/gaia/`
- Impact: Entire subsystems lack automated verification. Security patches and refactors carry high regression risk.
- Priority: **Medium-High**

---

## Fragile Areas

### TUI Update Handler — Massive Cyclomatic Complexity

**Component:** `apps/gaia/tui/update.go`
- Lines: 982 (one of the largest files in the codebase)
- Issue: The `Update()` function contains a single massive switch statement with 103 case branches handling all message types (screen transitions, key presses, async results, errors, animations).
- Why fragile: 
  - High cyclomatic complexity makes exhaustive testing impossible
  - Adding new message types requires navigating 900+ lines
  - State machine transitions are implicit, not validated
  - One typo in a case branch silently fails (Go's switch has no exhaustiveness checking for string types)
- Safe modification:
  - Refactor into a message router/dispatcher that delegates to screen-specific handlers
  - Each screen (splash, mainMenu, dataManagement, etc.) should have its own `Update(msg tea.Msg) tea.Cmd` handler
  - Validate state transitions explicitly
- Test coverage: See "Test Coverage Gaps" above (only 1 test file for entire TUI)

### Binary Download & Installation Logic

**Component:** `apps/gaia/cmd/version_check.go`
- Lines: 774
- Issue: Implements automatic version checking, binary download from GitHub, archive extraction, and replacement of the running executable.
- Why fragile:
  - Multiple network calls without robust timeout/retry logic
  - Archive extraction logic involves filesystem operations that could leave inconsistent state on failure
  - Checksum verification exists but is performed after extraction
  - Runs with whatever permissions the daemon has — if daemon runs as root, privilege escalation is possible
  - No rollback mechanism if installation fails partway through
- Files involved: `cmd/version_check.go` (lines 520–670: download, extract, verify, install)
- Safe modification:
  - Keep download and extraction in a separate isolated process with minimal privileges
  - Verify checksum **before** extraction
  - Use atomic file operations (write to temp, then rename) for installation
  - Add comprehensive error recovery and logging
  - Consider moving to a separate utility binary (`gaia-update`) rather than inline in the daemon CLI
- Recommendation: Add integration tests for the download/extract/verify pipeline with mock GitHub API.

### Interactive Setup Flow

**Component:** `apps/gaia/cmd/setup.go`
- Lines: 765
- Issue: Complex interactive TUI-based setup wizard using `charmbracelet/huh` form builder. Multiple screens, state management, and error handling are intertwined.
- Why fragile:
  - User input validation, form submission, and state changes are tightly coupled
  - Error paths (e.g., invalid config, failed cert generation) may leave partial state
  - No clear separation between form logic and business logic (cert generation, config writing)
- Safe modification:
  - Extract business logic (cert generation, key derivation, validation) into separate functions
  - Test business logic independently of the TUI
  - Implement form as a thin wrapper around validated inputs
- Test coverage: No dedicated test file for `setup.go`

### Interactive List/Edit Records Screen

**Component:** `apps/gaia/tui/list_records.go`
- Lines: 624
- Issue: Displays and edits secrets in a list. Heavy use of mutable state for selection, filtering, and editing.
- Why fragile:
  - Screen state is spread across `model` struct fields; no clear encapsulation
  - Editing state (key, value, namespace) not isolated from display state (scroll position, selection)
  - Interactions with daemon (GetSecret, UpdateSecret, DeleteSecret) are not tested
- Safe modification:
  - Separate display state (scroll, selection) from edit state (key, value, namespace)
  - Add unit tests for state transitions (user presses key, daemon returns error, display updates)
  - Mock daemon client for testing

### Version Check Message Dispatch

**Component:** `apps/gaia/tui/messages.go`
- Lines: 483
- Issue: Defines all message types used across the TUI. Adding new messages or new async operations requires editing this file, which then cascades to `update.go`.
- Why fragile:
  - Message types are defined as separate structs but there's no registry or type map
  - Messages are dispatched by type assertion in the massive switch statement
  - Forgetting to add a case in `update.go` when adding a new message type silently succeeds (no exhaustiveness check)
- Safe modification:
  - Introduce a `MessageHandler` interface or map-based dispatcher
  - Validate all message types have handlers at startup (not runtime)
  - Consider using method receivers on message types rather than a monolithic switch

---

## Security Considerations

### Unsafe Local Dev Mode — Intentional Weakening

**Area:** Passphrase Strength & Key Derivation
- Files: `apps/gaia/cmd/daemon.go`, `apps/gaia/daemon/daemon.go`, `apps/gaia/encrypt/utils.go`
- Risk: When `--unsafe` flag is set (for local development):
  - Passphrase strength validation is bypassed (`ValidatePasswordUnsafe` returns true for any input)
  - Scrypt key derivation uses legacy parameters (`N=2^15`) instead of production (`N=2^17`)
  - This creates a database that cannot be migrated to safe mode — it is permanently marked as unsafe
- Current mitigation:
  - `--unsafe` flag must be explicitly passed; no config file or env var can enable it silently
  - Database is marked with `unsafeModeKey` at initialization; starting safe database with `--unsafe` is rejected
  - Daemon warns to stderr when running in unsafe mode
  - Design constraint: cannot promote unsafe DB to production
- Recommendations:
  - Ensure `--unsafe` enforcement is tested (`daemon_test.go` should verify safe DB rejects unsafe start and vice versa)
  - Monitor that loopback-only binding is enforced (existing warning at lines 95–99 in `daemon.go`)
  - Document in README that unsafe databases cannot be migrated to production

### Ephemeral Mode — Temporary Unlinked Database

**Area:** Data Persistence & Cleanup
- Files: `apps/gaia/daemon/daemon.go`, `apps/gaia/cmd/daemon.go`
- Risk: `--ephemeral` flag (requires `--unsafe`) creates a temporary database file that is unlinked at startup.
  - If daemon crashes, encrypted secrets are lost with no recovery path
  - Cleanup on shutdown may fail, leaving temp files (mode is checked but not enforced)
  - Interaction with audit logging unclear — audit logs in temp dir also disappear
- Current mitigation:
  - Requires `--unsafe` (explicit developer opt-in)
  - Intended for testing only, not production
- Recommendations:
  - Add tests verifying ephemeral database is cleaned up on shutdown
  - Document that audit logs are ephemeral too and not persisted
  - Add explicit warning if audit logging is enabled in ephemeral mode

### Timing Attack Prevention — Recently Added

**Area:** Passphrase Validation
- Files: `apps/gaia/daemon/daemon_crypto.go` (line ~180: constant-time comparison)
- Status: Recently hardened (`commit dad0d68`) to use `crypto/subtle.ConstantTimeCompare`
- Confidence: Good; uses Go standard library constant-time implementation
- Verification: Existing tests in `daemon/daemon_test.go` verify wrong passphrase rejection

### Memory Wiping — Sensitive Data Handling

**Area:** Secret Data Lifetime
- Files: `apps/gaia/internal/secutil/`, `apps/gaia/encrypt/`
- Status: Sensitive byte slices are zeroed via `secutil.WipeBytes(buf)` in defer blocks
- Coverage: Not all sensitive data paths have explicit tests for wiping
- Recommendation: Add explicit tests verifying `Wipe()` is called after key derivation and decryption

### Binary Download Security — Version Check

**Area:** Supply Chain Risk
- Files: `apps/gaia/cmd/version_check.go` (lines 261–290: `getLatestRelease`, 520–545: `downloadFile`, 547–571: `installReleaseArchive`)
- Risk:
  - Fetches latest release metadata and binary from GitHub without pinning versions
  - Checksum verification happens **after** extraction (line 573)
  - No validation of asset signatures; only SHA256 hash check against GitHub-hosted checksum file
  - If GitHub API or release assets are compromised, daemon downloads and installs untrusted binary
- Current mitigation:
  - Checksum file is downloaded from the same release (not third-party source)
  - SHA256 is cryptographically strong
  - Automated version check runs only on CLI startup, not daemon
- Recommendations:
  - Verify checksum **before** extraction (reorder lines 573–590)
  - Add GPG signature verification if releases are signed
  - Add rate limiting to version check (HTTP timeout exists but no global rate limit)
  - Consider moving to a separate update utility with reduced privileges

---

## Performance Bottlenecks

### TUI Refresh Rate vs. Responsiveness

**Area:** Terminal UI Animation & Status Updates
- Files: `apps/gaia/tui/update.go` (lines 25–27: tick interval), `apps/gaia/tui/splash.go` (animation)
- Current: `GaiaTuiTickInterval` defaults to 2 seconds (`config/config.go` line 145)
- Issue: Daemon status check runs every 2 seconds. If daemon is slow to respond, TUI appears unresponsive.
- Recommendation: Make tick interval configurable; consider adaptive updates (faster when waiting for async operations, slower when idle).

### BoltDB Lock Contention

**Area:** Concurrent Access to Secrets Database
- Files: `apps/gaia/daemon/daemon.go` (lines 74: `dbLock sync.RWMutex`)
- Current: Database operations are serialized behind a single `RWMutex`. Multiple clients waiting on reads or writes will block.
- Impact: Scales poorly with many concurrent clients.
- Recommendation: Profile database operations under load; consider transaction batching or sharding if contention is observed.

### Audit Logging Webhook Latency

**Area:** Audit Backend Performance
- Files: `apps/gaia/audit/backend_webhook.go`
- Risk: Webhook requests are blocking (HTTP POST). Slow external webhook can slow down secret operations.
- Recommendation: Add queue + async worker for webhook sends; implement per-webhook timeout and circuit breaker.

---

## Scaling Limits

### Single-Threaded gRPC Service

**Area:** Concurrent Client Connections
- Files: `apps/gaia/daemon/grpc_service.go`
- Current: gRPC service uses Go's native goroutine-per-request concurrency, which is efficient. However, all requests serialize on `dbLock` (BoltDB not concurrently safe).
- Limit: Peak throughput is limited by database transaction latency, not gRPC concurrency.
- Recommendation: Benchmark with realistic load; if bottleneck is database, consider:
  - Read replicas (not applicable to embedded BoltDB)
  - Caching layer for read-heavy workloads
  - Batching operations to reduce lock acquisitions

### BoltDB Maximum Database Size

**Area:** Secrets Storage
- Files: `apps/gaia/daemon/daemon.go` (database lifecycle)
- Current: BoltDB can handle multi-GB files, but seek time increases with size.
- Limit: No explicit size limit enforced; audit logs (especially webhook backend) can grow unbounded.
- Recommendation: Add quota enforcement or audit log retention policy to prevent unbounded growth.

### Certificate Expiry Management

**Area:** TLS Certificate Lifecycle
- Files: `apps/gaia/certs/generate.go`
- Current: Certificates are generated with configurable expiry (default 365 days). No automatic renewal.
- Risk: If certs expire and renewal is missed, daemon cannot serve clients.
- Recommendation: Add periodic renewal task or warning logs 30 days before expiry.

---

## Known Issues & Workarounds

### No Issue Tracking Comments Found

**Status:** Code review found no `TODO`, `FIXME`, or `HACK` comments in main codebase.
- This is positive but means issues may be tracked externally (GitHub issues, project board).
- Recommendation: Consider adding comments for known limitations or future refactors.

### Unsafe Mode Database Stickiness

**Issue:** Once a database is created with `--unsafe`, it can only be started with `--unsafe`. Forgetting the flag results in a clear error.
- Files: `apps/gaia/daemon/daemon.go` (lines 31–32: `unsafeModeKey`, startup validation)
- Workaround: If you need to convert unsafe → safe, delete the database and reinitialize without `--unsafe`.
- This is intentional by design; no action needed.

---

## Dependencies at Risk

### Charmbracelet TUI Libraries — Active but Rapidly Evolving

**Risk:** Multiple Charmbracelet dependencies (`bubbles`, `bubbletea`, `huh`, `lipgloss`) are actively developed.
- Impact: Updates may introduce breaking changes to the TUI
- Files affected: `apps/gaia/tui/`
- Current versions: `bubbletea` v1.3.10, `huh` v0.8.0, `lipgloss` v1.1.0
- Recommendation: Pin versions in `go.mod`; test TUI after updates. Monitor breaking changes in Charmbracelet changelogs.

### Go Protobuf & gRPC — Generally Stable

**Status:** `google.golang.org/protobuf` v1.36.11, `google.golang.org/grpc` v1.81.1 are mature and well-maintained.
- No imminent risks identified.

### BoltDB (bbolt) — Mature but Not Actively Developed

**Status:** `go.etcd.io/bbolt` v1.4.3 is mature and used in production by many projects.
- Maintenance is infrequent but security patches are applied.
- No action needed.

### Sigstore & Certificate Transparency

**Risk:** `github.com/sigstore/sigstore-go` v1.2.1 is used for binary signature verification (in version check).
- Dependency tree is large; security patches are applied.
- Recommendation: Keep up to date; monitor for CVEs.

---

## Architectural Debt

### Monolithic Update Handler

**Issue:** `tui/update.go` combines all message dispatch logic in a single 982-line function.
- Root cause: Bubbletea's `Update` function signature doesn't enforce modularity
- Cost: High cyclomatic complexity, difficult to test, hard to navigate
- Fix approach: Refactor into per-screen message handlers + router
- Priority: **Medium** (impacts maintainability, not correctness)

### Unsafe Mode as a Permanent Database Flag

**Issue:** Once created in unsafe mode, a database is locked into unsafe mode forever.
- Root cause: Design decision to prevent silent transitions between safe/unsafe
- Trade-off: Simplifies threat model but means dev databases cannot become production databases
- Fix approach: Accept this trade-off; no change needed (this is intentional)
- Documentation: Ensure README clarifies this

### No Integration Tests for CLI Commands

**Issue:** CLI commands (secrets, clients, policy, certs, rotate) are not integration-tested.
- Root cause: TUI and daemon are harder to test than isolated CLI logic
- Cost: Regressions in user-facing commands can slip through
- Fix approach: Add integration test suite that starts daemon, runs CLI commands, verifies state
- Priority: **High**

---

## Missing Test Coverage — Critical Paths

| Area | What's Missing | Files | Priority |
|------|---|---|---|
| Secrets CRUD | Tests for add/get/update/delete via gRPC | `daemon/daemon_secrets.go`, `daemon/grpc_service.go` | **High** |
| Access Control | Policy enforcement is tested but edge cases (glob matching, admin bypass) need coverage | `apps/gaia/policy/policy_test.go` | **Medium** |
| Certificate Lifecycle | Generation and validation are tested, but expiry/renewal scenarios are untested | `apps/gaia/certs/certs_test.go` | **Medium** |
| Audit Logging | File backend tested, webhook backend has no end-to-end test | `apps/gaia/audit/backend_webhook.go` | **Medium** |
| Configuration Loading | Config loading and defaults are tested, but invalid config handling may have gaps | `apps/gaia/config/` | **Low** |
| Encryption | Core encrypt/decrypt tested, but edge cases (corrupted data, truncated ciphertext) need coverage | `apps/gaia/encrypt/` | **Medium** |

---

## Recommendations — Priority Order

1. **[HIGH] Add CLI Command Integration Tests** — 21 source files in `cmd/` with only 3 test files. Create integration test suite that starts daemon, runs commands, verifies output.

2. **[HIGH] Refactor TUI Update Handler** — 982-line function with 103 case branches. Split into per-screen handlers + message router.

3. **[HIGH] Add TUI Unit Tests** — Only 1 test file for 18 source files in `tui/`. Add tests for screen transitions and state management.

4. **[MEDIUM] Security-Focused Testing** — Add tests for unsafe mode enforcement, memory wiping, timing attack prevention.

5. **[MEDIUM] Audit Webhook Testing** — Add end-to-end test for webhook backend with mock HTTP server.

6. **[MEDIUM] Binary Download Security** — Verify checksum before extraction in `version_check.go`.

7. **[LOW] Document Unsafe Mode Limitations** — Clarify in README that unsafe databases cannot be promoted to production.

---

*Concerns audit: 2026-08-08*
