# Phase 2: Docs Site & Drift-Proof Reference - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-15
**Phase:** 2-Docs Site & Drift-Proof Reference
**Areas discussed:** Hosting & final host, URL scheme & redirects, Agent markdown & llms.txt, Reference generation & drift gate

---

## Todo cross-reference

| Todo | Area | Folded |
|------|------|--------|
| register-json-stdout-not-pure-json.md | cli / machine-readable output | ✓ |
| stale-gaia-binary-shadows-new-commands.md | distribution / docs | ✓ |
| daemon-has-no-signal-handler.md | daemon lifecycle / memory hygiene | ✓ |

**User's choice:** All three folded.
**Notes:** The signal-handler todo matched on keywords only and was presented as looking unrelated to docs; the user folded it anyway.

---

## Hosting & final host

### Packaging

| Option | Description | Selected |
|--------|-------------|----------|
| Container image | Caddy or nginx image holding the static export; real 301s and content types | ✓ |
| Plain static files | Export directory only; redirects via meta-refresh stubs | |
| Both | Host-agnostic export plus an optional image | |

### Web server

| Option | Description | Selected |
|--------|-------------|----------|
| Caddy | Short Caddyfile for redirects, content types, negotiation; automatic TLS | ✓ |
| nginx | Familiar, smallest image; more verbose config | |
| You decide | Left to planning | |

### Docs host

| Option | Description | Selected |
|--------|-------------|----------|
| Build-time configurable | One value feeds site base URL, llms.txt links and the binary via ldflags; default compiled in | ✓ |
| Fixed: docs.gaia.dev | Commit to that host everywhere | |
| Fixed: another host | User names a domain | |

### Deployment depth

| Option | Description | Selected |
|--------|-------------|----------|
| Build + local run | CI builds export and image, checks the running container; documented compose up | ✓ |
| Also publish the image | Push to a registry from the release workflow | |
| Full deploy | Extend deploy/ansible with a docs role | |

**User's choice:** Container image; Caddy; build-time configurable host; build + local run.
**Notes:** None.

---

## URL scheme & redirects

### Versioning

| Option | Description | Selected |
|--------|-------------|----------|
| Unversioned | Always the current release; matches doctor's locked path | ✓ |
| Versioned from day one | /v1/... with /latest/ redirect | |
| Unversioned, version-stamped | Unversioned URLs with version/commit on each page | |

### Granularity

| Option | Description | Selected |
|--------|-------------|----------|
| One page per item | Per command, per gRPC service, one config page | ✓ |
| One page per surface | Three long pages with anchors | |
| Per command group | One page per command group | |

### Doctor's /troubleshooting/<check-id> URLs

| Option | Description | Selected |
|--------|-------------|----------|
| Generated stub pages | One minimal page per check id from the doctor registry; Phase 5 enriches | ✓ |
| Redirect to CLI reference | 301 to /reference/cli/doctor until Phase 5 | |
| Leave unresolved | 404 until Phase 5 | |

### Redirect enforcement

| Option | Description | Selected |
|--------|-------------|----------|
| URL manifest + CI check | Committed manifest, single redirects file, CI fails on unresolved URL | ✓ |
| Redirects file only | Maintained by convention | |
| You decide | Left to planning | |

**User's choice:** Unversioned; one page per item; generated stub pages; URL manifest + CI check.
**Notes:** None.

---

## Agent markdown & llms.txt

### Delivery

| Option | Description | Selected |
|--------|-------------|----------|
| .md sibling + negotiation | Static <url>.md plus Accept: text/markdown at the normal URL | ✓ |
| .md sibling only | Markdown only at <url>.md | |
| Markdown by default for agents | User-Agent sniffing | |

### Root files

| Option | Description | Selected |
|--------|-------------|----------|
| llms.txt + llms-full.txt | Link index plus everything concatenated | ✓ |
| llms.txt only | Index only | |
| llms.txt + per-section bundles | Index plus one concatenated file per section | |

### MDX components

| Option | Description | Selected |
|--------|-------------|----------|
| Restricted component set | Allowlist with defined markdown renderings; build fails otherwise | ✓ |
| Plain markdown only | No custom components | |
| Best-effort stripping | Any component; strip tags | |

### Fetch-and-follow check

| Option | Description | Selected |
|--------|-------------|----------|
| Against the running container | HTTP checks incl. content type, negotiation, redirects | ✓ |
| Against the export directory | On-disk walk | |
| Both | Fast on push, full on PR | |

**User's choice:** .md sibling + negotiation; llms.txt + llms-full.txt; restricted component set; running container.
**Notes:** None.

---

## Reference generation & drift gate

### Generators

| Option | Description | Selected |
|--------|-------------|----------|
| Own Go generators, one tool | Cobra walk, proto parse, config reflection; one house format | ✓ |
| Stock tools + post-processing | cobra/doc and protoc-gen-doc, reshaped by script | |
| Spike first, then choose | Generate both and decide on evidence | |

### Config field descriptions

| Option | Description | Selected |
|--------|-------------|----------|
| Struct tags in config.go | doc/env tags; generator fails on a missing tag | ✓ |
| Go doc comments | Parsed with go/ast | |
| Annotated template YAML | Comments in gaia-config.template.yaml | |

### Drift gate

| Option | Description | Selected |
|--------|-------------|----------|
| Commit output, CI diffs | make docs-generate; CI fails on git diff | ✓ |
| Same, plus pre-commit hook | Local hook regenerates | |
| Generate at build only | Nothing committed | |

### Stale-binary todo

| Option | Description | Selected |
|--------|-------------|----------|
| "Since" + build-time stamp | Per-command first release from a committed table; version+commit stamped at build | ✓ |
| Build-time stamp only | Footer and llms.txt only | |
| Add a doctor check | Warn when binary is older than latest release | |

**User's choice:** Own Go generators; struct tags; commit output with CI diff; "since" + build-time stamp.
**Notes:** None.

---

## Claude's Discretion

- Hidden commands and presentation of `--unsafe` / `gaia dev` in the CLI reference
- Make vs Nx targets and package manager for `apps/docs`
- Site theme, branding, nav skeleton
- Names of the host variable, tag keys, manifest/redirect files; default host value
- How env tags are kept true against the imperative `os.Getenv` overrides
- Plan decomposition, including where the folded code fixes land
- Trailing-slash policy and exact CLI slug format

## Deferred Ideas

- Publish the docs image to a registry from the release workflow
- Ansible role deploying the docs site
- Doctor check for an outdated binary
- Versioned docs trees
- Per-section llms-full bundles
- Pre-commit regeneration hook
