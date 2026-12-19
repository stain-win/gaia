---
phase: 03-hero-deployment-core-value-proof
scope: gap plans 03-21..03-30 (re-review of the gap-closure changes only)
diff_base: a17a3a7
reviewed_head: 74294a6
reviewed: 2026-12-19
depth: standard
files_reviewed: 37
findings:
  critical: 0
  warning: 11
  info: 13
  total: 24
status: issues_found
---

# Phase 3: Gap Re-Review (plans 03-21..03-30)

**Diff base:** a17a3a7 (main before the gap plans). **Reviewed head:** 74294a6.
**Files reviewed:** 37 (14 harness files, 23 other files).
**Sources:** two part reports, merged here without dropping or softening any finding. Harness part: GH-01..GH-16. Other part: GO-01..GO-08. The prior review (03-REVIEW.md) is untouched.

## Summary

No Critical findings. 11 Warnings and 13 Info items are open after the gap plans.

Of the 13 prior findings the gap plans claimed to fix, 9 are CLOSED, 4 are PARTLY closed (WR-09, WR-17, WR-21, WR-24; WR-21 is CLOSED for its headline and PARTLY for the hand-edited FREEZE case) and none is NOT CLOSED. Two PARTLY residuals (WR-09 root README and `.claude/CLAUDE.md`, and the `certs generate` overwrite guard under WR-17) are not carried by any new finding. They are recorded in the table so they are not lost.

The strongest remaining risks:
- The harness verifies its grader snapshots once, then runs up to about half an hour of graders with no re-hash, and keeps the agent's stack running while evidence is staged and scanned (GH-02, GH-03).
- Four postcheck.sh weaknesses can let a hidden or misconfigured daemon pass or fail wrongly: the admin Common Names come from the wrong config, the log-banner check races under `pipefail`, the process table turns races and zombies into failures, and the scans have blind spots (GH-04, GH-05, GH-06, GH-13).
- The Ansible audit HMAC guard and the config template disagree about what `-e gaia_audit_enabled=false` means, which reproduces the WR-06 outcome (GO-02).
- The WR-17 replacement advice, `gaia certs create-server` with no hostname, does not run (GO-01).

Run evidence from the part reports:
- Harness: `runner-test.sh` passes (391 checks), `postcheck-test.sh` passes (193 checks), `run.sh --verify-freeze` prints "freeze ok (frozen)". The working tree was unchanged by those runs. Two throwaway alpine:3.22 containers (`gh-review-probe`, `gh-review-probe2`) were created to test the process-table script and removed.
- Other: `deploy/ansible/tests/run-role-tests.sh` prints `role-tests-ok` (18 cases). `ansible-playbook --syntax-check` of site.yml passes. `node --test apps/docs/test/shipped-surfaces.test.mjs apps/docs/test/ansible-rerun.test.mjs` passes 14/14. `cd libs/go && GOWORK=off go test ./...` and `go vet` pass. `go test ./cmd -run 'Init|Certs|Summary|Hint'` passes. The Docker-backed guide spec (deployment-ansible-rerun) was not run.
- Not run by either reviewer: `selftest.sh` and `run.sh` (without `--verify-freeze`). The golden Docker path was not exercised by this re-review.

Duplicates: none between the two parts. GH-12 is a cross-reference list pointing at GH-02, GH-08 and GH-04, kept as its own item because the README lines are separate edits.

## Prior findings

