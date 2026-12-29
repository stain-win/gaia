---
phase: "05"
slug: "canonical-source-of-truth"
status: draft
nyquist_compliant: false
wave_0_complete: false
created: "2026-12-28"
---

# Phase 05 — Validation Strategy

> Per-phase validation contract for feedback sampling during execution. Source: 05-RESEARCH.md § Validation Architecture.

---

## Test Infrastructure

| Property | Value |
|----------|-------|
| **Framework** | `node --test` (apps/docs), `go test`, Jest (libs/js), `cargo test` (libs/rust) |
| **Config file** | existing: `apps/docs/package.json`, `apps/gaia/go.mod`, `libs/js/jest.config.js`, `libs/rust/Cargo.toml` |
| **Quick run command** | `npm exec nx test docs` and `cd apps/gaia && go test ./internal/docgen/... ./daemon/... ./cmd/...` |
| **Full suite command** | `make test && npm exec nx check-drift docs && npm exec nx test docs && make docs-up && make docs-verify`, plus `node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080` once it exists |
| **Estimated runtime** | not measured |

---

## Sampling Rate

- **After every task commit:** quick run command
- **After every plan wave:** full suite command
- **Before `/gsd-verify-work`:** full suite must be green
- **Max feedback latency:** not measured; set it from the first quick run

---

## Per-Requirement Verification Map

The planner adds one row per task in the table below this one.

| Requirement | Behaviour | Test Type | Automated Command | File Exists |
|-------------|-----------|-----------|-------------------|-------------|
| DOCS-05 | Every defined error has a row and every row a source | unit | `go test ./internal/errorcatalog/... ./internal/docgen/...` | ❌ W0 |
| DOCS-05, DOCS-06 | Pasted messages match the right id | unit | `npm --prefix apps/docs test` (`error-match.test.mjs`) | ❌ W0 |
| DOCS-06 | Search box returns the right entry first; no request to another host | e2e | `node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080` | ❌ W0 |
| DOCS-06 | CSP is exactly the expected list | integration | `make docs-verify` | ✅ edit the expected value |
| DOCS-07 | Archive complete, ledger has 100 lines | local script, manual approval | runs before the approval checkpoint | ❌ W0 |
| DOCS-07 | Nothing tracked outside `.planning/` names a journal file | unit | `npm --prefix apps/docs test` | ❌ W0 |
| DOCS-08, DOCS-09 | READMEs short, no usage code, every link in the manifest | unit | `npm --prefix apps/docs test` | ❌ W0 |
| DOCS-09 | API pages match the libraries | unit | each library's tests plus the drift check | ❌ W0 |
| AGENT-07 | Version present; bump rules enforced | unit, CI | `node apps/docs/scripts/check-skill-versions.mjs --base origin/main` | ❌ W0 |
| D-21 | Doctor bundle checks | unit | `go test ./daemon/... ./cmd/...` | ✅ extend |
| D-26 | New transport, real handshake | integration | `cargo test --locked` plus a `--local-libs` guide run | partly |

## Per-Task Verification Map

