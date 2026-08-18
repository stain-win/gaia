---
schema_version: 1
open_count: 1
waived_count: 0
fixed_count: 0
total_count: 1
last_updated: 2026-08-18T23:10:53.338Z
---

# Broken Windows Ledger

> Cross-phase defect register. With `workflow.windows_enforce` enabled, `/gsd-ship` blocks while `open_count > 0`.
> Waive with `gsd-tools windows waive <id> "<reason>"` (reason required).
> Mark fixed with `gsd-tools windows fixed <id>`.

| id | phase | kind | file | line | description | status | reason | recorded_at | resolved_at |
|----|-------|------|------|------|-------------|--------|--------|-------------|-------------|
| 1 | 01 | deviation | apps/gaia/daemon/passphrase_test.go |  | Pre-existing data race in TestSelfUnlockFromPassphraseFile/TestPolicyAccessCheck test daemon startup helpers (daemon.go Status()/Start(), daemon_lifecycle.go, daemon_crypto.go) under go test -race; confirmed present at base commit 174126f before this plan's changes; out of scope for 01-07 (doctor cert.permissions/remediation-injection fix), no file in this plan's scope overlaps | open |  | 2026-08-18T23:10:53.338Z |  |

````json
[
  {
    "id": 1,
    "kind": "deviation",
    "phase": "01",
    "file": "apps/gaia/daemon/passphrase_test.go",
    "line": null,
    "description": "Pre-existing data race in TestSelfUnlockFromPassphraseFile/TestPolicyAccessCheck test daemon startup helpers (daemon.go Status()/Start(), daemon_lifecycle.go, daemon_crypto.go) under go test -race; confirmed present at base commit 174126f before this plan's changes; out of scope for 01-07 (doctor cert.permissions/remediation-injection fix), no file in this plan's scope overlaps",
    "status": "open",
    "reason": "",
    "recorded_at": "2026-08-18T23:10:53.338Z",
    "resolved_at": null
  }
]
````
