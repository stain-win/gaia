---
phase: 03-hero-deployment-core-value-proof
plan: 05
subsystem: infra
tags: [ansible, systemd, passphrase-file, mtls, deployment]

requires:
  - phase: 01-daemon-lifecycle
    provides: "`gaia start`, `gaia init --passphrase-file --auto-certs`, GAIA_PASSPHRASE_FILE, exit status 3 on unlock failure"
provides:
  - "Ansible role whose single play ends with an unlocked daemon (passphrase file, init once, start, unlocked poll)"
  - "Unit template with `start`, GAIA_PASSPHRASE_FILE, RestartPreventExitStatus=3, TimeoutStopSec=10s"
  - "Owner-only key model: admin key 0600, certs directory 0750, no gaia_admin_users group"
  - "Pinned download: gaia_tag (v-prefixed) and gaia_file_version build the real release asset URL"
affects: [03-12 Ansible guide, 03-18 operator surface (ansible.cfg, site.yml, inventories, README, deploy/systemd/gaia.service)]

actuals:
  tokens: 5700
  tasks: 2
  commits: 2

plan_head_before: 7766db9ebd723d64f262e044650dcf4d7bbf9ec7
plan_head_after: 718013f35c62273a3acb5ee684054333aba82dc7

tech-stack:
  added: []
  patterns:
    - "Optional Ansible features are included with include_tasks (plus apply: tags) so the default play parses with no collection installed"
    - "Secrets cross the controller to host boundary only through a 0600 file written with no_log: true"
    - "A Type=simple unit is not proof of readiness: poll `gaia status` for `unlocked`"

key-files:
  created: []
  modified:
    - deploy/ansible/roles/gaia/templates/gaia.service.j2
    - deploy/ansible/roles/gaia/defaults/main.yml
    - deploy/ansible/roles/gaia/tasks/service.yml
    - deploy/ansible/roles/gaia/tasks/main.yml
    - deploy/ansible/roles/gaia/tasks/certificates.yml
    - deploy/ansible/roles/gaia/tasks/docker_acl.yml
    - deploy/ansible/roles/gaia/tasks/configure.yml
    - deploy/ansible/roles/gaia/tasks/install.yml
    - deploy/ansible/roles/gaia/vars/main.yml

key-decisions:
  - "Passphrase handling follows D-06: gaia_passphrase has no default, is written to a 0600 file owned by the service user, and every task touching it sets no_log: true"
  - "D-25 applied in full: admin key 0600, certs directory 0750, gaia_admin_users removed from the role (inventories and README are Plan 18)"
  - "A flush_handlers meta task runs before the start and unlock poll so no queued restart bounces the daemon after it was confirmed unlocked"
  - "gaia_version has an empty default and the role asserts it is set and has no leading v; there is no latest lookup (every release is a pre-release)"
  - "The config file mode moved from 0640 to 0600 so no file in the role is group-readable"

patterns-established:
  - "include_tasks with apply: tags for optional, collection-dependent task files"
  - "Role-internal derived vars (gaia_tag, gaia_file_version, gaia_download_base_url) live in vars/main.yml; operator knobs live in defaults/main.yml"

requirements-completed: [DOCS-04, INTEG-01]

coverage:
  - id: D1
    description: "The role's unit runs `gaia start` with GAIA_PASSPHRASE_FILE, RestartPreventExitStatus=3 and TimeoutStopSec=10s"
    requirement: DOCS-04
    verification:
      - kind: other
        ref: "plan Task 1 automated verify (grep of gaia.service.j2 plus ansible-playbook --syntax-check with an empty collections path) printed role-service-ok"
        status: pass
    human_judgment: false
  - id: D2
    description: "service.yml writes a 0600 no_log passphrase file, runs gaia init once (creates:), starts the unit and polls gaia status for unlocked"
    requirement: DOCS-04
    verification:
      - kind: other
        ref: "plan Task 1 automated verify and acceptance greps (creates:, no_log: true, include_tasks count)"
        status: pass
    human_judgment: true
    rationale: "Syntax-check and greps prove structure only. The end-to-end claim (a play against a fresh systemd host ends unlocked) is exercised by the CI Ansible job in Plan 12, not on this macOS host."
  - id: D3
    description: "Every key the role writes is owner-only, gaia_admin_users is gone from the role, and the download URL matches real release assets"
    requirement: INTEG-01
    verification:
      - kind: other
        ref: "plan Task 2 automated verify printed role-perms-ok; rendered URL https://github.com/stain-win/gaia/releases/download/v0.0.1-rc.17/gaia_0.0.1-rc.17_Linux_x86_64.tar.gz"
        status: pass
    human_judgment: false