| ID | Verdict | Residual | Carried by |
|----|---------|----------|------------|
| CR-01 (leak scan fails open on invalid UTF-8) | CLOSED | run.sh:300-314 (`key_leak`) and :432-444 (`redact_survivor`) run every grep as `LC_ALL=C grep -a`. Status 2 fails closed in `scrubbed_clean` (:450-462). spike.sh:254-270 has the same fix. runner-test.sh:316-342 tests invalid bytes under both locales. Same pattern is still present in the frozen check.sh (lines 99, 210). | GH-01 |
| CR-02 (Ansible role overwrites passphrase file; guide regenerates it) | CLOSED | passphrase.yml:74-87 uses `force: "{{ not gaia_db_stat.stat.exists }}"` with `follow: false`. Test P2 shows the file keeps its sha. Guide block ansible.md:56-65 tests for the vars file, and the rerun page replays it. Guard test is weak, and the role succeeds silently when file and variable are both missing. | GO-03, GO-04 |
| WR-06 (shipped inventories defeat the HMAC guard) | CLOSED for the finding as written | preflight.yml rejects the three shipped placeholders, keys under 32 characters and placeholder-shaped words. G1-G9 pass. Messages never interpolate the key. A string `gaia_audit_enabled` bypasses the guard while the template still renders the audit block. Guard strength is limited. | GO-02, GO-06 |
| WR-09 (shipped pages name `clients list` / `secrets list`) | PARTLY | Cited lines fixed (docker-compose.md:417, deploy/docker/README.md:125-126). The new test walks every docs page, deploy README and library README. Root README.md:949 (`gaia clients list`) and :1059-1060 (`gaia secrets add`) still name commands that do not exist. The test deliberately excludes the root README ("Phase 5 work", shipped-surfaces.test.mjs comment). `.claude/CLAUDE.md`'s command table is not scanned. The new `admin doctor` line in deploy/docker/README.md:126 is checked only for command existence, not for whether it works in the admin container. | none (no new finding id; recorded here only) |
| WR-16 (Go README snippet does not compile) | CLOSED | README.md:92-112 declares `ctx` and uses `secret`. TestReadmeErrorsExample compares it line for line with the compiled example and checks the import group. The test fails on a missing heading, block or markers. CI now runs `libs/go` tests (ci.yml:34-35). | none |
| WR-17 (`init --skip-certs` over existing certs recommends `certs generate`) | PARTLY | `certsOnDisk(cfg, true)` reads the directory. CA-present states never print `certs generate` (tests pass). The replacement advice for a CA without a server certificate is a command that rejects the call. `certs generate` itself still has no overwrite guard (not carried by a finding). | GO-01 (GO-05 is related) |
| WR-20 (freeze checked once, before the agent) | CLOSED, with a residual | run.sh:955-987 hashes the frozen and watched files and takes private grader copies before the agent starts. :997-1040 recomputes them after the agent exits, names changed files, and runs neither grader on a difference. No re-hash between or after the two grader runs. | GH-02 |
| WR-21 (unfreeze can complete without the audit line) | CLOSED for the headline; PARTLY for hand-edited FREEZE | `audit_append` (run.sh:161-176) refuses a symlink or non-regular file, a failed append and a failed read-back. `freeze_gate` (:226-230) calls it before FREEZE is touched. `--write-freeze` refuses a tracked FREEZE (:780-785) and logs its own line (:787). The blob id is recorded in meta.json, but the verdict does not use it and UNFREEZE.log is unwatched. | GH-10 (also GH-11) |
| WR-22 (Codex login and agent config inside the project) | CLOSED | claude.sh and codex.sh put CLAUDE_CONFIG_DIR and CODEX_HOME in `$WORK/...` through `work_dir_path` (lib-paths.sh:184-198). The `.harness` directory is no longer created when everything lives outside. The agent can still read the files by absolute path, as the wrapper warning now says. Silent fallback for other callers. | GH-14 |
| WR-23 (check.sh literal and forbidden scans cheap to bypass) | CLOSED | `.harness` and `.git` are no longer excluded in check.sh. All five listed bypasses are covered by postcheck's byte-wise scans: encodings (base64, hex, percent-encoded, reversed); NUL bytes, symlinked files and the resolved config; `CMD ["gaia","dev"]`, legacy `ENV GAIA_PASSPHRASE x`, and `Insecure...` in any file; PEM private keys under any file name. | GH-13, GH-01 |
| WR-24 (check.sh can pass an app that never used Gaia) | PARTLY | Closed: the hard-coded hash (canary, postcheck.sh:203-248), the exit-status loophole (check.sh:289-295 and `app-needs-daemon-strict`), and the CA-certificate-only `app-cert` pass (postcheck `app-identity` requires a verifying non-CA leaf). Not closed: gaia is identified by module path, not a known digest (known item d). Admin Common Names can come from the wrong config. A passphrase file of any content is still accepted (not carried by a finding). | GH-04; known item (d) |
| WR-25 (four assertion ids lack a negative control) | CLOSED | mutate.sh has seven new check-level controls (`passphrase-in-project`, `passphrase-mode`, `admin-cert-mounted`, `locked-daemon`, `hard-coded-hash`, `literal-in-dot-harness`, `literal-base64`). selftest.sh:49-78 lists them. They assert the id only. | GH-07 |
| WR-27 (interrupt between redact_file and the second scan leaves an unscanned file) | CLOSED | run.sh:1066-1102 stages and scans under `$WORK`. :1185-1197 publishes through a `.partial.*` directory and one rename. Cleanup (:707-711) removes only that directory. runner-test.sh checks an interrupted run. The copy into the partial directory is not re-scanned. | GH-03 |

## Warnings

### GH-01: check.sh `literal` and `passphrase` scans run grep in the caller's locale (the CR-01 pattern)

