---
phase: 05-canonical-source-of-truth
plan: 07
subsystem: docs
tags: [nextra, operations, install, cosign, sigstore, powershell, audit-logging]

requires:
  - phase: 05-canonical-source-of-truth
    provides: "05-01: the confirmed page addresses and the /troubleshooting/errors page the landing page links"
provides:
  - "/operations, /operations/install and /operations/audit-logging, in the sidebar and in llms.txt"
  - "install-page.test.mjs: the page's download, checksum and install blocks run against the release's asset names"
  - "Landing page links to the install page and the error table"
affects: [05-10, 05-12, 05-23]

actuals:
  tokens: 37000
  tasks: 2
  commits: 6
plan_head_before: 9f41e7b213554d101ee486e5a7b39d3a317c2e51
plan_head_after: 348643f681b9a86a252d52fab2e9f8e14f942b97

tech-stack:
  added: []
  patterns:
    - "A page pins the release as a bare VERSION=<x.y.z> line or a `Gaia <x.y.z>` line, the two forms make release-pins rewrites"
    - "PowerShell sets the version through ConvertFrom-StringData so that the VERSION= line stays bare"
    - "A page's own shell blocks run in a test with stubbed downloads; PowerShell blocks run when pwsh is on PATH"

key-files:
  created:
    - apps/docs/content/operations/index.md
    - apps/docs/content/operations/_meta.js
    - apps/docs/content/operations/install.md
    - apps/docs/content/operations/audit-logging.md
    - apps/docs/test/install-page.test.mjs
    - .planning/phases/05-canonical-source-of-truth/deferred-items.md
  modified:
    - apps/docs/content/_meta.js
    - apps/docs/content/index.mdx
    - apps/docs/urls.manifest
    - apps/docs/test/pages-order.test.mjs

key-decisions:
  - "Three download headings (Linux, macOS, Windows), each block picking x86_64 or arm64, instead of the README's five blocks"
  - "macOS checks with shasum, and every checksum step first requires the list to name the archive"
  - "Windows installs into %LOCALAPPDATA%\\Programs\\gaia, not C:\\Windows\\System32 as the README does"
  - "The audit page says that no field recorded today is HMAC-hashed"

patterns-established:
  - "Operations page order: Overview, Install and verify, Working with secrets, Using the TUI, Audit logging"

requirements-completed: [DOCS-08]

coverage:
  - id: D1
    description: "Install and verify page for Linux and macOS: download, signature and checksum check before installation, install"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "apps/docs/test/install-page.test.mjs (node --test, 10 pass, 2 skipped without pwsh)"
        status: pass
      - kind: manual_procedural
        ref: "the page's macOS verify and install blocks on the v0.0.2 files with cosign 3.0.2 (sudo stubbed)"
        status: pass
    human_judgment: false
  - id: D2
    description: "Windows download, verification and install blocks"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "install-page.test.mjs PowerShell cases under PowerShell 7.5 in a Linux container"
        status: pass
      - kind: manual_procedural
        ref: "verify and install blocks on the v0.0.2 Windows zip in the same container, cosign stubbed"
        status: pass
    human_judgment: true
    rationale: "Never run on Windows: not the user Path change, not cosign.exe, not Windows PowerShell 5.1"
  - id: D3
    description: "Check the installed version and Update sections, with the skipped-signature flag only in a warning"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "install-page.test.mjs#skipping the signature check appears only in a warning"
        status: pass
      - kind: manual_procedural
        ref: "released v0.0.2 binary: gaia version, gaia update, gaia update --install --force --yes (signature verified)"
        status: pass
    human_judgment: true
    rationale: "Prose: a test cannot judge that skipping a check is not presented as a normal step, or that the Linux and Windows statements are right"
  - id: D4
    description: "Operations section in the navigation, its index, the URL manifest and llms.txt"
    requirement: "DOCS-08"
    verification:
      - kind: unit
        ref: "apps/docs/test/pages-order.test.mjs#the site lists Operations after Skills and before Reference"
        status: pass
      - kind: integration
        ref: "npm --prefix apps/docs run build (65 published URLs match urls.manifest)"
        status: pass
    human_judgment: false
  - id: D5
    description: "Landing page sentences linking the install page and the error table, and the two tab lines"
    requirement: "DOCS-08"
    verification:
      - kind: manual_procedural
        ref: "one-off script: the 15 internal links of the four edited pages are all in urls.manifest"
        status: pass
    human_judgment: true
    rationale: "No committed test holds the landing wording to the UI-SPEC"
  - id: D6
    description: "Audit logging page: what is recorded, what is redacted, the file, internal and webhook backends"
    requirement: "DOCS-08"
    verification:
      - kind: manual_procedural
        ref: "scratch daemon from this tree with all three backends, a webhook answering 500, allowed and denied GetSecret, lock, bad unlock, broken webhook config"
        status: pass
    human_judgment: true
    rationale: "Prose checked against code and one live run; no test keeps it in step with apps/gaia/audit"

