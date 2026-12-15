---
created: 2026-12-15
source: Phase 01 UAT automation (apps/gaia/e2e/uat_test.go, UAT 11)
severity: minor
area: daemon lifecycle / memory hygiene
resolves_phase:
---

# The daemon installs no signal handler, so deferred wipes do not run on SIGINT/SIGTERM

## What happened

There is no `signal.Notify` anywhere in `apps/gaia`. `gaia start` prints
"Press Ctrl+C to stop", but SIGINT and SIGTERM terminate the process through
the Go runtime's default action, which does not run deferred functions.

Consequences:

- `defer secutil.WipeBytes(passphrase)` in `selfUnlockFromPassphraseFile`
  (`apps/gaia/daemon/passphrase.go`) does not execute if a signal lands during
  unlock.
- The master key is not wiped and the BoltDB handle is not closed on a
  signal-driven shutdown; only `gaia stop` takes the graceful path.

## Decision already taken

For Phase 01, UAT test 11 was **accepted as-is by the user on 2026-12-15**:
the process dies and the OS reclaims its memory, and the externally observable
guarantee (non-zero exit, no gRPC listener ever bound) is automated and
passing. This todo is an optional follow-up, not an open Phase 01 gap.

## What a fix would look like

- Catch SIGINT/SIGTERM in `cmd/daemon.go`, route to the same graceful path as
  `gaia stop` (wipe key material, close the DB, stop the gRPC server), then
  exit.
- The interrupt-during-unlock cases in
  `TestUAT11_InterruptBetweenPassphraseReadAndUnlock` currently assert the
  daemon dies *from the signal*; with a handler they would need to assert a
  non-zero exit instead.
- SIGKILL can never be covered.

systemd and container runtimes stop services with SIGTERM, so this is the
shutdown path real deployments use (relevant to Phase 3, hero deployment).
