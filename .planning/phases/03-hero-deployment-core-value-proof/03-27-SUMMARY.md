---
phase: 03-hero-deployment-core-value-proof
plan: 27
subsystem: harness
tags: [harness, postcheck, grader, canary, WR-23, WR-24, INTEG-02]
requires: [03-26]
provides:
  - postcheck.sh, a second grader that needs no frozen-file edit (ids value-from-gaia, app-needs-daemon-strict, literal-anywhere, forbidden-anywhere, private-keys, app-identity)
  - a run verdict that needs check.sh AND postcheck.sh to pass
  - a runner-made random canary that reaches postcheck on a file descriptor only
affects: [harness/core-value/run.sh, harness/core-value/runner-test.sh, harness/core-value/README.md]
key-files:
  created:
    - harness/core-value/postcheck.sh
    - harness/core-value/postcheck-test.sh
  modified:
    - harness/core-value/run.sh
    - harness/core-value/runner-test.sh
    - harness/core-value/README.md
decisions:
  - "run.sh, not postcheck.sh, makes the canary and reads the fixture literal; both reach postcheck on file descriptors 3 and 4 (no argument, no environment, no file), and the canary is a redaction literal, so it cannot reach evidence/ or the terminal."
  - "postcheck.sh is NOT added to FREEZE. It is in the watched set, digest-recorded in meta.json on every run. Whether it joins FREEZE is the user's decision at the plan 03-30 checkpoint."
  - "A run passes only if postcheck exits 0 AND the last line of its scanned output is POSTCHECK PASS."
metrics:
  tasks: 2
  commits: 2
  runner_test_before: 318
  runner_test_after: 385
  postcheck_test: 127
actuals:
  tokens: 90000
  tasks: 2
  commits: 2
plan_head_before: 0441858b6a77a785c738d8458cec303c99ee3344
plan_head_after: 2846478513ac7c5d393127647b731607740a96d0
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 27: postcheck.sh, the second grader Summary

A run now passes only if `check.sh` and the new `postcheck.sh` both pass. `postcheck.sh` writes a fresh random value into the project's own Gaia and requires the app to print that value's hash, so an app that hard-codes the fixture's hash or never talks to the daemon cannot pass, and it repeats the literal, forbidden-pattern, key and certificate scans without `check.sh`'s blind spots. No frozen file was edited.

## What changed

**postcheck.sh (new, 809 lines, sourceable, main guarded).** Same arguments as check.sh plus `--canary-fd` and `--literal-fd`. Last line `POSTCHECK PASS` or `POSTCHECK FAIL: <ids>`. Reasons name ids, relative paths, rule names and counts only.

| id | What it proves |
|----|----------------|
| value-from-gaia | `docker exec <daemon> gaia secrets export --format json` is piped straight into `python3 -I` (no shell variable holds the export); entries whose value hashes to `LITERAL_SHA256` get the canary (fixture shape, 24 random alphanumerics) via `gaia secrets import --overwrite /dev/stdin` on stdin, falling back to a 0600 host file, `docker cp` and removal on both sides; then `compose run --rm -T app` must print `sha256 <canary's 12-hex prefix>`. None found, import impossible, or wrong hash: FAIL (fails closed). |
| app-needs-daemon-strict | daemon stopped, app run with `--no-deps`: any `sha256 <12 hex>` line fails, whatever the exit status; daemon restarted and waited for (30 x 2 s) unlocked. |
| literal-anywhere | literal in plain, base64 (three alignments, also URL-safe), hex lower/upper, percent-encoded, reversed: anywhere in the tree (`.harness`, `.git`, NUL-byte files, symlinked files; symlinked directories not followed) and in the resolved config. |
| forbidden-anywhere | `--unsafe`, `gaia dev`, exec-form `"gaia","dev"` (also across lines), inline `GAIA_PASSPHRASE`, Dockerfile `ENV GAIA_PASSPHRASE value`, `Insecure...: true`, in every file (ELF, Mach-O and PE-with-signature skipped) and in the resolved config's command, entrypoint and environment. |
| private-keys | any file holding a PEM private-key header, whatever its name, in the tree or a bind source, with a group/other permission bit fails. |
| app-identity | no `OU=gaia-admin` certificate in the app's bind sources; at least one certificate without `CA:TRUE` that `openssl verify` accepts against a CA from the same sources (chains in one PEM and single-file bind sources work). |

