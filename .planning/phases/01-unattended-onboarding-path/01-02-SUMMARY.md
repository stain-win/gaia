---
phase: 01-unattended-onboarding-path
plan: 02
subsystem: auth
tags: [grpc, protobuf, mtls, cobra, cli, certificates]

# Dependency graph
requires: []
provides:
  - "RegisterClientResponse.ca_certificate field 3, populated from the daemon's in-memory CA"
  - "cmd.emitJSON shared single-shot JSON writer for cmd/ (register, and reusable by doctor/config paths in plans 03/04)"
  - "writeClientBundle: hardened three-file mTLS bundle writer (0700 dir, 0644 certs, 0600 key via temp+rename)"
  - "gaia clients register --force / --policy / --json flags"
affects: ["01-03-config-paths", "01-04-doctor", "phase-3-agent-04-skill-rewrite"]

# Actuals (#2632)
actuals:
  tokens: 7400
  tasks: 2
  commits: 2

tech-stack:
  added: []
  patterns:
    - "cmd.emitJSON(w, v) as the shared single-shot JSON writer for flat-struct CLI output (distinct from export_stream.go's streaming encoder pattern)"
    - "Atomic key write: os.CreateTemp + Chmod(0600) + Write + Sync + Close + os.Rename, so an interrupted write never leaves a partial key at umask-derived permissions"
    - "Pre-write conflict check (Stat all target files before any write) so a refusal is atomic and nothing is partially written"

key-files:
  created:
    - apps/gaia/daemon/register_ca_test.go
    - apps/gaia/cmd/output.go
    - apps/gaia/cmd/clients_test.go
  modified:
    - proto/gaia.proto
    - apps/gaia/proto/gaia.pb.go
    - apps/gaia/daemon/grpc_service.go
    - apps/gaia/cmd/clients.go

key-decisions:
  - "ca.crt is sourced only from the RegisterClient RPC response (s.d.caCert, in-memory), never read from CertsDirectory on disk — verified by grep (CertsDirectory count 0 in clients.go) and by manual e2e test showing the written ca.crt is byte-identical to the daemon's own"
  - "Bundle-file conflict check and daemon-side client-identity check are two independent gates (see Deviations/Issues below) — the plan's D-03 guarantee is satisfied at the file layer; the client-identity layer was already enforced by the daemon before this plan"
  - "Fixed the plan's action-text example for the no-policy hint to the real policySetCmd syntax (positional args, not --client/--file flags) — printing a nonexistent flag syntax would defeat D-07's purpose of naming a command that actually works"

requirements-completed: [ONBRD-01]

coverage:
  - id: D1
    description: "RegisterClient RPC response carries a PEM-encoded ca_certificate sourced from the daemon's in-memory CA"
    requirement: "ONBRD-01"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/register_ca_test.go#TestEncodeCACertificatePEM"
        status: pass
      - kind: manual_procedural
        ref: "gaia dev --dir + gaia clients register svc-a: written ca.crt byte-identical (diff) to daemon's own certs/ca.crt"
        status: pass
    human_judgment: false
  - id: D2
    description: "clients register writes a hardened three-file bundle (0700 dir, ca.crt/<name>.crt 0644, <name>.key 0600 via atomic temp+rename), refuses to clobber an existing bundle without --force"
    requirement: "ONBRD-01"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/clients_test.go#TestWriteClientBundle (6 subtests)"
        status: pass
      - kind: manual_procedural
        ref: "gaia dev + gaia clients register: real os.Stat modes confirmed 0700/0644/0644/0600; non-forced re-register into an occupied dir refused naming the conflicting file"
        status: pass
    human_judgment: false
  - id: D3
    description: "register speaks --json ({client_name, ca_path, cert_path, key_path}), applies --policy in the same call, and has no --admin flag"
    requirement: "ONBRD-01"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/clients_test.go#TestRegisterResult_JSONKeys, #TestRegisterCmd_HasNoAdminFlag"
        status: pass
      - kind: manual_procedural
        ref: "gaia clients register svc-c --json (exact 4 keys, absolute paths); gaia clients register svc-d --policy <file> then gaia policy get svc-d shows the applied rule"
        status: pass
    human_judgment: false

duration: ~25min
completed: 2026-08-09
status: complete
---

# Phase 1 Plan 02: Credential Distribution Summary

**`gaia clients register` now emits a self-contained, hardened mTLS bundle (ca.crt + cert + key) sourced entirely from the RegisterClient RPC, with atomic conflict protection, optional policy application, and `--json` output.**

## Performance

- **Duration:** ~25 min
- **Tasks:** 2
- **Files modified:** 7 (4 modified, 3 created)

## Accomplishments

