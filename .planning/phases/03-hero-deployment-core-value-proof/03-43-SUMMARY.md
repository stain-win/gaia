---
phase: 03-hero-deployment-core-value-proof
plan: 43
subsystem: docs
tags: [ansible, docs, tests, gap-closure]
requires: ["03-41", "03-42"]
provides:
  - "if/then/elif/else/fi-aware guardsBeforeWrite that rejects decorative guards (GO-03)"
  - "Ansible guide prerequisites, become password and re-run text matching the role (WR-10, WR-11, GO-04)"
affects: [apps/docs/content/deployment/ansible.md, apps/docs/test/ansible-rerun.test.mjs]
tech-stack:
  added: []
  patterns: ["line-based sh if-block reader for static guide guards", "prose assertions over the page text with fenced blocks removed"]
key-files:
  created: []
  modified:
    - apps/docs/test/ansible-rerun.test.mjs
    - apps/docs/content/deployment/ansible.md
key-decisions:
  - "python3-venv goes into prose, not the step-1 Requires line (run-guide.mjs checks Requires entries with command -v)"
  - "The systemd-env test image is left unchanged and recorded as a documented limit (gaia-guide-systemd:local must not be retagged)"
requirements-completed: [DOCS-04]
status: complete
duration: 20 min
completed: 2026-12-19
commits: 2
plan_head_before: 49c813d7ea2e0261ddc1083ec1cd32d621f19daf
plan_head_after: debe1a5092970e9620ae053dbceb0c02c7b77dce
actuals:
  tokens: 4150
  tasks: 2
  commits: 2
coverage:
  - deliverable: "guardsBeforeWrite accepts a write only when it runs while the vars file is absent"
    human_judgment: false
    verification:
      - {kind: test, ref: "apps/docs/test/ansible-rerun.test.mjs#guardsBeforeWrite rejects a guard closed before the write", status: pass}
      - {kind: test, ref: "apps/docs/test/ansible-rerun.test.mjs#guardsBeforeWrite rejects a write in the then branch of a positive test", status: pass}
      - {kind: test, ref: "apps/docs/test/ansible-rerun.test.mjs#guardsBeforeWrite accepts a write in the then branch of a negated test", status: pass}
  - deliverable: "Guide states python3-venv, target-host packages and --ask-become-pass"
    human_judgment: false
    verification:
      - {kind: test, ref: "apps/docs/test/ansible-rerun.test.mjs#the ansible guide prose states the prerequisites and the become password", status: pass}
  - deliverable: "Guide re-run claims match the role after 03-41 and 03-42"
    human_judgment: true
    rationale: "The test pins the wording; that the wording is true of a real host (no restart on an unchanged run) was not observed on a live systemd host (03-41 proved the templates only)"
---

# Phase 03 Plan 43: Ansible guide prerequisites, re-run text and a branch-aware guard test Summary

The static "step 3 is guarded" test now parses sh if/then/elif/else/fi and accepts the vars-file write only where it runs while the file is absent, and the Ansible guide tells a stock Debian/Ubuntu reader about python3-venv, the target packages and `--ask-become-pass`, with re-run text that matches the role after plans 03-41 and 03-42.

## Accomplishments

