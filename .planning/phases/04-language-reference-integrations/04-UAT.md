---
status: testing
phase: 04-language-reference-integrations
source: [04-VERIFICATION.md]
started: 2026-12-28T17:12:19Z
updated: 2026-12-28T17:12:19Z
---

## Current Test

number: 1
name: Push main and read the first GitHub Actions run, every job
expected: |
  All jobs pass, including each Guide job and its '(local libs)' twin on linux/amd64 (also settles research assumption A2 and the 04-13 human-check)
awaiting: user response

## Tests

### 1. Push main and read the first GitHub Actions run, every job
expected: All jobs pass, including each Guide job and its '(local libs)' twin on linux/amd64 (also settles research assumption A2 and the 04-13 human-check)
result: [pending]

### 2. Run the clients-revoke guide spec (CI job 'Guide clients-revoke'); with a reference service running as the revoked client, read its startup line
expected: Spec passes; the service says 'client has been revoked', says to ask the operator before any new name is registered, and links cert.valid
result: [pending]

### 3. D-23: one headless Claude Code run per language
expected: The right skill loads and the app fetches its secret
result: [pending]

### 4. After the push, follow one guide with its real download (for example run-guide.mjs integration-go with --no-substitute)
expected: curl of archive/main.tar.gz succeeds and examples/<name> is copied
result: [pending]

### 5. Check the branch protection of main
expected: proto-drift, test, example-tests and the Guide jobs are required status checks
result: [pending]

### 6. Sign off the four judgment-tier prohibitions (04-01, 04-06, 04-08, 04-13; table in this report)
expected: Each confirmed as upheld
result: [pending]

## Summary

total: 6
passed: 0
issues: 0
pending: 6
skipped: 0
blocked: 0

## Gaps
