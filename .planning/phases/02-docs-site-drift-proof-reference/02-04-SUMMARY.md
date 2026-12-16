---
phase: 02-docs-site-drift-proof-reference
plan: 04
subsystem: docs
status: complete
tags: [grpc, protobuf, protocompile, docgen, golden-tests, drift-gate]

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 01 docgen Section contract; Plan 10 content gate; Plan 12 comments on every proto element; Plan 16 CLI generator conventions"
provides:
  - "loadProtoFile: compiles one .proto with source info (protocompile v0.14.1), errors name the file and never the directory"
  - "grpc section: /reference/grpc index plus one page per service (GaiaAdmin from gaia.proto, GaiaClient from gaia-client.proto)"
  - "comment enforcement: generation fails naming the fully-qualified element for any service, RPC, message, field, enum or enum value without a comment"
  - "checkServiceParity / TestGaiaClientParity: the two GaiaClient declarations must have identical RPCs, streaming flags and message shapes"
  - "golden, escaping, sensitivity, reachability, determinism and self-healing tests"
affects: [02-05, 02-14, 02-06, 02-09]

actuals:
  tokens: 23300
  tasks: 2
  commits: 2
plan_head_before: 0e3feb590deab96f9b8fd3367103202679708994
plan_head_after: c814817e96ee67c8552c39db52e20b4f0b668481

tech-stack:
  added: ["github.com/bufbuild/protocompile v0.14.1 (direct dependency of apps/gaia)"]
  patterns:
    - "one compiler run per proto file, because both protos declare package gaia and service GaiaClient"
    - "reachability walk from RPC input/output types through field types; map entries are followed, not documented"
    - "every comment goes through EscapeInline/CodeSpan; a paragraph that would open a list, fence or thematic break gets its first character escaped"

key-files:
  created:
    - apps/gaia/internal/docgen/grpc_load.go
    - apps/gaia/internal/docgen/grpc.go
    - apps/gaia/internal/docgen/grpc_test.go
    - apps/gaia/internal/docgen/testdata/grpc/src/fixture.proto
    - apps/gaia/internal/docgen/testdata/grpc/widgets.golden.md
    - apps/docs/content/reference/grpc/index.md
    - apps/docs/content/reference/grpc/gaia-admin.md
    - apps/docs/content/reference/grpc/gaia-client.md
  modified:
    - apps/gaia/go.mod
    - apps/gaia/go.sum
    - apps/gaia/internal/docgen/docgen_test.go

key-decisions:
  - "Task 1 checkpoint resolved by the user: 'approved' on 2026-12-16 -> protocompile v0.14.1 (not the protoc fallback). No protoc dependency was added to docs generation."
  - "The comment rule is file-wide, not service-wide: every element of gaia.proto is checked, including the GaiaClient declaration there, since the parity test and the client libraries depend on it"
  - "Oneof comments are rendered (one 'Oneof `name`: ...' line under the field table) but not required"
  - "Messages from a non-well-known imported file fail generation instead of being silently omitted"

requirements-completed: [REF-02, REF-04]

duration: ~1h
completed: 2026-12-16
---

# Phase 2 Plan 04: gRPC reference Summary

**The gRPC reference is generated from `proto/*.proto` with protocompile: an index and a page per service documenting every RPC, message, field and enum, failing on any undocumented element or any divergence between the two `GaiaClient` declarations.**

## Checkpoint resolution (Task 1)

The blocking-human checkpoint was answered "approved" by the user on 2026-12-16: use
`github.com/bufbuild/protocompile` v0.14.1. Recorded here as the plan requires. The
fallback (`protoc` + `protodesc`) was not used.

Checksum check after `go get`: the `go.sum` line
`github.com/bufbuild/protocompile v0.14.1 h1:iA73zAf/fyljNjQKwYzUHD6AD4R8KMasmwa/FBatYVw=`
equals the checksum the orchestrator gathered from sum.golang.org. It matches.

### go.mod / go.sum diff (full, base `0e3feb5`..HEAD)

