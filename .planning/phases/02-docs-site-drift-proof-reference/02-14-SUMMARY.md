---
phase: 02-docs-site-drift-proof-reference
plan: 14
subsystem: docs
status: complete
tags: [docgen, config-reference, drift-gate, sensitive-fields, per-os-defaults, dev-only-marker]

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 05 config.Schema/LegacyKeys/RuntimeEnv/Precedence/DefaultPathsFor; Plan 03 devOnlyMarker; Plan 01 docgen Section contract and escaping helpers"
provides:
  - "docgen `config` section: renders content/reference/config.md from config.Schema() and its companions"
  - "validation of every `flag` tag against the live Cobra tree (command path words, then the long flag name), failing with the key and the entry"
  - "the generated /reference/config page, with its .md twin in the site build"
affects: [02-06, 02-11]

actuals:
  tokens: 16100
  tasks: 1
  commits: 2
plan_head_before: 4d87113df1cf57475f6bcf81156d3b1650e3f857
plan_head_after: 26cf958b85f3fec023bc3226af67f3e0ff49a9df

tech-stack:
  added: []
  patterns:
    - "render function takes a plain input struct (configInputs) so the golden test feeds synthetic data and the live tests feed the real schema and command tree"
    - "every static lookup table in the renderer (precedence text, per-OS rows) fails generation when the schema holds a value it does not know, so new layers or per-OS keys cannot be silently left out"

key-files:
  created:
    - apps/gaia/internal/docgen/configref.go
    - apps/gaia/internal/docgen/configref_test.go
    - apps/gaia/internal/docgen/testdata/config/config.golden.md
    - apps/docs/content/reference/config.md
  modified: []

key-decisions:
  - "Sensitive keys: the Default cell is forced empty by the renderer even when a FieldDoc carries a Default, and the never-commit notice is appended to the description; the key and its description are the only things printed"
  - "A flag tag that names a hidden command or hidden flag fails generation, because the CLI reference does not document hidden surface"
  - "Flag cells link to the CLI page of the command (`[gaia start --port](/reference/cli/start)`), so a reader can jump from a key to the flag's own page without a seventh column"
  - "Per-OS rows are derived from the keys tagged `defaults:\"per-os\"`; a per-OS key with no row in perOSSettings fails generation"

requirements-completed: [REF-03, REF-04]

duration: "~55 min"
completed: 2026-12-16

coverage:
  - deliverable: "/reference/config documents every key with type, default (or per-OS), env, flag and description, rendered from config.Schema()"
    verification:
      - {kind: test, ref: "apps/gaia/internal/docgen/configref_test.go#TestConfigLive", status: pass}
      - {kind: test, ref: "apps/gaia/internal/docgen/configref_test.go#TestConfigGolden", status: pass}
    human_judgment: false
  - deliverable: "Generation fails on an undocumented field (Schema error) or a flag tag naming a missing command or flag"
    verification:
      - {kind: test, ref: "apps/gaia/internal/docgen/configref_test.go#TestConfigSectionSchemaError", status: pass}
      - {kind: test, ref: "apps/gaia/internal/docgen/configref_test.go#TestConfigFlagValidation", status: pass}
    human_judgment: false
  - deliverable: "Sensitive keys never print a value and carry the never-commit notice"
    verification:
      - {kind: test, ref: "apps/gaia/internal/docgen/configref_test.go#TestConfigSensitive", status: pass}
      - {kind: test, ref: "apps/gaia/internal/docgen/configref_test.go#TestConfigLiveNoSecretValue", status: pass}
    human_judgment: false
  - deliverable: "Page is host independent (symbolic ~ and %APPDATA%)"
    verification:
      - {kind: test, ref: "apps/gaia/internal/docgen/configref_test.go#TestConfigHostIndependence", status: pass}
      - {kind: test, ref: "apps/gaia/internal/docgen/configref_test.go#TestConfigLiveHostIndependent", status: pass}
      - {kind: test, ref: "apps/gaia/internal/docgen/docgen_test.go#TestGenerate_NoMachinePaths", status: pass}
    human_judgment: false
  - deliverable: "Dev-only environment variable marked through the shared marker helper (callout in HTML, plain marker line in the .md twin)"
    verification:
      - {kind: test, ref: "apps/gaia/internal/docgen/configref_test.go#TestConfigDevOnlyMarker", status: pass}
      - {kind: command, ref: "npm --prefix apps/docs run build; grep checks on out/reference/config.md and config.html", status: pass}
    human_judgment: false
  - deliverable: "The warning callout looks right and is readable in a browser"
    human_judgment: true
    rationale: "Markup was checked (nextra-callout and a Warning label in config.html); the rendered look was not viewed in a browser here"
