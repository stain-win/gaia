---
phase: 05-canonical-source-of-truth
plan: 20
subsystem: docs
tags: [docs, nextra, contributing, harness, advisories, llms-txt]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-18 and 05-19: the Contributing section and its path check; 05-04: the image check; 05-28: the skill version check"
provides:
  - "/contributing/docs-site, /contributing/examples, /contributing/core-value-harness"
  - "apps/docs/test/harness-page.test.mjs, the guard over pages, raw skills and the text for agents"
  - "the new site summary in llms.txt and in the default meta description"
affects: [05-21, 05-23, 05-25]

actuals:
  tokens: 45547
  tasks: 3
  commits: 9

commits: 9
plan_head_before: 2a82a366b3f9983166cd23ceebd54ad1a24c73e7
plan_head_after: d1296577ce7fff3907da177fdb66eb4d4c5ebd9e

tech-stack:
  added: []
  patterns:
    - "A test builds the agent text from the sources over empty HTML stand-ins, so it works in CI before the site build"

key-files:
  created:
    - apps/docs/content/contributing/docs-site.md
    - apps/docs/content/contributing/examples.md
    - apps/docs/content/contributing/core-value-harness.md
    - apps/docs/test/harness-page.test.mjs
  modified:
    - apps/docs/content/contributing/index.md
    - apps/docs/content/contributing/_meta.js
    - apps/docs/urls.manifest
    - apps/docs/app/layout.jsx
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/test/llms.test.mjs
    - apps/docs/test/skill.test.mjs

key-decisions:
  - "The README gave no time to look again for next or for the build tools; the page states a condition for each entry"
  - "content/index.mdx keeps its own meta description; only the site default changed, as the plan's action says"
  - "The examples page says that examples/policy-readonly.json grants nothing, instead of repeating its description"
  - "The harness page omits the helper image of the README; the script names it itself when it is missing"

requirements-completed: [DOCS-08]

coverage:
  - id: D1
    description: "Working on the docs site, with what the README held for contributors"
    requirement: DOCS-08
    verification:
      - kind: other
        ref: "plan Task 1 verify command"
        status: pass
    human_judgment: true
    rationale: "The tests check paths, make targets and addresses; whether the prose is right and complete needs a reader"
  - id: D2
    description: "The accepted npm advisories on the site, with locked versions, reasons and when to look again"
    requirement: DOCS-08
    verification:
      - kind: other
        ref: "plan Task 1 verify command (versions against package.json)"
        status: pass
    human_judgment: true
    rationale: "Accepting an advisory is the maintainer's decision, and the list behind it grew since the README was written"
  - id: D3
    description: "The Examples page"
    requirement: DOCS-08
    verification:
      - kind: integration
        ref: "apps/docs/test/pages-order.test.mjs#every make target and path that a page under /contributing names exists"
        status: pass
    human_judgment: true
    rationale: "The statements about what each sample policy grants were read from the policy matcher and the secrets page, not run"
  - id: D4
    description: "The harness overview page and the guard over names that must not reach the site"
    requirement: DOCS-08
    verification:
      - kind: unit
        ref: "node --test apps/docs/test/harness-page.test.mjs"
        status: pass
    human_judgment: false
  - id: D5
    description: "No page tells how a harness run is graded"
    verification:
      - kind: manual_procedural
        ref: "keyword search over content/contributing and the four skills, then reading"
        status: pass
    human_judgment: true
    rationale: "The guard knows six strings only; the list in the UI-SPEC needs a human read"
  - id: D6
    description: "The new summary sentence in llms.txt and in the default meta description"
    requirement: DOCS-08
    verification:
      - kind: unit
        ref: "apps/docs/test/llms.test.mjs and apps/docs/test/site-chrome.test.mjs"
        status: pass
      - kind: other
        ref: "plan Task 3 verify command as written (reads out/index.html)"
        status: fail
    human_judgment: true
    rationale: "The planned command cannot pass: the landing page has its own description. See Issues Encountered"
  - id: D7
    description: "The full sidebar and long commands at desktop and phone width"
    verification:
      - kind: automated_ui
        ref: "throwaway headless Chrome script against make docs-up, 1280x800 and 390x844"
        status: pass
    human_judgment: true
    rationale: "Touch scrolling inside the menu drawer on a real phone was not tried"

duration: 23min
completed: 2026-12-30
status: complete
---

# Phase 05 Plan 20: Contributing completed and the site summary updated Summary

