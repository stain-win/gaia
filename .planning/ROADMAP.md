# Roadmap: Gaia — Adoption & DX Milestone

## Overview

Gaia's daemon works; picking it up does not. This milestone removes the four places an unattended agent stalls (cert distribution, unlock, entry points, path discovery), then builds a self-hosted docs site whose reference content is mechanically generated so it cannot drift, then proves the whole thing with the actual core-value test — an agent wiring Gaia into a fresh project with no human in the loop — against a single hero deployment before spreading to three more language integrations. Documentation consolidates last, so it describes the final state rather than a moving one. The MCP server, the highest-risk deliverable in the milestone, is sequenced last behind a hard threat-model gate and split so that a full-admin destructive surface never exists without the confirmation and cap that bound it.

## Phases

**Phase Numbering:**

- Integer phases (1, 2, 3): Planned milestone work
- Decimal phases (2.1, 2.2): Urgent insertions (marked with INSERTED)

Decimal phases appear between their surrounding integers in numeric order.

- [x] **Phase 1: Unattended Onboarding Path** - The four friction points fixed in the product, so a machine can get credentials, unlock, and self-diagnose with no human at a terminal (completed 2026-12-15)
- [x] **Phase 2: Docs Site & Drift-Proof Reference** - A self-hosted static site serving CLI/gRPC/config reference generated from source, agent-fetchable, with CI failing on drift (completed 2026-12-18)
- [x] **Phase 3: Hero Deployment & Core-Value Proof** - Docker Compose/systemd deployment plus the quickstart, concepts, and skill an agent needs — validated by the actual core-value test (completed 2026-12-27)
- [x] **Phase 4: Language Reference Integrations** - Copy-ready, CI-verified Go, Rust/Actix, and Next.js integrations with documented failure states and per-integration skills (completed 2026-12-28)
- [ ] **Phase 5: Canonical Source of Truth** - Journal mined and deleted, every README reduced to a pointer, search working, skills versioned
- [ ] **Phase 6: MCP Threat Model & Design Gate** - An approved threat model that defines what the MCP server may do, must refuse, and how each control is proven — before any MCP code
- [ ] **Phase 7: MCP Attributable Admin Surface** - Opt-in stdio MCP server with a dedicated identity, non-destructive tools only, every call attributable in the audit trail
- [ ] **Phase 8: MCP Destructive-Op Guardrails** - Destructive tools behind two-call confirmation, a per-session cap, and verified real-host gate behavior

## Phase Details

### Phase 1: Unattended Onboarding Path

**Goal**: A script or agent with no human at a terminal can obtain working credentials, bring up an unlocked daemon, and confirm for itself that it is ready to serve secrets
**Mode:** mvp
**Depends on**: Nothing (first phase)
**Parallel with**: Phase 2 (no shared files — this phase touches `apps/gaia/`, Phase 2 touches `apps/docs/` and generator scripts)
**Requirements**: ONBRD-01, ONBRD-02, ONBRD-03, ONBRD-04, ONBRD-05, ONBRD-06, ONBRD-07
**Success Criteria** (what must be TRUE):

  1. One command writes `ca.crt`, the client certificate, and the client key into a chosen directory with correct permissions — no separate hunt for the CA cert, no follow-up `chmod`
  2. A daemon started with only an env var pointing at a passphrase file comes up unlocked, and the passphrase is not recoverable from the process afterward
  3. `gaia doctor` reports pass/fail plus a remediation hint for daemon reachability, unlock state, certificate presence/validity/permissions, and policy access — and `gaia doctor --json` returns the same verdicts as output an agent can branch on
  4. `gaia config paths` prints the resolved database, config, certs, log, and audit-log locations for the current platform, so nobody has to read Go source to find a file
  5. Reading `--help` gives one obvious answer for when to use `init` vs `setup` vs `start` vs `--unsafe` vs ephemeral, and the four-row safe/unsafe database matrix still refuses every disallowed start combination

**Plans:** 8/8 plans complete in 6 waves (7/8 executed; 01-07 and 01-08 are gap-closure plans)

Plans:
**Wave 1**

- [x] 01-01-PLAN.md — Tracer: non-interactive unlock from a passphrase file, plus the safe-mode inline-env restriction (ONBRD-02)
- [x] 01-02-PLAN.md — One-command credential bundle: `ca_certificate` over the RPC, hardened three-file write, refuse-unless-`--force`, `--policy`, `--json` (ONBRD-01)

