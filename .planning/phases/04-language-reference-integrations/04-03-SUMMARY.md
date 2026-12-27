---
phase: 04-language-reference-integrations
plan: 03
subsystem: cli
tags: [go, cobra, grpc, revocation, doctor, docgen, guide-runner]

requires:
  - phase: 04-language-reference-integrations
    provides: "the hero stack with a per-client bundle folder (04-02) and the Go integration page that links /troubleshooting/cert.valid (04-01)"
provides:
  - "gaia clients revoke <client-name> [--yes], a confirmed command over the existing RevokeClient RPC"
  - "CheckInfo.Procedures, rendered on troubleshooting pages; cert.valid has the lost-certificate procedure"
  - "a note in the five doctor messages that print the register command"
  - "CI-only guide spec clients-revoke"
affects: [integration guides, consuming-gaia-secrets skills, troubleshooting pages]

actuals:
  tokens: 82000
  basis: touched
  tasks: 3
  commits: 9
plan_head_before: 30665f4312c22d3cd74ce7158b44d910c2b24d4c
plan_head_after: 1ec1104ea99e97f2924dfabd796eff210cee980e

tech-stack:
  added: []
  patterns:
    - "A destructive command refuses a caller with no terminal before reading input or connecting, and exits non-zero on every path that did not act"
    - "Multi-step fixes live in the doctor catalog as documentation-only procedures, apart from remediation templates"

key-files:
  created:
    - apps/docs/content/reference/cli/clients-revoke.md
    - apps/docs/test/guides/clients-revoke.md
    - apps/docs/data/guides/clients-revoke.yaml
    - apps/docs/test/clients-revoke.test.mjs
  modified:
    - apps/gaia/cmd/clients.go
    - apps/gaia/daemon/doctor.go
    - apps/gaia/internal/docgen/troubleshooting.go
    - apps/docs/content/troubleshooting/cert.valid.md
    - apps/docs/content/concepts.md
    - apps/gaia/README.md
    - README.md

key-decisions:
  - "The Internal error of revoke points at the earlier 'client revoked' log line, because the daemon does not log why a revocation failed"
  - "The procedure names `gaia policy list` for a lost admin certificate; `gaia status` swallows the connection error"
  - "Each procedure command gets a reference-page link derived from the command, so procedure text needs no markdown links"
  - "Revocation texts state that admin access is not removed; the daemon is unchanged, and closing the gap is left to the user"

requirements-completed: [INTEG-06]

coverage:
  - id: D1
    description: "gaia clients revoke revokes through the existing RPC, only after 'yes' or --yes, and every other outcome exits non-zero"
    requirement: "INTEG-06"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/clients_test.go#TestRevokeCmd_*"
        status: pass
    human_judgment: false
  - id: D2
    description: "/troubleshooting/cert.valid gives the revoke, register, import and mount sequence, generated from the Go catalog"
    requirement: "INTEG-06"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_catalog_test.go#TestCheckCatalog_Procedures; apps/gaia/internal/docgen/troubleshooting_test.go#TestTroubleshootingProcedure,TestProcedureCommandsAreReal"
        status: pass
    human_judgment: false
  - id: D3
    description: "The five doctor messages that come with the register command say a registered client cannot be registered again; command, docs_url and JSON keys are unchanged"
    requirement: "INTEG-06"
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_catalog_test.go#TestCertMessages_SayARegisteredClientCannotBeRegisteredAgain"
        status: pass
    human_judgment: false
  - id: D4
    description: "The reference page is published and in urls.manifest; concepts.md and the README describe the command; register help no longer offers --force or certs create-client for a registered client"
    verification:
      - kind: integration
        ref: "npm --prefix apps/docs run build && npm --prefix apps/docs test; make docs-check-drift"
        status: pass
      - kind: unit
        ref: "apps/gaia/cmd/clients_test.go#TestRegisterHelp_SaysWhatForceDoes"
        status: pass
    human_judgment: false
  - id: D5
    description: "On the hero stack a revoked client is denied and a new name reads the same value"
    requirement: "INTEG-06"
    verification:
      - kind: e2e
        ref: "CI job 'Guide clients-revoke'"
        status: unknown
    human_judgment: true
    rationale: "Not run. The user's rules reserve gaia clients revoke, so only CI runs the spec; the first run is pending."
  - id: D6
    description: "The success message, the confirmation prompt, the help and the lost-certificate step state that a name in tls.admin_common_names keeps admin access"
    requirement: "INTEG-06"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/clients_test.go#TestRevokeCmd_StatesTheAdminNameLimit; apps/gaia/daemon/doctor_catalog_test.go#TestCheckCatalog_Procedures"
        status: pass
    human_judgment: false

