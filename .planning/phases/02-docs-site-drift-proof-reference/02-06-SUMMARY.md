---
phase: 02-docs-site-drift-proof-reference
plan: 06
subsystem: docs
status: complete
tags: [doctor, troubleshooting, docgen, docs-host, ldflags, goreleaser, release-workflow]

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 01 docgen Section contract, escaping helpers and daemon.DefaultDocsHost; Plan 10 docsHost() on the site side; Plan 11 docs-image; Plan 14 config page (shared full-tree regeneration)"
provides:
  - "daemon.CheckCatalog(), CheckInfo and the documentedChecker registry type: every doctor check carries a Summary and its remediation command templates"
  - "docgen `troubleshooting` section: /troubleshooting plus one generated page per check id (the five URLs gaia doctor already prints)"
  - "one validated DOCS_HOST feeding make build, make cross-build, make docs-image, GoReleaser and the release workflow"
  - "runtime validation of the injected docs host (docsURLFor) and guard tests (TestDocsHostDefault, TestDocsURLFor, TestDocsHostPatternMatchesBuildScripts)"
affects: [02-07, 02-13]

actuals:
  tokens: 14600
  tasks: 3
  commits: 3
plan_head_before: ee1b76d6505f85cb08fe9369cb47413eab7bad6e
plan_head_after: 768ed6e0ee70975b5cc99d46e8b382e395e89b79

tech-stack:
  added: []
  patterns:
    - "registry typed by a documenting interface (documentedChecker) so a check without docs does not compile, while the small Checker interface pinned by TestUAT10 stays unchanged"
    - "a remediation template is checked two ways against the commands the code really emits: literal prefix, and full shape with placeholders as shell words"
    - "build-time host reaches the shell only through the environment and is checked by a case-glob plus one anchored grep; the same expression is held in Go, the Makefile and the release workflow and a test keeps the three equal"

key-files:
  created:
    - apps/gaia/daemon/doctor_catalog_test.go
    - apps/gaia/daemon/docs_host_test.go
    - apps/gaia/internal/docgen/troubleshooting.go
    - apps/gaia/internal/docgen/troubleshooting_test.go
    - apps/docs/content/troubleshooting/index.md
    - apps/docs/content/troubleshooting/daemon.reachable.md
    - apps/docs/content/troubleshooting/database.unlocked.md
    - apps/docs/content/troubleshooting/cert.valid.md
    - apps/docs/content/troubleshooting/cert.permissions.md
    - apps/docs/content/troubleshooting/policy.access.md
  modified:
    - apps/gaia/daemon/doctor.go
    - apps/gaia/daemon/doctor_daemon_checks.go
    - apps/gaia/daemon/doctor_test.go
    - Makefile
    - .goreleaser.yaml
    - .github/workflows/release.yml
    - apps/docs/README.md

key-decisions:
  - "Docs host decision is PROVISIONAL: release-env-only, chosen by the orchestrator, not selected by the user. It must be confirmed by the user before any release tag is pushed (see the section below)."
  - "Checker keeps exactly ID and Run (TestUAT10_DoctorRegistryShape pins that); the documentation methods live on documentedChecker, which the registry is typed by"
  - "The binary re-validates the host it was built with and falls back to daemon.DefaultDocsHost for anything that is not a bare https origin, instead of failing at runtime"
  - "DOCS_HOST is never pasted into a make recipe line; it is exported and referenced as a shell variable, like GAIA_BUILD_VERSION"

patterns-established:
  - "Generated pages name paths only (/troubleshooting/<id>), never a host, so a host change needs no regeneration"

requirements-completed: [AGENT-03, DOCS-01]

