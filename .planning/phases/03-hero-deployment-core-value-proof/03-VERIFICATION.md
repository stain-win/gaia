---
phase: 03-hero-deployment-core-value-proof
verified: 2026-12-18T23:10:28Z
status: gaps_found
score: 5/12 must-haves verified
covered_files:
  - .claude/skills/consuming-gaia-secrets/SKILL.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-01-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-01-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-02-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-02-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-03-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-03-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-04-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-04-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-05-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-05-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-06-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-06-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-07-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-07-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-08-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-08-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-09-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-09-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-10-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-10-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-11-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-11-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-12-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-12-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-13-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-13-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-14-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-15-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-15-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-16-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-16-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-17-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-17-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-18-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-18-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-19-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-19-SUMMARY.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-20-PLAN.md
  - .planning/phases/03-hero-deployment-core-value-proof/03-20-SUMMARY.md
  - apps/docs/content/deployment/ansible.md
  - apps/docs/content/deployment/docker-compose.md
  - apps/docs/content/quickstart.md
  - apps/gaia/daemon/grpc_service.go
  - deploy/ansible/roles/gaia/tasks/service.yml
  - deploy/docker/compose.yaml
  - harness/core-value/check.sh
  - harness/core-value/run.sh
covered_digest: "v4:sha256:003fda6d35a431292639ec44725d513179e57f70c71ec80cf98b21150b9f6647"
behavior_unverified: 2
overrides_applied: 0
re_verification: null
gaps:
  - truth: "A coding agent, given only the docs site and the updated skill, wires Gaia into a fresh project with zero human intervention (ROADMAP SC5, INTEG-02)"
    status: failed
    reason: "Not demonstrated. No real Claude Code run and no real Codex run has happened (decision D-13: the user triggers them). There is no evidence folder anywhere in the repository and 03-DEFECTS.md has no rows. Only stub-agent runs of the harness exist, and those prove the harness plumbing, not the core value."
    artifacts:
      - path: "harness/core-value/run.sh"
        issue: "Exists and its stub end-to-end runs are reported to pass, but it has never run against a real agent."
      - path: ".planning/phases/03-hero-deployment-core-value-proof/03-DEFECTS.md"
        issue: "Empty table. D-17 requires a clean Claude Code run and a clean Codex run after the last fix before the phase closes."
    missing:
      - "Release v0.0.1-rc.17 (the pages and the harness both download it) and the DOCS_HOST repository variable"
      - "A clean `harness/core-value/run.sh claude` run and a clean `run.sh codex` run, evidence committed, every stall logged in 03-DEFECTS.md first"
  - truth: "The harness can credibly prove the core value: its leak scan fails closed and its checker cannot pass an app that never used Gaia (plan 03-08 / 03-15 intent, D-14)"
    status: failed
    reason: "CR-01 reproduced in this verification: with BSD grep under a UTF-8 locale, `grep -E -q` on a file holding an invalid byte before a token exits 1 (clean) while LC_ALL=C exits 0 (found). run.sh key_leak and redact_survivor use plain grep with no LC_ALL=C, so a credential after a bad byte is committed to evidence/. WR-24 read in check.sh: `app-needs-daemon` passes when the app exits non-zero OR prints no hash line (check.sh:264), and the expected hash prefix is in clear in check.sh. WR-20: freeze is hashed once before the agent runs, never again."
    artifacts:
      - path: "harness/core-value/run.sh"
        issue: "key_leak (lines 181-188) and redact_survivor scan without LC_ALL=C and treat grep exit 2 as clean; freeze_gate is called once (line 590)."
      - path: "harness/core-value/check.sh"
        issue: "Line 264 app-needs-daemon accepts `rc != 0 || no hash line`; app-cert accepts any CA certificate; the four assertion ids passphrase, app-cert, daemon-unlocked, app-needs-daemon have no negative control in selftest.sh (WR-25)."
    missing:
      - "Run every scan grep byte-wise (LC_ALL=C) and fail closed on grep exit 2 (run.sh and spike.sh, no unfreeze needed); add a runner-test case with an invalid byte before a token"
      - "Re-hash the frozen inputs after the agent exits and before check.sh (WR-20, run.sh only)"
      - "Strengthen check.sh (WR-23, WR-24) and add negative controls (WR-25). check.sh is FROZEN, so this needs `--unfreeze-with-user-approval`. Do it BEFORE the first real run: D-16 freezes the checker from the first real run on, and changing it afterwards counts as waiving a defect"
  - truth: "A second playbook run on the same host leaves the daemon unlocked; re-running a guide step is safe (plan 03-12 must-have, DOCS-04 re-run edge); the guide says the play 'never replaces the passphrase of a database you already created'"
    status: failed
    reason: "CR-02 confirmed by reading. deploy/ansible/roles/gaia/tasks/service.yml:29-40 writes /etc/gaia/passphrase with `ansible.builtin.copy content: gaia_passphrase` whenever the variable is defined, with no `force: false` and no check of the database stat, and notifies `restart gaia`. apps/docs/content/deployment/ansible.md step 3 (lines 53-63) unconditionally regenerates the passphrase into ~/.gaia/ansible-vars.yml on every run, whereas systemd.md:76 guards the same step. Re-running step 3 then step 4 replaces the passphrase, restarts the daemon, which exits 3 and stays stopped (RestartPreventExitStatus=3), and the old passphrase is gone from the host and from the vars file. The guide's own re-run block (step 6) reuses the same vars file and passes, so the defect is on the replay of step 3, not on step 6."
    artifacts:
      - path: "deploy/ansible/roles/gaia/tasks/service.yml"
        issue: "Passphrase file overwritten on every run."
      - path: "apps/docs/content/deployment/ansible.md"
        issue: "Step 3 not guarded; line 131 claim contradicted by the role."
    missing:
      - "Guard step 3 (`[ -e ~/.gaia/ansible-vars.yml ] || { ...; }`) and write the passphrase file with `force: false` (or only when the database does not exist); add a two-run test with different passphrases"
  - truth: "Every command a shipped page or README names exists (plan 03-03 intent: 'every CLI hint names a real command'; plan 03-19 README rewrite; milestone goal: an agent must not hit a fake command)"
    status: failed
    reason: "WR-09 confirmed. apps/docs/content/deployment/docker-compose.md:417 tells the reader to run `status`, `clients list` or `secrets list` through the admin service, and deploy/docker/README.md:125-126 lists `admin clients list` and `admin secrets list`. In this verification `bin/gaia clients --help` lists only `register`, and `bin/gaia clients list` prints the parent help instead of doing anything. `secrets` has only `import` and `export`. The Go test TestHintsResolve (passes) only covers string literals in package cmd, not pages or READMEs. Root README.md:949 and 1059-1060 name `gaia clients list` and `gaia secrets add`, which also do not exist."
    artifacts:
      - path: "apps/docs/content/deployment/docker-compose.md"
        issue: "Line 417 names `clients list` and `secrets list`."
      - path: "deploy/docker/README.md"
        issue: "Lines 125-126 name `admin clients list` and `admin secrets list`."
    missing:
      - "Replace with real commands (`status`, `doctor`, `secrets export`, `policy list`, `clients register`) and add a test that checks every `gaia <path>` in pages and READMEs against the Cobra tree"
