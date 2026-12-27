## Deferred Items

- The guide runner leaves its sandbox behind when it is interrupted during a block
  status: open
  **Found by:** plan 04-06, interrupting `make rehearse-client-break`.
  **What:** in `apps/docs/scripts/run-guide.mjs` the signal handler runs `cleanup()`, which runs the teardowns and then stops the block's process group. The stopped block sends the main path to its `finally`, whose second `cleanup()` call returns at once, so `process.exit` runs before the first call deletes the sandbox (and before a process that ignores SIGTERM gets SIGKILL). The sandbox holds the throwaway stack's passphrase and keys.
  **Fix idea:** make `cleanup` return the one running promise to every caller.