duration: 18min
completed: 2026-12-29
status: complete
---

# Phase 5 Plan 07: Operations section, install and audit logging Summary

**The site now has `/operations/install`, whose download and checksum commands a test runs against the release's real asset names, and `/operations/audit-logging`, which states what an entry holds as a running daemon writes it.**

## Performance

- **Duration:** about 18 min
- **Started:** 2026-12-29T02:05:36Z
- **Completed:** 2026-12-29T02:23:10Z
- **Tasks:** 2 of 2
- **Files modified:** 9 (plus this summary and deferred-items.md)

## Accomplishments

- Install page: download, verify, install, check and update on Linux, macOS and Windows, verification first
- Audit logging page, with its limits stated
- The Operations section, its index and navigation; the landing page links it and the error table

## Task Commits

1. **Task 1: Operations section with Install and verify (TDD)**
   - `a9facb1` (test) the failing cases
   - `0e25b3c` (feat) the pages, navigation, landing sentences, manifest
2. **Task 2: Audit logging** - `4ea2368` (feat), `b450ca0` (fix: `gaia lock`, not a start in the locked state, closes the audit database), `348643f` (fix: client type, redaction marker, file mode)

## TDD Gate Compliance

- **RED** (`a9facb1`): two records returned `RED_EVIDENCE_OK` from `check tdd-red-evidence` (TAP): "every bash download command asks for an asset the release has" and "the site lists Operations after Skills and before Reference". Semantic assessment: each ran and failed on its own assertion (no block on the missing page, no operations section); no load or fixture fault.
- **GREEN** (`0e25b3c`): the whole docs suite passed, 654 tests, 652 pass, 2 skipped.
- **REFACTOR:** none.

`test/readme-install.test.mjs` is unchanged; it guards the README until 05-23.

## Operations section: what later plans build on

- **Page order** in `content/operations/_meta.js`: `index` (Overview), `install`, `audit-logging`. 05-10 and 05-12 insert `secrets` and then `tui` **between `install` and `audit-logging`**, not at the end.
- **Index** (`operations/index.md`): one sentence, then one bullet per existing page, `- [Title](/operations/x): what you do there.` Add bullets in the same order.
- Page shape: quoted `title` and one-line `description`, one `#` equal to the title, the UI-SPEC's `##` sections, platforms as `###`.
- A page that names the release uses a bare `VERSION=<x.y.z>` line or a `Gaia <x.y.z>` line and never writes the number in prose. `release-pin.test.mjs` checks only guide specs, so a new page that pins needs its own assertion, as `install-page.test.mjs` has.
- A new page must be added with `npm --prefix apps/docs run urls:update` after a build (the build fails until then).

## Source of each audit statement

| Statement on the page | Source |
|---|---|
| Off by default; request and response entries on by default | `config/config.go:155-160` |
| Standard output when no backend is listed | `daemon/daemon_lifecycle.go:321-327` |
| Two entries per call; refused calls recorded | `audit/interceptor.go:28-164`; chained before authorization, `daemon/daemon_lifecycle.go:145-149` |
| `self-unlock` entry on success and failure | `daemon/daemon_lifecycle.go:117-131` |
| `log_request` and `log_response` filter by entry type | `audit/logger.go:143-155` |
| Entry fields | `audit/entry.go:44-114` |
| Identity is the certificate CN, type its first OU | `audit/interceptor.go:188-214` |
| `origin: diagnostic`, set by the caller | `audit/entry.go:28-42`, `audit/interceptor.go:175-185` |
| Names copied per call; stream calls record only stream flags | `audit/interceptor.go:111-164`, `218-297` (request messages in `proto/gaia.proto`) |
| Response entry has no `request.data`; counts in `response.data` | `audit/interceptor.go:84-101`, `300-338` |
| Error message cut when it says `secret` | `audit/redactor.go:140-155` |
| HMAC applies to sensitive field names only, and none is recorded | `audit/redactor.go:28-37`, `86-116`; the key lists above |
| Entries not signed or chained | no such field or code in `audit/` |
| Background writing, no retry, shared queue of 1000, drops, 2 writers | `audit/logger.go:12-18`, `113-177` |
| A backend that cannot start turns audit off | `audit/factory.go:31-47`, `daemon/daemon_lifecycle.go:102-106` |
| File: JSON lines, standard output, rotation, compression | `audit/backend_file.go:22-77` |
| File: a new log file is `0600`, an existing file keeps its mode | `gopkg.in/natefinch/lumberjack.v2@v2.2.1`, `lumberjack.go:208-220` (new or rotated) and `:280` (append) |
| Internal: bucket in the database, plain JSON, daily cleanup, 1000 waiting while locked | `audit/backend_internal.go:97-221` |
| Internal: nothing reads the entries back | `ListEntries` (`audit/backend_internal.go:225`) has no caller |
| Webhook: one POST per entry, 2xx only, no redirects, no retry, rate limit, default TLS | `audit/backend_webhook.go:30-118` |

