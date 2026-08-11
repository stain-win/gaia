---
status: testing
phase: 01-unattended-onboarding-path
source: [01-VERIFICATION.md]
started: 2026-08-09T10:45:00Z
updated: 2026-08-09T10:45:00Z
---

## Current Test

number: 2
name: Passphrase absence from process environment on the real deployment target
expected: |
  No passphrase content anywhere in the daemon process's visible environment or
  command line, on every platform this ships to — confirmed via
  /proc/<pid>/environ (Linux) or equivalent on the actual container/systemd
  target, not just macOS.
awaiting: user response

## Tests

### 1. Cold readability of the CLI help surface

expected: Read `gaia --help`, `gaia init --help`, `gaia setup --help`, `gaia start --help`, `gaia dev --help`, and `gaia certs create-client --help` cold, as a first-time reader with no prior context, and confirm each situation maps to exactly one obvious command. No ambiguity about which entry point to use; the root table and each command's "Use this when:" / "Use instead:" blocks read as a single obvious answer.
why_human: Readability/UX judgment, not a mechanical assertion. The verifier read all six help outputs during its pass and found them clear, consistent, and non-ambiguous — recorded as supporting evidence, not as a substitute for the human sign-off the plans themselves deferred (01-06-SUMMARY.md D11; 01-01-SUMMARY.md D4/D7 sibling deferral).
result: pass
note: |
  First attempt reported "there is no dev command". Investigated before recording:
  the user had run a stale `/usr/local/bin/gaia` (v0.0.1-rc.8-4-gdf0d564) that
  predates this phase and lacks `dev`, `doctor`, AND `config`. A fresh build from
  HEAD (v0.0.1-rc.16-48-gd53a1d7) has all three; `cmd/dev.go:206` registers
  `devCmd`. NOT a code defect — no gap recorded. Re-tested against ./bin/gaia and
  the help surface passed. Stale-binary shadowing captured separately as a todo
  (see .planning/todos/pending/) since an unattended agent could not self-diagnose it.

### 2. Passphrase absence from process environment on the real deployment target

expected: Confirm via `/proc/<pid>/environ` (Linux) or equivalent that the passphrase content never appears in the daemon process's environment or argv after a `--passphrase-file` self-unlock, on the actual target deployment platform (container/systemd) — not just macOS. No passphrase content anywhere in the process's visible environment or command line, on every platform this ships to.
why_human: The verifier confirmed this on macOS via `ps eww <pid>` (no passphrase content in argv or env — only the `--passphrase-file <path>` flag naming the file, never its contents) and by source inspection of `ReadPassphraseFile` / `selfUnlockFromPassphraseFile` (byte-slice-only, `defer secutil.WipeBytes`). Full confidence requires the Linux/container environment this daemon actually deploys to, which was not available in this pass.
note: |
  Known, documented, pre-existing limitation surfaced during verification —
  `UnlockDB` takes an immutable Go `string`, so a short-lived string copy of the
  passphrase lives in the daemon's heap until GC
  (apps/gaia/daemon/passphrase.go:74-78). "Not recoverable from the process
  afterward" holds for the file mechanism's own byte buffer, not for that
  GC-pending string copy. Out of scope for this phase; recorded so it is not
  rediscovered as a surprise later.
result: [pending]

## Summary

total: 2
passed: 1
issues: 0
pending: 1
skipped: 0
blocked: 0

## Gaps