duration: 19min
completed: 2026-12-27
status: complete
---

# Phase 4 Plan 03: Lost Certificate Remedy Summary

**`gaia clients revoke` with a gate that fails closed, and a `/troubleshooting/cert.valid` procedure (revoke, register a new name, import, repoint the mount) that replaces the advice to re-register a name the daemon refuses.**

## Performance

- **Duration:** about 19 min
- **Started:** 2026-12-27T21:22:25Z
- **Completed:** 2026-12-27T21:41:01Z
- **Tasks:** 3 of 3
- **Files modified:** 18

## Accomplishments

- `gaia clients revoke <client-name> [--yes]` calls `RevokeClient` once, and only after a typed `yes` or `--yes`.
- `cert.valid` carries the lost-certificate procedure, generated from the doctor catalog. The other four troubleshooting pages are unchanged.
- `gaia doctor` adds the note and the page URL to the five messages that print the register command.
- A CI-only spec, `clients-revoke`, follows the procedure on the hero stack, with a Docker-free test that holds the page to the published steps.
- Follow-up after review: the command's texts, the procedure, `concepts.md` and `apps/gaia/README.md` no longer promise more than revocation does (see Open Items). The root `README.md` no longer says there is no revoke command.

## Task Commits

1. **Task 1** - `e5186cf` (test), `f473531` (feat)
2. **Task 2** - `8733e15` (test), `a2d0f09` (fix)
3. **Task 3** - `e8c40de` (test)
4. **Follow-up: admin name limit** - `254510e` (test), `1c43a46` (fix)
5. **Follow-up: root README** - `1ec1104` (docs). `README.md` is outside the plan's `files_modified`.

## Verification Results

| Check | Result |
|-------|--------|
| `go vet ./... && go test ./...` in `apps/gaia` (with `GOWORK=off`) | pass, 15 packages |
| `npm --prefix apps/docs run build` | pass, 56 URLs match the manifest |
| `npm --prefix apps/docs test` | 373 pass, 0 fail, 0 skipped |
| `make docs-check-drift` | clean |
| `golangci-lint run` on `cmd`, `daemon`, `internal/docgen` | 0 issues |
| `git diff 30665f4..HEAD` on `revocation.go`, `admin_auth.go`, `daemon_clients.go`, `proto` | empty |
| `git diff 7a08ebd` on `proto`, `apps/gaia/proto`, `tui`, `daemon_clients.go` | empty |
| `run-guide.mjs --list --json` | lists `clients-revoke` |
| `run-guide.mjs clients-revoke` | **not run**; pending the first CI run of job `Guide clients-revoke` |

The page's blocks were only parsed with `bash -n`, never executed.

After the follow-up, `go vet`, `go test ./...` (15 packages), `golangci-lint` on `cmd` and `daemon`, the docs build and `make docs-check-drift` passed again. The docs tests passed again after the root README change (373 pass, 0 fail, 0 skipped). The expected output on the test page was updated to the new success message; that page still has not run.

## TDD Gate Compliance

Both TDD tasks have a `test` commit before the implementation, and the classifier returned `RED_EVIDENCE_OK` for each:

- Task 1: `TestRevokeCmd_NoTerminalWithoutYesIsRefused` failed against a stub that returned nil.
- Task 2: `TestCertMessages_SayARegisteredClientCannotBeRegisteredAgain` failed because the messages had no note. A first record was `INVALID_RED` (`build_failure`) from a broken string literal in the test; it was fixed and rerun.

In both, the named test failed on its own assertion, not on build or setup.

The follow-up has the same order: `TestRevokeCmd_StatesTheAdminNameLimit` and the new assertion in `TestCheckCatalog_Procedures` failed on the old wording (`RED_EVIDENCE_OK`). The first corrected prompt then failed the existing `TestRevokeCmd_PromptStatesTheConsequence`, which expects the word "refused"; the wording was changed, not the test.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] The planned `Internal` message would have been false**
- **Found during:** Task 1
- **Issue:** The plan asks the error to say the daemon log has the cause. `mapErrorToGRPCStatus` answers "already revoked" with `internal server error` and logs nothing; the audit entry holds the same mapped text.
- **Fix:** The message keeps the RPC text, says an already revoked client is reported this way, and points at the earlier `client revoked` log line for that name. The daemon is unchanged.
- **Committed in:** `f473531`

