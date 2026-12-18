# Sample app image: builds main.go against the pinned libs/go pseudo-version.
# No module checksum file is committed; `go mod tidy` verifies every module
# against the public checksum database (never disabled here) and writes it.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN go mod tidy && CGO_ENABLED=0 go build -o /out/sample-app .

FROM alpine:3.22
COPY --from=build /out/sample-app /usr/local/bin/sample-app
# The compose file sets `user:` to the host UID:GID and supplies the bundle.
CMD ["sample-app"]