**Three Contributing pages (docs site with the accepted advisories, examples, harness overview behind a guard) and a new site summary in llms.txt and the default meta description. One planned verify command does not pass.**

## Performance

- **Duration:** about 23 min from 20:28:54Z to about 20:52Z; the reading before 20:28:54Z is not counted
- **Completed:** 2026-12-30
- **Tasks:** 3 of 3
- **Files:** 11 changed, plus this summary

## Accomplishments

- Working on the docs site, with the accepted advisories as its last section (D1, D2).
- The Examples page (D3).
- The harness overview page behind a guard, read once against the list of what stays off the site (D4, D5).
- The new summary sentence in `llms.txt` and in the default meta description (D6).
- The full sidebar and the long commands checked at desktop and phone width (D7).

## Task Commits

1. **Task 1:** `02ad0cf` (docs); later corrections `2a600e7` (docs), `6f10bd8` (fix) and `d129657` (fix)
2. **Task 2:** `8e90e77` (test), `a7f0bbd` (feat)
3. **Task 3:** `76532ac` (test), `1bd4602` (feat)

`cbe40e3` is the first version of this summary.

`2a600e7` was committed with one failing docs test, because my command chain did not stop on it. `6f10bd8` fixes it; the suite passes from there.

## TDD

- **Task 2 RED:** `the harness page has its two sections, the warning and the closing sentence` failed on the assertion that the page is published. Classifier: `RED_EVIDENCE_OK`. The three guard tests passed at RED, as expected: no page held a name. **GREEN:** `a7f0bbd`.
- **Task 3 RED:** `importing the module runs no build and exports the summary sentence` failed on the old sentence. Classifier: `RED_EVIDENCE_OK`. The new order test passed at once, because the order was already right. **GREEN:** `1bd4602`.
- **REFACTOR:** none.

## The guard fails on an inserted name

`See check.sh.` was appended to `contributing/building.md`, the test run, and the file restored with `git checkout`. It exited 1 with two failing tests:

```
'apps/docs/content/contributing/building.md:189: check.sh'
'llms-full.txt:7602: check.sh', 'contributing/building.md:186: check.sh'
```

## Where the README content went (for 05-25)

| Heading of `apps/docs/README.md` | Now |
|---|---|
| Gaia docs site (opening text) | docs-site: opening and "What is generated from what" |
| Regenerate, build, preview | "Build and preview" |
| Run locally | "Build and preview" (served site, settings, container, CSP, real host) and "The docs host". Dropped: the settings table as a table, `Vary: Accept` and that negotiation reads only `Accept`, the headers beyond the policy (`X-Content-Type-Options`), why the policy allows inline scripts and no `eval`, the writable `/tmp` |
| Docs host | "The docs host". Dropped: the names of the code that resolves it and that an empty value keeps the compiled default. The release workflow's requirement is on the Releasing page |
| URL scheme | table in "The URL contract". Dropped: the remark that the build variable is never a `GAIA_` name, a naming note with no step that depends on it |
| The URL contract, Adding a page, Moving or removing a page | "The URL contract" and "Add a page". Dropped: the base without a manifest, line numbers in messages |
| Content rules | "Content rules" |
| Runnable guides | "Runnable guides" and "Add a reference integration". Dropped: what the test pages `ansible-rerun` and `nextjs-leak-scan` do; that `gaia-linux` fails and names `--linux-binary` without a Linux binary; that `example/<name>` needs a `compose.gaia.yaml` and is not for `systemd`; why `.mdx` pages cannot run |
| Published client and `libs/` | same heading |
| Merging an intentional break | "Merge an intentional break" |
| Moving a published pin after a release | same heading |
| CI | "What CI checks". Dropped: the wording of the drift annotation, the `ci-<run number>` stamp, the default host in CI, the `client proof` log line |
| Accepted advisories | "Accepted advisories", the last section |

No part stays in the README.

**Advisory entries:** `next@16.1.7`, `zod@4.1.13` and the build tools are on the page; `sharp`, named inside the README's tooling entry, has its own entry.

## Commands on the pages