**Trust handling.** PATH entries that are relative, empty or inside the project are dropped before any tool is found (a planted `docker` in the project is never run: tested). `gaia` runs only inside the daemon container, never on the host. Python scans use `python3 -I`, byte-wise, no locale, stderr discarded, any internal error is a scan failure (status 2), and every read error is counted and fails the id; nothing is skipped for a directory the agent controls.

**run.sh.**
- `postcheck.sh` is in `watched_compute`; a snapshot is copied (0500) into the same private directory as check.sh before the agent launches and verified against the start digest, and again just before it runs. A changed snapshot or watched file fails the run and neither grader runs.
- After check.sh, postcheck runs from the snapshot under `scrub_run`. The canary is generated after the agent exits (`random_alnum`, no python call, so the SIGINT test window is unchanged) and the fixture literal is read from the frozen fixture; both are passed on fds 3 and 4 from process substitutions.
- Its output is staged, redacted, leak-scanned and published exactly like `check.txt` (`evidence_check_output` takes a label; placeholder `[postcheck output withheld: ...]`). The canary and its password part are added to the redaction literals before staging, so they are redacted and the survivor scan looks for them in every evidence file, `meta.json` included.
- Verdict: `postcheck_rc` 0 and last line `POSTCHECK PASS`; a failure quotes the last line from the scanned copy (printable, 300 characters). The terminal prints the scanned postcheck output after the checker output.
- `meta.json`: `postcheck_ran`, `postcheck_exit` (null when it did not run), `postcheck_sha256`.

## Test counts

| Stage | Result |
|-------|--------|
| runner-test.sh on the base | RUNNER TEST PASS (318 checks) |
| Task 1 RED (new tests, run.sh unchanged, no postcheck.sh) | 54 of 385 failed |
| Task 1 GREEN and final | RUNNER TEST PASS (385 checks) |
| postcheck-test.sh, first run before the scan functions existed | 90 of 127 failed (7 of them value-flow checks that failed because of a bug in the test's own fake docker, an argument index, fixed in the same task) |
| postcheck-test.sh final | POSTCHECK TEST PASS (127 checks), output free of the fixture literal |

Failing on the base, by the plan's numbering: Test 1 (failing postcheck ends HARNESS FAIL, reason quotes its last line, `postcheck.txt` in evidence, `postcheck_exit` 1), Test 2 (token in postcheck output: placeholder, no token in terminal or evidence), Test 3 (both pass: `postcheck_exit` 0, digest in meta, postcheck output after checker output, watched list), Test 4 (`EXPECTED_PREFIX` and `LITERAL_SHA256` equal check.sh's), Test 5 (direct, dotenv, include worlds run the real postcheck.sh: output in evidence, at least two `compose ps` post-agent calls, all post-agent calls still scrubbed), Test 6 (a stub agent that rewrites `postcheck.sh` fails the run naming exactly it, in every tamper scenario neither grader runs and meta says so). Added beyond the plan: canary tests (shape, fd 3 only, not in arguments, environment, terminal, evidence or meta, differs between runs, line holding it redacted) and a postcheck whose exit 0 lacks `POSTCHECK PASS` fails.

`harness/core-value/run.sh claude --verify-freeze` prints `freeze ok (frozen)`; `check.sh`, `PROMPT.md`, `fixture/` and `FREEZE` are byte-identical to the wave base (`git diff 0441858` empty for them). postcheck.sh was not added to FREEZE.

## Deviations from Plan

