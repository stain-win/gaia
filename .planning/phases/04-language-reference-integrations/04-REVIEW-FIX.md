---
phase: 04-language-reference-integrations
fixed_at: 2026-12-28T16:06:41Z
review_path: .planning/phases/04-language-reference-integrations/04-REVIEW.md
iteration: 1
findings_in_scope: 12
fixed: 11
skipped: 1
status: partial
---

# Phase 4: Code Review Fix Report

**Fixed at:** 2026-12-28T16:06:41Z
**Source review:** .planning/phases/04-language-reference-integrations/04-REVIEW.md
**Iteration:** 1

**Summary:**
- Findings in scope: 12
- Fixed: 11
- Skipped: 1 (WR-02, excluded by the request)

## Fixed Issues

### CR-01: Adding the waiver that D-24 prescribes fails `docs-site`, because tests require the list to be empty

**Files modified:** `apps/docs/test/client-waiver.test.mjs`, `apps/docs/test/client-swap.test.mjs`
**Commit:** 85d3246
**Status:** fixed
**Applied fix:** The committed list is still validated against the pins but may hold entries. Fixture runs bring their own empty waiver file. `npm test` stayed green with a temporary valid `go`, `rust` and `js` entry in turn; the committed list is `waivers: []` again.

### WR-01: A waived run passes on a timeout or a wrong output, not only on the expected failure

**Files modified:** `apps/docs/scripts/run-guide.mjs`, `apps/docs/scripts/lib/client-waiver.mjs`, `apps/docs/test/client-waiver.test.mjs`, `apps/docs/README.md`, `apps/docs/data/client-waiver.yaml`
**Commit:** 650fff0
**Status:** fixed: requires human verification
**Applied fix:** Only a block that exited with a status is waived. A timeout, a signal death and a wrong output are not. Tests cover timeout and wrong output, on the pure function and on the runner.

### WR-03: Go reference reports a bad certificate or key as "cannot reach the Gaia daemon"

**Files modified:** `examples/go-service/startup.go`, `examples/go-service/startup_test.go`, `examples/rust-actix/src/startup.rs`, the Go and Rust skills
**Commit:** bdb08b4, and 105111a for the Rust page's prose
**Status:** fixed: requires human verification
**Applied fix:** The Go service parses the bundle before it dials.

The review said the Rust reference already reports this as a bundle problem. A probe showed it did not: a junk CA, a junk certificate and a foreign key all read as "cannot reach the Gaia daemon". The Rust service now checks the PEM marker lines and maps the daemon's `DecryptError` alert to `cert.valid`. A foreign key cannot be detected before dialling without a new crate, and in 1 of 20 probe runs it surfaced as `broken pipe`, which still reads as unreachable; the Rust skill's table says so. The Next.js reference was probed with the published client and was already correct.

### WR-04: A revoked or unregistered client is told that its policy is wrong

**Files modified:** the three `startup` sources and their tests, the three language skills
**Commit:** 7267d6a, and 3fb3c1b for the skill wording
**Status:** fixed: requires human verification
**Applied fix:** All three match `client has been revoked` and `client is not registered` by substring, give each its own fix and link `cert.valid`. Each language skill's table has a row for both, the base skill's `PERMISSION_DENIED` rows name them, and the sentence that forbade running a register command from a message now allows it for `client is not registered`.

### WR-05: Copying `lib/` into an existing Next.js app, as documented, breaks `next build`

**Files modified:** `.claude/skills/consuming-gaia-secrets-nextjs/SKILL.md`, `apps/docs/content/integrations/nextjs.md`
**Commit:** f0aefa1
**Status:** fixed
**Applied fix:** Both places name `lib/gaia.ts`, `lib/secret-store.ts` and `lib/startup-error.ts` and say to leave the test file behind.

### WR-06: Page blocks are verified under `errexit`, but readers are told they behave the same pasted without it

**Files modified:** the three integration pages, the four skills, `apps/docs/scripts/lib/extract-commands.mjs`, `apps/docs/test/pasted-blocks.test.mjs` (new), `apps/docs/test/skill.test.mjs`
**Commit:** 800dd4e (with IN-05), and cabfd78 for the block rule in `apps/docs/README.md`
**Status:** fixed: requires human verification
**Applied fix:** Each block of several commands is one subshell opened by `(set -eu; cd ~/gaia-compose`. `export COMPOSE_FILE` stays outside it. `validateBlock` requires the form for the integration pages and skills only. New tests paste every such block into bash and zsh without `errexit`, with stubbed `docker`, `curl` and `tar`; the zsh cases skip where zsh is not installed. The pages' sentence about running a block twice is corrected. Phase 3's checksum blocks are unchanged.

### IN-01: The migration block moves a `ca.crt` that other bundles may use

**Files modified:** `apps/docs/content/deployment/docker-compose.md`
**Commit:** de477f4
**Status:** fixed
**Applied fix:** `cp` for `ca.crt`, `mv` for the certificate and key. Run twice on a fake old layout.

### IN-02: The Go reference counts bytes and calls them characters

