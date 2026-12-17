# Gaia docs site

Nextra 4 (Next.js App Router) static export of the Gaia documentation. The build
output in `out/` is plain files that any static server can serve; it also carries
the agent surface: a flat `.md` copy of every page and `llms.txt`.

Reference pages under `content/reference/` are **generated** from the Gaia source
(Cobra command tree today). Do not edit them by hand; regenerate them.

## Regenerate, build, preview

```bash
# From the repository root: regenerate the committed reference pages.
make docs-generate

# Install exactly what package-lock.json pins, then build the static site.
npm --prefix apps/docs ci --ignore-scripts
npm --prefix apps/docs run build      # -> apps/docs/out/

# Live preview with hot reload.
npm --prefix apps/docs run dev

# Unit tests for the build scripts.
npm --prefix apps/docs test
```

`npm run build` runs `next build --webpack`, then `scripts/check-urls.mjs` (the
published-URL contract, see below), then
`scripts/build-agent-surface.mjs`, which writes `out/<url>.md` for every page
(root: `out/index.md`) and `out/llms.txt` from the same page list
(`scripts/lib/pages.mjs`); the last build step, `scripts/gen-caddyfile.mjs`, writes
`build/Caddyfile` from `Caddyfile.tmpl`. Requires Node 24 or newer.

## Run locally

One chain takes the Cobra command tree to a site served over HTTP and checked:

```bash
make docs-generate   # regenerate the committed reference pages from the Cobra tree
make docs-site       # npm ci + build: apps/docs/out/ and apps/docs/build/Caddyfile
make docs-up         # build the image, start Caddy, wait until healthy
# browse http://127.0.0.1:8080  (HTML), or send `Accept: text/markdown` for markdown
make docs-verify     # fetch /llms.txt, follow every link, check types and fences
make docs-down       # stop the container
```

`make docs-image` builds the image alone as `gaia-docs:local`. `make docs-up` is
what the verify step needs; `docs-site` is the same build the image runs
internally, kept as its own target so you can build and inspect `out/` without
Docker.

The container serves each page as HTML (`/reference/cli/clients-register`), as a
flat markdown sibling (`/reference/cli/clients-register.md`), and as markdown when
the request carries `Accept: text/markdown` (the response has `Vary: Accept`).
Negotiation keys on the `Accept` header only, never on who is asking. `llms.txt`
is served from the root.

Every response, the 404 page included, carries a `Content-Security-Policy` that
limits scripts, styles, images, fonts and requests to the site itself and forbids
framing, plus `X-Content-Type-Options: nosniff`. The policy allows inline scripts
and styles because the static export needs them; it does not allow `eval` or any
other host. `make docs-verify` checks the header on each kind of response. If you
serve the export from another web server, copy the policy from `Caddyfile.tmpl`.

Settings, all optional:

| Variable | Used by | Meaning |
|----------|---------|---------|
| `DOCS_HOST` | image build, `make docs-site` | bare `http(s)` origin for canonical URLs and `llms.txt` links (default: `defaultDocsHost` from `generated/site.json`) |
| `DOCS_VERSION` | image build | version label (default `dev`; `make docs-image` passes `git describe`) |
| `DOCS_COMMIT` | image build | commit label (default `unknown`; `make docs-image` passes the short hash) |
| `DOCS_PORT` | `make docs-up`, `make docs-verify` | host loopback port (default `8080`) |

The container runs as a non-root user with a read-only root filesystem (writable
`tmpfs` at `/tmp` only), all Linux capabilities dropped, `no-new-privileges`, the
Caddy admin API off, and its port bound to `127.0.0.1`. `verify-site.mjs` expects
the `llms.txt` links to start with the docs host the site was built with, so build
and verify with the same `DOCS_HOST`.

Putting the image on a real host is a manual step outside this phase: this repo
builds the image and runs it locally; it does not deploy it.

## Docs host

