---
phase: 02-docs-site-drift-proof-reference
plan: 09
subsystem: docs-ci
status: complete
tags: [ci, github-actions, drift-gate, docs, nx, shell]

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "02-01 make docs-generate; 02-04 protocompile generator (no protoc); 02-08 urls:check-base; 02-10/11/13/15 docs build, container, verify-site; 02-02 RequestStop signal handler"
provides:
  - "scripts/check-docs-drift.sh and make docs-check-drift: regenerate, fail on any modified, deleted or untracked file under apps/docs"
  - "CI jobs docs-drift (Docs drift) and docs-site (Docs site) in .github/workflows/ci.yml"
  - "Nx project docs (generate, build, test, check-drift, verify)"
  - "PROJECT.md signal-handler Key Decisions row marked superseded by 02-02"
affects: [phase-verification, ship]

requirements-completed: [REF-04, DOCS-01, AGENT-02, AGENT-03]

actuals:
  tokens: 6000
  tasks: 2
  commits: 3
plan_head_before: b3cf226b888a03cae462cefd59dd973764b4af78
plan_head_after: 11f936e71d928c8b234d305f2a8e1ba7a2afaee8

key-files:
  created:
    - scripts/check-docs-drift.sh
    - apps/docs/test/drift-gate.test.mjs
    - apps/docs/project.json
  modified:
    - Makefile
    - .github/workflows/ci.yml
    - apps/docs/README.md
    - deploy/docker/README.md
    - .planning/PROJECT.md

key-decisions:
  - "The gate script shows the generator's output only when generation fails, so a clean run prints nothing (the plan's 'prints nothing' criterion holds even when Go prints 'go: downloading')"
  - "Exit codes: 0 no drift, 1 drift, 2 generator or git could not run; make wraps either failure as its own exit 2"
  - "File names are escaped before they reach a ::error line (percent, CR, LF, and colon/comma in the file property), so a file name cannot forge a workflow command"
  - "Container walk is part of the docs-site job (the plan says so); it runs on the runner's loopback only"
---

# Phase 2 Plan 09: Drift gate and docs CI Summary

**`make docs-check-drift` regenerates the reference and fails, naming each file and `make docs-generate`, on any modified, deleted or new file under `apps/docs`; two read-only CI jobs run it and the full docs build plus the served-site walk on every push and pull request.**

The workflow has NOT run on GitHub. It was validated by parsing the YAML and by running every command it contains from a clean clone (below). Whether the real jobs, annotations and runner environment behave the same is exactly what the first pending human check covers.

## What was built

- **Task 1 (TDD).** `scripts/check-docs-drift.sh`: runs `DOCS_REGEN_CMD` (default `make docs-generate`) via `bash -c`, then reads `git status --porcelain --untracked-files=all -z -- "${DOCS_DRIFT_PATH:-apps/docs}"`. Empty: exit 0 and nothing printed. Otherwise one `::error title=Generated docs are stale::...` line, one `::error file=<path>::stale generated file (<modified|deleted|untracked|renamed>)` per entry, a plain list, a `git diff --stat`, and `Fix: run 'make docs-generate' and commit the result.`; exit 1. A failed generator prints `docs generation failed` plus its output and exits 2. It never stages, commits or pushes. `make docs-check-drift` (in `.PHONY` and `help`). 13 temp-repo tests in `apps/docs/test/drift-gate.test.mjs`.
- **Task 2.** Two jobs appended to `.github/workflows/ci.yml` (existing jobs untouched, no deletions in the diff); `apps/docs/project.json`; a CI section in `apps/docs/README.md`; a Docs site entry in `deploy/docker/README.md`; the one-row Outcome edit in `.planning/PROJECT.md` (1 line added, 1 removed).

## TDD record (Task 1)

- **RED** (`8c4c3c8`): the 13 tests were committed with the script absent. Target test `clean: a generator that rewrites identical bytes exits 0 and prints nothing` failed on its assertion (`127 !== 0`: the script does not exist yet); all 13 failed. `gsd_run check tdd-red-evidence` returned `RED_EVIDENCE_OK` (`target_test_failed`). Semantic assessment: the target ran and failed on the planned exit-code assertion for the intended reason (missing implementation), not on a syntax, fixture or discovery fault.
- **GREEN** (`be5c80e`): script and Makefile target; 12 of 13 passed first run. The one failure was a fixture defect in my test, not the script: `git rm` of the only file in a directory removes the directory, so the "recreate" command needed `mkdir -p` (as a real generator does). Test fixed, 13 of 13 pass.
- **REFACTOR:** none.

