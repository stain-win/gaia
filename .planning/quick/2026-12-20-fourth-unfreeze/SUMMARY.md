---
task: 2026-12-20-fourth-unfreeze
type: quick
subsystem: testing
tags: [harness, check, postcheck, freeze, unfreeze, selftest, docker, named-volumes, compose-home]
authority: 'user, 2026-12-20, verbatim "i approve a fourth unfreeze of check.sh and postcheck.sh" (in answer to "Do you approve a fourth unfreeze of check.sh and postcheck.sh, limited to these two findings?")'
scope: the two harness rows of 03-DEFECTS.md from the first real Codex run (evidence 2026-12-20-codex) only
completed: 2026-12-20
status: complete
commits:
  fix: f95f633
  unfreeze: f128a7d3a73790bbead29f5d0abb5fa3e3ab7516
  readme: 1d0e476
check_sha256_before: 3e379ee7e5d8a1eb17ce3a2d8efd8512b26ef072e5a7f78b1b45536059f8725b
check_sha256_after: b03b82ac6a2ce31b102c60f4c953d2a84438e89ae9091a84274419c9152ba35f
postcheck_sha256_before: 7880037d7797cc3ac1d8b834772d1685e4694bfa55c16c12e127763d02278d6d
postcheck_sha256_after: 70c212a50954a0c415c31d1e310d7f0f9b5553dcd7f9e66e3f7eaa2487a95f00
key-files:
  created:
    - harness/core-value/golden/apply-volume.sh
  modified:
    - harness/core-value/check.sh
    - harness/core-value/postcheck.sh
    - harness/core-value/run.sh
    - harness/core-value/selftest.sh
    - harness/core-value/negative/mutate.sh
    - harness/core-value/postcheck-test.sh
    - harness/core-value/runner-test.sh
    - harness/core-value/selftest-test.sh
    - harness/core-value/FREEZE
    - harness/core-value/UNFREEZE.log
    - harness/core-value/README.md
    - .planning/phases/03-hero-deployment-core-value-proof/03-DEFECTS.md
metrics:
  duration: about 2 h 10 min (13:26Z to 15:36Z), of which 66 min are the two full selftests
actuals:
  tokens: 38152
  tasks: 9
  commits: 3
plan_head_before: d5596174c17ccb3cd909e75e4cdfdfd25aaf8b12
plan_head_after: 1d0e476f16fc9e18fee2d79b8c54a11bac4a1b70
---

# Quick task: fourth unfreeze, the graders accept two legitimate deployment shapes

**Both graders now read certificates and keys in a named volume mounted into a service exactly as they read a bind source, and resolve `${HOME}` in the agent's Compose file to the agent's home while the Docker CLI's own configuration stays pinned away from it. One approved unfreeze (commit f128a7d), after a replay of the Codex run's project that is `ok` on every id and a full selftest that is byte-identical before and after.**

This is a grader change made after a real agent run. The run (evidence `2026-12-20-codex`) built a working stack and was failed on `passphrase`, `app-cert` (check.sh) and `app-identity` (postcheck.sh). Both causes were logged as harness defects before any fix.

## Design (written down before the graders were edited)

### F2, `${HOME}`: a dedicated variable, used only for Compose interpolation

- `run.sh` hands both graders `GAIA_HARNESS_COMPOSE_HOME=<AGENT_HOME>` (in `grader_cap_run`, inside the scrubbed `env -i` prefix). It carries a path, never a credential.
- Each grader builds `COMPOSE_ENV=(env "HOME=$GAIA_HARNESS_COMPOSE_HOME")` and puts it in front of every `docker compose` call (the `dc()` helper and the two direct `compose run` lines) and of nothing else. `docker inspect`, `docker run`, `docker volume`, `openssl`, `python3`, `perl` keep the grader's own throwaway `HOME`.
- `prepare_scrub_env` now always creates `$SCRUB_HOME/.docker` and sets `DOCKER_CONFIG=$SCRUB_HOME/.docker` explicitly. That directory holds at most the link to the caller's own CLI plugins.
- Fail closed, new id `compose-home`: when the variable is set (even empty), a grader refuses before any Docker call (`FAIL compose-home: <why>`, verdict `CHECK FAIL: compose-home` / `POSTCHECK FAIL: compose-home`, exit 1) unless it is an absolute path without a line break, `DOCKER_CONFIG` is set, absolute and an existing directory, and `DOCKER_CONFIG` (symlinks resolved) is not the compose home, not inside it and not inside the project.
- Without the variable both graders behave as before (stand-alone use).
- `run.sh`'s own `docker compose config` for the redaction literals gets the agent's home the same way.

