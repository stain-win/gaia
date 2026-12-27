# Phase 4: Language Reference Integrations - Context

**Gathered:** 2026-12-27
**Status:** Ready for planning

<domain>
## Phase Boundary

This phase delivers copyable, CI-verified services that fetch a secret from Gaia over mTLS on the first try:

1. **Go reference service** (INTEG-03), **Rust/Actix reference service** (INTEG-04) and **Next.js reference app** (INTEG-05), each building from a cold clone.
2. **Failure states** for all four integrations, the Phase 3 hero included: daemon locked, certificate missing or mis-permissioned, each with its exact remediation (INTEG-06).
3. **CI re-verification** of every reference integration, so a breaking daemon or `.proto` change fails the build (INTEG-07).
4. **A matching skill for each integration** (AGENT-05).

Requirements: INTEG-03, INTEG-04, INTEG-05, INTEG-06, INTEG-07, AGENT-05.

**Not in this phase:** troubleshooting prose beyond the per-integration failure sections, docs search, `docs/` journal migration, README reductions, skill versioning (Phase 5); anything MCP (Phases 6–8); choosing or deploying a public docs host; new secret-management capabilities.

**Hard constraint carried from PROJECT.md:** nothing here may weaken mTLS, at-rest encryption, memory wiping, audit logging or rate limiting. No reference may use `--unsafe` / `gaia dev`, show an inline passphrase, run as root to get around file permissions, mount the daemon's own certs directory, or widen key permissions. ROADMAP.md § Carried Constraints also applies: secrets and keys reach an app only as mounted files, never as a plaintext `environment:` value, and hand-written guides link to the generated reference instead of restating flags, RPC signatures or config keys.

</domain>

<decisions>
## Implementation Decisions

### Client source and CI (INTEG-03, INTEG-04, INTEG-05, INTEG-07)

- **D-01:** Each reference's committed manifest pins the **published client package** (npm `@stain-win/gaia-client`, crates.io `gaia-client`, the Go module `github.com/stain-win/gaia/libs/go`), so a copied folder builds outside this repo.
- **D-02:** CI builds and runs each reference **twice**: once exactly as committed, and once with **only the client dependency swapped for this repo's `libs/`**. Nothing else differs between the two runs. This follows the Phase 3 rule that only the release download is substituted (03-CONTEXT D-11).
- **D-03:** The reference projects live in **`examples/<name>/`**, one folder per language (for example `examples/go-service`, `examples/rust-actix`, `examples/nextjs`). — **Reversibility:** costly — guides, skills and CI jobs will all name these paths, and readers will copy from them.
- **D-04:** The references **plug into the existing hero stack** in `deploy/docker/`: the reader brings that stack up, then registers and adds the example service to it. No reference carries its own copy of the init, register and hardening setup.
- **D-05:** CI re-verifies every reference integration against a daemon built from the commit under test, on **every push and pull request CI already runs for, with no path filter**.

### App shape (INTEG-03, INTEG-04)

- **D-06:** The Go and Rust references are **small long-running HTTP services** with a health endpoint and one route that uses the secret without ever returning it. The Rust one uses Actix. No database or other backing service is added.
- **D-07:** The Go reference **grows from the hero sample app's connect code** and must not duplicate that one-shot program (carried from 03-CONTEXT D-04).
- **D-08:** Every reference fetches its secret **once at startup, before accepting traffic, and keeps it in memory**. The guides state that a changed secret needs an app restart.
- **D-09:** If the secret cannot be fetched at startup, the service **exits non-zero at once** with a message naming the cause, the fix and the docs troubleshooting URL. There is no retry loop inside the app; restarting is left to Compose or systemd.

### Failure states (INTEG-06)

- **D-10:** Each integration's guide has a **failure-states section** covering at least daemon locked and certificate missing or mis-permissioned. It shows the output the reader will see and the exact fix, and links to the existing `/troubleshooting/*` page. The hero deployment guide gets this section too.
- **D-11:** CI **executes the failure sections**: it causes each failure, checks the documented message appears, applies the documented fix, and checks the service recovers.

