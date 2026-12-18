# Phase 3: Hero Deployment & Core-Value Proof - Pattern Map

**Mapped:** 2026-12-18
**Files analyzed:** 22 (new/modified)
**Analogs found:** 17 / 22

Note: RESEARCH.md Patterns 1-7 already hold prototype-verified code for the Compose stack, systemd unit, Ansible defect table, skill publishing, extractor conventions and harness flags. The planner should treat them as the primary excerpt source. This file adds the real in-repo analogs to copy structure from. All analog paths below are git-tracked.

## File Classification

| New/Modified File | Role | Data Flow | Closest Analog | Match |
|---|---|---|---|---|
| `apps/docs/content/quickstart.md` | docs page | content | `apps/docs/content/troubleshooting/database.unlocked.md` | role-match |
| `apps/docs/content/concepts.md` | docs page | content | `apps/docs/content/troubleshooting/index.md` | role-match |
| `apps/docs/content/deployment/{index,docker-compose,systemd,ansible}.md` | docs page | content | `apps/docs/content/troubleshooting/*.md` | role-match |
| `apps/docs/content/skills/{index,consuming-gaia-secrets}.md` | docs page | content | same | role-match |
| `apps/docs/content/_meta.js` (modify, add nav) | config | nav | itself (lines 1-5) | exact |
| `apps/docs/urls.manifest` (append) | config | append-only | itself | exact |
| `apps/docs/scripts/extract-commands.mjs` + `scripts/lib/*` | utility | transform (md to run plan) | `apps/docs/scripts/lib/fence.mjs`, `scripts/check-content.mjs` | role-match |
| `apps/docs/test/extract-commands.test.mjs`, skill-host test, release-pin test | test | transform | `apps/docs/test/pins.test.mjs`, `drift-gate.test.mjs` | exact |
| `apps/docs/data/release.yaml` | config | static data | `apps/docs/data/since.yaml` | exact |
| `apps/docs/scripts/build-agent-surface.mjs` (modify: emit raw SKILL.md, llms.txt line) | build script | transform | itself (`layoutPage` lines 79-104) | exact |
| `apps/docs/scripts/check-urls.mjs` (modify: cover raw file URL) | build script | validation | itself | exact |
| `.claude/skills/consuming-gaia-secrets/SKILL.md` (rewrite) | skill doc | content | itself (current defects listed in RESEARCH Pattern 5) | exact |
| `deploy/docker/compose.yaml`, `Dockerfile.gaia`, `seed/`, `app/` | config | event-driven one-shot chain | `deploy/docker/docker-compose.yml` (anti-analog, see below), RESEARCH Pattern 2 | partial |
| `deploy/docker/app/main.go` (about 30 lines) | service | request-response | `libs/go/client/client.go` | role-match |
| `deploy/systemd/gaia.service` (modify) | config | n/a | itself, RESEARCH Pattern 3 | exact |
| `deploy/ansible/roles/gaia/templates/gaia.service.j2`, `tasks/{service,certificates,install}.yml`, `vars/main.yml`, `ansible.cfg` (modify) | config | batch | themselves (defect table, RESEARCH Pattern 4) | exact |
| `.github/workflows/ci.yml` (new jobs guides-*, ansible) | CI config | batch | `docs-site` job (lines 158-195) | exact |
| `harness/core-value/{run.sh,agents/*.sh,PROMPT.md,check.sh,FREEZE,fixture/}` | script | batch | none in repo; `apps/gaia/e2e/uat_test.go` for chain and check assertions | partial |
| `.planning/phases/03-.../03-DEFECTS.md` | doc | n/a | none | none |

## Pattern Assignments

### Docs pages (quickstart, concepts, deployment/*, skills/*)

**Analog:** `apps/docs/content/troubleshooting/database.unlocked.md`

Frontmatter and heading shape (lines 1-8):
```markdown
---
title: "database.unlocked"
description: "Verifies that the daemon's database is unlocked and ready to serve secrets."
---

# database.unlocked

Verifies that ...
```
Copy: `title` + `description` frontmatter, one H1, a one-line lede, H2 sections. Only `Callout`, `Tabs`, `Tabs.Tab` MDX components are allowed (RESEARCH Pattern 6; `apps/docs/README.md` "Content rules"). Every fence needs a language; runnable = `sh`, expected output/non-runnable = `text`. Prefer `.md` over `.mdx` as the troubleshooting pages do.

Runnable-block convention to follow (RESEARCH Pattern 6): first line `cd <path>`, second line `# Requires: ...`, download block marked `# step: download`.

Nav: add entries to `content/_meta.js` in the same flat key/label form:
```js
export default {
  index: 'Overview',
  reference: 'Reference',
  troubleshooting: 'Troubleshooting'
}
```
Add `quickstart`, `concepts`, `deployment`, `skills`. Lock slugs first (D-23), then append each URL to `apps/docs/urls.manifest` (one path per line, e.g. `/troubleshooting/database.unlocked`; append-only, never under `reserved-prefixes.txt`).

### Extractor `apps/docs/scripts/extract-commands.mjs` (utility, transform)

