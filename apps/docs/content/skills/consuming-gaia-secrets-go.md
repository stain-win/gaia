---
title: "consuming-gaia-secrets-go"
description: "The agent skill that builds a Go service which reads its secret from Gaia over mTLS, with the one-line command that installs it into a project."
---

# consuming-gaia-secrets-go

This skill lets a coding agent build a Go service that reads one secret from Gaia over mTLS. It starts where [consuming-gaia-secrets](/skills/consuming-gaia-secrets) ends: the client is registered and its certificate bundle is mounted by a Compose file. Install that skill too.

Version 1.0.1. Needs consuming-gaia-secrets 1.0.0 or later.

## Install

Run this from the root of the project the agent works in. It writes exactly `.claude/skills/consuming-gaia-secrets-go/SKILL.md`.

```sh
mkdir -p .claude/skills/consuming-gaia-secrets-go && curl -fsSL https://stain-win.github.io/skills/consuming-gaia-secrets-go/skill.md -o .claude/skills/consuming-gaia-secrets-go/SKILL.md
```

The file served at that address is the skill exactly as shipped, header included: [skill.md](/skills/consuming-gaia-secrets-go/skill.md).

## What it teaches

- Get the code: copying the reference service of the [Go integration](/integrations/go) into the folder that the base skill's Compose file builds.
- Connect: the exact version of the published client, and the code that connects, reads the secret once and checks the certificate bundle first.
- Build and start: the two Compose files together, waiting until the service is healthy.
- Check it: calling the service from inside its container, which answers with the length of the secret and never the value.
- When it does not start: what a locked daemon looks like and how to recover, and the fix for each other message the service prints.
- Make it your own service: what to keep and what to rename.

## Changelog

### 1.0.1

The links point at the new address of this site.

### 1.0.0

First versioned release. An installed copy without a version line is older: run the install command again.
