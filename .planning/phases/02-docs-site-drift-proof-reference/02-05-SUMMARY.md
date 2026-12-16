---
phase: 02-docs-site-drift-proof-reference
plan: 05
subsystem: config
status: complete
tags: [config, struct-tags, reflect, ast-guards, env-vars, per-os-defaults, drift-gate]

requires:
  - phase: 02-docs-site-drift-proof-reference
    provides: "Plan 04 docgen conventions; Plan 01 docgen Section contract (consumed later by Plan 14)"
provides:
  - "doc/env/flag/defaults/sensitive struct tags on every YAML-tagged config field (40 fields across the seven structs reachable from Config)"
  - "config.Schema(): every YAML key as a dotted path with type, default, env, flags and description, read from the tags; errors naming the Go field when a doc tag is missing"
  - "config.LegacyKeys(), config.RuntimeEnv, config.Precedence and config.DefaultPathsFor(goos, home, appData): pure data for the generated reference"
  - "guard tests (AST, behavioural, repo-wide GAIA_* scan, per-OS, sensitive, template keys, legacy keys, precedence) that run under make test"
affects: [02-14]

actuals:
  tokens: 15100
  tasks: 1
  commits: 2
plan_head_before: 38ac4b3654023af0c3f1aa13a5d303eea3c02dde
plan_head_after: aecdb4ce4b2f96d0c2f19c2f5729aed9b4cb3187

tech-stack:
  added: []
  patterns:
    - "struct tags carry the reference text; a reflect walker turns them into FieldDoc, and an unsupported Go type or unknown tag value is an error so new fields force a documentation decision"
    - "AST guard: the (GAIA_ name -> assigned cfg field) pairs in loadConfigFromEnv must equal the env tags, plus a t.Setenv behavioural check that exactly that field changes"
    - "repo-wide guard: every string-literal GAIA_* read in non-test Go code under apps/gaia is an env tag or in RuntimeEnv, and every declared name is still read"

key-files:
  created:
    - apps/gaia/config/schema.go
    - apps/gaia/config/schema_test.go
    - apps/gaia/config/env_guard_test.go
  modified:
    - apps/gaia/config/config.go

key-decisions:
  - "The code is the truth: where a field is parsed but never read (daemon.timeout, log.max_*, tls.key_algorithm, tls.key_size) the doc tag says so instead of describing an effect the code does not have"
  - "windowsJoin is a small hand-written join (backslash, forward slashes normalised, trailing separator dropped) so DefaultPathsFor stays free of os, runtime and path/filepath; schema.go's imports are asserted by a test"
  - "hostDefaultPaths calls os.UserHomeDir on every OS and treats an error as an empty home, which DefaultPathsFor maps to the original relative fallbacks"
  - "flag tag for daemon.db_file lists init --db-file as well as start --db-file, because runInit writes cfg.Daemon.DBFile from that flag"

requirements-completed: [REF-03, REF-04]

duration: "~50min (estimated; the start timestamp was not captured)"
completed: 2026-12-16
---

# Phase 2 Plan 05: Config schema from struct tags Summary

**The config package now describes itself: every YAML field carries a `doc` tag, the seven environment overrides carry `env` tags proven equal to `loadConfigFromEnv` by AST and behavioural tests, `config.Schema()` renders the lot (failing on any undocumented field), and per-OS defaults are exposed through a pure `DefaultPathsFor`.**

## Runtime behaviour

No non-test, non-tag line of runtime behaviour in `apps/gaia/config` changed. The only non-tag edits to `config.go` are the four `getDefault*` helpers, which now delegate to `DefaultPathsFor` and return the same values (verified against a verbatim copy of the old resolvers, including a trailing-separator home directory), keeping their error messages. No default value, env var name, precedence rule, validation or `yaml:"-"` field was touched; `UnsafeMode`, `UnsafeDir`, `EphemeralMode`, `EphemeralDir` and `PassphraseFile` still carry only `yaml:"-"` and appear in neither the schema nor any tag. No file under `apps/gaia/cmd` was edited and no dependency was added.

## TDD record

- **RED** (`8805954`): tests plus an API-skeleton `schema.go` (returns zero values) so the package compiles and the tests fail on assertions. Target `TestEnvTagsMatchLoader`; command `cd apps/gaia && GOWORK=off go test ./config/... -count=1 -v`, exit 1, 21 failing tests. `gsd-tools check tdd-red-evidence` returned `RED_EVIDENCE_OK` (`target_test_failed`). Semantic assessment: the target compiled and failed on the planned assertion, no env tags existed against seven loader bindings; the other failures were the stub returning empty data. Evidence record is under the ignored `.gsd/tdd-evidence/02-05/` and goes away with the worktree.
- **GREEN** (`aecdb4c`): tags on `config.go`, the real `schema.go`, delegation of the `getDefault*` helpers. All config tests pass.
- **REFACTOR:** none needed.
- **Guard sensitivity** was checked by mutation (each reverted): removing a doc tag, renaming an env tag, planting a stray `os.Getenv("GAIA_...")` in `cmd/`, pointing the loader at a different field, and changing a default each made the expected tests fail.

## Accomplishments