Seen on the live daemon as well: no value or passphrase in the file or webhook bodies, the denied and locked-daemon entries, one webhook attempt per entry despite 500 answers, `rpc error: <redacted>` for a missing secret, backend errors on standard error only, and audit off after a webhook without a URL.

## README claims left out

- "Sensitive values are automatically HMAC-hashed"; secret values "HMAC-hashed if referenced"; API keys and tokens "HMAC-hashed"; the redacted example with `"value": "hmac-sha256:..."`. Values are never copied into an entry, and no recorded field has a sensitive name.
- The example entry's `path` and `namespace` fields: nothing sets them. The names are under `request.data`.
- The example's `client_type: "client"`: client certificates give `unknown`.
- "Internal Backend (Default)": the default is a file backend on standard output.
- "All secret operations are logged with structured data": an import records no names.
- "Multiple backends for redundancy": one queue serves all, so a slow backend affects the others.
- "Following HashiCorp Vault's best practices", and the list of SIEM and log products.
- Install: `sha256sum -c` for macOS (see below), and the `releases/latest` lookup (the page pins the release).
- Install "From Source": not on this page. The page map puts building under `/contributing/building`.

## Decisions Made

- macOS does not use `sha256sum -c --ignore-missing`, the README's command: the `sha256sum` on this Mac exited 0 having verified nothing. `shasum` exits 1.
- Every checksum step is `grep -F "  $ARCHIVE" checksums.txt > archive.sha256 && <tool> -c archive.sha256`, so an archive the list does not name fails on any platform.
- The page says `cosign` 2.4 or later: 2.4.3, 2.5.0 and 3.0.2 each printed `Verified OK` for v0.0.2.
- The Windows block sets `$global:LASTEXITCODE = 1` before `cosign`, so a missing `cosign` cannot pass, and reports failure with a warning, not `throw`: pasted lines run one by one.

## Deviations from Plan

### Auto-fixed Issues

**1. [Rule 1 - Bug] The macOS checksum command could pass without checking**
- **Found during:** Task 1
- **Fix:** `shasum` and the `grep` guard, as above; a test changes the archive and empties the list.
- **Committed in:** `0e25b3c`

**2. [Rule 2 - Missing critical] Windows had no verification step, and installed into System32**
- **Found during:** Task 1
- **Issue:** the plan requires verification before installation on Windows; the README has none there.
- **Fix:** added the PowerShell check, and a per-user install folder that needs no administrator rights.
- **Committed in:** `0e25b3c`

**3. [Rule 3 - Blocking] `make release-pins` does not match a PowerShell assignment**
- **Found during:** Task 1
- **Issue:** the plan says the script needs no change, but it rewrites only a bare `VERSION=<x>`.
- **Fix:** the PowerShell blocks read the version with `ConvertFrom-StringData`; the script is unchanged. A run of the script on a scratch copy moved all 10 mentions.
- **Committed in:** `0e25b3c`

**4. [Rule 2] Tests beyond the README's cases**
- The checksum blocks are run with a bad signature, a changed archive and an empty list; also the install blocks, section order, the release pin and the warning.
- **Committed in:** `a9facb1`

---

**Total deviations:** 4 (1 bug, 2 missing critical, 1 blocking). No scope added beyond the two pages and their tests.

## Issues Encountered

- `pwsh` is not installed here, so the two PowerShell cases skip in a plain `npm test`. They passed with a temporary `pwsh` wrapper around `mcr.microsoft.com/powershell:mariner-2.0-arm64` (12 of 12). The amd64 image crashed under emulation. I did not check that CI's runner has `pwsh`.
- The skip is not in `.planning/WINDOWS.md`: it depends on the machine, the cases were run, and that file is shared with parallel plans.
- The Linux checksum block was run on Alpine with the real arm64 archive, with `curl` and `cosign` stubbed. It was not run on a GNU distribution.
- The wrapper images (three cosign, one PowerShell, plus the two that did not work) were removed again.

- Release files came from `gh release download` (the `curl` route is blocked by a hook). Container images came from ghcr.io and mcr.microsoft.com. The signature-verified v0.0.2 binary was run, including `update --install` on a scratch copy.
- No served-site check (`make docs-verify`): plan 05-27 owns the container and port.

## Known Stubs

None.

## User Setup Required

None.

## Next Phase Readiness

- 05-10 and 05-12 add their pages as described above.
- 05-23 can cut the README's install and audit sections and retire `readme-install.test.mjs`.
- Three product findings are in `deferred-items.md`; another plan of this wave may create a file of the same name, which would need merging.
- `STATE.md`, `ROADMAP.md` and `REQUIREMENTS.md` were not touched. DOCS-08 is shared with later plans and is not finished by this one.

---
*Phase: 05-canonical-source-of-truth*
*Completed: 2026-12-29*

## Self-Check: PASSED

The created files exist, the plan's commits are ancestors of HEAD, and the coverage block classifies with no errors and no missing block.
