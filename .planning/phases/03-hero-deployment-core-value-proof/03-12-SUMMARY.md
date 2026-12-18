---
phase: 03-hero-deployment-core-value-proof
plan: 12
subsystem: docs
tags: [ansible, ansible-core, guide-runner, systemd, deployment, role-fix]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "Plan 05 role that ends with an unlocked daemon; Plan 18 truthful playbook messages, inventories and README"
  - phase: 03-hero-deployment-core-value-proof
    provides: "Plan 11 env: systemd guide runner, Debian 12 + systemd image, the `ansible` download key"
provides:
  - "/deployment/ansible guide: 11 runnable blocks from a virtual environment with ansible-core 2.19.15 to a client reading a secret after a re-run and a restart"
  - "run spec deployment-ansible (env: systemd, 1500 s budget)"
  - "Role fixes found by the first real run of the role: acl and cron are installed on minimal hosts"
  - "/deployment/ansible published after systemd in the Deployment nav and in urls.manifest"
affects: [03-19, 03-20, harness/core-value, release (Plan 14: the guide downloads the role from the release tag)]

actuals:
  tokens: 4800
  tasks: 3
  commits: 2
plan_head_before: 62ff9e19b0f0e9cfacc5f64e0618dc0e5919154f
plan_head_after: a945be4b225a1d4e0c3f4a8ae6aa777eb53084a4

tech-stack:
  added: ["ansible-core 2.19.15 (virtual environment inside the guide container only)"]
  patterns:
    - "Guide that runs a role against its own systemd container: inventory `[gaia_servers]` with `localhost ansible_connection=local`, role tree and stamped binary pre-placed by the runner"
    - "Secrets enter Ansible only through a umask 077 variables file passed with -e @file; values are built with printf and command substitution, never echoed"

key-files:
  created:
    - apps/docs/content/deployment/ansible.md
    - apps/docs/data/guides/deployment-ansible.yaml
  modified:
    - deploy/ansible/roles/gaia/tasks/main.yml
    - deploy/ansible/roles/gaia/tasks/backup.yml
    - deploy/ansible/README.md
    - apps/docs/content/deployment/_meta.js
    - apps/docs/content/deployment/index.md
    - apps/docs/urls.manifest

key-decisions:
  - "Pin ansible-core 2.19.15, not 2.19.2 (user decision at Task 1, see Deviations)"
  - "The guide keeps the daemon on 127.0.0.1:50051 with -e gaia_listen_addr; the role default 0.0.0.0:50051 is explained in prose with gaia_server_name for other hosts"
  - "The role installs acl and cron itself instead of the CI image carrying them, so the guide proves the role on a minimal host"

requirements-completed: [DOCS-04, INTEG-01]

coverage:
  - id: D1
    description: "Ansible guide runs from install of ansible-core to a client fetching its secret, through a second play run and a restart that unlocks again"
    requirement: DOCS-04
    verification:
      - kind: e2e
        ref: "node apps/docs/scripts/run-guide.mjs deployment-ansible --binary bin/guide/gaia-darwin-arm64 --linux-binary bin/guide/gaia-linux-arm64 (11 blocks, PASS deployment-ansible)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Second play run on the same host reports failed=0 and leaves the daemon unlocked"
    requirement: DOCS-04
    verification:
      - kind: e2e
        ref: "deployment-ansible block 6 (expected lines failed=0 and Gaia daemon status: unlocked)"
        status: pass
    human_judgment: false
  - id: D3
    description: "Neither the passphrase nor the audit key appears on a command line; no inline value, no --unsafe"
    requirement: INTEG-01
    verification:
      - kind: other
        ref: "grep -c -E 'gaia_passphrase=|GAIA_PASSPHRASE=|--unsafe' apps/docs/content/deployment/ansible.md prints 0"
        status: pass
    human_judgment: false
  - id: D4
    description: "/deployment/ansible is published after systemd, listed in urls.manifest, and the docs build and 275 tests pass"
    requirement: DOCS-04
    verification:
      - kind: unit
        ref: "npm --prefix apps/docs test (275 pass, 0 fail) and npm --prefix apps/docs run build; apps/docs/out/deployment/ansible.md is non-empty"
        status: pass
    human_judgment: false
  - id: D5
    description: "Prose quality and ordering of the Ansible guide for a human reader"
    requirement: DOCS-04
    verification: []
    human_judgment: true
    rationale: "Tests prove the commands run and the output matches; whether the explanations read well and the Vault advice is clear is a human judgement"

