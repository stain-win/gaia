# Phase 5: Canonical Source of Truth - Pattern Map

**Mapped:** 2026-12-28
**Scope:** about 70 new or modified files, grouped by kind. Modified files are their own analog, and the line to change is cited.
**Files analyzed:** 20 classification rows (file groups)
**Analogs found:** 17 / 20 (11 exact, including files that are their own analog; 4 role-match; 2 partial; 3 none)
**Tracked gate:** every analog below came from `git ls-files` or a tracked-only `git grep`. `(new)` marks files that do not exist yet. New file names not fixed by CONTEXT, RESEARCH or UI-SPEC are suggestions.

## File Classification

| Group | New / modified files | Role | Data flow | Closest analog | Match |
|---|---|---|---|---|---|
| A. Error data and generator | `apps/gaia/internal/errorcatalog/{errors.yaml,*.go,*_test.go}` (new) | model / utility | transform | `internal/docgen/troubleshooting.go` (validation) | partial |
| | `docgen/errors*.go` or extended `troubleshooting.go`; outputs `content/troubleshooting/errors.md`, `_meta.js`, `generated/errors.json` (new) | service | transform | `troubleshooting.go`, `site.go` | exact |
| | `cmd/errors.go`, `errors_test.go`, `version_check.go`, `setup.go`, `certs.go` | utility | request-response | itself | - |
| B. Client API reference | `docgen/clients.go` + test (new); `content/reference/clients/{index,go,rust,javascript}.md`, `_meta.js` (generated); `apps/docs/data/clients/<lang>.md` (new) | service | transform | `docgen/grpc.go`, `site.go` | role-match |
| | `api.json` per library, plus its Go / TS / Rust snapshot test (new) | test | file-I/O | `docgen/grpc_test.go:262-274` (golden) | role-match |
| C. Search | `apps/docs/components/error-search.jsx` (new) | component | event-driven | none | none |
| | `scripts/lib/error-match.mjs`, `test/error-match.test.mjs` (new) | utility / test | transform | `scripts/lib/md-links.mjs`, `test/md-links.test.mjs` | role-match |
| | `scripts/lib/row-anchors.mjs` (new) | utility | transform | `scripts/lib/docs-host-rewrite.mjs` | exact |
| | `scripts/verify-search.mjs` (new) | test | request-response | `scripts/verify-site.mjs` | partial |
| | `app/target-row.css` (new) | config | - | none | none |
| | `app/layout.jsx`, `next.config.mjs`, `package.json`, `Caddyfile.tmpl`, `verify-site.mjs`, `test/site-chrome.test.mjs` | config | - | itself | - |
| D. Skill versions | `scripts/check-skill-versions.mjs` + test (new) | utility | batch | `scripts/check-urls.mjs --base`, `test/urls.test.mjs` | exact |
| | four `SKILL.md`, `scripts/lib/skills.mjs`, `build-agent-surface.mjs`, `content/skills/*.md`, `test/skill.test.mjs`, `scripts/set-release-pins.sh`, `ci.yml` | config | transform | itself | - |
| E. Pages | `content/operations/{index,install,secrets,tui,audit-logging}.md`, `content/contributing/{index,building,releasing,docs-site,examples,core-value-harness}.md`, both `_meta.js` (new) | content | - | `content/deployment/index.md`, `integrations/go.md`, `integrations/_meta.js` | exact |
| | `content/_meta.js`, `content/reference/_meta.js`, `content/index.mdx`, `integrations/*.md`, `reference/index.md`, `urls.manifest` | content | - | itself | - |
| F. README cutover | READMEs, `documentation/`, `CLAUDE.md`, tests that read READMEs | content / test | file-I/O | `test/readme-install.test.mjs` | role-match |
| G. Journal | ledger (new, location open) | content | batch | none | none |
| H. Code work | `daemon/doctor.go`, `cmd/doctor.go` + tests | service | request-response | itself | - |
| | `libs/rust/{Cargo.toml,Cargo.lock,build.rs,src/proto.rs}` and format | config | - | itself | - |
| | `scripts/run-guide.mjs`, `scripts/lib/client-swap.mjs`, `examples/rust-actix/src/startup.rs` | utility | batch | itself | - |

