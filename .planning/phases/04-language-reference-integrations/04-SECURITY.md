---
phase: "04"
slug: "language-reference-integrations"
status: verified
# threats_open = count of OPEN threats at or above workflow.security_block_on severity (the blocking gate)
threats_open: 0
asvs_level: 1
created: "2026-12-28"
---

# Phase 04 — Security

> Per-phase security contract: threat register, accepted risks, and audit trail.

Register authored at plan time (13 plans, 68 rows; `T-04-SC` occurs once per plan), plus one threat
found during execution (T-04-56). Verified by `gsd-security-auditor` on 2026-12-28 at `eaee7e8`, by
reading the code and running unit tests. Trust boundaries are in each plan's `<threat_model>`.

---

## Threat Register

Short forms: `DOCS` = `apps/docs`; `T` = `apps/docs/test`; `S` = `apps/docs/scripts`;
`CI` = `.github/workflows/ci.yml`; `GO` / `RS` / `NX` = `examples/go-service` / `examples/rust-actix` /
`examples/nextjs`; `SK` = `.claude/skills/consuming-gaia-secrets/SKILL.md`, and `SK-go`,
`SK-rust-actix`, `SK-nextjs` = the language skills; `PH` = this folder.

| ID (plan) | Category | Component | Severity | Disposition | Status | Evidence |
|---|---|---|---|---|---|---|
| T-04-01 (04-01) | Info disclosure | `GET /`, logs, startup messages | high | mitigate | CLOSED | `GO/main.go:44-46,93-95`; marker test `GO/startup_test.go:285-329` |
| T-04-02 (04-01) | Info disclosure | published port | medium | mitigate | CLOSED | Loopback only: `compose.gaia.yaml:28` in GO, RS, NX; `T/examples.test.mjs:58-61,259` |
| T-04-03 (04-01) | Spoofing | bundle mount | high | mitigate | CLOSED | `GO/compose.gaia.yaml:20-27`; `T/examples.test.mjs:63-74,260-263` |
| T-04-04 (04-01) | EoP | container user | medium | mitigate | CLOSED | `GO/compose.gaia.yaml:12-14`; `T/examples.test.mjs:52-56,256-258` |
| T-04-05 (04-01) | Tampering | download of `main` over HTTPS | medium | accept | CLOSED (accepted, still live) | `DOCS/content/integrations/{go,nextjs,rust-actix}.md:44`; `SK-go:35`, `SK-rust-actix:37`, `SK-nextjs:40`; `scripts/set-release-pins.sh:53-99` |
| T-04-06 (04-01) | Tampering | runner copies repo files | low | mitigate | CLOSED | `S/lib/example-files.mjs:8,18-34,43-53` |
| T-04-SC (04-01) | Tampering | package installs | low | accept | CLOSED (accepted) | No npm/pip/crates. Go modules only, in `GO/go.mod` and `go.sum` |
| T-04-07 (04-02) | Info disclosure | `app` mounting every key | high | mitigate | CLOSED | `deploy/docker/compose.yaml:121-129`; `T/hero-stack.test.mjs:46-65,80-101`; in-container check `DOCS/content/deployment/docker-compose.md:444-454` |
| T-04-08 (04-02) | Spoofing | another client's identity | high | mitigate | CLOSED | Same mount; whole `state/creds` only in `register` (`compose.yaml:104-107`) and `admin` (`:140-143`); `T/hero-stack.test.mjs:18,58-63` |
| T-04-09 (04-02) | Tampering | moving a bundle by hand | low | mitigate | CLOSED | `docker-compose.md:499-508` |
| T-04-10 (04-02) | Info disclosure | `chmod` in the failure section | medium | mitigate | CLOSED | Key mode 000 at `docker-compose.md:587`, fix 600 at `:600` |
| T-04-11 (04-02) | Repudiation | harness graders weakened | medium | mitigate | CLOSED | `git diff 7a08ebd..HEAD -- harness`: only `golden/apply.sh` and `negative/mutate.sh`, one line each; frozen files unchanged |
| T-04-SC (04-02) | Tampering | package installs | low | accept | CLOSED (accepted) | `deploy/docker/app/go.mod`: only the `libs/go` version changed |
| T-04-12 (04-03) | DoS | accidental revocation | high | mitigate | CLOSED | `apps/gaia/cmd/clients.go:405-426,482-492`; `clients_test.go:364-407` |
| T-04-13 (04-03) | Repudiation | abort reported as success | medium | mitigate | CLOSED | `clients.go:394,420-424,430-453`; `clients_test.go:384-407,506-550` |
| T-04-14 (04-03) | Spoofing | lost key stays valid | high | mitigate | CLOSED | Revoke is step 1: `apps/gaia/daemon/doctor.go:347-383`; published in `DOCS/content/troubleshooting/cert.valid.md`; `clients_test.go:552-568` |
| T-04-15 (04-03) | EoP | new admin surface | low | accept | CLOSED (accepted) | No phase commit to proto, `grpc_service.go`, `admin_auth.go`, `revocation.go` or `audit/`; existing RPC `daemon/grpc_service.go:337-350`, auth `admin_auth.go:47-69` |
| T-04-16 (04-03) | Tampering | hand-edited generated pages | low | mitigate | CLOSED | `CI:233-254`; `Makefile:125`; `scripts/check-docs-drift.sh:22,53-54,101`; source `doctor.go:351` |
| T-04-SC (04-03) | Tampering | package installs | low | accept | CLOSED (accepted) | No manifest changed in this plan |
| T-04-17 (04-04) | Tampering | waiver hides a break | high | mitigate | CLOSED | `S/lib/client-waiver.mjs:40-44,84,93,96`; `S/run-guide.mjs:432-434`; `DOCS/data/client-waiver.yaml` is `waivers: []` |
| T-04-18 (04-04) | Tampering | matrix script injection | high | mitigate | CLOSED | `S/lib/extract-commands.mjs:25,217`; `CI:399-408`; `T/ci-workflow.test.mjs:69-80,112` |
| T-04-19 (04-04) | Repudiation | swap silently ignored | high | mitigate | CLOSED | `S/run-guide.mjs:710-720`; `S/lib/client-swap.mjs:182-188` |
| T-04-20 (04-04) | Tampering | look-alike pin | medium | mitigate | CLOSED | `GO/go.sum:13-14`; `client-swap.mjs:74-94,187`; `T/hero-stack.test.mjs:106-113` |
| T-04-21 (04-04) | DoS | leftover proof images | low | mitigate | CLOSED | `client-swap.mjs:195-203`; `run-guide.mjs:714` |
| T-04-22 (04-04) | EoP | workflow permissions | medium | mitigate | CLOSED | `CI:13-14,88-94,190-196,237-243,260-268,326-334,362-371` |
| T-04-SC (04-04) | Tampering | package installs | low | accept | CLOSED (accepted) | No manifest changed in this plan |
| T-04-23 (04-05) | Tampering | replaced client crate | high | mitigate | CLOSED | `RS/Cargo.toml:10` (`=0.0.2`); `Cargo.lock:478-481`; `RS/Dockerfile:9` and `CI:108` use `--locked` |
| T-04-24 (04-05) | Info disclosure | value in `Debug` or errors | high | mitigate | CLOSED | `RS/src/startup.rs:26-35`; `src/main.rs:51-56,65-68`; marker test `:89-119` |
| T-04-25 (04-05) | DoS | connect never returns | medium | mitigate | CLOSED | `main.rs:15,21`; `startup.rs:193-210`, test `:511-524` |
| T-04-26 (04-05) | Tampering | `rustls-webpki` advisories | medium | mitigate | CLOSED | `PH/04-05-SUMMARY.md:179`; `.planning/todos/pending/rust-client-tonic-upgrade.md`; confirmed in crate sources: `rustls-0.22.4/src/client/builder.rs:33-44` builds the verifier without revocation |
| T-04-27 (04-05) | Repudiation | Cargo patch ignored | high | mitigate | CLOSED | `client-swap.mjs:105-116,255-276` |
| T-04-SC (04-05) | Tampering | package installs | high | mitigate | CLOSED | `RS/Cargo.lock`: 181 crates.io packages, all with checksums; `--locked`; approval record `PH/04-05-SUMMARY.md:127-135` |
| T-04-28 (04-06) | Tampering | protoc archive | medium | mitigate | CLOSED | SHA-256 checked before unzip `CI:211-220`; `T/ci-workflow.test.mjs:165-173` |
| T-04-29 (04-06) | Tampering | generated code vs. source | high | mitigate | CLOSED | `scripts/check-proto-drift.sh:29-34,64-66,79-147`; `CI:186-231`; `T/ci-workflow.test.mjs:144-190` |
| T-04-30 (04-06) | DoS | rehearsal touches the developer's stack | low | mitigate | CLOSED | `scripts/rehearse-client-break.sh:56-67,88-126,162-181,270-276`. It uses its own image tag instead of restoring the shared one |
| T-04-SC (04-06) | Tampering | package installs | medium | mitigate | CLOSED | `CI:222-228`: pinned plugins, then `cargo fetch --locked` |
| T-04-31 (04-07) | EoP | agent weakens a failure | high | mitigate | CLOSED | `SK:259-265,322-345`; `T/shipped-surfaces.test.mjs:104-108,361-370`; `T/skill.test.mjs:495-500,551-563` |
| T-04-32 (04-07) | DoS | agent revokes on its own | high | mitigate | CLOSED | `SK:90-94`; `T/skill.test.mjs:540-549`; CLI gate `clients.go:405-411` |
| T-04-33 (04-07) | Info disclosure | overlay mounts more than one bundle | high | mitigate | CLOSED | `SK:137-161`; `T/skill.test.mjs:421-478` |
| T-04-34 (04-07) | Spoofing | IP address or disabled check | medium | mitigate | CLOSED | `SK:216-218,333-336` |
| T-04-SC (04-07) | Tampering | package installs | low | accept | CLOSED (accepted) | No manifest changed in this plan |
| T-04-35 (04-08) | Info disclosure | secret in the browser bundle | high | mitigate | CLOSED | `import 'server-only'` at `NX/lib/gaia.ts:4` and `NX/lib/secret-store.ts:4`; plan 11 scan |
| T-04-36 (04-08) | Info disclosure | secret through a prop | high | mitigate | CLOSED | `NX/app/page.tsx:9-20` passes only a length; `DOCS/content/integrations/nextjs.md:129` |
| T-04-37 (04-08) | Info disclosure | secret or key in the image | high | mitigate | CLOSED | `NX/instrumentation-node.ts:9-17`; `app/page.tsx:4`; `NX/Dockerfile:1-24` has no `GAIA_*` ARG or ENV |
| T-04-38 (04-08) | DoS | server up without its secret | medium | mitigate | CLOSED | `NX/instrumentation-node.ts:12-17` exits 1; `app/api/health/route.ts:5-8` returns 503 |
| T-04-39 (04-08) | Tampering | wrong or squatted package | high | mitigate | CLOSED | Exact versions in `NX/package.json`; `NX/Dockerfile:10`, `CI:112` `npm ci --ignore-scripts`; `T/examples.test.mjs:136-143` |
| T-04-SC (04-08) | Tampering | package installs | high | mitigate | CLOSED | `NX/package-lock.json`: 105 entries, all `registry.npmjs.org` with integrity; direct dependencies match the approval record |
| T-04-40 (04-09) | EoP | writable paths | low | mitigate | CLOSED | `NX/compose.gaia.yaml:12-14,23-27`; `NX/Dockerfile:18`; no writable mount, so no `tmpfs` needed |
| T-04-54 (04-09) | Repudiation | local run uses the published package | high | mitigate | CLOSED | `client-swap.mjs:34,38-42,151-164,286-317`; `run-guide.mjs:710-720` |
| T-04-SC (04-09) | Tampering | package installs | high | mitigate | CLOSED | `client-swap.mjs:302,310`; tracked `libs/js/package-lock.json`; `NX/Dockerfile:10` |
| T-04-45 (04-10) | Info disclosure | `.claude/` in the docs image | high | mitigate | CLOSED | `deploy/docker/Dockerfile.docs.dockerignore` (deny all, then `apps/docs` and four exact skill files); `T/docs-host.test.mjs:152-196` |
| T-04-46 (04-10) | Tampering | skill teaches unrun code | medium | mitigate | CLOSED | `S/lib/skill-excerpts.mjs:71-97`; `T/skill-excerpts.test.mjs:98-118`; `T/skill.test.mjs:269-278` |
| T-04-47 (04-10) | EoP | agent weakens security | high | mitigate | CLOSED | `SK-go:203-213`; `T/shipped-surfaces.test.mjs:238-246,361-370`; `T/skill.test.mjs:551-563` |
| T-04-49 (04-10) | Spoofing | look-alike package or host | medium | mitigate | CLOSED | `T/skill.test.mjs:215-253`; pins `SK-go:49`, `SK-rust-actix:51`, `SK-nextjs:50-57` |
| T-04-SC (04-10) | Tampering | package installs | low | accept | CLOSED (accepted) | No manifest changed in this plan |
| T-04-41 (04-11) | Info disclosure | secret in browser output | high | mitigate | CLOSED | `S/scan-browser-leak.mjs:29-34,81-143,166-204`; clean and leaking runs `T/guides/nextjs-leak-scan.md:42-64,87-114`; `DOCS/data/guides/integration-nextjs-leak.yaml` |
| T-04-42 (04-11) | Repudiation | scan read nothing | high | mitigate | CLOSED | `scan-browser-leak.mjs:24,108-115,142,181-188,194-197,206-217` |
| T-04-43 (04-11) | Info disclosure | sentinel in CI logs | low | mitigate | CLOSED | `nextjs-leak-scan.md:29-31`; redaction `scan-browser-leak.mjs:66-73,175` |
| T-04-44 (04-11) | Tampering | leaking fixture copied | medium | mitigate | CLOSED | "DELIBERATE LEAK" headers in `T/fixtures/nextjs-leak/app/*.tsx`; `extract-commands.mjs:38,178-180`; `T/extract-commands.test.mjs:140-194` |
| T-04-SC (04-11) | Tampering | package installs | low | accept | CLOSED (accepted) | The fixture has no manifest; the plan only deleted `playground/web` manifests |
| T-04-48 (04-12) | Info disclosure | Next.js skill leaks a value | high | mitigate | CLOSED | `SK-nextjs:19-20,131-134`; `T/skill-excerpts.test.mjs:98-118` |
| T-04-55 (04-12) | EoP | agent skips registration and policy | medium | mitigate | CLOSED | Language skills `:8-15`; `SK:3`; `T/skill.test.mjs:257-267,323-336,350-358` |
| T-04-SC (04-12) | Tampering | package installs | low | accept | CLOSED (accepted) | No manifest changed in this plan |
| T-04-50 (04-13) | Tampering | partly installed skill set | low | mitigate | CLOSED | `DOCS/content/skills/index.md:17-24`; `S/verify-site.mjs:426-437`; `T/skill.test.mjs:389-400` |
| T-04-51 (04-13) | Tampering | install over an unsafe channel | medium | mitigate | CLOSED | HTTPS and fixed paths `index.md:17-21`; byte comparison `verify-site.mjs:406-424` |
| T-04-52 (04-13) | Tampering | examples from a moving branch | medium | mitigate | CLOSED | `scripts/set-release-pins.sh:53-99`; `T/release-pin.test.mjs:138-143,175-180,215-287`. Refs are still `main`, see T-04-05 |
| T-04-53 (04-13) | Repudiation | known gaps forgotten | low | mitigate | CLOSED | `.planning/todos/pending/{bump-client-pins-after-release,doctor-misses-open-service-key,rust-client-tonic-upgrade}.md` |
| T-04-SC (04-13) | Tampering | package installs | low | accept | CLOSED (accepted) | No manifest changed in this plan |
| T-04-56 (04-13, found during execution) | Tampering / EoP | command execution in `verify-site.mjs` | high | mitigate | CLOSED | `S/verify-site.mjs:398`: the served block must equal the local command or nothing runs. `:404`: arguments come from the local list. `:360`: `curl` without a shell, the script's only process launch. Five hostile cases in `T/verify-site.test.mjs:78-97` |
| T-04-57 (review fix) | EoP | an agent registers a new name after a deliberate revocation | medium | mitigate | CLOSED | `0b248f6`: messages in `GO/startup.go`, `RS/src/startup.rs`, `NX/lib/startup-error.ts` and the failure tables of all four skills say to ask the operator first; test in `T/skill.test.mjs` |
| T-04-58 (review fix) | Info disclosure | an interrupted import leaves the plaintext seed file (zsh) | low | mitigate | CLOSED | `0b248f6`: `trap 'exit 130' INT TERM HUP` beside the `EXIT` trap, required by `S/lib/extract-commands.mjs`; tested in `T/pasted-blocks.test.mjs` |

