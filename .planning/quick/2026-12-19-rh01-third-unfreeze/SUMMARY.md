---
task: 2026-12-19-rh01-third-unfreeze
type: quick
subsystem: testing
tags: [harness, postcheck, freeze, unfreeze, selftest, docker, RH-01]
authority: 'user, 2026-12-19, verbatim "3rd unfreeze approved" (a third unfreeze of postcheck.sh "limited to making the admin-name check fail on a config style it can't read")'
scope: finding RH-01 in 03-REVIEW-GAPS-2.md only
completed: 2026-12-19
status: complete
commits:
  fix: bbb05f1
  unfreeze: 82d83a968707ae60aa60e81463094afd99e25ee3
  readme: 0b09e52
postcheck_sha256_before: d0015eda83bde05cab9801a9ff0e97efcdbe40ae2725ede42cfc233ca8541418
postcheck_sha256_after: 7880037d7797cc3ac1d8b834772d1685e4694bfa55c16c12e127763d02278d6d
---

# Quick task: RH-01, the admin-name check fails closed (third unfreeze)

**postcheck.sh now reports the daemon's `tls.admin_common_names` only when it can establish them; every config spelling it cannot read makes `app-identity` FAIL naming the config path. One approved unfreeze (commit 82d83a9), two full real-Docker selftests with byte-identical, fully matching logs.**

## The rule implemented (postcheck.sh `PY_ADMIN_NAMES`, exit status 4 = unreadable)

The reader is a narrow recognizer, not a YAML parser (no YAML library for the grader; PyYAML was used only as a dev-time idea, and the real oracle was yaml.v3 itself, see Verification).

Understood (the only forms that yield a list):
- A single document: an optional leading `---`, then top-level lines that are ALL plain `key:` lines (key = `[A-Za-z_][A-Za-z0-9_.-]*`, colon followed by a space or end of line), indented from column zero; blank and comment lines anywhere; CRLF and lone CR line ends.
- Every value must be complete on its own line: a quoted scalar, flow collection or block-scalar header that does not close/finish on the line fails (this is what stops a multi-line scalar from swallowing or inventing a `tls` key); block-scalar contents are skipped (they are text, not structure).
- At most one top-level `tls` key, with an empty value (comment allowed). Inside it every key at the section's indent is a plain `key:` line; `admin_common_names` appears at most once as either a block list (dashes at the key's indent or deeper, one consistent indent) of plain names `[A-Za-z0-9_][A-Za-z0-9_.@/-]*` (single inner spaces allowed) or simply quoted names (no backslash, no inner quote), or a one-line flow list `[a, "b", 'c']` of such names, or `[]`, or the key with no value (empty list). Inline comments after any of those are fine.
- No top-level `tls` key in that form (empty file, comments only, other sections only, `tls:` nested under another key, `TLS:` in another case, the key text only inside a quoted value or a comment) => the daemon's default, `gaia_client`, applies. This is "provably absent": every top-level line was a plain key line, so no spelling of `tls` can hide.

Fails closed (exit 4, app-identity FAIL): flow-mapping `tls`, JSON documents (one-line or multi-line), quoted or escaped keys (`"tls"`, `'tls'`, `"admin_common_names"`, `"admin_common\x5fnames"`), anchors, aliases, tags, merge keys (`<<`) anywhere, complex keys (`? `), directives, a second document or `...`, an indented root, a top-level sequence or scalar, tabs (anywhere outside comments and block-scalar contents), a second `tls` key, a second `admin_common_names` key, a block scalar or multi-line / nested / trailing-comma flow list as the list, null/`~`/empty items, escapes or anchors/aliases/mappings/continuation lines in items, a plain name outside the allowed characters (apostrophe, non-ASCII), a non-empty `tls` value (`tls: null`, `tls: {}`), a list not at one indent, any quoted scalar or flow collection that does not close on its line anywhere in the file, a BOM, NEL/LS/PS or other control characters, invalid UTF-8.

Reason text (no file content, the path made printable and cut at 200 characters), e.g.:
`cannot read the daemon's admin common names (the tls/admin_common_names section of the config file /cfg/gaia.yaml is in a form the checker cannot read; only plain block-style YAML is understood)`.

A decision I made: a flow list UNDER a block key (`admin_common_names: [a, b]`) is understood exactly (an existing test case requires it to keep passing); everything beyond a simple one-line list fails closed.