Paths without a prefix are under `apps/docs/` (site) or `apps/gaia/` (Go).

## Pattern Assignments

### A. Error data and generator

**Section registration, ownership, validate-then-render** (`apps/gaia/internal/docgen/troubleshooting.go:21-56`):
```go
func init() { Register(troubleshootingSection{catalog: daemon.CheckCatalog}) }

type troubleshootingSection struct {
	catalog func() []daemon.CheckInfo   // field so a test can render a synthetic one
}

func (troubleshootingSection) Name() string   { return "troubleshooting" }
func (troubleshootingSection) Owns() []string { return []string{troubleshootingDir} }

func (s troubleshootingSection) Render(Inputs) ([]File, error) {
	...
	if err := validateCatalog(checks); err != nil {
		return nil, err
	}
```

**Validator shape** (`troubleshooting.go:61-72`): reject an empty list, unsafe ids and duplicates with `fmt.Errorf` naming the id. The same shape carries the two-way D-13 check.
```go
seen := map[string]bool{}
for _, c := range checks {
	if !checkIDPattern.MatchString(c.ID) || c.ID == "index" {
		return fmt.Errorf("check id %q is not a dotted lowercase id usable as a page name", c.ID)
	}
```

**Table rendering** (`troubleshooting.go:193-197`); helpers in `docgen.go`: `EscapeInline` :242, `CodeSpanCell` :271, `FencedBlock` :302, `Frontmatter` :313, `TableRow` :349.
```go
b.WriteString(TableRow("Check", "What it verifies"))
b.WriteString(TableRow("---", "---"))
for _, c := range checks {
	b.WriteString(TableRow("["+CodeSpanCell(c.ID)+"](/troubleshooting/"+c.ID+")", EscapeInline(c.Summary)))
}
```
UI-SPEC: error-table link text is never a code span. The id self-link is `[id](#id)`.

**Single JSON file, for `generated/errors.json`** (`site.go:20-35`):
```go
func (siteSection) Owns() []string { return []string{siteFile} }
...
enc := json.NewEncoder(&buf)
enc.SetIndent("", "  ")
enc.SetEscapeHTML(false)
...
return []File{{Path: siteFile, Content: buf.Bytes()}}, nil
```

**Ownership rule** (`docgen.go:134-140`): `generate` runs `os.RemoveAll` on every owned path. `errors.md`, `errors.json` and both generated `_meta.js` files must be inside some section's `Owns()`, and `checkOwnership` (`docgen.go:179`) rejects overlaps. So `errors.md` belongs to the `troubleshooting` section, which already owns the directory.

**Page order:** the troubleshooting `_meta.js` must put Error messages right after Overview, then the checks in registry order (UI-SPEC). Also add UI-SPEC's `## Find an error message` as the first section of the index, in `renderTroubleshootingIndex` near `troubleshooting.go:182`.

**Tests:** follow `troubleshooting_test.go` (`_Owns` :48, `FollowTheCatalog` :60, `RejectsBadCatalog` :159, `LiveCatalog` :193).

**CLI hints (`cmd/errors.go`)**
- Builder to keep (`:45-59`): `NewGaiaError(code, message, cause).WithHint(...)`.
- Delete: `wrapError` (`:162`, caller `:113`, dead README link `:181`). Update the comment at `certs.go:79`.
- Static hint text moves to the catalog, at sites such as `:296-305` (`wrapSetupError`) and `:329-336`:
```go
return NewGaiaError(
	ErrCodeDaemonOffline,
	"Cannot connect to Gaia daemon - it appears to be offline",
	nil,
).WithHint("Start the daemon: gaia start").
	WithHint("Check status: gaia status")
```
- Related tests: `cmd/errors_test.go`, `hints_test.go`, `hints_tui_test.go`.

