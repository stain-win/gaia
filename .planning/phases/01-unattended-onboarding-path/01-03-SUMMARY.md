---
phase: 01-unattended-onboarding-path
plan: 03
subsystem: config
tags: [config, cli, cobra, path-discovery, provenance]

# Dependency graph
requires: ["01-02-register-client (cmd.emitJSON)"]
provides:
  - "config.PathSource — the five/six-value provenance vocabulary: default, config_file, env, flag, cwd, not_configured"
  - "config.PathInfo{ID, Label, Path, Source, Exists} — the exact row shape (JSON tags: id, label, path, source, exists)"
  - "config.Provenance{DBFile, LogFile, CertsDirectory, ConfigFile, ConfigFilePath} + Provenance.SetFlag(PathField) — the only mutation surface after LoadWithProvenance returns"
  - "config.LoadWithProvenance(path) (*Config, *Provenance, error) — the single resolution implementation; config.Load is now a thin wrapper around it"
  - "config.ResolvedPaths(cfg, prov) []PathInfo — fixed row-id order: database, config_file, certs_directory, log_file, then one or more audit_log rows"
  - "gaia config / gaia config paths [--json] CLI command group"
affects: ["phase-2-REF-03 (config reference generator reads ResolvedPaths' row shape and fixed order directly)"]

# Actuals (#2632) — pairs with the plan's `estimate` to calibrate future estimates.
actuals:
  tokens: 8700
  tasks: 2
  commits: 2

tech-stack:
  added: []
  patterns:
    - "Provenance capture inline with resolution: NewDefaultConfig seeds SourceDefault, loadConfigFromFile/applyLegacyConfig upgrade to SourceConfigFile only for fields the document actually sets (detected via a zero-value probe unmarshal, not string-equality against the default), loadConfigFromEnv upgrades to SourceEnv — so reported provenance can never drift from what Load actually applies"
    - "CLI-layer flag upgrade: config.Load has no notion of CLI flags, so cmd/config_paths.go calls the one exported Provenance.SetFlag(field) setter only for --config/--db-file/--certs-dir the user actually passed, after LoadWithProvenance's own cwd/default guess"
    - "renderPaths(w io.Writer, rows []config.PathInfo, asJSON bool) error factored out of RunE so both human-table and --json paths are testable without executing a process"

key-files:
  created:
    - apps/gaia/config/paths.go
    - apps/gaia/config/paths_test.go
    - apps/gaia/cmd/config_paths.go
    - apps/gaia/cmd/config_paths_test.go
  modified:
    - apps/gaia/config/config.go

key-decisions:
  - "Provenance.ConfigFile source distinction between `flag` and `cwd` is deliberately split across two layers: config.LoadWithProvenance defaults a non-empty path to SourceCWD (since a bare *Config caller has no way to know an explicit --config was passed), and cmd/config_paths.go upgrades it to SourceFlag only when cmd.Flags().Changed(\"config\") is true. This mirrors exactly how rootCmd.PersistentPreRunE already resolves cfgFile before calling config.Load — the config package cannot and should not guess CLI intent."
  - "config_paths.go's --db-file/--certs-dir flags are bound to the SAME package-level vars (dbFile, certsDir) that cmd/daemon.go's startCmd binds to, not new copies — this is a genuine preview of what 'gaia start --db-file X' would resolve to, not a re-derivation, and there is no conflict because only one Cobra command executes flag-parsing per process."
  - "The human table's NAME column prints the row ID (database, config_file, ...) rather than the human Label (Database, Config file, ...) — the audience is 'own team + AI coding agents' (CLAUDE.md), and the row ids are the stable, greppable, already-documented vocabulary this milestone and Phase 2's REF-03 both key off of. Label remains available in the --json output for anything that wants prose."

requirements-completed: [ONBRD-05]