**Analogs:** `apps/docs/scripts/lib/fence.mjs` (fence parsing), `scripts/lib/pages.mjs` (page listing + docsHost), `scripts/check-content.mjs` (content gate over the page list; read for its error-reporting shape before writing).

Page enumeration and host resolution (`pages.mjs` header): `listPages` feeds `.md` siblings, `llms.txt` and the content gate; `docsHost(docsDir)` honors `DOCS_HOST` else `generated/site.json` `defaultDocsHost`. Reuse both; do not re-implement. Fence tolerance mirrors `fence.mjs` line 7: `/^ {0,3}(`{3,}|~{3,})(.*)$/`. Use `unified().use(remarkParse).use(remarkGfm)` per RESEARCH Pattern 6 for `code` nodes (`lang`, `meta`, `position.start.line`). Files are ESM `.mjs`, comment header explaining intent, named exports, `node:` imports.

### Node tests (`apps/docs/test/*.test.mjs`)

**Analog:** `apps/docs/test/pins.test.mjs`
```js
import assert from 'node:assert/strict'
import { readFile } from 'node:fs/promises'
import test from 'node:test'

const readJson = async (rel) => JSON.parse(await readFile(new URL(rel, import.meta.url), 'utf8'))

export function inexact(map = {}) { ... }   // export helper, test the helper first
test('the exactness helper rejects ranges ...', () => { ... })
test('every dependency ... is exact', async () => { ... })
```
Copy: `node:test` + `assert/strict`, `new URL(rel, import.meta.url)` fixtures, a pure exported helper tested on good and bad input before the repo-wide assertion. Use `drift-gate.test.mjs` for the "committed deploy file equals heredoc payload in page" test, and `urls.test.mjs` for manifest-membership of skill links (D-22).

### `apps/docs/data/release.yaml`

**Analog:** `apps/docs/data/since.yaml` (same dir; flat yaml data read through the `yaml` package as `pages.mjs` does). One key `tag:`.

### `build-agent-surface.mjs` and `check-urls.mjs` (modify)

Analog is the file itself. Reuse `layoutPage` (lines 79-104: emits `# <title>`, `> Canonical: <host><url>`, body). The raw SKILL.md must bypass it (frontmatter would be dropped). Substitute `defaultDocsHost` with `docsHost()` in the copied text, and add an explicit `llms.txt` line plus a manifest entry for `/skills/consuming-gaia-secrets/SKILL.md`. Existing tests to extend: `llms.test.mjs`, `urls.test.mjs`, `caddyfile.test.mjs` (the `@md_ext` rule in `Caddyfile.tmpl` serves `text/markdown`).

### `deploy/docker/compose.yaml` + Dockerfiles (config)

**Analog status:** partial. Existing `deploy/docker/docker-compose.yml`, `Dockerfile.daemon`, `Dockerfile.client` are explicit anti-analogs (call `gaia daemon start`, mount nonexistent config; RESEARCH Anti-Patterns). Use RESEARCH Pattern 2 verbatim as the template (init, daemon, register, app; `secrets:` file-backed; `x-hardening` anchors; `stop_grace_period: 10s`; `restart: on-failure:3`). Retain from `Dockerfile.daemon` only generic conventions (non-root user, `CMD` form); read it before deciding. Compose keeps D-01: daemon image is plain `gaia start --passphrase-file /run/secrets/gaia_passphrase`. Sibling files `docker-compose.docs.yml` and `Dockerfile.docs` are the analog for how this repo names/places compose assets and for the docs container the harness starts (`make docs-up`).

### `deploy/docker/app/main.go` (sample app, Go, about 30 lines)

**Analog:** `libs/go/client/client.go` (`client.New(client.Options{Addr, CertFile, KeyFile, CAFile})`, `GetSecret(ctx, ns, key)`, per CLAUDE.md). Read the Options struct and `GetSecret` signature before writing. Env names from RESEARCH Pattern 2: `GAIA_ADDRESS`, `GAIA_CA_CERT`, `GAIA_CLIENT_CERT`, `GAIA_CLIENT_KEY`. Namespace must be `common` or the client's own name (Pitfall 4). Print only a proof line (`fetched database_url (N bytes) from Gaia`); never the value. Errors: `fmt.Errorf("context: %w", err)`, exit non-zero.

### `deploy/systemd/gaia.service` (modify)

Analog is the file. Lines to change: line 14 `ExecStart=/usr/local/bin/gaia daemon start --config ...` becomes `start --config`; add per RESEARCH Pattern 3:
```ini
Environment=GAIA_PASSPHRASE_FILE=/etc/gaia/passphrase
RestartPreventExitStatus=3
TimeoutStopSec=10s
```
Keep the hardening block (lines 32-81) untouched. The header comment at line 34 says the unit is kept in sync with `deploy/ansible/roles/gaia/templates/gaia.service.j2`; apply the identical four changes there (its line 15 has the same `daemon start` defect). Note `ReadWritePaths` includes `/etc/gaia`, so the passphrase file location is writable-path compatible.

### Ansible role (modify)

Analogs are the role files. Defect-to-file map is in RESEARCH Pattern 4 (`service.yml`, `certificates.yml:60-68`, `vars/main.yml:9`, `install.yml:44-47`, `ansible.cfg`, `site.yml:63`, `README.md:108`). Idioms to follow: existing `tasks/*.yml` split imported from `tasks/main.yml`; secrets with `no_log: true`; variables defaulted in `defaults/main.yml`; inventories under `inventories/{production,staging}` (add a CI inventory in the same shape rather than a new layout).

### `.github/workflows/ci.yml` (new jobs)

**Analog:** `docs-site` job (lines 158-195)
```yaml
  docs-site:
    name: Docs site
    runs-on: ubuntu-latest
    timeout-minutes: 20
    permissions:
      contents: read
    steps:
      - name: Checkout code
        uses: actions/checkout@v4
        with:
          fetch-depth: 0
          persist-credentials: false
      - name: Set up Node.js
        uses: actions/setup-node@v6
        with:
          node-version: '24'
          cache: npm
          cache-dependency-path: apps/docs/package-lock.json
      - name: Install docs dependencies
        working-directory: apps/docs
        run: npm ci --ignore-scripts
```
Copy: `name`, `runs-on: ubuntu-latest`, `timeout-minutes`, least-privilege `permissions: contents: read`, `persist-credentials: false`, Node 24 setup with npm cache, `npm ci --ignore-scripts`. For jobs needing the binary add the `docs-drift` Go setup (`actions/setup-go@v5`, `go-version: '1.26'`, lines 147-150) and build with the stamped `-X .../cmd.version=<release.yaml tag>` ldflags (D-11). Existing jobs are `check-client-proto-sync, test, build, lint, docs-drift, docs-site`; new jobs `guides-quickstart, guides-compose, guides-systemd, ansible` follow the same pattern.

### Harness `harness/core-value/` (script)

No in-repo analog for headless agent orchestration. Closest:
- `apps/gaia/e2e/uat_test.go` `TestUAT04to07_UnattendedChain` (line 627) is the reference for the success chain and for checker assertions (bundle modes 0700/0644/0600 at lines 696-701; JSON keys at 752; doctor check ids at 373; remediation executed verbatim at 884-892). Read lines 627-900 when writing `check.sh`.
- `Makefile` docs targets (`docs-up`, `docs-verify`, `docs-check-drift`) for how the docs container is started and the local `DOCS_HOST` passed.
- Flags and freeze mechanism: RESEARCH Pattern 7.
Shell style: `#!/usr/bin/env bash`, `set -euo pipefail`.

## Shared Patterns

### Published URL contract
**Source:** `apps/docs/urls.manifest`, `apps/docs/reserved-prefixes.txt`, `scripts/check-urls.mjs`. **Apply to:** every new page and the raw skill file. Append-only, unversioned, not under a reserved prefix; a removed URL fails CI.

### Single docs host
**Source:** `scripts/lib/pages.mjs` `docsHost()` + `generated/site.json` `defaultDocsHost`. **Apply to:** skill, extractor, harness. Never hardcode another host (D-22).

### Passphrase handling
**Source:** `apps/gaia/cmd/passphrase.go:42-45` refuses inline `GAIA_PASSPHRASE` in safe mode. **Apply to:** compose, systemd, ansible, quickstart, skill, harness checker. Only `--passphrase-file` / `GAIA_PASSPHRASE_FILE`, file mode 0600.

### Stop and exit codes
**Source:** `apps/gaia/cmd/daemon.go:31` `ExitCodeUnlockFailed = 3`, `DaemonStopTimeout` 5 s. **Apply to:** compose `restart: on-failure:3` and `stop_grace_period: 10s`; systemd `RestartPreventExitStatus=3`, `TimeoutStopSec=10s`; the guides' stop-behaviour text (D-05).

### Readiness oracle
**Source:** `gaia status` output `unlocked`; `gaia doctor --client <name> --json` with check ids `daemon.reachable, database.unlocked, cert.valid, cert.permissions, policy.access`. **Apply to:** all poll blocks, skill branch logic, checker. Plain `gaia doctor` fails `policy.access` for the admin identity.

### GetSecret namespace rule
Namespace must be `common` or the client's own name (RESEARCH Pitfall 4). **Apply to:** sample app, seed, concepts page, skill examples, fixture.

## No Analog Found

| File | Role | Data Flow | Reason |
|---|---|---|---|
| `harness/core-value/*` (orchestration) | script | batch | No agent-driving scripts exist; use RESEARCH Pattern 7 and uat_test.go for assertions |
| `harness/core-value/FREEZE` mechanism | config | hash gate | New; closest idea is the Phase 2 drift gate (`test/drift-gate.test.mjs`) |
| `03-DEFECTS.md` | doc | n/a | New per D-16, free-form |
| `fixture/` Go service + compose | fixture | n/a | New; model the app on the sample app |

## Metadata

**Analog search scope:** `apps/docs`, `deploy`, `.github/workflows`, `.claude/skills`, `libs/go`, `apps/gaia/e2e`
**Files scanned:** about 25 read or listed (tracked-source check done via `git ls-files`; all named paths tracked)
**Pattern extraction date:** 2026-12-18
