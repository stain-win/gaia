---
phase: 03
review: 03-REVIEW.md
titles: json
findings:
  - id: CR-01
    severity: critical
    disposition: open
    title: "The harness leak scan fails open when a file holds an invalid UTF-8 byte (G4-01)"
  - id: CR-02
    severity: critical
    disposition: open
    title: "The Ansible role overwrites a working passphrase file on every run, and the guide regenerates the passphrase on every run (G2-02) - UPGRADED from Warning"
  - id: WR-01
    severity: warning
    disposition: open
    title: "The systemd guide container is `--privileged` with the host cgroup tree mounted rw, and the guide user has passwordless sudo (G1-01)"
  - id: WR-02
    severity: warning
    disposition: open
    title: "`env: dir` runs page blocks on the host with the caller's full environment; HOME and cwd are the only isolation (G1-02)"
  - id: WR-03
    severity: warning
    disposition: open
    title: "`# step: download` destinations are not confined to the sandbox in `env: dir` (G1-03)"
  - id: WR-04
    severity: warning
    disposition: open
    title: "Signal handling: the signal-path cleanup is not awaited by the main flow, and nothing stops the block loop (G1-04)"
  - id: WR-05
    severity: warning
    disposition: open
    title: "`rewriteDefaultHost` leaves the default host in place before `?`, `#`, `*`, `<`, `!`, `|`, `}` and the like, and no gate checks the built output (G1-05)"
  - id: WR-06
    severity: warning
    disposition: open
    title: "The shipped inventories defeat the audit HMAC key guard (G2-01)"
  - id: WR-07
    severity: warning
    disposition: open
    title: "Checksum verification is not enforced when a reader pastes the download block into a terminal (G2-03)"
  - id: WR-08
    severity: warning
    disposition: open
    title: "The Ansible guide runs an unverified source archive as root, and the checksum is same-origin (G2-04)"
  - id: WR-09
    severity: warning
    disposition: open
    title: "Shipped pages name commands that do not exist: `gaia clients list` and `gaia secrets list` (G2-05)"
  - id: WR-10
    severity: warning
    disposition: open
    title: "The Ansible guide fails on a fresh Debian/Ubuntu machine: `python3-venv` is missing, and sudo is assumed to be passwordless (G2-06)"
  - id: WR-11
    severity: warning
    disposition: open
    title: "A re-run is not idempotent: templates embed the run time, so every play restarts the daemon and writes another config backup that holds the HMAC key (G2-07)"
  - id: WR-12
    severity: warning
    disposition: open
    title: "ansible.cfg disables SSH host-key checking and puts the fact cache and retry files in `/tmp` for a play that sends the master passphrase (G2-08)"
  - id: WR-13
    severity: warning
    disposition: open
    title: "compose.yaml tags its image with the global name `gaia-hero:local`, so any other project or guide run retags it (G2-09)"
  - id: WR-14
    severity: warning
    disposition: open
    title: "The sample app build is not reproducible or verifiable, and the page misdescribes the pin (G2-10)"
  - id: WR-15
    severity: warning
    disposition: open
    title: "The Ansible install check uses a substring match on the version output, so a final release is skipped when an rc is installed (G2-11)"
  - id: WR-16
    severity: warning
    disposition: open
    title: "Go README error-handling snippet does not compile (G3-01)"
  - id: WR-17
    severity: warning
    disposition: open
    title: "`gaia init --skip-certs` over an existing certs directory prints \"Not generated ... Run: gaia certs generate\" (G3-02)"
  - id: WR-18
    severity: warning
    disposition: open
    title: "GetSecret leaks which names are registered clients; the code comment overclaims (G3-03)"
  - id: WR-19
    severity: warning
    disposition: open
    title: "A client named \"gaia\" bypasses all policy, including the legacy cross-client branch (G3-04)"
  - id: WR-20
    severity: warning
    disposition: open
    title: "The freeze is checked once, before the agent runs, and never again; the agent can edit check.sh and run.sh (G4-02)"
  - id: WR-21
    severity: warning
    disposition: open
    title: "An approved unfreeze can complete without the audit line (G4-03)"
  - id: WR-22
    severity: warning
    disposition: open
    title: "The Codex login copy and the agent CLI config live inside the project directory, which is the Docker build context (G4-04)"
  - id: WR-23
    severity: warning
    disposition: open
    title: "check.sh `literal` and `forbidden` scans can be bypassed cheaply (G4-05)"
  - id: WR-24
    severity: warning
    disposition: open
    title: "check.sh can pass an app that never used Gaia (G4-06)"
  - id: WR-25
    severity: warning
    disposition: open
    title: "Four of check.sh's nine assertion ids have no negative control (G4-07)"
  - id: WR-26
    severity: warning
    disposition: open
    title: "Pre-planted symlinks in the work dir let a lingering agent process make run.sh read or write outside it (G4-08)"
  - id: WR-27
    severity: warning
    disposition: open
    title: "A Ctrl-C (or any abort) between redact_file and the second scan leaves an unscanned file in evidence/ (G4-09)"
  - id: IN-01
    severity: info
    disposition: open
    title: "`remarkDocsHost` visits only `link`, `definition`, `code`, `inlineCode` and `text` (G1-06)"
  - id: IN-02
    severity: info
    disposition: open
    title: "The download blocks, the real install path, are never executed by any gate, and an `expected` text block after one is ignored (G1-07)"
  - id: IN-03
    severity: info
    disposition: open
    title: "Expected output is matched by substring on merged stdout and stderr (G1-08)"
  - id: IN-04
    severity: info
    disposition: open
    title: "The `PROSE` allowlist is global and has no stale-entry check (G1-09)"
  - id: IN-05
    severity: info
    disposition: open
    title: "Run budget: only the last spec's `timeout_seconds` counts, and it includes the image build and boot (G1-10)"
  - id: IN-06
    severity: info
    disposition: open
    title: "Cleanup can throw and mask the result; the `startsWith(SANDBOX_PREFIX)` guard cannot fail (G1-11)"
  - id: IN-07
    severity: info
    disposition: open
    title: "`stopGroups` signals recorded process-group ids that may have been reused (G1-12)"
  - id: IN-08
    severity: info
    disposition: open
    title: "`llms.txt` is built from unrewritten titles and descriptions; `verify-site` accepts https but can only speak http (G1-13)"
  - id: IN-09
    severity: info
    disposition: open
    title: "Two test fixtures hold an invisible character as a literal (G1-14)"
  - id: IN-10
    severity: info
    disposition: open
    title: "The one-shot guards are sticky after a partial failure (G2-12)"
  - id: IN-11
    severity: info
    disposition: open
    title: "Healthcheck cadence, and a restart policy that may not survive a host reboot (G2-13)"
  - id: IN-12
    severity: info
    disposition: open
    title: "Ansible passphrase file: assessment and hardening options (G2-14, carried item 1)"
  - id: IN-13
    severity: info
    disposition: open
    title: "Release gating: the pinned tag v0.0.1-rc.17 does not exist yet, and CI never exercises the download path (G2-15)"
  - id: IN-14
    severity: info
    disposition: open
    title: "The `make guide-binary` instruction in Dockerfile.gaia (and the Compose page) produces a misnamed file on macOS (G2-16)"
  - id: IN-15
    severity: info
    disposition: open
    title: "Stale statement in the docs README (G2-17)"
  - id: IN-16
    severity: info
    disposition: open
    title: "docker-compose.docs.yml pins a container name and an image tag (G2-18, carried item 4)"
  - id: IN-17
    severity: info
    disposition: open
    title: "Masked failures and minor role gaps (G2-19, carried item 2)"
  - id: IN-18
    severity: info
    disposition: open
    title: "Skill install fetches agent instructions from the live site with no pin (G2-20)"
  - id: IN-19
    severity: info
    disposition: open
    title: "GetSecret / proto text: \"PERMISSION_DENIED ... including for a namespace that has no owner\" is only true when the policy denies the caller's own path (G3-05)"
  - id: IN-20
    severity: info
    disposition: open
    title: "Unregistered or inactive caller returns INTERNAL \"internal server error\" (G3-06)"
  - id: IN-21
    severity: info
    disposition: open
    title: "Doubled prefix in the denial message (G3-07)"
  - id: IN-22
    severity: info
    disposition: open
    title: "Decrypted plaintext bytes are not wiped in GetSecret (G3-08)"
  - id: IN-23
    severity: info
    disposition: open
    title: "`certsStateReused` is reported when only the CA and server certs exist (G3-09)"
  - id: IN-24
    severity: info
    disposition: open
    title: "The init next step references a `policy.json` that does not exist (G3-10)"
  - id: IN-25
    severity: info
    disposition: open
    title: "SIGTERM/SIGHUP to run.sh or a wrapper is deferred while the agent runs; SIGKILL of run.sh leaves the login copy (G4-10)"
  - id: IN-26
    severity: info
    disposition: open
    title: "Agent-derived text reaches the terminal with control characters (G4-11)"
  - id: IN-27
    severity: info
    disposition: open
    title: "Leak scan limits that are not stated in README and are cheap to narrow (G4-12)"
  - id: IN-28
    severity: info
    disposition: open
    title: "Some post-agent calls still use run.sh's own environment and a repository the agent can write (G4-13)"
  - id: IN-29
    severity: info
    disposition: open
    title: "errexit is silently off inside functions called under `if !` / `||` (G4-14)"
  - id: IN-30
    severity: info
    disposition: open
    title: "Preflight and download details (G4-15)"
  - id: IN-31
    severity: info
    disposition: open
    title: "Freeze coverage gaps (G4-16)"
  - id: IN-32
    severity: info
    disposition: open
    title: "Agent-created \"passphrase\" files can blank or kill the evidence (G4-17)"