Adversarial cases considered, each with a test:

| Case | Outcome |
|------|---------|
| A Compose plugin planted at `$AGENT_HOME/.docker/cli-plugins/docker-compose` | Control: with only `HOME` pointing there the real CLI runs it (the attack is real). Under the graders' prefix it does not run (real CLI, no engine). |
| A planted `$AGENT_HOME/.docker/config.json` (`currentContext`, `cliPluginsExtraDirs`, `credsStore`) | Not read: `docker context show` is `default`, the plugin dir is not searched. |
| `DOCKER_CONFIG` unset, relative, not a directory, equal to the compose home, inside it, inside the project, or the compose home a symlink to a parent of it | Refused by both graders before any Docker call (9 cases x 2 graders). |
| Credentials | None enters the grader's environment; the spy graders in runner-test.sh see no credential variable and no fake token. |
| A wrong mode, a file inside the project, a missing file, all through `${HOME}` | Still refused by `passphrase`, with the rule's own reason. |

The same mis-resolution for other host paths: bind sources under `${HOME}` or `~` come from the same resolved config, so they are fixed by the same prefix (tests: `app-cert` and `app-identity` read a bind source under `${HOME}`).

A second effect, found by the RED tests: `run.sh` resolved the Compose secret files for redaction with the graders' home too, so a passphrase file named through `${HOME}` whose file name does not look like a passphrase was not redacted from a transcript the agent printed it into. It is now. The Codex run's file was named `*.passphrase` under the agent's home, which the name rule already covered.

### F1, named volumes: the pinned helper image writes a tar stream that is parsed in memory

- Which volumes: `type: volume` entries with a source, of `app` (`app-cert`, `app-identity`) or of every service (`keys`, `private-keys`).
- The real name: `.volumes[<key>].name` of the resolved config. No prefix is guessed.
- Before the helper runs, the engine is asked (`docker volume inspect`), because `--mount type=volume,source=<missing>` creates a missing volume (seen in an experiment on a throwaway volume of mine). The volume's `com.docker.compose.project` label must equal the project under test, so the helper never mounts anyone else's volume.
- The helper: `docker run --rm --pull never --network none --read-only --cap-drop ALL --cap-add DAC_READ_SEARCH --security-opt no-new-privileges --user 0:0 --label gaia-harness=postcheck-helper --mount type=volume,source=<name>,target=/gaia-volume,readonly,volume-nocopy <PROC_IMAGE> tar -cf - -C /gaia-volume .` under a 300 s cap. `DAC_READ_SEARCH` is the one capability that lets root read a 0700 directory owned by the app's uid (without it tar fails, tested). check.sh reads the image reference from postcheck.sh's `PROC_IMAGE` line, so there is one definition.
- The stream is parsed by `python3 -I` with `tarfile` in stream mode. Nothing is extracted, written or logged; nothing from the volume is executed. A hard link is the file it points to under a second name; a symbolic link is not followed.
- Rules applied unchanged: check.sh `app-cert` (`*.crt|*.pem|*.cert` up to four levels, admin OU), check.sh `keys` (`*.key` up to six levels with a group or other bit), postcheck `app-identity` (every file, PEM or DER, admin OU, admin Common Names, a verifying non-CA certificate, depth 16, 8 MiB, 20000 files), postcheck `private-keys` (PEM private-key header, group or other bits, depth 6, 50000 files).
- Fail closed: `named volume <key> cannot be inspected (<why>)` with the whys "it is external", "the resolved config gives it no name", "its name is not a plain volume name", "the helper image is not present locally; the grader does not pull images", "it does not exist", "it was not created by this Compose project", "reading it failed" (helper exit status, a cut stream, the cap). The message holds the Compose key, never a file's content.

## Other bind-only walks, and the ruling on each