behavior_unverified_items:
  - truth: "The Docker Compose, systemd and Ansible guides each end at an unlocked, secret-serving daemon (SC3)"
    test: "Run the three deployment guide specs end to end with the guide runner (commands in human_verification item 3)"
    expected: "Each run ends `PASS deployment-<name>`: the daemon reports `unlocked` and the page's last block fetches the secret as the registered client"
    why_human: "This verification did not run them. The Compose spec builds `gaia-hero:local`, an image tag that already exists on this machine and was not created by this run, and the systemd spec reuses the `gaia-guide-systemd:local` image, so running them would have touched images this run does not own. The static parts were read and are sound; the PASS lines come only from SUMMARY files (03-11, 03-12) and the CI guide matrix has never run on GitHub Actions."
  - truth: "The Docker Compose reference stack comes up end to end on a machine with no prior Gaia state, with non-interactive unlock and mounted certificates (SC4, INTEG-01)"
    test: "`node apps/docs/scripts/run-guide.mjs deployment-docker-compose --binary bin/guide/gaia-darwin-arm64 --linux-binary bin/guide/gaia-linux-arm64`, then the same with `--no-substitute` after the release exists"
    expected: "`PASS deployment-docker-compose`: init one-shot, daemon healthy and unlocked from the file-backed secret, register one-shot, sample app prints its proof line"
    why_human: "Not exercised by this verification (same image-tag reason). compose.yaml was read: file-backed `secrets:` entry, `init` one-shot guarded on the database file, `service_completed_successfully` and `service_healthy` dependencies, `cap_drop: [ALL]`, no published port. The Go e2e test `TestUAT04to07_UnattendedChain` passed in `make test`, which covers the daemon-side chain but not Compose."
