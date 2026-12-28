---
phase: 04-language-reference-integrations
verified: 2026-12-28T17:50:00Z
status: human_needed
score: 87/90 must-haves verified
covered_files: [".claude/CLAUDE.md",".claude/skills/consuming-gaia-secrets-go/SKILL.md",".claude/skills/consuming-gaia-secrets-nextjs/SKILL.md",".claude/skills/consuming-gaia-secrets-rust-actix/SKILL.md",".claude/skills/consuming-gaia-secrets/SKILL.md",".github/workflows/ci.yml",".planning/phases/04-language-reference-integrations/04-01-PLAN.md",".planning/phases/04-language-reference-integrations/04-01-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-02-PLAN.md",".planning/phases/04-language-reference-integrations/04-02-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-03-PLAN.md",".planning/phases/04-language-reference-integrations/04-03-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-04-PLAN.md",".planning/phases/04-language-reference-integrations/04-04-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-05-PLAN.md",".planning/phases/04-language-reference-integrations/04-05-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-06-PLAN.md",".planning/phases/04-language-reference-integrations/04-06-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-07-PLAN.md",".planning/phases/04-language-reference-integrations/04-07-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-08-PLAN.md",".planning/phases/04-language-reference-integrations/04-08-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-09-PLAN.md",".planning/phases/04-language-reference-integrations/04-09-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-10-PLAN.md",".planning/phases/04-language-reference-integrations/04-10-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-11-PLAN.md",".planning/phases/04-language-reference-integrations/04-11-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-12-PLAN.md",".planning/phases/04-language-reference-integrations/04-12-SUMMARY.md",".planning/phases/04-language-reference-integrations/04-13-PLAN.md",".planning/phases/04-language-reference-integrations/04-13-SUMMARY.md","Makefile","README.md","apps/docs/README.md","apps/docs/app/layout.jsx","apps/docs/content/_meta.js","apps/docs/content/concepts.md","apps/docs/content/deployment/docker-compose.md","apps/docs/content/index.mdx","apps/docs/content/integrations/_meta.js","apps/docs/content/integrations/go.md","apps/docs/content/integrations/index.md","apps/docs/content/integrations/nextjs.md","apps/docs/content/integrations/rust-actix.md","apps/docs/content/reference/cli/clients-register.md","apps/docs/content/reference/cli/clients-revoke.md","apps/docs/content/reference/cli/clients.md","apps/docs/content/skills/_meta.js","apps/docs/content/skills/consuming-gaia-secrets-go.md","apps/docs/content/skills/consuming-gaia-secrets-nextjs.md","apps/docs/content/skills/consuming-gaia-secrets-rust-actix.md","apps/docs/content/skills/consuming-gaia-secrets.md","apps/docs/content/skills/index.md","apps/docs/content/troubleshooting/cert.valid.md","apps/docs/data/client-waiver.yaml","apps/docs/data/guides/clients-revoke.yaml","apps/docs/data/guides/deployment-docker-compose.yaml","apps/docs/data/guides/integration-go.yaml","apps/docs/data/guides/integration-nextjs-leak.yaml","apps/docs/data/guides/integration-nextjs.yaml","apps/docs/data/guides/integration-rust-actix.yaml","apps/docs/data/guides/skill-go.yaml","apps/docs/data/guides/skill-nextjs.yaml","apps/docs/data/guides/skill-rust-actix.yaml","apps/docs/data/since.yaml","apps/docs/reserved-prefixes.txt","apps/docs/scripts/build-agent-surface.mjs","apps/docs/scripts/check-urls.mjs","apps/docs/scripts/lib/client-swap.mjs","apps/docs/scripts/lib/client-waiver.mjs","apps/docs/scripts/lib/example-files.mjs","apps/docs/scripts/lib/extract-commands.mjs","apps/docs/scripts/lib/skill-excerpts.mjs","apps/docs/scripts/lib/skills.mjs","apps/docs/scripts/run-guide.mjs","apps/docs/scripts/scan-browser-leak.mjs","apps/docs/scripts/verify-site.mjs","apps/docs/test/ci-workflow.test.mjs","apps/docs/test/client-swap.test.mjs","apps/docs/test/client-waiver.test.mjs","apps/docs/test/clients-revoke.test.mjs","apps/docs/test/content-gate.test.mjs","apps/docs/test/docs-host.test.mjs","apps/docs/test/examples.test.mjs","apps/docs/test/extract-commands.test.mjs","apps/docs/test/fixtures/nextjs-leak/app/leak-client.tsx","apps/docs/test/fixtures/nextjs-leak/app/page.tsx","apps/docs/test/guides/clients-revoke.md","apps/docs/test/guides/nextjs-leak-scan.md","apps/docs/test/hero-stack.test.mjs","apps/docs/test/llms.test.mjs","apps/docs/test/pasted-blocks.test.mjs","apps/docs/test/proto-drift.test.mjs","apps/docs/test/release-pin.test.mjs","apps/docs/test/scan-browser-leak.test.mjs","apps/docs/test/shipped-surfaces.test.mjs","apps/docs/test/skill-excerpts.test.mjs","apps/docs/test/skill.test.mjs","apps/docs/test/verify-site.test.mjs","apps/docs/urls.manifest","apps/gaia/README.md","apps/gaia/cmd/clients.go","apps/gaia/cmd/clients_test.go","apps/gaia/daemon/doctor.go","apps/gaia/daemon/doctor_catalog_test.go","apps/gaia/internal/docgen/troubleshooting.go","apps/gaia/internal/docgen/troubleshooting_test.go","deploy/docker/Dockerfile.docs","deploy/docker/Dockerfile.docs.dockerignore","deploy/docker/README.md","deploy/docker/app/Dockerfile","deploy/docker/app/go.mod","deploy/docker/app/main.go","deploy/docker/compose.yaml","examples/README.md","examples/go-service/.dockerignore","examples/go-service/.gitignore","examples/go-service/Dockerfile","examples/go-service/compose.gaia.yaml","examples/go-service/go.mod","examples/go-service/go.sum","examples/go-service/main.go","examples/go-service/startup.go","examples/go-service/startup_test.go","examples/nextjs/.dockerignore","examples/nextjs/.gitignore","examples/nextjs/Dockerfile","examples/nextjs/app/api/health/route.ts","examples/nextjs/app/layout.tsx","examples/nextjs/app/page.tsx","examples/nextjs/compose.gaia.yaml","examples/nextjs/instrumentation-node.ts","examples/nextjs/instrumentation.ts","examples/nextjs/lib/gaia.ts","examples/nextjs/lib/secret-store.ts","examples/nextjs/lib/startup-error.test.ts","examples/nextjs/lib/startup-error.ts","examples/nextjs/next.config.mjs","examples/nextjs/package-lock.json","examples/nextjs/package.json","examples/nextjs/tsconfig.json","examples/rust-actix/.dockerignore","examples/rust-actix/.gitignore","examples/rust-actix/Cargo.lock","examples/rust-actix/Cargo.toml","examples/rust-actix/Dockerfile","examples/rust-actix/compose.gaia.yaml","examples/rust-actix/src/main.rs","examples/rust-actix/src/startup.rs","harness/core-value/golden/apply.sh","harness/core-value/negative/mutate.sh","libs/rust/src/proto.rs","scripts/check-proto-drift.sh","scripts/rehearse-client-break.sh","scripts/set-release-pins.sh"]
covered_digest: "v5:sha256:a71374ddf7b2040d8991fda175895a864c13278f32d6ce1f162e911916e6daf2"
behavior_unverified: 3
overrides_applied: 0
re_verification:
  previous_status: human_needed
  previous_score: 87/90
  gaps_closed: []
  gaps_remaining: []
  regressions: []
