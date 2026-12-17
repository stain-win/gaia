---
status: testing
phase: 02-docs-site-drift-proof-reference
source: [02-VERIFICATION.md]
started: 2026-12-17T00:13:33Z
updated: 2026-12-17T00:13:33Z
---

## Current Test

number: 1
name: The Docs drift and Docs site CI jobs run on GitHub
expected: |
  On a push or pull request, both new jobs are green. On a throwaway pull request that edits a flag's help text in apps/gaia/cmd without running make docs-generate, the Docs drift job fails with a "Generated docs are stale" annotation naming the affected apps/docs/content/reference/cli page and "make docs-generate". The existing test, build, lint and check-client-proto-sync jobs behave as before.
awaiting: user response

## Tests

### 1. The Docs drift and Docs site CI jobs run on GitHub
expected: On a push or pull request, both new jobs are green. On a throwaway pull request that edits a flag's help text in apps/gaia/cmd without running make docs-generate, the Docs drift job fails with a "Generated docs are stale" annotation naming the affected apps/docs/content/reference/cli page and "make docs-generate". The existing test, build, lint and check-client-proto-sync jobs behave as before. Steps are in 02-09-SUMMARY.md.
result: [pending]

### 2. Browser visual check of the docs site at 320px and 1280px
expected: After make docs-up, http://127.0.0.1:8080 renders the stock Nextra docs theme with the landing Callout and Tabs; the sidebar order is Overview, Reference (Overview, CLI, gRPC, Configuration), Troubleshooting; /reference links the three reference areas; the footer shows only "Gaia docs · <version> (<commit>)"; no page shows a copy-page button; /reference/cli/dev shows the dev-only marker as a yellow warning callout that wraps; /no-such-page shows the custom 404 page whose two links open /reference and /llms.txt. Then make docs-down.
result: [pending]

### 3. Docs host for releases is confirmed and the DOCS_HOST repository variable is set
expected: The user confirms or changes the provisionally chosen option (release-env-only, default host https://docs.gaia.dev), and sets the DOCS_HOST repository variable to a bare https origin before any release tag; release.yml fails a tag build without it.
result: [pending]

## Summary

total: 3
passed: 0
issues: 0
pending: 3
skipped: 0
blocked: 0

## Gaps
