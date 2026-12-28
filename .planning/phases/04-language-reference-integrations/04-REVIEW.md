---
phase: 04-language-reference-integrations
reviewed: 2026-12-28T15:20:32Z
depth: standard
files_reviewed: 126
files_reviewed_list:
  - .claude/CLAUDE.md
  - .claude/skills/consuming-gaia-secrets-go/SKILL.md
  - .claude/skills/consuming-gaia-secrets-nextjs/SKILL.md
  - .claude/skills/consuming-gaia-secrets-rust-actix/SKILL.md
  - .claude/skills/consuming-gaia-secrets/SKILL.md
  - .github/workflows/ci.yml
  - Makefile
  - README.md
  - apps/docs/README.md
  - apps/docs/app/layout.jsx
  - apps/docs/content/_meta.js
  - apps/docs/content/concepts.md
  - apps/docs/content/deployment/docker-compose.md
  - apps/docs/content/index.mdx
  - apps/docs/content/integrations/_meta.js
  - apps/docs/content/integrations/go.md
  - apps/docs/content/integrations/index.md
  - apps/docs/content/integrations/nextjs.md
  - apps/docs/content/integrations/rust-actix.md
  - apps/docs/content/reference/cli/clients-register.md
  - apps/docs/content/reference/cli/clients-revoke.md
  - apps/docs/content/reference/cli/clients.md
  - apps/docs/content/skills/_meta.js
  - apps/docs/content/skills/consuming-gaia-secrets-go.md
  - apps/docs/content/skills/consuming-gaia-secrets-nextjs.md
  - apps/docs/content/skills/consuming-gaia-secrets-rust-actix.md
  - apps/docs/content/skills/consuming-gaia-secrets.md
  - apps/docs/content/skills/index.md
  - apps/docs/content/troubleshooting/cert.valid.md
  - apps/docs/data/client-waiver.yaml
  - apps/docs/data/guides/clients-revoke.yaml
  - apps/docs/data/guides/deployment-docker-compose.yaml
  - apps/docs/data/guides/integration-go.yaml
  - apps/docs/data/guides/integration-nextjs-leak.yaml
  - apps/docs/data/guides/integration-nextjs.yaml
  - apps/docs/data/guides/integration-rust-actix.yaml
  - apps/docs/data/guides/skill-go.yaml
  - apps/docs/data/guides/skill-nextjs.yaml
  - apps/docs/data/guides/skill-rust-actix.yaml
  - apps/docs/data/since.yaml
  - apps/docs/reserved-prefixes.txt
  - apps/docs/scripts/build-agent-surface.mjs
  - apps/docs/scripts/check-urls.mjs
  - apps/docs/scripts/lib/client-swap.mjs
  - apps/docs/scripts/lib/client-waiver.mjs
  - apps/docs/scripts/lib/example-files.mjs
  - apps/docs/scripts/lib/extract-commands.mjs
  - apps/docs/scripts/lib/skill-excerpts.mjs
  - apps/docs/scripts/lib/skills.mjs
  - apps/docs/scripts/run-guide.mjs
  - apps/docs/scripts/scan-browser-leak.mjs
  - apps/docs/scripts/verify-site.mjs
  - apps/docs/test/ci-workflow.test.mjs
  - apps/docs/test/client-swap.test.mjs
  - apps/docs/test/client-waiver.test.mjs
  - apps/docs/test/clients-revoke.test.mjs
  - apps/docs/test/content-gate.test.mjs
  - apps/docs/test/docs-host.test.mjs
  - apps/docs/test/examples.test.mjs
  - apps/docs/test/extract-commands.test.mjs
  - apps/docs/test/fixtures/nextjs-leak/app/leak-client.tsx
  - apps/docs/test/fixtures/nextjs-leak/app/page.tsx
  - apps/docs/test/guides/clients-revoke.md
  - apps/docs/test/guides/nextjs-leak-scan.md
  - apps/docs/test/hero-stack.test.mjs
  - apps/docs/test/llms.test.mjs
  - apps/docs/test/proto-drift.test.mjs
  - apps/docs/test/release-pin.test.mjs
  - apps/docs/test/scan-browser-leak.test.mjs
  - apps/docs/test/shipped-surfaces.test.mjs
  - apps/docs/test/skill-excerpts.test.mjs
  - apps/docs/test/skill.test.mjs
  - apps/docs/test/verify-site.test.mjs
  - apps/docs/urls.manifest
  - apps/gaia/README.md
  - apps/gaia/cmd/clients.go
  - apps/gaia/cmd/clients_test.go
  - apps/gaia/daemon/doctor.go
  - apps/gaia/daemon/doctor_catalog_test.go
  - apps/gaia/internal/docgen/troubleshooting.go
  - apps/gaia/internal/docgen/troubleshooting_test.go
  - deploy/docker/Dockerfile.docs
  - deploy/docker/Dockerfile.docs.dockerignore
  - deploy/docker/README.md
  - deploy/docker/app/Dockerfile
  - deploy/docker/app/go.mod
  - deploy/docker/app/main.go
  - deploy/docker/compose.yaml
  - examples/README.md
  - examples/go-service/.dockerignore
  - examples/go-service/.gitignore
  - examples/go-service/Dockerfile
  - examples/go-service/compose.gaia.yaml
  - examples/go-service/go.mod
  - examples/go-service/main.go
  - examples/go-service/startup.go
  - examples/go-service/startup_test.go
  - examples/nextjs/.dockerignore
  - examples/nextjs/.gitignore
  - examples/nextjs/Dockerfile
  - examples/nextjs/app/api/health/route.ts
  - examples/nextjs/app/layout.tsx
  - examples/nextjs/app/page.tsx
  - examples/nextjs/compose.gaia.yaml
  - examples/nextjs/instrumentation-node.ts
  - examples/nextjs/instrumentation.ts
  - examples/nextjs/lib/gaia.ts
  - examples/nextjs/lib/secret-store.ts
  - examples/nextjs/lib/startup-error.test.ts
  - examples/nextjs/lib/startup-error.ts
  - examples/nextjs/next.config.mjs
  - examples/nextjs/package.json
  - examples/nextjs/tsconfig.json
  - examples/rust-actix/.dockerignore
  - examples/rust-actix/.gitignore
  - examples/rust-actix/Cargo.toml
  - examples/rust-actix/Dockerfile
  - examples/rust-actix/compose.gaia.yaml
  - examples/rust-actix/src/main.rs
  - examples/rust-actix/src/startup.rs
  - harness/core-value/golden/apply.sh
  - harness/core-value/negative/mutate.sh
  - libs/rust/src/proto.rs
  - scripts/check-proto-drift.sh
  - scripts/rehearse-client-break.sh
  - scripts/set-release-pins.sh
