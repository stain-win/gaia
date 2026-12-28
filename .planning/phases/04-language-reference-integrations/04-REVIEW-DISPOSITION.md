---
phase: 04
review: 04-REVIEW.md
titles: json
findings:
  - id: CR-01
    severity: critical
    disposition: fixed
    title: "Adding the waiver that D-24 prescribes fails `docs-site`, because tests require the list to be empty"
  - id: WR-01
    severity: warning
    disposition: fixed
    title: "A waived run passes on a timeout or a wrong output, not only on the expected failure"
  - id: WR-02
    severity: warning
    disposition: skipped
    title: "The client proof examines a fresh build of the folder, not the image the page ran"
  - id: WR-03
    severity: warning
    disposition: fixed
    title: "Go reference reports a bad certificate or key as \"cannot reach the Gaia daemon\""
  - id: WR-04
    severity: warning
    disposition: fixed
    title: "A revoked or unregistered client is told that its policy is wrong"
  - id: WR-05
    severity: warning
    disposition: fixed
    title: "Copying `lib/` into an existing Next.js app, as documented, breaks `next build`"
  - id: WR-06
    severity: warning
    disposition: fixed
    title: "Page blocks are verified under `errexit`, but readers are told they behave the same pasted without it"
  - id: IN-01
    severity: info
    disposition: fixed
    title: "The migration block moves a `ca.crt` that other bundles may use"
  - id: IN-02
    severity: info
    disposition: fixed
    title: "The Go reference counts bytes and calls them characters"
  - id: IN-03
    severity: info
    disposition: fixed
    title: "The Go and Rust images run as root outside the Compose overlay"
  - id: IN-04
    severity: info
    disposition: fixed
    title: "The README is wrong about which prerequisite a waiver switches"
  - id: IN-05
    severity: info
    disposition: fixed
    title: "A failed import leaves the plaintext seed file behind under `errexit`"
open: 0
total: 12
recorded: 2026-12-28T16:12:42.716Z
---

# Phase 04: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| CR-01 | critical | fixed | 04-REVIEW-FIX.md |
| WR-01 | warning | fixed | 04-REVIEW-FIX.md |
| WR-02 | warning | skipped | 04-REVIEW-FIX.md |
| WR-03 | warning | fixed | 04-REVIEW-FIX.md |
| WR-04 | warning | fixed | 04-REVIEW-FIX.md |
| WR-05 | warning | fixed | 04-REVIEW-FIX.md |
| WR-06 | warning | fixed | 04-REVIEW-FIX.md |
| IN-01 | info | fixed | 04-REVIEW-FIX.md |
| IN-02 | info | fixed | 04-REVIEW-FIX.md |
| IN-03 | info | fixed | 04-REVIEW-FIX.md |
| IN-04 | info | fixed | 04-REVIEW-FIX.md |
| IN-05 | info | fixed | 04-REVIEW-FIX.md |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.