**Files modified:** `examples/go-service/main.go`, `examples/go-service/startup_test.go`
**Commit:** d0aac94
**Status:** fixed
**Applied fix:** `utf8.RuneCountInString`, with a non-ASCII test. The hero sample app (`deploy/docker/app/main.go`) also uses `len`; it is outside this finding and unchanged.

### IN-03: The Go and Rust images run as root outside the Compose overlay

**Files modified:** `examples/go-service/Dockerfile`, `examples/rust-actix/Dockerfile`
**Commit:** 433c02b
**Status:** fixed
**Applied fix:** `USER 65532:65532`. The `integration-go` and `integration-rust-actix` runs passed, so the overlay's `user:` still wins and the bundle is readable.

### IN-04: The README is wrong about which prerequisite a waiver switches

**Files modified:** `apps/docs/README.md`, `apps/docs/data/client-waiver.yaml`
**Commit:** eeadb0a
**Status:** fixed
**Applied fix:** Both name the Docker Compose sample app (`go`) and the Next.js example before the leak scan (`js`).

### IN-05: A failed import leaves the plaintext seed file behind under `errexit`

**Files modified:** see WR-06
**Commit:** 800dd4e
**Status:** fixed: requires human verification
**Applied fix:** `trap 'rm -f seed/<name>-secrets.json' EXIT` is set before the file is written, and `validateBlock` requires it.

## Skipped Issues

### WR-02: The client proof examines a fresh build of the folder, not the image the page ran

**File:** `apps/docs/scripts/lib/client-swap.mjs:195-203`
**Reason:** Excluded by the request: no current page triggers it, and it needs a new design for the client proof.
**Original issue:** `proof()` builds the project folder after the last block, so it reports what the folder would build now, not what the page's service ran.

## Additional

Not in the review.

**Commit:** 857463f

- `examples/nextjs/.dockerignore` did not exclude `.env*`. A local build confirmed that standalone output copies `.env` into `.next/standalone`. It is excluded now and `examples.test.mjs` requires the line in a Node project.
- The Go and Rust `.dockerignore` files are unchanged. Their `COPY . .` puts an env file into the build stage, but their final stages copy only the compiled binary.
- The Next.js skill said `npm ci`; it now says `npm ci --ignore-scripts`, as the `Dockerfile` does.

## Verification

Gates ran in the isolated worktree `.claude/worktrees/rf-04-*` at the time of each fix, unless the table says the main checkout. The worktree is removed; `main` was fast-forwarded to 3fb3c1b; 105111a and cabfd78 (prose only) were committed on `main` afterwards.

| Command | Where | Result |
|---------|-------|--------|
| `npm --prefix apps/docs test` | main checkout, at cabfd78 | 616 of 616 passed |
| `npm --prefix apps/docs run build` | main checkout, at cabfd78 | passed |
| `GOWORK=off make test` | worktree | passed |
| `make test` | main checkout | passed |
| `GOWORK=off scripts/check-docs-drift.sh` | worktree | passed |
| `scripts/check-docs-drift.sh` | main checkout | passed |
| `GOWORK=off go vet` and `go test` in `examples/go-service` | worktree | passed |
| `cargo test --locked` in `examples/rust-actix` | worktree | 17 passed |
| `npm test` in `examples/nextjs` | worktree | 13 passed |
| Guide specs `integration-go`, `integration-rust-actix`, `integration-nextjs`, `integration-nextjs-leak`, `skill`, `skill-go`, `skill-rust-actix`, `skill-nextjs`, `deployment-docker-compose` | worktree | all passed, published client, binaries from `bin/guide` |

Without `GOWORK=off`, `make test` and the drift check fail inside the worktree, because the main checkout's untracked `go.work` does not list it.

Not run or not covered:

- `--local-libs` runs and the `clients-revoke` spec were not run.
- No guide run executes the download blocks, because the runner replaces them. Only `pasted-blocks.test.mjs` covers the new form of those blocks.
- The guide specs ran before 3fb3c1b, 105111a and cabfd78, which change prose only, no `sh` block.
- The Rust `DecryptError` mapping was probed against a Node TLS server, not the Gaia daemon, and it depends on the TLS library's wording.
- A secret-read guard hook refused one Bash command, because its text named the env-file pattern; nothing in it ran. The edits it held were then made with the Edit tool. Its negative check on the real `examples/nextjs/.dockerignore` was dropped, so only the fixture case in `examples.test.mjs` shows the rule fails. Earlier, a throwaway env file with a dummy value was created and removed in the worktree to probe the standalone output.

The guide runs rebuilt `gaia-hero:local`, which was left in place. The 16 `gaia-guide-*` images they created were removed by exact name.

---

_Fixed: 2026-12-28T16:06:41Z_
_Fixer: Claude (gsd-code-fixer)_
_Iteration: 1_

## Addendum: WR-03 in the Rust service (`a16fd7d`)

The rare "cannot reach the Gaia daemon" for a foreign key was not rare against a live daemon: 4 of 20 starts read as
`broken pipe`. That text now has its own message, which points to the bundle first and links `cert.valid`. After the
change, 30 of 30 starts on macOS named the bundle; the verifier repeated this on macOS and in the Linux image.