- **Run:** `make docs-check-drift` (it runs `docs-generate`), `npm ci`, `build`, `test`, `urls:update`, `urls:check-base -- HEAD`, `skills:check-base -- HEAD`, `make docs-up`, `docs-verify` (361 checks, 0 failed), `docs-verify-search` (83 checks, 0 failed), `docs-down`, the error catalog test, `go vet` and `go test` of `examples/go-service`, `run-guide.mjs --list` and `--matrix`, the Go snapshot test without `UPDATE_API_SNAPSHOT`.
- **Read from source, not run:** `npm run dev`, `make docs-site`, `docs-image`, `guide-binary`, `release-pins`, a guide run, the three snapshot updates, `cargo test`, `npm test` of `examples/nextjs`, the `go get` pin move, the two-file `docker compose` line, the `gaia exec` demos, the harness commands. No harness run was started and nothing under `harness/` changed.

## Browser check

At 1280x800 and at 390x844 with the menu open, every section expanded: the sidebar scrolls by itself (3200 and 3160 px of content), its last entry "Core-value harness" is reachable and on top, no title is cut off, and on the six Contributing and five Operations pages the page does not scroll sideways. Long commands and tables scroll inside their blocks. No title had to be shortened.

## Verification

| Check | Result |
|---|---|
| Task 1 `<verify>`, on `6f10bd8` | exit 0; 793 tests, 791 pass, 0 fail, 2 skipped (`pwsh` not on PATH) |
| Build and docs tests on `d129657` (two sentences changed) | exit 0; 791 pass, 0 fail, 2 skipped |
| Task 2 `<verify>` | exit 0 |
| Task 3 `<verify>` as written | **exit 1**: `out/index.html` does not hold the sentence |
| The same with `out/404.html` | exit 0 |
| `make docs-check-drift` | exit 0 |

## Deviations from Plan

**1. [Rule 3 - Blocking] A test outside the plan's files pinned the old summary**
- **Found during:** Task 3
- **Issue:** `apps/docs/test/skill.test.mjs` asserts the last clause of the summary. It is not in the plan's list and is not the extra file I was allowed. Plan 05-17 does not list it.
- **Fix:** one line, the new clause.
- **Committed in:** `76532ac`

**2. [Rule 1 - Bug] Statements that would have been wrong**
- The plan says the guides' listings are checked against the example files. The guides hold no such listing: they download the folder, and the language skills' quotes are what a test compares. The page says that.
- The README says every `next` advisory concerns Server Actions, `use cache`, Image Optimization, middleware or rewrites. Today's list is wider (the development server, script injection). The page states what `npm audit` showed on 2026-12-30.
- My first draft of the examples page said the demos hide values and that two policies grant other services' secrets. Both were wrong and are corrected (`02ad0cf`, `2a600e7`). The warning about the read-only policy also advised a fix that would grant nothing (`d129657`).

## Issues Encountered

- **The Task 3 verify command cannot pass.** `content/index.mdx` has had its own `description` since phase 2, and it overrides the layout default in `out/index.html`. The default, now the new sentence, reaches `404.html`. If the landing page should carry the sentence too, that is a change to `content/index.mdx`.

## Findings outside this plan's files

Not fixed and not added to `deferred-items.md`.

- **Medium:** `examples/policy-readonly.json` grants nothing (`*/production/*` matches no secret). The other two sample policies have rules for other services that grant nothing in general.
- **Medium:** `examples/exec-demo.py` and `.js` print the first 20 characters of a database URL and the first 10 of an API key, which can include a password.
- **Medium:** the accepted `next@16.1.7` now has 37 advisories, some critical. `npm view` shows 16.5.3, which is outside the listed ranges. The maintainer should accept again or upgrade.
- **Links that 05-25 will break:** `content/contributing/releasing.md` line 157 (should point to `/contributing/docs-site#moving-a-published-pin-after-a-release`), `examples/README.md` line 15, `deploy/docker/README.md` line 41, a comment in `scripts/set-release-pins.sh` line 22.
- **Low:** `harness/core-value/README.md` names release tag `v0.0.1-rc.17`; `data/release.yaml` says `v0.0.2`.

## Known Stubs

None.

## Threat Flags

None. No package was added to any manifest.

## User Setup Required

None.

## Next Phase Readiness

- The pages of this plan are published; the client pages and integration guides are 05-17's.
- The order test in `llms.test.mjs` lists the client pages by name, so it fails if 05-17 adds a page under `/reference/clients`.
- `STATE.md`, `ROADMAP.md`, `REQUIREMENTS.md` and `WINDOWS.md` were not touched.
- The container was stopped with `make docs-down`; the image `gaia-docs:local` stays in the Docker cache.
- Not checked: CI on GitHub, the commands on Linux or Node 24, a real phone.

## Self-Check: PASSED

The created files and the task commits exist, and the coverage block parses. The Task 3 verify command still fails as described above.
