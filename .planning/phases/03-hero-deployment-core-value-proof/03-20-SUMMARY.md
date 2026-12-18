---
phase: 03-hero-deployment-core-value-proof
plan: 20
subsystem: docs
tags: [docs, nextra, remark, docker, agent-surface, docs-host]
requires:
  - phase: 03-13
    provides: raw skill emission, RAW_URLS, the skills page and its install command
provides:
  - rewriteDefaultHost and remarkDocsHost (one docs-host value in every build output)
  - docs container image that builds the raw skill
  - verify-site checks for the raw skill, the skills page and the install command
affects: [03-14, 03-15, core-value harness]
tech-stack:
  added: []
  patterns: ["build-time host rewrite as a remark plugin plus a text rewrite, both from one module"]
key-files:
  created:
    - apps/docs/scripts/lib/docs-host-rewrite.mjs
    - apps/docs/test/docs-host.test.mjs
  modified:
    - apps/docs/next.config.mjs
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/scripts/verify-site.mjs
    - deploy/docker/Dockerfile.docs
    - deploy/docker/Dockerfile.docs.dockerignore
key-decisions:
  - "The rewrite matches the exact default origin only; a following `.` or `:` counts only when it ends a sentence, so `https://docs.gaia.dev.evil.test`, `:8443` and `@evil` stay untouched"
  - "remarkDocsHost also rewrites the vfile source, because nextra embeds the raw MDX as `sourceCode` in the page payload and that copy carried the default host"
  - "buildAgentSurface takes an optional defaultHost and otherwise reads generated/site.json; a docs tree without that file is not rewritten"
requirements-completed: [AGENT-04]
status: complete
duration: 40 min
completed: 2026-12-18
actuals:
  tokens: 14000
  tasks: 2
  commits: 3
plan_head_before: 4615853c9444c7069708c22661b244af5388442d
plan_head_after: bf68c8ea7f9ff1d76c9f69b392a8b8019b611335
---

# Phase 3 Plan 20: One docs host in every output, skill in the docs container Summary

**A docs build for any host (for example `http://127.0.0.1:8080`) now gives agents that host in the HTML pages, `.md` siblings, `llms.txt`, `llms-full.txt` and the raw skill, and the docs container builds and serves the skill.**

## Accomplishments

- `apps/docs/scripts/lib/docs-host-rewrite.mjs`: `rewriteDefaultHost(text, { from, to })` and the `remarkDocsHost` plugin.
- `next.config.mjs` passes the plugin through `nextra({ mdxOptions: { remarkPlugins } })`; `build-agent-surface.mjs` rewrites every `.md` sibling, `llms-full.txt` and the raw skill. With the default host the raw skill is still copied byte for byte.
- `Dockerfile.docs` copies `.claude/skills/consuming-gaia-secrets/SKILL.md` to the path the build resolves; the dockerignore allow-list gains exactly that line (a test holds the allow-list to `apps/docs` plus that file).
- `verify-site.mjs` checks the raw skill (200, `text/markdown`, frontmatter fence, `name: consuming-gaia-secrets`), the skill page as HTML, and the `.md` sibling's `curl -fsSL <host>/skills/...` command.

## TDD

- RED (`5619d0f`): `docs-host.test.mjs` with a no-op stub module so the tests load. Four of seven failed on their planned assertions (boundary rewrite, regex-as-text, remark tree, build on another host). `gsd_run check tdd-red-evidence` returned `RED_EVIDENCE_OK` (TAP, target test failed). Semantic assessment: the target ran and failed on the planned `deepEqual` because the stub returns its input; no load, syntax or fixture fault. Tests that pass on the stub (lookalikes untouched, identity when equal, default-host raw copy) pin behavior the real rewrite must keep.
- GREEN (`f9ddf1c`): the module and both wirings. A later test (`sourceCode` rewrite) was added and failed first, then passed after the one-line fix, inside the same commit.
- REFACTOR: none.
- Task 2 is not TDD; its allow-list test was added in its commit.

## Verification

- Task 1 command: exit 0 (20 tests, foreign-host build, default-host rebuild). With `DOCS_HOST=https://example.test` no file in `apps/docs/out` contains the default host (checked with `grep -rl`).
- Task 2 command (project `gaia-docs-verify-<pid>`, port 18089, `DOCS_HOST=http://127.0.0.1:18089`): `verify-site: 243 checks, 0 failed`; the container was removed with `down`.
- `npm --prefix apps/docs test`: 301 pass, 0 fail.

## Deviations from Plan

**1. [Rule 1 - Bug] verify-site treated the raw skill URL as a page**
- **Found during:** Task 2, first docs-verify run (3 of 245 checks failed).
- **Issue:** Plan 13 added `/skills/consuming-gaia-secrets/skill.md` to `urls.manifest`, but `verify-site.mjs` walked every manifest line as an HTML page with a `.md` twin, and compared llms.txt paths with `.md` stripped, so the raw URL failed three checks.
- **Fix:** manifest URLs in `RAW_URLS` are excluded from the page walk and counted in the llms.txt path comparison as the raw URL itself.
- **Files modified:** apps/docs/scripts/verify-site.mjs
- **Commit:** bf68c8e

**2. [Rule 2 - Missing critical functionality] page payload carried the default host**
- **Found during:** Task 1, after the first foreign-host build.
- **Issue:** the HTML showed the build host, but nextra embeds the raw MDX source (`sourceCode`) in the page and RSC payload files, so `docs.gaia.dev` survived there.
- **Fix:** `remarkDocsHost` also rewrites the vfile text before nextra exports it. Afterwards the whole `out/` tree is free of the default host.
- **Files modified:** apps/docs/scripts/lib/docs-host-rewrite.mjs (and its test)
- **Commit:** f9ddf1c

Otherwise the plan ran as written. The added dockerignore test sits in Task 2's commit, in the test file Task 1 declared.

## Notes for later plans

- `deploy/docker/docker-compose.docs.yml` fixes `container_name: gaia-docs` and `image: gaia-docs:local`. A separate Compose project name and port keep a developer's running container alive (verified: no `gaia-docs` container existed before or after), but a run while one is up would fail on the name clash, and every build retags `gaia-docs:local`. I did not change the Compose file (outside this plan's files); making both values overridable is a small follow-up.
- The Plan 07 hand-off is met: the install command and the raw skill's links follow `DOCS_HOST`.

## Known Stubs

None.

## Threat Flags

None. T-03-36 and T-03-47 are mitigated as planned (exact-origin match with lookalike tests; allow-list gains one file, test-gated).

## Self-Check: PASSED

- FOUND: apps/docs/scripts/lib/docs-host-rewrite.mjs, apps/docs/test/docs-host.test.mjs
- FOUND commits: 5619d0f, f9ddf1c, bf68c8e
