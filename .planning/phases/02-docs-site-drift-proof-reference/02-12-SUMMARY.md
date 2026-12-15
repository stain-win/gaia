---
phase: 02-docs-site-drift-proof-reference
plan: 12
subsystem: api
tags: [protobuf, grpc, docs, reference]
requires: []
provides:
  - "Comments on every service, RPC, message, field and oneof member of proto/gaia.proto and proto/gaia-client.proto, written from handler behaviour"
  - "Regenerated Go bindings and synced JS/Rust proto copies"
affects: [02-04]
tech-stack:
  added: []
  patterns: ["proto comments are the doc source for the generated gRPC reference"]
key-files:
  created: []
  modified:
    - proto/gaia.proto
    - proto/gaia-client.proto
    - apps/gaia/proto/gaia.pb.go
    - apps/gaia/proto/gaia_grpc.pb.go
    - libs/go/proto/gaia-client.pb.go
    - libs/go/proto/gaia-client_grpc.pb.go
    - libs/js/proto/gaia-client.proto
    - libs/rust/proto/gaia-client.proto
decisions:
  - "Document actual handler behaviour, including current quirks (policy denial reported as INTERNAL), rather than the intended behaviour"
  - "Keep the four pre-existing trailing field comments verbatim so generated struct lines are unchanged"
metrics:
  duration: "about 25 minutes"
  completed: 2026-12-15
status: complete
commits: 1
plan_head_before: e11a547969b482b0dc3be5694794287b05dc3417
plan_head_after: 3b65a1301b2709bd3154aa162e4127a77800575f
actuals:
  tokens: 29000
  tasks: 1
  commits: 1
---

# Phase 2 Plan 12: Proto comments Summary

Every RPC, message and field in both protos now says what it does, who may call it, whether the daemon must be unlocked and which gRPC codes it returns, with the wire contract untouched.

## What was done

Task 1 (commit 3b65a13): rewrote `proto/gaia.proto` and `proto/gaia-client.proto` with comments only. `gaia.proto` went from 8 to 284 comment lines, `gaia-client.proto` from 2 to 52. Comments were derived by reading `grpc_service.go`, `admin_auth.go`, `revocation.go`, `daemon_secrets.go`, `daemon_clients.go`, `daemon_crypto.go`, `policy.go` and `validation.go`, not guessed. Regenerated with `make protoc`, `make protoc-client-go`, `make protoc-client-js`, and `cp` into `libs/rust/proto`.

- The GaiaClient service, and the shared messages Secret, Namespace, GetSecretRequest, ClientListSecretsRequest and ListSecretsResponse, carry byte-identical comments in both files (checked by script, ignoring the four pre-existing trailing comments).
- The "Policy management", "Password rotation", "Policy messages" and "Password rotation messages" grouping comments were removed (RESEARCH Pitfall 7); their content now lives in the service and message comments.
- No comment contains an example secret value, passphrase, key or certificate.

## Verification

- Descriptor sets (without source info) of both protos are byte-identical to commit 482cec8 (`cmp` passes). Proto files did not change between 482cec8 and the base of this plan, so 482cec8 was the correct baseline.
- `diff` of `proto/gaia-client.proto` against `libs/js/proto` and `libs/rust/proto` is empty (CI `check-client-proto-sync` equivalent).
- `go build ./...` and `go test ./daemon/... -count=1` pass in `apps/gaia`; `go build ./...` passes in `libs/go`. Run with `GOWORK=off`, see below.

## Deviations from Plan

**1. [Rule 3 - Blocking] Literal "only comment lines changed" filter cannot pass; replaced with a token-level check**
- **Found during:** Task 1 verify
- **Issue:** The plan's filter treats any `+/-` line in `*.pb.go` that is not a `//` line or blank as a code change. protoc-gen-go emits field comments inside the struct, and gofmt then re-aligns the struct field columns (and inserts blank lines between commented fields), so struct lines change in whitespace only. The filter reported 246 such lines, all whitespace realignment.
- **Fix:** Compared the Go token streams (comments skipped) of all four regenerated `*.pb.go` files against 482cec8 with a small go/scanner program kept in the scratchpad, not committed. All four are identical token for token (11449, 6721, 1545 and 828 tokens). This proves the regenerated code differs only in comments and whitespace, which is the intent of the gate.
- **Files modified:** none (verification only)
- **Commit:** n/a

**2. [Rule 3 - Blocking] Existing trailing field comments left as written**
- **Issue:** Changing a trailing comment such as `// Add this field for the admin` rewrites the generated struct line itself. To keep code lines untouched, the pre-existing trailing comments on `AddSecretRequest.client_name`, `ClientListSecretsRequest.namespace`, `GetSecretRequest.namespace` (client file only) and the three `RegisterClientResponse` fields were kept verbatim, and a new leading comment carries the accurate description. As a result the two files differ only in those pre-existing trailing remarks.
- **Commit:** 3b65a13

**3. [Environment] `GOWORK=off` needed for go build/test**
- The worktree sits inside the main checkout, whose go.work does not list `apps/gaia`, so `go build ./...` errors with "directory prefix . does not contain modules listed in go.work". Running with `GOWORK=off` builds and tests normally. No repository change.

## Documented behaviour worth a look

While reading handlers to write comments I recorded current behaviour that looks unintended. The comments describe what the code does today, so they will need editing if these are fixed:

- `GaiaClient.GetSecret`: a policy denial, an unregistered or inactive caller, and a namespace with no matching owner all return INTERNAL ("internal server error"). `ErrPermissionDenied` is mapped in `mapErrorToGRPCStatus` but never produced by the policy check, which returns plain errors.
- `GaiaClient.GetSecret` resolves the request namespace to a registered client of that name (or "common"), so a secret stored under client X in namespace "prod" cannot be fetched by namespace "prod". `ListSecrets` does return it.
- `GaiaAdmin.ListClients` leaves `Client.id` and `Client.status` empty.
- `GaiaAdmin.ListSecrets`, `ListSecretsStream`, `ImportSecrets` (import failure) and `DeleteSecret` for an unregistered client return unmapped errors, so gRPC reports UNKNOWN.
- `GaiaClient.ListSecrets` does not evaluate policy rules.

## Known Stubs

None.

## Threat Flags

None. No new endpoints, auth paths or schema changes; the wire contract is unchanged.

## Self-Check: PASSED

- Commit 3b65a13 is an ancestor of HEAD.
- All eight modified files exist and are committed; working tree clean before this summary.