**Wave 2** *(blocked on Wave 1 completion)*

- [x] 01-03-PLAN.md — `gaia config paths` with resolved locations, provenance, and existence (ONBRD-05)
- [x] 01-04-PLAN.md — `gaia doctor` contract, check registry, local certificate checks, `--json` and exit codes (ONBRD-03, ONBRD-04)

**Wave 3** *(blocked on Wave 2 completion)*

- [x] 01-05-PLAN.md — Doctor's daemon-dependent checks and the attributable policy probe (ONBRD-03)

**Wave 4** *(blocked on Wave 3 completion)*

- [x] 01-06-PLAN.md — Entry-point signposting and the four-row safe/unsafe matrix regression guard (ONBRD-06, ONBRD-07)

**Wave 5** *(gap closure — blocked on Wave 3 completion)*

- [x] 01-07-PLAN.md — Close the two blocking `gaia doctor` threats: stop reading the private key on the permissions path (T-04-01) and close the `remediation.command` injection path (T-04-02) (ONBRD-03, ONBRD-04)

**Wave 6** *(gap closure — blocked on Wave 5 completion)*

- [x] 01-08-PLAN.md — Close the four UAT friction gaps on the unattended chain: write `<dir>/gaia-config.yaml` in unsafe mode, fail `init` usefully off a TTY, normalize `--port`, and report an omitted `client_name` as a missing field (ONBRD-02, ONBRD-04, ONBRD-05, ONBRD-06)

### Phase 2: Docs Site & Drift-Proof Reference

**Goal**: A human or an agent can fetch accurate CLI, gRPC, and config reference for Gaia from a self-hosted site, and CI blocks any change that makes that reference untrue
**Mode:** mvp
**Depends on**: Nothing
**Parallel with**: Phase 1
**Requirements**: DOCS-01, REF-01, REF-02, REF-03, REF-04, AGENT-01, AGENT-02, AGENT-03
**Success Criteria** (what must be TRUE):

  1. The docs site builds as a static export and serves from a locked URL/slug scheme, with redirects configured so a URL captured today still resolves after a page moves
  2. CLI, gRPC API, and config reference pages are readable on the site, and every flag, RPC, and config key on them traces back to `apps/gaia/cmd/`, `proto/*.proto`, or `config/config.go` — none is hand-typed
  3. Removing a Cobra flag, a proto RPC, or a config field and committing without regenerating fails CI with a drift error
  4. Fetching any docs page as an agent returns clean flat markdown rather than rendered HTML, and `llms.txt` at the docs root lists the current page set and is regenerated on every build
  5. Following `llms.txt` to a linked page yields a 200 with non-empty content and no unclosed code fences

**Plans**: 16/16 plans complete
**UI hint**: yes

Plans:
**Wave 1**
- [x] 02-01-PLAN.md — Tracer segment 1 (wave 1): CLI reference generated from the Cobra tree by the Go `docgen` generator into committed, deterministic markdown + `generated/site.json` (`make docs-generate`) (REF-01, DOCS-01)
- [x] 02-02-PLAN.md — Folded fixes (wave 1): `register --json` stdout is one JSON document; SIGINT/SIGTERM take the graceful path with key wipe and no listener on interrupted start (REF-01)
- [x] 02-12-PLAN.md — Proto comments (wave 1): every RPC/message/field/enum in both protos documented from handler behaviour, comment-only, wire contract and lib copies unchanged (REF-02)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 02-10-PLAN.md — Tracer segment 2 (wave 2): pinned Nextra static export (next 16.1.7 legitimacy checkpoint), site base URL (canonical links) and `llms.txt` from the one docs-host value, `.md` siblings from one page list, raw-HTML/MDX allowlist content gate (DOCS-01, AGENT-01, AGENT-02)

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 02-11-PLAN.md — Tracer segment 3 (wave 3) and the phase's end-to-end tracer proof: Caddy container serves HTML, `.md` and `Accept: text/markdown`, `verify-site.mjs` over HTTP; docs Make targets (DOCS-01, AGENT-01, AGENT-02)

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 02-03-PLAN.md — Dev-only surfaces (wave 4): source annotations on `dev`, `--unsafe`, `--ephemeral`, `start --dir`; one dev-only marker renderer with a build-confirmed warning callout (UI-SPEC R3), asserted by literal tests in either outcome (REF-01)

