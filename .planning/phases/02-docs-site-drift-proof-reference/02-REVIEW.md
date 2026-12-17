---
phase: 02-docs-site-drift-proof-reference
reviewed: 2026-12-17T00:00:00Z
depth: standard
files_reviewed: 98
files_reviewed_list:
  - .github/workflows/ci.yml
  - .github/workflows/release.yml
  - .gitignore
  - .goreleaser.yaml
  - Makefile
  - apps/docs/.gitignore
  - apps/docs/Caddyfile.tmpl
  - apps/docs/README.md
  - apps/docs/app/[[...mdxPath]]/page.jsx
  - apps/docs/app/layout.jsx
  - apps/docs/app/not-found.jsx
  - apps/docs/content/_meta.js
  - apps/docs/content/index.mdx
  - apps/docs/content/reference/_meta.js
  - apps/docs/content/reference/index.md
  - apps/docs/data/since.yaml
  - apps/docs/mdx-components.js
  - apps/docs/next.config.mjs
  - apps/docs/package.json
  - apps/docs/project.json
  - apps/docs/redirects.txt
  - apps/docs/reserved-prefixes.txt
  - apps/docs/scripts/build-agent-surface.mjs
  - apps/docs/scripts/check-assets.mjs
  - apps/docs/scripts/check-content.mjs
  - apps/docs/scripts/check-urls.mjs
  - apps/docs/scripts/gen-caddyfile.mjs
  - apps/docs/scripts/lib/agent-copy.mjs
  - apps/docs/scripts/lib/fence.mjs
  - apps/docs/scripts/lib/flatten.mjs
  - apps/docs/scripts/lib/md-links.mjs
  - apps/docs/scripts/lib/pages.mjs
  - apps/docs/scripts/lib/redirects.mjs
  - apps/docs/scripts/lib/stamp.mjs
  - apps/docs/scripts/verify-site.mjs
  - apps/docs/test/ (13 test files, skimmed only)
  - apps/docs/urls.manifest
  - apps/gaia/cmd/clients.go
  - apps/gaia/cmd/daemon.go
  - apps/gaia/cmd/dev.go
  - apps/gaia/cmd/docs_export.go
  - apps/gaia/cmd/init.go
  - apps/gaia/cmd/rotate.go
  - apps/gaia/cmd/setup.go
  - apps/gaia/cmd/signals.go
  - apps/gaia/config/config.go
  - apps/gaia/config/schema.go
  - apps/gaia/daemon/daemon_lifecycle.go
  - apps/gaia/daemon/doctor.go
  - apps/gaia/daemon/doctor_daemon_checks.go
  - apps/gaia/internal/docgen/ (cli.go, configref.go, docgen.go, grpc.go, grpc_load.go, site.go, troubleshooting.go)
  - apps/gaia/internal/docmeta/docmeta.go
  - apps/gaia/tools/gen-docs/main.go
  - apps/gaia/go.mod
  - deploy/docker/Dockerfile.docs
  - deploy/docker/Dockerfile.docs.dockerignore
  - deploy/docker/README.md
  - deploy/docker/docker-compose.docs.yml
  - proto/gaia.proto
  - proto/gaia-client.proto
  - scripts/check-docs-drift.sh
findings:
  critical: 1
  warning: 6
  info: 6
  total: 13
  necessity: 0
status: issues_found
---

# Phase 02: Code Review Report

**Reviewed:** 2026-12-17
**Depth:** standard
**Files Reviewed:** 98 (Go test files and the JS test files were skimmed, not line-audited)
**Status:** issues_found

## Summary

The security-sensitive surfaces the phase added hold up well. I tried to break each of these and could not:

- Caddy redirect generation: `redirects.mjs` allows only `^/[a-z0-9][a-z0-9._/-]*$`, and `redirectDirectives` re-checks every line it builds.
- Trailing-slash `redir`: the regex admits only plain segment characters, so there is no `//host`, `/\host` or control-character open redirect.
- Docs-host handling on the Go side: `docsURLFor` re-validates at runtime.
- Make, release and goreleaser version and host handling: the shell metacharacter guards work.
- Generated docs: sensitive config keys never print a default, and there are no machine paths or secret values.
- Proto changes: comments only, no wire change.
- `daemon_lifecycle.go` and `doctor*.go`: no mTLS, encryption or rate-limit weakening. mTLS stays `RequireAndVerifyClientCert` with TLS 1.3, and doctor behaviour is unchanged apart from adding catalog methods.

The defects that remain fall into five groups:

- One pre-existing data-loss target in the Makefile.
- An unvalidated trust boundary in the JS docs-host resolver, which feeds the agent-read `llms.txt` and the canonical URLs.
- A hole in the `$(...)` guard on `DOCS_HOST` in the Makefile.
- A content-gate versus flattener contract mismatch that breaks the build for an allowed construct.
- A shutdown grace period that is shorter than the daemon's own graceful-stop window.

Daemon behaviour did change in phase 02 beyond docs generation: SIGINT/SIGTERM handling, `LockDB` on every stop path, and `clients register` progress moved to stderr. These are intentional (commits 8619b81 and 4a839fc) and are reviewed below as phase-introduced.

## Critical Issues

### CR-01: `make clean` deletes tracked client-library source (pre-existing)

**File:** `Makefile:208-213` (unchanged by this phase; blame 6c2c425f and 5f5f76eb)
**Issue:** The `clean` target runs `rm -rf $(LIBS_DIR)/rust` and `rm -rf $(LIBS_DIR)/js`, and also `$(LIBS_DIR)/go/proto`. `git ls-files libs/js libs/rust` lists 35 tracked files, including `package.json`, `src/` and `Cargo.toml`. CLAUDE.md describes `clean` as removing "build artifacts and generated proto files".
- **Failure scenario:** A developer with uncommitted edits in `libs/js/src` runs `make clean`, expecting to remove the binary. The edits are gone. CI-wide `make clean` leaves a tree that no longer builds the JS and Rust clients until `git checkout`.
- **Scope:** This predates the phase, but the phase touched the Makefile and added a `clean`-adjacent doc workflow.

**Fix:**
```make
clean:
	rm -f $(GO_BIN_DIR)/$(GAIA_BIN_NAME)
	rm -rf $(GO_BIN_DIR)/cross-build
	rm -f $(APP_DIR)/proto/*.pb.go
	rm -f $(LIBS_DIR)/go/proto/*.pb.go
	rm -rf $(LIBS_DIR)/js/dist $(LIBS_DIR)/rust/target
```

## Warnings

### WR-01: JS docs-host validator accepts userinfo, query, fragment and markup (phase-introduced)

**File:** `apps/docs/scripts/lib/pages.mjs:12,36-41` (consumed at `build-agent-surface.mjs:84,167,175`, `next.config.mjs:16`, `layout.jsx:18`)
**Issue:** `HOST_PATTERN = /^https?:\/\/[^/\s]+$/` accepts anything without `/` or whitespace. I ran it:
- `https://docs.gaia.dev@evil.example` passes `docsHost()`. Every canonical URL, `> Canonical:` line and `llms.txt` link then points at `evil.example`.
- `https://x)[a](https:` passes, so a host can close the Markdown link in `- [Title](${host}/...)` and open a second one.
- `https://h?x=1` and `https://h#f` also pass.

The Go side (`docsHostPattern`), the Makefile and the release workflow all enforce the strict bare-origin pattern, and `stamp.mjs` explicitly restricts values "that agents read and then act on". The host reaches `llms.txt` and `llms-full.txt` unchecked. `make docs-up` / compose passes `DOCS_HOST` straight into the image build with no `CHECK_DOCS_HOST`.
- **Failure scenario:** A mistyped or poisoned `DOCS_HOST` produces a published `llms.txt` whose links navigate agents to another host. The `verify-site` "points at the docs host" check passes, because it compares against the same `docsHost()` value.

**Fix:** Tighten `docsHost()` to the same shape as the Go pattern, allowing `http` only for loopback:
```js
const HOST_PATTERN = /^https?:\/\/[A-Za-z0-9]([A-Za-z0-9.-]*[A-Za-z0-9])?(:[0-9]{1,5})?$/
```
Add a test with `https://a@b`, `https://x)[a](https:`, `https://h?q` and `https://h#f`.

### WR-02: `$(...)` in an exported `DOCS_HOST` is executed by make before the guard runs (phase-introduced)

**File:** `Makefile:38`
**Issue:** The comment says DOCS_HOST "reaches the shell... through the environment, never pasted into a recipe line, and checked before anything uses it." But `export DOCS_HOST := $(DOCS_HOST)` expands the variable at parse time. An environment-imported variable is recursively expanded, so any `$(shell ...)` inside it runs while make parses the file, before `CHECK_DOCS_HOST` can reject it. I reproduced it with a stand-in Makefile: `DOCS_HOST='https://a$(shell echo INJECTED)' make build` printed `[https://aINJECTED]`.
- **Failure scenario:** A CI job or developer shell that carries a poisoned `DOCS_HOST` environment variable runs arbitrary commands at make parse time. In a release context the workflow gate does not help here: it protects goreleaser, not make.

