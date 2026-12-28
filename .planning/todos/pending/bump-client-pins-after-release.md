---
created: 2026-12-28
source: Phase 04 (plan 04-13, decision D-27 and research pitfall 11)
severity: minor
area: release process
resolves_phase:
---

# After the next release, bump the client pins in one follow-up change

## What happened

`make release-pins` moves the release tag, the versions the guides state, the
Ansible inventories and the `REF=` of the example downloads. It does not move
client versions: a commit cannot contain its own Go module version, and the npm
and crates packages are published after the tag.

The next release will publish the client libraries. `release.yml` publishes to
npm and crates.io when `libs/` changed since the previous tag, and Phase 4
regenerated the Rust bindings (`libs/rust/src/proto.rs`, commit 0195c6d).

## What to do, after the release has published

In one change:

- Go: `examples/go-service/go.mod` and `go.sum`, `deploy/docker/app/go.mod`, and
  the `app/go.mod` heredoc in `apps/docs/content/deployment/docker-compose.md`.
  The commands are in `apps/docs/README.md`, "Moving a published pin after a
  release".
- npm: `examples/nextjs/package.json` and `package-lock.json`.
- Cargo: `examples/rust-actix/Cargo.toml` and `Cargo.lock`.
- The listings and the version text in the integration pages and language skills
  that state those versions. `npm --prefix apps/docs test` names the ones left.
- Remove any entry in `apps/docs/data/client-waiver.yaml` whose `version` no
  longer matches the pin.

Note for npm: the registry also holds `0.1.0`, an older release with a higher
number than the current `0.0.x` line. Keep the exact version in `package.json`.