duration: 9min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 05: Ansible role ends with an unlocked daemon Summary

**Ansible role fixed in code: one play writes a 0600 passphrase file, initialises once, starts a `gaia start` unit and polls `gaia status` until unlocked, with owner-only keys and a tag-correct pinned download.**

## Performance

- **Duration:** 9 min
- **Started:** 2026-12-18T17:33:38Z
- **Completed:** 2026-12-18T17:37:00Z
- **Tasks:** 2
- **Files modified:** 9

## Accomplishments

- The unit template calls `gaia start` (the old `daemon start` does not exist) and carries `Environment=GAIA_PASSPHRASE_FILE`, `RestartPreventExitStatus=3` and `TimeoutStopSec=10s`; hardening block unchanged.
- `tasks/service.yml` is now the whole first-run path: assert `gaia_passphrase` when the database is absent, write the 0600 file (`no_log: true`), `gaia init --passphrase-file ... --auto-certs` with `creates:` the database, template the unit, flush handlers, enable and start, then poll `gaia status` (30 retries, 2 s) until it reports `unlocked`. The reminder task that named `daemon unlock` is deleted.
- Admin key is written 0600, certs directory 0750, and every `gaia_admin_users` reference (defaults, group task, Docker ACL branches) is gone from the role.
- `install.yml` no longer queries `releases/latest`; it asserts an explicit `gaia_version` without a leading `v`. `vars/main.yml` derives `gaia_tag` (`v`-prefixed) and `gaia_file_version`; the rendered URL for `0.0.1-rc.17` is `.../download/v0.0.1-rc.17/gaia_0.0.1-rc.17_Linux_x86_64.tar.gz`, matching real assets.
- The optional Docker ACL, firewall and backup task files are `include_tasks` (with `apply: tags`), so `--syntax-check` passes with an empty collections path.
- `gaia_server_name` is passed to `gaia certs generate --server-name` when non-empty (`localhost` stays in the SANs).

## Task Commits

1. **Task 1: One play ends unlocked** - `e15646d` (feat)
2. **Task 2: Owner-only admin key, no admin-users group, download URL that resolves** - `718013f` (fix)

**Plan metadata:** committed with this SUMMARY (docs: complete plan)

## Files Created/Modified

- `deploy/ansible/roles/gaia/templates/gaia.service.j2` - unit with `start`, passphrase env, exit-status and stop-timeout settings
- `deploy/ansible/roles/gaia/defaults/main.yml` - explicit `gaia_version`, `gaia_passphrase_file`, `gaia_server_name`, `gaia_service_started: true`; admin users variable removed
- `deploy/ansible/roles/gaia/tasks/service.yml` - passphrase file, first-run init, start, unlocked poll
- `deploy/ansible/roles/gaia/tasks/main.yml` - admin group task removed, certs directory 0750, dynamic includes
- `deploy/ansible/roles/gaia/tasks/certificates.yml` - 0600 admin key, 0750 directory, `--server-name`, new permission-model comment
- `deploy/ansible/roles/gaia/tasks/docker_acl.yml` - admin-users branches and 01770 removed; admin key protected from the docker ACL
- `deploy/ansible/roles/gaia/tasks/configure.yml` - certs directory 0750, config file 0600
- `deploy/ansible/roles/gaia/tasks/install.yml` - version assertion, no latest lookup, skip rule compares `gaia_file_version`
- `deploy/ansible/roles/gaia/vars/main.yml` - `gaia_tag`, `gaia_file_version`, download URL builders

## Decisions Made