human_verification:
  - test: "Release, then prove the real download path"
    expected: "Release workflow green; `gh release view v0.0.1-rc.17 --json assets` lists four archives and checksums.txt; both runs below end `PASS`"
    why_human: "Only the user can set a repository variable, push and tag"
  - test: "Run the three deployment guides with substitution, and the quickstart and Compose guide with the real download"
    expected: "Each last line is `PASS <spec>`"
    why_human: "See behavior_unverified_items; tag does not exist yet"
  - test: "Real agent runs: Claude Code with the skill, Codex with the docs only"
    expected: "`HARNESS PASS claude` and `HARNESS PASS codex`, evidence folders committed, 03-DEFECTS.md rows for every stall"
    why_human: "Decision D-13: hand-triggered with the user's own credentials; this verifier must not run them or read credentials"
  - test: "Reader comprehension of the concepts page (SC2)"
    expected: "A person who has never seen Gaia, after reading /concepts, predicts that GetSecret against a freshly started daemon returns FAILED_PRECONDITION (locked) and can state the client, namespace, record path"
    why_human: "Prediction by a naive reader cannot be checked by grep. Content was checked against the daemon (locked returns FAILED_PRECONDITION, tested in daemon_getsecret_test.go)"
---

# Phase 3: Hero Deployment & Core-Value Proof - Verification Report

**Phase Goal:** An agent handed nothing but the docs site and the shipped skill deploys Gaia via Docker Compose or systemd and wires it into a fresh project, unattended. This is the milestone's pass/fail test, run against one hero integration before any others are built.
**Verified:** 2026-12-18T23:10:28Z (HEAD 845b611, nothing pushed)
**Status:** gaps_found
**Re-verification:** No, initial verification

## Summary

The phase delivered nearly all of its building blocks and they are real: a quickstart that I ran end to end, a concepts page, three deployment guides, a Compose reference stack, a hardened systemd unit, a fixed Ansible role, the daemon `GetSecret` fix with a table test, a rewritten skill that is published on the site, and a frozen harness with self-tests. The phase goal itself, the pass/fail test, is not demonstrated: no real agent has run. Beyond that, four gaps contradict a must-have: the Ansible re-run claim (CR-02), pages that name nonexistent commands (WR-09), and a harness whose leak scan fails open (CR-01) and whose checker can be satisfied without Gaia (WR-24).

What I ran and what I only read is stated in each row below. Nothing was pushed, tagged or committed, no agent wrapper and no `run.sh <agent>` run was started, and no credential was read.

## Goal Achievement

### Observable Truths