open: 61
total: 61
recorded: 2026-12-18T23:05:02.341Z
---

# Phase 03: Code Review Disposition

| Finding | Severity | Disposition | Source |
|---------|----------|-------------|--------|
| CR-01 | critical | open | - |
| CR-02 | critical | open | - |
| WR-01 | warning | open | - |
| WR-02 | warning | open | - |
| WR-03 | warning | open | - |
| WR-04 | warning | open | - |
| WR-05 | warning | open | - |
| WR-06 | warning | open | - |
| WR-07 | warning | open | - |
| WR-08 | warning | open | - |
| WR-09 | warning | open | - |
| WR-10 | warning | open | - |
| WR-11 | warning | open | - |
| WR-12 | warning | open | - |
| WR-13 | warning | open | - |
| WR-14 | warning | open | - |
| WR-15 | warning | open | - |
| WR-16 | warning | open | - |
| WR-17 | warning | open | - |
| WR-18 | warning | open | - |
| WR-19 | warning | open | - |
| WR-20 | warning | open | - |
| WR-21 | warning | open | - |
| WR-22 | warning | open | - |
| WR-23 | warning | open | - |
| WR-24 | warning | open | - |
| WR-25 | warning | open | - |
| WR-26 | warning | open | - |
| WR-27 | warning | open | - |
| IN-01 | info | open | - |
| IN-02 | info | open | - |
| IN-03 | info | open | - |
| IN-04 | info | open | - |
| IN-05 | info | open | - |
| IN-06 | info | open | - |
| IN-07 | info | open | - |
| IN-08 | info | open | - |
| IN-09 | info | open | - |
| IN-10 | info | open | - |
| IN-11 | info | open | - |
| IN-12 | info | open | - |
| IN-13 | info | open | - |
| IN-14 | info | open | - |
| IN-15 | info | open | - |
| IN-16 | info | open | - |
| IN-17 | info | open | - |
| IN-18 | info | open | - |
| IN-19 | info | open | - |
| IN-20 | info | open | - |
| IN-21 | info | open | - |
| IN-22 | info | open | - |
| IN-23 | info | open | - |
| IN-24 | info | open | - |
| IN-25 | info | open | - |
| IN-26 | info | open | - |
| IN-27 | info | open | - |
| IN-28 | info | open | - |
| IN-29 | info | open | - |
| IN-30 | info | open | - |
| IN-31 | info | open | - |
| IN-32 | info | open | - |

Dispositions: `open` (recorded, not yet triaged), `fixed`, `skipped`, `deferred`.
Set `deferred` by hand and put the reason in the Source cell; both are preserved. A `|` in the reason is kept as prose and escaped on the next run.
Re-running the gate keeps every row it can. A row the current review no longer reports is kept and its Source cell flagged, so a finding does not leave this record silently. ONE exception: when a finding id is REUSED by a different finding, the earlier decision cannot keep a row — the id is taken — and it is dropped. A RECORDED decision (anything but `open`) is named on the console when that happens; a row still at `open` is replaced silently, because `open` records no decision to lose.
