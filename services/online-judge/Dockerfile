FROM golang:1.26-alpine As Builder
ENV GOWORK=off

WORKDIR /src
COPY pkg/go.mod pkg/go.sum* ./pkg/
COPY online-judge/go.mod online-judge/go.sum ./online-judge/

WORKDIR /src/online-judge
RUN --mount=type=cache,target=/go/pkg/mod go mod download

WORKDIR /src
COPY pkg ./pkg
COPY online-judge ./online-judge

WORKDIR /src/online-judge
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:latest
WORKDIR /opt/online-judge

COPY --from=Builder /out/server ./server
COPY --from=Builder /src/online-judge/.env.docker .env
EXPOSE 6656

USER root
ENTRYPOINT ["./server"]