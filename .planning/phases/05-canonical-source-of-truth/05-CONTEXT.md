# Phase 5: Canonical Source of Truth - Context

**Gathered:** 2026-12-28
**Status:** Ready for planning

<domain>
## Phase Boundary

This phase makes the docs site the only place Gaia is documented:

1. **Troubleshooting table** (DOCS-05): each error message a user can meet, with its cause and fix.
2. **Full-text search** (DOCS-06) on the static site, with no request leaving the host that serves it.
3. **Journal** (DOCS-07): what is still true in the 100-file `docs/` folder moves to the site, and the folder is deleted.
4. **README cutover** (DOCS-08, DOCS-09): the root README, the client-library READMEs and the other files named in D-04 become short pointers or go away.
5. **Skill versions** (AGENT-07): every shipped skill declares a version, and CI catches an interface change without a bump.

Requirements: DOCS-05, DOCS-06, DOCS-07, DOCS-08, DOCS-09, AGENT-07.

The user also folded in four pending todos (see Folded Todos). The doctor bundle check, the Rust `tonic` upgrade and the client-proof image check are code work outside the documentation goal.

**Not in this phase:** anything MCP, including its skill (Phases 6–8); versioned docs trees; new secret-management capabilities. Choosing and running the docs host is the user's manual step, but D-01 makes the end of this phase depend on it.

**Hard constraints carried forward:** nothing here may weaken mTLS, at-rest encryption, memory wiping, audit logging or rate limiting. ROADMAP.md § Carried Constraints applies: anything mechanically derivable is generated, and hand-written prose links to the generated reference instead of restating flags, RPC signatures or config keys.

</domain>

<decisions>
## Implementation Decisions

### README cutover (DOCS-08, DOCS-09)

- **D-01:** **Host first, then cut over.** All content work goes ahead, but reducing the READMEs is the **last step** and waits until a docs host is live, so no reader meets a dead link. On 2026-12-28 the compiled-in default `docs.gaia.dev` did not resolve (NXDOMAIN). The phase cannot close until the user has a host up. — **Reversibility:** costly — the READMEs ship inside release archives and on the npm and crates.io pages, where a published version cannot be edited.
- **D-02:** Four user topics from the root README get **their own site pages** before it shrinks: **install and verify** (per-platform downloads, checksum and signature verification, updating), **using the TUI**, **audit logging** (file, internal and webhook backends, what is recorded and redacted), and **working with secrets** (policies, bulk import and export, `gaia exec`). Every other README topic is folded into an existing page, or dropped where the generated reference covers it. — **Reversibility:** one-way — the URL manifest is append-only, and a later rename costs a permanent redirect per page.
- **D-03:** **Each client library gets an API page on the site** (for example `/reference/clients/go`), because the READMEs hold the only full list of client methods. **CI checks both directions:** every method a page names exists in the library, and every public method is listed. — **Reversibility:** one-way — published URLs under the same append-only manifest.
- **D-04:** The cutover also covers `apps/gaia/README.md`, `libs/js/QUICKSTART.md`, `deploy/docker/README.md`, `deploy/ansible/README.md`, the whole `documentation/` folder, and the contributor READMEs (`libs/rust/proto/README.md`, `examples/README.md`, `harness/core-value/README.md`). Anything still true in them moves to the site first; each file is then reduced to a pointer or removed.
- **D-05:** A reduced README keeps a **short intro plus links**. Root: logo, demo GIF, one paragraph on what Gaia is, links to the main docs pages, license. Client libraries: one sentence, the install command, a link to the guide, license. **No API or usage code** in either.

### Journal (DOCS-07)

- **D-06:** Before deletion, `docs/` is written to **one dated archive outside the repo**, in a folder the user names, and the archive is checked to open and hold all 100 files. The archive and the folder are **never committed**. `docs/` was never tracked by git, so the claim in `.planning/research/SUMMARY.md` that "git history preserves it" is false. — **Reversibility:** one-way — after deletion that archive is the only copy.
- **D-07:** A journal claim moves to the site only after it is **checked against the current code**.
- **D-08:** A **committed ledger** has one line for each of the 100 files: moved (to which page), already covered, or dropped, with the reason. **Ruling (User 2026-12-28):** tracked files under `.planning/` that name `docs/` paths are historical record and are exempt from success criterion 3.
- **D-09:** **The user reviews the ledger before `docs/` is deleted.** Deletion does not go ahead without that approval. — **Reversibility:** one-way — same deletion as D-06.
- **D-10:** Maintainer material (building from source, releasing, npm and crates.io publishing, the core-value harness, the contributor READMEs in D-04) goes to a **Contributing section on the site under `/contributing`**, listed last in the sidebar and in **its own `llms.txt` group**, so agents wiring in Gaia are not distracted by it. — **Reversibility:** one-way — published URLs under the append-only manifest.
- **D-11:** The root **`CLAUDE.md` is trimmed to agent instructions**: repo layout, build and test commands, conventions, security rules, and the Nx and context-mode rules stay. Product documentation and the finished unsafe-mode implementation plan are removed, with a link to the site instead. The **Security Boundaries table and the four-row safe/unsafe database matrix**, which sit inside that plan section, are security rules and stay: ROADMAP.md § Carried Constraints checks plans against them.