### Next.js and playground (INTEG-05)

- **D-12:** The Next.js reference is a **new, minimal app in `examples/nextjs`** that reuses the useful parts of `playground/web/src/app/gaia-api.ts`.
- **D-13:** The tracked **`playground/` directory is removed**, along with tracked links to it, so no insecure Next.js example is left to copy.
- **D-14:** The Next.js app fetches its secret at server start through **`instrumentation.ts`**, matching D-08 and D-09. `next build` must not need a Gaia daemon.
- **D-15:** The module that talks to Gaia imports **`server-only`**, so importing it from client code fails the build.
- **D-16:** CI **scans for the secret in everything the browser can receive**: it seeds a unique secret value, then searches the client bundle, HTML, RSC payload and API responses for it. CI also runs a **deliberate leak** and requires the scan to catch it.
- **D-17:** The app has **one plain server-rendered page and an `/api/health` route**. The page says the secret was loaded and may show its length, but never the value or anything else derived from it. No Tailwind, icon or styling dependencies.

### Skills (AGENT-05)

- **D-18:** There are **three thin language skills**, one each for Go, Rust/Actix and Next.js. Each holds only what is specific to its stack (code, build, failure output). Registering the client, policy and mounting the bundle stay in `consuming-gaia-secrets`, which each one points to.
- **D-19:** **`consuming-gaia-secrets` is the hero integration's skill.** There is no deploying skill (03-CONTEXT D-20 stands). Its trigger text and failure states are checked against this phase's criteria and tightened if they fall short.
- **D-20:** The docs skills page gives **one copy-exact command that installs the base skill and all three language skills**. Each language skill also links to the base skill's published URL, in case it was installed alone.
- **D-21:** The language skills are **published on the docs site at stable URLs** and listed in `llms.txt`, as the base skill is (carried from 03-CONTEXT D-21). Integration guide pages are published URLs under the same contract. — **Reversibility:** one-way — the URL manifest is append-only, and a later rename costs a permanent redirect per page.
- **D-22:** CI **runs the skills' command blocks** and **checks that code shown in the skills matches `examples/`**.
- **D-23 [informational]:** At phase verification, **one hand-started headless Claude Code run per language** confirms that the right skill loads for that task and the app fetches its secret. This is a verification step after the last plan, run by hand because it costs tokens and needs an API key. It is not the full Phase 3 protocol: no Codex run and no freeze.

### Rulings after research (2026-12-27, INTEG-06, INTEG-07)

Research (04-RESEARCH.md § Open Questions) raised these; the user ruled on each.

- **D-24:** Both CI runs of D-02 target the daemon built from the commit under test. An **intentional breaking change** merges through a committed, **version-keyed waiver**: one entry per language naming the exact published client version, the expected failure message and a reason. It inverts only the as-committed run, which must then fail **with that message**; success or any other failure fails CI. The waiver is invalid once the example pins another version. The run against this repo's `libs/` is never waived.
- **D-25:** The hero stack's **`sample-app` is registered into `state/creds/sample-app` and mounts only that folder**, so it cannot read other clients' keys. `compose.yaml`, the hero guide and its check change together, and the guide tells owners of an existing stack to move their bundle.
- **D-26:** The documented remedy for a registered service whose certificate or key is **permanently lost** is: revoke the old client, register a new name, re-import its secrets, and update its policy and mount. Neither the CLI nor the TUI can revoke today, so this phase **adds `gaia clients revoke <name>`**, a thin command over the existing `RevokeClient` admin RPC. It is the one exception to "no new secret-management capabilities" above: no new RPC, daemon behaviour or TUI action. As a destructive command it needs a confirmation gate with an explicit non-interactive opt-in. The `cert.valid` troubleshooting page is corrected at its source (the Go doctor catalog), the CLI reference is regenerated, and the "no command to revoke a client yet" line in `apps/gaia/README.md` and the revocation text in `concepts.md` are updated. No guide documents `gaia certs create-client` as this remedy.
- **D-27:** Guides download `examples/<name>` from the **`main` branch** for now and switch to the release tag at the next release, through the existing release-pin script.

