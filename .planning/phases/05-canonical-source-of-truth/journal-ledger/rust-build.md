# Journal ledger: rust-build

| File | Outcome | Page | Reason |
|------|---------|------|--------|
| `RUST_CI_PROTO_AUTOMATION.md` | moved | /contributing/building | A report on adding code regeneration to the publishing job; how to regenerate is on the page as the script does it now, and what the release job does belongs to the releasing page. |
| `RUST_CRATE_PUBLISHING_SETUP.md` | moved | /contributing/releasing | A guide to publishing the crate, which has to be rewritten from the release workflow because publishing now happens only when the libraries changed. |
| `RUST_IMPLEMENTATION_COMPLETE.md` | dropped | - | A completion report for the first version of the crate, whose feature and quality claims a reader does not need; the crate's API is on the generated Rust client page. |
| `RUST_NO_PROTOC_SUMMARY.md` | covered | /reference/clients/rust | A change report whose one fact for a user, that building the crate needs no protoc, is already on the Rust client page. |
| `RUST_PREGENERATED_PROTO.md` | moved | /contributing/building | A design note on committing the generated code; that rule and the way to regenerate are on the page, without the copy steps the script no longer uses. |
| `RUST_PROTO_BUILD_SETUP.md` | dropped | - | A setup report for code generation during every build, which the crate no longer does. |
| `RUST_PROTO_FIX_SUMMARY.md` | dropped | - | A report on a packaging fix for code generation during every build, which a user of the crate no longer runs. |
| `RUST_PROTO_PATH_FIX.md` | dropped | - | A second report on the same packaging fix, with nothing further. |
| `RUST_RELEASE_CHECKLIST.md` | moved | /contributing/releasing | A checklist for the first crate release, whose still useful steps belong with releasing and have to be checked against the release workflow. |
