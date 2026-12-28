## Deferred Items

- The guide runner leaves its sandbox behind when it is interrupted during a block
  status: open
  **Found by:** plan 04-06, interrupting `make rehearse-client-break`.
  **What:** in `apps/docs/scripts/run-guide.mjs` the signal handler runs `cleanup()`, which runs the teardowns and then stops the block's process group. The stopped block sends the main path to its `finally`, whose second `cleanup()` call returns at once, so `process.exit` runs before the first call deletes the sandbox (and before a process that ignores SIGTERM gets SIGKILL). The sandbox holds the throwaway stack's passphrase and keys.
  **Fix idea:** make `cleanup` return the one running promise to every caller.
- The Rust client drops the cause of a TLS setup error
  status: open
  **Found by:** plan 04-05, testing `examples/rust-actix` against bundle files that are not PEM.
  **What:** `libs/rust/src/tls.rs` turns the `tls_config` error into `GaiaError::TlsError(e.to_string())`, whose text is only "transport error", and its file errors carry no path. The example opens the files itself and reports `TlsError` on `cert.valid`, but cannot say which file is bad.
  **Fix idea:** keep the source error and the path in `GaiaError`, at the next `libs/rust` release.