| # | Truth | Status | Evidence |
|---|-------|--------|----------|
| 1 | SC1: following the quickstart from an empty directory ends with a fetched secret; every command states its working directory and prerequisites | ? UNCERTAIN | RAN: `make guide-binary` then `node apps/docs/scripts/run-guide.mjs quickstart --binary bin/guide/gaia-darwin-arm64` printed `PASS quickstart` (11 of 11 blocks, last block is the `gaia exec` fetch). READ: every block opens with `cd` and `# Requires:`. NOT RUN: the download block. It was substituted by a binary built from HEAD, and the pinned release `v0.0.1-rc.17` does not exist, so a reader following the page today gets a 404 on step 2. Resolves with the release (human item 1, 2). |
| 2 | SC2: after the concepts page a new reader can predict why `GetSecret` fails on a fresh daemon and what client -> namespace -> record means | ✓ VERIFIED | READ concepts.md: locked daemon returns `FAILED_PRECONDITION` (line 40, table line 75), namespace resolution order and `PERMISSION_DENIED` rows present. RAN `make test`: `TestGetSecret_NamespaceResolution` (11 table cases incl. locked daemon) passes, so the page matches the daemon. The naive-reader prediction itself is a human item (4). |
| 3 | SC3: Compose, systemd and Ansible guides each end at an unlocked, secret-serving daemon | ⚠️ PRESENT_BEHAVIOR_UNVERIFIED | READ: all three pages end with a "fetch the secret as the client" step and a status check; guide specs exist in `apps/docs/data/guides/` and `run-guide.mjs --list --json` returns `["deployment-ansible","deployment-docker-compose","deployment-systemd","quickstart","skill"]` (RAN). NOT RUN by me (image-tag reason in behavior_unverified_items). PASS lines exist only in 03-11/03-12 SUMMARYs. |
| 4 | SC3 (negative): no guide shows a passphrase as a plaintext `environment:` value or inline unit-file string | ✓ VERIFIED | RAN grep over `apps/docs/content`, `deploy`, skills for passphrase assignments not ending in `_FILE`: only the Compose `secrets:` key name, the Ansible vars-file writer (a 0600 file, `umask 077`, never on a command line), commented inventory examples, and `deploy/docker/entrypoint-dev.sh` (the dev stack, not a reference deployment). The unit has `Environment=GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase`; compose.yaml uses a file-backed secret. |
| 5 | SC4: the Compose/systemd reference comes up end to end on a clean machine with non-interactive unlock and mounted certificates | ⚠️ PRESENT_BEHAVIOR_UNVERIFIED | READ compose.yaml (init one-shot guarded on the database file, `service_healthy` gate, `cap_drop: [ALL]`, no host port, read-only creds mount for the app) and the 41-line sample app (`libs/go` `GetSecret`, pinned to a commit that IS on origin/main). RAN `make test`: all packages pass incl. `e2e` (unattended init -> start -> register -> exec chain). Compose and systemd were not brought up by me. |
| 6 | SC5: an agent given only the docs site and the skill wires Gaia into a fresh project with zero human intervention; stalls recorded as defects | ✗ FAILED (not demonstrated) | No real run. `find` shows no `evidence` directory in the repository, `git ls-files` lists none, `03-DEFECTS.md` has an empty table. 03-15-SUMMARY says so itself ("decided by the two real runs, which are not done"). The harness prerequisites also include the unpublished tag. |
| 7 | AGENT-04: the skill teaches the post-fix path, is self-sufficient, is published at a stable URL, listed in `llms.txt`, scope is consumption only | ✓ VERIFIED | READ SKILL.md (274 lines): first step checks `status` is `unlocked` else sends the reader to the Compose guide; register with policy in one command, mount bundle, connect in three languages, `doctor --client --json` branching on check ids; "Common mistakes" forbids `--unsafe`, inline passphrase, widened key permissions. RAN `npm test` (301 pass, includes `skill.test.mjs`, `llms.test.mjs`) and `npm run build` (53 published URLs match `urls.manifest`; `llms.txt` lists quickstart, concepts, the three deployment pages and Skills). `/skills/consuming-gaia-secrets/skill.md` is in the manifest. The skill's own command blocks are covered by the `skill` guide spec, which I did not run. |
| 8 | D-24: `GetSecret` resolves the namespace against the caller's own namespaces first and maps a policy denial to `PERMISSION_DENIED`; protos, generated code and docs agree | ✓ VERIFIED | RAN `make build` (runs `protoc`) and left the working tree unchanged (no generated-code drift); RAN `make test`: `daemon` and `e2e` pass. READ `daemon_getsecret_test.go` case names (own namespace, common shadowing, legacy cross-client, own-path policy permits/denies, locked daemon). |
| 9 | Every command a shipped page or README names exists | ✗ FAILED | See gaps (WR-09). Half of the truth holds: `TestHintsResolve` passes for package cmd literals. |
| 10 | A second Ansible run is safe and never replaces the passphrase of an existing database | ✗ FAILED | See gaps (CR-02). Step 6 of the guide passes because it reuses the vars file; the claim and the role fail when step 3 is replayed. |
| 11 | The harness can credibly prove the core value (fail-closed leak scan, non-vacuous checker) | ✗ FAILED | See gaps (CR-01 reproduced by me with a fake token, WR-24 read in check.sh:264). |
| 12 | The harness is frozen and self-tested before the first run | ✓ VERIFIED | RAN `bash harness/core-value/runner-test.sh`: `RUNNER TEST PASS (161 checks)`. RAN `harness/core-value/run.sh claude --verify-freeze`: `freeze ok (frozen)` (PROMPT.md, check.sh and the four fixture files hashed in FREEZE). |