coverage:
  - id: D1
    description: "Each of the five doctor docs_url paths and /troubleshooting is a generated page built from the check registry; the registry cannot gain or lose a check without the pages following"
    requirement: AGENT-03
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/doctor_catalog_test.go#TestCheckCatalog"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/doctor_catalog_test.go#TestRemediationTemplatePrefixes"
        status: pass
      - kind: unit
        ref: "apps/gaia/internal/docgen/troubleshooting_test.go#TestTroubleshootingPages_FollowTheCatalog"
        status: pass
      - kind: other
        ref: "npm --prefix apps/docs run build; out/troubleshooting/{daemon.reachable,database.unlocked,cert.valid,cert.permissions,policy.access}.{html,md} and out/troubleshooting.{html,md} exist"
        status: pass
    human_judgment: false
  - id: D2
    description: "One validated DOCS_HOST drives make build, cross-build, docs-image and GoReleaser; the binary never prints a docs_url built from an invalid host"
    requirement: DOCS-01
    verification:
      - kind: unit
        ref: "apps/gaia/daemon/docs_host_test.go#TestDocsURLFor"
        status: pass
      - kind: unit
        ref: "apps/gaia/daemon/docs_host_test.go#TestDocsHostDefault"
        status: pass
      - kind: other
        ref: "GOWORK=off make build [DOCS_HOST=https://docs.example.test]; built binary's gaia doctor --json; eleven hostile values refused (see Verification)"
        status: pass
    human_judgment: false
  - id: D3
    description: "The release workflow step that blocks a release without a valid DOCS_HOST variable"
    requirement: DOCS-01
    verification:
      - kind: other
        ref: "the step's script extracted and run locally with eight values; YAML parses; not run on GitHub Actions"
        status: unknown
    human_judgment: true
    rationale: "The step was exercised as a local shell script only. It has not run inside GitHub Actions and the DOCS_HOST repository variable does not exist yet."
---

# Phase 2 Plan 06: Doctor troubleshooting pages and docs-host wiring Summary

Every `docs_url` that `gaia doctor` prints now lands on a generated page built from the check registry, and one validated `DOCS_HOST` value feeds local builds, cross-builds, the docs image, GoReleaser and a release gate.

## Docs host decision — provisional, needs user confirmation

How Task 2 was resolved, stated exactly: the orchestrator put the three options to the user. The user did not select one and replied "continue" (2026-12-17). The orchestrator therefore chose `release-env-only` as the fail-closed default: it commits released binaries to no domain, the code default is unchanged, and a release cannot silently ship the placeholder.

This is the orchestrator's provisional choice. It is not a user selection. **It must be confirmed by the user before any release tag is pushed.** The acceptance wording of Task 2 ("the human selects one option id") is therefore not met; it is recorded here as not met.

What each alternative would involve later:

- **`keep-placeholder`** (accept `https://docs.gaia.dev` for released binaries): delete the `Require a valid docs host` step in `.github/workflows/release.yml` (the block added before `Run GoReleaser`). The `DOCS_HOST: ${{ vars.DOCS_HOST }}` line under `Run GoReleaser` can stay, because GoReleaser's `envOrDefault` falls back to the placeholder when it is unset or empty. Nothing else changes.
- **`real-host`** (a host the user controls): change `DefaultDocsHost` in `apps/gaia/daemon/doctor.go` to the URL, change the literal default in the `envOrDefault "DOCS_HOST" "..."` line of `.goreleaser.yaml` to the same URL (`TestDocsHostDefault` fails until both agree), run `make docs-generate` so `apps/docs/generated/site.json` follows, and commit all four. The release gate may stay as it is or be removed. The two fixtures in `apps/gaia/cmd/doctor_test.go` (lines 83 and 113) keep a literal placeholder URL as test data and need no change.
- **Staying with `release-env-only`** requires one thing before the first tag: create the repository variable `DOCS_HOST` (Settings, Variables) holding a bare https origin. Until it exists the release fails at the new step, by design.

## What was built

### Task 1: registry documents itself, five pages generated (commits 20a67f1 RED, c2faa53 GREEN)