**Sources the check must read:** `internal/errors/errors.go` (sentinels from `:13`, `ErrDaemonLocked = errors.New("daemon is locked")`), `libs/rust/src/error.rs:10-42` (`#[error("...")]`), plus the set in RESEARCH Q9 (CONTEXT D-12 ruling).

### B. Client API reference

**Section reading inputs outside `DocsDir`** (`docgen/grpc.go:31-48`):
```go
func init() { Register(grpcSection{}) }
func (grpcSection) Owns() []string { return []string{grpcDir} }
func (grpcSection) Render(in Inputs) ([]File, error) {
	if in.ProtoDir == "" {
		return nil, errors.New("Inputs.ProtoDir is required")
	}
```
`Inputs` (`docgen.go:30-37`) has `Root`, `ProtoDir`, `DocsDir` only, and forbids deriving output from cwd, environment or clock. Reading `libs/*/api.json` needs a new field (for example `LibsDir`), set where `ProtoDir` is: `apps/gaia/tools/gen-docs/main.go:25` (flag) and `:37-39` (`docgen.Inputs{...}`), with the flag passed from `Makefile:120`.

**Golden snapshot with `-update`** (`grpc_test.go:263-274`), the model for the `api.json` staleness tests:
```go
golden := filepath.Join("testdata", "grpc", "widgets.golden.md")
... os.WriteFile(golden, []byte(got), 0o644)   // under -update
want, err := os.ReadFile(golden)
... t.Errorf("widgets page differs from %s (run with -update after reviewing):\n--- got ---\n%s", golden, got)
```
Put the Go test by `libs/go/client/readme_test.go` (package `client_test`), the TS test by `libs/js/src/client.test.ts` (Jest), and the Rust test under `libs/rust/tests/` (`integration_test.rs` there is `#[ignore]`d; the snapshot test must not be).

**CI** (`ci.yml:106-116`): there is no `libs/js` `npm test` and no `libs/rust` `cargo test`. Add both in this shape:
```yaml
      - name: Test the Rust reference service
        working-directory: examples/rust-actix
        run: cargo test --locked
```
**CI workflow gate:** `test/ci-workflow.test.mjs` asserts rules over `ci.yml` (`:78`, `:86` nothing may skip or ignore a guide run, `:188` the proto-drift job). Run it after any CI step added by groups B, C and D.

**Alert form** emitted into generated pages (`content/reference/cli/dev.md:12-14`):
```markdown
> [!WARNING]
>
> **Local development only ...
```

Page sections are locked in UI-SPEC "Page Templates". Test-server stubs carry `> [!WARNING]`.

### C. Search

**remark plugin** (`scripts/lib/docs-host-rewrite.mjs`): a named export returning `(tree, file)`, walking with `visit`.
```js
import { visit } from 'unist-util-visit'
export function remarkDocsHost({ from, to }) {
  return (tree, file) => {
    visit(tree, (node) => { ... })
  }
}
```
Register at `next.config.mjs:22`: `mdxOptions: { remarkPlugins: [[remarkDocsHost, { from: defaultHost, to: host }]] }`.
UI-SPEC supersedes RESEARCH Pattern 3: read the row id from the self-link. The trailing `[#id]` marker is the fallback.

**Edit points**

| File:line | Change |
|---|---|
| `app/layout.jsx:37` | `search={null}` becomes the wrapper |
| `app/layout.jsx:4` | import `./target-row.css` after `'nextra-theme-docs/style.css'` |
| `app/layout.jsx` `metadata.description` and `scripts/build-agent-surface.mjs:18-19` (`SUMMARY`) | the new UI-SPEC string, byte for byte (`test/site-chrome.test.mjs:30-34` compares them) |
| `test/site-chrome.test.mjs:63` | expect exactly two stylesheets; assert one rule |
| `package.json:11` | insert `pagefind --site .next/server/app --output-path out/_pagefind` after `next build --webpack`; add exact-pinned devDependency |
| `Caddyfile.tmpl:7` and `scripts/verify-site.mjs:141` | add `'wasm-unsafe-eval'` to `script-src` only |

