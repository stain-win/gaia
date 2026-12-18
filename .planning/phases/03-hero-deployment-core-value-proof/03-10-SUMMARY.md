---
phase: 03-hero-deployment-core-value-proof
plan: 10
subsystem: docs
tags: [skill, agent-onboarding, docker-compose, doctor, guide-runner]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-02 library READMEs (Namespaces and errors), D-24 GetSecret namespace fix"
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-07 Compose guide at ~/gaia-compose with the admin tools service"
provides:
  - "Rewritten consuming-gaia-secrets skill: consumption only, self-sufficient, every runnable block executed in CI"
  - "data/guides/skill.yaml: runs the skill after the Compose guide in the same sandbox"
affects: [03-13 link check, 03-15 core-value harness, 03-20 docs host rewrite]

actuals:
  tokens: 5200
  tasks: 2
  commits: 2
plan_head_before: 3b49b24de2034043ea981210c83f43f18b76a749
plan_head_after: f1a68bc3a55b6d4e890b1679c31bdfcacee387b7

tech-stack:
  added: []
  patterns:
    - "A skill is a guide page: its sh blocks follow the cd / Requires contract and are run by run-guide.mjs"
    - "Expected text under a JSON-printing block holds literal lines of the real output (no dates), checked as substrings"

key-files:
  created:
    - apps/docs/data/guides/skill.yaml
  modified:
    - .claude/skills/consuming-gaia-secrets/SKILL.md

key-decisions:
  - "The skill branches on `results[].id` of `doctor --json`, the key the CLI actually emits (the plan text said `checks[]`)"
  - "The mount section tells the service to run as the registering user (the bundle directory is 0700) instead of loosening modes"
  - "Rust example passes the four GAIA_* variables explicitly because from_env reads GAIA_SERVER_ADDRESS"

requirements-completed: [AGENT-04]

coverage:
  - id: D1
    description: "The skill's commands (status, register -o with a policy, secrets import, doctor --client) run against a real Compose deployment and end on the doctor policy.access pass entry"
    requirement: AGENT-04
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs skill --binary bin/guide/gaia-darwin-arm64 --linux-binary bin/guide/gaia-linux-arm64 -> PASS skill (18 of 18 blocks)"
        status: pass
      - kind: other
        ref: "skill text check from the plan (name, doctor --client my-service --json, absolute docs links, no forbidden shortcut) -> skill-text-ok"
        status: pass
    human_judgment: false
  - id: D2
    description: "A coding agent that reads only this skill and the docs site can wire a service into a running deployment without help"
    verification: []
    human_judgment: true
    rationale: "Whether the prose is sufficient for an unattended agent is what the core-value harness (Plan 15) measures; a command-execution pass does not prove it"

duration: 25min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 10: Consuming Gaia Secrets Skill Summary

**The consuming-gaia-secrets skill now teaches the post-fix path (status check, policy plus `clients register -o --json`, `secrets import`, read-only bundle mount, Go/TypeScript/Rust connect, `doctor --client --json` with per-check remediation), and CI executes every one of its commands after the Compose guide.**

## Performance

- **Duration:** about 25 min
- **Tasks:** 2
- **Files modified:** 2 (one rewritten, one created)

## Accomplishments

- Rewrote `SKILL.md` around `~/gaia-compose`: "Before you start" stops and links the Compose guide when no unlocked daemon is found (the skill never deploys, D-20).
- Registration uses a policy file for `my-service/production/*` (read, list), the JSON keys `client_name`, `ca_path`, `cert_path`, `key_path` and the bundle modes (dir 0700, CA and cert 0644, key 0600), with captured expected output.
- The doctor step explains the `results[]` shape, branches on the five check ids, runs each failing check's `remediation.command`, and links the troubleshooting page for each id.
- Taught `GetSecret("production", ...)` for a client's own namespace, the resolution order, and the PERMISSION_DENIED / NOT_FOUND / FAILED_PRECONDITION meanings (D-24); every docs link is absolute on `https://docs.gaia.dev`.
- Removed the output-directory step, the ACL workaround, the playground pointer and the broken `ca.crt` hunt. "Common mistakes" names each forbidden shortcut (inline passphrase, dev/unsafe mode, widened key permissions, disabled verification) without using the literal strings the plan's text check forbids.
- Added `skill.yaml` (`after: [deployment-docker-compose]`): 18 blocks (14 from the Compose guide, 4 from the skill) pass on a real engine, ending on the doctor `policy.access` entry.

## Task Commits

1. **Task 1: Rewrite the skill** - `b08c330` (docs)
2. **Task 2: Execute the skill's commands after the Compose guide** - `f1a68bc` (docs)

**Plan metadata:** committed with this SUMMARY (docs: complete plan).

## Files Created/Modified

- `.claude/skills/consuming-gaia-secrets/SKILL.md` - the rewritten skill
- `apps/docs/data/guides/skill.yaml` - run spec; the skill is the page under test

## Decisions Made

- Doctor JSON is documented as `results[]` (what `apps/gaia/cmd/doctor.go` emits), not `checks[]` as the plan text said.
- The `my-service` Compose snippet sets `user: "${GAIA_UID}:${GAIA_GID}"` because the bundle directory is mode 0700; running as the right user is the fix, not loosening modes.
- The doctor expected block quotes the `policy.access` entry only. The `cert.valid` message carries an expiry date, so it is left out.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Plan text] Doctor JSON key is `results`, not `checks`**
- **Found during:** Task 1 (reading doctor.go and capturing a real run)
- **Issue:** The plan described `checks[].id`; the CLI emits `{"results": [...]}`.
- **Fix:** The skill documents and branches on `results[].id`.
- **Files modified:** `.claude/skills/consuming-gaia-secrets/SKILL.md`
- **Committed in:** b08c330

**2. [Rule 2 - Missing critical] Service must run as the bundle owner**
- **Found during:** Task 1 (real run: bundle directory is `drwx------`)
- **Issue:** A mount snippet without a `user:` line would hit a permission error and invite loosening modes.
- **Fix:** Added `user: "${GAIA_UID}:${GAIA_GID}"` and the reason.
- **Committed in:** b08c330

**Total deviations:** 2 auto-fixed. **Impact:** accuracy fixes, no scope change.

## Issues Encountered

- The shell output of long commands is summarized by a hook in this environment, so the real doctor, register and import output was captured by re-running the stack from the kept sandbox and reading the output files.
- `/concepts` and `/deployment/systemd` are linked per the plan and the locked URL set but are not in `urls.manifest` yet (Plans 09 and 11 publish them). Plan 13's link check will pass once they land.

## Known Stubs

None. The seed value `postgres://svc:example@db:5432/app` is a labelled placeholder, written under `umask 077` and removed in the same block (T-03-29).

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- The skill is ready to be given to a core-value agent (Plan 15). Plan 13 should include `.claude/skills/consuming-gaia-secrets/SKILL.md` in its link check; Plan 20 rewrites the docs host at build time.
- The environment-note docker hygiene was respected: the debug project used its own name and was removed with `down -v`; no image was removed.

## Self-Check: PASSED

- `.claude/skills/consuming-gaia-secrets/SKILL.md`, `apps/docs/data/guides/skill.yaml` exist.
- Commits `b08c330`, `f1a68bc` are ancestors of HEAD; `git rev-list --count` from the recorded base gives 2.
- `skill-text-ok` printed; `PASS skill`; `--list --json` contains `"skill"`; `npm test` in apps/docs exits 0.