behavior_unverified_items:
  - truth: "SC4 (second half): an agent facing a Go, Rust/Actix, Next.js or base-integration task finds the matching skill"
    test: "D-23: one hand-started headless Claude Code run per language, in a fresh project with the four skills installed"
    expected: "The matching skill loads and the app fetches its secret with no help"
    why_human: "Which skill a model loads cannot be shown by grep or by running the skills' blocks; it costs tokens and needs an API key"
  - truth: "SC5: changing the daemon or a .proto file causes CI to rebuild and re-verify every reference integration, and a breaking change fails the build"
    test: "Push and read the first GitHub Actions run"
    expected: "proto-drift, docs-drift, example-tests, test, lint, docs-site, guides-list and every Guide job (published and local libs) run and pass on linux/amd64"
    why_human: "The workflow has never run on GitHub (main is 149 commits ahead of origin/main). The runner commands, the drift gate and a deliberate wire break were exercised locally on arm64 only"
  - truth: "04-03: CI runs the revoke sequence against the hero stack; a client that could read its secret is denied after revocation, and a new name reads the same value"
    test: "Read the 'Guide clients-revoke' job of the first run, or run that spec by hand"
    expected: "The spec passes"
    why_human: "The spec has never run anywhere. The local settings block gaia clients revoke, so the verifier may not run it"
human_verification:
  - test: "Push main and read the first GitHub Actions run, every job"
    expected: "All jobs pass, including each Guide job and its '(local libs)' twin on linux/amd64 (also settles research assumption A2 and the 04-13 human-check)"
    why_human: "No job of this phase has run on GitHub; local runs were darwin/arm64 with a linux-arm64 daemon binary"
  - test: "Run the clients-revoke guide spec (CI job 'Guide clients-revoke'); with a reference service running as the revoked client, read its startup line"
    expected: "Spec passes; the service says 'client has been revoked', says to ask the operator, who may have revoked it on purpose, before any new name is registered, and links cert.valid"
    why_human: "Revocation is blocked for agents by the user's settings; the live path has never run"
  - test: "D-23: one headless Claude Code run per language"
    expected: "The right skill loads and the app fetches its secret"
    why_human: "Model behaviour; costs tokens and needs an API key"
  - test: "After the push, follow one guide with its real download (for example run-guide.mjs integration-go with --no-substitute)"
    expected: "curl of archive/main.tar.gz succeeds and examples/<name> is copied"
    why_human: "Every run so far replaced the download step with local files, and origin/main has no examples/go-service, rust-actix or nextjs, so a reader cannot follow any of the three guides today"
  - test: "Check the branch protection of main"
    expected: "proto-drift, test, example-tests and the Guide jobs are required status checks"
    why_human: "A failing job only blocks a merge if the repository setting requires it; the setting is not in the code"
  - test: "Sign off the four judgment-tier prohibitions (04-01, 04-06, 04-08, 04-13; table in this report)"
    expected: "Each confirmed as upheld"
    why_human: "unverified-prohibition - human review recommended; the verdicts here are non-authoritative"