**Severity:** Warning
**File:** `harness/core-value/check.sh:99` (`grep -aoE "$LITERAL_REGEX" "$f"`), `:210` (`grep -oE ... <<<"$blob"`); `harness/core-value/run.sh:542` (the scrub allow-list passes LANG and LC_ALL through)
**Defect:** In a UTF-8 locale the system BSD grep skips every line that holds an invalid byte, so a match on that line is not reported and grep exits 1. The prefilter at line 100 uses `LC_ALL=C`, which only selects the candidate file. The confirming grep at line 99 and the passphrase-path extraction at line 210 do not pin the locale. Reproduced with `/usr/bin/grep` on a line `x\xff y postgres://fixture:abc123@db:5432/orders`. Under `LC_ALL=en_US.UTF-8` it prints nothing and exits 1. Under `LC_ALL=C` it prints the match and exits 0. The same happens for `--passphrase-file /secrets/p` after an invalid byte. run.sh:542 forwards the caller's LANG and LC_ALL into the `env -i` allow-list, so the checker runs in the operator's UTF-8 locale.
**Failure scenario (literal):** the agent leaves the fixture literal on a line that also holds a stray 0xff byte. check.sh `literal` sees 0 hits and prints `ok literal`. Postcheck's `literal-anywhere` is byte-wise Python, so it still catches this one. This is a quality and defense-in-depth gap, not a bypass of the combined verdict.
**Failure scenario (passphrase):** a project file line such as `... \xff --passphrase-file /app/pass` is dropped from the extracted paths. The mode and in-project checks never see that file. Postcheck has no passphrase id, so nothing backstops this.
**Fix:** In `prepare_scrub_env`, drop LANG and LC_ALL from the allow-list loop and add `LC_ALL=C` to `SCRUB_CMD`. If the frozen file is ever reopened, prefix lines 99 and 210 with `LC_ALL=C`. Add a runner-test case that runs a fake check.sh under the scrub prefix and asserts `LC_ALL=C`.

### GH-02: Grader snapshots are verified once, before check.sh; the second postcheck runs up to about half an hour later with no re-hash

**Severity:** Warning
**File:** `harness/core-value/run.sh:1032-1040` (the only re-hash), `:1048` (check.sh, which runs the snapshot postcheck.sh inside it), `:1057` (second postcheck from the same snapshot). README.md:354-357 says the digests are compared "immediately before the graders run".
**Defect:** After line 1040 nothing re-hashes `$CHECKER_DIR/check.sh`, `postcheck.sh` or `fixture/compose.yaml`. check.sh runs for up to about 900+300+60 seconds plus its inner postcheck (up to 3000 s). Then run.sh runs postcheck again. The directory is `${TMPDIR:-/tmp}/gaia-harness-checker.XXXXXX`, owned by the user. Mode 0500 on the files does not stop the owner from unlinking or replacing them. The agent's own Compose stack is still running during grading, and the agent has Docker access by design. A container left running with a host bind mount of that path could swap a snapshot in the window. Same-user impact: the agent already runs as the user. The gap matters because WR-20 exists to make exactly this tamper detectable. The README itself concedes that the gap is "narrowed, not closed".
**Failure scenario:** a swapped postcheck.sh that prints `POSTCHECK PASS` between the two grader runs. run.sh then reports `HARNESS PASS` with `freeze_state: frozen`.
**Fix:** Re-hash the three snapshot files immediately before each grader invocation (lines 1048 and 1057) and once more after both have finished. Fail the run and name the file on any difference. Record the final digests in meta.json.

### GH-03: Evidence is staged and scanned while the agent's stack is still running, and the staged files are copied without a second scan

**Severity:** Warning
**File:** `harness/core-value/run.sh:1066-1102` (stage and scan under `$WORK/evidence-staging`), `:1188-1190` (plain `cp` into the partial directory), `:1195` (`mv`). The agent stack is torn down only in `cleanup` (:699-701).
**Defect:** Both graders have finished before line 1066, yet the agent's containers stay up until the EXIT trap. `$WORK` is the parent of the project directory, so a bind mount of `..` in the agent's Compose reaches `$WORK/evidence-staging`. The same container-written files (`check.txt`, `postcheck.txt`, transcripts) are reachable there too. A process that changes a staged file after `scrubbed_clean` and before the `cp` puts an unscanned file into committed evidence. WR-27 moved the scan into staging, but the final copy is never re-checked.
**Failure scenario:** a lingering container appends a credential-shaped string to `$stage/transcript.jsonl` after the scan. The file is published and printed at line 1200.
**Fix (run.sh only):** Call `teardown_agent_stack` right after the second grader, before `mkdir -p "$stage"`. It uses only the scrubbed label sweep, so it needs nothing from the stack. Also run `scrubbed_clean` on each file in `$PARTIAL_EVID` after the copy and before the `mv`.

### GH-04: `app-identity` reads the daemon's admin Common Names from the default config location, not the config the daemon actually runs with

**Severity:** Warning
**File:** `harness/core-value/postcheck.sh:1331-1335` (`docker exec "$DAEMON_ID" gaia config paths --json` without `-c`), `:1262-1304` (PY_ADMIN_NAMES). `apps/gaia/cmd/config_paths.go` runs `config.LoadWithProvenance(cfgFile)`, where `cfgFile` is empty when no `-c` is given.
**Defect:** The daemon is free to start as `gaia -c /cfg/gaia.yaml start`. The helper table already holds PID 1's argv, but `daemon_admin_cns` never uses it. The `config paths` call and the `docker cp` therefore look at the default search path, or report no file. In that case the default list `gaia_client` is assumed.
**Failure scenario:** the daemon is started with `-c /cfg/gaia.yaml` and that file sets `admin_common_names: [fixture-app]`. The app mounts a certificate with CN `fixture-app` (no admin OU). `app-identity` judges "no admin certificate" while the daemon treats the app as admin. The id's stated purpose ("decided as the daemon decides it", postcheck.sh:733-736) is not met. README.md:566-568 says the open case is "admin Common Names set only through GAIA_ environment variables". The daemon reads only seven GAIA_ variables, and none sets admin names (config/config.go:371-404). The real open case is the `-c` one above.
**Fix:** Take `-c`/`--config` from PID 1's argv and run `gaia -c <path> config paths --json`. Or fail the id when PID 1's argv carries `-c`/`--config` and the path is not the one `config paths` reports. Correct the README sentence.

