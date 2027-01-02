---
title: "consuming-gaia-secrets"
description: "The agent skill that wires a service into a running Gaia deployment, with the one-line command that installs it into a project."
---

# consuming-gaia-secrets

This skill lets a coding agent wire one service into a Gaia deployment without a person walking it through the steps. It does not deploy Gaia: start from a running, unlocked daemon, which the [Docker Compose](/deployment/docker-compose) and [systemd](/deployment/systemd) guides produce.

Version 1.0.1.

## Install

Run this from the root of the project the agent works in. It writes exactly `.claude/skills/consuming-gaia-secrets/SKILL.md`.

```sh
mkdir -p .claude/skills/consuming-gaia-secrets && curl -fsSL https://stain-win.github.io/skills/consuming-gaia-secrets/skill.md -o .claude/skills/consuming-gaia-secrets/SKILL.md
```

The file served at that address is the skill exactly as shipped, header included: [skill.md](/skills/consuming-gaia-secrets/skill.md). The file is named `skill.md` on the site and `SKILL.md` in your project, because that is the name Claude Code looks for.

## What it teaches

- Before you start: checking that a daemon is reachable and unlocked.
- Register the service: a policy that grants read and list on the service's own namespace and nothing else, then one command that issues the certificate, applies the policy and writes the bundle. A registered name is refused, so for a lost certificate or key it links the revoke-and-register steps and leaves revoking to the operator.
- Add the secret: importing a value from a file only the current user can read, and removing the file straight after.
- Mount the bundle: one command that writes a Compose file giving the service its own bundle read-only, running it as the user that registered it and setting the four environment variables that locate the daemon and the certificates. The deployment's `compose.yaml` is not edited.
- Connect: the links to the language skills for [Go](/skills/consuming-gaia-secrets-go), [Rust and Actix](/skills/consuming-gaia-secrets-rust-actix) and [Next.js](/skills/consuming-gaia-secrets-nextjs), short snippets for other frameworks, and the exact fix for each failure: a refused read, a locked daemon, and a certificate or key that is missing or cannot be read.
- Check it: `gaia doctor` for the new client, what to do for each failing check and which printed command not to run. That run does not look at the service's own files, so `gaia doctor --bundle <folder>` checks its certificate folder, including the mode of its key. Releases up to 0.0.2 do not have the option, and the skill says how to check the mode there.
- Common mistakes: the shortcuts that make a failure go away and break security, such as a passphrase on a command line, development mode, wider key permissions or switching off certificate verification.

The commands in the skill run unattended: none of them asks for a person or a passphrase.

## Changelog

### 1.0.1

The links point at the new address of this site.

### 1.0.0

First versioned release. An installed copy without a version line is older: run the install command again.