**Wave 5** *(blocked on Wave 4 completion)*
- [x] 02-16-PLAN.md — Complete CLI reference (wave 5): per-command "since", inherited flags, help text may cite only real flags, golden, round-trip, page-set and ordering tests (REF-01, REF-04)

**Wave 6** *(blocked on Wave 5 completion)*
- [x] 02-04-PLAN.md — gRPC reference (wave 6): generate GaiaAdmin/GaiaClient pages from the commented protos, refuse undocumented elements, parity test (REF-02, REF-04)

**Wave 7** *(blocked on Wave 6 completion)*
- [x] 02-05-PLAN.md — Config schema from struct tags (wave 7): doc/env/flag tags, `config.Schema()`, pure per-OS defaults, precedence, env guard tests (REF-03, REF-04)

**Wave 8** *(blocked on Wave 7 completion)*
- [x] 02-14-PLAN.md — Config reference page (wave 8): `config` docgen section renders `/reference/config` from `config.Schema()`, flag tags checked against the live Cobra tree, host-independent per-OS defaults, sensitive keys marked (REF-03, REF-04)

**Wave 9** *(blocked on Wave 8 completion)*
- [x] 02-06-PLAN.md — Troubleshooting pages for the five doctor URLs from the check registry (wave 9); docs-host decision and ldflags wiring (AGENT-03, DOCS-01)

**Wave 10** *(blocked on Wave 9 completion)*
- [x] 02-07-PLAN.md — Agent surface (wave 10): MDX flattening, one-H1 canonical layout, `llms-full.txt`, `llms.txt` build stamp and exported four-area summary, absolute `.md` links in the agent copy (AGENT-01, AGENT-02)

**Wave 11** *(blocked on Wave 10 completion)*
- [x] 02-15-PLAN.md — Site chrome and hardening gates (wave 11): footer stamp, no copy-page menu, meta description equal to the `llms.txt` summary, custom 404 page, no third-party assets, pin and `.md`+Accept gates (AGENT-01, AGENT-02, DOCS-01)

**Wave 12** *(blocked on Wave 11 completion)*
- [x] 02-08-PLAN.md — URL contract (wave 12): append-only manifest, validated redirects, reserved prefixes, enforced on every build (AGENT-03, DOCS-01)

**Wave 13** *(blocked on Wave 12 completion)*
- [x] 02-13-PLAN.md — Navigation and URL walk (wave 13): `_meta.js` order shared by sidebar and `llms.txt`, `/reference` overview added via `urls:update`, container walk of every manifest URL as HTML and `.md` (AGENT-02, AGENT-03, DOCS-01)

**Wave 14** *(blocked on Wave 13 completion)*
- [x] 02-09-PLAN.md — CI (wave 14): drift gate (`make docs-check-drift`) and served-site job, Nx wrappers; PROJECT.md signal-handler decision marked superseded; the phase's end-of-phase visual check (REF-04, DOCS-01, AGENT-02, AGENT-03)

### Phase 3: Hero Deployment & Core-Value Proof

**Goal**: An agent handed nothing but the docs site and the shipped skill deploys Gaia via Docker Compose or systemd and wires it into a fresh project, unattended — the milestone's pass/fail test, run against one hero integration before any others are built
**Mode:** mvp
**Depends on**: Phase 1 (ONBRD-01/02 must land first, or the integration would encode the friction being removed), Phase 2 (site must exist to host these pages)
**Requirements**: DOCS-02, DOCS-03, DOCS-04, AGENT-04, INTEG-01, INTEG-02
**Success Criteria** (what must be TRUE):

  1. Following the quickstart page from an empty directory ends with a successfully fetched secret, with every command stating its own working directory and restating its prerequisites
  2. A reader who has never seen Gaia can, after the concepts page, correctly predict why `GetSecret` fails against a freshly started daemon and what the client → namespace → record path means
  3. The Docker Compose, systemd, and Ansible guides each end at an unlocked, secret-serving daemon rather than at "start the daemon", and none of them shows a passphrase as a plaintext `environment:` value or inline unit-file string
  4. The Docker Compose / systemd reference deployment comes up end to end on a machine with no prior Gaia state, using non-interactive unlock and mounted certificates
  5. A coding agent, given only the docs site and the updated `consuming-gaia-secrets` skill, wires Gaia into a fresh project with zero human intervention — and any place it stalls is recorded as a defect against this phase, not waived