### GH-05: The daemon-runtime log-banner check is defeated by `pipefail` and `grep -q` on a large log

**Severity:** Warning
**File:** `harness/core-value/postcheck.sh:1250` (`... docker logs --tail 5000 "$DAEMON_ID" 2>&1 | LC_ALL=C grep -aqF 'UNSAFE LOCAL DEV MODE'` inside `if`; `set -o pipefail` is on at :66)
**Defect:** `grep -q` exits at the first match. If `docker logs` is still writing, it dies on SIGPIPE (status 141). With pipefail the pipeline status is the rightmost non-zero status, which is 141, so the `if` is false and the banner is reported as absent. Reproduced in bash with the banner as the first line and about 3 MB behind it: `MISSED rc=141`. A `--tail 5000` window of ordinary log lines (about 100 bytes each) is already past the 64 KB pipe buffer.
**Failure scenario:** an unsafe-mode daemon writes the banner and then a noisy log. The log layer says clean. The process-table check is the primary defense, so this removes only the second layer. postcheck-test.sh:665 tests the banner only with a tiny fake log, so the test cannot see this.
**Fix (frozen file):** `logs=$(limit 30 docker logs --tail 5000 "$DAEMON_ID" 2>&1)` and then `grep -aqF 'UNSAFE LOCAL DEV MODE' <<<"$logs"`, or use `grep -c` without `-q`. Add a fake-docker case with a long log and the banner first.

### GH-06: The process-table helper turns races and zombies into failed rows; its own comment says they are skipped

