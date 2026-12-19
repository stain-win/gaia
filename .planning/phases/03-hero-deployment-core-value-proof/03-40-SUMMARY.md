---
phase: 03-hero-deployment-core-value-proof
plan: 40
subsystem: infra
tags: [ansible, jinja, audit, hmac, role-tests]
requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-21 audit HMAC guard (tasks/preflight.yml) and tests/run-role-tests.sh"
provides:
  - "gaia-config.yaml.j2 and logrotate.conf.j2 read their on/off variables through the bool filter, in agreement with the HMAC guard"
  - "HMAC guard refuses keys built from fewer than 8 distinct characters"
  - "tests/render-templates.yml: renders the role templates without root or systemd"
  - "run-role-tests.sh cases R1-R3, G10, W1"
affects: [deploy/ansible, deployment-ansible guide (unchanged on purpose)]
actuals:
  tokens: 9000
  tasks: 2
  commits: 2
plan_head_before: f71333f7b907955db4480a8ebad2cab891467910
plan_head_after: 9a9d413ba8c9d756294d270fe63dc79a1e5707f8
tech-stack:
  added: []
  patterns: ["role tests render templates via include_vars of defaults/ and vars/ (precedence below -e), so -e strings behave as in a real play", "wiring test with a negative half run on a copy of the tree"]
key-files:
  created: [deploy/ansible/tests/render-templates.yml]
  modified:
    - deploy/ansible/roles/gaia/templates/gaia-config.yaml.j2
    - deploy/ansible/roles/gaia/templates/logrotate.conf.j2
    - deploy/ansible/roles/gaia/tasks/preflight.yml
    - deploy/ansible/tests/run-role-tests.sh
key-decisions:
  - "log_request and log_response also go through | bool | lower (same class as the audit switch; `-e gaia_audit_log_request=no` would otherwise render `no`)"
  - "W1 negative half edits only a copy of deploy/ansible under the test temp dir (awk drops the three-line preflight import); the real main.yml is untouched"
requirements-completed: [DOCS-04, INTEG-01]
coverage:
  - id: D1
    description: "-e gaia_audit_enabled=false renders no audit block, no hmac_key line and no placeholder key; the guard and the template agree (GO-02)"
    requirement: DOCS-04
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#R1,R2"
        status: pass
    human_judgment: false
  - id: D2
    description: "-e gaia_logrotate_compress=false renders no compress directive (control render keeps it)"
    requirement: DOCS-04
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#R3"
        status: pass
    human_judgment: false
  - id: D3
    description: "HMAC guard refuses 32+ character keys with fewer than 8 distinct characters, and never prints the key (GO-06)"
    requirement: INTEG-01
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#G10,G5"
        status: pass
    human_judgment: false
  - id: D4
    description: "site.yml with --tags service lists the HMAC guard; a copy without the import does not (GO-08 wiring)"
    requirement: INTEG-01
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#W1"
        status: pass
    human_judgment: false
duration: 20min
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 40: Ansible audit switch agreement, weak-key guard, wiring test Summary

**`-e gaia_audit_enabled=false` now turns audit logging off in the rendered config as well as in the HMAC guard (both use `| bool`), the guard refuses keys with fewer than 8 distinct characters, and a role test proves the guard still runs under `--tags service`.**

## Performance

- **Duration:** about 20 min
- **Started:** 2026-12-19T13:01Z
- **Completed:** 2026-12-19T13:21Z
- **Tasks:** 2
- **Files modified:** 5 (1 created, 4 modified)

## Accomplishments
- GO-02: `gaia-config.yaml.j2` tests `gaia_audit_enabled | bool`; before, the guard used the bool filter and skipped, while the template tested the raw string "false" (truthy) and rendered the audit block with the placeholder key.
- Same class fixed: `logrotate.conf.j2` tests `gaia_logrotate_compress | bool`; `log_request` and `log_response` are coerced with `| bool | lower`. The other two templates (gaia.service.j2, gaia-backup.sh.j2) have no `{% %}` blocks, so there was nothing to coerce.
- GO-06: the guard requires at least 8 distinct characters (`string | list | unique | list | length`); the fail message names the rule and still interpolates no key.
- GO-08 wiring: W1 runs `--list-tasks --tags service site.yml` against the production inventory and finds the guard task; the same run on a copy with the import removed does not list it.
- `tests/render-templates.yml` renders the four templates with the role defaults and vars (no root, no systemd, config render `no_log`).