findings:
  critical: 1
  warning: 6
  info: 5
  total: 12
  necessity: 0
status: issues_found
---

# Phase 4: Code Review Report

**Reviewed:** 2026-12-28T15:20:32Z
**Depth:** standard
**Files Reviewed:** 126 in scope (see Coverage for the depth each one got)
**Status:** issues_found

## Summary

The main defect is in the gate around the client waiver: a committed test requires the waiver list to be empty, so the D-24 path for an intentional break cannot pass CI. The warnings are two weaknesses in what the guide runner proves, two wrong fix texts in the reference services (a bad certificate, a revoked client), a copy instruction that breaks a Next.js build, and page blocks that are only verified under `errexit`.

No defect was found in the `clients revoke` confirmation gate (its tests reach the prompt through the `stdinIsInteractive` seam, and each expected refusal in `test/guides/clients-revoke.md` is matched by its text), in the server-text handling of `verify-site.mjs`, in the secret handling of the examples or in the workflow's use of matrix values. The harness `sed` still renames the new long-form volume consistently. `libs/rust/src/proto.rs` differs from `diff_base` in comment lines only and keeps its generated header; `proto/` did not change in the range, both copies of `gaia-client.proto` are identical, and a sampled comment is present in them.

The `ci.yml` jobs `check-client-proto-sync`, `test`, `build` and `lint` have no `timeout-minutes`. All four predate the phase and are not listed as a finding.

No unit test suite was run, and no container or guide run. The shell scripts were read, not executed. Checks run: `node -e` calls of `judgeRun` and `validateWaivers` (CR-01, WR-01), a `tsc` call on two scratch files (WR-05) and the harness `sed` to standard output.

## Coverage

