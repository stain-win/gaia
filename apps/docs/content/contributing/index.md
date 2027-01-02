---
title: "Contributing"
description: "Change Gaia itself: build it, test it and regenerate its protocol code."
---

# Contributing

These pages are for people changing Gaia itself. To add Gaia to a service, start with the [Quickstart](/quickstart).

- [Building from source](/contributing/building): build and test Gaia and its client libraries, regenerate the protocol code and send a change.
- [Releasing and publishing](/contributing/releasing): release Gaia from a version tag, check the result and handle a failed job.
- [Working on the docs site](/contributing/docs-site): add a page, a guide spec or an error row, and know what the build and CI check.
- [Examples](/contributing/examples): what each example shows, how to start it and which guide it belongs to.
- [Core-value harness](/contributing/core-value-harness): what the harness is and how to run it.

## Areas for contribution

These changes help most:

- **Bug fixes.** Add a test that fails without the fix.
- **Documentation.** Correct a page, or add a missing error message with its cause and fix. [Working on the docs site](/contributing/docs-site) says how.
- **Tests.** Cover behavior that no test checks yet.
- **Client libraries.** Gaia has clients for [Go, Rust and JavaScript](/reference/clients). Python and other languages have none.
- **The TUI.** Make the [terminal interface](/operations/tui) easier to use.
- **New features.** [Open an issue](https://github.com/stain-win/gaia/issues) before you start, to agree on what the feature does.

[Building from source](/contributing/building) says how to build, test and send a change.
