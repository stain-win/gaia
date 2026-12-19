---
phase: 03-hero-deployment-core-value-proof
plan: 41
subsystem: infra
tags: [ansible, idempotency, templates, audit-hmac, role-tests]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "plan 03-40 render-templates.yml and the run_render helper in run-role-tests.sh"
provides:
  - "Role templates (config, service unit, backup script) with a static header, so an unchanged re-run is a no-op"
  - "diff: false on the key-bearing config task"
  - "Role tests I1 (double render, fresh facts) and C1 (diff attribute as data)"
affects: [deployment-ansible guide, 03-42]

actuals:
  tokens: 4200
  tasks: 2
  commits: 2

plan_head_before: 1a2d4ec682e568bad803877c2f8a5564dac6936a
plan_head_after: c8a7bc69ef616a2255426e1a57411c06d3cae607

tech-stack:
  added: []
  patterns:
    - "Idempotency test: render twice with fresh facts (implicit gathering + memory fact cache) and read the recap's changed= count"
    - "A role task's attributes checked as data (lookup file | from_yaml) when the task itself needs root"

key-files:
  created:
    - deploy/ansible/tests/task-attrs.yml
  modified:
    - deploy/ansible/roles/gaia/templates/gaia-config.yaml.j2
    - deploy/ansible/roles/gaia/templates/gaia.service.j2
    - deploy/ansible/roles/gaia/templates/gaia-backup.sh.j2
    - deploy/ansible/roles/gaia/tasks/configure.yml
    - deploy/ansible/tests/run-role-tests.sh

key-decisions:
  - "Static header text instead of ansible_managed (its content is configurable and has changed across ansible-core versions)"
  - "backup: true kept: with idempotent templates a backup is written only on a real content change, which is the rollback copy an operator wants"
  - "logrotate.conf.j2 left alone (no timestamp)"

requirements-completed: [DOCS-04, INTEG-01]

coverage:
  - id: D1
    description: "A second render of the config, service and backup templates with fresh facts and unchanged variables reports changed=0, so a re-run neither restarts the daemon nor writes another key-bearing config backup (WR-11)"
    requirement: DOCS-04
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#ok I1"
        status: pass
    human_judgment: false
  - id: D2
    description: "The Deploy Gaia configuration file task sets diff: false so --diff cannot print the audit HMAC key"
    requirement: INTEG-01
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#ok C1"
        status: pass
    human_judgment: true
    rationale: "C1 proves the attribute on the task as data, not a real --diff run as root against a host; that run has not been performed"

duration: 12 min
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 41: Ansible re-run idempotency (WR-11) Summary

**The three Ansible templates no longer embed ansible_date_time, so an unchanged re-run reports changed=0 and restarts nothing; the key-bearing config task sets diff: false.**

## Performance

- **Duration:** about 12 min
- **Completed:** 2026-12-19T13:43Z
- **Tasks:** 2
- **Files modified:** 6 (1 created)

## Accomplishments
- gaia-config.yaml.j2, gaia.service.j2 and gaia-backup.sh.j2 carry one static line, "Managed by Ansible (role gaia); local changes are overwritten.", instead of the run-time timestamp and ansible_managed lines. No role template uses ansible_date_time now.
- Role test I1 renders the templates twice into one directory with the same variables and a random 64-hex key, 2 seconds apart, with facts forced fresh for those commands only (ANSIBLE_GATHERING=implicit, ANSIBLE_CACHE_PLUGIN=memory). It reads the localhost recap of the second run and requires changed=0. Controls inside the case: the first render into an empty directory must report changes, and a third render with a different key must report a change again (a real change still triggers the notify). It also fails on a date-like header in any rendered file and on the key appearing in the output.
- "Deploy Gaia configuration file" has `diff: false`, mode 0600, backup: true and the notify unchanged. Role test C1 (tests/task-attrs.yml) loads configure.yml as data, finds the task by name and asserts diff is false.

## Task Commits

1. **Task 1: A second render with fresh facts changes nothing (WR-11)** - `a02fba2` (fix)
2. **Task 2: No diff output for the key-bearing config task** - `c8a7bc6` (fix)

## RED results (recorded before each change)

- I1 against the unmodified templates: `FAIL I1: the second render with fresh facts and unchanged variables reported changed=3` (config, service and backup script all changed).
- C1 before the configure.yml edit: `FAIL C1: task "Deploy Gaia configuration file" must set diff: false (the file holds the audit HMAC key and --diff would print it)`.

## Verification

- `bash deploy/ansible/tests/run-role-tests.sh`: 25 ok lines (previous 23 plus I1 and C1), no FAIL, `role-tests-ok`, on the host's ansible-core 2.19.2 (not changed).
- `ansible-playbook -i inventories/production/hosts.yml --syntax-check site.yml` passes.
- `grep -c 'diff: false' configure.yml` = 1; no `ansible_date_time` in roles/gaia/templates.
- The plan's two `<automated>` commands both printed task1-ok and task2-ok.

C1 proves the attribute, not a real `--diff` run as root against a host. I1 proves the templates are stable on repeat, not a real play against a systemd host (no daemon restart was observed or suppressed on a live system).

## Deviations from Plan

None - plan executed exactly as written. (Both RED states were observed before the fixes.)

## Issues Encountered

None.

## Known Stubs

None.

## Threat Flags

None. T-03-100, T-03-101 and T-03-102 are mitigated as planned (diff: false; idempotent templates so backups only on real change; no template change without a variable change, so no notify).

## Next Phase Readiness

Plan 03-42 can proceed; the carried README item (HMAC key rule, 8 distinct characters, in four places) is unchanged by this plan. No STATE.md or ROADMAP.md changes were made (worktree mode).

## Self-Check: PASSED

- deploy/ansible/tests/task-attrs.yml exists; both commits (a02fba2, c8a7bc6) are ancestors of HEAD; commits measured with rev-list from the recorded base: 2.
