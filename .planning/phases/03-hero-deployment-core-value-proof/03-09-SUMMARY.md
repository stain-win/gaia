---
phase: 03-hero-deployment-core-value-proof
plan: 09
subsystem: docs
tags: [docs, concepts, nextra, mtls, grpc, node-test]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-02 GetSecret resolution, 03-17 proto contract comment, 03-07 deployment guide the page links to"
provides:
  - "/concepts page: hierarchy, lock lifecycle, mTLS identity, status-code table (DOCS-03)"
  - "concepts.test.mjs: status-code parity between the page and proto/gaia-client.proto"
  - "/concepts published in the nav and urls.manifest, reserved prefix released"
affects: [03-10, 03-11, core-value harness, skill docs that link to /concepts]

actuals:
  tokens: 4000
  tasks: 2
  commits: 3
plan_head_before: 3b49b24de2034043ea981210c83f43f18b76a749
plan_head_after: 67441ec19694be58370cfe88abcdc3057348f03c

tech-stack:
  added: []
  patterns:
    - "Contract-parity test: a docs page's code list is compared with the comment block above an rpc in the proto"

key-files:
  created:
    - apps/docs/content/concepts.md
    - apps/docs/test/concepts.test.mjs
  modified:
    - apps/docs/content/_meta.js
    - apps/docs/reserved-prefixes.txt
    - apps/docs/urls.manifest

key-decisions:
  - "The status-code table lists exactly the five codes the GetSecret comment lists (FAILED_PRECONDITION, PERMISSION_DENIED, NOT_FOUND, UNAUTHENTICATED, INTERNAL); the test compares the sets, so a contract change fails the docs tests"
  - "The page says deployments bound restarts rather than stop on exit code 3, because the Compose guide uses restart: on-failure:3"
  - "Revocation is described through the admin API RevokeClient, because no gaia clients revoke CLI subcommand exists in this tree"

patterns-established:
  - "Docs pages with prose-only claims cite the daemon source in read_first; the machine-checked part is the code list"

requirements-completed: [DOCS-03]

coverage:
  - id: D1
    description: "/concepts explains the client, namespace, record hierarchy, the shared common namespace and policy paths"
    requirement: DOCS-03
    verification:
      - kind: unit
        ref: "apps/docs/test/concepts.test.mjs#the concepts page has one H1 and the four required H2 sections"
        status: pass
    human_judgment: true
    rationale: "Section presence is tested; whether the prose is accurate and clear rests on review against the code paths named in the plan"
  - id: D2
    description: "/concepts states the lock lifecycle, the passphrase file, and exit code 3 on a failed unlock"
    requirement: DOCS-03
    verification:
      - kind: unit
        ref: "apps/docs/test/concepts.test.mjs#the page documents the lock lifecycle and the exit code of a failed unlock"
        status: pass
    human_judgment: true
    rationale: "Key phrases are asserted; correctness of the lifecycle prose rests on review against daemon code"
  - id: D3
    description: "/concepts explains mTLS identity: CA, --server-name, certificate common name, admin OU, bundle modes, revocation, verification stays on"
    requirement: DOCS-03
    verification:
      - kind: unit
        ref: "apps/docs/test/concepts.test.mjs#the page explains --server-name and that certificate verification stays on"
        status: pass
    human_judgment: true
    rationale: "Security guidance is asserted by key phrases only; a human should judge that it is correct and not misleading"
  - id: D4
    description: "The page's status codes equal the GetSecret codes in proto/gaia-client.proto, and ListSecrets/gaia exec are stated as not policy checked"
    requirement: DOCS-03
    verification:
      - kind: unit
        ref: "apps/docs/test/concepts.test.mjs#the status codes in \"When a fetch fails\" equal the GetSecret codes in gaia-client.proto"
        status: pass
      - kind: unit
        ref: "apps/docs/test/concepts.test.mjs#the page says ListSecrets and gaia exec are not policy checked while GetSecret is"
        status: pass
    human_judgment: false
  - id: D5
    description: "/concepts is in the nav between Quickstart and Deployment and is a published URL"
    requirement: DOCS-03
    verification:
      - kind: integration
        ref: "npm --prefix apps/docs test && npm --prefix apps/docs run build && grep -qx /concepts apps/docs/urls.manifest && test -s apps/docs/out/concepts.md"
        status: pass
    human_judgment: false

duration: 25min
completed: 2026-12-18
status: complete
---

# Phase 03 Plan 09: Concepts Page Summary

**`/concepts` explains the client/namespace/record hierarchy, the lock lifecycle and mTLS identity, and its status-code table is held equal to the GetSecret contract in `proto/gaia-client.proto` by a test.**

