# Phase 4: Language Reference Integrations - Pattern Map

**Mapped:** 2026-12-27
**Inputs:** 04-CONTEXT.md (D-24..D-27 win over RESEARCH.md), 04-RESEARCH.md
**Files analyzed:** 38 classification rows (some cover several files)
**Analogs found:** 33 / 38 rows (24 exact, 6 role, 3 partial); 4 none; 1 deletion not counted
**Analogs:** every path cited as an analog was checked with `git ls-files`.

New file names marked (suggested) are discretionary; CONTEXT leaves them to planning.

## File Classification

Match: exact / role (same role, different flow or content) / partial / none.

| New or modified file | Role | Data flow | Closest analog | Match |
|---|---|---|---|---|
| `examples/go-service/main.go` | service | request-response | `deploy/docker/app/main.go` (A) | role |
| `examples/go-service/{go.mod,Dockerfile}` (+ `go.sum`) | config | build | `deploy/docker/app/{go.mod,Dockerfile}` (A) | exact |
| `examples/rust-actix/{src/main.rs,Cargo.toml,Cargo.lock,Dockerfile}` | service, config | request-response | Env/fetch contract from A; no server analog | partial |
| `examples/nextjs/lib/{gaia,secret-store}.ts` | service, store | request-response | `playground/web/src/app/gaia-api.ts` (B) | partial |
| `examples/nextjs/{package.json,tsconfig.json,next.config.mjs,Dockerfile,app/layout.tsx}` | config, component | build | none (RESEARCH Standard Stack and Pattern 3) | none |
| `examples/nextjs/{app/page.tsx,app/api/health/route.ts,instrumentation.ts,instrumentation-node.ts}` | component, route, hook | request-response | none (RESEARCH Pattern 3) | none |
| `examples/<name>/compose.gaia.yaml` (x3) | config | - | `deploy/docker/compose.yaml`, base skill (C) | exact |
| `examples/<name>/{.gitignore,.dockerignore}` | config | - | none needed | none |
| `deploy/docker/compose.yaml` (D-25) | config | file-I/O | itself (C) | exact |
| `apps/docs/content/deployment/docker-compose.md` (D-25, D-10) | docs/test script | batch | itself (D) | exact |
| `harness/core-value/negative/mutate.sh` (D-25 knock-on) | test | file-I/O | itself (C) | exact |
| `apps/gaia/internal/docgen/troubleshooting.go` and `_test.go` (D-26, if prose is added) | utility, test | transform | themselves (M) | exact |
| `deploy/docker/README.md` (D-25, check for bundle paths) | docs | - | itself | exact |
| `apps/docs/content/integrations/{index,go,rust-actix,nextjs}.md` | docs/test script | batch | `content/deployment/docker-compose.md` (D) | role |
| `apps/docs/data/guides/{integration,skill}-{go,rust-actix,nextjs}.yaml` | config | batch | `data/guides/skill.yaml`, `deployment-docker-compose.yaml` (E) | exact |
| `apps/docs/scripts/run-guide.mjs`, `scripts/lib/extract-commands.mjs` (`example=`, `--local-libs`) | utility | batch, file-I/O | `ansible` download key (F) | exact |
| `apps/docs/test/extract-commands.test.mjs` | test | - | itself (F) | exact |
| Swap scripts and proofs (suggested `scripts/swap-local-libs.*`) | utility | file-I/O | `scripts/set-release-pins.sh` (style only) | partial |
| Waiver file (suggested `apps/docs/data/client-waiver.yaml`) (D-24) | config | - | `data/release.yaml` + `validateSpec` (G) | role |
| Waiver check and its test (D-24) | utility, test | batch | `test/release-pin.test.mjs` (G) | role |
| Leak scan and leak fixture (D-16) | test | batch | none (RESEARCH Pattern 5) | none |
| Code-excerpt match test (D-22) | test | transform | `test/heredoc-assets.test.mjs` (O) | role |
| `scripts/set-release-pins.sh` (D-27, later tag switch) | utility | transform | itself (H) | exact |
| `.claude/skills/consuming-gaia-secrets-{go,rust-actix,nextjs}/SKILL.md` | docs | - | base `SKILL.md` (I) | role |
| `.claude/skills/consuming-gaia-secrets/SKILL.md` (D-19) | docs | - | itself (I) | exact |
| `apps/docs/content/skills/{consuming-gaia-secrets-*.md,index.md,consuming-gaia-secrets.md}` | docs | - | `content/skills/consuming-gaia-secrets.md` (J) | exact |
| `scripts/{build-agent-surface,check-urls,verify-site}.mjs`, `test/skill.test.mjs`, `deploy/docker/Dockerfile.docs{,.dockerignore}` | utility, test, config | transform | themselves (J) | exact |
| `apps/docs/{content/_meta.js,urls.manifest,reserved-prefixes.txt}` | config | - | themselves (J) | exact |
| `apps/gaia/cmd/clients.go` (`revoke`, D-26) | controller (CLI) | request-response | `policy.go` delete + `clients.go` register (K) | exact |
| `apps/gaia/cmd/clients_test.go` | test | - | `policy_test.go`, `clients_test.go` (L) | exact |
| `apps/docs/data/since.yaml`, generated `content/reference/cli/*`, `urls.manifest` | config | transform | `gaia clients register` entry | exact |
| `apps/gaia/daemon/doctor.go` (`cert.valid`, D-26) | service | request-response | itself (M) | exact |
| `apps/gaia/daemon/doctor_test.go`, `doctor_catalog_test.go` | test | - | themselves (M) | exact |
| `apps/docs/content/troubleshooting/cert.valid.md` | generated | transform | `make docs-generate`; do not hand-edit | exact |
| `apps/gaia/README.md` (line 76), `apps/docs/content/concepts.md` (line 56) | docs | - | themselves | exact |
| `.github/workflows/ci.yml` (libs matrix, drift gate, leak scan) | config | batch | `guides`, `check-client-proto-sync`, `docs-drift` jobs (N) | exact |
| `libs/rust/src/proto.rs` (one-time regeneration) | generated | transform | `scripts/regenerate-rust-proto.sh` | exact |
| `playground/**` (delete, D-13), `.claude/CLAUDE.md` and `.planning/PROJECT.md` mentions of `playground/web` | - | - | - | - |