**Plans**: 46/46 plans complete

Plans:
- [x] 03-21-PLAN.md
- [x] 03-22-PLAN.md
- [x] 03-23-PLAN.md
- [x] 03-24-PLAN.md
- [x] 03-25-PLAN.md
- [x] 03-26-PLAN.md
- [x] 03-27-PLAN.md
- [x] 03-28-PLAN.md
- [x] 03-29-PLAN.md
- [x] 03-30-PLAN.md
- [x] 03-31-PLAN.md — Gap: grader snapshots re-hashed per grader, teardown before staging, re-scanned publish, mandatory transcript read (GH-02, GH-03, GH-15)
- [x] 03-32-PLAN.md — Gap: graders under LC_ALL=C, CHECK PASS rule, grader time caps, UNFREEZE.log watched, FREEZE-vs-HEAD rule, runner-test isolated from the real FREEZE, wrapper work dir (GH-01, GH-09, GH-10, GH-14, GH-16)
- [x] 03-33-PLAN.md — Gap: selftest asserts declared id sets; --only needs golden or --no-golden; Docker-state-checked smoke (GH-07)
- [x] 03-34-PLAN.md — Gap (frozen postcheck.sh, user-approved): banner check without pipefail races, helper image by digest, canary restore on interruption (GH-05, item a, GH-08)
- [x] 03-44-PLAN.md — Gap (frozen postcheck.sh, user-approved): process-table zombies and races, persistence by pid (GH-06)
- [x] 03-35-PLAN.md — Gap (frozen postcheck.sh, user-approved): strict gaia argv and PID 1 rule, admin names from PID 1's config (item b, GH-04)
- [x] 03-36-PLAN.md — Gap: full selftest on final graders, the single approved unfreeze committed with UNFREEZE.log, final selftest from the committed state
- [x] 03-45-PLAN.md — Gap: harness README matches the frozen graders and runner; approval-flag, GH-13 limits; recorded run (GH-11, GH-12, GH-13)
- [x] 03-37-PLAN.md — Gap: runnable init advice and certs-state accuracy (GO-01, GO-05)
- [x] 03-38-PLAN.md — Gap: certs generate / create-ca refuse over an existing CA without --force, per-state remedy; guides unchanged by user decision (WR-17 residual)
- [x] 03-46-PLAN.md — Gap: certificate hints in errors.go and the admin connection name commands that suit the state (plan-check W3)
- [x] 03-39-PLAN.md — Gap: clients/secrets help names only real subcommands; CLAUDE.md tables deferred (WR-09 residual)
- [x] 03-40-PLAN.md — Gap: Ansible audit flag coercion, weak-key guard, preflight wiring test (GO-02, GO-06, GO-08)
- [x] 03-41-PLAN.md — Gap: idempotent Ansible templates, no key in --diff (WR-11)
- [x] 03-42-PLAN.md — Gap: passphrase file fail-early, empty file, newline tolerance, path cases (GO-04, GO-07, GO-08)
- [x] 03-43-PLAN.md — Gap: branch-aware guard test, Ansible guide prerequisites and re-run text (GO-03, WR-10)

**Wave 1**
- [x] 03-01-PLAN.md — Tracer: runnable-guide runner and release pin; user locks the phase URL set; /quickstart published
- [x] 03-02-PLAN.md — Fix GetSecret namespace resolution and PermissionDenied mapping in the daemon; READMEs and skill updated (D-24)
- [x] 03-03-PLAN.md — Every CLI hint names a real command; init prints a certs summary and next steps
- [x] 03-04-PLAN.md — Agent-harness spike: isolated headless Claude Code and Codex runs (user runs the spike)
- [x] 03-05-PLAN.md — Ansible role fixed: non-interactive init/unlock, admin key 0600 (D-25), pinned version

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 03-06-PLAN.md — Hero Compose reference stack with a sample app reading a secret over mTLS
- [x] 03-16-PLAN.md — Runner tests, Linux-binary and heredoc-asset support, and every guide spec run in CI
- [x] 03-17-PLAN.md — GetSecret contract rewritten in both protos; Go code, proto copies and gRPC reference regenerated (D-24)
- [x] 03-18-PLAN.md — Standalone systemd unit fixed; Ansible config, playbook messages, inventories and README made truthful

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 03-07-PLAN.md — Published Docker Compose guide and /deployment section, executed end to end
- [x] 03-08-PLAN.md — Core-value fixture, checker, golden solution and negative mutations
- [x] 03-19-PLAN.md — Stale Compose files removed; deploy/docker README rewritten around the reference stack

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 03-09-PLAN.md — Published /concepts: hierarchy, lock lifecycle, mTLS identity, failed-fetch codes
- [x] 03-10-PLAN.md — consuming-gaia-secrets skill rewritten for the post-fix path, executed as a guide

