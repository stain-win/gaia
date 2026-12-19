---
phase: 03-hero-deployment-core-value-proof
plan: 42
subsystem: infra
tags: [ansible, passphrase, role-tests, readme, audit-hmac]
status: complete

requires:
  - phase: 03-hero-deployment-core-value-proof
    provides: "plan 03-21 passphrase.yml (never replace a non-empty file, symlink refusal) and plan 03-41 role-test helpers"
provides:
  - "Early, file-naming failure when the database exists and the passphrase file is missing or empty and gaia_passphrase is not supplied (GO-04)"
  - "A zero-length passphrase file is rewritten from gaia_passphrase; a non-empty one is never replaced"
  - "Mismatch warning tolerant of a trailing LF or CRLF, as the daemon strips them (GO-07)"
  - "Role tests P6-P11 (+P9b) and README wording that matches the role (GO-07, GO-08)"
affects: [deployment-ansible guide, 03-45]

actuals:
  tokens: 9000
  tasks: 2
  commits: 4

plan_head_before: 9bbb5899371b35a1d5bcd2043ace539016f6b514
plan_head_after: 28dadb09bda5ee614e16a6326659e2713014df8c

tech-stack:
  added: []
  patterns:
    - "Conditions read only stat results (exists, size, checksum) and the variable's definedness/length; no file content or passphrase reaches the play output"
    - "Digest comparison against the passphrase plus none, LF or CRLF instead of reading the file"

key-files:
  created: []
  modified:
    - deploy/ansible/roles/gaia/tasks/passphrase.yml
    - deploy/ansible/tests/run-role-tests.sh
    - deploy/ansible/README.md

key-decisions:
  - "The new assert has no no_log: it handles no passphrase and its message (naming the file) must be seen"
  - "An empty file gets no mismatch warning, because the play rewrites it instead of keeping it"
  - "P9 covers both LF and CRLF endings; P9b pins that a genuinely different passphrase still warns"

requirements-completed: [DOCS-04, INTEG-01]

coverage:
  - id: D1
    description: "With the database present, the play stops before changing anything when the passphrase file is missing or empty and gaia_passphrase is not supplied, naming the file (GO-04)"
    requirement: DOCS-04
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#ok P6, ok P8"
        status: pass
    human_judgment: false
  - id: D2
    description: "An empty passphrase file next to an existing database is rewritten from gaia_passphrase (mode 0600, restart queued); a non-empty one is kept (P2, P4, P5 unchanged) (GO-04)"
    requirement: INTEG-01
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#ok P7"
        status: pass
    human_judgment: false
  - id: D3
    description: "A file that equals gaia_passphrase plus LF or CRLF produces no mismatch warning and no restart (GO-07)"
    requirement: DOCS-04
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#ok P9, ok P9b"
        status: pass
    human_judgment: false
  - id: D4
    description: "Stale file before the first run is replaced (P10); a directory and a dangling symlink at the path are refused and left alone (P11) (GO-08)"
    requirement: INTEG-01
    verification:
      - kind: integration
        ref: "bash deploy/ansible/tests/run-role-tests.sh#ok P10, ok P11"
        status: pass
    human_judgment: false
  - id: D5
    description: "README states the play does not replace a non-empty passphrase file once the database exists but enforces owner and mode, and carries the >= 8 distinct characters HMAC key rule in all four places that describe the key"
    requirement: DOCS-04
    verification:
      - kind: command
        ref: "grep -cF 'does not rewrite the file' deploy/ansible/README.md == 0; grep -c distinct deploy/ansible/README.md == 4"
        status: pass
    human_judgment: false
---

# Phase 03 Plan 42: Passphrase file hardening Summary

**An existing database with a missing or empty passphrase file and no gaia_passphrase now fails the play immediately, naming the file; an empty file is rewritten, a non-empty one never is, and a trailing newline is no longer a mismatch.**

## Performance

- **Tasks:** 2 (both TDD; 4 task commits: two RED, two GREEN)
- **Files modified:** 3
- **Role tests:** 32 ok lines and `role-tests-ok` on the host's ansible-core 2.19.2 (was 25 cases); docs tests 310/310.

## Accomplishments

