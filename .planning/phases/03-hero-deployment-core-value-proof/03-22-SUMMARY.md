---
phase: 03-hero-deployment-core-value-proof
plan: 22
subsystem: docs
tags: [ansible, guide-runner, systemd, rerun, gap-closure, passphrase]
requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "plan 03-21: role keeps /etc/gaia/passphrase once the database exists, warns on a different gaia_passphrase, /etc/gaia is root:gaia 0750, tests/run-role-tests.sh"
provides:
  - "Ansible guide step 3 leaves ~/.gaia/ansible-vars.yml alone when it exists (CR-02 guide half)"
  - "Ansible guide steps 5 and 6 state what the role does on a re-run and name gaia rotate-password"
  - "CI guide spec deployment-ansible-rerun: executed proof that a re-run with a changed passphrase and audit key keeps the passphrase file and the daemon unlocked"
affects: [03-23, 03-30]
actuals:
  tokens: 4500
  tasks: 2
  commits: 2
plan_head_before: 41612b20d44fb07050cdeade74cf3794d8eb7d48
plan_head_after: f5430beb3f90051a45196cc44984139e96129426
commits: 2
tech-stack:
  added: []
  patterns: ["test-only guide page under apps/docs/test/guides chained with after: onto a published guide, run in the same systemd container", "sha256 digests recorded to files and compared inside blocks so no secret or digest reaches CI output"]
key-files:
  created:
    - apps/docs/data/guides/deployment-ansible-rerun.yaml
    - apps/docs/test/guides/ansible-rerun.md
    - apps/docs/test/ansible-rerun.test.mjs
  modified:
    - apps/docs/content/deployment/ansible.md
key-decisions:
  - "The re-run page lives under apps/docs/test/guides, so it is never rendered; the CI guides matrix picks the spec up from data/guides with no workflow edit (.github/workflows is not in files_modified and was not touched)"
  - "The role-test block runs ANSIBLE_PLAYBOOK=~/ansible-venv/bin/ansible-playbook so CI proves the role tests on the guide's pinned ansible-core 2.19.15, not the host's"
requirements-completed: [DOCS-04, INTEG-01]
coverage:
  - id: D1
    description: "Guide step 3 is idempotent: running its block a second time keeps ~/.gaia/ansible-vars.yml and says so"
    requirement: DOCS-04
    verification:
      - kind: unit
        ref: "apps/docs/test/ansible-rerun.test.mjs#ansible-rerun: guide step 3 tests for the vars file before writing it"
        status: pass
      - kind: integration
        ref: "node apps/docs/scripts/run-guide.mjs deployment-ansible-rerun (blocks 13-14: replay step 3, vars file sha256 unchanged)"
        status: pass
    human_judgment: false
  - id: D2
    description: "A second play with a different passphrase and audit key ends failed=0, prints the role warning, keeps /etc/gaia/passphrase byte-for-byte, and the daemon is unlocked after the play and after a restart while the client reads its secret"
    requirement: INTEG-01
    verification:
      - kind: integration
        ref: "node apps/docs/scripts/run-guide.mjs deployment-ansible-rerun -> PASS deployment-ansible-rerun (20 blocks)"
        status: pass
    human_judgment: false
  - id: D3
    description: "Guide steps 5 and 6 are true about /etc/gaia ownership, the passphrase file and re-runs; the role tests pass on the pinned ansible-core"
    requirement: DOCS-04
    verification:
      - kind: integration
        ref: "re-run page block 18: ANSIBLE_PLAYBOOK=~/ansible-venv/bin/ansible-playbook bash ~/gaia-ansible/tests/run-role-tests.sh -> role-tests-ok"
        status: pass
      - kind: unit
        ref: "cd apps/docs && npm test (310 pass, includes the widened no-fake-commands scan over this page)"
        status: pass
    human_judgment: false
duration: 9min
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 22: Ansible re-run proof Summary

**The Ansible guide's step 3 no longer regenerates the vars file on a second pass, steps 5 and 6 now say what the role really does, and a chained CI spec proves by execution that a re-run with a changed passphrase and audit key leaves the passphrase file intact and the daemon unlocked.**

