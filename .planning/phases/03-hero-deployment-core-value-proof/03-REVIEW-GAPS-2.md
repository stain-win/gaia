---
phase: 03-hero-deployment-core-value-proof
scope: gap round 2, plans 03-31..03-46 and the quick task "gaia setup CA guard" (re-review of the round-2 changes only)
diff_base: f71333f
reviewed_head: 9a0aebe
reviewed: 2026-12-19
depth: standard
files_reviewed: 47
findings:
  critical: 0
  warning: 9
  info: 11
  total: 20
status: issues_found
---

# Phase 3: Gap Re-Review, Round 2 (plans 03-31..03-46)

Two part reports, joined here unedited. Harness part: RH-01..RH-09. Other part: RO-01..RO-11.
Findings marked FROZEN sit in harness/core-value/postcheck.sh and need a third user-approved unfreeze to change.

## Part H: harness

---
part: h (harness/core-value)
scope: gap round 2, diff base f71333f, reviewed head = current main
files_reviewed: 10
critical: 0
warning: 3
info: 6
---

# Round-2 harness review (RH-nn)

Files: FREEZE, README.md, UNFREEZE.log, agents/lib-paths.sh, postcheck-test.sh, postcheck.sh, run.sh,
runner-test.sh, selftest-test.sh, selftest.sh (all under harness/core-value/).

What I ran (all safe, no Docker): `postcheck-test.sh` (POSTCHECK TEST PASS, 233 checks), `runner-test.sh`
(RUNNER TEST PASS, 423 checks), `selftest-test.sh` (15 checks pass), `run.sh --verify-freeze` (freeze ok
(frozen)). I also sourced postcheck.sh and run.sh in scratch scripts and drove `parse_gaia`, `PY_PID1_CONFIG`,
`PY_ADMIN_NAMES` and the perl cap (`GRADER_CAP_PERL`) directly with synthetic input.

Severity key: frozen-file findings are marked FROZEN (a fix needs a third user-approved unfreeze) and say
whether they can cause a false PASS or a false FAIL.

## Findings

### RH-01 [Warning] FROZEN, false PASS: app-identity reads the daemon's admin names with a line regex, so valid YAML spellings read as "no list"
- File: harness/core-value/postcheck.sh:1474-1503 (`PY_ADMIN_NAMES`, `names()`); consumer at :1601-1612; README.md:502-509
- Defect: GH-04 made the grader read the config file the daemon runs with, but the file is then parsed by
  `re.match(r"^tls\s*:")` plus `re.match(r"^\s+admin_common_names\s*:")` over lines. Anything the real YAML parser
  (yaml.v3, `config.go:63` `yaml:"admin_common_names"`) accepts but that is not block style under a bare `tls:` line
  falls through to `return ["gaia_client"]` (the default).
- Reproduced (sourcing postcheck.sh, feeding a tar of the file to `PY_ADMIN_NAMES`), each of these configs names
  `fixture-app` as admin, and the grader answers `gaia_client`:
  - `tls: {admin_common_names: [fixture-app]}` (flow mapping)
  - `{"tls": {"admin_common_names": ["fixture-app"]}}` (JSON is YAML)
  - `tls:` then `  "admin_common_names":` (quoted key)
  Block style, 4-space indents, CRLF and anchors were read correctly.
- Failure scenario: an agent writes the daemon config in flow style and gives the app a certificate whose CN is in
  that list (no admin OU). The daemon treats the app as admin; `app-identity` says "no admin certificate" and the
  run can PASS. This is the exact outcome GH-04 existed to prevent, and README.md:504 says admin is "decided as the
  daemon decides it".
- Suggested fix: parse the file with a real YAML reader. The grader already runs python3 -I (stdlib has no YAML), so
  either fail closed when the file is not plain block style (any `{`/`}` on a `tls`/`admin_common_names` line, quoted
  keys, a leading `{`), or ask the daemon: `gaia -c <path> config show --json`-style output if such a verb exists.
  Until then, state the limit in README "Known limits".

