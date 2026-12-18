---
phase: 03-hero-deployment-core-value-proof
plan: 13
subsystem: docs
tags: [nextra, llms-txt, claude-skill, url-manifest, node-test]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-01 URL set (D-23) and guide runner; 03-10 rewritten consuming-gaia-secrets skill; 03-12 last guide spec"
provides:
  - "Raw skill file published at /skills/consuming-gaia-secrets/skill.md, byte for byte from the committed SKILL.md"
  - "RAW_URLS in check-urls.mjs: published non-page URLs held to the append-only manifest"
  - "/skills and /skills/consuming-gaia-secrets pages with the one-line install command"
  - "llms.txt line for the raw skill and an updated summary sentence"
  - "shipped-surfaces.test.mjs: every shipped gaia command resolves to a CLI reference page; no --unsafe, gaia dev or GAIA_PASSPHRASE="
affects: [03-20 docs host rewrite and docs container, 03-14 release flip, 03-15 harness freeze]

plan_head_before: 5ea7df21759bf2ca6b90ae73bd48d913af424cc6
plan_head_after: 8e25081b30abab47d5523099857a3ebb48812508

actuals:
  tokens: 10400
  tasks: 3
  commits: 5

tech-stack:
  added: []
  patterns:
    - "Published non-page URLs are listed in RAW_URLS and pass through the same manifest, reserved-prefix and append-only rules as pages"
    - "Surface scanning by exact-phrase prose allowlist (mirrors hintAllowlist in apps/gaia/cmd/hints_test.go)"

key-files:
  created:
    - apps/docs/content/skills/index.md
    - apps/docs/content/skills/consuming-gaia-secrets.md
    - apps/docs/test/skill.test.mjs
    - apps/docs/test/shipped-surfaces.test.mjs
  modified:
    - apps/docs/scripts/check-urls.mjs
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/content/_meta.js
    - apps/docs/reserved-prefixes.txt
    - apps/docs/urls.manifest
    - apps/docs/app/layout.jsx
    - apps/docs/test/llms.test.mjs
    - apps/docs/test/urls.test.mjs

key-decisions:
  - "RAW_URLS joins the reserved-prefix check as well as the manifest rules, so the raw URL is red until /skills is un-reserved, as the plan describes"
  - "A missing skill file fails buildAgentSurface instead of shipping a site that cannot install it"
  - "gaiaCommands also reads `docker compose run --rm admin <command>`, because the Compose admin service's entry point is gaia and nearly every guide command uses that form"
  - "Prose that reads like a command (`gaia binary at`) is allowlisted by exact phrase, never by word"

patterns-established:
  - "New published URL that is not a page: add it to RAW_URLS, run npm run urls:update"

requirements-completed: [AGENT-04]

coverage:
  - id: D1
    description: "The skill is published at /skills/consuming-gaia-secrets/skill.md, byte-identical to the committed SKILL.md, frontmatter first, listed in llms.txt and held by urls.manifest"
    requirement: AGENT-04
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-21: the build writes the skill file byte-identical to its raw URL path, frontmatter first"
        status: pass
      - kind: integration
        ref: "npm --prefix apps/docs run build, then cmp out/skills/consuming-gaia-secrets/skill.md .claude/skills/consuming-gaia-secrets/SKILL.md"
        status: pass
    human_judgment: false
  - id: D2
    description: "checkUrls and urls:update treat the raw skill URL as a published URL; a manifest without it fails"
    requirement: AGENT-04
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-23: checkUrls names the raw skill URL when the manifest lacks it, and is clean with it"
        status: pass
    human_judgment: false
  - id: D3
    description: "/skills and /skills/consuming-gaia-secrets pages with a one-line install command that writes .claude/skills/consuming-gaia-secrets/SKILL.md"
    requirement: AGENT-04
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-21: the skills page installs the skill to exactly the path Claude Code reads, from the raw URL"
        status: pass
    human_judgment: false
  - id: D4
    description: "The skill's absolute links are all on the default docs host and each maps to a manifest URL"
    requirement: AGENT-04
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#D-22: every absolute URL in the skill is on the default docs host and maps to a manifest URL"
        status: pass
    human_judgment: false
  - id: D5
    description: "Every gaia command in guide blocks, the skill, the Compose file and the unit files resolves to a CLI reference page, and none of those surfaces shows --unsafe, gaia dev or an inline passphrase"
    verification:
      - kind: unit
        ref: "apps/docs/test/shipped-surfaces.test.mjs#every gaia command a shipped surface names is a page of the generated CLI reference"
        status: pass
      - kind: unit
        ref: "apps/docs/test/shipped-surfaces.test.mjs#no shipped surface shows --unsafe, gaia dev or an inline passphrase"
        status: pass
    human_judgment: false
  - id: D6
    description: "The install command works against the real public host once the site is deployed"
    verification: []
    human_judgment: true
    rationale: "docs.gaia.dev does not serve the site yet; the command is checked only against the built output. Plan 20 and the release flip exercise it end to end."

