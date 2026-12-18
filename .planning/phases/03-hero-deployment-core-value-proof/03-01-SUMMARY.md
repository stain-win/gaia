---
phase: 03-hero-deployment-core-value-proof
plan: 01
subsystem: docs
tags: [docs, quickstart, guide-runner, remark, nextra, makefile]

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: docs site, append-only urls.manifest, reserved URL prefixes, content gate
provides:
  - extract-commands.mjs (pure sh-block extraction and validation)
  - run-guide.mjs (page-as-test-script runner with download substitution)
  - quickstart page at /quickstart and its run spec
  - release.yaml release pin and make guide-binary target
  - the phase's URL set decision (D-23)
affects: [03-07, 03-09, 03-10, 03-11, 03-12, 03-13, 03-16]

actuals:
  tokens: 8900
  tasks: 3
  commits: 2
plan_head_before: 7766db9ebd723d64f262e044650dcf4d7bbf9ec7
plan_head_after: 006aec57aa985f76214faefad765c585c198305d

tech-stack:
  added: []
  patterns:
    - "Page is the test script: fenced sh blocks run verbatim in a fresh bash -euo pipefail each, in an empty sandbox"
    - "Block contract: line 1 cd <dir>, line 2 # Requires: ..., optional line 3 # step: download key=path"
    - "Expected output is the text block that is the immediate next sibling of the sh block"

key-files:
  created:
    - apps/docs/scripts/lib/extract-commands.mjs
    - apps/docs/scripts/run-guide.mjs
    - apps/docs/content/quickstart.md
    - apps/docs/data/guides/quickstart.yaml
    - apps/docs/data/release.yaml
  modified:
    - Makefile
    - .gitignore
    - apps/docs/reserved-prefixes.txt
    - apps/docs/urls.manifest
    - apps/docs/content/_meta.js

key-decisions:
  - "URL set locked as option-a (D-23); see the URL set section below"
  - "Spec validation is strict: all five keys (source, env, after, teardown, timeout_seconds) are required"
  - "A teardown failure is logged as a warning and does not change the PASS/FAIL verdict"

patterns-established:
  - "Prose between an sh block and its text block breaks the pairing: put the explanation before the sh block"

requirements-completed: [DOCS-02]

duration: 55min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 01: Quickstart and the guide runner Summary

**A quickstart page that is also its own test: the runner executes its 11 shell blocks from an empty sandbox against a stamped binary and ends on a secret fetched over mTLS, published at /quickstart**

## Performance

- **Duration:** about 55 min across two sessions (checkpoint at Task 2)
- **Tasks:** 3 (Task 2 was a user decision, no commit)
- **Files modified:** 10 (5 created, 5 modified)

## Accomplishments

- `extract-commands.mjs` finds `sh` blocks with remark (never regex), pairs each with the following `text` block, validates the `cd` / `# Requires:` / `# step: download` block contract, and validates specs. It rejects `.mdx` sources.
- `run-guide.mjs` runs a spec in a sandbox with `HOME` set to it, one fresh `bash -euo pipefail` per block, swaps only the download step for `--binary`, checks `# Requires:` paths and commands, enforces the last-block expected output, always runs teardowns, stops every recorded process group, and prints exactly one `PASS <spec>` or `FAIL <spec>: <reason>` line. It also supports `--list --json`, `--keep`, `--no-substitute` and `after` chains.
- The quickstart follows the safe-mode chain: `init --passphrase-file --auto-certs`, `start --passphrase-file`, `clients register -o --policy`, `secrets import`, `doctor --client`, and `exec` with the registered client bundle. No dev mode, no inline passphrase.
- `make guide-binary` builds `bin/guide/gaia-<os>-<arch>` stamped with the `release.yaml` tag; the tag goes through the environment and the existing character rule.
- The quickstart is published at `/quickstart`: listed in `urls.manifest`, in the nav after Overview, and no longer reserved.