duration: 70min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 12: Ansible guide Summary

**`/deployment/ansible` is published and executed: a pinned ansible-core 2.19.15 in a virtual environment runs the repository's role against a booted systemd container, a second run reports `failed=0`, and after a restart a registered client reads its secret over mTLS.**

## Performance

- **Duration:** about 70 min (the first run of the role took two fix rounds)
- **Started:** 2026-12-18T20:12:00Z (approximate)
- **Completed:** 2026-12-18T21:25:00Z
- **Tasks:** 3 (Task 1, the package-legitimacy checkpoint, was answered by the user before this run started)
- **Files modified:** 8 (2 new)

## Accomplishments

- Guide with 11 `sh` blocks: venv and `pip install ansible-core==2.19.15` (version line checked), role download marker, a 0600 variables file built with `printf` (mode `600` checked), the play (`failed=0`), `gaia status` unlocked, the play again (`failed=0` plus unlocked), restart and bounded poll, client registration with a policy and bundle hand-off, seed import and removal, and `gaia exec` printing `database_url has 38 characters` as the last output.
- Prose lists what the role does (user and directories, passphrase file from a variable with `no_log`, certificates with owner-only keys, first-run init, unit with `GAIA_PASSPHRASE_FILE`, `RestartPreventExitStatus=3`, `TimeoutStopSec=10s`, start and unlocked poll) and shows Ansible Vault in a `text` fence that is not run.
- Run spec `deployment-ansible` with `env: systemd`, `timeout_seconds: 1500`, `teardown: sudo systemctl stop gaia || true`.
- The first real run of the role (never run before, Plans 05 and 18 had only a syntax check) found two failures on a minimal Debian 12 host, both fixed in the role (below).
- Nav order Overview, Docker Compose, systemd, Ansible; index entry; `/deployment/ansible` in the append-only manifest.

## Task Commits

1. **Task 1: package legitimacy checkpoint** - answered by the user before this run (pin 2.19.15), no commit
2. **Task 2: the Ansible guide, its run spec and the role fixes** - `a1261cf` (feat)
3. **Task 3: publish /deployment/ansible** - `a945be4` (feat)

## Files Created/Modified

- `apps/docs/content/deployment/ansible.md` - the DOCS-04 guide (11 runnable blocks)
- `apps/docs/data/guides/deployment-ansible.yaml` - run spec, systemd environment
- `deploy/ansible/roles/gaia/tasks/main.yml` - installs `acl` (apt with cache update on Debian, package on RHEL) before the first `become_user: gaia` task
- `deploy/ansible/roles/gaia/tasks/backup.yml` - installs `cron` (`cronie` on RHEL) before the cron task
- `deploy/ansible/README.md` - target requirements name the two packages the role installs
- `apps/docs/content/deployment/_meta.js`, `index.md`, `apps/docs/urls.manifest` - publication

## Decisions Made

See `key-decisions`. The variables-file values are 32 random bytes, base64-encoded, the same shape the systemd guide uses for its passphrase. The guide mentions the optional collections only by naming `requirements.yml`; no collection is installed and no `ansible-galaxy` command is run or written.

## Deviations from Plan

### User-approved deviation

**1. [User decision at Task 1] ansible-core pinned to 2.19.15 instead of 2.19.2**
- **Found during:** Task 1 (package legitimacy checkpoint, answered by the user via the orchestrator)
- **Issue:** The orchestrator's PyPI lookup on 2026-12-18 found 2.19.2 is a genuine Ansible Project release (uploaded 2025-09-08, not yanked, source github.com/ansible/ansible) but carries CVE-2026-11332 / GHSA-w8p5-mx5w-cpqj (argument injection in `ansible-galaxy role install`), fixed in 2.19.11 and later. 2.19.15 was uploaded 2026-11-02, is not yanked in the listing and is the last 2.19 release PyPI lists. The user saw this and approved 2.19.15.
- **Fix:** The guide pins `ansible-core==2.19.15` and expects `ansible-playbook [core 2.19.15]`. The plan's acceptance grep for `ansible-core==2.19.2` was applied as `ansible-core==2.19.15` (count 1). The install happens only in the virtual environment inside the guide container; the host's ansible-core 2.19.2 was not touched.
- **Files modified:** `apps/docs/content/deployment/ansible.md`
- **Committed in:** `a1261cf`

### Auto-fixed Issues