## Pattern Assignments

### A. Go service: `deploy/docker/app/`

**Connect and fetch** (`main.go` lines 15-40). Grow from this; do not copy the one-shot program (D-07).
```go
env := map[string]string{}
for _, k := range []string{"GAIA_ADDRESS", "GAIA_CA_CERT", "GAIA_CLIENT_CERT", "GAIA_CLIENT_KEY"} {
	if env[k] = os.Getenv(k); env[k] == "" {
		fmt.Fprintf(os.Stderr, "sample-app: %s is not set\n", k)
		os.Exit(1)
	}
}
c, err := client.NewClient(client.Config{
	Address:        env["GAIA_ADDRESS"],
	CACertFile:     env["GAIA_CA_CERT"],
	ClientCertFile: env["GAIA_CLIENT_CERT"],
	ClientKeyFile:  env["GAIA_CLIENT_KEY"],
})
// ...error: print "sample-app:", err; os.Exit(1)
defer c.Close()
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
value, err := c.GetSecret(ctx, "production", "database_url")
// success prints only len(value)
```
**To add:** reject an empty value; error line with cause, fix and troubleshooting URL (RESEARCH Pattern 2); `net/http` `/health` and one length-only route.

**Dockerfile** (whole file, comments dropped):
```dockerfile
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN go mod tidy && CGO_ENABLED=0 go build -o /out/sample-app .

FROM alpine:3.22
COPY --from=build /out/sample-app /usr/local/bin/sample-app
CMD ["sample-app"]
```
**Differences:** the example commits `go.sum` and must `COPY . .` before resolving so `.libs/` reaches the build (D-02). The hero `go.mod` pins an older pseudo-version (`298c65e4a24d`); the example pins `v0.0.0-20261223150011-ac493a6bf89c`. All three Dockerfiles follow this two-stage shape.

### B. Next.js: `playground/web` (deleted in this phase, so excerpted here)