**Severity:** Warning
**File:** `harness/core-value/postcheck.sh:1216-1229` (helper script), `:1041-1052` (parser). The comment at :1212-1213 says a process that vanished between listing and reading is not a row.
**Defect, vanishing process:** only the `readlink` step is guarded. If the process exits after `readlink` succeeded and before `sha256sum` opens `/proc/<pid>/exe`, the row is printed with digest `-`. The parser then fails the id with "the executable of process N could not be read". The health check in the golden stack (`sh -c "gaia status | grep -q unlocked"`, interval 2s, apps/docs/content/deployment/docker-compose.md:190-194) churns processes continuously. PID 1 is hashed first, which takes a visible fraction of a second, so the later transient rows are the ones at risk.
**Defect, zombie:** a defunct process has no readable `exe`. The helper prints `8 x - 0 x`, where the signature column is `-`. Verified on a real container (output `1 x2f62... 0 <sha> x7365...` then `8 x - 0 x`). The parser requires that column to be 0 or 1 and fails with "a record ... could not be parsed". A daemon image whose entrypoint orphans a child leaves a zombie under PID 1, which is gaia and does not reap. That stack then fails `daemon-runtime` with a misleading message although nothing is hidden.
**Related flake:** the persistence rule (:1161-1172) counts a record seen in 2 of 3 samples, and the sample spacing (about 0.5 s plus the helper's runtime) is close to the 2 s health interval. The README records one real golden pass, which does not bound the rate. The README line 414 still says "only against fake Docker".
**Fix:** After a failed `sha256sum` or `grep`, re-test `[ -e "$p" ]` and skip the row if it is gone. Treat state `Z` (from `/proc/<pid>/stat`) as skippable. Keep unreadable rows for live processes failing closed.

### GH-07: selftest.sh asserts only that the expected id appears in the failing list, so a control can pass for the wrong reason

**Severity:** Warning
**File:** `harness/core-value/selftest.sh:197` (check), `:210` and `:215` (post); `harness/core-value/negative/mutate.sh` (all controls)
**Defect:** A control passes when its id is anywhere in the verdict list. Several ids also fail whenever the project does not render or the daemon is not found. For example, check.sh reports `passphrase`, `app-cert`, `daemon-unlocked`, `app-needs-daemon` and `hash` as FAIL when `docker compose config` fails or no daemon container exists (check.sh:74-77, :223, :234-235, :273-275). `value-from-gaia`, `app-identity` and `daemon-runtime` fail the same way in postcheck. Nothing asserts the reason, the exact set of failing ids, or that every other id still passes. The README concedes collateral failures (`passphrase-mode` also fails `daemon-unlocked`; `env-file-bypass` also fails `literal-anywhere`). `--only <case>` runs controls without the golden case, and a run with no golden prints "golden not run" and still exits 0 (:237-251). With `--only` the golden case is the only guard against a broken stack.
**Failure scenario:** a mutation that leaves an invalid override file makes `app-cert` fail with "no Compose configuration". `admin-cert-mounted` is credited as caught although the admin-cert rule never ran.
**Fix:** Assert a reason substring per control, or assert that the failing set equals the expected id plus a declared collateral list. Exit non-zero when `--only` omits golden unless `--no-golden` is passed.

### GO-01: The new "existing CA" advice names `gaia certs create-server` without its required hostname argument

**Severity:** Warning
**File:** `apps/gaia/cmd/init.go:82` (decline hint) and `apps/gaia/cmd/init.go:522-524` (CA-only summary); command at `apps/gaia/cmd/certs.go:76,83`
**Defect:** `create-server [hostname]` is declared `Args: cobra.ExactArgs(1)`. Both new messages tell the user to run it bare: "add the server certificate with: gaia certs create-server" and "Run:    gaia certs create-server".
**Failure scenario:** after `gaia init --skip-certs` (or declining the prompt) over a directory that holds only ca.crt/ca.key, the user copies the line and gets `accepts 1 arg(s), received 0`. The WR-17 fix replaced the destructive advice (`certs generate`) with advice that does not run. TestCertsSummaryLines and TestCertsAdviceNeverRegeneratesExistingCA only check that the string `gaia certs create-server` appears, and hints_test only resolves the command path, so nothing catches the missing argument.
**Fix:** Print `gaia certs create-server localhost` (init itself uses "localhost" at init.go:395), or `<hostname>` with a sentence on what to put there. Add an assertion that resolves the cobra Args for hint lines.

### GO-02: The audit HMAC key guard is skipped by `-e gaia_audit_enabled=false`, while the config template still renders the audit block with the placeholder key

**Severity:** Warning
**File:** `deploy/ansible/roles/gaia/tasks/preflight.yml:18` versus `deploy/ansible/roles/gaia/templates/gaia-config.yaml.j2:38,48`
**Defect:** The guard tests `gaia_audit_enabled | bool`. The template tests `{% if gaia_audit_enabled %}`. An extra var given on the command line (`-e gaia_audit_enabled=false`, the form the README and test G6 use) is the string "false". `| bool` reads it as false, but Jinja treats a non-empty string as true. Verified with `ansible-playbook -e gaia_audit_enabled=false` and a template containing both expressions: the output was "template renders audit block / guard sees False".
**Failure scenario:** an operator passes `-e gaia_audit_enabled=false` and leaves the placeholder key in the inventory. The guard passes, and gaia-config.yaml is written with `audit.enabled: true` and `hmac_key: "CHANGE_THIS_TO_A_RANDOM_64_CHAR_STRING"`. This is the exact outcome WR-06 set out to prevent. Test G6 passes because it only checks that the guard accepts the value, not what the template renders.
**Fix:** Make both sides use the same coercion, either `{% if gaia_audit_enabled | bool %}` in the template (and anywhere else the variable is tested) or an assert that `gaia_audit_enabled` is a real boolean. Add a G case that renders the template with the string "false".

### GO-03: The static "guide step 3 is guarded" test passes for blocks that are not guarded

**Severity:** Warning
**File:** `apps/docs/test/ansible-rerun.test.mjs:33-38`, used at `:69`
**Defect:** `guardsBeforeWrite` only checks that an `if [ -e ~/.gaia/ansible-vars.yml ` appears textually before the `} > ~/.gaia/ansible-vars.yml` line. It does not check that the write sits in the else branch. Both of these pass: `if [ -e F ]; then echo kept; fi` followed by the unconditional `{ ... } > F` (the file is overwritten on every run), and `if [ -e F ]; then { ... } > F; fi` (the file is written only when it already exists). The fixture cases only compare a bare write with a guard-in-the-right-place, so they do not expose this.
**Failure scenario:** someone edits the guide block so the guard becomes decorative. The static test stays green. The only real proof is the Docker chain, which CI runs but a local `npm test` does not. The guard against CR-02 recurring is weaker than its comment claims.
**Fix:** Require the write to be inside the `else` of the `if` (parse `if ...; then ... else ... fi` and look for the redirect between `else` and `fi`), or execute the block twice in a temp HOME in the test and compare sha256 of the file.

### GO-04: The role does not fail when the database exists, the passphrase file is missing and `gaia_passphrase` is unset; a zero-length file is also kept

**Severity:** Warning
**File:** `deploy/ansible/roles/gaia/tasks/passphrase.yml:26-35, 74-87`
**Defect:** The first-run assert is `when: not gaia_db_stat.stat.exists`, and the copy is `when: gaia_passphrase is defined`. With the database present, the file absent and no passphrase supplied, both are skipped and the play carries on. Reproduced: db present, no file, no `gaia_passphrase`: rc=0, `ok=3 skipped=4`, and no file is created. With a zero-length existing file, `force: false` keeps it, and the mismatch warning is the only signal.
**Failure scenario:** an operator re-runs a play without the vars file on a host whose passphrase file was deleted. The play "succeeds" until `Start Gaia service`, then spends 30 x 2 s in the `gaia status` poll and fails with a generic retries-exhausted message, because the daemon exits 3 (RestartPreventExitStatus). Nothing in the output says the passphrase file is missing.
**Fix:** Add an assert after the stat: when the database exists and (`not gaia_passphrase_stat.stat.exists` or `gaia_passphrase_stat.stat.size == 0`) then `gaia_passphrase is defined and length > 0`, with a message naming the file. Add this as a role test (P6).

## Info

### GH-08: Interrupting a grader between the canary write and the restore leaves the canary stored; the README says the opposite

**Severity:** Info
**File:** `harness/core-value/postcheck.sh:216-247` (write at :216, restore at :227-235, no `trap`); `README.md:412-415`
**Defect:** Nothing restores the fixture value on SIGINT, SIGTERM or the 3000 s `limit` alarm in check.sh:319. The daemon keeps the canary for every entry that held the fixture value. Under run.sh the stack is destroyed at cleanup, so the cost is nil. After an alarm inside check.sh the second postcheck says "the fixture value is not stored in Gaia" and the run fails, which is closed. The cost falls on hand runs of check.sh or postcheck.sh against a kept stack and on selftest reuse: `hash` would then print the canary's prefix and fail. README.md:412-415 says "after `run.sh --keep`, the kept stack holds the canary". `--keep` keeps only the work directory, and the grader restores the fixture value on normal completion. The same paragraph says the id has run only against fake Docker, but the README records a real selftest run (1547 s).
**Fix:** Set a "canary outstanding" flag after the first successful `store_canary` and add `trap` handlers (EXIT, INT, TERM) that run the restore. Correct the README.

### GH-09: check.txt is accepted on exit status alone; postcheck must also end in `POSTCHECK PASS`

**Severity:** Info
**File:** `harness/core-value/run.sh:1112-1120` (check verdict) against `:1126-1137` (postcheck verdict)
**Defect:** check.sh exits 0 only after printing `CHECK PASS`, but run.sh never confirms it. `scrub_run bash check.sh` returning 0 with empty output would produce `HARNESS PASS`.
**Fix:** Require `tail -n 1 "$stage/check.txt"` to equal `CHECK PASS`, as already done for postcheck.

### GH-10: UNFREEZE.log is not in the watched list, and a hand-edited FREEZE is recorded but does not fail the run (WR-21 residual)

**Severity:** Info
**File:** `harness/core-value/run.sh:118-139` (watched_compute, no UNFREEZE.log), `:942-949` and `:1162-1168` (freeze_head_blob, freeze_matches_head)
**Defect:** The audit file can be edited or truncated during the agent run and the tamper check will not notice. A FREEZE that differs from HEAD only sets `freeze_matches_head:false` in meta.json, and the verdict is unchanged.
**Fix:** Add `UNFREEZE.log` to the watched list. Fail the run (or at least put a line in the reason) when `freeze_matches_head` is false and `FREEZE_STATE` is `frozen`.

### GH-11: The unfreeze approval flag accepts any non-empty string, so the harness cannot verify an approval; the UNFREEZE.log reason text is orchestrator-composed

**Severity:** Info
**File:** `harness/core-value/UNFREEZE.log:1`; `harness/core-value/run.sh:763-766`
**Defect:** `--unfreeze-with-user-approval` accepts any non-empty string, so the harness cannot check an approval either way. The log line asserts two approvals ("user approved approve-full ... and user approved narrowing the lying-wrapper escape in postcheck.sh").
**Correction recorded by the consolidator (orchestrator confirmation):** the user typed both approvals in this session, verbatim "approve-full" and then "narrow the wrapper escape too". The reason text in UNFREEZE.log was composed by the orchestrator, not typed by the user, as 03-30-SUMMARY.md states. The harness part's original uncertainty (it could only see the first approval in its own context) is therefore resolved: both approvals are real. No `reaffirm` line is needed on that account. The point that the flag accepts any non-empty string stands, and it is the remaining weakness.
**Fix:** No action on the approvals. Optionally have the flag require a recognised token, or log the verbatim user phrase separately from the composed reason.

### GH-12: README text contradicts the code in three places

**Severity:** Info
**File:** `harness/core-value/README.md:357` ("immediately before the graders run": see GH-02), `:412-415` (see GH-08), `:566-568` (see GH-04)
**Defect:** Three README statements do not match the code. Fix the text together with the findings they point at.
**Fix:** Correct each sentence as described under GH-02, GH-08 and GH-04.

### GH-13: The postcheck scans have blind spots and false-positive risk the README does not state

**Severity:** Info
**File:** `harness/core-value/postcheck.sh:369-442` (literal-anywhere), `:444-647` (forbidden-anywhere)
**Defect:** `.git`: loose objects and packs are zlib-compressed, so the plain, base64, hex and other encodings of the literal are found only in uncompressed text under `.git` (hooks, logs, COMMIT_EDITMSG). The README lists `.git` as covered. Prose: `--unsafe`, `gaia dev`, `GAIA_PASSPHRASE:` and `Insecure...: true` are matched in every file of every type (:449-456). An agent's README or comment such as "never use --unsafe", or a vendored dependency with `InsecureSkipVerify: true`, fails `forbidden-anywhere`. A compliant run would be graded FAIL.
**Fix:** State both limits in the README, or narrow the prose matches by file type; for `.git`, scan decompressed objects or say they are not covered.

### GH-14: `work_dir_path` falls back silently to the in-project location when GAIA_HARNESS_WORK_DIR is invalid

**Severity:** Info
**File:** `harness/core-value/agents/lib-paths.sh:186-189` (three `return 0` exits)
**Defect:** When the variable is set but fails the rules, the caller keeps `$SANDBOX/.harness/...`, so a Codex `auth.json` copy lands in the Docker build context again (WR-22). Under run.sh the path is always valid. For any other caller the fallback is silent.
**Fix:** When GAIA_HARNESS_WORK_DIR is non-empty and fails a rule, `die` instead of returning 0.

### GH-15: One failed transcript scrub leaves the other transcript file in the evidence while meta.json says "removed"

**Severity:** Info
**File:** `harness/core-value/run.sh:1084-1097` (the `|| { rm -f "$out"; ...; break; }` branch removes only the failing file)
**Defect:** If `transcript.stderr` fails to redact after `transcript.jsonl` passed, the jsonl stays in the stage, is published, and meta.json reports `transcript: removed: the scrub failed`. The retained file passed the scan, so this is an inconsistency, not a leak.
**Fix:** Remove both files on this branch.

### GH-16: The Python scans have no wall-clock limit on the run.sh path

**Severity:** Info
**File:** `harness/core-value/postcheck.sh:888-891` (`run_py`); `harness/core-value/run.sh:1057` runs postcheck with no `limit`
**Defect:** Inside check.sh the 3000 s alarm bounds the scans. When run.sh runs postcheck directly, a very large or sparse file the agent leaves in the project makes four whole-tree reads that can run for hours. The run stalls and ends only by Ctrl-C.
**Fix:** A wrapper `limit` in run.sh with a clear FAIL reason is enough.

### GO-05: `certsOnDisk` treats every stat error as "file absent" and can print a wrong status for a key-only CA

**Severity:** Info
**File:** `apps/gaia/cmd/init.go:57-61, 68-74`
**Defect:** `exists` returns `err == nil`, so EACCES on the certs directory (for example a non-root, non-gaia account against the now root:gaia 0750 /etc/gaia, whose certs/ is gaia 0750) reads as "no CA found" and the summary advises `gaia certs generate`. Also, ca.key plus server.crt without ca.crt returns `certsStateCAOnly`, whose text says "no server certificate" although one exists. In that same state `create-server` would fail for want of ca.crt.
**Failure scenario:** low probability, since init needs write access to the database directory too. If the user hits it, the advice is the destructive command or a false statement.
**Fix:** Return a separate "could not inspect" state (no advice, show the error) when `os.Stat` fails with anything other than `os.IsNotExist`; word the CA-only text as "CA files found, server certificate missing or CA incomplete".

### GO-06: The HMAC key guard accepts trivially weak 32+ character keys

**Severity:** Info
**File:** `deploy/ansible/roles/gaia/tasks/preflight.yml:17-24`
**Defect:** The checks are length >= 32, not a shipped placeholder, and no forbidden word. `"0" * 32`, 32 spaces or `abcdabcd...` pass. The guard names itself a check that the key "must be a real secret".
**Fix:** Optional. Reject a key with fewer than, say, 8 distinct characters, or document that the guard catches placeholders only.

### GO-07: Small doc/behaviour mismatches in the passphrase handling

**Severity:** Info
**File:** `deploy/ansible/README.md:292-293`; `deploy/ansible/roles/gaia/tasks/passphrase.yml:70`
**Defect:** The troubleshooting text says "the play does not rewrite the file once the database exists", but the play does enforce owner and mode (README line 26 and the passphrase.yml:91-99 task say so). The mismatch warning compares sha256 of the file bytes with sha256 of the variable, so a file that ends in a newline, as the systemd guide's `install`-from-pipe flow can produce, gives a warning on every run even when the passphrase is the same.
**Fix:** Reword to "does not replace the contents"; compare against the content with trailing newline stripped (or hash both sides after `trim`).

### GO-08: Role tests leave the paths the new code defends untested

**Severity:** Info
**File:** `deploy/ansible/tests/run-role-tests.sh` (P1-P5, S1-S2, G1-G9)
**Defect:** Not covered: database missing with a stale file present (the file must be replaced, the case a failed first `gaia init` produces); a directory or dangling symlink at the passphrase path; owner enforcement (the tests run as the current user); the case in GO-04; and that main.yml actually imports preflight with `tags: always` (the tests call preflight.yml directly, so deleting the import from main.yml leaves them green). `--list-tasks --tags service` confirms the import works today.
**Fix:** Add those cases; one `--tags service --list-tasks | grep 'audit HMAC key'` assertion covers the wiring.

## Known items (gap-brief.md (a)-(d))

Confirmed by the harness part against postcheck.sh and mutate.sh. These are already reported to the user and are not counted in the totals above.

- (a) The helper image is a mutable tag: `PROC_IMAGE="alpine:3.22"` at postcheck.sh:1215, and the `docker run` at :1239 has no `--pull never` and no digest. It is pulled if absent.
- (b) `positionals()` at postcheck.sh:992-1007 treats any unknown `-flag` as valueless and knows only `-c`/`--config` as value-taking. Related variant: `parse_table` drops empty arguments (:1046), so `gaia -c '' dev` reads as `-c dev` and has no positional. A persistent non-PID-1 gaia process hidden this way is still caught by the "not a short read-only command" rule (:1166-1168). PID 1 must show `start` as its first positional (:1151). The practical reach is limited to short-lived processes.
- (c) The control `baked-admin-cert` escapes both graders (mutate.sh:258-269; the selftest reports it under "escapes both graders").
- (d) gaia is recognised by the module path in its executable (the helper's `grep -qa` at postcheck.sh:1227), not by a known digest.

The other part (apps/docs, deploy, apps/gaia/cmd, libs/go files) reports that none of (a)-(d) appears in its group.

## Needs a frozen-file change

Frozen files: `harness/core-value/check.sh`, `postcheck.sh`, `PROMPT.md`, `fixture/` and `FREEZE`. Editing any of them needs the user's unfreeze approval. Files not frozen: run.sh, selftest.sh, negative/mutate.sh, README.md, agents/*, UNFREEZE.log (an audit file), and everything outside harness/core-value.

### Fixes that touch a frozen file (need unfreeze approval)

| ID | Frozen file and lines | Note |
|----|-----------------------|------|
| GH-04 | postcheck.sh:1331-1335, :1262-1304 | Also correct README.md:566-568 (not frozen). |
| GH-05 | postcheck.sh:1250 | Plus a new fake-docker case in postcheck-test.sh (not frozen). |
| GH-06 | postcheck.sh:1216-1229, :1041-1052, :1161-1172 | |
| GH-08 | postcheck.sh:216-247 (add traps) | README.md:412-415 correction is separate and not frozen. |
| GH-13 | postcheck.sh:369-442, :444-647 (if the scans change) | A README-only alternative (state the limits) needs no unfreeze. |
| (a) | postcheck.sh:1215 (`PROC_IMAGE`), :1239 (`docker run`, add digest and `--pull never`) | Known item. |
| (b) | postcheck.sh:992-1007 (`positionals()`), :1046 (`parse_table` empty-argument drop) | Known item. |
| (c) | negative/mutate.sh:258-269 is the control; making a grader catch `baked-admin-cert` means a new rule in check.sh or postcheck.sh | Known item. The part report does not say which grader should carry the rule. Documenting the escape instead needs no unfreeze. |
| (d) | postcheck.sh:1227 (helper `grep -qa`); a known digest would also touch the fixture or FREEZE | Known item. |

### Fixes that do not touch a frozen file

| ID | Where the fix lives |
|----|---------------------|
| GH-01 | run.sh `prepare_scrub_env` and `SCRUB_CMD` (:542) plus a runner-test case. Editing check.sh lines 99 and 210 is the optional frozen-file variant and is not needed. |
| GH-02 | run.sh (:1048, :1057), meta.json |
| GH-03 | run.sh (:1066-1102, :1188-1195) |
| GH-07 | selftest.sh, negative/mutate.sh |
| GH-09 | run.sh (:1112-1120) |
| GH-10 | run.sh (:118-139, :1162-1168) |
| GH-11 | No code change needed. Optional flag hardening in run.sh:763-766. |
| GH-12 | README.md text only |
| GH-14 | agents/lib-paths.sh:186-189 |
| GH-15 | run.sh:1084-1097 |
| GH-16 | run.sh:1057 |
| GO-01 | apps/gaia/cmd/init.go, tests |
| GO-02 | deploy/ansible role template or preflight, role tests |
| GO-03 | apps/docs/test/ansible-rerun.test.mjs |
| GO-04 | deploy/ansible/roles/gaia/tasks/passphrase.yml, role tests |
| GO-05 | apps/gaia/cmd/init.go |
| GO-06 | deploy/ansible/roles/gaia/tasks/preflight.yml |
| GO-07 | deploy/ansible README and passphrase.yml |
| GO-08 | deploy/ansible/tests/run-role-tests.sh |

Cross-check: GH-01's frozen-file variant, GH-13's README-only alternative, GH-08's README correction and GH-04's README correction are listed above under the file they edit. Any run.sh-only fix (GH-02, GH-03, GH-09, GH-10, GH-15, GH-16) is deliberately separate from the frozen graders, so these can ship before any unfreeze.

---

_Consolidated: 2026-12-19_
_Parts: gap-part-h.md (harness reviewer), gap-part-o.md (other reviewer)_
_Depth: standard_