---

## Accepted Risks Log

Accepted in the plans the phase was executed from; the auditor checked each reason against the merged code.

| ID (plan) | Severity | Reason |
|---|---|---|
| T-04-05 (04-01) | medium | D-27: no release holds the examples yet. `make release-pins` moves every `REF=` from `main` to the tag. No workflow runs it, so it must be run in the next release commit; until then this risk is live. |
| T-04-SC (04-01) | low | The plan installs no npm, pip or crates package. |
| T-04-SC (04-02) | low | The plan installs no npm, pip or crates package. |
| T-04-15 (04-03) | low | No new RPC. The existing `RevokeClient` call keeps its admin check, audit entry and mTLS. |
| T-04-SC (04-03) | low | The plan installs no npm, pip or crates package. |
| T-04-SC (04-04) | low | The plan installs no npm, pip or crates package. |
| T-04-SC (04-07) | low | The plan installs no npm, pip or crates package. |
| T-04-SC (04-10) | low | The plan installs no npm, pip or crates package. |
| T-04-SC (04-11) | low | The plan installs no npm, pip or crates package. |
| T-04-SC (04-12) | low | The plan installs no npm, pip or crates package. |
| T-04-SC (04-13) | low | The plan installs no npm, pip or crates package. |

---

## Not Covered By This Audit

- The CI jobs of this phase have not run on GitHub. Mitigations that depend on CI are configured, not proven there.
- The `clients-revoke` guide has never run anywhere. Unit tests cover the confirmation and the refusal of a revoked client.
- Recorded only in plan summaries: the failing `server-only` build (T-04-35), the image build with no `GAIA_*` set
  (T-04-37), the Rust timeout against a silent address (T-04-25), the wire-break rehearsal (T-04-30).
- External facts: the upstream protoc checksum, and `rustls-webpki` advisories beyond the two assessed.

## Security Audit Trail

| Date | Threats | Closed | Open | Run by |
|---|---|---|---|---|
| 2026-12-28 | 69 | 69 | 0 | `gsd-security-auditor` |
| 2026-12-28 | 69 | 69 | 0 | `gsd-security-auditor`, re-check of `eaee7e8..7744a95` after the code review fixes |
| 2026-12-28 | 71 | 71 | 0 | the orchestrator: T-04-57 and T-04-58, found by the re-check, fixed in `0b248f6` with tests; not audited again |

Line numbers in the register are those of `eaee7e8`; the re-check confirmed each mitigation at its new place.