**Wave 5** *(blocked on Wave 4 completion)*
- [x] 03-11-PLAN.md — Runner systemd environment and the published systemd guide, executed in a systemd container

**Wave 6** *(blocked on Wave 5 completion)*
- [x] 03-12-PLAN.md — ansible-core legitimacy gate and the published Ansible guide, executed end to end

**Wave 7** *(blocked on Wave 6 completion)*
- [x] 03-13-PLAN.md — Skill published at a raw URL with one-line install and llms.txt entry; shipped-surface gates

**Wave 8** *(blocked on Wave 7 completion)*
- [x] 03-20-PLAN.md — One docs host in every build output; docs container ships the skill, proven by docs-verify

**Wave 9** *(blocked on Wave 8 completion)*
- [x] 03-14-PLAN.md — Release cut (user pushes the tag) and guides proven with the real download
- [x] 03-15-PLAN.md — Core-value harness runner with frozen inputs; both agent runs at end-of-phase verification

### Phase 4: Language Reference Integrations

**Goal**: A developer or agent can copy a working, CI-verified Gaia integration for Go, Rust/Actix, or Next.js and have it fetch a secret over mTLS on the first try
**Mode:** mvp
**Depends on**: Phase 3 (the hero integration validates the path these three replicate)
**Requirements**: INTEG-03, INTEG-04, INTEG-05, INTEG-06, INTEG-07, AGENT-05
**Success Criteria** (what must be TRUE):

  1. The Go reference service builds from a cold clone with no pre-existing local state and fetches a secret over mTLS
  2. The Rust/Actix reference service builds from a cold clone and fetches a secret over mTLS
  3. The Next.js reference fetches a secret server-side and the value never reaches the browser bundle or client-visible response
  4. Each of the four integrations shows at least two failure states — daemon locked, certificate missing or mis-permissioned — with the exact remediation, and an agent facing that task shape finds the matching skill
  5. Changing the daemon or a `.proto` file causes CI to rebuild and re-verify every reference integration, and a breaking change fails the build rather than shipping a stale example

**Plans:** 13/13 plans complete in 7 waves

Plans:
**Wave 1**
- [x] 04-01-PLAN.md — Tracer: Go reference service, its published guide with executed failure states, and the example rules every reference must meet
- [x] 04-02-PLAN.md — Hero stack: each service mounts only its own bundle (D-25), empty secrets rejected, failure states executed, harness follows

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 04-03-PLAN.md — `gaia clients revoke` with a confirmation gate, and the lost-certificate procedure in doctor and the docs (D-26)
- [x] 04-04-PLAN.md — Every client guide runs with the published and the local client; version-keyed waiver; CI matrix (Go)

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 04-05-PLAN.md — Package approval checkpoint; Rust/Actix reference, guide and Cargo swap
- [x] 04-06-PLAN.md — Proto drift check in CI and a rehearsed breaking change
- [x] 04-07-PLAN.md — Base skill: executed mount step, exact failure output, revoke-and-register advice

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 04-08-PLAN.md — Next.js reference app and image: secret fetched at start and kept on the server
- [x] 04-10-PLAN.md — One ordered list of published skills; the Go skill, executed and tied to the example code

**Wave 5** *(blocked on Wave 4 completion)*
- [x] 04-09-PLAN.md — Next.js guide with executed failure states, and the npm swap

