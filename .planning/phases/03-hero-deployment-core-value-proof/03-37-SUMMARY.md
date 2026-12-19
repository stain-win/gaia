---
phase: 03-hero-deployment-core-value-proof
plan: 37
subsystem: cli-init
tags: [go, cobra, init, certs, hints-test, gap-closure]
status: complete

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-REVIEW-GAPS.md findings GO-01 and GO-05; 03-25 certsOnDisk (WR-17)"
provides:
  - "gaia init prints the runnable line `gaia certs create-server localhost` in the decline hint and the CA-only summary"
  - "the hints test validates unquoted, fully scanned `gaia ...` literals against the found command's cobra Args"
  - "certsOnDisk distinguishes an uninspectable directory (certsStateUnreadable) and a one-file CA (certsStateCAIncomplete); neither advises a command"
affects: [init summary, hints test]

actuals:
  tokens: 6000
  tasks: 2
  commits: 2
plan_head_before: f71333f7b907955db4480a8ebad2cab891467910
plan_head_after: caf1705260958464f9f287b2ff9d3c37ae8b1313

tech-stack:
  added: []
  patterns:
    - "hint scanner returns structured occurrences (quoted, complete, placeholder count) so a test can run cobra ValidateArgs on pasted advice"
    - "stat errors other than fs.ErrNotExist are a state of their own, never read as absence"

key-files:
  created: []
  modified:
    - apps/gaia/cmd/init.go
    - apps/gaia/cmd/hints_test.go
    - apps/gaia/cmd/init_summary_test.go

key-decisions:
  - "certsOnDisk returns (certsState, certsDetail); the detail carries the inspection error and the missing CA file name, and printSuccessSummary re-inspects for the two states that need it instead of widening handleCertificateSetup"
  - "ca.crt plus server.crt without ca.key stays certsStateReused (the layout handleCertificateSetup itself reuses, and the existing TestCertsOnDisk row); incomplete means exactly one CA file and no ca.crt+server.crt pairing"

requirements-completed: [INTEG-01]

coverage:
  - id: D1
    description: "Every command gaia init advises after finding a CA can be pasted and run as printed (GO-01)"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestCertsSummaryLines"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestCertsAdviceNeverRegeneratesExistingCA"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/hints_test.go#TestHintsResolve"
        status: pass
    human_judgment: false
  - id: D2
    description: "The hint test rejects an unquoted command with too few or too many positional arguments, counting placeholders (GO-01)"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/hints_test.go#TestHintArgsValidation"
        status: pass
    human_judgment: false
  - id: D3
    description: "An uninspectable certs directory and a one-file CA are reported as such, with no command (GO-05)"
    requirement: INTEG-01
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestCertsUnreadableAndIncompleteStates"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/init_summary_test.go#TestCertsOnDisk"
        status: pass
    human_judgment: false
---

# Phase 3 Plan 37: init advice is runnable and never destructive Summary

`gaia init` now prints `gaia certs create-server localhost` (the command needs a hostname), the hints test checks pasted commands against cobra's argument validators, and certsOnDisk no longer reads a stat error as "no CA".

## Tasks

| Task | Name | Commit | Files |
| ---- | ---- | ------ | ----- |
| 1 | Hint commands must satisfy cobra Args; init prints a runnable create-server line (GO-01) | 6b8e9e4 | hints_test.go, init.go, init_summary_test.go |
| 2 | certsOnDisk distinguishes unreadable and incomplete CA states (GO-05) | caf1705 | init.go, init_summary_test.go |

## RED evidence (Task 1)

With the new scanner and `validateGaiaArgs` in place and init.go unchanged, `go test ./cmd -run TestHintsResolve` failed on exactly the two literals the plan predicted and nothing else:

```
--- FAIL: TestHintsResolve (0.01s)
    hints_test.go:259: init.go:489: "A CA already exists; add the server certificate with: gaia certs create-server" gives `gaia certs create-server` arguments cobra rejects: `gaia certs create-server` given 0 argument(s): accepts 1 arg(s), received 0
    hints_test.go:259: init.go:523: "  Run:    gaia certs create-server" gives `gaia certs create-server` arguments cobra rejects: `gaia certs create-server` given 0 argument(s): accepts 1 arg(s), received 0
```

(An earlier first attempt showed `TestHintsResolve` passing because my edit of its loop had not applied; I caught it by reading the passing run against the init.go literals and fixed the loop before recording the RED above.)

