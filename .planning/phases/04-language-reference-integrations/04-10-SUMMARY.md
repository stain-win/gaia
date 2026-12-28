---
phase: 04-language-reference-integrations
plan: 10
subsystem: docs
tags: [agent-skill, go, mtls, guide-runner, docs-image, llms-txt]

requires:
  - phase: 04-04
    provides: "client proof and --local-libs swap for a spec with a client key"
  - phase: 04-05
    provides: "examples/go-service and the Go integration guide"
  - phase: 04-07
    provides: "the base skill writes compose.my-service.yaml and names each failure"
provides:
  - "apps/docs/scripts/lib/skills.mjs: the one ordered list of shipped skills"
  - "apps/docs/scripts/lib/skill-excerpts.mjs: listings must be excerpts of the example; no base-skill steps"
  - "skill consuming-gaia-secrets-go, its page, raw URL and run spec skill-go"
affects: [04-12, 04-13, "any change to examples/go-service or its go.mod pin"]

actuals:
  tokens: 77410
  basis: touched
  tasks: 2
  commits: 6
commits: 6
plan_head_before: 36329e782373acf8061fc42f740ac2f4941ee64c
plan_head_after: 712e43c14d94d8052f2b9d08367ad50ca6f6e689

tech-stack:
  added: []
  patterns:
    - "A skill is one list entry; URLs, llms.txt lines, image lines and site checks derive from the list"
    - "A code fence in a language skill carries file=examples/<folder>/<path> and is compared with that file"

key-files:
  created:
    - .claude/skills/consuming-gaia-secrets-go/SKILL.md
    - apps/docs/scripts/lib/skills.mjs
    - apps/docs/scripts/lib/skill-excerpts.mjs
    - apps/docs/test/skill-excerpts.test.mjs
    - apps/docs/content/skills/consuming-gaia-secrets-go.md
    - apps/docs/content/skills/_meta.js
    - apps/docs/data/guides/skill-go.yaml
  modified:
    - apps/docs/scripts/build-agent-surface.mjs
    - apps/docs/scripts/check-urls.mjs
    - apps/docs/scripts/verify-site.mjs
    - apps/docs/test/skill.test.mjs
    - apps/docs/test/llms.test.mjs
    - apps/docs/test/docs-host.test.mjs
    - apps/docs/test/shipped-surfaces.test.mjs
    - apps/docs/content/skills/index.md
    - apps/docs/urls.manifest
    - deploy/docker/Dockerfile.docs
    - deploy/docker/Dockerfile.docs.dockerignore

key-decisions:
  - "The skill calls its service with wget 127.0.0.1:8080/ (no scheme), so it holds no URL other than docs pages and the download archive"
  - "The base-step rule reads shell blocks and inline code, not code listings, because the example's own error messages name gaia clients register"
  - "The skill warns to ask before the locked-daemon blocks on a deployment others use, since locking refuses every client"
  - "A language skill's download block must equal its guide's, apart from the target folder"

requirements-completed: [AGENT-05]

coverage:
  - id: D1
    description: "Publishing is driven by one ordered list; a duplicate, a missing file or an unlisted skill folder fails the build"
    requirement: "AGENT-05"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill.test.mjs#a duplicate name, a listed skill without a file and an unlisted skill directory each fail"
        status: pass
      - kind: other
        ref: "cmp of llms.txt, llms-full.txt, Caddyfile and the base raw skill before and after 4ebbf7f"
        status: pass
    human_judgment: false
  - id: D2
    description: "The docs image gets exactly the listed skill files from .claude/"
    requirement: "AGENT-05"
    verification:
      - kind: unit
        ref: "apps/docs/test/docs-host.test.mjs#the image check rejects one more path under .claude/, a broad copy and a missing skill line"
        status: pass
      - kind: integration
        ref: "docker build of Dockerfile.docs, then verify-site.mjs on 127.0.0.1:8081 (268 checks, 0 failed)"
        status: pass
    human_judgment: false
  - id: D3
    description: "consuming-gaia-secrets-go takes the base skill's state to a Go service that answers from my-service, and recovers from a locked daemon"
    requirement: "AGENT-05"
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs skill-go (published client, 32/32 blocks, PASS skill-go)"
        status: pass
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs skill-go --local-libs (PASS skill-go)"
        status: pass
    human_judgment: false
  - id: D4
    description: "Every listing in a language skill is a contiguous excerpt of its example, and the skill repeats no base-skill step"
    requirement: "AGENT-05"
    verification:
      - kind: unit
        ref: "apps/docs/test/skill-excerpts.test.mjs"
        status: pass
    human_judgment: false
  - id: D5
    description: "An agent asked to wire a Go service loads this skill and succeeds with it"
    requirement: "AGENT-05"
    verification: []
    human_judgment: true
    rationale: "Whether the right skill loads for a task cannot be tested here; D-23 covers it with one hand-started run at phase verification"

