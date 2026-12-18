---
phase: 03-hero-deployment-core-value-proof
plan: 17
subsystem: api-contract
tags: [protobuf, grpc, docs-generate, GetSecret]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "Plan 02: GetSecret namespace resolution and PERMISSION_DENIED mapping"
provides:
  - "GetSecret contract comment (resolution order, policy path worked example, status codes) in proto/gaia-client.proto and proto/gaia.proto, identical wording"
  - "Regenerated Go code, JS/Rust proto copies and gRPC reference page carrying the new contract"
affects: [03-09 concepts page, docs-drift, check-client-proto-sync]

actuals:
  tokens: 4500
  tasks: 2
  commits: 2
plan_head_before: f4d43bf38d407854ee4d9c83a19026d08a535412
plan_head_after: eeebe1fada668ac608477d13bde2f99da45bcd70

tech-stack:
  added: []
  patterns:
    - "Generated outputs come only from make protoc, protoc-client-go, protoc-client-js and docs-generate; the Rust proto copy is a plain cp"

key-files:
  created: []
  modified:
    - proto/gaia-client.proto
    - proto/gaia.proto
    - apps/gaia/proto/gaia_grpc.pb.go
    - libs/go/proto/gaia-client_grpc.pb.go
    - libs/js/proto/gaia-client.proto
    - libs/rust/proto/gaia-client.proto
    - apps/docs/content/reference/grpc/gaia-client.md

key-decisions:
  - "Kept the sentence that an unregistered or inactive caller is reported as INTERNAL, since that path is unchanged"
  - "Left gaia-admin.md uncommitted: the generator did not change it"

requirements-completed: [DOCS-03, INTEG-01]

coverage:
  - id: D1
    description: "GetSecret comment in both protos states the resolution order, the my-app/production/database_url worked example, and FAILED_PRECONDITION / PERMISSION_DENIED / NOT_FOUND / UNAUTHENTICATED"
    requirement: "DOCS-03"
    verification:
      - kind: unit
        ref: "cd apps/gaia && go test ./internal/docgen/... -run TestGaiaClientParity -v"
        status: pass
    human_judgment: false
  - id: D2
    description: "Generated gRPC reference and every proto copy carry the new contract; generation is idempotent"
    requirement: "INTEG-01"
    verification:
      - kind: integration
        ref: "make docs-generate twice then diff -r apps/docs/content; cmp proto/gaia-client.proto libs/js/proto/gaia-client.proto and libs/rust/proto/gaia-client.proto"
        status: pass
    human_judgment: false

duration: 8min
completed: 2026-12-18
status: complete
---

# Phase 03 Plan 17: GetSecret Contract Summary

**The published GetSecret contract now describes the Plan 02 daemon (own namespace, then common, then legacy client-named, else the caller's own path; PERMISSION_DENIED instead of INTERNAL for policy denials), regenerated into the Go code, the JS and Rust proto copies and the gRPC reference page.**

## Performance

- **Duration:** 8 min
- **Completed:** 2026-12-18T20:23Z
- **Tasks:** 2
- **Files modified:** 7 (the plan listed 10; `apps/gaia/proto/gaia.pb.go`, `libs/go/proto/gaia-client.pb.go` and `gaia-admin.md` did not change)

## Accomplishments

- Rewrote the GetSecret comment in `proto/gaia-client.proto` and `proto/gaia.proto` with identical wording: resolution order, the policy path `<owner>/<namespace>/<id>` with the worked example `my-app/production/database_url`, and the four failure codes. The INTERNAL sentence for an unregistered or inactive caller is kept.
- Regenerated with `make protoc` and `make protoc-client-go`. The generated Go diff is comment-only (no non-comment line changed), so no message, field or RPC changed and the message `.pb.go` files were untouched.
- `make protoc-client-js`, a `cp` to `libs/rust/proto`, and `make docs-generate` produced the JS and Rust copies and the updated `gaia-client.md`. A second `make docs-generate` left `apps/docs/content` unchanged. Both `cmp` checks pass, and the docs site build passes (46 URLs, `gaia-admin.md` sibling present).

## Task Commits

1. **Task 1: Rewrite the GetSecret contract in both protos and regenerate the Go code** - `f83f397` (docs)
2. **Task 2: Sync the client proto copies and regenerate the gRPC reference** - `eeebe1f` (docs)

## Decisions Made

None beyond the plan.

## Deviations from Plan

### Plan-criterion defect (not a code change)

**1. [Acceptance criterion mis-specified] `grep -c 'PERMISSION_DENIED'` on the generated reference page**
- **Found during:** Task 2 acceptance check
- **Issue:** the criterion expects at least 1 match, but the generator escapes underscores in markdown (`PERMISSION\_DENIED`), so the unescaped grep returns 0 at HEAD and after regeneration. The page already escaped the code on the preceding line before this plan.
- **Resolution:** the page was not hand-edited (prohibited). The intended check passes with the escaped form: `grep -c 'PERMISSION\\_DENIED' apps/docs/content/reference/grpc/gaia-client.md` returns 2, and `currently all reported` returns 0. Plans that assert on generated reference text need to grep the escaped form.
- **Files modified:** none

**Total deviations:** 0 code deviations, 1 plan-criterion defect. **Impact:** none on the outcome.

## Issues Encountered

None. `GOWORK=off` was needed for Go commands in the nested worktree, as the phase environment notes said.

## Verification

- Task 1 automated: `go build ./...`, `go vet ./...`, `TestGaiaClientParity` PASS (present in -v output), `libs/go` build OK.
- Task 2 automated: docgen tests PASS, `TestGRPCReachableMessages` PASS, double `docs-generate` diff empty, `npm --prefix apps/docs run build` OK, both `cmp` exit 0.
- `make test` exit 0.

## Known Stubs

None.

## Threat Flags

None. No new network, auth or file surface; T-03-44 mitigated (outputs came only from the make targets, idempotence and `cmp` checks pass).

## Next Phase Readiness

The concepts page (Plan 09) can test its "When a fetch fails" codes against the GetSecret comment written here.

## Self-Check: PASSED

- Modified files exist; commits `f83f397` and `eeebe1f` are ancestors of HEAD.
- Acceptance greps: old text count 0 in both protos, both generated `_grpc.pb.go` files and `gaia-client.md`; `my-app/production/database_url` present in `proto/gaia-client.proto`.