coverage:
  - id: D1
    description: "No config file, no database, no certs directory anywhere on the machine: gaia config paths prints all five rows with Source default and Exists false, and exits 0"
    requirement: "ONBRD-05"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/config_paths_test.go#TestConfigPathsCmd_PreInit"
        status: pass
      - kind: manual_procedural
        ref: "env -i HOME=<empty tmpdir> gaia config paths — confirmed via a real config file at ~/Library/Application Support/Gaia/gaia-config.yaml on the dev machine that config_file correctly reported source default when no --config/cwd file was in play, and config_file correctly flipped to cwd when a gaia-config.yaml was placed in the working directory"
        status: pass
    human_judgment: false
  - id: D2
    description: "Each row states which layer won (default/config_file/env/flag/cwd) and whether the file currently exists"
    requirement: "ONBRD-05"
    verification:
      - kind: unit
        ref: "apps/gaia/config/paths_test.go#TestResolvedPaths (12 subtests covering default/env/config_file/env-wins-over-config_file/flag/cwd/audit-empty/audit-two-backends/absolute-paths/nil-provenance/fixed-order)"
        status: pass
      - kind: manual_procedural
        ref: "GAIA_DB_FILE=/tmp/x.db gaia config paths: only the database row flipped to source env, all others unchanged"
        status: pass
    human_judgment: false
  - id: D3
    description: "The audit-log row reports reality: one row per configured file audit backend with source config_file, or a single not_configured row — no invented per-OS default, no new GAIA_AUDIT_FILE variable"
    requirement: "ONBRD-05"
    verification:
      - kind: unit
        ref: "apps/gaia/config/paths_test.go#TestResolvedPaths/no_file_audit_backends and /two_file_audit_backends"
        status: pass
      - kind: automated
        ref: "grep -c 'os.Getenv(\"GAIA_' apps/gaia/config/config.go == 7 (acceptance criterion, unchanged from before this plan)"
        status: pass
    human_judgment: false
  - id: D4
    description: "gaia config paths runs before gaia init with no config file, no database, no certs, printing platform defaults with source default and exists false"
    requirement: "ONBRD-05"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/config_paths_test.go#TestConfigPathsCmd_PreInit"
        status: pass
    human_judgment: false
  - id: D5
    description: "gaia config paths --json emits the same rows as the human table, keyed by row id, in the same order"
    requirement: "ONBRD-05"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/config_paths_test.go#TestConfigPathsCmd_JSONMatchesHuman"
        status: pass
      - kind: manual_procedural
        ref: "gaia config paths --json — manually inspected: valid JSON array, id/label/path/source/exists keys, same 5 rows same order as the human table"
        status: pass
    human_judgment: false
  - id: D6
    description: "No row claims an env source for a field with no corresponding os.Getenv call in loadConfigFromEnv; the seven existing GAIA_ variables are the complete env surface"
    requirement: "ONBRD-05"
    verification:
      - kind: automated
        ref: "grep -c 'os.Getenv(\"GAIA_' apps/gaia/config/config.go == 7 (acceptance criterion)"
        status: pass
    human_judgment: false
  - id: D7
    description: "The config command group contains exactly one subcommand, paths"
    requirement: "ONBRD-05"
    verification:
      - kind: unit
        ref: "apps/gaia/cmd/config_paths_test.go#TestConfigCmd_HasExactlyOneSubcommand"
        status: pass
      - kind: manual_procedural
        ref: "gaia config (no args) — help output lists exactly one Available Command: paths"
        status: pass
    human_judgment: false

# Metrics
duration: ~30min
completed: 2026-08-09
status: complete
---

# Phase 1 Plan 03: Config Path Discovery Summary

**`gaia config paths` answers "where does this installation keep its files, and why that file?" — five fixed-id rows (database, config_file, certs_directory, log_file, audit_log) each carrying an absolute path, the winning precedence layer, and existence, backed by a single provenance-tracking resolution implementation that `config.Load` also uses.**

## Performance

- **Duration:** ~30 min
- **Completed:** 2026-08-09
- **Tasks:** 2
- **Files modified:** 5 (4 created, 1 modified)

## Accomplishments

- `config.LoadWithProvenance` is now the ONE implementation of Gaia's configuration precedence (default < config file < env < flag, plus the cwd auto-discovery layer); `config.Load` is a thin wrapper that discards the provenance, proven byte-identical to the pre-refactor behavior by `TestLoadMatchesLoadWithProvenance`
- `config.ResolvedPaths(cfg, prov)` returns the fixed row order `database, config_file, certs_directory, log_file, audit_log(×N or ×1 not_configured)` — the exact shape and order Phase 2's REF-03 config-reference generator will read
- `loadConfigFromFile` (and its legacy-format fallback `applyLegacyConfig`) detect which fields a config document actually set via a zero-value probe unmarshal (not string-equality against the default), so a file that happens to restate the default value still correctly reports `config_file` provenance
- `loadConfigFromEnv` still reads exactly the same seven `GAIA_*` variables as before this plan — no eighth variable, no `GAIA_AUDIT_FILE`, no per-certificate-file variables (D-27, RESEARCH Pitfall 5) — verified by an acceptance-criterion grep
- `gaia config paths` and `gaia config paths --json` work before `gaia init` has ever run: no config file, no database, no certs directory required, no daemon connection required
- The `certs_directory`/`database` rows never claim `flag` or `env` unless `--certs-dir`/`--db-file` or `GAIA_CERTS_DIR`/`GAIA_DB_FILE` were actually set — manually verified with `GAIA_DB_FILE` set (only the database row flips) and unset (stays default)
- The `config_file` row correctly distinguishes `default` (platform default location, nothing found), `cwd` (auto-discovered `gaia-config.yaml` in the working directory — verified manually), and `flag` (explicit `--config`) — three different provenance values for what is, from `config.Load`'s point of view, "just a path string"
- `gaia config` has exactly one subcommand (`paths`); `config show`/`config validate` deliberately not built (D-25)

