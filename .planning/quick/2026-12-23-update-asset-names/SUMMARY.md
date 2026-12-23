---
quick: 2026-12-23-update-asset-names
status: complete
subsystem: cli
tags: [update, release, bugfix]
key-files:
  created: []
  modified:
    - apps/gaia/cmd/version_check.go
    - apps/gaia/cmd/version_check_test.go
    - deploy/ansible/update.yml (usage comment)
key-decisions:
  - "gaia update follows the release file names (no leading v); the release files keep theirs, because the README, the docs guides, the Ansible role and the harness all use them"
  - "One function builds the archive name for the install, the printed commands and the error hint, and a test renders the name_template in .goreleaser.yaml to compare"
  - "Downloads get five minutes; the 10-second limit for the version check also covered the 9 MB archive"
---

# Quick task: gaia update looks for the release files that exist

It was made without the GSD commands, which were not available in the session.

## Observations (not changed)

- v0.0.1 and older cannot update themselves: they look for the wrong names. They need the README's install commands once.
- `gaia update` only sees full releases, so it never offers a release candidate.
- `go test` can reuse a cached pass when only `.goreleaser.yaml` changed, because that file is outside the Go module. `readme-install.test.mjs` checks the same template without a cache.
