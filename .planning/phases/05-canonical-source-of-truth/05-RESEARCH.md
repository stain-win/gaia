# Phase 5: Canonical Source of Truth - Research

**Researched:** 2026-12-28
**Domain:** static docs search (Pagefind + Nextra 4.6.1), docs migration, generated reference, skill versioning, Rust gRPC upgrade
**Confidence:** MEDIUM-HIGH (search, CSP and tonic tested by experiment; skill and API-page designs are proposals)

<user_constraints>
## User Constraints (from CONTEXT.md)

The text below is copied verbatim from `05-CONTEXT.md`.

### Locked Decisions

#### README cutover (DOCS-08, DOCS-09)

- **D-01:** **Host first, then cut over.** All content work goes ahead, but reducing the READMEs is the **last step** and waits until a docs host is live, so no reader meets a dead link. On 2026-12-28 the compiled-in default `docs.gaia.dev` did not resolve (NXDOMAIN). The phase cannot close until the user has a host up. — **Reversibility:** costly — the READMEs ship inside release archives and on the npm and crates.io pages, where a published version cannot be edited.
- **D-02:** Four user topics from the root README get **their own site pages** before it shrinks: **install and verify** (per-platform downloads, checksum and signature verification, updating), **using the TUI**, **audit logging** (file, internal and webhook backends, what is recorded and redacted), and **working with secrets** (policies, bulk import and export, `gaia exec`). Every other README topic is folded into an existing page, or dropped where the generated reference covers it. — **Reversibility:** one-way — the URL manifest is append-only, and a later rename costs a permanent redirect per page.
- **D-03:** **Each client library gets an API page on the site** (for example `/reference/clients/go`), because the READMEs hold the only full list of client methods. **CI checks both directions:** every method a page names exists in the library, and every public method is listed. — **Reversibility:** one-way — published URLs under the same append-only manifest.
- **D-04:** The cutover also covers `apps/gaia/README.md`, `libs/js/QUICKSTART.md`, `deploy/docker/README.md`, `deploy/ansible/README.md`, the whole `documentation/` folder, and the contributor READMEs (`libs/rust/proto/README.md`, `examples/README.md`, `harness/core-value/README.md`). Anything still true in them moves to the site first; each file is then reduced to a pointer or removed.
- **D-05:** A reduced README keeps a **short intro plus links**. Root: logo, demo GIF, one paragraph on what Gaia is, links to the main docs pages, license. Client libraries: one sentence, the install command, a link to the guide, license. **No API or usage code** in either.

#### Journal (DOCS-07)

- **D-06:** Before deletion, `docs/` is written to **one dated archive outside the repo**, in a folder the user names, and the archive is checked to open and hold all 100 files. The archive and the folder are **never committed**. `docs/` was never tracked by git, so the claim in `.planning/research/SUMMARY.md` that "git history preserves it" is false. — **Reversibility:** one-way — after deletion that archive is the only copy.
- **D-07:** A journal claim moves to the site only after it is **checked against the current code**.
- **D-08:** A **committed ledger** has one line for each of the 100 files: moved (to which page), already covered, or dropped, with the reason.
- **D-09:** **The user reviews the ledger before `docs/` is deleted.** Deletion does not go ahead without that approval. — **Reversibility:** one-way — same deletion as D-06.
- **D-10:** Maintainer material (building from source, releasing, npm and crates.io publishing, the core-value harness, the contributor READMEs in D-04) goes to a **Contributing section on the site under `/contributing`**, listed last in the sidebar and in **its own `llms.txt` group**, so agents wiring in Gaia are not distracted by it. — **Reversibility:** one-way — published URLs under the append-only manifest.
- **D-11:** The root **`CLAUDE.md` is trimmed to agent instructions**: repo layout, build and test commands, conventions, security rules, and the Nx and context-mode rules stay. Product documentation and the finished unsafe-mode implementation plan are removed, with a link to the site instead. The **Security Boundaries table and the four-row safe/unsafe database matrix**, which sit inside that plan section, are security rules and stay: ROADMAP.md § Carried Constraints checks plans against them.

#### Error table (DOCS-05)

- **D-12:** The table covers **every error a user can meet**: the five doctor checks, the daemon's defined errors, CLI errors, and what the Go, Rust and JS client libraries print.
- **D-13:** Causes and fixes are **hand-written in one data file** and **checked in CI in both directions**: a row whose message no longer appears in the source fails, and a defined error without a row fails. This applies to Go, Rust and TypeScript alike.

#### Search (DOCS-06)

- **D-14:** If research shows the search tool needs it, **`'wasm-unsafe-eval'` may be added to `script-src`** in the docs Content-Security-Policy. Nothing else in the policy may loosen, and **CI checks that**. If it is not needed, the policy stays as it is.
- **D-15:** Pasting an error message takes the reader **straight to that error's own entry**: each error has its own anchor, and troubleshooting results rank above reference and guide pages.
- **D-16:** A **CI test pastes real messages**, including ones with file paths and names in them, and expects the right entry first.

#### Skill versions (AGENT-07)

- **D-17:** **Each skill has its own semantic version**, starting at 1.0.0. Each language skill states the **lowest base-skill version** it works with.
- **D-18:** **Any edit to a skill file needs at least a patch bump. A change to its interface needs a major bump.** The interface is the skill's name, its commands and flags, environment variables, file paths, and the skills it relies on. CI enforces both by comparing with the base branch.
- **D-19:** The skills page and `llms.txt` **list each skill's current version**, and the page gives **one copy-exact command that compares installed copies** with the published versions. The skills' own steps do not check for updates.
- **D-20:** The published URL always serves the **latest version only**. Each skill page has a **short changelog** saying what broke and what to do. There are no per-major URLs.

#### Folded code work

- **D-21:** `gaia doctor` gains a way to be **pointed at a service's certificate folder** and run `cert.valid` and `cert.permissions` on it. The set stays at exactly five checks (Phase 1 D-24), the client libraries do not change, and the affected troubleshooting pages and skills are updated with it. **Ruling (User 2026-12-29):** the base skill gives the command with the option once, tied to the generated flag table by a test; the integration guides link the reference page instead.
- **D-22:** The `cert.valid` troubleshooting page gains a **revoked-client case**, and its lost-certificate steps say to **ask the operator first**.
- **D-23:** An **interrupted guide run no longer leaves its sandbox behind** with keys and a passphrase file in it.
- **D-24:** `cargo fmt --check` passes in `examples/rust-actix`.
- **D-25:** The guide runner's **client proof reads the image the page ran**, or fails when it cannot, as the todo describes.
- **D-26:** The Rust client moves off **`tonic` 0.11**, so `rustls-webpki` 0.102.x is no longer pulled in.

#### Folded Todos

