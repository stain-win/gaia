---
quick: 2026-12-23-install-guide-import-names
status: complete
subsystem: docs, daemon, cli
tags: [readme, import, exec, bugfix]
key-files:
  created:
    - apps/docs/test/readme-install.test.mjs
    - apps/gaia/cmd/exec_test.go
  modified:
    - README.md
    - apps/gaia/cmd/{exec,secrets}.go
    - apps/gaia/daemon/grpc_service.go
    - proto/gaia.proto (comments only)
key-decisions:
  - "The README asks for the newest release, release candidates included, because releases/latest is a 404 until a full release exists"
  - "ImportSecrets applies the AddSecret name checks, lists the offending names (at most 10, never a value) and writes nothing"
  - "gaia exec keeps its documented GAIA_NAMESPACE_KEY names by default; --no-namespace is opt-in and refuses to run when two secrets would share a name"
---

# Quick task: README install commands, import name checks, plain names for exec

It was made without the GSD commands, which were not available in the session.

## Behaviour change

A database that already holds names such as `DATABASE_URL` keeps serving them, but an export of it can no longer be imported, with or without `--overwrite`, until those names follow the rules.

## Observations (not changed)

- `gaia update` also asks for releases/latest, so it fails while every release is a release candidate.
- The Ansible hint of `gaia update` and the comment in `deploy/ansible/update.yml` pass `gaia_version` with a leading `v`, which the role rejects.
- The README's exec example uses `gaia secrets add`, which does not exist.
- `gaia dev --seed` does not check names.
