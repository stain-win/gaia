# Deferred Items — Phase 01

Out-of-scope discoveries logged during plan execution per the SCOPE BOUNDARY
rule (fix only what the current task's changes directly caused; log
everything else here rather than fixing it).

## From 01-07 (gap closure for T-04-01 / T-04-02)

### Pre-existing data race in the doctor test daemon startup helpers

- **Found during:** Whole-plan `<verification>` gate 1 (`go test -race ./...`).
- **Symptom:** `go test -race ./daemon/...` reports a data race in
  `TestSelfUnlockFromPassphraseFile` and in every subtest of
  `TestPolicyAccessCheck` that calls `startTestDoctorDaemon` /
  `startTestDoctorDaemonWithAudit`. The race is between
  `(*Daemon).Status()` (`daemon/daemon.go:120`) and `(*Daemon).Start()`
  (`daemon/daemon_lifecycle.go:69` and `:148`) racing on the same field
  during `openDB`/`InitializeDB`.
- **Confirmed pre-existing:** Reproduced identically against the plan's
  starting commit (`174126f7ac044a8070bf3129aa6f052b600e5c58`, before any
  01-07 change) via a clean `git archive` checkout — `go test -race
  ./daemon/... -run TestPolicyAccessCheck` fails there too, with the exact
  same race signature.
- **Why out of scope for 01-07:** None of this plan's modified files
  (`certs/inspect.go`, `daemon/doctor.go`, `daemon/doctor_daemon_checks.go`,
  `cmd/doctor.go`, and their `_test.go` counterparts) overlap with the files
  involved in the race (`daemon/daemon.go`, `daemon/daemon_lifecycle.go`,
  `daemon/daemon_crypto.go`, `daemon/passphrase_test.go`). Hard constraint 6
  ("Scope discipline... these two threats only") forbids touching them here.
- **Recorded to:** `.planning/WINDOWS.md` (kind: `deviation`, id 1) so it
  remains visible at ship time.
- **Status:** Open, deferred to a future plan/phase that owns
  `daemon.go`/`daemon_lifecycle.go`.