## Local proof of the gate (real runs, worktree left clean)

All run against the committed tree with `GOWORK=off`.

1. **Clean tree:** `make docs-check-drift` printed nothing, exit 0. Also from a fresh `git clone` outside the repository: exit 0, nothing printed.
2. **Help string changed without regenerating:** a detached `git worktree` from HEAD with `"The path to the BoltDB file"` changed to `"...BoltDB database file"` in `apps/gaia/cmd/daemon.go`. The gate exited 1 (make reports 2) and printed `::error file=apps/docs/content/reference/cli/start.md::stale generated file (modified)`, the `Generated docs are stale` title, the `git diff --stat`, and `Fix: run 'make docs-generate' and commit the result.` The probe worktree was removed.
3. **Manifest line deleted:** after `npm run build`, `apps/docs/urls.manifest` line 5 (`/`) deleted: `npm run urls:check-base -- HEAD` exited 1 with `base: / was in urls.manifest at HEAD and has been removed; the manifest is append-only (D-09)` (it also reports rule 2, the built page missing from the manifest). The intact manifest passed (exit 0). The file was restored with `git checkout -- apps/docs/urls.manifest` and compared equal to the saved copy.

Also from the clean clone, every command the `docs-site` job runs: `npm ci --ignore-scripts`; `npm test` (211 pass, 0 fail; was 198, +13); `npm run build` (45 URLs match, 45 `.md` siblings, asset gate passes); `npm run urls:check-base -- origin/main` (passes); `docker compose -f deploy/docker/docker-compose.docs.yml up -d --build --wait` (healthy); `node apps/docs/scripts/verify-site.mjs http://127.0.0.1:8080` (`verify-site: 200 checks, 0 failed`); logs and `down` (the container I started was removed). In the worktree, the YAML job check, the Superseded/Accepted greps and the numstat check from the plan also pass.

`actionlint` is not installed and was not installed; the YAML check (jobs present, triggers unchanged, permissions `{contents: read}` on both new jobs) is the only static check that ran.

## Deviations from Plan

**1. [Rule 1 - Bug] Container version stamp from `github.ref_name` would fail the build**
- **Found during:** Task 2, reading `apps/docs/scripts/lib/stamp.mjs`
- **Issue:** the plan sets `DOCS_VERSION` from `github.ref_name`. On a pull request that is `<n>/merge`, and branch names may contain `/`; the stamp accepts only `[A-Za-z0-9][A-Za-z0-9._+-]{0,99}`, so the Docker build would fail on every pull request.
- **Fix:** `DOCS_VERSION: ci-${{ github.run_number }}` (an integer), `DOCS_COMMIT: ${{ github.sha }}`, both through `env:`.
- **Files modified:** `.github/workflows/ci.yml`; documented in `apps/docs/README.md`
- **Commit:** 11f936e

**2. [Rule 3 - Consistency with the repo] `actions/setup-node@v6`, not `@v4`**
- **Issue:** the plan names `@v4`; `release.yml` already uses `actions/setup-node@v6`, and the instruction was to reuse the repository's existing pinning and introduce no new action.
- **Fix:** `@v6` with `cache: npm` and `cache-dependency-path: apps/docs/package-lock.json`. Not run on GitHub; if `cache: npm` misbehaves on v6 it is a one-line change.
- **Commit:** 11f936e

**3. [Rule 2 - Hardening] `persist-credentials: false` on both new checkouts**
- The jobs push nothing, so the token need not stay in `.git/config`. The existing jobs were not changed.

**4. [Scope] `docs-drift` has no protoc step.** Plan 04 chose protocompile (checkpoint approved), so the plan's conditional apt step does not apply; the compiled `.pb.go` files are committed.

No Rule 4 items. `release.yml` untouched. `STATE.md` and `ROADMAP.md` untouched (orchestrator owns them). Nothing pushed, no pull request opened, no `gh` write.

## Observations (not fixed, out of scope)

