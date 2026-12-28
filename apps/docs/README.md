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

## Runnable guides

A guide page is also its own test: `scripts/run-guide.mjs` runs the page's commands
in an empty sandbox, so a command that stops working fails CI instead of a reader.

**What runs.** Every fenced `sh` block in a spec's source page, in document order
(including blocks inside list items), each in a fresh `bash -euo pipefail` with
`HOME` set to the sandbox. No shell state carries from one block to the next: a
variable exported in one block is unset in the next.

**Block rules.** Line 1 of every block is `cd <dir>` and line 2 is
`# Requires: <items>`: comma-separated paths (`./gaia`, `passphrase.txt`) and
commands (`curl`, `docker`), or `none` alone. The runner fails a block whose
named path or command is missing. Line 3 may be `# step: download key=path`.
A block that breaks these rules is reported as `file:line`.

In the integration guides and the skills, a block of several commands also runs
them between `(set -eu; cd <dir>` and `)`, so that pasted into a shell it stops at
the first failure; any `export` stays above. Set `trap 'rm -f <file>' EXIT` before
writing a `*-secrets.json` file.

**Download markers.** The block holding a `# step: download` line is not run as
written. The runner places a build from the commit under test at the named path:

| Key | The runner places |
| --- | --- |
| `gaia` | the file given by `--binary` |
| `gaia-linux` | the file given by `--linux-binary`, which defaults to `--binary` on a Linux host; a page that needs it with no Linux binary available fails and names `--linux-binary` |
| `ansible` | the repository's `deploy/ansible` tree |
| `example/<name>` | the files of `examples/<name>` as a fresh clone would have them; `<name>` needs a `compose.gaia.yaml`. Not for `env: systemd` |
| `nextjs-leak` | test only: `scripts/scan-browser-leak.mjs` and the files of `test/fixtures/nextjs-leak`, which make the Next.js app leak its secret; refused for a page under `content/` or in a skill |

**Expected output.** A `text` block that is the immediate next sibling of an `sh`
block (no prose between them) is its expected output: every non-blank line must
appear in the block's output. The last `sh` block of a page must have one, and a
page needs at least one `sh` block. Use `.md` for runnable pages: an `.mdx` source
is rejected, because `Tabs` can hold alternatives that must not both run.

**Spec files.** `data/guides/<name>.yaml` (the name matches `^[a-z0-9-]+$`) has
these keys:

| Key | Meaning |
| --- | --- |
| `source` | the page, relative to `apps/docs` |
| `env` | `dir` (the only value so far) |
| `after` | specs that run first, in the same sandbox |
| `teardown` | a shell command that always runs at the end (may be empty) |
| `timeout_seconds` | the budget for the whole run |
| `assets` | optional: a map from a sandbox heredoc target (`~/...` or `/...`) to the repository file it must equal |
| `client` | optional, `env: dir` only: `{ lang, dir }`, the project below `~/` that the page builds with a Gaia client; `lang` is `go`, `rust` or `js` |

**Heredoc byte-equality.** A page delivers a file with
``cat > <target> <<'EOF'``. When the spec lists that target under `assets`,
`test/heredoc-assets.test.mjs` fails unless exactly one heredoc on the page writes
it and its payload equals the repository file, byte for byte (the final newline
included). A file payload therefore cannot drift from `deploy/`.

**Release pin.** `data/release.yaml` holds the release tag. `make guide-binary`
stamps the binary with it, and `test/release-pin.test.mjs` fails when a page's
`VERSION=` download assignment or `Gaia <version>` expected line differs from it.

**Example downloads.** A block that downloads `examples/<name>` for a reader has a
`REF=` line naming the branch or tag of the archive. All of them, in the guides
and in the language skills, say `REF=main`, or all say the tag in
`data/release.yaml`; the docs tests fail on anything else.
`make release-pins VERSION=x.y.z` moves them to the new tag with the other pins,
and changes nothing if they disagree. Client versions are not moved (see below).

