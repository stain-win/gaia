# Phase 4: Language Reference Integrations - Research

**Researched:** 2026-12-27
**Domain:** Go / Rust (Actix) / Next.js mTLS client integrations, Docker Compose overlay, CI re-verification, agent skills
**Confidence:** HIGH for client-library behaviour and the Compose mechanics (run this session); MEDIUM for the CI design (designed, not run on a runner)

<user_constraints>
## User Constraints (from CONTEXT.md)

### Locked Decisions

#### Client source and CI (INTEG-03, INTEG-04, INTEG-05, INTEG-07)

- **D-01:** Each reference's committed manifest pins the **published client package** (npm `@stain-win/gaia-client`, crates.io `gaia-client`, the Go module `github.com/stain-win/gaia/libs/go`), so a copied folder builds outside this repo.
- **D-02:** CI builds and runs each reference **twice**: once exactly as committed, and once with **only the client dependency swapped for this repo's `libs/`**. Nothing else differs between the two runs. This follows the Phase 3 rule that only the release download is substituted (03-CONTEXT D-11).
- **D-03:** The reference projects live in **`examples/<name>/`**, one folder per language (for example `examples/go-service`, `examples/rust-actix`, `examples/nextjs`). — **Reversibility:** costly — guides, skills and CI jobs will all name these paths, and readers will copy from them.
- **D-04:** The references **plug into the existing hero stack** in `deploy/docker/`: the reader brings that stack up, then registers and adds the example service to it. No reference carries its own copy of the init, register and hardening setup.
- **D-05:** CI re-verifies every reference integration against a daemon built from the commit under test, on **every push and pull request CI already runs for, with no path filter**.

#### App shape (INTEG-03, INTEG-04)

- **D-06:** The Go and Rust references are **small long-running HTTP services** with a health endpoint and one route that uses the secret without ever returning it. The Rust one uses Actix. No database or other backing service is added.
- **D-07:** The Go reference **grows from the hero sample app's connect code** and must not duplicate that one-shot program (carried from 03-CONTEXT D-04).
- **D-08:** Every reference fetches its secret **once at startup, before accepting traffic, and keeps it in memory**. The guides state that a changed secret needs an app restart.
- **D-09:** If the secret cannot be fetched at startup, the service **exits non-zero at once** with a message naming the cause, the fix and the docs troubleshooting URL. There is no retry loop inside the app; restarting is left to Compose or systemd.

#### Failure states (INTEG-06)

- **D-10:** Each integration's guide has a **failure-states section** covering at least daemon locked and certificate missing or mis-permissioned. It shows the output the reader will see and the exact fix, and links to the existing `/troubleshooting/*` page. The hero deployment guide gets this section too.
- **D-11:** CI **executes the failure sections**: it causes each failure, checks the documented message appears, applies the documented fix, and checks the service recovers.

#### Next.js and playground (INTEG-05)

- **D-12:** The Next.js reference is a **new, minimal app in `examples/nextjs`** that reuses the useful parts of `playground/web/src/app/gaia-api.ts`.
- **D-13:** The tracked **`playground/` directory is removed**, along with tracked links to it, so no insecure Next.js example is left to copy.
- **D-14:** The Next.js app fetches its secret at server start through **`instrumentation.ts`**, matching D-08 and D-09. `next build` must not need a Gaia daemon.
- **D-15:** The module that talks to Gaia imports **`server-only`**, so importing it from client code fails the build.
- **D-16:** CI **scans for the secret in everything the browser can receive**: it seeds a unique secret value, then searches the client bundle, HTML, RSC payload and API responses for it. CI also runs a **deliberate leak** and requires the scan to catch it.
- **D-17:** The app has **one plain server-rendered page and an `/api/health` route**. The page says the secret was loaded and may show its length, but never the value or anything else derived from it. No Tailwind, icon or styling dependencies.

#### Skills (AGENT-05)

- **D-18:** There are **three thin language skills**, one each for Go, Rust/Actix and Next.js. Each holds only what is specific to its stack (code, build, failure output). Registering the client, policy and mounting the bundle stay in `consuming-gaia-secrets`, which each one points to.
- **D-19:** **`consuming-gaia-secrets` is the hero integration's skill.** There is no deploying skill (03-CONTEXT D-20 stands). Its trigger text and failure states are checked against this phase's criteria and tightened if they fall short.
- **D-20:** The docs skills page gives **one copy-exact command that installs the base skill and all three language skills**. Each language skill also links to the base skill's published URL, in case it was installed alone.
- **D-21:** The language skills are **published on the docs site at stable URLs** and listed in `llms.txt`, as the base skill is (carried from 03-CONTEXT D-21). Integration guide pages are published URLs under the same contract. — **Reversibility:** one-way — the URL manifest is append-only, and a later rename costs a permanent redirect per page.
- **D-22:** CI **runs the skills' command blocks** and **checks that code shown in the skills matches `examples/`**.
- **D-23 [informational]:** At phase verification, **one hand-started headless Claude Code run per language** confirms that the right skill loads for that task and the app fetches its secret. This is a verification step after the last plan, run by hand because it costs tokens and needs an API key. It is not the full Phase 3 protocol: no Codex run and no freeze.

### Claude's Discretion

The user did not constrain these; research and planning decide them:

- Exact folder names, skill names, guide URL slugs and nav order. Lock the slugs before they enter `apps/docs/urls.manifest`.
- What the secret-using route does in each service (D-06), as long as nothing derived from the value beyond its length can leave the process.
- Dockerfile shape, base images, framework versions and lockfile policy for each reference.
- Whether each reference joins the hero stack through a Compose override file, an extra compose file or another mechanism (D-04).
- Whether the integration checks extend the existing guide runner (`apps/docs/scripts/run-guide.mjs`, `apps/docs/data/guides`) or use separate jobs. Commands on a page must still be the ones that run (03-CONTEXT D-10).
- How the browser-visible scan and deliberate leak are built (D-16).

### Deferred Ideas (OUT OF SCOPE)

- **Weekly scheduled re-verification**, to catch breakage from outside the repo — considered under D-05; push and PR runs only for now.
- **Secret refresh without a restart** — considered under D-08.
- **The full Phase 3 agent protocol per language** (frozen harness, Claude Code and Codex) — considered under D-23.
- **A `deploying-gaia` skill** — considered again under D-19; deployment stays in the docs.