- **GO-03 (Task 1, commit 704b3ee).** `guardsBeforeWrite` in `apps/docs/test/ansible-rerun.test.mjs` was one regex ("an `if` on the path appears earlier"). It is now a small line-based reader with a stack of open `if` blocks: each frame holds the plain test it started with (`[ -e F ]`, `[[ -f F ]]`, `test -e F`, negated inside or outside with `!`; any compound condition is not a test) and the branch the current line is in. The write is protected only in the `else` branch of a positive test or the `then` branch of a negated one. A closed `if`, a `then` of a positive test, an `elif` branch, a test of another path and no `if` at all return false.
- **WR-10, WR-11, GO-04 (Task 2, commit debe1a5).** Prose only; no runnable block changed, so the re-run page still replays step 3 verbatim and the step-1 line is still `# Requires: python3`.
  - Before step 1: `sudo apt-get install -y python3-venv` on Debian and Ubuntu; `curl`, `ca-certificates` and `tar` named as target-host requirements.
  - Steps 4 and 6: the play uses `sudo` through become; a reader whose `sudo` asks for a password adds `--ask-become-pass` (`-K`).
  - Step 6: "reports what it changed" replaced by: an unchanged second run reports no change for the configuration, unit file and backup script and does not restart the daemon. "never replaces it" replaced by: it never replaces a non-empty passphrase file once the database exists; an empty one is rewritten from `gaia_passphrase`; a missing one with no `gaia_passphrase` stops the play with a message naming the file.
  - Step 5 bullet: the passphrase file is written while the database does not exist, or when the file is missing or empty; a non-empty file of an existing database is kept.
  - Two new tests in the same file: `the ansible guide prose states the prerequisites and the become password` and a re-run-text test (Requires line, old claims gone, new claims present).

## RED evidence (Task 1)

The new fixtures were written first and run against the old function (TAP):

```
not ok 2 - guardsBeforeWrite rejects a guard closed before the write                    expected: false actual: true
not ok 3 - guardsBeforeWrite rejects a write in the then branch of a positive test       expected: false actual: true
not ok 4 - guardsBeforeWrite accepts a write in the then branch of a negated test        expected: true  actual: false
not ok 5 - guardsBeforeWrite follows else, elif, nesting and the negated forms of the test  expected: true actual: false
# pass 5  # fail 4
```

The prose tests were RED the same way before the guide edit (`not ok 7`, `not ok 8`). After the change: `# pass 11 # fail 0` in the file.

## Verification

- `cd apps/docs && node --test test/ansible-rerun.test.mjs`: 11 pass, 0 fail; the task-1 automated command printed `task1-ok`.
- `cd apps/docs && npm test`: 316 pass, 0 fail (310 before; 6 new tests), including the shipped-surfaces scan (no new `gaia` command named; no `gaia certs renew`).
- Acceptance greps: `python3-venv` 1 (needs >= 1), `ask-become-pass` 2 (needs >= 2), `never replaces it` 0, `# Requires: python3` still on line 26.
- `GOWORK=off make docs-check-drift`: exit 0 (committed tree).
- The Task 2 automated command's last step is `npm test`, which was run as above; its first clause is the node --test run, also green.

## Deviations from Plan

None - plan executed exactly as written. Notes:

- The RED and GREEN steps of Task 1 are one commit (704b3ee) because the whole file is one unit; the RED output is quoted above.
- Fixture A uses a one-line `if ...; then echo kept; fi`; the reader handles `fi` on the same line.

## Documented limits

- **CI image (WR-10, T-03-108, accepted).** The systemd-env guide image (apps/docs/scripts/systemd-env/Dockerfile) preinstalls python3-venv, curl, ca-certificates and tar, so CI cannot see a missing prerequisite. It was not changed: the local tag gaia-guide-systemd:local must not be retagged, and a rebuild cannot be proven here.
- **Re-run wording not observed live.** "No restart on an unchanged re-run" rests on 03-41's template-stability proof (role test I1) and `diff: false`; no real play on a systemd host was run in this plan.
- The `elif` rule is deliberately conservative: a write in an `elif` branch is rejected even though it can only run when the file is absent.

## Docker

No Docker-backed spec, guide run or Docker command of any kind was run.

## Known Stubs

None.

## Threat Flags

None. No new network, auth, file-access or schema surface; content and tests only.

## Self-Check: PASSED

- apps/docs/test/ansible-rerun.test.mjs, apps/docs/content/deployment/ansible.md: present, modified in 704b3ee and debe1a5 (both ancestors of HEAD).
- docker-compose and systemd guides, deploy/ and harness/ untouched (`git diff 49c813d --name-only` lists only the two files above, before this SUMMARY).