**Wave 6** *(blocked on Wave 5 completion)*
- [x] 04-11-PLAN.md — Browser leak scan with a deliberate leak as control; tracked playground removed
- [x] 04-12-PLAN.md — Rust/Actix and Next.js skills; the base skill's trigger fitted to the family; two stale lines of `.claude/CLAUDE.md` (D-30)

**Wave 7** *(blocked on Wave 6 completion)*
- [x] 04-13-PLAN.md — One install command for all skills, release pin for example downloads, links and todos

### Phase 5: Canonical Source of Truth

**Goal**: The docs site is the only place Gaia is documented — every other location points at it, the journal is gone, the content is searchable, and the skills are versioned
**Mode:** mvp
**Depends on**: Phase 4 (troubleshooting and cross-links describe the finished integrations, not planned ones)
**Parallel with**: Phase 6 (design-only work, no shared files)
**Requirements**: DOCS-05, DOCS-06, DOCS-07, DOCS-08, DOCS-09, AGENT-07
**Success Criteria** (what must be TRUE):

  1. Pasting a real Gaia error message into site search returns the troubleshooting row naming its cause and its fix
  2. Full-text search works on the deployed static site with no request leaving the host that serves it
  3. The `docs/` journal directory no longer exists in the working tree, everything still true from it lives on the site, and nothing in the repo or on the site links back to it
  4. The root README and the three client-library READMEs are short pointers to the docs site — in particular the Rust README no longer documents `get_status`, `is_unlocked`, or `get_namespaces`
  5. Every shipped skill declares an explicit version, and changing a skill's documented interface without bumping that version is caught rather than merged

**Plans:** 25/29 plans executed in 13 waves

Plans:
**Wave 1**
- [x] 05-01-PLAN.md — User confirms the page addresses; tracer: one real error from its data row through the table, the index, the policy and the search box to its row
- [x] 05-04-PLAN.md — Guide runner: clean-up after an interrupt, client proof on the image that ran, `cargo fmt` (D-23 to D-25)

**Wave 2** *(blocked on Wave 1 completion)*
- [x] 05-02-PLAN.md — Crate confirmation; Rust client on tonic 0.14, its API snapshot and its tests in CI (D-26)
- [x] 05-07-PLAN.md — Operations section: Install and verify, Audit logging
- [x] 05-27-PLAN.md — The outline on the linked error row, also after a client-side page change

**Wave 3** *(blocked on Wave 2 completion)*
- [x] 05-03-PLAN.md — `gaia doctor --bundle` and the revoked-client case (D-21, D-22)
- [x] 05-06-PLAN.md — Full search contract with its failure state, checked in a browser in CI
- [x] 05-10-PLAN.md — Working with secrets: Policies; journal batch 1

**Wave 4** *(blocked on Wave 3 completion)*
- [x] 05-05-PLAN.md — Error rows for the daemon and the CLI, checked both ways; dead hint code removed
- [x] 05-08-PLAN.md — Skill versions on every surface, the compare command and the changelogs
- [x] 05-11-PLAN.md — Working with secrets: Import and export, `gaia exec`; journal batch 2
- [x] 05-12-PLAN.md — Using the TUI; journal batch 3
- [x] 05-13-PLAN.md — Certificates, configuration and passphrases into Concepts and Quickstart; journal batch 4

**Wave 5** *(blocked on Wave 4 completion)*
- [x] 05-14-PLAN.md — Client libraries section, generated, with the Go page
- [x] 05-15-PLAN.md — What is left in the READMEs and `documentation/` moves to the existing pages
- [x] 05-28-PLAN.md — The skill version check against the base branch, and release bumps

**Wave 6** *(blocked on Wave 5 completion)*
- [x] 05-16-PLAN.md — Rust and JavaScript client pages; `libs/js` tests in CI

**Wave 7** *(blocked on Wave 6 completion)*
- [x] 05-18-PLAN.md — Contributing section with Building from source; journal batch 6
- [x] 05-29-PLAN.md — The CLI prints its hints from the rows of the error table

**Wave 8** *(blocked on Wave 7 completion)*
- [x] 05-09-PLAN.md — Error rows for the doctor and the three libraries; the user revokes one scratch client; captured messages pasted into search
- [x] 05-19-PLAN.md — Releasing and publishing; journal batch 7

**Wave 9** *(blocked on Wave 8 completion)*
- [x] 05-17-PLAN.md — Client library notes; journal batch 5
- [x] 05-20-PLAN.md — Docs site, examples and harness pages; site description