---

# Phase 4: Language Reference Integrations Verification Report

**Phase Goal:** A developer or agent can copy a working, CI-verified Gaia integration for Go, Rust/Actix, or Next.js and have it fetch a secret over mTLS on the first try
**Verified:** 2026-12-28T17:50:00Z at HEAD f625911 (code as of 0b248f6; f625911 changes planning files only)
**Status:** human_needed
**Re-verification:** Yes, a refresh after commit 0b248f6 made the previous report stale. It had no gaps to close.

No truth failed and no gap needs a closure plan. Two parts of the goal are not yet true: nothing has been CI-verified (no job of this phase has run on GitHub), and a reader cannot download the three examples until they are pushed.

The roadmap marks this phase `Mode: mvp`, but the goal is not a user story (`user-story.validate` returns `valid: false`). As in the Phase 3 report, the phase is verified against its roadmap success criteria and plan truths, with no User Flow Coverage table.

## What changed since the previous report

The previous report (HEAD a16fd7d, `human_needed`, 87/90) went stale with 0b248f6. That commit changes the revoked-client fix text in the three services and four skills (ask the operator before registering a new name; new test in `skill.test.mjs`), adds `trap 'exit 130' INT TERM HUP` to the four seed blocks with a validator rule and test, corrects the "causes and fixes" sentence of the three language skills, and corrects a threat id in a test comment.

- **Re-run for this report:** `npm test` in `apps/docs` (617 pass), the Go (`-count=1`), Rust (18) and Next.js (13) tests, cold `--no-cache` builds of all three examples, the served docs site (296 checks, 0 failed), the `skill` guide spec (PASS), `verify.artifacts` (40/40) and `verify.key-links` (28/28).
- **Interrupt fix tested on a terminal:** no seed file was left in 24 cases (spot-checks below).
- **Previous W7 closed:** the three skills now name the two failures their guides cause, which match the guides' headings.
- **Threat id:** T-04-56 is the `verify-site.mjs` command-execution threat in `04-SECURITY.md`; the old T-04-38 belonged to 04-08.
- **Human item 2:** its expected line now includes asking the operator. `04-UAT.md` item 2 still holds the older text.
- **New findings:** W7 (the `cert.valid` page has no revoked-client case) and W8 (`cargo fmt --check`).

## Goal Achievement

"Mine" means run or read in this verification or an earlier pass of it. "Caller log" means the orchestrator's logs, at 6fd6804 (session scratchpad, `verify/guides2` and `f-go.log`) or at 0b248f6 (`verify/guides3`, 13 runs). Truths that name CI as the actor are marked verified when the same commands ran locally and the workflow configuration runs them; the GitHub run itself is carried by SC5.

### Observable Truths: Roadmap Success Criteria

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| SC1 | Go reference builds from a cold clone and fetches over mTLS | ✓ VERIFIED | Mine: cold `--no-cache` build at f625911. `integration-go` PASS at 0b248f6 (caller log; mine at 6fd6804) |
| SC2 | Rust/Actix reference builds from a cold clone and fetches over mTLS | ✓ VERIFIED | Mine: cold build at f625911. `integration-rust-actix` PASS at 0b248f6 (caller log; mine at a16fd7d) |
| SC3 | Next.js fetches server-side; the value never reaches the browser | ✓ VERIFIED | Mine: cold build at f625911. `integration-nextjs-leak` PASS at 0b248f6 (caller log; mine at 6fd6804, where the leak step required exit 1 with `LEAK HTML` and `LEAK RSC`, and a client component importing `lib/gaia` failed the build) |
| SC4 | Each of four integrations shows at least two failure states with exact remediation, and an agent finds the matching skill | ⚠️ PRESENT_BEHAVIOR_UNVERIFIED | Failure states verified: three executed cases in each of the hero, Go, Rust and Next.js pages. Four skills with distinct triggers exist, and each sends a revoked client to the operator first. Which skill an agent loads was never run |
| SC5 | Daemon or `.proto` change makes CI re-verify every reference; a break fails the build | ⚠️ PRESENT_BEHAVIOR_UNVERIFIED | Mine: wire-break rehearsal 4/4 as expected; drift gate fails on an edited proto and names 4 files; `--matrix --json` lists every spec, published and local; no path filter. Never run on GitHub |

### Observable Truths: Plans

