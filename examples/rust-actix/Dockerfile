# Image of the Rust reference service. The build context is this folder alone: the
# Gaia client comes from crates.io, pinned in Cargo.toml and checked by
# Cargo.lock. The whole context is copied before any dependency step, and there is
# no cache mount, so the build stage holds what the service was built from.
FROM rust:1.97-alpine AS build
RUN apk add --no-cache musl-dev
WORKDIR /src
COPY . .
RUN cargo build --release --locked

FROM alpine:3.22
COPY --from=build /src/target/release/rust-actix /usr/local/bin/rust-actix
EXPOSE 8080
HEALTHCHECK --interval=2s --timeout=3s --retries=15 CMD wget -qO- http://127.0.0.1:8080/health
# compose.gaia.yaml sets `user:` to the host UID:GID and mounts the bundle.
CMD ["rust-actix"]
