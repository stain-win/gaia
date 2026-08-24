---
phase: 01-unattended-onboarding-path
reviewed: 2026-08-24T00:00:00Z
depth: standard
files_reviewed: 40
files_reviewed_list:
  - apps/gaia/audit/entry_test.go
  - apps/gaia/audit/entry.go
  - apps/gaia/audit/interceptor.go
  - apps/gaia/certs/inspect_test.go
  - apps/gaia/certs/inspect.go
  - apps/gaia/cmd/certs.go
  - apps/gaia/cmd/clients_test.go
  - apps/gaia/cmd/clients.go
  - apps/gaia/cmd/config_paths_test.go
  - apps/gaia/cmd/config_paths.go
  - apps/gaia/cmd/daemon_test.go
  - apps/gaia/cmd/daemon.go
  - apps/gaia/cmd/dev.go
  - apps/gaia/cmd/doctor_test.go
  - apps/gaia/cmd/doctor.go
  - apps/gaia/cmd/help_test.go
  - apps/gaia/cmd/init_test.go
  - apps/gaia/cmd/init.go
  - apps/gaia/cmd/output.go
  - apps/gaia/cmd/passphrase_test.go
  - apps/gaia/cmd/passphrase.go
  - apps/gaia/cmd/policy_test.go
  - apps/gaia/cmd/policy.go
  - apps/gaia/cmd/root.go
  - apps/gaia/cmd/rotate.go
  - apps/gaia/cmd/setup.go
  - apps/gaia/cmd/state.go
  - apps/gaia/config/config.go
  - apps/gaia/config/paths_test.go
  - apps/gaia/config/paths.go
  - apps/gaia/daemon/daemon_lifecycle.go
  - apps/gaia/daemon/daemon_test.go
  - apps/gaia/daemon/doctor_daemon_checks.go
  - apps/gaia/daemon/doctor_noread_unix_test.go
  - apps/gaia/daemon/doctor_test.go
  - apps/gaia/daemon/doctor.go
  - apps/gaia/daemon/grpc_service.go
  - apps/gaia/daemon/passphrase_test.go
  - apps/gaia/daemon/passphrase.go
  - apps/gaia/daemon/register_ca_test.go
  - apps/gaia/internal/errors/errors.go
  - proto/gaia.proto
findings:
  critical: 3
  warning: 5
  info: 1
  total: 9
status: issues_found
---

# Phase 01: Code Review Report

**Reviewed:** 2026-08-24T00:00:00Z
**Depth:** standard
**Files Reviewed:** 40
**Status:** issues_found

## Summary

Most of the reviewed code — especially the `gaia doctor` check registry
(`daemon/doctor.go`, `daemon/doctor_daemon_checks.go`), the unsafe-mode
config round-trip logic in `cmd/daemon.go`, and the passphrase-resolution
precedence chain in `cmd/passphrase.go` — is unusually well-documented and
well-tested, with explicit threat-model comments (T-04-01, T-04-02, D-12
etc.) and table-driven tests that assert the documented behavior matrix
directly. The `writeClientBundle` / `writeKeyAtomically` machinery in
`cmd/clients.go` correctly hardens permissions and is well covered.

That said, three concrete correctness/security defects were found, along
with several quality issues that undercut this milestone's stated goal (an
AI agent can wire Gaia into a project unattended):

- The CLI's structured logger is wired with hardcoded values and never
  reads the loaded config's `log.file_path` / `log.level` — a config field
  that exists, is documented, and is displayed back to the user, but is
  silently inert everywhere it actually matters.
- `gaia dev --seed` — a feature built specifically for this milestone's
  "wire Gaia in unattended" goal — is broken for every namespace value
  except `"common"`, because the seed schema has no client field and `gaia
  dev` never registers a client before seeding.
- `DeleteSecret`'s gRPC handler lacks the input validation its sibling
  `AddSecret` handler has, opening a namespace/id boundary-confusion path
  via the null-byte-delimited composite key.

## Critical Issues

### CR-01: CLI logger ignores configured log level and log file path entirely

**File:** `apps/gaia/cmd/root.go:61`
**Issue:** `rootCmd.PersistentPreRunE` calls
`gaialog.Init(gaialog.LevelInfo, "gaia_audit.log", true)` unconditionally,
on every single CLI invocation, with a hardcoded level and filename. This
happens *before* any command (`start --unsafe`, `init`, etc.) has a chance
to apply its own config overrides, and no other call site in the codebase
ever re-initializes the logger with `cfg.Log.FilePath` / `cfg.Log.Level`
(confirmed by grepping the whole tree — `cfg.Log.FilePath`/`cfg.Log.Level`
are read only for *display* in `cmd/setup.go`, never passed to
`gaialog.Init`). Concretely:
- A user who sets `logging.level: debug` or `logging.level: error` in
  `gaia-config.yaml`, or `GAIA_LOG_LEVEL`, gets INFO-level logging anyway.
