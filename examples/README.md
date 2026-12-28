# Examples

Three reference services. Each reads one secret from Gaia over mTLS when it starts, keeps it in memory and says what to fix when it cannot. Each has a guide on the docs site, whose source is in [`apps/docs/content/integrations`](../apps/docs/content/integrations):

| Folder | Service | Guide |
| --- | --- | --- |
| [`go-service`](go-service) | Go HTTP service | [Go](../apps/docs/content/integrations/go.md) |
| [`rust-actix`](rust-actix) | Rust and Actix Web service | [Rust and Actix](../apps/docs/content/integrations/rust-actix.md) |
| [`nextjs`](nextjs) | Next.js app | [Next.js](../apps/docs/content/integrations/nextjs.md) |

Start with the [Docker Compose guide](../apps/docs/content/deployment/docker-compose.md): each service joins the stack it brings up.

The `policy-*.json` files are sample policies for `gaia policy set`, and `exec-demo.js` and `exec-demo.py` show a program reading the variables that `gaia exec` sets.

CI builds and runs each reference twice against the daemon from the commit under test: with the published client it pins, and with that client swapped for the one in [`libs/`](../libs). See [apps/docs/README.md](../apps/docs/README.md#published-client-and-libs).
