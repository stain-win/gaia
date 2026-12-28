# Phase 5: Canonical Source of Truth - Discussion Log

> **Audit trail only.** Do not use as input to planning, research, or execution agents.
> Decisions are captured in CONTEXT.md — this log preserves the alternatives considered.

**Date:** 2026-12-28
**Phase:** 05-canonical-source-of-truth
**Areas discussed:** Todos, README cutover, Journal mining and deletion, Error table and search, Skill versioning, Service key check, Client API reference

---

## Todos

| Option | Description | Selected |
|--------|-------------|----------|
| Phase 4 small follow-ups (Recommended) | Revoked-client case on `cert.valid`, leftover sandbox, Rust formatting | ✓ |
| Doctor misses open service key | New behaviour in `gaia doctor` or the client libraries | ✓ |
| Client proof examines rebuilt image | CI proof reads a fresh build, not the image that ran | ✓ |
| Rust client tonic upgrade | Dependency work, unrelated to docs | ✓ |

**User's choice:** All four.
**Notes:** The question said only the first clearly fits the phase's scope. Three already-fixed todos and `bump-client-pins-after-release` were listed as reviewed, not offered.

---

## README cutover

### What do the pointers link to while docs.gaia.dev does not resolve?

| Option | Description | Selected |
|--------|-------------|----------|
| Host first, then cut over (Recommended) | README reduction is last and waits for a live host | ✓ |
| Cut over now, link to the repo too | Links to the host and to page sources on GitHub | |
| Cut over now, docs host only | Dead links until the host is up | |

### Which README topics become their own pages?

| Option | Description | Selected |
|--------|-------------|----------|
| Install and verify (Recommended) | Per-platform downloads, verification, building, updating | ✓ |
| Using the TUI (Recommended) | Launching, screens and keys | ✓ |
| Audit logging (Recommended) | Backends, what is recorded and redacted | ✓ |
| Working with secrets (Recommended) | Policies, import and export, `gaia exec` | ✓ |

### Which other documentation files are included?

| Option | Description | Selected |
|--------|-------------|----------|
| apps/gaia/README.md and libs/js/QUICKSTART.md (Recommended) | Repeat the root and JS READMEs | ✓ |
| deploy/docker and deploy/ansible READMEs (Recommended) | Overlap the deployment guides | ✓ |
| documentation/ folder (Recommended) | A second documentation folder | ✓ |
| Contributor READMEs | `libs/rust/proto`, `examples`, `harness/core-value`; Claude suggested leaving them alone | ✓ |

### How much stays in a README?

| Option | Description | Selected |
|--------|-------------|----------|
| Short intro plus links (Recommended) | No API or usage code | ✓ |
| Intro, links and one short example | One CI-checked snippet per library | |
| Links only | Title, one sentence, the docs link | |

---

## Journal mining and deletion

### Safety net before deleting the untracked folder

| Option | Description | Selected |
|--------|-------------|----------|
| Archive outside the repo (Recommended) | One dated, verified archive; nothing committed | ✓ |
| Commit once, then delete | Makes all 100 notes public for good | |
| No backup | The list of what was kept is the only record | |

### How is "still true" decided?

| Option | Description | Selected |
|--------|-------------|----------|
| Checked against code, with a ledger (Recommended) | One line per file, user review before deletion | ✓ |
| Checked against code, no ledger | Only the resulting pages are reviewed | |
| Mine a shortlist only | About 15 guide-like files | |

### Where does maintainer material live?

| Option | Description | Selected |
|--------|-------------|----------|
| A Contributing section on the site (Recommended) | `/contributing`, last in the sidebar, own `llms.txt` group | ✓ |
| CONTRIBUTING.md in the repo | One maintainer file in the root | |
| Both, split by reader | Building on the site, releasing in the repo | |

### What happens to CLAUDE.md?

| Option | Description | Selected |
|--------|-------------|----------|
| Trim to agent instructions (Recommended) | Remove product docs and the finished plan | ✓ |
| Fix wrong lines only | Keep the structure | |
| Leave it out of this phase | Treat it as configuration | |

---

## Error table and search

### Which messages get a row?

| Option | Description | Selected |
|--------|-------------|----------|
| Everything a user can meet (Recommended) | Doctor, daemon, CLI and client libraries | ✓ |
| Daemon, CLI and doctor only | Client failures stay in the guides | |
| Only errors seen in practice | Failures the guides and harness hit | |

### How does the table stay in step?

| Option | Description | Selected |
|--------|-------------|----------|
| Hand-written, checked in CI (Recommended) | One data file, checked in both directions | ✓ |
| Generated from Go code | Text beside each Go error | |
| Hand-written only | Kept up by review | |

### May the Content-Security-Policy change for search?

| Option | Description | Selected |
|--------|-------------|----------|
| Allow it if needed (Recommended) | Only `'wasm-unsafe-eval'`, only if required, checked in CI | ✓ |
| Keep the policy as it is | Search must work without it | |

### Where does a pasted error lead?

| Option | Description | Selected |
|--------|-------------|----------|
| Straight to the error's own entry (Recommended) | Anchor per error, troubleshooting first, CI test | ✓ |
| To the troubleshooting page | The reader finds the row | |
| Plain ranking | No preference | |

---

## Skill versioning

### How are the four skills versioned?

| Option | Description | Selected |
|--------|-------------|----------|
| Each skill has its own version (Recommended) | Semantic version per skill, from 1.0.0 | ✓ |
| One version for the set | All four share a number | |
| Follow the Gaia release version | No extra number | |

### What triggers the CI check?

| Option | Description | Selected |
|--------|-------------|----------|
| Any change needs a bump, interface needs major (Recommended) | Compared with the base branch | ✓ |
| Only interface changes need a bump | Wording fixes merge freely | |
| Any change needs a bump, author picks the size | CI checks only that it went up | |

### How does a project learn its copy is old?

| Option | Description | Selected |
|--------|-------------|----------|
| Published versions plus a check command (Recommended) | Listed on the page and in `llms.txt` | ✓ |
| The skill checks itself first | A network request on every use | |
| Version in the file only | Compared by eye | |

### What happens to an old major version?

| Option | Description | Selected |
|--------|-------------|----------|
| Latest only, with a changelog (Recommended) | Old text stays in git history | ✓ |
| Keep old majors at their own URL | Permanent extra URLs | |

---

## Service key check (folded todo)

| Option | Description | Selected |
|--------|-------------|----------|
| gaia doctor checks a bundle folder (Recommended) | Runs `cert.valid` and `cert.permissions` on a service's folder | ✓ |
| Client libraries warn | A startup warning in all three | |
| Both | Best coverage, most work | |

---

## Client API reference

| Option | Description | Selected |
|--------|-------------|----------|
| A page per library on the site (Recommended) | Checked in CI against the public methods | ✓ |
| Link to pkg.go.dev and docs.rs | Third-party hosts; nothing for JS | |
| Extend the integration guides | Mixes reference into guides | |

---

## Claude's Discretion

No question was answered "you decide". Points not raised with the user are listed under "Claude's Discretion" and "Open questions for research" in CONTEXT.md.

## Deferred Ideas

None raised by the user.
