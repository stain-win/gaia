---
phase: 04-language-reference-integrations
plan: 08
subsystem: integrations
tags: [nextjs, app-router, instrumentation, server-only, gaia-client, mtls, docker, standalone]

requires:
  - phase: 04-05
    provides: the package approval, the startup message format and the image shape of the Go and Rust examples
provides:
  - "examples/nextjs: App Router app on @stain-win/gaia-client 0.0.2 and next 16.5.3, without its Compose overlay"
  - "Image on node:24-alpine that exits 1 with one line when it cannot fetch its secret"
affects: [04-09, 04-11, 04-13]

actuals:
  tokens: 63000
  basis: touched
  tasks: 2
  commits: 5
commits: 5
plan_head_before: 36329e782373acf8061fc42f740ac2f4941ee64c
plan_head_after: e30e13d1c3d149ccfe83b7927b087c626d1376fd

tech-stack:
  added: ["@stain-win/gaia-client 0.0.2", "next 16.5.3", "react 19.3.1", "react-dom 19.3.1", "typescript 5.9.3", "@types/node 24.19.5", "@types/react 19.3.4"]
  patterns:
    - "Fetch in instrumentation.ts, keep on globalThis, process.exit(1) on failure"
    - "Parse each bundle file before the client sees it"
    - "Unit tests on Node's test runner with type stripping, no test package"

key-files:
  created:
    - examples/nextjs/lib/gaia.ts
    - examples/nextjs/lib/secret-store.ts
    - examples/nextjs/lib/startup-error.ts
    - examples/nextjs/lib/startup-error.test.ts
    - examples/nextjs/instrumentation.ts
    - examples/nextjs/instrumentation-node.ts
    - examples/nextjs/app/page.tsx
    - examples/nextjs/app/api/health/route.ts
    - examples/nextjs/next.config.mjs
    - examples/nextjs/Dockerfile
  modified:
    - .planning/phases/04-language-reference-integrations/deferred-items.md

key-decisions:
  - "The three bundle files are parsed, not only opened: the published client reports a CA file that is not PEM as a connection deadline"
  - "ERR_OSSL_* errors are reported on cert.valid, not as an unreachable daemon"
  - "checkBundle and requireValue live in lib/startup-error.ts, so Node's test runner can run them"

requirements-completed: [INTEG-05]

coverage:
  - id: D1
    description: "The secret is fetched once at server start, and the page and /api/health show the length and nothing else"
    requirement: INTEG-05
    verification:
      - kind: manual_procedural
        ref: "built image against a throwaway mTLS stand-in daemon: page, RSC, health, 404 and 6 static files hold no secret"
        status: pass
    human_judgment: true
    rationale: "Run against a stand-in that serves GetSecret, not the Gaia daemon, and the script is not committed; Plan 09's guide is the first run against a real daemon"
  - id: D2
    description: "Every startup failure is one line with cause, fix and docs URL, and the process exits 1"
    requirement: INTEG-05
    verification:
      - kind: unit
        ref: "npm --prefix examples/nextjs test (12 pass on Node 26.7.0 and 24.24.0)"
        status: pass
    human_judgment: false
  - id: D3
    description: "A client component that imports lib/gaia makes next build fail"
    requirement: INTEG-05
    verification:
      - kind: manual_procedural
        ref: "next build of a scratch copy with app/leak.tsx: exit 1 on server-only"
        status: pass
    human_judgment: false
  - id: D4
    description: "The image runs as node with an HTTP health check and no GAIA_ variable, and exits 1 without them"
    requirement: INTEG-05
    verification:
      - kind: integration
        ref: "Task 2 verify command and docker image inspect"
        status: pass
    human_judgment: false

duration: 13min
completed: 2026-12-28
status: complete
---

# Phase 4 Plan 08: Next.js reference app Summary

**`examples/nextjs` fetches `production/database_url` over mTLS at server start, keeps it on the server behind `server-only`, and exits with one line naming cause, fix and docs page when it cannot.**

## Performance

- **Duration:** 13min
- **Started:** 2026-12-28T13:25:51Z
- **Completed:** 2026-12-28T13:38:25Z
- **Tasks:** 2 of 2
- **Files:** 16 created, all in `examples/nextjs`, plus this summary and deferred-items.md

## Task Commits

1. **Task 1 (TDD):** `51766d1` (test, RED), `2726503` (feat, GREEN). No refactor commit.
2. **Task 2:** `e9650e8` (feat).
3. **After the first summary (`3316be6`):** `e30e13d` (docs). A comment in `instrumentation-node.ts` names the `globalThis` hand-off, which the plan's key-link check looks for.

## TDD RED evidence (Task 1)

- Command: `cd examples/nextjs && node --test --test-reporter=tap lib/startup-error.test.ts`, exit 1, against signature-only stubs.
- Target test: `daemon status codes map to their pages`.
- Classifier: `RED_EVIDENCE_OK`, `target_test_failed` (12 tests, 12 fail).
- Expected: status 9, 7 and 5 give one line with cause, fix and docs URL. Actual: the stub line without them.
- Semantic assessment: the target ran and failed on its message assertion, with no load or fixture fault.

