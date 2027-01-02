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
  -o .claude/skills/consuming-gaia-secrets/SKILL.md https://stain-win.github.io/skills/consuming-gaia-secrets/skill.md \
  -o .claude/skills/consuming-gaia-secrets-go/SKILL.md https://stain-win.github.io/skills/consuming-gaia-secrets-go/skill.md \
  -o .claude/skills/consuming-gaia-secrets-rust-actix/SKILL.md https://stain-win.github.io/skills/consuming-gaia-secrets-rust-actix/skill.md \
  -o .claude/skills/consuming-gaia-secrets-nextjs/SKILL.md https://stain-win.github.io/skills/consuming-gaia-secrets-nextjs/skill.md
```

It writes `.claude/skills/<name>/SKILL.md` for each of the four skills below, creating the folders and replacing an older copy. If a download fails, the command stops there with a non-zero exit: the skills before that one are written and the ones after it are not, so run it again.

For a service in another language, the base skill alone is enough. Its page, [consuming-gaia-secrets](/skills/consuming-gaia-secrets), has the command that installs only that one.

## Check installed versions

Run this from the root of the project the agent works in. It prints one line for each of the four skills, with the version of the installed copy and the version published here. `missing` means that the skill is not installed in this project. The command changes no file, and it exits non-zero if a download fails. Each address serves the latest version of its skill only.

```sh
(failed=0
version() {
  awk '{ sub(/\r$/, "") }
    NR == 1 && $0 != "---" || NR > 1 && $0 == "---" { exit }
    /^  version: "[0-9]+\.[0-9]+\.[0-9]+"$/ { gsub(/[^0-9.]/, ""); print; exit }'
}
for name in consuming-gaia-secrets consuming-gaia-secrets-go consuming-gaia-secrets-rust-actix consuming-gaia-secrets-nextjs; do
  file=.claude/skills/$name/SKILL.md installed=missing published=
  if [ -f "$file" ]; then installed=$(version < "$file"); fi
  if copy=$(curl -fsSL https://stain-win.github.io/skills/$name/skill.md); then published=$(printf '%s\n' "$copy" | version); fi
  [ "$published" ] || failed=1
  echo "$name installed=${installed:-none} published=${published:-unknown}"
done
exit "$failed")
```

`none` means the copy predates versions. Run the install command again for each line where the two values differ.

## The skills

- [consuming-gaia-secrets](/skills/consuming-gaia-secrets): wires one service into a Docker Compose deployment of Gaia that is already running. It registers a client, gives it a policy, adds a secret, mounts its certificate bundle and links the language skills. Version 1.0.1.
- [consuming-gaia-secrets-go](/skills/consuming-gaia-secrets-go): builds a Go service from the reference example, starts it, checks that it read its secret and names the fix when it did not. Version 1.0.1. Needs consuming-gaia-secrets 1.0.0 or later.
- [consuming-gaia-secrets-rust-actix](/skills/consuming-gaia-secrets-rust-actix): builds a Rust and Actix service from the reference example, starts it, checks that it read its secret and names the fix when it did not. Version 1.0.1. Needs consuming-gaia-secrets 1.0.0 or later.
- [consuming-gaia-secrets-nextjs](/skills/consuming-gaia-secrets-nextjs): builds a Next.js app from the reference example, keeps the secret on the server, checks that the app read it and names the fix when it did not. Version 1.0.1. Needs consuming-gaia-secrets 1.0.0 or later.
