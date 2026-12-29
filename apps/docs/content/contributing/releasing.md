---
title: "Releasing and publishing"
description: "Release Gaia from a version tag: what to do before it, what the workflow publishes, how to check the result and what to do when a job fails."
---

# Releasing and publishing

Pushing a tag that starts with `v` publishes a release, and [`.github/workflows/release.yml`](https://github.com/stain-win/gaia/blob/main/.github/workflows/release.yml) does the work. This page is written from that file. No release was made to write it, so what a job does and how a re-run behaves is read from the workflow, not observed.

## What a release publishes

| What | Where | Job |
|------|-------|-----|
| Six `gaia` archives, `checksums.txt` and its signature | GitHub release | `release` |
| JavaScript client `@stain-win/gaia-client` | npm | `publish-npm` |
| Rust client `gaia-client` | crates.io | `publish-crates` |

The two library jobs run only when something under `libs/` changed, see [`check-libs-changes`](#check-libs-changes). The workflow does not publish the Go client, which a Go program takes from a commit of the repository. It also builds no container image and does not publish this site.

## What the repository needs

These live in the settings of the repository and of the registry, not in any file:

- The repository variable `DOCS_HOST`: the bare `https` origin of the docs site. Released binaries print it in the documentation links of `gaia doctor`.
- The repository secret `CARGO_TOKEN`: a crates.io API token that may publish `gaia-client`. Give it no wider scope than that.
- Trusted publishing on npmjs.com: the settings of `@stain-win/gaia-client` must name this repository and the workflow file `release.yml`. The job then signs in with a short-lived identity from GitHub, so there is no npm token to create or store.

GitHub Actions supplies `GITHUB_TOKEN` itself.

## Choose the version

A tag is `v` followed by a semantic version: `v1.2.3`, or `v1.2.3-rc.1` for a release candidate. Raise the major number for a breaking change, the minor number for a new feature and the patch number for a fix. `v0.0.2` followed `v0.0.1` as a patch release with fixes only.

The number must be free on both registries. Neither npm nor crates.io accepts the same version twice. See what they hold:

```bash
npm view @stain-win/gaia-client versions dist-tags
cargo info gaia-client
```

`cargo info` shows the newest version of the crate. Its [version list](https://crates.io/crates/gaia-client/versions) has all of them.

On 2026-12-29 npm held `0.1.0`, an older build of the JavaScript client, while `latest` pointed at `0.0.2`. A `v0.1.0` tag would release the binaries and then fail in `publish-npm`. A number below `0.1.0` publishes, but the older build stays the highest version on npm, so use a higher one.

## Before the tag

Make these changes on a branch from an up-to-date `main`, in this order. You need the [build tools](/contributing/building#tools), and GoReleaser for the last step. In `x.y.z`, put the new version without the `v`.

1. Record the release of new commands. In `apps/docs/data/since.yaml`, give each command marked `unreleased` the new tag, then regenerate the reference and commit both. Nothing checks this when you tag.

   ```bash
   make docs-generate
   ```

2. Move the version pins to the new release.

   ```bash
   make release-pins VERSION=x.y.z
   ```

   This changes `apps/docs/data/release.yaml`, the versions that the guides state, `gaia_version` in the Ansible inventories and the `REF=` line of each example download. Each language skill it changes gets a new patch version and a changelog entry. It does not move the client library versions.

3. Change one link by hand. The script leaves the link to `deploy/ansible/roles/gaia/defaults/main.yml` near the end of `apps/docs/content/deployment/ansible.md` on the old tag. Put the new tag in it, or the docs tests fail.

4. Test, then commit:

   ```bash
   npm --prefix apps/docs ci --ignore-scripts
   npm --prefix apps/docs test
   ```

   After the commit, this must pass too. It compares with the last commit:

   ```bash
   make docs-check-drift
   ```

5. To try the build of the archives without publishing anything:

   ```bash
   goreleaser release --snapshot --clean --skip=sign
   ```

   It writes the archives and `checksums.txt` to the dist folder. It skips signing, which needs cosign and an identity.

Merge the branch into `main` and wait for CI to pass. The release workflow does not test the daemon, the CLI or the TUI, so CI is where they are checked.

Once the pins are on `main`, the guides there tell readers to download a release that does not exist yet, so tag soon. For a release candidate, moving the pins makes the guides name the candidate.

## Tag

```bash
git switch main
git pull --ff-only
VERSION=x.y.z
git tag "v$VERSION"
git push origin "v$VERSION"
```

Push this one tag. The workflow has no dry run: a tag that starts with `v` publishes, also one made only to try it.

To see beforehand whether the libraries will be published, run this on the commit you are about to tag. It lists what changed under `libs/` since the previous tag. If it prints nothing, both library jobs are skipped.

```bash
git diff --name-only "$(git describe --tags --abbrev=0 HEAD^)" HEAD -- libs/
```

## What the workflow does

`release` and `check-libs-changes` start together. `publish-npm` and `publish-crates` wait for both.

### `release`

1. Installs Go 1.26, `protoc` from Ubuntu, the newest Go protobuf plugins and cosign 2.5.0.
2. Stops unless `DOCS_HOST` is a bare `https` origin.
3. Runs the newest GoReleaser with [`.goreleaser.yaml`](https://github.com/stain-win/gaia/blob/main/.goreleaser.yaml). It runs `go mod tidy` and `make protoc`, then builds `gaia` for Linux, macOS and Windows on amd64 and arm64, with the version, commit, build date and docs host built in.
4. Packs each build with `LICENSE`, `README.md` and `documentation/` into a tar.gz archive, or a zip archive for Windows.
5. Writes `checksums.txt` and signs it with keyless cosign. The signature is the file checksums.txt.sigstore.json.
6. Creates the GitHub release with a changelog of the commits since the previous tag. A tag with a suffix such as `-rc.1` makes a pre-release.

### `check-libs-changes`

Compares `libs/` between the tagged commit and the newest tag before it. With no earlier tag, it counts as changed.

- Any change under `libs/` publishes both the npm package and the crate, also a change only to the Go library or to a README.
- Without one, both are skipped, so the library versions can skip release numbers.
- It compares with the previous tag, whether or not that release succeeded. A final release that changes nothing under `libs/` since its release candidate therefore publishes neither library.

### `publish-npm`

Takes the version from the tag, installs `libs/js` from its lock file, writes the version into `package.json`, builds and publishes. A release candidate goes to the `next` tag of npm, any other version to `latest`. It runs no tests.

### `publish-crates`

1. Copies `proto/gaia-client.proto` into the library and regenerates `libs/rust/src/proto.rs` with Ubuntu's `protoc`, which is not the version that the repository pins.
2. Writes the version from the tag into `Cargo.toml`, builds and runs `cargo test`.
3. Commits those changes on the runner only and runs `cargo publish`.

The versions in the repository stay as they are. Do not edit them for a release.

## Check the result

1. In the [runs of the release workflow](https://github.com/stain-win/gaia/actions/workflows/release.yml), every job succeeded. A skipped library job is right only when nothing under `libs/` changed.
2. The [release page](https://github.com/stain-win/gaia/releases) has six archives, `checksums.txt` and its signature.
3. Follow [Install and verify](/operations/install) with the new number as `VERSION`. It checks the signature, the checksum and `gaia version`, as a user would.
4. If the libraries were published, ask each registry for the new version:

   ```bash
   npm view @stain-win/gaia-client@x.y.z version
   cargo info gaia-client@x.y.z
   ```

   [docs.rs](https://docs.rs/gaia-client) builds the Rust documentation some time later.

## After the release

- Move the client versions that the examples and pages use. A commit cannot name its own Go version, so this is a second change: follow "Moving a published pin after a release" in [`apps/docs/README.md`](https://github.com/stain-win/gaia/blob/main/apps/docs/README.md).
- Build and deploy the docs site again.

## When a job fails

A re-run builds the same tag and commit again. It helps when the cause is outside the repository: a variable or secret, the trusted publisher setting, or an outage. Use **Re-run failed jobs**, not **Re-run all jobs**: a package that is already published cannot be published again.

| What failed | What is published | What to do |
|-------------|-------------------|------------|
| `release`, at the `DOCS_HOST` check | nothing | Set the variable and re-run the failed jobs. |
| `release`, later | no library; perhaps an unfinished GitHub release | Look at the release page, remove the cause and re-run. If it stops because the release or a file already exists, release the next number. |
| `check-libs-changes` | the binaries, if `release` succeeded | Re-run the failed jobs. The library jobs run after it. |
| `publish-npm` or `publish-crates`, outside cause | the binaries, and perhaps the other library | Re-run the failed jobs. The job that succeeded does not run again. |
| any job, and the fix needs a commit | whatever had succeeded | Release the next number, as below. |

### When the fix needs a commit

A re-run uses the files of the tagged commit, the workflow among them. Commit the fix and tag the next number. Do not move or reuse the old tag: the signature of a release names its tag.

The new tag publishes the libraries only if `libs/` differs from the previous tag, which is the failed one. A fix elsewhere, in the workflow for example, therefore publishes nothing to npm or crates.io. Put a change under `libs/` into the same release.

### Withdraw a bad version

Downloaded archives cannot be recalled, so release a fix. For the libraries, signed in as an owner of the package:

```bash
npm deprecate @stain-win/gaia-client@x.y.z "say what is wrong and which version fixes it"
cargo yank gaia-client --version x.y.z
```

npm then warns everyone who installs that version. A yanked crate version is no longer picked for new projects, while projects that already lock it still build. `cargo yank` with `--undo` reverses it. Neither command frees the number.
