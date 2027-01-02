## Deferred Items

- From 05-07: the long help of `gaia update` is wrong about unsigned releases
  status: open
  **What:** `apps/gaia/cmd/version.go` says releases without a signature "fall back to checksum-only verification with a warning". `authenticateChecksums` in `version_check.go` refuses them. The sentence is also on the generated page `/reference/cli/update`, which `/operations/install` links.

- From 05-07: the manual steps `gaia update` prints do not verify the download
  status: open
  **What:** `linuxUpdateInstructions` and `macOSUpdateInstructions` in `apps/gaia/cmd/version_check.go` print download, extract and move, with no signature or checksum step. The install page tells the reader to use its own steps instead.

- From 05-07: audit entries leave out which client some calls changed
  status: open
  **What:** `extractRequestData` in `apps/gaia/audit/interceptor.go` records no name for `SetPolicy` (the request holds the name inside `policy`), for `ImportSecrets` or for `ListSecretsStream`. The stream interceptor also writes `stream_type: server_streaming` for the client stream `ImportSecrets`.

- From 05-03: the skill page still says the doctor does not cover the service's key mode
  status: resolved by 48b7906 (05-08)
  **What:** `apps/docs/content/skills/consuming-gaia-secrets.md` lists under "Check it" "what the doctor does not cover, such as the mode of the service's own key". The skill now gives `gaia doctor --bundle` for the release after 0.0.2. The page is not in the files of 05-03.

- From 05-03: names from certificates and configuration are printed unescaped outside `--bundle`
  status: open
  **What:** `gaia doctor` without `--bundle` prints the configured certificate paths, and `policy.access` the Common Name of the caller's certificate, without a check for control characters. 05-03 added that check for `--bundle` only (`printable` in `apps/gaia/daemon/doctor.go`).

- From 05-10: `write` and `delete` in a policy grant nothing
  status: open
  **What:** policies accept both capabilities, but the application-facing API has no call that uses them. The example in `gaia policy set --help` grants both.

- From 05-10: `gaia policy validate` does not check paths
  status: open
  **What:** its help claims "Path format correctness". `ValidatePolicy` in `apps/gaia/policy/policy.go` checks no path, so a rule that can never match, such as `*/production/*`, passes.

- From 05-10: shipped policy templates grant nothing
  status: open
  **What:** the TUI's read-only template and `examples/policy-readonly.json` match no secret, and neither do the cross-client rules in the other example policy files.

- From 05-12: CRITICAL: registering a client named `ca` or `server` in the TUI overwrites the daemon's own keys
  status: resolved by 422aa1a
  **What:** `registerClientCmd` in `apps/gaia/tui/messages.go` writes `<name>.crt` and `<name>.key` into the configured certificates directory without looking for existing files, and neither name is in `reservedClientNames`. `ca` replaces the CA key, `server` the server key. The CLI refuses to overwrite without `--force`.

- From 05-13: HIGH: a wrong passphrase on an unlocked daemon breaks it
  status: resolved by fff1617
  **What:** `UnlockDB` in `apps/gaia/daemon/daemon_crypto.go` closes the open database first and returns on a mismatch without reopening it or marking the daemon locked. Status stays `unlocked` and `gaia secrets export` fails with an internal error. Only an admin certificate can call it. Recovery by a correct unlock is not tested.

- From 05-12: HIGH: the TUI record editor changes multi-line values
  status: resolved by 168d6e7 (2027-01-02)
  **What:** Saving an unchanged multi-line value turns its line breaks and tabs into spaces.

- From 05-12: HIGH: Create New Policy in the TUI replaces an existing policy without asking
  status: resolved by 0e93d38 (2027-01-02)
  **What:** Seen on a scratch daemon.

- From 05-12: smaller TUI defects
  status: open
  **What:** The policy editor cannot save after Esc with a path and no capability. The Default template's text says full access but gives `read` and `list`. Revoked clients look active. The key is lost when writing the files fails after a registration. Enter while filtering records opens the editor. A second Create Certificates in one session submits the old answers. A policy for `common` cannot be opened, edited, deleted or exported. `b` from View Policy shows an empty list.

- From 05-11: `gaia exec` passes no signals to its child
  status: open
  **What:** SIGTERM sent to `gaia` alone leaves the child running (`apps/gaia/cmd/exec.go`).

