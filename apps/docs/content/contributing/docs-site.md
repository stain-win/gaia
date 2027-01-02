---
title: "Working on the docs site"
description: "Add a page, a guide spec or an error row, and know what the build and CI check."
---

# Working on the docs site

The site in `apps/docs` is a static export built with Next.js and Nextra. Its output is plain files that any static server can serve, with a markdown copy of every page, `llms.txt` and `llms-full.txt` for agents.

Run the commands from the root of the repository, on Node.js 24 or later. The other tools are on [Building from source](/contributing/building).

## Build and preview

```bash
make docs-generate                        # write the generated pages
npm --prefix apps/docs ci --ignore-scripts
npm --prefix apps/docs run build          # the site goes to the out folder of apps/docs
npm --prefix apps/docs run dev            # live preview with reload
npm --prefix apps/docs test
```

The build runs, in this order: the content rules, `next build`, the search index, the URL contract, the agent files, a check that no built page loads anything from another host, and the Caddy configuration.

To check the site as it is served, run it in its container:

```bash
make docs-site            # install and build
make docs-up              # build the image, start Caddy, wait until it is healthy
make docs-verify          # follow every link of llms.txt, check types, headers and fences
make docs-verify-search   # paste errors into the search box, in headless Chrome
make docs-down
```

The container listens on `http://127.0.0.1:8080`, or on the port in `DOCS_PORT`, and on your own machine only. It runs as a user without rights, on a read-only file system, with no Linux capabilities and with the Caddy admin API off. It serves each page as HTML, as markdown at the page's URL with `.md` added, and as markdown when the request's `Accept` header asks for markdown. `make docs-verify-search` needs Chrome; `CHROME_PATH` names one outside the usual place.

`make docs-image` builds the image alone, tagged `gaia-docs:local`, from `deploy/docker/Dockerfile.docs`, and `deploy/docker/docker-compose.docs.yml` runs it. The image is no part of a Gaia deployment and holds no secrets.

