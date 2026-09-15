---
phase: 01-unattended-onboarding-path
fixed_at: 2026-09-15T16:30:00Z
review_path: .planning/phases/01-unattended-onboarding-path/01-REVIEW.md
iteration: 1
findings_in_scope: 8
fixed: 8
skipped: 0
status: all_fixed
---

# Phase 01: Code Review Fix Report

**Fixed at:** 2026-09-15T16:30:00Z
**Source review:** .planning/phases/01-unattended-onboarding-path/01-REVIEW.md
**Iteration:** 1

**Summary:**
- Findings in scope (critical + warning): 8
- Fixed: 8
- Skipped: 0

Note: `fix_scope` for this run was `critical_warning`. IN-01
(`policyToProto`/`capabilitiesToStrings` duplication) is Info-severity and was
intentionally left untouched, per the run's explicit scope.

**Verification environment:** all fixes were made, built, vetted, and tested
inside an isolated git worktree (`.claude/worktrees/rf-01-*`, branch
`gsd-reviewfix/01-*`), created per this agent's worktree-isolation protocol
(`workflow.use_worktrees=true` in `.planning/config.json`) to avoid racing the
foreground session on the shared main working tree. Each commit below was
verified there with `GOWORK=off go build ./...`, `GOWORK=off go vet ./...`,
and `GOWORK=off go test ./...` (the repo's top-level `go.work` is untracked
and doesn't exist inside a fresh worktree checkout, hence `GOWORK=off`). The
worktree branch was fast-forward-merged into the target branch and the
worktree/branch/sentinel were torn down as the final step of this run — the
commit hashes below are what now live on the target branch's history; the
worktree path itself no longer exists.

## Fixed Issues

### CR-01: CLI logger ignores configured log level and log file path entirely

**Files modified:** `apps/gaia/cmd/root.go`, `apps/gaia/cmd/daemon.go`,
`apps/gaia/cmd/dev.go`, `apps/gaia/log/level.go`, `apps/gaia/log/level_test.go`
**Commit:** 5f23d65
**Applied fix:** Added `log.ParseLevel(string) Level` (case-insensitive,
falls back to `LevelInfo` for unset/invalid values, matching the prior
hardcoded default so nothing regresses). `cmd/root.go`'s
`PersistentPreRunE` now calls `gaialog.Init(gaialog.ParseLevel(cfg.Log.Level),
cfg.Log.FilePath, true)` using the just-loaded config instead of the
hardcoded `(LevelInfo, "gaia_audit.log", true)`. Because `configureUnsafeMode`
(called later, inside `start --unsafe` and `dev`) rewrites `cfg.Log.FilePath`
to point inside the unsafe/dev directory, both `cmd/daemon.go`'s `startCmd`
and `cmd/dev.go`'s `runDev` now re-run `gaialog.Init` immediately after
`configureUnsafeMode` returns, so the daemon's own "running in UNSAFE LOCAL
DEV MODE" warning (and everything after it) actually lands in
`<dir>/gaia.log` as documented, not the pre-override path. No log lines are
lost: config loading itself never logs, so moving the *values* passed to
`Init` (not the call's position relative to `config.Load`) is sufficient.
Added `log/level_test.go` (`TestParseLevel`, 9 cases) covering all four
levels, case-insensitivity, whitespace, and the empty/unknown fallback.

### CR-02: `gaia dev --seed` is broken for every namespace except "common"

**Files modified:** `apps/gaia/cmd/dev.go`, `apps/gaia/cmd/dev_test.go`
**Commit:** c4a1fe4
**Applied fix:** Took option (a) from the review's fix: added an optional
`Client` field to `devSeedSecret` (defaults to `"common"` when omitted, so
existing seed files with no `client` field keep working exactly as before).
`seedSecrets` now calls `d.RegisterClient(client)` before `d.AddSecret(client,
...)` for any non-`"common"` client, tolerating `gaiaerrors.ErrClientExists`
so two seed entries can safely share a client (`RegisterClient` rejects
`"common"` as a reserved name, so registration is skipped for the default
case, matching the daemon's existing "common" pseudo-client special-casing).
Added `cmd/dev_test.go` with three tests exercising `seedSecrets` directly
against a real (unlocked, cert-backed) test daemon: a non-`"common"` client
now seeds correctly (previously failed with "client not found"), the
no-`client`-field case still defaults to `"common"`, and two entries sharing
one client don't fail on the repeated `RegisterClient` call.

### CR-03: `DeleteSecret` gRPC handler skips the input validation its sibling `AddSecret` performs

**Files modified:** `apps/gaia/daemon/grpc_service.go`,
`apps/gaia/daemon/grpc_service_test.go`
**Commit:** 734927e
**Applied fix:** Applied the review's fix verbatim — `DeleteSecret`'s handler
now validates `req.ClientName`/`req.Namespace` via `validation.ValidateName`
and `req.Id` via `validation.ValidateKey`, mirroring `AddSecret` exactly,
before calling `s.d.DeleteSecret`. Added `daemon/grpc_service_test.go`
(new file — no `grpc_service_test.go` existed previously) with a
table-driven `TestDeleteSecret_ValidatesInput` covering: a valid request
succeeds; a null byte in `namespace` is rejected (`codes.InvalidArgument`);
a null byte in `id` is rejected; an invalid client name is rejected; an
invalid namespace character set is rejected — proving the exact
boundary-confusion vector described in the finding (`namespace="a\x00b",
id="c"` colliding with `namespace="a", id="b\x00c"`) is now blocked before
it ever reaches `constructDBKey`.

### WR-01: `certs create-ca --help` prints literal `\n` instead of line breaks

**File modified:** `apps/gaia/cmd/certs.go`
**Commit:** 67fe16e
**Applied fix:** Replaced `createCaCmd.Long`'s single-line literal (with
`\n` escape sequences that render literally inside a Go raw string) with a
real multi-line raw string, as the review specified. While fixing this,
found the review's summary claim that "every sibling command... uses a real
multi-line raw string" was itself inaccurate: `createServerCmd.Long` (line
71, not cited in the finding) had the identical bug. Fixed it too for
consistency — leaving a newly-discovered instance of the exact defect
described by this finding, in the same file, would make this fix
incomplete. `createClientCmd` and `generateCmd` were confirmed correct
(verbatim multi-line raw string / single-sentence literal respectively) and
left untouched. Verified visually with `go run . certs create-ca --help`
and `go run . certs create-server --help` — both now render real line
breaks.

### WR-02: `rotate-password` cannot honor unsafe-mode passphrase relaxation the backend already supports

**Files modified:** `apps/gaia/cmd/rotate.go`, `apps/gaia/cmd/rotate_test.go`
**Commit:** 8584500
**Applied fix:** Took option (a) — added `--unsafe` (`rotateUnsafeMode`) and
`--dir` (reusing the shared `unsafeDir` package var already bound by
`start`/`dev`/`init`) flags to `rotatePasswordCmd`, mirroring the existing
pattern exactly. When `--unsafe` is passed, `runRotatePassword` now calls
the same `configureUnsafeMode(cfg)` `start`/`dev`/`init` already use before
resolving passphrases. This was necessary for two reasons, not just the one
named in the finding: (1) it sets `cfg.UnsafeMode = true`, which is what
gates the CLI's own client-side new-passphrase strength check (now skipped
in unsafe mode, matching the daemon's own bypass) and the inline
`GAIA_PASSPHRASE` allowance in `resolvePassphraseSource`; (2) it points
`cfg.TLS.CertsDirectory` at `<dir>/certs`, which turned out to be required
for the command to even dial an unsafe/dev daemon at all — `getClientConn`
loads the admin mTLS cert bundle from `cfg.TLS.CertsDirectory`, and an
unsafe daemon's certs live under its own `<dir>/certs`, not the safe-mode
default. Added `cmd/rotate_test.go` with two tests: flag registration
(`--unsafe`/`--dir` present with correct default), and that
`configureUnsafeMode` + `rotateUnsafeMode=true` correctly resolves
`cfg.UnsafeMode` and `cfg.TLS.CertsDirectory`.

### WR-03: `policy delete` has no non-interactive escape hatch

**Files modified:** `apps/gaia/cmd/policy.go`, `apps/gaia/cmd/policy_test.go`
**Commit:** c178d12
**Applied fix:** Added a `--yes`/`-y` bool flag (`policyDeleteYes`),
following the naming convention already established in this codebase by
`gaia version update --yes` ("skip confirmation prompts"), rather than
`--force` (which this codebase already uses for a different meaning —
"overwrite existing data" — in `clients register --force`). When `--yes` is
set, the `fmt.Scanln`-based confirmation prompt is skipped entirely; the
`DeletePolicy` gRPC call itself is unchanged and still goes through the
daemon's normal admin authentication/authorization — this flag skips only
the interactive confirmation, never a permission or policy check, per the
project's D-12 constraint on `--force`-style escape hatches. Added
`cmd/policy_test.go`'s `TestPolicyDeleteCmd_YesFlagSkipsConfirmationPrompt`,
which runs `policyDeleteCmd.RunE` with `--yes` set and no stdin attached
inside a goroutine with a 5s bounded `select`/`time.After` — a reintroduced
blocking `fmt.Scanln` would hang past the timeout and fail the test, instead
of the expected fast "could not connect to daemon" error from the
(deliberately empty) cert directory.

### WR-04: Config/certs/db parent directories created at 0755, looser than the project's documented 0700 convention

**Files modified:** `apps/gaia/config/config.go`, `apps/gaia/cmd/init.go`,
`apps/gaia/cmd/setup.go`, plus new tests `apps/gaia/config/config_test.go`,
additions to `apps/gaia/cmd/init_test.go`, new `apps/gaia/cmd/setup_test.go`
**Commit:** c1f6a36
**Applied fix:** Changed all four cited `os.MkdirAll(..., 0755)` call sites
to `0700`, exactly as the review specified — `config.Save`'s parent-dir
creation, `init.go`'s `handleCertificateSetup` (certs dir) and
`initializeDatabase` (db dir), and `setup.go`'s
`createDirectoriesWithProgress` (db/certs/log dirs). Note: `config.Save`'s
own exported signature and its 0600 *file* write mode (the constraint this
run was told not to touch) are unchanged — only the *directory* creation
mode changed. Confirmed no existing test asserted 0755 at any of these four
sites before changing them (grepped all `_test.go` files for `0755`; the
three hits found were unrelated — an executable-file-mode test, a test
cleanup restore, and an unrelated doctor-check test fixture). Added new
tests at every site, each using a nested not-yet-existing directory so
`MkdirAll` actually creates fresh (rather than no-op against a pre-existing
`t.TempDir()`): `config/config_test.go`'s `TestSave_CreatesParentDirAt0700`,
`cmd/init_test.go`'s `TestHandleCertificateSetup_CreatesCertsDirAt0700` and
`TestInitializeDatabase_CreatesDbDirAt0700`, and new
`cmd/setup_test.go`'s `TestCreateDirectoriesWithProgress_CreatesAt0700`
(covering all three of its directories). All four skip the mode assertion
on Windows, per the existing D-10 convention in this codebase
(`os.MkdirAll`'s mode argument is a partial no-op there).

### WR-05: `getSliceLen` is a permanent no-op — audit entries never carry list-response counts

**Files modified:** `apps/gaia/audit/interceptor.go`, new
`apps/gaia/audit/interceptor_test.go`
**Commit:** 4da2b33
**Applied fix:** Implemented `getSliceLen` using the same typed-interface
pattern `getField`/`getBoolField` already use (no reflection), as the
review's first option suggested. Added three narrow local interfaces —
`hasClients { GetClients() []*pb.Client }`, `hasSecretNamespaces {
GetNamespaces() []*pb.Namespace }`, `hasPolicies { GetPolicies()
[]*pb.Policy }` — covering exactly the three response types
`extractResponseData` calls `getSliceLen` for
(`ListClientsResponse.Clients`, `ListSecretsResponse.Namespaces`,
`ListPoliciesResponse.Policies`). Deliberately named the second interface
`hasSecretNamespaces` and typed it `[]*pb.Namespace`, not `[]string` —
`ListNamespacesResponse` has a same-named `GetNamespaces() []string`
method but `extractResponseData` never calls `getSliceLen` for that RPC,
and a `[]string`-returning method would satisfy an interface of that
shape too, silently miscounting if ever misapplied; scoping the interface
to the actual proto element type avoids that. Falls back to `-1` for
any other type/field pair so the existing `>= 0` guards at each call site
are unaffected. Required adding a `pb "github.com/stain-win/gaia/apps/gaia/proto"`
import to `audit/interceptor.go` (previously absent) — confirmed no import
cycle (`proto` has no dependency on `audit`). Added new
`audit/interceptor_test.go` with `TestGetSliceLen` (7 cases: each of the
three known type/field pairs with entries, an empty slice, a known type
with an unrelated field name, an unrelated type entirely, and a nil
object) and `TestExtractResponseData_CarriesListCounts` (3 cases)
confirming `client_count`/`namespace_count`/`policy_count` now actually
populate for `ListClients`/`ListSecrets`/`ListPolicies` responses.

## Skipped Issues

None — all 8 in-scope findings were fixed.

## Out of Scope (not attempted this run)

### IN-01: `policyToProto` / `capabilitiesToStrings` duplicated verbatim across packages

Info-severity; `fix_scope` for this run was `critical_warning`. Not
attempted, per explicit run configuration — not a finding-level skip.

---

_Fixed: 2026-09-15T16:30:00Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_