`src/app/gaia-api.ts` lines 1-26:
```ts
import { createClient } from "@stain-win/gaia-client";
import * as path from "path";

// Module-level cache to ensure we only instantiate one client per Node execution
let clientInstance: Awaited<ReturnType<typeof createClient>> | null = null;
let clientStatus: string = "uninitialized";

export async function getGaiaClient() {
  if (clientInstance) {
    return { client: clientInstance, status: clientStatus };
  }

  const address = process.env.GAIA_ADDRESS || "localhost:50051";
  console.log(`[Gaia] Attempting to connect to ${address}`);

  try {
    clientInstance = await createClient({
      address,
      caCertFile: process.env.GAIA_CA_CERT,
      clientCertFile: process.env.GAIA_CLIENT_CERT,
      clientKeyFile: process.env.GAIA_CLIENT_KEY,
      hostOverride: process.env.GAIA_HOST_OVERRIDE || "localhost",
      protoPath: process.env.NODE_ENV === "production" 
        ? path.join(process.cwd(), "node_modules", "@stain-win/gaia-client", "proto", "gaia-client.proto")
        : undefined,
    });
```
**Keep:** only the `createClient` call with `address` and the three file options.
**Drop:** `hostOverride`, `protoPath`, the address fallback, lazy init, the fake `clientStatus`, the returned error object, and `listSecrets`/rendering values.
For `package.json`, `tsconfig.json`, `next.config.ts`, `Dockerfile` and `layout.tsx`, read the playground files before deleting them; drop Tailwind and styling (D-17). The new settings come from RESEARCH Pattern 3, not from the playground.

### C. Compose: `deploy/docker/compose.yaml`

**Hardening** (lines 23-28) and **consumer service** (lines 107-121):
```yaml
x-user: &gaia-user "${GAIA_UID:?set GAIA_UID to the host user id}:${GAIA_GID:?set GAIA_GID to the host group id}"
x-hardening: &hardening
  cap_drop: [ALL]
  security_opt: ["no-new-privileges:true"]

services:
  app:
    build: ./app
    user: *gaia-user
    <<: *hardening
    depends_on:
      register:
        condition: service_completed_successfully
    environment:
      GAIA_ADDRESS: "daemon:50051"
      GAIA_CA_CERT: /creds/ca.crt
      GAIA_CLIENT_CERT: /creds/sample-app.crt
      GAIA_CLIENT_KEY: /creds/sample-app.key
    volumes:
      - ./state/creds:/creds:ro
    restart: "no"
```
**Overlays:** YAML anchors do not cross files, so inline `user`, `cap_drop` and `security_opt`. Use the full shape in RESEARCH Pattern 1 (`create_host_path: false`, loopback port, `restart: on-failure:3`, healthcheck). The per-client mount analog is `SKILL.md` line 136: `- ./state/creds/my-service:/creds:ro`.

**D-25 edit sites:**
- `register` guard, lines 89-91: `if [ -f /creds/sample-app.key ]` becomes `/creds/sample-app/sample-app.key`.
- Line 93: `-o /creds` becomes `-o /creds/sample-app`.
- `app` volume, line 120: `./state/creds/sample-app:/creds:ro`.
- Header comment line 7.
- `register` (line 104) and `admin` (line 133) keep the whole-directory mount; they write bundles.

The container paths in lines 116-118 stay the same.

**Harness knock-on (not run by CI, tracked):**
- `harness/core-value/golden/apply.sh` lines 70-75 builds its fixture by `sed` from this `compose.yaml` (`sample-app` to `fixture-app`), so the fixture key moves to `state/creds/fixture-app/`.
- `harness/core-value/negative/mutate.sh` sets `CREDS="$PROJECT/state/creds"` (line 76) and then reads `$CREDS/fixture-app.key` flat (lines 140, 218-220). It needs the subfolder.
- `postcheck-test.sh` lines 662-685 builds its own synthetic project and does not depend on the `sample-app` layout.

### D. Guide pages: `apps/docs/content/deployment/docker-compose.md`

**Download step** (lines 59-64), the form the runner substitutes:
```sh
cd ~/gaia-compose
# Requires: curl, tar, docker
# step: download gaia-linux=./bin/gaia
VERSION=0.0.2
```
**Assertion** (lines 411-413): a `text` block directly after the `sh` block, matched line by line as substrings.
```text
sample-app: read production/database_url over mTLS (35 characters)
```
The runner reads the `# step: download` marker only from the third line of the block (`run-guide.mjs` lines 494-495), so an `example=` step must keep that position. `release-pin.test.mjs` (lines 37-41) compares every `VERSION=` in a download block with the release tag, so a download from `main` (D-27) must not use that variable name.

The page embeds `compose.yaml` as a heredoc that must equal the repo file byte for byte (`assets` in the spec, `test/heredoc-assets.test.mjs`), so D-25 changes both together. Sites on the page: lines 123, 205-209, 233-236 (guard, register, mount). Add the move-your-bundle note for existing stacks and the failure-states section. Integration pages use the same block conventions and download `examples/<name>` from `main` (D-27).