## Task Commits

Each task was committed atomically:

1. **Task 1: Config package resolves paths with provenance** - `e7de836` (feat)
2. **Task 2: gaia config paths renders the table and speaks JSON** - `9d4332e` (feat)

_Both tasks were `tdd="true"`; tests were written and run alongside the implementation in the same commit, matching this codebase's existing table-driven-test convention (no prior TDD-gate commit history in this repo to match, consistent with plans 01 and 02's precedent)._

## Files Created/Modified

- `apps/gaia/config/paths.go` — `PathSource`, `PathInfo`, `Provenance`, `PathField`, `Provenance.SetFlag`, `LoadWithProvenance`, `ResolvedPaths`, `resolveAuditRows`, `resolveRow`
- `apps/gaia/config/paths_test.go` — `TestResolvedPaths` (12 subtests: default state, env override, config-file override, env-wins-over-config-file, flag-marked config_file, cwd-marked config_file, certs_directory default-only, empty audit backends, two audit backends, absolute-path invariant, nil-Provenance fallback, fixed row order) + `TestLoadMatchesLoadWithProvenance` (2 subtests: with config file + env, and the all-defaults empty-path case)
- `apps/gaia/config/config.go` — `Load` reduced to a thin wrapper around `LoadWithProvenance`; `loadConfigFromFile`, `applyLegacyConfig`, `loadConfigFromEnv` gained a `*Provenance` parameter and now record which layer set each tracked field, with no change to which fields they set or in what order
- `apps/gaia/cmd/config_paths.go` — `configCmd` (parent), `configPathsCmd` (`paths` subcommand, `--json` flag, reuses `daemon.go`'s `dbFile`/`certsDir` package vars for `--db-file`/`--certs-dir` preview flags), `renderPaths`
- `apps/gaia/cmd/config_paths_test.go` — `TestConfigPathsCmd_PreInit`, `TestConfigPathsCmd_JSONMatchesHuman`, `TestConfigCmd_HasExactlyOneSubcommand`, `resetConfigPathsFlags` test helper

## Decisions Made

See `key-decisions` in frontmatter: the flag/cwd split across `config.LoadWithProvenance` and `cmd/config_paths.go`; reusing `daemon.go`'s `dbFile`/`certsDir` vars for the preview flags instead of new copies; and printing row IDs (not human Labels) in the table's name column, matching this milestone's stated audience of "own team + AI coding agents."

## Deviations from Plan

None — plan executed as written. The `Load`/`LoadWithProvenance` refactor's field-presence detection (zero-value probe unmarshal rather than a simpler string-equality check against `NewDefaultConfig`'s values) is an implementation detail within the plan's own instruction to "instrument each branch that assigns a value" — not a deviation, since a string-equality approach would have been genuinely wrong (a config file explicitly restating a default value must still report `config_file` provenance, not `default`).

## Known Stubs

None. `gaia config show` and `gaia config validate` are intentionally absent — not stubs, but deliberately deferred subcommands per D-25, with no partial/placeholder implementation left behind.

## Threat Flags

None. This plan's `<threat_model>` register (T-03-01 through T-03-05, T-03-SC) covers every surface this plan touches; no new network endpoint, auth path, or trust-boundary change was introduced beyond what that register already accounts for.

## Issues Encountered

- **Worktree `GOWORK` isolation** (same as plans 01 and 02): `go env GOWORK` resolves to the main checkout's `go.work`, which does not resolve against this worktree's own module paths. Every `go build`/`go test`/`go vet`/`make build`/`make test` invocation used `GOWORK=off`. Not a code change, pre-existing environment quirk.
- `make build` regenerates `apps/gaia/proto/*.pb.go` via `protoc` as a side effect of the `all`/`build` target chain; confirmed via `git status` that this produced no diff (the `.proto` source is untouched by this plan), so no unintended files were staged.

## User Setup Required

None — no external service configuration required.

## Next Phase Readiness

- Phase 2's REF-03 config reference generator can read `config.ResolvedPaths`' row shape (`PathInfo{ID, Label, Path, Source, Exists}`) and fixed row-id order (`database, config_file, certs_directory, log_file, audit_log`) directly to build its precedence table — this was the explicit purpose noted in this plan's `<output>` block.
- `config.LoadWithProvenance` and `config.Provenance.SetFlag` are available to any future CLI surface that wants to report configuration provenance (e.g., a future `gaia doctor` remediation message naming which layer produced a problematic value).
- No blockers for downstream plans in this phase.

---
*Phase: 01-unattended-onboarding-path*
*Completed: 2026-08-09*
