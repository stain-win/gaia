---
phase: 03-hero-deployment-core-value-proof
plan: 11
subsystem: docs
tags: [systemd, guide-runner, docs, deployment, privileged-container, heredoc-tee]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "Plan 18 fixed deploy/systemd/gaia.service (gaia start, GAIA_PASSPHRASE_FILE, RestartPreventExitStatus=3, TimeoutStopSec=10s)"
  - phase: 03-hero-deployment-core-value-proof
    provides: "Plan 16 guide runner, heredoc assets test, release pin"
  - phase: 03-hero-deployment-core-value-proof
    provides: "Plan 07 /deployment section and Compose guide conventions"
provides:
  - "Guide runner env: systemd, which runs every block in a privileged Debian 12 container booted with systemd, as a non-root sudo user (D-18)"
  - "heredocPayloads reads the `[sudo [-u user]] tee <target> [> /dev/null] <<'EOF'` form"
  - "/deployment/systemd guide, 13 blocks, executed end to end including a restart that unlocks again"
  - "run spec deployment-systemd with the unit file asset check"
affects: [03-12 ansible guide (reuses env: systemd, the Dockerfile and the `ansible` download key placement), 03-19, 03-20]

actuals:
  tokens: 11700
  tasks: 3
  commits: 3
plan_head_before: 9990a7771353cfdbab1e690ea4667914e20026ba
plan_head_after: 80617d40027ec7f501b5c9d00a20ca9fafc1c600

tech-stack:
  added: []
  patterns:
    - "env: systemd spec: image gaia-guide-systemd:local, container gaia-guide-<spec>-<hex> labelled gaia-guide=1, docker exec -u reader per block, teardown inside then docker rm -f of that container only"
    - "Requires path checks run as root in the container, command checks as the guide user"
    - "Service-user files are written with `sudo [-u gaia] tee` heredocs; secrets move through pipes into `install -m 0600 /dev/stdin`"

key-files:
  created:
    - apps/docs/scripts/systemd-env/Dockerfile
    - apps/docs/content/deployment/systemd.md
    - apps/docs/data/guides/deployment-systemd.yaml
  modified:
    - apps/docs/scripts/lib/extract-commands.mjs
    - apps/docs/scripts/run-guide.mjs
    - apps/docs/test/extract-commands.test.mjs
    - apps/docs/content/deployment/_meta.js
    - apps/docs/content/deployment/index.md
    - apps/docs/urls.manifest

key-decisions:
  - "In an env: systemd run the `gaia` download key is the Linux binary (--linux-binary), so --binary is not required there"
  - "All specs of one chain must share an env; a mixed chain fails before anything runs"
  - "The CI host fallback is a pure, tested predicate (CI=true, Linux, systemd as init); a developer machine can never run the guide's privileged commands"
  - "The image gaia-guide-systemd:local is kept between runs (build cache); only the per-run container is removed"

requirements-completed: [DOCS-04, INTEG-01]

coverage:
  - id: D1
    description: "Runner executes env: systemd specs in a booted systemd container as a non-root sudo user"
    requirement: DOCS-04
    verification:
      - kind: command
        ref: "node apps/docs/scripts/run-guide.mjs deployment-systemd --binary bin/guide/gaia-darwin-arm64 --linux-binary bin/guide/gaia-linux-arm64 (PASS deployment-systemd)"
        status: pass
      - kind: test
        ref: "apps/docs/test/extract-commands.test.mjs (systemd env tests)"
        status: pass
    human_judgment: false
  - id: D2
    description: "heredocPayloads recognises the sudo tee and tee heredoc forms"
    requirement: DOCS-04
    verification:
      - kind: test
        ref: "apps/docs/test/extract-commands.test.mjs#heredocPayloads reads the sudo tee and tee forms next to cat"
        status: pass
    human_judgment: false
  - id: D3
    description: "The unit the guide writes equals deploy/systemd/gaia.service byte for byte"
    requirement: INTEG-01
    verification:
      - kind: test
        ref: "apps/docs/test/heredoc-assets.test.mjs (every guide spec that declares assets)"
        status: pass
    human_judgment: false
  - id: D4
    description: "Systemd guide runs from download to a client fetching its secret, through systemctl restart and an unlocked status again"
    requirement: INTEG-01
    verification:
      - kind: command
        ref: "run-guide deployment-systemd (13 blocks, last output database_url has 38 characters)"
        status: pass
    human_judgment: false
  - id: D5
    description: "/deployment/systemd is published after Docker Compose in the Deployment nav"
    requirement: DOCS-04
    verification:
      - kind: command
        ref: "npm --prefix apps/docs test (275 pass) and npm --prefix apps/docs run build; /deployment/systemd in urls.manifest and out/deployment/systemd.md"
        status: pass
    human_judgment: false
  - id: D6
    description: "Prose quality and ordering of the guide for a human reader"
    requirement: DOCS-04
    verification: []
    human_judgment: true
    rationale: "Tests prove the commands run and the output matches; whether the explanations read well is a human judgement"

duration: 40min
completed: 2026-12-18
status: complete
---

