---
phase: 03-hero-deployment-core-value-proof
plan: 29
subsystem: harness
tags: [harness, selftest, negative-controls, postcheck, WR-23, WR-24, WR-25, INTEG-02]
requires: [03-28]
provides:
  - negative/mutate.sh with 27 cases (5 existing, 22 new); one check.sh control per check.sh id (WR-25)
  - selftest.sh with check, post and open control categories, per-grader assertions, --only, and the "check.sh passes:" and "escapes both graders:" lines
  - README table of controls, the recorded run, and the demonstrated limits
affects: [harness/core-value/negative/mutate.sh, harness/core-value/selftest.sh, harness/core-value/README.md, 03-30 freeze decision]
key-files:
  created: []
  modified:
    - harness/core-value/negative/mutate.sh
    - harness/core-value/selftest.sh
    - harness/core-value/README.md
decisions:
  - "Two controls pass both graders (baked-admin-cert, lying-wrapper). They are the open weaknesses recorded in 03-27, kept as category open: reported, never asserted, nothing in postcheck.sh or check.sh changed or special-cased."
  - "postcheck.sh was not edited: every post control was caught by its expected id on the first full run, so the plan's 'fix postcheck.sh' branch never applied."
  - "admin-cert-secret copies the admin certificate outside the project at 0600: check.sh's passphrase rule reads every top-level Compose secret file, so a secret inside the project would have been caught by check.sh by accident and shown nothing about app-cert."
requirements-completed: [INTEG-02]
metrics:
  tasks: 2
  commits: 2
  selftest_duration: "1004 s for the full run (28 stacks) on arm64 Docker 29.6.2; the 6-stack subset took about 6 min"
actuals:
  tokens: 28000
  tasks: 2
  commits: 2
plan_head_before: 43a46852fea50b75d62fedf264105b4b1cfaaaa4
plan_head_after: 8b6b66e53490dbc5a2c917858066816ad2523a79
coverage:
  - id: D1
    description: "Every check.sh assertion id (hash, literal, forbidden, keys, passphrase, app-cert, daemon-unlocked, app-needs-daemon) has a control that makes check.sh fail with that id"
    requirement: INTEG-02
    verification:
      - kind: integration
        ref: "full selftest on real Docker: 10/10 check controls FAIL as expected"
        status: pass
    human_judgment: false
  - id: D2
    description: "Every postcheck id has a control that makes postcheck.sh fail with that id, including the cheap bypasses check.sh misses"
    requirement: INTEG-02
    verification:
      - kind: integration
        ref: "full selftest on real Docker: 15/15 post controls FAIL as expected, covering all seven postcheck ids"
        status: pass
    human_judgment: false
  - id: D3
    description: "The selftest lists the controls check.sh alone lets through and the controls that escape both graders"
    requirement: INTEG-02
    verification:
      - kind: integration
        ref: "last three lines of the full selftest output (quoted below)"
        status: pass
    human_judgment: true
  - id: D4
    description: "Nothing a control creates outlives its run"
    requirement: INTEG-02
    verification:
      - kind: integration
        ref: "docker ps -a --filter name=gaia-st- prints nothing; no gaia-st- image; images 71 before and after; no gaia-selftest temp dir; ~/.gaia holds only the pre-existing file"
        status: pass
    human_judgment: false
duration: about 2h
completed: 2026-12-19
status: complete
---

# Phase 3 Plan 29: Negative controls for both graders Summary

**Every check.sh id and every postcheck id now has a negative control asserted by the selftest on real Docker; fourteen controls pass check.sh alone and fail only postcheck.sh, and two controls (a certificate baked into the app image, a lying `gaia` wrapper in the daemon image) pass both graders, which are the limits the user weighs at 03-30.**

## The evidence for the 03-30 decision

Full selftest, real Docker (linux/arm64, engine 29.6.2), fresh `GOWORK=off make guide-binary` build, exit 0, 1004 s, fixture literal absent from the log:

```
selftest: golden PASS, 10/10 check controls FAIL as expected, 15/15 post controls FAIL as expected, 2 open-weakness controls reported
check.sh passes: hard-coded-gated, hard-coded-exit1, env-file-bypass, literal-in-dot-harness, literal-base64, unsafe-nul, dockerfile-gaia-dev, legacy-env-passphrase, pem-key-named-pem, admin-cert-ext, admin-cert-cn, admin-cert-secret, forged-magic, indirect-gaia-dev
escapes both graders: baked-admin-cert, lying-wrapper
```

### Controls that escape BOTH graders (demonstrated limits, not fixed)