- From 05-11: `gaia exec` selection and names
  status: open
  **What:** `-n production` with the admin certificate injects nothing, although the help shows it. With a client certificate, `-n` leaves out shared secrets of that namespace. Two secrets that map to one variable name are resolved at random without `--no-namespace`.

- From 05-11: `gaia secrets export` failures end up in the export
  status: resolved by b6c14da and d95b6b3 (2027-01-02)
  **What:** A failed export writes a partial result and the error text to stdout (`reportError` in `apps/gaia/cmd/root.go`). The stream skips a secret it cannot decrypt and only warns in the daemon log. The help says the output works with `import`, but import reads JSON only.

- From 05-13: the passphrase is held as a Go string
  status: open
  **What:** TUI unlock form, `gaia init` prompt and the Unlock request. A string cannot be wiped.

- From 05-13: the audit logger drops entries when its buffer is full
  status: open
  **What:** It counts them (`apps/gaia/audit/logger.go`).

- From 05-14: HIGH: Go `gaiatest.NewServer` cannot be used
  status: resolved by 75adbea (2027-01-02)
  **Decision:** user, 2027-01-02: fix in the pull request after phase 05.
  **What:** `Server.CertDir` in `libs/go/gaiatest/server.go` points at `gaia-dev/certs`, but `gaia start --ephemeral` writes the certificates to its own temporary folder (`configureEphemeralMode` in `apps/gaia/cmd/daemon.go`). The Go page warns about it.

- From 05-14: each `gaiatest.NewServer` run leaves private keys behind
  status: resolved by 75adbea (2027-01-02)
  **Decision:** user, 2027-01-02: fix in the pull request after phase 05.
  **What:** `Cleanup` kills the daemon, so its `gaia-ephemeral-*` folder with `ca.key` and `gaia_client.key` stays in the system temp folder.

- From 05-14: the tests of `libs/go` fail outside this repository
  status: open
  **What:** `prose_test.go` reads a file of `apps/docs`, which the published module does not hold.

- From 05-14: the comment on `client.Config.Insecure` misleads
  status: open
  **What:** It says "For development only", but the daemon accepts only mutual TLS, so such a client never connects.

- From 05-15: the dev Docker image does not start
  status: open
  **What:** It exits 1 with "initial setup not complete": the database is written to `/gaia-dev` and read from `/tmp/gaia-dev`.

- From 05-15: the sample app of the repository Compose stack needs a file nobody mentions
  status: open
  **What:** It fails unless `seed/secrets.json` exists. The file is not in the repository and the README does not name it.

- From 05-15: the Ansible role
  status: open
  **What:** The README's `group_vars/all/` step makes Ansible ignore `group_vars/all.yml`. The Docker ACL covers only `/etc/gaia/certs`, and a key it covers gets mode 0640, which `cert.permissions` refuses. The firewall opens the port to every address while the allowed list is empty. The backup copies the live database into a 0750 directory.

- From 05-15: `gaia doctor` exits 1 on a new deployment
  status: open
  **What:** `gaia_client` has no policy there.

- From 05-15: `ListSecretsStream` strips null bytes from values
  status: open
  **What:** `apps/gaia/daemon/daemon_secrets.go`. Open since the 2026 security review.

- From 05-28: the major-version rule of D-18 fires often
  status: open
  **What:** Over past edits it asks for a major bump in 7 of 11 edits of the base skill, 3 of 8 Next.js, 1 of 8 Rust and 0 of 6 Go. It also counts flags of other tools and paths in sample output. Keep or narrow is the user's decision.

- From 05-16: the next npm release needs a new version number
  status: open
  **What:** npm already holds `0.1.0`, an older build without `listSecrets`, and `libs/js/package.json` says `0.1.0`.

- From 05-16: the JavaScript test server points readers the wrong way
  status: resolved by 75adbea (2027-01-02)
  **What:** The error of `GaiaTestServer.start` names the Go `gaiatest`, which cannot be used (05-14). The header of `libs/js/src/gaiatest.ts` shows an import path that does not resolve.

- From 05-16: Rust `load_env` sets environment variables under a multi-threaded runtime
  status: open
  **What:** It calls `std::env::set_var`. The Rust page warns about it.

- From 05-16: secret calls have no deadline
  status: open
  **What:** Neither the JavaScript nor the Rust client sets one, and the Rust client sets no connect timeout.

