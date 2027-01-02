---
status: testing
phase: 05-canonical-source-of-truth
source: [05-VERIFICATION.md]
started: 2027-01-02T14:00:00Z
updated: 2027-01-02T14:00:00Z
---

## Current Test

number: 1
name: Plan 05-06: in Safari, open the site from the container and paste "daemon is locked" into the search box
expected: |
  The matching error is first and Enter opens its row; typing "policy" gives full-text results
awaiting: user response

Firefox, the phone menu, the README on GitHub and the fresh-agent check were observed already (see 05-VERIFICATION.md) and are not listed here.

## Tests

### 1. Plan 05-06: in Safari, open the site from the container and paste "daemon is locked" into the search box
expected: The matching error is first and Enter opens its row; typing "policy" gives full-text results
result: [pending]

### 2. Plan 05-09: Open three rows by link in Safari: the first, one on a grey stripe, and a long one that wraps; in light and in dark
expected: Each row is outlined all the way round, and its text stays easy to read
result: [pending]

### 3. Plan 05-27: Open http://127.0.0.1:8080/troubleshooting/errors#daemon-locked in Safari, in light and in dark
expected: The row has a visible outline around all of it. If Safari paints none, the UI-SPEC fallback rule replaces the one rule
result: [pending]

### 4. Truth 22.4: accept, or override, that the journal deletion guard cannot be exercised again
expected: The user's decision is recorded
result: [pending]

### 5. Truth 16.4: in the next pull request, check the implemented Rust test server, or record that it was not implemented
expected: Each test server either works or is marked as not implemented
result: [pending]

### 6. Review the 21 judgment-tier prohibitions
expected: Each is kept
result: [pending]

### 7. Review the 2 test-tier prohibitions that have no test (05-02 certificate checking, 05-22 journal never committed)
expected: Each is kept, or a test is asked for
result: [pending]

## Summary

total: 7
passed: 0
issues: 0
pending: 7
skipped: 0
blocked: 0

## Gaps
