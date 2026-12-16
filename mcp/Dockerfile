# syntax=docker/dockerfile:1

FROM golang:1.27 AS builder
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

WORKDIR /workspace

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.mod,target=go.mod \
    --mount=type=bind,source=go.sum,target=go.sum \
    go mod download

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=bind,target=. \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build \
      -trimpath \
      -ldflags="-s -w -X github.com/berquerant/agent-skills/mcp/internal/server.version=${VERSION}" \
      -o /agent-skills-mcp \
      ./cmd/agent-skills-mcp

FROM gcr.io/distroless/static-debian12:nonroot AS final
LABEL org.opencontainers.image.source="https://github.com/berquerant/agent-skills"
WORKDIR /
COPY --link --from=builder --chown=65532:65532 /agent-skills-mcp /agent-skills-mcp
USER 65532:65532

ENTRYPOINT ["/agent-skills-mcp"]
CMD ["serve", "--cache-dir=/data/cache", "--checkpoint-root=/data/checkpoints", "--state-dir=/data/state", "--snippet-root=/data/snippets"]
