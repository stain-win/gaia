---
created: 2026-12-28
source: Phase 04 (plan 04-05, assumption A8; recorded by plan 04-13)
severity: minor
area: Rust client library dependencies
resolves_phase:
---

# The Rust client is on `tonic` 0.11, which holds `rustls-webpki` 0.102.x

## What happened

`libs/rust` depends on `tonic = "0.11"`. In `examples/rust-actix/Cargo.lock` that
resolves to tonic 0.11.0, rustls 0.22.4 and rustls-webpki 0.102.8, and
advisories are published against that webpki version.

Plan 04-05 read the two that came up and found neither reachable:

- RUSTSEC-2026-0049: faulty matching of CRL distribution points.
- RUSTSEC-2026-0104: a panic while parsing a CRL ("Applications that do not use
  CRLs are not affected").

tonic builds the client with
`ClientConfig::builder().with_root_certificates(roots)`, and rustls 0.22.4 makes
that verifier with `WebPkiServerVerifier::new_without_revocation`, so it holds no
CRL. Neither tonic's nor gaia-client's sources mention CRLs or revocation. The
client therefore never parses or consults a CRL.

That reading covers these two advisories and these versions only. It has to be
redone for any new advisory, and for any change that turns on revocation.

## What a fix would look like

Move `libs/rust` to a `tonic` release built on a rustls that uses a maintained
`rustls-webpki` line, together with the matching `prost` and `tonic-build`
versions. Which release that is was not checked; read tonic's changelog. It is a
breaking upgrade in the generated code and the TLS setup, so the bindings have to
be regenerated (`scripts/regenerate-rust-proto.sh`), and the example and its
lock file moved after the release.

The same upgrade is a chance to keep the cause of a TLS error
(`.planning/phases/04-language-reference-integrations/deferred-items.md`).