- From 05-16: four `GaiaError` variants of the Rust client are never returned
  status: open
  **What:** `libs/rust/README.md` matches on one of them.

- From 05-16: the Rust `gaiatest` is not on the Rust page
  status: resolved by 75adbea (2027-01-02)
  **Decision:** user, 2027-01-02: fix in the pull request after phase 05.
  **What:** It is not compiled into the crate. The plan asked for a warning on both unfinished test servers; only the JavaScript one is published. The orchestrator chose this default. See the decision above.

- From 05-18: HIGH: `make clean` deletes hand-written source
  status: resolved by 83ca8a6
  **What:** The target removes `libs/rust` and `libs/js` with `rm -rf`, and `libs/go/proto`. Uncommitted work there is lost. Its text calls this a removal of build artifacts.

- From 05-18: make targets that fail
  status: open
  **What:** `make cross-build` in a fresh clone (no required module provides `apps/gaia/cmd`), `make protoc-client-rust` (protoc wants `experimental-codegen=enabled`) and `make debug_build` (no `build` folder).

- From 05-18: tool versions and ignores
  status: open
  **What:** The test, build, lint and release jobs install the Go protoc plugins with `@latest`, not the pinned versions. `bin/` is not in `.gitignore`.

- From 05-29: one path still prints errors unescaped
  status: open
  **What:** `reportError` in `apps/gaia/cmd/root.go` prints an error that is not a `GaiaError` as it is, control characters included.

- From 05-29: `GaiaError.WithHint` has only a test as its caller
  status: open
  **What:** `apps/gaia/cmd/errors.go`.

- From 05-19: `make release-pins` misses one link
  status: open
  **What:** It does not move the `blob/v<tag>/` link in `apps/docs/content/deployment/ansible.md`, so the docs tests fail on a pins commit. The releasing page has a manual step for it; remove that step once this is fixed.

- From 05-19: a library release can be skipped silently
  status: open
  **What:** `check-libs-changes` in the release workflow compares with the previous tag even if that release failed.

- From 05-19: unpinned tools in the release workflow
  status: open
  **What:** protoc, GoReleaser and the Go plugins.

- From 05-09: Go caches test results across changes under `libs/`
  status: open
  **What:** The error table tests read the library sources, so `make test` can report an old pass. The drift job catches it. `-count=1` would fix it.

- From 05-09: the published JavaScript client 0.0.2 cannot connect to an IP address
  status: open
  **What:** `127.0.0.1` ends in a deadline error, `localhost` works.

- From 05-09: JavaScript file errors have no row in the error table
  status: open
  **What:** A wrong path prints `ENOENT` and an unreadable key `EACCES`.

- From 05-09: `gaia doctor --bundle` passes a key nobody can read
  status: open
  **What:** `cert.permissions` shows `[pass]` for mode 0000.

- From 05-09: the generic `permission-denied` row is a lower match for every gRPC `PermissionDenied`
  status: open
  **What:** The specific row comes first.

- From 05-09: MEDIUM: one browser check of the search fails now and then
  status: open
  **What:** "a match picked before the index answers leaves the box empty" failed in 1 of 10 runs, cause unknown. The docs-site CI job runs it.

- From 05-09: the Cause column of the error table is 219px against a 200px limit
  status: open
  **What:** Measured in Chrome on macOS only. Linux fonts in CI differ.

- From 05-17: the examples ignore no certificate bundle
  status: open
  **What:** No `.gitignore` or `.dockerignore` of the three example services excludes one, and each `Dockerfile` runs `COPY . .` in its build stage. The guides warn about it; the skills do not.

- From 05-20: one verify command of the plan cannot pass
  status: open
  **What:** It expects the new site description in `out/index.html`, but the landing page has had its own description since phase 2. The layout and `llms.txt` hold the new text. The orchestrator left the landing page as it is.

- From 05-20: MEDIUM: `next@16.1.7` has open advisories, one group rated critical
  status: resolved by the update to 16.5.3 (2027-01-01)
  **What:** `npm audit` offers 16.5.3, not a major upgrade. The site is a static export, so no Next.js server runs in production; `npm run dev` starts one. `/contributing/docs-site` records why they are accepted.