One value, resolved by `docsHost()` in `scripts/lib/pages.mjs`, drives both the
site base URL (`metadataBase` and every page's `<link rel="canonical">`) and the
absolute links in `llms.txt`:

1. `DOCS_HOST` when set and non-empty (for example `DOCS_HOST=https://docs.example.com`),
2. otherwise `generated/site.json` `defaultDocsHost`, written by the Go generator
   from `daemon.DefaultDocsHost`.

It must be a bare `http(s)` origin with no path; anything else fails the build.

The same variable sets the host `gaia doctor` prints in `remediation.docs_url`:
`make build`, `make cross-build` and the release workflow pass it to the binary
at build time (`make build DOCS_HOST=https://docs.example.test`). For the
binary it must be a bare `https` origin (a host name and an optional port); the
build refuses anything else, and an empty value keeps the compiled default,
`daemon.DefaultDocsHost`. The release workflow requires the `DOCS_HOST`
repository variable and fails the release when it is empty or malformed.

## URL scheme

| Item | Value |
|------|-------|
| Trailing slash | none: canonical `/reference/cli/clients-register` |
| CLI slug | `CommandPath()` minus the leading `gaia`, words joined with `-` (`clients-register`, `certs-create-ca`); the root command `gaia` is `/reference/cli` |
| gRPC slug | `/reference/grpc/gaia-admin`, `/reference/grpc/gaia-client` |
| Config | `/reference/config` |
| Check ids | `/troubleshooting/<dotted-id>` |
| `.md` sibling | `<url>.md`; the root is `/index.md`; a section index such as `/reference/cli` is `/reference/cli.md` |
| Build-time host variable | `DOCS_HOST` (never `GAIA_*`) |

## The URL contract

Published URLs are a contract: an agent or a shipped binary may have one
hard-coded. Three committed files hold it, and `scripts/check-urls.mjs` enforces
them on every `npm run build` (it runs right after `next build`):

| File | Purpose |
|------|---------|
| `urls.manifest` | every published URL, sorted byte-wise, one per line; **append-only** |
| `redirects.txt` | `<from> <to>` pairs served as 301 (page and its `.md` twin) |
| `reserved-prefixes.txt` | prefixes later phases own (`/quickstart`, `/concepts`, `/deployment`, `/integrations`, `/mcp`, `/skills`); no page may use one |

The build fails when a built page is missing from the manifest, when a manifest
URL is neither a built page nor a redirect source, when a redirect target is not a
built page (no dangling, chained or looping redirects), when a redirect source is
also a live page, or when a page sits under a reserved prefix.

### Adding a page

Add the content, run `npm run build` (it fails, naming the new page), then run
`npm run urls:update` and commit the new `urls.manifest` lines. `urls:update`
only appends; it never removes a line.

### Moving or removing a page

1. Add a line `<old-url> <new-url>` to `redirects.txt`. The new URL must be a
   built page; the `.md` twin is redirected automatically.
2. Keep the old URL's line in `urls.manifest`. Never delete a manifest line.
3. Run `npm run build`. It fails if the target is not a built page, if the source
   is still a live page, or if the redirect chains onto another redirect.

`npm run urls:check-base -- <git-ref>` (for example `origin/main`) additionally
fails, naming the URL, when a line of the manifest at that ref is gone from the
working copy. A base without a manifest passes with a notice.

`redirects.txt` becomes Caddy configuration, so each line is validated before it
is written: exactly two fields, each a literal same-site path of `[a-z0-9._/-]`
starting with `/` (no scheme, `//`, `..`, backslash, `%`, `#`, `?`, quote,
backtick, `$`, `{}` or whitespace, no trailing slash, no `.md` suffix). A bad line
fails the build with its line number. Nothing from a request ever reaches a
redirect's `Location`.

## Content rules

`scripts/check-content.mjs` runs before every build and fails it, naming file and
line, when a content file contains a raw HTML node or an `.mdx` file uses anything
beyond `Callout`, `Tabs` and `Tabs.Tab` (plus the matching named import from
`nextra/components`). In `.md`, write placeholders such as `<name>` inside code
spans or escape them as `\<name\>`; otherwise they are parsed as HTML tags.

## CI

`.github/workflows/ci.yml` runs two jobs on every push and pull request to `main`
and `develop`. Both have read-only repository access and use no secrets.

**Docs drift** runs `make docs-check-drift`: it regenerates the reference
(`make docs-generate`) and fails when any file under `apps/docs` is modified,
deleted or new afterwards. A whitespace-only or trailing-newline difference fails
too. The failure annotation reads `Generated docs are stale` and names every
affected file, for example `apps/docs/content/reference/cli/start.md` after a flag's
help text changed. It never commits anything.

- Fix: run `make docs-generate` and commit the result.
- The same check runs locally with `make docs-check-drift`; it prints nothing when
  the committed pages match the generator. It compares the working tree with what
  is committed, so commit or discard your own edits under `apps/docs` first.
- A line reading `docs generation failed` means the generator itself did not run
  (for example a proto element without a comment); its output is printed under it.

**Docs site** installs the pinned dependencies (`npm ci --ignore-scripts`) and runs
`npm test`, then `npm run build` (content gate, URL rules, agent surface, asset
gate, Caddyfile). On pull requests it then runs
`npm run urls:check-base -- origin/<base branch>`, which fails when a line of
`urls.manifest` was removed. Finally it builds the Caddy container, starts it on
the runner's loopback, and walks the served site with `scripts/verify-site.mjs`.

- Fix: read the first `FAIL <check>: <reason>` line in the job log, or the
  `urls.manifest` line named by the base check, and follow the rule that README
  section describes (the manifest is append-only; add a redirect instead).
- Reproduce locally with `make docs-up && make docs-verify`, then `make docs-down`.
- The container build stamps the version as `ci-<run number>`: the stamp only
  accepts letters, digits and `.` `_` `+` `-`, which excludes a branch name.
- CI uses the compiled default docs host; it does not need `DOCS_HOST`.

Nx wraps the same commands as the `docs` project: `nx run docs:generate`,
`docs:build`, `docs:test`, `docs:check-drift` and `docs:verify`.

## Accepted advisories

Dependencies are exact-pinned and `package-lock.json` is committed. No `npm audit`
gate is part of any script, because these advisories are accepted on purpose:

- **next@16.1.7.** `npm audit` lists advisories against this version. Every one
  concerns a runtime-server feature: Server Actions, `use cache`, Image
  Optimization, middleware or rewrites. This site is `output: 'export'` with
  `images.unoptimized`, served as static files; none of those code paths exist in
  production. Accepted; the version was confirmed with the maintainer before the
  first install.
- **zod 4.1.13 (forced through `overrides`).** `nextra` and `nextra-theme-docs`
  4.6.1 declare `zod ^4.1.12`, but zod 4.4 and later make every page fail to
  prerender (Nextra's `Layout` validation rejects the props), so the build only
  works on 4.1.13 to 4.3.6. That range sits inside a published zod advisory
  (memory exhaustion when validating oversized collections). The only input zod
  parses here is this repository's own layout props at build time, never
  untrusted data. Accepted; revisit when Nextra fixes the schema.
- Build-time-only tooling (`postcss`, `katex`, `minimatch`, and similar) processes
  trusted repository content only. `sharp`'s install script is skipped by
  `--ignore-scripts` and is not needed with unoptimized images.
