---
phase: 04-language-reference-integrations
plan: 13
subsystem: docs
tags: [agent-skills, curl, release-pins, verify-site, security, docs]

requires:
  - phase: 04-language-reference-integrations
    provides: the three integration guides and examples, the four skills and their one list, the release-pin script, the docs README sections from plan 04
provides:
  - one command that installs all four skills, checked against the built docs image without running anything the server sends
  - "`make release-pins` moves every example download from main to the release tag"
  - links to the integrations from the hero guide, the overview, llms.txt and examples/
  - three todos for what Phase 4 found and did not fix
affects: [release, docs-site, phase-04-verification]

actuals:
  tokens: 93078
  tasks: 3
  commits: 6

commits: 6
plan_head_before: d069fc811d0eaa5b31ae353291649ef9d2926b40
plan_head_after: 5d1fae662b9871b4d8bb231fbcaf2d9a757dcd2b

tech-stack:
  added: []
  patterns:
    - a check against a server compares what it serves with what the checkout expects, and never runs it
    - a release rewrite checks every target first and changes nothing if they disagree

key-files:
  created:
    - examples/README.md
    - apps/docs/test/verify-site.test.mjs
    - .planning/todos/pending/doctor-misses-open-service-key.md
    - .planning/todos/pending/rust-client-tonic-upgrade.md
    - .planning/todos/pending/bump-client-pins-after-release.md
  modified:
    - apps/docs/content/skills/index.md
    - apps/docs/scripts/verify-site.mjs
    - apps/docs/scripts/lib/skills.mjs
    - apps/docs/test/skill.test.mjs
    - apps/docs/test/release-pin.test.mjs
    - scripts/set-release-pins.sh
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/app/layout.jsx
    - apps/docs/test/llms.test.mjs
    - apps/docs/content/deployment/docker-compose.md
    - apps/docs/content/integrations/go.md
    - apps/docs/content/index.mdx
    - apps/docs/README.md

key-decisions:
  - "verify-site never runs served text: the served install block must equal the command built from the skill list, and curl then runs without a shell with arguments from the same list"
  - "release-pins refuses a mix of refs, a stray ref, a download without REF= or no download at all, and then changes nothing"
  - "The guides and skills kept their wording: 'To use another branch or tag, change the REF line' is true before and after the switch"
  - "Committed pages stay on REF=main; release v0.0.2 holds no examples"

requirements-completed: [AGENT-05, INTEG-07]

coverage:
  - id: D1
    description: "One command on the skills index installs the base skill and the three language skills; against the built docs image it writes four files identical to the served and committed ones, and stops at the first missing URL"
    requirement: AGENT-05
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-20: the index page installs every listed skill with one command, in the list order"
        status: pass
      - kind: e2e
        ref: "make docs-up && make docs-verify (verify-site: 296 checks, 0 failed; one PASS for the install, one per missing URL)"
        status: pass
      - kind: manual_procedural
        ref: "before the security fix, docs-verify against a page without --fail-early: three of the four missing-URL checks FAIL with exit 0, the last passes, as expected. Since the fix such a page fails the equality check"
        status: pass
    human_judgment: false
  - id: D2
    description: "The site check runs nothing a served page states"
    verification:
      - kind: integration
        ref: "apps/docs/test/verify-site.test.mjs (five hostile pages and the correct one)"
        status: pass
    human_judgment: false
  - id: D3
    description: "make release-pins moves every example download to the release tag, in guides and skills, and leaves examples/ and client versions alone"
    requirement: INTEG-07
    verification:
      - kind: unit
        ref: "apps/docs/test/release-pin.test.mjs"
        status: pass
      - kind: manual_procedural
        ref: "make release-pins VERSION=0.0.3 on a scratch clone, then docs build and npm test (603 of 603, the download test with both archive shapes included)"
        status: pass
    human_judgment: false
  - id: D4
    description: "The integrations are linked from the hero guide, the overview page, the llms.txt summary and examples/README.md"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#the summary sentence names the new sections and still ends with the troubleshooting clause"
        status: pass
    human_judgment: true
    rationale: "The tests check the summary sentence and that the site builds; whether a reader finds the integrations is a reading judgment"
  - id: D5
    description: "The docs README describes runnable guides as they are now, and three todos record what was found and not fixed"
    verification: []
    human_judgment: true
    rationale: "Prose that no test reads"
  - id: D6
    description: "No page or skill says a lost certificate can never be issued again under the same name; the two that did now say that gaia clients register cannot write it again"
    verification:
      - kind: other
        ref: "git grep -i 'cannot be issued again' over content, skills, examples and the docs README: no match"
        status: pass
    human_judgment: true
    rationale: "Whether the narrowed sentence is right is a wording judgment"