# Phase 3 Plan 11: systemd guide and runner environment Summary

**The guide runner can now execute a guide inside a booted systemd container (`env: systemd`), and `/deployment/systemd` is a published, executed guide that goes from a download to an unlocked daemon, a restart that unlocks again, and a client reading its secret over mTLS.**

## Performance

- **Duration:** about 40 min
- **Tasks:** 3
- **Files:** 9 changed, 3 of them new (plus this summary)

## Accomplishments

- `apps/docs/scripts/systemd-env/Dockerfile`: `debian:12` with systemd, sudo, curl, ca-certificates, tar, python3 and python3-venv; user `reader` with passwordless sudo; `STOPSIGNAL SIGRTMIN+3`; `CMD /sbin/init`.
- Runner: `env: systemd` builds `gaia-guide-systemd:local`, starts `gaia-guide-<spec>-<hex>` (label `gaia-guide=1`, `--privileged --cgroupns=host`, cgroup mount, tmpfs `/run` and `/run/lock`), waits up to 60 s for `systemctl is-system-running --wait` to say `running` or `degraded`, then runs each block with `docker exec -u reader -w /home/reader ... bash -euo pipefail -c`. Downloads use `docker cp`, Requires checks run in the container, teardown runs in the container and then only that container is removed. Boot took about 2 s on Docker Desktop (arm64).
- Host fallback: pure predicate `systemdHostFallbackAllowed` (CI=true, Linux, systemd as init) prints `run-guide: systemd container unavailable, using CI host`; any other machine fails with a reason that names the condition.
- `heredocPayloads` reads `cat >`, `tee`, `sudo tee` and `sudo -u <user> tee` heredocs, with optional `> /dev/null`.
- Guide `/deployment/systemd`: 13 runnable blocks (working dir, download, install, service user, passphrase piped into `install -m 0600`, certs and init guarded on the database, unit via `sudo tee`, enable and poll to unlocked, register client with policy and hand off the bundle, seed import, restart and poll again, fetch as the client). The first run passed; total run about 8 s.
- Published after Docker Compose in the nav, with an index entry and a manifest line.

## Task Commits

1. **Task 1: systemd guide environment for the runner** - `a1ff64a` (feat)
2. **Task 2: the systemd guide and its run spec** - `20abfed` (feat)
3. **Task 3: publish /deployment/systemd** - `80617d4` (feat)

## Decisions Made

See `key-decisions` above. In addition: the passphrase check block prints `600 gaia` (mode and owner) as its proof instead of anything derived from the value; the seed file is written by `sudo -u gaia tee` so the service account can read it, then removed by the same account.

## Deviations from Plan

None - plan executed as written. Two small additions beyond the plan text, neither changing behaviour: the runner rejects a chain whose specs mix `env` values, and tests cover the pure helpers (`systemdRunArgs`, `systemdExecArgs`, `systemdContainerName`, `systemdHostFallbackAllowed`) for the T-03-30 mitigation.

## Issues Encountered

- Bash and Read output was truncated by the environment for larger files; files were read in line ranges.
- The "Next steps" list links `/deployment/ansible`, as the plan requires. Plan 12 publishes that page; until it lands, the link points at a page the site does not have yet. No test in this tree checks it (the docs test run and build are green).

## Known Stubs

None.

## Threat Flags

None. The privileged container is the surface T-03-30 already covers: it runs only committed guide blocks, is named per run, labelled, never publishes a port, and is removed by name.

## Verification

- `node --test apps/docs/test/extract-commands.test.mjs apps/docs/test/heredoc-assets.test.mjs`: 49 pass, 0 fail.
- `docker build -q -t gaia-guide-systemd:local ...` printed an image id (`systemd-env-ok`).
- `node apps/docs/scripts/run-guide.mjs deployment-systemd --binary bin/guide/gaia-darwin-arm64 --linux-binary bin/guide/gaia-linux-arm64`: last line `PASS deployment-systemd`; no `gaia-guide=1` container left behind.
- `npm --prefix apps/docs test`: 275 pass, 0 fail. `npm --prefix apps/docs run build`: green, `50 published URLs match urls.manifest`.
- Acceptance greps: `gaia-guide=1` 2, `systemd-env` 2, `tee` 10 in the test file, `sudo tee /etc/systemd/system/gaia.service` 1, `env: systemd` 1, `GAIA_PASSPHRASE=|--unsafe` 0, `^/deployment/systemd$` 1 and the line is in the 03-01 URL set.

## Hand-off

- Plan 12 can set `env: systemd` and use `# step: download ansible=<path>`; in the container the tree is copied with `docker cp` and an absolute target outside `/home/reader` is placed as root with world-readable modes. The Dockerfile already carries python3-venv.
- Cleanup: this run left the image `gaia-guide-systemd:local` in the local Docker cache on purpose (shared by every systemd guide); no containers remain.

## Self-Check: PASSED

- Files exist: Dockerfile, systemd.md, deployment-systemd.yaml (found).
- Commits `a1ff64a`, `20abfed`, `80617d4` are ancestors of HEAD.