**Fix:** Capture the raw text, which also makes the "checked before use" claim true:
```make
DOCS_HOST_RAW := $(value DOCS_HOST)
build cross-build docs-image: export DOCS_HOST := $(DOCS_HOST_RAW)
```
Then keep `CHECK_DOCS_HOST`, which rejects the leftover `$`, `(` and `)`. Verified with the stand-in Makefile: the env case then prints `[https://a$(shell echo INJECTED)]`, and the check rejects it.

### WR-03: Content gate allows `<Tabs defaultIndex>`, but the agent flattener rejects it, which fails the build (phase-introduced)

**File:** `apps/docs/scripts/check-content.mjs:34-38` versus `apps/docs/scripts/lib/flatten.mjs:125-129`
**Issue:** `ATTRIBUTES.Tabs` explicitly allows `defaultIndex="N"`, and `content-gate.test.mjs:174` asserts it is accepted. `tabItems()` in `flatten.mjs` fails with "accepts only an items attribute here" for any other attribute. Verified: `checkContent` returns `[]` for the source and `flattenMdx` throws `t.mdx: line 1: <Tabs> accepts only an items attribute here`.
- **Failure scenario:** An author writes `<Tabs items={[...]} defaultIndex="1">`. The content gate and `next build` pass, then `build-agent-surface.mjs` aborts `npm run build` with an error that contradicts the gate's own allowlist.

**Fix:** Either drop `defaultIndex` from `ATTRIBUTES.Tabs`, or make `tabItems` ignore `defaultIndex` (it has no meaning in the flat copy):
```js
const stray = attrs.filter((a) => a !== items && !(a.type === 'mdxJsxAttribute' && a.name === 'defaultIndex'))
```

### WR-04: 5-second forced-exit grace undercuts the daemon's 30-second graceful stop and skips audit flush (phase-introduced)

**File:** `apps/gaia/cmd/signals.go:15,73-81` versus `apps/gaia/daemon/daemon_lifecycle.go:203-231`
**Issue:** After the first SIGINT/SIGTERM, `watchShutdown` calls `os.Exit(128+sig)` once `shutdownGrace` (5 s) elapses. `Start` gives `GracefulStop` up to 30 s, then closes the audit logger (to flush it) and calls `LockDB`. With an in-flight unary RPC or a long `ListSecretsStream`, the timer fires at 5 s. The process exits before `auditLogger.Close()` runs, and in ephemeral mode before the temp-dir `RemoveAll` in `cmd/daemon.go`. The product constraint is "full audit coverage".
- **Failure scenario:** `systemctl stop` sends SIGTERM while an admin `SetSecret` or stream is in flight. At 5 s the process exits 143. Buffered audit entries, such as the webhook or internal backend, for the very operations being interrupted are lost. An ephemeral run leaves its cert directory behind.

**Fix:** Make the forced-exit grace at least the daemon's graceful window, for example `shutdownGrace = 35 * time.Second`, or derive both from one constant. Alternatively, have the force path call a daemon `Abort()` that closes the audit logger first.

### WR-05: Docs CI jobs have no timeout or concurrency control (phase-introduced)

**File:** `.github/workflows/ci.yml:135-213` (`docs-drift`, `docs-site`)
**Issue:** Neither new job sets `timeout-minutes`. `docs-site` runs `npm ci`, a Next build, then `docker compose up --build --wait` (which builds the whole site again), then `verify-site`. A hung container or Next build runs for the 6-hour default. No `concurrency` group cancels superseded PR runs. Actions are pinned by tag (`@v4`, `@v5`, `@v6`), not by SHA. This is consistent with the file's older jobs, but this is the repo's only job that builds and runs a container.

**Fix:**
```yaml
  docs-site:
    timeout-minutes: 20
  docs-drift:
    timeout-minutes: 10
```
Also add a workflow-level `concurrency: { group: ci-${{ github.ref }}, cancel-in-progress: true }`, and pass `--wait-timeout 120` to `docker compose up`.

### WR-06: Audit initialisation fails open, and an empty HMAC key falls back to a published constant (pre-existing; now documented)

**File:** `apps/gaia/daemon/daemon_lifecycle.go:103-106`, `apps/gaia/audit/redactor.go:19-24`
**Issue:** If `initAuditLogger` returns an error (an unknown backend `type`, a webhook with no URL), `Start` logs a warning and installs `audit.NoopLogger()`. The daemon then serves secrets with no audit trail. With an empty `audit.hmac_key`, the redactor hashes with the literal `gaia-default-hmac-key-change-me`. The new generated config reference states both behaviours in prose, which confirms they are real. They predate the phase.
- **Failure scenario:** A typo in an audit backend type in a production config starts the daemon with audit silently off. Anyone who has read the repo can brute-force low-entropy hashed values offline, because the HMAC key is the published default.

