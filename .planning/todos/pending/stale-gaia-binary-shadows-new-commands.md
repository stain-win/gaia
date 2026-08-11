---
created: 2026-08-11
source: Phase 01 UAT (test 1)
severity: major
area: distribution / docs
resolves_phase:
---

# A stale `gaia` on PATH silently shadows newly-shipped commands

## What happened

During Phase 01 UAT, `gaia --help` appeared to be missing the `dev` command.
Investigation showed the machine had an old binary installed at
`/usr/local/bin/gaia` (`v0.0.1-rc.8-4-gdf0d564-dirty`) that predates the phase.
That copy lacks `dev`, `doctor`, AND `config` — three of the surfaces this
milestone depends on. A fresh build from HEAD
(`v0.0.1-rc.16-48-gd53a1d7`) has all three.

Not a code defect. No Phase 01 gap was recorded.

## Why it matters to the milestone

The milestone's core value is: *an AI coding agent can wire Gaia into a new
project unattended, end to end.*

A human hit this and recovered in one step, because a human can suspect a stale
install. An agent cannot. An agent that runs `gaia doctor` on a machine with an
old binary on PATH gets "unknown command", concludes the feature does not exist,
and has no signal that the binary is the problem. It fails in exactly the way
this milestone exists to prevent — and fails *silently and confidently*, which is
the worst failure mode for unattended work.

This is the first observed instance of an agent-blocking failure that lives
outside the daemon's own code.

## Candidate mitigations (not yet decided)

- Quickstart/install docs lead with a version check and how to detect a shadowed
  binary (`which -a gaia`), before any other command.
- `gaia doctor` gains a self-identifying version/build line so its output is
  attributable to a specific binary — note doctor is exactly the command an agent
  cannot reach when the binary is stale, so this helps the *recovered* case only.
- Install/upgrade path that replaces rather than co-installs, or warns on
  multiple `gaia` binaries on PATH.
- The `consuming-gaia-secrets` skill (Phase 3, AGENT-04) instructs agents to
  verify `gaia --version` before concluding a command is unavailable.

## Suggested home

Phase 2 (docs site) or Phase 3 (quickstart + AGENT-04 skill rewrite). Decide when
those phases are planned; do not silently drop it.
