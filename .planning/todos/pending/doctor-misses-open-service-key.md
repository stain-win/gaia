---
created: 2026-12-28
source: Phase 04 (plan 04-13); seen while writing the integration guides and skills
severity: minor
area: gaia doctor / client libraries
resolves_phase:
---

# A service key that other users can read is found by nothing

## What happened

`gaia doctor`'s `cert.permissions` check reads one key: the client key in the
configuration the doctor itself runs with (`certPaths(opts.Config)` in
`apps/gaia/daemon/doctor.go`), normally the administrator's own. It does not look
at the bundle of a service. None of the three client libraries (`libs/go`,
`libs/rust`, `libs/js`) rejects or warns about a key file that other users can
read, so such a key loads and works with no message.

The integration guides and skills tell the reader to keep service keys at mode
`0600`, and say that no message will tell them otherwise
(`apps/docs/content/integrations/go.md`, "Two things no message tells you").

## What a fix would look like

This is new product behaviour, so it was not added in Phase 4. Two options:

- `gaia doctor` takes a bundle directory and runs `cert.valid` and
  `cert.permissions` on it.
- The client libraries refuse, or warn about, a key with group or other bits.
  A refusal would break deployments that work today, and needs a way out on
  platforms and mounts where mode bits mean little.

A doctor change also needs its troubleshooting page and both skills' text.
