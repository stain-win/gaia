---
phase: 02-docs-site-drift-proof-reference
review: 02-REVIEW.md
recorded: 2026-12-17
open: 8
total: 13
---

# Code review disposition — phase 02

One row per finding in `02-REVIEW.md`. Dispositions: `open`, `fixed`, `skipped`, `deferred`.

| ID | Severity | Disposition | Source |
|----|----------|-------------|--------|
| CR-01 | critical | open | Pre-existing: `make clean` removes tracked client-library source. Not changed by this phase; needs a user decision on what `clean` should remove. |
| WR-01 | warning | fixed | Commit 77a461a: `docsHost()` accepts only a bare origin; test added. |
| WR-02 | warning | fixed | Commit 77a461a: `DOCS_HOST` taken with `$(value)`; reproduced before, not after. |
| WR-03 | warning | fixed | Commit 77a461a: flattener accepts `defaultIndex`; test added. |
| WR-04 | warning | open | 5 s forced exit after a signal versus the 30 s graceful stop; a daemon behaviour decision for the user. |
| WR-05 | warning | fixed | Commit 77a461a: `timeout-minutes` on both docs jobs. Concurrency control not added. |
| WR-06 | warning | open | Pre-existing: audit initialisation fails open; empty HMAC key falls back to a built-in constant. Needs a user decision. |
| IN-01 | info | open | Asset gate scans HTML and CSS only; reported to the user. |
| IN-02 | info | open | |
| IN-03 | info | open | |
| IN-04 | info | fixed | Content-Security-Policy and nosniff added to the Caddy template at the user's request; checked by verify-site and in a browser. |
| IN-05 | info | open | |
| IN-06 | info | open | |