| Task ID | Plan | Wave | Requirement | Threat Ref | Secure Behavior | Test Type | Automated Command | File Exists | Status |
|---------|------|------|-------------|------------|-----------------|-----------|-------------------|-------------|--------|
| 05-01-T1 | 01 | 1 | DOCS-05, DOCS-06 | - | Permanent addresses are confirmed by a person | manual gate | none: a person decides (blocking) | - | ⬜ pending |
| 05-01-T2 | 01 | 1 | DOCS-05, DOCS-06 | T-05-01, T-05-02, T-05-03, T-05-04 | Excerpts are escaped, the policy gains one token only, search asks no other host, and the check stops only the browser it started | unit, integration, e2e | `go -C apps/gaia test ./internal/errorcatalog/... ./internal/docgen/... && DOCS_DRIFT_PATH=apps/docs/content/troubleshooting make docs-check-drift && DOCS_DRIFT_PATH=apps/docs/generated make docs-check-drift && npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test && make docs-up && … (full command in the plan)` | ❌ W0 | ⬜ pending |
| 05-02-T1 | 02 | 2 | DOCS-09 | T-05-SC | No new crate is installed before a person has confirmed it | manual gate | none: a person decides (blocking) | - | ⬜ pending |
| 05-02-T2 | 02 | 2 | DOCS-09 | T-05-05, T-05-06, T-05-07 | mTLS with the Gaia CA only; the vulnerable rustls-webpki is gone from the lock file | integration | `npm --prefix apps/docs ci --ignore-scripts && (cd libs/rust && cargo fmt --check && cargo test --locked) && node -e (check in the plan) && git diff --exit-code 84d8b32 -- libs/rust/src/tls.rs examples/rust-actix/Cargo.toml examples/rust-actix/Cargo.lock && make guide-binary && … (full command in the plan)` | ✅ | ⬜ pending |
| 05-02-T3 | 02 | 2 | DOCS-09 | T-05-07 | Generated code and API are compared in CI | unit, CI | `(cd libs/rust && cargo fmt --check && cargo test --locked) && node --test apps/docs/test/ci-workflow.test.mjs && node -e (check in the plan)` | ❌ W0 | ⬜ pending |
| 05-03-T1 | 03 | 3 | DOCS-05 | T-05-08, T-05-09, T-05-10 | Key content is never printed, paths are quoted, no false "all good" | unit | `go -C apps/gaia test ./daemon/... ./cmd/... && go -C apps/gaia vet ./daemon/... ./cmd/...` | ✅ | ⬜ pending |
| 05-03-T2 | 03 | 3 | DOCS-05 | - | Readers ask the operator before a client is revoked | unit, drift | `go -C apps/gaia test ./daemon/... ./cmd/... ./internal/docgen/... && DOCS_DRIFT_PATH=apps/docs/content/troubleshooting make docs-check-drift && DOCS_DRIFT_PATH=apps/docs/content/reference make docs-check-drift && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-03-T3 | 03 | 3 | DOCS-05 | - | Guides link the generated reference; the skill gives an option that exists | unit | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-04-T1 | 04 | 1 | DOCS-09 | T-05-11 | No key or passphrase file survives an interrupted run | unit | `npm --prefix apps/docs ci --ignore-scripts && node --test apps/docs/test/guide-cleanup.test.mjs && (cd examples/rust-actix && cargo fmt --check && cargo test --locked) && … (full command in the plan)` | ❌ W0 | ⬜ pending |
| 05-04-T2 | 04 | 1 | DOCS-09 | T-05-12 | The proof reads the image that ran, or fails | unit, integration | `node --test apps/docs/test/client-swap.test.mjs && make guide-binary && GOOS=linux make guide-binary && shell check in the plan && node apps/docs/scripts/run-guide.mjs integration-go --binary "$B" --linux-binary "$X" && … (full command in the plan)` | ✅ | ⬜ pending |
| 05-05-T1 | 05 | 4 | DOCS-05 | T-05-14 | Rows hold templates, never captured values | unit | `go -C apps/gaia test ./internal/errorcatalog/ -run 'Synthetic\|Sources\|Load' && go -C apps/gaia vet ./internal/errorcatalog/` | ❌ W0 | ⬜ pending |
| 05-05-T2 | 05 | 4 | DOCS-05 | T-05-13 | No advice is kept that nothing prints | unit | `go -C apps/gaia test ./cmd/... ./tui/... && go -C apps/gaia vet ./cmd/... && shell check in the plan` | ✅ | ⬜ pending |
| 05-05-T3 | 05 | 4 | DOCS-05 | T-05-13, T-05-14 | No fix weakens a protection | unit, drift | `npm --prefix apps/docs ci --ignore-scripts && go -C apps/gaia test ./internal/errorcatalog/... ./internal/docgen/... && node -e (check in the plan) && DOCS_DRIFT_PATH=apps/docs/content/troubleshooting make docs-check-drift && DOCS_DRIFT_PATH=apps/docs/generated make docs-check-drift && npm --prefix apps/docs run build && npm --prefix apps/docs test` | ❌ W0 | ⬜ pending |
| 05-06-T1 | 06 | 3 | DOCS-06 | T-05-15, T-05-16 | Pasted markup stays text; a dead index is reported | unit | `npm --prefix apps/docs ci --ignore-scripts && node --test apps/docs/test/error-match.test.mjs apps/docs/test/search-results.test.mjs && npm --prefix apps/docs run build` | ❌ W0 | ⬜ pending |
| 05-06-T2 | 06 | 3 | DOCS-06 | T-05-15, T-05-16, T-05-17 | The policy is exact, and https checks the certificate | e2e, CI | `node --test apps/docs/test/verify-site.test.mjs apps/docs/test/ci-workflow.test.mjs && make docs-up && make docs-verify && node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080` | ❌ W0 | ⬜ pending |
| 05-07-T1 | 07 | 2 | DOCS-08 | T-05-18 | Verification comes before installation in every download block | unit | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ❌ W0 | ⬜ pending |
| 05-07-T2 | 07 | 2 | DOCS-08 | T-05-19 | Redaction limits are stated as the code has them | unit, content gate | `npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-08-T1 | 08 | 4 | AGENT-07 | - | Each skill states its version in one place | unit | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-08-T2 | 08 | 4 | AGENT-07 | T-05-48 | The compare command only reads | unit | `npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-09-T1 | 09 | 8 | DOCS-05, DOCS-06 | T-05-23 | An unknown source form is an error, not a skipped message | unit, drift | `npm --prefix apps/docs ci --ignore-scripts && go -C apps/gaia test ./internal/errorcatalog/... ./internal/docgen/... && DOCS_DRIFT_PATH=apps/docs/content/troubleshooting make docs-check-drift && DOCS_DRIFT_PATH=apps/docs/generated make docs-check-drift && npm --prefix apps/docs run build && npm --prefix apps/docs test` | ❌ W0 | ⬜ pending |
| 05-09-T2 | 09 | 8 | DOCS-05, DOCS-06 | T-05-22, T-05-53 | Fixtures hold no private path, name or secret; the scratch daemon is on loopback with made-up data | unit, drift | `node --test apps/docs/test/error-match.test.mjs && node -e (check in the plan) && DOCS_DRIFT_PATH=apps/docs/content/troubleshooting make docs-check-drift && DOCS_DRIFT_PATH=apps/docs/generated make docs-check-drift` | ❌ W0 | ⬜ pending |
| 05-09-T3 | 09 | 8 | DOCS-05, DOCS-06 | T-05-52, T-05-53 | Only the user revokes, and only a client of the scratch daemon | manual gate | none: the user runs one command (blocking) | - | ⬜ pending |
| 05-09-T4 | 09 | 8 | DOCS-05, DOCS-06 | T-05-15, T-05-52 | Fixtures stay text in the browser, and the check needs the revoked message of three clients | unit, drift, e2e | `node --test apps/docs/test/error-match.test.mjs && node -e (check in the plan) && DOCS_DRIFT_PATH=apps/docs/content/troubleshooting make docs-check-drift && DOCS_DRIFT_PATH=apps/docs/generated make docs-check-drift && npm --prefix apps/docs run build && make docs-up && make docs-verify && node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080` | ❌ W0 | ⬜ pending |
| 05-10-T1 | 10 | 3 | DOCS-07, DOCS-08 | T-05-24 | Ledger reasons quote nothing from the journal | ledger check | `node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-10-T2 | 10 | 3 | DOCS-07, DOCS-08 | T-05-24 | The example policy grants one namespace | content gate | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-11-T1 | 11 | 4 | DOCS-07, DOCS-08 | T-05-25, T-05-26 | Ledger reasons quote nothing from the journal | ledger check | `node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-11-T2 | 11 | 4 | DOCS-07, DOCS-08 | T-05-25, T-05-26 | The export step has a warning, owner-only permissions and deletion | content gate | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-12-T1 | 12 | 4 | DOCS-07, DOCS-08 | T-05-27 | Journal scripts are read, never run | ledger check | `node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-12-T2 | 12 | 4 | DOCS-07, DOCS-08 | T-05-27 | Text is written from the code | content gate | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-13-T1 | 13 | 4 | DOCS-07 | T-05-28 | Open findings go to the user, not to the site | ledger check | `node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-13-T2 | 13 | 4 | DOCS-07 | T-05-28 | Statements on keys and passphrases equal the Go constants | unit | `npm --prefix apps/docs ci --ignore-scripts && node --test apps/docs/test/concepts.test.mjs && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-14-T1 | 14 | 5 | DOCS-09 | T-05-29 | Public API is compared with a committed snapshot | unit | `(cd libs/go && GOWORK=off go test ./...) && node -e (check in the plan)` | ❌ W0 | ⬜ pending |
| 05-14-T2 | 14 | 5 | DOCS-09 | T-05-29 | Markup in comments is escaped | unit, drift | `npm --prefix apps/docs ci --ignore-scripts && go -C apps/gaia test ./internal/docgen/... ./tools/... && (cd libs/go && GOWORK=off go test ./...) && DOCS_DRIFT_PATH=apps/docs/content/reference make docs-check-drift && npm --prefix apps/docs run build && … (full command in the plan)` | ❌ W0 | ⬜ pending |
| 05-15-T1 | 15 | 5 | DOCS-08 | T-05-30 | No plain passphrase in a deployment page | unit, content gate | `npm --prefix apps/docs ci --ignore-scripts && node --test apps/docs/test/ansible-rerun.test.mjs apps/docs/test/hero-stack.test.mjs apps/docs/test/shipped-surfaces.test.mjs && npm --prefix apps/docs run build && … (full command in the plan)` | ✅ | ⬜ pending |
| 05-15-T2 | 15 | 5 | DOCS-08 | T-05-30 | Present behaviour only, no findings | unit, content gate | `npm --prefix apps/docs run build && npm --prefix apps/docs test && git diff --exit-code -- README.md documentation && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-16-T1 | 16 | 6 | DOCS-09 | T-05-31 | Locked install without scripts, read-only job | unit, CI | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix libs/js ci --ignore-scripts && npm --prefix libs/js test && npm --prefix libs/js run build && node --test apps/docs/test/ci-workflow.test.mjs && … (full command in the plan)` | ❌ W0 | ⬜ pending |
| 05-16-T2 | 16 | 6 | DOCS-09 | T-05-29 | Only existing symbols are listed | unit, drift | `go -C apps/gaia test ./internal/docgen/... && make docs-check-drift && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ❌ W0 | ⬜ pending |
| 05-17-T1 | 17 | 9 | DOCS-07 | T-05-32 | Advice built on removed methods is dropped | ledger check | `node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-17-T2 | 17 | 9 | DOCS-07 | T-05-32 | No removed method is on the site | content gate, drift | `npm --prefix apps/docs ci --ignore-scripts && DOCS_DRIFT_PATH=apps/docs/content/reference make docs-check-drift && npm --prefix apps/docs run build && npm --prefix apps/docs test && shell check in the plan && … (full command in the plan)` | ✅ | ⬜ pending |
| 05-18-T1 | 18 | 7 | DOCS-07, DOCS-08 | T-05-33 | Ledger reasons quote nothing from the journal | ledger check | `node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-18-T2 | 18 | 7 | DOCS-07, DOCS-08 | T-05-33 | Tools come at pinned versions from official sources | unit | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-19-T1 | 19 | 8 | DOCS-07, DOCS-08 | T-05-34 | A found credential is reported without its value | ledger check | `node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-19-T2 | 19 | 8 | DOCS-07, DOCS-08 | T-05-34 | Secrets are named, never shown | unit | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-20-T1 | 20 | 9 | DOCS-08 | T-05-54 | Dev mode stays marked as unfit for real secrets; the accepted advisories are on the page | unit, content gate | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-20-T2 | 20 | 9 | DOCS-08 | T-05-35 | No grading detail on the site or in agent text | unit | `npm --prefix apps/docs run build && npm --prefix apps/docs test && node --test apps/docs/test/harness-page.test.mjs && git diff --exit-code -- harness && node -e (check in the plan)` | ❌ W0 | ⬜ pending |
| 05-20-T3 | 20 | 9 | DOCS-08 | T-05-35 | The agent index shows Contributing last | unit | `npm --prefix apps/docs run build && npm --prefix apps/docs test && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-21-T1 | 21 | 10 | DOCS-07 | T-05-36, T-05-37 | 100 lines, one per file, with nothing quoted | unit | `L=.planning/phases/05-canonical-source-of-truth/05-JOURNAL-LEDGER.md; W=$(git worktree list --porcelain) && shell check in the plan && diff <(cd "$M/docs" && … (full command in the plan)` | ✅ | ⬜ pending |
| 05-21-T2 | 21 | 10 | DOCS-07 | T-05-36 | No tracked file holds or links journal text | unit | `npm --prefix apps/docs ci --ignore-scripts && node --test apps/docs/test/journal-links.test.mjs && shell check in the plan` | ❌ W0 | ⬜ pending |
| 05-22-T1 | 22 | 11 | DOCS-07 | T-05-40 | The user names a folder outside the repository | manual gate | none: a person decides (blocking) | - | ⬜ pending |
| 05-22-T2 | 22 | 11 | DOCS-07 | T-05-39 | No deletion without the user's approval | manual gate | none: a person decides (blocking) | - | ⬜ pending |
| 05-22-T3 | 22 | 11 | DOCS-07 | T-05-38, T-05-39, T-05-40 | The archive is compared byte for byte before anything is deleted | local script | `npm --prefix apps/docs ci --ignore-scripts && shell check in the plan && LC_ALL=C grep -qE '^Approved .*[0-9a-f]{64}' .planning/phases/05-canonical-source-of-truth/05-JOURNAL-LEDGER.md && … (full command in the plan)` | ✅ | ⬜ pending |
| 05-23-T1 | 23 | 10 | DOCS-08, DOCS-09 | T-05-41 | The host is the user's own | manual gate | none: a person decides (blocking) | - | ⬜ pending |
| 05-23-T2 | 23 | 10 | DOCS-08, DOCS-09 | T-05-41, T-05-42 | The live host serves this build over a valid certificate | integration, unit | `npm --prefix apps/docs ci --ignore-scripts && go -C apps/gaia test ./daemon/... ./cmd/... && DOCS_DRIFT_PATH=apps/docs/content make docs-check-drift && DOCS_DRIFT_PATH=apps/docs/generated make docs-check-drift && npm --prefix apps/docs test && node apps/docs/scripts/check-skill-versions.mjs --base origin/main` | ✅ | ⬜ pending |
| 05-23-T3 | 23 | 10 | DOCS-08, DOCS-09 | T-05-41 | Every pointer leads to a published address | unit | `node --test apps/docs/test/readme-pointers.test.mjs && npm --prefix apps/docs test && shell check in the plan` | ❌ W0 | ⬜ pending |
| 05-24-T1 | 24 | 11 | DOCS-09 | T-05-43 | The install command names the right package | unit | `npm --prefix apps/docs ci --ignore-scripts && node --test apps/docs/test/readme-pointers.test.mjs && (cd libs/go && GOWORK=off go test ./client/...) && shell check in the plan` | ❌ W0 | ⬜ pending |
| 05-24-T2 | 24 | 11 | DOCS-09 | T-05-43 | Pointers lead to published addresses | unit | `npm --prefix apps/docs test && shell check in the plan && (cd libs/js && npm pack --dry-run --ignore-scripts)` | ❌ W0 | ⬜ pending |
| 05-25-T1 | 25 | 12 | DOCS-08 | - | Warnings of the deployment guides are on the site before the cut | unit | `npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs test && shell check in the plan` | ❌ W0 | ⬜ pending |
| 05-25-T2 | 25 | 12 | DOCS-08 | T-05-44, T-05-45, T-05-54 | Frozen harness files do not change; the advisories are on the site before the README is cut | unit | `npm --prefix apps/docs test && bash -n scripts/set-release-pins.sh && shell check in the plan && node -e (check in the plan)` | ❌ W0 | ⬜ pending |
| 05-26-T1 | 26 | 13 | DOCS-07, DOCS-08 | T-05-47 | Release archives name only files that exist | unit | `shell check in the plan && npm --prefix apps/docs ci --ignore-scripts && node -e (check in the plan)` | ✅ | ⬜ pending |
| 05-26-T2 | 26 | 13 | DOCS-07, DOCS-08 | T-05-46 | Both security tables stay, word for word | unit | `node --test apps/docs/test/claude-md.test.mjs apps/docs/test/readme-pointers.test.mjs && shell check in the plan` | ❌ W0 | ⬜ pending |
| 05-26-T3 | 26 | 13 | DOCS-07, DOCS-08 | T-05-46 | No pointer leads nowhere | unit | `go -C apps/gaia test ./cmd/... && npm --prefix apps/docs test && make docs-check-drift && npm --prefix apps/docs run build && make docs-up && make docs-verify && node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080` | ❌ W0 | ⬜ pending |
| 05-27-T1 | 27 | 2 | DOCS-05, DOCS-06 | - | One custom CSS rule, no more | unit | `npm --prefix apps/docs ci --ignore-scripts && node --test apps/docs/test/site-chrome.test.mjs && npm --prefix apps/docs run build` | ❌ W0 | ⬜ pending |
| 05-27-T2 | 27 | 2 | DOCS-05, DOCS-06 | T-05-49 | The page only sets its own current hash again | unit, e2e | `node --test apps/docs/test/site-chrome.test.mjs && npm --prefix apps/docs run build && make docs-up && node apps/docs/scripts/verify-search.mjs http://127.0.0.1:8080` | ❌ W0 | ⬜ pending |
| 05-28-T1 | 28 | 5 | AGENT-07 | T-05-20, T-05-21 | An interface change without a major bump is refused; refs cannot inject options | unit, CI | `npm --prefix apps/docs ci --ignore-scripts && node --test apps/docs/test/skill-versions.test.mjs apps/docs/test/ci-workflow.test.mjs && node apps/docs/scripts/check-skill-versions.mjs --base origin/main` | ❌ W0 | ⬜ pending |
| 05-28-T2 | 28 | 5 | AGENT-07 | T-05-20 | Release edits bump the version | unit | `bash -n scripts/set-release-pins.sh && node --test apps/docs/test/release-pin.test.mjs apps/docs/test/skill-versions.test.mjs` | ✅ | ⬜ pending |
| 05-29-T1 | 29 | 7 | DOCS-05 | T-05-50, T-05-51 | The CLI prints the reviewed fix; a missing row never stops a command | unit | `go -C apps/gaia test ./internal/errorcatalog/... ./cmd/... && go -C apps/gaia vet ./internal/errorcatalog/ ./cmd/ && shell check in the plan` | ✅ | ⬜ pending |
| 05-29-T2 | 29 | 7 | DOCS-05 | T-05-50, T-05-51 | Every hint site names a row that exists, and paths stay quoted | unit, drift | `go -C apps/gaia test ./cmd/... ./tui/... ./internal/errorcatalog/... && go -C apps/gaia vet ./... && DOCS_DRIFT_PATH=apps/docs/content/troubleshooting make docs-check-drift && DOCS_DRIFT_PATH=apps/docs/generated make docs-check-drift && npm --prefix apps/docs ci --ignore-scripts && npm --prefix apps/docs run build && npm --prefix apps/docs test` | ✅ | ⬜ pending |

*Status: ⬜ pending · ✅ green · ❌ red · ⚠️ flaky*

The user's ruling on D-21 (2026-12-29: the base skill gives the `--bundle` option once, the guides link the reference) is what 05-03-T3 checks; no row changed.

### Which plan may write shared output, per wave

A plan's own check must not fail because of another plan in the same wave. Two things are shared, so each wave has at most one plan that uses them.

| Shared thing | Plan by wave |
|--------------|--------------|
| `make docs-generate` and `make docs-check-drift` (generated pages and data) | 05-01 (1), 05-03 (3), 05-05 (4), 05-14 (5), 05-16 (6), 05-29 (7), 05-09 (8), 05-17 (9), 05-23 (10), 05-26 (13) |
| `make docs-up` (container `gaia-docs`, port 8080) | 05-01 (1), 05-27 (2), 05-06 (3), 05-09 (8), 05-26 (13) |

- The drift check compares with the last commit. Commit the generated files first, then run it.
- `DOCS_DRIFT_PATH` limits the check to the folders a plan generates into. The whole of `apps/docs` is checked by 05-16, 05-26, the full suite after each wave, and CI.
- The docs build and its tests read all of `apps/docs`. Run them in the plan's own worktree, which holds no unfinished work of another plan. Without worktrees, run the plans of a wave one after another.

---

## Wave 0 Requirements

"Wave 0" means the test is written with, or before, the task it checks.

- [ ] `apps/docs/test/error-match.test.mjs` and paste fixtures captured from real runs — DOCS-05, DOCS-06
- [ ] `apps/docs/scripts/verify-search.mjs` — DOCS-06
- [ ] `apps/docs/scripts/check-skill-versions.mjs` and its test — AGENT-07
- [ ] `apps/gaia/internal/errorcatalog` tests — DOCS-05
- [ ] README-pointer test — DOCS-08, DOCS-09
- [ ] Fixtures of what a revoked client sees, from Go, Rust and JavaScript — DOCS-05 (D-16, D-22); needs the user's command in 05-09 Task 3
- [ ] CI steps for `libs/js` tests and `cargo test --locked` in `libs/rust` — DOCS-09, D-26

---

## Manual-Only Verifications

| Behavior | Requirement | Why Manual | Test Instructions |
|----------|-------------|------------|-------------------|
| Journal ledger approved before deletion | DOCS-07 (D-09) | The user decides | Review the ledger, then approve |
| Archive folder chosen | DOCS-07 (D-06) | The user names it | Name a folder outside the repo |
| Docs host live before the README cutover | DOCS-08, DOCS-09 (D-01) | User's own infrastructure | Open the host in a browser; it serves the site |
| Search in Firefox and Safari | DOCS-06 | Only Chrome was tested in research | Paste an error message; the right entry comes first |
| Addresses of the new pages confirmed | DOCS-08, DOCS-09 (D-02, D-03, D-10) | They are permanent once published | Read the list in 05-01 Task 1, then confirm or change it |
| New Rust crates confirmed before they are installed | DOCS-09 (D-26) | A name can look right and be the wrong package | Open the three crates.io pages listed in 05-02 Task 1 |
| One client of a scratch daemon revoked | DOCS-05 (D-16, D-22) | The permission rules refuse `gaia clients revoke` to agents unless the user asks for it | Run the one command that 05-09 Task 3 shows, type `yes`, then reply "revoked" |
| Linked row outline in three browsers, light and dark | DOCS-05 | Outlines on table rows are drawn differently by each browser | Open three rows by link; each is outlined all the way round |
| Sidebar in the phone menu | DOCS-08 | Touch scrolling is not covered by a test | Expand every section and open the last entry |

---

## Validation Sign-Off

- [ ] All tasks have `<automated>` verify or Wave 0 dependencies
- [ ] Sampling continuity: no 3 consecutive tasks without automated verify
- [ ] Wave 0 covers all MISSING references
- [ ] No watch-mode flags
- [ ] Feedback latency measured and recorded
- [ ] `nyquist_compliant: true` set in frontmatter

**Approval:** pending