- Pre-existing: the `test`, `build` and `lint` jobs install `protoc-gen-go` and `protoc-gen-go-grpc` with `@latest` and run `go mod tidy`; `make cross-build` is not usable in a clean clone. Left as is, and not copied into the new jobs.
- The gate compares the working tree with what is committed, so local uncommitted edits under `apps/docs` also fail it. This is documented in the README.
- The Go environment on this machine has `GOWORK` pointing at a deleted worktree path, so Go needed `GOWORK=off` even in a fresh clone; a GitHub runner has no such setting.
- `docs-site` builds the site on the runner and again inside Docker; the plan accepts the duplicate.
- Checks run by the `docs-site` job use the compiled default docs host; `DOCS_HOST` is not required in CI.

## Known Stubs

None.

## Threat Flags

None. T-02-28: the only expression reaching a script is `github.base_ref`, via `env: BASE_REF` and quoted `"origin/$BASE_REF"`; `grep -c 'github.base_ref }}'` is 1 and it is under `env:`; the other three expressions (`run_number`, `sha`) are also under `env:`. T-02-29: job-level `permissions: contents: read`, no `secrets.*`, no `pull_request_target`, port bound to 127.0.0.1. T-02-30: porcelain with `--untracked-files=all`; one test per case. T-02-SC: `npm ci --ignore-scripts`, no dependency added or changed.

## PENDING human checks (end of phase, not performed)

Neither was run, simulated or marked passed. The orchestrator should collect both from the user.

**1. CI pull-request check — PENDING**
- *Test (verbatim):* At end of phase: open a pull request that deletes one flag definition (or edits its help text) in `apps/gaia/cmd` without running `make docs-generate`.
- *Expected (verbatim):* The `Docs drift` job fails with a `Generated docs are stale` annotation naming the affected `apps/docs/content/reference/cli/*.md` file and `make docs-generate`; the `Docs site` job passes on an unmodified branch.
- *Steps for the user:* push the branch that carries this plan; open a PR against `main` with only the help-string edit (for example the `db-file` flag help in `apps/gaia/cmd/daemon.go`) and see the `Docs drift` annotation on the PR Checks tab; separately confirm that `Docs site` is green on an unmodified PR or on the push to the branch; confirm the other jobs (`test`, `build`, `lint`, `check-client-proto-sync`) still run as before. Also look at the first `Docs site` run for the `setup-node@v6` cache step.

**2. End-of-phase visual check — PENDING**
- *Test (verbatim):* At end of phase, after this plan lands (so every page, the navigation and `/reference` exist): run `make docs-up`, open http://127.0.0.1:8080, click through the landing page, the sidebar, `/reference`, `/reference/cli/dev`, another CLI page, then open an unknown URL such as `/no-such-page` and follow both of its links, then `make docs-down`. Check at 320px and 1280px widths.
- *Expected (verbatim):* Stock Nextra docs theme renders the landing Callout and Tabs; the sidebar lists the pages in the order Overview, Reference (Overview, CLI, gRPC, Configuration), Troubleshooting (UI-SPEC sidebar order, Plan 13); `/reference` shows the overview page linking the three reference areas; the footer shows `Gaia docs · <version> (<commit>)` and nothing else; no page shows a copy-page button or menu (R1); `/reference/cli/dev` shows the dev-only marker as a yellow warning callout when Plan 03 kept the R3 alert (wrapping, no ellipsis); and the unknown URL shows the custom 404 page with its two links and the GitHub issue link (R4), where the `reference` link opens `/reference` and the `agent index` link opens `/llms.txt`, neither landing back on the 404 page.
- *Steps for the user:* from the repository root on the merged phase branch run `make docs-up`; open `http://127.0.0.1:8080` at 1280px and at 320px wide; click the landing page, each sidebar entry in the stated order, `/reference`, `/reference/cli/dev`, one other CLI page; open `/no-such-page` and click both of its links; `make docs-down`. Note that `make docs-up` replaces the local `gaia-docs:local` image.

## Self-Check: PASSED

- `scripts/check-docs-drift.sh`, `apps/docs/test/drift-gate.test.mjs`, `apps/docs/project.json` exist; Makefile target present.
- Commits `8c4c3c8`, `be5c80e`, `11f936e` are ancestors of HEAD.
- Worktree clean after all probes; the manifest restore check passed and the probe worktree was removed.
