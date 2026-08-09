---
phase: 01-unattended-onboarding-path
reviewed: 2026-08-09T00:00:00Z
depth: standard
files_reviewed: 36
files_reviewed_list:
  - apps/gaia/audit/entry.go
  - apps/gaia/audit/entry_test.go
  - apps/gaia/audit/interceptor.go
  - apps/gaia/certs/inspect.go
  - apps/gaia/certs/inspect_test.go
  - apps/gaia/cmd/certs.go
  - apps/gaia/cmd/clients.go
  - apps/gaia/cmd/clients_test.go
  - apps/gaia/cmd/config_paths.go
  - apps/gaia/cmd/config_paths_test.go
  - apps/gaia/cmd/daemon.go
  - apps/gaia/cmd/dev.go
  - apps/gaia/cmd/doctor.go
  - apps/gaia/cmd/doctor_test.go
  - apps/gaia/cmd/help_test.go
  - apps/gaia/cmd/init.go
  - apps/gaia/cmd/output.go
  - apps/gaia/cmd/passphrase.go
  - apps/gaia/cmd/passphrase_test.go
  - apps/gaia/cmd/root.go
  - apps/gaia/cmd/rotate.go
  - apps/gaia/cmd/setup.go
  - apps/gaia/cmd/state.go
  - apps/gaia/config/config.go
  - apps/gaia/config/paths.go
  - apps/gaia/config/paths_test.go
  - apps/gaia/daemon/daemon_lifecycle.go
  - apps/gaia/daemon/daemon_test.go
  - apps/gaia/daemon/doctor.go
  - apps/gaia/daemon/doctor_daemon_checks.go
  - apps/gaia/daemon/doctor_test.go
  - apps/gaia/daemon/grpc_service.go
  - apps/gaia/daemon/passphrase.go
  - apps/gaia/daemon/passphrase_test.go
  - apps/gaia/daemon/register_ca_test.go
  - apps/gaia/internal/errors/errors.go
  - apps/gaia/proto/gaia.pb.go
  - proto/gaia.proto
findings:
  critical: 0
  warning: 3
  info: 0
  total: 3
status: issues_found
---

# Phase 01: Code Review Report

**Reviewed:** 2026-08-09T00:00:00Z
**Depth:** standard
**Files Reviewed:** 36
**Status:** issues_found

## Summary

Reviewed the unattended-onboarding-path additions: the passphrase-file self-unlock
flow (`daemon/passphrase.go`, `daemon/daemon_lifecycle.go`), the shared
flag/env/file/prompt passphrase precedence chain (`cmd/passphrase.go`), the
`clients register` three-file credential bundle writer (`cmd/clients.go`), the
`RegisterClient` CA-certificate-in-response change (`daemon/grpc_service.go`,
`proto/gaia.proto`), and the new `gaia doctor` diagnostic subsystem
(`daemon/doctor.go`, `daemon/doctor_daemon_checks.go`, `cmd/doctor.go`).

Verified against the domain-context checklist explicitly and found no Critical
issues: the safe-mode inline-`GAIA_PASSPHRASE` refusal is genuinely enforced at
all three call sites (`init`, `unlock`, `rotate-password`) and only bypassed via
`cfg.UnsafeMode`; `RegisterClient`'s response carries only the CA's public
certificate (`s.d.caCert`), never `s.d.caKey`; the private key file in a
credential bundle is written atomically via temp-file-then-rename at mode 0600;
diagnostic audit entries never carry secret values; and `daemon.RunChecks`'
shared gRPC dial is closed via `defer` on every path, including the direct
per-check test path via `resolveRunContext`.

Three Warning-level findings were confirmed, all newly introduced by this
phase (verified against `diff eda4c614b0..HEAD`), all involving TOCTOU /
non-atomicity gaps between a pre-write existence/permission check and the
actual write — the exact class of bug the domain context asked to scrutinize.
None are remotely exploitable; all require either a local concurrent process
or a local attacker who already has write access to the target path, which
limits real-world severity even though the underlying code is provably racy.

## Warnings

### WR-01: `writeClientBundle`'s clobber-refusal check is not atomic w.r.t. the writes it guards

**File:** `apps/gaia/cmd/clients.go:87-108`
**Issue:** The pre-write conflict check (`os.Stat` on `ca.crt`, `<name>.crt`,
`<name>.key`, lines 90-96) and the actual writes (lines 99-108) are two
separate steps with no locking between them. `os.WriteFile` for `ca.crt` and
`<name>.crt` uses `O_CREATE|O_TRUNC` with no `O_EXCL`, so it will silently
overwrite a file that did not exist at check-time but exists by write-time.