## Task Commits

1. **Task 1: Tracer, quickstart executed end to end by the runner** - `80330a7` (feat)
2. **Task 2: URL set decision** - no commit (user answered `option-a`)
3. **Task 3: Publish the quickstart at the chosen slug** - `006aec5` (feat)

**Plan metadata:** the commit that adds this file (docs: complete plan)

Base for the manifest-diff check: `7766db9ebd723d64f262e044650dcf4d7bbf9ec7`. `git diff 7766db9..HEAD -- apps/docs/urls.manifest` shows exactly one added line, `/quickstart`.

## URL set (D-23)

User answer to the Task 2 checkpoint, verbatim: "03-01 option a". That selects option-a. Plans 07, 09, 10, 11, 12 and 13 publish exactly these slugs and nothing else:

- `/quickstart` (published by this plan)
- `/concepts`
- `/deployment`
- `/deployment/docker-compose`
- `/deployment/systemd`
- `/deployment/ansible`
- `/skills`
- `/skills/consuming-gaia-secrets`
- raw file `/skills/consuming-gaia-secrets/skill.md` (the install command saves it locally as `SKILL.md`)

Still reserved in `reserved-prefixes.txt`: `/concepts`, `/deployment`, `/integrations`, `/mcp`, `/skills`. Each plan removes its own line in the same change as its first page.

## Decisions Made

- Specs require all five keys, not only the ones in use, so a typo or omission fails loudly and Plan 16's tests have one shape to pin.
- Per-block lines use the invoked spec name and chain-wide numbering; the download substitution is announced on its own `run-guide: download step replaced` line so every block keeps exactly one `ok` line.
- Teardown failures warn and do not change the verdict.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Ignore `bin/guide/` build output**
- **Found during:** Task 1
- **Issue:** `bin/` was not gitignored, so `make guide-binary` left a 33 MB untracked binary that could be committed by mistake.
- **Fix:** Added `/bin/guide/` to the root `.gitignore`.
- **Files modified:** `.gitignore` (not in the plan's `files_modified`)
- **Commit:** 80330a7

**2. [Rule 1 - Bug] Expected-output blocks must directly follow their sh block**
- **Found during:** Task 1 first run (`FAIL ... the last sh block has no expected text block`)
- **Issue:** The first draft of the page had a prose line between each `sh` block and its `text` block, which breaks the next-sibling pairing the plan specifies.
- **Fix:** Moved the "last line of the output" sentence before each `sh` block.
- **Files modified:** `apps/docs/content/quickstart.md`
- **Commit:** 80330a7

---

**Total deviations:** 2 auto-fixed (1 blocking, 1 bug). **Impact on plan:** none on scope.

## Issues Encountered

- The download step cannot be exercised against GitHub yet: `v0.0.1-rc.17` is not tagged. The runner replaces that block, so the gate passes today; Plan 14's release checkpoint is where the real download is first used. The archive name (`gaia_<version>_<Os>_<arch>.tar.gz`) and `checksums.txt` follow `.goreleaser.yaml`.
- Parts of the page run against the host's real network: the daemon listens on `127.0.0.1:50651`. A busy port fails the block with the daemon's error.

## Known Stubs

None.

## Threat Flags

None. The quickstart writes `passphrase.txt` under `umask 077`, the seed `secrets.json` is removed after import, and the archive is verified against `checksums.txt` before extraction (T-03-02, T-03-03).

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

Plans 07, 09 to 13 and 16 can reuse the runner and publish the slugs above. Plan 16 should pin the runner rules (adjacency, empty, ordering edges) and the release pin.

## Self-Check: PASSED

- Created files exist on disk; commits `80330a7` and `006aec5` are ancestors of HEAD.
- `make guide-binary` then `run-guide.mjs quickstart` ends with `PASS quickstart`; `npm test` 213 pass, `npm run build` exits 0.

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-18*