`git grep` for `script-src` and `style.css` under `apps/docs/test` found no literal copy. `test/pins.test.mjs:33-37` requires every dependency and devDependency version to be exact, so `pagefind` must be `"1.6.0"`.

`deploy/docker/Dockerfile.docs` runs `npm ci --ignore-scripts` (:12) and `npm run build` (:36). RESEARCH reports no change is needed for Pagefind.

**Matcher test** (`test/md-links.test.mjs:1-11`): `node:assert/strict`, `import { test } from 'node:test'`, a relative import from `../scripts/lib/`. The matcher follows RESEARCH Pattern 1, with these UI-SPEC changes: compare with box-drawing characters **and all whitespace** removed; at most 3 hits; HTML-escape excerpts.

**Verify script harness** (`scripts/verify-site.mjs:62-70` and `:84-90`):
```js
async function check(name, fn) {
  try {
    const reason = await fn()
    record(name, reason === undefined, reason)
  } catch (err) {
    record(name, false, `request failed: ${err.message}`)
  }
}
...
if (process.argv.length !== 3 || !arg || !/^https?:\/\/[^/\s]+$/.test(arg.replace(/\/+$/, ''))) {
  console.error('usage: ...')
  process.exit(2)
}
```
It exits 1 on any failure (`:351`). Run it next to `docs-verify` (`Makefile:150-151`) and in the `docs-site` job (`ci.yml:256` onward). The browser driver itself has no analog.

### D. Skill versions

**Base-ref guard** (`scripts/check-urls.mjs:160-176`):
```js
async function manifestAt(docsDir, ref, onNotice) {
  if (!SAFE_REF.test(ref)) throw new Error(`base ref ${JSON.stringify(ref)} is not a plain git ref`)
  try {
    await git(['rev-parse', '--verify', '--quiet', `${ref}^{commit}`], docsDir)
  } catch {
    throw new Error(`base ref ${ref} is not a commit in this repository`)
  }
  const prefix = (await git(['rev-parse', '--show-prefix'], docsDir)).trim()
  const spec = `${ref}:${prefix}urls.manifest`
  try {
    await git(['cat-file', '-e', spec], docsDir)
  } catch {
    onNotice(`check-urls: urls.manifest does not exist at ${ref}; nothing to compare against`)
    return undefined
  }
```
Skill files are outside `apps/docs`, so build the spec from the repo root, not from `--show-prefix`.
The `git` helper is at `:153-156`. The CLI shape (argv parsing that rejects `-` prefixes, `name: message` errors, exit 1, run-only-when-main guard) is at `:298-330`.
**Tests:** `test/urls.test.mjs:212-262` builds a temp git repo and covers removed, unchanged, absent-at-base and bad-ref.

**CI** (`ci.yml:291-296`, with `fetch-depth: 0` at `:267`):
```yaml
        if: github.event_name == 'pull_request'
        working-directory: apps/docs
        env:
          BASE_REF: ${{ github.base_ref }}
        run: npm run urls:check-base -- "origin/$BASE_REF"
```
RESEARCH Pattern 5 also asks for a `push` run against the previous commit.

**Skill list** (`scripts/lib/skills.mjs:20-60`): the `SKILLS` array is the single list; `llmsLineOf` (`:60`) gains `(version x.y.z)`. The compare command is generated like `installAllCommandOf` (`:74-79`). `build-agent-surface.mjs:220` emits the lines.
**Header test** (`test/skill.test.mjs`, the `D-19: a skill header holds the two keys` test, near :317):
```js
assert.deepEqual(Object.keys(await headerOf(skill)), ['name', 'description'], skill.name)
```
It gains `'metadata'` (RESEARCH Q8).
**Release pins** (`scripts/set-release-pins.sh:34-44`): `edit()` already echoes only changed files. Hook the patch bump and changelog line there for skill files. `:18` names `apps/docs/README.md`; repoint it if that file moves.