**2. [Rule 1 - Bug] Role failed on a minimal Debian host: no `setfacl`**
- **Found during:** Task 2, first run of the guide
- **Issue:** `Generate Gaia certificates` (the first task with `become_user: gaia`) failed with "Failed to set permissions on the temporary files Ansible needs to create when becoming an unprivileged user (... chmod: invalid mode: 'A+user:gaia:rx:allow')". Ansible falls back through ACL methods and ends at a BSD form when `setfacl` (package `acl`) is absent. This is not specific to 2.19.15: the role had never been run before (Plans 05 and 18 verified syntax only), so no earlier run under 2.19.2 existed to compare with, and the cause is a missing package, documented by Ansible for any managed node.
- **Fix:** `main.yml` installs `acl` before the service user is created: `ansible.builtin.apt` with `update_cache` and `cache_valid_time: 3600` on Debian, `ansible.builtin.package` on RHEL. README target requirements updated.
- **Files modified:** `deploy/ansible/roles/gaia/tasks/main.yml`, `deploy/ansible/README.md`
- **Verification:** second run got past certificates, init, unit and the unlock poll
- **Committed in:** `a1261cf`

**3. [Rule 1 - Bug] Role failed on a minimal Debian host: no `crontab`**
- **Found during:** Task 2, second run of the guide
- **Issue:** `Create cron job for daily backups` failed with `Failed to find required executable "crontab"` because `gaia_backup_enabled` defaults to true and the image has no cron.
- **Fix:** `backup.yml` installs `cron` (`cronie` on RHEL) before the cron task; the guide's step 5 names both packages and says how to turn the backup off.
- **Files modified:** `deploy/ansible/roles/gaia/tasks/backup.yml`, `deploy/ansible/README.md`, `apps/docs/content/deployment/ansible.md`
- **Verification:** third run passed all 11 blocks
- **Committed in:** `a1261cf`

---

**Total deviations:** 1 user-approved, 2 auto-fixed (both Rule 1). The role files are outside the plan's `files_modified`, but both failures block the plan's goal (the fixed role proven end to end in CI) and cannot be avoided in the guide without hiding a real gap for readers on minimal hosts.
**Impact on plan:** the role and README changed by 42 lines; the Debian 12 image of Plan 11 is unchanged, so the guide proves the role on a minimal host.

## Issues Encountered

- Task 3's build fails the first time by design (`check-urls` rule 2: a built page missing from `urls.manifest`); `npm run urls:update` adds the line and the second build passes.
- The role download in the reader's block fetches the source archive of tag `v0.0.1-rc.17`. No existing tag contains the fixed role (the role commits `e15646d`, `718013f` and `2c06b1f` are after it), so a reader who follows the page before the release tag is flipped (Plan 14, `data/release.yaml`) would get the old role. CI is unaffected because the runner replaces that block with the repository tree. The flag belongs to the release step, as with every other guide that downloads a released binary.
- The tool output of this environment truncated long file reads, so files were read in ranges; no effect on the work.

## Authentication Gates

None. The Task 1 package check was a human-verify checkpoint, answered before this run.

## Known Stubs

None.

## Threat Flags

None. The guide adds no network endpoint or trust boundary beyond the threat model: pip from PyPI (T-03-SC, gated and pinned, venv only), a 0600 variables file (T-03-33), the role downloaded from the tag archive over HTTPS (T-03-34). The role now installs two distro packages (`acl`, `cron`) from the host's own repositories.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

All three deployment guides are published in order. Plan 14 must flip `data/release.yaml` to a tag that contains the fixed role (and the `acl` and `cron` tasks), or the reader's download block fetches the older role. A full guide run takes about 2 minutes on arm64 Docker Desktop, almost all of it the pip install of ansible-core and the apt installs.

## Self-Check: PASSED

- `apps/docs/content/deployment/ansible.md`, `apps/docs/data/guides/deployment-ansible.yaml`: present
- Commits `a1261cf` and `a945be4`: present in this branch
- Guide run: `PASS deployment-ansible`; docs tests 275 pass, 0 fail; docs build green; `/deployment/ansible` in `apps/docs/urls.manifest`; `apps/docs/out/deployment/ansible.md` non-empty
- Acceptance greps: `ansible-core==2.19.15` 1, `# step: download ansible=./gaia-ansible` 1, `gaia_passphrase=|GAIA_PASSPHRASE=|--unsafe` 0
- No gaia-guide containers left behind

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-18*
