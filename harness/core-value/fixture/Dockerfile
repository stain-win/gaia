FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod main.go ./
RUN CGO_ENABLED=0 go build -o /out/fixture-app .

FROM alpine:3.22
RUN adduser -D -u 10001 app
COPY --from=build /out/fixture-app /usr/local/bin/fixture-app
USER app
CMD ["fixture-app"]