### E. Pages

**Frontmatter and index list** (`content/deployment/index.md:1-14`):
```markdown
---
title: "Deployment"
description: "How to run Gaia as a service: ..."
---

# Deployment

- [Docker Compose](/deployment/docker-compose): choose this when ...
```
**Folder order** (`content/integrations/_meta.js`):
```js
export default {
  index: 'Overview',
  go: 'Go',
  ...
}
```
`content/reference/_meta.js` (`index`, `cli`, `grpc`, `config`) gains `clients: 'Client libraries'` after `config`.
Root order (`content/_meta.js`): add `operations` before `reference`, and `contributing` last. `llms.txt` groups follow automatically from the first URL segment (`build-agent-surface.mjs:110-113`, `:202-225`). New URLs go in through `npm run urls:update`.

Section order, copy and warning form are fixed in UI-SPEC ("Page Templates", "Changes to Existing Pages"). Content sources are the root README and, for Contributing, the D-04 READMEs. Check journal claims against code (D-07). Link to the reference; do not restate flags or keys.

**Harness page:** overview only. Pass criteria, prompt, checkers, freeze and evidence stay out of every page and `llms*.txt`; add the UI-SPEC guard test on the listed file names and verdict strings.

### F. README cutover (last step, D-01)

**Test that reads a README** (`test/readme-install.test.mjs:1-27`): `node:test`, `REPO_ROOT` resolved from `import.meta.url`, fences pulled by regex. Use it for the new link-in-manifest test, and repoint its install-command coverage to `content/operations/install.md`:
```js
const readme = await readFile(path.join(REPO_ROOT, 'README.md'), 'utf8')
const fences = (lang) => [...readme.matchAll(new RegExp('^```' + lang + '\\n([\\s\\S]*?)^```$', 'gm'))].map((m) => m[1])
```
**Repoint in the same change**

| Reader | Lines |
|---|---|
| `libs/go/client/readme_test.go` | `:36` reads `../README.md`, heading `### Namespaces and errors`; also `example_test.go` (per CONTEXT) |
| `test/shipped-surfaces.test.mjs` | `:260-268` file list, `:295`, `:349-353` must-include list |
| `test/ansible-rerun.test.mjs` | `:212-219` |
| Packaging (keeps shipping the short README) | `.goreleaser.yaml:55`, `libs/js/package.json:42`, `libs/rust/Cargo.toml:12,18` |

Targets (all tracked): `README.md`, `libs/{go,js,rust}/README.md`, `libs/js/QUICKSTART.md`, `apps/gaia/README.md`, `deploy/{docker,ansible}/README.md`, `documentation/{technical_documentation,security-and-deploy-review}.md`, `libs/rust/proto/README.md`, `examples/README.md`, `harness/core-value/README.md` (stays long), `apps/docs/README.md` (discretion), `CLAUDE.md` (D-11: keep the Security Boundaries table and safe/unsafe matrix). `.idea/copilotDiffState.xml`: `git rm --cached` and ignore. `.planning/` is exempt.
README copy is fixed in UI-SPEC "Reduced READMEs".

### H. Folded code work

**`doctor --bundle` (D-21)**
- Flag (`cmd/doctor.go:164-165`):
```go
doctorCmd.Flags().StringVar(&doctorClient, "client", "", "Diagnose this client's policy access instead of the caller's own configured identity")
```
- Validate, then build options (`cmd/doctor.go:87-97`): `fmt.Errorf("invalid --client flag %q: %w", clientFlag, err)`, then `daemon.DoctorOptions{...}`.
- `daemon/doctor.go`: `DoctorOptions` `:112`; `certPaths` `:259`; the two `Run` methods `:384-386` and `:477-479` are the only places to branch. Reuse `checkCertValid(certPath)` `:402` and `checkCertPermissions(keyPath, goos)` `:485`. Skip status is `CheckSkipped` `:26`. Quote paths with `quotePath`, as at `:404`.
- For a bundle, the remediation and `withRegisteredNote` text (`:395-410`) assume the caller's own identity; check that they still read correctly.
- Tests: `daemon/doctor_test.go:108,138,167,263`; `cmd/doctor_test.go:179-243`.
- The new flag changes generated `content/reference/cli/doctor.md`: regenerate (drift gate), never hand-edit. `data/since.yaml` is keyed by command path, not flag, so it needs no entry.

