# External Integrations

**Analysis Date:** 2026-08-08

## APIs & External Services

**GitHub Actions (CI/CD):**
- Uses GitHub-hosted runners (ubuntu-latest) for all CI/CD jobs
- Workflows: `.github/workflows/ci.yml` (test/build/lint) and `.github/workflows/release.yml` (publishing)

**Sigstore (Keyless Code Signing):**
- Service: Sigstore OIDC identity tokens for cosign
- Purpose: Keyless signing of release artifacts (binaries, checksums)
- Config: `.github/workflows/release.yml` uses `sigstore/cosign-installer@v3`
- Verification: `cosign verify-blob --bundle` (certificate identity-regexp validation)
- Trust: GitHub Actions OIDC issuer (`https://token.actions.githubusercontent.com`)

**GoReleaser:**
- Service: Release automation and cross-platform binary builds
- Config: `.goreleaser.yaml`
- Features: Multi-OS/arch builds, checksumming, GitHub Release creation, changelog generation
- Signing: Integration with cosign for Sigstore signing

## Data Storage

**Databases:**
- **BoltDB (embedded)** (`go.etcd.io/bbolt v1.4.3`)
  - Location: Database file path (default OS-specific: `/var/lib/gaia/gaia.db` on Linux, platform defaults on macOS/Windows)
  - Configuration: `daemon.db_file` in `gaia-config.yaml`
  - Buckets: `secrets`, `clients`, audit log (if internal backend enabled)
  - Encryption: At-rest AES-256-GCM encryption (master key derived via scrypt)
  - No external service required — embedded, self-contained

**File Storage:**
- **Local filesystem only** (no cloud integrations)
- Certificate files: `tls.certs_directory` (default OS-specific paths)
- Log files: `log.file_path` (optional rotating file logs via lumberjack)
- Audit logs: File backend option writes to local rotating file

**Caching:**
- Not applicable — no caching layer (responses computed on-demand)

## Authentication & Identity

**Auth Provider:**
- **Custom mTLS-based** (mutual TLS)
- No external OAuth/OIDC provider for daemon access

**Mechanism:**
- Self-signed X.509 certificate hierarchy (RSA-4096 CA, RSA-2048/ECDSA client certs)
- Server certificate and key (`server.crt`, `server.key`) for daemon TLS listener
- Admin client certificates (`gaia_client.crt`, `gaia_client.key`) for CLI/TUI privileged access
- Client certificates issued by daemon CA for application clients
- Certificate generation: Built-in during `gaia init` (no external CA required)

**Policy-Based Access Control:**
- Location: `apps/gaia/policy/` package
- Storage: JSON-serialized per-client policies in BoltDB
- Capabilities: `read`, `write`, `delete`, `list` with glob-pattern matching on `client/namespace/secret` paths
- Enforcement: At gRPC handler level in `apps/gaia/daemon/grpc_service.go`

## Monitoring & Observability

**Error Tracking:**
- Not integrated — errors logged locally only

**Logs:**
- **Approach:**
  - Structured slog-based logging (`apps/gaia/log/`)
  - Rotating file logs via lumberjack (configurable size/retention)
  - Audit logging with sensitive data redaction (HashiCorp Vault-style)

**Audit Logging Backends:**
- **File backend:** Rotating JSONL logs (configurable path, size, rotation)
  - Use case: Docker/container environments (stdout to ELK/Splunk)
  - Config: `audit.backends[].type = "file"` with path, max_size_mb, max_backups, max_age_days
- **Internal backend:** BoltDB audit bucket storage
  - Use case: "It just works" experience without external services
  - Config: `audit.backends[].type = "internal"` with retention_days
- **Webhook backend:** HTTP POST to external SIEM endpoint
  - Use case: Real-time integration with SIEM (Splunk, Elastic, Datadog, etc.)
  - Config: `audit.backends[].type = "webhook"` with URL, rate_limit_per_sec, timeout_seconds, custom headers
  - Redaction: Sensitive fields automatically HMAC-hashed before transmission (`audit.hmac_key` configuration)

**OpenTelemetry (Minimal):**
- Dependencies present: `go.opentelemetry.io/otel`, `go.opentelemetry.io/otel/metric`, `go.opentelemetry.io/otel/trace`
- Status: Included in dependency tree but not actively used in daemon code (transitive from sigstore-go)