## Performance

- **Duration:** about 25 min
- **Tasks:** 2 (Task 1 as RED/GREEN)
- **Files modified:** 5

## Accomplishments

- Published `/concepts` with the four required H2 sections: the hierarchy with a `my-app` tree and policy paths, the locked/unlocked lifecycle, identity and mTLS, and "When a fetch fails".
- "When a fetch fails" states the GetSecret namespace resolution order and a code, meaning and what-to-check table whose rows link the `/troubleshooting/<check id>` pages. A paragraph says that `ListSecrets` and `gaia exec` return all of the caller's own secrets without a policy check, while `GetSecret` is checked.
- `concepts.test.mjs` (8 tests) compares the page's code set with the codes in the GetSecret comment of the proto, and rejects dev or unsafe mode outside a "not for production" sentence.
- `/concepts` added to the nav between Quickstart and Deployment, removed from `reserved-prefixes.txt`, appended to `urls.manifest`. `npm --prefix apps/docs test` (266 pass) and the build, with its link and URL checks, are green.

## Task Commits

1. **Task 1 RED:** `a7aad8c` (test) - failing contract test; `gsd_run check tdd-red-evidence` returned `RED_EVIDENCE_OK`, target test failed on `assert.ok(existsSync(PAGE))`, 7 of 8 tests failing and the fixture test passing
2. **Task 1 GREEN:** `ea2801a` (feat) - the page; all 8 tests pass
3. **Task 2:** `67441ec` (feat) - nav, reserved prefix, manifest

No REFACTOR commit: nothing to clean up.

**Plan metadata:** the docs commit that adds this file.

## Files Created/Modified

- `apps/docs/content/concepts.md` - the DOCS-03 page
- `apps/docs/test/concepts.test.mjs` - section presence, proto status-code parity, ListSecrets semantics, server-name guidance, lifecycle, unsafe-mode and link rules
- `apps/docs/content/_meta.js` - nav entry
- `apps/docs/reserved-prefixes.txt` - `/concepts` line removed
- `apps/docs/urls.manifest` - `/concepts` appended

## Decisions Made

- Compared code sets, not prose, with the proto, as the plan specifies; the helper handles markdown-escaped underscores because the generated gRPC page escapes them.
- Restart wording follows the Compose guide's bounded `restart: on-failure:3`, not a "stop on exit 3" rule the guide does not implement.
- Revocation is described as an admin API call (`RevokeClient`, linking the generated admin reference) since there is no `gaia clients revoke` subcommand in this tree.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Link test rejected the in-page anchor**
- **Found during:** Task 1 GREEN
- **Issue:** the page's intro links `#when-a-fetch-fails`, and the root-relative link test failed on it
- **Fix:** the test accepts `/` or `#` link starts
- **Files modified:** apps/docs/test/concepts.test.mjs
- **Verification:** 8 of 8 pass
- **Committed in:** ea2801a

**2. [Rule 1 - Bug] Draft prose contradicted the code**
- **Found during:** Task 1 GREEN, checking the draft against the daemon source and the Compose guide
- **Issue:** the draft said a client "cannot own" `common` (an own `common` namespace shadows the shared one), that supervisors "stop on exit code 3" (Compose bounds restarts), and that registration without a policy file gets the default (registration always creates it)
- **Fix:** reworded all three before committing the page
- **Files modified:** apps/docs/content/concepts.md
- **Committed in:** ea2801a

---

**Total deviations:** 2 auto-fixed (2 Rule 1)
**Impact on plan:** None on scope.

## Issues Encountered

None.

## Known Stubs

None.

## Threat Flags

None. The page adds no network or file surface. T-03-26 and T-03-27 are mitigated in text and checked by the tests (verification-stays-on, `--server-name`, unsafe-mode rule, ListSecrets semantics).

## TDD Gate Compliance

RED `a7aad8c` (test) precedes GREEN `ea2801a` (feat). RED evidence was classified `RED_EVIDENCE_OK`; semantic assessment: the target test ran and failed on the missing page assertion, with no load, syntax or fixture fault.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

`/concepts` is live, so the "Next steps" link in the Compose guide now resolves. The lifecycle and identity prose is reviewed against the code only, not machine-checked, which the plan records as an assumption.

## Self-Check: PASSED

- FOUND: apps/docs/content/concepts.md, apps/docs/test/concepts.test.mjs
- FOUND commits: a7aad8c, ea2801a, 67441ec
- Acceptance criteria re-run: `## Identity and mTLS` 1, `PERMISSION_DENIED` 2, `gaia-client.proto` in test 3, `/concepts` absent from reserved prefixes, present in manifest

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-18*
