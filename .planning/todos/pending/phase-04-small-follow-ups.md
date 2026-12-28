---
created: 2026-12-28
source: Phase 04 verification (04-VERIFICATION.md)
severity: minor
area: docs, guide runner, examples
resolves_phase:
---

# Small follow-ups from phase 04

- An interrupted guide run leaves its sandbox behind, with keys and a passphrase file in it. Details:
  `.planning/phases/04-language-reference-integrations/deferred-items.md`.
- The `cert.valid` troubleshooting page has no case for a revoked client, although the revoked-client messages link
  to it, and its lost-certificate steps do not say to ask the operator first. Source: `apps/gaia/daemon/doctor.go`.
- `cargo fmt --check` fails at `examples/rust-actix/src/startup.rs:499`. CI does not run it.

Editing these files makes `04-VERIFICATION.md` stale, so do it after phase 04 is closed.