### Error table (DOCS-05)

- **D-12:** The table covers **every error a user can meet**: the five doctor checks, the daemon's defined errors, CLI errors, and what the Go, Rust and JS client libraries print. **Ruling (User 2026-12-28):** a "defined error" for D-13 is what 05-RESEARCH.md Q9 lists (sentinels, daemon gRPC status messages, `NewGaiaError` messages, doctor messages, and the errors the three libraries define). Inline CLI errors get rows by hand where users meet them, and those rows are still checked against the source.
- **D-13:** Causes and fixes are **hand-written in one data file** and **checked in CI in both directions**: a row whose message no longer appears in the source fails, and a defined error without a row fails. This applies to Go, Rust and TypeScript alike.

### Search (DOCS-06)

- **D-14:** If research shows the search tool needs it, **`'wasm-unsafe-eval'` may be added to `script-src`** in the docs Content-Security-Policy. Nothing else in the policy may loosen, and **CI checks that**. If it is not needed, the policy stays as it is.
- **D-15:** Pasting an error message takes the reader **straight to that error's own entry**: each error has its own anchor, and troubleshooting results rank above reference and guide pages.
- **D-16:** A **CI test pastes real messages**, including ones with file paths and names in them, and expects the right entry first.

### Skill versions (AGENT-07)

- **D-17:** **Each skill has its own semantic version**, starting at 1.0.0. Each language skill states the **lowest base-skill version** it works with.
- **D-18:** **Any edit to a skill file needs at least a patch bump. A change to its interface needs a major bump.** The interface is the skill's name, its commands and flags, environment variables, file paths, and the skills it relies on. CI enforces both by comparing with the base branch.
- **D-19:** The skills page and `llms.txt` **list each skill's current version**, and the page gives **one copy-exact command that compares installed copies** with the published versions. The skills' own steps do not check for updates.
- **D-20:** The published URL always serves the **latest version only**. Each skill page has a **short changelog** saying what broke and what to do. There are no per-major URLs.

### Folded code work

- **D-21:** `gaia doctor` gains a way to be **pointed at a service's certificate folder** and run `cert.valid` and `cert.permissions` on it. The set stays at exactly five checks (Phase 1 D-24), the client libraries do not change, and the affected troubleshooting pages and skills are updated with it. **Ruling (User 2026-12-29):** the base skill gives the command with the option once, tied to the generated flag table by a test; the integration guides link the reference page instead.
- **D-22:** The `cert.valid` troubleshooting page gains a **revoked-client case**, and its lost-certificate steps say to **ask the operator first**.
- **D-23:** An **interrupted guide run no longer leaves its sandbox behind** with keys and a passphrase file in it.
- **D-24:** `cargo fmt --check` passes in `examples/rust-actix`.
- **D-25:** The guide runner's **client proof reads the image the page ran**, or fails when it cannot, as the todo describes.
- **D-26:** The Rust client moves off **`tonic` 0.11**, so `rustls-webpki` 0.102.x is no longer pulled in. **Ruling (User 2026-12-28):** done when `libs/rust` has moved and is tested. `examples/rust-actix` keeps its published pin until the next release (`bump-client-pins-after-release.md`).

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

### Open questions for research