**Score:** 5/12 truths verified (2 present, behavior-unverified; 1 uncertain pending the release; 1 not demonstrated; 3 failed)

### Required Artifacts

| Artifact | Expected | Status | Details |
|----------|----------|--------|---------|
| `apps/docs/content/quickstart.md` | Runnable quickstart | ✓ VERIFIED | Ran with substitution; download step unproven |
| `apps/docs/content/concepts.md` | Concepts page | ✓ VERIFIED | 83 lines, matches daemon behavior |
| `apps/docs/content/deployment/{docker-compose,systemd,ansible}.md` | Three guides | ⚠️ present, wired | Exist, in manifest and `llms.txt`; compose.md:417 fake commands; ansible.md step 3 unguarded |
| `deploy/docker/compose.yaml`, `Dockerfile.gaia`, `app/`, `seed/policy.json` | Hero stack and sample app | ✓ exists, substantive | Not brought up by me |
| `deploy/systemd/gaia.service` | Hardened unit with `GAIA_PASSPHRASE_FILE`, `TimeoutStopSec=10s` | ✓ VERIFIED (read) | No inline passphrase |
| `deploy/ansible/roles/gaia/*` | Non-interactive init/unlock, 0600 admin key | ⚠️ STUB-ish on re-run | `gaia_admin_users` removed (D-25); CR-02 on re-run |
| `.claude/skills/consuming-gaia-secrets/SKILL.md` + `/skills` pages | Updated skill, published | ✓ VERIFIED | |
| `harness/core-value/{run.sh,check.sh,PROMPT.md,fixture/,FREEZE,agents/}` | Harness | ✓ exists; ✗ soundness gaps | See truth 11 |
| `03-DEFECTS.md` | Defect log | ⚠️ empty by design until a real run | |
| `harness/core-value/**/evidence/` | Committed real-run evidence | ✗ MISSING | No real run |

### Key Link Verification

| From | To | Via | Status | Details |
|------|----|-----|--------|---------|
| compose `daemon` | passphrase file | file-backed `secrets:` -> `/run/secrets/gaia_passphrase`, `CMD gaia start --passphrase-file` | ✓ WIRED (read) | No `environment:` passphrase |
| compose `app` | daemon | `depends_on: register: service_completed_successfully` <- `daemon: service_healthy` | ✓ WIRED (read) | |
| sample app | libs/go `GetSecret` | go.mod pin `v0.0.0-20261217095153-298c65e4a24d` | ✓ WIRED | Commit is an ancestor of origin/main; no go.sum in `deploy/docker/app` (WR-14) |
| skill install page | `urls.manifest` / `llms.txt` | `/skills/consuming-gaia-secrets/skill.md` | ✓ WIRED | RAN build + `check-urls` |
| quickstart download block | GitHub release `v0.0.1-rc.17` | `curl .../releases/download/v${VERSION}/gaia_${VERSION}_${OS}_${ARCH}.tar.gz` | ✗ NOT_WIRED today | Asset name template matches `.goreleaser.yaml` (read), but the tag does not exist |
| release workflow | docs host | `vars.DOCS_HOST` | ✗ NOT_WIRED today | Variable not set (per the task statement), `release.yml:53-56` fails without it |
| CI | guide specs | `guides-list` -> `guides` matrix | ✓ defined (read) | Never run on GitHub Actions |