duration: 22min
completed: 2026-12-28
status: complete
---

# Phase 4 Plan 13: Skill install, release refs and links Summary

**One `curl` command now installs all four Gaia skills and is checked against the built docs image without running anything the server sends, `make release-pins` moves every example download to the release tag, and the integrations are linked from each entry point.**

## Performance

- **Duration:** about 22 min
- **Started:** 2026-12-28T14:47:11Z
- **Completed:** 2026-12-28T15:09Z
- **Tasks:** 3 of 3, plus one security fix and two orchestrator additions
- **Files modified:** 18

## Accomplishments

- One install command for four skills on `/skills`, with checks on the served site for the install and for each URL missing
- The site check no longer runs served text (security finding, fixed and tested)
- `make release-pins` moves `REF=` in guides and skills, or names what disagrees and changes nothing
- Integrations linked from the Compose guide, the overview, `llms.txt` and a new `examples/README.md`
- Runnable guides section completed, and three todos written
- The too-broad lost-certificate sentence narrowed on two pages

## Task Commits

1. **Task 1: one command installs all four skills** - `b38d4b1` (feat)
2. **Security fix to Task 1** - `ce4029b` (fix)
3. **Task 2: release-pin refs** - `2ea7424` (test), `9d7dcd4` (feat)
4. **Task 3: links, README, todos** - `7da4904` (docs)
5. **Lost-certificate wording** - `5d1fae6` (docs)

## Task 2 RED evidence

- Command: `node --test --test-reporter=tap apps/docs/test/release-pin.test.mjs` against the unchanged script: 16 tests, 10 pass, 6 fail.
- Target: "release-pins moves every example download from main to the tag, and on to the next tag"; expected `REF=v1.2.3`, got `REF=main`. `check tdd-red-evidence`: `RED_EVIDENCE_OK`.
- Assessment: the target ran and failed on its assertion about the refs, because the script did not rewrite them. The other five failures are the remaining behaviour cases.

## Task 3 verification results

| Command | As written | How it passed |
| --- | --- | --- |
| 1: build, docs tests, `urls:check-base` | build and tests exit 0 (603 of 603); `urls:check-base` exits 2 (usage: needs a git ref) | with `-- main` and `-- origin/main`: exit 0, 61 URLs, none removed |
| 2: `make test`, generate, drift, matrix | `make test` and `make docs-generate` fail to set up under the main checkout's `go.work` | with `GOWORK=off`: every step exit 0, no generated file changed |
| 3: `playground` search | exit 0 | |

After the last commit: `make docs-verify` 296 checks, 0 failed; `make docs-check-drift` exit 0. The docs container and its network were removed after each run.

## Security finding and fix

**Finding** (automated security review of `b38d4b1`, relayed by the orchestrator): `verify-site.mjs` took the `sh` block from the served `/skills.md` and ran it with `bash -c`. Whoever controlled the server at the given URL could run any command on the machine checking it. The check that each skill URL appeared in the block did not stop extra commands. The plan asked for exactly this ("run it with `bash`"), and its threat model did not cover it.

**Fix** (`ce4029b`):
- No text from a response is executed. The served block must be strictly equal to the command built from `SKILLS` in this checkout; if it differs, the check fails and runs nothing.
- `curl` runs without a shell (`spawnSync('curl', args)`), with arguments built from the same list and the base URL, in a new temporary folder, with a timeout and only `PATH` and `HOME`.
- The files written must be exactly the expected ones, and are still compared with the served and committed skills.
- `skill.test.mjs` ties the committed block on the index page, the command string and the argument list together.

**Tests, failing first:** `verify-site.test.mjs` serves a page with a command appended (on its own line and with `&&`), an extra `-o` pair, a changed `-o` path and a changed URL. Against the committed code all five created the marker file (by running a command, or by curl writing to the added path). After the fix each fails the check, curl is never started and no marker appears; the correct page passes.

**Elsewhere:** nothing else added in this plan runs served text. `verify-site` runs no download block; the guide runner and the download tests read blocks from committed files on disk.

## Decisions Made

See `key-decisions` in the frontmatter.

## Deviations from Plan

### Auto-fixed issues

**1. [Rule 1 - Security] The site check ran served text**
- See "Security finding and fix". The plan's "run it with `bash`" was replaced; `apps/docs/scripts/lib/skills.mjs` and a new `apps/docs/test/verify-site.test.mjs` are outside the plan's file list.
- **Committed in:** `ce4029b`

**2. [Rule 3 - Blocking] The site summary is pinned in two more files**
- `llms.test.mjs` holds the summary byte for byte and `app/layout.jsx` repeats it. Both changed with `build-agent-surface.mjs`.
- **Committed in:** `7da4904`

