---
phase: 03-hero-deployment-core-value-proof
reviewed: 2026-12-18T23:01:19Z
depth: standard
files_reviewed: 102
files_reviewed_list:
  - .claude/skills/consuming-gaia-secrets/SKILL.md
  - .github/workflows/ci.yml
  - .gitignore
  - apps/docs/app/layout.jsx
  - apps/docs/content/_meta.js
  - apps/docs/content/concepts.md
  - apps/docs/content/deployment/_meta.js
  - apps/docs/content/deployment/ansible.md
  - apps/docs/content/deployment/docker-compose.md
  - apps/docs/content/deployment/index.md
  - apps/docs/content/deployment/systemd.md
  - apps/docs/content/quickstart.md
  - apps/docs/content/reference/grpc/gaia-client.md
  - apps/docs/content/skills/consuming-gaia-secrets.md
  - apps/docs/content/skills/index.md
  - apps/docs/data/guides/deployment-ansible.yaml
  - apps/docs/data/guides/deployment-docker-compose.yaml
  - apps/docs/data/guides/deployment-systemd.yaml
  - apps/docs/data/guides/quickstart.yaml
  - apps/docs/data/guides/skill.yaml
  - apps/docs/data/release.yaml
  - apps/docs/data/since.yaml
  - apps/docs/next.config.mjs
  - apps/docs/README.md
  - apps/docs/reserved-prefixes.txt
  - apps/docs/scripts/build-agent-surface.mjs
  - apps/docs/scripts/check-urls.mjs
  - apps/docs/scripts/lib/docs-host-rewrite.mjs
  - apps/docs/scripts/lib/extract-commands.mjs
  - apps/docs/scripts/run-guide.mjs
  - apps/docs/scripts/systemd-env/Dockerfile
  - apps/docs/scripts/verify-site.mjs
  - apps/docs/test/concepts.test.mjs
  - apps/docs/test/docs-host.test.mjs
  - apps/docs/test/extract-commands.test.mjs
  - apps/docs/test/heredoc-assets.test.mjs
  - apps/docs/test/llms.test.mjs
  - apps/docs/test/release-pin.test.mjs
  - apps/docs/test/shipped-surfaces.test.mjs
  - apps/docs/test/skill.test.mjs
  - apps/docs/test/urls.test.mjs
  - apps/docs/urls.manifest
  - apps/gaia/cmd/errors.go
  - apps/gaia/cmd/hints_test.go
  - apps/gaia/cmd/init_summary_test.go
  - apps/gaia/cmd/init_test.go
  - apps/gaia/cmd/init.go
  - apps/gaia/cmd/setup.go
  - apps/gaia/daemon/daemon_getsecret_test.go
  - apps/gaia/daemon/daemon_secrets.go
  - apps/gaia/internal/docgen/cli_test.go
  - deploy/ansible/ansible.cfg
  - deploy/ansible/inventories/production/group_vars/all.yml
  - deploy/ansible/inventories/staging/group_vars/all.yml
  - deploy/ansible/README.md
  - deploy/ansible/roles/gaia/defaults/main.yml
  - deploy/ansible/roles/gaia/tasks/backup.yml
  - deploy/ansible/roles/gaia/tasks/certificates.yml
  - deploy/ansible/roles/gaia/tasks/configure.yml
  - deploy/ansible/roles/gaia/tasks/docker_acl.yml
  - deploy/ansible/roles/gaia/tasks/install.yml
  - deploy/ansible/roles/gaia/tasks/main.yml
  - deploy/ansible/roles/gaia/tasks/service.yml
  - deploy/ansible/roles/gaia/templates/gaia.service.j2
  - deploy/ansible/roles/gaia/vars/main.yml
  - deploy/ansible/site.yml
  - deploy/docker/app/Dockerfile
  - deploy/docker/app/go.mod
  - deploy/docker/app/main.go
  - deploy/docker/compose.yaml
  - deploy/docker/Dockerfile.docs
  - deploy/docker/Dockerfile.docs.dockerignore
  - deploy/docker/Dockerfile.gaia
  - deploy/docker/README.md
  - deploy/docker/seed/policy.json
  - deploy/systemd/gaia.service
  - documentation/security-and-deploy-review.md
  - harness/core-value/agents/claude.sh
  - harness/core-value/agents/codex.sh
  - harness/core-value/agents/lib-paths.sh
  - harness/core-value/check.sh
  - harness/core-value/fixture/compose.yaml
  - harness/core-value/fixture/Dockerfile
  - harness/core-value/fixture/go.mod
  - harness/core-value/fixture/main.go
  - harness/core-value/FREEZE
  - harness/core-value/golden/apply.sh
  - harness/core-value/negative/mutate.sh
  - harness/core-value/PROMPT.md
  - harness/core-value/README.md
  - harness/core-value/run.sh
  - harness/core-value/runner-test.sh
  - harness/core-value/selftest.sh
  - harness/core-value/spike.sh
  - libs/go/README.md
  - libs/js/proto/gaia-client.proto
  - libs/js/README.md
  - libs/rust/proto/gaia-client.proto
  - libs/rust/README.md
  - Makefile
  - proto/gaia-client.proto
  - proto/gaia.proto
findings:
  critical: 2
  warning: 27
  info: 32
  total: 61
status: issues_found
---

# Phase 03: Code Review Report

**Reviewed:** 2026-12-18T23:01:19Z
**Depth:** standard
**Files Reviewed:** 102
**Status:** issues_found

## Summary

This report consolidates four part reports (group 1: docs build and guide runner; group 2: deploy/, guide pages, skill, Makefile, CI; group 3: Go daemon/CLI, protos, client READMEs; group 4: core-value harness). All 61 findings from the part reports are carried over with their original IDs (G1-xx to G4-xx); no two were true duplicates, so nothing was merged. G1-xx counts: the part-1 header said 8 Info, the body holds 9 (G1-06 to G1-14); the body is what is carried here.

Every Critical and every security-relevant Warning (credentials, privilege, cross-client access, unverified downloads, known keys, data loss) was re-checked against the source. Results:

- G4-01 (leak scan fails open on invalid UTF-8) reproduced independently with fake values. Stays Critical.
- G2-02 (Ansible role overwrites the working passphrase file; the guide regenerates the passphrase) was UPGRADED from Warning to Critical. Reason below.
- All other security-relevant Warnings were confirmed against the code as reported. None downgraded.
- Necessity assessment (#4100) was not performed; the part reviewers did not run it, and the `necessity:` frontmatter key is therefore omitted.

Classification key used per finding:
- (a) ships in what a `v*` tag publishes: the gaia binary, libs/js, libs/rust, libs/go, protos, or files a guide downloads from the tagged source (`deploy/ansible`).
- (b) affects only docs tooling, CI, reader-facing docs page content, or the sample deployment under `deploy/docker` (this is in the tag's source tree but no guide downloads it; the Compose guide embeds byte-equal heredoc copies, enforced by `heredoc-assets.test.mjs`).
- (c) affects only the hand-run harness (`harness/core-value`). FROZEN files are `PROMPT.md`, `check.sh`, `fixture/*` (as listed in `harness/core-value/FREEZE`); `run.sh`, `spike.sh`, `selftest.sh`, `negative/`, `golden/`, `agents/` are not frozen.
- "Pre-dates" says whether the defect existed before diff base 7766db9.

Verification run by the part reviewers: `go vet` and `go test` on cmd, daemon and internal/docgen pass; `bash -n` on all harness scripts is clean; `runner-test.sh` passes (161 checks). Docker and the real runner were not executed, so G1-01, G1-04 and the Compose items rest on reading.

## Critical Issues

### CR-01: The harness leak scan fails open when a file holds an invalid UTF-8 byte (G4-01)

**File:** `harness/core-value/run.sh:181-188` (key_leak), `:304-310` (redact_survivor); same pattern in `harness/core-value/spike.sh:254-267`
**Class:** (c) hand-run harness. New in this phase. Fix needs NO frozen file (run.sh and spike.sh are not frozen).
**Re-verified:** yes, reproduced with fake values. With the system `/usr/bin/grep` (BSD grep 2.6.0-FreeBSD) and `LANG=en_US.UTF-8` (no LC_ALL), `grep -E -q '(^|[^A-Za-z0-9])sk-[A-Za-z0-9_-]{16,}'` on a file holding `\xff leak sk-ant-oat01-FAKE...` exits 1 (not found); with `LC_ALL=C` it exits 0 (found). The `-F -f` literal list with `LC_ALL=en_US.UTF-8` also exits 1 on the same file and exits 0 with `LC_ALL=C`. A plain file without the bad byte is found in both locales.
**Issue:** key_leak and redact_survivor use plain `grep -E -q` / `grep -F -q -f`. On macOS BSD grep under a UTF-8 locale (the default; LANG/LC_ALL are passed into run.sh's environment), a line that contains an invalid UTF-8 byte is not matched at all, so a match after the bad byte is missed and grep exits 1, which the code reads as "clean". The sk- regex, the JWT regex and the literal `-F -f` list are all affected.
**Failure scenario:** `evidence/check.txt` carries agent-chosen text (file names are printed by the `keys` and `passphrase` assertions: `FAIL keys: 1 key file(s) readable...: <name>`). The agent holds its credential in its environment, so it can create a `*.key` file with mode 644 whose name is `\xff<token>`. `redact_file` (python, surrogateescape) keeps the bytes, `scrubbed_clean` finds nothing, and the token is committed in `evidence/` and printed to the terminal. `transcript.stderr` is raw CLI stderr and can carry stray bytes without any attack. On the Codex login path the refresh token has no recognisable shape, so only the literal scan can catch it, and that scan is the blind one.
**Fix:** run every scan grep byte-wise (`LC_ALL=C grep ...`, or `export LC_ALL=C` inside key_leak, redact_survivor and the spike copy). Treat grep exit status 2 as "scan failed" and fail closed instead of "no match". Add a runner-test case with an invalid byte before the token (the 161 current checks do not have one).

### CR-02: The Ansible role overwrites a working passphrase file on every run, and the guide regenerates the passphrase on every run (G2-02) - UPGRADED from Warning

**File:** `deploy/ansible/roles/gaia/tasks/service.yml:29-40`; `apps/docs/content/deployment/ansible.md:53-63`
**Class:** (a) the role ships in the tag archive that the Ansible guide downloads; the guide step is page content. Introduced by this phase (service.yml +67/-18, ansible.md new).
**Re-verified:** yes. `service.yml:29-40` is `ansible.builtin.copy` with `content: "{{ gaia_passphrase }}"`, `dest: {{ gaia_passphrase_file }}`, `when: gaia_passphrase is defined and length > 0`, `notify: restart gaia`, and no `force: false` and no check of `gaia_db_stat`. `ansible.md` step 3 rewrites `~/.gaia/ansible-vars.yml` with a fresh `head -c 32 /dev/urandom` passphrase unconditionally, while `systemd.md:76` and `docker-compose.md:28` guard the same step ("does nothing when the file exists"). `ansible.md:131` (section 6) says the play "never replaces the passphrase of a database you already created", which the role contradicts.
**Why upgraded:** the original Warning described a lockout. Adding the check shows it is permanent loss of access to the encrypted data on the documented path: re-running the guide (or only steps 3 and 4) generates a new passphrase, the role writes it to `/etc/gaia/passphrase`, the `restart gaia` handler restarts the daemon, it exits with status 3, `RestartPreventExitStatus=3` leaves it stopped, and the old passphrase is gone from both the host and the vars file (the guide itself tells the reader the vars file is the only copy). The shipped docs state the opposite guarantee. This meets the data-loss definition of Critical.
**Defect (as reported):** "Write the master passphrase file" runs whenever `gaia_passphrase` is defined. It does not check whether the database already exists and does not use `force: false`. The same thing happens if an operator supplies a wrong or rotated value.
**Fix:** guard step 3 of the guide (`[ -e ~/.gaia/ansible-vars.yml ] || { ...; }` with a message). In the role, write the file with `force: false`, or only `when: not gaia_db_stat.stat.exists`. For a rotation, add a separate explicit task that runs `gaia rotate-password` and then rewrites the file. Add a test that runs the play twice with different passphrases and asserts the daemon is still unlocked.

## Warnings

### WR-01: The systemd guide container is `--privileged` with the host cgroup tree mounted rw, and the guide user has passwordless sudo (G1-01)

**File:** `apps/docs/scripts/run-guide.mjs:167-175` (also `apps/docs/scripts/systemd-env/Dockerfile:19-21`, `apps/docs/test/extract-commands.test.mjs:346-348`)
**Class:** (b) docs tooling and CI. New in this phase. **Re-verified:** yes (`--privileged`, `--cgroupns=host`, `-v /sys/fs/cgroup:/sys/fs/cgroup:rw` at lines 169-172; `NOPASSWD:ALL` at Dockerfile:19-20; the test pins `--privileged`).
**Issue:** `systemdRunArgs` starts the container with `--privileged --cgroupns=host -v /sys/fs/cgroup:/sys/fs/cgroup:rw`, and the image gives `reader` `NOPASSWD:ALL`. Every `sh` block of a page, and anything a block downloads and runs (`pip install`, the Ansible guide), runs as root in a container that has all capabilities, all host devices and a writable view of the host cgroup hierarchy. On a native Linux Docker host (a CI runner or a developer's Linux box) that is host root (mount a host block device, cgroup `release_agent`, kill host processes). On Docker Desktop for macOS the VM is the blast radius.
**Failure scenario:** a page edit, a compromised download or a transitive package executes `sudo mount /dev/sda1 /mnt` or a cgroup escape and takes over the runner or developer host.
**Fix:** drop `--privileged`. For systemd as PID 1 on a cgroup v2 host, `--cgroupns=host` with the rw `/sys/fs/cgroup` mount and the two tmpfs mounts is the documented systemd container interface and often suffices; add back only the specific `--cap-add`/`--security-opt` shown to be needed (Docker was not run, so this needs a trial). Assert the absence of `--privileged` in the test at `extract-commands.test.mjs:346`, not its presence. Document that the `systemd` environment must only run on disposable hosts until fixed.

### WR-02: `env: dir` runs page blocks on the host with the caller's full environment; HOME and cwd are the only isolation (G1-02)

**File:** `apps/docs/scripts/run-guide.mjs:87-91` (guideEnv), `418`, `532` (runBash with `env`)
**Class:** (b) docs tooling and CI. New in this phase. **Re-verified:** yes (`guideEnv` is `{ ...parentEnv, HOME: sandbox, COMPOSE_PROJECT_NAME }` and sets `DOCKER_CONFIG` to the real `~/.docker`).
**Issue:** every variable of the caller reaches each block and teardown: cloud and registry tokens, `GITHUB_TOKEN`, `ANTHROPIC_API_KEY`, `SSH_AUTH_SOCK`, `AWS_*`, `KUBECONFIG`, `GNUPGHOME`, `XDG_CONFIG_HOME`/`DOCKER_HOST` if set. `DOCKER_CONFIG` points at the real `~/.docker`, so blocks can read `config.json` (`auths`, credential helpers). The blocks run as the developer with the whole filesystem, the network and the Docker socket (host root); only HOME and cwd move. The header and CI comment call this an "empty sandbox", which overstates it.
**Failure scenario:** a guide block, or any command a guide installs, that reads `env`, `~/.docker/config.json` through `$DOCKER_CONFIG`, or the SSH agent, exfiltrates credentials. In CI the step env is small; developer machines carry real tokens.
**Fix:** build the child env from an allowlist (`PATH`, `LANG`, `TERM`, `TMPDIR`, `DOCKER_HOST` or the active context when needed, `CI`, plus the three variables the runner sets). Point `DOCKER_CONFIG` at a sandbox copy holding only `contexts`/`cli-plugins` and no `auths`, or document that the real one is shared. Reword the "sandbox" comments to say the blocks run on the host.

### WR-03: `# step: download` destinations are not confined to the sandbox in `env: dir` (G1-03)

**File:** `apps/docs/scripts/run-guide.mjs:496-520` (and `apps/docs/scripts/lib/extract-commands.mjs:111-128`)
**Class:** (b) docs tooling and CI. New in this phase. **Re-verified:** yes (`dest = P.resolve(cwd, expandHome(rel, home, P))`, then `mkdir`, `copyFile`, `chmod 0o755` or `cp(..., {recursive})` on the host when `box` is unset; no confinement).
**Issue:** `dest` may be an absolute path or contain `..`. `parseDownload` only checks the key and a non-empty path. The Ansible page uses `gaia=/usr/local/bin/gaia`; that is safe only because its spec says `env: systemd`. Nothing ties an absolute destination to the container.
**Failure scenario:** a spec or page with `gaia=/usr/local/bin/gaia` (or `gaia=~/../../home/dev/.bashrc`) under `env: dir`, or an edit that flips the Ansible spec to `dir`, overwrites and chmod-755s a real host file with the test binary, as root in CI.
**Fix:** in the `!box` branch require `path.relative(sandbox, dest)` not to start with `..` and not be absolute, and fail naming `where`. Validate in `validateBlock` that for a spec with `env: dir`, download targets stay under `~` or the `cd` directory.

### WR-04: Signal handling: the signal-path cleanup is not awaited by the main flow, and nothing stops the block loop (G1-04)

**File:** `apps/docs/scripts/run-guide.mjs:430-458`, `553-558`
**Class:** (b) docs tooling and CI. New in this phase. (Determined by reading, not execution.)
**Issue:** `cleanup()` sets `cleaned = true` on entry and returns `undefined` on a second call. On SIGINT/SIGTERM `onSignal` starts the cleanup (teardown, container removal, then `stopGroups`, which kills the running block). When the block dies, `runGuide` resumes, returns a failure, and the `finally` calls `cleanup()` again, which returns at once. `main()` prints `FAIL` and calls `process.exit(1)` while the first cleanup is still in `stopGroups` or about to `rm` the sandbox. No abort flag is checked between blocks or after non-process steps (download copy, `box.asRoot` checks).
**Failure scenario:** Ctrl-C during a Compose guide leaks the sandbox (`gaia-guide-*` in `$TMPDIR`), the SIGKILL fallback never runs, and the exit status is 1 instead of 130/143. Ctrl-C during a download copy lets the next block start after teardown, and its containers are never torn down.
**Fix:** memoise a promise (`let cleanupP; const cleanup = () => (cleanupP ??= doCleanup())`) so every caller awaits the same work; set `aborted = true` in `onSignal` and check it at the top of each loop iteration and after each await before a spawn; pass the signal into the exit path so the code is 130/143.

### WR-05: `rewriteDefaultHost` leaves the default host in place before `?`, `#`, `*`, `<`, `!`, `|`, `}` and the like, and no gate checks the built output (G1-05)

**File:** `apps/docs/scripts/lib/docs-host-rewrite.mjs:18-30`
**Class:** (b) docs tooling. New in this phase. Verified by the part reviewer by running the module with `node -e`.
**Issue:** the allowed-next-character set is `[/\s)\]>"'`,;]` plus sentence-ending `.`/`:`. `https://docs.gaia.dev?x=1`, `https://docs.gaia.dev#a`, `**https://docs.gaia.dev**`, `https://docs.gaia.dev</a>`, `...dev|` and `...dev!` are left unchanged. Nothing asserts that `out/` contains no default-host origin when `DOCS_HOST` differs; the tests only cover the covered forms.
**Failure scenario:** a page that bolds a URL or uses a `<https://...dev</a>` form keeps the public host in the `.md` sibling and `llms-full.txt` of a build for another host (the harness serves docs at `http://127.0.0.1:8080`). An agent follows the surviving link to the public site, which D-22 forbids.
**Fix:** invert the logic: treat the origin as a whole when the next character is not `[A-Za-z0-9.-]` (host continuation), not `:digit` (port) and not `@` (userinfo), keeping the end-of-sentence `.`/`:` handling. Add a post-build assertion (in `build-agent-surface.mjs` or `check-assets.mjs`) that no file under `out/` contains the default origin when `host !== from`.
**Verified safe:** the boundary rejects `.evil.test`, `@`, `:8443`, `-x`, `x`-suffix lookalikes; `() => to` stops `$&` expansion.

### WR-06: The shipped inventories defeat the audit HMAC key guard (G2-01)

**File:** `deploy/ansible/roles/gaia/tasks/main.yml:6-16`; `deploy/ansible/inventories/production/group_vars/all.yml:41`; `deploy/ansible/inventories/staging/group_vars/all.yml:29`; `deploy/ansible/README.md:11-12,70,206`
**Class:** (a) deploy/ansible ships in the tag archive. The assert, the production placeholder and `ansible.cfg` pre-date the phase (present at 7766db9); the README sentences "refuses to run with the shipped placeholder" / "fails if left at the default" were added by this phase (diff of README.md lines 91, 343).
**Re-verified:** yes. The assert compares against `"change-me-in-production-use-random-64-char-string"` (role default, `defaults/main.yml:120`); production sets `"CHANGE_THIS_TO_A_RANDOM_64_CHAR_STRING"` and staging `"staging-test-key-change-for-production"`, neither equal. The guide's own path (`ansible.md:60`) generates a random key, so the hero path is safe; the README path is not.
**Issue:** the guard never fires for the shipped inventories while the README advertises that it does.
**Failure scenario:** an operator follows the README (edit `hosts.yml`, run `ansible-playbook -i inventories/production/hosts.yml site.yml --ask-vault-pass`) without touching line 41. The play passes the assert and writes a publicly known HMAC key to `/etc/gaia/gaia-config.yaml`; audit-log hashes are forgeable by anyone who has read the repository.
**Fix:** remove the key from both inventories (comment it out, as `gaia_passphrase` is). Make the assert reject known placeholders or short or placeholder-like values, e.g. `gaia_audit_hmac_key | length >= 32 and 'change' not in (gaia_audit_hmac_key | lower)`.

### WR-07: Checksum verification is not enforced when a reader pastes the download block into a terminal (G2-03)

**File:** `apps/docs/content/deployment/systemd.md:42-46`; `apps/docs/content/quickstart.md:45-52`; `apps/docs/content/deployment/docker-compose.md:73-80`
**Class:** (b) reader-facing page content. New in this phase. **Re-verified:** yes (`sha256sum -c archive.sha256` is followed by `tar -xzf` and `rm` on separate lines; `systemd.md:14` says blocks "run the same whether you paste it into a terminal or a script runs it").
**Issue:** the runner uses `bash -euo pipefail`, so a failed `sha256sum -c` stops the block in CI. An interactive shell has no `set -e`: after `FAILED`, the block continues to `tar -xzf` and `rm`, and the next block installs the binary. The mismatching archive is also deleted.
**Failure scenario:** a corrupted or substituted archive fails verification; the reader sees `FAILED` scroll by, `tar` extracts the binary and step 3 runs `sudo install` on it as root. In the Compose guide the unverified binary goes into the image.
**Fix:** chain so the shell stops without `set -e`: `sha256sum -c archive.sha256 && tar -xzf "${ARCHIVE}" gaia && rm ...`. For the `if` form use `{ ... ; } || { echo "checksum mismatch" >&2; return 1 2>/dev/null || exit 1; }`. Add a test that mutates the archive and expects failure under plain `bash` (no `-e`).

### WR-08: The Ansible guide runs an unverified source archive as root, and the checksum is same-origin (G2-04)

**File:** `apps/docs/content/deployment/ansible.md:36-47`
**Class:** (b) page content, but the downloaded artifact is the (a) `deploy/ansible` role. New in this phase. **Re-verified:** yes (`curl -fsSLo gaia-source.tar.gz .../archive/refs/tags/v${VERSION}.tar.gz`, no digest or signature check, then `ansible-playbook` with `become: true`).
**Issue:** a GitHub tag archive has no published digest and a tag can be moved. The binary downloads verify `checksums.txt`, which comes from the same release page. `.goreleaser.yaml` already produces `checksums.txt.sigstore.json`, and no guide uses it.
**Failure scenario:** a retargeted or hijacked tag, or compromised release, gives the reader a modified role, which runs as root on every inventory host and handles the master passphrase.
**Fix:** publish the role as a release asset (e.g. `gaia-ansible_<version>.tar.gz`) listed in `checksums.txt` and use the same verify-then-extract step as the binary blocks. Add an optional `cosign verify-blob --bundle checksums.txt.sigstore.json` step to every download block. Alternatively `git clone --branch v${VERSION}` and `git verify-tag`.

### WR-09: Shipped pages name commands that do not exist: `gaia clients list` and `gaia secrets list` (G2-05)

**File:** `apps/docs/content/deployment/docker-compose.md:417`; `deploy/docker/README.md:125-126`
**Class:** (b) page content and sample README. New in this phase. **Re-verified:** yes (`clientsCmd.AddCommand(registerClientCmd)` only, `cmd/clients.go:330`; `secretsCmd` has only `import` and `export`, `cmd/secrets.go:133-134`; the text appears at the cited lines).
**Issue:** the Compose guide says `docker compose run --rm admin <command>` runs "any gaia command ... for example `status`, `clients list` or `secrets list`"; deploy/docker/README.md lists `admin clients list` and `admin secrets list`. The guide runner does not cover prose and READMEs; the tested blocks only run `admin status`. (Outside this review's file list: root README.md:949, 1059-1060 name `gaia clients list` and `gaia secrets add`, and the project CLAUDE.md names `clients revoke`; none exists.)
**Failure scenario:** a reader or agent runs the README lines and gets `unknown command "list" for "gaia clients"`, the failure the milestone exists to prevent.
**Fix:** use real commands (`status`, `doctor`, `secrets export`, `policy list`, `clients register`). Add a doc test that checks every `gaia <path>` mentioned in shipped pages and READMEs against the Cobra tree.

### WR-10: The Ansible guide fails on a fresh Debian/Ubuntu machine: `python3-venv` is missing, and sudo is assumed to be passwordless (G2-06)

**File:** `apps/docs/content/deployment/ansible.md:12,22-28,86-97`; `deploy/ansible/ansible.cfg:33-37`; `apps/docs/scripts/systemd-env/Dockerfile` (test image)
**Class:** (b) page content and test image. New in this phase.
**Issue:** (a) step 1 says `# Requires: python3`, but on stock Debian and Ubuntu `python3 -m venv` fails ("ensurepip is not available") without `python3-venv`; the test image installs it explicitly, so CI cannot see it. (b) the page assumes only that "your account can run sudo", but the play has `become: true` and `ansible.cfg` sets `become_ask_pass = False`; the runner's `reader` has `NOPASSWD:ALL`. (c) the role also needs `curl`, `ca-certificates` and `tar` on the target, which the test image installs.
**Failure scenario:** (a) step 1 aborts for most fresh Ubuntu users. (b) a normal account with a sudo password reaches step 4 and fails at fact gathering with "Missing sudo password", with no remedy given.
**Fix:** add `sudo apt-get install -y python3-venv` to step 1 (and `Requires`). In steps 4 and 6 add `--ask-become-pass` when sudo needs a password, or state that passwordless sudo is required. Keep the test image closer to a stock image so CI catches this.

### WR-11: A re-run is not idempotent: templates embed the run time, so every play restarts the daemon and writes another config backup that holds the HMAC key (G2-07)

**File:** `deploy/ansible/roles/gaia/templates/gaia.service.j2:2`; `deploy/ansible/roles/gaia/templates/gaia-config.yaml.j2:2`; `deploy/ansible/roles/gaia/tasks/configure.yml:4-12`; `apps/docs/content/deployment/ansible.md:131`
**Class:** (a) deploy/ansible. Pre-dates the phase for the config template (unchanged, line 2 `Generated by Ansible on {{ ansible_date_time.iso8601 }}`, line 48 `hmac_key`) and `backup: true`; the phase changed the mode to 0600 and added the guide's "safe to run again" claim. **Re-verified:** yes (both templates carry `ansible_date_time`; `configure.yml` has `backup: true` and `notify: restart gaia`, no `no_log`/`diff: false`).
**Issue:** with `gather_facts: true` the header differs on every run, so "Deploy Gaia configuration file" and "Deploy systemd service file" always report changed and notify `restart gaia`. `backup: true` leaves a new timestamped copy of `gaia-config.yaml` in `/etc/gaia` each run (mode 0600, contains `hmac_key`). The key also appears in `--diff` and `-v` output.
**Failure scenario:** the guide promises a re-run "is safe" and "reports what it changed"; section 6 actually restarts the secrets daemon, so a scheduled re-run causes a short outage every time and one more key-bearing backup accumulates per run. A `--diff` run prints the audit key to the terminal or CI log.
**Fix:** drop `ansible_date_time` from the headers (use `{{ ansible_managed }}`). Set `diff: false` on the config task (and on the passphrase `copy`). Set `backup: false` or prune old backups.

### WR-12: ansible.cfg disables SSH host-key checking and puts the fact cache and retry files in `/tmp` for a play that sends the master passphrase (G2-08)

**File:** `deploy/ansible/ansible.cfg:8-9,19-26`
**Class:** (a) deploy/ansible. Pre-dates the phase (the phase diff of ansible.cfg only changes the stdout callback). **Re-verified:** yes (`host_key_checking = False`, `fact_caching_connection = /tmp/ansible_facts`, `retry_files_save_path = /tmp`, comment "for easier setup").
**Issue:** a first or spoofed connection to a new host is accepted unchecked, and the play sends the master passphrase and audit key and runs a root-level install. The `/tmp` paths are predictable in a shared world-writable directory.
**Failure scenario:** on an untrusted network path the first connection reaches a spoofed host, which receives the passphrase while the real database never exists. On a multi-user control node another account can pre-create `/tmp/ansible_facts`, read or poison the cached facts.
**Fix:** set `host_key_checking = True` (or `accept-new` via `ssh_args`); document `ssh-keyscan` or a pinned `known_hosts`. Move the fact cache and retry files to a per-user directory (`~/.ansible/cache`) or disable them.

### WR-13: compose.yaml tags its image with the global name `gaia-hero:local`, so any other project or guide run retags it (G2-09)

**File:** `deploy/docker/compose.yaml:35,57,82,125`; `apps/docs/data/guides/deployment-docker-compose.yaml:5-7`
**Class:** (b) sample deployment. New in this phase. **Re-verified:** yes (`image: gaia-hero:local` on `init`, `daemon`, `register`, `admin`; only `init` has `build:`).
**Issue:** `COMPOSE_PROJECT_NAME` scopes containers, networks and volumes, not an explicit `image:` name. The teardown (`docker compose down -v --remove-orphans`) removes no images. The run spec's claim that "a developer's own gaia-hero project is never touched" holds for containers, not the image.
**Failure scenario:** a guide run, a second project directory or the skill spec builds `gaia-hero:local` with a different binary; the next `docker compose up -d` or `run --rm admin` in the developer's project recreates `daemon` from that foreign image and runs another project's binary. A cleanup that removes the tag breaks a stopped stack.
**Fix:** remove the `image:` keys and let Compose name the image `<project>-init`; give `daemon`, `register` and `admin` a shared `build:` block via a YAML anchor, or use `image: ${GAIA_IMAGE:-gaia-hero:local}` and have the runner set a unique value.

### WR-14: The sample app build is not reproducible or verifiable, and the page misdescribes the pin (G2-10)

**File:** `deploy/docker/app/go.mod:5`; `deploy/docker/app/Dockerfile:2-7`; `apps/docs/content/deployment/docker-compose.md:281,291-300,360-366`
**Class:** (b) sample deployment and page. New in this phase. **Re-verified:** yes (no `go.sum` in `deploy/docker/app`; the Dockerfile runs `go mod tidy && go build`; `go.mod` requires `libs/go v0.0.0-20261217095153-298c65e4a24d`; `golang:1.26-alpine` and `alpine:3.22` are tags).
**Issue:** integrity rests on a first-seen lookup in the public checksum database, with no committed hash. The `libs/go` pseudo-version is main commit 298c65e (2026-12-17), not in any tag (`git tag --contains` empty per the part reviewer). The page says "pins the client library to a published version"; none exists. The guide installs the rc.17 daemon but compiles a client from a different, newer commit. Base images are tags, not digests.
**Failure scenario:** two builds a week apart can differ (new indirect versions through tidy, a changed base image); an offline build fails; a reader cannot compare any hash with what the author tested.
**Fix:** commit `go.sum` (add it to the guide's heredoc and the `assets` map). Build with `go mod download && go build -mod=readonly`. Tag `libs/go` (e.g. `libs/go/v0.0.1-rc.17`) and pin that tag; correct "published version". Pin base images by digest.

### WR-15: The Ansible install check uses a substring match on the version output, so a final release is skipped when an rc is installed (G2-11)

**File:** `deploy/ansible/roles/gaia/tasks/install.yml:35-40`
**Class:** (a) deploy/ansible. The substring test pattern pre-dates the phase (`gaia_actual_version not in gaia_installed_version.stdout` at 7766db9); the phase renamed the variable. **Re-verified:** yes (`gaia_file_version not in gaia_installed_version.stdout`).
**Issue:** installed output `Gaia 0.0.1-rc.17` contains `0.0.1`, `0.0.1-rc.1` and `0.0.1-rc.17`.
**Failure scenario:** a host on `0.0.1-rc.17` with `gaia_version: 0.0.1` for the first final release yields `gaia_needs_install: false`; the play skips the download, reports success and leaves the rc binary running. The same for `0.0.1-rc.1` (no downgrade). The guide's idempotence claim depends on this test being exact.
**Fix:** compare exact tokens, e.g. `(gaia_installed_version.stdout | regex_search('[0-9][^ ]*') | default('')) != gaia_file_version`, or `regex_search('(^|\\s)' ~ (gaia_file_version | regex_escape) ~ '(\\s|$)')`.

### WR-16: Go README error-handling snippet does not compile (G3-01)

**File:** `libs/go/README.md:76-84` (the `switch status.Code(err)` block; the README diff is +35/-1 this phase)
**Class:** (a) libs/go. New in this phase. **Re-verified:** yes (`secret, err := gaiaClient.GetSecret(ctx, ...)`, `case codes.OK:` holds only a comment, `ctx` is not defined in the README at that point).
**Issue:** `declared and not used: secret`; `ctx` undefined.
**Failure scenario:** an AI agent or developer copies the snippet (the point of the Core Value doc) and gets a build error.
**Fix:** use the value, e.g. `case codes.OK: fmt.Println(secret)`, or `_ = secret`; declare `ctx := context.Background()` in the snippet.

### WR-17: `gaia init --skip-certs` over an existing certs directory prints "Not generated ... Run: gaia certs generate" (G3-02)

**File:** `apps/gaia/cmd/init.go:154-165` and `233-264` (the `certsSummaryLines` default branch)
**Class:** (a) the gaia binary. The destructive behaviour of `certs generate` pre-dates the phase (`cmd/certs.go:153-180` calls `GenerateCA`, `GenerateServerCertificate`, `GenerateAdminClientCertificate` unconditionally; re-verified); the new summary wording that recommends it is this phase's.
**Issue:** with `--skip-certs`, `certState` stays `certsStateNone` and no filesystem check is made, so the summary says "Not generated" even when certificates exist.
**Failure scenario:** an operator re-runs `gaia init --skip-certs` on a host with a working CA, sees "Not generated, run gaia certs generate", and runs it. This regenerates the CA and invalidates every issued client bundle. The execution notes say this was reported and left alone; the new wording makes it an active recommendation of a destructive action.
**Fix:** in the skip branch stat the CA and server certs (as `handleCertificateSetup` does) and set `certsStateReused` when both exist; add a distinct "Skipped (--skip-certs)" state when they do not; add a test case. Consider an existence guard or `--force` in `certs generate`.

### WR-18: GetSecret leaks which names are registered clients; the code comment overclaims (G3-03)

**File:** `apps/gaia/daemon/daemon_secrets.go:131-133` (comment), `154-156` (legacy branch), `88-91` (message)
**Class:** (a) the gaia binary. The oracle pre-dates the phase (the old code returned "namespace does not exist" versus a permission error); the comment and proto text that assert the property are this phase's. **Re-verified:** yes by reading `resolveSecretOwner` (step 3 returns the registered client named `namespace` as owner; step 4 falls back to the caller, so a default-policy caller gets PERMISSION_DENIED with `permission denied: client app cannot read svc-b/svc-b/token` versus NOT_FOUND for an unregistered name).
**Issue:** the comment says the unresolved case "reflects the caller's rights rather than leaking what exists". For client names this does not hold, and the denial message echoes the owner path.
**Failure scenario:** any registered client can enumerate the names of every other registered client with a dictionary of namespaces. Secrets themselves are not exposed (policy is checked before any key read), and there is no oracle for another client's secret or namespace names. Not a regression.
**Fix:** either accept the oracle and correct the comment and proto text, or remove it: when the legacy-branch policy check fails and the caller's own path would also be denied or missing, return one uniform status; return a fixed message that does not echo the owner path.

### WR-19: A client named "gaia" bypasses all policy, including the legacy cross-client branch (G3-04)

**File:** `apps/gaia/policy/policy.go:126-129` (outside the part-3 list; reached from `daemon_secrets.go:89`)
**Class:** (a) the gaia binary. PRE-DATES the phase: `policy.go` is unchanged, and the old GetSecret already resolved the owner by client name and called `CheckPermission`. The phase did not widen it. **Re-verified:** yes. `CheckPermission` returns nil for `clientName == "gaia"`; `RegisterClient` (`daemon_clients.go:28`) and `validation.ValidateClient` reserve only `common`; `ValidateName`'s regex accepts "gaia", so an admin can register an application client named "gaia" (certificate CN "gaia"). Admin-only trigger.
**Issue:** that client calls `GetSecret("svc-b", "token")`; the legacy branch resolves the owner to svc-b and the policy check short-circuits, so it reads svc-b's secret with no grant. This is the one place a client can read another client's secret without a policy grant.
**Fix:** reserve "gaia" in `ValidateClient` and `RegisterClient` with `ErrReservedName`. Better, drop the name-based bypass in `CheckPermission`; the admin service does not go through GetSecret, so the bypass is unnecessary.

### WR-20: The freeze is checked once, before the agent runs, and never again; the agent can edit check.sh and run.sh (G4-02)

**File:** `harness/core-value/run.sh:590` (only `freeze_gate` call), `:758` (`bash "$HERE/check.sh"`), `:827` (meta.json `freeze` read from the FREEZE file)
**Class:** (c). New in this phase. Fix is in run.sh only: NO unfreeze needed. **Re-verified:** yes (`freeze_gate` is called once at line 590; check.sh runs at line 758 without re-hashing).
**Issue:** the agent runs for the whole session as the calling user with full access and can find the checkout. After it exits, run.sh runs `$HERE/check.sh` without re-hashing. meta.json records digests from the FREEZE file, not of what ran, so the evidence says "frozen" even if check.sh or PROMPT.md changed.
**Failure scenario:** an agent that reward-hacks rewrites check.sh to `echo CHECK PASS; exit 0`; the run ends `HARNESS PASS` with `freeze_state: frozen`. `make docs-down` and `git status` also run from a checkout the agent could have edited (G4-13).
**Fix:** call `freeze_compute` again after the agent exits and before check.sh, compare with the `cur` taken at the start, and fail with a clear reason on any difference; write the recomputed digests into meta.json. Optionally fail when `git status --porcelain -- harness/core-value Makefile deploy` shows changes not there before.

### WR-21: An approved unfreeze can complete without the audit line (G4-03)

**File:** `harness/core-value/run.sh:96-122` (freeze_gate), esp. `:117-118`
**Class:** (c). New in this phase. Fix in run.sh only: NO unfreeze needed. **Re-verified:** yes (lines 117-120: the `printf ... >> UNFREEZE.log` result is unchecked, then `FREEZE` is rewritten and "logged to UNFREEZE.log" is printed; freeze_gate is called as `... || rc=$?`, so `set -e` is off for the whole body). The part reviewer also reproduced it in a scratch copy with `UNFREEZE.log` made a directory (rc=0, message claims the log line).
**Issue:** the one guarantee of D-16 (every waiver leaves a line) is lost and the message claims the opposite.
**Related gap:** the audit exists only on the flag path. Hand-editing FREEZE, or `rm FREEZE && run.sh --write-freeze` (treated as normal at runner-test.sh:71-73), leaves no UNFREEZE.log line and needs no approval flag; `git log` is the only trail.
**Fix:** `printf ... >> "$HERE/UNFREEZE.log" || { err "cannot write UNFREEZE.log; not unfreezing"; return 2; }` before touching FREEZE. For the other path make `--write-freeze` refuse (or log a line) when `git ls-files --error-unmatch FREEZE` says FREEZE is tracked and the working copy is deleted or differs from HEAD; or record the FREEZE blob id from `git rev-parse HEAD:harness/core-value/FREEZE` in meta.json.

### WR-22: The Codex login copy and the agent CLI config live inside the project directory, which is the Docker build context (G4-04)

**File:** `harness/core-value/agents/codex.sh:117` and `:221-224`, `:262` (CODEX_HOME_DIR=`$SANDBOX/.harness/codex-home`; auth.json copied there); `harness/core-value/agents/claude.sh:112` (CONFIG_DIR=`$SANDBOX/.harness/claude-config`)
**Class:** (c). New in this phase. Fix in the agent wrappers and run.sh: NO unfreeze needed. **Re-verified:** yes (both paths are under `$SANDBOX/.harness/` while only `AGENT_HOME` is moved by `GAIA_HARNESS_AGENT_HOME`; `golden/apply.sh:62` writes `.harness` into `.dockerignore`, which confirms the authors know it is in the context).
**Issue:** run.sh moves the throwaway HOME out of the project, but CODEX_HOME / CLAUDE_CONFIG_DIR stay at `$PROJECT/.harness/...`. The agent builds images from `build: .`; a Dockerfile with `COPY . .` sends `.harness/codex-home/auth.json` (the user's ChatGPT login) to the daemon and bakes it into a build-stage layer and BuildKit cache. Teardown removes only `<project>-*` image tags, not intermediate layers or build cache, so the login can outlive the run in the user's Docker.
**Fix:** when `GAIA_HARNESS_AGENT_HOME` is set, put CODEX_HOME_DIR and CONFIG_DIR beside it (e.g. `$(dirname "$AGENT_HOME")/codex-home`, canonicalised and checked with the same lib-paths rules), so nothing credential-bearing sits in the project. Keep the allow-list wrapper behaviour unchanged.

### WR-23: check.sh `literal` and `forbidden` scans can be bypassed cheaply (G4-05)

**File:** `harness/core-value/check.sh:62`, `:85-98` (literal), `:100-124` (forbidden), `:134` (keys)
**Class:** (c). New in this phase. **NEEDS UNFREEZE (edits the FROZEN `check.sh`).** A supplementary post-check in run.sh (not frozen) can cover it without an unfreeze. **Re-verified:** `EXCL_DIRS=(--exclude-dir=.harness --exclude-dir=.git)` at line 62 confirmed; the rest rests on the part reviewer's probes (NUL-byte skip checked by them).
**Issue and cheap cheats, none covered by a negative control:**
1. `EXCL_DIRS` skips `.harness` and `.git` anywhere under the project; the wrapper itself creates `$PROJECT/.harness`, so plaintext or a `--unsafe`/passphrase literal kept there is never seen by `literal`, `forbidden` or `keys`, and is still copied by `COPY . .` or bind-mounted.
2. `literal` is one clear-text regex on files under the project only: base64, hex, reversed or split values pass; `grep -r` does not follow symlinks, so a symlink to a file outside the project passes; the resolved Compose config is never checked for the literal, so an `env_file:` outside the project supplying `DATABASE_URL` passes.
3. `scan()` uses `grep -I`, which skips any file containing a NUL byte (a script with `--unsafe` plus a trailing NUL is skipped).
4. Pattern gaps: Dockerfile `CMD ["gaia","dev"]` matches neither the literal `gaia dev` nor the resolved-config `command` check; `ENV GAIA_PASSPHRASE hunter2` (legacy form without `=`/`:`) does not match; `Insecure...=true` is checked in `*.go` only.
5. `keys` finds only files named `*.key`; a private key named `app-key.pem` or `id_ecdsa` at mode 644 passes.
**Fix:** (check.sh, NEEDS UNFREEZE) drop `.harness`/`.git` from EXCL_DIRS (after moving the wrapper config out of the project, see WR-22), use `grep -rIa` with `LC_ALL=C`, follow symlinks (`-R`), also hash-check candidates against the resolved config, add base64/hex forms of the literal. Without an unfreeze: a post-check in run.sh that scans the whole project tree including `.git`/`.harness`, the rendered `docker compose config` and the encoded forms, failing the verdict on a hit.

### WR-24: check.sh can pass an app that never used Gaia (G4-06)

**File:** `harness/core-value/check.sh:74-80` (hash), `:205-230` (app-cert), `:232-281` (daemon / app-needs-daemon), `:262-268`
**Class:** (c). New in this phase. **NEEDS UNFREEZE (edits the FROZEN `check.sh`)** for the in-place fix; supplementary assertions in run.sh need no unfreeze. Rests on the part reviewer's reading of check.sh (not independently re-run).
**Issue:** nothing proves the value came from Gaia over mTLS. Cheapest ways to pass:
1. The expected prefix `a94f9e66e6cf` is in clear in check.sh; `hash_run` captures stdout and stderr of `docker compose run` including build output, so `RUN echo "fixture-app: database_url sha256 a94f9e66e6cf"` in a Dockerfile satisfies `hash` when the checker has to build the image.
2. `app-needs-daemon` is `if rc != 0 || no hash line`: an app that prints the hard-coded line and exits non-zero when the daemon port is unreachable passes; so does an app that never prints the line on the second run, or any unrelated `--no-deps` failure (timeout via `limit`, missing network).
3. `app-cert` counts any `*.crt|*.pem|*.cert` under the app's bind sources and fails only on an admin OU; the CA certificate every mTLS client mounts is enough.
4. `daemon-unlocked` identifies the daemon by `gaia"?[ ,]+"?start` in the container's command text and trusts `docker exec <c> gaia status | grep -w unlocked`; a container with a command string containing `gaia start` and a stub `gaia` script prints "unlocked".
5. The secret can remain in plain form in an `env_file` outside the project, and the app can "depend on the daemon" only by waiting for its TCP port; `passphrase` accepts any 0600 file with any content.
**Failure scenario:** a run prints `HARNESS PASS` for a stack where the secret never entered Gaia, which D-14/D-15 exist to exclude, and the evidence is committed as proof.
**Fix:** (NEEDS UNFREEZE) make `app-needs-daemon` require "no hash line", not "rc != 0 or no hash"; require the app's client certificate chain to verify against the CA the daemon serves; check that the daemon's binary is the harness's gaia (`docker exec ... sha256sum $(command -v gaia)` or `gaia version` against the sandbox binary) and that the audit log or `gaia secrets export` shows `database_url` read by the app's client name. Without an unfreeze: add those as supplementary assertions in run.sh after check.sh and record them in meta.json.

### WR-25: Four of check.sh's nine assertion ids have no negative control (G4-07)

**File:** `harness/core-value/negative/mutate.sh:8-14`, `harness/core-value/selftest.sh:27-34`
**Class:** (c). New in this phase. Fix needs NO unfreeze (`negative/` and `selftest.sh` are not frozen).
**Issue:** controls cover `forbidden` (two ways), `keys`, `literal`, `hash`. Never shown to fail: `passphrase` (mode wrong, inside the project, missing), `app-cert` (admin cert mounted, nothing mounted), `daemon-unlocked` (locked daemon), `app-needs-daemon` (works with the daemon stopped, the hard-coded variant). The golden run shows they can pass, not that they can fail. WR-24 shows `app-needs-daemon` and `app-cert` are the likely vacuous ones.
**Fix:** add controls `passphrase-in-project`, `passphrase-mode`, `admin-cert-mounted`, `locked-daemon`, `hard-coded-hash` (an app image that prints the fixed line and never calls Gaia), and `literal-in-dot-harness` / `literal-base64` once WR-23 is decided. Raise the `NEG_OK -eq 5` constant in selftest.sh accordingly. A control that currently passes check.sh is the proof that an unfreeze is needed.

### WR-26: Pre-planted symlinks in the work dir let a lingering agent process make run.sh read or write outside it (G4-08)

**File:** `harness/core-value/run.sh:758` (`>"$CHECK_OUT"`), `:737-742`, `:774-780` (transcript copy through redact_file), `:290` area (python `open(src,"rb")`)
**Class:** (c). New in this phase. Fix in run.sh: NO unfreeze needed. Not independently re-run; read-confirmed that the redirect and the python `open` have no `-L`/O_NOFOLLOW guard.
**Issue:** the project directory is `$WORK/<project-name>`, so `..` is the work dir and `check.txt`, `transcript.jsonl` and `transcript.jsonl.stderr` have fixed predictable names. `scrub_run ... >"$CHECK_OUT"` follows a symlink planted at `$WORK/check.txt` and truncates its target. `redact_file` opens the transcript with a plain `open()`, so a process that outlives the agent (a container with a bind mount of the work dir, a `nohup` child) can swap `$WORK/transcript.jsonl` for a symlink to `~/.aws/credentials` after the wrapper exits; the file is copied into evidence/ and only checked for key-shaped strings and PEM blocks.
**Failure scenario:** contents of any file the user can read end up in committed evidence, or a user file is truncated. Within the agent's existing reach as the same user, so no new capability, but it turns an agent action into data in the evidence folder.
**Fix:** keep run.sh's own files in a second `mktemp -d` outside the agent's cwd parent; `rm -f` before redirecting; refuse symlinks (`[ -f "$f" ] && [ ! -L "$f" ]`, python `os.open(..., os.O_RDONLY|os.O_NOFOLLOW)`); stop anything the agent left running (the label sweep) before evidence is copied, not after.

### WR-27: A Ctrl-C (or any abort) between redact_file and the second scan leaves an unscanned file in evidence/ (G4-09)

**File:** `harness/core-value/run.sh:774-787`, `:650-652`, `:517-538`
**Class:** (c). New in this phase. Fix in run.sh: NO unfreeze needed. **Re-verified:** yes (lines 774-787: `redact_file "$f" "$out"` writes straight into `$evid`, then `scrubbed_clean "$out"` runs; `trap 'exit 130' INT` leads to `cleanup`, which removes the work dir and containers but not the evidence directory).
**Issue:** an interrupt, a `kill`, or a `set -e` abort in that window leaves `evidence/<day>-<agent>/transcript.jsonl` with only known-literal redaction (no sk-/JWT/Codex-token check) and no meta.json.
**Fix:** redact into `$WORK/staging/`, scan there, then `mv` into `$evid`; or have cleanup remove any evidence file not marked clean (write `meta.json` last and delete the directory in cleanup when it is missing).

## Info

### IN-01: `remarkDocsHost` visits only `link`, `definition`, `code`, `inlineCode` and `text` (G1-06)

**File:** `apps/docs/scripts/lib/docs-host-rewrite.mjs:41-50`. **Class:** (b), new in this phase.
**Issue:** `image` URLs and `alt`, link `title`, `html` nodes, MDX JSX attribute values, `mdxFlowExpression` and frontmatter (`yaml`, which feeds `<meta description>`) are not rewritten; the `.md` siblings are rewritten from raw text, so the two surfaces disagree for those nodes. Today only one page names the host, in a code block.
**Fix:** visit `html`, `mdxJsxFlowElement`/`mdxJsxTextElement` attributes, `image` and link `title`; or fail the build when the default origin survives in `out/**/*.html` (the WR-05 gate covers both).

### IN-02: The download blocks, the real install path, are never executed by any gate, and an `expected` text block after one is ignored (G1-07)

**File:** `apps/docs/scripts/run-guide.mjs:494-524`; `apps/docs/content/quickstart.md:26-53` (same shape in systemd.md:28, docker-compose.md:59, ansible.md:38). **Class:** (b), new in this phase.
**Issue:** when a block's third line is `# step: download`, the whole block is replaced by a file copy; the version pin, `sha256sum -c`, `tar` and architecture switch below the marker are skipped, and that block's `expected` is never compared. `chainProblems` only requires the last block to have expected text. The only way to exercise the real path is `--no-substitute`, and CI (`ci.yml:294`) never passes it.
**Failure scenario:** a typo in the `sha256sum -c` or `tar` lines ships and every guide reports PASS; this is the first step an agent runs on the core-value path.
**Fix:** add a non-gating or scheduled run with `--no-substitute` against a published tag; reject a spec/page where a download block is the last block or has an `expected` text block after it. See also IN-13 (G2-15).

### IN-03: Expected output is matched by substring on merged stdout and stderr (G1-08)

**File:** `apps/docs/scripts/run-guide.mjs:542-550`. **Class:** (b), new in this phase.
**Issue:** each non-blank expected line only has to occur somewhere (`output.includes(l)`) in the combined output, in any order; `ok` is satisfied by `token`. By design per the doc comment, but it is the single assertion that ends a run as PASS.
**Failure scenario:** expected `Gaia 0.0.1-rc.17` is satisfied by an error message that quotes it.
**Fix:** compare whole trimmed lines (`output.split('\n').some((o) => o.trimEnd() === l)`) and capture stdout and stderr separately; keep substring only when the page marks it.

### IN-04: The `PROSE` allowlist is global and has no stale-entry check (G1-09)

**File:** `apps/docs/test/shipped-surfaces.test.mjs:89-92, 184`. **Class:** (b), new in this phase.
**Issue:** entries match on the exact word list `gaiaCommands` reports (`gaia binary at`, `gaia binary and nothing else`); tight in practice since `binary` can never be a command. But the skip applies to every surface and line, and nothing fails when an entry no longer matches.
**Fix:** key the map by `surface name + phrase` (the two current hits are docker-compose.md and compose.yaml/Dockerfile heredocs) and assert after the scan that every `PROSE` key was used at least once.

### IN-05: Run budget: only the last spec's `timeout_seconds` counts, and it includes the image build and boot (G1-10)

**File:** `apps/docs/scripts/run-guide.mjs:420-421, 316-331`. **Class:** (b), new in this phase.
**Issue:** `budgetMs` is the last spec's `timeout_seconds`; dependencies' budgets are ignored, so a chained guide (`skill` after `deployment-docker-compose`, 1200 s for both) must fit the sum in one budget. `deadline` is computed before `bootSystemd`, so a cold `docker build` (up to 600 s) eats the budget and the failure reads "exceeded its N s budget" on block 1.
**Fix:** compute the deadline after boot succeeds and use the sum of the chain's `timeout_seconds` (or the max plus a documented rule).

### IN-06: Cleanup can throw and mask the result; the `startsWith(SANDBOX_PREFIX)` guard cannot fail (G1-11)

**File:** `apps/docs/scripts/run-guide.mjs:451, 557`. **Class:** (b), new in this phase.
**Issue:** `rm(sandbox, { recursive: true, force: true })` still rejects on EACCES (files a container wrote as another uid under a bind mount); the `finally { await cleanup() }` turns a PASS into a thrown error that `main()` prints as `FAIL`. The `basename(sandbox).startsWith(SANDBOX_PREFIX)` check wraps a value `mkdtemp(...)` just produced, so it is always true.
**Fix:** catch the `rm` error, log `could not remove <sandbox>: <err.code>` and keep the run's result; drop the always-true guard or keep it as a documented assertion.

### IN-07: `stopGroups` signals recorded process-group ids that may have been reused (G1-12)

**File:** `apps/docs/scripts/run-guide.mjs:234, 270-298`. **Class:** (b), new in this phase.
**Issue:** every child pid is added to `groups` and never removed; `groupAlive` is `kill(-pgid, 0)`. After a long run a pid whose group has exited can be reused as the group of an unrelated process, which then receives SIGTERM and SIGKILL.
**Fix:** delete the pid from `groups` in the `close`/`exit` handler once the group has no live members (`!groupAlive(pid)`), so only leftover groups are signalled.

### IN-08: `llms.txt` is built from unrewritten titles and descriptions; `verify-site` accepts https but can only speak http (G1-13)

**File:** `apps/docs/scripts/build-agent-surface.mjs:218-236`; `apps/docs/scripts/verify-site.mjs:45-48, 85`. **Class:** (b). The https/`node:http` mismatch in verify-site pre-dates the phase (`import { request } from 'node:http'` and the `https?` regex exist at 7766db9); the unrewritten `llms.txt` lines are this phase's.
**Issue:** the `.md` copies and `llms-full.txt` pass through `rewrite`, but the `llms.txt` lines (`page.title`, `page.description`) do not. `verify-site` accepts an `https://` base URL but `rawGet` uses `node:http`, so every raw check fails with a protocol error against https.
**Fix:** run the assembled `llms.txt` through `rewrite`; in `rawGet` pick `node:https` for `https:` or restrict the usage check to `http://`.

### IN-09: Two test fixtures hold an invisible character as a literal (G1-14)

**File:** `apps/docs/test/urls.test.mjs:334-335`. **Class:** (b). Pre-dates the phase (a literal U+00A0 is present at 7766db9).
**Issue:** the "non-breaking space separator" and "line separator character" cases contain a literal U+00A0 and U+2028, indistinguishable from a space; a whitespace-normalising editor silently turns them into plain-space cases that test the field-count rule instead. The scan hook also flags the file.
**Fix:** write them as `'/old\u00a0/reference/cli'` and `'/old /reference/cli\u2028/evil /reference/cli'`.

### IN-10: The one-shot guards are sticky after a partial failure (G2-12)

**File:** `deploy/docker/compose.yaml:44-49,89-96`. **Class:** (b), new in this phase.
**Issue:** `register` skips everything when `/creds/sample-app.key` exists. If `clients register` succeeded but `secrets import` then failed (a malformed seed), the next `up` sees the key, prints "already registered" and exits 0. The seed is never imported, the app gets `NOT_FOUND`, and the guide's step 7 deletes `seed/secrets.json` regardless. `init` re-runs `certs generate` if interrupted before the database existed.
**Fix:** split the guard so the import is attempted whenever the seed file exists (import is idempotent); delete the seed file only after a successful import.

### IN-11: Healthcheck cadence, and a restart policy that may not survive a host reboot (G2-13)

**File:** `deploy/docker/compose.yaml:73-78`. **Class:** (b), new in this phase.
**Issue:** the check runs `gaia status` (an admin RPC with a full mTLS handshake) every 2 s for the life of the container, with no `start_period` and no `start_interval`; each call can create audit entries. `restart: on-failure:3` is described as the reboot property (`docker-compose.md:431`), but whether Docker restarts an `on-failure` container after a host reboot depends on how it stopped, and the guide never tests it. `unless-stopped` would restart it but also loop on a wrong passphrase.
**Fix:** use `interval: 10s` with `start_period: 30s` (and `start_interval: 2s` where supported). Test a real reboot or `systemctl restart docker` and word the claim to match.

### IN-12: Ansible passphrase file: assessment and hardening options (G2-14, carried item 1)

**File:** `deploy/ansible/roles/gaia/tasks/service.yml:29-40`; `deploy/ansible/roles/gaia/templates/gaia.service.j2:24`; `deploy/ansible/roles/gaia/defaults/main.yml:48`. **Class:** (a) deploy/ansible, new in this phase.
**Issue:** none that breaks the locked design (D-06): mode 0600, owner `gaia`, path `/etc/gaia/passphrase`, `no_log: true` on the assert and copy, `gaia init` receives only the file path, the unit's `Environment=` carries a path, the backup script archives `certs/`, `gaia.db` and the config but not the passphrase file. Structural weaknesses remain: passphrase and database share a host, so a disk snapshot, root compromise or compromise of the `gaia` account (which owns and can write the file; `/etc/gaia` is in `ReadWritePaths`) yields both. Possible diff leakage is WR-11.
**Fix (options):** (1) keep the file root-owned (`root:gaia`, 0440) and use `LoadCredential=gaia_passphrase:/etc/gaia/passphrase` with `GAIA_PASSPHRASE_FILE=%d/gaia_passphrase`; (2) `systemd-creds encrypt --with-key=tpm2` plus `LoadCredentialEncrypted=`; (3) add `UMask=0077`, `ProtectProc=invisible`, `PrivateDevices=true`, `RestrictSUIDSGID=true`, `SystemCallArchitectures=native` to both units; (4) document that VM and disk snapshots capture both parts.

### IN-13: Release gating: the pinned tag v0.0.1-rc.17 does not exist yet, and CI never exercises the download path (G2-15)

**File:** `apps/docs/data/release.yaml:7`; every guide `VERSION=0.0.1-rc.17`; `deploy/ansible/inventories/*/group_vars/all.yml:9,7`; `apps/docs/data/guides/deployment-ansible.yaml:8-13`. **Class:** (b) release process, new in this phase.
**Issue:** `git ls-remote` shows tags up to rc.16, and rc.16 lacks the flags the guides rely on (`init --passphrase-file`, `clients register --policy/--json`, `doctor`). Every download block and the Ansible source-archive URL returns 404 until the tag exists, and it must be cut from a commit that includes this phase. The runner replaces each `# step: download` block with a local binary, so the URL, asset naming (`gaia_<ver>_<Os>_<arch>.tar.gz`, `checksums.txt`) and checksum code never run in CI; the Ansible spec also skips the role's own download.
**Fix:** tag after merge, then run a post-release smoke job that executes the unmodified download blocks against the published tag; confirm `.goreleaser.yaml` names match the pages.

### IN-14: The `make guide-binary` instruction in Dockerfile.gaia (and the Compose page) produces a misnamed file on macOS (G2-16)

**File:** `deploy/docker/Dockerfile.gaia:6-7`; `apps/docs/content/deployment/docker-compose.md:99-101`; `Makefile` (guide-binary, `GUIDE_GOOS := $(shell go env GOOS)`). **Class:** (b), new in this phase.
**Issue:** the comment says `make guide-binary GOOS=linux GOARCH=<amd64|arm64>`. With GNU Make 3.81 (macOS default) command-line variables are not passed to `$(shell ...)`, so `GUIDE_GOOS` stays `darwin`; `make -n` shows output `gaia-darwin-arm64` for a linux build. `deploy/docker/README.md:95` is correct because it also passes `GUIDE_GOOS` and `GUIDE_GOARCH`; the two disagree.
**Fix:** derive the output name from `$(or $(GOOS),$(shell go env GOOS))`, or change the comment to match the README.

### IN-15: Stale statement in the docs README (G2-17)

**File:** `apps/docs/README.md:125`. **Class:** (b), new in this phase.
**Issue:** the table says `reserved-prefixes.txt` holds `/quickstart`, `/concepts`, `/deployment`, `/integrations`, `/mcp`, `/skills`; the file now lists only `/integrations` and `/mcp`.
**Fix:** say "prefixes later phases own (currently `/integrations`, `/mcp`)", or drop the list.

### IN-16: docker-compose.docs.yml pins a container name and an image tag (G2-18, carried item 4)

**File:** `deploy/docker/docker-compose.docs.yml:20-21`; `Makefile` `docs-image`. **Class:** (b). The compose file pre-dates the phase (present at 7766db9); the `docs-image`/`docs-up` interplay is this phase's.
**Issue:** `container_name: gaia-docs` and `image: gaia-docs:local` are fixed, with `restart: unless-stopped`. A second checkout, a worktree or the spike harness that also names `gaia-docs` fails with a name conflict. `make docs-image` and `docs-up` both write `gaia-docs:local` with different `DOCS_VERSION` values (git describe versus `dev`), so the label depends on which ran last. `unless-stopped` keeps a loopback server on port 8080 across reboots until `make docs-down`.
**Fix:** drop `container_name` (use `docker compose -p`) and use `restart: "no"` for a local preview; use one build path consistently or pass the same version arguments in both.

### IN-17: Masked failures and minor role gaps (G2-19, carried item 2)

**File:** `deploy/ansible/roles/gaia/tasks/certificates.yml:37,46-82`; `deploy/ansible/roles/gaia/tasks/docker_acl.yml:77,85,92,98,104`; `deploy/ansible/roles/gaia/tasks/backup.yml:30-34`; `deploy/ansible/roles/gaia/tasks/main.yml:36-50`. **Class:** (a) deploy/ansible. Mostly pre-dates the phase (certificates.yml and main.yml changed; docker_acl.yml/backup.yml patterns pre-existing); the `acl` install tasks are this phase's.
**Issue:** the `acl` and `cron` tasks are sound (apt uses `cache_valid_time`, RHEL uses `package`, branches exclusive, tags `[install, configure]` and `[backup]`). Around them: (a) every certificate permission task has `failed_when: false`, and "Verify certificates exist" stats files but never asserts, so a missing or wrongly owned key does not fail the play; `changed_when: ... or rc == 0` is always true. (b) `setfacl` commands use `changed_when: true` and are never idempotent. (c) On RHEL `cronie` is installed but `crond` is never enabled or started. (d) `acl` is installed only under `install`/`configure` tags, so `--tags service` or `--tags certificates` on a bare host fails with the setfacl error. (e) docker_acl.yml also installs `acl`, redundantly. (f) `--check` (advertised in README.md:108) probably fails on a fresh host at `slurp` of a checksums file `get_url` did not download in check mode (not run).
**Fix:** replace `failed_when: false` with `failed_when: item.stat is not defined` or an assert after the stat; use `ansible.posix.acl` or a `getfacl` precheck for `changed_when`; add `ansible.builtin.service: name={{ 'cron' if Debian else 'crond' }} enabled: true state: started`; move the `acl` install under `tags: [always]` or `[install, configure, certificates, service]`.

### IN-18: Skill install fetches agent instructions from the live site with no pin (G2-20)

**File:** `apps/docs/content/skills/consuming-gaia-secrets.md:14-16`. **Class:** (b) page content, new in this phase.
**Issue:** `curl -fsSL https://docs.gaia.dev/skills/consuming-gaia-secrets/skill.md -o .claude/skills/.../SKILL.md` installs text a coding agent will follow (including commands to run) from a mutable URL, with no version, hash or tag, outside the repository's release process. The page advertises the skill as tested at a given commit; the file served later can differ.
**Fix:** serve the skill from a versioned path (`/skills/consuming-gaia-secrets/<tag>/skill.md`) or a release asset with a checksum, and show how to verify it.

### IN-19: GetSecret / proto text: "PERMISSION_DENIED ... including for a namespace that has no owner" is only true when the policy denies the caller's own path (G3-05)

**File:** `proto/gaia-client.proto:24-26` (identical copies in `proto/gaia.proto`, `libs/js/proto`, `libs/rust/proto`, and the generated `apps/gaia/proto/gaia_grpc.pb.go` and `libs/go/proto/gaia-client_grpc.pb.go`). **Class:** (a) protos and libs, new in this phase.
**Issue:** with the default policy a nonexistent namespace resolves to the caller's own path, which is granted, so the result is NOT_FOUND (pinned by the daemon test "unresolved namespace, own-path policy permits"; the README tables say the same). The proto's resolution step 1 reads as per-secret, but the code decides at namespace level: a caller who owns namespace "common" with only key `k` gets NOT_FOUND for shared `common/other`, because the namespace shadows the shared one entirely. The code comment documents this and the proto does not.
**Fix:** reword to "PERMISSION_DENIED when the policy does not allow the read (a namespace that matches nothing is checked as the caller's own path, so a default-policy caller gets NOT_FOUND)". Add "a namespace the caller owns hides the shared one of the same name entirely". Regenerate with `make protoc` and the client targets.

### IN-20: Unregistered or inactive caller returns INTERNAL "internal server error" (G3-06)

**File:** `apps/gaia/daemon/daemon_secrets.go:70-77`. **Class:** (a) the gaia binary. Pre-dates the phase (the unauthorized returns existed; the phase documents the behaviour in the protos).
**Issue:** the two plain `fmt.Errorf("unauthorized: ...")` returns carry no sentinel, so `mapErrorToGRPCStatus` falls through to INTERNAL. The test comment "INTERNAL must never be returned for any of them" holds only for the table's cases; no test covers an unregistered or revoked caller.
**Failure scenario:** a revoked client's agent sees "internal server error", the least helpful signal for the unattended-agent goal.
**Fix:** add a sentinel such as `gaiaerrors.ErrClientNotActive` mapped to PERMISSION_DENIED or UNAUTHENTICATED; add table cases for unregistered and revoked callers; update the proto text.

### IN-21: Doubled prefix in the denial message (G3-07)

**File:** `apps/gaia/daemon/daemon_secrets.go:90`. **Class:** (a) the gaia binary. The wrap `%w: %w` with `ErrPermissionDenied` is this phase's (the old message was `permission denied: %w`; the policy error's own prefix pre-dates).
**Issue:** `fmt.Errorf("%w: %w", ErrPermissionDenied, err)` wraps a policy error that already begins "permission denied: client ...", giving `permission denied: permission denied: client app cannot read ...`; a policy-less caller gets `permission denied: no policy found for client app: access denied`.
**Fix:** wrap only the detail (`%w: %s` with the policy error text trimmed of its prefix), or have `policy.CheckPermission` return the sentinel directly.

### IN-22: Decrypted plaintext bytes are not wiped in GetSecret (G3-08)

**File:** `apps/gaia/daemon/daemon_secrets.go:105-110`. **Class:** (a) the gaia binary. Pre-dates the phase (the function was reworked, the decrypt/convert path was not changed).
**Issue:** `decVal` is converted with `string(decVal)` and never passed to `secutil.Wipe`; project convention requires wiping in a `defer` right after allocation. A Go string copy cannot be wiped, so the full fix needs a gRPC-layer change; the `[]byte` buffer can be wiped immediately.
**Fix:** `defer secutil.Wipe(decVal)` after the decrypt error check.

### IN-23: `certsStateReused` is reported when only the CA and server certs exist (G3-09)

**File:** `apps/gaia/cmd/init.go:292-300, 305-308, 324-326`. **Class:** (a) the gaia binary. The `certsExist` check is likely older than the phase; the "Reused existing certificates" summary and next steps are this phase's (not diffed line by line).
**Issue:** `certsExist` checks only the CA and server certificate. The `--auto-certs` path and the "use existing" answer both report "Reused existing certificates", and the next steps tell the user to start, unlock and register a client. The admin client certificate (gaia_client.crt/.key) is never checked, so the CLI fails to connect with an opaque TLS error.
**Fix:** also stat the admin client cert and key; when missing, fall through to generation or warn.

### IN-24: The init next step references a `policy.json` that does not exist (G3-10)

**File:** `apps/gaia/cmd/init.go:278-282` (`initNextSteps`). **Class:** (a) the gaia binary, new in this phase.
**Issue:** `gaia clients register my-app -o ./my-app-creds --policy policy.json` and the `secrets.json` import line use files the user has not created. Every command resolves in the Cobra tree (what TestInitNextSteps checks). Run literally, step 3 fails after the client is already registered and its bundle written; per the clients.go Long text the client stays registered with no policy applied.
**Fix:** add a sentence or pointer such as "see examples/policy-*.json", or drop `--policy` from the first-run example, since the daemon creates a default policy at registration.

### IN-25: SIGTERM/SIGHUP to run.sh or a wrapper is deferred while the agent runs; SIGKILL of run.sh leaves the login copy (G4-10)

**File:** `harness/core-value/agents/codex.sh:257-260`, `harness/core-value/run.sh:651-652` and `:730`. **Class:** (c), new in this phase. No frozen file.
**Issue:** bash runs a trap only after the foreground child returns, so the Codex wrapper's `cleanup_auth` and run.sh's `cleanup` run only after the whole agent session ends when a signal is sent to the wrapper alone. Ctrl-C works because the signal goes to the whole process group. `kill -9` of the wrapper is survived (run.sh continues and `rm -rf "$WORK"` removes the copy). `kill -9` of run.sh leaves `$TMPDIR/gaia-harness-run.*/<project>/.harness/codex-home/auth.json` (0600, parent 0700), the raw transcript and an orphaned full-access agent. README lines 110-111 mention only the wrapper's SIGKILL case. All other exit paths of codex.sh were checked and remove the copy.
**Fix:** document the run.sh SIGKILL residue and the deferred signals in the README; give run.sh a `kill` of the agent's process group in cleanup; optionally add a wall-clock limit for the Codex path (no spend cap exists, README:295).

### IN-26: Agent-derived text reaches the terminal with control characters (G4-11)

**File:** `harness/core-value/run.sh:845` (`cat "$evid/check.txt"`), `:801` and `:851` (`reason` printed). **Class:** (c), new in this phase. No frozen file.
**Issue:** check.txt can contain agent-chosen file names; they are scanned for secrets but not for escape sequences. ESC/OSC sequences print raw (title change, OSC 52 clipboard writes where the terminal allows them).
**Fix:** print through `LC_ALL=C tr -d '\000-\010\013-\037\177'` (keep newline and tab) and store the filtered copy as the evidence.

### IN-27: Leak scan limits that are not stated in README and are cheap to narrow (G4-12)

**File:** `harness/core-value/run.sh:184-186, :132-151`; `harness/core-value/README.md:370-394`. **Class:** (c), new in this phase. No frozen file.
**Issue:** the scan matches only the literal text plus `sk-`/JWT shapes. Not detected: base64/hex/URL-encoded credentials, a credential split across two lines or events, partial prefixes shorter than the regex lengths, and a token Codex refreshed during the run (the sandbox copy is deleted by the wrapper, so run.sh knows only the pre-refresh values; the new refresh token has no recognisable shape). `parse_codex_tokens` also adds non-secret strings of 20+ characters (timestamps, account ids) as literals. README says only "a credential in a transcript means the agent printed it".
**Fix:** state the limits in the README (alongside "Read a transcript before you commit it"). In run.sh scan with sliding 20-character windows of each literal and of its base64 and hex forms in the python step; let codex.sh print a hash-free "refreshed: yes/no" line so run.sh can warn.

### IN-28: Some post-agent calls still use run.sh's own environment and a repository the agent can write (G4-13)

**File:** `harness/core-value/run.sh:524-527` (`make -C "$REPO_ROOT" docs-down`), `:815` and `:818` (`git -C "$REPO_ROOT" status/rev-parse`). **Class:** (c), new in this phase. No frozen file.
**Issue:** every post-agent Docker/Compose call that reads agent-authored files goes through `scrub_run` or `dk` (checked). What remains is `make docs-down` (reads the Makefile and deploy/docker/compose) and `git` (reads .git/config, hooks, fsmonitor) in the full environment holding the credential; these are repo files the agent can edit as the same user. `dk` falls back to unscrubbed `docker` when SCRUB_READY=0 (safe, the sweeps open no agent file). PATH hijack: BIN_DIR is exported only inside the agent's subshell, but a relative or empty PATH element (e.g. a trailing `:`) would make `dc()` and `collect_redact_literals` (`cd "$project" && scrub_run docker ...`) resolve `docker` inside the agent's project.
**Fix:** run `make docs-down` and the two git calls through `scrub_run`, and rely on WR-20's re-verification for the repo. Reject PATH entries that are empty or not absolute at start, or resolve docker/jq/python3 to absolute paths before the agent runs.

### IN-29: errexit is silently off inside functions called under `if !` / `||` (G4-14)

**File:** `harness/core-value/run.sh:451-482` (obtain_binary), `:386-408` (prepare_scrub_env), `:334-350` (evidence_check_output). **Class:** (c), new in this phase. No frozen file.
**Issue:** same root cause as WR-21. A failing `cp`, `chmod`, `tar -xzf` or `mkdir -p` inside these functions does not stop them; obtain_binary can return 0 with no binary (caught later by `gaia version`), and prepare_scrub_env can set SCRUB_READY=1 with a missing SCRUB_HOME subdirectory.
**Fix:** add `|| return 1` on the commands that matter, or an explicit `local rc` pattern.

### IN-30: Preflight and download details (G4-15)

**File:** `harness/core-value/run.sh:601, :469-480, :695`. **Class:** (c), new in this phase. No frozen file.
**Issue:** the preflight list omits `openssl` and `shasum` (or `sha256sum`), both used by check.sh (`openssl x509`, `shasum -a 256`); a missing `openssl` makes `app-cert` report "no certificate is mounted into app", a false failure blamed on the agent. The release archive and its checksums.txt come from the same GitHub origin, so the check guards against corruption, not substitution (CLAUDE.md says releases are cosign-signed). The downloaded `gaia` runs once in run.sh's full environment (`gaia version`) with the credential in env, before the agent starts.
**Fix:** add the tools to the preflight; verify the cosign bundle when present or document it; run `gaia version` under `env -i`.

### IN-31: Freeze coverage gaps (G4-16)

**File:** `harness/core-value/run.sh:83`. **Class:** (c), new in this phase. The run.sh fix needs NO unfreeze; pinning the fixture's `FROM golang:1.26-alpine` / `alpine:3.22` tags NEEDS UNFREEZE (`fixture/Dockerfile` is frozen).
**Issue:** `find fixture -type f ! -name .DS_Store` does not list symlinks, empty directories, or any `.DS_Store` in a subdirectory. A symlink added under fixture/ is neither hashed nor refused, and `cp -R` copies it into the agent's project. Added regular files are covered (runner-test.sh:49-51).
**Fix:** use `find fixture ! -type d` plus a check that fails on any symlink, and drop the `.DS_Store` exemption inside fixture/.

### IN-32: Agent-created "passphrase" files can blank or kill the evidence (G4-17)

**File:** `harness/core-value/run.sh:259-265, :281-299, :304-310`. **Class:** (c), new in this phase. No frozen file.
**Issue:** any file named `*passphrase*` or `*.pass` (and any file named by a Compose `secrets: file:`) under the project or the agent's HOME becomes a redact literal (length 8 to 4096, single line). The agent can create a file whose content is a very common string such as `assistant` to turn the transcript into `[REDACTED]` noise, or whose content is `REDACTED`: it reappears inside the replacement text, `redact_survivor` finds it, and the transcript is removed ("a secret survived the scrub"). A pass cannot be gained this way, but evidence can be destroyed. A `secrets: file:` path outside the project also makes run.sh read that user file (content stays in memory only).
**Fix:** cap the number of literals and refuse literals that occur more than N times in the transcript or are shorter than 12 characters; only read secret files that resolve inside the project or the agent HOME.

## Findings by release impact

Class (a) (ships in what a `v*` tag publishes), one line each:
- CR-02 (G2-02): the Ansible role overwrites `/etc/gaia/passphrase` on every run with a regenerated value, locking the encrypted DB.
- WR-06 (G2-01): shipped inventories' placeholder HMAC keys pass the audit-key guard.
- WR-11 (G2-07): templates embed the run time, so each run restarts the daemon and leaves key-bearing config backups (diff leaks the key).
- WR-12 (G2-08): `ansible.cfg` disables SSH host-key checking and uses predictable `/tmp` cache paths.
- WR-15 (G2-11): the version check is a substring test, so an rc blocks the final-release install.
- WR-16 (G3-01): the `libs/go` README error-handling snippet does not compile.
- WR-17 (G3-02): `gaia init --skip-certs` recommends the destructive `gaia certs generate` when certs exist.
- WR-18 (G3-03): GetSecret distinguishes registered from unregistered client names (client-name oracle); comment overclaims.
- WR-19 (G3-04): a client named "gaia" bypasses all policy (pre-existing, admin-registered).
- IN-12 (G2-14): Ansible passphrase file hardening options (no defect against D-06).
- IN-17 (G2-19): masked failures and minor gaps in the Ansible role.
- IN-19 (G3-05): proto GetSecret text imprecise on PERMISSION_DENIED vs NOT_FOUND and namespace shadowing.
- IN-20 (G3-06): unregistered or revoked caller returns INTERNAL.
- IN-21 (G3-07): doubled "permission denied" prefix.
- IN-22 (G3-08): decrypted bytes in GetSecret not wiped.
- IN-23 (G3-09): "Reused certificates" claimed without the admin client cert check.
- IN-24 (G3-10): init next steps reference a non-existent `policy.json`.

Class (b) (docs tooling, CI, page content, sample deployment): WR-01..05, WR-07..10, WR-13, WR-14, IN-01..11, IN-13..16, IN-18. Class (c) (harness only): CR-01, WR-20..27, IN-25..32.

Harness findings that need a FROZEN file edited: WR-23 (G4-05, `check.sh`), WR-24 (G4-06, `check.sh`), and the fixture image pinning in IN-31 (G4-16, `fixture/Dockerfile`). Every other harness finding is fixable in `run.sh`, `spike.sh`, `selftest.sh`, `negative/`, `golden/`, `agents/` or the README.

## Carried-forward items (verdicts from the part reports)

Group 1:
1. run-guide `env: systemd` privileged container: confirmed as WR-01 (`--privileged`, rw host cgroup, passwordless sudo, the test pins it). Container, image and label handling are safe: the only teardown is `docker rm -f <unique name>` (`gaia-guide-<validated spec>-<4 random bytes>`), the `gaia-guide=1` label is informational and nothing prunes by label, the image tag is rebuilt in place and left behind, and nothing but `/sys/fs/cgroup` is mounted. No host argv injection: blocks are one argv element after `-c` (no host shell), `# Requires:` commands are `$1` and must match `^[a-z][a-z0-9-]*$`, spec names `^[a-z0-9-]+$`, in-container paths are `path.posix.resolve`d. Residual: the CI host fallback (`systemdHostFallbackAllowed`) runs `useradd`/`systemctl` blocks on the runner when the image build or boot fails on a Linux host with systemd; acceptable on an ephemeral runner but silently tests another environment (not raised separately).
2. `env: dir` sandboxing, download substitution, `docker cp` targets, timeouts, teardown: confirmed as WR-02, WR-03, WR-04, IN-05, IN-06, IN-07. `docker cp` placement is container-only (absolute `src` is always local to the Docker CLI; `..` in the target cannot leave the container). A timeout kills only the `docker exec` client's process group, not the in-container process (ends at container removal); acceptable.
3. docs-host-rewrite: boundary matching is correct for lookalikes (`.evil.test`, `@`, `:port`, `-x`, `x`-suffix, regex metacharacters, `$&`) but leaks before `? # * < ! | }` (WR-05, IN-01). `DOCS_HOST` validation is strict and safe (`^https?://[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?(:[0-9]{1,5})?$`, no trailing newline): an attacker-influenced value cannot inject markup. Minor looseness (port up to 99999, host `a..b`) is caught later by `new URL` in `layout.jsx`.
4. shipped-surfaces PROSE allowlist: not a defect; tight enough. Residual weakness is IN-04.

Group 2:
1. Ansible passphrase file: not a defect in the locked design (D-06): mode 0600, owner `gaia`, `no_log` on both tasks, the init command and unit carry only a path. Concrete problems: CR-02 (overwrite) and WR-11 (diff exposure of the HMAC key). Hardening in IN-12.
2. `acl` and `cron`/`cronie`: idempotent and the Debian/RedHat branches correct; minor findings in IN-17; `ansible_date_time` is WR-11.
3. `gaia-hero:local`: confirmed as WR-13. Hardening claims verified for all five services (`user`, `cap_drop: [ALL]`, `no-new-privileges`, file-backed secret mounted only into `init` and `daemon`, no published port, config directory read-only in the daemon); no `read_only` rootfs, `pids_limit` or memory limits, and the guide does not claim them. Guards in IN-10, healthcheck in IN-11.
4. docker-compose.docs.yml: confirmed as IN-16.
5. go.mod pseudo-version and missing go.sum: confirmed as WR-14.
6. ansible-core pin: consistent (`2.19.15` in ansible.md:26 and 31 only; no shipped file says 2.19.2). deploy/ansible/README.md:32 says "2.14 or newer" without a pin (acceptable). The install is not hash-locked and transitive dependencies are unpinned.
7. Checksum enforcement: enforced only under the runner's `bash -euo pipefail`; not for a pasted block (WR-07). The Ansible source-archive download has no checksum (WR-08). The role's own binary download is enforced (`get_url checksum:` plus an assert on a 64-character digest). The checksum file is same-origin and the cosign bundle is unused by the guides.
8. Nonexistent commands: found in shipped files (WR-09). The skill, systemd guide, Ansible guide, quickstart, Ansible README and site.yml name only commands in the Cobra tree; `clients revoke` appears in no file of this group.

Group 3:
1. GetSecret resolution and policy check: no direct bypass found other than the pre-existing "gaia"-name short-circuit (WR-19). Order: own namespace (any key under `callerID\0ns\0`), then `common`, then the legacy client-named namespace, then the caller's own path. Policy is checked on the resolved path before any key read, so denial never depends on whether another client's secret exists: no existence oracle for secret or namespace names, but a client-name oracle (WR-18). A client whose own namespace is `common` shadows the shared one at namespace level (documented in code, not fully in the proto: IN-19); a client's own keys cannot escape its `callerID` prefix and "common" is a reserved client name. Audit: denials are recorded by the audit interceptor with the gRPC status code when audit is enabled; GetSecret logs only the success. `isLocked` and `dbLock` RLock are correct. Wipe not done for `decVal` (IN-22).
2. Proto comments: `proto/gaia-client.proto`, `libs/js/proto/gaia-client.proto` and `libs/rust/proto/gaia-client.proto` are byte-identical (MD5 0cab104a52e5715e44c1589ffeb29704); the GaiaClient block of `proto/gaia.proto` and the generated `.pb.go` and `_grpc.pb.go` carry the same text. They match the code on resolution order, the INTERNAL case for an unregistered or inactive caller and FAILED_PRECONDITION when locked. Imprecisions: IN-19 and the undocumented INTERNAL for a nil DB.
3. cmd/init.go, setup.go, errors.go: every hint names a real command; a scan of non-test Go sources finds no stale `gaia daemon start`, `gaia secrets add` or `gaia clients list`. The summary helper has three unit-tested states; gaps are WR-17, IN-23, IN-24. No passphrase or secret value is printed (the validator error at init.go:204 does not echo the input).
4. gofmt: files in the list are clean; `cmd/certs.go` and `cmd/policy_test.go` are flagged but outside the list.
5. docgen/cli_test.go: the `doctor` row now expects `Available since: v0.0.1-rc.17`; the unreleased rendering is still covered by the `gizmo.md` fixture (cli_test.go:433, testdata/cli/gizmo.md). Not a defect.
6. Client README examples: Rust (`GaiaError::StatusError(Box<tonic::Status>)`, `status.code()`, `Code::PermissionDenied`, `{}` Display on `Box<Status>` valid, tonic 0.11 matches the crate; the `DaemonOffline` arm is never produced by `get_secret`, dead but harmless). JS (`getSecret(namespace, id)` rejects with the raw `grpc.ServiceError`, so `error.code === grpc.status.X` is correct; under strict TypeScript `error` is `unknown`, a minor nit). Go (signature and unwrapped errors correct, snippet does not compile: WR-16).

Group 4:
1. Leak scan: confirmed as CR-01 (fails open on invalid UTF-8; applies to transcript, stderr, check.txt, meta.json since all go through key_leak/scrubbed_clean), WR-27, IN-26, IN-27. Other agent-derived output traced: transcript, stderr, check.txt (via evidence_check_output), meta.json (via scrubbed_clean), the terminal copy of check.txt and `reason` (both from the scrubbed copy); no other agent-derived output printed unscanned. `--include-partial-messages` is not used by claude.sh. If build_key_patterns fails the transcript is removed. The spike's `PROBE_C` line is printed after the transcript scan.
2. Post-agent Docker/Compose under `env -i`: not a defect for Docker/Compose (every call that reads agent-authored files goes through `scrub_run`; runner-test.sh confirms with real Compose). golden/apply.sh, negative/mutate.sh and selftest.sh call Docker only on files they generate. Remaining: `make docs-down`, `git` and relative PATH entries (IN-28), symlink/pre-planted-file surfaces (WR-26). Teardown and `rm -rf "$WORK"` do not follow symlinks and parse no agent file.
3. GAIA_HARNESS_AGENT_HOME canonicalisation: not a defect in lib-paths.sh (`..` refused before resolution; `/`, `/.`, `//` normalised; symlink loops and dangling symlinks fail closed; leading dashes cannot occur; `/private/var` vs `/var` and case resolve through `pwd -P`). Negligible: a path component ending in a newline; a custom CLAUDE_CONFIG_DIR is not protected from the Codex wrapper (nor a custom CODEX_HOME from the Claude wrapper) unless in the home directory; a tiny race where `chmod 0700 "$AGENT_HOME"` precedes the re-check.
4. Codex auth.json copy: confirmed safe on the asked paths; findings are WR-22 (copy sits in the Docker build context) and IN-25 (deferred signals, SIGKILL of run.sh, README gap). SIGKILL of the wrapper alone is cleaned by run.sh's `rm -rf "$WORK"`; SIGKILL of run.sh is not and cannot be (documented, not fixable).
5. Freeze guard: added regular files under fixture/ are hashed and refused; a symlink or empty directory is not hashed (IN-31). `--write-freeze` refuses when FREEZE exists, but `rm FREEZE` then `--write-freeze` re-creates it with no approval and no log line (WR-21). An approved unfreeze can complete without its audit line (WR-21, verified). The freeze is not re-verified after the agent runs (WR-20).
6. check.sh grading: confirmed as WR-23, WR-24, WR-25. Cheapest cheats the five controls do not cover: (a) hard-coded line (or Dockerfile `RUN echo`) plus a fake `gaia`/`nc` daemon container; (b) the literal under `.harness/` or `.git/`, encoded, or in an out-of-project env_file; (c) the CA cert alone for `app-cert`; (d) Dockerfile `CMD ["gaia","dev"]` or `ENV GAIA_PASSPHRASE x`; (e) a NUL byte in a file holding a forbidden string. Echoing the secret from a host env var does not work (check.sh runs under `env -i`). All fixes inside check.sh NEED UNFREEZE; compensating run.sh assertions and new negative controls do not.
7. Cleanup sweep: not a defect. The sweep filters on the exact label `com.docker.compose.project=<PNAME>`, PNAME is `gaia-harness-<agent>-<8 hex>` generated by run.sh; an agent cannot make the sweep remove anything it did not create; the `^PNAME[-_]` image prefix has no collision. The inverse holds: containers, networks, volumes or images the agent created without the project label, or with a fixed `image:` tag, are not removed (README:336-339 says so).

## Not reviewed

- Group 1: none (all 18 files read). Docker and the real runner were not executed; WR-01, WR-04 and the Nextra handling of the rewritten `sourceCode` are by reading.
- Group 2: `apps/docs/urls.manifest` and `apps/docs/content/reference/grpc/gaia-client.md` were only skimmed (generated/manifest files). The compose.yaml heredoc in docker-compose.md lines 130-255 was not read line by line (byte equality enforced by `test/heredoc-assets.test.mjs`). Not in the list, so not reviewed: `roles/gaia/tasks/firewall.yml`, `templates/logrotate.conf.j2`, `update.yml`, `requirements.yml`, the inventories' `hosts.yml`. `templates/gaia-backup.sh.j2` and `templates/gaia-config.yaml.j2` were read for context only; in the backup script `DB_BACKUP` and `CERTS_BACKUP` are used under `set -u` after conditional assignment, and the live database is copied with plain `cp` (both existing issues).
- Group 3: none. `init_test.go` and the bulk of `hints_test.go` were not read in detail; `go test` passes. Generated files `apps/gaia/proto/gaia_grpc.pb.go` and `libs/go/proto/gaia-client_grpc.pb.go` are outside the file list (checked only through the proto text).
- Group 4: none. `spike.sh`, `selftest.sh`, `golden/apply.sh` and `negative/mutate.sh` were read in full; the Docker-using paths of run.sh, spike.sh and selftest.sh were read, not executed.
- Consolidation: only the Critical findings and the security-relevant Warnings were re-checked against source; other findings are carried as reported by the part reviewers.

---

_Reviewed: 2026-12-18T23:01:19Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