Nothing else in postcheck.sh changed: the diff is `PY_ADMIN_NAMES`, its comment block and the three lines of its consumer in `daemon_admin_cns` (exit-status capture, the new reason, and the old copy-failure reason kept for other failures).

## Task 1: tests first, RED, then the fix (commit bbb05f1)

102 new `RH-01` cases in `postcheck-test.sh` (233 -> 335 checks): 51 unit cases that must be unreadable, 1 that must not read a nested key, 5 end-to-end through `run_pc` (reason names the config path and the section, holds none of a marker value placed in the config, verdict FAIL), and the readable and real-config cases.

RED against the unchanged postcheck.sh (`postcheck-test.sh`, 57 of the new cases failed, every other case passed, 0 non-RH-01 failures); the three reproduced spellings:
```
FAIL RH-01: a flow mapping tls is unreadable (fails closed) (status 0, names: gaia_client)
FAIL RH-01: a JSON document is unreadable (fails closed) (status 0, names: gaia_client)
FAIL RH-01: a quoted admin_common_names key is unreadable (fails closed) (status 0, names: gaia_client)
FAIL RH-01: a flow mapping tls (end to end) fails app-identity, naming the config path and the unreadable section (got: ok app-identity)
FAIL RH-01: admin_common_names nested under another tls key reads as gaia_client (status 0, names: fixture-app)
```
(the last also showed the old reader took a key nested under another tls child for the list.) The other 52 RED lines are the remaining adversarial unit cases and the other four end-to-end cases (JSON, quoted key, aliased list, second document), each `(status 0, names: gaia_client)` or `(got: ok app-identity)`.

The real-config cases passed before and after (45 RH-01 oks on the old reader): the shipped `gaia-config.template.yaml`; the config `config.Save` writes (built on the fly with `go build -overlay`, so the tree is untouched; default, with audit backends, with two admin names, with an empty list; this is the writer behind `gaia setup` and the unsafe-mode start, `gaia init` itself writes no config file); the Ansible role's rendered config (the role's own `render-templates.yml`, audit on and off, run under a UTF-8 locale because Ansible refuses `LC_ALL=C`); a config with no tls section; and the golden stack (it has no daemon config file, so no config is read and the default applies). End to end, the template, the writer default and the Ansible render pass `app-identity`, and a writer config naming `fixture-app` fails it as an admin name. The go and ansible-playbook cases print a `skip` line and are not counted when the tool is missing (both ran here).

GREEN after the fix: `POSTCHECK TEST PASS (335 checks)`, 0 FAIL.

Window gates after the commit (runner-test run in the foreground, 2m19s): exactly `FAIL the committed FREEZE matches the frozen files` (`RUNNER TEST FAIL: 1 of 446 checks failed`) and `run.sh --verify-freeze` refusing with `a frozen input changed since FREEZE was written: postcheck.sh`. Nothing else red.

## Verification beyond the committed tests (dev time, scratchpad only)

A differential against the real reader, yaml.v3 as the daemon uses it (`yaml.Unmarshal` into `config.NewDefaultConfig()`, built with an overlay): 84 hand-written adversarial configs, 3600 random mixes of root/child lines and 1500 mostly-sane configs. Zero cases where the recognizer returned a list that differs from the daemon's, and no crash; every accepted file agreed. Everything it refused was either a form the daemon also reads (the point of failing closed) or invalid YAML.

## Task 2: pre-unfreeze selftest (postcheck.sh 7880037d..., FREEZE still d0015eda...)

Fresh `GOWORK=off GOOS=linux GOARCH=arm64 make guide-binary GUIDE_GOOS=linux GUIDE_GOARCH=arm64`; `file`: ELF 64-bit LSB executable, ARM aarch64. `GOWORK=off LC_ALL=C bash harness/core-value/selftest.sh --linux-binary bin/guide/gaia-linux-arm64` ran without refusing in the window. Exit 0, 1611 s:
```
selftest: golden PASS, 10/10 check controls FAIL as expected, 15/15 post controls FAIL as expected in both graders, 2 open-weakness controls reported
check.sh passes: none
escapes both graders: baked-admin-cert
```
Golden passed both graders; every control matched its declared id sets (0 `MISMATCH` lines); `lying-wrapper` caught by both graders on `daemon-runtime`; only `baked-admin-cert` escapes. Docker before/after identical (116-line snapshot of containers, images with ids, networks, volumes, running set).