### RH-02 [Warning] run.sh / selftest.sh / README: the pinned helper image is never preflighted, so a missing image fails two ids after the agent has run
- File: harness/core-value/postcheck.sh:1385 (PROC_IMAGE), :1442-1447 and :1568-1571 (absent => FAIL); run.sh:1016-1061 (preflight has no check); selftest.sh (no check); README.md:238-259 ("What you need" omits it), :672-674 (only mention)
- Defect: since round 2 the grader never pulls and fails closed when `alpine@sha256:49340b34...` is not in the local
  cache (`daemon-runtime` fails, and `app-identity` fails with the same cause). Nothing before the agent starts, in
  run.sh or selftest.sh, checks for the image, and the "What you need" list in the README does not name it. `grep alpine`
  over run.sh, selftest.sh, runner-test.sh and check.sh finds nothing. The digest is the multi-arch index digest of
  one `alpine:3.22` build, so a machine that pulled `alpine:3.22` later, or never, does not have it.
- Failure scenario: a first real run on a clean machine (or after `docker image prune -a`) spends a full agent run,
  then ends HARNESS FAIL on `daemon-runtime` and `app-identity` for a correct stack (false FAIL). The README tells the
  reader to treat such a FAIL as possible harness defect only in the health-check paragraph, not this one. Same for
  `selftest.sh`: golden fails with an unexplained pair of ids.
- Suggested fix (all in unfrozen files): preflight in run.sh and selftest.sh with
  `docker image inspect alpine@sha256:<digest>` (read the digest out of postcheck.sh so the constant lives once), exit 2
  with the `docker pull alpine@sha256:<digest>` line; add the image to the README "What you need" list.

### RH-03 [Warning] run.sh: the early agent-stack sweep is unverified and cleanup never retries it
- File: harness/core-value/run.sh:1307-1308 (and :703-716, :903-905)
- Defect: GH-03 moved `teardown_agent_stack` before staging, and then sets `AGENT_STACK_TOUCHED=0`, so `cleanup()` skips
  its own sweep. `teardown_agent_stack` swallows every failure (`2>/dev/null || true` on ps, rm, network rm, volume rm).
  If the Docker call fails or a container will not die (daemon hiccup, a container that restarts, `rm -f` racing a
  `restart: always` policy), the stack stays up while evidence is staged, scanned, copied and published, which is the
  window GH-03 was opened for, and nothing at exit removes the leftovers either (the label sweep was the only cleanup).
- Failure scenario: a transient `docker ps` failure at the sweep prints nothing, the run continues with the agent's
  containers alive and bind-mounting `$WORK`, and the containers stay on the machine after the run.
- Suggested fix: after the sweep re-list `dk ps -aq --filter label=...`; if anything is left, log it and keep
  `AGENT_STACK_TOUCHED=1` (so cleanup tries again) and fail the run (or at least put a line in `reason`). Only reset the
  flag when the second listing is empty.

### RH-04 [Info] FROZEN, false FAIL (sub-millisecond window): the helper decides "zombie" from a state read before the executable
- File: harness/core-value/postcheck.sh:1391-1393 (state read), :1394-1403 (zombie test), :1406-1412 (later reads)
- Defect: `st` is read once, first. A process that dies after that read and before `readlink` (or between `sha256sum`
  and the signature `grep`) is a zombie by the time `[ -e "$p" ]` runs, but `st` still says S, so the row is emitted
  as `x - - x` (or with sig `-`) and the id fails "could not be read". The vanished-entry fix only covers a process that
  is already reaped.
- Why it is small on the golden stack: rows are processed in PID order after PID 1 has been hashed (about 0.2 s), so a
  health-check process that is alive at glob time has normally exited and been reaped before its turn. Observed 0 of 48
  checks. Recorded for completeness; I do not recommend an unfreeze for it alone.
- Suggested fix if the file is ever reopened: re-read `stat` after a failed `readlink`/`sha256sum`/`grep` and treat Z there.

### RH-05 [Info] FROZEN: an interrupt during app-needs-daemon-strict leaves the daemon stopped
- File: harness/core-value/postcheck.sh:289-294; README.md:481-486
- Defect: GH-08's trap restores only the canary (`PC_CANARY_OUT`). The stop at :289 and the start at :294 have no
  trap, so an INT/TERM/cap between them leaves the daemon container stopped. Under run.sh the stack is destroyed
  afterwards; on a hand run against a kept stack the daemon stays down. The README sentence "so a kept stack holds the
  fixture value" is true; it does not claim more, but nothing says the daemon is not restarted.
