---
created: 2026-12-28
source: Phase 04 verification and security audit
severity: minor
area: docs, guide runner
resolves_phase:
---

# Small follow-ups from phase 04

- An interrupted guide run leaves its sandbox behind, with keys and a passphrase file in it. Details:
  `.planning/phases/04-language-reference-integrations/deferred-items.md`.
- `consuming-gaia-secrets-rust-actix/SKILL.md` says the Rust guide "causes and fixes each certificate and key
  failure". The guide causes two: a missing certificate and an unreadable key.
- `apps/docs/test/verify-site.test.mjs:3` cites T-04-38. The threat it tests is T-04-56 in `04-SECURITY.md`.

Editing the skill or the test makes `04-VERIFICATION.md` stale, so do it after phase 04 is closed.