```diff
--- a/apps/gaia/go.mod
+++ b/apps/gaia/go.mod
@@ -5,6 +5,7 @@ go 1.25.0
 toolchain go1.25.1
 
 require (
+	github.com/bufbuild/protocompile v0.14.1
 	github.com/charmbracelet/bubbles v1.0.0
@@ -14,6 +15,7 @@ require (
 	github.com/spf13/cobra v1.10.2
+	github.com/spf13/pflag v1.0.10
 	github.com/wagslane/go-password-validator v0.3.0
@@ -96,7 +98,6 @@ require (
 	github.com/sigstore/timestamp-authority/v2 v2.1.2 // indirect
-	github.com/spf13/pflag v1.0.10 // indirect
 	github.com/theupdateframework/go-tuf/v2 v2.4.2-0.20260407074541-7e8f69f906ef // indirect
```

go.sum: two added lines, both `github.com/bufbuild/protocompile v0.14.1` (`h1:` and `/go.mod h1:`). Nothing removed.

- **No existing requirement changed version.** `google.golang.org/protobuf` stays v1.36.11 and `golang.org/x/sync` stays v0.20.0 (already satisfied what protocompile needs). No new module beyond protocompile appeared.
- **One line outside the approval's literal scope, reported for review:** `go mod tidy` (which the plan instructs) moved `github.com/spf13/pflag v1.0.10` from the indirect block to the direct block. The version is unchanged. It was already imported directly by `internal/docgen/cli.go` (Plan 16), so this corrects a pre-existing mismatch; it is not caused by protocompile. It can be reverted by hand without affecting the build.

## Accomplishments

- `loadProtoFile(protoDir, name)`: one protocompile run per file with `SourceInfoStandard`, standard imports built in, a custom accessor so no OS error carries the directory path, and name validation (relative, clean, no `..`).
- `grpc` section (owns `content/reference/grpc`): `index.md`, `gaia-admin.md`, `gaia-client.md`. Each service page has frontmatter (title = service, description = first sentence of the service comment), the service comment, `Package:` and `Source: proto/<file>` lines, an `## RPCs` table then one `### <RPC>` per RPC (request, response, client/server streaming), `## Messages` (one section per message reachable from the RPCs, field table with Field/Number/Type/Description; `repeated`, `optional`, `map<K, V>` and oneof membership shown in Type) and `## Enums`. Well-known types such as `google.protobuf.Empty` render as a code span.
- Generated output: GaiaAdmin documents all 18 RPCs (60 `###` sections in total); GaiaClient documents 2 RPCs, 5 messages. `GaiaClient` takes its page from `gaia-client.proto`, the file the client libraries compile.
- Comment enforcement over the whole file; error names up to 10 fully-qualified elements (for example `gaia.GaiaAdmin.RotatePassword`).
- `checkServiceParity` compares RPC names, streaming flags and request/response messages recursively (field name, number, type, label, oneof, enum values, with a recursion guard). The live protos pass.

## Task Commits

1. **Task 1** (checkpoint, no commit): approved, see above.
2. **Task 2 RED:** `c17d512` test(02-04): failing tests, compiling stubs, fixture proto
3. **Task 2 GREEN:** `c814817` feat(02-04): loader, section, generated pages, go.mod/go.sum, test wiring

## TDD Gate Compliance

- **RED:** `go test ./internal/docgen/ -run TestGRPCServiceSlug`, exit 1. Stubs let the test file compile, so the failure is an assertion (`grpcSlug("GaiaAdmin") = "", want "gaia-admin"`), not a build failure. `gsd-tools check tdd-red-evidence` returned `RED_EVIDENCE_OK` (`target_test_failed`, format `go-test`). Semantic assessment: the target test executed and failed on the planned assertion for the intended reason (stub returns an empty slug). 17 tests in the new file failed in the full RED run; the grpc section was deliberately not registered in the RED commit so existing tests kept passing.
- **GREEN:** all `TestGRPC*`, `TestGaiaClientParity*` and `TestGenerate_*` pass; full `go test ./...` passes.
- **REFACTOR:** none needed.

## Verification

