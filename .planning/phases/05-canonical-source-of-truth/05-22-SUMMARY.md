---
phase: 05-canonical-source-of-truth
plan: 22
subsystem: docs
tags: [journal, archive, ledger]
requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-21: the checked ledger of the 100 journal files and the link test"
provides:
  - "The journal folder is gone from the main checkout; one checked archive is in the folder the user named"
affects: [05-23, 05-26]
tech-stack:
  added: []
  patterns: []
key-files:
  created: []
  modified:
    - .planning/phases/05-canonical-source-of-truth/05-JOURNAL-LEDGER.md
key-decisions:
  - "The user approved the ledger and named the archive folder on 2026-12-30"
patterns-established: []
requirements-completed: [DOCS-07]
completed: 2026-12-30
status: complete
---

# Phase 05 Plan 22: Journal archive and deletion Summary

**The 100 untracked journal files are in one checked archive outside the repository, and `docs/` is deleted.**

## Tasks

1. **Archive folder:** named by the user on 2026-12-30. It is an existing, writable folder outside the repository and every worktree. Its path is kept out of this public file.
2. **Approval:** the totals, the kinds of dropped files, the pages that received content, the four things that are not on the site, and the path of the full ledger were shown. The user answered yes to archiving the files and deleting the folder. The reasons of the 54 dropped lines were summarized in the message and are in full in the ledger.
3. **Archive, compare, delete:** run by the orchestrator in the main checkout, because the journal existed only there.

## Evidence

| Check | Result |
|-------|--------|
| `gzip -t` | clean |
| `diff -r` of the extraction and the folder, twice, the second time right before the deletion | empty |
| Files in the extraction | 100 |
| Names against the ledger | identical |
| Tracked files under `docs/` | 0 |
| Archive | `gaia-journal-2026-12-30.tar.gz`, mode 0600, 235989 bytes, SHA-256 `a988dc2fe0d669c9f59545046ad437d6653ee0be00057c76a96512a8f568bf56` |

## Deviations from Plan

- The first archive had zero padding after the compressed data, which macOS `tar` adds when it writes to a pipe. Its content matched, but `gzip -t` complained, so nothing was deleted. That file was replaced by one made with `tar` piped to `gzip`, and every check ran again.
- No executor ran this plan: an executor works in a worktree, and the journal existed only in the main checkout.

## Issues Encountered

None open.

## Next

Plan 05-23 waits for the address of the running docs site.

## Self-Check: PASSED