**Fix:** Fail closed when `audit.enabled` is true and initialisation fails:
```go
if err := d.initAuditLogger(); err != nil {
    return fmt.Errorf("audit logging is enabled but could not be initialised: %w", err)
}
```
Refuse, or at least warn loudly, when `hmac_key` is empty and audit is enabled.

## Info

### IN-01: Asset gate scans only `.html` and `.css`

**File:** `apps/docs/scripts/check-assets.mjs:252-262`
**Issue:** The gate's stated goal is that no script, font, image or frame loads from another host. `_next/static/chunks/*.js`, `.svg`, `.json` and the Next RSC `.txt` payloads are never scanned. A dependency that does `import('https://...')` or `fetch(...)` from a chunk passes. The HTML and CSS handling itself is thorough.
**Fix:** Either scan `.js` and `.svg` for absolute `https?://` literals with an explicit allowlist, or state the HTML/CSS-only scope in the header comment. A runtime `Content-Security-Policy` (see IN-04) would enforce it.

### IN-02: Three divergent fence trackers

**File:** `apps/docs/scripts/build-agent-surface.mjs:22-28`, `apps/docs/scripts/lib/agent-copy.mjs:28-33`, `apps/docs/scripts/lib/fence.mjs`
**Issue:** `fence.mjs` correctly requires a closing fence to carry no info string (`m[2].trim() === ''`). The other two copies close a fence on any line of at least the opener length, even `` ```js ``. In a hand-written page with a nested "```js" line inside a longer fence, `dropAlertOpeners` and `unescapeProse` would leave the code block early. They would then drop a `> [!WARNING]` line or unescape `\<` inside code. Generated pages are safe because `FenceFor` always out-lengthens the content.
**Fix:** Export one `fenceStep` from `lib/fence.mjs` with the info-string rule and use it in all three places.

### IN-03: Frontmatter `title` may span lines

**File:** `apps/docs/scripts/lib/pages.mjs:156-164`
**Issue:** `description` is rejected if it contains `\n`, but `title` is not. A YAML title such as `"a\nb"` is emitted into `# ${page.title}` (`build-agent-surface.mjs:100`) and `llms.txt` list lines, which splits the heading or entry. It is repo-controlled input, so the impact is low.
**Fix:** Apply the same single-line check to `title`.

### IN-04: No response hardening headers on the docs container

**File:** `apps/docs/Caddyfile.tmpl:6-58`
**Issue:** The site emits no `Content-Security-Policy`, `X-Content-Type-Options: nosniff`, `Referrer-Policy` or `X-Frame-Options`. The asset gate promises "reading a page never tells a third party who is reading it", which a `default-src 'self'` CSP would enforce at runtime. Next's inline hydration scripts would need `'unsafe-inline'`, or hashes.
**Fix:** Add at minimum `header { X-Content-Type-Options nosniff; Referrer-Policy no-referrer }`.

### IN-05: Markdown-negotiated requests for non-page assets, and for 404s

**File:** `apps/docs/Caddyfile.tmpl:35-58`
**Issue:** `@md_negotiated` excludes only `*.md`, `*.txt` and `/_next/*`. A client that sends `Accept: text/markdown, */*` for `/favicon.ico` or `*.html` is rewritten to `/favicon.ico.md` and gets a 404. A negotiated 404 also returns the HTML 404 page rather than markdown.
**Fix:** Restrict the rewrite to extensionless paths, or add `*.html *.ico *.xml *.json *.svg *.png` to the `not path` list.

### IN-06: Smaller build-script consistency issues

- `Makefile:201` (pre-existing): `cross-build` injects only `cmd.version`, not `gitCommit` or `buildDate`, so cross-built binaries report an empty commit and date, unlike `make build`.
- `Makefile:122-126`: `docs-image` passes `git describe` output as `DOCS_VERSION` without any check. `CHECK_BUILD_VERSION` allows `/` and `:`, but `stamp.mjs` forbids both. A tag such as `release/1.0` makes the image build fail late, inside `layout.jsx`'s `footerText`. Validate with the STAMP character set in the Makefile.
- `apps/docs/scripts/verify-site.mjs:42-46`: `rawGet` uses `node:http` even when the base URL is `https://`, so it speaks plaintext to the TLS port. It is currently only run against `http://127.0.0.1`.

---

_Reviewed: 2026-12-17_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