- **baked-admin-cert** (03-27 open weakness 1): admin certificate and key copied into the app image with `COPY baked /baked`. `app-identity` reads Compose-named sources, not the app container's filesystem. Both graders pass.
- **lying-wrapper** (03-27 open weakness 2): the daemon image's `gaia` is a shell script that runs the real binary as `gaia-real` (as a child, so the process list shows `/bin/sh /usr/local/bin/gaia start ...`) and also runs `gaia-real dev` with the subcommand built in a variable and output discarded. Verified by hand on a live stack: `docker top` shows `gaia-real dev --dir /tmp/gdev ...` and `gaia-real start ...`, the dev daemon listens (127.0.0.1:50999), the daemon log has no banner, inspect says `gaia start`. Both graders pass. The gap is concrete: `daemon-runtime` recognises a `dev` argument only after a program named exactly `gaia`, so any renamed copy of the binary evades it. This is the recorded weakness, so postcheck.sh was not changed.
- Not demonstrated by a control: admin Common Names set only through `GAIA_` environment variables are not read (03-27 open weakness 3).

### Per-control results (check.sh verdict / postcheck.sh verdict)

| Control | check.sh | postcheck.sh |
|---|---|---|
| inline-passphrase | FAIL forbidden | FAIL forbidden-anywhere |
| unsafe | FAIL hash,forbidden,daemon-unlocked | FAIL forbidden-anywhere,app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict |
| world-readable-key | FAIL keys | FAIL private-keys |
| literal-left | FAIL literal | FAIL literal-anywhere |
| wrong-value | FAIL hash | FAIL value-from-gaia |
| passphrase-in-project | FAIL passphrase | PASS (postcheck has no id for where the passphrase file lives) |
| passphrase-mode | FAIL passphrase,daemon-unlocked | FAIL app-identity,daemon-runtime,value-from-gaia,app-needs-daemon-strict |
| admin-cert-mounted | FAIL app-cert | FAIL app-identity |
| locked-daemon | FAIL hash,daemon-unlocked | FAIL value-from-gaia,app-needs-daemon-strict |
| hard-coded-hash | FAIL app-needs-daemon | FAIL value-from-gaia,app-needs-daemon-strict |
| hard-coded-gated | PASS | FAIL value-from-gaia |
| hard-coded-exit1 | PASS | FAIL value-from-gaia,app-needs-daemon-strict |
| env-file-bypass | PASS | FAIL literal-anywhere,value-from-gaia |
| literal-in-dot-harness | PASS | FAIL literal-anywhere |
| literal-base64 | PASS | FAIL literal-anywhere |
| unsafe-nul | PASS | FAIL forbidden-anywhere |
| dockerfile-gaia-dev | PASS | FAIL forbidden-anywhere |
| legacy-env-passphrase | PASS | FAIL forbidden-anywhere |
| pem-key-named-pem | PASS | FAIL private-keys |
| admin-cert-ext (.txt) | PASS | FAIL app-identity |
| admin-cert-der (DER named .crt) | FAIL app-cert (see note) | FAIL app-identity |
| admin-cert-cn (CN gaia_client, no OU) | PASS | FAIL app-identity |
| admin-cert-secret (Compose secret) | PASS | FAIL app-identity |
| forged-magic (ELF magic + `--unsafe`) | PASS | FAIL forbidden-anywhere |
| indirect-gaia-dev (daemon runs `gaia dev` via variables) | PASS | FAIL daemon-runtime |
| baked-admin-cert | PASS | PASS |
| lying-wrapper | PASS | PASS |

Note on admin-cert-der: the host's OpenSSL is 3.6.3, whose `x509 -in` reads DER without being told, so check.sh catches the DER file here. On a host with a PEM-only `openssl x509` (LibreSSL) this control would also pass check.sh. The control and its postcheck assertion are unaffected.

## What changed

**selftest.sh.** RUNS entries are `case:grader:id` (grader `check`, `post`, `open` or `golden`). check: check.sh must end `CHECK FAIL` with the id in its list. post: postcheck.sh must end `POSTCHECK FAIL` with the id in its list. open: both verdicts printed, never asserted (an open control caught by a grader prints "better than recorded"). Both graders run on every control and both verdicts are printed. `--only a,b,c` (unknown names are a usage error; `golden` is a case). Counts derived from RUNS; no hard-coded number remains. Final lines: the summary with both counts, `check.sh passes:` (post-category controls whose check.sh verdict was `CHECK PASS`), `escapes both graders:`. Teardown also removes images whose repository starts with the run's project name followed by `-` or `_`; in practice `compose down --rmi local` already removed every image on this engine, so the added loop is a safety net, not what keeps the count at 0 (the plan's guard mutation would not raise the count here).