### E. Run specs: `apps/docs/data/guides/skill.yaml` lines 9-13
```yaml
source: ../../.claude/skills/consuming-gaia-secrets/SKILL.md
env: dir
after: [deployment-docker-compose]
teardown: ""
timeout_seconds: 1200
```
Keys `source, env, after, teardown, timeout_seconds` are required; `assets` is optional. New specs join the CI matrix with no workflow edit.

### F. Runner: `apps/docs/scripts/run-guide.mjs`

**Placement** (read the block around lines 494-525; add `example` beside `ansible`):
```js
const dl = parseDownload(stepLine)
const items = []
if (dl.gaia) items.push({ rel: dl.gaia, src: systemdEnv ? linux : binary })
if (dl['gaia-linux']) items.push({ rel: dl['gaia-linux'], src: linux })
if (dl.ansible) items.push({ rel: dl.ansible, src: path.join(REPO_ROOT, 'deploy', 'ansible'), directory: true })
```
Directories are placed with `cp(src, dest, { recursive: true })`. For examples copy tracked files only (RESEARCH Pattern 4). The `what` label hardcodes `deploy/ansible` for directories and needs generalising.

**Keys** (`scripts/lib/extract-commands.mjs` lines 31-37): `DOWNLOAD_KEYS = ['gaia', 'gaia-linux', 'ansible']`, `OPTIONAL_SPEC_KEYS = ['assets']`. `validateSpec` (line 192) rejects unknown keys.
**Flags:** `parseArgs` at line 561 (`--binary`, `--list`); add `--local-libs` there and to `USAGE`.
**Tests** (`test/extract-commands.test.mjs` lines 161-163), the known-bad form:
```js
test('validateSpec rejects an unknown key', () => {
  assert.throws(() => validateSpec({ ...goodSpec(), colour: 'red' }, 'x'), /colour/)
})
```

### G. Waiver (D-24)

Role-match only; the inversion logic has no analog. Data file as small as `data/release.yaml` (`tag: v0.0.2`), parsed with `yaml`; strict unknown-key validation like `validateSpec`; test form from `test/release-pin.test.mjs` lines 7-24:
```js
import assert from 'node:assert/strict'
import test from 'node:test'
import { parse as parseYaml } from 'yaml'
const APP_DIR = fileURLToPath(new URL('..', import.meta.url))
const readTag = async () => parseYaml(await readFile(path.join(APP_DIR, 'data', 'release.yaml'), 'utf8')).tag
```
Do not place the file in `data/guides/`: every `.yaml` there is listed as a spec. The check must fail a waiver whose version differs from the example's pin, invert only the as-committed leg, and require the expected message.

### H. Release pins (D-27): `scripts/set-release-pins.sh`
It rewrites files through an `edit <file> -e <sed>` helper and loops over `apps/docs/content` pages (`VERSION=`, `gaia_version=`, `^Gaia `). The `main` to tag switch for the examples URL goes here. Client package pins stay out of this script (RESEARCH Pitfall 11).

### I. Skills: `.claude/skills/consuming-gaia-secrets/SKILL.md`
Frontmatter (lines 1-4) is `name` and a `description` starting "Use when ...". Body conventions: each `sh` block starts with `cd ~/gaia-compose` and `# Requires: ...`, followed by a `text` block (lines 30-38). Register and policy are lines 50-66; language skills point there instead of repeating it (D-18).
**D-19 fixes:** narrow the description (line 3); the `--force` sentence (lines 88-89) misleads; add the exact unlock command and the missing or unreadable certificate remedy.

### J. Publishing touch points
- `scripts/build-agent-surface.mjs` lines 118-121 hardcode `SKILL_PATH` and the llms.txt line (used at 149, 227); make them a list. Update the description string at line 19.
- `scripts/check-urls.mjs` line 32: `export const RAW_URLS = ['/skills/consuming-gaia-secrets/skill.md']`.
- `deploy/docker/Dockerfile.docs` line 19 `COPY` of the one skill; `Dockerfile.docs.dockerignore` line 6 allowlists it.
- `scripts/verify-site.mjs` lines 19-20 `SKILL_PAGE`, `SKILL_RAW`.
- The skill name or description also appears in `test/llms.test.mjs` (lines 13, 46), `test/shipped-surfaces.test.mjs` (line 238, a list of shipped surfaces; add the new skills) and `test/docs-host.test.mjs` (fixtures only).
- `content/_meta.js`: add `integrations: 'Integrations'` after `deployment`.
- `reserved-prefixes.txt`: remove `/integrations` in the same change as the first page.
- `test/skill.test.mjs` lines 145-155 assert exactly one install command of a fixed form; change for the four-skill command (D-20):
```js
const commands = [...page.matchAll(/^```sh\n([\s\S]*?)\n```/gm)].map((m) => m[1])
assert.equal(commands.length, 1, 'one install command')
assert.equal(commands[0],
  `mkdir -p .claude/skills/consuming-gaia-secrets && curl -fsSL ${host}${urls.RAW_URLS[0]} -o ${INSTALL_TARGET}`)
```

