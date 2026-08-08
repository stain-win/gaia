# Architecture Research

**Domain:** Developer-experience / agent-consumable tooling layer for an existing self-hosted Go secrets daemon (Gaia)
**Researched:** 2026-08-08
**Confidence:** HIGH (grounded in read files: `.planning/PROJECT.md`, `.planning/codebase/ARCHITECTURE.md`, `.planning/codebase/STRUCTURE.md`, `nx.json`, `libs/js/project.json`, `libs/rust/project.json`, `go.work`, `.claude/skills/consuming-gaia-secrets/SKILL.md`); MEDIUM on the MCP Go SDK specifics (verified current package name/API shape via web search, not yet exercised against this repo)

This document does **not** redesign the existing daemon. It answers: where do five new components attach to the system documented in `.planning/codebase/ARCHITECTURE.md`, what are their boundaries, and in what order should they be built.

## System Overview (existing, unchanged)

```
┌──────────────────────────────────────────────────────────────┐
│                 CLI / TUI Clients  (Layer 1)                  │
│    apps/gaia/cmd/   apps/gaia/tui/                            │
└────────────────────┬────────────────────────────────────────-┘
                      │ mTLS gRPC
                      ▼
┌──────────────────────────────────────────────────────────────┐
│              Daemon (gRPC Server)  (Layer 2-3)                │
│  apps/gaia/daemon/daemon.go + grpc_service.go                 │
│  GaiaAdmin (full CRUD)  |  GaiaClient (read-only)              │
│  admin_auth.go — mTLS identity, policy, rate limit             │
└────────────────────┬────────────────────────────────────────-┘
                      ▼
┌──────────────────────────────────────────────────────────────┐
│   BoltDB + AES-256-GCM  |  audit/  |  certs/ (CA)              │
└──────────────────────────────────────────────────────────────┘
```

Five new components attach to this system. **None of them add a new server layer.** The MCP server and the docs-generation tooling are new *Layer 1 peers* (clients of the existing gRPC API and readers of existing source, respectively) — they extend the edges of the diagram, not its middle.

```
┌──────────────────────────────────────────────────────────────┐
│  NEW: MCP Server (apps/gaia/cmd/mcp.go)                       │
│  — a Layer-1 peer of CLI/TUI, admin mTLS identity              │
└────────────────────┬────────────────────────────────────────-┘
                      │ mTLS gRPC (GaiaAdmin) — same wire, same auth,
                      │ same audit interceptors as CLI/TUI
                      ▼
                 [ existing daemon, unmodified core ]
                      ▲
        code-shaped   │  onboarding fixes touch cmd/, daemon/, config/
        fixes ────────┘  (see §5) — small, additive, not architectural

┌──────────────────────────────────────────────────────────────┐
│  NEW: apps/docs (Nextra)          reads-from, does not call   │
│  ├─ generated/  (from cmd/, proto/, config.go)                │
│  └─ hand-written/ (narrative, integrations, MCP guide)         │
└──────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────┐
│  NEW: .claude/skills/*  (versioned)  — consumes docs + code    │
│  NEW: integrations/{go,rust-actix,nextjs,docker-systemd}       │
│       — consume client libs (libs/go, libs/rust, libs/js) +    │
│         onboarding fixes, are dogfooded by the skills          │
└──────────────────────────────────────────────────────────────┘
```

## Component Boundaries