- `documentedChecker` embeds `Checker` and adds `Summary()` and `RemediationTemplates()`; `checks` is `[]documentedChecker`. `CheckCatalog()` reads the live registry (so the `init()`-appended policy.access is included) and returns copies.
- The `troubleshooting` docgen section owns `content/troubleshooting` and renders `index.md` plus one `<id>.md` per catalog entry. Templates go in fenced `sh` blocks, source text goes through `EscapeInline`, and pages name `/troubleshooting/<id>` as a path with no host. A malformed catalog (empty, bad or duplicate id, empty summary, no template) fails generation.
- Tests: `TestCheckCatalog`, `TestCheckCatalog_IsACopy`, `TestRemediationTemplatePrefixes` (every remediation branch of all five checks is driven; each emitted command must begin with a template's literal prefix and each template must be the shape of an emitted command), and the docgen tests. Five existing doctor fixtures gained a prefix assertion; none of their assertions changed.

RED evidence: `go test ./daemon/ -run 'TestCheckCatalog$'` failed on its assertion (catalog ids = [], want the locked five), and `gsd-tools check tdd-red-evidence` returned `RED_EVIDENCE_OK` (`target_test_failed`, go-test format). Semantic assessment: the target test ran and failed on the planned assertion, not on a build or fixture fault. The RED commit holds compile-only stubs (`CheckInfo`, `CheckCatalog`, an empty section), which is why the failure is an assertion and not a build failure. A first draft of `TestRemediationTemplatePrefixes` passed vacuously against the empty stub; I fixed it to require the five locked ids before the RED commit.

### Task 2: decision checkpoint

Resolved provisionally, see the section above.

### Task 3: one validated DOCS_HOST (commit 768ed6e)

- **Makefile:** `DOCS_HOST ?=` and `build cross-build docs-image: export DOCS_HOST := $(DOCS_HOST)`. The recipes reference it as a shell variable: `${DOCS_HOST:+-X '...daemon.docsURLHost=$DOCS_HOST'}` adds the flag only when non-empty. `CHECK_DOCS_HOST` runs first in `build`, `cross-build` and `docs-image`. A glob rejects every character outside `A-Za-z0-9.:/-` (this also rejects a newline), then one anchored `grep -Eq` requires `https://`, a host and an optional `:port`. The value is not echoed back. `docs-image` passes a valueless `--build-arg DOCS_HOST`. `make help` documents it. The plan's `DOCS_HOST_LDFLAG := $(if $(DOCS_HOST),-X '...=$(DOCS_HOST)',)` form was not used because it pastes the value into the recipe.
- **`.goreleaser.yaml`:** one ldflag, `-X ...daemon.docsURLHost={{ envOrDefault "DOCS_HOST" "https://docs.gaia.dev" }}`. GoReleaser applies no shell. `envOrDefault` falls back to the default when the variable is unset or empty (checked with `goreleaser build --snapshot`), so a local snapshot still works.
- **`release.yml`:** a `Require a valid docs host` step before GoReleaser. It reads `vars.DOCS_HOST` only through an `env:` entry and uses it only as a quoted shell variable. It fails with `::error::` when the value is empty and when it is not a bare https origin, and it echoes no value. The GoReleaser step gains `DOCS_HOST: ${{ vars.DOCS_HOST }}`. No secret, permission, trigger, action version or publish step changed.
- **Binary:** `docsURL()` now calls `docsURLFor(host, id)`, which uses the compiled default for any host that does not match `docsHostPattern`. A binary built by hand with a bad `-X` value therefore never prints a URL built from it. The tests that exercise this call `docsURLFor` and do not mutate the package variable.
- **Tests (`docs_host_test.go`):** `TestDocsHostDefault` (GoReleaser default equals `DefaultDocsHost`, exactly one `docsURLHost` ldflag, un-flagged build uses the default, default matches both the plan's `^https://[^/\s]+$` and the stricter pattern), `TestDocsURLFor` (default, valid, valid with port, and thirteen refused or defaulted shapes), `TestDocsHostPatternMatchesBuildScripts` (the expression in Go, Makefile and release.yml is the same text).
- `apps/docs/README.md` gained a paragraph on the binary side of `DOCS_HOST`.

## Verification

All run in this worktree with `GOWORK=off`, except where noted.

- `go test ./... -count=1` in `apps/gaia`: every package ok. `go vet ./...`: clean. `npm --prefix apps/docs test`: 30 of 30. `make docs-generate` is idempotent (no change under `apps/docs` after the Task 1 commit or after Task 3). `npm --prefix apps/docs run build` exits 0 and produces the six troubleshooting pages with `.md` siblings. `goreleaser check`: 1 configuration file validated.
- **`make build` with no `DOCS_HOST`:** the built binary's `gaia doctor --json` printed `https://docs.gaia.dev/troubleshooting/...`.
- **`make build DOCS_HOST=https://docs.example.test`:** the built binary printed `https://docs.example.test/troubleshooting/...`.
- **Hostile values** passed as `DOCS_HOST` to both `make build` and `make cross-build`: `https://a.test/$(touch PWNED)`, `https://a.test';touch PWNED;'`, `http://a.test`, `https://a.test/path`, `https://a.test/`, `https://user@a.test`, `https://a.test x`, `` https://a.test`touch PWNED` ``, `https://a.test;touch PWNED`, `https://a.test` plus a newline plus `foo`, `https://a.test:99999999`. Every one was refused (make exit 2, the error text printed, no build). A search of the worktree and `/tmp` found no `PWNED` file. `make docs-image` refused `https://a.test;touch PWNED` the same way, before docker ran.
- **`make cross-build`:** with `DOCS_HOST=https://docs.example.test:8443` all six targets built and the linux-amd64, windows-arm64 and darwin-arm64 binaries contain the override. Without it they do not. This needed a `go.work` kept outside the repository (see below).
- **GoReleaser snapshot build** (`--skip=before`): with `DOCS_HOST` unset or empty the binary printed the placeholder host; with `https://docs.example.test` it printed that host.
- **Release step script:** extracted from `release.yml` and run locally with eight values. Empty, the two `$(...)`/quote injections, `http://`, a path and a newline value exited 1; `https://docs.example.test` and `https://docs.example.test:8443` exited 0. The YAML parses. It has not run on GitHub Actions.

## Deviations from Plan

**1. [Rule 3 - Blocking] Registry documentation lives on `documentedChecker`, not on `Checker`**
- **Found during:** Task 1
- **Issue:** the plan extends `Checker` with `Summary` and `RemediationTemplates`, but `TestUAT10_DoctorRegistryShape` in `apps/gaia/e2e/uat_test.go` requires `Checker` to have exactly `ID` and `Run`. Loosening that assertion was not allowed.
- **Fix:** a second interface, `documentedChecker`, embeds `Checker`; the registry is typed by it, so the compile-time guarantee the plan wanted still holds.
- **Files modified:** `apps/gaia/daemon/doctor.go`, `apps/gaia/daemon/doctor_daemon_checks.go`
- **Commit:** c2faa53

**2. [Rule 2 - Missing critical functionality] Runtime validation of the injected host**
- **Found during:** Task 3 (binding constraint from the orchestrator)
- **Issue:** a `-X` value set by anyone building by hand reached `docs_url` unchecked.
- **Fix:** `docsURLFor` and `docsHostPattern` in `doctor.go`, with fallback to the compiled default.
- **Commit:** 768ed6e

**3. [Plan wording replaced by a binding constraint] DOCS_HOST through the environment**
- The plan's `DOCS_HOST_LDFLAG` make expression and its `make -n ... | grep -c 'daemon.docsURLHost=https://example.test'` verify cannot hold: `make -n` now prints `$DOCS_HOST`, not the value. I verified with the built binaries instead (above). `docs-image` also runs the host check before docker.

**4. [Test correction, not a loosening] `TestDocsURLFor/bad_port_refused`**
- My first row used `:80808`, which has five digits and legitimately matches `{1,5}`. It now uses `:808080`.

**Total deviations:** 4 (1 blocking fix, 1 added safeguard, 1 plan wording replaced, 1 test correction). **Impact:** none on scope; the plan's guarantees hold.

## Notes for later plans

- `make cross-build` builds `apps/gaia/main.go` from the repository root, so it needs a Go workspace that lists `apps/gaia`. In this worktree I used `GOWORK=<file outside the repo>`; the repository's own `go.work` is untracked in the main checkout. This predates this plan and I left it alone.
- `.github/workflows/ci.yml` has no docs drift gate; that belongs to a later plan.
- Plan 13's manifest walk can rely on the five troubleshooting URLs plus `/troubleshooting`.

## Known Stubs

None.

## Self-Check: PASSED

- Created files exist (checked with `[ -f ]`): the four Go files, the six `content/troubleshooting` pages.
- Commits 20a67f1, c2faa53 and 768ed6e are ancestors of HEAD.
- Measured commit count since `plan_head_before`: 3 production commits (the SUMMARY commit follows and is not counted in `actuals.commits`).
