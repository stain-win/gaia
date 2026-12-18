# Phase 3: Hero Deployment & Core-Value Proof - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-18
**Phase:** 3-Hero Deployment & Core-Value Proof
**Areas discussed:** Hero stack shape, Quickstart route, Core-value test protocol, Skill delivery & docs host

---

## Hero stack shape

### First run: empty volume to initialized, unlocked daemon

| Option | Description | Selected |
|--------|-------------|----------|
| One-shot init service | Separate `init` service runs `gaia init --passphrase-file` once; daemon depends on it; daemon image stays plain `gaia start` | ✓ |
| Entrypoint script in the daemon image | Entrypoint checks for a database, inits if missing, then starts | |
| Documented explicit step | Reader runs `docker compose run --rm daemon gaia init ...` before `up` | |
| You decide | Leave to research and planning | |

**User's choice:** One-shot init service

### Passphrase file source

| Option | Description | Selected |
|--------|-------------|----------|
| Reader generates it, Compose `secrets:` mounts it | Guide's first command generates a `0600` file outside the repo; file-backed Compose secret; systemd uses a `0600` file | ✓ |
| Plain bind mount of a host file | Same file, ordinary read-only bind volume | |
| Init service generates it | Generated into a named volume on first run | |
| You decide | Leave to research and planning | |

**User's choice:** Reader generates it, Compose `secrets:` mounts it
**Notes:** The option text flagged that container user/ownership must satisfy the Phase 1 owner check; recorded as a research question.

### What consumes the secret

| Option | Description | Selected |
|--------|-------------|----------|
| A tiny sample app service with mounted certs | One-shot registration into a shared volume, app mounts bundle read-only and fetches a seeded secret | ✓ |
| `gaia exec` wrapping a trivial command | No client library; container runs `gaia exec` | |
| CLI fetch only | Admin `gaia secrets get` | |
| You decide | Leave to research and planning | |

**User's choice:** A tiny sample app service with mounted certs

### Sample app language

| Option | Description | Selected |
|--------|-------------|----------|
| Go, ~30 lines, using libs/go | Single `main.go`; same toolchain as the daemon image; Phase 4 Go reference grows from it | ✓ |
| Node script using libs/js | Single `.mjs`; adds a Node image | |
| Language-neutral: `gaia exec` + shell | No client library in the hero | |
| You decide | Leave to research and planning | |

**User's choice:** Go, ~30 lines, using libs/go

**Area close:** User chose "Next area". The systemd/Ansible/playground handling and WR-04 were raised later under Core-value test protocol.

---

## Quickstart route

### Path from empty directory to fetched secret

| Option | Description | Selected |
|--------|-------------|----------|
| Safe mode, local binary, passphrase file | init → start → add secret → register + policy → fetch; mirrors the gated e2e chain | ✓ |
| `gaia dev` (unsafe mode) | Fewest commands; permanently unsafe database | |
| Docker Compose hero stack | `docker compose up`; overlaps the Docker guide | |
| Safe-mode main path, `gaia dev` as a signposted aside | Safe chain plus a callout | |

**User's choice:** Safe mode, local binary, passphrase file

### Getting the binary

| Option | Description | Selected |
|--------|-------------|----------|
| Release download into the working directory, run as `./gaia` | Checksum verified; PATH cannot shadow; version checked | ✓ |
| Build from source (`make build`) | Needs Go and protoc | |
| Both, as tabs | Download / build tabs | |
| You decide | Leave to research and planning | |

**User's choice:** Release download into the working directory, run as `./gaia`

### Final fetch

| Option | Description | Selected |
|--------|-------------|----------|
| `gaia exec` with the registered client bundle | Real client path, no toolchain | ✓ |
| Client-library snippet | Real application code; overlaps Phase 4 | |
| Admin `gaia secrets get` | Admin identity only | |
| You decide | Leave to research and planning | |

**User's choice:** `gaia exec` with the registered client bundle

### Keeping hand-written commands true

| Option | Description | Selected |
|--------|-------------|----------|
| Commands are extracted from the page and executed in CI | Page is the test script; settles the cold-start blocker as a CI job | ✓ |
| Separate script kept in sync by review | Hand-written smoke script | |
| Manual cold-start run at phase verification only | No CI | |
| You decide | Leave to research and planning | |

**User's choice:** Commands are extracted from the page and executed in CI

**Area close:** User chose "Next area", accepting the planner note that CI swaps only the download step for the freshly built binary.

---

## Core-value test protocol

### The "fresh project"

| Option | Description | Selected |
|--------|-------------|----------|
| A small pre-made fixture app that reads one env var | Committed Go fixture; task is to deploy Gaia with Compose and source the value from Gaia | ✓ |
| An empty directory | Agent creates the app too | |
| Two fixtures: Compose target and systemd target | Same fixture, two deployment runs | |
| You decide | Leave to research and planning | |

**User's choice:** A small pre-made fixture app that reads one env var

### Run mode

| Option | Description | Selected |
|--------|-------------|----------|
| Scripted headless run, manual trigger, committed evidence | Harness script; run by hand at verification; transcript and result committed | ✓ |
| Same script, also a CI job | Adds nightly / dispatch job with an API key | |
| Manual session, written-up | No harness | |
| You decide | Leave to research and planning | |

**User's choice:** Scripted headless run, manual trigger, committed evidence

### Pass bar

