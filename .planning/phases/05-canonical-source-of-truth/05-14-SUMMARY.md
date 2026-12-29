---
phase: 05-canonical-source-of-truth
plan: 14
subsystem: docs
tags: [go, client-library, api-snapshot, go-doc, docgen, drift-check]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-02 (the api.json format) and 05-05 (the current docs generator)"
provides:
  - "libs/go/api.json: 14 public symbols of client and gaiatest, kept current by a test"
  - "docgen section clients, Inputs.LibsDir and gen-docs --libs-dir"
  - "/reference/clients and /reference/clients/go"
  - "apps/docs/data/clients/go.md, whose go blocks are compiled examples"
affects: [05-16 Rust and JavaScript pages, 05-24 README stubs]

actuals:
  tokens: 53318
  basis: touched
  tasks: 2
  commits: 4
commits: 4
plan_head_before: b1576bd20e5732b70325524fa7cfcd1f4c7d57b8
plan_head_after: 0727afed6752bba16ce2f46ec3541c4f52fb46db

tech-stack:
  added: []
  patterns:
    - "A client page is api.json plus data/clients/<slug>.md; a new language is one line in liveClientLanguages"
    - "A symbol is named parent.name, in api.json, in the prose file and on the page"

key-files:
  created:
    - libs/go/api.json
    - libs/go/client/api_snapshot_test.go
    - libs/go/client/prose_test.go
    - apps/gaia/internal/docgen/clients.go
    - apps/gaia/internal/docgen/clients_test.go
    - apps/docs/data/clients/go.md
    - apps/docs/content/reference/clients/go.md
    - apps/docs/content/reference/clients/index.md
    - apps/docs/content/reference/clients/_meta.js
  modified:
    - libs/go/client/example_test.go
    - apps/gaia/internal/docgen/docgen.go
    - apps/gaia/internal/docgen/docgen_test.go
    - apps/gaia/tools/gen-docs/main.go
    - Makefile
    - apps/docs/content/reference/_meta.js
    - apps/docs/content/reference/index.md
    - apps/docs/content/integrations/go.md
    - apps/docs/urls.manifest

key-decisions:
  - "In api.json the Go package name is part of parent (client, client.Client, gaiatest), so two packages fit the Rust format"
  - "Signatures keep the doc comments of exported fields"
  - "The Errors section always links /troubleshooting/errors; the other sections are left out when empty"
  - "The Go page warns that gaiatest.Server.CertDir stays empty"

requirements-completed: [DOCS-09]

coverage:
  - id: D1
    description: "libs/go/api.json records the public API of client and gaiatest, and a test fails when it differs from the sources"
    requirement: "DOCS-09"
    verification:
      - kind: unit
        ref: "libs/go/client/api_snapshot_test.go"
        status: pass
      - kind: other
        ref: "temporary exported method on Client, and a hand-edited signature in api.json: both failed"
        status: pass
    human_judgment: false
  - id: D2
    description: "The clients section generates the index, the navigation file and the Go page, which names every symbol of the snapshot"
    requirement: "DOCS-09"
    verification:
      - kind: unit
        ref: "apps/gaia/internal/docgen/clients_test.go"
        status: pass
      - kind: integration
        ref: "make docs-check-drift, npm --prefix apps/docs run build, npm --prefix apps/docs test (708 pass, 2 skipped)"
        status: pass
    human_judgment: false
  - id: D3
    description: "The go blocks of the Go page equal compiled examples, the namespaces and errors block among them"
    requirement: "DOCS-09"
    verification:
      - kind: unit
        ref: "libs/go/client/prose_test.go"
        status: pass
    human_judgment: false
  - id: D4
    description: "The prose of the Go page is correct and shows no insecure way to connect as normal"
    requirement: "DOCS-09"
    verification: []
    human_judgment: true
    rationale: "Sentences were checked against the code, and no test holds them. Config.Insecure is in the signature, with the comment For development only; the prose says to leave it unset"

duration: 8min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 14: Go Client Reference Page Summary

**`/reference/clients/go` is generated from `libs/go/api.json` and a prose file, and a new public Go symbol fails the library's test or the drift check until the page lists it.**

## Performance

- **Duration:** about 8 min, not counting the reading before it
- **Completed:** 2026-12-29T03:52Z
- **Tasks:** 2 of 2
- **Files:** 19 changed, plus this summary

## Accomplishments

- `libs/go/api.json` lists 14 symbols. An exported item without a doc comment fails the test, and so does a new package that the test does not list. No comment had to be added.
- The generator renders the clients index, its navigation file and the Go page.
- The namespace and error text, listing and loading into the environment moved from the Go README into the prose file. The README itself is unchanged (05-24 reduces it), and its snippet is no longer tested.

## Task Commits

1. **Task 1: snapshot of the Go client's API** - `0988ccb` (test), `06e4b9e` (feat)
2. **Task 2: Client libraries section with the Go page** - `31963c2` (test), `0727afe` (feat)

## Proof that stale files fail

A temporary `func (c *Client) Ping() error` on the client (removed with `git checkout`):

