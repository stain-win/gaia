---
phase: 05-canonical-source-of-truth
plan: 13
subsystem: docs
tags: [docs, journal-ledger, certificates, passphrase, policy]

requires:
  - phase: 05-canonical-source-of-truth
    provides: journal ledger form (05-10) and /operations/secrets (05-10)
provides:
  - journal ledger lines for the 22 certificate, configuration and miscellaneous files
  - key types, certificate lifetimes and the passphrase rule on /concepts, compared with the Go sources by test
affects: [05 journal deletion, concepts page]

tech-stack:
  added: []
  patterns:
    - "A page that states a constant of the Go sources has a test that extracts the constant and compares"

key-files:
  created:
    - .planning/phases/05-canonical-source-of-truth/journal-ledger/config-misc.md
  modified:
    - apps/docs/content/concepts.md
    - apps/docs/content/quickstart.md
    - apps/docs/test/concepts.test.mjs

key-decisions:
  - "The wildcard sentence says that in a path ending in * the last * is the only wildcard, not that * works only at the end: a * in the middle of a path that does not end in * does match"
  - "The passphrase rule is stated as the 60-bit entropy check the daemon makes; the 8-character check of the interactive prompt is left out"

requirements-completed: [DOCS-07]

coverage:
  - id: D1
    description: "Ledger lines for the 22 journal files of the certificate, configuration and miscellaneous batch"
    requirement: "DOCS-07"
    verification:
      - kind: other
        ref: "the plan's node check of journal-ledger/config-misc.md: one well-formed row per file"
        status: pass
    human_judgment: true
    rationale: "The outcomes and reasons are judgments about journal text, and the user approves the deletion on their basis"
  - id: D2
    description: "Key types, certificate lifetimes and the passphrase rule on /concepts, held to the Go sources"
    requirement: "DOCS-07"
    verification:
      - kind: unit
        ref: "node --test apps/docs/test/concepts.test.mjs (11 pass); changing CertExpiryDays or CAExpiryDays in config.go fails test 9"
        status: pass
    human_judgment: false
  - id: D3
    description: "Passphrase sources, lock behaviour and at-rest algorithms on /concepts, and what gaia init leaves alone on /quickstart"
    requirement: "DOCS-07"
    verification:
      - kind: manual_procedural
        ref: "scratch daemon from this tree: weak passphrase refused with nothing written, inline GAIA_PASSPHRASE refused, second init refused, lock then unlock"
        status: pass
    human_judgment: true
    rationale: "Prose with no committed test; that init --auto-certs never replaces a CA and that lock zeroes the key were read in the code, not run"
  - id: D4
    description: "Two wrong policy statements on /concepts corrected"
    verification:
      - kind: other
        ref: "read in apps/gaia/policy/policy.go (pathMatches) and apps/gaia/daemon/daemon_secrets.go; link anchors present in the built site"
        status: pass
    human_judgment: true
    rationale: "Prose about authorization, checked against the code only in this plan"

actuals:
  tokens: 106750
  basis: touched
  tasks: 2
  commits: 3

plan_head_before: 7ee00e00ebe4c6313a585926302be285cb3e9673
plan_head_after: c49c55c865f663de286d5bdbdd01237e8787624b

duration: 105min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 13: Certificate and configuration journal batch Summary

**The 22 journal files of the batch each have a ledger line, /concepts now states key types, certificate lifetimes and the passphrase rule under test against the Go sources, and two wrong policy statements on it are corrected.**

## Performance