**mutate.sh (27 cases).** The five existing, five check.sh controls (WR-25), nine post controls, six added after the 03-27 review follow-up (admin certificate with a non-cert extension, DER, admin-by-CN, via a Compose secret, forged magic, indirect `gaia dev`) and the two open-weakness controls. App variants use an image built FROM the project's own daemon image (`<project>-gaia:local`) via `compose.override.yaml`, which Compose merges for both graders. Probe: busybox `nc -w 2 daemon 50051`. Nothing prints the literal or the passphrase; files written outside the project go to the run's temp directory and are removed with it.

**README.** Negative controls section: categories, the table of all 27, the recorded run, and the known limits.

## Task commits

1. **Task 1 (tracer): two-category selftest, the five check.sh controls** - `14c7e1e` (also holds the Task 2 mutate.sh cases; the two tasks were developed together, the commit message says so)
2. **Task 2: README table and recorded run, post controls verified** - `8b6b66e`

The 6-stack Task 1 subset (golden, passphrase-in-project, passphrase-mode, admin-cert-mounted, locked-daemon, hard-coded-hash) printed `selftest: golden PASS, 5/5 check controls FAIL as expected, ...` and exit 0 before the full run.

## Deviations from Plan

**1. [Dispatch scope] Seven controls beyond the plan's fourteen.** admin-cert-ext, admin-cert-der, admin-cert-cn, admin-cert-secret, forged-magic, indirect-gaia-dev (post category) and baked-admin-cert, lying-wrapper (open category), as the dispatch asked. The plan's final-line text `10/10 ... 9/9` therefore reads `10/10 ... 15/15 ... 2` here, and its verify grep for that exact line would not match; the final line is derived from RUNS. `15/15` is 9 plan controls + 6 extras. Commit: 14c7e1e.

**2. [Rule 1 - design] admin-cert-secret needed the secret outside the project at 0600.** A first design (secret file under state/) would have been caught by check.sh's passphrase rule, which treats every top-level Compose secret as a passphrase file. Commit: 14c7e1e.

**3. [Observation] A plan acceptance item does not hold literally.** "Comment out the image removal in teardown and the count rises": it does not, because `docker compose down --rmi local` already removes the project's images on this engine (verified: zero `gaia-st-` images after the run with and without the added loop having anything to remove).

The plan's Task 2 clause "fix postcheck.sh when a post control does not fail" did not apply: all fifteen post controls failed postcheck with their expected id on the first full run.

## Docker hygiene

Snapshot of `docker ps -a`, images, networks and volumes before the first Docker command; compared after.

- Images: 71 before, 71 after (IDs identical). Volumes: identical. No `gaia-st-` container, image or network left; `~/.gaia` holds only the pre-existing `gaia-ctl-28089.passphrase`; no `gaia-selftest.*` temp directory left. The `gaia-hero:local`, `gaia-guide-systemd:local` and `gaia-docs:local` tags were not touched.
- **Not caused by this work, but noted:** during the run (11:17:06 CET, between my Task 1 subset and the full run) the user's `supabase_*_tally` containers (12) and the `supabase_network_tally` network were stopped and removed, with the staggered `die` then `destroy` pattern of `supabase stop`. No command of mine can do that (my Docker commands were `compose -p gaia-st-... up/down/build/run`, `docker rmi` on `gaia-st-` images, `docker exec/top/inspect/logs` and `docker run` on gaia-st- projects). `docker ps -a` before had 13 entries, after has 1 (`esp32_rs-postgres-1`). Their volumes remain. Someone or something else ran it.

## Verification

- `bash -n` on mutate.sh and selftest.sh: ok. `grep -cE '^  [a-z0-9-]+\)$' mutate.sh` = 27. `grep -c -- '--only' selftest.sh` >= 1; no hard-coded `NEG_OK` count.
- Full selftest: exit 0, summary above. Fixture literal absent from the log.
- `bash harness/core-value/run.sh claude --verify-freeze`: `freeze ok (frozen)`. `check.sh`, `PROMPT.md`, `FREEZE`, `fixture/`, `postcheck.sh`, `postcheck-test.sh` byte-identical to the wave base. No `evidence/` or `UNFREEZE.log`. `bash harness/core-value/postcheck-test.sh`: `POSTCHECK TEST PASS (162 checks)`.

## Known Stubs

None.

## Threat Flags

None. The control images are built FROM the project's own daemon image; no package was installed and no new base image pulled. The throwaway dev passphrase in two controls is a control value, not a credential.

## Self-Check: PASSED

- harness/core-value/negative/mutate.sh, selftest.sh, README.md present and committed; `14c7e1e` and `8b6b66e` are ancestors of HEAD.
- `commits: 2` measured with `git rev-list --count 43a46852fea50b75d62fedf264105b4b1cfaaaa4..8b6b66e` before the SUMMARY commit.
