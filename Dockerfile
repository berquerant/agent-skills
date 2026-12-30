# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183

FROM --platform=$BUILDPLATFORM golang:1.27.5@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb AS builder

WORKDIR /workspace

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=bind,source=go.mod,target=go.mod \
    --mount=type=bind,source=go.sum,target=go.sum \
    go mod download && go mod verify

FROM builder AS build-mcp
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=bind,target=. \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build \
      -trimpath \
      -ldflags="-s -w -X github.com/berquerant/agent-skills/internal/buildinfo.version=${VERSION} -X github.com/berquerant/agent-skills/internal/buildinfo.commit=${COMMIT:-unknown} -X github.com/berquerant/agent-skills/internal/buildinfo.buildTime=${BUILD_TIME:-unknown}" \
      -o /agent-skills-mcp \
      ./cmd/agent-skills-mcp && \
    install -d -m 0700 /rootfs/data

FROM builder AS build-lint
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
ARG COMMIT=unknown
ARG BUILD_TIME=unknown

RUN --mount=type=cache,target=/go/pkg/mod/ \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=bind,target=. \
    CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build \
      -trimpath \
      -ldflags="-s -w -X github.com/berquerant/agent-skills/internal/buildinfo.version=${VERSION} -X github.com/berquerant/agent-skills/internal/buildinfo.commit=${COMMIT:-unknown} -X github.com/berquerant/agent-skills/internal/buildinfo.buildTime=${BUILD_TIME:-unknown}" \
      -o /agent-skills-lint \
      ./cmd/agent-skills-lint

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab AS agent-skills-mcp
LABEL org.opencontainers.image.source="https://github.com/berquerant/agent-skills" \
      org.opencontainers.image.title="agent-skills-mcp" \
      org.opencontainers.image.description="Rootless distroless MCP server for berquerant/agent-skills" \
      org.opencontainers.image.licenses="MIT"
WORKDIR /
COPY --link --from=build-mcp --chown=0:0 --chmod=0555 /agent-skills-mcp /agent-skills-mcp
COPY --link --from=build-mcp --chown=65532:65532 /rootfs/data /data
USER 65532:65532

ENV AGENT_SKILLS_MCP_CACHE_DIR=/data/cache \
    AGENT_SKILLS_MCP_CHECKPOINT_ROOT=/data/checkpoints \
    AGENT_SKILLS_MCP_STATE_DIR=/data/state \
    AGENT_SKILLS_MCP_SNIPPET_ROOT=/data/snippets

ENTRYPOINT ["/agent-skills-mcp"]
CMD ["serve"]

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab AS agent-skills-lint
LABEL org.opencontainers.image.source="https://github.com/berquerant/agent-skills" \
      org.opencontainers.image.title="agent-skills-lint" \
      org.opencontainers.image.description="Rootless distroless skill specification linter for berquerant/agent-skills" \
      org.opencontainers.image.licenses="MIT"
WORKDIR /workspace
COPY --link --from=build-lint --chown=0:0 --chmod=0555 /agent-skills-lint /agent-skills-lint
USER 65532:65532

ENTRYPOINT ["/agent-skills-lint"]
