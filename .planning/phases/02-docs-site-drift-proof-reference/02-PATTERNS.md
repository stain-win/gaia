# Phase 2: Docs Site & Drift-Proof Reference - Pattern Map

**Mapped:** 2026-12-15
**Files analyzed:** 14 (new/modified groups)
**Analogs found:** 10 / 14 (all analog paths verified git-tracked)
**Caveat:** 02-RESEARCH.md (85 KB) was only partially readable in this pass (the tool returned only a fragment); file list is derived mainly from 02-CONTEXT.md decisions. Planner should reconcile with RESEARCH.md file names.

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match |
|---|---|---|---|---|
| `apps/gaia/tools/docgen/` (Go generator: CLI, proto, config, doctor stubs) | utility | transform/batch | `apps/gaia/cmd/help_test.go` (cobra tree walk) + `proto/gaia.proto` | partial |
| `apps/gaia/config/config.go` (add doc/env struct tags) | config | transform | itself, lines 18-29 and 395-415 | exact |
| `apps/gaia/daemon/doctor.go` (`docsURLHost` ldflags) | config | build-time inject | `Makefile` LDFLAGS | exact |
| `Makefile` (`docs-generate`, docs host ldflag, image targets) | config | batch | `Makefile` lines 20-26 | exact |
| `.goreleaser.yaml` (ldflags docs host) | config | build | its existing `-X cmd.version` ldflags | exact |
| `.github/workflows/ci.yml` (docs-drift job + container check job) | config | CI gate | job `check-client-proto-sync` (lines 14-30) | exact |
| `apps/docs/` (Nextra 4.6.x / Next 16.1.x app, content, `_meta`) | component | static export | `playground/web` | role-match |
| `apps/docs/.../*.md(x)` generated reference | generated | transform | none (new) | none |
| MDX allowlist build check + `.md` sibling generator + `llms.txt`/`llms-full.txt` generator (Node) | utility | transform | none (research prototype, RESEARCH.md line ~547) | none |
| `deploy/docker/Dockerfile.docs` | config | build | `deploy/docker/Dockerfile.daemon`, `playground/web/Dockerfile` | role-match |
| `deploy/docker/docker-compose.docs.yml` + generated `Caddyfile` | config | request-response | `deploy/docker/docker-compose.yml` | role-match |
| URL manifest + redirects file + CI check script | config/test | batch | `check-client-proto-sync` shell gate | partial |
| `apps/gaia/cmd/clients.go` (`--json` purity fix, line ~268) | controller | request-response | `apps/gaia/cmd/doctor.go` (`--json` contract) | exact |
| `apps/gaia/cmd/daemon.go` / `daemon/daemon_lifecycle.go` (signal handler) | service | event-driven | existing graceful stop path in `daemon_lifecycle.go` | role-match |
| Go tests for generator and the above | test | - | `apps/gaia/cmd/help_test.go` | role-match |

## Pattern Assignments

### Go generator tool (`apps/gaia/tools/docgen/`)
**Analog:** `apps/gaia/cmd/help_test.go` (walks commands via package-level `*cobra.Command` vars; flag snapshot checks `cmd.Hidden`).
- Commands are package vars (`rootCmd`, `doctorCmd`, `startCmd`...) wired in `init()` with `rootCmd.AddCommand(...)` (`cmd/root.go:102+`). The generator cannot import `cmd` internals from outside the module path `apps/gaia/cmd` unless exported; either place generator inside package `cmd` (e.g. `cmd/docgen.go` hidden command `gaia docs generate`) or add an exported `cmd.RootCommand()` accessor. The tool lives in module `apps/gaia` (one go.mod), so `apps/gaia/tools/docgen` can import `github.com/stain-win/gaia/apps/gaia/cmd` if an accessor is exported (`internal/` rules do not block it).
- Skip/mark hidden: help_test asserts entry points must not be Hidden; generator should iterate `cmd.Commands()`, honor `cmd.Hidden`, sort by `Name()` for determinism, and read `Use/Short/Long/Flags()` (`pflag.VisitAll`).
- Signpost convention: `Long` contains literal `Use this when:` / `Use instead:` (help_test.go:13-16); render these as headed sections.
- Proto parsing: no existing parser; `proto/gaia.proto` services are `service GaiaAdmin { rpc X(Req) returns (Resp); }`. Parse with a small text parser or `github.com/bufbuild/protocompile` / generated descriptors (`apps/gaia/proto/*.pb.go` file descriptor via `proto.File_...`). Comments are the doc source.
- Determinism: sort everything, no timestamps/commit (D-16).