- **Read in full or nearly so:** the guide runner, `lib/` modules (swap, waiver, excerpts, skills, example files, extract-commands), leak scanner, `verify-site.mjs`, `ci.yml`, the three examples (code, overlays, Dockerfiles), the four `SKILL.md` files, `go.md`, `compose.yaml`, the shell scripts under `scripts/`, the guide specs, `examples.test`, `ci-workflow.test`, `hero-stack.test`, `clients-revoke.test`, `verify-site.test`, `test/guides/clients-revoke.md`, `data/client-waiver.yaml`.
- **Changed lines or parts only:** `clients.go` (every changed hunk), `doctor.go` (every register command it prints carries the D-33 note), `docgen/troubleshooting.go`, `build-agent-surface.mjs`, `check-urls.mjs`, `docker-compose.md`, `rust-actix.md`, `nextjs.md`, the READMEs and other prose pages, the harness scripts, `client-waiver.test`, `client-swap.test`, `startup-error.test.ts`, `startup_test.go`, `clients_test.go`.
- **Not read, or only searched for names:** `content-gate`, `docs-host`, `extract-commands`, `llms`, `proto-drift`, `release-pin`, `scan-browser-leak`, `shipped-surfaces`, `skill` and `skill-excerpts` tests; `doctor_catalog_test.go`; `troubleshooting_test.go`; the generated CLI reference pages; the four `content/skills/consuming-*.md` pages (one opened in part).

## Narrative Findings (AI reviewer)

No structural findings were provided. All findings below come from reading the code.

## Critical Issues

### CR-01: Adding the waiver that D-24 prescribes fails `docs-site`, because tests require the list to be empty

**File:** `apps/docs/test/client-waiver.test.mjs:59-67`
**Issue:** The test `the committed list is empty and valid for the committed pins` asserts that `data/client-waiver.yaml` validates to `[]` (line 65) and matches `^waivers: \[\]$` (line 66). `npm test` runs `test/*.test.mjs` (`apps/docs/package.json:14`) in the `docs-site` job (`ci.yml:281-283`).

Failure scenario: a wire change is made on purpose. The author adds a valid `go` entry, as `apps/docs/README.md` ("Merging an intentional break") says. The guide jobs invert and pass, and `docs-site` fails on lines 65-66. The route D-24 gives for merging the break is closed. It fails closed: nothing broken can slip through. Neither the README section, the header of `client-waiver.yaml` nor the plan says to edit this test when a waiver is added; the header says only that `npm test` validates the file.

`client-swap.test.mjs:523-597` also reads the committed waiver file (no `waiverFile` option) with a fake recipe set that knows only `go`, at the real pin. With an entry present, a `rust` or `js` waiver is refused as an unknown language, and a `go` waiver inverts the published fixture run at line 556. Both were confirmed by calling `validateWaivers` with `go`-only pins and `judgeRun` with a `go` entry on a passing result. So the fix is more than deleting two lines. `rehearse-client-break.sh` runs guides only, so it cannot catch any of this.

**Fix:** Validate the committed file, but do not require it to be empty. Isolate the fixture runs from it.

```js
test('the committed list is valid for the committed pins', async () => {
  // ...
  assert.doesNotThrow(() => validateWaivers(parseYaml(text), pins))
})
```

In `client-swap.test.mjs`, and any other test that calls `runGuide` on a fixture with a `client` key, pass `waiverFile` naming a fixture that holds `waivers: []`. Then add a temporary waiver and run `npm test` once to show it stays green.

## Warnings

### WR-01: A waived run passes on a timeout or a wrong output, not only on the expected failure

**File:** `apps/docs/scripts/lib/client-waiver.mjs:93-106`, `apps/docs/scripts/run-guide.mjs:682-699`
**Issue:** `judgeRun` checks only that the failing block belongs to the tested spec and that its output contains `expected_failure`. The timeout result (line 684) and the expected-output mismatch (line 697) carry `spec` and `output` too. The kind of failure is not looked at.

Failure scenario: under a waiver, the page block prints the expected message in the service log and then hangs until the run budget ends. The run is reported as `waived` and passes. Confirmed by calling `judgeRun` with a "run exceeded its 1500 s budget" result: it returns `ok: true`. D-24 says any other failure fails CI.

**Fix:** Mark the result kind in the runner and waive only a block that exited non-zero.

```js
// run-guide.mjs, the non-zero exit branch only
return { ok: false, reason, spec, output, exited: true }
// client-waiver.mjs
if (!result.exited) return { ok: false, reason: `${result.reason} (not waived: the block did not exit with an error)` }
```

### WR-02: The client proof examines a fresh build of the folder, not the image the page ran

