---
phase: 03-hero-deployment-core-value-proof
plan: 39
subsystem: cli-help
tags: [cli, help-text, docs-reference, wr-09, gap-closure]
status: complete
requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "03-37 hints test (TestHintsResolve), 03-38 certs refusal"
provides:
  - "clients and secrets help text naming only existing subcommands"
  - "TestParentHelpNamesOnlySubcommands: parent help vs child names"
  - "regenerated clients.md and secrets.md CLI reference pages"
affects: [apps/docs reference pages, gaia --help]
tech-stack:
  added: []
  patterns: ["verb-vs-children check over every parent command's subcommand sentences"]
key-files:
  created:
    - apps/gaia/cmd/subcommand_help_test.go
  modified:
    - apps/gaia/cmd/clients.go
    - apps/gaia/cmd/secrets.go
    - apps/docs/content/reference/cli/clients.md
    - apps/docs/content/reference/cli/secrets.md
decisions:
  - "Hint-style command names in the new Long strings use single quotes (a raw Go string cannot hold backticks); the 03-37 hints test treats a quoted `gaia ...` as prose naming a command and still resolves it"
metrics:
  tasks: 2
  completed: 2026-12-19
estimate_actuals_note: "plan carried an estimate"
actuals:
  tokens: 6000
  tasks: 2
  commits: 2
plan_head_before: 9bbb5899371b35a1d5bcd2043ace539016f6b514
plan_head_after: a4861486cf1b756e81dd15a935ad01aceb5812b6
---

# Phase 03 Plan 39: Help text names only existing subcommands Summary

`gaia clients --help` and `gaia secrets --help` (and the published reference pages generated from them) now name only subcommands that exist: register for clients, import and export for secrets. A new test fails whenever any parent command's subcommand sentence names a verb that no child provides.

`commits: 2` counts the two production commits (a6591bb, a486148); the SUMMARY commit follows them and `plan_head_after` is the HEAD before it.

## Task 1: help text and the test (commit a6591bb)

- `apps/gaia/cmd/clients.go`: Long now reads "The clients command has one subcommand: 'gaia clients register <client-name>' registers a new client with the daemon and writes its complete mTLS credential bundle (CA certificate, client certificate and private key) to an output directory." Short unchanged. Everything stated there is what `registerClientCmd` already documents (checked in the code).
- `apps/gaia/cmd/secrets.go`: Long now reads "The secrets command has two subcommands: 'gaia secrets import <json-file>' bulk-loads secrets from a JSON file, and 'gaia secrets export' writes stored secrets out as JSON or YAML." Short unchanged. No TUI or daemon surface is claimed. No flag changes.
- `apps/gaia/cmd/subcommand_help_test.go` (new; help_test.go untouched): `TestParentHelpNamesOnlySubcommands` walks rootCmd's tree. For each command with children it splits Short and Long into sentences, keeps those containing "subcommand", and for each whole word in {add, create, delete, export, get, import, list, register, remove, revoke, rotate, set, show, update} requires a child whose name equals it or starts with it plus a hyphen. `TestParentHelpRuleCatchesStaleVerbs` pins the rule on fixed sentences so the check cannot pass by matching nothing.

RED, on the old strings (before the reword):

```
--- FAIL: TestParentHelpNamesOnlySubcommands (0.00s)
    subcommand_help_test.go:103: gaia clients Long: names the verb "list" but its subcommands are [register]: The clients command provides subcommands to register new clients, list existing ones, and manage their lifecycle.
    subcommand_help_test.go:103: gaia secrets Long: names the verb "add" but its subcommands are [export, import]: Provides subcommands to add, import, and manage secrets within Gaia's storage.
```

GREEN after the reword: TestParentHelpNamesOnlySubcommands, TestHintsResolve, TestEntryPointHelpSignposting and TestEntryPointFlagsUnchanged all print `--- PASS`; `go vet ./cmd` clean; `go test ./cmd -count=1` ok; the two old sentences count 0 in each file; CLAUDE.md and .claude/CLAUDE.md unchanged. certs, config, policy and root passed the rule unchanged, as the plan expected.

## Task 2: regenerated reference (commit a486148)

`make docs-generate` changed exactly `apps/docs/content/reference/cli/clients.md` and `secrets.md` (4 lines each); `apps/docs/generated/site.json` did not change. Nothing was hand-edited. `make docs-check-drift` exits 0 after the commit.

## Verification

- `make test` (GOWORK=off): exit 0.
- `npm --prefix apps/docs test`: 310 pass, 0 fail (after `npm --prefix apps/docs ci --ignore-scripts` in this fresh worktree).
- `make docs-check-drift`: exit 0.

## Deviations from Plan

None - plan executed as written.

## Deferred (2026-12-19, W5)

The command tables in the project instruction files name subcommands that do not exist. They were found at execution time as follows and were NOT edited.

CLAUDE.md (repo root), lines 178-182:

```
| `daemon.go` | `gaia daemon start/stop/status` |
| `secrets.go` | `gaia secrets add/get/delete/list/import/export` |
| `clients.go` | `gaia clients register/list/revoke` |
| `policy.go` | `gaia policy get/set/delete/list` |
| `certs.go` | `gaia certs generate/list/renew` |
```

.claude/CLAUDE.md, lines 345-348:

```
- `secrets.go` — `gaia secrets add/get/delete/list/import/export`
- `clients.go` — `gaia clients register/list/revoke`
- `policy.go` — `gaia policy get/set/delete/list`
- `certs.go` — `gaia certs generate/list/renew`
```

Subcommands in those rows that do not exist (the binary has only secrets import and export, clients register, certs create-ca / create-server / create-client / generate, and policy list / get / set / delete / validate):

- `gaia secrets`: add, get, delete, list do not exist (import and export do).
- `gaia clients`: list and revoke do not exist (register does).
- `gaia certs`: list and renew do not exist (generate does).
- `gaia policy`: every named verb exists; the row omits validate (and the certs rows omit create-ca, create-server, create-client).
- Root file only: the daemon.go row names a `gaia daemon` command group (`start/stop/status`) that does not exist; start, stop, restart and status are top-level commands in daemon.go (`gaia start`, and so on).

Project instruction files steer every agent session and are out of scope for executors; they were not edited (checked with `git diff HEAD` on both files). The user decides when and how they change.

## Known Stubs

None.

## Threat Flags

None. T-03-96 is mitigated (reworded strings plus the tree-wide test); T-03-115 is accepted as planned and recorded above.

## Docker

No Docker command was run.

## Self-Check: PASSED

- apps/gaia/cmd/subcommand_help_test.go: FOUND
- a6591bb and a486148: FOUND in HEAD's history