| # | Truth (short) | Status | Evidence |
|---|---------------|--------|----------|
| 01.1 | Copy `go-service`, register, start; `:8081` answers 34 characters; hero compose not edited | ✓ VERIFIED | `integration-go` PASS (caller log at 0b248f6; mine at 6fd6804) |
| 01.2 | Overlay copies no shared setup; states only its own hardening | ✓ VERIFIED | `examples/go-service/compose.gaia.yaml` |
| 01.3 | Pins the published pseudo-version, no `replace`, builds outside the repo | ✓ VERIFIED | `go.mod`; cold build; the pinned commit is in origin/main |
| 01.4 | `/health` and `/`, one read before listening, only the length leaves | ✓ VERIFIED | `main.go`; `TestNothingHoldsTheSecretValue` |
| 01.5 | Read failure exits 1 with one line, no retry | ✓ VERIFIED | Mine: image run without variables printed one line, exit 1 |
| 01.6 | Three executed failure sections with fix and link | ✓ VERIFIED | `integrations/go.md:128-255`; spec PASS |
| 01.7 | A failure block reads only lines written after it | ✓ VERIFIED | `--since "$T"` in every failure block |
| 01.8 | Empty value, unset variable, empty bundle directory are failures | ✓ VERIFIED | `TestLoadSecretEmptyValue`, `TestLoadSecretUnsetVariable`, `TestLoadSecretMissingBundleFile` |
| 01.9 | Order: variables, CA, certificate, key, daemon | ✓ VERIFIED | `TestLoadSecretFileOrder`, `TestMissingCertificateBeatsUnreachableDaemon` |
| 01.10 | `/integrations`, `/integrations/go` published and not reserved | ✓ VERIFIED | `urls.manifest`; `reserved-prefixes.txt` holds only `/mcp`; served-site check |
| 01.11 | One `REF=main` line | ✓ VERIFIED | `go.md:45` |
| 02.1 | `sample-app` has its own folder and mounts only it | ✓ VERIFIED | `compose.yaml:91-126`; `hero-stack.test.mjs` "the hero stack app mounts its own bundle and no other state" |
| 02.2 | Page proves the isolation | ✓ VERIFIED | `docker-compose.md:449`; hero spec PASS (6fd6804) |
| 02.3 | Old stack can move its bundle; safe twice | ✓ VERIFIED | Mine: ran the block twice on a fake old layout; moved once, then no-op, other key left |
| 02.4 | Hero failure sections executed | ✓ VERIFIED | `docker-compose.md:516-600`; spec PASS (6fd6804) |
| 02.5 | Empty value exits 1 with the shared words; same pin | ✓ VERIFIED | Rehearsal cases 1-2; both `go.mod` files |
| 02.6 | Core-value harness still works | ✓ VERIFIED | Mine: `selftest.sh` golden PASS, all five bundle cases FAIL as required |
| 03.1 | `clients revoke` uses `RevokeClient` and prints what changed | ✓ VERIFIED | `cmd/clients.go`; `TestRevokeCmd_*` (caller log, not executed by me) |
| 03.2 | Nothing revoked without confirmation | ✓ VERIFIED | `TestRevokeCmd_NoTerminalWithoutYesIsRefused`, `TestRevokeCmd_AnyAnswerButYesAborts` (caller log) |
| 03.3 | Unknown or revoked name exits non-zero | ✓ VERIFIED | `daemon_clients.go:164-186`; `TestRevokeCmd_FailuresAreErrors` (caller log) |
| 03.4 | `cert.valid` page gives the lost-certificate sequence | ✓ VERIFIED | Generated page; reference drift gate passes. See W7 |
| 03.5 | Doctor says a registered client cannot be registered again | ✓ VERIFIED | Mine: `TestCertMessages_SayARegisteredClientCannotBeRegisteredAgain` |
| 03.6 | Reference page published; concepts and README updated | ✓ VERIFIED | `urls.manifest`; `concepts.md:56`; `apps/gaia/README.md:76` |
| 03.7 | CI runs the revoke sequence against the hero stack | ⚠️ PRESENT_BEHAVIOR_UNVERIFIED | Spec and matrix entry exist; never run |
| 03.8 | Daemon, RPCs and TUI unchanged | ✓ VERIFIED | The phase diff touches no RPC, revocation or TUI file |
| 04.1 | Each reference built twice against the commit's daemon | ✓ VERIFIED | Matrix; published and local runs (mine and caller logs) |
| 04.2 | The swap is proven in the build stage | ✓ VERIFIED | Proof lines in every run; in the local logs read the swap precedes the first build (hero: swap after the block at `docker-compose.md:371`, which only writes the Dockerfile; build at 407). See W1 |
| 04.3 | No path filter, condition or `continue-on-error` can skip one | ✓ VERIFIED | `ci.yml`; `ci-workflow.test.mjs` |
| 04.4 | A waiver inverts only the as-committed run, on its message | ✓ VERIFIED | Rehearsal cases 1-4; "runner: a waiver is not consulted for the verdict of a run against libs/" |
| 04.5 | Hero app switched only under an active waiver | ✓ VERIFIED | Rehearsal cases 1-3 |
| 04.6 | A test proves the switch happens only then | ✓ VERIFIED | "D-29: no entry, no prerequisite is switched"; "D-29: with the go entry removed again, the hero project is not switched" |
| 04.7 | Waiver file and README name the entries a break needs | ✓ VERIFIED | `client-waiver.yaml`; `apps/docs/README.md` (stale recipe comment, W4) |
| 04.8 | Waiver matches one exact version | ✓ VERIFIED | Mine: a wrong version fails the test; a valid entry leaves 129/129 green |
| 04.9 | Empty list, blank fields, missing client project are handled | ✓ VERIFIED | "a waiver with a blank or missing field, an unknown key or a short message is refused"; "a client project that never becomes complete fails, naming the directory" |
| 04.10 | Sorted matrix; two waivers per language rejected | ✓ VERIFIED | "the matrix is sorted by spec name, whatever order the files were written in"; "two waivers for one language are refused, never resolved by their order" |
| 05.1 | No flagged package installed before a person approved | ✓ VERIFIED | Main session transcript: a typed, human-origin "approved" at 2026-12-28T12:46:40Z, answering a request that lists the packages. No earlier phase commit touches a manifest; the first Rust one was committed at 12:55:23Z, the Next.js one at 13:35:04Z (commit time stands in for install time) |
| 05.2 | Builds from its folder with `=0.0.2` and lock; `:8082` answers | ✓ VERIFIED | Mine: cold build; spec PASS |
| 05.3 | One fetch before bind; exit 1 naming the bundle file | ✓ VERIFIED | `main.rs`, `startup.rs`; 18 cargo tests pass at f625911 (mine) |
| 05.4 | Executed failure sections with recovery | ✓ VERIFIED | `rust-actix.md` headings at 140, 181, 222; spec PASS at 0b248f6 (caller log) |
| 05.5 | Local run uses `libs/rust`; an ignored patch fails | ✓ VERIFIED | Proof `/src/.libs/gaia-client` (mine at a16fd7d; caller log at 0b248f6); `client-swap.test.mjs` |
| 05.6 | Silent daemon ends within the service's limit | ✓ VERIFIED | `a_daemon_that_never_answers_ends_at_the_time_limit` |
| 06.1 | A CI job regenerates proto-derived files with pinned tools and fails on a difference | ✓ VERIFIED | `ci.yml:186-231` pins protoc 29.3 and both plugins; mine: passes on 6fd6804, fails on an edited proto |
| 06.2 | Integration runs test the committed wire format | ✓ VERIFIED | `proto-drift` job has no filter |
| 06.3 | Only version header lines ignored | ✓ VERIFIED | "version headers only: another generator and protoc version is not drift"; "a version header and a real change next to it in one hunk is drift" |
| 06.4 | Rehearsed wire break behaves as D-24 says | ✓ VERIFIED | Mine: rehearsal at 6fd6804, "all 4 outcomes as expected" |
| 07.1 | Base skill stays the hero skill; failures have exact fixes | ✓ VERIFIED | `SKILL.md:268-272`; `skill.test.mjs` |
| 07.2 | Executed block writes `compose.my-service.yaml` | ✓ VERIFIED | Mine: `skill` spec PASS at f625911 |
| 07.3 | No claim that `--force` replaces a bundle | ✓ VERIFIED | `SKILL.md:92-95` |
| 07.4 | Doctor's register command is not looped | ✓ VERIFIED | `SKILL.md:307-317` |
| 07.5 | Every block runs in CI | ✓ VERIFIED | `skill.yaml` in the matrix |
| 08.1 | Exact client pin, lock file, builds in Docker | ✓ VERIFIED | `package.json`; cold build |
| 08.2 | Next.js pinned 16.5.3 | ✓ VERIFIED | `package.json` |
| 08.3 | Fetch at server start; build needs no daemon | ✓ VERIFIED | Cold build with no `GAIA_*`; spec PASS |
| 08.4 | Failure exits 1 with one line | ✓ VERIFIED | Mine: image run without variables, exit 1 |
| 08.5 | `server-only` import fails a client build | ✓ VERIFIED | Mine: probe client component, build failed on that rule (6fd6804) |
| 08.6 | One page and `/api/health`, length only, no styling deps | ✓ VERIFIED | `page.tsx`, `package.json`; leak scan |
| 09.1 | Copy, register, start; `:8083` says 34 characters | ✓ VERIFIED | The leak spec chains the guide and passed (caller log at 0b248f6) |
| 09.2 | Executed failure sections | ✓ VERIFIED | `nextjs.md` headings at 157, 198, 239; same run |
| 09.3 | Published URL; warns that `server-only` does not stop props | ✓ VERIFIED | `urls.manifest`; `nextjs.md:138` |
| 09.4 | Local run uses packed `libs/js` | ✓ VERIFIED | Caller log: `0.0.0-local.g0b248f6` |
| 10.1 | Thin Go skill pointing to the base skill | ✓ VERIFIED | `consuming-gaia-secrets-go/SKILL.md`; "D-19: each language skill names its own stack, the base skill the shared steps" |
| 10.2 | Raw file and page at stable URLs, listed after base | ✓ VERIFIED | Served-site check at f625911, 296/0 (mine) |
| 10.3 | CI runs every block of the skill to an answering `my-service` | ✓ VERIFIED | `skill-go` PASS at 0b248f6 (published), both variants at 6fd6804 (caller logs) |
| 10.4 | Listings are verbatim excerpts | ✓ VERIFIED | `skill-excerpts.test.mjs` |
| 10.5 | No duplicate names; list and directory agree | ✓ VERIFIED | "a duplicate name, a listed skill without a file and an unlisted skill directory each fail"; "every skill directory of this repository is listed, and every listed skill has its file" |
| 10.6 | A skill without command block or listing fails | ✓ VERIFIED | "a language skill with registration, policy or volume steps, no command block or no listing fails" |
| 10.7 | Fixed order, base first | ✓ VERIFIED | `lib/skills.mjs:22-39` |
| 11.1 | Sentinel searched in everything the browser receives | ✓ VERIFIED | Leak spec PASS |
| 11.2 | Scan proves it can see | ✓ VERIFIED | "a page that states no length: exit 2"; "a page that states another length: exit 2" |
| 11.3 | Deliberate leak must be reported | ✓ VERIFIED | `nextjs-leak-scan.md:102-110`; leak spec PASS |
| 11.4 | Leak and broken scan have different exit codes | ✓ VERIFIED | "the value in the HTML: exit 1, naming that surface only"; "an empty HTML answer: exit 2" |
| 11.5 | Tracked `playground/` gone, no tracked link | ✓ VERIFIED | No tracked file under it; `git grep` outside `.planning/` is empty |
| 12.1 | Rust and Next.js skills, published and executed | ✓ VERIFIED | Four runs PASS at 0b248f6 (caller log); served-site check |
| 12.2 | Listings are verbatim excerpts | ✓ VERIFIED | `skill-excerpts.test.mjs` |
| 12.3 | Next.js skill forbids passing the value to a client component | ✓ VERIFIED | `SKILL.md:19-20` |
| 12.4 | Base trigger does not compete with language skills | ✓ VERIFIED | Frontmatter descriptions (model behaviour is SC4) |
| 12.5 | Four skills in order | ✓ VERIFIED | `lib/skills.mjs` |
| 12.6 | `.claude/CLAUDE.md` differs in two lines | ✓ VERIFIED | numstat 2/2 |
| 12.7 | `PROJECT.md` sentence matches | ✓ VERIFIED | numstat 1/1 |
| 13.1 | One install command, byte-identical, stops at a missing URL | ✓ VERIFIED | Served-site check at f625911 (mine) |
| 13.2 | Integration and skill URLs served and checked | ✓ VERIFIED | `verify-site: 296 checks, 0 failed` |
| 13.3 | `release-pins` moves every download ref, not client pins | ✓ VERIFIED | "release-pins leaves REF= outside a download block, examples/ and every client version as they were" |
| 13.4 | Readers find the integrations | ✓ VERIFIED | `docker-compose.md:613`, `index.mdx:12`, `examples/README.md` |
| 13.5 | Open findings written as todos | ✓ VERIFIED | `.planning/todos/pending/` |
| 13.6 | D-23 is ready to run by hand | ✓ VERIFIED | Four skills and three guides exist |