- **The existing CLI error catalog (D-13).** `apps/gaia/cmd/errors.go` already carries hints and docs links for many CLI errors (`WithHint`, `WithDocs`). The user chose a hand-written data file without being told this. Keep D-13, but find how the file and that catalog avoid becoming two copies of the same fix, given the constraint that derivable content is generated. Bring it back to the user if they cannot be reconciled.
- **How the API pages (D-03) meet the same constraint.** The user chose pages with a CI check. Establish whether the method lists can be generated from each library, with only the prose written by hand.
- **Automated edits to skills (D-18).** `make release-pins` rewrites `REF=` in the skills, a different docs host rewrites their links, and their listings are kept equal to `examples/`. Decide how each gets its version bump without blocking a release.
- **Journal text already in git.** The tracked `.idea/copilotDiffState.xml` holds text from `docs/RELEASING.md` and names its path. Decide whether to untrack it; success criterion 3 says nothing in the repo links back to the journal.
- **Pagefind with Nextra 4.6.1 static export.** Check the state of `shuding/nextra#3987`, and whether Pagefind's WebAssembly runs under the current policy in `apps/docs/Caddyfile.tmpl`.
- **Finding a table row by a pasted message.** Pagefind indexes pages and headings. Establish whether each error needs a heading to get its own result and anchor (D-15), and how a message with variable parts matches (D-16).
- **Who owns `content/troubleshooting`.** The Go generator owns that directory and the drift gate covers it. A hand-written table there needs a route through the generator or an exemption.
- **What the skill header may hold.** `apps/docs/test/skill.test.mjs` asserts the header is exactly `name` and `description`. Confirm which extra keys Claude Code and other agents accept before moving the version there.
- **What each library prints.** List the user-visible messages of the three client libraries and decide how "defined error" (D-13) is recognised in Rust and TypeScript.
- **Whether editing `harness/core-value/README.md` disturbs the frozen harness** from Phase 3.
- **What the `tonic` upgrade does to the Rust example's published pin and the two CI runs** (Phase 4 D-01, D-02, D-24).

### Folded Todos

- **Phase 4 small follow-ups** (`.planning/todos/pending/phase-04-small-follow-ups.md`): the `cert.valid` page has no case for a revoked client, and its lost-certificate steps do not say to ask the operator first; an interrupted guide run leaves a sandbox with keys and a passphrase file; `cargo fmt --check` fails in `examples/rust-actix`. The first part belongs to DOCS-05.
- **Doctor misses an open service key** (`.planning/todos/pending/doctor-misses-open-service-key.md`): no tool reports a service key that other users can read. Resolved by D-21.
- **Client proof examines a rebuilt image** (`.planning/todos/pending/client-proof-examines-rebuilt-image.md`): the guide runner's proof reads the client from a fresh build, not from the image that ran.
- **Rust client `tonic` upgrade** (`.planning/todos/pending/rust-client-tonic-upgrade.md`): `tonic` 0.11 holds `rustls-webpki` at 0.102.x, which has published advisories.

</decisions>

<canonical_refs>
## Canonical References

**Downstream agents MUST read these before planning or implementing.**

### Scope and requirements
- `.planning/ROADMAP.md` § "Phase 5: Canonical Source of Truth" and § "Carried Constraints" — goal, five success criteria, non-negotiables
- `.planning/REQUIREMENTS.md` — DOCS-05..09, AGENT-07
- `.planning/PROJECT.md` — core value, audience, self-hosting constraint
- `.planning/STATE.md` § Blockers/Concerns — search and skill-versioning concerns

### Earlier decisions that bind this phase
- `.planning/phases/01-unattended-onboarding-path/01-CONTEXT.md` — D-05 (`--json` convention), D-21 (check ids and remediation), D-24 (exactly five doctor checks)
- `.planning/phases/02-docs-site-drift-proof-reference/02-CONTEXT.md` — D-03 (one docs host value), D-05 to D-09 (URL contract, stub pages enriched in place, manifest and redirects), D-10 to D-13 (agent markdown, component allowlist), D-14 to D-16 (generators and drift gate)
- `.planning/phases/03-hero-deployment-core-value-proof/03-CONTEXT.md` — D-10 (guide commands run in CI), D-21, D-22 (skill URL and host)
- `.planning/phases/04-language-reference-integrations/04-CONTEXT.md` — D-01, D-02, D-24 (client pins, two CI runs, waiver), D-18 to D-22 (skills), D-26, D-33 (lost certificates and doctor notes)

### Research
- `.planning/research/SUMMARY.md` — Pagefind choice and skill-versioning gap; its "git history preserves it" claim about `docs/` is wrong (D-06)
- `.planning/research/PITFALLS.md` — documentation drift mechanisms

### Content to migrate
- `docs/` — the untracked 100-file journal; likely richest: `docs/POLICY_AUTHORIZATION_SYSTEM.md`, `docs/GAIA_EXEC_GUIDE.md`, `docs/BULK_IMPORT_EXPORT_FEATURE.md`, `docs/SECURE_PASSPHRASE_HANDLING.md`, `docs/ERROR_HANDLING_GUIDE.md`, `docs/RELEASING.md`, `docs/COMPREHENSIVE_DOCS.md`
- `README.md`, `libs/go/README.md`, `libs/js/README.md`, `libs/rust/README.md`
- `apps/gaia/README.md`, `libs/js/QUICKSTART.md`, `deploy/docker/README.md`, `deploy/ansible/README.md`
- `documentation/technical_documentation.md`, `documentation/security-and-deploy-review.md`
- `libs/rust/proto/README.md`, `examples/README.md`, `harness/core-value/README.md`
- `CLAUDE.md` — trimmed under D-11

