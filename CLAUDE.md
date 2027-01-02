# CLAUDE.md — Gaia Codebase Guide

## Project Overview

**Gaia** is a self-hosted secrets management daemon. It exposes a gRPC API over mTLS, stores secrets encrypted at rest in an embedded BoltDB database, and ships a CLI, interactive TUI, and client libraries for Go, Rust, and JavaScript/TypeScript.

Repository: `github.com/stain-win/gaia`

Product documentation lives on the docs site, not in this file: [Concepts](https://stain-win.github.io/concepts) (architecture and security model), [Configuration](https://stain-win.github.io/reference/config), [Deployment](https://stain-win.github.io/deployment), [Client libraries](https://stain-win.github.io/reference/clients), [Releasing](https://stain-win.github.io/contributing/releasing), [Working on the docs site](https://stain-win.github.io/contributing/docs-site).

---

## Repository Layout

```
gaia/
├── apps/gaia/          # Main Go application (daemon + CLI + TUI)
│   ├── audit/          # Audit logging backends (file, internal, webhook)
│   ├── certs/          # TLS certificate generation and management
│   ├── cmd/            # Cobra CLI commands
│   ├── config/         # Configuration loading/validation
│   ├── daemon/         # Core daemon logic and gRPC service implementations
│   ├── encrypt/        # AES-256-GCM encryption, scrypt key derivation
│   ├── internal/       # Private packages (see Key Packages)
│   ├── log/            # Custom slog-based logging with rotation
│   ├── policy/         # Authorization and access control
│   ├── proto/          # Generated protobuf Go code (do not edit manually)
│   ├── tui/            # Bubbletea terminal UI
│   ├── go.mod
│   └── main.go
├── apps/docs/          # The docs site (Next.js/Nextra), the product documentation
├── libs/
│   ├── go/             # Go client library
│   ├── js/             # TypeScript/JavaScript client library (npm)
│   └── rust/           # Rust async client library (crates.io)
├── proto/
│   ├── gaia.proto      # Admin + full service definitions
│   └── gaia-client.proto  # Client-only service definition (for lib consumers)
├── deploy/
│   ├── docker/         # Docker Compose setup and Dockerfiles
│   ├── ansible/        # Ansible playbooks for production deployment
│   └── systemd/        # systemd service unit files
├── examples/           # Example configs and policy templates
├── harness/            # Core-value test harness (read its README before any change)
├── demo/               # Terminal demo recording
├── scripts/            # Build/utility scripts
├── .github/workflows/  # GitHub Actions (ci.yml, release.yml)
├── Makefile
├── gaia-config.template.yaml
└── .goreleaser.yaml
```

---

## Security rules

### Security Boundaries — What Must NOT Change

| Concern | Safe mode | Unsafe mode |
|---------|-----------|-------------|
| AES-256-GCM encryption at rest | Yes | Yes (unchanged) |
| mTLS transport | Yes | Yes (unchanged) |
| Memory wiping (`secutil.WipeBytes`) | Yes | Yes (unchanged) |
| Audit logging | Yes | Yes (unchanged) |
| scrypt (key derivation) | `N=2^17` (strong) | `N=2^15` (faster, via `DeriveKeyLegacy`) |
| Passphrase entropy check | Enforced | Bypassed |
| Rate-limiting on unlock | Yes | Yes (unchanged) |
| DB flag sticky | N/A | Written at init; checked at every start |

The unsafe flag must **never** disable mTLS, skip certificate generation, or
remove memory wiping. Those features must remain fully active.

### Unsafe mode and the database

Rules enforced at startup in `daemon/daemon_lifecycle.go` (`checkUnsafeModeConsistency`):

| DB has `unsafeModeKey` | `--unsafe` flag passed | Action |
|------------------------|------------------------|--------|
| No                     | No                     | Normal safe start — proceed |
| No                     | Yes                    | Error: db is safe, cannot start unsafe |
| Yes                    | No                     | Error: db is unsafe, must pass `--unsafe` |
| Yes                    | Yes                    | Unsafe start — proceed with warning |

**There is no migration path from unsafe to safe.** If a developer needs a
production database they must run `gaia init` fresh (without `--unsafe`).

### Rules that go with the tables

- The daemon starts locked, keeps the master key only in memory, and serves only mTLS connections. The admin service needs an admin certificate.
- Unsafe mode is entered only from the command line (`--unsafe`, or `gaia dev`). No config file or environment variable may enable unsafe mode, and it must not change any code path that did not opt in.
- Every unsafe start prints the warning banner to stderr.
- The unsafe directory and its `certs/` are created with mode 0700.
- Unlock picks the key derivation from the version stored in the database. It never tries both.
- The cryptography stays AES-256-GCM and scrypt. Unsafe mode reuses the existing `encrypt.DeriveKeyLegacy`. Do not invent new crypto parameters.

---

## Development Workflows

### Prerequisites

- Go 1.26+
- `protoc` (Protocol Buffers compiler)
- `protoc-gen-go` and `protoc-gen-go-grpc` plugins
- Node.js / npm (for the JS client and the docs site)
- Rust / Cargo (for Rust client only)

Install Go protoc plugins:

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

### Common Make Targets

| Target | Description |
|--------|-------------|
| `make all` | Compile proto + build binary (default) |
| `make build` | Build binary for current OS/arch → `bin/gaia` |
| `make test` | Run all Go tests (`cd apps/gaia && go test ./...`) |
| `make protoc` | Regenerate `apps/gaia/proto/*.pb.go` from `proto/gaia.proto` |
| `make proto-generate` | Regenerate every file that comes from a `.proto`, all libraries included |
| `make cross-build` | Build for linux/darwin/windows × amd64/arm64 |
| `make clean` | Remove all build artifacts and generated proto files |
| `make build-js-client` | Build the TypeScript client library |
| `make protoc-client-go` | Generate Go client library proto bindings |
| `make protoc-client-js` | Copy proto file for JS dynamic loading |
| `make docs-generate` | Write the generated docs pages |
| `make docs-check-drift` | Fail if a generated docs file is stale (it rewrites files: commit first) |
| `make docs-up` / `docs-verify` / `docs-down` | Run, check and stop the docs container |

### Running Tests

```bash
# All Go tests
make test

# Single package
cd apps/gaia && go test ./daemon/... -v

# With race detector
cd apps/gaia && go test -race ./...

# JavaScript client tests
cd libs/js && npm test

# Rust client tests
cd libs/rust && cargo test --locked

# Docs site tests
npm --prefix apps/docs test
```

### Building

```bash
# Local build
make build        # outputs bin/gaia

# Cross-compile
make cross-build  # outputs bin/cross-build/gaia-<os>-<arch>
```

### Protobuf Regeneration

Always regenerate after editing any `.proto` file:

```bash
make proto-generate        # all of the below, and the Rust library
make protoc                # main app proto
make protoc-client-go      # Go client lib proto
make protoc-client-js      # copy proto for JS lib
```

**Never manually edit files in `apps/gaia/proto/`** — they are generated.

---

## Key Packages

### `apps/gaia/daemon`

The core of the application.

- `daemon.go` — the `Daemon` struct and shared helpers; `daemon_lifecycle.go` (start and stop), `daemon_crypto.go` (unlock, lock, rotation), `daemon_clients.go` and `daemon_secrets.go` (CRUD).
- `grpc_service.go` — implements the `GaiaAdmin` and `GaiaClient` gRPC service interfaces.
- `admin_auth.go` — the interceptor that guards the admin service.
- Business logic lives here; `cmd/` is thin wiring around it.

### `apps/gaia/cmd`

Cobra-based CLI:

| File | Commands |
|------|----------|
| `root.go` | `gaia` (no command opens the TUI) |
| `daemon.go` | `gaia start`, `stop`, `restart`, `status` |
| `state.go` | `gaia lock`, `unlock` |
| `init.go` | `gaia init` (first-run setup) |
| `setup.go` | `gaia setup` (interactive TUI setup) |
| `dev.go` | `gaia dev` (one-command unsafe development daemon) |
| `doctor.go` | `gaia doctor` |
| `secrets.go` | `gaia secrets import`, `export` |
| `clients.go` | `gaia clients register`, `revoke` |
| `policy.go` | `gaia policy list`, `get`, `set`, `delete`, `validate` |
| `certs.go` | `gaia certs create-ca`, `create-server`, `create-client`, `generate` |
| `rotate.go` | `gaia rotate-password` |
| `exec.go` | `gaia exec` |
| `config_paths.go` | `gaia config paths` |
| `version.go` | `gaia version`, `update` |

### `apps/gaia/tui`

Bubbletea MVC terminal UI. Follow existing message-passing patterns:

- `model.go` — `Model` struct and `Update` function (message dispatch).
- `view.go` — `View` function (rendering).
- Feature-specific files (`policy.go`, `list_records.go`, etc.) add sub-models and messages.
- Use `tea.Cmd` for async operations; never block in `Update`.

### `apps/gaia/encrypt`

- `encrypt.go` — AES-256-GCM encrypt/decrypt helpers and scrypt key derivation.
- `utils.go` — passphrase validation.
- Always call the wipe helpers from `internal/secutil` after handling derived keys.

### `apps/gaia/policy`

JSON-serialisable policy rules stored per-client. Capabilities: `read`, `write`, `delete`, `list`.
Path matching follows `client/namespace/secret` glob patterns.

### `apps/gaia/audit`

Three backends implement a common `AuditLogger` interface:

- `file` — append-only JSONL log file.
- `internal` — records stored in BoltDB audit bucket.
- `webhook` — HTTP POST to a configured endpoint.

### `apps/gaia/internal`

Private utilities that must not be imported outside this module:

- `grpcclient/` — shared gRPC dial helpers (mTLS config).
- `validation/` — `ValidateName`, `ValidateKey` with regex rules.
- `errors/` — typed error wrappers.
- `secutil/` — `WipeBytes` and `WipeString` memory zeroing.
- `errorcatalog/` — the error messages a user can meet, with cause and fix (source of the troubleshooting table).
- `docgen/`, `docmeta/` — the generator of the committed docs pages.

---

## Conventions and Patterns

### Go Code Style

- Follow standard Go conventions (`gofmt`, `go vet`).
- Error wrapping: use `fmt.Errorf("context: %w", err)` — do not discard errors.
- Typed errors are in `internal/errors/`; prefer them over raw `errors.New` for domain errors.
- Name validation is enforced at the gRPC handler level via `internal/validation`.

### Sensitive Data Handling

- **Always zero secrets from memory** using `secutil.WipeBytes(buf)` in a `defer` immediately after allocating a sensitive byte slice.
- Never log secret values — the audit system has a redaction layer; check `audit/redactor.go` before adding new log fields.
- Passphrases must pass strength validation (`wagslane/go-password-validator`) before acceptance.

### Protobuf Changes

1. Edit `proto/gaia.proto` (or `proto/gaia-client.proto` for client-facing changes).
2. Run `make proto-generate`.
3. Implement any new RPC methods in `daemon/grpc_service.go`.
4. Add corresponding CLI commands in `cmd/`.
5. Update client libraries if the client proto changed.

### Adding a New CLI Command

1. Create or extend a file in `apps/gaia/cmd/`.
2. Register the command in the parent command's `init()` or `AddCommand()` call.
3. Use `grpc_client.go` helpers for daemon communication — do not create ad-hoc connections.
4. Keep command files thin; business logic belongs in `daemon/`.
5. Run `make docs-generate` and commit the generated reference pages.

### Adding a New TUI Screen

1. Define a new message type and sub-model in a dedicated file under `tui/`.
2. Handle the message in `model.go`'s `Update` switch.
3. Render via `view.go` or a dedicated `view` method.
4. Use `lipgloss` for styling; follow the existing style constants in `tui/styles.go`.

### Test Conventions

- Test files live alongside source files (`*_test.go`).
- Use table-driven tests for functions with multiple input variants.
- Daemon tests in `daemon/daemon_test.go` open a BoltDB file under `t.TempDir()` — never write outside it.
- Security-sensitive tests (encryption, cert generation) must cover both happy paths and known-bad inputs.

---


A fresh checkout has no root `package.json`, so `nx` is not installed in it. There, use the Make targets above instead.

<!-- nx configuration start-->
<!-- Leave the start & end comments to automatically receive updates. -->

## General Guidelines for working with Nx

- For navigating/exploring the workspace, invoke the `nx-workspace` skill first - it has patterns for querying projects, targets, and dependencies
- When running tasks (for example build, lint, test, e2e, etc.), always prefer running the task through `nx` (i.e. `nx run`, `nx run-many`, `nx affected`) instead of using the underlying tooling directly
- Prefix nx commands with the workspace's package manager (e.g., `pnpm nx build`, `npm exec nx test`) - avoids using globally installed CLI
- You have access to the Nx MCP server and its tools, use them to help the user
- For Nx plugin best practices, check `node_modules/@nx/<plugin>/PLUGIN.md`. Not all plugins have this file - proceed without it if unavailable.
- NEVER guess CLI flags - always check nx_docs or `--help` first when unsure

## Scaffolding & Generators

- For scaffolding tasks (creating apps, libs, project structure, setup), ALWAYS invoke the `nx-generate` skill FIRST before exploring or calling MCP tools

## When to use nx_docs

- USE for: advanced config options, unfamiliar flags, migration guides, plugin configuration, edge cases
- DON'T USE for: basic generator syntax (`nx g @nx/react:app`), standard commands, things you already know
- The `nx-generate` skill handles generator discovery internally - don't call nx_docs just to look up generator syntax


<!-- nx configuration end-->

# context-mode — MANDATORY routing rules

You have context-mode MCP tools available. These rules are NOT optional — they protect your context window from flooding. A single unrouted command can dump 56 KB into context and waste the entire session.

## BLOCKED commands — do NOT attempt these

### curl / wget — BLOCKED
Any Bash command containing `curl` or `wget` is intercepted and replaced with an error message. Do NOT retry.
Instead use:
- `ctx_fetch_and_index(url, source)` to fetch and index web pages
- `ctx_execute(language: "javascript", code: "const r = await fetch(...)")` to run HTTP calls in sandbox

### Inline HTTP — BLOCKED
Any Bash command containing `fetch('http`, `requests.get(`, `requests.post(`, `http.get(`, or `http.request(` is intercepted and replaced with an error message. Do NOT retry with Bash.
Instead use:
- `ctx_execute(language, code)` to run HTTP calls in sandbox — only stdout enters context

### WebFetch — BLOCKED
WebFetch calls are denied entirely. The URL is extracted and you are told to use `ctx_fetch_and_index` instead.
Instead use:
- `ctx_fetch_and_index(url, source)` then `ctx_search(queries)` to query the indexed content

## REDIRECTED tools — use sandbox equivalents

### Bash (>20 lines output)
Bash is ONLY for: `git`, `mkdir`, `rm`, `mv`, `cd`, `ls`, `npm install`, `pip install`, and other short-output commands.
For everything else, use:
- `ctx_batch_execute(commands, queries)` — run multiple commands + search in ONE call
- `ctx_execute(language: "shell", code: "...")` — run in sandbox, only stdout enters context

### Read (for analysis)
If you are reading a file to **Edit** it → Read is correct (Edit needs content in context).
If you are reading to **analyze, explore, or summarize** → use `ctx_execute_file(path, language, code)` instead. Only your printed summary enters context. The raw file content stays in the sandbox.

### Grep (large results)
Grep results can flood context. Use `ctx_execute(language: "shell", code: "grep ...")` to run searches in sandbox. Only your printed summary enters context.

## Tool selection hierarchy

1. **GATHER**: `ctx_batch_execute(commands, queries)` — Primary tool. Runs all commands, auto-indexes output, returns search results. ONE call replaces 30+ individual calls.
2. **FOLLOW-UP**: `ctx_search(queries: ["q1", "q2", ...])` — Query indexed content. Pass ALL questions as array in ONE call.
3. **PROCESSING**: `ctx_execute(language, code)` | `ctx_execute_file(path, language, code)` — Sandbox execution. Only stdout enters context.
4. **WEB**: `ctx_fetch_and_index(url, source)` then `ctx_search(queries)` — Fetch, chunk, index, query. Raw HTML never enters context.
5. **INDEX**: `ctx_index(content, source)` — Store content in FTS5 knowledge base for later search.

## Subagent routing

When spawning subagents (Agent/Task tool), the routing block is automatically injected into their prompt. Bash-type subagents are upgraded to general-purpose so they have access to MCP tools. You do NOT need to manually instruct subagents about context-mode.

## Output constraints

- Keep responses under 500 words.
- Write artifacts (code, configs, PRDs) to FILES — never return them as inline text. Return only: file path + 1-line description.
- When indexing content, use descriptive source labels so others can `ctx_search(source: "label")` later.

## ctx commands

| Command | Action |
|---------|--------|
| `ctx stats` | Call the `ctx_stats` MCP tool and display the full output verbatim |
| `ctx doctor` | Call the `ctx_doctor` MCP tool, run the returned shell command, display as checklist |
| `ctx upgrade` | Call the `ctx_upgrade` MCP tool, run the returned shell command, display as checklist |
