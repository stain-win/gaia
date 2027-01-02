---
title: "consuming-gaia-secrets-nextjs"
description: "The agent skill that builds a Next.js app which reads its secret from Gaia over mTLS and keeps it on the server, with the one-line command that installs it into a project."
---

# consuming-gaia-secrets-nextjs

This skill lets a coding agent build a Next.js app that reads one secret from Gaia over mTLS and keeps it on the server. It starts where [consuming-gaia-secrets](/skills/consuming-gaia-secrets) ends: the client is registered and its certificate bundle is mounted by a Compose file. Install that skill too.

Version 1.0.1. Needs consuming-gaia-secrets 1.0.0 or later.

## Install

Run this from the root of the project the agent works in. It writes exactly `.claude/skills/consuming-gaia-secrets-nextjs/SKILL.md`.

```sh
mkdir -p .claude/skills/consuming-gaia-secrets-nextjs && curl -fsSL https://stain-win.github.io/skills/consuming-gaia-secrets-nextjs/skill.md -o .claude/skills/consuming-gaia-secrets-nextjs/SKILL.md
```

The file served at that address is the skill exactly as shipped, header included: [skill.md](/skills/consuming-gaia-secrets-nextjs/skill.md).

## What it teaches

- Get the code: copying the reference app of the [Next.js integration](/integrations/nextjs) into the folder that the base skill's Compose file builds.
- Connect: the exact version of the published client, the two `next.config.mjs` settings, the startup hook that ends the process on a failure, where the value is kept, and why it must never reach a client component.
- Build and start: the two Compose files together, waiting until the app is healthy.
- Check it: asking the app from inside its container for the page and the health route, which show the length of the secret and never the value.
- When it does not start: what a locked daemon looks like and how to recover, and the fix for each other message the app prints.
- Make it your own app: what to keep and what to rename.

## Changelog

### 1.0.1

The links point at the new address of this site.

### 1.0.0

First versioned release. An installed copy without a version line is older: run the install command again.