**3. [Rule 3 - Blocking] Two verify commands do not run as written here**
- `urls:check-base` needs a ref (CI passes `origin/$BASE_REF`); `make test` and `make docs-generate` need `GOWORK=off` in a worktree. No file changed for either.

**4. [Rule 2] More refusals in the release script than the plan listed**
- It also names a download block without a `REF=` line, and checks everything before the first edit, so a refusal leaves release.yaml and the inventories untouched.
- **Committed in:** `9d7dcd4`

### Orchestrator additions

- **Lost certificate:** `docker-compose.md` and `integrations/go.md` narrowed to `gaia clients register` (`5d1fae6`). The Rust and Next.js guides already had that wording; the base skill states the revoke-and-register remedy, not impossibility, and was left. The offline certificate command is not presented as a fix.
- **Revocation:** the one new sentence that says what it does (docs README, `clients-revoke`) says it closes the client API only and that a name in `tls.admin_common_names` keeps admin access.

### Not changed

The six guide and skill files listed for Task 2 needed no edit (see `key-decisions`).

**Total deviations:** 4 auto-fixed (1 security, 2 blocking, 1 robustness).

## Issues Encountered

- **A consequence of the ref rule:** once the pages say `REF=<tag>`, a reference added later must use the same ref, and that tag does not hold it, so its download fails for a reader until the next release. Noted in the docs README under "Adding a reference".
- Local runs used Node 26.7.0 and bash 3.2; CI uses Node 24 on Linux. The changed release script has not run with GNU awk or sed; the first CI run of the docs tests will be the first time.
- The served-site install check has run with this Mac's `curl` only.
- No guide spec was run: the plan asks only for the matrix to load, and no `sh` block of a guide changed. `clients-revoke` waits for CI.
- The acceptance line about `git status` in the main checkout could not be checked: the isolated worktree refuses git commands there.
- CI has not run on GitHub for this phase.

## Threat Flags

| Flag | File | Description |
|------|------|-------------|
| threat_flag: command-execution | apps/docs/scripts/verify-site.mjs | Served text run by `bash` (tampering by the server under check, high). Found after `b38d4b1`, not in the plan's register; mitigated in `ce4029b` and tested by `verify-site.test.mjs` |

T-04-50 (partly installed set) and T-04-51 (install over an unsafe channel) hold: `--fail-early` is tested with each URL missing, and the published URLs are HTTPS. T-04-52: mixed refs fail the docs tests and the release script.

## Known Stubs

None.

## Deferred Issues

One item added to `deferred-items.md` (a stale comment in `client-waiver.yaml`). Already there and not repeated: the Rust client hides the cause of TLS errors (also referenced by the `tonic` todo), the JavaScript client reports a damaged CA as a deadline, the runner leaves a sandbox when interrupted, and guide runs share one image tag.

## For the user

**Delete by hand, when you no longer want them** (from plan 04-11; untouched):
- `/Users/miroslavmitrovic/workspace/gaia/playground/.DS_Store`
- `/Users/miroslavmitrovic/workspace/gaia/playground/web/.DS_Store`
- `/Users/miroslavmitrovic/workspace/gaia/playground/web/node_modules`
- `/Users/miroslavmitrovic/workspace/gaia/playground/web/.next`
- `/Users/miroslavmitrovic/workspace/gaia/playground/web/next-env.d.ts`

**After the push:**
- All `Guide ...` jobs green on Linux, the `(local libs)` ones included. This settles assumption A2 and is the first real run of `clients-revoke`.
- The `docs-site` job green, install checks included.

**D-23, informational, by hand** (costs tokens, needs an API key; not started): for each of Go, Rust/Actix and Next.js, one headless Claude Code run in an empty project next to a running hero stack, with the four skills installed by the command on `/skills` and the task "add a service that reads database_url from Gaia". Record whether the language skill loaded and whether the service fetched its secret. No Codex run and no freeze. Two things to set up first:
- The skills download the examples from `main` of the public repository, so this branch has to be merged and pushed there.
- `docs.gaia.dev` is not hosted. Run `DOCS_HOST=http://127.0.0.1:8080 make docs-up` and copy the command from `http://127.0.0.1:8080/skills.md`.

**At the next release:**
- `make release-pins VERSION=x.y.z` in the commit you tag, and push the commit and the tag together: the pages point at the tag from that commit on.
- The release publishes the npm and crates packages (`libs/` changed). Afterwards, follow `.planning/todos/pending/bump-client-pins-after-release.md`.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

Phase 4's last plan is done. What remains is phase verification, the first CI run and the hand runs above.

---
*Phase: 04-language-reference-integrations*
*Completed: 2026-12-28*

## Self-Check: PASSED

The created files exist, the six commits are ancestors of HEAD, and the coverage block parses.