**Score:** 87/90 truths verified (3 present, behavior-unverified)

### Advisory (New Scope, Unevidenced)

None; the previous report had no `gaps:`, so the evidence gate did not apply.

### Prohibitions

Judgment tier (unverified-prohibition, human review recommended; verdicts are non-authoritative):

| Plan | Prohibition | Non-authoritative verdict |
|------|-------------|---------------------------|
| 04-01 | No advice to widen a key, run as root or use a dev daemon | Upheld: no such text in examples, integration pages, hero page or skills |
| 04-06 | No hand edit of generated files, no `make clean` | Upheld: drift gate passes; no script calls `make clean` |
| 04-08 | No host override, address fallback or lazy client carried over | Upheld: none in `lib/` or the instrumentation files |
| 04-13 | No paid agent run or API key request | Upheld: no such call in scripts or tests |

Test tier (each has wired enforcement or a deterministic command):

| Plan | Subject | Enforcement |
|------|---------|-------------|
| 01 | secret not logged or returned | `TestNothingHoldsTheSecretValue` |
| 01 | no state or admin mount in a reference | `examples.test.mjs` compose rules |
| 02 | `app` mounts only its folder | `hero-stack.test.mjs` |
| 02 | frozen harness files unchanged | `shasum -a 256 -c FREEZE`: 7 OK |
| 03 | revocation, RPC, TUI unchanged | phase diff |
| 03 | aborted revocation is not success | `TestRevokeCmd_*` (caller log) |
| 03 | no `create-client` remedy | docs tests; grep of guides and skills |
| 04 | only the client differs between runs | `client-swap.test.mjs`; run proofs |
| 04 | no waiver skip or waiver on `libs/` | `client-waiver.test.mjs`; rehearsal |
| 05 | secret not returned or debug-formatted | Rust route test; `Secret` has no `Debug` |
| 05 | `libs/rust` not changed for the example | only `proto.rs` comments, from the 04-06 regeneration |
| 06 | rehearsal leaves nothing behind | my run: hero tag unchanged, no new image or container |
| 07 | no revoke block in the skill | "D-26: no shell block in a skill revokes a client" |
| 07 | no unsafe fix suggested | "D-19: no skill suggests a wider key mode or a root user" |
| 08 | secret not sent to browser, log or error | leak scan; `startup-error.test.ts` |
| 09 | repository unchanged by the swap | `client-swap.test.mjs`; clean tree after runs |
| 10 | language skills repeat no register or mount step | `skill.test.mjs` |
| 10 | only listed `.claude/` files in the docs image | "the docs image adds exactly the listed skill files and nothing else from .claude/ (T-03-47)" |
| 11 | leaking code not in `examples/` | tracked file list |
| 11 | untracked `playground/` files kept | folder still present, untracked |
| 12 | no other instruction file edits | numstat |
| 13 | release pins leave client pins | `release-pin.test.mjs` |