---

# Phase 2 Plan 14: Configuration reference Summary

**`/reference/config` is generated from `config.Schema()`: 40 keys across the `audit`, `daemon`, `log` and `tls` sections plus top-level keys, the config-file lookup order, precedence, per-OS defaults for Linux, macOS and Windows, nine `GAIA_*` variables and the legacy-key map, with every `flag` tag checked against the live Cobra tree and no sensitive value ever printed.**

## Sensitive fields

`audit.hmac_key` and `audit.backends[].options.headers` render as rows with the key, type and the schema's description only. The Default cell is empty, the Env and Flag cells are empty, and the description ends with `Sensitive — never commit this value; supply it from a secret store or file with 0600 permissions.` The renderer ignores `FieldDoc.Default` for a sensitive field, so a future change that makes `Schema()` return a default would still not reach the page.

Tests that prove no value reaches the output:

- `TestConfigSensitive`: a synthetic sensitive FieldDoc with `Default: "TOPSECRET-VALUE"`; the page must not contain it, the row's Default cell must be empty and the notice must be the end of the description.
- `TestConfigLiveNoSecretValue`: reads the built-in fallback HMAC key out of `apps/gaia/audit/redactor.go` (the guard fails if it cannot find the key there) and asserts it is absent from the live page, asserts the page does not mention `default-hmac-key`, asserts every sensitive FieldDoc has an empty Default, and that the notice appears once per sensitive field.

## Flag tag validation

All three `flag` tags in the tree pass against the live Cobra tree: `start --port`, `start --db-file`, `init --db-file` and `start --certs-dir`. No tag failed. Mutation check: changing `start --port` to `start --prt` in `config.go` made `TestConfigLive` and `TestGenerate_Deterministic` fail with `config key "daemon.listen_addr": flag entry "start --prt" names --prt, which "gaia start" does not define`; the file was restored with `git checkout`.

## TDD record

- **RED** (`470a01a`): `configref_test.go` plus an API skeleton in `configref.go` (empty page, section not registered) so the package compiles and 19 `TestConfig*` tests fail on their assertions. Command `cd apps/gaia && GOWORK=off go test ./internal/docgen/ -run TestConfig -count=1 -v`, exit 1. `check tdd-red-evidence` returned `RED_EVIDENCE_OK` (`target_test_failed`). Semantic assessment: the target tests executed and failed on the planned assertions against the empty skeleton page. The record is under the ignored `.gsd/tdd-evidence/02-14/` and goes away with the worktree.
- **GREEN** (`26cf958`): renderer, golden file and generated page. Full `go test ./...` passes.
- **REFACTOR:** none.

## Accomplishments

- `configSection` registers as `config`, owns `content/reference/config.md`, and takes `config.Schema` as an injectable field so a test can prove a schema error (naming the Go field) is wrapped and returned.
- Page sections in order: config file lookup (`--config`/`-c` read from the live root command, then `./gaia-config.yaml`, then the per-OS default), Precedence, Keys, Per-OS defaults, Environment variables, Legacy keys.
- Per-OS values come only from `config.DefaultPathsFor(goos, "~", "%APPDATA%")`, so the page contains `~/Library/Application Support/Gaia/gaia.db` and `%APPDATA%\Gaia\gaia.db` and no host path.
- The dev-only variable `GAIA_PASSPHRASE` is marked by exactly one call to the shared marker helper, as its own blockquote after the variable table. In the committed page that is the alert form (same as `cli/dev.md`); `out/reference/config.md` carries the marker line and no `[!WARNING]` opener.
- Site build: `config.md` appears as `/reference/config` with its `.md` twin.