Task 2 was written implementation-first: its signature changes (certsOnDisk, certsSummaryLines, certsDeclineHint) make the old tests fail to compile rather than fail on an assertion, so a separate RED run was not recorded for it. The new test's assertions name today's behaviour (unreadable directory read as none/skipped with `gaia certs generate`; one-file CA read as CA-only), which the code replaced.

## What changed

- **Hint scanner** (`hints_test.go`): `scanGaiaInvocations` returns, per occurrence, the command words, whether a quote or backtick precedes `gaia`, plain words after a placeholder, the placeholder count, and whether the scan ended cleanly (end of text, end of line, sentence punctuation). `extractGaiaCommands` is a thin wrapper, so its existing test is unchanged. `validateGaiaArgs` runs `found.ValidateArgs` on leftover words plus one stand-in per placeholder, only for unquoted, cleanly ended occurrences. `TestHintArgsValidation` pins 13 cases, including quoted prose, flags, paths and format verbs being unchecked.
- **init.go advice**: decline hint and CA-only summary print `gaia certs create-server localhost` as an exact line, with a separate clause about the daemon's DNS name. CA-only wording is now "CA files found, server certificate missing".
- **certsOnDisk**: stats each file once; `fs.ErrNotExist` is absence, any other error gives `certsStateUnreadable` with a wrapped error (`inspect <path>: ...`). Exactly one of ca.crt / ca.key gives `certsStateCAIncomplete` naming the missing file. Neither state's summary or hint contains a `gaia certs` command; the error text and directory are named.
- **Tests**: the exact-line helpers `gaiaCommandLines` / `containsLine`; `TestCertsUnreadableAndIncompleteStates` (mode-0000 directory, skipped under root; file-as-directory; two incomplete shapes; complete CA stays CA-only); the WR-17 invariant now also covers the two new states.

## Deviations from Plan

### Judgement calls

**1. [Interpretation] ca.crt + server.crt without ca.key stays Reused.** The plan's Task 2 action says "exactly one of the two CA files present (with or without a server certificate)" is incomplete, but the existing TestCertsOnDisk row "ca and server cert -> Reused" and handleCertificateSetup's own reuse check (ca.crt + server.crt, used by the passing init_test case) treat that layout as reusable, and the plan states existing states are otherwise unchanged. I kept it Reused. The plan's explicit cases (ca.key + server.crt without ca.crt; ca.crt alone) are incomplete. If the user wants ca.crt + server.crt without the key reported as incomplete, it is a one-line change in certsOnDisk plus the TestCertsOnDisk row.

**2. [Existing tests adjusted]** TestCertsOnDisk rows "ca cert only" and "ca key only" moved from CAOnly to CAIncomplete (this is the plan's GO-05 behaviour); TestCertsSummaryLines "ca only" now expects the review wording ("CA files found", "server certificate missing") instead of "existing CA". Other call sites pass an empty `certsDetail{}`.

No other `gaia` literal was flagged by the new Args check, so no literal outside init.go changed.

### Observed, not fixed (out of scope)

`handleCertificateSetup` decides "certificates exist" with its own `os.Stat` calls that also read any error as absent (init.go, the `certsExist` block). With `--auto-certs` and an uninspectable certs directory that path proceeds to generation, which would fail on the same permission error in practice but is the same class as GO-05. The plan names only certsOnDisk; recorded here for the user to schedule.

## Verification

- `cd apps/gaia && GOWORK=off go vet ./...` exit 0; `GOWORK=off go test ./... -count=1` exit 0 (whole module).
- Task 1 and Task 2 automated verify commands print `task1-ok` / `task2-ok`.
- Acceptance greps: `gaia certs create-server"` in init.go = 0; `ValidateArgs` in hints_test.go >= 1; `certsStateUnreadable` = 8, `certsStateCAIncomplete` = 9 in init.go.
- `gofmt -l` flags only `certs.go` and `policy_test.go`, both untouched by this plan (pre-existing).
- Docker: none used. No generated docs page changed (run-time strings only).

## Known Stubs

None.

## Threat Flags

None. T-03-92 (advice that regenerates a CA after a permission error) and T-03-93 (advice that cannot run) are mitigated by the unreadable state and the Args-validating hint test.

## Self-Check: PASSED

- apps/gaia/cmd/init.go, hints_test.go, init_summary_test.go exist and are committed in 6b8e9e4 and caf1705 (both ancestors of HEAD).
