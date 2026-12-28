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
- The JavaScript client reports a CA file that is not a certificate as a connection deadline
  status: open
  **Found by:** plan 04-08, probing `@stain-win/gaia-client` 0.0.2 on Node 24.
  **What:** a CA file that is junk, empty, a private key or a damaged PEM block is ignored, and `createClient` fails after 5 s with "Failed to connect before the deadline", the message a stopped daemon gives. A bad client certificate or key throws an `ERR_OSSL_*` error that names no file. `getSecret` has no time limit. `examples/nextjs` parses the three files itself and sets its own 10 s limit.
  **Fix idea:** parse the files and keep the cause of a failed handshake in `libs/js`, and give `getSecret` a deadline, at the next `libs/js` release.
- Guide runs on one machine share the image tag `gaia-hero:local`
  status: open
  **Found by:** plan 04-11, running `integration-rust-actix` while another worktree ran skill guides.
  **What:** every guide run builds the stack's image under that one tag. A run from another checkout builds a different binary, retags it, and the next `docker compose up` of the first run recreates its daemon in the middle of the page. `integration-rust-actix` failed this way once at `content/integrations/rust-actix.md:157` and passed when run again alone (likely cause: the log shows the daemon being recreated). CI is not affected: each run has its own runner.
  **Fix idea:** let the runner give each run its own image tag.

- A guide run can fail when another run on the same machine rewrites `gaia-hero:local`
  status: open
  **Found by:** plan 04-12, one of three published-client runs of the Rust skill spec.
  **What:** the last block (restart the daemon, then `up -d --wait my-service`) failed with "my-service exited (1)"; its output shows Compose recreating `init` and `daemon`, and the spec passed when run again alone. The likely cause, not observed for the failing window, is that the shared image tag changed under the run, so `up` replaced the daemon while the service was still restarting. CI gives each spec its own runner.
  **Fix idea:** give the hero image a tag per run in the guide runner, or wait for the daemon (`up -d --wait daemon`) and `restart my-service` in the skills' recovery block, as the base skill's failure table says.

- The header of the client waiver file still says the Rust and JavaScript recipes are to come
  status: open
  **Found by:** plan 04-13, completing the docs README.
  **What:** `apps/docs/data/client-waiver.yaml` shows `lang: go` with "(rust and js when their recipes exist)". Both recipes exist since plans 04-09 and 04-10. Only the comment is wrong.
  **Fix idea:** name the three languages, in the next change to that file.