### K. `gaia clients revoke <name>` (D-26): `apps/gaia/cmd/`

**Confirmation gate** (`policy.go` lines 195, 216-227, 308):
```go
var policyDeleteYes bool
// in RunE
if !policyDeleteYes {
	fmt.Printf("⚠ Warning: This will remove the policy for '%s' and deny all access.\n", clientName)
	fmt.Print("Continue? (yes/no): ")
	var confirm string
	if _, err := fmt.Scanln(&confirm); err != nil {
		return fmt.Errorf("failed to read input: %w", err)
	}
	if confirm != "yes" {
		fmt.Println("Aborted.")
		return nil
	}
}
// in init()
policyDeleteCmd.Flags().BoolVarP(&policyDeleteYes, "yes", "y", false, "Skip the confirmation prompt (for non-interactive/CI use)")
```
**RPC call** (`clients.go` lines 316-331):
```go
ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
cfg := gaiaDaemon.GetConfig()
conn, err := getClientConn(cfg)
if err != nil {
	return fmt.Errorf("could not connect to daemon: %w", err)
}
defer closeConn(conn)
c := pb.NewGaiaAdminClient(conn)
res, err := c.RegisterClient(ctx, &pb.RegisterClientRequest{ClientName: name})
if err != nil {
	return fmt.Errorf("gRPC RegisterClient failed: %w", err)
}
```
Registration: `clientsCmd.AddCommand(...)` in `init()` (line 368); `Args: cobra.ExactArgs(1)`. The server side already exists (`daemon/grpc_service.go` lines 337-350, `daemon/daemon_clients.go` line 156) and is not changed.

**Do not copy:**
- `policy delete` returns nil on abort and on `!resp.Success` (exit 0). `RevokeClient` returns an error or success; return errors. For a destructive command, consider failing when stdin is not a terminal and `--yes` is absent, using the seam `stdinIsInteractive` (`init.go` line 35), and returning non-zero on abort.
- `clients.go` lines 33-35 say "one subcommand"; update (`TestParentHelpNamesOnlySubcommands` checks parent help against children).
- `clients.go` line 335 and the register help (lines 293, 303-305) point to `--force` and `certs create-client`; neither is the D-26 remedy for a lost key.

**Help rules:** `TestHelpTextFlagMentions` (`docs_export_test.go` from line 205) fails when any `Short`, `Long` or flag usage mentions a `--flag` no command defines. `subcommand_help_test.go` line 19 already lists `revoke` as a verb.

**Also:** help text uses the "Use this when:" / "Use instead:" sections (as at lines 299-305); add `gaia clients revoke: unreleased` to `data/since.yaml` (the generator fails without it); run `make docs-generate`; append the new reference URL to `urls.manifest` (beside `/reference/cli/clients-register`, line 20).

### L. Revoke tests
- `policy_test.go` lines 133-164: set `--yes`, `cfg.TLS.CertsDirectory = t.TempDir()`, run `RunE` in a goroutine with a 5 s bound, expect "could not connect to daemon".
- `clients_test.go` lines 250-286: save globals in `t.Cleanup`, set `gaiaDaemon = nil` so any code path that reaches the daemon panics. Use this to prove the gate stops before the RPC.
- `init_test.go` lines 15-23: `withStdinInteractivity` overrides the TTY seam.