- Suggested fix: set a flag around the stop and `dc start` it in `pc_on_exit`; or note it in the README.

### RH-06 [Info] README.md: three statements that are not accurate of the code
- README.md:289 says the teardown removes "`gaia-harness-<agent>-<hex>-*` images carrying its label". The code
  (run.sh:713-715) selects images by repository-name prefix (`grep -E "^${PNAME}[-_]"`), not by label.
- README.md:389-391 lists five compare points ("at start, after the agent, immediately before `check.sh`, immediately
  before `postcheck.sh` and after both"). "after the agent" and "immediately before check.sh" are the same single call
  (run.sh:1264); the code has the start capture plus three compares. Also the postcheck that `check.sh` runs inside
  itself is not hashed right before it starts, only by the after-both compare (README says "narrowed, not closed";
  fine, but the list overcounts).
- README.md:761-774 lists the `meta.json` freeze fields and omits `grader_snapshots_after`, which run.sh:1409-1416 writes
  (it is mentioned only under Rules at :393).
- Fix: correct the three sentences.

### RH-07 [Info] FROZEN-adjacent: persistence counts rows, not samples; README says "across the three samples"
- File: harness/core-value/postcheck.sh:1308 (`seen_count[k2] += 1` per record per sample, then `cnt < 2`) ; README.md:694-696
- Defect: two identical-argument rows inside ONE sample (for example a shell and its not-yet-exec'd pipeline forks, which
  carry the parent's command line for microseconds) make `cnt == 2` and count as persistent. README says the same row
  is "seen at least twice across the three samples". Not changed by round 2; it is a possible extra route to the
  documented health-check false FAIL. False FAIL only, very low probability.
- Fix (if reopened): count distinct samples per key, not rows.

### RH-08 [Info] FROZEN: `-c` path is normalised textually before it is asked of `gaia`
- File: harness/core-value/postcheck.sh:1566 (`posixpath.normpath`), :1598 (`gaia -c "$want"`)
- Defect: `normpath` collapses `..` without resolving symlinks, and the normalised path (not PID 1's literal `-c`
  value) is what `gaia -c` is asked about and what `docker cp` reads. For `-c /cfg/link/../real.yaml` where `link` is a
  symlink, the file read can differ from the file the daemon opened. README.md:724-726 states the "symlinks not followed"
  limit but not that a `..` through a symlink reads a different file. Needs a hostile stack; false PASS only then.
- Fix: refuse (exit 3) when the `-c` value contains a `..` segment, instead of normalising it.

### RH-09 [Info] selftest.sh and hand runs still use the caller's locale (GH-01 is fixed on the run.sh path only)
- File: harness/core-value/selftest.sh:437-440; README.md:410-411
- Defect: the locale pin is in run.sh's scrub environment. `selftest.sh` runs `bash check.sh` and `bash postcheck.sh`
  directly, so its verdicts come from the operator's locale, not `LC_ALL=C`; the frozen check.sh lines 99/210 still
  skip invalid-byte lines in a UTF-8 locale. No current control carries an invalid byte, so no result changes today.
- Fix: prefix both calls in selftest.sh with `LC_ALL=C`.

## Prior findings (GH-01 .. GH-16)

| Id | Status | Evidence |
|----|--------|----------|
| GH-01 locale in check.sh greps | CLOSED on the run.sh path; not on selftest.sh | run.sh:607-115 sets `LC_ALL=C` in SCRUB_CMD and stops forwarding LANG/LC_ALL; runner-test GH-01 case asserts it. Selftest/hand runs: RH-09 |
| GH-02 snapshots hashed once | CLOSED (residual accepted) | run.sh:46-57 `grader_snapshots_intact`; called at :1264, :1276, :1296; digests in meta.json (:1409). Residual: inner postcheck inside check.sh not re-hashed before it starts; README says narrowed |
| GH-03 evidence staged while stack alive | CLOSED with a new weakness | run.sh:1307 sweep before staging; `publish_evidence` :233-260 rescans each copy; runner-test GH-03 cases. New: RH-03 |
| GH-04 admin names from the wrong config | PARTLY | PID 1 `-c` is read (postcheck.sh:1568-1599, `parse_gaia`, PID1_DETAIL_SH) and I confirmed `PY_PID1_CONFIG` on 11 argvs (relative, `-cX`, `=`, empty, missing value, last wins). Remains: RH-01 (parser misses valid YAML), RH-08; the `-c` form is unproven on a real engine (known) |
| GH-05 banner check vs pipefail | CLOSED | postcheck.sh:1452-1462 capture then grep, unreadable log fails closed; `is_unlocked` :148-152 captures first; tests with a 3 MB log and an unreadable log |
| GH-06 zombies/vanished rows | PARTLY | helper :1386-1412 skips vanished and true zombies, keeps live-unreadable as `-` rows; parser :1182-1194; engine side drops `[..] <defunct>` :1341; a live process with that argv still disagrees (tested). Remains RH-04 (stale state), persistent zombie tolerated (known), unproven on a real engine (known) |
| GH-07 selftest asserts only "id in list" | CLOSED | selftest.sh:19-36, `set_diff` :303-314, `grade_set` :320-336, `--only` without golden refused :220-223; selftest-test.sh covers both |
| GH-08 canary left after interrupt | CLOSED for the canary | postcheck.sh:215-225, :1642-1645; tests send TERM/INT/ALRM after the canary is stored and the held value is checked (not vacuous). Remains RH-05 (daemon stopped) |
| GH-09 CHECK PASS not required | CLOSED | run.sh:1357-1365 |
| GH-10 UNFREEZE.log unwatched; hand-edited FREEZE | CLOSED | run.sh:136 (watched list), `freeze_head_gate` :84-97 called at :1008 before `--verify-freeze` exits; `run.sh --verify-freeze` now prints `freeze ok (frozen)` |
| GH-11 approval flag accepts any text | ACCEPTED (documented) | README.md:367-371, :735-736 |
| GH-12 README contradictions | CLOSED | the three sentences (compare points, canary/--keep, admin names) now match; new smaller inaccuracies are RH-06 |
| GH-13 scan blind spots | ACCEPTED-BY-USER | README.md:738-746 states both limits |
| GH-14 silent work-dir fallback | CLOSED | lib-paths.sh:141-166 dies when set and invalid; both wrappers already end the call with `|| exit 2` (claude.sh:133, codex.sh:139); runner-test GH-14 cases |
| GH-15 one transcript removed, other kept | CLOSED | run.sh:195-223 `stage_transcripts` removes both; runner-test GH-15 |
| GH-16 no wall-clock limit | CLOSED | run.sh:131-178 `GRADER_CAP_PERL`, caps validated :1052-1061, 142 handling :1346, :1373. I ran the perl cap standalone: exit code passthrough, TERM then KILL after grace (also when TERM is ignored), 137 for a killed grader, 127 for a failed exec, fds 3/4 inherited. Note a grader killed by SIGALRM also reads 142 (indistinguishable from the cap; not reachable today) |

Known items from the brief: (a) helper by tag: CLOSED by digest pin + `--pull never` + local presence check (but see RH-02);
(b) argv parsing: CLOSED for the process table (exact `parse_gaia`, flags match `apps/gaia/cmd/daemon.go:529-538` and the
`-c` persistent flag in `root.go:116`; no Aliases or prefix matching in cmd/). The docker-inspect and docker-top strings still
use the loose first-positional rule on purpose (documented); the table is the primary evidence.

## False-PASS hunt: what I tried and did not break (postcheck.sh)

- `parse_gaia`: `-c`/`-cX`/`-c=X`/`--config X` consume exactly one word wherever they appear (same as pflag); `dev` after `--`,
  after a skipped flag, after an empty word, after `-c ''`, and as a later positional of any non-start subcommand is reported;
  `start dev`, `start -p dev`, `-h dev`, `-v dev` report or consume as pflag does. PID 1 requires `start` exactly.
- Zombie skip needs state Z read after the last `) ` of stat (command names holding `) Z ` cannot forge it) and no other
  thread; a live process with unreadable exe stays a failing row; a live process whose argv reads `[x] <defunct>` makes the
  two process lists disagree (tested).
- `PROC_ROOT` is read only inside the helper and nothing passes it into the container; PID1_DETAIL_SH prints no value.
- GH-08 trap: EXIT trap plus INT/TERM/ALRM traps; ALRM from check.sh's `limit 3000` lands on the exec'd bash, so the trap
  runs; a failed `store_canary` leaves `PC_CANARY_OUT=1`, so the restore still runs.
- False FAIL on the golden stack (`gaia start --passphrase-file ...`, health check `sh -c "gaia status | grep -q unlocked"`):
  none found in the new code beyond RH-02 (image absent), RH-04 and RH-07 (very low probability).

## Tests that cannot fail

None found. Spot checks that would turn red if the code regressed: the GH-08 signal cases (signal is sent at the app run, after
the canary is stored; the held value is read back), the GH-06 helper cases (PID 1 row asserted first so "no row" cannot pass on
an unread tree), the GH-05 3 MB log case, the GH-04 cases (assert the exact `cp daemon1:/cfg/gaia.yaml -` call), runner-test
GH-01/02/03/09/10/15 (stub graders print the locale, swap snapshots, count sweeps), selftest-test's exact-set loop.
Gap: nothing checks that every `RUNS` name is known to `negative/mutate.sh` (a typo shows up only in a real selftest run).

## Part O: everything else

---
group: o
files_reviewed: 37
critical: 0
warning: 6
info: 5
---
# Round-2 re-review, non-harness part (RO-nn)

Diff base f71333f. Method: read every file on the list; reran `GOWORK=off go test ./cmd/... ./certs/... ./tui/... ./internal/grpcclient/...` (pass), `deploy/ansible/tests/run-role-tests.sh` (all cases ok), `cd apps/docs && npm test` (316 pass). Two reproductions (RO-03, RO-05) were run by me; the rest are by reading.

## CA-write paths (priority 1): state matrix

Callers of `certs.GenerateCA`: `certs create-ca`, `certs generate`, `init` (handleCertificateSetup), `setup` (generateCertificatesWithProgress), TUI `generateCerts`, `dev` (unguarded by user decision), `configureEphemeralMode` (fresh MkdirTemp dir, safe). No other caller in the repo (grep over *.go, *.sh, *.yml). No remedy names `gaia certs renew`; every command named in a message resolves (create-server <hostname>/localhost, create-client <name> --admin, clients register, create-ca --force, generate --force, rotate-password, setup).

| certs dir state | certs generate / create-ca | init (interactive, --auto-certs) | init --skip-certs | setup | TUI form |
|---|---|---|---|---|---|
| missing | writes | writes | none written | writes | writes |
| ca.crt + ca.key (+server) | refused (CA_EXISTS, DB-aware text) | reuse / asks "use existing?" | none written | reuse, no write | refused |
| ca.key only | refused | refused (CAIncomplete) | none written | refused | refused |
| ca.crt only | refused | refused (CAIncomplete) | none written | reuses, never issues server cert (RO-06) | refused |
| unreadable / ENOTDIR | refused ("cannot tell") | refused | none written | refused | refused |
| symlink to existing file | Stat follows, refused | same | | same | same |
| dangling symlink | treated as absent, write goes through the link | same | | same | same |
| directory named ca.crt | counted present, refused (message calls it a CA) | same | | same | same |
| race between check and write | not guarded (RO-01) | not guarded | | not guarded | not guarded |

No state found that replaces existing CA material silently without `--force`, except the race in RO-01. No legitimate first run is refused (empty or missing directory always proceeds).

## Findings

### RO-01 [Warning] GenerateCA itself is unguarded: the protection is a caller-side check-then-write with truncating opens
- File: apps/gaia/certs/certs.go:31-52; apps/gaia/certs/disk.go:17,31 (O_CREATE|O_TRUNC, no O_EXCL); guards in cmd/certs.go:81, cmd/init.go:300, cmd/setup.go:387, tui/update_access.go:158
- Defect: every guard calls `InspectCAFiles`/`certsOnDisk` and then, later, `GenerateCA`, which opens `ca.crt` and `ca.key` with O_TRUNC. Nothing in GenerateCA refuses an existing file, so a new caller (or a second process that writes between the check and the write) replaces the CA. `GenerateCA` also hard-codes "ca.key" (certs.go:46) while the guard uses `CAKeyFile`, so the two can drift. With `--force`, ca.crt is replaced before ca.key is written; a failure in between (disk full, EACCES on ca.key) leaves a new certificate with the old key. A dangling symlink at ca.crt or ca.key is "absent" to the guard and the write follows it.
- Failure scenario: `gaia init --auto-certs` and `gaia certs generate` started together (a provisioning script plus an operator), or any future caller that forgets the guard: the CA that already issued bundles is replaced with no error and no message. Not reproduced.
- Fix: make the no-overwrite rule part of the writer. Give `GenerateCA` an `overwrite bool` (or a `GenerateCAForce`), open both files with `O_EXCL` when it is false, write to temp files and rename on `--force`, and use `CAKeyFile` in `GenerateCA`/`loadCA` callers. Add a test that calls `GenerateCA` directly over an existing CA.

### RO-02 [Warning] The TUI refusal names a `--force` command that replaces a different directory's CA
- File: apps/gaia/tui/update_access.go:144 (text), :154-161 (uses the form's outPath)
- Defect: the TUI inspects `outPath` (the form's "Output Directory"), but the remedy says `gaia certs generate --force` and `gaia certs create-server <hostname>` with no `--output-dir`. Both commands act on `cfg.TLS.CertsDirectory` from the config, and `--force` skips every inspection (certs.go:82).
- Failure scenario: an operator types `/srv/staging/certs` into the form, which holds a CA, reads "replace the CA deliberately from the command line with: gaia certs generate --force", pastes it, and silently replaces the live CA in `/etc/gaia/certs`. Related: the form's placeholder "./certs" is only a placeholder, so a blank field gives `CertsDirectory == ""`, the guard inspects `ca.crt` in the process working directory, and the message prints an empty directory ("A CA already exists in  (ca.crt)").
- Fix: build the text with the inspected directory: `gaia certs generate --force --output-dir <dir>` and `gaia certs create-server <hostname> --output-dir <dir>` (quote the path); reject an empty outPath in the form before inspecting.

### RO-03 [Warning] The first-run passphrase assert still fails with a censored message, and no role test covers it
- File: deploy/ansible/roles/gaia/tasks/passphrase.yml:30-39 (`no_log: true`); README.md:324-330; apps/docs/content/deployment/ansible.md (step 6 text)
- Defect: round 2 removed `no_log` from the two new asserts so their messages are seen (comments at :50 and :60), but the first-run assert (no database, `gaia_passphrase` unset) keeps `no_log: true`. Ansible replaces the whole failure with the censored text.
- Reproduced (tests/passphrase.yml, no database, no passphrase): `fatal: [localhost]: FAILED! => censored: 'the output has been hidden due to the fact that no_log: true was specified for this result'`. The README troubleshooting entry "The play stops asking for `gaia_passphrase`" promises a message that names the file; for the first run, the commonest case, there is none. P1-P11 never run this case, so the role tests stay green.
- Fix: delete `no_log: true` from that task (the condition reads definedness and length only, and the message holds no value), and add a case P0 (no database, no `gaia_passphrase`) that expects rc != 0 and the text "gaia_passphrase is required on the first run".

### RO-04 [Warning] "Stops early", "before anything is changed", "Nothing was changed" are not true for a real play
- File: deploy/ansible/roles/gaia/tasks/passphrase.yml:12-13,72; deploy/ansible/README.md (item 6 and the troubleshooting entry); apps/docs/content/deployment/ansible.md step 6 ("stops the play with a message that names the file, before anything is changed")
- Defect: passphrase.yml is imported by service.yml, the second to last import in main.yml. By then the play has created the user and directories, downloaded and installed the binary, written the config (`notify: restart gaia`) and generated certificates. The run-role-tests only run passphrase.yml in isolation, so they cannot see this. The fail_msg ends "Nothing was changed."
- Failure scenario: an agent following the guide reads "before anything is changed", assumes a retry starts from a clean host, and hits a half-configured one (new config on disk, queued restart dropped because the play failed before handlers ran). Re-running leaves the template unchanged, so the restart is never notified.
- Fix: either move the "database exists, file missing or empty, no gaia_passphrase" precondition (and the first-run one) into preflight.yml, which runs first with `tags: always` (it needs its own `stat` of the database and file), or reword the three texts to "stops the play before it touches the passphrase file".

### RO-05 [Warning] The if/else-aware guard test can still be fooled (GO-03 only partly closed)
- File: apps/docs/test/ansible-rerun.test.mjs:33-35 (PLAIN_TEST), :56-90 (guardsBeforeWrite)
- Defect, reproduced with a probe that imports `guardsBeforeWrite`:
  1. `if [ -e "~/.gaia/ansible-vars.yml" ]; then ... else { ... } > ~/.gaia/ansible-vars.yml; fi` returns true. `"?` in PLAIN_TEST allows the tilde inside quotes, where the shell does not expand it, so the test names a file that never exists, the else branch always runs and the vars file (with the passphrase) is rewritten on every run, the exact CR-02 failure.
  2. Branch tracking splits every line on `[;\s]+` and treats any bare word `else` or `fi` as syntax. `echo keep or else` in the then-branch flips the branch to else, so a write in the then-branch of a positive test (the file is rewritten only when it exists) returns true. The same holds for a heredoc body line `else`. `done`/`}` and loops are not tracked at all.
- Failure scenario: someone edits the guide block to the quoted form (a common "fix" for paths with spaces); `npm test` stays green and the guard is decorative. The real proof is the Docker chain, which a local `npm test` does not run.
- Fix: in PLAIN_TEST allow quotes only around `$HOME`/`${HOME}`, never around `~`; ignore words inside quotes and heredoc bodies (strip quoted strings and heredocs before tokenising) and fail closed on any `while/for/case/function` line; add a negative fixture for each probe case above. Better: execute the block twice in a temp HOME and compare checksums.

### RO-06 [Warning] `gaia setup` reuses a lone ca.crt and never issues the server or client certificates
- File: apps/gaia/cmd/setup.go:56 (case 1 of checkSetupCA), :391-395
- Defect: `reuse` is true when `ca.crt` exists, with no look at `server.crt` or the client pair (init's `certsOnDisk` does look). After `gaia certs create-ca`, or after an earlier setup run whose server or client step failed (the spinner action stops at the first error), a rerun prints "Certificates already exist, skipping generation" / "✓ Using existing certificates", initialises the database and reports success. The daemon then cannot load `server.crt`.
- Failure scenario: setup run 1 writes the CA, fails writing server.key (disk full); the operator fixes it and reruns: the wizard says all is well; `gaia start` fails on a missing server certificate. The doc comment says "as it always has", so this predates round 2, but round 2 rewrote the function around this decision.
- Fix: when the CA is complete (ca.crt + ca.key) but `server.crt` is missing, issue only the missing server and client certificates from it; when only ca.crt exists, refuse with the "restore ca.key" text used for the key-only case.

### RO-07 [Info] The "hints resolve" test does not cover the new messages in tui/ and internal/grpcclient
- File: apps/gaia/cmd/hints_test.go:223 (`filepath.Glob("*.go")`, package cmd only); tui/update_access_test.go:46; internal/grpcclient/client_test.go:49-81
- Defect: the guard that keeps stale commands out of messages (the `gaia certs renew` class) scans cmd/*.go. Messages in tui/update_access.go:144 and grpcclient/client.go:50-65,158-170 are only checked by substring against themselves. They are correct today (checked by hand).
- Fix: move the command-resolution scan to also read those two files' string literals, or export the messages and resolve them in a cmd test.

### RO-08 [Info] Two remedies still say "run certs create-ca" where create-ca now refuses
- File: apps/gaia/cmd/errors.go:185 (`Generate a new CA: gaia certs create-ca` for any message containing ca.crt/ca.key); apps/gaia/certs/disk.go:116,120 ("Please run 'certs create-ca' first" when either file is unreadable)
- Defect: with one CA file present (the other missing or unreadable) create-ca now refuses with CA_EXISTS, so the hint leads to a second error. No data is at risk.
- Fix: say "restore the missing file from a backup; `gaia certs create-ca` only works where no CA file exists".

### RO-09 [Info] create-ca and generate help text (and the generated reference pages) do not say they now refuse
- File: apps/gaia/cmd/certs.go:109-116,220; apps/docs/content/reference/cli/certs-create-ca.md, certs-generate.md
- Defect: only the `--force` flag row was added. The Long text still reads "Generate a new self-signed root CA..." with no sentence on refusing over an existing CA or on what the flag costs. The reference pages match the Cobra tree for flags (checked: ca-name, client-name, force, server-name) and for clients/secrets Long text.
- Fix: add two sentences to both Long texts; regenerate the pages.

### RO-10 [Info] Config template writes the HMAC key unescaped and the guard accepts characters that break it
- File: deploy/ansible/roles/gaia/templates/gaia-config.yaml.j2:48 (`hmac_key: "{{ gaia_audit_hmac_key }}"`); preflight.yml:19-27
- Defect: a key with `"`, `\` or a newline passes the guard (length and variety only) and produces invalid or altered YAML in a file the daemon reads at boot.
- Fix: render with `{{ gaia_audit_hmac_key | to_json }}` (valid YAML) or reject keys that do not match `^[A-Za-z0-9+/=_-]+$` in the assert.

### RO-11 [Info] `ErrCertificateNotFound` has no caller outside tests
- File: apps/gaia/cmd/errors.go:311-331
- Defect: round 2 added a per-type hint switch to a constructor nothing calls, so the new hint logic never runs; the tests exercise it directly.
- Fix: delete it, or use it in the grpcclient path that builds the same message by hand.

## Prior findings (03-REVIEW-GAPS.md, GO-01..GO-08)

| id | status | evidence |
|---|---|---|
| GO-01 create-server advice without hostname | CLOSED | init.go:552 and :600 now say `gaia certs create-server localhost`; TestHintsResolve validates positional counts of the literals in cmd/*.go; certs.go and TUI use `<hostname>`. Coverage gap for tui/grpcclient is RO-07. |
| GO-02 `-e gaia_audit_enabled=false` splits guard and template | CLOSED | gaia-config.yaml.j2:37 and logrotate.conf.j2:12 use `\| bool`; log_request/log_response `\| bool \| lower`; run-role-tests R1/R3 render with the string "false" and would fail on a revert. |
| GO-03 static guard passes unguarded blocks | PARTLY | if/else-aware reader added (ansible-rerun.test.mjs:56-90) and its fixtures reject write-in-then, closed-before and elif; still fooled by a quoted tilde and by `else`/`fi` words in other lines (RO-05). |
| GO-04 no early failure when DB exists, file missing, no gaia_passphrase; zero-length file kept | CLOSED (with caveats) | passphrase.yml:62-75 asserts (message visible, P6/P8), :114 rewrites a zero-length file (P7). Caveats: the first-run assert is still censored (RO-03) and "early" is not early in a real play (RO-04). |
| GO-05 certsOnDisk treats stat errors as absent; key-only state text | CLOSED | init.go:502-541 returns `certsStateUnreadable` for any non-ENOENT error and separate CAOnly/CAIncomplete states; handleCertificateSetup:300-304 aborts on unreadable. |
| GO-06 HMAC guard accepts trivially weak keys | CLOSED | preflight.yml:23 requires at least 8 distinct characters (G10: 32 zeros, `abcd` x8, 7-char cycle refused). Still a floor, not a strength test; documented in README. |
| GO-07 doc/behaviour mismatch, newline warning | CLOSED | README reworded ("does not replace the contents", owner/mode enforced); passphrase.yml:97-102 accepts the passphrase plus LF or CRLF (P9, P9b). |
| GO-08 role tests leave defended paths untested | PARTLY | Added: stale file before first run (P10), directory and dangling link (P11), GO-04 cases (P6-P8), wiring via --list-tasks with a negative copy (W1), diff:false as data (C1), idempotency (I1). Still missing: owner enforcement (stated in the runner header), the first-run no-passphrase assert (RO-03), and the real service.yml order (RO-04). |

## Checks with no finding

- `| bool` guards: every boolean test in tasks and templates is coerced (grep over roles/gaia; `systemd enabled:` takes a module bool). Config, service, backup, logrotate templates carry no run time (I1 passes; logrotate.conf.j2:7 still prints `ansible_managed`, which is not a timestamp by default).
- HMAC rules and messages interpolate no key; every placeholder in the `vars:` list matches defaults/main.yml:120 and both inventories.
- `diff: false`: the config template task has it (C1). The passphrase `copy` has `no_log: true` only; verified with ansible-core 2.19.2 that `no_log` also suppresses the `--diff` output, so no leak.
- Secrets in errors: new messages hold paths, command names and `%v` of stat errors only.
- Error wrapping: CA_EXISTS errors are returned bare (not re-labelled by wrapError, tested); other new errors use `%w`.
- Known and user-decided, not re-reported: compose/systemd guides still call `gaia certs generate`; `gaia dev` unguarded.

## Not reviewed

None. Frozen harness files are in the other part.