## Verification

- Task 1 and Task 2 verify commands: exit 0. `tsc --noEmit` clean. A second build left `tsconfig.json` unchanged.
- `npm audit`: 0 vulnerabilities. All 105 `resolved` URLs in the lock are on `registry.npmjs.org`. The lock holds the `linux-x64` and `linux-arm64` SWC packages.
- One transitive package, `protobufjs`, has an install script. It did not run (`--ignore-scripts`), and the app works without it.
- Image: user `node`, health check present, no `GAIA_*` variable. Nothing listened on port 50051 during the builds.
- After `e30e13d`: both verify commands passed again, and `verify key-links` and `verify artifacts` pass for the plan.
- `checkBundle` accepts a bundle issued by `gaia certs create-ca` and `create-client` (`EC PRIVATE KEY`).
- `libs/` and `apps/docs` are unchanged. The docs tests were not run: they skip this folder until it has `compose.gaia.yaml`.

### D-15 trial (scratch copy)

A `'use client'` component calling `loadSecret` failed `next build` with exit 1:

```
./lib/gaia.ts:4:1
Error: You're importing a module that depends on "server-only" into a React Client Component module. This API is only available in Server Components but one of its parents is marked with "use client", so this module is also a Client Component.
```

### What the published client does with a bad bundle (Node 24.24.0)

| File | Error from `createClient` |
|------|---------------------------|
| CA: junk, empty, a key, or a damaged PEM block | `Failed to connect before the deadline` (same as daemon down) |
| Certificate: junk, empty, or swapped with the key | `ERR_OSSL_PEM_NO_START_LINE`, no path |
| Key: junk or empty | `ERR_OSSL_UNSUPPORTED`, no path |
| Key of another certificate | `ERR_OSSL_X509_KEY_VALUES_MISMATCH`, no path |

The example parses all three files first, so each of the first three rows names its variable and path. The mismatched key is reported on `cert.valid` with the OpenSSL text.

### Built image against a stand-in daemon

Container logs, each one line after Next's banner:

| Case | Result |
|------|--------|
| No variables | exit 1, `GAIA_ADDRESS is not set` |
| Unresolvable address, default user and `4242:4242` | exit 1 after 5-6 s, `daemon.reachable` |
| CA not PEM, key of another certificate, missing key | exit 1, `cert.valid` |
| Daemon answers locked, denied, not found, empty | exit 1, the matching line |
| Daemon never answers | exit 1 after 11 s, `no answer within 10s` |
| Success, as the host UID with all capabilities dropped | healthy, `read production/database_url over mTLS (33 characters)`, stops at once on SIGTERM |

## Decisions Made

See `key-decisions` in the frontmatter.

## Deviations from Plan

**1. [Rule 2 - Missing critical] Bundle files are parsed, and OpenSSL errors are `cert.valid`**
- **Found during:** Task 1, probing the published client.
- **Issue:** the CA cases above would have been reported as an unreachable daemon.
- **Fix:** `checkBundle` parses the certificates and key with `node:crypto`. A missing `.proto` file gets its own line naming the two `next.config.mjs` settings.
- **Commit:** `2726503`

**2. Placement:** `checkBundle` and `requireValue` are in `lib/startup-error.ts`, not `lib/gaia.ts`. `gaia.ts` calls them. A module that imports `server-only` cannot be loaded by Node's test runner.

**3. [Rule 3 - Blocking] `"type": "module"` in `package.json`**, so Node runs the `.ts` tests without a module-type warning. `next build` and the standalone server work with it.

**4. `tsconfig.json`** is committed as `next build` rewrote it (`allowJs`, `incremental`).

**5. `.dockerignore`** also lists `.gitignore`, `.dockerignore` and `compose.gaia.yaml`, as the other examples do.

**Total deviations:** 5. No package beyond the approved ones; no file beyond the plan's list, apart from deferred-items.md.

## Issues Encountered

- `npm start` (`next start`) serves the app but prints `"next start" does not work with "output: standalone" configuration`. The image runs `node server.js`. The script is left as `next start`, because the standalone server alone would not serve the static files.

## Known Stubs

None.

## Deferred

`deferred-items.md`: the JavaScript client reports a CA file that is not a certificate as a connection deadline, and `getSecret` has no time limit.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness (Plan 09)

- `examples/nextjs/package.json` now exists with the exact pin, so the `js` recipe can be added.
- The client name is `nextjs`, the bundle `./state/creds/nextjs`, the container port 8080.
- The image ran as an arbitrary user with all capabilities dropped and logged no cache write error, so no `tmpfs` was needed in that run.
- Health is `GET /api/health`. The page text is `Secret loaded (N characters)`; the log line is `nextjs: read production/database_url over mTLS (N characters)`.
- A CA file from another daemon is valid PEM, so it still ends in the deadline line, which says so.
- INTEG-05 is not marked in REQUIREMENTS.md: later plans declare it too.
- CI runs `go test` for the Go example; nothing runs `npm test` for this one yet.

---
*Phase: 04-language-reference-integrations*
*Completed: 2026-12-28*

## Self-Check: PASSED