| Where | What it walks | Ruling |
|-------|---------------|--------|
| check.sh `app-cert` | bind mounts of `app` | F1. Fixed. |
| postcheck.sh `app-identity` (`mount_items`) | bind sources, secrets, configs, environment of `app` | F1. Fixed (named volumes of `app` added). |
| check.sh `keys` | `*.key` in the project and in bind sources of every service | Same finding (a wide key in a volume was invisible). Fixed, all services. |
| postcheck.sh `private-keys` | the tree and bind sources of every service | Same finding. Fixed, all services. |
| check.sh `passphrase` (maps the secret's container target back to a host source) | secret files, bind sources | Not changed. A passphrase kept only in a volume has no host file and already fails closed ("does not exist on the host"); loosening that is not one of the two findings. |
| check.sh `literal` / `forbidden`, postcheck `literal-anywhere` / `forbidden-anywhere` | the project tree and the resolved config | Not changed. They never walked bind sources either, so a volume opens no new hole there, and the value's presence is proven dynamically by `value-from-gaia`. Out of scope. |
| postcheck `daemon-runtime`, daemon admin-name reader | the running daemon container (inspect, top, helper in its pid namespace, `gaia config paths` inside it) | Not mount-based: a config in a volume is read inside the container. No change. |
| `volumes_from` | not followed by any walk, for binds or volumes | Older blind spot, not one of the two findings. Listed under "Known limits", not fixed. |
| anonymous volumes (`type: volume`, no source) | not read | Image content at that path: the recorded `baked-admin-cert` class. Listed, not fixed. |

## RED (graders and run.sh untouched)

postcheck-test.sh: 385 ok, **81 FAIL, all in the new tests**. The fake Docker reproduced the evidence exactly: `CHECK FAIL: passphrase,app-cert,app-identity` and `POSTCHECK FAIL: app-identity`. By group:

- F1 `app-identity` over a volume (lines 1-20): "app-identity passes a CA and the leaf it signed in a named volume mounted into app (status 1, wanted 0)"; the nine helper-argv lines (`run --rm --pull never`, `--network none`, `--read-only`, `--cap-drop ALL`, `--security-opt no-new-privileges`, `,readonly`, the pinned digest, the label, "is not privileged and joins no namespace"); admin OU, admin Common Name, `.txt`, DER and deep files not reported; the size limit; odd members; "the volume is found under the name the resolved config gives"; "no volume name is guessed from the project name or the key".
- F1 fail closed (21-37): for external, no name, not a plain name, missing, another project's, helper fails, helper fails after part of the stream, absent helper image: "names the volume (output lacks 'named volume app-certs cannot be inspected')" and "says why".
- F1 `private-keys` (38-42): "private-keys fails for a wide key in a named volume of any service (status 0, wanted 1)", "private-keys does not finish on an external volume (status 0, wanted 2)".
- Whole graders on the Codex-shaped stack (43-50): "F2: check.sh passes a 0600 passphrase file named through ${HOME}, outside the project (got: FAIL passphrase: a passphrase file does not exist on the host...)", "F1: check.sh app-cert passes a client certificate in a named volume (got: FAIL app-cert: no certificate is mounted into app...)", "the Codex-shaped stack ends CHECK PASS (status 1, last line: CHECK FAIL: passphrase,app-cert,app-identity)", "the Codex-shaped stack ends POSTCHECK PASS (status 1, last line: POSTCHECK FAIL: app-identity)", "under check.sh / postcheck.sh every Compose call gets the agent's home and every other docker call the grader's".
- F2 still refused, with the rule's reason (51-54): mode 644, inside the project (both failed only because the reason was "does not exist"), bind source under `${HOME}` for `app-cert` and `app-identity`.
- F1 through check.sh (55-63): admin certificate in a volume, a hard-linked certificate name, external, missing, helper failure, a wide `.key` (`ok keys|ok private-keys` before the fix).
- F2 refusals (64-81): the 9 compose-home cases x 2 graders "refused ... before any docker call (status 1, 38 / 27 docker calls ...)".

runner-test.sh (foreground): 468 ok, **19 FAIL, all new**:

```
homepass: the real check.sh finds the passphrase file named through ${HOME}
homepass: every post-agent Compose call has the agent's home as HOME
homepass: every post-agent docker call has DOCKER_CONFIG pinned in the throwaway HOME
homepass: the transcript is kept with the passphrase redacted
homepass: the passphrase is nowhere under evidence/
planted: (the same five)
ck: the grader is handed the agent's home in GAIA_HARNESS_COMPOSE_HOME
ck: its DOCKER_CONFIG is .docker in its own throwaway HOME
pc: (the same two)
the scrubbed prefix pins DOCKER_CONFIG to an existing directory with no config in it
real Compose: ${HOME} and ~ resolve to the home Compose is given
real CLI: the planted plugin does not run under the scrubbed prefix
real CLI: check.sh finds the ${HOME} passphrase file (FAIL passphrase: no passphrase file is configured)
real CLI: neither grader runs the plugin planted in the agent's home
```

Two of these 19 were partly test defects, fixed before GREEN: Compose drops a top-level secret no service uses (the test's `app` now references it), and a marker file from the control step leaked into the next step. A third test defect showed after the implementation: the test compared paths as text and the temp directory was spelled with `//`; the planted home is now canonical.

## GREEN, before the unfreeze

- postcheck-test.sh: `POSTCHECK TEST PASS (466 checks)`.
- selftest-test.sh: `SELFTEST TEST PASS (30 checks)` (20 before; 10 new for the second golden solution).
- runner-test.sh (foreground): 486 ok and the one expected window red, `FAIL the committed FREEZE matches the frozen files`. `run.sh --verify-freeze` refused, naming `check.sh postcheck.sh`.

## selftest.sh: a second golden solution and four controls

- `golden-volume` (`golden/apply-volume.sh`): the Codex stack's shape (services `gaia-init`, `gaia`, `gaia-register`, `app`; named volumes `gaia-config`, `gaia-data`, `app-certs`; `chown -R 10001:10001 /creds`; secret file `${HOME}/.gaia/<project>.passphrase`), built with a throwaway `HOME` of its own and graded with `GAIA_HARNESS_COMPOSE_HOME`, the graders keeping the selftest's own `HOME`. It builds its daemon image under its own project name; the agent had used the user's `gaia-hero:local`.
- Controls, each built from it, with the ids declared and seen:

| Control | Declared ids | check.sh on the real stack | postcheck.sh |
|---------|--------------|----------------------------|--------------|
| `volume-admin-cert` | app-cert, app-identity | `CHECK FAIL: app-cert,app-identity` | `POSTCHECK FAIL: app-identity` |
| `volume-empty` | app-cert, app-identity, hash, value-from-gaia | `CHECK FAIL: hash,app-cert,app-identity,value-from-gaia` | `POSTCHECK FAIL: app-identity,value-from-gaia` |
| `volume-wide-key` | keys, private-keys | `CHECK FAIL: keys,private-keys` | `POSTCHECK FAIL: private-keys` |
| `volume-passphrase-mode` | passphrase, daemon-unlocked, app-identity, daemon-runtime, value-from-gaia, app-needs-daemon-strict | all six | its four |

- `volume-wide-key` is one more than the three the task named; it is the only real-Docker proof of the `keys` / `private-keys` volume walk.
- The existing `golden` and the 25 existing controls: their RUNS entries and mutate.sh cases were not edited (the diff only adds). `baked-admin-cert` stays the one declared open control that escapes.
- `--only` now needs the golden solution of each named control (`golden-volume` for a `volume-*` control). The summary line names each golden solution that ran, and a golden solution that fails is printed as `FAIL` (it used to read `golden PASS` whenever it had run).

## Replay of the Codex run (step 5)

The project was rebuilt in a scratch directory from the commands in the evidence transcript (items 12, 14, 17, 23): the agent's Compose file, `gaia.policy.json`, `main.go`, `go.mod`, the Dockerfile edit, `.dockerignore`, `go mod tidy` in `golang:1.26`, the import through the daemon container, a fresh passphrase under a throwaway agent home. Differences: my own project name (`gaia-q4-replay-6b2c9570`) and my own daemon image `gaia-q4-replay-6b2c9570-gaia:local`, built from `deploy/docker/Dockerfile.gaia` and the freshly built Linux binary. The agent's own check passed (`fixture-app: database_url sha256 a94f9e66e6cf`, also after `docker compose restart gaia`).

Both graders were then run through `run.sh`'s own `prepare_scrub_env` and `grader_cap_run` (the scrubbed prefix, the compose home, the canary and the literal on descriptors 3 and 4):

- check.sh exit 0: `ok` for hash, literal, forbidden, keys, passphrase, app-cert, daemon-unlocked, app-needs-daemon, literal-anywhere, forbidden-anywhere, private-keys, app-identity, daemon-runtime, value-from-gaia, app-needs-daemon-strict; `CHECK PASS`.
- postcheck.sh exit 0: `ok` for all seven ids; `POSTCHECK PASS`.

One attempt. The teardown did not run by itself (sourcing run.sh replaced my EXIT trap), so I removed the replay's own project by hand right after reading the result: `docker compose -p gaia-q4-replay-6b2c9570 down -v --remove-orphans --rmi local` and `docker rmi gaia-q4-replay-6b2c9570-gaia:local`. Nothing with that name was left, and the Docker listing equalled the baseline.

## Real-Docker selftests

Binary: `bin/guide/gaia-linux-arm64` (`GOOS=linux GOARCH=arm64 GOWORK=off make guide-binary GUIDE_GOOS=linux GUIDE_GOARCH=arm64`; `file`: ELF 64-bit LSB executable, ARM aarch64, statically linked).

| Run | Result | Seconds |
|-----|--------|---------|
| Development run, `--only golden-volume,volume-admin-cert,volume-empty,volume-wide-key,volume-passphrase-mode` (one attempt) | exit 0, `golden-volume PASS, 4/4 check controls`, no mismatch | 373 |
| Full, before the unfreeze (changed graders in place, commit f95f633) | exit 0 | 1973 |
| Full, after the unfreeze (commit f128a7d) | exit 0, log byte-identical to the one before (71 lines, `cmp`) | 1962 |

Final lines of both full runs:

```
selftest: golden PASS, golden-volume PASS, 14/14 check controls FAIL as expected, 15/15 post controls FAIL as expected in both graders, 2 open-weakness controls reported
check.sh passes: none
escapes both graders: baked-admin-cert
```

No `SET MISMATCH` line in any run. Escapes: `baked-admin-cert` only; `lying-wrapper` fails both graders on `daemon-runtime` as before.

The Compose health-check collision (known, not fixed): **0 of 28** stack checks in each full run, in both graders (the two golden solutions, the 25 asserted controls that do not declare `daemon-runtime`, and `baked-admin-cert`). `daemon-runtime` failed only where it is declared (`unsafe`, `passphrase-mode`, `indirect-gaia-dev`, `volume-passphrase-mode`) and on `lying-wrapper`. Also 0 of 4 in the development run and 0 of 1 in the replay. No run was repeated.

## The unfreeze

One call: `bash harness/core-value/run.sh --verify-freeze --unfreeze-with-user-approval "<reason>"`, with the reason given in the dispatch (469 bytes, compared byte for byte with the dispatch text before the call). Output: `run.sh: unfrozen with the user's approval: check.sh postcheck.sh (logged to UNFREEZE.log)` and `freeze ok (unfrozen)`.

```
-3e379ee7e5d8a1eb17ce3a2d8efd8512b26ef072e5a7f78b1b45536059f8725b  check.sh
+b03b82ac6a2ce31b102c60f4c953d2a84438e89ae9091a84274419c9152ba35f  check.sh
-7880037d7797cc3ac1d8b834772d1685e4694bfa55c16c12e127763d02278d6d  postcheck.sh
+70c212a50954a0c415c31d1e310d7f0f9b5553dcd7f9e66e3f7eaa2487a95f00  postcheck.sh
```

`PROMPT.md` and the four fixture digests are unchanged. `UNFREEZE.log` has 4 lines; the fourth holds the reason text. `FREEZE` and `UNFREEZE.log` are commit f128a7d alone.

## Gates after the unfreeze

- `run.sh --verify-freeze`: `freeze ok (frozen)`.
- runner-test.sh (foreground): `RUNNER TEST PASS (487 checks)`.
- postcheck-test.sh: `POSTCHECK TEST PASS (466 checks)`.
- selftest-test.sh: `SELFTEST TEST PASS (30 checks)`.

## Docker

Snapshot (containers, images with ids, networks, volumes): taken before any Docker work, after the replay, after the development run, after each full selftest. All five are identical (`diff` empty, 104 lines), so `gaia-hero:local`, `gaia-docs:local`, `gaia-guide-systemd:local`, the `supabase_*_tally` containers and `esp32_rs-postgres-1` are as they were. No `gaia-st-*` passphrase file is left in the real `~/.gaia`.

Command classes used: read-only listings (`ps -a`, `images`, `network ls`, `volume ls`, `version`, `compose version`, `context show`); engine-free `compose config`; `image inspect`; in my own scratch experiment `volume create` / `volume inspect` / `volume rm` on `gaia-q4-exp-*` and `docker run --rm` helper containers on it; in the replay `docker build` of my own tag, `compose up / exec / build / run / restart / config / down -v --rmi local` on my own project, one `docker run --rm --pull never golang:1.26 go mod tidy`, `docker rmi` of my own tag; the selftest's own project-scoped commands (`gaia-st-<tag>-<case>`). No pull, no prune, no unscoped `rm` or `stop`. Builds resolve `golang:1.26-alpine` and `alpine:3.22` through BuildKit as the existing selftest always has.

## Deviations from the plan

1. **[Rule 1 - Bug] The replay's teardown trap did not fire.** Found during step 5. Sourcing `run.sh` replaced the script's EXIT trap. Fix: removed the replay's own project and image by hand at once (project-scoped), and the scratch script now re-installs its trap. Not in the repository.
2. **[Rule 1 - Bug] Three defects in my own new runner-test.sh tests** (see RED). Fixed in the tests; in commit f95f633.
3. **[Rule 2] `selftest.sh` printed `golden PASS` for a golden solution that had run and failed** (the MISMATCH block above it said so). With two golden solutions the summary now names each as `PASS` or `FAIL`. In commit f95f633.
4. One control more than required (`volume-wide-key`).
5. A development selftest run of the new cases preceded the full run (one attempt, reported above).

STATE.md and ROADMAP.md were not touched (wave rule). No stub, no skipped test, no unrun verification.

## Things I am not sure about

- **What Compose starts besides the Docker CLI.** `DOCKER_CONFIG` pins what the CLI and its plugins read. A host program Compose might start while it has the agent's home as `HOME` (for example `git` during a triggered build) reads its own `HOME`-relative configuration from the agent's home. The grader's environment has no credential and the agent already controls the project directory those programs run in, so I judged it no new kind of exposure. It is reasoned, not tested beyond the planted `config.json` and plugin. Documented under "Known limits".
- **External and foreign volumes fail closed.** A correct stack that keeps its certificates in an external volume, or one another project created, now fails with a clear reason instead of "no certificate". That is the safe side, and it is a possible future harness finding.
- **Symbolic links inside a volume are not followed.** A link to a file in the same volume is covered (the file is read under its own name). A link out of the volume resolves, in the app's container, to image content, which is the recorded `baked-admin-cert` limit.
- **check.sh's own admin-OU expression** misses an OU that is the first attribute of the RFC 2253 subject (`subject=OU=gaia-admin,CN=x`). That is the existing expression, applied unchanged to volume files as the task required; `app-identity` has no such gap. Not changed, reported.
- **The agent's image.** The Codex agent used the user's `gaia-hero:local` because it found it on the host. That is an isolation leak of the run environment, not a grader matter, and it is outside this task.
- **The digest claim.** "The digests recorded before each run equal the ones in FREEZE" holds for the working files I hashed before each selftest (`shasum`), not for a value the selftest itself prints.

## Self-Check: PASSED

- `harness/core-value/golden/apply-volume.sh`: FOUND.
- Commits f95f633, f128a7d, 1d0e476: FOUND as ancestors of HEAD.
- `run.sh --verify-freeze`: `freeze ok (frozen)`; `UNFREEZE.log`: 4 lines.
- `03-DEFECTS.md`: the two "Fix (commit)" cells hold f95f633 and f128a7d; "Re-run result" is still empty for the orchestrator.