| Option | Description | Selected |
|--------|-------------|----------|
| One fixed prompt, docs URL + skill only, zero follow-ups, checker green | No repo checkout, no CLAUDE.md; no unsafe mode, inline passphrase or widened key modes | ✓ |
| Same, and it must pass on N consecutive runs | e.g. 3 of 3 | |
| Same, across two different agents | Two agents/models | |
| You decide | Leave to research and planning | |

**User's choice:** One fixed prompt, docs URL + skill only, zero follow-ups, checker green
**Notes:** The user later chose two agents under "Which agent" below.

### Proving the systemd half

| Option | Description | Selected |
|--------|-------------|----------|
| Extracted guide commands run in a systemd-enabled container in CI | Same extract-and-execute job; no agent | ✓ |
| Second agent run against a systemd sandbox | Doubles token cost | |
| Manual verification on a real Linux VM at UAT | Not repeatable | |
| You decide | Leave to research and planning | |

**User's choice:** Extracted guide commands run in a systemd-enabled container in CI

### What may change between runs

| Option | Description | Selected |
|--------|-------------|----------|
| Only docs, skill or product — never the prompt, fixture or checker | Defects file in the phase directory; harness frozen after first run | ✓ |
| Anything except adding hints to the prompt | Fixture/checker fixable too | |
| Record defects, fix judged case by case | Per-defect decision | |
| You decide | Leave to research and planning | |

**User's choice:** Only docs, skill or product — never the prompt, fixture or checker

### Which agent

| Option | Description | Selected |
|--------|-------------|----------|
| Claude Code headless, model pinned in the harness | Single agent | |
| Claude Code plus Codex CLI | Both must pass; Codex has no skill mechanism | ✓ |
| Whatever is available at verification time | Not pinned | |
| You decide | Leave to research and planning | |

**User's choice:** Claude Code plus Codex CLI
**Notes:** Not the recommended option; the user chose the stricter bar.

### Ansible

| Option | Description | Selected |
|--------|-------------|----------|
| Fix the role to deploy the passphrase file and self-unlock; verify with a CI playbook run | Role changed in code; playbook run against a systemd container | ✓ |
| Fix the role, verify by syntax-check and lint only | No execution | |
| Guide only | Manual steps around the existing role | |
| You decide | Leave to research and planning | |

**User's choice:** Fix the role to deploy the passphrase file and self-unlock; verify with a CI playbook run

### WR-04 stop timeout

| Option | Description | Selected |
|--------|-------------|----------|
| Keep the 5 s daemon behaviour; set Compose/systemd grace periods to fit it | Closed as accepted, documented | ✓ |
| Align the daemon to one stop timeout in this phase | Daemon lifecycle change | |
| Leave WR-04 open | Not addressed | |
| You decide | Leave to research and planning | |

**User's choice:** Keep the 5 s daemon behaviour; set Compose/systemd grace periods to fit it

---

## Skill delivery & docs host

### Skill body versus docs

| Option | Description | Selected |
|--------|-------------|----------|
| Self-sufficient steps, with docs links for depth | Full happy path inline; links for deployment, reference, failure states; blocks CI-executed | ✓ |
| Thin router to the docs | Decision table of URLs | |
| Self-contained, no docs links | No URLs | |
| You decide | Leave to research and planning | |

**User's choice:** Self-sufficient steps, with docs links for depth

### Docs URL while the host is undecided

| Option | Description | Selected |
|--------|-------------|----------|
| Skill uses the compiled-in default host; test serves the site locally and passes that URL in the prompt | One `DOCS_HOST` value; no public host needed | ✓ |
| Decide the real host now and deploy the site first | Blocks Phase 3 on hosting | |
| Relative paths plus host from `gaia doctor --json` | No hardcoded host | |
| You decide | Leave to research and planning | |

**User's choice:** Skill uses the compiled-in default host; test serves the site locally and passes that URL in the prompt

### Delivery to other projects, and Codex

| Option | Description | Selected |
|--------|-------------|----------|
| Skill is published on the docs site; install is one documented command; Codex gets docs only | Stable URL, listed in `llms.txt`; Codex run proves docs suffice | ✓ |
| Same, and Codex gets the skill text via AGENTS.md | Both agents get the skill | |
| Skill stays in the Gaia repo only; harness copies it | No publishing | |
| You decide | Leave to research and planning | |

**User's choice:** Skill is published on the docs site; install is one documented command; Codex gets docs only

### Skill scope

| Option | Description | Selected |
|--------|-------------|----------|
| Consumption only; it links to the deployment guides | Same name and trigger | ✓ |
| Consumption plus a short Compose deploy section | Deployment duplicated in the skill | |
| Add a second skill for deployment | Beyond AGENT-04 | |
| You decide | Leave to research and planning | |

**User's choice:** Consumption only; it links to the deployment guides

---

## Claude's Discretion

- URL slugs, nav order and concepts-page structure
- Mechanics of the extracted-command CI job and the download-step swap
- systemd container versus runner VM for the systemd and Ansible CI checks
- Model pins, sandbox permissions and evidence layout in the harness
- How the unit files carry `GAIA_PASSPHRASE_FILE`
- Fate of the idle `client` sidecar in the existing compose file

## Deferred Ideas

- Core-value harness as a CI job
- N consecutive clean runs as the pass bar
- An agent run against the systemd target
- A separate deployment skill, or a Compose section inside the skill
- Choosing and deploying the public docs host
- Aligning the daemon's stop timeouts
- Hardening `playground/docker-compose.yml` (Phase 4)