Concrete scenario: an agent that times out on a slow `clients register svc-a`
call and retries (a documented, expected caller behavior for this exact
command per its own docstring: "protects a running service's certificate from
being silently invalidated by a retrying caller") can run two overlapping
`writeClientBundle` calls against the same output directory. Both instances
pass the conflict check (before either has written anything), then both
proceed to write. Because `RegisterClient` issues a distinct certificate/key
pair per call, the interleaved writes can leave `ca.crt`/`<name>.crt` from one
call paired with `<name>.key` from the other — a bundle whose cert and key no
longer match, which will fail TLS handshakes with an error that gives no hint
this file-write race caused it. This directly contradicts the function's own
doc comment, which claims "a refusal is atomic (D-03)" — the refusal check is
atomic with itself, but not with the writes it is meant to gate.
**Fix:** Open all three paths with `os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)` when `force` is false (this makes the "does it already exist" check and the write a single atomic syscall), falling back to the current truncate-write behavior only when `force` is true:
```go
flags := os.O_WRONLY | os.O_CREATE | os.O_TRUNC
if !force {
    flags |= os.O_EXCL
}
f, err := os.OpenFile(caPath, flags, 0644)
if err != nil {
    if !force && os.IsExist(err) {
        return bundlePaths{}, &bundleConflictError{Path: caPath}
    }
    return bundlePaths{}, fmt.Errorf("failed to write CA certificate: %w", err)
}
```

### WR-02: `ReadPassphraseFile` has a TOCTOU race between the permission check and the read

**File:** `apps/gaia/daemon/passphrase.go:26-45`
**Issue:** `os.Stat(path)` (line 26) checks the file's mode, and a separate
`os.ReadFile(path)` (line 42) later reads its content by path a second time.
Both calls follow symlinks, so a symlink pointing at a target with the correct
0600/0400 mode is not itself a bypass — but an attacker who can replace
whatever is at `path` between the two syscalls (e.g. swap in a symlink to a
different, attacker-chosen file after the mode check passes but before the
read) can make `ReadPassphraseFile` read content that was never subject to
the permission gate the code just enforced. In practice this requires the
attacker to already have write access to the exact path configured as
`--passphrase-file` / `GAIA_PASSPHRASE_FILE`, which limits real impact (an
attacker with that access could usually achieve an equivalent outcome by
simply replacing the file outright, without racing) — but it is a genuine,
provable gap in the guarantee the function's own doc comment claims
("enforcing the same owner-only permission gate SSH uses").
**Fix:** Open the file once and stat the open file descriptor (`f.Stat()`), so the mode check and the read operate on the exact same inode with no window between them:
```go
f, err := os.Open(path)
if err != nil { ... }
defer f.Close()
info, err := f.Stat()
// ... same 0077 permission check against info.Mode() ...
data, err := io.ReadAll(f)
```

### WR-03: `--force` re-registration does not reset a pre-existing `ca.crt`/`<name>.crt`'s file mode

**File:** `apps/gaia/cmd/clients.go:99-104`
**Issue:** `os.WriteFile(path, data, 0644)` only applies its mode argument
when it creates a new file; per Go's `os.OpenFile` semantics, if `path`
already exists, `O_TRUNC` rewrites the content but the file's existing
permission bits are left untouched. Verified directly: writing to a
pre-existing file with `os.WriteFile(path, data, 0644)` leaves a prior 0600
mode unchanged. Unlike the private key (written via `writeKeyAtomically`,
which replaces the inode via `os.Rename` and therefore always lands at the
freshly-`Chmod`'ed 0600 regardless of the old file's mode), `ca.crt` and
`<name>.crt` do not go through that atomic-replace path. Concrete scenario: an
operator (or a previous partial run) leaves `ca.crt` at some non-0644 mode,
then `clients register <name> --force` is used to reissue the bundle; the
freshly-written `ca.crt` content is paired with the stale, un-reset mode,
silently diverging from the mode `printRegisterSummary`'s "mode 0644"
documentation and the command's own contract imply. Impact is limited because
`ca.crt`/`<name>.crt` are public certificates, not secret material, but the
gap is real and asymmetric with how the key file is (correctly) handled.
**Fix:** Route `ca.crt` and `<name>.crt` through the same open-with-explicit-mode-then-write pattern suggested in WR-01, or add an explicit `os.Chmod(path, 0644)` after each write so the mode is deterministic regardless of whether the file pre-existed.

---

_Reviewed: 2026-08-09T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