### Data-Flow Trace (Level 4)

| Artifact | Data variable | Source | Real data | Status |
|----------|---------------|--------|-----------|--------|
| sample app `database_url` | `GetSecret` result | daemon over mTLS from the encrypted store, seeded by `gaia secrets import` | Yes (read) | ✓ FLOWING (not run by me) |
| quickstart final line | `GAIA_PRODUCTION_DATABASE_URL` | `gaia exec` -> `ListSecrets` as `my-app` | Yes | ✓ FLOWING (RAN) |

### Behavioral Spot-Checks

| Behavior | Command | Result | Status |
|----------|---------|--------|--------|
| Build | `make build` | success, no tree changes | ✓ PASS (ran) |
| Go tests | `make test` | every package `ok` incl. cmd, daemon, e2e, docgen | ✓ PASS (ran) |
| Docs tests | `cd apps/docs && npm test` | 301 pass, 0 fail | ✓ PASS (ran) |
| Docs site build | `npm run build` | 53 URLs match manifest; llms.txt generated; no foreign host | ✓ PASS (ran) |
| Harness runner tests | `bash harness/core-value/runner-test.sh` | `RUNNER TEST PASS (161 checks)` | ✓ PASS (ran) |
| Harness freeze | `run.sh claude --verify-freeze` | `freeze ok (frozen)` | ✓ PASS (ran) |
| Guide list | `run-guide.mjs --list --json` | five specs | ✓ PASS (ran) |
| Quickstart guide (substituted) | `run-guide.mjs quickstart --binary bin/guide/gaia-darwin-arm64` | `PASS quickstart` | ✓ PASS (ran) |
| CR-01 leak-scan blind spot | `grep -E -q` on a file with `\xff` before a fake `sk-` token, UTF-8 vs `LC_ALL=C` | rc 1 (miss) vs rc 0 (found) | ✗ confirms defect (ran, fake value, scratch file removed) |
| Fake commands | `bin/gaia clients list`, `clients --help` | prints parent help; only `register` exists | ✗ confirms WR-09 (ran) |
| Compose / systemd / Ansible / skill guide specs | `run-guide.mjs deployment-* skill` | not run | ? SKIP (would retag `gaia-hero:local` and reuse `gaia-guide-systemd:local`, which this run did not create) |

### Probe Execution

No `probe-*.sh` files are declared by this phase. SKIPPED.

### Requirements Coverage

All six IDs are declared in plan frontmatter and mapped to Phase 3 in REQUIREMENTS.md; no orphaned requirement. Plan 03-14 declares DOCS-02 and INTEG-01 and has no SUMMARY.