## RED results (tests written first, run against the unmodified code)

- R1 failed on the old template: `FAIL R1: audit off still renders an audit: block`.
- R3 failed on the old template: `FAIL R3: compress false still renders a compress directive`.
- R2 passed before and after (it is the audit-on control: block present, key present, mode 0600).
- G10 failed on the old guard: `FAIL G10: low-variety key 1 was let through; low-variety key 2 was let through; low-variety key 3 was let through;` (32 zeros, `abcd` x 8, 7 distinct characters repeated to 40).
- W1 passed from the start for the positive half (the wiring is intact); its negative half proves it can fail (the copy without the import lists 0 guard tasks).

## Task Commits

1. **Task 1: Render the config template in a test; audit off means no audit block (GO-02)** - `b398476` (fix)
2. **Task 2: Low-variety keys refused; the guard is proven wired for --tags service (GO-06, GO-08)** - `9a9d413` (fix)

**Plan metadata:** committed with this SUMMARY (docs).

## Files Created/Modified
- `deploy/ansible/tests/render-templates.yml` - role-test play: include_vars of defaults/ and vars/, renders the four templates into `test_dir`.
- `deploy/ansible/roles/gaia/templates/gaia-config.yaml.j2` - `{% if gaia_audit_enabled | bool %}`; `log_request`/`log_response` coerced.
- `deploy/ansible/roles/gaia/templates/logrotate.conf.j2` - `{% if gaia_logrotate_compress | bool %}`.
- `deploy/ansible/roles/gaia/tasks/preflight.yml` - fourth condition (8 distinct characters), comment and message updated.
- `deploy/ansible/tests/run-role-tests.sh` - run_render helper, R1-R3, G10, W1; header comment lists the new cases.

## Decisions Made
- Coerced `log_request`/`log_response` too (same bug class, no behaviour change for real booleans).
- The G10 case reports one `ok G10` line for its three keys (the plan's verify greps for exactly that line); a failure lists which key was let through, without printing any key.

## Deviations from Plan

None - plan executed exactly as written. (The `log_request`/`log_response` coercion is covered by the plan's instruction to check the templates for any other raw boolean test and coerce it.)

## Issues Encountered
- The host's ansible-core is 2.19.2 and was left unchanged (`ansible-playbook --version` reports core 2.19.2 after the run); `ansible-playbook --syntax-check site.yml` passes.
- Not covered here and left as is: `deploy/ansible/README.md` (lines 13, 80, 218, 308) still describes the key rule without the 8-distinct-characters condition. It is not in this plan's file list; a later docs plan can add the sentence. The guides were left unchanged per the user's decision.

## Verification
- `bash deploy/ansible/tests/run-role-tests.sh` prints 23 `ok` lines including R1, R2, R3, G10, W1 and ends with `role-tests-ok`.
- Task 1 and Task 2 `<automated>` commands each printed `task1-ok` / `task2-ok`; `git diff HEAD -- deploy/ansible/roles/gaia/tasks/main.yml` is empty (the real main.yml is untouched).
- Acceptance greps: `gaia_audit_enabled | bool` 1, `gaia_logrotate_compress | bool` 1, `| unique` 1, `--list-tasks` 4.
- Docker was not used. No package was installed.

## Known Stubs
None.

## Threat Flags
None. T-03-97 (template and guard agree), T-03-98 (weak keys) and T-03-99 (tests print no key; the config render is no_log) are mitigated as planned.

## Next Phase Readiness
- Ready for the rest of gap round 2; nothing here blocks another plan.

## Self-Check: PASSED
- Created file present: deploy/ansible/tests/render-templates.yml
- Commits present on this branch: b398476, 9a9d413 (`git merge-base --is-ancestor` both true)

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-19*
