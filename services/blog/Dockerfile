FROM golang:1.26-alpine As Builder
ENV GOWORK=off

WORKDIR /src
COPY pkg/go.mod pkg/go.sum* ./pkg/
COPY blog/go.mod blog/go.sum ./blog/

WORKDIR /src/blog
RUN --mount=type=cache,target=/go/pkg/mod go mod download

WORKDIR /src
COPY pkg ./pkg
COPY blog ./blog

WORKDIR /src/blog
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:latest
WORKDIR /opt/blog

COPY --from=Builder /out/server ./server
COPY --from=Builder /src/blog/.env.docker .env
EXPOSE 6656

USER root
ENTRYPOINT ["./server"]