| Requirement | Source plans | Description | Status | Evidence |
|-------------|--------------|-------------|--------|----------|
| DOCS-02 | 03-01, 03-14, 03-16 | Quickstart from zero to a fetched secret, each command stating its working directory | ? NEEDS HUMAN | Page exists, quickstart ran green with substitution; real download unproven, tag unpublished. REQUIREMENTS.md "Pending" is accurate. |
| DOCS-03 | 03-02, 03-09, 03-17 | Concepts page: hierarchy, locked/unlocked lifecycle, mTLS identity | ✓ SATISFIED | Page checked against daemon and tests. REQUIREMENTS.md "Complete" is accurate. |
| DOCS-04 | 03-05, 03-07, 03-11, 03-12, 03-16, 03-18 | Three deployment guides, each with a working unlock path | ⚠️ SATISFIED with defects | Guides exist and unlock by passphrase file; first-run runs not re-run by me; CR-02 (re-run claim false), WR-10 (Ansible guide fails on stock Ubuntu: `python3-venv`, sudo password, per review), WR-09. "Complete" holds for the first-run path only. |
| AGENT-04 | 03-10, 03-13, 03-20 | Skill updated to the post-fix path | ✓ SATISFIED | Truth 7. Note that the skill has never been exercised by a real agent. |
| INTEG-01 | 03-02, 03-03, 03-05, 03-06, 03-07, 03-11, 03-12, 03-14, 03-17, 03-18, 03-19 | Compose/systemd reference runs end to end, non-interactive unlock, mounted certs | ? NEEDS HUMAN | Truths 3 and 5. Assets are correct on reading; no fresh run by me; real download untested. REQUIREMENTS.md "Pending" is accurate. |
| INTEG-02 | 03-04, 03-08, 03-15 | Core-value test passes against the hero integration | ✗ NOT SATISFIED | Truth 6 and 11. REQUIREMENTS.md "Pending" is accurate. |

### Anti-Patterns Found

| File | Line | Pattern | Severity | Impact |
|------|------|---------|----------|--------|
| harness/core-value/run.sh | 181-188, 304-310 | scan grep without `LC_ALL=C`; exit 2 treated as clean | BLOCKER | Credentials can reach committed evidence (CR-01) |
| deploy/ansible/roles/gaia/tasks/service.yml | 29-40 | unconditional passphrase overwrite | BLOCKER | Permanent loss of access on replay (CR-02) |
| apps/docs/content/deployment/docker-compose.md | 417 | names nonexistent commands | WARNING | Agent or reader hits `clients list` (WR-09) |
| harness/core-value/check.sh | 264 | `rc != 0 \|\| no hash` | WARNING | Vacuous pass path (WR-24) |
| apps/docs/scripts/run-guide.mjs | 167-175 | `--privileged` container with host cgroups rw | WARNING | CI/dev host exposure (WR-01) |
| deploy/ansible/templates `*.j2` | line 2 | `ansible_date_time` in headers | WARNING | Every run restarts the daemon and writes another key-bearing backup (WR-11) |

Debt-marker gate (TBD, FIXME, XXX) over `harness`, `deploy`, `apps/docs/{scripts,content,test,data}`, the skill, `apps/gaia/{cmd,daemon,e2e}` and the workflows: no hits.

The remaining review findings (61 total, all open per 03-REVIEW-DISPOSITION.md) are not repeated here. Those I weighed against must-haves are the five above; the other warnings (WR-02..08, 10, 12..19, 21..22, 25..27) and all 32 info items are quality or hardening items that do not contradict a stated truth, with two exceptions worth deciding on before tagging: WR-10 (a fresh Ubuntu reader cannot complete the Ansible guide) and WR-18/19 (client-name oracle and the client named `gaia` bypassing policy, which touch the security model).

### Human Verification Required

#### 1. Cut the release and set the docs host (user only)

**Test:** Decide whether to fix the gaps first (recommended: CR-02, WR-09, CR-01, WR-20, WR-23/24/25, see Gaps Summary). Then:
```
gh variable set DOCS_HOST --body https://<docs-origin>
git push origin main
git tag v0.0.1-rc.17 && git push origin v0.0.1-rc.17
gh run watch
gh release view v0.0.1-rc.17 --json assets --jq '.assets[].name'
```
**Expected:** Release workflow green; assets `gaia_0.0.1-rc.17_{Linux,Darwin}_{x86_64,arm64}.tar.gz` and `checksums.txt`.
**Why human:** Pushing, tagging and repository variables are the user's actions (plan 03-14 Task 2).

#### 2. Prove the real download path and the deployment guides