- `go test ./internal/docgen/... -run 'TestGRPC|TestGaiaClientParity|TestGenerate' -count=1 -v`: pass (25 test functions). `-run TestGRPCReachableMessages`: pass.
- `go vet ./...`: clean. `golangci-lint run ./internal/docgen/...`: 0 issues.
- `go test ./... -count=1`: all packages ok.
- `make docs-generate` twice: `diff -r` of `apps/docs/content` is empty. After the GREEN commit, `make docs-generate && git status --porcelain -- apps/docs` prints nothing.
- `npm --prefix apps/docs ci --ignore-scripts` then `npm --prefix apps/docs run build`: exit 0; `content gate: 37 pages clean`; `out/reference/grpc/gaia-admin.md`, `gaia-client.md` and `out/reference/grpc.md` exist.
- Acceptance: `ls apps/docs/content/reference/grpc/` is exactly `gaia-admin.md gaia-client.md index.md`; `grep -c '^### ' gaia-admin.md` = 60 (>= 18); `Source: \`proto/gaia-client.proto\`` present in `gaia-client.md`; `TestGRPCSensitivity` passes.
- Environment: every Go and `make` command ran with `GOWORK=off` (the untracked `go.work` in the main checkout does not list this worktree). No repository file was changed because of that.
- The lint finding (S1021 on `var walkEnum`) was found by `golangci-lint` after the GREEN code was written and fixed in the same GREEN commit; nothing was left unfixed.

## Deviations from Plan

**1. [Rule 3 - Blocking] `liveInputs` in `docgen_test.go` passed `ProtoDir: ""`**
- **Found during:** Task 2, after registering the section
- **Issue:** every existing `Generate`-based test (`TestGenerate_*`) would fail once the grpc section needs a proto directory
- **Fix:** `liveInputs` now passes `liveProtoDir(t)` (one-line change)
- **Files modified:** `apps/gaia/internal/docgen/docgen_test.go`
- **Commit:** c814817

**2. [Plan addition, minor] Oneof comments are rendered**
- The plan does not mention oneofs' own comments. The live `ImportSecretsRequest` has "Exactly one of config or item is set." on its oneof, which an integrator needs. Rendered as a `Oneof \`payload\`: ...` line under the field table; not required by the comment rule.

**3. [Observation, not changed] Escaping in the .md copies**
- All comment text goes through `EscapeInline`, as the plan requires, so the served `.md` shows `FAILED\_PRECONDITION` and ``\`code\` `` with backslashes (rendered HTML is correct). An agent copying error codes from the raw `.md` sees the backslash. Narrowing the escape of intraword underscores would be a change to the shared `EscapeInline` contract (affects CLI pages), so it was left alone. Worth a decision in a later plan given the core value (agent reading `.md`).

**Total deviations:** 1 auto-fixed (Rule 3), 1 small addition, 1 observation. **Impact:** none on scope.

## Files and wire contract

- **No `.proto` file under `proto/` changed**, and nothing under `apps/gaia/proto/`, `libs/*/proto` changed. The only new `.proto` is the test fixture `apps/gaia/internal/docgen/testdata/grpc/src/fixture.proto` (package `fixture`, never compiled into the product).
- Plan 12's comments were already complete: the live protos passed the comment rule on the first run.

## Authentication Gates

None.

## Known Stubs

None. The RED-phase stubs were replaced in the GREEN commit.

## Threat Flags

None new. The generator reads local `.proto` files only; no network, endpoint or auth surface was added. T-02-14 (comment text becoming markup) is mitigated by `EscapeInline`/`CodeSpan` plus `TestGRPCEscaping` (hostile `<`, `|`, backticks, `{`, `[`, `&` in the fixture) and the existing `TestGenerate_NoRawMarkup` over the live pages; the content gate passes. T-02-SC is mitigated by the checkpoint approval, the pinned version and the matching checksum.

## Self-Check: PASSED

- Created files exist: `grpc_load.go`, `grpc.go`, `grpc_test.go`, `testdata/grpc/src/fixture.proto`, `testdata/grpc/widgets.golden.md`, and the three pages under `apps/docs/content/reference/grpc/`.
- Commits `c17d512` and `c814817` are ancestors of HEAD; `git rev-list --count` from the recorded base is 2.