### `apps/gaia/config/config.go`
**Analog (struct fields)** lines 18-29:
```go
ListenAddr string        `yaml:"listen_addr"` // Combines host and port
DBFile     string        `yaml:"db_file"`
Level      string `yaml:"level"` // Log level: debug, info, warn, error
```
Add tags beside yaml, e.g. `` `yaml:"listen_addr" doc:"..." env:"GAIA_LISTEN_ADDR"` ``. Generator must fail on exported yaml field with no `doc` tag (D-15).
**Env cross-check** (lines 395-415): overrides are imperative, e.g.
```go
if listenAddr := os.Getenv("GAIA_LISTEN_ADDR"); listenAddr != "" { cfg.Daemon.ListenAddr = listenAddr }
```
and the comment says "exactly the same seven GAIA_ variables... no eighth, ever". Mechanical guarantee: a Go test that parses `config.go` (go/ast) for `os.Getenv("GAIA_...")` literals and asserts the set equals the set of `env:` tags (copy test style from help_test.go). Per-OS default paths come from functions near lines 161-263 (`APPDATA` branches); provenance (`Provenance`, `SourceEnv`) documents flag-vs-config precedence.

### `daemon/doctor.go` + Makefile + goreleaser (host injection, D-03)
**Analog:** `Makefile` lines 24-26:
```make
LDFLAGS := -s -w \
	-X '$(VERSION_PKG).version=$(GIT_VERSION)' \
	-X '$(VERSION_PKG).gitCommit=$(GIT_COMMIT)' \
	-X '$(VERSION_PKG).buildDate=$(BUILD_DATE)'
```
Add `-X 'github.com/stain-win/gaia/apps/gaia/daemon.docsURLHost=$(DOCS_HOST)'` with `DOCS_HOST ?= https://docs.gaia.dev`. `docsURLHost` is already a `var` (doctor.go:46) and its comment documents this exact -X form; only the host may change, `docsURL()` path shape `/troubleshooting/<check-id>` is locked. Mirror the same `-X` in `.goreleaser.yaml` ldflags. Note `Dockerfile.daemon` builds with plain `-ldflags="-w -s"` (no version flags); decide whether to add.
**Doctor stub-page source (D-07):** check ids at `doctor.go:30-36` (`CheckIDDaemonReachable`, `CheckIDDatabaseUnlocked`, `CheckIDCertValid`, `CheckIDCertPermissions`) plus `CheckIDPolicyAccess` (used in `doctor_daemon_checks.go:223`). Remediation commands live in `doctor_daemon_checks.go` (`DocsURL: docsURL(...)` at 129,180,223,305). Generator needs an exported registry listing id, description, remediation; if none exists, add an exported accessor in `daemon` (small refactor).

### `.github/workflows/ci.yml` docs-drift job
**Analog:** `check-client-proto-sync` lines 14-30:
```yaml
  check-client-proto-sync:
    name: Check client proto sync
    runs-on: ubuntu-latest
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
      - name: Verify ...
        run: |
          status=0
          for copy in ...; do
            if ! diff -u proto/gaia-client.proto "$copy"; then
              echo "::error::$copy is out of sync ... run 'cp ...' and commit it"
              status=1
            fi
          done
          exit $status
```
Copy: checkout, setup-go (`actions/setup-go@v5`, go-version '1.25' as in `test` job), `make docs-generate`, then `git diff --exit-code` with `::error::` message naming changed files (`git diff --name-only`) and `run 'make docs-generate' and commit`. Second job: build image, `docker run`, curl-based checks (llms.txt follow, content types, Accept negotiation, manifest) against running Caddy (D-13). Add to triggers already on main/develop.