- 40 `doc` tags, 7 `env` tags, flag tags on `listen_addr` (`start --port`), `db_file` (`start --db-file, init --db-file`) and `certs_directory` (`start --certs-dir`), `defaults:"per-os"` on `db_file`, log `file_path`, `certs_directory`, and `sensitive:"true"` on `audit.hmac_key` and `audit.backends[].options.headers`.
- `Schema()` returns 40 keys sorted and unique, including sections (`daemon`) and list elements (`audit.backends[].options.headers`); defaults come from `NewDefaultConfig()` and are empty for per-OS, sensitive, section and list-element fields.
- `DefaultPathsFor` reproduces every fallback of the old resolvers for linux, darwin, windows (with and without `APPDATA`) and an unknown GOOS; `ConfigFile` is empty when unresolvable.
- Guards: `TestEnvTagsMatchLoader`, `TestEnvTagsBehaviour`, `TestNoUndeclaredGaiaEnv` (with a planted-fixture case), `TestRuntimeEnv`, `TestPerOSTagged`, `TestTemplateKeysInSchema`, `TestLegacyKeys`, `TestPrecedenceOrder`, `TestDefaultPathsFor`, `TestSchema*`.

## Task Commits

1. **Task 1 RED:** `8805954` (test) failing config schema and env guard tests
2. **Task 1 GREEN:** `aecdb4c` (feat) tags, schema, pure per-OS defaults

## Verification run

- `cd apps/gaia && go test ./config/... -count=1 -v` passes (15 top-level tests); `go vet ./config/...`, `go build ./...`, `GOOS=windows GOARCH=amd64 go build ./...` and `GOOS=darwin GOARCH=arm64 go build ./...` pass; the config test binary also compiles for windows and linux.
- `make test` (all packages) and `go vet ./...` pass; `golangci-lint run ./config/...` reports 0 issues.
- `make docs-generate` then `git status --porcelain -- apps/docs` prints nothing.
- Acceptance greps: `doc:"` lines 40 (needs 40 or more), `env:"GAIA_` lines 7, `func DefaultPathsFor` count 1; the three named tests show `--- PASS`.
- Every Go command ran with `GOWORK=off` (the main checkout's untracked `go.work` does not list this worktree). No repository file was changed for that.
- Not run: the Windows host parity of `windowsJoin` against `filepath.Join` (no Windows host). The test compiles for windows and the table cases pin the expected strings.

## Tag versus code mismatches

None for env names, defaults or flag names: the seven env tags equal the loader on the first run, and `start --port`, `start --db-file`, `start --certs-dir` exist and write the fields the plan names. Differences between the plan text and the code, resolved in favour of the code:

1. `start --port` replaces the whole `daemon.listen_addr` (a bare number becomes `:<port>` and binds all interfaces), not just the port. The tag's doc says so.
2. `init --db-file` also writes `daemon.db_file` (`runInit`), so it is in the `flag` tag in addition to the three the plan lists. `config paths --db-file/--certs-dir` only preview and are not tagged.
3. `GAIA_PASSPHRASE` is read by `init`, `unlock`, `rotate-password` (refused with an error outside unsafe mode) and `gaia dev`; `gaia start` does not read it. The `RuntimeEnv` doc reflects that.

## Findings recorded in the tag text, not changed (for Plan 14 and follow-up)

These are real behaviours the generated page will state; none was altered here.

- `daemon.timeout`: parsed (and settable by `GAIA_DAEMON_TIMEOUT`) but nothing reads it.
- `log.max_size_mb`, `log.max_backups`, `log.max_age_days`: parsed but unused; `log.Init` rotates at a fixed 10 MB, 5 files, 10 days. The schema default for `max_age_days` is 7, which is not what the logger uses.
- `tls.key_algorithm`, `tls.key_size`: only printed by `gaia setup`; certificates are always RSA-4096 (CA), RSA-2048 (server), ECDSA P-256 (client).
- `grpc_client_timeout` is read only by `gaia status`.
- If audit initialization fails (for example an unknown backend `type`), the daemon logs a warning and runs with audit off. An empty `audit.hmac_key` falls back to a built-in key (the key itself is not in any tag).
- Legacy flat format: `grpc_port` becomes `0.0.0.0:<port>` (all interfaces); `grpc_server_name` is accepted and ignored; legacy keys are applied only while `daemon.listen_addr` is unset or at its default.
- `rotate-password` resolves the new passphrase through the same chain with no flag, so `GAIA_PASSPHRASE_FILE` can also supply it (observation only).

## Deviations from Plan

### Auto-fixed Issues

None - plan executed exactly as written, with these notes:

- RED includes a skeleton `schema.go` (the plan lists `schema.go` in the GREEN output) so the tests compile; the go classifier refuses a build failure as RED.
- Extra guards beyond the behaviour list: unknown `defaults`/`sensitive` tag values, a non-`GAIA_` env tag, non-literal `os.Getenv` names, and a declared-but-unread name each fail a test.
- `flag` tags were not validated against the live Cobra tree here (importing `cmd` from `config` would be an import cycle); the plan assigns that to Plan 14.

**Total deviations:** 0 auto-fixed. **Impact:** none on behaviour.

## Known Stubs

None.

## Threat Flags

None. No new network endpoint, auth path or file access was introduced.

## Next Phase Readiness

Plan 14 can consume `Schema()`, `LegacyKeys()`, `RuntimeEnv`, `Precedence` and `DefaultPathsFor(goos, "~", "%APPDATA%")` with the exact names and signatures listed in the plan.

## Self-Check: PASSED
