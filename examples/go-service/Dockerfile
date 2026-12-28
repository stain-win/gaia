# Image of the Go reference service. The build context is this folder alone: the
# Gaia client comes from its published module, pinned in go.mod and checked by
# go.sum. The whole context is copied before any dependency step.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -o /out/go-service .

FROM alpine:3.22
COPY --from=build /out/go-service /usr/local/bin/go-service
EXPOSE 8080
HEALTHCHECK --interval=2s --timeout=3s --retries=15 CMD wget -qO- http://127.0.0.1:8080/health
# Not root, also without Compose. compose.gaia.yaml sets `user:` to the host
# UID:GID instead, which owns the bundle it mounts.
USER 65532:65532
CMD ["go-service"]