- `gaia start --unsafe --dir ./gaia-dev` sets `cfg.Log.FilePath =
  "<dir>/gaia.log"` (per `configureUnsafeMode` and per the unsafe-mode
  directory-layout table documented in `CLAUDE.md`), but the daemon's logs
  still go to `./gaia_audit.log` in the process's cwd, not `<dir>/gaia.log`
  as documented.
- `log/slog.go`'s `Init` has no `sync.Once` guard, so this isn't even a
  "first call wins" situation — it always wins, every time.

**Fix:** Move the logger initialization to after config resolution is
final (i.e. after unsafe/ephemeral overrides are applied in `cmd/daemon.go`
/ `cmd/dev.go`), and pass the resolved `cfg.Log.FilePath` and
`cfg.Log.Level` through:
```go
// root.go PersistentPreRunE, after cfg is loaded:
gaialog.Init(gaialog.ParseLevel(cfg.Log.Level), cfg.Log.FilePath, true)
```
(Add a `ParseLevel(string) Level` helper in `log/level.go` if one does not
already exist.) For `start`/`dev`, re-init once more after
`configureUnsafeMode`/`configureEphemeralMode` mutate `cfg.Log.FilePath`.

---

### CR-02: `gaia dev --seed` is broken for every namespace except "common"

**File:** `apps/gaia/cmd/dev.go:27-31, 190-196`
**Issue:** `devSeedSecret` has no client field:
```go
type devSeedSecret struct {
    Namespace string `yaml:"namespace"`
    Key       string `yaml:"key"`
    Value     string `yaml:"value"`
}
```
and `seedSecrets` calls:
```go
if err := d.AddSecret(s.Namespace, s.Namespace, s.Key, s.Value); err != nil {
```
`daemon.AddSecret(clientName, namespace, id, value)`'s first parameter must
resolve via `findClientByName` to either the built-in `"common"`
pseudo-client or a client previously registered with `RegisterClient`
(`daemon/daemon_clients.go`). `runDev` never calls `RegisterClient` before
`seedSecrets` runs — the whole point of `gaia dev` is auto-init +
auto-unlock with no separate registration step. Consequently every seed
entry whose `namespace` is anything other than the literal string
`"common"` fails with `client not found`, and the command only reports it
as `Warning: seed failed: failed to seed <ns>/<key>: ...` and continues
starting the daemon anyway (`cmd/dev.go:130-136`) — so the failure is easy
to miss.

This directly undermines the milestone's stated core value ("an AI coding
agent can wire Gaia into a new project unattended... with no human
hand-holding"): the one command built to let an agent quickly stand up a
dev instance with pre-seeded application secrets cannot actually seed
per-application secrets.

**Fix:** Add a `Client` field to `devSeedSecret` and either (a) call
`d.RegisterClient(s.Client)` (idempotently, tolerating `ErrClientExists`)
before `d.AddSecret(s.Client, s.Namespace, s.Key, s.Value)`, or (b)
document/enforce that seed entries may only target `"common"` and reject
(fail loud, not warn-and-continue) any entry whose namespace differs from
`"common"` with a clear error naming the missing client-registration step.

---

### CR-03: `DeleteSecret` gRPC handler skips the input validation its sibling `AddSecret` performs

**File:** `apps/gaia/daemon/grpc_service.go:130-140`
**Issue:** `AddSecret`'s handler validates all three caller-supplied
fields before use:
```go
if err := validation.ValidateName(req.ClientName); err != nil { ... }
if err := validation.ValidateName(req.Namespace); err != nil { ... }
if err := validation.ValidateKey(req.Id); err != nil { ... }
```
`DeleteSecret`'s handler performs none of these checks:
```go
func (s *gaiaAdminServer) DeleteSecret(_ context.Context, req *pb.DeleteSecretRequest) (*pb.DeleteSecretResponse, error) {
    if s.d.isLocked {
        return nil, status.Error(codes.FailedPrecondition, gaiaerrors.ErrDaemonLocked.Error())
    }
    if err := s.d.DeleteSecret(req.ClientName, req.Namespace, req.Id); err != nil { ... }
    ...
}
```
`daemon.DeleteSecret` builds its BoltDB key via
`constructDBKey(client.ID, namespace, id) = bytes.Join([clientID, namespace,
id], nullByte)` — a null-byte-delimited composite key. Because `namespace`
and `id` are never validated against `validation.ValidateName`'s charset
(which forbids null bytes and `/`), a caller can pick `namespace` and `id`
values whose concatenation collides with a *different* legitimate
`(namespace, id)` pair's byte sequence, e.g.
`namespace = "a\x00b", id = "c"` produces the identical key bytes as
`namespace = "a", id = "b\x00c"`. This lets a caller delete a secret other
than the one named in the request, inconsistent with `AddSecret`'s
defense-in-depth and a real boundary-confusion risk even though the admin
service is otherwise fully trusted.