### Required Artifacts

`verify.artifacts`: 40/40 pass across the 13 plans (exists, substantive). The three services, their overlays, guides, specs, skills, the swap and waiver libraries, the leak scanner and both gate scripts are all wired into the runner specs, the CI matrix, the URL manifest or the docs image.

### Key Link Verification

`verify.key-links`: 28/28 verified across the 13 plans.

### Data-Flow Trace (Level 4)

| Artifact | Value | Source | Status |
|----------|-------|--------|--------|
| `go-service/main.go` | secret length | `client.GetSecret` | FLOWING (34 characters in the run) |
| `rust-actix/src/main.rs` | secret length | `GaiaClient::get_secret` | FLOWING |
| `nextjs/app/page.tsx` | secret length | `instrumentation` to `globalThis` store | FLOWING |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Docs tests | `npm test` in `apps/docs` | 617 pass, 0 skipped | PASS |
| Example tests | `go test -count=1`, `cargo test --locked`, `node --test` | ok, 18 pass, 13 pass | PASS |
| Cold builds | `docker build --no-cache` of each example from a fresh clone at f625911 | three exit 0 | PASS |
| Served docs site | image rebuilt at f625911, `verify-site.mjs` | 296 checks, 0 failed | PASS |
| Interrupted seed block | each of the four committed blocks pasted into interactive zsh and bash on a pseudo-terminal, `docker` replaced by a sleeper; Ctrl-C, TERM, HUP | seed file removed in all 24 cases | PASS |
| Same without the new trap (control, Go block) | as above | file left after zsh Ctrl-C and TERM, bash TERM and HUP, so the check can see | PASS |
| Vet and lint | `go vet ./...`, `golangci-lint` on changed packages (6fd6804); `gofmt -l` (f625911) | 0 issues | PASS |
| Reference drift | `make docs-check-drift` in a fresh clone (6fd6804) | exit 0 | PASS |
| Proto drift, positive and negative | `make proto-check-drift` (6fd6804) | 0 on HEAD, fails on an edit | PASS |
| Wire-break rehearsal | `scripts/rehearse-client-break.sh` (6fd6804) | 4/4 as expected | PASS |
| Harness self-test | `selftest.sh --only golden,...`, six cases (6fd6804) | exit 0 | PASS |
| Guide specs at 6fd6804 | mine: eight, including hero, quickstart, systemd and Ansible; caller log: 15 | all PASS | PASS |
| Guide specs at a16fd7d, mine | `integration-rust-actix`, `skill-rust-actix`, each also `--local-libs` | four PASS | PASS |
| Guide specs at 0b248f6, caller log | the 13 runs in `guides3` (results and proofs sampled; no hero spec, no `skill-go --local-libs`) | all PASS | PASS |
| Guide spec at f625911, mine | `skill` (its caller log ended 24 seconds after the commit, so it was repeated) | PASS | PASS |
| Foreign client key, native service (macOS, a16fd7d) | throwaway `gaia dev`, two clients, 30 starts | 24 "closed the connection before it answered", 6 "rejected the client certificate and key"; all link `cert.valid` | PASS |
| Foreign client key, Linux service image (a16fd7d) | the same with the `linux-arm64` daemon and the built image, 30 starts | 30 "rejected the client certificate and key" (`DecryptError`) | PASS |
| Foreign client key, Go service | 3 starts | "the client certificate and key do not load" | PASS |
| Unregistered client, live | database from before registration, same CA; Rust 3 starts, Go 1 | "client is not registered", linking `cert.valid` | PASS |
| Revoke spec | not run | blocked by user settings | ? SKIP (not run) |