**Test-only pages.** A spec whose `source` is under `test/guides/` runs a page
that is not published. `ansible-rerun.md` runs the Ansible deployment a second
time, `nextjs-leak-scan.md` makes the Next.js app leak its secret and requires the
scanner to report it (the `nextjs-leak` download key works only on such a page),
and `clients-revoke.md` follows the lost-certificate steps of `cert.valid`.
`clients-revoke` is meant for CI: it revokes a client, which a coding agent must
not do from its own shell without the user asking. Revocation closes the client
API to that client; a name that is also in `tls.admin_common_names` keeps admin
access.

**Client runs.** A spec with a `client` key runs twice in CI, with the published
client and with `libs/`, and a waiver can invert the published run: see
[Published client and `libs/`](#published-client-and-libs).

**Adding a reference.** A new language needs:

1. `examples/<name>/`, with a `compose.gaia.yaml` that joins the Docker Compose
   stack and the client pinned to an exact published version.
2. `content/integrations/<name>.md`, with its download block (`# step: download
   example/<name>=./<name>`) and the same `REF=` as the other pages, its key in
   `content/integrations/_meta.js`, and a spec `data/guides/integration-<name>.yaml`
   with `after: [deployment-docker-compose]` and a `client` key.
3. For a skill: an entry in `scripts/lib/skills.mjs`, then what the comment at
   the top of that file lists, the install command on `content/skills/index.md`,
   and a spec with `after: [skill]`.
4. A new language of client also needs a recipe in `scripts/lib/client-swap.mjs`
   and any toolchain step in `.github/workflows/ci.yml`. A new browser-facing
   route in `examples/nextjs` needs its surface in
   `scripts/scan-browser-leak.mjs`.
5. `npm run urls:update` for the new URLs.

Once the pages say `REF=<tag>`, that tag does not hold a reference added after
it, so the new page's download fails for a reader until the next release.

**Compose projects.** Every run sets `COMPOSE_PROJECT_NAME=gaia-guide-<spec>-<8 hex>`
in the child environment. Compose prefers it to a file's top-level `name:`, so a
spec's `teardown` (for example `docker compose down -v --remove-orphans`) can only
reach that run's own project, never a developer's.

```sh
# Build the binary the runner substitutes for the download step.
make guide-binary

# Run one spec; add --linux-binary <path> when the host is not Linux and the page needs it.
node apps/docs/scripts/run-guide.mjs quickstart --binary bin/guide/gaia-linux-amd64

# Run it again with the Gaia client from this repository's libs/ (needs `client`).
node apps/docs/scripts/run-guide.mjs integration-go --binary bin/guide/gaia-linux-amd64 --local-libs

# List every spec, and every run CI makes of them.
node apps/docs/scripts/run-guide.mjs --list --json
node apps/docs/scripts/run-guide.mjs --matrix --json
```

The last output line is exactly `PASS <spec>` or `FAIL <spec>: <reason>`.

## Published client and `libs/`

A reference integration (the sample app of the Docker Compose guide and every
example under `examples/`, in its guide and in its language skill) runs twice in
CI, both times against a daemon built from the commit under test:

- **published**: the page as committed, with the client a reader installs today;
- **local** (`--local-libs`): the same page with only that client dependency
  swapped for this repository's `libs/`, which is what the next release ships.

So a daemon or `.proto` change that breaks either client fails the build.

**The swap.** As soon as the project named by `client.dir` is complete (for Go:
`go.mod`, `main.go` and `Dockerfile`), and before the next block, the runner
puts this repository's client into the project (`scripts/lib/client-swap.mjs`).
Go: `libs/go` is copied to `<dir>/.libs/go`, the module is replaced with it and
`go mod tidy` runs, all with `GOWORK=off`. Rust: a copy of `libs/rust` patches
the crates.io crate and `cargo update` rewrites the lock file, so the host needs
`cargo`. JavaScript: a stamped copy of `libs/js` is packed into the project and
the manifest and lock file point at it. Nothing in the repository is changed.

**The proof.** After the last block, in both kinds of run, the runner builds the
`build` stage of the project's Dockerfile and asks it which client it holds
(`go version -m` on the binary, `cargo tree` for Rust, the installed package for
JavaScript). A published run must show the pinned version, and a local run the
copy of `libs/`; anything else fails. The log has a `client proof` line.

### Merging an intentional break

`data/client-waiver.yaml` holds the waivers. It is empty unless a change breaks a
published client on purpose. One entry per language:

```yaml
waivers:
  - lang: go
    version: v0.0.0-20261223150011-ac493a6bf89c   # the pinned published version, exactly
    expected_failure: "production/database_url is empty"   # 12 characters or more
    reason: "why this break is wanted, and which release ends it"
```

An entry inverts only the **published** run of that language's references. That
run must then fail, in a block of the tested page that exits with an error, with
`expected_failure` in that block's output. Success fails CI, and so does another
failure (a timeout or a wrong output, even after the message) or a failure in a
prerequisite page. The **local** run is never waived. The entry stops being valid
when the pinned version changes, and `npm --prefix apps/docs test` says so before
any guide job runs. The job log prints the reason.

While an entry exists, a prerequisite page of that language is switched to
`libs/` so the run can get past it. Today there are two:

- the sample app of the Docker Compose guide, a Go program that runs before every
  example: a `go` entry switches it;
- the Next.js example, which runs before the browser leak scan
  (`integration-nextjs-leak`): a `js` entry switches it in that chain.

The example under test keeps the published client.

Which entries a break needs: one for every language whose published client no
longer works with the new daemon or with its example, and no others.

- **A wire break** (a daemon or `.proto` change that published clients cannot
  work with) normally needs `go`, `rust` and `js`. Without the `go` entry, a
  `rust` or `js` run stops on the Docker Compose page, whose Go sample app is
  broken too, and a failure there is never waived.
- **A break limited to one client library** needs only that language's entry. For
  example, the library's API changed and its example follows, so the example no
  longer compiles against the published version. A `go` entry added beside it
  would fail CI, because the Go programs still pass with the published client.

### Moving a published pin after a release

A commit cannot contain its own module version, so the pin moves in a follow-up
change, once the client is released. `make release-pins` does not move client
pins. For Go, with `<commit>` a commit on `main` that holds the `libs/go` to
publish:

1. Move the example (`go.mod` and `go.sum`):

   ```sh
   (cd examples/go-service && GOWORK=off go get github.com/stain-win/gaia/libs/go@<commit> && GOWORK=off go mod tidy)
   ```

2. Put the same version on the `require` line of `deploy/docker/app/go.mod` (no
   `go.sum` is committed there) and in the `app/go.mod` heredoc of
   `content/deployment/docker-compose.md`; the two must stay equal byte for byte.
3. Remove the `go` entry from `data/client-waiver.yaml`, if there is one.
4. Run `npm --prefix apps/docs test`: it fails if the two Go programs pin
   different versions, if the heredoc differs, or if a stale waiver is left.

For Rust and Next.js the pin is the exact version in
`examples/rust-actix/Cargo.toml` and `examples/nextjs/package.json`. Move each
with its lock file, remove a `rust` or `js` waiver, and run the same tests; they
name the pages and skills that still state the old version.

## CI

`.github/workflows/ci.yml` runs these docs jobs on every push and pull request to
`main` and `develop`. All have read-only repository access and use no secrets.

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

**Guide specs**, **Guide `<spec>`** and **Guide `<spec>` (local libs)** run every
runnable guide. `guides-list` reads
`node apps/docs/scripts/run-guide.mjs --matrix --json` and the `guides` job uses it
as its matrix: one job per spec, and a second one, `(local libs)`, for a spec with
a `client` key. Each builds a Linux binary from the current commit with
`make guide-binary` and runs
`run-guide.mjs "$GUIDE" --binary bin/guide/gaia-linux-amd64`, adding
`--local-libs` when `CLIENT` is `local`. The values reach the script only through
the `GUIDE` and `CLIENT` environment variables, quoted. A spec added by a later
change enters CI with no edit to the workflow. No path filter, condition or
`continue-on-error` may skip a run, and `test/ci-workflow.test.mjs` fails if one
is added.

- Fix: read the `FAIL <spec>: <reason>` line and the last 40 output lines the
  runner prints, then fix the page or the code it documents.
- Reproduce locally with the commands in "Runnable guides" and "Published client
  and `libs/`".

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