- **Phase 4 small follow-ups** (`.planning/todos/pending/phase-04-small-follow-ups.md`): the `cert.valid` page has no case for a revoked client, and its lost-certificate steps do not say to ask the operator first; an interrupted guide run leaves a sandbox with keys and a passphrase file; `cargo fmt --check` fails in `examples/rust-actix`. The first part belongs to DOCS-05.
- **Doctor misses an open service key** (`.planning/todos/pending/doctor-misses-open-service-key.md`): no tool reports a service key that other users can read. Resolved by D-21.
- **Client proof examines a rebuilt image** (`.planning/todos/pending/client-proof-examines-rebuilt-image.md`): the guide runner's proof reads the client from a fresh build, not from the image that ran.
- **Rust client `tonic` upgrade** (`.planning/todos/pending/rust-client-tonic-upgrade.md`): `tonic` 0.11 holds `rustls-webpki` at 0.102.x, which has published advisories.

### Claude's Discretion

The user did not constrain these; research and planning decide them:

- Exact slugs, titles and nav order of the new pages (D-02, D-03, D-10), and whether "working with secrets" is one page or several. Lock slugs before they enter `apps/docs/urls.manifest`.
- Whether the error table lives on `/troubleshooting` or on a new page below it.
- Where the skill version is stored and how the interface is extracted for comparison (D-17, D-18).
- Per file in D-04, whether it becomes a pointer or is removed.
- Two files the user was not asked about: `apps/docs/README.md` (459 lines, how to work on the site) and `.claude/CLAUDE.md` (425 lines, largely generated by GSD from `.planning/`). Suggested reading: the first follows D-04 and D-10 like the other contributor READMEs; the second is generated agent configuration and stays, apart from lines this phase makes wrong.
- Where the ledger lives (D-08) and the archive format (D-06). The archive **folder** is the user's to name.
- Which search tool is used, as long as D-14 to D-16 hold.
- The option name and output shape of the doctor bundle check (D-21), within the existing `--json` contract.
- Plan order, as long as the README reduction comes last (D-01) and deletion follows ledger approval (D-09).

### Deferred Ideas (OUT OF SCOPE)

None raised by the user. Options considered and declined: keeping old skill majors at their own URLs (D-20), a skill that checks its own version on each use (D-19), and key-mode warnings in the client libraries (D-21).

#### Reviewed Todos (not folded)

- **Bump client pins after the next release** (`bump-client-pins-after-release.md`): can only be done once a release has been published.
- **Daemon has no signal handler** (`daemon-has-no-signal-handler.md`): fixed in Phase 2; only the file remains.
- **`register --json` stdout is not pure JSON** (`register-json-stdout-not-pure-json.md`): fixed in Phase 2 (commit 4a839fc); only the file remains.
- **Stale `gaia` on PATH shadows new commands** (`stale-gaia-binary-shadows-new-commands.md`): addressed in Phases 2 and 3; only the file remains.
</user_constraints>

<phase_requirements>
## Phase Requirements

| ID | Description (REQUIREMENTS.md) | Research support |
|----|-------------|------------------|
| DOCS-05 | Troubleshooting page maps each common error message to its cause and its fix in a single dense reference table | One embedded data file, generated table at `/troubleshooting/errors`, row anchors (Pattern 2, 3) |
| DOCS-06 | Full-text search works on the self-hosted static site with no third-party service dependency | Pagefind 1.6.0, verified in a real browser and in the Docker image; needs one CSP change (Q5) |
| DOCS-07 | Surviving content from the 100-file `docs/` journal is migrated into the site, and the `docs/` directory is deleted | Runtime State Inventory, Pattern 7, Q4 |
| DOCS-08 | Root `README.md` is reduced to a short pointer at the docs site | Tests and packaging that read READMEs (Pitfall 8) |
| DOCS-09 | The three client-library READMEs are replaced with stubs, removing the Rust client drift | API pages (Q2); criterion 4 note below |
| AGENT-07 | Skills carry an explicit version, and breaking changes require a version bump | `metadata.version`, base-branch check (Pattern 5, Q3, Q8) |

Criterion 4 note: `git grep -nE "get_status|is_unlocked|get_namespaces" -- . ':!.planning'` finds only an unrelated `is_unlocked` shell function in `harness/core-value/*.sh`. The tracked `libs/rust/README.md` no longer names any of the three. Five untracked `docs/` files still do, so migration must not copy them. [VERIFIED: codebase grep]
</phase_requirements>

## Project Constraints (from CLAUDE.md)

- Run tasks through Nx (`npm exec nx ...`) rather than the underlying tool. Targets: `docs:{generate,build,test,check-drift,verify}`, `js-client:{build,test,lint}`, `rust-client:{build,test}`.
- Never hand-edit `apps/gaia/proto/`. `libs/rust/src/proto.rs` is generated by `scripts/regenerate-rust-proto.sh`.
- Keep `cmd/` thin. Wrap errors with `fmt.Errorf("context: %w", err)`. Never log secret values.
- Table-driven Go tests next to source.
- Nothing may weaken mTLS, at-rest encryption, memory wiping, audit logging or rate limiting.
- Work goes through a GSD command; no direct edits outside the workflow.
- Keep the Security Boundaries table and the four-row safe/unsafe matrix (D-11, ROADMAP Carried Constraints).
- ROADMAP Carried Constraints: derivable content is generated; prose links to the reference and never restates flags, RPC signatures or config keys. Nextra 4.6.x stays on Next.js 16.1.x.

## Summary

Pagefind works with this site's static export. Indexing `.next/server/app` into `out/_pagefind` after `next build` passed every existing build gate and built inside the `node:24-alpine` image. Two things do not work out of the box. The current CSP blocks Pagefind's WebAssembly, and the theme's search box then shows "Loading…" forever. And stock Pagefind fails D-16: of 13 pasted error messages (composed by me from source strings), one put the right entry first, and 7 returned no page at all.

Both are solvable inside the locked decisions. Add `'wasm-unsafe-eval'` to `script-src` (D-14). Put a small deterministic matcher in front of Pagefind that compares the pasted text with the message templates in the D-13 data file; with it, 13 of 13 came first through the theme's own search box, and Enter landed on the entry.

The other findings that change the plan: the pattern-matching hint catalog in `cmd/errors.go` has no production caller, so D-13 reconciles cheaply; `ci.yml` tests neither `libs/rust` nor `libs/js`; publishing the harness README would put grading rules on the site the graded agents read; and D-26 cannot remove `rustls-webpki` 0.102 from the Rust example's lock file until a release is published.

**Primary recommendation:** Pagefind 1.6.0 plus a template matcher behind the theme's `<Search>`, one embedded error data file that generates the table, and `metadata.version` in each skill checked against the base branch.

## Architectural Responsibility Map