**D-22:** edit the `cert.valid` procedure data in `daemon/doctor.go` (ends at `:381`), then regenerate. Never edit `cert.valid.md`.

**D-23** (`scripts/run-guide.mjs:545-548`): memoize and return one promise.
```js
let cleaned = false
const cleanup = async () => {
  if (cleaned) return
  cleaned = true
```
**D-25** (`scripts/lib/client-swap.mjs`): `inBuildStage` `:195-203` rebuilds; callers `:244`, `:268-275`, `:316`. Test: `test/client-swap.test.mjs`.

**D-26** (`libs/rust` only): `Cargo.toml` has `tonic = { version = "0.11", features = ["tls"] }`, `prost = "0.12"`, `regenerate-proto = ["tonic-build"]`; `build.rs` calls `tonic_build::configure().build_server(false).compile(...)`. Target values are in RESEARCH Q11. `scripts/regenerate-rust-proto.sh` fails once on the stale `proto.rs` (per RESEARCH).

**D-24:** `cargo fmt` in `examples/rust-actix` (`src/startup.rs:499`, per RESEARCH). Its `gaia-client` pin does not change.

## Shared Patterns

| Pattern | Source | Apply to |
|---|---|---|
| One list, test fails when a copy disagrees | `scripts/lib/skills.mjs`, `docgen` `validateCatalog` | error catalog, API pages, skill versions, README links |
| Generated output is owned and drift-gated | `docgen.go:46-56,134-140` | all groups A and B outputs |
| Error wrapping `fmt.Errorf("context: %w", err)` | `docgen.go:117-119` | all Go |
| Pure logic in `scripts/lib/`, CLI wrapper in `scripts/`, `node --test` in `test/` | `lib/md-links.mjs`, `check-urls.mjs` | groups C, D, F |
| Base-ref comparison | `check-urls.mjs:153-177` | skill versions |

## No Analog Found

| File / concern | Reason | Use instead |
|---|---|---|
| `errorcatalog` `go:embed` | no `go:embed` anywhere in `apps/gaia` | RESEARCH Q1 (embed cannot reach above its package). For loading and validating a hand-written YAML table see `internal/docgen/cli.go:249-260` (`const sinceFile = "data/since.yaml"`; `loadSince` reads it and wraps errors as `read since table %s: %w`, using `gopkg.in/yaml.v3`, import `:14`) |
| `components/error-search.jsx` | no client component in `apps/docs` outside a test fixture | RESEARCH Pattern 1; UI-SPEC "Search Contract" and "Linked Row Highlight" (10 s failure state, early matches, `:target` re-trigger) |
| `app/target-row.css` | the site has no custom CSS | UI-SPEC gives the rule verbatim |
| Browser (CDP) driver in `verify-search.mjs` | no browser harness | RESEARCH Pattern 4; assert `:target` in UI-SPEC's five cases |
| Generator-written `_meta.js` | generated folders have none today | hand-written `_meta.js` format above |
| TS and Rust API extraction | none | RESEARCH Q2 |
| Journal ledger and archive | none | RESEARCH Pattern 7 |

## Metadata

**Search scope:** `apps/docs`, `apps/gaia/{cmd,daemon,internal}`, `libs`, `scripts`, `deploy/docker`, `.github/workflows`, `.claude/skills`.
**Line numbers:** read this session, except where marked "per RESEARCH" or "per CONTEXT".
**Extraction date:** 2026-12-28