## CI/CD & Deployment

**Hosting:**
- **GitHub** (repository and actions)
- **npm registry** (JavaScript client publishing)
- **crates.io** (Rust client publishing)
- **GitHub Releases** (binary distribution)

**CI Pipeline (.github/workflows/ci.yml):**
- **Triggers:** Push to main/develop, pull requests
- **Jobs:**
  1. **check-client-proto-sync** — Verify libs/js and libs/rust proto copies match source
  2. **test** — Run Go tests, govulncheck vulnerability scan
  3. **build** — Cross-compile for all platforms
  4. **lint** — golangci-lint v2.11.1 on apps/gaia directory
- **Artifact Upload:** Binary uploaded via `actions/upload-artifact@v4`

**Release Pipeline (.github/workflows/release.yml):**
- **Trigger:** Git tag push (`v*`)
- **Jobs:**
  1. **release** — GoReleaser: builds, signs, creates GitHub Release
  2. **check-libs-changes** — Detects if libs/ directory changed since previous tag
  3. **publish-npm** — Publishes to npm registry (if libs changed)
     - Node.js 24.x setup with `actions/setup-node@v6`
     - Registry: `https://registry.npmjs.org`
     - dist-tag: `latest` (stable) or `next` (pre-release)
  4. **publish-crates** — Publishes to crates.io (if libs changed)
     - Regenerates Rust proto code via `tonic-build`
     - Caches Cargo registry/index
     - Token auth: `secrets.CARGO_TOKEN`

**Secrets Required:**
- `GITHUB_TOKEN` — GitHub Actions automatic token (no explicit secret needed)
- `CARGO_TOKEN` — Crates.io publishing token (manually configured in GitHub Settings)

## Environment Configuration

**Config File:**
- Location: Platform-specific defaults or via `--config` flag
  - Linux: `/etc/gaia/gaia-config.yaml`
  - macOS: `~/Library/Application Support/Gaia/gaia-config.yaml`
  - Windows: `%APPDATA%\Gaia\gaia-config.yaml`
- Template: `gaia-config.template.yaml` (comprehensive with examples)
- Format: YAML with sections for daemon, logging, TLS, audit, client settings

**Environment Variable Overrides:**
- All config values can be overridden via `GAIA_*` prefix environment variables
- Examples:
  - `GAIA_LISTEN_ADDR="127.0.0.1:50052"`
  - `GAIA_LOG_LEVEL="debug"`
  - `GAIA_CERTS_DIR="/custom/certs"`

**Secrets Location:**
- Database master key: Derived from passphrase at unlock time (not persisted)
- Private keys: `tls.certs_directory` (default OS-specific, must be secured with 0700 permissions)
- mTLS certificates: Same directory as keys
- Audit HMAC key: Configured in `audit.hmac_key` (auto-generated if omitted)
- No secrets stored in `.env` or source code

## Webhooks & Callbacks

**Incoming Webhooks:**
- Not supported — Gaia is a daemon that services requests only

**Outgoing Webhooks:**
- **Audit webhook backend** (optional, disabled by default)
  - Endpoint: Configurable via `audit.backends[].path` (HTTPS URL)
  - Trigger: On every audit-eligible operation (request/response logging)
  - Payload: JSONL audit entries (Who, What, When, Where)
  - Rate limiting: Configurable `rate_limit_per_sec` option
  - Headers: Custom headers via `headers` configuration (e.g., authorization token)
  - Example: `https://siem.example.com/gaia/audit`

**No Callbacks:**
- Gaia does not call back into client applications
- All communication is request-response driven by clients

## Library Publishing

**npm (JavaScript Client):**
- **Registry:** npmjs.org
- **Package name:** `@stain-win/gaia-client`
- **Trigger:** Release workflow on libs/ changes
- **Version:** Extracted from git tag (`v*` → npm version without `v` prefix)
- **Access:** Public (configured in `libs/js/package.json` publishConfig)

**crates.io (Rust Client):**
- **Registry:** crates.io
- **Crate name:** `gaia-client`
- **Trigger:** Release workflow on libs/ changes
- **Version:** Extracted from git tag, updated in `Cargo.toml`
- **Auth:** `secrets.CARGO_TOKEN` (requires manual GitHub Actions secret setup)
- **Features:** `regenerate-proto` feature for optional proto code regeneration

---

*Integration audit: 2026-08-08*
