FROM golang:1.26-alpine As Builder
ENV GOWORK=off

WORKDIR /src
COPY pkg/go.mod pkg/go.sum* ./pkg/
COPY identity/go.mod identity/go.sum ./identity/

WORKDIR /src/identity
RUN --mount=type=cache,target=/go/pkg/mod go mod download

WORKDIR /src
COPY pkg ./pkg
COPY identity ./identity

WORKDIR /src/identity
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:latest
WORKDIR /opt/identity

COPY --from=Builder /out/server ./server
COPY --from=Builder /src/identity/.env.docker .env
EXPOSE 6656

USER root
ENTRYPOINT ["./server"]