---
created: 2026-12-15
source: Phase 01 UAT automation (apps/gaia/e2e/uat_test.go, UAT 5)
severity: major
area: cli / machine-readable output
resolves_phase:
---

# `gaia clients register --json` does not emit pure JSON on stdout

## What happened

`gaia clients register <name> -o <dir> --json` prints a prose progress line on
stdout ahead of the JSON document:

```
Registering new client: my-app
{
  "client_name": "my-app",
  ...
}
```

So `gaia clients register my-app --json | jq .` fails. The line comes from
`apps/gaia/cmd/clients.go`.

## Why it matters to the milestone

The milestone's core value is an AI coding agent wiring Gaia into a project
unattended. Registering the client and reading back the credential paths is
the central step of that chain, and `--json` is the contract an agent relies
on. `gaia doctor --json` already holds the stdout-is-only-JSON contract
(`TestRenderDoctor_JSONOnlyOnStdout`); `register` should match it.

## What to do

- Move the "Registering new client" progress line to stderr (or suppress it
  under `--json`).
- Delete the `t.Skipf("KNOWN DEFECT ...")` in
  `TestUAT04to07_UnattendedChain/UAT05 register --json stdout is a single JSON document`
  (`apps/gaia/e2e/uat_test.go`). The subtest then gates the fix.
- Check the other `--json` commands for the same pattern while there.

Route via `/gsd-quick`.