- passphrase.yml (GO-04): a new assert after the symlink/regular-file guard fires when the database exists and the file is missing or `stat.size == 0` and `gaia_passphrase` is undefined or empty. Its message names `gaia_passphrase_file` and the database, says the daemon cannot unlock without the file, and tells the operator to restore the file or supply `gaia_passphrase` (Vault or `-e @file`). The copy task's `force` is now true when the database does not exist or the existing file has size 0, false otherwise. The header comment lists four cases.
- passphrase.yml (GO-07): the mismatch warning compares the file's sha256 with the digests of `gaia_passphrase`, `gaia_passphrase` + LF and `gaia_passphrase` + CRLF (the daemon strips trailing CR/LF, `bytes.TrimRight` in `apps/gaia/daemon/passphrase.go`); no file content is read into the play. An empty file gets no warning since it is rewritten.
- Tests: P6-P8 (GO-04), P9 (LF and CRLF) plus P9b (a different passphrase still warns), P10 (stale file before the first run is replaced), P11 (directory and dangling symlink refused with the guard's message, path unchanged). Every case also checks that the output carries no passphrase.
- README: passphrase paragraph, "Unlock failure" paragraph, the `gaia_passphrase` rows of both variable tables, the "service stopped" troubleshooting clause and "The play stops asking for gaia_passphrase" now say what the role does (no replacement of a non-empty file, owner and mode enforced every run, empty file rewritten, early stop naming the file). The audit HMAC key rule gained "fewer than 8 distinct characters" in all four places (what-the-role-does item 1, required-variables table, full variable table, troubleshooting), carried from 03-40.

## TDD evidence

RED against the unmodified passphrase.yml (commit f481cd4): `FAIL P6: the play passed although the database has no usable passphrase file`, `FAIL P7: the empty passphrase file was not rewritten from gaia_passphrase`, `FAIL P8: the play passed although the database has no usable passphrase file`; `role-tests-failed (3)`. Semantic check: each fails for the stated reason (rc 0 with no usable file, empty file kept), not for a test defect.

RED for Task 2 (commit e9fd69a): `FAIL P9 ... (lf)` and `(crlf)`: a mismatch warning was printed for a file that differs only by a trailing newline; P9b, P10, P11 were green on the unmodified logic and pin existing behaviour, as the plan expected.

GREEN: 069ffb9 (Task 1, P1-P8 + S1-S2 ok), 28dadb0 (Task 2, all 32 ok lines).

The tracer gate for Task 1 was verified end to end (verify command printed `task1-ok`) before Task 2 started.

## Deviations from Plan

None - plan executed exactly as written, with two small additions inside the planned files: the empty-file case also suppresses the mismatch warning (otherwise P7 printed "The play kept the file" for a file it rewrites), and the README table row and troubleshooting entry for `gaia_passphrase` were updated alongside the paragraphs the plan named (the plan's README line numbers were stale; the clause was at line 293 as described, the paragraph at line 24).

**Total deviations:** 0 auto-fixed. **Impact:** none.

## Known limits

- Owner enforcement (`owner: gaia` on the file task) stays untested: the role tests run as the current user, who cannot chown to another account (documented limit, as before).
- Not exercised against a real systemd host in this plan (no Docker, host Ansible unchanged).

## Verification

- `bash deploy/ansible/tests/run-role-tests.sh`: P1-P11 (with P9b), S1-S2, G1-G10, R1-R3, I1, C1, W1 all ok; `role-tests-ok`.
- Task 1 and Task 2 `<automated>` commands print `task1-ok` / `task2-ok`.
- `grep -c 'stat.size' passphrase.yml` = 2 (>= 2); `grep -cF 'does not rewrite the file' deploy/ansible/README.md` = 0.
- `cd apps/docs && npm test`: 310 pass, 0 fail (shipped-surfaces scan of the README included).
- No STATE.md or ROADMAP.md edits; nothing pushed or tagged; no Docker used.

## Threat Flags

None. T-03-103, T-03-104 and T-03-105 are mitigated as planned: early assert naming the file, conditions on stat results and lengths only (tests grep the output for both passphrases), force stays false for a non-empty file (P2, P4 unchanged).

## Self-Check: PASSED

- deploy/ansible/roles/gaia/tasks/passphrase.yml, deploy/ansible/tests/run-role-tests.sh, deploy/ansible/README.md exist and are committed.
- Commits f481cd4, 069ffb9, e9fd69a, 28dadb0 are ancestors of HEAD.
