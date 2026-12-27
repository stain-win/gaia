# Phase 4: Language Reference Integrations - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-27
**Phase:** 4-Language Reference Integrations
**Areas discussed:** Client source and CI, App shape and failures, Next.js and playground, Skills per integration

The user chose all four offered areas, picked the recommended option on every question, and gave no free-text notes.

---

## Client source and CI

### Where should the reference projects get the Gaia client library from?

| Option | Description | Selected |
|--------|-------------|----------|
| Published, CI swaps in libs/ | Manifests pin the released package; CI builds as committed and again with only the client dependency swapped for libs/ | ✓ |
| Published packages only | Simplest, but a break in libs/ or a .proto file only shows after a release | |
| Repo libs/ by relative path | Catches breaks at once, but a copied folder doesn't build outside the repo | |

### Where should the projects live?

| Option | Description | Selected |
|--------|-------------|----------|
| examples/<name>/ | Existing folder where people look for copyable code | ✓ |
| deploy/docker/ beside the hero | Near the hero, but deploy/ is about running Gaia | |
| New integrations/ folder | Clean separation, one more top-level folder | |

### How does each project get a running daemon?

| Option | Description | Selected |
|--------|-------------|----------|
| Plug into the hero stack | One deployment to maintain; matches wiring a service into an existing Gaia | ✓ |
| Own compose file per example | Self-contained, but setup copied three more times | |
| Local binary, no Docker | Lightest, but skips container cert mounting | |

### When should CI re-verify?

| Option | Description | Selected |
|--------|-------------|----------|
| Every push and PR | No path filter that can miss a file | ✓ |
| Only on relevant paths | Saves CI time, but a missed path lets a stale example ship | |
| Every push plus a weekly run | Also catches breakage from outside the repo | |

---

## App shape and failures

### What kind of program should the Go and Rust/Actix references be?

| Option | Description | Selected |
|--------|-------------|----------|
| Small HTTP service | Long-running, health endpoint, one route that uses the secret without returning it | ✓ |
| One-shot program | Very small, but nearly duplicates the hero sample app | |
| HTTP service with a real database | Most realistic, but adds an unrelated dependency | |

### When should the services fetch their secret?

| Option | Description | Selected |
|--------|-------------|----------|
| At startup, keep in memory | Requests don't depend on Gaia; a changed secret needs a restart | ✓ |
| On every request | Always current, but every request depends on the daemon | |
| Startup plus periodic refresh | No restart needed, more code per language | |

### What should happen if the daemon is locked or a certificate is missing or unreadable?

| Option | Description | Selected |
|--------|-------------|----------|
| Exit with a clear message | Non-zero exit naming cause, fix and docs URL | ✓ |
| Retry locked, exit on certs | Kinder at boot, more code per language | |
| Start but report unhealthy | Fits readiness probes, easier to miss | |

### How should failure states be documented and proven?

| Option | Description | Selected |
|--------|-------------|----------|
| Guide section, run in CI | CI causes each failure, checks the message, applies the fix, checks recovery | ✓ |
| Guide section, not executed | Cheaper, but error text can drift | |
| One shared failure page | Less repetition, but the reader leaves the guide | |

---

## Next.js and playground

### How should the hardened Next.js reference come about?

| Option | Description | Selected |
|--------|-------------|----------|
| New examples/nextjs, remove playground | One Next.js example, no insecure one to copy | ✓ |
| New examples/nextjs, keep playground | Keeps the visual demo, two apps to maintain | |
| Harden playground/web in place | Most literal reading; lives outside examples/ | |

### Should Next.js also fetch at startup and exit on failure?

| Option | Description | Selected |
|--------|-------------|----------|
| Yes, via instrumentation.ts | All three references behave the same; build never needs Gaia | ✓ |
| Lazily, on first server use | Familiar pattern, but a locked daemon shows only on the first visit | |
| Show both patterns | Covers more apps, but the reader must choose | |

### How should we prove the secret never reaches the browser?

| Option | Description | Selected |
|--------|-------------|----------|
| server-only guard plus CI scan | Build-time guard, scan for a unique value, deliberate leak must be caught | ✓ |
| CI scan only | No build-time guard or leak check | |
| server-only guard only | Misses a server component passing the value as a prop | |

### What should the app show on screen?

| Option | Description | Selected |
|--------|-------------|----------|
| One plain page plus a health route | Server component confirms the load, length at most; no styling dependencies | ✓ |
| API routes only | Skips server components, where leaks are likeliest | |
| Styled page from the playground | Nicer demo, more unrelated code | |

---

## Skills per integration

### How should the skills be split?

| Option | Description | Selected |
|--------|-------------|----------|
| Three thin language skills | Stack-specific content only; shared steps stay in consuming-gaia-secrets | ✓ |
| Three self-sufficient skills | One to load, but shared steps exist in four places | |
| One skill with language files | One install, looser reading of AGENT-05 | |

### What covers the Docker Compose/systemd hero?

| Option | Description | Selected |
|--------|-------------|----------|
| consuming-gaia-secrets counts | Keeps Phase 3 D-20 | ✓ |
| Add a deploying-gaia skill | Reverses Phase 3 D-20 | |

### How should an agent end up with the base and language skills?

| Option | Description | Selected |
|--------|-------------|----------|
| One install command for all | One copy-exact command; language skills also link to the base | ✓ |
| One command per language | Three commands to publish and test | |
| Separate installs | Easy for an unattended agent to miss the base | |

### How should we check that the skills work?

| Option | Description | Selected |
|--------|-------------|----------|
| CI runs blocks, one agent run each | CI runs blocks and matches code to examples/; one hand-started Claude Code run per language at verification | ✓ |
| CI only | Triggering judged by reading the description | |
| Full Phase 3 protocol | Six frozen-harness runs with two agents | |

---

## Claude's Discretion

No question was answered with "you decide". Items never raised with the user are listed under "Claude's Discretion" and "Open questions for research" in CONTEXT.md.

Written without a direct question:
- D-21 (skills and guides at permanent published URLs) is carried from Phases 2 and 3.
- The hero guide's part of D-10 follows from success criterion 4, which covers all four integrations.
- The three matched todos were not offered for folding, because earlier records show them as already handled.

## Deferred Ideas

- Weekly scheduled re-verification
- Secret refresh without a restart
- Full Phase 3 agent protocol per language
- A deploying-gaia skill