| Capability | Primary Tier | Secondary | Rationale |
|------------|-------------|-----------|-----------|
| Error data (message, cause, fix) | Go module (`apps/gaia`, embedded) | docgen | CLI prints it and the generator renders it: one copy |
| Error page, search JSON | Build time (docgen) | - | Drift gate already covers `apps/docs` |
| Full-text index | Build time (Pagefind CLI) | CDN/static | Static files only |
| Search, matching, ranking | Browser | - | No server exists |
| CSP | Static server (Caddy) | CI (`verify-site.mjs`) | Header policy |
| Skill version gate | CI | build (`skills.mjs`) | Compares with base branch |
| `doctor --bundle` | CLI / `daemon` package | docs | Read-only file checks |

## Answers to the 11 open questions

### Q1. The CLI error catalog (D-13): it can be reconciled

`cmd/errors.go` has two parts.

- `wrapError` (lines 161-293) pattern-matches a plain error into hints, and holds the README anchor link at line 181. Grep finds its callers only in `FormatError`'s non-`GaiaError` branch (line 113) and in `errors_test.go`. Production calls to `FormatError`/`PrintError` are `root.go:111` (passes a `*GaiaError`) and `exec.go:117,139,142` (pass `ErrDaemonOffline()`/`ErrDaemonLocked()`). So none of its hints, and not the README link, is ever printed. `ErrCertificateNotFound`, `ErrDatabaseNotInitialized` and `ErrInvalidPassphrase` also have only test callers or none. [VERIFIED: codebase grep over `cmd/` and `tui/`; `root.go:105-115` read]
- Live hints: 26 `WithHint` calls in `version_check.go` (20) and `setup.go` (6), plus 7 in `errors.go` (`wrapSetupError`, `ErrDaemonOffline`, `ErrDaemonLocked`). `certs.go` has three `NewGaiaError` calls with no hints. [VERIFIED: codebase grep counts]

**Do this:** delete `wrapError` and the unused constructors with their tests (this also removes the link at line 181). Put the data file inside the Go module (for example `apps/gaia/internal/errorcatalog/errors.yaml`, `go:embed`; `go:embed` cannot reach above its package) and have the live `WithHint` sites read their static text from it by id. Hints that carry runtime values (release URLs, executable paths) use `{name}` slots filled at the call site. One copy results, and D-13 holds as written. Note the comment at `certs.go:79` explains that code by reference to `wrapError`; update it.

Fix wording also lives in the skills' failure tables (6 to 9 rows each) and the guides. Leave those as stack-specific prose that links to the error page: generating them would make every fix edit a skill version bump (D-18). See Open Question 6.

### Q2. API pages (D-03): the method lists can be generated

Public surface today [ASSUMED: from a grep of declarations, files not read in full]:
- Go `libs/go/client`: `NewClient`, `Close`, `GetSecret`, `LoadEnv`, `ListSecrets`, types `Client`, `Config`, `LoadEnvOptions`; package `gaiatest`: `NewServer`, `Cleanup`, `WithPassphrase`, `WithBin`.
- JS: `GaiaClient` (`connect`, `getSecret`, `loadEnv`, `listSecrets`, `close`), `createClient`; `GaiaTestServer.start` is a stub that throws.
- Rust: `GaiaClient` (`connect`, `get_secret`, `list_secrets`, `load_env`), `GaiaClientConfig` (`new`, `with_domain_name`, `from_env`), `LoadEnvOptions`, `GaiaError`; `gaiatest::GaiaTestServer::start` always returns `Err` (`gaiatest.rs:48-54`).

**Do this:** each library's own test writes a committed `api.json` (name, signature, first doc sentence) and fails when it is stale: Go with `go/parser`/`go/doc` (stdlib), JS with the TypeScript compiler API (`typescript` 5.9.3 is already in `libs/js`), Rust with `syn` as a dev-dependency (rustdoc's JSON output needs nightly [ASSUMED]). docgen reads the three JSON files plus a hand-written prose file per language (`apps/docs/data/clients/<lang>.md`) and writes `content/reference/clients/<lang>.md`. Generation gives D-03's two directions for free, and the drift job stays Go-only. Add `content/reference/clients` to the section's `Owns()`.

**CI gap:** `ci.yml` runs `libs/go` tests (line 67). It does not test `libs/js` or `libs/rust`: the steps at lines 106-116 test `examples/rust-actix` and `examples/nextjs`, and `libs/rust` gets only `cargo fetch` (line 228); `cargo test` for it runs in `release.yml:276`. Add `npm test` in `libs/js` and `cargo test --locked` in `libs/rust`, or the JS and Rust snapshots are never checked. [VERIFIED: `ci.yml:95-116` read, grep of `.github/workflows`]

Mark the two test-server stubs "not implemented" on the pages.

### Q3. Automated skill edits (D-18)

| Source of edit | What it changes | Handling |
|---|---|---|
| `make release-pins` | `REF=` lines in the three language skills (`REF=main` today, `go:36`, `nextjs:41`, `rust-actix:38`); the base skill has none | Script bumps the patch version of each skill it actually changed and adds a changelog line. Its `edit` function already reports changed files only |
| A new default docs host (D-01) | All four skills link the host (12 to 18 lines each). The default is `daemon.DefaultDocsHost` (`doctor.go:43`), which docgen writes to `generated/site.json`; nothing rewrites skill sources, and `skill.test.mjs:229-236` fails until they are edited | Manual edit plus patch bump. If versions are introduced after the host is chosen, nothing extra is needed |
| `DOCS_HOST` at build time | Only the served copy (`build-agent-surface.mjs:188-196` rewrites when the host differs) | No bump. The compare command compares version strings, not file bytes |
| Listing equality with `examples/` | An example change forces a skill listing change | Author bumps; the version check names the skill |

Do not teach the check to ignore pin lines: D-18 says any edit needs a bump.

### Q4. Journal text in git

`.idea/copilotDiffState.xml` is tracked, names `docs/RELEASING.md` once and holds text from it. [VERIFIED: `git ls-files`, `git grep`] It is IDE state. **Do this:** `git rm --cached` it and add it to `.gitignore`. Git history keeps the old text; criterion 3 speaks of links, so no history rewrite.

Also tracked: up to 37 files under `.planning/` match `docs/<name>.md` (the pattern also matches `apps/docs/README.md`, so this is an upper bound) (historical records, see Open Question 4). The `docs/X.md` strings in `deploy/docker/README.md`, `examples/README.md` and `scripts/set-release-pins.sh` point at `apps/docs/README.md`, not the journal; `set-release-pins.sh:18` must be repointed if that README moves.

### Q5. Pagefind with Nextra 4.6.1 static export

- `shuding/nextra#3987` is **closed, COMPLETED, 2025-01-21**. The cause was a hosting build command that skipped the `postbuild` step. [VERIFIED: `gh issue view 3987`] Put Pagefind inside `build`, not in `postbuild`.
- Nextra's documented command for static export is `pagefind --site .next/server/app --output-path out/_pagefind`. [CITED: nextra.site/docs/guide/search]
- Run on a copy of the tracked tree: all gates passed (`check-urls`, agent surface, `check-assets`), 617/617 docs tests passed, `verify-site` 300/300 under the current policy, index about 1 MB, and `Dockerfile.docs` built with `npm ci --ignore-scripts` (musl binary works). [VERIFIED: experiment]
- **The current CSP blocks it.** Chrome 159, headless, header from `Caddyfile.tmpl`:

```
[log.error worker] Failed to load the Pagefind WASM:
CompileError: WebAssembly.instantiate(): Compiling or instantiating WebAssembly module violates the following
Content Security policy directive because 'unsafe-eval' is not an allowed source of script in the following
Content Security Policy directive: "script-src 'self' 'unsafe-inline'".
```
  The theme's panel stays on "Loading…". The failure is in the worker, so a document-level `securitypolicyviolation` listener records nothing: a CI test must assert on results.
- With `script-src 'self' 'unsafe-inline' 'wasm-unsafe-eval'`: results, no console errors, no request to another host. `verify-site` then fails 6 checks, all the exact-match CSP assertion (`verify-site.mjs:139-150`), which is the D-14 gate already: change line 141 and nothing else. [VERIFIED: experiment]
- Pagefind's hosting page recommends the same token and says Chrome, Firefox, Edge and Safari (since 2022) support it. [CITED: pagefind.app/docs/hosting] Firefox and Safari were not tested here.

**Do this:** change `Caddyfile.tmpl` line 7 and `verify-site.mjs` line 141 together. A narrower variant also worked and is Open Question 5.

### Q6. Finding a table row by a pasted message

Observed with Pagefind 1.6.0 [VERIFIED: experiment]:

1. **Rows get no result of their own.** `<tr id>` elements appear in the fragment's `anchors` but `sub_results` holds only the page. `<h3 id>` headings do get sub-results.
2. **Sub-results are in document order**, not relevance order (an exact match for entry 3 listed entry 1 first). Nextra renders them in that order (`search.js`, `data.sub_results.map`).
3. **Paths and names usually empty the result.** A word that appears nowhere is ignored, but words that exist must all be on one page:

```
"kumquat" /one            "kumquat qqqzzz" /one
"kumquat persimmon" (none)                    (two pages, one word each)
```
   Real pastes mix in words such as `app`, `certs`, `2026` that match other pages: 7 of 13 returned zero pages, and 8 never listed the right entry.
4. **13 pastes, 18 prototype entries as headings, default ranking: 1 of 13 first.** Pagefind's ranking and search-config pages list no any-term or partial-match option. [CITED: pagefind.app/docs/ranking, /docs/search-config]

**With a matcher in front (Pattern 1): 13 of 13 first**, typed into the theme's search box, both with headings and with the table plus row plugin (Pattern 3). A box-drawn CLI paste also worked, and Enter went to the entry (tried on the headings page). The pastes were composed from source strings, not captured. D-16 fixtures must be captured from real runs, of both the published Rust client and `libs/` (their status text differs, see Pitfall 4).

**Do this:** generate a real table (DOCS-05 says table) with a row id per error, using a small remark plugin (Pattern 3). Raw HTML such as `<span id>` is refused by the content gate (`check-content.mjs`), and the allowlist is `Callout`, `Tabs`, `Tabs.Tab`. The row landed exactly under the navbar (row top 64 px, navbar bottom 64 px) with no CSS. [VERIFIED: experiment] Links to the rows come from the matcher, so it does not matter that Pagefind ignores them.

### Q7. Who owns `content/troubleshooting`

The `troubleshooting` docgen section: `Owns()` returns `content/troubleshooting` (`troubleshooting.go:15,31`), and `generate` runs `os.RemoveAll` on every owned path before writing (`docgen.go:136-139`). A hand-written file there is deleted by `make docs-generate`. [VERIFIED: files read]