duration: "~40min (not timed at start)"
completed: 2026-12-18
status: complete
---

# Phase 03 Plan 13: Skill publication and shipped-surface gate Summary

**The consuming-gaia-secrets skill is published at a manifest-held raw URL with a one-line install command and an llms.txt entry, and a static test keeps every shipped `gaia` command real and every shipped surface free of `--unsafe`, `gaia dev` and inline passphrases.**

## Performance

- **Duration:** about 40 min (start time was not recorded)
- **Completed:** 2026-12-18T21:30Z
- **Tasks:** 3
- **Files modified:** 12 (4 created, 8 modified)

## Accomplishments

- `check-urls.mjs` exports `RAW_URLS = ['/skills/consuming-gaia-secrets/skill.md']`. `checkUrls` requires it in the manifest (rule 2), accepts it as a published URL (rule 1) and applies the reserved-prefix check to it; `writeManifest` appends it with the pages.
- `buildAgentSurface` takes `skillFile` (default: the committed SKILL.md two levels above the app), copies it byte for byte to `out/skills/consuming-gaia-secrets/skill.md`, fails the build when the file is missing, and adds one line to the Skills section of `llms.txt`: "Agent skill: install into .claude/skills/consuming-gaia-secrets/SKILL.md". `SUMMARY` now names the quickstart, concepts, the Docker Compose, systemd and Ansible guides and the agent skill, and still ends with the troubleshooting clause.
- `/skills` and `/skills/consuming-gaia-secrets` are published (nav entry after Deployment, `/skills` un-reserved). The page carries the install command, a link to the raw file and a "What it teaches" list that follows the skill's sections.
- `skill.test.mjs` (12 tests) pins the raw emission, the manifest contract, the summary sentence, the skill's frontmatter, the D-22 link rule and the install command. `shipped-surfaces.test.mjs` (5 tests) pins command resolution and the forbidden patterns across 5 guide specs, the skill, `deploy/docker/compose.yaml`, `deploy/systemd/gaia.service` and the Ansible unit template.
- Full docs suite: 292 pass, 0 fail. `npm --prefix apps/docs run build` passes (53 URLs match the manifest; no other host in the built output). `urls:check-base 5ea7df2` passes: exactly `/skills`, `/skills/consuming-gaia-secrets` and `/skills/consuming-gaia-secrets/skill.md` were added, all in the D-23 set of 03-01-SUMMARY.md.

## Task Commits

1. **Task 1: raw skill emission and manifest hold** (TDD) - RED `2c479d6` (test), GREEN `a9ea37d` (feat)
2. **Task 2: skills pages, published** - `e9345fc` (feat)
3. **Task 3: shipped-surfaces gate** (TDD) - RED `7ebb998` (test), GREEN `8e25081` (feat)

**Plan metadata:** the commit that adds this file (docs: complete plan)

`commits: 5` counts the production commits measured from `plan_head_before` to `plan_head_after`; the SUMMARY commit follows it.

## TDD

- **RED, Task 1:** `skill.test.mjs` (8 fixture tests) failed on the missing `RAW_URLS` export and the ignored `skillFile` option. `gsd_run check tdd-red-evidence` returned `RED_EVIDENCE_OK` (target test "D-21: the build writes the skill file byte-identical...", TypeError reading `RAW_URLS[0]` of undefined, a planned-behaviour failure, not a load error: the file imports the modules by namespace so a missing symbol fails inside the test). Semantic assessment: the target executed and failed for the intended reason.
- **RED, Task 3:** the committed RED has stub `gaiaCommands` and `unresolved` that return nothing; 3 of 5 tests fail on their assertions and `RED_EVIDENCE_OK` was returned. Two tests pass at RED by design (the forbidden-pattern scan and its self-test): the shipped surfaces were already clean.
- **GREEN:** both tasks pass their targets; no REFACTOR commit was needed.

## Files Created/Modified

