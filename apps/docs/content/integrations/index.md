---
title: "Integrations"
description: "Copyable services that read a secret from Gaia over mTLS: what an integration is and which languages have one."
---

# Integrations

An integration is a small service you can copy: its source code in the Gaia repository under `examples/`, a Compose file that adds it to a running stack, and a guide. It reads one secret from Gaia over mTLS when it starts, keeps it in memory, and says what to fix when it cannot.

Every integration joins the stack of [Deploy with Docker Compose](/deployment/docker-compose), so bring that stack up first. An integration registers its own client, with a certificate bundle and a policy of its own, and does not change the stack's `compose.yaml`.

Each guide is tested: a script runs the commands on the page against that stack on each change to Gaia, including the commands that cause a failure and the ones that fix it.

- [Go](/integrations/go): an HTTP service built on the Go client library.
- [Rust and Actix](/integrations/rust-actix): an Actix Web service built on the Rust client library.
- [Next.js](/integrations/nextjs): a Next.js app built on the JavaScript client library.