| Component | Talks to | Does NOT talk to | Why |
|-----------|----------|-------------------|-----|
| `apps/docs` (Nextra site) | Reads `apps/gaia/cmd/*` (via generator), `proto/*.proto` (via generator), `apps/gaia/config/config.go` (via generator), git history of `docs/` (one-time mining) | The daemon at runtime. It is a static site — no gRPC client, no daemon dependency at build or serve time | Docs must build and deploy even if no daemon is running anywhere. Coupling the docs build to a live daemon would break CI and self-hosting simplicity |
| MCP server (`gaia mcp serve`) | Daemon's `GaiaAdmin` gRPC service, over mTLS, using a **dedicated** admin cert | Does not read/write BoltDB directly, does not bypass `admin_auth.go`, does not implement its own audit | It is a translator between the MCP protocol and the existing admin API — architecturally identical to the CLI, just a different frontend protocol |
| Agent skills (`.claude/skills/*`) | Nothing at build time — they are markdown consumed by an agent's own tool calls (Bash, MCP tools, file writes) | Not a runtime component; do not call Gaia directly themselves | Skills are instructions, not code. They *describe* how to use the CLI, client libs, or MCP server |
| Reference integrations (`integrations/{go,rust-actix,nextjs,docker-systemd}` or similar) | The client libraries (`libs/go`, `libs/rust`, `libs/js`) and the daemon via mTLS at runtime, exactly like `playground/` does today | Do not talk to the MCP server (that's an agent/admin tool, not an app-runtime dependency) | These are runnable proof that the onboarding path works for a human or an agent — they are consumers of the *product*, not of the *tooling* |
| Onboarding code fixes | Live inside existing `apps/gaia/cmd/`, `apps/gaia/daemon/`, `apps/gaia/config/` | Do not introduce new packages or new architectural layers | The friction is in existing entry points; the fix is targeted edits to those files, not new subsystems |

## Component 1: Docs Site Placement in the Nx Workspace

### What the workspace actually looks like today (not generic Nx)

- `nx.json` declares exactly one plugin: `@nx-go/nx-go` (auto-infers Go targets for `apps/gaia` and `libs/go` from `go.work`, no `project.json` needed for those).
- `libs/js/project.json` and `libs/rust/project.json` are **thin manual wrappers**: `projectType: library`, three targets (`build`/`test`/`lint`), each just an `nx:run-commands` executor shelling out to `npm run build` / `cargo build` in that directory. There is no `@nx/js`, `@nx/next`, or `@nx/vite` plugin installed.
- `playground/web` is a plain Next.js app with **no `project.json` at all** — it is not Nx-managed; it's just a directory with its own `package.json`/`next.config.ts` that a developer `cd`s into.

This is a deliberately minimal Nx setup: Nx is used as a thin task runner over existing per-language tooling, not as a source of framework-specific build magic.

### Recommendation

Create `apps/docs/` (new Nx app, sibling to `apps/gaia`, following the `apps/*` = deployable-application convention already implied by the one existing app).

- **Do not** put it under `playground/` (playground is explicitly a demo/integration-test area per its README and the milestone's own integrations requirement) or at repo root (root is reserved for `docs/` journal being deleted and `documentation/` specs being folded in — reusing either name would collide).
- Register it the same way `libs/js` is registered: a hand-written `apps/docs/project.json` with `nx:run-commands` targets (`build`, `dev`, `lint`, and a new `docs-generate` target — see §2) wrapping plain `npm run <script>` calls inside `apps/docs`. This matches the existing convention exactly instead of introducing a new pattern (`@nx/next` plugin) the rest of the repo doesn't use.
- `projectType: application` (the one meaningful distinction Nx draws — this produces a deployable output, unlike `libs/js`/`libs/rust`).

```jsonc
// apps/docs/project.json (pattern-matched to libs/js/project.json)
{
  "name": "docs",
  "$schema": "../../node_modules/nx/schemas/project-schema.json",
  "sourceRoot": "apps/docs",
  "projectType": "application",
  "targets": {
    "docs-generate": {
      "executor": "nx:run-commands",
      "options": { "command": "npm run generate", "cwd": "apps/docs" }
    },
    "build": {
      "executor": "nx:run-commands",
      "dependsOn": ["docs-generate"],
      "options": { "command": "npm run build", "cwd": "apps/docs" }
    },
    "dev": {
      "executor": "nx:run-commands",
      "options": { "command": "npm run dev", "cwd": "apps/docs" }
    },
    "lint": {
      "executor": "nx:run-commands",
      "options": { "command": "npm run lint", "cwd": "apps/docs" }
    }
  }
}
```

`dependsOn: ["docs-generate"]` on `build` is the one piece of real Nx value here: it guarantees generated reference docs (§2) are never stale in a deployed build, encoding the anti-drift fix directly into the task graph rather than relying on a developer remembering to run a script.

### Content layout inside `apps/docs`

```
apps/docs/
├── project.json
├── package.json                 # Next.js + nextra + nextra-theme-docs
├── next.config.mjs
├── generate/                    # generator scripts (see §2), run by `docs-generate` target
│   ├── gen-cli-docs.go          # (or invoked via `go run`) — Cobra → Markdown
│   ├── gen-proto-docs.sh        # wraps protoc-gen-doc
│   └── gen-config-docs.go       # config.go → Markdown table
├── content/
│   ├── index.mdx                # landing / "which command do I run"
│   ├── getting-started/         # hand-written narrative
│   ├── concepts/                # architecture, security model (hand-written, links to .planning/codebase/ARCHITECTURE.md concepts)
│   ├── reference/
│   │   ├── cli/                 # GENERATED — do not hand-edit
│   │   ├── grpc-api/            # GENERATED — do not hand-edit
│   │   └── config/              # GENERATED — do not hand-edit
│   ├── integrations/            # hand-written, one page per reference integration
│   │   ├── go.mdx
│   │   ├── rust-actix.mdx
│   │   ├── nextjs.mdx
│   │   └── docker-systemd.mdx
│   ├── mcp-server/              # hand-written — setup, tool catalog, security model
│   └── skills/                  # hand-written — how the shipped skills work, versioning
└── public/llms.txt              # generated, concatenation of content/ for agent consumption
```

## Component 2: Docs-Source-of-Truth Architecture (the anti-drift fix)

The concrete drift bug already on record — the Rust client README documenting `get_status`/`is_unlocked`/`get_namespaces`, methods marked broken/removed per `docs/client_libs_review.md` — is the exact failure mode this must prevent. The fix is mechanical, not aspirational: **make it impossible for generated facts to go stale without a build failure**, and keep hand-written prose small enough that nobody duplicates a fact that already has a machine-checkable source.

| Reference area | Source of truth | Generator | Where it lands | CI drift check |
|---|---|---|---|---|
| CLI reference | `apps/gaia/cmd/*.go` (Cobra command tree, already fully defined with `Short`/`Long`/flags) | `cobra/doc` package (`doc.GenMarkdownTree(rootCmd, outDir)`), invoked from a small `apps/docs/generate/gen-cli-docs.go` that imports `apps/gaia/cmd` and calls `Execute`'s underlying root command | `apps/docs/content/reference/cli/*.md` | New CI job (or step in `ci.yml`): run `docs-generate` target, then `git diff --exit-code apps/docs/content/reference/` — fails PR if committed generated docs don't match source |
| gRPC/API reference | `proto/gaia.proto`, `proto/gaia-client.proto` | `protoc-gen-doc` (pseudomuto), added as a new `make protoc-docs` target alongside the existing `make protoc` | `apps/docs/content/reference/grpc-api/*.md` | Same CI job; regenerate + diff |
| Config reference | `apps/gaia/config/config.go` (`Config` struct + yaml tags) | Small Go script (`apps/docs/generate/gen-config-docs.go`) using `go/ast` to walk the struct, emit a table of field / yaml key / env var / default. Cross-reference `gaia-config.template.yaml` (already hand-commented) as the canonical example block, embedded verbatim rather than re-typed | `apps/docs/content/reference/config/*.md` | Same CI job |
| Narrative / "why" / getting started | Human-written | N/A | `apps/docs/content/getting-started/`, `concepts/` | No drift check possible — mitigated by keeping these pages *short* and *linking into* the generated pages for any fact that could go stale (flag names, RPC signatures, config keys) rather than restating them |
| Integration guides | Human-written, verified against a real running integration | N/A | `apps/docs/content/integrations/*.mdx` | Not auto-checked by CI docs job, but each integration is a real buildable app (§4/§5) — the existing convention in `.claude/skills/consuming-gaia-secrets/SKILL.md` already states the playground "is kept working against the current codebase" as a review-time discipline; extend that same discipline (re-verify on daemon/proto changes) to the new integrations directory |

**Boundary rule:** if a fact can be extracted mechanically from a `.go` or `.proto` file, it must be. Hand-written docs are only for facts that require judgment (why a decision was made, how to sequence steps, what a workflow feels like) — never for facts that are already typed somewhere in the source tree. This is the direct fix for "README documents methods that were removed": a generated CLI/API/config reference cannot describe a method that isn't in the source, because it's mechanically derived from that source.

## Component 3: MCP Server Architecture

### Packaging: subcommand of the existing `gaia` binary, not a separate binary

Recommendation: `gaia mcp serve`, a new Cobra command group in `apps/gaia/cmd/mcp.go`, backed by a new internal package `apps/gaia/mcp/` (sibling to `daemon/`, `certs/`, `policy/` — a top-level package, since it's a first-class capability, not private plumbing).

Reasoning, weighed against the alternatives:

- **Separate binary** (`apps/gaia-mcp` as a second Nx/Go app) would double the release surface (a second GoReleaser artifact, second version story, second install step) for a capability that is fundamentally "another admin client," exactly like the CLI. It would also duplicate the mTLS dial helpers already in `apps/gaia/internal/grpcclient` (private to `apps/gaia`, so a separate binary/module couldn't import them without promoting them to a public package — an unforced architectural change).
- **Separate module in `libs/`** doesn't fit: `libs/*` are consumer-facing client libraries published to package registries (npm, crates.io equivalent for Go modules); the MCP server is an admin tool shipped as part of the product, not a library other people import.
- **Subcommand of `gaia`** matches the existing pattern exactly (`daemon`, `secrets`, `clients`, `policy`, `certs`, `init`, `setup`, `rotate` are all subcommands of one binary per `apps/gaia/cmd/`), reuses `internal/grpcclient` mTLS helpers unmodified, reuses the existing cross-build/release pipeline with zero changes to `.goreleaser.yaml`, and keeps "opt-in, not enabled by default" as a **runtime** property (you must explicitly run `gaia mcp serve`) rather than a packaging property. The dependency cost (adding an MCP SDK to `apps/gaia/go.mod`) is inert until that subcommand is invoked — Go binaries are statically linked either way, so there's no runtime bloat penalty for other commands.

Go MCP SDK: use `github.com/modelcontextprotocol/go-sdk` (module `mcp` sub-package) — the official SDK, maintained in collaboration with Google, v1.0.0+, supporting stdio, SSE, and Streamable HTTP transports via `mcp.NewServer`, `mcp.AddTool`, and `&mcp.StdioTransport{}`. Given PROJECT.md's explicit "no deadline pressure, depth over speed" constraint, prefer the official SDK over the older community `mark3labs/mcp-go` for long-term maintenance alignment with the protocol spec.

### Admin identity: a dedicated cert, not reuse of a human operator's cert

The MCP server must hold its own admin mTLS identity (`gaia-admin` OU marker), issued the same way any admin identity is issued today (via the existing admin cert-issuance path used at `gaia init`/`gaia setup`, or a `gaia clients register --admin`-style flow if the onboarding fixes in §5 add one). It must **not** be handed a human's existing admin cert.

Why this matters architecturally, not just as a security nicety: `admin_auth.go` extracts the mTLS peer cert's Common Name to attribute every audited action. If the MCP server used a human's cert, every audit log entry for an agent-initiated action would be indistinguishable from a human-initiated one — defeating the "every action audited" guardrail from PROJECT.md's Key Decisions before it even starts. A distinct CN (e.g. `gaia-mcp` or `gaia-mcp-<host>`) is the entire mechanism by which "did an agent do this or did I" becomes answerable later. This is a one-line consequence of the existing `getClientIdentity()` pattern in `grpc_service.go` — no new audit code is needed, only a distinct identity to feed it.

The MCP server reads its cert/key/CA paths at startup (flags or env vars, mirroring the four-value pattern every client library already uses: address + CA + cert + key), holds them in memory for the process lifetime, and dials the daemon exactly like the CLI's `grpc_client.go` does. No new key-management pattern.

### Transport: two independent transports in one process

The MCP server is a translator sitting between two unrelated transports:

- **Agent-facing side:** MCP-over-stdio (the process is spawned as a subprocess by the coding agent/IDE — Claude Code, Cursor, etc. — and speaks newline-delimited JSON over stdin/stdout). This is the correct default: it requires no network exposure, keeps the admin cert local to the same machine as the agent, and matches "not shipped enabled by default" — there is no listening port to accidentally leave open.
- **Daemon-facing side:** mTLS gRPC to `GaiaAdmin`, unchanged from how the CLI talks to the daemon today.

If a future need arises for a remote/shared MCP server (multiple agents, one server), the SDK's SSE/Streamable-HTTP transport is the escape hatch — but that is explicitly **not** what "opt-in, full admin authority" onboarding should default to, since it would mean an admin mTLS identity listening on a network port. Treat stdio as the only supported transport for this milestone; note HTTP transport as a deliberately deferred, separately-reviewed decision if it ever comes up.

### Confirmation gates: MCP layer, not daemon layer

The daemon's gRPC handlers are synchronous, non-blocking, and shared by every caller (CLI, TUI, client libraries, now MCP). Adding an interactive "are you sure?" prompt inside `daemon/grpc_service.go` would block the single gRPC server goroutine on human/agent input — a change that breaks the documented single-goroutine model in `.planning/codebase/ARCHITECTURE.md` ("Architectural Constraints") and would surprise every non-MCP caller with unexpected blocking behavior. **Confirmation does not belong in the daemon.**

Recommendation: model destructive MCP tools (`delete_secret`, `revoke_client`, `rotate_password`) as **two-call tools**:
1. First call (e.g. `delete_secret`) validates the request against the daemon (existence, permissions) but does not execute the delete; it returns a structured response describing exactly what would happen and a short-lived confirmation token.
2. A second, distinctly-named call (e.g. `confirm_delete_secret`, carrying the token) performs the actual `GaiaAdmin.DeleteSecret` RPC.

This keeps the daemon fully stateless and synchronous (no new daemon-side state machine — the token can be an opaque value the MCP server itself holds in process memory with a short TTL, never touching BoltDB). It puts the friction exactly where the audience (an agent making tool calls, potentially under a human's review loop in whatever IDE/CLI is hosting it) will encounter and act on it.

Optional defense-in-depth, small and non-blocking: add a `confirm bool` field to the `DeleteSecret`/`RevokeClient`/`Rotate` proto messages, validated synchronously in the handler (no I/O, no prompt — just "reject if false"). This is a `proto/gaia.proto` change plus `make protoc`, cheap, and closes the gap for any *other* caller (not just the MCP server) accidentally sending a destructive op with a single malformed call. Recommend landing this early (§6) since it changes the RPC signature the MCP server's tool schema depends on — sequencing it after the MCP server would mean redoing that tool's schema.

### Audit: no new code, only a new identity

Because the MCP server calls the exact same `GaiaAdmin` handlers the CLI does, `audit.NewInterceptor().UnaryServerInterceptor()` and `admin_auth.go`'s existing policy/rate-limit checks fire identically, unmodified. The only requirement is the dedicated CN discussed above so audit entries are attributable to "the MCP server" rather than merged into a human's trail.

## Component 4: Core Value Data/Control Flow — "Wire Gaia into this project"

Tracing PROJECT.md's actual acceptance test end to end, against real files:

1. **Discovery** — agent reads `apps/docs` (getting-started + integrations pages) or is directly pointed at a shipped skill (`.claude/skills/consuming-gaia-secrets/` or its expanded successors). No code touched yet.
2. **Admin action: register a client** — agent either (a) calls the MCP server's `register_client` tool (if MCP is configured for this session), which issues a `GaiaAdmin.RegisterClient` gRPC call over the MCP server's dedicated admin cert, or (b) shells out to `gaia clients register my-app --output-dir ./certs` per the existing skill pattern. Both paths converge on the same daemon code: `daemon/daemon_clients.go` → `certs/client.go` (ECDSA P-256 keypair, CA-signed).
3. **Cert placement** — the three files (client cert, client key, CA cert) land at a path the agent controls. This is exactly friction point 1 (§5) — the fix (auto-including `ca.crt` in `--output-dir`, or a new `gaia clients bootstrap`) removes a currently-manual "go find the CA cert separately" step from this exact point in the flow.
4. **Integration selection** — agent picks the matching reference integration (Go / Rust-Actix / Next.js / Docker-systemd) from `apps/docs/content/integrations/`, copies the pattern into the target project, using the relevant client library (`libs/go`, `libs/rust`, `libs/js`).
5. **Code written** — application calls `client.GetSecret`/`ListSecrets`/`LoadEnv` (already-documented API in `.claude/skills/consuming-gaia-secrets/SKILL.md`).
6. **Unlock check** — before secrets resolve, the daemon must be unlocked. In an unattended/agent-driven context this is exactly friction point 2 (§5): today this requires either an interactive `gaia unlock` or a scripted passphrase argument; the fix (non-interactive unlock source for Docker/systemd) is what lets this step succeed without a human at a terminal.
7. **Verification** — agent runs the target app, confirms the secret resolves; every RPC in steps 2–6 already flowed through the daemon's existing audit interceptor into whatever backend is configured (`audit/file.go`, `audit/internal.go`, `audit/webhook.go`) — no new audit path required.

**Where state lives:**
- Agent's own reasoning/plan — ephemeral, in the agent's context only.
- Client identity, policy, cert metadata — durable, in the daemon's BoltDB (`clients` bucket), unchanged.
- Cert/key files — durable, on disk in the target project (new path convention is a doc-shaped deliverable of §5).
- Audit trail — durable, in whichever backend is configured, unchanged.
- MCP server process — stateless between tool calls except the held-in-memory admin identity and any short-lived confirmation tokens (§3); it introduces **no new persistent store**.

## Component 5: Onboarding Friction — Doc-Shaped vs Code-Shaped

| Friction point | Shape | Concrete change | Files touched |
|---|---|---|---|
| **mTLS cert distribution** | Code-shaped (primary) + doc-shaped | `gaia clients register --output-dir` already writes cert+key; extend it to also copy `ca.crt` into the same directory in one command, or add a `gaia clients bootstrap <name> --output-dir <dir>` convenience command that does register + all-three-files + correct perms/ACL in one shot | `apps/gaia/cmd/clients.go`, `apps/gaia/daemon/daemon_clients.go`, `apps/gaia/certs/disk.go` (ACL handling referenced in the existing skill). Doc-shaped complement: permissions/ACL troubleshooting section already drafted in `.claude/skills/consuming-gaia-secrets/SKILL.md`, migrate + expand in `apps/docs/content/reference/cli/` |
| **Unlock lifecycle (unattended)** | Code-shaped (primary) | Add a non-interactive unlock source — passphrase-file or env-var-pointing-to-file, read once and wiped via `secutil.Wipe` immediately, reusing the existing `Unlock()`/`DeriveKey` path (no new crypto) — wired at daemon startup for Docker/systemd contexts | `apps/gaia/cmd/daemon.go` (new flag, e.g. `--unlock-file`), `apps/gaia/daemon/daemon_lifecycle.go` (auto-unlock branch in `Start()`), `apps/gaia/config/config.go` (runtime-only field, `yaml:"-"`, following the exact pattern already used for `UnsafeMode`/`UnsafeDir`), `deploy/docker/`, `deploy/systemd/gaia.service` (wire `LoadCredential=`/Docker secret mount). Doc-shaped complement: unlock state-machine + unattended-pattern page in `apps/docs/content/concepts/` |
| **Entry-point confusion** (`init`/`setup`/`start`/`--unsafe`/ephemeral) | **Primarily doc-shaped** | A single decision-tree page ("which command do I run") in `apps/docs/content/getting-started/` is the main fix — every entry point already exists and is individually documented; the gap is a synthesizing map, not missing functionality | `apps/docs/content/getting-started/choosing-a-mode.mdx` (new). Minor code-shaped polish (not required, optional): tighten `--help` text consistency across `apps/gaia/cmd/init.go`, `cmd/setup.go`, `cmd/daemon.go` (currently mid-edit per `git status`) so each command's one-line description cross-references the others |
| **Config/path discovery** | Code-shaped (primary) + doc-shaped | Add a `gaia config paths` (or `gaia doctor`) diagnostic command that prints every resolved OS-specific path (db file, certs dir, log file, config file) and the effective value + source (config file vs env var vs default) for each config key. This is the single highest-leverage fix here: it turns "read the Go source to find out" into an agent-queryable runtime answer, and is a natural candidate for a future MCP tool (`get_config_paths`) reusing the same code | `apps/gaia/config/config.go` (new `ResolvedPaths()`/`Describe()` method), new `apps/gaia/cmd/config.go` or `cmd/doctor.go`. Doc-shaped complement: generated config reference (§2) is the static half of this fix; the CLI command is the dynamic half |

## Component 6: Build Order

Dependency reasoning, not just a task list — each tier only starts once its hard prerequisites in the previous tier exist.

### Tier 0 — fully parallel, no dependencies on each other or on anything new

- **A. Docs site skeleton** (`apps/docs/` Nx app registration, Nextra install, empty content tree, `llms.txt` build script). Depends on nothing — pure scaffolding.
- **B. Generated-docs tooling** (`gen-cli-docs.go` via `cobra/doc`, `protoc-gen-doc` wiring via `make protoc-docs`, `gen-config-docs.go`). Can be written and unit-tested independently of A's existence; only needs A's target directory convention decided before final wiring (a short Tier-0/1 seam, not a hard block).
- **C. Onboarding code fixes** (cert bootstrap command, unattended unlock, `gaia config paths`). Pure Go work in existing `apps/gaia/cmd/`, `daemon/`, `config/` packages — no dependency on docs, MCP, or integrations.
- **Proto confirm-field decision** (optional but recommended, small): if adopted, land the `confirm bool` field addition to `DeleteSecret`/`RevokeClient`/`Rotate` in `proto/gaia.proto` + `make protoc` here, early, since it changes an RPC signature that Tier 1's MCP tool schemas will depend on. Cheap and isolated — do it first if doing it at all.

### Tier 1 — depends on Tier 0

- **A+B integration**: wire B's generated markdown output into A's site navigation; add the CI drift-check job. Hard dependency: both A and B must exist.
- **D. MCP server** (`gaia mcp serve`, `apps/gaia/mcp/`). Soft dependency on the proto confirm-field decision (adopt it before writing tool schemas, not after — avoids rework). **Not** blocked by C: the MCP server can mint its own dedicated admin cert via the *existing* admin-issuance path today; it should incorporate C's `gaia config paths` improvements once available (nice-to-have MCP tool, not a blocker). Effectively parallel with C in practice, sequenced here only because of the proto seam.

### Tier 2 — depends on C and D

- **E. Reference integrations** (Go, Rust/Actix, Next.js, Docker/systemd). These exist to demonstrate the **fixed** onboarding path — building them against pre-fix friction (old cert distribution, no unattended unlock) means rebuilding them once C lands, so they should start only after C is functionally complete. Optionally showcase D (MCP server) in the "agent wires it in unattended" narrative for at least one integration (recommend Docker/systemd, since that's also where the unlock-lifecycle fix is most visible). The four integrations are mutually independent and fully parallelizable with each other once C is done.

### Tier 3 — depends on E and D

- **F. Agent skills v2** (expand `.claude/skills/consuming-gaia-secrets/`, add an MCP-server-usage skill, add per-integration skills). Skills encode "how to do E correctly" — writing them before E is stable risks baking in the friction being removed. Should be authored from actually dogfooding E, not from the plan for E.
- **G (late pass). Docs content** — the getting-started narrative, the mined-and-curated content from `docs/` (100-file journal), and cross-links to E and F. This is deliberately last because it's the one deliverable that describes the *final* state of everything else; writing it early means rewriting it as C/D/E land. Two-pass recommendation: an *early* pass (parallel with Tier 0/1) migrates `documentation/technical_documentation.md` (specs, low drift risk, mostly stable) as site scaffolding so the site isn't empty during development; the *late* pass (here, Tier 3) is the actual onboarding narrative and journal mining.
- **Delete `docs/` journal** — only after G's mining pass is confirmed complete. Git history preserves it regardless (per PROJECT.md's own Key Decisions), so there is no urgency to delete early, and deleting early risks losing not-yet-mined content.

### Final gate — not a build tier, an acceptance test

Once A–G exist, run the actual Core Value test from PROJECT.md: spawn a coding agent, tell it "wire Gaia into this project," and observe whether it completes end-to-end with zero human intervention. This validates the whole system together and is the milestone's real Definition of Done — it is not a component to "build," it is the test every other tier exists to pass.

### Parallelism summary

```
Tier 0  (parallel):  A ─┐  B ─┐  C ─┐  [proto confirm field]
                         │     │     │
Tier 1  (parallel):   A+B integ    D (MCP server) ── depends on proto field, soft-depends on C
                         │                │
Tier 2:                  └──────┬─────────┘
                              E (integrations) ── depends on C, benefits from D
                                 │
Tier 3  (parallel):        F (skills)   G (docs content, late pass)
                                 │
Final:                  Core Value acceptance test (agent dogfood)
```

## Anti-Patterns to Avoid

### Anti-Pattern 1: Embedding the MCP server inside the daemon process

**What people might do:** Add MCP transport handling directly into `daemon/daemon_lifecycle.go` so the daemon itself speaks MCP.
**Why it's wrong:** Collapses the "opt-in, not enabled by default" requirement into a compile-time property instead of a runtime one; couples the daemon's core lifecycle to an MCP SDK dependency even for users who never touch it; breaks the daemon's single-responsibility boundary documented in `.planning/codebase/ARCHITECTURE.md` (Layer 2-3 is "gRPC service" — not "gRPC service + arbitrary other protocol").
**Do this instead:** MCP server is a separate Cobra subcommand/process that is just another mTLS gRPC client of the unmodified daemon, per §3.

### Anti-Pattern 2: Hand-writing reference docs that duplicate source-of-truth facts

**What people might do:** Write a nice prose CLI reference page by hand because it reads better than generated Markdown.
**Why it's wrong:** This is precisely the mechanism that produced the existing Rust-client drift bug (`docs/client_libs_review.md`). Hand-written "reference" content has no mechanism forcing it to track code changes.
**Do this instead:** Generate anything mechanically derivable (§2); reserve hand-writing for narrative/judgment content that links to, rather than restates, generated facts.

### Anti-Pattern 3: Blocking gRPC handlers on confirmation prompts

**What people might do:** Add an interactive "type yes to confirm" prompt inside `grpc_service.go`'s `DeleteSecret`/`RevokeClient` handlers to protect destructive MCP-driven calls.
**Why it's wrong:** Every caller of that RPC — CLI, TUI, client libraries, any future integration — would inherit unexpected blocking behavior; violates the documented single-goroutine, non-blocking handler model.
**Do this instead:** Two-call confirmation pattern at the MCP tool layer, optionally backed by a cheap synchronous `confirm bool` field on the RPC itself (§3).

### Anti-Pattern 4: Building reference integrations before the onboarding fixes land

**What people might do:** Start the four reference integrations (E) immediately, in parallel with everything else, to "make progress on all fronts."
**Why it's wrong:** They would encode the exact friction (manual CA cert hunting, no unattended unlock) that this milestone exists to remove, requiring a rewrite once C lands — wasted work, and worse, a plausible trap where the "reference" integrations quietly demonstrate the old, broken flow.
**Do this instead:** Sequence E after C, per the Tier 2 dependency in §6.

## Sources

- `.planning/PROJECT.md` — milestone scope, constraints, key decisions (read in full)
- `.planning/codebase/ARCHITECTURE.md` — existing daemon architecture, layers, data flow, anti-patterns (read in full)
- `.planning/codebase/STRUCTURE.md` — existing repo/file layout (read in full)
- `nx.json`, `libs/js/project.json`, `libs/rust/project.json`, `go.work` — actual current Nx/Go workspace configuration (read directly)
- `.claude/skills/consuming-gaia-secrets/SKILL.md` — existing seed pattern for agent skills, current cert-distribution flow (read in full)
- `playground/` directory listing — confirms `playground/web` is an unmanaged (no `project.json`) plain Next.js app, informing the docs-site placement decision
- [modelcontextprotocol/go-sdk (official Go MCP SDK, Google-maintained)](https://github.com/modelcontextprotocol/go-sdk) — confirms current package, `mcp.NewServer`/`mcp.AddTool`/`StdioTransport` API shape, stdio/SSE/Streamable-HTTP transport support
- [go-sdk mcp package on pkg.go.dev](https://pkg.go.dev/github.com/modelcontextprotocol/go-sdk/mcp)
- [go-sdk v1.0.0 release](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.0.0)

---
*Architecture research for: Gaia DX/agent-tooling milestone*
*Researched: 2026-08-08*