#### Reviewed Todos (not folded)
All three were recorded as fixed or addressed in Phase 2 (03-CONTEXT.md); only the files remain in `.planning/todos/pending/`:
- **Daemon has no signal handler** — fixed; `apps/gaia/cmd/signals.go` handles interrupt and SIGTERM.
- **`register --json` stdout is not pure JSON** — fixed in commit 4a839fc.
- **Stale `gaia` on PATH shadows new commands** — addressed by per-command "since" notes, the build stamp and `./gaia` in the quickstart.

</user_constraints>

<phase_requirements>

## Phase Requirements

| ID | Description (REQUIREMENTS.md) | Research Support |
|----|-------------|------------------|
| INTEG-03 | Go service reference integration builds and fetches a secret over mTLS | Go module pin, locked-at-connect behaviour, swap recipe, Pattern 2 |
| INTEG-04 | Rust / Actix reference integration builds and fetches a secret over mTLS | Prototype built from a cold clone in Docker and served in the hero stack; error-context and timeout pitfalls |
| INTEG-05 | Next.js / Node reference fetches a secret server-side (hardened from the playground) | Prototype built and run; `serverExternalPackages`, tracing include, `process.exit`, `globalThis`, leak scan |
| INTEG-06 | At least two failure states per integration with remediation | Failure matrix (three libraries), all three Compose failures caused and fixed, certificate reissue verified |
| INTEG-07 | CI re-verifies every reference when daemon or proto change | CI design, silent wire-break finding, generated-code drift gate |
| AGENT-05 | A skill exists for each shipped reference integration | Publishing touch points, base-skill gaps, skill/example match test |

</phase_requirements>

## Project Constraints (from CLAUDE.md)

- Security boundaries stay fully active: mTLS, at-rest encryption, memory wiping, audit logging, rate limiting. No `--unsafe` / `gaia dev` in any reference; no widened key permissions; keys and secrets reach apps only as mounted files (ROADMAP § Carried Constraints).
- Never hand-edit generated `*.pb.go`; regenerate with `make protoc*` after `.proto` edits.
- Prefer running tasks through `nx`; never guess CLI flags. CI itself calls `make` and `npm` directly (`.github/workflows/ci.yml`).
- Go: `gofmt`, `fmt.Errorf("...: %w", err)`, table-driven tests. Never log secret values.
- File changes go through a GSD workflow.
- ROADMAP: hand-written guides link to generated reference and never restate flags, RPC signatures or config keys. The "Next 16.1.x only" constraint is about Nextra (`apps/docs`), not the reference app.

## Summary

All three published clients (Go pseudo-version `v0.0.0-20261223150011-ac493a6bf89c`, npm `0.0.2`, crates.io `0.0.2`) fetch a secret from a daemon built from HEAD [VERIFIED: local run]. `libs/`, `proto/` are unchanged since tag `v0.0.2`; under `apps/gaia` only two daemon files differ [VERIFIED: `git diff --stat v0.0.2 HEAD -- apps/gaia libs proto`]. Rust/Actix and Next.js prototypes were built from scratch in Docker and served inside a copy of the hero stack through an overlay file.

Four findings change the plan. (1) **A wire-breaking `.proto` change is silent**: renumbering `Secret.value` in a scratch daemon made all three clients exit 0 with an empty value. Every reference must reject an empty value and CI must assert the seeded length. (2) **`gaia doctor` does not inspect a service's bundle key**, and no client rejects a too-open key; only an unreadable key is a visible "mis-permissioned" failure. (3) **A registered client name cannot be re-registered**, even with `--force`, so there is no ordinary way to reissue a lost certificate; the remedy needs a ruling (Open Question 5). (4) **Next.js needs four non-obvious settings or behaviours** or it fails at runtime.

**Primary recommendation:** three example folders with one `compose.gaia.yaml` overlay each, one guide spec per language running the page's own commands, a second matrix leg that swaps in `libs/` through a runner flag, and a value-length assertion in both legs.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary | Rationale |
|------------|-------------|-----------|-----------|
| Fetch secret over mTLS at startup | API / Backend (Go, Rust); Frontend Server SSR (Next `instrumentation.ts`) | — | Key material and value never leave the server |
| Show "loaded" status | Frontend Server SSR | Browser | Browser receives length only |
| Issue identity, hold secrets | Gaia daemon | Database | Existing; no change |
| Restart after failure | Compose / systemd | — | D-09 |
| Re-verify, swap libs, leak scan | CI | Guide runner | D-02, D-05, D-11, D-16 |
| Publish guides and skills | CDN / Static (docs site) | Build scripts | D-21 |

## Answers to the Open Questions for Research