### Rulings after the first plan check (2026-12-27)

- **D-28:** The Next.js reference pins **Next.js 16.5.3**. ROADMAP's "Nextra 4.6.x pins to Next.js 16.1.x" constraint applies to the docs site only.
- **D-29:** While a language has an active waiver (D-24), the as-committed run may switch the **hero prerequisite's sample app** to this repo's client. The example under test still uses the published client and must fail with the stated message. This is a narrow exception to D-02.
- **D-30:** Phase 4 updates **two lines of the tracked `.claude/CLAUDE.md`**: the `playground/web` mention (completing D-13) and the outdated `consuming-gaia-secrets` description. Nothing else in that file changes.
- **D-31 [informational]:** The user **accepts plans of 15 to 21 files** (04-01, 04-03, 04-05, 04-08, 04-10, 04-12, 04-13). Each records the reason: mostly small new files, generated docs or one-line edits. File count alone is not a blocker for them.
- **D-32:** D-04 covers the shared stack (init, daemon, register). Each example's Compose overlay **may state its own container's hardening** (non-root user, `cap_drop: [ALL]`, `no-new-privileges`).
- **D-33:** `gaia doctor` keeps the register command as `remediation.command` for `cert.valid`, preceded in `message` by a **note that an already registered client cannot be registered again**, with the `cert.valid` page link. **`cert.permissions` gets the same note** where it prints that command. JSON fields are unchanged.

### Claude's Discretion

The user did not constrain these; research and planning decide them:

- Exact folder names, skill names, guide URL slugs and nav order. Lock the slugs before they enter `apps/docs/urls.manifest`.
- What the secret-using route does in each service (D-06), as long as nothing derived from the value beyond its length can leave the process.
- Dockerfile shape, base images, framework versions and lockfile policy for each reference.
- Whether each reference joins the hero stack through a Compose override file, an extra compose file or another mechanism (D-04).
- Whether the integration checks extend the existing guide runner (`apps/docs/scripts/run-guide.mjs`, `apps/docs/data/guides`) or use separate jobs. Commands on a page must still be the ones that run (03-CONTEXT D-10).
- How the browser-visible scan and deliberate leak are built (D-16).
- "Mis-permissioned" (D-10) is read as a key the process cannot read. A too-open key loads normally and `gaia doctor` does not detect it for a service; guides say so, and detection is logged as a todo. (Claude's reading, reported to the user, not asked.)

### Open questions for research

These follow from the decisions above and were not asked of the user:

- **Hero stack extension.** The `register` service in `deploy/docker/compose.yaml` registers only `sample-app`. Find how a second client is registered and its bundle mounted without editing the hero file by hand. The `admin` tools service and the base skill's existing steps are the starting point.
- **What "mis-permissioned" looks like from the app.** A key the process cannot read is an error the app sees. A key that is too open may load without complaint and be caught only by `gaia doctor`. Establish what each client library does before writing the documented output (D-10).
- **When a locked daemon shows up.** Connecting may succeed while locked and only `GetSecret` fail with `FAILED_PRECONDITION`. Check this per library, and check how to lock the hero daemon in CI, since it unlocks itself at start.
- **Which daemon each run targets, and how an intentional break lands (D-01, D-02, D-05).** If the as-committed run uses the published client against the daemon from the commit under test, a deliberate breaking `.proto` change cannot go green until a new client is released, and a release normally follows the merge. Settle which daemon each of the two runs targets and the path for an intentional break, without letting an accidental one pass (success criterion 5).
- **Swapping in `libs/` (D-02).** The manifests in `libs/js` and `libs/rust` say `0.1.0`, while the current release is `0.0.2`. Cargo `[patch]` applies only to a compatible version, so a plain patch may be ignored. The swap must be proven to take effect.
- **Exact npm pin (D-01).** npm also carries a stale `0.1.0` from 2025-11, which is semver-higher than the current `0.0.2` and has the same number as the local `libs/js` manifest. A loose range could resolve to it, so the pin needs to be exact.
- **Go module version.** `libs/go` has no tagged version; the module proxy resolves a pseudo-version (the hero app pins one). Decide what the Go reference pins and how the published pins get bumped after a release.
- **Next.js exit from `instrumentation.ts` (D-14).** Confirm that a failure in the hook can end the process non-zero with a readable message, and that the hook does not run during `next build`.
- **JS client in standalone output.** The playground passes `protoPath` by hand in production because the proto file is loaded at runtime, and it sets a TLS host override. Find what a clean `output: "standalone"` image needs.
- **Rust client environment name.** `GaiaClientConfig::from_env` reads `GAIA_SERVER_ADDRESS`, while Go, JS and the hero stack use `GAIA_ADDRESS`. The base skill works around it with explicit variables; the reference should do the same unless planning finds a reason to change the library.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Scope and requirements
- `.planning/ROADMAP.md` § "Phase 4: Language Reference Integrations" — goal and the five success criteria; § "Carried Constraints"
- `.planning/REQUIREMENTS.md` — INTEG-03..INTEG-07, AGENT-05 (and DOCS-05..09, AGENT-07 to know what is Phase 5)
- `.planning/PROJECT.md` § Core Value, § Constraints — the pass/fail test and the security constraint

### Locked by earlier phases
- `.planning/phases/03-hero-deployment-core-value-proof/03-CONTEXT.md` — D-01..D-05 (hero stack shape, sample app), D-10/D-11 (page is the test script, only the download substituted), D-19..D-23 (skill scope, delivery, URLs), D-24 (namespace resolution and `PermissionDenied`)
- `.planning/phases/02-docs-site-drift-proof-reference/02-CONTEXT.md` — D-05/D-06/D-09 (URL contract, manifest), D-10/D-11 (`.md` siblings, `llms.txt`), D-12 (MDX allowlist)
- `.planning/phases/01-unattended-onboarding-path/01-CONTEXT.md` — D-01..D-09 (client bundle, modes, `--policy`), D-11..D-17 (passphrase file rules), D-18..D-24 (doctor, check ids)
- `.planning/phases/02-docs-site-drift-proof-reference/02-REVIEW-DISPOSITION.md` — CR-01 (`make clean` deletes tracked client library source)
- `CLAUDE.md` § "Security Boundaries — What Must NOT Change"

### Research
- `.planning/research/PITFALLS.md` — "works on the author's machine" and happy-path-only integrations
- `.planning/research/ARCHITECTURE.md`, `.planning/research/FEATURES.md` — integration expectations

### Assets this phase changes or builds on
- `deploy/docker/compose.yaml`, `deploy/docker/app/`, `deploy/docker/README.md` — hero stack and sample app
- `examples/` — home of the new projects; holds policy samples and exec demos today
- `playground/` — source for the Next.js client code, then removed
- `libs/go/`, `libs/js/`, `libs/rust/` — client libraries, their READMEs and examples
- `proto/gaia-client.proto` — client-facing service definition
- `.claude/skills/consuming-gaia-secrets/SKILL.md` — base skill
- `apps/docs/content/skills/`, `apps/docs/content/deployment/docker-compose.md`, `apps/docs/content/troubleshooting/` — skill pages, hero guide, failure targets
- `apps/docs/urls.manifest`, `apps/docs/data/guides`, `apps/docs/scripts/run-guide.mjs` — URL contract and the guide runner
- `.github/workflows/ci.yml` — `guides-list` and `guides` matrix jobs; `check-client-proto-sync`
- `.github/workflows/release.yml` — `publish-npm`, `publish-crates`

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- **Hero stack (`deploy/docker/compose.yaml`)** — `init`, `daemon`, `register`, `app` and an `admin` tools-profile service, all running as the host user with capabilities dropped.
- **Hero sample app (`deploy/docker/app/main.go`)** — reads `GAIA_ADDRESS`, `GAIA_CA_CERT`, `GAIA_CLIENT_CERT`, `GAIA_CLIENT_KEY`, fetches `production/database_url` and prints only its length.
- **Guide runner and `guides` CI matrix** — extracts a page's commands and runs them in an empty sandbox against a binary built from the commit under test.
- **`consuming-gaia-secrets` skill** — already has working connect snippets for Go, TypeScript and Rust, and a gRPC status-code table.
- **`gaia doctor --json`** and the five `/troubleshooting/<check-id>` pages — targets for the failure sections.
- **`playground/web/src/app/gaia-api.ts`** — single cached client per Node process.

### Established Patterns
- Anything mechanically checkable is gated in CI. A gate that searches for something is itself tested against a known-bad case.
- Docs content uses only allowlisted MDX components, and each page has a `.md` copy.
- Containers mount only the client's own bundle, read-only, and run as the user that owns it.

### Integration Points
- `.github/workflows/ci.yml` — new integration jobs, or new guide specs picked up by the existing matrix.
- `apps/docs/content/_meta.js` and `apps/docs/urls.manifest` — new guide and skill pages.
- Docs skills page — the single install command (D-20).

### Known Gaps Confirmed by Scouting
- `playground/docker-compose.yml` sets an inline `GAIA_PASSPHRASE`, which a safe-mode daemon rejects; its `web` service runs as root and mounts the daemon's whole certs volume.
- `playground/web/src/app/page.tsx` renders every secret value into the page.
- Published versions on 2026-12-27: npm `latest` and crates.io `0.0.2`; npm also still has a stale `0.1.0` from 2025-11; Go pseudo-version only.
- `make clean` deletes tracked `libs/js` and `libs/rust` source (open finding CR-01 in `02-REVIEW-DISPOSITION.md`, awaiting a user decision). Do not use it in the CI swap or in any guide.
- `docs/GAIA_PLAYGROUND.md` mentions the playground but is untracked, so it is the user's file and not part of D-13. `.claude/CLAUDE.md` also mentions `playground/web`.

</code_context>

<specifics>
## Specific Ideas

- The user took the recommended option on every question, again favouring mechanical proof (executed failure sections, a scan tested with a deliberate leak, two dependency builds) over documentation alone.
- All three references should behave alike: fetch at startup, exit clearly on failure, expose health, never reveal the value.

</specifics>

<deferred>
## Deferred Ideas

- **Weekly scheduled re-verification**, to catch breakage from outside the repo — considered under D-05; push and PR runs only for now.
- **Secret refresh without a restart** — considered under D-08.
- **The full Phase 3 agent protocol per language** (frozen harness, Claude Code and Codex) — considered under D-23.
- **A `deploying-gaia` skill** — considered again under D-19; deployment stays in the docs.

### Reviewed Todos (not folded)
All three were recorded as fixed or addressed in Phase 2 (03-CONTEXT.md); only the files remain in `.planning/todos/pending/`:
- **Daemon has no signal handler** — fixed; `apps/gaia/cmd/signals.go` handles interrupt and SIGTERM.
- **`register --json` stdout is not pure JSON** — fixed in commit 4a839fc.
- **Stale `gaia` on PATH shadows new commands** — addressed by per-command "since" notes, the build stamp and `./gaia` in the quickstart.

</deferred>

---

*Phase: 4-Language Reference Integrations*
*Context gathered: 2026-12-27*