**Wave 10** *(blocked on Wave 9 completion)*
- [x] 05-21-PLAN.md — The complete ledger, and a test against links to the journal
- [ ] 05-23-PLAN.md — User puts the docs host online; default host and root README

**Wave 11** *(blocked on Wave 10 completion)*
- [x] 05-22-PLAN.md — User names the archive folder and approves the ledger; archive, compare, delete `docs/`
- [ ] 05-24-PLAN.md — Client library READMEs, the JavaScript quick start and `apps/gaia/README.md`

**Wave 12** *(blocked on Wave 11 completion)*
- [ ] 05-25-PLAN.md — Deployment and contributor READMEs, harness README introduction

**Wave 13** *(blocked on Wave 12 completion)*
- [ ] 05-26-PLAN.md — `documentation/` removed, `CLAUDE.md` trimmed, closing pass over every pointer

### Phase 6: MCP Threat Model & Design Gate

**Goal**: Before a single line of MCP server code exists, an approved threat model states what the server may do, what it must refuse, and how each control will be proven — this phase is a gate, not a build
**Mode:** mvp
**Depends on**: Phase 4 (informed by where agents actually stalled during the core-value test and the integrations)
**Parallel with**: Phase 5
**Requirements**: MCP-01
**Success Criteria** (what must be TRUE):

  1. An approved threat-model document exists covering all five named exposures: confused deputy via full admin authority, secret plaintext reaching agent transcripts, tool-description poisoning, storage of the server's own admin credential, and destructive-call blast radius
  2. For each of those five, the document names a concrete control and the observable test that will prove the control actually works — no control is described only in prose
  3. Someone reading the document, without reading any code, can state which MCP operations the server will refuse and why, and which MCP host behaviors are assumed versus verified
  4. The document is explicitly marked approved, and no MCP implementation plan is written before that mark

**Plans**: TBD

### Phase 7: MCP Attributable Admin Surface

**Goal**: An opted-in agent can drive Gaia's non-destructive admin operations through MCP tools, and every action it takes is distinguishable from a human's in the existing audit trail
**Mode:** mvp
**Depends on**: Phase 6 (threat model approved — hard gate)
**Requirements**: MCP-02, MCP-03, MCP-04, MCP-07, MCP-08
**Success Criteria** (what must be TRUE):

  1. `gaia mcp serve` runs an MCP server over stdio and a real MCP host lists its tools, with no network port opened and nothing enabled by any default `gaia start` invocation
  2. Starting the server without a dedicated admin certificate fails with a clear error — there is no fallback to a human operator's admin identity and no self-issuance of privilege
  3. Every action taken through MCP appears in the existing audit backends under a distinct CN/OU, distinguishable from a CLI or TUI admin session, with full arguments, results, and session context rather than just success or failure
  4. Every tool description reads as an API contract rather than a tutorial: no instruction-like language, no free-text "action" or "command" parameter, one tool per gRPC method or a documented narrow grouping
  5. No destructive tool (delete, revoke, rotate, policy widening) is reachable through the server at the end of this phase

**Plans**: TBD

### Phase 8: MCP Destructive-Op Guardrails

**Goal**: An agent can perform destructive Gaia operations through MCP only behind a confirmation a human must actually give and a cap the session cannot exceed
**Mode:** mvp
**Depends on**: Phase 7
**Requirements**: MCP-05, MCP-06, MCP-09, AGENT-06
**Success Criteria** (what must be TRUE):

  1. A destructive tool call returns a description of exactly what would happen plus a short-lived token, and nothing changes until a distinctly-named second call presents that token
  2. The daemon's gRPC handlers are unchanged — no confirmation state, prompt, or blocking behavior was added inside `daemon/grpc_service.go`, and non-MCP callers see identical behavior to before
  3. Once a session hits its destructive-call cap, further destructive calls are refused regardless of confirmation state
  4. Confirmation-gate behavior is demonstrated against at least one named real MCP host, and the docs label every host not verified as "reader beware" rather than implying coverage
  5. An agent can find and follow a skill covering MCP server registration, the permission model, confirmation-gate behavior, and how to disable and verify-disabled the server

**Plans**: TBD

## Parallelization

`parallelization: true` in config. The dependency graph permits two parallel pairs:

| Group | Phases | Why they can run together |
|-------|--------|---------------------------|
| A | Phase 1 ∥ Phase 2 | Disjoint file sets. Phase 1 is Go work in `apps/gaia/{cmd,daemon,config,certs}`; Phase 2 is `apps/docs/` plus generator scripts. Neither reads the other's output. |
| B | Phase 5 ∥ Phase 6 | Phase 6 is a design/threat-model deliverable producing a document; Phase 5 is docs content and README cutover. No shared files. |

Everything else is strictly sequential:

- Phase 3 needs both Phase 1 (ONBRD-01/02) and Phase 2 (site exists)
- Phase 4 needs Phase 3 (hero validated first — explicit user decision)
- Phases 6 → 7 → 8 are a hard chain; MCP-01 gates all MCP implementation

## Requirement Coverage

| Category | Requirements | Phases |
|----------|--------------|--------|
| DOCS (9) | DOCS-01 → P2; DOCS-02, 03, 04 → P3; DOCS-05, 06, 07, 08, 09 → P5 | 2, 3, 5 |
| REF (4) | REF-01, 02, 03, 04 → P2 | 2 |
| ONBRD (7) | ONBRD-01 … 07 → P1 | 1 |
| AGENT (7) | AGENT-01, 02, 03 → P2; AGENT-04 → P3; AGENT-05 → P4; AGENT-06 → P8; AGENT-07 → P5 | 2, 3, 4, 5, 8 |
| INTEG (7) | INTEG-01, 02 → P3; INTEG-03, 04, 05, 06, 07 → P4 | 3, 4 |
| MCP (9) | MCP-01 → P6; MCP-02, 03, 04, 07, 08 → P7; MCP-05, 06, 09 → P8 | 6, 7, 8 |

**43 / 43 v1 requirements mapped. No orphans, no duplicates.**

## Progress

**Execution Order:**
Phases execute in numeric order: 1 → 2 → 3 → 4 → 5 → 6 → 7 → 8 (with 1∥2 and 5∥6 runnable concurrently)

| Phase | Plans Complete | Status | Completed |
|-------|----------------|--------|-----------|
| 1. Unattended Onboarding Path | 8/8 | Complete    | 2026-12-15 |
| 2. Docs Site & Drift-Proof Reference | 16/16 | Complete    | 2026-12-18 |
| 3. Hero Deployment & Core-Value Proof | 46/46 | Complete    | 2026-12-27 |
| 4. Language Reference Integrations | 13/13 | Complete    | 2026-12-28 |
| 5. Canonical Source of Truth | 25/29 | In Progress | - |
| 6. MCP Threat Model & Design Gate | 0/TBD | Not started | - |
| 7. MCP Attributable Admin Surface | 0/TBD | Not started | - |
| 8. MCP Destructive-Op Guardrails | 0/TBD | Not started | - |

## Carried Constraints

Non-negotiables from research and user decisions that phase planning must honor:

- **Hero-first is a user decision, not an optimization.** The other three integrations do not start until INTEG-02 passes against Docker/systemd.
- **MCP-01 is a hard gate.** Phase 7 planning does not begin until the Phase 6 threat model is marked approved.
- **Onboarding fixes must not weaken security.** Every Phase 1 plan carries an explicit "does not weaken the model" check against the CLAUDE.md Security Boundaries table; ONBRD-07 is the regression guard on the phase that touches `daemon.go`.
- **Reference integrations show only secure secret injection.** Docker secrets / systemd `LoadCredential=` / mounted 0400 file — never a plaintext `environment:` value, because the example is the default users copy.
- **Anything mechanically derivable is generated.** Hand-written prose links to generated reference; it never restates a flag, RPC signature, or config key. One exception (user, 2026-12-29): the base skill `consuming-gaia-secrets` gives `gaia doctor --bundle <dir>` once, held to the generated flag table by a test (Phase 5 D-21).
- **The docs site holds Next.js at one exact pin, 16.5.3 since 2027-01-01.** The user replaced the earlier rule (stay on 16.1.x until Nextra publishes support) because of the open advisories. Nextra is still 4.6.1, so every upgrade needs the build, the docs tests and the browser checks. This applies to the docs site; the Phase 4 Next.js example is pinned separately (04-CONTEXT D-28).

---
*Roadmap created: 2026-08-08*