**Fix:** Validate `req.ClientName`, `req.Namespace`, and `req.Id` in
`DeleteSecret` exactly as `AddSecret` does, before calling
`s.d.DeleteSecret`:
```go
if err := validation.ValidateName(req.ClientName); err != nil {
    return nil, status.Errorf(codes.InvalidArgument, "invalid client name: %v", err)
}
if err := validation.ValidateName(req.Namespace); err != nil {
    return nil, status.Errorf(codes.InvalidArgument, "invalid namespace: %v", err)
}
if err := validation.ValidateKey(req.Id); err != nil {
    return nil, status.Errorf(codes.InvalidArgument, "%v", err)
}
```

## Warnings

### WR-01: `certs create-ca --help` prints literal `\n` instead of line breaks

**File:** `apps/gaia/cmd/certs.go:47`
**Issue:** `createCaCmd.Long` is a Go raw string literal (backtick-delimited)
containing `\n` sequences:
```go
Long:  `Creates a new self-signed Certificate Authority (CA).\n\nThis command generates two files:\n- ca.crt: ...`,
```
Inside a raw string literal, `\n` is **not** interpreted as a newline — Go
emits the two literal characters `\` and `n`. Every sibling command
(`createServerCmd`, `createClientCmd`, `generateCmd`) uses a real
multi-line raw string instead, so this is the only help text in the file
that renders wrong.
**Fix:** Replace the single-line literal with a real multi-line raw string,
matching the other `Long` fields in this file:
```go
Long: `Creates a new self-signed Certificate Authority (CA).

This command generates two files:
- ca.crt: The public root certificate.
- ca.key: The private key for the CA (keep this secure).

This is the first step in setting up Gaia's mTLS security. The generated CA
will be used to sign all server and client certificates.`,
```

### WR-02: `rotate-password` cannot honor unsafe-mode passphrase relaxation the backend already supports

**File:** `apps/gaia/cmd/rotate.go:39-98`, `apps/gaia/cmd/rotate.go:96`
**Issue:** `daemon.RotatePassword` genuinely supports skipping strength
validation when the running daemon is in unsafe mode (proven by
`daemon/daemon_test.go`'s `TestRotatePassword_UnsafeMode_SkipsValidation`).
However `rotatePasswordCmd` has no `--unsafe`/`--dir` flags at all, and
`cfg.UnsafeMode` is a `yaml:"-"` runtime-only field never populated by
`config.Load` — so `cfg.UnsafeMode` is always `false` for this command.
Two consequences: (1) `resolvePassphraseSource`'s inline-`GAIA_PASSPHRASE`
allowance for unsafe mode (used for the *current* passphrase) can never
trigger here, and (2) the new-passphrase strength check at line 96 —
`encrypt.ValidatePassword(string(newPassphrase))` — is unconditional, with
no unsafe-mode bypass at all. A developer running an unsafe/dev database
who wants to rotate to a simple test passphrase cannot do so via the CLI,
even though the daemon backend they're talking to would accept it.
**Fix:** Either add `--unsafe`/`--dir` flags to `rotatePasswordCmd` mirroring
`start`/`init`, resolving `cfg.UnsafeMode` the same way, or explicitly
document that `rotate-password` always enforces strength regardless of the
target database's mode (and skip the dead-end debug expectation).

### WR-03: `policy delete` has no non-interactive escape hatch

**File:** `apps/gaia/cmd/policy.go:199-212`
**Issue:** `policyDeleteCmd` always blocks on `fmt.Scanln(&confirm)` with
no `--force`/`--yes` flag:
```go
fmt.Print("Continue? (yes/no): ")
var confirm string
if _, err := fmt.Scanln(&confirm); err != nil {
    return fmt.Errorf("failed to read input: %w", err)
}
```
Every other mutating admin command touched in or adjacent to this
milestone (`clients register --force`, `gaia start --passphrase-file`,
`gaia init --passphrase-file`) has a non-interactive path by design (D-12
elsewhere in this codebase explicitly calls this out as a requirement).
`policy delete` is the one mutating command an unattended agent or CI
script cannot drive without a TTY: with stdin not a terminal,
`fmt.Scanln` will either block or return an error, and there is no flag to
skip the prompt.
**Fix:** Add a `--force`/`-y` bool flag that skips the confirmation prompt
entirely, consistent with the non-interactive-parity pattern already
established elsewhere in this codebase for destructive operations.

### WR-04: Config/certs/db parent directories created at 0755, looser than the project's documented 0700 convention

**File:** `apps/gaia/config/config.go:229`, `apps/gaia/cmd/init.go:368`,
`apps/gaia/cmd/init.go:407`, `apps/gaia/cmd/setup.go:348`
**Issue:** `CLAUDE.md` states "config/cert/key files are expected at 0600
inside 0700 directories," and `cmd/daemon.go`'s `configureUnsafeMode`
(`os.MkdirAll(absDir, 0700)`) and `cmd/clients.go`'s `writeClientBundle`
(`os.MkdirAll(absDir, 0700)` + explicit `os.Chmod(absDir, 0700)`) both
follow that convention. But the "safe"/production paths do not:
```go
// config/config.go Save()
if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil { ... }
// cmd/init.go handleCertificateSetup
if err := os.MkdirAll(cfg.TLS.CertsDirectory, 0755); err != nil { ... }
// cmd/init.go initializeDatabase
if err := os.MkdirAll(dbDir, 0755); err != nil { ... }
// cmd/setup.go createDirectoriesWithProgress
_ = os.MkdirAll(dir, 0755)
```
The certificate/key *files themselves* are written at 0600/0644
(`certs/disk.go`), so this is not a content-disclosure bug, but a 0755
directory lets any local user enumerate filenames (`ca.crt`, `ca.key`,
`gaia.db`, `gaia-config.yaml`) and their existence/mtimes, which the 0700
convention documented elsewhere in this same codebase is meant to prevent.
**Fix:** Use 0700 consistently for these directory creations, matching the
unsafe-mode and client-bundle code paths.

### WR-05: `getSliceLen` is a permanent no-op — audit entries never carry list-response counts

**File:** `apps/gaia/audit/interceptor.go:298-337, 383-389`
**Issue:**
```go
func getSliceLen(_ any, _ string) int {
    // For simplicity, we return -1 if we can't determine the length
    // A more complete implementation would use reflection
    return -1
}
```
Every call site guards with `if clients := getSliceLen(resp, "Clients");
clients >= 0`, so `client_count`, `namespace_count`, and `policy_count`
are dead branches that can never execute — `ListClients`, `ListSecrets`,
and `ListPolicies` audit response entries never carry the count data the
code is structured to record. Not a security issue (nothing sensitive is
lost — the intent was explicitly "not the secrets, just the count"), but
it is inert code shipped as if functional, and any log-based alerting or
review workflow relying on these fields will silently get nothing.
**Fix:** Either implement `getSliceLen` with `reflect.ValueOf(obj).Elem()`-
style slice-length extraction against the known proto getters (mirroring
`getField`'s typed-interface pattern instead of full reflection, e.g. a
`hasClients interface{ GetClients() []*pb.Client }` assertion), or remove
the dead branches and the count fields from the audit entry shape until
implemented.

## Info

### IN-01: `policyToProto` / `capabilitiesToStrings` duplicated verbatim across packages

**File:** `apps/gaia/cmd/policy.go:403-425`, `apps/gaia/daemon/grpc_service.go:527-565`
**Issue:** Both files define identical `policyToProto(*policy.Policy)
*pb.Policy` and `capabilitiesToStrings([]policy.Capability) []string`
helpers. This is a cross-package duplication (`cmd` cannot import
`daemon`'s unexported helpers), so it isn't trivially fixable without a
small shared package, but it is worth flagging: a future change to the
proto/domain mapping (e.g. a new `PolicyRule` field) has to be applied in
two places, and nothing enforces they stay in sync besides tests.
**Fix (optional):** Extract both helpers into a small shared package (e.g.
`policy` itself, or a new `internal/policyconv`) importable from both
`cmd` and `daemon`.

---

_Reviewed: 2026-08-24T00:00:00Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
