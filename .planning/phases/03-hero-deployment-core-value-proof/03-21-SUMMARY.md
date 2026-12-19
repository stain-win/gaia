---
phase: 03-hero-deployment-core-value-proof
plan: 21
subsystem: deploy/ansible
tags: [ansible, passphrase, audit-hmac, gap-closure, security]
requires: []
provides:
  - "passphrase file written only before the database exists (CR-02 role half)"
  - "audit HMAC guard refusing shipped placeholders (WR-06)"
  - "host-runnable role tests: deploy/ansible/tests/run-role-tests.sh"
affects: [03-22]
tech-stack:
  added: []
  patterns: ["one ansible-playbook run per case on localhost, no become, no systemd", "play-level marker handler stands in for the systemd restart handler"]
key-files:
  created:
    - deploy/ansible/roles/gaia/tasks/passphrase.yml
    - deploy/ansible/roles/gaia/tasks/preflight.yml
    - deploy/ansible/tests/passphrase.yml
    - deploy/ansible/tests/guards.yml
    - deploy/ansible/tests/run-role-tests.sh
  modified:
    - deploy/ansible/roles/gaia/tasks/service.yml
    - deploy/ansible/roles/gaia/tasks/main.yml
    - deploy/ansible/inventories/production/group_vars/all.yml
    - deploy/ansible/inventories/staging/group_vars/all.yml
    - deploy/ansible/README.md
key-decisions:
  - "gaia_config_dir is root:gaia_group 0750 (was gaia-owned): the service user can read config and passphrase file but cannot plant a symlink; certs/ stays service-owned, and the daemon never writes elsewhere in the directory"
  - "A changed gaia_passphrase is reported, not applied; rotation is `gaia rotate-password` on the host"
  - "HMAC guard also refuses the words placeholder, example and test-key (added after review finding), besides change"
requirements-completed: [DOCS-04, INTEG-01]
duration: ~1h
completed: 2026-12-19
status: complete
actuals:
  tokens: 14000
  tasks: 2
  commits: 7
plan_head_before: a17a3a7d1870c427f585f310c30b3c76a3079ff0
plan_head_after: a33722ba62faf8cb250a1bc27e4ce26ee3df0cf4
---

# Phase 3 Plan 21: Ansible passphrase re-run and HMAC guard Summary

The role no longer rewrites /etc/gaia/passphrase once the database exists, refuses a symlinked passphrase path, and the audit HMAC guard refuses every placeholder the repository ships; 18 host-run role test cases prove it on the installed ansible-core 2.19.2.

Commits (7, counted from the ledger before the SUMMARY commit): fffbb5a, 8ee990f, 28cecd7, 1aec7c3, db3dc6c, 267030e, a33722b.

## Accomplishments

- **CR-02 (role half).** `tasks/passphrase.yml` holds the database stat, first-run assert and passphrase copy (imported by service.yml at the same position). `copy` has `force` bound to "no database yet", so the file is written on the first run, recreated when missing, never replaced afterwards. A separate task enforces owner and mode 0600 on an existing regular file. A `no_log` sha256 stat feeds a warning (fixed phrase `WARNING: gaia_passphrase differs from the passphrase file`, no value, no digest) that points to `gaia rotate-password`; no restart is queued for a mismatch.
- **WR-06.** `tasks/preflight.yml` (imported first from main.yml, tags always): when audit is on, the key must be at least 32 characters, not one of three listed placeholders (role default, production and staging inventory values, from one list variable), and must not contain change, placeholder, example or test-key in any case. Messages never interpolate the key.
- **Role tests.** `run-role-tests.sh` runs P1-P5, S1-S2, G1-G9 (G8 is three words) on localhost; prints `ok <case>` / `FAIL <case>` and `role-tests-ok`. Throwaway secrets are generated in the script and never printed; each case also asserts the output carries no key or passphrase.
- **README** (deploy/ansible/README.md) corrected: step 1, step 6, both HMAC rows, unlock-failure paragraph, troubleshooting, /etc/gaia ownership. Only real commands named (`gaia rotate-password`, `gaia status`, `gaia init`, `gaia doctor`).

## RED runs (recorded as the plan requires)

- After the pure refactor, before the fix (fffbb5a): P1, P3, P5 ok; **P2 failed** (file replaced by the new passphrase) and **P4 failed** (mode stayed 644).
- After moving the old assert to preflight.yml, before strengthening it (28cecd7): **G2 and G3 not refused** (both inventory placeholders passed the old guard), **G4 not refused** (31-character key). G1 also "failed" only on the leak check, because the old assert's printed condition contains the literal default string.
- Before the symlink fix (1aec7c3): S1 and S2 failed.
- Final: `role-tests-ok` with 18 `ok` lines; `ansible-playbook --syntax-check site.yml` exits 0. Tests ran on ansible-core 2.19.2; nothing was installed or upgraded.

