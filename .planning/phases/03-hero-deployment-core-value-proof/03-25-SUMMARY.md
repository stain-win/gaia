---
phase: 03-hero-deployment-core-value-proof
plan: 25
subsystem: cli-init, go-client-docs
tags: [go, cobra, init, certs, readme, ci, gap-closure]

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-REVIEW.md findings WR-16 and WR-17"
provides:
  - "gaia init reports the certificates found on disk (Reused, CA-only, Skipped, None) and never advises gaia certs generate while a CA exists"
  - "libs/go README error-handling snippet is a compiled Example held equal to the README by a test"
  - "CI test job runs the libs/go tests"
affects: [init summary, libs/go README, CI]

actuals:
  tokens: 9000
  tasks: 2
  commits: 2
plan_head_before: a17a3a7d1870c427f585f310c30b3c76a3079ff0
plan_head_after: 5751a819cf43153670a539b14dee0741fa17538b

tech-stack:
  added: []
  patterns:
    - "README snippet pinned to a compiled Example body between marker comments, compared by a test"
    - "init advice derived from files on disk, with an invariant test over every CA-present state"

key-files:
  created:
    - libs/go/client/example_test.go
    - libs/go/client/readme_test.go
  modified:
    - apps/gaia/cmd/init.go
    - apps/gaia/cmd/init_summary_test.go
    - libs/go/README.md
    - .github/workflows/ci.yml

key-decisions:
  - "A CA is detected by cfg.TLS.CACert or ca.key (the name certs.GenerateCA writes); a CA plus a server certificate is Reused, a CA alone is CA-only"
  - "gaia certs generate itself is unchanged: no existence guard or --force (out of scope per the plan)"

requirements-completed: [INTEG-01, INTEG-02]

coverage:
  - id: D1
    description: "gaia init --skip-certs and the interactive decline path report certificates found on disk and never recommend gaia certs generate when a CA exists (WR-17)"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestCertsOnDisk"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestCertsAdviceNeverRegeneratesExistingCA"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestCertsSummaryLines"
        status: pass
    human_judgment: false
  - id: D2
    description: "libs/go README error-handling snippet compiles and equals the compiled example (WR-16)"
    requirement: INTEG-02
    verification:
      - kind: unit
        ref: "libs/go/client/readme_test.go#TestReadmeErrorsExample"
        status: pass
      - kind: other
        ref: "cd libs/go && GOWORK=off go vet ./..."
        status: pass
    human_judgment: false
  - id: D3
    description: "CI runs the libs/go tests so the README example keeps compiling"
    verification: []
    human_judgment: true
    rationale: "The workflow step is only exercised by a real CI run; locally the same command passes and the YAML parses"

duration: 25min
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 25: init certificate truthfulness and Go README example Summary

**`gaia init` now reads the certs directory and never recommends the CA-regenerating `gaia certs generate` over an existing CA, and the libs/go README error snippet is a compiled example pinned by a test and run in CI.**

## Performance

- **Duration:** about 25 min
- **Tasks:** 2
- **Files modified:** 6 (2 created, 4 modified)

## Accomplishments

- WR-17: new `certsOnDisk(cfg, skipped)` stats the CA certificate, `ca.key` and the server certificate. The `--skip-certs` branch and the interactive decline path now report Reused (CA and server cert), CA-only (a CA cert or key without a server cert: advises `gaia certs create-server` and warns not to regenerate the CA), Skipped (no CA; advises `gaia certs generate`, which is safe there) or None. A new `certsDeclineHint` applies the same rule to the decline hint. The summary heading is styled as a warning for every state except Generated and Reused.
- Invariant test `TestCertsAdviceNeverRegeneratesExistingCA`: no state that saw a CA (summary lines or decline hint) contains "certs generate".
- WR-16: `libs/go/client/example_test.go` holds `ExampleClient_GetSecret_errors` (declares `ctx`, reports the secret length, never its value; no Output comment, so compiled and vetted but not run). `readme_test.go` (`TestReadmeErrorsExample`) compares the README go block under "Namespaces and errors" with the example body between `README:begin` and `README:end` and checks every package used is in the README import group. The README block was replaced to match.
- CI: "Run Go client library tests" step (`cd libs/go && GOWORK=off go test ./...`) after "Run tests" in the test job.

## Task Commits

1. **Task 1: init reports certificates it finds (WR-17)** - `18b02ec` (fix)
2. **Task 2: Go README snippet is a compiled example, checked in CI (WR-16)** - `5751a81` (fix)

**Plan metadata:** the commit that adds this file (docs).

## RED runs (recorded)

- Task 1: tests written first. Against current code they did not compile (`certsStateSkipped`, `certsStateCAOnly`, `certsOnDisk` undefined). With temporary stubs reproducing the old behavior (certsOnDisk always None, hint always `gaia certs generate`) the run failed: `TestCertsSummaryLines/skipped`, `TestCertsSummaryLines/ca_only`, nine `TestCertsOnDisk` subtests and `TestCertsAdviceNeverRegeneratesExistingCA`. The stubs were then replaced by the real implementation (never committed).
- Task 2: with the new example and test in place and the old README, `TestReadmeErrorsExample` failed: the README block lacked `ctx := context.Background()` and the length-reporting case body (`// use secret`), and its import group omitted `context` and `fmt`.

## Verification

- `cd apps/gaia && GOWORK=off go test ./cmd/ -run 'TestCertsSummaryLines|TestCertsOnDisk|TestInitNextSteps|TestHintsResolve|TestCertsAdvice' -count=1 -v`: all PASS.
- `GOWORK=off make test`: all packages ok (including docgen).
- `cd libs/go && GOWORK=off go vet ./... && GOWORK=off go test ./... -count=1 -v`: PASS (`--- PASS: TestReadmeErrorsExample`).
- Acceptance greps: `certsStateSkipped` and `certsStateCAOnly` in init.go, `TestCertsOnDisk` in the test file, `// use secret` count 0, `ctx := context.Background()` count 1, `cd libs/go` in ci.yml count 1.
- Generated CLI reference pages: no command help text changed, so they were not regenerated.

## Decisions Made

- A server certificate with no CA on disk is not treated as a CA: skip reports Skipped.
- If a CA and a server certificate both exist and the operator declines both reuse and generation, the state is Reused (the files stay in place and the daemon uses them), with the decline hint "The existing certificates were left in place."

## Deviations from Plan

None - plan executed exactly as written.

## Issues Encountered

None. `gofmt -l` lists `apps/gaia/cmd/certs.go` and `apps/gaia/cmd/policy_test.go`; those are pre-existing, untouched here, and left alone.

## Known Stubs

None.

## Threat Flags

None. Threat T-03-55 is mitigated (state read from disk plus invariant test); T-03-56 is mitigated (the example prints the secret's length only). No new output prints a passphrase or secret value.

## Not done (by design)

- `gaia certs generate` still regenerates the CA with no existence guard and no `--force`; the plan defers that. Other advice strings that name `gaia certs generate` (cmd/errors.go hints, internal/grpcclient) are outside this plan.

## Self-Check: PASSED

- Files exist: apps/gaia/cmd/init.go, apps/gaia/cmd/init_summary_test.go, libs/go/client/example_test.go, libs/go/client/readme_test.go, libs/go/README.md, .github/workflows/ci.yml
- Commits 18b02ec and 5751a81 are ancestors of HEAD.

---
*Phase: 03-hero-deployment-core-value-proof*
*Completed: 2026-12-19*