- Followed the plan for the passphrase and key model (D-06, D-25). The first-run assertion keeps `no_log: true` as the threat register requires; its failure output is therefore censored by Ansible, so the task name states the fix ("Ansible Vault or -e @file") for operators.
- Added `meta: flush_handlers` before enabling and starting the unit. Without it the `restart gaia` handlers queued by install, configure and the unit template would run at the end of the play, after the poll, and leave the daemon mid-unlock when the play ends.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 3 - Blocking] Config file mode 0640 changed to 0600**
- **Found during:** Task 2 (verify command)
- **Issue:** Task 2's automated verify runs `! grep -R -E '"0640"' roles`, but `configure.yml` deployed `gaia-config.yaml` with mode `"0640"` (it holds the audit HMAC key), so the verify could not pass. The Flagged Assumptions said the HMAC key "stays in the 0640 config file".
- **Fix:** Set the config file to `0600`. Only the service user reads it (daemon and `sudo -u gaia` CLI), and with no admin group there is no group reader, so this is consistent with D-25 and safer.
- **Files modified:** `deploy/ansible/roles/gaia/tasks/configure.yml`
- **Verification:** `role-perms-ok` printed; no `"0640"` left under `roles`.
- **Committed in:** 718013f

**2. [Rule 2 - Missing Critical] Docker ACL no longer exposes the admin key**
- **Found during:** Task 2 (docker_acl.yml)
- **Issue:** The recursive `setfacl -R -m g:docker:rX` over the certs directory also grants the docker group read on `gaia_client.key`; only `ca.key` and `server.key` were stripped. That defeats D-25 when the optional ACL feature is on.
- **Fix:** Added tasks that remove the docker ACL entry from `gaia_client.key` and keep it 0600; updated the summary message.
- **Files modified:** `deploy/ansible/roles/gaia/tasks/docker_acl.yml`
- **Verification:** syntax-check passes; no group-readable key mode remains.
- **Committed in:** 718013f

**3. [Rule 2 - Missing Critical] Flush handlers before the unlock poll**
- **Found during:** Task 1 (service.yml)
- **Issue:** See Decisions Made; queued restarts would fire after the poll.
- **Fix:** `ansible.builtin.meta: flush_handlers` after the unit is templated and systemd reloaded.
- **Files modified:** `deploy/ansible/roles/gaia/tasks/service.yml`
- **Committed in:** e15646d

---

**Total deviations:** 3 auto-fixed (1 blocking, 2 missing critical)
**Impact on plan:** All three needed for the plan's own truths (owner-only keys, play ends unlocked). No scope creep.

## Issues Encountered

- The role was verified with `ansible-playbook --syntax-check` and by rendering the download URLs, the unit template and the `certs generate` command locally. The play itself was not run: this host is macOS and the role needs a systemd Linux host. The end-to-end run is the CI job that Plan 12 adds.
- Between the two task commits the Docker ACL file still referenced the removed `gaia_admin_users`; only the Task 2 commit leaves the role fully consistent.

## Authentication Gates

None.

## Known Stubs

None.

## Threat Flags

None. The only permission changes narrow access (config file 0640 to 0600, admin key 0640 to 0600, certs directory 01770 to 0750).

## User Setup Required

None - no external service configuration required. Operators supply `gaia_passphrase` (Vault or `-e @file`) and `gaia_version` when they run the play; Plan 12 documents this.

## Next Phase Readiness

- Plan 18 still owns `ansible.cfg`, `site.yml` closing messages, the two inventories (`gaia_admin_users` remains in both `group_vars/all.yml`), `README.md` (documents `gaia_admin_users`, `01770`, `daemon unlock`) and `deploy/systemd/gaia.service`, which needs the same four unit changes.
- Plan 12 (Ansible guide and CI job) can now document and run a play that ends unlocked.

## Self-Check: PASSED

- All nine modified files exist on disk; commits `e15646d` and `718013f` are ancestors of HEAD; `git rev-list --count 7766db9..HEAD` is 2 before this SUMMARY commit.
- Task 1 and Task 2 automated verify commands print `role-service-ok` and `role-perms-ok`; all acceptance criteria hold (0 `gaia_admin_users`, 0 `"0640"` in certificates.yml, 4 `include_tasks`, 1 `creates:`, `gaia_file_version` present).

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-18*
