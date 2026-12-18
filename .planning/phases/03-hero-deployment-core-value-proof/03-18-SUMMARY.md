---
phase: 03-hero-deployment-core-value-proof
plan: 18
subsystem: infra
tags: [systemd, ansible, ansible-core, deployment, passphrase-file]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "Plan 05 fixed the Ansible role and gaia.service.j2 (start, GAIA_PASSPHRASE_FILE, RestartPreventExitStatus=3, TimeoutStopSec=10s)"
provides:
  - "Standalone deploy/systemd/gaia.service identical in lifecycle settings to the Ansible template"
  - "ansible.cfg that loads on current ansible-core"
  - "Truthful site.yml closing message, inventories and README for the passphrase-file / owner-only 0600 model"
affects: [03-11 systemd guide, 03-12 ansible guide]

actuals:
  tokens: 9000
  tasks: 2
  commits: 2
plan_head_before: f4d43bf38d407854ee4d9c83a19026d08a535412
plan_head_after: 2c06b1f79396ae040a4a12c405a6c9000fa154ce

tech-stack:
  added: []
  patterns:
    - "Unit carries only the passphrase file path (Environment=GAIA_PASSPHRASE_FILE), never the value"
    - "Inventories carry only a commented Ansible Vault reference for gaia_passphrase"

key-files:
  created: []
  modified:
    - deploy/systemd/gaia.service
    - deploy/ansible/ansible.cfg
    - deploy/ansible/site.yml
    - deploy/ansible/inventories/staging/group_vars/all.yml
    - deploy/ansible/inventories/production/group_vars/all.yml
    - deploy/ansible/README.md

key-decisions:
  - "Staging and production inventories pin gaia_version 0.0.1-rc.17 (no leading v, no latest), per the plan"
  - "README Docker ACL section kept but trimmed to what the role does; the stale permission table and compose example were removed"

requirements-completed: [DOCS-04, INTEG-01]

coverage:
  - id: D1
    description: "Standalone unit runs gaia start with GAIA_PASSPHRASE_FILE, RestartPreventExitStatus=3 and TimeoutStopSec=10s, matching the Ansible template"
    requirement: INTEG-01
    verification:
      - kind: other
        ref: "Task 1 automated gate (prints unit-ok) over deploy/systemd/gaia.service and gaia.service.j2"
        status: pass
    human_judgment: false
  - id: D2
    description: "ansible.cfg, site.yml, inventories and README match the role and load on current ansible-core"
    requirement: DOCS-04
    verification:
      - kind: other
        ref: "Task 2 automated gate (ansible-playbook --syntax-check plus stale-string greps; prints ansible-surface-ok)"
        status: pass
    human_judgment: false
  - id: D3
    description: "README wording is accurate and readable as operator documentation"
    requirement: DOCS-04
    verification: []
    human_judgment: true
    rationale: "Prose accuracy against a live host is proven by the Plan 11/12 guide runs, not by this plan's static gate"

duration: 12min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 18: Standalone unit and Ansible operator surface Summary

**Standalone systemd unit now runs `gaia start` with a passphrase-file path, no crash loop on unlock failure (exit 3), 10 s stop ceiling; Ansible config, playbook message, inventories and README rewritten for the unlocked, owner-only `sudo -u gaia` model.**

## Performance

- **Duration:** 12 min
- **Started:** 2026-12-18T20:11:00Z
- **Completed:** 2026-12-18T20:23:00Z
- **Tasks:** 2
- **Files modified:** 6

## Accomplishments
- `deploy/systemd/gaia.service`: ExecStart `gaia start`, `Environment=GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase`, `RestartPreventExitStatus=3`, `TimeoutStopSec=10s`; header comment states it mirrors the Ansible template and documents the 0600 file, tolerated missing config, and about-5 s stop.
- `ansible.cfg`: `stdout_callback = default` with `callback_result_format = yaml`; removed `callback_whitelist`.
- `site.yml`: shows `gaia_version`; closing message says installed, initialised and unlocked and lists only `sudo -u gaia gaia status`, `gaia doctor` and `gaia clients register CLIENT -o DIR --policy POLICY_FILE --json`.
- Inventories: `gaia_admin_users` removed, `gaia_version: "0.0.1-rc.17"`, commented `gaia_passphrase: "{{ vault_gaia_passphrase }}"` example.
- README rewritten: required variables, end-to-end role behaviour, owner-only permission table, stop and unlock-failure behaviour, audit HMAC key note, link to `/deployment/ansible`; admin-users, sticky-bit and group-readable sections removed.

## Task Commits

1. **Task 1: standalone unit runs gaia start with the passphrase file** - `c845bfc` (feat)
2. **Task 2: current-Ansible config, truthful messages, inventories, README** - `2c06b1f` (docs)

**Plan metadata:** committed with this SUMMARY (docs: complete plan)

## Files Created/Modified
- `deploy/systemd/gaia.service` - fixed standalone unit
- `deploy/ansible/ansible.cfg` - current-ansible-core callback settings
- `deploy/ansible/site.yml` - pre/post task messages
- `deploy/ansible/inventories/{staging,production}/group_vars/all.yml` - version pin, Vault reference, no admin users
- `deploy/ansible/README.md` - role documentation for the D-06/D-25 model

## Decisions Made
- Kept the Docker ACL README section in trimmed form (the role still supports it) rather than deleting it; dropped the unverified compose example and expected `getfacl` output.
- README states `gaia.db` is `0600` (carried over from the previous README; not re-measured here).

## Deviations from Plan

None - plan executed exactly as written.

One wording fix during Task 2: the first draft of the `site.yml` message used "The daemon unlocks itself", which tripped the plan's own stale-command grep (`daemon unlock`). Reworded to "Gaia unlocks itself" before committing.

## Issues Encountered
None. The Bash and Read tools truncated large outputs in this environment, so large files were read in line ranges.

## Verification

- Task 1 gate: `unit-ok`; acceptance criteria: `daemon start` outside comments 0, `GAIA_PASSPHRASE_FILE` present, `RestartPreventExitStatus` present, `TimeoutStopSec=10s` present.
- Task 2 gate: `--syntax-check` against the staging inventory passed; `ansible-surface-ok`; `callback_whitelist` 0, `daemon unlock` in site.yml 0, `gaia_admin_users` 0 in README and staging inventory.

## Known Stubs

None.

## Threat Flags

None. T-03-32 and T-03-45 mitigations are in place (exit-3 restart prevention; path-only unit; commented Vault reference; gates fail on inline passphrase).

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness
Plans 11 (systemd guide) and 12 (Ansible guide) can write and run this unit and playbook. The end-to-end proof of the unit in a booted systemd container is Plan 11's job; this plan's gate is static.

## Self-Check: PASSED

- Files modified exist on disk; commits `c845bfc` and `2c06b1f` are ancestors of HEAD.

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-18*