duration: 10min
completed: 2026-12-28
status: complete
---

# Phase 4 Plan 10: Skill list and the Go skill Summary

**The docs now publish skills from one ordered list, and a second skill, `consuming-gaia-secrets-go`, builds the Go reference on top of the base skill with its commands run end to end and its listings tied to `examples/go-service`.**

## Performance

- **Duration:** about 10 min from the baseline build
- **Started:** 2026-12-28T13:33:17Z
- **Completed:** 2026-12-28T13:43:03Z
- **Tasks:** 2
- **Files changed:** 18

## Accomplishments

- One list (`lib/skills.mjs`) replaces the four places that named one skill. The built `llms.txt`, `llms-full.txt`, Caddyfile and base raw skill were byte-identical before and after that change.
- The Go skill is published at `/skills/consuming-gaia-secrets-go` and `.../skill.md`, listed in `llms.txt` after the base skill. It is 229 lines against the base skill's 334.
- `skill-go` passes with the published client (57 s, images partly cached) and with `--local-libs` (27 s).
- A changed example or a hand-edited listing fails the docs tests.

## Task Commits

1. **Task 1: Drive publishing from one ordered list** - `7467f3f` (test), `4ebbf7f` (feat)
2. **Task 2: The Go skill** - `f66ca83` (test), `3553518` (feat)

**Also:** `852288a` (this summary), `712e43c` (test: the revocation and weakening checks now read every listed skill, which Task 1 asked for)

## TDD Evidence

- RED 1: 11 of 34 tests failed; target "a duplicate name, a listed skill without a file and an unlisted skill directory each fail" (`0 !== 1`), verdict `RED_EVIDENCE_OK`.
- RED 2: 6 of 34 tests failed; target "a changed character, two joined parts, ... each fail", verdict `RED_EVIDENCE_OK`.
- Both RED runs used an uncommitted empty stub of the module under test, so the failures were assertions. At the RED commits themselves the module is absent and the import fails.
- One case in my own excerpt test was wrong (it kept a tab the listing form removes); it is corrected in `3553518`.

## Decisions Made

See `key-decisions` above.

## Deviations from Plan

**1. [Rule 3 - Blocking] `apps/docs/test/docs-host.test.mjs` changed, not in the plan's file list**
- **Found during:** Task 1
- **Issue:** it hard-coded the image allow-list and passed the removed `skillFile` argument.
- **Fix:** its fixture writes every listed skill, and the image check (with the known-bad cases) derives from the list there.
- **Committed in:** `7467f3f`

**2. [Rule 3 - Blocking] guide binaries built with another make command**
- **Issue:** on this Mac `make guide-binary GOOS=linux GOARCH=...` misnames its output (GNU Make 3.81).
- **Fix:** `make guide-binary GOOS=linux GOARCH=arm64 GUIDE_GOOS=linux GUIDE_GOARCH=arm64 && make guide-binary`. Makefile unchanged.

**3. Added beyond the plan:** tests that each listed skill has a run spec, that the download block equals the guide's, and that the sidebar and index follow the list order; a docs image build plus `verify-site.mjs` run.

**4. TDD:** RED was recorded against an uncommitted stub of the new module (see TDD Evidence), so the RED commits alone fail at import.

**5. Commits:** this summary was committed with `git commit`, not `gsd-tools query commit`.

**Total deviations:** 2 auto-fixed (blocking), plus the items above. No change of scope.

## Issues Encountered

None.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- A new language skill (Plan 12) needs: a `SKILLS` entry with `example`; `SKILL.md`; its page with the list's title and one install command; a `_meta.js` key and an index bullet in list order; `skill-<lang>.yaml` with `after: [skill]` and `client.dir: ~/gaia-compose/my-service`; one line each in `Dockerfile.docs` and its ignore file; `npm run urls:update`.
- Its guide must have a `# step: download example/<folder>=./<folder>` block. Every fence other than `sh` and `text` needs a `file=` mark under its own example.
- A change to `examples/go-service` (code or the `libs/go` pin in `go.mod`) must update the Go skill's listings in the same commit.
- AGENT-05 stays open until the Rust and Next.js skills exist.
- Not run here: CI itself, and the D-23 hand-started agent run.

---
*Phase: 04-language-reference-integrations*
*Completed: 2026-12-28*

## Self-Check: PASSED

- All created files exist; commits `7467f3f`, `4ebbf7f`, `f66ca83`, `3553518`, `712e43c` are ancestors of HEAD; docs tests 517/517 at `712e43c`.