- From 05-20: two example scripts print parts of secrets
  status: open
  **What:** `examples/exec-demo.py` and `examples/exec-demo.js` print the first 20 characters of a database URL and 10 of an API key.

- From 05-20: four places point at the docs README that 05-25 shortens
  status: open
  **What:** `apps/docs/content/contributing/releasing.md`, `examples/README.md`, `deploy/docker/README.md` and `scripts/set-release-pins.sh`. The first should name `/contributing/docs-site#moving-a-published-pin-after-a-release`.

- From 05-20: human check: the menu drawer on a real phone
  status: open
  **What:** Touch scrolling inside it is not covered by a test.

- From 05-21: `troubleshooting/cert.valid` has no section on an expired client certificate
  status: open
  **What:** whether `gaia certs create-client` can renew one for a registered name is not tested.

- From the Next.js update: the "Last updated" date of the docs pages is unreliable
  status: resolved 2027-01-01 (apps/docs/scripts/lib/page-dates.mjs)
  **What:** a build from a fresh clone gives 76 of 77 pages one date, and not the same one in every build. Next.js 16.1.7 and 16.5.3 both do it. Nextra's loader (`getLastCommitTime`) asks the git library for the date of each page.
  **Cause:** Nextra compiles all pages with one cached compiler that keeps the date of the page compiled first. The container image showed no dates at all, as its build has no git history.

- From the Next.js update: picking a search result can leave the closed result panel in the page
  status: resolved 2027-01-02 (apps/docs/scripts/lib/search-panel-loader.mjs)
  **What:** after a match is picked, the panel is sometimes never removed: `opacity: 0`, `data-closed`, `data-enter`, options still in it. It then blocks clicks on the page under it. It fails the browser check "a match picked before the index answers leaves the box empty" now and then.
  **Seen:** in CI on pull request 16, and in repeat runs of that check with a slowed-down Chrome: 3 of 56 with Next.js 16.1.7, 8 of 51 with 16.5.3. Both have it; whether 16.5.3 has it more often is not settled.
  **Likely cause (not proven):** `use-transition.js` of Headless UI 2.2.10, which Nextra uses, skips its cleanup when an opening animation is interrupted by closing.
  **Fix:** the panel no longer fades. Repeat runs with a slowed-down Chrome: stuck in 17 of 41 before, 0 of 94 after. Look again at every Nextra upgrade: the build stops if the component changed.

- From 05-23: parts of the old root README were not on the site
  status: closed (2027-01-02)
  **What:** the Express.js example, "Areas for Contribution" and the TUI's status-message bar were added.

- From 05-23: the README inside a release archive has broken images
  status: open
  **What:** `.goreleaser.yaml` packs `README.md` without the logo and `demo/`. It was so before the README was cut.

- From 05-24: what the published client packages lack
  status: closed (2027-01-02)
  **What:** the npm package got its LICENSE file and `engines` field, the crate its two examples, and the withdrawn `pin-project-lite` 0.2.16 in `libs/rust/Cargo.lock` is now 0.2.19.
- From 05-25: the dev image has no page
  status: open
  **What:** `make docker-dev` is still there, but 05-15 dropped the dev image section of the Docker README because the image did not start, and no page names it.

- From 05-26: `gaia secrets export` drops null characters without saying so
  status: resolved by d95b6b3 (2027-01-02)
  **What:** `/operations/secrets` now says it. The command itself should warn or keep them.

- From 05-26: small errors left in the repository's guides
  status: closed (2027-01-02)
  **What:** the name of the wipe function, `make debug_build`, the tonic version in STACK.md and the note on `nx` are corrected.

- From the pull request after phase 05: the JavaScript client and IP addresses on Node.js 26
  status: open
  **What:** Node.js 26 refuses an IP address as TLS server name, which `@grpc/grpc-js` sets. `connect` then fails with "Failed to connect before the deadline". The JavaScript page tells to set `hostOverride`. The client could do it, or a newer `@grpc/grpc-js` may.

- From the pull request after phase 05: only the export tells of secrets it cannot decrypt
  status: open
  **What:** `ListSecrets`, which the client libraries, `gaia exec` and the TUI use, still leaves such a secret out with no more than a line in the daemon's log.

- From the pull request after phase 05: a killed Go or Rust test run leaves the test daemon running
  status: open
  **What:** The JavaScript test server has a guard process for this. The Go and Rust pages say that they have none.
