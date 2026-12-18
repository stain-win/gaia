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