### Folded todos
- `.planning/todos/pending/phase-04-small-follow-ups.md`
- `.planning/todos/pending/doctor-misses-open-service-key.md`
- `.planning/todos/pending/client-proof-examines-rebuilt-image.md`
- `.planning/todos/pending/rust-client-tonic-upgrade.md`

</canonical_refs>

<code_context>
## Existing Code Insights

### Reusable Assets
- `apps/docs/scripts/lib/skills.mjs`: the one list of shipped skills. URLs, `llms.txt` lines and image files derive from it, so versions can surface through it.
- `apps/docs/scripts/build-agent-surface.mjs`: builds `llms.txt` and the `.md` copies; the Contributing group goes here.
- `apps/gaia/internal/errors/errors.go`: the daemon's defined errors, a natural source for the D-13 check.
- `apps/gaia/internal/docgen/troubleshooting.go`: renders the troubleshooting index and check pages from the doctor registry.
- `apps/docs/scripts/verify-site.mjs`: checks the running container, including the Content-Security-Policy; home for the D-14 check.
- Failure tables in the four `.claude/skills/*/SKILL.md` files and the integration guides: existing cause and fix wording.

### Established Patterns
- Lists are single-sourced and a test fails when a copy disagrees (skills, URLs, examples). D-03, D-13 and D-18 follow that pattern.
- The build fails on MDX components outside the allowlist, on unlisted URLs and on third-party assets. Search UI and its index files must pass those gates.
- Skills link to the compiled-in docs host. If the user's host is not `docs.gaia.dev`, that default changes everywhere from the one value.

### Integration Points
- `apps/gaia/cmd/errors.go`: existing CLI error catalog with hints and docs links (see Open questions).
- `libs/go/client/example_test.go` compares its code with a block in `libs/go/README.md`, and `apps/docs/test/ansible-rerun.test.mjs` reads `deploy/ansible/README.md`. Both break when those files shrink, so repoint them to the site pages.
- `scripts/set-release-pins.sh`: rewrites pins in guides, inventories and skills before a release.
- `apps/docs/app/layout.jsx` sets `search={null}`; search is switched on there.
- `apps/docs/package.json` `build` script: indexing has to run after the export and before the asset checks.
- `apps/gaia/cmd/errors.go:181` links to `https://github.com/stain-win/gaia#certificate-management`, an anchor that dies with the root README. Repoint it to the site.
- `apps/docs/test/readme-install.test.mjs` and `apps/docs/test/shipped-surfaces.test.mjs` read the READMEs this phase reduces. Their coverage should move with the content, not disappear.
- `.goreleaser.yaml` packs `README.md` into release archives, and `libs/js/package.json` and `libs/rust/Cargo.toml` publish their READMEs.
- `.github/workflows/release.yml` refuses to release while the repository variable `DOCS_HOST` is unset, so D-01's host also unblocks releases.

</code_context>

<specifics>
## Specific Ideas

- The Contributing section must not distract an agent that is wiring in Gaia: last in the sidebar, separate in `llms.txt`.
- The root README keeps the logo and the demo GIF.
- A pasted error, with real paths and names in it, should find its fix as the first result.

</specifics>

<deferred>
## Deferred Ideas

None raised by the user. Options considered and declined: keeping old skill majors at their own URLs (D-20), a skill that checks its own version on each use (D-19), and key-mode warnings in the client libraries (D-21).

### Reviewed Todos (not folded)

- **Bump client pins after the next release** (`bump-client-pins-after-release.md`): can only be done once a release has been published.
- **Daemon has no signal handler** (`daemon-has-no-signal-handler.md`): fixed in Phase 2; only the file remains.
- **`register --json` stdout is not pure JSON** (`register-json-stdout-not-pure-json.md`): fixed in Phase 2 (commit 4a839fc); only the file remains.
- **Stale `gaia` on PATH shadows new commands** (`stale-gaia-binary-shadows-new-commands.md`): addressed in Phases 2 and 3; only the file remains.

</deferred>

---

*Phase: 05-canonical-source-of-truth*
*Context gathered: 2026-12-28*