## Deviations from Plan

**1. [Rule 2 - Security, coordinator review finding] Symlink at the passphrase path**
- **Found during:** Task 1 review (message from the coordinator).
- **Verified:** main.yml created /etc/gaia owned by the service user, so the service user could plant a link at `/etc/gaia/passphrase`; the `file` module follows links by default (demonstrated: a default `file mode=0600` on a link chmods its target).
- **Fix:** passphrase stat uses `follow: false`; a new assert (no `no_log`, it handles no secret, so the message is visible) fails with "... is not a regular file" when the path exists and is a symlink, directory or device; `copy` and `file` use `follow: false`; the owner/mode task runs only when `stat.isreg`. `gaia_config_dir` is now `root:gaia_group 0750` in main.yml. Feasibility of the root-owned directory (checked in code): the daemon reads gaia-config.yaml (gaia-owned 0600, readable through group x on the directory) and writes only under certs/ (service-owned), the data dir and the log dir; `config.Save` is called only by `gaia setup`/dev paths, not by `start`/`init`; the unit's ReadWritePaths is unaffected; unattended unlock (D-06) still reads the 0600 file. The file keeps its 0600 mode and gaia ownership.
- **Tests:** S1 (database exists) and S2 (first run) plant a symlink to a 0644 victim and assert the play fails with the message and the victim's sha256, mode and uid are unchanged. Counts: before the fix 5 ok of P1-P5 and 0 of 2 S cases; after, 7 of 7. Whole script before the S fix: 8 ok / 6 FAIL of 14 cases at that commit (P1-P5 and G5, G6 ok; S1, S2, G1-G4 FAIL); final 18 of 18.
- **Residual:** the single TOCTOU window between the stat and the later write is closed by the root-owned directory, not by the play.
- **Files outside files_modified:** none beyond the plan list (main.yml is in the list).
- **Commits:** 1aec7c3 (tests), db3dc6c (fix).

**2. [Rule 2 - Security, coordinator review finding] HMAC guard breadth**
- The plan already required the three placeholders, the 32-character minimum and the word "change"; the coordinator finding added: one list variable for placeholders (already in the plan), more placeholder-shaped words, and cases for a short key and a mixed-case placeholder. Added because of the finding: the words placeholder, example and test-key, and cases G7 (mixed-case "ChAnGe"), G8 (PlaceHolder, EXAMPLE, Test-Key) and G9 (short mixed-case key). The rest was covered by the plan (G1-G6). Commit 267030e.

**3. [Rule 3 - Blocking] Existing stat crashed on a link**
- The new checksum comparison raised "dict has no attribute checksum" for a symlink (stat does not follow); superseded by the assert in deviation 1 which runs first.

**Total deviations:** 3 (2 security fixes from coordinator findings, 1 incidental). **Impact:** all additive; the role gains a root-owned config directory, which a re-run applies to existing hosts.

## Hand-offs

- **03-22 (guide page, not touched here):** apps/docs/content/deployment/ansible.md line 108 says /etc/gaia is "owned by `gaia`"; it is now owned by root, group gaia, mode 0750. Line 112 (passphrase file) and the step 6 re-run claims belong to that plan. The guide's key generator (`head -c 32 /dev/urandom | base64`, 44 characters) passes the new guard.
- The role's warning tells the operator to write a rotated passphrase to the file and the vars file; as `/etc/gaia` is root-owned that is a root action.

## Known Stubs

None.

## Threat Flags

None. T-03-48, T-03-49, T-03-50 mitigated and tested; the symlink case is an added mitigation recorded above.

## Self-Check: PASSED

- Files exist: passphrase.yml, preflight.yml, tests/passphrase.yml, tests/guards.yml, tests/run-role-tests.sh.
- Commits on HEAD: fffbb5a 8ee990f 28cecd7 1aec7c3 db3dc6c 267030e a33722b.
- `bash deploy/ansible/tests/run-role-tests.sh` prints `role-tests-ok` (18 ok lines, includes `ok G6`); `ansible-playbook --syntax-check site.yml` exits 0.
- Acceptance greps: `force:` 1, `rotate-password` in passphrase.yml 1, service.yml references passphrase.yml, preflight.yml exists, README `fails if left at the default` 0, `shorter than 32` 4, `rotate-password` 1.