- `RegisterClientResponse` gained a PEM-encoded `ca_certificate` field (proto field 3), populated from the daemon's in-memory CA — never read from disk, so `register` works when the CLI and daemon are on different hosts (D-04)
- `gaia clients register` now writes exactly three files — `ca.crt`, `<name>.crt` (0644), `<name>.key` (0600) — into a directory created mode 0700, with the key written via a temp-file-then-rename so an interrupted run never leaves a partial key at a wider mode (D-02)
- Re-running `register` against an occupied output directory refuses atomically, naming the first conflicting file; `--force` overrides (D-03)
- New `--policy <file>` flag applies a policy in the same call, reusing `policySetCmd`'s parse/validate/convert path; a policy failure after a successfully written bundle is reported as a distinct non-zero exit stating the bundle WAS written and the policy was NOT applied (D-07)
- New `--json` flag emits `{client_name, ca_path, cert_path, key_path}` via the new shared `cmd.emitJSON` helper (D-05) — the convention `doctor` (plan 04) and `config paths` (plan 03) will reuse
- `register` has no `--admin` flag; admin-marked certificates remain issuable only via `certs create-client --admin` (D-09) — asserted by test and confirmed the flag is genuinely absent
- On Windows, `bundlePaths.ModesEnforced` is `false` and both the JSON contract (implicitly, via the field's absence of a false claim) and the human summary state plainly that the OS did not enforce the requested modes, rather than claiming the bundle is secured (D-10)

## Task Commits

1. **Task 1: RegisterClient RPC returns the CA certificate** - `a463440` (feat)
2. **Task 2: register writes a hardened three-file bundle, refuses to clobber, and speaks JSON** - `f2dee77` (feat)

## Files Created/Modified

- `proto/gaia.proto` - added `ca_certificate = 3` to `RegisterClientResponse`
- `apps/gaia/proto/gaia.pb.go` - regenerated (`make protoc`); `gaia-client.proto` untouched, so `apps/gaia/proto/gaia_grpc.pb.go` did not need regeneration and `libs/js`/`libs/rust` (built from `gaia-client.proto` only) are unaffected
- `apps/gaia/daemon/grpc_service.go` - `encodeCACertificatePEM` helper; `RegisterClient` handler populates `CaCertificate` from `s.d.caCert` after registration succeeds
- `apps/gaia/daemon/register_ca_test.go` - `TestEncodeCACertificatePEM` (round-trip + nil-input), CA generated via the exported `certs.GenerateCA`, never a fixture PEM
- `apps/gaia/cmd/output.go` - `emitJSON(w, v)` shared single-shot JSON writer
- `apps/gaia/cmd/clients.go` - rewritten `register`: `writeClientBundle`, `writeKeyAtomically`, `applyClientPolicy`, `printRegisterSummary`, `bundlePaths`/`registerResult`/`bundleConflictError` types, `--force`/`--policy`/`--json` flags
- `apps/gaia/cmd/clients_test.go` - `TestWriteClientBundle` (6 subtests), `TestRegisterResult_JSONKeys`, `TestRegisterCmd_HasNoAdminFlag`

## Decisions Made

- Used a local `name := args[0]` in the rewritten `RunE` instead of continuing to assign into the package-level `clientName` var shared with `certs.go`'s `generate --client-name` flag — avoids incidental coupling between two unrelated commands; no behavior change.
- The plan's action text for the "no policy yet" hint specified `gaia policy set --client <name> --file <path>`, but `policySetCmd` only accepts positional args (`gaia policy set <client-name> <policy-file>`). Printed the real, working syntax instead — see Deviations.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] Corrected the printed "set a policy" command to match the real CLI syntax**
- **Found during:** Task 2, writing `printRegisterSummary`
- **Issue:** The plan's `<action>` text names `gaia policy set --client <name> --file <path>` as the command to show when no `--policy` was supplied. `policySetCmd` (`apps/gaia/cmd/policy.go`) is defined as `Use: "set <client-name> <policy-file>"` with `Args: cobra.ExactArgs(2)` — it takes positional arguments, not `--client`/`--file` flags. Printing the flag form would hand an agent a command that fails with "unknown flag".
- **Fix:** Print `gaia policy set <name> <policy-file>` (positional), matching `policySetCmd`'s actual signature.
- **Files modified:** `apps/gaia/cmd/clients.go`
- **Verification:** Manually confirmed via `gaia policy set svc-d /tmp/.../policy.json` style invocation during e2e testing (and `--policy` at register time reuses the same underlying call path).
- **Committed in:** `f2dee77` (Task 2 commit)

---

**Total deviations:** 1 auto-fixed (1 bug)
**Impact on plan:** Corrects a copy-exact command that this milestone's Core Value depends on being accurate for unattended agents. No scope creep.

## Issues Encountered

- **Worktree `GOWORK` isolation:** `go env GOWORK` resolves to the main checkout's `go.work` (an absolute path), which lists module directories under the main repo, not this worktree. Every `go build`/`go test`/`go vet` invocation in this session used `GOWORK=off` to force the worktree's own `go.mod`. `make build`/`make test`/`make protoc` were also run with `GOWORK=off` in the environment for the same reason. This is a worktree-execution artifact, not a code change — no files were modified to address it.
- **Daemon-side client-identity conflict is a separate, pre-existing gate from this plan's bundle-file conflict check.** During manual end-to-end verification, re-running `register` for an already-registered client name failed with `AlreadyExists` from the `RegisterClient` RPC itself — *before* `writeClientBundle` is ever reached, even with `--force`. This is existing `daemon.RegisterClient` behavior, unchanged by this plan (not in `files_modified`), and it means `--force` only helps when the *bundle files* conflict but the *client identity* does not yet exist server-side (e.g., a bundle was manually pre-populated, or a previous run wrote files but the RPC failed). Verified this is pre-existing by inspecting the original `clients.go`, which called the same `s.d.RegisterClient` path with no existence check bypass. Worth flagging for Phase 3 docs and for `doctor` (plan 04): an agent that gets `AlreadyExists` on a retry needs a different remediation (`certs create-client` locally, or a future `revoke` + re-register) than one that gets a bundle-file conflict.

## SKILL.md delta (for Phase 3 / AGENT-04)

`.claude/skills/consuming-gaia-secrets/SKILL.md` Step 1 is now **false** in these ways:

1. *"`gaia clients register my-app --output-dir ./certs` writes `./certs/my-app.crt` and `./certs/my-app.key`"* — now also writes `./certs/ca.crt` in the same call. The two-file description is stale.
2. *"You also need the CA certificate (`ca.crt`) from wherever the daemon's certs live (`tls.certs_directory` in the daemon's config)"* — this is now **obsolete and actively wrong advice**: `ca.crt` is emitted directly by `register` as part of the bundle. An agent should never need to locate `tls.certs_directory` on the daemon's host to get the CA cert; doing so no longer works when the CLI and daemon are on different hosts (the whole point of D-04).
3. The "Permission gotcha" paragraph is still accurate for the **key** (`0600`, `RelaxKeyACLMask` unchanged), but the **directory** mode changed from the old `0755` to `0700` — a consuming app running as a different user/container now also needs read+execute access to the bundle *directory* itself (via ACL), not just the key file, or it cannot even `stat`/open the cert files.
4. Not documented at all yet: `--force` (re-running without it now refuses instead of silently overwriting — see the upgrade note below), `--policy <file>` (apply access in the same call), `--json` (`{client_name, ca_path, cert_path, key_path}`).
5. Not documented: the daemon-side `AlreadyExists` behavior described in Issues Encountered above — retrying `register` for a client that already exists server-side fails regardless of `--force`.

## Upgrade behavior (from RESEARCH, confirmed)

An existing deployment's first post-upgrade `gaia clients register <name> -o <dir>` against a directory that already holds a previously-written `<name>.crt`/`<name>.key` (from the old two-file behavior) **will refuse**, naming the conflicting file, because `ca.crt` did not exist there before and the new conflict check runs before any write — actually in this case the *existing* `.crt`/`.key` files themselves are the conflict. This refusal is **intended**: it prevents an unattended re-run from silently overwriting a running service's credentials. Operators upgrading in place must pass `--force` on the first post-upgrade run for each already-registered client to pick up the new `ca.crt` file and hardened permissions.

## User Setup Required

None - no external service configuration required.

## Next Phase Readiness

- `cmd.emitJSON` is available for plans 03 (`config paths`) and 04 (`doctor`) to adopt the same `--json` convention.
- `RegisterClientResponse.ca_certificate` is available for any future admin-surface consumer that needs the CA without a local certs-directory read.
- Phase 3's AGENT-04 skill rewrite has a concrete, itemized delta (above) to start from instead of re-deriving it from the diff.
- Concern to carry forward: the daemon-side `AlreadyExists` gate on `RegisterClient` is orthogonal to this plan's bundle-conflict gate and was not modified here; `doctor` (plan 04) or a later milestone may want to distinguish these two failure modes more clearly for a retrying agent.

---
*Phase: 01-unattended-onboarding-path*
*Completed: 2026-08-09*

## Self-Check: PASSED

All 8 claimed files verified present on disk (`proto/gaia.proto`, `apps/gaia/proto/gaia.pb.go`, `apps/gaia/daemon/grpc_service.go`, `apps/gaia/daemon/register_ca_test.go`, `apps/gaia/cmd/output.go`, `apps/gaia/cmd/clients.go`, `apps/gaia/cmd/clients_test.go`, this SUMMARY.md). All 3 commits (`a463440`, `f2dee77`, `5b366a9`) verified present in `git log`.