- **Duration:** about 105 min (from the agent transcript's first entry to this summary)
- **Completed:** 2026-12-29
- **Tasks:** 2
- **Files modified:** 4

## Accomplishments

- `journal-ledger/config-misc.md` has 22 rows: 5 moved, 6 covered and 11 dropped.
- `/concepts` states the key types, the default lifetimes, the passphrase rule and sources, what lock does to the key, and the at-rest algorithms.
- `/quickstart` has one new sentence on what `gaia init` does not overwrite. Its code blocks are unchanged.

### The two corrections on /concepts

1. "`*` matches any value in its position" is replaced. A final `*` after `/` covers everything below it, and in a path that ends in `*` that is the only wildcard, so `*/production/*` matches nothing. Other forms link to `/operations/secrets#how-a-path-matches`.
2. The sentence that suggested a policy change can open another client's namespace is replaced. A rule for another client's path grants nothing, except for a namespace named like the client that owns it (`resolveSecretOwner`; `ListSecrets` returns only own and shared secrets). It links `/operations/secrets#other-clients-secrets`.

The same paragraph also implied that a changed policy lets a client write. The page now says that applications can only read, so `write` and `delete` grant nothing today.

## Task Commits

1. **Task 1: ledger lines** - `e5025a5` (docs)
2. **Task 2: failing tests** - `ca50791` (test)
3. **Task 2: page changes** - `c49c55c` (feat)

## TDD Gate Compliance

- RED: `ca50791`. Tests 8, 9 and 10 failed on the page assertions; `check tdd-red-evidence` returned `RED_EVIDENCE_OK` (record in `.gsd/tdd-evidence/05-13/`).
- GREEN: `c49c55c`. 11 of 11 pass.
- REFACTOR: none.

## Verification

| Check | Result |
|-------|--------|
| Ledger check of Task 1 | pass, 22 rows |
| `npm --prefix apps/docs ci --ignore-scripts` | pass |
| `node --test apps/docs/test/concepts.test.mjs` | 11 pass |
| `npm --prefix apps/docs run build` | pass, 66 URLs match `urls.manifest` |
| `npm --prefix apps/docs test` | 695 pass, 0 fail, 2 skipped (`pwsh` is not on PATH) |
| Top level of `apps/docs/content` | `concepts.md`, `index.mdx`, `quickstart.md` |
| Lifetime constant changed by hand, then restored | test 9 fails for each of the two |

## Claims the code contradicts (not published)

- The default policy gives full access to a client's own namespace. It grants `read` and `list`.
- Any registered client can read `common`. Access follows the client's policy.
- `gaia exec` loads the shared secrets. It loads the client's own and the shared ones the policy grants.
- `tls.key_algorithm` and `tls.key_size` choose the algorithm. Certificate generation does not read them.
- The old flat configuration keys are no longer supported. They are still read while `daemon.listen_addr` is at its default.
- `GAIA_PASSPHRASE` bypasses the prompts. Only the local development mode accepts it.
- Passphrases are wiped from memory everywhere. Not where they are Go strings.
- ECDSA resists quantum computers better than RSA. It does not.
- Register a client again to get a new certificate. A registered name cannot be registered again.
- `gaia daemon start`, `gaia state unlock` and `gaia client register` exist. They do not (each run against this tree's binary).
- A passphrase needs 8 characters. A new one also has to pass the 60-bit entropy check.

## Open findings for the user (not published, not in the ledger)

1. **A refused unlock on an unlocked daemon breaks it.** Found by this plan, not named in the journal. On a scratch daemon that was unlocked, `gaia unlock --passphrase-file <wrong>` answered "invalid passphrase", `gaia status` still said `unlocked`, and the next `gaia secrets export` failed with `code = Internal desc = internal server error`. Cause: `UnlockDB` closes the open database (`daemon/daemon_crypto.go:229-231`) and on a mismatch returns (`:292-295`) without reopening it or marking the daemon locked. By the code, application reads use the same handle and would fail too; only the admin export was run, and recovery by a correct unlock or a restart was not tried. It needs a fix.
2. **The passphrase is held as a Go string**, which cannot be wiped, in the TUI unlock form (`tui/unlock_form.go`), the `gaia init` prompt and the Unlock request that `UnlockDB` receives.
3. **The audit logger drops entries when its buffer is full** (`audit/logger.go:164-169`) and counts them.
4. Still missing, as the journal reviews said: a gRPC health service, retry or keepalive in the Go client, secret versioning, tests for `internal/errors`.
5. `libs/js/src/client.ts:256-270` keeps the doc comment of `getCommonSecrets`, a method that no longer exists.

Review items found fixed or not applying: scrypt cost (2^17), unlock rate limit, shutdown signal handling, certificate expiry checks, TUI TODOs and fixed timeouts, `gaia exec` variable names, package comments, the namespace listing scan, export buffering (it now streams), writes without fsync (`NoSync` is set nowhere). Secret values in error messages: a search of the error-format calls in `daemon/` and `cmd/` found none that passes a value; they name client, namespace and id.

Also still as the journal said: `ListSecrets` reads every secret of the client it is asked for, with no index or pagination.

Review items not checked: metrics, context propagation in daemon methods, TUI connection reuse, global state in `cmd/root.go`, client README text, retry in the Rust and JavaScript clients.

Contributor material that the deletion removes: `ERROR_HANDLING_GUIDE.md` describes the Go error types (its import path is wrong; the package is `internal/errors`). No page replaces it.

## Decisions Made

See `key-decisions`.

## Deviations from Plan

- The plan asked for two ledger passes with a commit after each. The ledger was written in one pass and committed once (`e5025a5`), after all 22 files had been read and checked.

No code was changed and no deviation rule fixed anything.

## Issues Encountered

None beyond the findings above.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

The batch's ledger is ready for the deletion approval. DOCS-07 is shared with other plans and is not marked complete here.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

The four files and the three commits above are present; the coverage block classifies with no missing or malformed entry.