```
--- FAIL: TestAPISnapshot (0.00s)
    api_snapshot_test.go:203: libs/go/api.json does not match the public API of the module.
          Only in the sources:
            client.Client.Ping (method): func (c *Client) Ping() error // Ping is a probe that is not in the snapshot.
          Only in api.json:
        Update the file with:
          cd libs/go && UPDATE_API_SNAPSHOT=1 GOWORK=off go test ./client -run TestAPISnapshot
```

`Close()` changed by hand to `Close(force bool)` in `api.json` failed the same test, with both lines shown.

The drift check regenerates the files and compares with the last commit, so the two page cases ran in a throwaway clone. A committed hand edit of `go.md`, and a new method with `api.json` updated but not the page, each gave:

```
Generated docs are stale: 1 file(s) under apps/docs/content/reference differ from what the generator produces.
  modified  apps/docs/content/reference/clients/go.md
```

## Decisions Made

See `key-decisions`. `go get github.com/stain-win/gaia/libs/go` was run in an empty module and resolved to `v0.0.0-20261228190029-92d404af7d3b`, whose `client.go` and `server.go` equal this tree's.

## Deviations from Plan

**1. [Rule 3 - Blocking] `docgen_test.go` needed the new input**
- The tests that run every section had no `LibsDir` and no prose file. This file is not in the plan's list.
- **Committed in:** `0727afe`

**2. [Rule 2 - Missing critical] Every go block of the page is compiled**
- The plan asks for this for the namespaces and errors block. The listing and loading snippets could otherwise name a method that does not exist, so `example_test.go` holds them too.
- **Committed in:** `31963c2`, `0727afe`

**3. [Rule 2 - Missing critical] Warning on `gaiatest.Server`**
- The page would otherwise describe a test server that no client can connect to (see below).
- **Committed in:** `0727afe`

`readme_test.go` is renamed to `prose_test.go`, which the plan allows.

**Total deviations:** 3 auto-fixed (1 blocking, 2 missing functionality).

## Issues Encountered

Defects found and not fixed, because their files are outside this plan:

| Severity | Defect | How seen |
| --- | --- | --- |
| high | `gaiatest.NewServer` cannot be used: `CertDir` is empty, because `gaia start --ephemeral` writes the certificates to its own temporary folder (`configureEphemeralMode`, `apps/gaia/cmd/daemon.go`). `libs/go/gaiatest/server.go` and its field comment point at `gaia-dev/certs` | built `bin/gaia`, started the server from a probe test: 0 entries in `CertDir` |
| medium | Each `NewServer` run leaves a `gaia-ephemeral-*` folder with `ca.key` and `gaia_client.key` in the system's temporary folder, because `Cleanup` kills the daemon | three probe runs left three folders, which were then removed |
| low | The comment of `client.Config.Insecure` says "For development only", but the daemon accepts only mutual TLS. The page shows the comment | a probe with `Insecure: true` got `Unavailable` |

- `prose_test.go` reads a file outside the `libs/go` module, and the Go test cache does not watch it. Seen locally: after a changed go block in `go.md`, `go test ./client` printed `ok (cached)`, and with `-count=1` it failed. `ci.yml` uses `actions/setup-go@v5`, which restores the Go cache by default, and runs `go test ./...` without `-count=1`, so CI can likely reuse an old pass too (not observed there). `ci.yml` belongs to 05-28: its `libs/go` step needs `-count=1`.
- For the same reason the tests of the published module fail outside this repository, for example under `go test all` in a project that uses it.
- The plan's `key_links` names `libs/go/client/readme_test.go`. The test is now `libs/go/client/prose_test.go`.
- `golangci-lint run ./...` in `libs/go` reports 6 issues in `client_test.go` and `server.go`, which this plan did not change. It reports 0 in the generator packages.

## TDD Gate Compliance

Each task has a `test` commit before its `feat` commit. `check tdd-red-evidence` returned `RED_EVIDENCE_OK` for both.

| Task | Target test | Why it failed before the change |
| --- | --- | --- |
| 1 | TestAPISnapshot_ListsExportedItems | the extraction was stubbed and listed nothing |
| 2 | TestClientsSection_RendersThePageInOrder | the section was stubbed and rendered no file |

No REFACTOR commit.

## Known Stubs

None added.

## For later plans

- **05-16:** add a line to `liveClientLanguages` (`Dir` is the folder under `libs`, `js` for JavaScript) and a prose file. Prose headings are `## Install`, `## Connect`, `## Errors` and `## ` followed by the symbol key in code ticks. A symbol with an empty `doc`, as in the Rust snapshot, gets an empty cell and no paragraph.
- **05-15** also appends to `urls.manifest`; a merge conflict there is resolved by keeping both sets of lines.

## User Setup Required

None.

## Verification

Run after the last code commit, with `GOWORK=off`: the plan's Task 2 `<verify>` command as a whole, with `-count=1` added to the `libs/go` tests, exit 0. The Task 1 `<verify>` command exited 0 before commit `06e4b9e`. `go vet` on the changed Go packages passed. Not run: CI on GitHub, `make test` for all of `apps/gaia`, and the docs container.

## Self-Check: PASSED

The nine created files exist, the four commits are ancestors of HEAD, and `uat.classify-coverage` read the coverage block.
