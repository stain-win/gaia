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

`npm run build` runs `next build --webpack` and then
`scripts/build-agent-surface.mjs`, which writes `out/<url>.md` for every page
(root: `out/index.md`) and `out/llms.txt` from the same page list
(`scripts/lib/pages.mjs`). Requires Node 24 or newer.

## Docs host

One value, resolved by `docsHost()` in `scripts/lib/pages.mjs`, drives both the
site base URL (`metadataBase` and every page's `<link rel="canonical">`) and the
absolute links in `llms.txt`:

1. `DOCS_HOST` when set and non-empty (for example `DOCS_HOST=https://docs.example.com`),
2. otherwise `generated/site.json` `defaultDocsHost`, written by the Go generator
   from `daemon.DefaultDocsHost`.

It must be a bare `http(s)` origin with no path; anything else fails the build.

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

## Content rules

`scripts/check-content.mjs` runs before every build and fails it, naming file and
line, when a content file contains a raw HTML node or an `.mdx` file uses anything
beyond `Callout`, `Tabs` and `Tabs.Tab` (plus the matching named import from
`nextra/components`). In `.md`, write placeholders such as `<name>` inside code
spans or escape them as `\<name\>`; otherwise they are parsed as HTML tags.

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