**2. [Rule 1 - Bug] `gaia status` does not print the admin certificate fix**
- **Found during:** Task 2 (the plan asked to check)
- **Issue:** With the CA present and the admin certificate and key absent, `gaia status` prints only `Gaia daemon status: stopped`. `gaia policy list` prints `To fix this: the CA exists, so issue the admin client certificate from it: gaia certs create-client gaia_client --admin`.
- **Fix:** The procedure names `gaia policy list` and does not repeat the fix.
- **Committed in:** `a2d0f09`

**3. [Rule 3 - Blocking] The plan's `go` commands fail in a worktree**
- **Found during:** Task 1
- **Issue:** The untracked `go.work` of the main checkout is picked up, and `go test` stops with `main module (gaia) does not contain package ...` (`[setup failed]`).
- **Fix:** Ran every `go` and `make` command with `GOWORK=off`. No file changed.

**4. [Rule 3 - Blocking] `TestHintsResolve` rejected the guard message**
- **Found during:** Task 1
- **Issue:** The surface name `gaia clients revoke` was read as a command line with no argument.
- **Fix:** The guard says `the revoke confirmation requires an interactive terminal; pass --yes ...`.
- **Committed in:** `f473531`

### Small additions

- One extra block on the test page: registering the revoked name with `--force` must fail with `AlreadyExists`, which proves the sentence on `cert.valid`.
- `npm ci --ignore-scripts` in `apps/docs` from the committed lockfile, because the worktree had no `node_modules`.
- The first docs build stopped at `check-urls` on the new URL, as expected before `urls:update`.
- `reference/cli/index.md`, listed in the plan, did not change: it lists top-level commands only.

**Total deviations:** 4 auto-fixed (2 bugs in planned wording, 2 blocking).

## Open Items

**Revocation leaves admin access in place (daemon behaviour, for the user to decide).**
`checkPeerRevocation` (`daemon/revocation.go`) returns early for every method outside `GaiaClient`, and `authorizeAdmin` (`daemon/admin_auth.go`) does not look at client status. A revoked client whose Common Name is in `tls.admin_common_names` therefore keeps `GaiaAdmin` access.

- `gaia_client` is in that list by default, also when the config file omits the key; `[]` or a list without it removes it (checked with a temporary config test, not committed).
- The config is read at daemon start and there is no reload, so the change needs a restart.
- Registration refuses these names today. Such a client exists if it was registered on v0.0.1 or earlier, or before its name was added to the list.
- Removing the name also locks out an administrator certificate that has no admin marker.
- A certificate that carries the admin marker (`OU=gaia-admin`) keeps admin access whatever the list says and whatever is revoked. By the code, a lost admin certificate with the marker cannot be revoked at all.

No daemon code was changed.

## Issues Encountered

Outside this plan's files; reported, not changed:

- `.claude/skills/consuming-gaia-secrets/SKILL.md:88` says to add `--force` to replace a bundle after "Registering a name twice fails". `--force` does not get past a registered name.
- `apps/docs/content/deployment/docker-compose.md:578` and `apps/docs/content/integrations/go.md:241` say a lost certificate "cannot be issued again under the same name". That holds for `gaia clients register`. By the code (`revocation.go` checks only the registration), a `gaia certs create-client` certificate with the same name would be accepted, leaving the lost key valid too.
- `gaia doctor` still prints `... register <name> -o <dir> --force` for an expired or unparseable certificate, which fails for a registered client. D-33 keeps the command; the message now warns.
- `policy.access` prints the register command without the note, and `/troubleshooting/cert.permissions` lists it without it (both flagged in the plan).
- `README.md`, in the certificate security list, says revoked clients are rejected on every request, without the admin exception. Only the "no command to revoke" paragraph of that file was in the follow-up.
- The procedure says to import the secrets again but not where to get the values if the only copy is in Gaia. `gaia secrets export --client` may serve; it was not checked against a revoked client.

## User Setup Required

None.

## Next Phase Readiness

- Guides and skills can link `/troubleshooting/cert.valid` for a lost certificate.
- Open: the `Guide clients-revoke` job.
- `INTEG-06` is shared with other plans, so `REQUIREMENTS.md` was not marked here.

## Self-Check: PASSED

The four created files exist and the eight task and follow-up commits are ancestors of HEAD.