## Task 3: the single unfreeze (commit 82d83a968707ae60aa60e81463094afd99e25ee3)

One call: `bash harness/core-value/run.sh --verify-freeze --unfreeze-with-user-approval "user approved a third unfreeze of postcheck.sh on 2026-12-19 to fix round-2 review finding RH-01 (the admin-name check must fail on a daemon config style it cannot read), before any real agent run; no other grader change; no reason text was given by the user"` printed `run.sh: unfrozen with the user's approval: postcheck.sh (logged to UNFREEZE.log)` and `freeze ok (unfrozen)`. FREEZE differs from before in the postcheck.sh line only:
```
7880037d7797cc3ac1d8b834772d1685e4694bfa55c16c12e127763d02278d6d  postcheck.sh
```
(PROMPT.md 07af6234..., check.sh 3e379ee7..., the four fixture lines unchanged.) `UNFREEZE.log` has exactly 3 lines (line 3 stamped 2026-12-19T20:30:27Z, the reason text once). Committed FREEZE and UNFREEZE.log alone. After it: `run.sh claude --verify-freeze` prints `freeze ok (frozen)`; `RUNNER TEST PASS (446 checks)`; `POSTCHECK TEST PASS (335 checks)`; `SELFTEST TEST PASS (20 checks)`.

## Task 4: post-unfreeze selftest (committed frozen state)

Same command and binary, exit 0, 1606 s, start digest in the `.sha` file equals FREEZE's postcheck.sh line; the log is byte-identical to the pre-unfreeze run (61 lines, `diff` empty), 0 `MISMATCH`, the fixture literal appears in neither log. Docker snapshot after equals the snapshot before the first selftest (the user's supabase_*_tally and esp32_rs-postgres-1 containers, the tags gaia-hero:local, gaia-guide-systemd:local, gaia-docs:local and all other images, networks and volumes unchanged; nothing of the runs left; no `gaia-st-` image, container, network or volume remains).

Answers requested:
- Helper-image preflight (new in run.sh and selftest.sh): it found the pinned alpine digest locally and both selftests started; it printed nothing and aborted nothing. It did not fire a refusal, so its refusal branch is still only fake-Docker tested.
- Health-check collision: 0 of 24 non-declaring stack checks failed `daemon-runtime` in each selftest (golden plus the 23 controls that do not declare it; a failure there would have printed a MISMATCH or failed golden). Not fixed, not observed.
- Not exercised by the selftests: the new config reader (no control writes a daemon config file and the daemon is not started with `-c`); `postcheck-test.sh` and its real-file cases carry that.

## Task 5: README (commit 0b09e52)

`harness/core-value/README.md` only: the `app-identity` rule now states the fail-closed reading rule and what a person must do for an unusual config (rewrite it in the plain block form `gaia setup` writes); the approvals paragraph says three changes, adds the third approval (the user's words "3rd unfreeze approved", scope RH-01, reason text composed by the orchestrator) and "all three lines"; the recorded selftest is this run, the plan 03-36 run is kept as an earlier run. RH-01 was in no README limit list, so nothing to remove there.

## Deviations from the dispatch

None in scope. Notes: the real-config cases for `gaia init` use `config.Save` (the single writer `gaia setup` and the unsafe-mode start use) because `gaia init` writes no config file. Ansible needs a UTF-8 locale, set only for the render inside the test. Two background tool-limit relocations of long commands; no command was restarted.

## Docker command classes used by me

Read-only: `docker version`, `docker ps -a`/`ps`, `docker images`, `docker network ls`, `docker volume ls` (snapshots, before and after each selftest). Everything else was `selftest.sh`/golden/postcheck itself (project-scoped `gaia-st-*` stacks, the pinned helper image run with `--pull never`, `docker image inspect` preflight). No pull, prune, unscoped rm/stop, `--rmi` or compose down by me.

## Self-Check: PASSED

- postcheck.sh sha256 7880037d... equals FREEZE; check.sh, PROMPT.md, fixture/ unchanged since fa8cda9 (empty diff); STATE.md, ROADMAP.md, CLAUDE.md files, guides, deploy/ untouched.
- Commits bbb05f1, 82d83a9, 0b09e52 are ancestors of HEAD.