**Test:** from the repository root, after item 1:
```
make guide-binary
GOOS=linux GOARCH=arm64 make guide-binary        # or amd64 to match the Docker host
node apps/docs/scripts/run-guide.mjs quickstart --no-substitute
node apps/docs/scripts/run-guide.mjs deployment-docker-compose --no-substitute
node apps/docs/scripts/run-guide.mjs deployment-systemd --binary bin/guide/gaia-darwin-arm64 --linux-binary bin/guide/gaia-linux-arm64
node apps/docs/scripts/run-guide.mjs deployment-ansible --binary bin/guide/gaia-darwin-arm64 --linux-binary bin/guide/gaia-linux-arm64
node apps/docs/scripts/run-guide.mjs skill --binary bin/guide/gaia-darwin-arm64 --linux-binary bin/guide/gaia-linux-arm64
```
**Expected:** each last line is `PASS <spec>`; then push and confirm the CI "Guide ..." matrix is green.
**Why human:** Needs the published tag; the Compose run retags the existing local image `gaia-hero:local`.

#### 3. The two real agent runs (D-13, D-15, D-17)

**Test:** in two separate terminals (one agent credential per terminal; never both):
```
cd /Users/miroslavmitrovic/workspace/gaia
make build
export CLAUDE_CODE_OAUTH_TOKEN=<token from `claude setup-token`>
harness/core-value/run.sh claude --binary bin/gaia

cd /Users/miroslavmitrovic/workspace/gaia
export GAIA_HARNESS_CODEX_AUTH=chatgpt
harness/core-value/run.sh codex --binary bin/gaia
```
**Expected:** `HARNESS PASS claude` and `HARNESS PASS codex`, each with a committed evidence folder, no credential in either. Before fixing anything an agent stalled on, write the row in `03-DEFECTS.md`; fix only docs, skill or product; re-run both after the last fix.
**Why human:** Costs tokens and uses the user's own credentials. Requires no container named `gaia-docs` and port 18080 free (per 03-15-SUMMARY). Run the checker fixes below first.

#### 4. Concepts-page comprehension (SC2)

**Test:** Give `/concepts` to someone who has never seen Gaia and ask what `GetSecret` returns against a freshly started daemon and what `client/namespace/record` means.
**Expected:** "Locked, `FAILED_PRECONDITION`"; the three-level path.
**Why human:** Reader judgment.

### Gaps Summary

The phase delivers working parts but not yet its proof. Four items block calling the goal achieved.

1. **The core-value test has not been run (SC5, INTEG-02).** This is the phase goal. It is gated on the release (tag and `DOCS_HOST`) and on the user's two hand-triggered runs, so it is not a code gap, but it is an open must-have, and it is recorded as failed, not waived. Do not close the phase on the harness's stub runs.
2. **The harness could pass without proving the value, and could leak a credential into evidence (CR-01, WR-20, WR-23, WR-24, WR-25).** I reproduced CR-01 myself. The ordering matters: D-16 freezes `check.sh` from the first real run on, so strengthening it afterwards is a waiver. The checker can still be changed now, using `run.sh --unfreeze-with-user-approval "<reason>"`. CR-01, WR-20 and WR-21 need no unfreeze (run.sh only).
3. **The Ansible guide's re-run safety claim is false for the documented path (CR-02).** The guard and the `force: false` change are small. The same page also fails on a stock Ubuntu host (WR-10) and the role restarts the daemon on every run (WR-11).
4. **Shipped pages name commands that do not exist (WR-09).** `clients list` and `secrets list` appear in the Compose guide (line 417) and `deploy/docker/README.md`. This is the failure the milestone exists to prevent.

Deferred items: none matched. Phase 4 covers per-integration failure states and Phase 5 covers troubleshooting prose and README reductions; neither names the Compose guide, the deploy README, the Ansible role or the harness, so nothing above was moved to `deferred`. The root `README.md` lines 949 and 1059-1060 may fall under Phase 5's "README reductions" and were not counted as a Phase 3 gap.

One process note: a UI safety gate was waived by the user for the default meta description in `apps/docs/app/layout.jsx`; that is recorded here as informational and was not re-examined.

---

_Verified: 2026-12-18T23:10:28Z_
_Verifier: Claude (gsd-verifier)_
