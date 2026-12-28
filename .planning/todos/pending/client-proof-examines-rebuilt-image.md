---
created: 2026-12-28
source: Phase 04 code review (04-REVIEW.md, WR-02)
severity: minor
area: apps/docs guide runner
resolves_phase:
---

# The client proof examines a fresh build of the folder, not the image the page ran

After the last block, `proof()` in `apps/docs/scripts/lib/client-swap.mjs` builds the project folder again and
reads the client from that build. The swap to `libs/` happens between two blocks.

If a page wrote its last project file and ran `docker compose up --build` in the same block, a `--local-libs` run
would test the published client and still pass as a `libs/` run. No current page does this.

## What to do

Read the client from the image the Compose service ran, or fail a `--local-libs` run when no block after the swap
rebuilt that image. Do this before adding a page that writes and starts its project in one block.