**Do this:** no exemption. The same section reads the data file and renders `content/troubleshooting/errors.md`, and also owns `generated/errors.json` (the matcher's input). Slug `/troubleshooting/errors`; add it to `urls.manifest` (`npm run urls:update`). `errors` cannot collide with a check id (all are dotted). Have the index page link to it.

### Q8. What the skill header may hold

- Claude Code accepts, among others, `name`, `description`, `metadata`, `license`, `compatibility`; it ignores unknown keys. There is no `version` field. Claude.ai upload, the Skills API and `package_skill.py` reject unknown top-level keys and allow only `name`, `description`, `license`, `compatibility`, `metadata`, `allowed-tools`. [CITED: code.claude.com/docs/en/skills]
- The Agent Skills spec defines `metadata` as a string-to-string map and its own example stores `version` there. [CITED: agentskills.io/specification]
- Other agents (Codex and others) were not checked individually.

**Do this:**
```yaml
---
name: consuming-gaia-secrets-go
description: ...
metadata:
  version: "1.0.0"
  requires-base: "1.0.0"
---
```
Never a top-level `version`. Update `skill.test.mjs:317-321`, which asserts the keys are exactly `['name', 'description']`, to `['name', 'description', 'metadata']` and assert the metadata keys. Claude Code does not act on `metadata`, which is fine because D-19 says skills do not check themselves.

### Q9. What each library prints, and what is "defined"

| Library | Messages in source | Note |
|---|---|---|
| Go (`client.go`) | `failed to read CA certificate: %w`, `failed to append CA certificate`, `failed to load client certificate: %w`, `failed to connect to Gaia daemon: %w`, `failed to verify connection to Gaia daemon: %w` (lines 50-97), plus `failed to fetch secrets: %w`, `failed to set env var %s: %w` | gRPC errors pass through as `rpc error: code = X desc = Y` [ASSUMED format] |
| JS (`client.ts:159-219`) | `For secure connections, caCertFile, clientCertFile, and clientKeyFile are required`, `Failed to connect to Gaia daemon: ${error.message}` | RPC errors are passed on as grpc-js `ServiceError` |
| Rust (`error.rs:10-43`) | `failed to connect to Gaia daemon: {0}`, `failed to load TLS certificates: {0}`, `failed to read certificate file: {0}`, `gRPC transport error: {0}`, `gRPC status error: {0}`, `secret not found: namespace='{0}', id='{1}'`, `invalid configuration: {0}`, `daemon is locked, unlock it first`, `daemon is offline or unreachable` | Grep finds no construction site for the last four (`SecretNotFound`, `ConfigError`, `DaemonLocked`, `DaemonOffline`) |

Untyped daemon errors reach every client as `internal server error` (`grpc_service.go:83-84`), so that needs its own row ("read the daemon log"). A locked daemon returns `FailedPrecondition` with `daemon is locked`.

**Proposed definition of "defined error"** (needs the ruling in Open Question 3):
- Go: package-level `errors.New` sentinels (21 in `internal/errors`, 1 in `config/edit.go`, 1 in `daemon/daemon_lifecycle.go`), literal messages of `status.Error(f)` in `daemon` (about 20), `NewGaiaError` messages (22 call sites), doctor `Message` literals, `fmt.Errorf`/`errors.New` in `libs/go`. Extract with `go/ast`.
- Rust: every `#[error("...")]` attribute. Rows for never-constructed variants say the client does not currently return them.
- TS: literals passed to `new Error(` in `libs/js/src`.
- Not included: the roughly 150 `fmt.Errorf` calls in `cmd/` and the wrapping calls elsewhere (125 of 157 in `cmd/` only add context with `%w`).

Forward check (row to source): turn `%s %v %d %q`, `{0}`, `${...}` into `<...>` slots and require the row's literal segments to occur, in order, in one source string. Run both directions as generator validation, like `validateCatalog`, so `go test` and the drift job both fail.

### Q10. Editing `harness/core-value/README.md`

It does not disturb the freeze. The frozen set is `PROMPT.md`, `check.sh`, `postcheck.sh` and `fixture/*` (`run.sh:98`); the watched set (`run.sh:131-138`) lists scripts, wrappers, FREEZE, the Makefile and the docs Compose file, not the README. [VERIFIED: files read] The Makefile is watched, so changing it during a harness run would be reported.

The problem is different: **moving the README to the site** publishes how the graders work on the site the graded agents are told to read. The agents run in a working-directory sandbox, not a container, and can read any file by absolute path (`harness README:59-64`), but publishing turns that deliberate act into normal docs reading, including `llms-full.txt`. See Open Question 1.

### Q11. The `tonic` upgrade

Tried in a scratch copy [VERIFIED: experiment]: `tonic = { version = "0.14", features = ["tls-ring"] }`, `tonic-prost = "0.14"`, `prost = "0.14"`, build-dependency `tonic-prost-build = "0.14"` (feature `regenerate-proto = ["tonic-prost-build"]`), `build.rs` to `tonic_prost_build::configure()...compile_protos(...)`, regenerated `src/proto.rs`. No other source change. Resolves to tonic 0.14.11, rustls 0.23.49, `rustls-webpki` 0.103.17. `cargo test` passed; `examples/rust-actix` with `[patch.crates-io]` passed its 18 tests; a live mTLS call to a scratch daemon connected and listed.

- `scripts/regenerate-rust-proto.sh` fails on this one upgrade, because the stale `proto.rs` does not compile. Copy the generated `OUT_DIR/gaia.rs` once by hand; afterwards the script and `release.yml:226-248` work as before.
- **Example pin and CI runs:** `examples/rust-actix` pins `gaia-client = "=0.0.2"` with a committed lock. The published run is unaffected and keeps tonic 0.11 and webpki 0.102.8. The `libs/` run patches in the new library and runs `cargo update -p gaia-client` (`client-swap.mjs:259-270`); no waiver is needed since example code does not change (`client-waiver.yaml` stays empty). The example moves only after a release, which waits on the docs host. See Open Question 2.
- For consumers: tonic 0.14 declares `rust-version` 1.88 (Docker image is 1.97), and `GaiaError` exposes tonic types, so this is a breaking release.

## Search UI facts for the UI contract

Source: `nextra/dist/client/components/search.js`, `nextra-theme-docs` `navbar`/`sidebar`, and headless Chrome. [VERIFIED: files read and experiment]

| Topic | Behaviour |
|---|---|
| Enable | Remove `search={null}` (`layout.jsx:37`); the theme default is `<Search />`. `search` accepts any React node |
| Mounting | The theme mounts the search node twice (navbar and sidebar drawer), so a wrapper component must tolerate two instances |
| Placement | Navbar, right side; hidden below `md` (`x:max-md:hidden`). On mobile it sits at the top of the menu drawer |
| Input | `type="search"`, width 16rem from `md`, placeholder "Search documentation…", `⌘K` / `CTRL K` badge hidden while focused and below `sm` |
| Keys | `/` or ⌘K/Ctrl+K focuses (not while another field is focused); arrows move (standard Headless UI combobox, not tested here); first result is active; Enter opens; Escape closes the panel and keeps the text |
| Panel | Anchored under the input, 576 px wide from `md`, max height `min(100vh - 5rem, 400px)`, scrolls |
| Results | Grouped by page, uppercase page title, then one option per sub-result: title and excerpt with `<mark>`. The excerpt often repeats the heading |
| Empty query | No panel |
| Loading | Spinner and "Loading…" |
| No results | "No results found." |
| Script fails to load | "Failed to load search index." plus `TypeError: Failed to fetch dynamically imported module: <full URL>` |
| WASM or worker failure | Stays on "Loading…" forever; no error state |
| Index data alone unreachable | Not tested (my block did not reach the worker) |
| `next dev` | Notice that search needs a build |
| After selecting | Input cleared and blurred; same-page results set the hash |
| Configurable props | `placeholder`, `emptyResult`, `errorText`, `loading`, `className`, `searchOptions`, `onSearch`. Result layout is not configurable; restyle via `.nextra-search`, `.nextra-search-results` |
| Indexing | `<main data-pagefind-body>`; code blocks excluded by default (`search: { codeblocks: false }`); page `searchable: false` frontmatter excludes a page |

Decisions left for UI-SPEC: placeholder wording (should it invite pasting an error?), the title of the error group, excerpt content for an exact match (prototype shows the cause), and a failure message for the stuck-loading case.

## Standard Stack

### Core

| Library | Version | Purpose | Why |
|---|---|---|---|
| `pagefind` (dev, exact pin) | 1.6.0 | Static full-text index and browser runtime | Nextra 4's search component imports it |
| `nextra`, `nextra-theme-docs` | 4.6.1 (present) | Search UI | No change |
| `tonic`, `tonic-prost`, `tonic-prost-build` | 0.14.x | D-26 | Tested above |
| `prost` | 0.14.x | D-26 | Tested above |
| `syn` (dev) | 3.x | Rust API snapshot | [ASSUMED] choice; not prototyped |

### Alternatives Considered

| Instead of | Could use | Tradeoff |
|---|---|---|
| Matcher shim + theme `<Search>` | Own search component | Full control of layout and error state, but re-implements combobox, keyboard and focus. Take it only if UI-SPEC needs a different layout |
| Table + row plugin | One `###` heading per error | Native Pagefind sub-results and no plugin, but not a "table" (DOCS-05) and sub-results still in document order |
| `api.json` per library | One parser in Go for all three | No cross-toolchain tests, but regex parsing of TS and Rust is brittle |

**Installation:**
```bash
npm --prefix apps/docs install --save-dev --save-exact pagefind@1.6.0
```
Build script order: `check-content`, `next build --webpack`, `pagefind --site .next/server/app --output-path out/_pagefind`, `check-urls`, `build-agent-surface`, `check-assets`, `gen-caddyfile`.

## Package Legitimacy Audit

| Package | Registry | First published / latest | Weekly downloads | Source repo | Verdict | Disposition |
|---|---|---|---|---|---|---|
| `pagefind` | npm | 1.6.0 on 2026-11-01 | 5.2M | github.com/Pagefind/pagefind | OK | Approved [VERIFIED: npm registry]; no postinstall |
| `tonic` | crates | 2018 | 10.5M | grpc/grpc-rust | OK | Approved (existing dependency) |
| `tonic-prost` | crates | 2025-07 | 6.6M | grpc/grpc-rust | OK | [ASSUMED] name (found by `cargo search`); built here |
| `tonic-prost-build` | crates | 2025-07 | 3.8M | grpc/grpc-rust | OK | [ASSUMED] name (found by `cargo search`); docs.rs page exists; built here |
| `prost` | crates | 2017 | 16.9M | tokio-rs/prost | OK | Approved (existing) |
| `syn` | crates | 2016 | 95M | dtolnay/syn | OK | [ASSUMED] choice |

Removed (SLOP): none. Flagged (SUS): none.

## Architecture Patterns

```
error data file (apps/gaia, go:embed) ----> CLI hints
        |  checked both ways against Go / Rust / TS source
        v
   docgen ----> content/troubleshooting/errors.md (table, [#id] per row)
        |               |--> next build --> HTML --> pagefind --> out/_pagefind
        |               '--> .md sibling, llms.txt
        '----> generated/errors.json --> bundled into the search component
browser: pasted text --> matcher(errors.json) --hit--> exact rows first --.
                    '--> Pagefind (WASM in worker) --> troubleshooting first +--> theme <Search> --> Enter --> #row
```

Suggested files: `apps/docs/components/error-search.jsx`, `apps/docs/scripts/lib/error-match.mjs` (pure, testable in Node), `apps/docs/scripts/lib/row-anchors.mjs`, `apps/docs/scripts/verify-search.mjs`, `apps/docs/scripts/check-skill-versions.mjs`.

### Pattern 1: matcher plus shim (prototype that scored 13/13)

```js
const norm = (s) => s.toLowerCase().replace(/[\u2500-\u257f]/g, ' ').replace(/\s+/g, ' ').trim()
export function matchErrors(query, entries, min = 12) {
  const q = norm(query)
  const hits = []
  for (const e of entries) {
    const parts = norm(e.message).split(/<[^<>]+>/).map((p) => p.trim()).filter(Boolean)
    let at = 0, score = 0
    const ok = parts.length > 0 && parts.every((p) => {
      const i = q.indexOf(p, at)
      if (i < 0) return false
      at = i + p.length; score += p.length
      return true
    })
    if (ok && score >= min) hits.push({ ...e, score })
  }
  return hits.sort((a, b) => b.score - a.score)   // longest literal match wins
}
```

Nextra's `<Search>` imports Pagefind only when `window.pagefind` is unset. A client component sets `window.pagefind = { options, debouncedSearch }` on mount; `debouncedSearch` lazily imports `/_pagefind/pagefind.js` (`/* webpackIgnore: true */`), calls its `options({ baseUrl: '/' })`, and returns `{ results: [exact, ...rest] }`, where each result is `{ data: async () => ({ url, meta: { title }, sub_results: [{ url, title, excerpt }] }) }`. Rules:
- Return `null` for a superseded query, as Pagefind does.
- **HTML-escape `excerpt`**: the theme injects it with `dangerouslySetInnerHTML`.
- With an exact hit, drop the error page from `rest`.
- D-15 ordering: resolve `data()` for all results and put `/troubleshooting` URLs first. Not prototyped.
- Lower `min` to about 8 (`reserved name` is 13 characters) and test short messages.
- **Catch import and search failures** and return a result saying search failed (exact hits still work). The prototype did not, and so turned the theme's "Failed to load search index." into an endless "Loading…".

Cost: this depends on undocumented behaviour of Nextra 4.6.1. The browser test is what catches a change.

Known limit: a bare OS `permission denied` matches the policy row. Word that row's cause to cover both.

### Pattern 2: the error data file

Fields: `id` (stable, part of the URL fragment, never renamed), `surface` (daemon, cli, doctor, go, rust, js), `message` with `<name>` slots, `cause`, `fix`, optional `docs` link. Doctor rows link to their check page rather than restating the command templates.

### Pattern 3: row anchors

```js
export function remarkRowAnchors() {
  return (tree) => {
    const walk = (node) => {
      if (node.type === 'tableRow') {
        const last = node.children[0]?.children.at(-1)
        const m = last?.type === 'text' && /\s*\[#([a-z0-9-]+)\]\s*$/.exec(last.value)
        if (m) {
          last.value = last.value.slice(0, m.index)
          node.data = { ...node.data, hProperties: { id: m[1] } }
        }
      }
      node.children?.forEach(walk)
    }
    walk(tree)
  }
}
```
Add to `mdxOptions.remarkPlugins` in `next.config.mjs`. The `.md` sibling keeps the visible `[#id]`; strip it in the flattening step if unwanted. Placeholders in cells must sit in code spans or be escaped.

### Pattern 4: D-16 test

Two layers. (a) Node test: `matchErrors` over captured fixtures, expected id first. (b) Browser test against the running container: type each fixture into the search box, assert the first option's `href`. The repo has no browser harness; a dependency-free Chrome DevTools Protocol driver over Node's `WebSocket` (about 100 lines) worked here. Run it after `verify-site.mjs` in the docs job, with the Chrome path from an environment variable.

### Pattern 5: skill versions

- Source: `metadata.version` in each `SKILL.md`. `skills.mjs` reads it; `llms.txt` lines and the skills index show it (test that they match, or generate the list).
- `check-skill-versions.mjs --base <ref>`, modelled on `check-urls.mjs --base` (`ci.yml`, docs job, `fetch-depth: 0`): skill absent at base, or unversioned at base, requires `1.0.0`; any byte change requires a higher version; a changed interface set requires a higher major; a changed skill requires a changelog entry naming the new version.
- Interface sets from fenced and inline code: `gaia` subcommands, `--flags`, environment variable names, file paths, referenced `consuming-gaia-secrets*` names, plus frontmatter `name`. Restrict variables to assignments and `$NAME` uses: my looser pattern counted the gRPC code `PERMISSION_DENIED`. Replayed on history, the base skill changed interface in at most 5 of 8 edits, Next.js 1 of 7, Go and Rust 0.
- The existing base comparison runs only on `pull_request`. The ruleset has an admin bypass, so also run this check on `push` with the previous commit as base.
- D-18 counts an added flag as an interface change, so it forces a major. Make the `doctor --bundle` skill edits **before or in the same merge** that introduces versions, so they ship as 1.0.0.
- D-19 command: generate it from `SKILLS` like `installAllCommandOf`; per skill, `sed` the `version:` line from the installed file and from `<host>/skills/<name>/skill.md`, print both.

### Pattern 6: `gaia doctor --bundle <dir>` (D-21)

A bundle is `ca.crt`, `<name>.crt`, `<name>.key` (`clients.go:79,129-131`). Today both checks use `certPaths(opts.Config)` (`doctor.go:259-279`). Add a `BundleDir` to `DoctorOptions`; resolve the single non-`ca.crt` certificate and its key; fail clearly on zero or several. Keep the `--json` shape `{results:[...]}` with all five ids in order; recommend the three unrelated checks report `skipped` with a reason, so a service host without an admin identity does not exit 1. The new flag changes the generated CLI page; releases up to 0.0.2 do not have it, so say so where the docs use it.

### Pattern 7: journal deletion

Order: archive (`tar -czf <user folder>/gaia-journal-YYYY-MM-DD.tar.gz docs`), verify by extracting to a temporary directory and `diff -r` (100 files), commit the ledger, **blocking user checkpoint**, delete, then a test that no tracked file outside the ledger and `.planning/` names `docs/<ledger filename>`. `docs/` is untracked, so CI cannot see it: the 100-line and archive checks are local steps. The folder includes non-markdown files (for example `docker-compose.yaml`, `tui_cleanup_summary.sh`). Ledger reasons must not quote journal content that could be sensitive.

### Other folded work

- **D-23:** `run-guide.mjs:545-569`: `cleanup` sets `cleaned = true` and a second caller returns at once, so the process can exit before `rm` runs. Memoize and return the one promise (the fix idea in Phase 4 `deferred-items.md`).
- **D-24:** `cargo fmt --check` fails at `examples/rust-actix/src/startup.rs:499`. `libs/rust` is also unformatted (`build.rs`, `client.rs`, `error.rs`, `lib.rs`); format it with D-26.
- **D-25:** `inBuildStage` rebuilds the folder (`client-swap.mjs:195-203`), and Rust evidence (`cargo tree`) exists only in the build stage. Reading the run image is impractical for Rust, so take the todo's other option: fail a `--local-libs` run unless the Compose service was rebuilt after the swap (for example, its image id differs from the one recorded at swap time). [ASSUMED design]
- **D-02 pages:** content comes from the root README sections "Installation", "Using the TUI", "Audit Logging", "CLI Reference"/"Configuration" (2045 lines total).

## Don't Hand-Roll

| Problem | Don't build | Use instead |
|---|---|---|
| Full-text index | Own JSON index | Pagefind |
| Search combobox and keyboard | Own dropdown | Theme `<Search>` |
| Public API extraction | Regex over sources | `go/doc`, TS compiler API, `syn` |
| Frontmatter parsing | String splitting | `yaml` 2.9.1 (already a docs dev-dependency) |
| Base-branch comparison | New mechanism | The `check-urls.mjs --base` pattern |

The one thing to hand-write is the template matcher: no Pagefind option does it.

## Runtime State Inventory

| Category | Found | Action |
|---|---|---|
| Stored data | None: no database or datastore keys refer to the docs paths or versions (docs-only change) | none |
| Live service config | GitHub repository variable `DOCS_HOST` (unset blocks releases, `release.yml`); the "required CI checks" ruleset on `main` must include any new job name | user sets host; add check |
| OS-registered state | None: nothing registered references READMEs, `docs/` or skills | none |
| Secrets / env vars | None renamed | none |
| Build artifacts / published copies | npm `@stain-win/gaia-client`, crates `gaia-client` 0.0.2 and release archives carry the old READMEs and cannot be edited (D-01). Installed skill copies in other projects have no version | next release; D-19 command prints `none` for unversioned copies |

## Common Pitfalls

1. **Adding search without the CSP change** gives a box that spins forever and passes every existing test. Only a browser test catches it.
2. **Errors in code blocks are not indexed** (`codeblocks: false`). Keep messages in table cells or inline code.
3. **`generated/errors.json` and `errors.md` outside `Owns()`** would escape the drift gate.
4. **Status text differs by client version.** tonic 0.14 prints `gRPC status error: code: 'Internal error', message: "internal server error"` (observed). The tonic 0.11 form is `status: <Code>, message: "...", details: [], metadata: ...` [ASSUMED]. Match on the server's message, never on the wrapper.
5. **A live check with the admin certificate** got `internal server error` for a missing secret, because the admin is not a registered client. Capture fixtures with a real client certificate.
6. **The Rust client takes `host:port`**, not a URL: the library adds the scheme (`format!("https://{}", config.server_address)`, `tls.rs:20`), so `https://...` fails with a DNS error. The D-26 upgrade does not touch this. The root `CLAUDE.md` example is wrong; drop it in D-11.
7. **Publishing journal or `documentation/` claims unchecked.** `security-and-deploy-review.md` is a point-in-time audit; publish current behaviour, not findings.
8. **Tests and packaging tied to READMEs:** `libs/go/client/readme_test.go` reads `../README.md`; `apps/docs/test/readme-install.test.mjs`, `shipped-surfaces.test.mjs:260-360` and `ansible-rerun.test.mjs:212-219` read READMEs; `.goreleaser.yaml:55`, `package.json:42`, `Cargo.toml:12` ship them. Move coverage to the site pages in the same change.
9. **README links break silently.** Add a test: every docs link in a reduced README is `<default host>/<url in urls.manifest>`.
10. **`/contributing` joins `llms.txt` automatically** as its own group (`sectionOf` uses the first path segment) if it is last in `_meta.js`; it also lands in `llms-full.txt`.
11. **Pagefind writes unused UI bundles** (`pagefind-ui.*`, `modular-ui`, `component-ui`) into `out/`. Removing them is optional and untested.

## State of the Art

| Old | Current | Impact |
|---|---|---|
| `tonic-build` + `tonic::codec::ProstCodec` | `tonic-prost-build` + `tonic-prost` (0.14) | Regenerate bindings |
| Nextra 3 FlexSearch | Nextra 4 Pagefind | Index is a post-build step |

## Assumptions Log

| # | Claim | Risk if wrong |
|---|-------|---------------|
| A1 | rustdoc JSON needs nightly | Rust snapshot could be simpler |
| A2 | `ubuntu-latest` runners ship Chrome | Browser test needs an install step |
| A3 | grpc-go and tonic 0.11 error string formats | Rows or fixtures miss; fixtures are captured, so they would fail visibly |
| A4 | Firefox and Safari work with the CSP change (cited, untested) | Search broken for some readers |
| A5 | D-25 design | Proof still weak |
| A6 | `syn` 3.x suits the Rust snapshot | Pick another tool |
| A7 | Reordering results so troubleshooting comes first works inside the shim (D-15, not prototyped) | D-15 ranking needs another route |
| A8 | `WithHint` sites can read their text from an embedded catalog (not prototyped) | Two copies of CLI fixes remain |
| A9 | Arrow keys move between results (not tested) | UI contract states wrong keyboard behaviour |
| A10 | The `api.json` snapshot design works for all three libraries (not prototyped) | D-03 check needs another route |

## Open Questions (RESOLVED)

1. **Harness README on the public site (D-04, D-10).** Moving it as written puts grading rules where the graded agent reads. Known: the freeze is unaffected; agents can already read the repo by absolute path. Recommendation: publish only "what the harness is and how to run it", keep grader details in the repo, and reduce the README to that split. This narrows D-04, so the user must rule. **RESOLVED:** overview only on the public page (User 2026-12-28, UI-SPEC Harness Page).
2. **D-26 and the example lock.** The library can move now; the example keeps webpki 0.102 until a published release and pin bump. Recommendation: count D-26 done when `libs/rust` has moved and leave the example to the `bump-client-pins-after-release` todo. **RESOLVED:** as recommended (User 2026-12-28).
3. **What is a "defined error" (D-12 says every error a user can meet, D-13 checks defined ones)?** Recommendation: the definition in Q9; inline `fmt.Errorf` rows are added by hand where users meet them and still checked forward. **RESOLVED:** as recommended (User 2026-12-28).
4. **Criterion 3 and `.planning/`.** Up to 37 tracked planning files name `docs/` paths. Recommendation: exempt `.planning/` as historical record. **RESOLVED:** as recommended (User 2026-12-28).
5. **Narrower CSP than D-14 (optional).** Serving `'wasm-unsafe-eval'` only on `/_pagefind/pagefind-worker.js` also worked in Chrome (Caddy needs `header @m >Content-Security-Policy ...`; without `>` the override is silently lost). Pages keep today's policy. Risk: Pagefind's no-worker fallback runs under the page policy, and it is untested in Firefox and Safari. Recommendation: use the single change D-14 authorises unless the user wants the narrower one. **RESOLVED:** the single `script-src` change D-14 authorises; the user did not ask for the narrower variant.
6. **Do the skill and guide failure tables count as copies of the fixes?** Recommendation: no; they stay stack-specific prose. **RESOLVED:** as recommended (default, not put to the user).

## Environment Availability

| Dependency | Needed by | Available | Version | Fallback |
|---|---|---|---|---|
| Node / npm | docs build | yes | 26.7.0 / 11.19.0 (CI and image use 24) | - |
| Docker | image, verify | yes | 29.10.2 | - |
| Go | docgen, CLI | yes (built the binary) | - | - |
| cargo / rustc | D-24, D-26 | yes | 1.97.0 | - |
| Google Chrome | search test | yes | 159 | install in CI |
| A live docs host | D-01, last step | **no** (`docs.gaia.dev` did not resolve, per CONTEXT) | - | none: user's manual step, blocks phase close |

## Validation Architecture

| Property | Value |
|---|---|
| Frameworks | `node --test` (apps/docs), `go test`, Jest (libs/js), `cargo test` |
| Quick run | `npm exec nx test docs` and `cd apps/gaia && go test ./internal/docgen/... ./daemon/... ./cmd/...` |
| Full suite | `make test && npm exec nx check-drift docs && npm exec nx test docs && make docs-up && make docs-verify` plus `verify-search.mjs` |

| Req | Behaviour | Type | Command | Exists? |
|---|---|---|---|---|
| DOCS-05 | Every defined error has a row and every row a source | unit | `go test ./internal/errorcatalog/... ./internal/docgen/...` | Wave 0 |
| DOCS-05/06 | Pasted messages match the right id | unit | `npm --prefix apps/docs test` (`error-match.test.mjs`) | Wave 0 |
| DOCS-06 | Search box returns it first; no foreign request | e2e | `node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080` | Wave 0 |
| DOCS-06 | CSP is exactly the expected list | integration | `make docs-verify` | exists, edit line 141 |
| DOCS-07 | Archive complete, ledger has 100 lines | local script / manual | before the approval checkpoint | Wave 0 |
| DOCS-07 | Nothing tracked names a journal file | unit | `npm --prefix apps/docs test` | Wave 0 |
| DOCS-08/09 | READMEs short, no usage code, links in manifest | unit | same | Wave 0 (replaces README tests) |
| DOCS-09 | API pages match libraries | unit | each library's tests + drift | Wave 0; add `cargo test` to CI |
| AGENT-07 | Version present; bump rules | unit + CI | `node apps/docs/scripts/check-skill-versions.mjs --base origin/main` | Wave 0 |
| D-21 | Bundle checks | unit | `go test ./daemon/... ./cmd/...` | extend |
| D-26 | New transport, real handshake | integration | `cargo test --locked` plus `--local-libs` guide run | partly |

Sampling: quick run per task, full suite per wave and before `/gsd-verify-work`. Manual only: ledger approval, archive folder, docs host, Firefox/Safari search check.

Wave 0: `error-match.test.mjs`, captured paste fixtures, `verify-search.mjs`, `check-skill-versions.mjs` and test, errorcatalog tests, README-pointer test, `cargo test` CI step.

## Security Domain

| ASVS | Applies | Control |
|---|---|---|
| V2 Authentication / V3 Session / V4 Access | no (static public docs; daemon auth unchanged) | - |
| V5 Input validation | yes | Escape matcher excerpts; content gate unchanged; validate row ids `[a-z0-9-]+`; validate the `--bundle` path and quote it in printed commands (`quotePath`) |
| V6 Cryptography | yes (D-26) | rustls with `ring`; TLS verification settings in `tls.rs` unchanged |
| V14 Configuration | yes | One CSP token, asserted exactly by `verify-site.mjs` |

| Threat | STRIDE | Mitigation |
|---|---|---|
| Injected HTML through search excerpt | Tampering | Escape; `script-src` still allows inline, so escaping is the real control |
| Loosened CSP beyond D-14 | Elevation | Exact-list assertion |
| Secrets from the journal reaching the repo or site | Information disclosure | Review each migrated passage; archive stays outside the repo |
| Grading rules on the public site | Information disclosure | Open Question 1 |
| Publishing unfixed weaknesses | Information disclosure | STATE notes revocation does not cover admin certificates; word the D-22 revoked-client case accurately |
| `go:embed` catalog | - | No secrets in it |

## Sources

**Primary:** files read this session (line ranges cited above); experiments on a `git archive` copy with headless Chrome 159, Caddy 2.11, Pagefind 1.6.0, cargo 1.97; `gh issue view 3987 --repo shuding/nextra`; package-legitimacy check.

**Cited (official docs; the confidence seam rates web-fetched pages LOW, so re-check any that a plan hinges on):** nextra.site/docs/guide/search; pagefind.app/docs/hosting, /docs/ranking, /docs/search-config, /docs/api; code.claude.com/docs/en/skills; agentskills.io/specification; docs.rs/tonic-prost-build.

Experiment scripts are in `/private/tmp/claude-501/s/659493071700/scratchpad/p5/drive/` and may not survive a reboot; the patterns needed for planning are inlined above.

## Metadata

**Confidence:** search, CSP, row anchors, tonic: HIGH for Chrome and this tree. Skill versioning and API pages: MEDIUM (design, partly prototyped). D-23/D-25 and error-string formats: MEDIUM-LOW.

**Valid until:** 2027-01-27.