**File:** `apps/docs/scripts/lib/client-swap.mjs:195-203`, `apps/docs/scripts/run-guide.mjs:598-607,711-720`
**Issue:** `proof()` runs `docker build --target build` on the project folder after the last block. It reports what the folder would build now. It does not report what the page's service ran. The swap happens only before the next block.

Failure scenario (latent, no current page does this): a page writes the last project file and runs `docker compose up -d --build` in the same block, then has more blocks that do not rebuild. Under `--local-libs` the service runs the published client, the swap happens afterwards, the proof build contains `libs/`, and the run passes as a `libs/` run. The test at `client-swap.test.mjs:585` covers only completion in the last block.

**Fix:** Read the client from the image that ran (for Go, `go version -m` on the binary in the Compose service's image), or fail a `--local-libs` run when the block that completed the project also ran `docker compose ... up|build|run`, or when no block after the swap rebuilt the image (compare the service image ID before and after).

### WR-03: Go reference reports a bad certificate or key as "cannot reach the Gaia daemon"

**File:** `examples/go-service/startup.go:105-130`
**Issue:** `checkBundle` only opens each file. `client.NewClient` returns `failed to append CA certificate` (`libs/go/client/client.go:55`) or `failed to load client certificate: tls: ...` (line 61). Neither is a filesystem error or a gRPC status, so both fall through to the last case.

Failure scenario: `go-service.key` belongs to another registration, or `ca.crt` is truncated. The line says `cannot reach the Gaia daemon: ...` with the fix "check that the daemon runs and that GAIA_ADDRESS is a name its server certificate carries" and links `daemon.reachable`. Nothing was dialled. The Rust and Next.js references report this as a bundle problem and link `cert.valid`. The Go skill (`SKILL.md:207-213`) has no table row for it either, so an agent follows the wrong fix.

**Fix:** Parse the bundle in `checkBundle`, as `examples/nextjs/lib/startup-error.ts:94-95` does.

```go
pem, err := os.ReadFile(env["GAIA_CA_CERT"])
if err != nil {
	return client.Config{}, bundleError("GAIA_CA_CERT", err)
}
if !x509.NewCertPool().AppendCertsFromPEM(pem) {
	return client.Config{}, badBundle("GAIA_CA_CERT is not a PEM certificate") // cert.valid
}
if _, err := tls.LoadX509KeyPair(env["GAIA_CLIENT_CERT"], env["GAIA_CLIENT_KEY"]); err != nil {
	return client.Config{}, badBundle("the client certificate and key do not load: " + err.Error()) // cert.valid
}
```

Keep the file-open checks first, so that missing and permission errors keep their own lines. Add a test with a junk CA and a mismatched key.

### WR-04: A revoked or unregistered client is told that its policy is wrong

**File:** `examples/go-service/startup.go:112-117`, `examples/rust-actix/src/startup.rs:126-131`, `examples/nextjs/lib/startup-error.ts:128-133`
**Issue:** All three map every `PERMISSION_DENIED` to "the policy of this client does not allow it" and discard the status message. The daemon sends the same code with `client has been revoked` or `client is not registered` (`apps/gaia/daemon/revocation.go:67,74`).

Failure scenario: an operator runs `gaia clients revoke go-service` (the lost-certificate procedure of this phase) and the service restarts with the old bundle. It says to "give go-service read and list on go-service/production/*" and links `policy.access`. The policy is already right, so changing it does nothing. `policy.access.md` does not mention revocation. An unattended agent has no way to learn the real cause from the line.

**Fix:** Branch on the message, or at least include it in the cause. Match by substring: `NewClient` verifies the connection with `ListSecrets` and wraps the error (`libs/go/client/client.go:95-97`), so an exact match on the status message can miss.

```go
case codes.PermissionDenied:
	for _, msg := range []string{"client has been revoked", "client is not registered"} {
		if strings.Contains(err.Error(), msg) {
			return &startupError{
				cause: msg,
				fix:   "register a new client name and import the secret under it",
				url:   urlCertValid,
			}
		}
	}
	// policy case as before
```

Apply the same in Rust and TypeScript, and add a test case with the revoked message to each.

### WR-05: Copying `lib/` into an existing Next.js app, as documented, breaks `next build`

**File:** `.claude/skills/consuming-gaia-secrets-nextjs/SKILL.md:235-237`, `apps/docs/content/integrations/nextjs.md:266`
**Issue:** Both tell the reader to copy `lib/`. `lib/` holds `startup-error.test.ts`, which imports `./startup-error.ts` with the extension (line 7). That compiles only with `allowImportingTsExtensions` (`examples/nextjs/tsconfig.json:9`), which neither text mentions.

Failure scenario: an agent wires an existing app whose `tsconfig.json` includes `**/*.ts` and lacks that option. The type check of `next build` reaches the test file and fails with TS5097. The same error was reproduced with `tsc` on two scratch files. The option is off by default.

**Fix:** Name the files to copy (`lib/gaia.ts`, `lib/secret-store.ts`, `lib/startup-error.ts`) in both places, or say to leave `lib/startup-error.test.ts` out.

### WR-06: Page blocks are verified under `errexit`, but readers are told they behave the same pasted without it

**File:** `apps/docs/scripts/run-guide.mjs:681`, `apps/docs/content/integrations/go.md:16,37-49,56-85` (same lines in `rust-actix.md` and `nextjs.md`), download block of each language skill
**Issue:** The runner executes each block with `bash -euo pipefail`. The pages say a block "runs the same whether you paste it into a terminal or a script runs it on its own". The blocks do not set `errexit` themselves.

Failure scenarios in a plain shell, or for an agent that reads the exit status:
- Download block: `curl` fails, `tar` and `cp` fail, `rm -rf "$tmp"` runs last and the block exits 0. Nothing was downloaded.
- Register block: `go.md:85` says a second run "fails at `clients register`". It does not stop there. It goes on to write the seed file, run `secrets import` and remove the file, and exits with the status of `rm`.

CI cannot see either, because the runner stops at the first failure. Phase 3 recorded the same problem for the checksum blocks (its WR-07, still open); those are not counted again here. This finding is about the blocks added in this phase.

**Fix:** Put `set -eu` inside a subshell for each multi-command block (so a pasted block does not close the reader's terminal), or chain the steps with `&&`. Add a contract check in `validateBlock` for multi-command blocks. Correct the sentence at line 85.

## Info

### IN-01: The migration block moves a `ca.crt` that other bundles may use

**File:** `apps/docs/content/deployment/docker-compose.md:506`
**Issue:** It moves `state/creds/ca.crt` with `mv`. A client that the owner registered with `-o /creds` shares that file, and its service fails at the next start.
**Fix:** `cp` the CA certificate and `mv` only `sample-app.crt` and `sample-app.key`.

### IN-02: The Go reference counts bytes and calls them characters

**File:** `examples/go-service/main.go:45,94`
**Issue:** `len(secret)` is the byte length. The Rust and Next.js references count code points, so a non-ASCII secret gives a different number in Go.
**Fix:** `utf8.RuneCountInString(secret)`.

### IN-03: The Go and Rust images run as root outside the Compose overlay

**File:** `examples/go-service/Dockerfile:9-14`, `examples/rust-actix/Dockerfile:11-16`
**Issue:** Neither final stage has `USER`. The pages invite copying the Dockerfile into another project, where only the overlay's `user:` would have prevented root. `examples/nextjs/Dockerfile` sets `USER node`.
**Fix:** Add `USER 65532:65532`. The overlay's `user:` still overrides it.

### IN-04: The README is wrong about which prerequisite a waiver switches

**File:** `apps/docs/README.md:332-334`
**Issue:** It says only the Compose guide's sample app is a prerequisite and only a `go` entry switches it. `integration-nextjs` is a prerequisite of `integration-nextjs-leak`, so a `js` entry switches it too (`client-waiver.mjs:63-68`).
**Fix:** Name the leak chain.

### IN-05: A failed import leaves the plaintext seed file behind under `errexit`

**File:** `apps/docs/content/integrations/go.md:73-77` (same in `rust-actix.md`, `nextjs.md`), `.claude/skills/consuming-gaia-secrets/SKILL.md:105-110`
**Issue:** With `set -e`, as the runner and many agent shells use, a failing `secrets import` ends the block before `rm`. The file, mode 0600, stays in `seed/` with whatever value the reader put there.
**Fix:** Run `trap 'rm -f seed/<name>-secrets.json' EXIT` inside a subshell before writing the file.

---

_Reviewed: 2026-12-28T15:20:32Z_
_Reviewer: Claude (gsd-code-reviewer)_
_Depth: standard_