## Task Commits

1. **RED:** `470a01a` (test) failing tests and skeleton
2. **GREEN:** `26cf958` (feat) section, golden, generated page

## Verification run

- `cd apps/gaia && GOWORK=off go test ./... -count=1` passes; `go vet ./...` passes; `golangci-lint run ./internal/docgen/...` reports 0 issues.
- `make docs-generate` twice with `diff -r` over `apps/docs/content`: no difference. After the commit, `git status --porcelain -- apps/docs` prints nothing.
- `npm --prefix apps/docs ci --ignore-scripts` then `npm --prefix apps/docs run build` passes (38 `.md` siblings); `npm --prefix apps/docs test` passes (30 tests).
- Acceptance greps on the committed page and the build output: `GAIA_CLIENT_TIMEOUT` 2, `Legacy keys` 13 (heading plus note text), `never commit this value` 2, `$HOME` 0; `devOnlyMarker(` in `configref.go` 1; `Local development only` in `configref.go` 0; marker line in the page 1; `> [!WARNING]` lines in `config.md` 1 and in `cli/dev.md` 1 (equal); `out/reference/config.md` has the marker line and no `[!WARNING]`; `out/reference/config.html` has `nextra-callout` and the Warning label.
- Every Go command ran with `GOWORK=off`; no repository file was changed for that.

## Deviations from Plan

Judgement calls, none a bug fix and none a change to daemon or config runtime code.

1. **Section order.** `## Keys` lists `audit`, `daemon`, `log`, `tls`, then `Top-level keys`. The plan named `daemon`, `log`, `tls`, `audit`. `Schema()` returns keys sorted and carries no struct order, so the page follows it rather than a hand-kept list that would drift.
2. **Hidden surface is rejected.** A flag tag naming a hidden command or flag fails generation, which the plan did not say. The CLI pages omit hidden flags, so a reference pointing at one would lead nowhere.
3. **Flag cells are links** to the command's CLI page; the plan said only that the column names the flag.
4. **Test seam.** `configSection` has a `schema` field (set to `config.Schema` at registration) so the schema-error path is testable without breaking the real config types.
5. **RED skeleton.** The RED commit carries an API skeleton for `configref.go` so the test package compiles; the section is not registered until GREEN.

**Total deviations:** 5 judgement calls, 0 auto-fixes. **Impact:** none on the plan's truths.

## Findings for follow-up (not changed)

- The description text comes from the Go `doc` tags, which write identifiers in plain prose (for example `tls.certs_directory`, `--unsafe`, `GAIA_CLIENT_TIMEOUT`). They are escaped, not in code spans, so in the HTML an underscore-bearing name inside prose is not monospaced. The served `.md` copy has the escapes removed, so an agent reads them correctly. Keys, env names, defaults and paths in the tables are all code spans.
- `audit.backends[].options.headers` is a `string` (a JSON object string) in the real schema; the page says so through the tag text.
- No `flag`, `env` or `doc` tag was found false against the code in the checks this plan runs (flag validation against the Cobra tree and the 02-05 guards). Tags that describe behaviour in prose (for example the log rotation and `tls.key_*` statements) were rendered as written and not re-audited here.

## Known Stubs

None.

## Threat Flags

None. The page adds no network endpoint, auth path or file access at a trust boundary.

## Not run

- Linux and Windows hosts: generation ran on macOS only. Host independence rests on `DefaultPathsFor` being pure with symbolic placeholders and on the host-independence tests; there was no second host to compare bytes.
- A browser view of the warning callout (markup checked in the built HTML only).
- `make docs-verify` / docker image (not part of this plan's verify).

## Authentication Gates

None.

## Self-Check: PASSED

- Files exist: `apps/gaia/internal/docgen/configref.go`, `apps/gaia/internal/docgen/configref_test.go`, `apps/gaia/internal/docgen/testdata/config/config.golden.md`, `apps/docs/content/reference/config.md`.
- Commits `470a01a` and `26cf958` are on the branch.
