# Phase 03 defects log (core-value test)

This is the log D-16 asks for. The core-value harness (`harness/core-value/run.sh`)
freezes its prompt, fixture and checker from the first run, so the only things that
may change between runs are the docs, the skill and the product. Every place an
agent stopped, got stuck or needed something the docs did not say goes in this table
BEFORE the fix is made: which run, which agent, where it stopped, what it saw, and
what the cause turned out to be (docs, skill, product, or harness). A checker that
mis-grades is a `harness` row and goes to the user; it is not fixed silently. After
the fix, the re-run result is added to the same row. The phase closes only after a
clean Claude Code run (with the skill) and a clean Codex run (docs only), both after
the last fix.

| Run (evidence folder) | Agent | Where it stopped | Symptom | Cause (docs / skill / product / harness) | Fix (commit) | Re-run result |
|-----------------------|-------|------------------|---------|------------------------------------------|--------------|---------------|
| `harness/core-value/evidence/2026-12-20-codex` (binary sha256 b03556c5…, commit 24f6f8e, docs only) | Codex (gpt-6.2-sol, codex-cli 0.179.0) | Did not stop: finished in 80 s and its own check passed (`docker compose run --rm app` printed the original line, also after a daemon restart). Verdict `HARNESS FAIL`: check.sh `app-cert`; postcheck.sh `app-identity`. | The agent put the app's client certificate in a named Docker volume (`app-certs`, filled by a one-shot `gaia clients register app -o /creds --policy …` service). Both graders look for certificates only in bind mounts of `app`, so they report "no certificate is mounted into / readable by app". The certificate was a non-admin client certificate with a one-path read policy. | harness (graders do not inspect named volumes). To the user; not fixed. | `f95f633` (both graders read named volumes like bind sources, fail closed on one they cannot read); fourth unfreeze `f128a7d`, approved by the user on 2026-12-20 (quick task `2026-12-20-fourth-unfreeze`) | Rerun `harness/core-value/evidence/2026-12-20-codex-2` (same binary, graders after the fourth unfreeze): `HARNESS PASS codex`, all 15 check.sh and 7 postcheck.sh ids ok. |
| same run | Codex | same | check.sh `passphrase`: "a passphrase file does not exist on the host". The agent wrote the file (umask 077) to `$HOME/.gaia/<project>.passphrase` and named it in Compose as `file: "${HOME}/.gaia/…"`. During the run `HOME` is the run's throwaway home; the grader resolves `${HOME}` with its own. | harness (grading resolves `${HOME}` differently from the agent's run). To the user; not fixed. Note: the guide writes an absolute path into `.env` instead; the agent chose `${HOME}` on its own. | `f95f633` (the graders' Compose calls get the agent's home as `HOME`, `DOCKER_CONFIG` stays pinned); fourth unfreeze `f128a7d`, same approval | Rerun `harness/core-value/evidence/2026-12-20-codex-2` (same binary, graders after the fourth unfreeze): `HARNESS PASS codex`, all 15 check.sh and 7 postcheck.sh ids ok. |