- `apps/docs/scripts/check-urls.mjs` - `RAW_URLS`; raw URLs in rules 1 and 2, the reserved-prefix check and `writeManifest`
- `apps/docs/scripts/build-agent-surface.mjs` - `skillFile` option, raw copy, llms.txt line, new `SUMMARY`
- `apps/docs/content/skills/index.md`, `apps/docs/content/skills/consuming-gaia-secrets.md` - the two pages
- `apps/docs/content/_meta.js`, `apps/docs/reserved-prefixes.txt`, `apps/docs/urls.manifest` - navigation, un-reservation, three new URLs
- `apps/docs/app/layout.jsx` - metadata description literal, kept equal to `SUMMARY` (site-chrome test)
- `apps/docs/test/skill.test.mjs`, `apps/docs/test/shipped-surfaces.test.mjs` - new
- `apps/docs/test/llms.test.mjs`, `apps/docs/test/urls.test.mjs` - existing fixtures carry a skill file and the raw URL

## Decisions Made

- A missing skill file is a build error, not a skipped step, so no build can publish a site that cannot install its skill (T-03-35).
- The raw URL goes through the reserved-prefix check like a page, which is what makes the build red until the plan un-reserves `/skills`.
- `gaiaCommands` reads the Compose `admin` form in addition to the four invocations the plan lists; without it the scan would miss most guide commands.
- Prose allowlist by exact phrase: `gaia binary at` and `gaia binary and nothing else` (comments in `compose.yaml` and the Compose guide).

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] `app/layout.jsx` description literal and two existing test files had to follow the new `SUMMARY`/raw URL**
- **Found during:** Task 1 (running the llms, urls and site-chrome tests together)
- **Issue:** `site-chrome.test.mjs` requires the layout's `metadata.description` to equal `SUMMARY`; `llms.test.mjs` and `urls.test.mjs` fixtures knew neither the skill file nor the raw URL, so 33 existing tests failed once the contract changed.
- **Fix:** Updated the layout literal; gave the llms fixture a skill file and excluded the raw `.md` from the page-order assertion; added `RAW_URLS` to the urls fixture manifest and dropped `/skills` from its reserved list.
- **Files modified:** `apps/docs/app/layout.jsx`, `apps/docs/test/llms.test.mjs`, `apps/docs/test/urls.test.mjs` (none in the plan's `files_modified`)
- **Verification:** `npm --prefix apps/docs test` 292 pass, 0 fail
- **Committed in:** `a9ea37d`

**2. [Rule 1 - Bug] Two prose phrases read as commands**
- **Found during:** Task 3 first full run
- **Issue:** "the Linux gaia binary at bin/gaia" in `compose.yaml` and the Compose guide parsed as `gaia binary at`.
- **Fix:** Exact-phrase allowlist with reasons, as `hints_test.go` does. No shipped surface held a fake command or a forbidden pattern, so no other plan's surface changed.
- **Files modified:** `apps/docs/test/shipped-surfaces.test.mjs`
- **Committed in:** `8e25081`

---

**Total deviations:** 2 auto-fixed (1 blocking, 1 bug)
**Impact on plan:** Both necessary to keep the existing suite green; no scope creep.

## Issues Encountered

- The Docs container image cannot build until Plan 20: `Dockerfile.docs` does not copy SKILL.md, which `buildAgentSurface` now reads (the plan's flagged assumption). Not built here; CI builds with npm.
- The test-file TDD RED for Task 3 uses stubs because the helper lives in the test file; this keeps the plan's "fixtures first" order.

## Known Stubs

None.

## Threat Flags

None. The new published surface (one static file) is the one T-03-35 covers; it is the committed file byte for byte, and its URL is append-only in the manifest.

## User Setup Required

None.

## Next Phase Readiness

- Plan 20 applies one docs-host value to every output, including the install command in the skills page and the raw skill's links, and adds SKILL.md to the docs container build.
- The install command targets `https://docs.gaia.dev`, which does not serve the site yet.

## Self-Check: PASSED

- Created files exist: `apps/docs/content/skills/index.md`, `apps/docs/content/skills/consuming-gaia-secrets.md`, `apps/docs/test/skill.test.mjs`, `apps/docs/test/shipped-surfaces.test.mjs` (FOUND)
- Commits `2c479d6`, `a9ea37d`, `e9345fc`, `7ebb998`, `8e25081` are ancestors of HEAD (FOUND)
- Acceptance criteria re-run: `RAW_URLS` count 8, `consuming-gaia-secrets agent skill` 1, `skillFile` 5, `^/skills$` in reserved-prefixes 0, `skills: 'Skills'` 1, `gaiaCommands` 7; task verify commands pass.
