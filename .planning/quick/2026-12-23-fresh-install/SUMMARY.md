---
quick: 2026-12-23-fresh-install
status: complete
subsystem: deploy, cli, docs
tags: [ansible, install, release, bugfix]
key-files:
  created:
    - deploy/ansible/roles/gaia/tasks/archive_checksum.yml
    - deploy/ansible/roles/gaia/tasks/installed_version.yml
    - deploy/ansible/tests/archive-checksum.yml
    - deploy/ansible/tests/installed-version.yml
    - scripts/set-release-pins.sh
    - apps/gaia/cmd/root_test.go
  modified:
    - apps/gaia/cmd (clients, dev, root)
    - deploy/ansible (role, inventories, README, role tests)
    - apps/docs (guides, release.yaml, release-pin and shipped-surfaces tests)
    - README.md, apps/gaia/README.md, libs/*/README.md, examples
key-decisions:
  - "The Ansible role looks a checksum up by splitting the line, not with a regular expression: Ansible does not unescape a doubled backslash in a block scalar, so the old pattern never matched and no release could be installed"
  - "The role compares the whole installed version: 0.0.1 is a substring of 0.0.1-rc.17, so that upgrade was skipped"
  - "clients register checks the output directory before it calls the daemon, because the daemon returns the key once and refuses a second registration"
  - "The version pins move together with `make release-pins VERSION=x.y.z`, in the commit to be tagged; release-pin.test.mjs fails when one is left behind"
---

# Quick task: what a fresh install of v0.0.1 runs into

v0.0.1 was installed by the README, the quickstart and the Ansible role (on a host with systemd), and used from setup to backup. It was made without the GSD commands, which were not available in the session.

## Observations (not changed)

- The guide runner places the binary for the Ansible guide, so CI never runs the role's download. The role tests now cover the checksum lookup and the version check.
- No command or TUI screen revokes a client; only the `RevokeClient` RPC does.
- `gaia doctor` run as the admin reports a failed `policy.access` on a healthy install, because the admin identity has no policy.
- The Go, npm and Rust READMEs described methods that the clients no longer have.