### M. `cert.valid` catalog: `apps/gaia/daemon/doctor.go`
Lines 308-313 (`RemediationTemplates`) and 322-331:
```go
return []string{
	"gaia clients register <name> -o <certs-dir>",
	"gaia clients register <name> -o <certs-dir> --force",
}
// ...
reRegisterRemediation := &Remediation{
	Command: fmt.Sprintf("gaia clients register <name> -o %s --force", quotePath(filepath.Dir(certPath))),
	DocsURL: docsURL(CheckIDCertValid),
}
```
`reRegisterRemediation` is used for unparseable (line 351) and expired (line 359) certificates. It fails for an already registered name.
**Constraints:**
- An emitted command must begin with a template's literal prefix (`doctor_catalog_test.go` lines 39-45, 85-95).
- Placeholders are a closed set (`<name>`, `<certs-dir>`, `<key-file>`, `<client-name>`, `<policy-file>`, `<0600-file>`). There is no "new name" placeholder; reuse `<name>` / `<client-name>` or extend the set and its test deliberately.
- The page's Fix section (`apps/gaia/internal/docgen/troubleshooting.go` lines 137-148) renders only the command templates plus fixed boilerplate. Listing `gaia clients revoke <name>` as a template needs only `doctor.go`; explaining the D-26 sequence (new name, re-import, policy, mount) needs a new catalog field and a generator change.
- The missing-certificate branch (`!info.Exists`, no `--force`) is also the lost-certificate case; doctor cannot tell "never registered" from "lost".

### N. CI: `.github/workflows/ci.yml`
**Matrix** (`guides` job, lines 258-300): `strategy: fail-fast: false`, `matrix.guide: ${{ fromJSON(needs.guides-list.outputs.specs) }}`, then
```yaml
- name: Build the guide binary
  run: GOOS=linux GOARCH=amd64 make guide-binary
- name: Run the guide
  env:
    GUIDE: ${{ matrix.guide }}
  run: node apps/docs/scripts/run-guide.mjs "$GUIDE" --binary bin/guide/gaia-linux-amd64
```
Add a `libs: [published, local]` axis for integration specs only. Pass matrix values through `env`, quoted.

**Drift gate:** `check-client-proto-sync` (lines 17-33) is the diff-and-`::error::` form:
```bash
status=0
for copy in libs/js/proto/gaia-client.proto libs/rust/proto/gaia-client.proto; do
  if ! diff -u proto/gaia-client.proto "$copy"; then
    echo "::error::$copy is out of sync ..."
    status=1
  fi
done
exit $status
```
`docs-drift` (lines 141-162) plus `scripts/check-docs-drift.sh` is the regenerate-then-fail form. `scripts/regenerate-rust-proto.sh` regenerates `proto.rs` (needs `jq`). Job setup: `permissions: contents: read`, `persist-credentials: false`.

### O. Code-matches-examples test (D-22): `apps/docs/test/heredoc-assets.test.mjs`
Its header states the form to copy: the helper is tested on known-bad fixtures first, then a repo-wide assertion runs. It imports `../scripts/lib/extract-commands.mjs` and returns a list of problems. The one-byte-off case (from line 138):
```js
const bad = await assetProblems({ name: 's', assets: { '~/hero/compose.yml': 'compose.yml' }, blocks: off, repoRoot })
assert.equal(bad.length, 1)
assert.match(bad[0], /differs from compose\.yml/)
```
The new test differs: it requires a contiguous excerpt, not the whole file (RESEARCH "Skills and publishing").

## Shared Patterns

- **Startup contract (all examples):** RESEARCH Pattern 2. Four variables as in A; no retry; never print the value.
- **Hardening:** C, inlined in each overlay; non-root, read-only own-bundle mount.
- **Guide blocks:** `# Requires:` line, followed by a `text` assertion (D, I).
- **Gates test themselves:** each new check gets a known-bad case (F).
- **CLI errors:** `fmt.Errorf("context: %w", err)` (K).
- **Never `make clean`** (deletes tracked library source).

## No Analog Found

| File or behaviour | Use instead |
|---|---|
| Actix server (`rust-actix/src/main.rs`) | RESEARCH Code Examples and Pattern 2; `libs/rust/examples/` for library calls (not read for this map) |
| `instrumentation.ts`, `server-only` store, health route | RESEARCH Pattern 3 |
| Browser leak scan and deliberate-leak fixture | RESEARCH Pattern 5 |
| `libs/` swap scripts and proofs | RESEARCH "Swap recipes" |
| Waiver inversion logic | D-24 |

## Metadata

**Searched:** `apps/gaia/{cmd,daemon,internal/docgen}`, `apps/docs/{scripts,test,data,content}`, `deploy/docker`, `.claude/skills`, `.github/workflows`, `scripts`, `playground/web`.
**Line numbers:** from the files as read on 2026-12-27.
