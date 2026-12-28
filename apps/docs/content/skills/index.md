---
title: "Agent skills"
description: "Claude Code skills that the Gaia docs ship, and how to install them into a project."
---

# Agent skills

A Claude Code skill is a markdown file with a short header that tells an agent when to use it and then teaches it a task. An agent that finds one in `.claude/skills/<name>/SKILL.md` loads it when the task matches, so it can do the task without a person explaining the steps first.

`consuming-gaia-secrets` does the steps that every language shares. A language skill adds the code, the build and the failure output of one stack, and starts where the base skill ends, so install both. Every page that mentions a skill links the same raw file.

## Install all four

Run this from the root of the project the agent works in:

```sh
curl -fsSL --fail-early --create-dirs \
  -o .claude/skills/consuming-gaia-secrets/SKILL.md https://docs.gaia.dev/skills/consuming-gaia-secrets/skill.md \
  -o .claude/skills/consuming-gaia-secrets-go/SKILL.md https://docs.gaia.dev/skills/consuming-gaia-secrets-go/skill.md \
  -o .claude/skills/consuming-gaia-secrets-rust-actix/SKILL.md https://docs.gaia.dev/skills/consuming-gaia-secrets-rust-actix/skill.md \
  -o .claude/skills/consuming-gaia-secrets-nextjs/SKILL.md https://docs.gaia.dev/skills/consuming-gaia-secrets-nextjs/skill.md
```

It writes `.claude/skills/<name>/SKILL.md` for each of the four skills below, creating the folders and replacing an older copy. If a download fails, the command stops there with a non-zero exit: the skills before that one are written and the ones after it are not, so run it again.

For a service in another language, the base skill alone is enough. Its page, [consuming-gaia-secrets](/skills/consuming-gaia-secrets), has the command that installs only that one.

## The skills

- [consuming-gaia-secrets](/skills/consuming-gaia-secrets): wires one service into a Docker Compose deployment of Gaia that is already running. It registers a client, gives it a policy, adds a secret, mounts its certificate bundle and links the language skills.
- [consuming-gaia-secrets-go](/skills/consuming-gaia-secrets-go): builds a Go service from the reference example, starts it, checks that it read its secret and names the fix when it did not.
- [consuming-gaia-secrets-rust-actix](/skills/consuming-gaia-secrets-rust-actix): builds a Rust and Actix service from the reference example, starts it, checks that it read its secret and names the fix when it did not.
- [consuming-gaia-secrets-nextjs](/skills/consuming-gaia-secrets-nextjs): builds a Next.js app from the reference example, keeps the secret on the server, checks that the app read it and names the fix when it did not.