| # | Question (CONTEXT) | Answer |
|---|--------------------|--------|
| 1 | Hero stack extension | Each example ships `compose.gaia.yaml`; run `docker compose -f compose.yaml -f <name>/compose.gaia.yaml ...` from `~/gaia-compose`. With the overlay in a subfolder, `docker compose config` resolved `build: ./rust-actix` to `<project>/rust-actix` and the bind source to `<project>/state/creds/rust-actix`. Register with the base skill's command (`-o /creds/<name>`). No edit to the hero file. Run and serve were tested with one combined overlay beside `compose.yaml` (Rust, Next.js); path resolution for the subfolder layout was checked with `config` [VERIFIED: local run]. One side effect: see Open Question 2. |
| 2 | "Mis-permissioned" from the app | Unreadable key or bundle directory: error in all three. Key 0644 or 0666: all three connect and read normally. `gaia doctor --client <name>` passed all five checks with the service key at 0644. See matrix below. |
| 3 | When a locked daemon shows up | Go: at `NewClient` (it calls `ListSecrets`). Rust and JS: connect succeeds, `GetSecret` fails `FAILED_PRECONDITION`. Lock in CI with `docker compose run --rm admin lock`, then `restart <service>` (not `up`, which waits on daemon health). Fix: `docker compose restart daemon` (auto-unlocks from the passphrase file), then `up -d --wait <service>`. Tested [VERIFIED: local run]. |
| 4 | Which daemon each run targets; intentional break | Both legs target the daemon built from the commit under test (D-05, plus D-02 "nothing else differs"). Break path: recommendation under Open Question 1. |
| 5 | Swapping in `libs/` | A plain Cargo `[patch]` is ignored with only a warning and exit 0. Go `replace`, Cargo patch with a rewritten version, and an npm tarball all take effect. Recipes and proofs below [VERIFIED: local run]. |
| 6 | Exact npm pin | `"@stain-win/gaia-client": "0.0.2"` with no `^`/`~`, committed `package-lock.json`, `npm ci`. npm lists `0.1.0` (2025-11-03) and `latest: 0.0.2` [VERIFIED: npm registry]. |
| 7 | Go module version | Pin `v0.0.0-20261223150011-ac493a6bf89c` (commit of `v0.0.2`; the proxy's `@latest`). No `libs/go/v*` tag exists. Commit `go.sum`. |
| 8 | Next.js exit from `instrumentation.ts` | `process.exit(1)` exits non-zero with the message. A thrown error does **not** exit: the server stays up returning 500. `next build` did not call `register()`. No response was served while `register()` was pending. |
| 9 | JS client in standalone output | Needs `serverExternalPackages` and `outputFileTracingIncludes` for the `.proto`. No `protoPath`, no host override. Dial a DNS name, not an IP. |
| 10 | Rust env name | Keep explicit `GaiaClientConfig::new(...)` reading `GAIA_ADDRESS`; do not change the library. `from_env` reads `GAIA_SERVER_ADDRESS` [VERIFIED: libs/rust/src/config.rs:91-92: `let server_address =` / `std::env::var("GAIA_SERVER_ADDRESS").unwrap_or_else(\|_\| "localhost:50051".to_string());`]. |

### Failure matrix (published clients, local daemon)

Run on macOS with Node 26, so OS error numbers and DNS wording are host-specific. Locked, key-000 and cert-missing were also reproduced in Linux containers for Rust.

| Scenario | Go | Rust 0.0.2 | JS 0.0.2 |
|----------|----|------------|----------|
| Daemon locked | at connect: `failed to verify connection to Gaia daemon: rpc error: code = FailedPrecondition desc = daemon is locked` | at get: `gRPC status error: status: FailedPrecondition, message: "daemon is locked", details: [], metadata: ...` | at get: `9 FAILED_PRECONDITION: daemon is locked` |
| Cert or key missing | `failed to load client certificate: open <path>: no such file or directory` | `failed to read certificate file: No such file or directory (os error 2)` (**no path**) | `ENOENT: no such file or directory, open '<path>'` |
| Key unreadable (000) | `... open <path>: permission denied` | `failed to read certificate file: Permission denied (os error 13)` (**no path**) | `EACCES: permission denied, open '<path>'` |
| Key 0644 / 0666 | succeeds | succeeds | succeeds |
| Daemon down / DNS / wrong CA | specific message | `gRPC transport error` with cause chain (only via `source()`) | **always** `Failed to connect to Gaia daemon: Failed to connect before the deadline` |
| Client cert from another CA | `unknown certificate authority` | `status: Unknown, message: "transport error"` | same deadline message |
| Secret missing | gRPC `NotFound` (not exercised with this probe) | `status: NotFound, message: "secret not found: <client>/<ns>/<id>"` | `5 NOT_FOUND: secret not found: ...` |

`GaiaError::DaemonLocked` and `DaemonOffline` are declared but never constructed: a grep of `libs/rust/src` finds only the definitions [VERIFIED: libs/rust/src/error.rs:38-43: `#[error("daemon is locked, unlock it first")]` / `DaemonLocked,` / `#[error("daemon is offline or unreachable")]` / `DaemonOffline,`]. Do not match on them. The daemon maps a locked state as [VERIFIED: apps/gaia/daemon/grpc_service.go:33-34: `case errors.Is(err, gaiaerrors.ErrDaemonLocked):` / `return status.Error(codes.FailedPrecondition, err.Error())`].

### Why doctor misses a service key

`cert.permissions` inspects the **caller's** configured certificate [VERIFIED: apps/gaia/daemon/doctor.go:233-246: `certFile := cfg.GaiaClientCertFile` ... `keyFile := cfg.GaiaClientKeyFile` ... `certsDir := cfg.TLS.CertsDirectory` ... `return absPath(filepath.Join(certsDir, certFile)), absPath(filepath.Join(certsDir, keyFile))`]. `--client` changes the policy check only (observed). CONTEXT's "caught only by `gaia doctor`" does not hold. Document the unreadable key as the mis-permissioned state, state plainly that a too-open key is not detected and give `chmod 600`. Adding detection is new product capability, outside this phase.

Check ids [VERIFIED: apps/gaia/daemon/doctor.go:33-36: `CheckIDDaemonReachable  = "daemon.reachable"`, `CheckIDDatabaseUnlocked = "database.unlocked"`, `CheckIDCertValid        = "cert.valid"`, `CheckIDCertPermissions  = "cert.permissions"`], plus the `policy.access` page.

### Lost or missing certificate

1. **Wrong mount or variable:** fix the overlay. With `bind.create_host_path: false` Compose reports `invalid mount config for type "bind": bind source path does not exist: ...` [VERIFIED: local run].
2. **Never registered:** run the register command.
3. **Files lost, name already registered:** `gaia clients register` returns `AlreadyExists ... client already exists` with or without `--force` [VERIFIED: local run]. `gaia certs create-client <name>` does issue a working certificate for the registered name [VERIFIED: local run, also in the Compose copy], but only from the CA directory: in Compose it needed `state/etc/certs` mounted a second time, read-write, into `admin`. CONTEXT forbids a reference mounting the daemon's certs directory, it uses `ca.key` without the daemon, and it does not invalidate the lost certificate. **Do not document it without the ruling in Open Question 5.**

The base skill's "add `--force` only to replace a bundle on purpose" (SKILL.md:88-89) misleads and needs rewording under D-19.

### Swap recipes (D-02) and their proofs

Run on a temporary copy of the example. `libs/js` and `libs/rust` manifests say `0.1.0`; `release.yml` rewrites versions only at publish time.

| Lang | Swap | Proof it took effect |
|------|------|----------------------|
| Go | copy `libs/go` to `<copy>/.libs/go`; `go mod edit -replace github.com/stain-win/gaia/libs/go=./.libs/go`; `go mod tidy` | `go version -m <bin>` shows `=> ./.libs/go (devel)` |
| Rust | copy `libs/rust` to `<copy>/.libs/gaia-client`; rewrite its `version` to the pinned `0.0.2`; append `[patch.crates-io] gaia-client = { path = ".libs/gaia-client" }`; `cargo update -p gaia-client` | `cargo tree -i gaia-client` shows the path; `Cargo.lock` entry has no `source =` |
| JS | copy `libs/js`; `npm ci`; `npm version 0.0.0-local.<sha> --no-git-tag-version`; `npm run build`; `npm pack`; `npm install ./.libs/<tgz>` in the example copy | installed `package.json` version is the stamped one; lock `resolved` starts `file:` |

The proofs for npm and Rust must run against the built image or build stage, and CI must also run each proof against the unswapped build and require it to fail. Dockerfiles must `COPY . .` (or explicitly copy `.libs/`) before resolving dependencies so the same Dockerfile serves both legs. Recipes were proven on the host, not inside a Docker build (A3).

## Standard Stack

### Core

| Library / image | Version | Purpose | Notes |
|---|---|---|---|
| `github.com/stain-win/gaia/libs/go` | `v0.0.0-20261223150011-ac493a6bf89c` | Go client | stdlib `net/http` for the server |
| `gaia-client` [WARNING: flagged as suspicious — verify before using.] | `=0.0.2` | Rust client (tonic 0.11.0) | first-party |
| `actix-web` | `4` (lock resolved 4.25.0, rust-version 1.89) | HTTP server | [ASSUMED] name (official docs not read); `default-features = false, features = ["macros"]` was enough |
| `@stain-win/gaia-client` [WARNING: flagged as suspicious — verify before using.] | `0.0.2` exact | JS client | first-party |
| `next` [WARNING: flagged as suspicious — verify before using.] | `16.5.3` | App Router, standalone | tested version |
| `react`, `react-dom` | `19.3.1` | | [VERIFIED: npm registry]; in the bundled Next install docs |
| `typescript` [WARNING: flagged as suspicious — verify before using.] | `5.9.3` | | [ASSUMED]; tested; npm latest is 7.1.2, not tested |
| `@types/node`, `@types/react` [WARNING: flagged as suspicious — verify before using.] | `^24` / `^19` | | [ASSUMED] |
| `golang:1.26-alpine` + `alpine:3.22` | | Go image | same as hero app |
| `rust:1.97-alpine` + `alpine:3.22` | | Rust image | needs `apk add musl-dev`; built and ran |
| `node:24-alpine` | | Next image | built and ran; matches CI Node 24 |

Do **not** install the `server-only` npm package: Next handles the import internally ("installing `server-only` or `client-only` is optional", bundled doc `next/dist/docs/app/getting-started/server-and-client-components.md:586-606`). A build without it succeeded and a client import still failed the build [VERIFIED: local build]. This satisfies D-15.

### Alternatives Considered

| Instead of | Could use | Tradeoff |
|---|---|---|
| Overlay with `-f` | `include:` in the hero file | requires editing the hero file (rejected by CONTEXT) |
| Overlay | `compose.override.yaml` | only one auto-loads; three examples collide |
| Guide-runner specs | bespoke CI scripts | page commands would no longer be what runs (D-10 of Phase 3) |
| Node 24 | Node 26 | Node 26 throws on IP server names in grpc-js |

## Package Legitimacy Audit

`gsd-tools query package-legitimacy check`, verdicts as returned.

| Package | Registry | Downloads (seam) | Source repo | Verdict | Disposition |
|---|---|---|---|---|---|
| `next` | npm | 96.9M | vercel/next.js | SUS (`too-new`) | Flagged: planner adds `checkpoint:human-verify` |
| `react`, `react-dom` | npm | 291M / 276M | react/react | OK | Approved |
| `typescript` | npm | 472M | microsoft/TypeScript | SUS (`too-new`) | Flagged: checkpoint |
| `@types/node`, `@types/react` | npm | 699M / 267M | DefinitelyTyped | SUS (`too-new`) | Flagged: checkpoint |
| `@stain-win/gaia-client` | npm | 405 | stain-win/gaia | SUS (`too-new`, `low-downloads`) | Flagged: checkpoint (first-party) |
| `server-only` | npm | 38M | none | SUS (`no-repository`) | Not installed |
| `actix-web` | crates | 1.16M | actix/actix-web | OK | `[ASSUMED]` name: checkpoint |
| `tokio` | crates | 31.7M | tokio-rs/tokio | OK | Transitive only, no direct install |
| `gaia-client` | crates | 8 | stain-win/gaia | SUS (`low-downloads`) | Flagged: checkpoint (first-party) |

**Removed for SLOP:** none. `npm view <pkg> scripts.postinstall` was empty for every npm package above. Installs here used `--ignore-scripts` and builds worked, so keep `npm ci --ignore-scripts`. One `checkpoint:human-verify` may cover every SUS and `[ASSUMED]` row above, placed before the first install.

## Architecture Patterns

### System Diagram

```text
reader / CI runner
  1. hero guide: init -> daemon (unlocked from passphrase file) -> register(sample-app) -> app
  2. admin: clients register <name> -o /creds/<name>; secrets import
  3. -f compose.yaml -f <name>/compose.gaia.yaml up <name>
                                   |
      state/creds/<name> (ro) --> [service start] --mTLS gRPC--> daemon:50051
                                   |  ok, non-empty          |  error
                                   v                         v
                             keep in memory          message: cause, fix, docs URL; exit 1
                                   |                         v
                             listen 127.0.0.1:<port>   restart: on-failure:3
                             /health  /
  CI: leg A = as committed; leg B = same commands, client swapped for libs/
      both assert the seeded length; Next also scans browser-visible bytes
```

### Recommended Structure

```text
examples/
  go-service/   main.go go.mod go.sum Dockerfile compose.gaia.yaml .dockerignore .gitignore
  rust-actix/   src/main.rs Cargo.toml Cargo.lock Dockerfile compose.gaia.yaml .dockerignore .gitignore
  nextjs/       app/{layout,page}.tsx app/api/health/route.ts lib/{gaia,secret-store}.ts
                instrumentation.ts instrumentation-node.ts next.config.mjs package.json
                package-lock.json tsconfig.json Dockerfile compose.gaia.yaml .dockerignore .gitignore
apps/docs/content/integrations/{index,go,rust-actix,nextjs}.md
apps/docs/content/skills/consuming-gaia-secrets-{go,rust-actix,nextjs}.md
.claude/skills/consuming-gaia-secrets-{go,rust-actix,nextjs}/SKILL.md
apps/docs/data/guides/{integration,skill}-{go,rust-actix,nextjs}.yaml
```

Names (discretion): folders and client names `go-service`, `rust-actix`, `nextjs`; guide URLs `/integrations/{go,rust-actix,nextjs}`; skills as above. Nav: Integrations after Deployment.

The root `.gitignore` does not ignore `target/`, `node_modules/` or `.next/` under `examples/` [VERIFIED: `git check-ignore`], so each folder needs its own `.gitignore`. `go.work` is gitignored but present locally and lists `libs/go`; run Go commands in the example with `GOWORK=off`.

### Pattern 1: Compose overlay (tested shape)

```yaml
# examples/rust-actix/compose.gaia.yaml (paths are relative to ~/gaia-compose)
services:
  rust-actix:
    build: ./rust-actix
    user: "${GAIA_UID}:${GAIA_GID}"
    cap_drop: [ALL]
    security_opt: ["no-new-privileges:true"]
    environment:
      GAIA_ADDRESS: "daemon:50051"
      GAIA_CA_CERT: /creds/ca.crt
      GAIA_CLIENT_CERT: /creds/rust-actix.crt
      GAIA_CLIENT_KEY: /creds/rust-actix.key
    volumes:
      - type: bind
        source: ./state/creds/rust-actix
        target: /creds
        read_only: true
        bind: { create_host_path: false }
    ports: ["127.0.0.1:8082:8080"]
    depends_on:
      daemon: { condition: service_healthy }
    restart: on-failure:3
    healthcheck:
      test: ["CMD", "wget", "-qO-", "http://127.0.0.1:8080/health"]
      interval: 2s
      retries: 15
```

Keep `create_host_path: false` in all three: the hero guide warns that Compose creates a missing bind directory as `root`, which then blocks a later `register` [CITED: apps/docs/content/deployment/docker-compose.md:18]. Alpine images have `wget`; for Next use `node -e "fetch(...)"` (tested).

### Pattern 2: Startup contract (all three)

Read four variables; check each file opens (so the message can name the path); connect and fetch `production/database_url` under one deadline; **reject an empty value**; classify; print one line with cause, fix, URL; exit 1. Then listen.

| Class | Detect | URL (`https://docs.gaia.dev/troubleshooting/...`) |
|---|---|---|
| locked | gRPC code 9 `FailedPrecondition` | `database.unlocked` |
| file missing | ENOENT on a bundle path | `cert.valid` |
| file unreadable | EACCES | `cert.permissions` |
| permission denied | code 7 | `policy.access` |
| unreachable / TLS | code 14; Rust transport error; JS deadline message | `daemon.reachable` |
| not found / empty value | code 5 / `""` | guide's own section |

- **Go:** `status.Code(err)` works on the wrapped `NewClient` error (`Convert` -> `FromError` uses `errors.As`, grpc v1.83.2 `status/status.go:113`). `errors.Is(err, fs.ErrNotExist / fs.ErrPermission)` for files [ASSUMED]. Use `context.WithTimeout` for `GetSecret`.
- **Rust:** tonic's `Status` comes boxed in `GaiaError::StatusError`; compare `format!("{:?}", s.code()) == "FailedPrecondition"` or add `tonic = "0.11"`. Wrap the whole fetch in `actix_web::rt::time::timeout`; `create_tls_channel` sets no connect timeout [VERIFIED: libs/rust/src/tls.rs:20-25: `let channel = Channel::from_shared(format!("https://{}", config.server_address))` ... `.connect()` `.await?;`].
- **JS:** `connect` has a 5000 ms deadline, `getSecret` has none, so wrap it in `Promise.race`. The deadline message hides the cause, so it must list daemon down, wrong CA, client cert from another CA, wrong server name, and IP address.

### Pattern 3: Next.js (tested)

```js
// next.config.mjs
export default {
  output: 'standalone',
  serverExternalPackages: ['@stain-win/gaia-client'],
  outputFileTracingIncludes: { '/*': ['./node_modules/@stain-win/gaia-client/proto/**/*'] },
}
```
```ts
// instrumentation.ts
export async function register() {
  if (process.env.NEXT_RUNTIME === 'nodejs') await import('./instrumentation-node')
}
// instrumentation-node.ts
import { loadSecret } from './lib/gaia'
try { await loadSecret() } catch (err) {
  console.error(`nextjs: cannot fetch secret: ${(err as Error).message}`)  // plus fix and URL
  process.exit(1)
}
// lib/secret-store.ts
import 'server-only'
const g = globalThis as unknown as { __gaia?: { secret?: string } }
export const store = (g.__gaia ??= {})
```

Page and route set `export const dynamic = 'force-dynamic'`. Dockerfile copies `.next/standalone` and `.next/static`, sets `HOSTNAME=0.0.0.0`, runs `node server.js`. `✓ Ready` is printed **before** `register()` finishes, so health checks must be HTTP, not log based. From `gaia-api.ts` keep only the create-client call; drop `protoPath`, `hostOverride` (default `"localhost"`), the address fallback and lazy init.

### Pattern 4: CI

- **Spec per language**, `source:` the guide page, `after: [deployment-docker-compose]`. New specs enter the `guides` matrix automatically (`ci.yml` job `guides-list`).
- **Getting the example into the sandbox:** add a download key (for example `example=go-service`) beside `ansible` in `DOWNLOAD_KEYS` (`extract-commands.mjs:31`) and in the placement code (`run-guide.mjs:497-521`). Copy **tracked files only** (`git ls-files`), so leg A really is a cold clone. The page's real command downloads the folder from the repository.
- **Leg B:** a runner flag (`--local-libs`) that applies the swap right after placement, plus an optional spec key naming the language (`OPTIONAL_SPEC_KEYS`). Matrix `libs: [published, local]` for integration specs. Leg B needs Node for `libs/js` and Rust for `cargo update`.
- **Assertions:** expected `text` blocks are matched line by line as substrings, and every block must exit 0 (`run-guide.mjs:537-549`). Include `(34 characters)` or equivalent so an empty value fails.
- **Failure blocks:** capture `T=$(date -u +%Y-%m-%dT%H:%M:%SZ)` and use `logs --since "$T"`, so an old line cannot satisfy the check. Poll instead of a fixed sleep. End each section recovered (`up -d --wait`). Failure blocks added to the hero page also run in every spec that chains it.
- **Failure causes used:** `admin lock`; move `<name>.crt` aside (fix: put it back, the wrong-or-missing-file case); `chmod 000 <name>.key` (fix `chmod 600`). All three worked [VERIFIED: local run, Docker Desktop].
- **Skills:** one `skill-*.yaml` per skill, `after:` the hero guide and that language's spec.
- **Generated-code drift gate (needed):** `make guide-binary` (the binary the guide runs use) does not run protoc, although the `test`, `build` and `lint` jobs run `make protoc`; and `apps/gaia/proto/*.pb.go`, `libs/go/proto/*.go`, `libs/rust/src/proto.rs` are committed. An edited `.proto` without regeneration would not reach the integration runs, and no job regenerates the library code. Add a job that regenerates all of them plus the two `.proto` copies and fails on a diff, ignoring the `protoc` version header (`git diff -I`), with pinned plugin versions (committed headers: `protoc-gen-go v1.36.7`, `protoc v5.29.3`). Today app and Go code are in sync; `proto.rs` differs from a fresh generation in comment lines only (zero differences with `//` lines removed), so regenerate it once first [VERIFIED: local regeneration].

### Pattern 5: Browser leak scan (D-16)

Seed a random hex sentinel (no characters that HTML or RSC would escape). Assert the page reports the sentinel's length, then search: `GET /`, `GET /` with header `RSC: 1`, `GET /api/health`, a 404, every file in `.next/static` and `public/`. **Deliberate leak:** a fixture kept outside `examples/` (copied in by CI) where a server page passes the secret as a prop to a `'use client'` component. In the prototype it built cleanly despite `server-only` and leaked into both HTML and RSC payload; static chunks had no hit [VERIFIED: local run]. Require the scan to fail on it. `server-only` alone does not prevent leaks.

### Skills and publishing (D-18 to D-22)

Four places hardcode one skill; all must take a list: `build-agent-surface.mjs:118-121` (`SKILL_PATH`, llms.txt line), `check-urls.mjs:32` (`RAW_URLS`), `deploy/docker/Dockerfile.docs` `COPY`, and `Dockerfile.docs.dockerignore` (allowlists one `SKILL.md`). `test/skill.test.mjs` asserts one install command of a fixed form (lines 145-155). Also check `verify-site.mjs` and `apps/docs/content/_meta.js`.

- **Remove `/integrations` from `apps/docs/reserved-prefixes.txt`** in the same change as the first page, or the build fails. Update `urls.manifest`.
- **Code-matches-examples test:** the content gate rejects raw HTML including comments, so mark fences with info-string metadata (```` ```go file=examples/go-service/main.go ````) and assert the block is a verbatim contiguous excerpt. Include a known-bad case.
- **One install command** [ASSUMED for curl flag behaviour]: `curl -fsSL --fail-early --create-dirs -o .claude/skills/<n1>/SKILL.md <url1> -o .claude/skills/<n2>/SKILL.md <url2> ...`.
- **Base skill gaps (D-19):** description claims all three languages, so it competes with the new skills (narrow it and point to them); failure table says only "unlock the daemon" (no exact command); no missing or unreadable certificate remedy; the `--force` sentence; TypeScript snippet lacks the Next settings and the DNS-name rule.

## Don't Hand-Roll

| Problem | Don't build | Use instead | Why |
|---|---|---|---|
| gRPC/TLS plumbing | custom stubs or `tls.Config` in examples | the three client libraries | that is what is being verified |
| Secret cache with refresh or retry | loops in app | Compose `restart`, startup fetch | D-08, D-09 |
| New test runner | bespoke CI shell | `run-guide.mjs` specs | page is the test |
| Client-import guard | lint rule | `import 'server-only'` | built into Next |
| Certificate issue | openssl | `gaia clients register` (lost-certificate path: Open Question 5) | same CA and profile |

## Runtime State Inventory (D-13 removal of `playground/`)

| Category | Items found | Action |
|---|---|---|
| Stored data | None: no playground Docker volume on this machine (`docker volume ls`) | none |
| Live service config | None found; CI and release workflows do not reference `playground` (`git grep`) | none |
| OS-registered state | None found | none |
| Secrets / env vars | Inline `GAIA_PASSPHRASE` in `playground/docker-compose.yml` goes away with the file; `GAIA_HOST_OVERRIDE` exists only there | none |
| Build artifacts | Ignored `playground/web/{node_modules,.next,next-env.d.ts}` survive `git rm` | local cleanup, user's choice |

22 tracked files. Tracked references outside the folder: `.claude/CLAUDE.md:19` and `.planning/PROJECT.md` ("Matches the existing `playground/web` stack"). `docs/GAIA_PLAYGROUND.md` is untracked and the user's (CONTEXT).

## Common Pitfalls

1. **Silent wire break.** Empty string, exit 0. Reject empty, assert length, in both legs.
2. **Plain Cargo patch ignored.** Warning only. Rewrite the version and prove the source.
3. **JS client bundled by Turbopack.** `ENOENT ... '/ROOT/node_modules/@stain-win/gaia-client/proto/gaia-client.proto'`. Externalise **and** include the proto (externalising alone still failed).
4. **Module variable not shared** between `instrumentation` and pages (`moduleLocal` stayed unset). Use `globalThis`.
5. **Throwing in `register()`** leaves a zombie 500 server. Use `process.exit(1)`.
6. **IP address with the JS client.** Connect times out: Node 26 rejects IP server names (grpc-js 1.14.7); Node 24 only warns (DEP0123) for that call, the full connect on 24 by IP was not tested. Use DNS names.
7. **Rust errors carry no path** and hide causes in `source()`.
8. **`up` right after `lock`** may still see a healthy daemon, or fail on dependency health; use `restart` for the failure block.
9. **Shared image tag.** The hero file builds `gaia-hero:local`; a local guide run overwrites that tag on the developer's machine.
10. **Never `make clean`** (deletes `libs/go/proto` and all of `libs/rust`; CR-01).
11. **Release pins.** Publishing runs only when `libs/` changed (`release.yml:116,180`: `if: needs.check-libs-changes.outputs.libs_changed == 'true'`), so client pins do **not** follow `apps/docs/data/release.yaml`. Keep them out of `set-release-pins.sh` and `release-pin.test.mjs` (that test reads every guide spec source, so check how integration pages state versions). Bump in a follow-up PR **after** publish: Go `go get github.com/stain-win/gaia/libs/go@<release commit>` (a commit cannot contain its own pseudo-version; the hero app still pins `298c65e`), npm and Cargo to the new exact version with lockfiles. A CI note comparing pins with registry latest is optional.

## Code Examples

The tested Rust shape (built and served in the hero stack):

```rust
let config = GaiaClientConfig::new(var("GAIA_ADDRESS")?, var("GAIA_CA_CERT")?,
    var("GAIA_CLIENT_CERT")?, var("GAIA_CLIENT_KEY")?);
let mut client = GaiaClient::connect(config).await?;
let value = client.get_secret("production", "database_url").await?.value;
// then: reject empty, store in web::Data, HttpServer::new(...).bind(("0.0.0.0", 8080))
// on Err: eprintln!(cause, fix, url); std::process::exit(1)
```

The Go reference grows from `deploy/docker/app/main.go` (four-variable loop, `client.NewClient(client.Config{...})`, `GetSecret(ctx, "production", "database_url")`), adding `net/http` with `/health` and one route returning the length. It was not built as a service in Docker (A4).

## State of the Art

| Old approach | Current | Impact |
|---|---|---|
| Playground: lazy client, hand-passed `protoPath`, host override, values rendered to page | startup fetch, externalised package, length only | delete playground |
| `server-only` as a dependency | built into Next | one fewer package |
| IP SNI tolerated | rejected by Node 26 | DNS names only |

## Assumptions Log

| # | Claim | Section | Risk if wrong | Settled by |
|---|-------|---------|---------------|------------|
| A1 | tonic 0.11 connect to a silent address can hang for the OS TCP timeout | Pattern 2 | timeout wrapper is merely redundant | run the Rust service against a blackholed address without the wrapper |
| A2 | The three failures behave the same on Linux CI (tested on Docker Desktop arm64 only; its bind-mount permissions can differ) | Pattern 4 | failure blocks need other causes | first Linux runner run of one integration spec |
| A3 | npm and Cargo swaps work inside the Docker builds (proven on host) | Swap recipes | Dockerfile copy order changes | first `--local-libs` build |
| A4 | Go service image builds like the hero app image | Code Examples | minor | first `docker build` of `examples/go-service` |
| A5 | `fs.ErrNotExist` / `fs.ErrPermission` unwrap from Go client errors (`%w` is used in client.go) | Pattern 2 | classify by message | a unit test in the Go example |
| A6 | Runner's apt protoc output differs from 29.3 only in headers | Pattern 4 | pin protoc in the drift job | first drift-job run |
| A7 | curl `--fail-early --create-dirs` behaves as described | Skills | change command | run it against the local docs container, one URL missing |
| A8 | The rustls-webpki advisories (CRL handling) are not reachable through this client | Security | upgrade becomes urgent | read the advisories against tonic 0.11's verifier setup |
| A9 | On Node 24 the JS client connects by IP address (only the warning was observed, no full connect) | Pitfall 6 | IP addresses fail there too | run the client by IP in `node:24-alpine` against a daemon |

## Open Questions (RESOLVED)

Ruled 2026-12-27; 04-CONTEXT.md is authoritative.

- 1 RESOLVED: version-keyed waiver (D-24).
- 2 RESOLVED: per-client bundle folder and mount for the hero app (D-25).
- 3 RESOLVED: unreadable key is enough; Claude's reading, see CONTEXT § Claude's Discretion.
- 4 RESOLVED: yes, correct the `cert.valid` catalog entry (D-26).
- 5 RESOLVED: option (b), with a new thin `gaia clients revoke` command (D-26). Correction: the text of question 5 below says the TUI can revoke; it cannot. Only the `RevokeClient` RPC exists today (`apps/gaia/README.md:76`).
- 6 RESOLVED: `main` now, release tag at the next release (D-27).

1. **How may an intentional breaking change merge before a new client is published?**
   - What we know: both legs run the commit daemon, so leg A fails on an intentional break until publish. For a source-level API break the example code cannot compile against both old and new client.
   - Recommendation: a committed waiver file, one entry per language, naming the exact published client version, the expected failure line and a reason. It inverts leg A only: the run must fail **with that line** (success, or another failure, fails CI). It is invalid once the example pins another version, which forces its removal at the bump. Leg B is never waived. Nothing is skipped and the waiver is visible in the PR diff. Cost: `main` holds an example that does not work as committed until the follow-up. The alternative, publishing a client from a pre-merge tag, changes the release process.
2. **The hero `app` mounts all of `./state/creds`, so it can read every bundle registered under it.**
   - What we know: `compose.yaml:119-120` mounts `./state/creds:/creds:ro`; a container with the same uid and mount read another client's key (227 bytes). The base skill already registers to `/creds/<name>`, so this predates the phase.
   - Recommendation: register `sample-app` into `state/creds/sample-app` and mount only that. It touches `compose.yaml`, the guide and its guard line; existing stacks need their bundle moved.
3. **Is "key unreadable" enough for INTEG-06's "mis-permissioned", given too-open keys are detected by nothing?**
   - Recommendation: yes, document both as above; log detection as a todo.
4. **Should the `cert.valid` troubleshooting page be amended?** (Depends on the ruling in 5.) Its `gaia clients register <name> -o <certs-dir> --force` remedy fails for an already registered name.
   - What we know: the page is generated, not hand-written (`scripts/check-docs-drift.sh:6` lists troubleshooting; `doctor_catalog_test.go:96-97` says the catalog entry carries its documentation). A change means editing the doctor catalog in Go and running `make docs-generate`.
   - Recommendation: once 5 is ruled, put that route in the catalog entry and have guides link it. Until then the guides state the fix themselves.

5. **What is the documented remedy when a registered service's certificate or key is lost?**
   - What we know: `register` cannot reissue; `certs create-client` works but needs write access to the CA directory, which CONTEXT bars references from mounting, and leaves the lost certificate valid.
   - Options: (a) offline reissue on the host as an operator step, with that constraint explicitly excepted; (b) revoke the old client (TUI or RPC; the CLI has no revoke command) and register a new name, then re-import secrets and change the policy and overlay; (c) add a reissue command to the product, which is new capability and likely out of scope.
   - Recommendation: (b) for a key that may have leaked. For the documented failure state, use the wrong-or-missing-file case (restore or remount), which CI already executes.
6. **Which ref does a reader download `examples/<name>` from?**
   - What we know: guide version pins must equal `apps/docs/data/release.yaml` (`v0.0.2`), and that tag has no `examples/` projects. CI substitutes the download, so it cannot detect a dead URL.
   - Options: the `main` branch archive (exists as soon as the phase merges, drifts from the released daemon), or the next release tag with the integration pages published alongside it.
   - Recommendation: `main` for this phase, switching to the tag at the next release through `set-release-pins.sh`. Settled by your choice of whether these pages may ship before a release.

## Environment Availability

| Dependency | Required by | Available | Version | Fallback |
|---|---|---|---|---|
| Docker / Compose | all runs | yes | 29.10.2 / v5.8.1 | none needed |
| Go | Go, daemon | yes | 1.26.1 local | |
| Node | Next, docs | yes | 26.7.0 local; CI 24 | use `node:24-alpine` |
| Cargo | Rust swap | yes | 1.97.0 | run in `rust` image |
| protoc + plugins | drift gate | yes | 29.3 local; apt in CI | pin |
| Anthropic API key | D-23 | not checked | | manual step |

## Validation Architecture

### Test Framework

| Property | Value |
|----------|-------|
| Framework | `node:test` (apps/docs), guide runner for integrations, `go test` |
| Config | `apps/docs/package.json` (`"test": "node --test \"test/*.test.mjs\""`) |
| Quick run | `npm --prefix apps/docs test` |
| Integration run | `GOOS=linux GOARCH=<arch> make guide-binary && node apps/docs/scripts/run-guide.mjs integration-<lang> --binary bin/guide/gaia-linux-<arch>` |
| Full suite | `make test`, `npm --prefix apps/docs test`, `npm --prefix apps/docs run build`, all specs both legs |

### Phase Requirements -> Test Map

| Req | Behaviour | Type | Command | Exists? |
|-----|-----------|------|---------|---------|
| INTEG-03/04/05 | cold-clone build, fetch, correct length | integration | runner `integration-<lang>` with and without `--local-libs` | Wave 0 |
| INTEG-05 | no leak; deliberate leak caught | integration | scan script, both directions | Wave 0 |
| INTEG-06 | locked, missing cert, unreadable key, recovery | integration | failure blocks in the same specs; hero spec | hero spec yes, blocks no |
| INTEG-07 | swap proven; drift gate; waiver logic; no path filter | unit + CI | `npm --prefix apps/docs test`; drift job | Wave 0 |
| AGENT-05 | skills published, listed, commands run, code matches | unit + integration | `skill.test.mjs`; `skill-<lang>` specs | partly |

### Sampling Rate
- **Per task commit:** docs unit tests; for example code, a `docker build` of that folder.
- **Per wave merge:** the affected integration spec, both legs.
- **Phase gate:** all specs green; then D-23 by hand.

### Wave 0 Gaps
- [ ] runner support for `example=` placement and `--local-libs`, with tests in `test/extract-commands.test.mjs` / `test/guides`
- [ ] swap scripts with proofs and known-bad tests
- [ ] leak scan plus fixture
- [ ] skill-list generalisation and code-excerpt test
- [ ] generated-code drift job (and one-time `proto.rs` regeneration)

## Security Domain

| ASVS | Applies | Control |
|---|---|---|
| V2 Authentication | yes | mTLS client certificate per service |
| V3 Session | no | |
| V4 Access Control | yes | per-client policy: own `production` only (base skill); default policy also grants `common`, so pass `--policy` |
| V5 Input Validation | minimal | routes take no input |
| V6 Cryptography | yes | existing TLS stacks; nothing hand-rolled |
| V7 Errors and Logging | yes | messages name paths and causes, never values |
| V14 Configuration | yes | non-root, `cap_drop: [ALL]`, `no-new-privileges`, ro mount, loopback ports |

| Threat | STRIDE | Mitigation |
|---|---|---|
| Secret in client bundle / RSC | Information disclosure | `server-only` plus response scan with positive control |
| One service reads another's key | Info disclosure / spoofing | own-bundle mount; Open Question 2 |
| Secret baked into image | Info disclosure | fetch at runtime only; build needs no daemon |
| Swapped or squatted client package | Tampering | exact pins, lockfiles |
| HTTP route exposure | Info disclosure | bind `127.0.0.1`; length only |

**Dependency note:** the Rust prototype's lock resolves `rustls 0.22.4` and `rustls-webpki 0.102.8` via tonic 0.11. A web search found advisories for that webpki line with fixes only in 0.103+ ([RUSTSEC-2026-0049](https://rustsec.org/advisories/RUSTSEC-2026-0049.html), [RUSTSEC-2026-0104](https://rustsec.org/advisories/RUSTSEC-2026-0104)); the advisory pages themselves were not read. Fixing it means upgrading tonic in `libs/rust`, outside this phase. Record a todo.

## Sources

### Primary (run or read this session)
- Scratch daemon from HEAD with published Go, npm and crates clients; wire-break daemon; regeneration of generated code
- Copy of the hero stack with Rust and Next.js overlays: build, run, lock, missing cert, unreadable key, reissue
- Repo files cited inline; `npm view`, `cargo info`, `go list -m`
- Next.js 16.5.3 bundled docs (`node_modules/next/dist/docs`)

### Secondary
- WebSearch for the rustls-webpki advisories

Context7 and the `research-plan` / `research-store` seam were not used.

## Metadata

**Confidence:** Standard stack HIGH (built and run; Go service image not built). Architecture MEDIUM-HIGH (overlay tested; runner changes and CI legs are design). Pitfalls HIGH (reproduced).

**Valid until:** about 2027-01-26; re-check pins if a client is published.