### Probe Execution

No probe scripts are tracked or declared by this phase.

## Requirements Coverage

All six IDs are claimed by plans, and REQUIREMENTS.md maps exactly these six to Phase 4. No orphans.

| Requirement | Source Plans | Status | Evidence |
|-------------|--------------|--------|----------|
| INTEG-03 | 04-01 | ✓ SATISFIED | SC1 |
| INTEG-04 | 04-05 | ✓ SATISFIED | SC2 |
| INTEG-05 | 04-08, 09, 11 | ✓ SATISFIED | SC3 |
| INTEG-06 | 04-01, 02, 03, 05, 07, 09 | ✓ SATISFIED | four pages with executed failure sections |
| INTEG-07 | 04-04, 05, 06, 09, 13 | ? NEEDS HUMAN | configured and rehearsed locally; no GitHub run |
| AGENT-05 | 04-07, 10, 12, 13 | ✓ SATISFIED (existence) | one skill per integration; loading is D-23 |

REQUIREMENTS.md already marks all six Complete. For INTEG-07 that is ahead of the evidence until the first CI run.

### Test Quality Audit

| Area | Skipped | Circular | Assertion level | Verdict |
|------|---------|----------|-----------------|---------|
| `apps/docs/test` | 0 here; `pasted-blocks` zsh cases skip where zsh is absent, bash still covers them | none found | value and behaviour | ok; the trap rule is checked as text, the interrupt behaviour by the spot-check above |
| `examples/go-service` | one test skips when run as root | none found | exact messages | ok |
| `examples/rust-actix`, `examples/nextjs` | 0 | none found | exact messages | ok; the two handshake strings are typed by hand, and both refusals were seen live (above) |
| `apps/gaia/cmd/clients_test.go` | one Windows skip | none found | behaviour | ok |