### `apps/docs/` (Nextra app)
**Analog:** `playground/web` (package.json, `next.config.ts`, `tsconfig.json`, `eslint.config.mjs`, `Dockerfile`; Next 16.1.6, React 19.2.3, npm with package-lock). Use npm for consistency; `output: 'export'` in next.config; no root package.json and no project.json exist, so Make-only targets are the lowest-friction choice (Nx optional). Pin Nextra 4.6.1 and Next 16.1.x (not 16.2.x).

### `deploy/docker/Dockerfile.docs`
**Analog:** `deploy/docker/Dockerfile.daemon` (multi-stage; pinned alpine, non-root user) and `playground/web/Dockerfile` (node:20-alpine deps/builder stages). Pattern: `node:*-alpine` builder runs `npm ci && npm run build` (static export) -> `caddy:2-alpine` final stage copying export + generated Caddyfile; build args for `DOCS_HOST` and version/commit stamp (D-03, D-17). Compose entry modeled on `deploy/docker/docker-compose.yml`; keep `deploy/docker/README.md` updated.

### `apps/gaia/cmd/clients.go` (`--json` purity)
**Current defect** line ~268: `fmt.Printf("Registering new client: %s\n", name)` before JSON output. Analog for the contract: `apps/gaia/cmd/doctor.go` (`--json` emits only JSON on stdout) and `cmd/output.go`. Fix: gate the line on `!jsonFlag` or route it to `cmd.ErrOrStderr()`. Add a test in `clients_test.go` capturing stdout and `json.Unmarshal`-ing it whole (copy style from `doctor_test.go`).

### Daemon signal handler
**Analog:** graceful stop path in `daemon/daemon_lifecycle.go` (`Start`/`Stop`, lines ~29-179) and `cmd/daemon.go` start command. Use `signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)` and invoke the existing Stop path so deferred `secutil.Wipe`, master key wipe and BoltDB close run; preserve Phase 1 guarantees (non-zero exit on failure, no listener left bound). Isolated task with its own test.

## Shared Patterns

### Determinism and drift gate
Apply to every generator: sorted iteration, no timestamps/commit hashes in committed output; version/commit stamped at build time into footer and `llms.txt` only (D-16, D-17). "since" table: committed file the generator requires an entry in for every command (fail if missing).

### Error wrapping
`fmt.Errorf("context: %w", err)` (project convention); generator failures must name the offending command/field.

### Go test conventions
Table-driven, alongside source (`help_test.go` style). Add tests for generator failure cases (missing doc tag, missing since entry, unknown MDX component).

### Tracked-source note
Do not reference `gaia-dev/`, `bin/`, `docs/` (untracked journal) as analogs.

## No Analog Found

| File | Role | Data Flow | Reason |
|---|---|---|---|
| Nextra content generated pages / `_meta` files | generated | transform | no doc generation exists in repo |
| Node `.md` sibling + `llms.txt`/`llms-full.txt` generator, MDX allowlist | utility | transform | no Node build tooling in repo; use RESEARCH.md prototype (~line 547) |
| Caddyfile generator (redirects from single redirects file, `Accept: text/markdown`) | config | transform | no Caddy/web server config exists |
| URL manifest checker | test | batch | new; follow ci.yml shell-gate shape |

## Metadata

**Analog search scope:** `apps/gaia/cmd`, `apps/gaia/config`, `apps/gaia/daemon/doctor*.go`, `deploy/docker`, `playground/web`, `Makefile`, `.github/workflows/ci.yml`
**Extraction date:** 2026-12-15