Every response carries a `Content-Security-Policy` that keeps scripts, styles, images, fonts and requests on the site and forbids framing. If you serve the export with another web server, copy the policy from [`Caddyfile.tmpl`](https://github.com/stain-win/gaia/blob/main/apps/docs/Caddyfile.tmpl). The pages repeat the policy in a meta tag, without the framing rule, for a host that sends no such header.

### Where the site is published

The public site, <https://stain-win.github.io>, is on GitHub Pages. The workflow of [the site repository](https://github.com/stain-win/stain-win.github.io) builds it from `main` once a day; to publish sooner, start that workflow by hand. GitHub Pages differs from the image: it sends no security headers of ours, returns markdown only at the `.md` addresses, gives a 404 for an address with a trailing slash, and cannot redirect a renamed page. Check it with:

```bash
node apps/docs/scripts/verify-site.mjs --static-host https://stain-win.github.io
```

### The docs host

One value sets the canonical links of the pages and the links in `llms.txt`: `DOCS_HOST` when it is set, otherwise the default in `apps/docs/generated/site.json`. It is a bare `http` or `https` origin without a path. Build and verify with the same value. The image build also takes `DOCS_VERSION` and `DOCS_COMMIT`, the labels of the build; `make docs-image` sets them from `git`.

`make build`, `make cross-build` and the release workflow also give `DOCS_HOST` to the binary, for the documentation links that `gaia doctor` prints. The binary takes a bare `https` origin only.

## What is generated from what

`make docs-generate` writes these files. Do not edit them; change the source and run it again.

| Pages | Source |
|-------|--------|
| [CLI reference](/reference/cli) | the command tree in `apps/gaia/cmd`, with the first release of each command from `apps/docs/data/since.yaml` |
| [gRPC reference](/reference/grpc) | the `.proto` files in `proto`, comments included |
| [Configuration](/reference/config) | the configuration code of the daemon |
| [Client libraries](/reference/clients) | each library's `api.json` and its prose in `apps/docs/data/clients` |
| [Error messages](/troubleshooting/errors) and the search data | `apps/gaia/internal/errorcatalog/errors.yaml` |
| [Troubleshooting](/troubleshooting) | the procedures of the `gaia doctor` checks in the daemon |
| the default docs host | the daemon's compiled default |

The generator fails when a command has no entry in `since.yaml`, or an element of a `.proto` file has no comment. After a change to any source, run `make docs-generate` and commit the result. `make docs-check-drift` tells you whether you forgot; it rewrites the generated files in place, so commit or set aside your own edits under `apps/docs` first.

### Add an error message

The error table comes from `apps/gaia/internal/errorcatalog/errors.yaml`. It has a row for each defined error and for the other messages that users meet most:

| Field | Holds |
|-------|-------|
| `id` | the row's address on the site; never rename it |
| `surfaces` | the programs that print the message: `cli`, `doctor`, `daemon`, `go`, `rust`, `js` |
| `message` | the message as printed, with `<name>` for each part that varies |
| `cause` | one sentence |
| `fix` | one or two sentences |
| `docs` | optional: the site path of a longer procedure |

A test compares the table with the sources in both directions: a new defined error without a row fails, and so does a row whose message no source holds. In the command code only the errors made with `NewGaiaError` count as defined, so add a row by hand for another message that users will meet.

```bash
(cd apps/gaia && GOWORK=off go test ./internal/errorcatalog/)
make docs-generate
```

### Change a client library

A test in each library compares its public API with the committed `api.json` and fails when they differ. In Go and JavaScript a public item without a doc comment fails it too. Write the file again with the command for your language, then run `make docs-generate`:

```bash
(cd libs/go && UPDATE_API_SNAPSHOT=1 GOWORK=off go test ./client -run TestAPISnapshot)
(cd libs/js && npm ci --ignore-scripts && UPDATE_API_SNAPSHOT=1 npm test -- api-snapshot)
(cd libs/rust && UPDATE_API_SNAPSHOT=1 cargo test --test api_snapshot)
```

The introduction, the install and connect steps and the errors of each library page come from `apps/docs/data/clients`.

## Add a page

1. Write the page under `apps/docs/content`, with `title` and `description` in its front matter and one H1.
2. Name it in the `_meta.js` of its folder. The order of the keys is the order of the sidebar, of `llms.txt` and of the previous and next links.
3. Link it from the index page of its section.
4. Run the build. It fails and names the new page, because `apps/docs/urls.manifest` does not list it.
5. Append the URL, build again and commit the manifest with the page:

```bash
npm --prefix apps/docs run urls:update
npm --prefix apps/docs run build
```

### Content rules

The build stops, naming the file and line, at a raw HTML node, or at an `.mdx` file that uses anything but `Callout`, `Tabs` and `Tabs.Tab` from the Nextra components package. Write placeholders such as `<name>` inside code, or they are read as HTML tags.

Under `/contributing`, a test also checks that every make target and repository path a page names exists. Write paths from the root of the repository.

## The URL contract

A published URL may be hard-coded in an agent or a shipped binary, so none is ever dropped. Three files in `apps/docs` hold the contract:

| File | Holds |
|------|-------|
| `urls.manifest` | every published URL, one per line, sorted byte-wise; lines are only added |
| `redirects.txt` | `<from> <to>` pairs, served as 301 for the page and its `.md` copy |
| `reserved-prefixes.txt` | prefixes kept for later pages; no page may use one |

The build fails when a built page is missing from the manifest, when a manifest URL is neither a page nor a redirect source, when a redirect points at something that is not a page or at another redirect, when a redirect source is still a page, or when a page sits under a reserved prefix.

Addresses follow these rules:

| Page | Address |
|------|---------|
| any page | no trailing slash; its markdown copy is the address with `.md`, and the root's is `/index.md` |
| a CLI command | `/reference/cli/` and the command without `gaia`, words joined with `-`, such as `certs-create-ca` |
| a gRPC service | `/reference/grpc/gaia-admin` and `/reference/grpc/gaia-client` |
| the configuration reference | `/reference/config` |
| a `gaia doctor` check | `/troubleshooting/` and the check's id, dots included |

To move or remove a page:

1. Add the line `<old-url> <new-url>` to `redirects.txt`. The new URL must be a built page.
2. Keep the old URL's line in `urls.manifest`.
3. Run the build.

A line of `redirects.txt` becomes web server configuration, so it holds exactly two same-site paths made of lowercase letters, digits, `.`, `_`, `/` and `-`, without a trailing slash or `.md`. Nothing from a request reaches the `Location` of a redirect. This command also fails when a manifest line of an earlier commit is gone:

```bash
npm --prefix apps/docs run urls:check-base -- <base-ref>
```

## Runnable guides

A guide page is its own test. The runner executes the page's commands in an empty sandbox, so a command that stops working fails CI instead of a reader.

**What runs.** Every fenced `sh` block of the page, in order, each in a new `bash -euo pipefail` with `HOME` set to the sandbox. Nothing carries from one block to the next: an exported variable is gone in the next block.

**Block rules.** Line 1 of every block is its `cd` command and line 2 is `# Requires:` with comma-separated paths and commands, or `none`; the runner fails a block when one of them is missing. In the integration guides and the skills, a block of several commands also wraps them in a subshell that starts with `set -eu` and the same `cd`, so that a pasted block stops at the first failure. An `export` stays above the subshell, so that it stays set in the reader's shell.

**Expected output.** A `text` block directly after an `sh` block is its expected output: every non-blank line must appear. A page needs at least one `sh` block, and its last one needs such a `text` block. Runnable pages are `.md`, not `.mdx`.

**Downloads.** A block whose third line is `# step: download key=path` is not run. The runner puts a build from the commit under test at that path instead:

| Key | The runner places |
|-----|-------------------|
| `gaia` | the binary given by `--binary` |
| `gaia-linux` | the binary given by `--linux-binary`, which defaults to `--binary` on a Linux host |
| `ansible` | the `deploy/ansible` tree |
| `example/<name>` | the files of `examples/<name>` as a fresh clone has them |
| `nextjs-leak` | for the leak test only, not for a published page or a skill |

**Spec files.** Each guide has a spec `apps/docs/data/guides/<name>.yaml`, with a name of `a-z`, `0-9` and `-`:

| Key | Meaning |
|-----|---------|
| `source` | the page, relative to `apps/docs` |
| `env` | `dir` for a sandbox folder, or `systemd` for a container booted with systemd |
| `after` | specs that run first in the same sandbox |
| `teardown` | a command that always runs at the end, may be empty |
| `timeout_seconds` | the time budget of the whole run |
| `assets` | optional: heredoc targets and the repository files they must equal |
| `client` | optional, `env: dir` only: `lang` (`go`, `rust` or `js`) and `dir`, the project below `~/` that the page builds with a Gaia client |

A page delivers a file with ``cat > <target> <<'EOF'``. For a target listed under `assets`, a test fails unless exactly one heredoc writes it and matches the repository file byte for byte. Put `trap 'rm -f <file>' EXIT` before a block writes a `*-secrets.json` file.

A spec whose page lies under `apps/docs/test/guides` tests something that is not published. One of them, `clients-revoke`, revokes a client and is meant for CI: a coding agent must not run it on your machine unless you ask for it.

Every run gets its own Compose project name, so a teardown cannot reach your own containers.

```bash
make guide-binary
node apps/docs/scripts/run-guide.mjs quickstart --binary bin/guide/gaia-linux-amd64
node apps/docs/scripts/run-guide.mjs integration-go --binary bin/guide/gaia-linux-amd64 --local-libs
node apps/docs/scripts/run-guide.mjs --list --json
node apps/docs/scripts/run-guide.mjs --matrix --json
```

`make guide-binary` builds for your own system and names the file after it; the commands above name the file of a 64-bit x86 Linux host. Add `--linux-binary <path>` when the host is not Linux and the page needs a Linux binary. The last line of a run is `PASS <spec>` or `FAIL <spec>: <reason>`.

### Release pins

`apps/docs/data/release.yaml` holds the release tag that the guides are written for, and a test fails when a page states another version. `make guide-binary` stamps the binary with that tag. `make release-pins VERSION=x.y.z` moves the tag, the guides, the Ansible inventories and the `REF=` line of each example download; see [Releasing and publishing](/contributing/releasing). All example downloads say `REF=main`, or all say the release tag; when they disagree, nothing is changed. It does not move client versions.

## Published client and `libs/`

The sample app of the Docker Compose guide and every example, in its guide and in its language skill, run twice in CI against a daemon built from the commit under test:

- **published**: the page as committed, with the client a reader installs today;
- **local** (`--local-libs`): the same page with only the client swapped for the one in `libs/`.

So a daemon or `.proto` change that breaks either client fails the build.

The swap happens as soon as the project named by `client.dir` is complete. Go gets a copy of `libs/go` as a module replacement, Rust a copy of `libs/rust` that patches the crate (the host needs `cargo`), JavaScript a packed copy of `libs/js`. The repository is not changed.

After the last block, the runner builds the `build` stage of the project's Dockerfile and asks which client it holds. A published run must show the pinned version and a local run the copy from `libs/`; anything else fails. A local run also checks the image that ran. **Name the Compose service after the client folder**, so that `go-service` runs as the service `go-service`: the runner looks the image up by that name, and refuses one that was not built after the swap.

### Add a reference integration

1. Add `examples/<name>/` with a `compose.gaia.yaml` that joins the Compose stack, and pin the client to an exact published version.
2. Add the guide `apps/docs/content/integrations/<name>.md` with its download block and the same `REF=` as the others, its key in the `_meta.js` there, and a spec `integration-<name>` with `after: [deployment-docker-compose]` and a `client` key.
3. For a skill, add an entry to `apps/docs/scripts/lib/skills.mjs`, do what the comment at the top of that file lists, add the install command to the [Skills](/skills) page and write a spec with `after: [skill]`.
4. A new client language also needs a recipe in `apps/docs/scripts/lib/client-swap.mjs` and its toolchain in `.github/workflows/ci.yml`. A new browser-facing route of the Next.js app needs its surface in `apps/docs/scripts/scan-browser-leak.mjs`.
5. Add the new URLs to the manifest, as in [Add a page](#add-a-page).

When the pages say `REF=<tag>`, that tag does not hold a reference added after it, so the new page's download fails until the next release.

### Merge an intentional break

`apps/docs/data/client-waiver.yaml` is empty unless a change breaks a published client on purpose. One entry per language:

```yaml
waivers:
  - lang: go
    version: <the pinned published version, exactly>
    expected_failure: "production/database_url is empty"   # 12 characters or more
    reason: "why this break is wanted, and which release ends it"
```

An entry inverts the **published** run only. That run must then fail, in a block of the tested page, with `expected_failure` in that block's output; success fails CI, and so does another failure. The local run is never waived. The entry expires when the pinned version changes, and the docs tests say so.

While an entry exists, a page that runs before others is switched to `libs/` so the run can get past it: the Docker Compose sample app (Go) runs before every example, and the Next.js example runs before the browser leak scan.

Add one entry for each language whose published client no longer works, and no others. A break of the daemon or the `.proto` files normally needs `go`, `rust` and `js`; without the `go` entry, the other runs stop at the Compose sample app. A break inside one library needs that language only.

### Moving a published pin after a release

A commit cannot name its own Go version, so client pins move in a second change, once the client is released. For Go, with `<commit>` a commit on `main`:

1. Move the example:

   ```bash
   (cd examples/go-service && GOWORK=off go get github.com/stain-win/gaia/libs/go@<commit> && GOWORK=off go mod tidy)
   ```

2. Put the same version on the `require` line of `deploy/docker/app/go.mod` and in the heredoc of the [Docker Compose guide](/deployment/docker-compose) that writes the sample app's `go.mod`. The two must stay equal byte for byte. No `go.sum` is committed there.
3. Remove the `go` waiver, if there is one.
4. Run the docs tests. They fail when the two Go programs pin different versions, the heredoc differs or a stale waiver is left.

For Rust and Next.js the pin is the exact version in `examples/rust-actix/Cargo.toml` and `examples/nextjs/package.json`. Move each with its lock file, remove its waiver and run the docs tests; they name the pages and skills that still state the old version.

## Skill versions

The agent skills that the site publishes, from `.claude/skills`, carry a version, because a project keeps the copy it installed. `npm run skills:check-base` in `apps/docs` compares the skills with an earlier commit:

```bash
npm --prefix apps/docs run skills:check-base -- <base-ref>
```

It fails unless:

- a new skill starts at version 1.0.0 or higher;
- a changed skill, by even one byte, has a higher version and a changelog entry on its page;
- a changed interface (the skill's name, `gaia` commands, flags, environment variables, file paths, names of other skills) has a higher major version;
- no language skill requires a version of the base skill that does not exist.

The version stands in the `metadata` of the skill's header, on its page and on the skills index. `make release-pins` also raises the patch version of each language skill whose `REF=` line it moves, and adds the changelog entry.

## What CI checks

The workflow is [`.github/workflows/ci.yml`](https://github.com/stain-win/gaia/blob/main/.github/workflows/ci.yml). Its docs jobs run on every push and pull request to `main` and `develop`, with read-only access and no secrets.

| Job | What it does | When it fails |
|-----|--------------|---------------|
| Docs drift | `make docs-check-drift` | Run `make docs-generate` and commit the result. |
| Docs site | the docs tests, the build, the URL and skill version checks against the base commit, then the container with `make docs-verify` and the search check | Read the first `FAIL` line. For a missing URL, add a redirect. |
| Guide specs, Guide | every spec of the matrix, and a second run with local `libs/` for one with a `client` key | Read the `FAIL` line and the output the runner prints, then fix the page or the code. |

A new spec enters CI without a change to the workflow, and a test fails if a condition or a path filter could skip a run. Nx has the same commands as the `docs` project, for example `nx run docs:build`.

## Accepted advisories

Dependencies are pinned to exact versions and `package-lock.json` is committed. No script gates on `npm audit`, because these advisories are accepted on purpose. Checked with `npm audit` on 2027-01-01.

- **next@16.5.3** has no open advisory. Nextra 4.6.1 accepts every Next.js from 14 on but has had no release since this one, so the pair was tested here: the build, the docs tests and the browser checks. Most Next.js advisories concern a running server. The site is built with `output: 'export'` and `images.unoptimized` and served as static files, so no Next.js server runs in production. With unoptimized images the site does not need `sharp`, an optional dependency of Next.js. `npm run dev` does start one: use it only on a network you trust. Run the same checks at every Next.js upgrade.
- **zod@4.1.13**, forced through `overrides`. `nextra` and `nextra-theme-docs` 4.6.1 declare `zod ^4.1.12`, but with zod 4.4 and later every page failed to prerender, because Nextra's `Layout` validation rejects the props, so the build works on 4.1.13 to 4.3.6. That range has a published advisory: memory exhaustion when validating oversized collections. Here zod reads only this repository's own content and settings, at build time, never data from a visitor. Look again when Nextra has a release after 4.6.1.
- **Build tools** under Nextra: `katex@0.16.47`, `mermaid@11.17.2`, `minimatch@10.2.6`, `ts-morph@27.0.2` and the packages that depend on them. They process trusted repository content at build time only. The site has no formulas and no diagrams. Look again before the first one, and at every Nextra upgrade.