Error paths with no live test: a revoked client and `PERMISSION_DENIED` in every reference service (unit tests only). "No such secret" was seen live only from the Rust service, "not registered" only from Rust and Go.

## Anti-Patterns Found

No `TBD`, `FIXME`, `XXX`, `TODO`, `HACK` or `PLACEHOLDER` in any file the phase changed. None of these warnings blocks the goal.

| # | Where | Issue | Severity |
|---|-------|-------|----------|
| W1 | `lib/client-swap.mjs` proof | Examines a fresh build, not the image the page ran (review WR-02, skipped). No current page is affected; a todo is written | ⚠️ Warning |
| W2 | `run-guide.mjs` signal handling | An interrupted run can leave its sandbox, with the throwaway passphrase and keys (`deferred-items.md`; todo `phase-04-small-follow-ups.md`). 0b248f6 fixes the pasted blocks, not the runner | ⚠️ Warning |
| W3 | guide runs | All share the tag `gaia-hero:local`; parallel local runs can break each other | ℹ️ Info |
| W4 | `apps/docs/data/client-waiver.yaml` | Comment still says the Rust and JavaScript recipes are to come | ℹ️ Info |
| W5 | docs host | The install command and failure URLs use `docs.gaia.dev`; hosting is outside this phase and was not checked | ℹ️ Info |
| W6 | `examples/rust-actix/src/startup.rs` | Any connection closed as a broken pipe links `cert.valid`, so a daemon that stops in the handshake is sent there first (the fix text also says to check the daemon) | ℹ️ Info |
| W7 | `troubleshooting/cert.valid.md`, generated from `daemon/doctor.go` | The "client has been revoked" line links this page, which has no revoked-client case and never mentions the operator. Its steps for a lost certificate say to revoke and register a new name without asking first; the base skill does say to ask | ℹ️ Info |
| W8 | `examples/rust-actix/src/startup.rs:499` | `cargo fmt --check` fails on the test edited by 0b248f6 (it passed at a16fd7d). CI runs only `cargo test --locked` | ℹ️ Info |

## Human Verification Required

### 1. First GitHub run
**Test:** Push `main` and read every job, including both client variants of each Guide job.
**Expected:** All pass on linux/amd64.
**Why human:** No job of this phase has run on GitHub.

### 2. Revoke end to end
**Test:** Run the `clients-revoke` spec; read a reference service's line when it runs as the revoked client.
**Expected:** Spec passes; the line says `client has been revoked`, says to ask the operator, who may have revoked it on purpose, before any new name is registered, and links `cert.valid`.
**Why human:** Revocation is blocked for agents, and the live path has never run.

### 3. Agent skill runs (D-23)
**Test:** One headless Claude Code run per language with the four skills installed.
**Expected:** The matching skill loads and the app fetches its secret.
**Why human:** Model behaviour; costs tokens and needs an API key.

### 4. Real download
**Test:** After the push, run one integration spec with `--no-substitute`.
**Expected:** The archive downloads and `examples/<name>` is copied.
**Why human:** Every run replaced the download step, and `origin/main` does not hold the three examples yet.

### 5. Required status checks
**Test:** Look at the branch protection of `main`.
**Expected:** The drift, test, example and Guide jobs are required.
**Why human:** A repository setting, not code.

### 6. Judgment prohibitions
**Test:** Sign off the four rows in the judgment table.
**Expected:** Each upheld.
**Why human:** unverified-prohibition, human review recommended.

## Decision Coverage

31/31 trackable CONTEXT.md decisions are honored by shipped artifacts.

## Not Checked

- GitHub Actions on linux/amd64, live revocation (so the new revoked text was seen only in unit tests), the real download, the D-23 runs, the docs host.
- Live `PERMISSION_DENIED` messages from the reference services; the live "no such secret" and "not registered" lines beyond the services named above.
- How the Linux client words a closed connection: all 30 Linux starts got the `DecryptError` alert, so that branch was seen live on macOS only.
- The interrupt fix under Linux shells; it was tested with the macOS zsh and bash.
- Not re-run since 6fd6804: the rehearsal, the harness self-test, the drift gates, vet, golangci-lint, and the hero, quickstart, systemd and Ansible specs.
- Research assumptions A2 (Linux bind-mount permissions) and A9 (Node 24 connecting by IP address); the protoc checksum in `ci.yml`.
- The `TestRevokeCmd_*` tests were listed, not executed; the pass is the caller's cached `make test` log.
- Review fixes WR-01, WR-04 and WR-06 were not re-examined beyond their tests (and the rehearsal for the waiver path).

## Gaps Summary

**No gaps found.** The code, pages, skills and CI configuration exist, are wired and worked in local runs on darwin/arm64. What remains can only be settled after a push, by a paid agent run, by an action agents are blocked from, or by a person's sign-off.

---

_Verified: 2026-12-28T17:50:00Z_
_Verifier: Claude (gsd-verifier)_