## Performance

- **Duration:** about 9 min wall clock (builds, one RED run, four guide runs)
- **Started:** 2026-12-19T09:02Z
- **Completed:** 2026-12-19T09:11Z
- **Tasks:** 2
- **Files modified:** 4 (3 created, 1 modified)

## Accomplishments

- Step 3 of `content/deployment/ansible.md` tests for `~/.gaia/ansible-vars.yml` first and prints `~/.gaia/ansible-vars.yml already exists; leaving it as it is` (the shape of systemd.md's passphrase guard); the last line is still `stat -c '%a'`, so the expected text stays `600`.
- `deployment-ansible-rerun` (spec `after: [deployment-ansible]`, page `test/guides/ansible-rerun.md`, 9 sections, 9 blocks) runs after the full Ansible guide in the same container: records sha256 digests (never values), replays step 3 verbatim, checks the vars file unchanged, writes a second vars file with a new passphrase and HMAC key, plays the role with it (`failed=0` and the warning `WARNING: gaia_passphrase differs from the passphrase file` required), checks `/etc/gaia/passphrase` unchanged, runs `run-role-tests.sh` on the guide's ansible-core 2.19.15 (`role-tests-ok`), restarts the service and polls to unlocked, and ends with the client reading `database_url has 38 characters`.
- Steps 5 and 6 corrected: `/etc/gaia` is described as `root:gaia` 0750 with only `/etc/gaia/certs` service-owned (03-21 hand-off); the passphrase file is written only before the database exists; the false claim that a re-run "never replaces the passphrase because it skips `gaia init`" is replaced with what the role does, including the warning and `gaia rotate-password`.
- `apps/docs/test/ansible-rerun.test.mjs` holds the static half: guard exists before the write, the replayed block equals the guide's block, `gaia_version=` agrees across the pages, the spec chains correctly.

## Task Commits

1. **Task 1: End-to-end re-run proof in CI, with an idempotent guide step 3 (CR-02)** - `64d4a46` (test)
2. **Task 2: Guide step 6 says what is true; CI also runs the role tests on the pinned Ansible** - `f5430be` (docs)

**Plan metadata:** the SUMMARY commit follows this file.

## RED run (Task 1)

Before touching the guide's step 3 the spec was run as written (page with the unguarded block copied in, expected text `600` only):

```
run-guide: deployment-ansible-rerun block 13/19 (test/guides/ansible-rerun.md:29) ok     <- replay of the old step 3
run-guide: deployment-ansible-rerun block 14/19 (test/guides/ansible-rerun.md:47) exited 1
FAIL deployment-ansible-rerun: test/guides/ansible-rerun.md:47: exit 1
```

Block 14 is block (c) of the plan, "the vars file is byte-for-byte unchanged": the replay had written a new random passphrase. All 11 blocks of the unmodified guide and the digest-recording block passed before it. Static Test 1 failed on the old `ansible.md` at the same time (tests 2-3 passed because the page already carried the old block).

GREEN: the same spec ends `PASS deployment-ansible-rerun` (19 blocks after Task 1, 20 after Task 2).

## First end-to-end exercise of 03-21's /etc/gaia ownership change (report to the orchestrator)

Real systemd (Debian 12 container, image gaia-guide-systemd:local, ansible-core 2.19.15, fresh linux/arm64 binary built from current source). The role change did **not** break anything:

- **Daemon starts unlocked:** the play's own wait task and `gaia status` report `Gaia daemon status: unlocked` after the first play, after the second play, and after `systemctl restart gaia`.
- **Admin commands work with `/etc/gaia` root-owned** (`drwxr-x--- root gaia /etc/gaia`; `/var/lib/gaia` and `/var/log/gaia` stay `gaia gaia`): `sudo -u gaia gaia status`, `gaia clients register my-app -o /var/lib/gaia/bundles/my-app --policy /etc/gaia/my-app-policy.json --json` (policy file written by `sudo tee` into `/etc/gaia`, read by `gaia`), `gaia secrets import`, and the client's `gaia exec` all pass in the guide.
- **`gaia doctor`** (extra probe, a scratch spec outside the repository, same chain): as `gaia`, `daemon.reachable`, `database.unlocked`, `cert.valid` and `cert.permissions` pass; `policy.access` fails for the admin's own identity (the admin certificate has no client policy; with `--client probe-app` after a second registration it passes and the command exits 0). That `policy.access` result concerns the caller identity and is independent of directory ownership. A second client registered the guide's way (`--policy /etc/gaia/probe-policy.json`) also succeeded.
- **Nothing needs `/etc/gaia` to be service-writable:** `sudo -u gaia touch /etc/gaia/should-fail` is refused and the journal holds 0 "permission denied" lines. The only service-writable part, `/etc/gaia/certs`, is unchanged.
- Observation, not caused by this plan: the journal tail shows repeated `ERROR audit backend error backend=internal error="database not open"` lines from the daemon (most likely `gaia status` polls arriving while the daemon is still locked during start-up; the run was not instrumented to confirm). It is unrelated to directory ownership.

No blocker for 03-21.

## Files Created/Modified

- `apps/docs/content/deployment/ansible.md` - guarded step 3, corrected steps 5 and 6
- `apps/docs/data/guides/deployment-ansible-rerun.yaml` - test-only spec chained after `deployment-ansible` (env systemd, timeout 1500 s, teardown `sudo systemctl stop gaia || true`)
- `apps/docs/test/guides/ansible-rerun.md` - the re-run proof page (never rendered on the site)
- `apps/docs/test/ansible-rerun.test.mjs` - five static tests, all prefixed `ansible-rerun:`

## Decisions Made

- The CI guides matrix needs no edit: `--list --json` now prints `deployment-ansible-rerun`, and `guides-list` in `ci.yml` builds the matrix from that. `.github/workflows` is not in this plan's `files_modified` and was not touched.
- The page compares digests inside blocks and prints only fixed sentences, so no passphrase, audit key or digest is ever in CI output (T-03-67).
- The tracer gate's end-to-end re-run: the GREEN run of Task 1 was made on the exact tree that was committed and Task 2's run covers the same chain again; both passed, so expansion proceeded.

## Deviations from Plan

None - plan executed exactly as written. Two small additions inside the plan's scope: the user's hand-off corrections to guide step 5 (the `/etc/gaia` ownership sentence and the passphrase-file sentence) were committed with Task 2 together with step 6, and the static test file has five tests where the plan named three (the helper self-check and the spec-chain check are the extra two).

## Issues Encountered

None. A throwaway probe spec used to look at `gaia doctor` and ownership lived in the session scratchpad, not in the repository; its container was removed by the runner like every other run's.

## Verification

- `cd apps/docs && npm test`: 310 pass, 0 fail (names the five `ansible-rerun:` tests).
- `node apps/docs/scripts/run-guide.mjs deployment-ansible-rerun ...`: `PASS deployment-ansible-rerun` (20 blocks, role tests `role-tests-ok` on ansible-core 2.19.15).
- `node apps/docs/scripts/run-guide.mjs deployment-ansible ...` (standalone): `PASS deployment-ansible` (11 blocks).
- `node apps/docs/scripts/run-guide.mjs --list --json`: includes `deployment-ansible-rerun`.
- Acceptance greps: `ansible-vars.yml already exists` 1; `after: [deployment-ansible]` 1; `never replaces the passphrase` 0; `rotate-password` 1; `run-role-tests.sh` 3 (page).
- Docker: no container labelled gaia-guide=1 left; gaia-guide-systemd:local, gaia-hero:local and gaia-docs:local untouched.

## Known Stubs

None.

## Threat Flags

None. T-03-66 (step 3 regenerating the vars file) is mitigated by the guard plus the executed replay check; T-03-67 by the digest-only page.

## Next Phase Readiness

Gap wave 2 plan 03-22 is complete. 03-23's widened no-fake-commands scan already passes on this page (`gaia rotate-password` is a real command).

## Self-Check: PASSED

- apps/docs/data/guides/deployment-ansible-rerun.yaml, apps/docs/test/guides/ansible-rerun.md, apps/docs/test/ansible-rerun.test.mjs exist.
- Commits 64d4a46 and f5430be are ancestors of HEAD.