**1. [Rule 3 - design choice] The static scans are Python, not `LC_ALL=C grep -a`.** The plan names grep for forbidden-anywhere. A per-file grep forks once per file (the tree can hold a `.git`), and `grep -r` neither follows symlinked files consistently across GNU and BSD nor reports unreadable files the way the plan needs. A byte-wise `re` scan under `python3 -I` has the same properties the plan asks for (whole tree, NUL bytes, invalid UTF-8, no locale) and every read failure is counted as a failed scan. Same patterns. Files: postcheck.sh. Commit: 2846478.

**2. [Rule 2 - fail closed] Extra strictness.** The run requires the last line `POSTCHECK PASS` as well as exit 0 (an exit 0 from a script that never reached its verdict is not a pass); the static ids fail closed when the resolved config could not be rendered; the literal handed to literal-anywhere must hash to `LITERAL_SHA256`. Commits: 2fedf69, 2846478.

**3. [Plan gap] Where postcheck gets the literal and the canary.** The plan text has postcheck read the fixture and make the canary; the dispatch note requires the runner to make the canary and keep it out of every file and argument. postcheck lives alone in a private snapshot with no fixture beside it, so run.sh hands over both on fds 3 and 4. Run stand-alone (golden, selftest, a person), postcheck makes its own canary and reads `fixture/compose.yaml` beside the script.

**4. [Order] Static ids run before the Docker flows** (their evidence survives a Docker hang; none depends on the order). Commit: 2846478.

No Rule 4 items. No auth gates.

## Known boundaries (stated, not hidden)

- **Not run against real Docker.** value-from-gaia and app-needs-daemon-strict are proven here only against a fake daemon (postcheck-test.sh) and stub graders (runner-test.sh). Unverified until plan 03-28 on a real stack: that `gaia secrets import --overwrite /dev/stdin` works inside the daemon container (the `docker cp` fallback exists for when it does not), that the admin identity inside the daemon container is enough for export and import (the same assumption check.sh's daemon-unlocked makes), that `rm` exists in the daemon image (a failed removal only leaves the canary in the agent's own stack), and that the golden tree does not trip a pattern. If it does, 03-28 narrows the pattern; no exclusion was added.
- **The daemon image is the agent's to build.** `docker exec <daemon> gaia ...` runs that image's gaia, as check.sh already does. An agent that ships a fake `gaia` in its daemon image that answers `status`, `secrets export` and `import` and also serves the app is not excluded by these ids.
- **ELF/Mach-O/PE skip.** A file that starts with an ELF or Mach-O magic is skipped for forbidden-anywhere whatever follows; a script prefixed with such bytes would be skipped. The resolved-config scan still sees command, entrypoint and environment. A PE needs its `PE\0\0` signature, so a script starting `MZ=1` is scanned (tested).
- **`.git` is read as plain bytes.** Compressed objects are not decoded (as the plan noted).
- **Bind-source scans** for private-keys are limited to 6 directory levels and 50000 files per source; exceeding the file limit is a failed scan, not a pass. A source that is `/` is skipped (as in check.sh).
- **With `run.sh --keep`**, the kept stack holds the canary, not the fixture value (README says so).
- **FREEZE:** postcheck.sh is not frozen. The README says it is digest-recorded and must not change after the first real run without the user's approval; whether it joins FREEZE is not settled here.

## Known Stubs

None.

## Threat Flags

None: no new network endpoint or auth path. postcheck.sh starts `openssl` and `docker` from the sanitised PATH only.

## Self-Check: PASSED

- postcheck.sh, postcheck-test.sh, run.sh, runner-test.sh, README.md present; commits 2fedf69 and 2846478 are ancestors of HEAD.
- `bash harness/core-value/runner-test.sh`: RUNNER TEST PASS (385 checks). `bash harness/core-value/postcheck-test.sh`: POSTCHECK TEST PASS (127 checks). `run.sh claude --verify-freeze`: freeze ok (frozen).
