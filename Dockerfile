# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS build

WORKDIR /src

# No bare `go mod download` step: go.mod carries tool directives for goose and
# sqlc, so it would pull their whole dependency trees. `go build ./cmd/api`
# fetches only what the binary imports, and the cache mounts keep it warm.
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/api /api

EXPOSE 8080

USER nonroot:nonroot
ENTRYPOINT ["/api"]
